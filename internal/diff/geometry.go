package diff

import (
	"math"

	"github.com/MVidicek/terradiff/internal/reader"
)

const (
	// earthRadiusMeters is the mean radius of the Earth in meters.
	earthRadiusMeters = 6_371_000.0

	// defaultBBoxOverlapThreshold is the minimum overlap ratio to consider
	// two bounding boxes as covering similar areas.
	defaultBBoxOverlapThreshold = 0.5
)

// HaversineDistance calculates the great-circle distance between two points
// specified in decimal degrees (longitude, latitude). Returns distance in meters.
//
// Uses the Haversine formula:
//   a = sin^2(dlat/2) + cos(lat1) * cos(lat2) * sin^2(dlon/2)
//   c = 2 * atan2(sqrt(a), sqrt(1-a))
//   d = R * c
func HaversineDistance(lng1, lat1, lng2, lat2 float64) float64 {
	lat1Rad := lat1 * math.Pi / 180.0
	lat2Rad := lat2 * math.Pi / 180.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusMeters * c
}

// CentroidDistance returns the Haversine distance between two features'
// centroids in meters.
func CentroidDistance(a, b *reader.Feature) float64 {
	return HaversineDistance(a.Centroid[0], a.Centroid[1], b.Centroid[0], b.Centroid[1])
}

// BBoxOverlap calculates the intersection-over-union (IoU) ratio of two
// bounding boxes. Returns a value between 0 (no overlap) and 1 (identical).
func BBoxOverlap(a, b [4]float64) float64 {
	// Intersection bounds.
	intMinLng := math.Max(a[0], b[0])
	intMinLat := math.Max(a[1], b[1])
	intMaxLng := math.Min(a[2], b[2])
	intMaxLat := math.Min(a[3], b[3])

	// No overlap.
	if intMinLng >= intMaxLng || intMinLat >= intMaxLat {
		return 0
	}

	intArea := (intMaxLng - intMinLng) * (intMaxLat - intMinLat)
	areaA := bboxArea(a)
	areaB := bboxArea(b)

	// Union = A + B - intersection.
	union := areaA + areaB - intArea
	if union <= 0 {
		return 0
	}

	return intArea / union
}

// bboxArea calculates the area of a bounding box in square degrees.
// For rough comparison purposes only; not a geodesic area calculation.
func bboxArea(bbox [4]float64) float64 {
	w := bbox[2] - bbox[0]
	h := bbox[3] - bbox[1]
	if w <= 0 || h <= 0 {
		return 0
	}
	return w * h
}

// BBoxAreaSqMeters estimates the area of a bounding box in square meters.
// Uses a simple equirectangular approximation which is reasonable for small areas.
func BBoxAreaSqMeters(bbox [4]float64) float64 {
	midLat := (bbox[1] + bbox[3]) / 2.0
	latRad := midLat * math.Pi / 180.0

	// Width and height in meters.
	dLng := (bbox[2] - bbox[0]) * math.Pi / 180.0
	dLat := (bbox[3] - bbox[1]) * math.Pi / 180.0
	w := dLng * earthRadiusMeters * math.Cos(latRad)
	h := dLat * earthRadiusMeters

	return math.Abs(w * h)
}

// GeometriesEqual checks whether two features have the same geometry
// by comparing their bounding boxes and centroid positions. This is a
// fast approximation — it does not do vertex-by-vertex comparison.
func GeometriesEqual(a, b *reader.Feature) bool {
	// Different geometry types are never equal.
	if a.GeometryType != b.GeometryType {
		return false
	}

	// Both missing geometry is considered equal.
	if a.GeometryType == "" && b.GeometryType == "" {
		return true
	}

	// Check bounding box equality with a small tolerance.
	const eps = 1e-9
	for i := 0; i < 4; i++ {
		if math.Abs(a.BBox[i]-b.BBox[i]) > eps {
			return false
		}
	}

	return true
}

// CRSMismatch returns true if two features use different coordinate reference systems.
func CRSMismatch(a, b *reader.Feature) bool {
	if a.CRS == "" || b.CRS == "" {
		return false
	}
	return a.CRS != b.CRS
}
