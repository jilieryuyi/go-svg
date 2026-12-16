package svg2image

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"testing"
)

// Consolidated from path_bounds_test.go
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

func TestExactPathBoundsPreservesTinyBezierExtrema(t *testing.T) {
	quadratic, ok := func() (floatBounds, bool) {
		var bounds floatBounds
		ok := addQuadraticExtremaBounds(&bounds,
			pathPoint{x: 0, y: 0},
			pathPoint{x: 5e-301, y: 1e-300},
			pathPoint{x: 1e-300, y: 0})
		return bounds, ok
	}()
	if !ok {
		t.Fatal("quadratic extrema calculation failed for tiny finite coordinates")
	}
	if math.Abs(quadratic.maxY-5e-301) > 1e-315 {
		t.Fatalf("tiny quadratic maxY = %g, want approximately 5e-301", quadratic.maxY)
	}

	var cubic floatBounds
	if !addCubicExtremaBounds(&cubic,
		pathPoint{x: 0, y: 0},
		pathPoint{x: 0, y: 1e-300},
		pathPoint{x: 1e-300, y: 1e-300},
		pathPoint{x: 1e-300, y: 0}) {
		t.Fatal("cubic extrema calculation failed for tiny finite coordinates")
	}
	if math.Abs(cubic.maxY-7.5e-301) > 1e-315 {
		t.Fatalf("tiny cubic maxY = %g, want approximately 7.5e-301", cubic.maxY)
	}
}

func TestCubicExtremaBoundsContainSampledCurve(t *testing.T) {
	cases := []struct {
		name string
		p0, p1, p2, p3 pathPoint
	}{
		{name: "two extrema", p0: pathPoint{x: 0, y: 0}, p1: pathPoint{x: 100, y: 200}, p2: pathPoint{x: -100, y: 200}, p3: pathPoint{x: 0, y: 0}},
		{name: "overshoot", p0: pathPoint{x: -10, y: 5}, p1: pathPoint{x: 100, y: -200}, p2: pathPoint{x: -100, y: 300}, p3: pathPoint{x: 20, y: -5}},
		{name: "near linear", p0: pathPoint{x: 0, y: 0}, p1: pathPoint{x: 1, y: 1}, p2: pathPoint{x: 2, y: 2 + 1e-12}, p3: pathPoint{x: 3, y: 3}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var bounds floatBounds
			if !addCubicExtremaBounds(&bounds, tc.p0, tc.p1, tc.p2, tc.p3) {
				t.Fatal("addCubicExtremaBounds returned false")
			}
			for i := 0; i <= 1000; i++ {
				t := float64(i) / 1000
				u := 1 - t
				point := pathPoint{
					x: u*u*u*tc.p0.x + 3*u*u*t*tc.p1.x + 3*u*t*t*tc.p2.x + t*t*t*tc.p3.x,
					y: u*u*u*tc.p0.y + 3*u*u*t*tc.p1.y + 3*u*t*t*tc.p2.y + t*t*t*tc.p3.y,
				}
				if point.x < bounds.minX-1e-9 || point.x > bounds.maxX+1e-9 ||
					point.y < bounds.minY-1e-9 || point.y > bounds.maxY+1e-9 {
					t.Fatalf("sample at t=%g outside analytic bounds: point=%#v bounds=%#v", t, point, bounds)
				}
			}
		})
	}
}


// TestQuadraticExtremaBoundsContainSampledCurve verifies that the analytic
// quadratic bounds enclose points evaluated directly from the Bernstein form.
func TestQuadraticExtremaBoundsContainSampledCurve(t *testing.T) {
	cases := []struct {
		name string
		p0, p1, p2 pathPoint
	}{
		{name: "single y extremum", p0: pathPoint{0, 0}, p1: pathPoint{50, 100}, p2: pathPoint{100, 0}},
		{name: "negative overshoot", p0: pathPoint{-10, 5}, p1: pathPoint{100, -200}, p2: pathPoint{20, -5}},
		{name: "reversed direction", p0: pathPoint{100, 30}, p1: pathPoint{-50, -90}, p2: pathPoint{0, 10}},
		{name: "near linear", p0: pathPoint{0, 0}, p1: pathPoint{1, 1}, p2: pathPoint{2, 2 + 1e-12}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var bounds floatBounds
			if !addQuadraticExtremaBounds(&bounds, tc.p0, tc.p1, tc.p2) {
				t.Fatal("addQuadraticExtremaBounds returned false")
			}
			for i := 0; i <= 1000; i++ {
				u := 1 - float64(i)/1000
				v := 1 - u
				point := pathPoint{
					x: u*u*tc.p0.x + 2*u*v*tc.p1.x + v*v*tc.p2.x,
					y: u*u*tc.p0.y + 2*u*v*tc.p1.y + v*v*tc.p2.y,
				}
				if point.x < bounds.minX-1e-9 || point.x > bounds.maxX+1e-9 ||
					point.y < bounds.minY-1e-9 || point.y > bounds.maxY+1e-9 {
					t.Fatalf("sample at t=%g outside analytic bounds: point=%#v bounds=%#v", float64(i)/1000, point, bounds)
				}
			}
		})
	}
}


// TestExactPathBoundsAcrossClosedAndIndependentSubpaths verifies that closing
// a contour and beginning a new contour do not leak geometry between bounds.
func TestExactPathBoundsAcrossClosedAndIndependentSubpaths(t *testing.T) {
	bounds, err := exactPathBounds("M0 0 L20 0 L20 10 Z M100 100 L120 100 L120 110 Z")
	if err != nil {
		t.Fatalf("exactPathBounds() error = %v", err)
	}
	if !bounds.valid {
		t.Fatal("exactPathBounds() returned invalid bounds")
	}
	assertNear(t, bounds.minX, 0)
	assertNear(t, bounds.minY, 0)
	assertNear(t, bounds.maxX, 120)
	assertNear(t, bounds.maxY, 110)
}

// TestExactPathBoundsAfterCloseUsesRestoredCurrentPoint checks that commands
// following close-path are bounded from the restored subpath origin.
func TestExactPathBoundsAfterCloseUsesRestoredCurrentPoint(t *testing.T) {
	bounds, err := exactPathBounds("M10 10 L30 10 L30 30 Z l-5 0")
	if err != nil {
		t.Fatalf("exactPathBounds() error = %v", err)
	}
	if !bounds.valid {
		t.Fatal("exactPathBounds() returned invalid bounds")
	}
	assertNear(t, bounds.minX, 5)
	assertNear(t, bounds.minY, 10)
	assertNear(t, bounds.maxX, 30)
	assertNear(t, bounds.maxY, 30)
}

// TestExactPathBoundsKeepsDisconnectedSubpathExtrema checks that a distant
// move and its following segment both contribute to the aggregate bounds.
func TestExactPathBoundsKeepsDisconnectedSubpathExtrema(t *testing.T) {
	bounds, err := exactPathBounds("M-50 5 L-40 15 M200 -100 L220 -80")
	if err != nil {
		t.Fatalf("exactPathBounds() error = %v", err)
	}
	assertNear(t, bounds.minX, -50)
	assertNear(t, bounds.minY, -100)
	assertNear(t, bounds.maxX, 220)
	assertNear(t, bounds.maxY, 15)
}


// TestExactArcBoundsContainFlattenedArcsAcrossFlags checks that analytic arc
// extrema enclose the renderer's independently flattened arc for every
// large-arc/sweep combination and for rotated ellipses.
func TestExactArcBoundsContainFlattenedArcsAcrossFlags(t *testing.T) {
	cases := []struct {
		name string
		start, end pathPoint
		rx, ry, rotation float64
	}{
		{name: "unrotated ellipse", start: pathPoint{-7, 3}, end: pathPoint{31, 19}, rx: 28, ry: 13, rotation: 0},
		{name: "rotated ellipse", start: pathPoint{4, -9}, end: pathPoint{38, 17}, rx: 30, ry: 12, rotation: 37},
		{name: "negative rotation", start: pathPoint{-25, 11}, end: pathPoint{8, -16}, rx: 24, ry: 19, rotation: -123},
		{name: "large coordinate offset", start: pathPoint{1e9, -1e9}, end: pathPoint{1e9 + 40, -1e9 + 20}, rx: 35, ry: 18, rotation: 71},
	}
	for _, tc := range cases {
		for _, largeArc := range []bool{false, true} {
			for _, sweep := range []bool{false, true} {
				name := tc.name
				if largeArc { name += "/large" } else { name += "/small" }
				if sweep { name += "/sweep" } else { name += "/reverse" }
				t.Run(name, func(t *testing.T) {
					var bounds floatBounds
					if err := exactArcBounds(&bounds, tc.start, tc.end, tc.rx, tc.ry, tc.rotation, largeArc, sweep); err != nil {
						t.Fatalf("exactArcBounds() error = %v", err)
					}
					points, err := arcToPoints(tc.start, tc.end, tc.rx, tc.ry, tc.rotation, largeArc, sweep, 1e-4, 1<<16)
					if err != nil {
						t.Fatalf("arcToPoints() error = %v", err)
					}
					if !bounds.valid || len(points) == 0 {
						t.Fatalf("invalid bounds or empty flattened arc: bounds=%#v points=%d", bounds, len(points))
					}
					scale := math.Max(1, math.Max(math.Abs(tc.start.x), math.Max(math.Abs(tc.start.y), math.Max(math.Abs(tc.end.x), math.Abs(tc.end.y)))))
					margin := scale*2e-12 + 1e-8
					for i, p := range points {
						if p.x < bounds.minX-margin || p.x > bounds.maxX+margin ||
							p.y < bounds.minY-margin || p.y > bounds.maxY+margin {
							t.Fatalf("arc point %d %#v outside exact bounds %#v (margin %g)", i, p, bounds, margin)
						}
					}
				})
			}
		}
	}
}

// TestExactArcBoundsDegenerateCases confirms zero-radius and coincident-endpoint
// SVG arcs contribute only their actual endpoint geometry.
func TestExactArcBoundsDegenerateCases(t *testing.T) {
	for _, tc := range []struct {
		name string
		start, end pathPoint
		rx, ry float64
	}{
		{name: "zero x radius", start: pathPoint{2, 3}, end: pathPoint{12, 13}, rx: 0, ry: 8},
		{name: "zero y radius", start: pathPoint{2, 3}, end: pathPoint{12, 13}, rx: 8, ry: 0},
		{name: "same endpoint", start: pathPoint{2, 3}, end: pathPoint{2, 3}, rx: 8, ry: 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var bounds floatBounds
			if err := exactArcBounds(&bounds, tc.start, tc.end, tc.rx, tc.ry, 45, true, true); err != nil {
				t.Fatalf("exactArcBounds() error = %v", err)
			}
			if !bounds.valid {
				t.Fatal("exactArcBounds() returned invalid bounds")
			}
			assertNear(t, bounds.minX, math.Min(tc.start.x, tc.end.x))
			assertNear(t, bounds.minY, math.Min(tc.start.y, tc.end.y))
			assertNear(t, bounds.maxX, math.Max(tc.start.x, tc.end.x))
			assertNear(t, bounds.maxY, math.Max(tc.start.y, tc.end.y))
		})
	}
}

// Consolidated from path_parser_errors_test.go
func TestTokenizePathBoundsMalformedNumberDiagnostics(t *testing.T) {
	for _, input := range []string{
		strings.Repeat("9", 4096),
		strings.Repeat("7", 4096) + "e+",
	} {
		_, err := tokenizePath(input)
		if err == nil {
			t.Fatal("tokenizePath unexpectedly accepted malformed or out-of-range number")
		}
		if got := err.Error(); len(got) > 128 || !strings.Contains(got, "...") {
			t.Fatalf("diagnostic is not bounded: length=%d, error=%q", len(got), got)
		}
	}
}

// Consolidated from path_bounds_control_safety_test.go
func TestExactPathBoundsRejectsNonFiniteRelativeBezierControls(t *testing.T) {
	for _, data := range []string{
		"M1.7e308 0 c1.7e308 0 -1.7e308 0 -1.7e308 0",
		"M1.7e308 0 q1.7e308 1 -1.7e308 0",
	} {
		t.Run(data, func(t *testing.T) {
			if _, err := parsePath(data); err == nil {
				t.Fatal("parsePath unexpectedly accepted overflowing Bezier control point")
			}
			if _, err := exactPathBounds(data); err == nil {
				t.Fatal("exactPathBounds unexpectedly accepted overflowing Bezier control point")
			}
		})
	}
}

// Consolidated from path_bounds_smooth_arc_safety_test.go
func TestExactPathBoundsRejectsUnstableSmoothCubicExtrema(t *testing.T) {
	const data = "M0 0 C0 0 1e307 0 8e307 0 S-1.5e308 0 0 0"
	if _, err := exactPathBounds(data); err == nil {
		t.Fatal("expected smooth cubic extrema overflow to be rejected")
	}
}

func TestExactArcBoundsRejectsOverflowingIntermediateProducts(t *testing.T) {
	var bounds floatBounds
	if err := exactArcBounds(&bounds, pathPoint{0, 0}, pathPoint{10, 10}, 1e308, 1e308, 0, false, true); err == nil {
		t.Fatal("expected overflowing arc intermediate products to be rejected")
	}
}

// Consolidated from path_bounds_numeric_test.go
func TestExactPathBoundsRejectsArcOverflow(t *testing.T) {
 _,err:=exactPathBounds("M0 0 A1e308 1e308 0 0 1 10 10")
 if err==nil { t.Fatal("expected overflowing arc bounds to be rejected") }
}

func TestExactPathBoundsRejectsRelativeCoordinateOverflow(t *testing.T) {
 _,err:=exactPathBounds("M1e308 0 l1e308 0")
 if err==nil { t.Fatal("expected overflowing relative coordinate to be rejected") }
}

func TestExactPathBoundsRejectsNonFiniteArcRotation(t *testing.T) {
 _,err:=exactPathBounds("M0 0 A10 10 1e308 0 1 20 0")
 if err==nil { t.Fatal("expected invalid arc rotation to be rejected") }
}

// Consolidated from path_bounds_extrema_safety_test.go
func TestExactPathBoundsRejectsOverflowingBezierExtremaArithmetic(t *testing.T) {
	for _, data := range []string{
		"M0 0 C1.7e308 1.7e308 1.7e308 1.7e308 0 0",
		"M0 0 Q1.7e308 1.7e308 0 0",
	} {
		t.Run(data, func(t *testing.T) {
			if _, err := exactPathBounds(data); err == nil {
				t.Fatal("exactPathBounds unexpectedly accepted unstable extrema arithmetic")
			}
		})
	}
}

func TestExactPathBoundsStillComputesOrdinaryBezierExtrema(t *testing.T) {
	for _, data := range []string{
		"M0 0 C0 100 100 100 100 0",
		"M0 0 Q50 100 100 0",
		"M10 10 c0 40 40 40 40 0 s40 -40 40 0",
	} {
		if _, err := exactPathBounds(data); err != nil {
			t.Fatalf("exactPathBounds(%q) returned error: %v", data, err)
		}
	}
}

// Consolidated from path_bounds_bench_test.go
// BenchmarkExactPathBoundsManyLineSegments tracks allocations in the
// analytic bounds walker for paths with many repeated line commands.
func BenchmarkExactPathBoundsManyLineSegments(b *testing.B) {
	data := "M0 0 " + strings.Repeat("L1 1 ", 4096)
	b.ReportAllocs()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := exactPathBounds(data); err != nil {
			b.Fatal(err)
		}
	}
}

func TestExactPathBoundsManyLineSegments(t *testing.T) {
	data := "M0 0 " + strings.Repeat("L1 1 ", 4096)
	got, err := exactPathBounds(data)
	if err != nil {
		t.Fatalf("exactPathBounds: %v", err)
	}
	if !got.valid || got.minX != 0 || got.minY != 0 || got.maxX != 1 || got.maxY != 1 {
		t.Fatalf("unexpected bounds: %#v", got)
	}
}

// Consolidated from path_flatten_budget_test.go
func TestFlattenCubicEnforcesPointBudgetDuringRecursion(t *testing.T) {
 out:=[]pathPoint{{0,0}}
 err:=flattenCubic(&out,pathPoint{0,0},pathPoint{0,100},pathPoint{100,-100},pathPoint{100,0},0.000001,0,2)
 if !errors.Is(err,ErrDocumentTooComplex) { t.Fatalf("flattenCubic error = %v, want ErrDocumentTooComplex",err) }
 if len(out)>2 { t.Fatalf("point count = %d, budget = 2",len(out)) }
}

func TestFlattenQuadraticEnforcesPointBudgetDuringRecursion(t *testing.T) {
 out:=[]pathPoint{{0,0}}
 err:=flattenQuadratic(&out,pathPoint{0,0},pathPoint{50,100},pathPoint{100,0},0.000001,0,2)
 if !errors.Is(err,ErrDocumentTooComplex) { t.Fatalf("flattenQuadratic error = %v, want ErrDocumentTooComplex",err) }
 if len(out)>2 { t.Fatalf("point count = %d, budget = 2",len(out)) }
}

// Consolidated from path_limits_test.go
func TestTokenizePathRejectsExcessiveTokens(t *testing.T) {
	input := strings.Repeat("1 ", maxSVGPathTokens+1)
	_, err := tokenizePath(input)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("tokenizePath error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestParsePathRejectsExcessiveFlattenedPoints(t *testing.T) {
	input := "M0 0" + strings.Repeat(" L1 1", maxSVGPathPoints+1)
	_, err := parsePath(input)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("parsePath error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestTokenizePathWhitespaceDoesNotReserveByInputLength(t *testing.T) {
	input := strings.Repeat(" ", 1<<20)
	tokens, err := tokenizePath(input)
	if err != nil { t.Fatalf("tokenizePath returned error: %v", err) }
	if len(tokens) != 0 { t.Fatalf("token count = %d, want 0", len(tokens)) }
}

// Consolidated from path_arc_angle_precision_test.go
func TestNearlyCollinearArcVectorsRemainFiniteAndBounded(t *testing.T) {
	cases := []struct {
		name string
		start, end pathPoint
		rx, ry, rotation float64
	}{
		{
			name: "tiny vertical separation",
			start: pathPoint{0, 0}, end: pathPoint{20, 1e-12},
			rx: 10.0000001, ry: 10, rotation: 0,
		},
		{
			name: "large coordinates with shallow chord",
			start: pathPoint{-1e8, 3}, end: pathPoint{1e8, 3.000001},
			rx: 1e8, ry: 1e8, rotation: 17,
		},
		{
			name: "almost tangent eccentric ellipse",
			start: pathPoint{0, 0}, end: pathPoint{2e6, 1e-5},
			rx: 1e6, ry: 1e-2, rotation: 0.0001,
		},
	}

	for _, tc := range cases {
		for _, largeArc := range []bool{false, true} {
			for _, sweep := range []bool{false, true} {
				t.Run(tc.name, func(t *testing.T) {
					points, err := arcToPoints(tc.start, tc.end, tc.rx, tc.ry,
						tc.rotation, largeArc, sweep, 0.1, maxSVGPathPoints)
					if err != nil {
						t.Fatalf("arcToPoints: %v", err)
					}
					if len(points) == 0 || points[len(points)-1] != tc.end {
						t.Fatalf("arc endpoint missing or changed: %#v", points)
					}
					for i, p := range points {
						if !finitePathPoint(p) {
							t.Fatalf("point %d is not finite: %#v", i, p)
						}
					}

					var bounds floatBounds
					if err := exactArcBounds(&bounds, tc.start, tc.end, tc.rx, tc.ry,
						tc.rotation, largeArc, sweep); err != nil {
						t.Fatalf("exactArcBounds: %v", err)
					}
					scale := math.Max(1, math.Max(math.Abs(tc.start.x), math.Max(math.Abs(tc.start.y),
						math.Max(math.Abs(tc.end.x), math.Abs(tc.end.y)))))
					margin := scale * 1e-11
					for i, p := range points {
						if p.x < bounds.minX-margin || p.x > bounds.maxX+margin ||
							p.y < bounds.minY-margin || p.y > bounds.maxY+margin {
							t.Fatalf("point %d escaped analytic bounds: %#v vs %#v", i, p, bounds)
						}
					}
				})
			}
		}
	}
}

func TestNearCollinearArcBoundsMatchCompensatedSamplingAngle(t *testing.T) {
	cases := []struct {
		name string
		start, end pathPoint
		rx, ry, rotation float64
	}{
		{
			name: "shallow chord",
			start: pathPoint{-1e8, 3},
			end: pathPoint{1e8, 3.000001},
			rx: 1e8, ry: 1e8, rotation: 17,
		},
		{
			name: "tiny vertical separation",
			start: pathPoint{0, 0},
			end: pathPoint{20, 1e-12},
			rx: 10.0000001, ry: 10, rotation: 0,
		},
	}
	for _, tc := range cases {
		for _, largeArc := range []bool{false, true} {
			for _, sweep := range []bool{false, true} {
				t.Run(tc.name, func(t *testing.T) {
					points, err := arcToPoints(tc.start, tc.end, tc.rx, tc.ry,
						tc.rotation, largeArc, sweep, 0.1, maxSVGPathPoints)
					if err != nil {
						t.Fatalf("arcToPoints: %v", err)
					}
					var bounds floatBounds
					if err := exactArcBounds(&bounds, tc.start, tc.end, tc.rx, tc.ry,
						tc.rotation, largeArc, sweep); err != nil {
						t.Fatalf("exactArcBounds: %v", err)
					}
					scale := math.Max(1, math.Max(math.Abs(tc.start.x),
						math.Max(math.Abs(tc.start.y), math.Max(math.Abs(tc.end.x), math.Abs(tc.end.y)))))
					margin := scale * 2e-12
					for i, point := range points {
						if point.x < bounds.minX-margin || point.x > bounds.maxX+margin ||
							point.y < bounds.minY-margin || point.y > bounds.maxY+margin {
							t.Fatalf("sample %d escaped exact bounds: point=%#v bounds=%#v", i, point, bounds)
						}
					}
				})
			}
		}
	}
}

// Consolidated from path_arc_angle_vector_test.go
func TestArcVectorAngleRetainsNearCollinearCrossProduct(t *testing.T) {
	const (
		ax = 0.1
		ay = 0.3
		bx = 0.2
		by = 0.6000000000000001
	)

	got := arcVectorAngle(ax, ay, bx, by)

	// Use exact float64 inputs with extra precision to build an independent
	// determinant oracle. The naive two-product subtraction loses low bits.
	precise := func(v float64) *big.Float {
		return new(big.Float).SetPrec(256).SetFloat64(v)
	}
	left := new(big.Float).SetPrec(256).Mul(precise(ax), precise(by))
	right := new(big.Float).SetPrec(256).Mul(precise(ay), precise(bx))
	cross, _ := new(big.Float).SetPrec(256).Sub(left, right).Float64()
	dotLeft := new(big.Float).SetPrec(256).Mul(precise(ax), precise(bx))
	dotRight := new(big.Float).SetPrec(256).Mul(precise(ay), precise(by))
	dot, _ := new(big.Float).SetPrec(256).Add(dotLeft, dotRight).Float64()
	want := math.Atan2(cross, dot)

	if math.Signbit(got) != math.Signbit(want) || math.Abs(got-want) > math.Abs(want)*1e-12 {
		t.Fatalf("arcVectorAngle = %.17g, want %.17g", got, want)
	}
}

func TestArcVectorAngleReversesWhenVectorsAreSwapped(t *testing.T) {
	got := arcVectorAngle(0.1, 0.3, 0.2, 0.6000000000000001)
	reversed := arcVectorAngle(0.2, 0.6000000000000001, 0.1, 0.3)
	if math.Abs(got+reversed) > math.Abs(got)*1e-12 {
		t.Fatalf("reversed angle = %.17g, want %.17g", reversed, -got)
	}
}

// Consolidated from path_arc_bounds_consistency_test.go
func TestArcSamplesStayInsideExactBounds(t *testing.T) {
	tests := []struct {
		name string
		start, end pathPoint
		rx, ry, rotation float64
		largeArc, sweep bool
	}{
		{
			name: "ordinary rotated ellipse",
			start: pathPoint{3, -4}, end: pathPoint{27, 13},
			rx: 18, ry: 9, rotation: 37, sweep: true,
		},
		{
			name: "highly eccentric ellipse",
			start: pathPoint{0, 0}, end: pathPoint{1e100, 0},
			rx: 1e100, ry: 1e-100, rotation: 0, sweep: true,
		},
		{
			name: "radius correction just above threshold",
			start: pathPoint{0, 0}, end: pathPoint{20.0000000001, 0},
			rx: 10, ry: 10, rotation: 0, sweep: true,
		},
		{
			name: "near semicircle with rotation",
			start: pathPoint{-7, 2}, end: pathPoint{7, 2.0000001},
			rx: 7.000001, ry: 3.5, rotation: 89.999, sweep: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			points, err := arcToPoints(tc.start, tc.end, tc.rx, tc.ry, tc.rotation,
				tc.largeArc, tc.sweep, 0.01, maxSVGPathPoints)
			if err != nil {
				t.Fatalf("arcToPoints: %v", err)
			}
			var bounds floatBounds
			if err := exactArcBounds(&bounds, tc.start, tc.end, tc.rx, tc.ry,
				tc.rotation, tc.largeArc, tc.sweep); err != nil {
				t.Fatalf("exactArcBounds: %v", err)
			}
			if !bounds.valid {
				t.Fatal("exactArcBounds returned invalid bounds")
			}

			scale := math.Max(1, math.Max(math.Abs(tc.start.x), math.Max(math.Abs(tc.start.y),
				math.Max(math.Abs(tc.end.x), math.Abs(tc.end.y)))))
			margin := scale * 2e-12
			for i, p := range points {
				if p.x < bounds.minX-margin || p.x > bounds.maxX+margin ||
					p.y < bounds.minY-margin || p.y > bounds.maxY+margin {
					t.Fatalf("sample %d (%g,%g) escaped bounds [%g,%g]x[%g,%g]",
						i, p.x, p.y, bounds.minX, bounds.maxX, bounds.minY, bounds.maxY)
				}
			}
		})
	}
}

// Consolidated from path_arc_bounds_sampling_test.go
// TestExactPathBoundsArcContainsFlattenedSamples checks that analytic arc
// extrema enclose the independently generated polyline used by the renderer.
// It covers all large-arc/sweep combinations, rotated ellipses, corrected
// radii, eccentric ellipses, and coordinate scales that stress normalization.
func TestExactPathBoundsArcContainsFlattenedSamples(t *testing.T) {
	cases := []struct {
		name                 string
		start, end           pathPoint
		rx, ry, rotation     float64
	}{
		{
			name: "rotated ellipse",
			start: pathPoint{x: -17, y: 8}, end: pathPoint{x: 29, y: -13},
			rx: 31, ry: 7, rotation: 37,
		},
		{
			name: "radius correction",
			start: pathPoint{x: 0, y: 0}, end: pathPoint{x: 80, y: 12},
			rx: 9, ry: 4, rotation: 71,
		},
		{
			name: "high eccentricity",
			start: pathPoint{x: 4, y: -3}, end: pathPoint{x: 44, y: 21},
			rx: 100, ry: 0.25, rotation: -23,
		},
		{
			name: "large coordinates",
			start: pathPoint{x: -8e199, y: 3e199}, end: pathPoint{x: 7e199, y: -6e199},
			rx: 9e199, ry: 4e199, rotation: 113,
		},
		{
			name: "small coordinates",
			start: pathPoint{x: -8e-200, y: 3e-200}, end: pathPoint{x: 7e-200, y: -6e-200},
			rx: 9e-200, ry: 4e-200, rotation: 113,
		},
	}

	for _, tc := range cases {
		for _, largeArc := range []bool{false, true} {
			for _, sweep := range []bool{false, true} {
				name := fmt.Sprintf("%s/large=%v/sweep=%v", tc.name, largeArc, sweep)
				t.Run(name, func(t *testing.T) {
					var bounds floatBounds
					if err := exactArcBounds(&bounds, tc.start, tc.end, tc.rx, tc.ry, tc.rotation, largeArc, sweep); err != nil {
						t.Fatalf("exactArcBounds: %v", err)
					}
					scale := math.Max(math.Max(math.Abs(tc.start.x), math.Abs(tc.start.y)),
						math.Max(math.Max(math.Abs(tc.end.x), math.Abs(tc.end.y)), math.Max(tc.rx, tc.ry)))
					if scale == 0 {
						scale = 1
					}
					margin := scale * 1e-8
					flattenTolerance := scale * 1e-4
					points, err := arcToPoints(tc.start, tc.end, tc.rx, tc.ry, tc.rotation,
						largeArc, sweep, math.Max(flattenTolerance, math.SmallestNonzeroFloat64), maxSVGPathPoints)
					if err != nil {
						t.Fatalf("arcToPoints: %v", err)
					}
					for i, point := range points {
						if point.x < bounds.minX-margin || point.x > bounds.maxX+margin ||
							point.y < bounds.minY-margin || point.y > bounds.maxY+margin {
							t.Fatalf("sample %d %#v escaped analytic bounds %#v (margin %g)", i, point, bounds, margin)
						}
					}
				})
			}
		}
	}
}

// Consolidated from path_arc_center_test.go
func TestArcCenterOffsetStableForEccentricEllipses(t *testing.T) {
	tests := []struct {
		name string
		xpn, ypn, rxn, ryn float64
		wantX, wantY float64
	}{
		{
			name: "very small normalized minor axis",
			xpn: 0, ypn: 5e-301, rxn: 1, ryn: 1e-300,
			wantX: math.Sqrt(0.75), wantY: 0,
		},
		{
			name: "very small normalized major axis",
			xpn: 5e-301, ypn: 0, rxn: 1e-300, ryn: 1,
			wantX: 0, wantY: -math.Sqrt(0.75),
		},
		{
			name: "near radius correction boundary",
			xpn: math.Nextafter(1, 0), ypn: 0, rxn: 1, ryn: 1,
			wantX: 0, wantY: -math.Sqrt((1-math.Nextafter(1, 0))*(1+math.Nextafter(1, 0))),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			x, y, ok := arcCenterOffset(tc.xpn, tc.ypn, tc.rxn, tc.ryn, false, true)
			if !ok {
				t.Fatal("arcCenterOffset rejected finite normalized geometry")
			}
			if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
				t.Fatalf("non-finite center offset (%g,%g)", x, y)
			}
			if math.Abs(x-tc.wantX) > 1e-12*math.Max(1, math.Abs(tc.wantX)) ||
				math.Abs(y-tc.wantY) > 1e-12*math.Max(1, math.Abs(tc.wantY)) {
				t.Fatalf("center offset=(%.17g,%.17g), want (%.17g,%.17g)", x, y, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestArcCenterOffsetSelectsOppositeCentersForArcFlags(t *testing.T) {
	x1, y1, ok := arcCenterOffset(0.5, 0, 1, 1, false, true)
	if !ok {
		t.Fatal("arcCenterOffset rejected valid geometry")
	}
	x2, y2, ok := arcCenterOffset(0.5, 0, 1, 1, true, true)
	if !ok {
		t.Fatal("arcCenterOffset rejected valid geometry")
	}
	if x1 != -x2 || y1 != -y2 {
		t.Fatalf("large-arc flag did not select opposite center: (%g,%g) and (%g,%g)", x1, y1, x2, y2)
	}
}

// Consolidated from path_arc_flags_test.go
func TestTokenizePathAcceptsCompactArcFlags(t *testing.T) {
	for _, input := range []string{
		"M0 0 A10 10 0 0110 20",
		"M0 0 A10 10 0 0,1,10,20",
		"M0 0 a10 10 0 01 10 20",
	} {
		tokens, err := tokenizePath(input)
		if err != nil {
			t.Fatalf("tokenizePath(%q): %v", input, err)
		}
		paths, err := parsePath(input)
		if err != nil {
			t.Fatalf("parsePath(%q): %v", input, err)
		}
		if len(paths) != 1 || len(paths[0].points) < 2 {
			t.Fatalf("parsePath(%q) returned unexpected geometry: %#v", input, paths)
		}
		if got := paths[0].points[len(paths[0].points)-1]; got != (pathPoint{x: 10, y: 20}) {
			t.Fatalf("parsePath(%q) endpoint = %#v, want (10, 20)", input, got)
		}
		if len(tokens) != 11 {
			t.Fatalf("tokenizePath(%q) token count = %d, want 11", input, len(tokens))
		}
	}
}

func TestTokenizePathRejectsNonBinaryCompactArcFlags(t *testing.T) {
	for _, input := range []string{
		"M0 0 A10 10 0 0210 20",
		"M0 0 A10 10 0 0x10 20",
	} {
		if _, err := tokenizePath(input); err == nil {
			t.Fatalf("tokenizePath(%q) succeeded, want invalid arc flag error", input)
		}
	}
}

// Consolidated from path_arc_radii_extreme_test.go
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
	if !bounds.valid || math.Abs(bounds.minY+5) > 1e-8 || math.Abs(bounds.maxY) > 1e-8 {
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

// Consolidated from path_arc_regression_test.go
func TestArcToPointsPreservesExactEndpointForAllArcFlags(t *testing.T) {
	start := pathPoint{x: 3, y: -4}
	end := pathPoint{x: 27, y: 13}

	for _, largeArc := range []bool{false, true} {
		for _, sweep := range []bool{false, true} {
			points, err := arcToPoints(start, end, 18, 9, 37, largeArc, sweep, 0.25, maxSVGPathPoints)
			if err != nil {
				t.Fatalf("arcToPoints(largeArc=%v, sweep=%v): %v", largeArc, sweep, err)
			}
			if len(points) == 0 {
				t.Fatalf("arcToPoints(largeArc=%v, sweep=%v) returned no points", largeArc, sweep)
			}
			if got := points[len(points)-1]; got != end {
				t.Fatalf("arc endpoint = %#v, want exact endpoint %#v (largeArc=%v, sweep=%v)", got, end, largeArc, sweep)
			}
			for i, point := range points {
				if !finitePathPoint(point) {
					t.Fatalf("arc point %d is not finite: %#v", i, point)
				}
			}
		}
	}
}

func TestArcToPointsNormalizesEquivalentRotations(t *testing.T) {
	start := pathPoint{x: 0, y: 0}
	end := pathPoint{x: 24, y: 7}
	base, err := arcToPoints(start, end, 16, 8, 23, false, true, 0.25, maxSVGPathPoints)
	if err != nil {
		t.Fatalf("arcToPoints(base rotation): %v", err)
	}

	for _, rotation := range []float64{383, -337, 743} {
		got, err := arcToPoints(start, end, 16, 8, rotation, false, true, 0.25, maxSVGPathPoints)
		if err != nil {
			t.Fatalf("arcToPoints(rotation=%v): %v", rotation, err)
		}
		if len(got) != len(base) {
			t.Fatalf("rotation %v produced %d points, want %d", rotation, len(got), len(base))
		}
		for i := range base {
			if math.Abs(got[i].x-base[i].x) > 1e-10 || math.Abs(got[i].y-base[i].y) > 1e-10 {
				t.Fatalf("rotation %v point %d = %#v, want approximately %#v", rotation, i, got[i], base[i])
			}
		}
	}
}


func TestParsePathDegenerateArcs(t *testing.T) {
	tests := []struct {
		name string
		data string
		want []pathPoint
	}{
		{name: "zero x radius", data: "M2 3 A0 8 0 0 1 12 13", want: []pathPoint{{2, 3}, {12, 13}}},
		{name: "zero y radius", data: "M2 3 A8 0 45 1 0 12 13", want: []pathPoint{{2, 3}, {12, 13}}},
		{name: "coincident endpoints", data: "M2 3 A8 8 45 1 0 2 3", want: []pathPoint{{2, 3}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := parsePath(tt.data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tt.data, err)
			}
			if len(paths) != 1 || len(paths[0].points) != len(tt.want) {
				t.Fatalf("parsed paths = %#v, want one subpath with %#v", paths, tt.want)
			}
			for i := range tt.want {
				if paths[0].points[i] != tt.want[i] {
					t.Fatalf("point %d = %#v, want %#v", i, paths[0].points[i], tt.want[i])
				}
			}
		})
	}
}

func TestParsePathRepeatedMovetoPairsBecomeLineSegments(t *testing.T) {
	paths, err := parsePath("M1 2 3 4 5 6")
	if err != nil {
		t.Fatalf("parsePath: %v", err)
	}
	want := []pathPoint{{1, 2}, {3, 4}, {5, 6}}
	if len(paths) != 1 || len(paths[0].points) != len(want) {
		t.Fatalf("parsed paths = %#v, want one subpath with %#v", paths, want)
	}
	for i := range want {
		if paths[0].points[i] != want[i] {
			t.Fatalf("point %d = %#v, want %#v", i, paths[0].points[i], want[i])
		}
	}
}
