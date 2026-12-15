package svg2image

import (
	"image"
	"image/color"
	"testing"
)

// markerPatternPhaseFixture creates a four-pixel tile with an opaque first
// half and a transparent second half. The exact sample positions below are
// selected away from pixel boundaries so a phase shift cannot pass by chance.
func markerPatternPhaseFixture(units string) *svgPattern {
	tile := image.NewRGBA(image.Rect(0, 0, 4, 1))
	tile.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	tile.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})
	width, scaleX := 2.0, 2.0
	if units == "objectBoundingBox" {
		width, scaleX = .5, 8
	}
	return &svgPattern{
		x: 0, y: 0, width: width, height: 1,
		scaleX: scaleX, scaleY: 1,
		units: units, transform: matrix{a: 1, d: 1}, opacity: 1,
		tile: tile,
	}
}

func assertMarkerPatternPhaseColor(t *testing.T, got color.Color, wantPaint bool, label string) {
	t.Helper()
	if got == nil {
		if wantPaint {
			t.Fatalf("%s: got nil paint, want opaque red tile band", label)
		}
		return
	}
	r, g, b, a := got.RGBA()
	if wantPaint {
		if r < 0xf000 || g != 0 || b != 0 || a < 0xf000 {
			t.Fatalf("%s: got RGBA16(%d,%d,%d,%d), want opaque red tile band", label, r, g, b, a)
		}
		return
	}
	if a != 0 {
		t.Fatalf("%s: got alpha %d, want transparent tile gap", label, a)
	}
}

func TestUserSpaceMarkerPatternPhaseSurvivesComposedAffineTransforms(t *testing.T) {
	pattern := markerPatternPhaseFixture("userSpaceOnUse")
	// A rotated/sheared, non-uniform affine transform composed with a
	// non-commuting Pattern transform exercises inverse mapping and phase.
	host := matrix{a: 0, b: 2, c: -3, d: .25, e: 17, f: -9}
	pattern.transform = matrix{a: 1, b: .5, c: .25, d: 1, e: .125, f: -.25}
	base := host.mul(pattern.transform)

	for _, sample := range []struct {
		name string
		x    float64
		paint bool
	}{
		{name: "painted band", x: .25, paint: true},
		{name: "transparent gap", x: 1.75, paint: false},
	} {
		x, y := base.point(sample.x, .5)
		got := pattern.sampleWithBounds(x, y, floatBounds{}, host)
		assertMarkerPatternPhaseColor(t, got, sample.paint, sample.name)
	}
}

func TestObjectBoundingBoxMarkerPatternPhaseSurvivesComposedAffineTransforms(t *testing.T) {
	pattern := markerPatternPhaseFixture("objectBoundingBox")
	bounds := floatBounds{minX: 10, minY: 20, maxX: 14, maxY: 22, valid: true}
	host := matrix{a: 0, b: 2, c: -3, d: .25, e: 17, f: -9}
	pattern.transform = matrix{a: 1, b: .5, c: .25, d: 1, e: .125, f: -.25}
	bbox := matrix{a: bounds.width(), d: bounds.height(), e: bounds.minX, f: bounds.minY}
	base := host.mul(bbox).mul(pattern.transform)

	for _, sample := range []struct {
		name string
		x    float64
		paint bool
	}{
		{name: "painted band", x: .125, paint: true},
		{name: "transparent gap", x: .375, paint: false},
	} {
		x, y := base.point(sample.x, .5)
		got := pattern.sampleWithBounds(x, y, bounds, host)
		assertMarkerPatternPhaseColor(t, got, sample.paint, sample.name)
	}
}
