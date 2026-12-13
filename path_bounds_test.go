package svg2image

import (
	"math"
	"testing"
)

func assertNear(t *testing.T, got,want float64) {
	t.Helper()
	if math.Abs(got-want)>1e-8 {t.Fatalf("got %.12f, want %.12f",got,want)}
}

func TestExactPathBoundsCubicBezierExtrema(t *testing.T) {
	b,err:=exactPathBounds("M0 0 C0 100 100 100 100 0")
	if err!=nil {t.Fatal(err)}
	assertNear(t,b.minX,0);assertNear(t,b.maxX,100)
	assertNear(t,b.minY,0);assertNear(t,b.maxY,75)
}

func TestExactPathBoundsQuadraticBezierExtrema(t *testing.T) {
	b,err:=exactPathBounds("M0 0 Q50 100 100 0")
	if err!=nil {t.Fatal(err)}
	assertNear(t,b.minX,0);assertNear(t,b.maxX,100)
	assertNear(t,b.minY,0);assertNear(t,b.maxY,50)
}

func TestExactPathBoundsSmoothAndRelativeBezierCommands(t *testing.T) {
	b,err:=exactPathBounds("M10 10 c0 40 40 40 40 0 s40 -40 40 0")
	if err!=nil {t.Fatal(err)}
	assertNear(t,b.minX,10);assertNear(t,b.maxX,90)
	assertNear(t,b.minY,-20);assertNear(t,b.maxY,40)
}

func TestExactPathBoundsRejectsMalformedBezier(t *testing.T) {
	if _,err:=exactPathBounds("M0 0 C1 2 3");err==nil {t.Fatal("expected malformed path error")}
}

// TestReflectPathControlPointAvoidsIntermediateOverflow verifies that smooth
// curve control reflection stays finite when doubling the current coordinate
// would overflow even though the reflected result is representable.
func TestReflectPathControlPointAvoidsIntermediateOverflow(t *testing.T) {
	const current = 1e308
	const previous = 5e307
	got := reflectPathControlPoint(
		pathPoint{x: current, y: -current},
		pathPoint{x: previous, y: -previous},
	)
	if got.x != 1.5e308 || got.y != -1.5e308 {
		t.Fatalf("reflectPathControlPoint() = %#v, want (1.5e308, -1.5e308)", got)
	}
	if !finitePathPoint(got) {
		t.Fatalf("reflectPathControlPoint() returned non-finite point: %#v", got)
	}
}

func TestExactArcBoundsHandlesLargeFiniteCoordinates(t *testing.T) {
	var bounds floatBounds
	err := exactArcBounds(&bounds,
		pathPoint{x: 0, y: 0},
		pathPoint{x: 1e200, y: 1e200},
		1e200, 1e200, 0, false, true)
	if err != nil {
		t.Fatalf("exactArcBounds rejected large finite geometry: %v", err)
	}
	if !bounds.valid {
		t.Fatal("exactArcBounds returned invalid bounds")
	}
	for _, value := range []float64{bounds.minX, bounds.minY, bounds.maxX, bounds.maxY} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			t.Fatalf("exactArcBounds returned non-finite bounds: %#v", bounds)
		}
	}
	if bounds.minX < -1e190 || bounds.minY < -1e190 ||
		bounds.maxX > 1e200+1e190 || bounds.maxY > 1e200+1e190 {
		t.Fatalf("unexpected bounds for large arc: %#v", bounds)
	}
}

func TestExactArcBoundsRejectsUnrepresentableNormalizedRadii(t *testing.T) {
	var bounds floatBounds
	err := exactArcBounds(&bounds,
		pathPoint{x: 0, y: 0},
		pathPoint{x: 1e308, y: 1e308},
		1e-308, 1e-308, 0, false, true)
	if err == nil {
		t.Fatal("expected an error for unrepresentable corrected arc radii")
	}
}

func TestArcToPointsHandlesLargeFiniteCoordinates(t *testing.T) {
	points, err := arcToPoints(
		pathPoint{x: 0, y: 0},
		pathPoint{x: 1e200, y: 1e200},
		1e200, 1e200, 0, false, true, 1e199, 16)
	if err != nil {
		t.Fatalf("arcToPoints rejected large finite geometry: %v", err)
	}
	if len(points) == 0 {
		t.Fatal("arcToPoints returned no points")
	}
	for _, point := range points {
		if !finitePathPoint(point) {
			t.Fatalf("arcToPoints returned non-finite point: %#v", point)
		}
	}
	if points[len(points)-1] != (pathPoint{x: 1e200, y: 1e200}) {
		t.Fatalf("arcToPoints endpoint = %#v, want requested endpoint", points[len(points)-1])
	}
}

func TestExactPathBoundsBezierExtremaAtLargeScales(t *testing.T) {
	const scale = 1e200
	for _, tc := range []struct {
		name string
		data string
		wantMinY float64
		wantMaxY float64
	}{
		{name: "quadratic", data: "M0 0 Q5e199 1e200 1e200 0", wantMinY: 0, wantMaxY: 5e199},
		{name: "cubic", data: "M0 0 C0 1e200 1e200 1e200 1e200 0", wantMinY: 0, wantMaxY: 7.5e199},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bounds, err := exactPathBounds(tc.data)
			if err != nil {
				t.Fatalf("exactPathBounds() error = %v", err)
			}
			if math.IsNaN(bounds.minY) || math.IsInf(bounds.minY, 0) ||
				math.IsNaN(bounds.maxY) || math.IsInf(bounds.maxY, 0) {
				t.Fatalf("non-finite Bezier bounds: %#v", bounds)
			}
			if math.Abs(bounds.maxY-tc.wantMaxY) > scale*1e-12 {
				t.Fatalf("maxY = %g, want approximately %g", bounds.maxY, tc.wantMaxY)
			}
		})
	}
}

func TestExactPathBoundsBezierExtremaNearFloat64Limit(t *testing.T) {
	const large = 1.7e308
	for _, data := range []string{
		"M0 0 Q8.5e307 1.7e308 1.7e308 0",
		"M0 0 C0 1.7e308 1.7e308 1.7e308 1.7e308 0",
	} {
		bounds, err := exactPathBounds(data)
		if err != nil {
			t.Fatalf("exactPathBounds(%q) error = %v", data, err)
		}
		if !bounds.valid || math.IsNaN(bounds.maxY) || math.IsInf(bounds.maxY, 0) {
			t.Fatalf("invalid extreme Bezier bounds for %q: %#v", data, bounds)
		}
		if bounds.maxY <= 0 || bounds.maxY > large {
			t.Fatalf("unexpected extreme Bezier maxY for %q: %g", data, bounds.maxY)
		}
	}
}
