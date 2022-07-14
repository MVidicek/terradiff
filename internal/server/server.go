// Package server provides an HTTP server that serves the React web viewer
// and exposes the diff result via a REST API.
package server

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os/exec"
	"runtime"

	"github.com/MVidicek/terradiff/internal/diff"
)

//go:embed static/*
var staticFiles embed.FS

// Server serves the web viewer and diff API.
type Server struct {
	port   int
	result *diff.DiffResult
	open   bool
}

// New creates a new web viewer server.
func New(port int, result *diff.DiffResult, openBrowser bool) *Server {
	return &Server{
		port:   port,
		result: result,
		open:   openBrowser,
	}
}

// ListenAndServe starts the HTTP server.
func (s *Server) ListenAndServe() error {
	mux := http.NewServeMux()

	// API endpoint for diff data.
	mux.HandleFunc("/api/diff", s.handleDiff)
	mux.HandleFunc("/api/diff/geojson", s.handleDiffGeoJSON)
	mux.HandleFunc("/api/diff/summary", s.handleDiffSummary)

	// Serve the React build from embedded files.
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		return fmt.Errorf("loading static files: %w", err)
	}
	fileServer := http.FileServer(http.FS(staticFS))
	mux.Handle("/", fileServer)

	if s.open {
		go openURL(fmt.Sprintf("http://localhost:%d", s.port))
	}

	addr := fmt.Sprintf(":%d", s.port)
	return http.ListenAndServe(addr, corsMiddleware(mux))
}

// handleDiff returns the full diff result as JSON.
func (s *Server) handleDiff(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.result)
}

// handleDiffSummary returns only the summary statistics.
func (s *Server) handleDiffSummary(w http.ResponseWriter, r *http.Request) {
	summary := map[string]int{
		"total_a":   s.result.TotalA,
		"total_b":   s.result.TotalB,
		"added":     s.result.AddedN,
		"removed":   s.result.RemovedN,
		"modified":  s.result.ModifiedN,
		"unchanged": s.result.UnchangedN,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}

// handleDiffGeoJSON returns the diff result as a GeoJSON FeatureCollection
// for direct rendering on a map.
func (s *Server) handleDiffGeoJSON(w http.ResponseWriter, r *http.Request) {
	features := make([]map[string]interface{}, 0)

	for _, ch := range s.result.Changes {
		if ch.Type == diff.Unchanged {
			continue
		}

		var feat *diff.FeatureChange
		feat = &ch

		var geomType string
		var coords interface{}
		var props map[string]interface{}

		switch feat.Type {
		case diff.Added:
			if feat.FeatureB == nil {
				continue
			}
			geomType = feat.FeatureB.GeometryType
			coords = feat.FeatureB.Coordinates
			props = cloneProps(feat.FeatureB.Properties)
		case diff.Removed:
			if feat.FeatureA == nil {
				continue
			}
			geomType = feat.FeatureA.GeometryType
			coords = feat.FeatureA.Coordinates
			props = cloneProps(feat.FeatureA.Properties)
		case diff.Modified:
			if feat.FeatureB == nil {
				continue
			}
			geomType = feat.FeatureB.GeometryType
			coords = feat.FeatureB.Coordinates
			props = cloneProps(feat.FeatureB.Properties)
		}

		if geomType == "" {
			continue
		}

		props["_change_type"] = string(feat.Type)
		props["_feature_id"] = feat.ID
		props["_geometry_changed"] = feat.GeometryChanged
		props["_centroid_distance"] = feat.CentroidDistance

		if len(feat.AttributeChanges) > 0 {
			changes := make([]map[string]interface{}, len(feat.AttributeChanges))
			for i, ac := range feat.AttributeChanges {
				changes[i] = map[string]interface{}{
					"field":     ac.Field,
					"old_value": ac.OldValue,
					"new_value": ac.NewValue,
				}
			}
			props["_attribute_changes"] = changes
		}

		geoFeature := map[string]interface{}{
			"type": "Feature",
			"geometry": map[string]interface{}{
				"type":        geomType,
				"coordinates": coords,
			},
			"properties": props,
		}
		features = append(features, geoFeature)
	}

	collection := map[string]interface{}{
		"type":     "FeatureCollection",
		"features": features,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(collection)
}

// cloneProps creates a shallow copy of a properties map.
func cloneProps(src map[string]interface{}) map[string]interface{} {
	dst := make(map[string]interface{}, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// corsMiddleware adds CORS headers for local development.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// openURL attempts to open a URL in the default browser.
func openURL(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	default:
		log.Printf("Cannot open browser on %s. Visit %s manually.", runtime.GOOS, url)
		return
	}
	cmd.Start()
}
