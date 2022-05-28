// Package cache provides a SQLite-backed caching layer for parsed geospatial features.
//
// Parsing large geospatial files can be slow. This cache stores the parsed
// features so that repeated diffs against the same file are fast. The cache
// is keyed by file path and modification time — if the file changes, the
// stale cache entry is automatically replaced.
package cache

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/MVidicek/terradiff/internal/reader"
)

// Store is a SQLite-backed feature cache.
type Store struct {
	db *sql.DB
}

// New opens (or creates) a cache database at the given path.
func New(dbPath string) (*Store, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("creating cache directory: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("opening cache database: %w", err)
	}

	if err := createSchema(db); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// Get retrieves cached features for the given file. Returns nil if the cache
// entry is missing or stale (file was modified since caching).
func (s *Store) Get(filePath string) ([]reader.Feature, error) {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return nil, err
	}
	modTime := info.ModTime().Unix()

	var data []byte
	var cachedMod int64
	err = s.db.QueryRow(
		"SELECT features_json, mod_time FROM feature_cache WHERE file_path = ?",
		absPath,
	).Scan(&data, &cachedMod)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying cache: %w", err)
	}

	// Stale entry — file was modified.
	if cachedMod != modTime {
		return nil, nil
	}

	var features []reader.Feature
	if err := json.Unmarshal(data, &features); err != nil {
		// Corrupted cache entry — delete it.
		s.db.Exec("DELETE FROM feature_cache WHERE file_path = ?", absPath)
		return nil, nil
	}

	return features, nil
}

// Put stores features in the cache for the given file.
func (s *Store) Put(filePath string, features []reader.Feature) error {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return err
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return err
	}

	data, err := json.Marshal(features)
	if err != nil {
		return fmt.Errorf("serializing features: %w", err)
	}

	hash := sha256.Sum256(data)
	hashHex := fmt.Sprintf("%x", hash)

	_, err = s.db.Exec(
		`INSERT OR REPLACE INTO feature_cache (file_path, mod_time, features_json, hash, cached_at)
		 VALUES (?, ?, ?, ?, ?)`,
		absPath,
		info.ModTime().Unix(),
		data,
		hashHex,
		time.Now().Unix(),
	)
	if err != nil {
		return fmt.Errorf("writing cache: %w", err)
	}

	return nil
}

// Invalidate removes the cache entry for the given file.
func (s *Store) Invalidate(filePath string) error {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return err
	}

	_, err = s.db.Exec("DELETE FROM feature_cache WHERE file_path = ?", absPath)
	return err
}

// Clear removes all cache entries.
func (s *Store) Clear() error {
	_, err := s.db.Exec("DELETE FROM feature_cache")
	return err
}

// Stats returns the number of cached entries and total size in bytes.
func (s *Store) Stats() (count int, totalBytes int64, err error) {
	err = s.db.QueryRow(
		"SELECT COUNT(*), COALESCE(SUM(LENGTH(features_json)), 0) FROM feature_cache",
	).Scan(&count, &totalBytes)
	return
}

// createSchema initializes the cache table.
func createSchema(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS feature_cache (
			file_path    TEXT PRIMARY KEY,
			mod_time     INTEGER NOT NULL,
			features_json BLOB NOT NULL,
			hash         TEXT NOT NULL,
			cached_at    INTEGER NOT NULL
		)
	`)
	if err != nil {
		return fmt.Errorf("creating cache schema: %w", err)
	}
	return nil
}
