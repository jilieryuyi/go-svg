package svg2image

import (
	"math"
	"testing"
)

func TestCorrectArcRadiiHandlesOverflowingScaleFactor(t *testing.T) {
	const tiny = 2e-321
	rx, ry, err := correctArcRadii(1, 0, tiny, tiny)
	if err != nil {
		t.Fatalf("correctArcRadii rejected representable corrected radii: %v", err)
	}
	if math.Abs(rx-1) > 1e-12 || math.Abs(ry-1) > 1e-12 {
		t.Fatalf("corrected radii = (%g, %g), want approximately (1, 1)", rx, ry)
	}
}

func TestTinySVGArcRadiiAreCorrectedForRenderingAndBounds(t *testing.T) {
	const data = "M0 0 A1e-320 1e-320 0 0 1 10 0"
	paths, err := parsePath(data)
	if err != nil {
		t.Fatalf("parsePath rejected SVG radii that should be corrected: %v", err)
	}
	if len(paths) != 1 || len(paths[0].points) < 2 {
		t.Fatalf("unexpected arc geometry: %#v", paths)
	}
	if got := paths[0].points[len(paths[0].points)-1]; got != (pathPoint{10, 0}) {
		t.Fatalf("arc endpoint = %#v, want (10, 0)", got)
	}

	bounds, err := exactPathBounds(data)
	if err != nil {
		t.Fatalf("exactPathBounds rejected SVG radii that should be corrected: %v", err)
	}
	if !bounds.valid || bounds.minX > 0 || bounds.maxX < 10 ||
		math.Max(math.Abs(bounds.minY), math.Abs(bounds.maxY)) < 4.9 {
		t.Fatalf("unexpected corrected semicircle bounds: %#v", bounds)
	}
	for i, point := range paths[0].points {
		if point.x < bounds.minX-1e-9 || point.x > bounds.maxX+1e-9 ||
			point.y < bounds.minY-1e-9 || point.y > bounds.maxY+1e-9 {
			t.Fatalf("rendered arc point %d %#v escaped analytic bounds %#v", i, point, bounds)
		}
	}
}


func TestSmallestSubnormalArcRadiiSurviveNormalization(t *testing.T) {
	const data = "M0 0 A4.9406564584124654e-324 4.9406564584124654e-324 0 0 1 10 0"
	paths, err := parsePath(data)
	if err != nil {
		t.Fatalf("parsePath rejected representable corrected arc: %v", err)
	}
	if len(paths) != 1 || len(paths[0].points) < 2 {
		t.Fatalf("unexpected arc geometry: %#v", paths)
	}
	if got := paths[0].points[len(paths[0].points)-1]; got != (pathPoint{10, 0}) {
		t.Fatalf("arc endpoint = %#v, want (10, 0)", got)
	}

	bounds, err := exactPathBounds(data)
	if err != nil {
		t.Fatalf("exactPathBounds rejected representable corrected arc: %v", err)
	}
	if !bounds.valid || math.Abs(bounds.minY) > 1e-8 || math.Abs(bounds.maxY-5) > 1e-8 {
		t.Fatalf("unexpected subnormal-radius arc bounds: %#v", bounds)
	}
}

func TestCorrectArcRadiiPreservesHighlyAsymmetricSubnormalInput(t *testing.T) {
	tiny := math.SmallestNonzeroFloat64
	rx, ry, err := correctArcRadii(5, 2, tiny, 1e-300)
	if err != nil {
		t.Fatalf("correctArcRadii rejected representable corrected radii: %v", err)
	}
	if !finitePositive(rx) || !finitePositive(ry) {
		t.Fatalf("corrected radii are not finite and positive: (%g, %g)", rx, ry)
	}
	lambda := math.Hypot(5/rx, 2/ry)
	if math.IsNaN(lambda) || math.IsInf(lambda, 0) || math.Abs(lambda-1) > 1e-12 {
		t.Fatalf("corrected radii do not satisfy endpoint constraint: lambda=%g, radii=(%g, %g)", lambda, rx, ry)
	}
}
