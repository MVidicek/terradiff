package reader

import (
	"database/sql"
	"encoding/binary"
	"fmt"
	"math"
	"strings"

	_ "modernc.org/sqlite"
)

// GeoPackageReader reads features from OGC GeoPackage (.gpkg) files.
// A GeoPackage is a SQLite database following the OGC specification,
// with geometry stored as GeoPackage Binary (GPB) in a geometry column.
type GeoPackageReader struct{}

// SupportedExtensions returns file extensions handled by this reader.
func (r *GeoPackageReader) SupportedExtensions() []string {
	return []string{".gpkg"}
}

// gpkgContents holds metadata about a table in the GeoPackage.
type gpkgContents struct {
	TableName  string
	DataType   string
	Identifier string
	SRS_ID     int
}

// gpkgGeometryColumn describes the geometry column for a feature table.
type gpkgGeometryColumn struct {
	TableName    string
	ColumnName   string
	GeometryType string
	SRS_ID       int
}

// ReadFeatures opens a GeoPackage file and reads all features from the first
// feature table found. Geometry is decoded from GeoPackage Binary format.
func (r *GeoPackageReader) ReadFeatures(path string) ([]Feature, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("opening geopackage: %w", err)
	}
	defer db.Close()

	// Find feature tables from gpkg_contents.
	tableName, err := findFeatureTable(db)
	if err != nil {
		return nil, err
	}

	// Get geometry column metadata.
	geomCol, err := findGeometryColumn(db, tableName)
	if err != nil {
		return nil, err
	}

	// Look up CRS from gpkg_spatial_ref_sys.
	crs, err := lookupCRS(db, geomCol.SRS_ID)
	if err != nil {
		crs = fmt.Sprintf("EPSG:%d", geomCol.SRS_ID)
	}

	// Query all rows from the feature table.
	columns, err := getTableColumns(db, tableName)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf("SELECT * FROM %q", tableName)
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("querying %s: %w", tableName, err)
	}
	defer rows.Close()

	var features []Feature

	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, fmt.Errorf("scanning row: %w", err)
		}

		f := Feature{
			Properties: make(map[string]interface{}),
			CRS:        crs,
		}

		for i, col := range columns {
			if strings.EqualFold(col, geomCol.ColumnName) {
				if blob, ok := values[i].([]byte); ok && len(blob) > 0 {
					geomType, coords, err := decodeGPBGeometry(blob)
					if err == nil {
						f.GeometryType = geomType
						f.Coordinates = coords
					}
				}
				continue
			}
			f.Properties[col] = values[i]
		}

		// Try to extract an ID from common fields.
		for _, idField := range []string{"id", "fid", "ogc_fid", "gid"} {
			if v, ok := f.Properties[idField]; ok {
				f.ID = fmt.Sprintf("%v", v)
				break
			}
		}

		if f.GeometryType != "" {
			f.BBox = computeBBoxFromCoords(f.GeometryType, f.Coordinates)
			f.Centroid = centroidFromBBox(f.BBox)
		}

		features = append(features, f)
	}

	return features, rows.Err()
}

// findFeatureTable finds the first features table in the GeoPackage.
func findFeatureTable(db *sql.DB) (string, error) {
	var tableName string
	err := db.QueryRow(
		"SELECT table_name FROM gpkg_contents WHERE data_type = 'features' LIMIT 1",
	).Scan(&tableName)
	if err != nil {
		return "", fmt.Errorf("no feature table found in geopackage: %w", err)
	}
	return tableName, nil
}

// findGeometryColumn retrieves the geometry column metadata for a table.
func findGeometryColumn(db *sql.DB, tableName string) (gpkgGeometryColumn, error) {
	var gc gpkgGeometryColumn
	err := db.QueryRow(
		"SELECT table_name, column_name, geometry_type_name, srs_id FROM gpkg_geometry_columns WHERE table_name = ?",
		tableName,
	).Scan(&gc.TableName, &gc.ColumnName, &gc.GeometryType, &gc.SRS_ID)
	if err != nil {
		return gc, fmt.Errorf("geometry column metadata for %s: %w", tableName, err)
	}
	return gc, nil
}

// lookupCRS retrieves the CRS definition string from gpkg_spatial_ref_sys.
func lookupCRS(db *sql.DB, srsID int) (string, error) {
	var org string
	var orgID int
	err := db.QueryRow(
		"SELECT organization, organization_coordsys_id FROM gpkg_spatial_ref_sys WHERE srs_id = ?",
		srsID,
	).Scan(&org, &orgID)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s:%d", strings.ToUpper(org), orgID), nil
}

// getTableColumns returns the column names for a table.
func getTableColumns(db *sql.DB, tableName string) ([]string, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%q)", tableName))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var columns []string
	for rows.Next() {
		var cid int
		var name, typeName string
		var notNull int
		var dfltValue interface{}
		var pk int
		if err := rows.Scan(&cid, &name, &typeName, &notNull, &dfltValue, &pk); err != nil {
			return nil, err
		}
		columns = append(columns, name)
	}
	return columns, rows.Err()
}

// decodeGPBGeometry decodes a GeoPackage Binary geometry blob.
//
// GPB format:
//   Bytes 0-1:   Magic "GP"
//   Byte  2:     Version
//   Byte  3:     Flags (endianness in bit 0, envelope type in bits 1-3)
//   Bytes 4-7:   SRS ID (int32)
//   Variable:    Envelope (depends on flags)
//   Remaining:   WKB geometry
func decodeGPBGeometry(blob []byte) (string, interface{}, error) {
	if len(blob) < 8 {
		return "", nil, fmt.Errorf("gpb blob too short: %d bytes", len(blob))
	}

	// Verify magic number.
	if blob[0] != 'G' || blob[1] != 'P' {
		return "", nil, fmt.Errorf("invalid GPB magic: %c%c", blob[0], blob[1])
	}

	flags := blob[3]
	littleEndian := (flags & 0x01) == 1
	envelopeType := (flags >> 1) & 0x07

	var byteOrder binary.ByteOrder
	if littleEndian {
		byteOrder = binary.LittleEndian
	} else {
		byteOrder = binary.BigEndian
	}

	// Calculate envelope size based on type.
	var envelopeSize int
	switch envelopeType {
	case 0:
		envelopeSize = 0
	case 1:
		envelopeSize = 32 // 4 float64: minx, maxx, miny, maxy
	case 2:
		envelopeSize = 48 // + minz, maxz
	case 3:
		envelopeSize = 48 // + minm, maxm
	case 4:
		envelopeSize = 64 // + minz, maxz, minm, maxm
	}

	wkbStart := 8 + envelopeSize
	if wkbStart >= len(blob) {
		return "", nil, fmt.Errorf("gpb blob too short for envelope")
	}

	return decodeWKB(blob[wkbStart:], byteOrder)
}

// decodeWKB decodes a Well-Known Binary geometry.
func decodeWKB(data []byte, defaultOrder binary.ByteOrder) (string, interface{}, error) {
	if len(data) < 5 {
		return "", nil, fmt.Errorf("wkb too short")
	}

	var byteOrder binary.ByteOrder
	if data[0] == 1 {
		byteOrder = binary.LittleEndian
	} else {
		byteOrder = binary.BigEndian
	}

	geomType := byteOrder.Uint32(data[1:5])
	offset := 5

	switch geomType {
	case 1: // Point
		if len(data) < offset+16 {
			return "", nil, fmt.Errorf("wkb point too short")
		}
		x := math.Float64frombits(byteOrder.Uint64(data[offset : offset+8]))
		y := math.Float64frombits(byteOrder.Uint64(data[offset+8 : offset+16]))
		return "Point", []float64{x, y}, nil

	case 2: // LineString
		coords, err := readCoordSequence(data, offset, byteOrder)
		if err != nil {
			return "", nil, err
		}
		return "LineString", coords, nil

	case 3: // Polygon
		rings, err := readPolygonRings(data, offset, byteOrder)
		if err != nil {
			return "", nil, err
		}
		return "Polygon", rings, nil

	case 4: // MultiPoint
		points, err := readMultiGeometry(data, offset, byteOrder)
		if err != nil {
			return "", nil, err
		}
		return "MultiPoint", points, nil

	case 5: // MultiLineString
		lines, err := readMultiGeometry(data, offset, byteOrder)
		if err != nil {
			return "", nil, err
		}
		return "MultiLineString", lines, nil

	case 6: // MultiPolygon
		polys, err := readMultiGeometry(data, offset, byteOrder)
		if err != nil {
			return "", nil, err
		}
		return "MultiPolygon", polys, nil

	default:
		return fmt.Sprintf("Unknown(%d)", geomType), nil, nil
	}
}

// readCoordSequence reads a WKB coordinate sequence (used for LineString).
func readCoordSequence(data []byte, offset int, order binary.ByteOrder) ([][]float64, error) {
	if len(data) < offset+4 {
		return nil, fmt.Errorf("wkb: cannot read point count")
	}
	n := int(order.Uint32(data[offset : offset+4]))
	offset += 4

	coords := make([][]float64, n)
	for i := 0; i < n; i++ {
		if len(data) < offset+16 {
			return nil, fmt.Errorf("wkb: truncated coordinate at index %d", i)
		}
		x := math.Float64frombits(order.Uint64(data[offset : offset+8]))
		y := math.Float64frombits(order.Uint64(data[offset+8 : offset+16]))
		coords[i] = []float64{x, y}
		offset += 16
	}
	return coords, nil
}

// readPolygonRings reads the ring array for a WKB Polygon.
func readPolygonRings(data []byte, offset int, order binary.ByteOrder) ([][][]float64, error) {
	if len(data) < offset+4 {
		return nil, fmt.Errorf("wkb: cannot read ring count")
	}
	nRings := int(order.Uint32(data[offset : offset+4]))
	offset += 4

	rings := make([][][]float64, nRings)
	for i := 0; i < nRings; i++ {
		if len(data) < offset+4 {
			return nil, fmt.Errorf("wkb: cannot read point count for ring %d", i)
		}
		nPoints := int(order.Uint32(data[offset : offset+4]))
		offset += 4

		ring := make([][]float64, nPoints)
		for j := 0; j < nPoints; j++ {
			if len(data) < offset+16 {
				return nil, fmt.Errorf("wkb: truncated ring coordinate")
			}
			x := math.Float64frombits(order.Uint64(data[offset : offset+8]))
			y := math.Float64frombits(order.Uint64(data[offset+8 : offset+16]))
			ring[j] = []float64{x, y}
			offset += 16
		}
		rings[i] = ring
	}
	return rings, nil
}

// readMultiGeometry reads a WKB multi-geometry (MultiPoint, MultiLineString, MultiPolygon).
func readMultiGeometry(data []byte, offset int, order binary.ByteOrder) ([]interface{}, error) {
	if len(data) < offset+4 {
		return nil, fmt.Errorf("wkb: cannot read geometry count")
	}
	n := int(order.Uint32(data[offset : offset+4]))
	offset += 4

	geoms := make([]interface{}, n)
	for i := 0; i < n; i++ {
		if len(data) < offset+5 {
			return nil, fmt.Errorf("wkb: truncated sub-geometry header")
		}
		_, coords, err := decodeWKB(data[offset:], order)
		if err != nil {
			return nil, fmt.Errorf("wkb: sub-geometry %d: %w", i, err)
		}
		geoms[i] = coords

		// Skip past this sub-geometry. We approximate the size since we
		// already decoded successfully. For production use, the decoder
		// should return bytes consumed; here we re-scan.
		subSize := estimateWKBSize(data[offset:], order)
		offset += subSize
	}
	return geoms, nil
}

// estimateWKBSize estimates the byte size of a WKB geometry for offset advancement.
func estimateWKBSize(data []byte, order binary.ByteOrder) int {
	if len(data) < 5 {
		return len(data)
	}

	geomType := order.Uint32(data[1:5])
	switch geomType {
	case 1: // Point
		return 21 // 1 + 4 + 16
	case 2: // LineString
		if len(data) < 9 {
			return len(data)
		}
		n := int(order.Uint32(data[5:9]))
		return 9 + n*16
	case 3: // Polygon
		if len(data) < 9 {
			return len(data)
		}
		nRings := int(order.Uint32(data[5:9]))
		offset := 9
		for i := 0; i < nRings; i++ {
			if len(data) < offset+4 {
				return len(data)
			}
			nPts := int(order.Uint32(data[offset : offset+4]))
			offset += 4 + nPts*16
		}
		return offset
	default:
		return len(data)
	}
}

// computeBBoxFromCoords calculates a bounding box from decoded coordinates.
// This handles the coordinate formats produced by the WKB decoder.
func computeBBoxFromCoords(geomType string, coords interface{}) [4]float64 {
	bbox := [4]float64{180, 90, -180, -90}

	switch geomType {
	case "Point":
		if pt, ok := coords.([]float64); ok && len(pt) >= 2 {
			return [4]float64{pt[0], pt[1], pt[0], pt[1]}
		}
	case "LineString":
		if ring, ok := coords.([][]float64); ok {
			for _, pt := range ring {
				expandBBox(&bbox, pt[0], pt[1])
			}
		}
	case "Polygon":
		if rings, ok := coords.([][][]float64); ok {
			for _, ring := range rings {
				for _, pt := range ring {
					expandBBox(&bbox, pt[0], pt[1])
				}
			}
		}
	}

	return bbox
}

// expandBBox updates a bounding box to include the given point.
func expandBBox(bbox *[4]float64, lng, lat float64) {
	if lng < bbox[0] {
		bbox[0] = lng
	}
	if lat < bbox[1] {
		bbox[1] = lat
	}
	if lng > bbox[2] {
		bbox[2] = lng
	}
	if lat > bbox[3] {
		bbox[3] = lat
	}
}
