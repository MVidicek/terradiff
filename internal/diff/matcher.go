package diff

import (
	"fmt"
	"math"

	"github.com/MVidicek/terradiff/internal/reader"
)

// Matcher defines a strategy for pairing features between two datasets.
// A matcher takes two slices of features and returns pairs of indices.
// An index of -1 on either side indicates no match (added or removed).
type Matcher interface {
	// Match pairs features from sliceA and sliceB. Returns a slice of
	// index pairs [indexA, indexB]. indexA == -1 means added in B,
	// indexB == -1 means removed from A.
	Match(a, b []reader.Feature) [][2]int
}

// IDMatcher matches features by comparing a specified property field.
type IDMatcher struct {
	field string
}

// NewIDMatcher creates a matcher that pairs features by a property field value.
func NewIDMatcher(field string) *IDMatcher {
	return &IDMatcher{field: field}
}

// Match pairs features by ID. Features without an ID value in the specified
// field are left unmatched.
func (m *IDMatcher) Match(a, b []reader.Feature) [][2]int {
	// Build lookup from B by ID.
	bIndex := make(map[string]int, len(b))
	bMatched := make([]bool, len(b))

	for i, f := range b {
		id := featureID(f, m.field)
		if id != "" {
			bIndex[id] = i
		}
	}

	var pairs [][2]int

	for i, f := range a {
		id := featureID(f, m.field)
		if id != "" {
			if j, ok := bIndex[id]; ok {
				pairs = append(pairs, [2]int{i, j})
				bMatched[j] = true
				continue
			}
		}
		// No match in B — removed.
		pairs = append(pairs, [2]int{i, -1})
	}

	// Remaining unmatched in B — added.
	for j := range b {
		if !bMatched[j] {
			pairs = append(pairs, [2]int{-1, j})
		}
	}

	return pairs
}

// SpatialMatcher matches features by finding the nearest centroid within
// a distance threshold (in meters).
type SpatialMatcher struct {
	thresholdMeters float64
}

// NewSpatialMatcher creates a matcher that pairs features by spatial proximity.
// The threshold is the maximum centroid-to-centroid distance in meters.
func NewSpatialMatcher(thresholdMeters float64) *SpatialMatcher {
	return &SpatialMatcher{thresholdMeters: thresholdMeters}
}

// Match pairs features by nearest centroid. Uses a greedy approach: for each
// feature in A, find the closest unmatched feature in B within the threshold.
func (m *SpatialMatcher) Match(a, b []reader.Feature) [][2]int {
	bMatched := make([]bool, len(b))

	var pairs [][2]int

	for i := range a {
		bestJ := -1
		bestDist := math.MaxFloat64

		for j := range b {
			if bMatched[j] {
				continue
			}

			dist := CentroidDistance(&a[i], &b[j])
			if dist < bestDist && dist <= m.thresholdMeters {
				bestDist = dist
				bestJ = j
			}
		}

		if bestJ >= 0 {
			pairs = append(pairs, [2]int{i, bestJ})
			bMatched[bestJ] = true
		} else {
			pairs = append(pairs, [2]int{i, -1})
		}
	}

	for j := range b {
		if !bMatched[j] {
			pairs = append(pairs, [2]int{-1, j})
		}
	}

	return pairs
}

// HybridMatcher tries ID-based matching first, then falls back to spatial
// matching for any features that don't have a matching ID.
type HybridMatcher struct {
	field           string
	thresholdMeters float64
}

// NewHybridMatcher creates a matcher that combines ID and spatial matching.
func NewHybridMatcher(field string, thresholdMeters float64) *HybridMatcher {
	return &HybridMatcher{
		field:           field,
		thresholdMeters: thresholdMeters,
	}
}

// Match first attempts ID-based matching. For any unmatched features, it
// falls back to spatial proximity matching.
func (m *HybridMatcher) Match(a, b []reader.Feature) [][2]int {
	bIndex := make(map[string]int, len(b))
	aMatched := make([]bool, len(a))
	bMatched := make([]bool, len(b))

	for i, f := range b {
		id := featureID(f, m.field)
		if id != "" {
			bIndex[id] = i
		}
	}

	var pairs [][2]int

	// Phase 1: ID matching.
	for i, f := range a {
		id := featureID(f, m.field)
		if id != "" {
			if j, ok := bIndex[id]; ok {
				pairs = append(pairs, [2]int{i, j})
				aMatched[i] = true
				bMatched[j] = true
			}
		}
	}

	// Phase 2: Spatial matching for leftovers.
	for i := range a {
		if aMatched[i] {
			continue
		}

		bestJ := -1
		bestDist := math.MaxFloat64

		for j := range b {
			if bMatched[j] {
				continue
			}
			dist := CentroidDistance(&a[i], &b[j])
			if dist < bestDist && dist <= m.thresholdMeters {
				bestDist = dist
				bestJ = j
			}
		}

		if bestJ >= 0 {
			pairs = append(pairs, [2]int{i, bestJ})
			aMatched[i] = true
			bMatched[bestJ] = true
		} else {
			pairs = append(pairs, [2]int{i, -1})
		}
	}

	for j := range b {
		if !bMatched[j] {
			pairs = append(pairs, [2]int{-1, j})
		}
	}

	return pairs
}

// featureID extracts an ID string from a feature. It first checks the
// feature's ID field, then looks in Properties for the given field name.
func featureID(f reader.Feature, field string) string {
	if f.ID != "" {
		return f.ID
	}
	if v, ok := f.Properties[field]; ok && v != nil {
		switch id := v.(type) {
		case string:
			return id
		case float64:
			if id == math.Trunc(id) {
				return fmt.Sprintf("%.0f", id)
			}
			return fmt.Sprintf("%v", id)
		default:
			return fmt.Sprintf("%v", id)
		}
	}
	return ""
}
