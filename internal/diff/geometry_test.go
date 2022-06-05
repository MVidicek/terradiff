package diff

import (
	"math"
	"testing"

	"github.com/MVidicek/terradiff/internal/reader"
)

func TestHaversineDistance_SamePoint(t *testing.T) {
	d := HaversineDistance(15.9819, 45.8150, 15.9819, 45.8150)
	if d != 0 {
		t.Errorf("expected 0, got %f", d)
	}
}

func TestHaversineDistance_KnownDistance(t *testing.T) {
	// Zagreb (45.815, 15.9819) to Split (43.5081, 16.4402)
	// Expected distance approximately 257 km.
	d := HaversineDistance(15.9819, 45.8150, 16.4402, 43.5081)
	kmDist := d / 1000.0
	if kmDist < 250 || kmDist > 265 {
		t.Errorf("expected ~257 km, got %.1f km", kmDist)
	}
}

func TestHaversineDistance_Antipodes(t *testing.T) {
	// Two points on opposite sides of the globe.
	d := HaversineDistance(0, 0, 180, 0)
	halfCirc := math.Pi * earthRadiusMeters
	if math.Abs(d-halfCirc) > 1 {
		t.Errorf("expected ~%.0f m, got %.0f m", halfCirc, d)
	}
}

func TestBBoxOverlap_NoOverlap(t *testing.T) {
	a := [4]float64{0, 0, 1, 1}
	b := [4]float64{2, 2, 3, 3}
	iou := BBoxOverlap(a, b)
	if iou != 0 {
		t.Errorf("expected 0, got %f", iou)
	}
}

func TestBBoxOverlap_FullOverlap(t *testing.T) {
	a := [4]float64{0, 0, 2, 2}
	b := [4]float64{0, 0, 2, 2}
	iou := BBoxOverlap(a, b)
	if math.Abs(iou-1.0) > 1e-9 {
		t.Errorf("expected 1.0, got %f", iou)
	}
}

func TestBBoxOverlap_PartialOverlap(t *testing.T) {
	a := [4]float64{0, 0, 2, 2}
	b := [4]float64{1, 1, 3, 3}
	iou := BBoxOverlap(a, b)
	// Intersection: [1,1,2,2] = 1 sq unit
	// Union: 4 + 4 - 1 = 7 sq units
	expected := 1.0 / 7.0
	if math.Abs(iou-expected) > 1e-9 {
		t.Errorf("expected %f, got %f", expected, iou)
	}
}

func TestBBoxAreaSqMeters(t *testing.T) {
	// A small box near Zagreb.
	bbox := [4]float64{15.97, 45.81, 15.99, 45.83}
	area := BBoxAreaSqMeters(bbox)
	if area <= 0 {
		t.Error("expected positive area")
	}
	// Roughly 1.5 km x 2.2 km = ~3.3 km^2 = ~3,300,000 m^2
	sqKm := area / 1e6
	if sqKm < 2 || sqKm > 5 {
		t.Errorf("expected ~3.3 km^2, got %.1f km^2", sqKm)
	}
}

func TestGeometriesEqual_SameBBox(t *testing.T) {
	a := &reader.Feature{
		GeometryType: "Polygon",
		BBox:         [4]float64{15.97, 45.81, 15.99, 45.83},
	}
	b := &reader.Feature{
		GeometryType: "Polygon",
		BBox:         [4]float64{15.97, 45.81, 15.99, 45.83},
	}
	if !GeometriesEqual(a, b) {
		t.Error("expected geometries to be equal")
	}
}

func TestGeometriesEqual_DifferentType(t *testing.T) {
	a := &reader.Feature{
		GeometryType: "Polygon",
		BBox:         [4]float64{15.97, 45.81, 15.99, 45.83},
	}
	b := &reader.Feature{
		GeometryType: "Point",
		BBox:         [4]float64{15.97, 45.81, 15.99, 45.83},
	}
	if GeometriesEqual(a, b) {
		t.Error("expected geometries to differ (different types)")
	}
}

func TestGeometriesEqual_DifferentBBox(t *testing.T) {
	a := &reader.Feature{
		GeometryType: "Polygon",
		BBox:         [4]float64{15.97, 45.81, 15.99, 45.83},
	}
	b := &reader.Feature{
		GeometryType: "Polygon",
		BBox:         [4]float64{15.97, 45.81, 16.00, 45.84},
	}
	if GeometriesEqual(a, b) {
		t.Error("expected geometries to differ (different bbox)")
	}
}

func TestCRSMismatch(t *testing.T) {
	a := &reader.Feature{CRS: "EPSG:4326"}
	b := &reader.Feature{CRS: "EPSG:3857"}
	if !CRSMismatch(a, b) {
		t.Error("expected CRS mismatch")
	}
}

func TestCRSMismatch_Same(t *testing.T) {
	a := &reader.Feature{CRS: "EPSG:4326"}
	b := &reader.Feature{CRS: "EPSG:4326"}
	if CRSMismatch(a, b) {
		t.Error("expected no CRS mismatch")
	}
}
