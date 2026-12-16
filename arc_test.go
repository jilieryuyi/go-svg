package svg2image

import (
	"errors"
	"math"
	"testing"
)

func TestExactPathBoundsEllipticalArcSemicircle(t *testing.T) {
	b, err := exactPathBounds("M0 0 A10 10 0 0 1 20 0")
	if err != nil { t.Fatal(err) }
	assertNear(t, b.minX, 0); assertNear(t, b.maxX, 20)
	assertNear(t, b.minY, -10); assertNear(t, b.maxY, 0)
}

func TestExactPathBoundsRotatedEllipticalArc(t *testing.T) {
	b, err := exactPathBounds("M-5 0 A10 5 90 0 1 5 0")
	if err != nil { t.Fatal(err) }
	assertNear(t, b.minX, -5); assertNear(t, b.maxX, 5)
	assertNear(t, b.minY, -10); assertNear(t, b.maxY, 0)
}

func TestExactPathBoundsArcRadiusCorrection(t *testing.T) {
	b, err := exactPathBounds("M0 0 A5 5 0 0 1 20 0")
	if err != nil { t.Fatal(err) }
	assertNear(t, b.minX, 0); assertNear(t, b.maxX, 20)
	assertNear(t, b.minY, -10); assertNear(t, b.maxY, 0)
}

func TestCubicExtremaRootEquation(t *testing.T) {
	var b floatBounds
	addCubicExtremaBounds(&b, pathPoint{0, 0}, pathPoint{0, 100}, pathPoint{100, 100}, pathPoint{100, 0})
	if math.Abs(b.maxY-75) > 1e-8 { t.Fatalf("cubic maximum should be 75, got %v", b.maxY) }
}

func TestArcRotationNormalizesLargeFiniteDegrees(t *testing.T) {
	for _, rotation := range []string{"1e308", "-1e308"} {
		data := "M0 0 A10 5 " + rotation + " 0 1 20 10"
		paths, err := parsePath(data)
		if err != nil { t.Fatalf("parsePath(%q): %v", data, err) }
		if len(paths) != 1 || len(paths[0].points) < 2 {
			t.Fatalf("parsePath(%q) returned unexpected geometry: %#v", data, paths)
		}
		for i, point := range paths[0].points {
			if !finitePathPoint(point) { t.Fatalf("parsePath(%q) produced non-finite point %d: %#v", data, i, point) }
		}
		bounds, err := exactPathBounds(data)
		if err != nil { t.Fatalf("exactPathBounds(%q): %v", data, err) }
		if !bounds.valid { t.Fatalf("exactPathBounds(%q) returned invalid bounds: %#v", data, bounds) }
		for _, value := range []float64{bounds.minX, bounds.minY, bounds.maxX, bounds.maxY} {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				t.Fatalf("exactPathBounds(%q) produced non-finite bounds: %#v", data, bounds)
			}
		}
	}
}

func TestExactArcBoundsRotatedEllipseUsesCorrectYExtremum(t *testing.T) {
	const ( rx = 10.0; ry = 5.0; phi = math.Pi / 6 )
	start := pathPoint{x: rx * math.Cos(phi), y: rx * math.Sin(phi)}
	end := pathPoint{x: -start.x, y: -start.y}
	var bounds floatBounds
	if err := exactArcBounds(&bounds, start, end, rx, ry, 30, false, true); err != nil {
		t.Fatalf("exactArcBounds: %v", err)
	}
	// For y(theta)=rx*sin(phi)*cos(theta)+ry*cos(phi)*sin(theta),
	// the positive extremum is the Euclidean norm of these coefficients.
	wantMaxY := math.Hypot(rx*math.Sin(phi), ry*math.Cos(phi))
	if math.Abs(bounds.maxY-wantMaxY) > 1e-9 {
		t.Fatalf("rotated arc maxY = %.12f, want %.12f (bounds %#v)", bounds.maxY, wantMaxY, bounds)
	}
}

func TestArcToPointsRejectsExceedingRemainingPointBudget(t *testing.T) {
	_, err := arcToPoints(pathPoint{0, 0}, pathPoint{20, 0}, 10, 10, 0, false, true, 0.25, 1)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("arcToPoints error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestArcToPointsChecksBudgetForDegenerateArc(t *testing.T) {
	_, err := arcToPoints(pathPoint{0, 0}, pathPoint{10, 0}, 0, 10, 0, false, true, 0.25, 0)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("arcToPoints error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestArcToPointsSameEndpointNeedsNoAdditionalPoints(t *testing.T) {
	points, err := arcToPoints(pathPoint{2, 3}, pathPoint{2, 3}, 10, 10, 0, false, true, 0.25, 0)
	if err != nil { t.Fatalf("arcToPoints returned error: %v", err) }
	if len(points) != 0 { t.Fatalf("arc point count = %d, want 0", len(points)) }
}
