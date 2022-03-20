// Package reader provides file format readers for geospatial data.
//
// Each reader implements the Reader interface, which extracts a slice of
// Feature values from a file on disk. Use ForPath to automatically select
// the correct reader based on file extension.
package reader

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Feature represents a single geospatial feature with geometry and properties.
type Feature struct {
	// ID is an optional identifier extracted from a property field.
	ID string

	// GeometryType describes the OGC geometry type (Point, LineString, Polygon, etc.).
	GeometryType string

	// Coordinates holds the raw coordinate data. The structure depends on
	// the geometry type:
	//   Point:       [lng, lat]
	//   LineString:  [[lng, lat], ...]
	//   Polygon:     [[[lng, lat], ...], ...]  (outer ring + holes)
	//   Multi*:      one more level of nesting
	Coordinates interface{}

	// Properties holds the key-value attributes attached to the feature.
	Properties map[string]interface{}

	// BBox is the bounding box [minLng, minLat, maxLng, maxLat].
	// Computed lazily if not present in the source data.
	BBox [4]float64

	// Centroid is the [lng, lat] center of the bounding box.
	Centroid [2]float64

	// CRS is the coordinate reference system identifier (e.g. "EPSG:4326").
	// GeoJSON is always WGS84; other formats may differ.
	CRS string
}

// Reader reads geospatial features from a file.
type Reader interface {
	// ReadFeatures parses the file at the given path and returns all features.
	ReadFeatures(path string) ([]Feature, error)

	// SupportedExtensions returns the file extensions this reader handles.
	SupportedExtensions() []string
}

// ForPath returns an appropriate Reader for the given file path based on its
// extension. Returns an error if the format is not supported.
func ForPath(path string) (Reader, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".geojson", ".json":
		return &GeoJSONReader{}, nil
	case ".gpkg":
		return &GeoPackageReader{}, nil
	case ".shp":
		return &ShapefileReader{}, nil
	default:
		return nil, fmt.Errorf("unsupported file format %q (supported: .geojson, .gpkg, .shp)", ext)
	}
}

// computeBBox calculates the bounding box from coordinate data. It handles
// Point, LineString, Polygon, and their Multi variants.
func computeBBox(geomType string, coords interface{}) [4]float64 {
	bbox := [4]float64{180, 90, -180, -90} // minLng, minLat, maxLng, maxLat

	var points [][2]float64
	switch geomType {
	case "Point":
		if pt, ok := coords.([]float64); ok && len(pt) >= 2 {
			return [4]float64{pt[0], pt[1], pt[0], pt[1]}
		}
		return bbox
	case "LineString", "MultiPoint":
		points = flattenCoordList(coords)
	case "Polygon", "MultiLineString":
		points = flattenRings(coords)
	case "MultiPolygon":
		points = flattenMultiPolygon(coords)
	default:
		return bbox
	}

	for _, pt := range points {
		if pt[0] < bbox[0] {
			bbox[0] = pt[0]
		}
		if pt[1] < bbox[1] {
			bbox[1] = pt[1]
		}
		if pt[0] > bbox[2] {
			bbox[2] = pt[0]
		}
		if pt[1] > bbox[3] {
			bbox[3] = pt[1]
		}
	}
	return bbox
}

// centroidFromBBox returns the center point of a bounding box.
func centroidFromBBox(bbox [4]float64) [2]float64 {
	return [2]float64{
		(bbox[0] + bbox[2]) / 2.0,
		(bbox[1] + bbox[3]) / 2.0,
	}
}

// flattenCoordList converts a []interface{} of [lng, lat] pairs to [][2]float64.
func flattenCoordList(coords interface{}) [][2]float64 {
	var result [][2]float64
	list, ok := coords.([]interface{})
	if !ok {
		return result
	}
	for _, item := range list {
		pt, ok := item.([]interface{})
		if !ok || len(pt) < 2 {
			continue
		}
		lng, ok1 := toFloat64(pt[0])
		lat, ok2 := toFloat64(pt[1])
		if ok1 && ok2 {
			result = append(result, [2]float64{lng, lat})
		}
	}
	return result
}

// flattenRings handles Polygon and MultiLineString coordinate arrays.
func flattenRings(coords interface{}) [][2]float64 {
	var result [][2]float64
	rings, ok := coords.([]interface{})
	if !ok {
		return result
	}
	for _, ring := range rings {
		result = append(result, flattenCoordList(ring)...)
	}
	return result
}

// flattenMultiPolygon handles MultiPolygon coordinate arrays.
func flattenMultiPolygon(coords interface{}) [][2]float64 {
	var result [][2]float64
	polygons, ok := coords.([]interface{})
	if !ok {
		return result
	}
	for _, poly := range polygons {
		result = append(result, flattenRings(poly)...)
	}
	return result
}

// toFloat64 converts a JSON number (float64) or integer to float64.
func toFloat64(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}
