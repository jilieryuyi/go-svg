package svg2image

import (
	"errors"
	"math"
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
