package diff

import (
	"testing"

	"github.com/MVidicek/terradiff/internal/reader"
)

func makeFeature(id string, lng, lat float64) reader.Feature {
	return reader.Feature{
		ID:           id,
		GeometryType: "Point",
		Centroid:     [2]float64{lng, lat},
		Properties:   map[string]interface{}{"id": id},
	}
}

func TestIDMatcher_ExactMatch(t *testing.T) {
	a := []reader.Feature{
		makeFeature("1", 15.97, 45.81),
		makeFeature("2", 15.98, 45.82),
		makeFeature("3", 15.99, 45.83),
	}
	b := []reader.Feature{
		makeFeature("1", 15.97, 45.81),
		makeFeature("2", 15.985, 45.825),
		makeFeature("3", 15.99, 45.83),
	}

	m := NewIDMatcher("id")
	pairs := m.Match(a, b)

	if len(pairs) != 3 {
		t.Fatalf("expected 3 pairs, got %d", len(pairs))
	}

	for _, p := range pairs {
		if p[0] == -1 || p[1] == -1 {
			t.Errorf("unexpected unmatched feature: %v", p)
		}
	}
}

func TestIDMatcher_AddedAndRemoved(t *testing.T) {
	a := []reader.Feature{
		makeFeature("1", 15.97, 45.81),
		makeFeature("2", 15.98, 45.82),
	}
	b := []reader.Feature{
		makeFeature("1", 15.97, 45.81),
		makeFeature("3", 15.99, 45.83),
	}

	m := NewIDMatcher("id")
	pairs := m.Match(a, b)

	var removed, added int
	for _, p := range pairs {
		if p[1] == -1 {
			removed++
		}
		if p[0] == -1 {
			added++
		}
	}

	if removed != 1 {
		t.Errorf("expected 1 removed, got %d", removed)
	}
	if added != 1 {
		t.Errorf("expected 1 added, got %d", added)
	}
}

func TestSpatialMatcher_NearbyFeatures(t *testing.T) {
	a := []reader.Feature{
		makeFeature("", 15.97, 45.81),
	}
	b := []reader.Feature{
		makeFeature("", 15.9701, 45.8101), // ~15m away
	}

	m := NewSpatialMatcher(50) // 50m threshold
	pairs := m.Match(a, b)

	if len(pairs) != 1 {
		t.Fatalf("expected 1 pair, got %d", len(pairs))
	}
	if pairs[0][0] != 0 || pairs[0][1] != 0 {
		t.Errorf("expected match [0,0], got %v", pairs[0])
	}
}

func TestSpatialMatcher_TooFar(t *testing.T) {
	a := []reader.Feature{
		makeFeature("", 15.97, 45.81),
	}
	b := []reader.Feature{
		makeFeature("", 16.00, 45.84), // ~4km away
	}

	m := NewSpatialMatcher(50) // 50m threshold
	pairs := m.Match(a, b)

	// Should have a removed and an added, not a match.
	var matched int
	for _, p := range pairs {
		if p[0] >= 0 && p[1] >= 0 {
			matched++
		}
	}
	if matched != 0 {
		t.Errorf("expected no matches, got %d", matched)
	}
}

func TestHybridMatcher_IDFirst(t *testing.T) {
	a := []reader.Feature{
		makeFeature("park-1", 15.97, 45.81),
		makeFeature("", 15.98, 45.82),
	}
	b := []reader.Feature{
		makeFeature("park-1", 15.975, 45.815),
		makeFeature("", 15.9801, 45.8201),
	}

	m := NewHybridMatcher("id", 100)
	pairs := m.Match(a, b)

	if len(pairs) != 2 {
		t.Fatalf("expected 2 pairs, got %d", len(pairs))
	}

	// Both should be matched.
	for _, p := range pairs {
		if p[0] == -1 || p[1] == -1 {
			t.Errorf("expected all matched, got unmatched: %v", p)
		}
	}
}
