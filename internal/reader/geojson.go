package reader

import (
	"encoding/json"
	"fmt"
	"os"
)

// geoJSONRoot is the top-level structure of a GeoJSON file.
type geoJSONRoot struct {
	Type     string            `json:"type"`
	Features []geoJSONFeature  `json:"features"`
	CRS      *geoJSONCRS       `json:"crs,omitempty"`
}

// geoJSONFeature represents a single GeoJSON feature.
type geoJSONFeature struct {
	Type       string                 `json:"type"`
	Geometry   geoJSONGeometry        `json:"geometry"`
	Properties map[string]interface{} `json:"properties"`
	ID         interface{}            `json:"id,omitempty"`
}

// geoJSONGeometry is the geometry portion of a GeoJSON feature.
type geoJSONGeometry struct {
	Type        string      `json:"type"`
	Coordinates interface{} `json:"coordinates"`
}

// geoJSONCRS represents an optional CRS object in a GeoJSON file.
// Per RFC 7946, GeoJSON is always WGS84 and this field is deprecated,
// but some older files still include it.
type geoJSONCRS struct {
	Type       string                 `json:"type"`
	Properties map[string]interface{} `json:"properties"`
}

// GeoJSONReader reads features from GeoJSON files.
type GeoJSONReader struct{}

// SupportedExtensions returns file extensions handled by this reader.
func (r *GeoJSONReader) SupportedExtensions() []string {
	return []string{".geojson", ".json"}
}

// ReadFeatures parses a GeoJSON file and returns its features.
func (r *GeoJSONReader) ReadFeatures(path string) ([]Feature, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}

	var root geoJSONRoot
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("parsing GeoJSON: %w", err)
	}

	if root.Type != "FeatureCollection" {
		return nil, fmt.Errorf("expected FeatureCollection, got %q", root.Type)
	}

	crs := "EPSG:4326"
	if root.CRS != nil && root.CRS.Properties != nil {
		if name, ok := root.CRS.Properties["name"].(string); ok {
			crs = name
		}
	}

	features := make([]Feature, 0, len(root.Features))
	for _, gf := range root.Features {
		f := Feature{
			GeometryType: gf.Geometry.Type,
			Coordinates:  gf.Geometry.Coordinates,
			Properties:   gf.Properties,
			CRS:          crs,
		}

		// Extract ID from the feature-level id field if present.
		if gf.ID != nil {
			f.ID = fmt.Sprintf("%v", gf.ID)
		}

		// Ensure properties map is non-nil.
		if f.Properties == nil {
			f.Properties = make(map[string]interface{})
		}

		// Compute bounding box and centroid.
		if gf.Geometry.Type != "" && gf.Geometry.Coordinates != nil {
			f.BBox = computeBBox(gf.Geometry.Type, gf.Geometry.Coordinates)
			f.Centroid = centroidFromBBox(f.BBox)
		}

		features = append(features, f)
	}

	return features, nil
}
