package diff

import (
	"fmt"
	"os"

	"github.com/MVidicek/terradiff/internal/reader"
)

// Engine orchestrates the diff process: matching features and computing changes.
type Engine struct {
	matcher Matcher
}

// NewEngine creates a diff engine with the given matching strategy.
func NewEngine(matcher Matcher) *Engine {
	return &Engine{matcher: matcher}
}

// Compare takes two feature sets and produces a complete diff result.
// It matches features using the configured strategy, then compares
// geometry and attributes for each pair.
func (e *Engine) Compare(a, b []reader.Feature) *DiffResult {
	// Warn about CRS mismatches.
	if len(a) > 0 && len(b) > 0 && CRSMismatch(&a[0], &b[0]) {
		fmt.Fprintf(os.Stderr, "warning: CRS mismatch between datasets (%s vs %s). Results may be inaccurate.\n",
			a[0].CRS, b[0].CRS)
	}

	pairs := e.matcher.Match(a, b)

	result := &DiffResult{
		TotalA: len(a),
		TotalB: len(b),
	}

	for _, pair := range pairs {
		idxA, idxB := pair[0], pair[1]

		switch {
		case idxA == -1:
			// Feature only in B — added.
			fb := b[idxB]
			result.Changes = append(result.Changes, FeatureChange{
				Type:     Added,
				ID:       featureID(fb, "id"),
				FeatureB: &fb,
			})
			result.AddedN++

		case idxB == -1:
			// Feature only in A — removed.
			fa := a[idxA]
			result.Changes = append(result.Changes, FeatureChange{
				Type:     Removed,
				ID:       featureID(fa, "id"),
				FeatureA: &fa,
			})
			result.RemovedN++

		default:
			// Feature in both — compare.
			fa := a[idxA]
			fb := b[idxB]
			change := compareFeatures(&fa, &fb)
			result.Changes = append(result.Changes, change)

			switch change.Type {
			case Modified:
				result.ModifiedN++
			case Unchanged:
				result.UnchangedN++
			}
		}
	}

	return result
}

// compareFeatures compares a matched pair of features and returns the change record.
func compareFeatures(a, b *reader.Feature) FeatureChange {
	id := a.ID
	if id == "" {
		id = b.ID
	}

	geomChanged := !GeometriesEqual(a, b)
	attrChanges := CompareAttributes(a.Properties, b.Properties)
	centDist := CentroidDistance(a, b)

	changeType := Unchanged
	if geomChanged || len(attrChanges) > 0 {
		changeType = Modified
	}

	return FeatureChange{
		Type:             changeType,
		ID:               id,
		FeatureA:         a,
		FeatureB:         b,
		GeometryChanged:  geomChanged,
		AttributeChanges: attrChanges,
		CentroidDistance: centDist,
	}
}
