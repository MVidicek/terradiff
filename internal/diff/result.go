// Package diff provides the geospatial feature comparison engine.
//
// It matches features across two datasets, compares their geometries and
// attributes, and produces a structured diff result.
package diff

import "github.com/MVidicek/terradiff/internal/reader"

// ChangeType indicates what happened to a feature between versions.
type ChangeType string

const (
	// Added means the feature exists only in the second dataset.
	Added ChangeType = "added"

	// Removed means the feature exists only in the first dataset.
	Removed ChangeType = "removed"

	// Modified means the feature exists in both but has differences.
	Modified ChangeType = "modified"

	// Unchanged means the feature is identical in both datasets.
	Unchanged ChangeType = "unchanged"
)

// DiffResult holds the complete comparison result between two datasets.
type DiffResult struct {
	// Summary counts.
	TotalA    int `json:"total_a"`
	TotalB    int `json:"total_b"`
	AddedN    int `json:"added"`
	RemovedN  int `json:"removed"`
	ModifiedN int `json:"modified"`
	UnchangedN int `json:"unchanged"`

	// Individual feature changes.
	Changes []FeatureChange `json:"changes"`
}

// FeatureChange describes what changed for a single feature.
type FeatureChange struct {
	// Type is the kind of change.
	Type ChangeType `json:"type"`

	// ID is the matched feature ID (from property field or generated).
	ID string `json:"id"`

	// FeatureA is the feature from the first dataset (nil for Added).
	FeatureA *reader.Feature `json:"feature_a,omitempty"`

	// FeatureB is the feature from the second dataset (nil for Removed).
	FeatureB *reader.Feature `json:"feature_b,omitempty"`

	// GeometryChanged is true if the geometry differs.
	GeometryChanged bool `json:"geometry_changed"`

	// AttributeChanges lists property-level differences.
	AttributeChanges []AttributeChange `json:"attribute_changes,omitempty"`

	// CentroidDistance is the distance between centroids in meters (for Modified).
	CentroidDistance float64 `json:"centroid_distance,omitempty"`
}

// AttributeChange describes a single property value difference.
type AttributeChange struct {
	// Field is the property name.
	Field string `json:"field"`

	// OldValue is the value in the first dataset.
	OldValue interface{} `json:"old_value"`

	// NewValue is the value in the second dataset.
	NewValue interface{} `json:"new_value"`
}
