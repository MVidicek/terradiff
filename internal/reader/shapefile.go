package reader

import (
	"fmt"

	"github.com/jonas-p/go-shp"
)

// ShapefileReader reads features from ESRI Shapefiles (.shp).
// It expects the .shx and .dbf sidecar files to be present alongside the .shp.
type ShapefileReader struct{}

// SupportedExtensions returns file extensions handled by this reader.
func (r *ShapefileReader) SupportedExtensions() []string {
	return []string{".shp"}
}

// ReadFeatures parses a Shapefile and returns features with geometry and attributes.
func (r *ShapefileReader) ReadFeatures(path string) ([]Feature, error) {
	shape, err := shp.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening shapefile: %w", err)
	}
	defer shape.Close()

	fields := shape.Fields()
	fieldNames := make([]string, len(fields))
	for i, f := range fields {
		fieldNames[i] = f.String()
	}

	var features []Feature

	for shape.Next() {
		n, geom := shape.Shape()

		f := Feature{
			Properties: make(map[string]interface{}),
			CRS:        "EPSG:4326", // Shapefiles use a .prj file; we default to WGS84.
		}

		// Read attribute values from DBF.
		for i, name := range fieldNames {
			val := shape.ReadAttribute(n, i)
			f.Properties[name] = val
		}

		// Try to extract an ID.
		for _, idField := range []string{"id", "fid", "gid", "ID", "FID", "GID"} {
			if v, ok := f.Properties[idField]; ok {
				f.ID = fmt.Sprintf("%v", v)
				break
			}
		}

		// Convert geometry based on shape type.
		f.GeometryType, f.Coordinates = convertShapeGeometry(geom)

		if f.GeometryType != "" {
			bbox := geom.BBox()
			f.BBox = [4]float64{bbox.MinX, bbox.MinY, bbox.MaxX, bbox.MaxY}
			f.Centroid = centroidFromBBox(f.BBox)
		}

		features = append(features, f)
	}

	return features, nil
}

// convertShapeGeometry converts a go-shp Shape into a GeoJSON-compatible
// geometry type and coordinate structure.
func convertShapeGeometry(s shp.Shape) (string, interface{}) {
	switch v := s.(type) {
	case *shp.Point:
		return "Point", []float64{v.X, v.Y}

	case *shp.PointM:
		return "Point", []float64{v.X, v.Y}

	case *shp.PointZ:
		return "Point", []float64{v.X, v.Y, v.Z}

	case *shp.PolyLine:
		return convertPolyLine(v)

	case *shp.Polygon:
		return convertPolygon(v)

	case *shp.MultiPoint:
		points := make([][]float64, len(v.Points))
		for i, pt := range v.Points {
			points[i] = []float64{pt.X, pt.Y}
		}
		return "MultiPoint", points

	default:
		return "", nil
	}
}

// convertPolyLine converts a shapefile PolyLine to GeoJSON coordinates.
// A PolyLine with one part becomes a LineString; multiple parts become MultiLineString.
func convertPolyLine(pl *shp.PolyLine) (string, interface{}) {
	parts := extractParts(pl.Points, pl.Parts)

	if len(parts) == 1 {
		return "LineString", parts[0]
	}
	return "MultiLineString", parts
}

// convertPolygon converts a shapefile Polygon to GeoJSON coordinates.
// The first ring is the exterior; subsequent rings are holes.
func convertPolygon(pg *shp.Polygon) (string, interface{}) {
	rings := extractParts(pg.Points, pg.Parts)
	return "Polygon", rings
}

// extractParts splits a flat point array into parts based on the part indices.
func extractParts(points []shp.Point, partIndices []int32) [][][]float64 {
	parts := make([][][]float64, len(partIndices))

	for i, startIdx := range partIndices {
		var endIdx int32
		if i+1 < len(partIndices) {
			endIdx = partIndices[i+1]
		} else {
			endIdx = int32(len(points))
		}

		ring := make([][]float64, 0, endIdx-startIdx)
		for j := startIdx; j < endIdx; j++ {
			ring = append(ring, []float64{points[j].X, points[j].Y})
		}
		parts[i] = ring
	}

	return parts
}
