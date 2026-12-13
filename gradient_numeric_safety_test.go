package svg2image

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestRadialGradientRayHitAtExtremeScales(t *testing.T) {
	for _, scale := range []float64{1e-200, 1, 1e200} {
		hit, ok := radialGradientRayHit(scale, 0, 0, 0, scale)
		if !ok {
			t.Fatalf("radialGradientRayHit(%g scale) rejected a valid intersection", scale)
		}
		if math.Abs(hit-1) > 1e-14 {
			t.Fatalf("radialGradientRayHit(%g scale) = %g, want 1", scale, hit)
		}
	}
}

func TestRadialGradientRayHitUsesStableQuadraticRoots(t *testing.T) {
	// The positive root is approximately 1; the direct subtraction
	// loses precision when b is large and positive.
	hit, ok := radialGradientRayHit(-1, 0, -1e8, 0, 1e8+1)
	if !ok {
		t.Fatal("radialGradientRayHit rejected a valid tangent-scale intersection")
	}
	if !finiteMatrixValue(hit) || math.Abs(hit-1) > 1e-6 {
		t.Fatalf("radialGradientRayHit returned invalid hit %g", hit)
	}
}

func TestRadialGradientRayHitRejectsNoIntersectionAndInvalidInputs(t *testing.T) {
	if hit, ok := radialGradientRayHit(1, 0, 0, 2, 1); ok {
		t.Fatalf("radialGradientRayHit returned %g for a ray with no intersection", hit)
	}
	if hit, ok := radialGradientRayHit(math.NaN(), 0, 0, 0, 1); ok {
		t.Fatalf("radialGradientRayHit returned %g for NaN input", hit)
	}
}


func TestZeroRadiusRadialGradientUsesLastStopColor(t *testing.T) {
	last := color.NRGBA{G: 200, A: 128}
	g := &svgGradient{
		kind: "radialGradient", units: "userSpaceOnUse", spread: "pad",
		cx: 4, cy: 5, fx: 4, fy: 5, r: 0,
		stops: []gradientStop{
			{offset: 0, col: color.NRGBA{R: 255, A: 255}},
			{offset: 1, col: last},
		},
	}
	// A zero-radius gradient is a solid final-stop paint and does not need
	// an invertible gradient transform.
	got := g.sample(10, -20, image.Rect(0, 0, 1, 1), matrix{})
	if got != last {
		t.Fatalf("zero-radius radial gradient = %#v, want final stop %#v", got, last)
	}
}

func TestNegativeRadiusRadialGradientRemainsInvalid(t *testing.T) {
	g := &svgGradient{
		kind: "radialGradient", units: "userSpaceOnUse", r: -1,
		stops: []gradientStop{{offset: 1, col: color.NRGBA{A: 255}}},
	}
	if got := g.sample(0, 0, image.Rect(0, 0, 1, 1), identity()); got != nil {
		t.Fatalf("negative-radius radial gradient = %#v, want nil", got)
	}
}
