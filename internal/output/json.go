package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/MVidicek/terradiff/internal/diff"
)

// JSONFormatter writes the diff result as a JSON document.
type JSONFormatter struct{}

// NewJSONFormatter creates a JSON output formatter.
func NewJSONFormatter() *JSONFormatter {
	return &JSONFormatter{}
}

// jsonReport is the top-level JSON output structure.
type jsonReport struct {
	Summary jsonSummary    `json:"summary"`
	Changes []jsonChange   `json:"changes"`
}

type jsonSummary struct {
	TotalA    int `json:"total_source_a"`
	TotalB    int `json:"total_source_b"`
	Added     int `json:"added"`
	Removed   int `json:"removed"`
	Modified  int `json:"modified"`
	Unchanged int `json:"unchanged"`
}

type jsonChange struct {
	Type             string                `json:"type"`
	ID               string                `json:"id"`
	GeometryChanged  bool                  `json:"geometry_changed,omitempty"`
	CentroidDistance float64               `json:"centroid_distance_m,omitempty"`
	Attributes       []jsonAttrChange      `json:"attribute_changes,omitempty"`
	GeometryA        *jsonGeometry         `json:"geometry_a,omitempty"`
	GeometryB        *jsonGeometry         `json:"geometry_b,omitempty"`
	PropertiesA      map[string]interface{} `json:"properties_a,omitempty"`
	PropertiesB      map[string]interface{} `json:"properties_b,omitempty"`
}

type jsonAttrChange struct {
	Field    string      `json:"field"`
	OldValue interface{} `json:"old_value"`
	NewValue interface{} `json:"new_value"`
}

type jsonGeometry struct {
	Type        string      `json:"type"`
	Coordinates interface{} `json:"coordinates"`
}

// Write serializes the diff result to JSON and writes it to w.
func (f *JSONFormatter) Write(result *diff.DiffResult, w io.Writer) error {
	report := jsonReport{
		Summary: jsonSummary{
			TotalA:    result.TotalA,
			TotalB:    result.TotalB,
			Added:     result.AddedN,
			Removed:   result.RemovedN,
			Modified:  result.ModifiedN,
			Unchanged: result.UnchangedN,
		},
	}

	for _, ch := range result.Changes {
		if ch.Type == diff.Unchanged {
			continue
		}

		jc := jsonChange{
			Type:             string(ch.Type),
			ID:               ch.ID,
			GeometryChanged:  ch.GeometryChanged,
			CentroidDistance: ch.CentroidDistance,
		}

		for _, ac := range ch.AttributeChanges {
			jc.Attributes = append(jc.Attributes, jsonAttrChange{
				Field:    ac.Field,
				OldValue: ac.OldValue,
				NewValue: ac.NewValue,
			})
		}

		if ch.FeatureA != nil {
			jc.GeometryA = &jsonGeometry{
				Type:        ch.FeatureA.GeometryType,
				Coordinates: ch.FeatureA.Coordinates,
			}
			jc.PropertiesA = ch.FeatureA.Properties
		}

		if ch.FeatureB != nil {
			jc.GeometryB = &jsonGeometry{
				Type:        ch.FeatureB.GeometryType,
				Coordinates: ch.FeatureB.Coordinates,
			}
			jc.PropertiesB = ch.FeatureB.Properties
		}

		report.Changes = append(report.Changes, jc)
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(report); err != nil {
		return fmt.Errorf("encoding JSON report: %w", err)
	}

	return nil
}
