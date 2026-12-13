package svg2image

import (
	"math"
	"strings"
	"testing"
)

// FuzzParsePathProducesFiniteBoundedGeometry guards the path tokenizer,
// command interpreter, curve flatteners, and arc conversion against malformed
// and adversarial path data. Successful parses must be deterministic and
// produce only finite coordinates within the renderer's geometry budget.
func FuzzParsePathProducesFiniteBoundedGeometry(f *testing.F) {
	for _, seed := range []string{
		"M0 0L10 10Z",
		"M1e2,-2.5e-1 C0 10 10 10 10 0 S20 -10 30 0",
		"M0 0 Q10 20 20 0 T40 0",
		"M0 0 A10 5 30 0 1 20 10",
		"M0 0 a0 5 0 0 1 10 10",
		"M0,0L1,,2",
		"M0 0 C1 2 3 4",
		"M0 0 A1 1 0 2 0 4 4",
		"1e999",
		"M0 0" + string(make([]byte, 1024)),
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data string) {
		if len(data) > 1<<16 {
			return
		}

		paths, err := parsePathWithTolerance(data, 0.5)
		if err != nil {
			return
		}
		again, err := parsePathWithTolerance(data, 0.5)
		if err != nil {
			t.Fatalf("second parse rejected previously accepted path: %v", err)
		}
		if len(paths) != len(again) {
			t.Fatalf("non-deterministic subpath count: %d != %d", len(paths), len(again))
		}

		total := 0
		for i, path := range paths {
			if path.closed != again[i].closed || len(path.points) != len(again[i].points) {
				t.Fatalf("non-deterministic subpath %d", i)
			}
			total += len(path.points)
			if total > maxSVGPathPoints {
				t.Fatalf("path point budget exceeded: %d", total)
			}
			for j, point := range path.points {
				if math.IsNaN(point.x) || math.IsNaN(point.y) ||
					math.IsInf(point.x, 0) || math.IsInf(point.y, 0) {
					t.Fatalf("non-finite point at subpath %d point %d: %#v", i, j, point)
				}
				if point != again[i].points[j] {
					t.Fatalf("non-deterministic point at subpath %d point %d: %#v != %#v", i, j, point, again[i].points[j])
				}
			}
		}
	})
}


// FuzzExactPathBoundsMatchesParserOutput guards the independent analytic
// bounds walker. It must reject malformed geometry consistently and must
// produce deterministic, finite bounds for every accepted path.
func FuzzExactPathBoundsMatchesParserOutput(f *testing.F) {
	for _, seed := range []string{
		"M0 0L10 10Z",
		"M0 0 C10 30 20 -30 40 0",
		"M0 0 Q20 40 40 0 T80 0",
		"M0 0 A30 10 45 1 1 60 20",
		"M-10 -20 h40 v30 a5 8 15 0 1 10 12z",
		"M0 0 A1 1 0 2 0 4 4",
		"M0 0 C1e308 1e308 1e308 1e308 1e308 1e308",
		"M0 0 C1.7e308 1.7e308 1.7e308 1.7e308 0 0",
		"M0 0" + string(make([]byte, 1024)),
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data string) {
		if len(data) > 1<<16 {
			return
		}
		got, err := exactPathBounds(data)
		again, againErr := exactPathBounds(data)
		if (err == nil) != (againErr == nil) {
			t.Fatalf("non-deterministic acceptance: first error %v, second error %v", err, againErr)
		}
		if err != nil {
			return
		}
		if got != again {
			t.Fatalf("non-deterministic bounds: %#v != %#v", got, again)
		}

		// The renderer and bounds walker intentionally parse the same path
		// independently. Fuzz their acceptance boundary and ensure analytic
		// bounds enclose every point emitted by curve and arc flattening.
		paths, parseErr := parsePathWithTolerance(data, 0.5)
		if parseErr != nil {
			t.Fatalf("exactPathBounds accepted path rejected by parsePath: %v", parseErr)
		}
		var pointScale float64
		for _, path := range paths {
			for _, point := range path.points {
				pointScale = math.Max(pointScale, math.Max(math.Abs(point.x), math.Abs(point.y)))
			}
		}
		margin := pointScale * 1e-12
		for pathIndex, path := range paths {
			for pointIndex, point := range path.points {
				if !got.valid ||
					point.x < got.minX-margin || point.x > got.maxX+margin ||
					point.y < got.minY-margin || point.y > got.maxY+margin {
					t.Fatalf("bounds %#v do not enclose flattened point %d:%d %#v (margin %g)",
						got, pathIndex, pointIndex, point, margin)
				}
			}
		}
		if got.valid {
			for _, value := range []float64{got.minX, got.minY, got.maxX, got.maxY} {
				if math.IsNaN(value) || math.IsInf(value, 0) {
					t.Fatalf("non-finite path bounds: %#v", got)
				}
			}
			if got.minX > got.maxX || got.minY > got.maxY {
				t.Fatalf("inverted path bounds: %#v", got)
			}
		}
	})
}


// TestPathMidpointAndHalfDifferenceStayFinite verifies the arithmetic used by
// curve subdivision and elliptical-arc center calculations at float64 limits.
func TestPathMidpointAndHalfDifferenceStayFinite(t *testing.T) {
	const large = 1.7e308
	if got := midpoint(large, large); math.IsInf(got, 0) || math.IsNaN(got) || got != large {
		t.Fatalf("midpoint(%g, %g) = %g, want finite %g", large, large, got, large)
	}
	if got := halfDifference(large, -large); math.IsInf(got, 0) || math.IsNaN(got) || got != large {
		t.Fatalf("halfDifference(%g, %g) = %g, want finite %g", large, -large, got, large)
	}
	if got := midpoint(large, -large); got != 0 {
		t.Fatalf("midpoint(%g, %g) = %g, want 0", large, -large, got)
	}
	smallest := math.SmallestNonzeroFloat64
	if got := midpoint(smallest, smallest); got != smallest {
		t.Fatalf("midpoint(smallest, smallest) = %g, want %g", got, smallest)
	}
}


// TestPathFlatnessDistanceAvoidsNaNAtFloat64Limits ensures extreme but finite
// coordinates cannot turn the curve-flatness calculation into NaN.
func TestPathFlatnessDistanceAvoidsNaNAtFloat64Limits(t *testing.T) {
	const large = 1.7e308
	got := pointLineDistance(
		pathPoint{x: large, y: large},
		pathPoint{x: -large, y: 0},
		pathPoint{x: large, y: 0},
	)
	if math.IsNaN(got) || got <= 0 {
		t.Fatalf("pointLineDistance returned %g for finite extreme coordinates", got)
	}
}


// TestFlattenQuadraticExtremeCoordinatesUsesSafeSubdivision exercises the
// quadratic De Casteljau split with finite coordinates near float64 limits.
func TestFlattenQuadraticExtremeCoordinatesUsesSafeSubdivision(t *testing.T) {
	const large = 1.7e308
	out := make([]pathPoint, 0, 1)
	err := flattenQuadratic(
		&out,
		pathPoint{x: -large, y: 0},
		pathPoint{x: large, y: large},
		pathPoint{x: -large, y: 0},
		0.25, 0, 1,
	)
	if err != ErrDocumentTooComplex {
		t.Fatalf("flattenQuadratic error = %v, want %v", err, ErrDocumentTooComplex)
	}
	if len(out) != 1 || math.IsNaN(out[0].x) || math.IsInf(out[0].x, 0) ||
		math.IsNaN(out[0].y) || math.IsInf(out[0].y, 0) {
		t.Fatalf("unexpected subdivision output: %#v", out)
	}
}


// BenchmarkParsePathManyLineSegments tracks parser throughput and allocation
// changes for paths containing many repeated command parameter groups.
func BenchmarkParsePathManyLineSegments(b *testing.B) {
	data := "M0 0 " + strings.Repeat("L1 1 ", 4096)
	b.ReportAllocs()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := parsePath(data); err != nil {
			b.Fatal(err)
		}
	}
}


// TestPathErrorExcerptBoundsDiagnosticInput prevents malformed long paths
// from being copied wholesale into parser error messages.
func TestPathErrorExcerptBoundsDiagnosticInput(t *testing.T) {
	short := strings.Repeat("x", 32)
	if got := pathErrorExcerpt(short); got != short {
		t.Fatalf("short excerpt = %q, want original input", got)
	}
	long := strings.Repeat("y", 4096)
	got := pathErrorExcerpt(long)
	if len(got) != 35 || got[:32] != long[:32] || got[32:] != "..." {
		t.Fatalf("long excerpt has unexpected form: %q", got)
	}
}


// TestParsePathRejectsRelativeCoordinateOverflow ensures finite path tokens
// cannot overflow when relative coordinates are accumulated.
func TestParsePathRejectsRelativeCoordinateOverflow(t *testing.T) {
	for _, data := range []string{
		"M1.7e308 0 l1.7e308 0",
		"M0 1.7e308 v1.7e308",
	} {
		if _, err := parsePath(data); err == nil {
			t.Fatalf("parsePath(%q) unexpectedly accepted coordinate overflow", data)
		}
	}
}

// TestParsePathRejectsOverflowingCurveControls covers overflow in relative
// control-point arithmetic even when the final endpoint remains finite.
func TestParsePathRejectsOverflowingCurveControls(t *testing.T) {
	data := "M1.7e308 0 q1.7e308 1 -1.7e308 0"
	if _, err := parsePath(data); err == nil {
		t.Fatalf("parsePath(%q) unexpectedly accepted overflowing control point", data)
	}
}


// TestParsePathSmoothControlReflectionAvoidsIntermediateOverflow verifies
// fused reflection arithmetic preserves finite results near float64 limits.
func TestParsePathSmoothControlReflectionAvoidsIntermediateOverflow(t *testing.T) {
	for _, data := range []string{
		"M1.7e308 0 C1.7e308 0 1.7e308 0 1.7e308 0 S1.7e308 0 1.7e308 0",
		"M1.7e308 0 Q1.7e308 1 1.7e308 0 T1.7e308 0",
	} {
		paths, err := parsePath(data)
		if err != nil {
			t.Fatalf("parsePath(%q) rejected finite reflected control point: %v", data, err)
		}
		for i, path := range paths {
			for j, point := range path.points {
				if !finitePathPoint(point) {
					t.Fatalf("parsePath(%q) produced non-finite point at %d:%d: %#v", data, i, j, point)
				}
			}
		}
	}
}


// TestArcToPointsRejectsUnstableExtremeRadii prevents overflow in ellipse
// center calculations from leaking NaN coordinates into path geometry.
func TestArcToPointsRejectsUnstableExtremeRadii(t *testing.T) {
	const large = 1.7e308
	_, err := arcToPoints(
		pathPoint{x: -1, y: 0},
		pathPoint{x: 1, y: 0},
		large, large, 0, false, true, 0.25, 100,
	)
	if err == nil {
		t.Fatal("arcToPoints unexpectedly accepted radii that overflow center arithmetic")
	}
}

// TestArcToPointsRejectsExcessiveSubdivision ensures the arc tessellator
// reports its complexity limit instead of silently violating the tolerance.
func TestArcToPointsRejectsExcessiveSubdivision(t *testing.T) {
	_, err := arcToPoints(
		pathPoint{x: -1e9, y: 0},
		pathPoint{x: 1e9, y: 0},
		1e9, 1e9, 0, false, true, 0.25, maxSVGPathPoints,
	)
	if err != ErrDocumentTooComplex {
		t.Fatalf("arcToPoints error = %v, want %v", err, ErrDocumentTooComplex)
	}
}


// TestArcToPointsDoesNotClampAwayRequestedTolerance ensures a tolerance too
// small for stable angular resolution is rejected rather than silently
// replaced with a coarser fixed angle.
func TestArcToPointsDoesNotClampAwayRequestedTolerance(t *testing.T) {
	_, err := arcToPoints(
		pathPoint{x: -1e12, y: 0},
		pathPoint{x: 1e12, y: 0},
		1e12, 1e12, 0, false, true, 1e-12, maxSVGPathPoints,
	)
	if err != ErrDocumentTooComplex {
		t.Fatalf("arcToPoints error = %v, want %v", err, ErrDocumentTooComplex)
	}
}


// TestArcToPointsRejectsInvalidToleranceAndBudget keeps invalid caller
// limits from being mistaken for a geometry or subdivision success.
func TestArcToPointsRejectsInvalidToleranceAndBudget(t *testing.T) {
	for _, tc := range []struct {
		name string
		tolerance float64
		maxPoints int
	}{
		{name: "zero tolerance", tolerance: 0, maxPoints: 10},
		{name: "negative tolerance", tolerance: -1, maxPoints: 10},
		{name: "negative point budget", tolerance: 1, maxPoints: -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := arcToPoints(
				pathPoint{x: 0, y: 0}, pathPoint{x: 10, y: 0},
				10, 10, 0, false, true, tc.tolerance, tc.maxPoints,
			)
			if err == nil {
				t.Fatal("arcToPoints unexpectedly accepted invalid limits")
			}
		})
	}
}


// TestParsePathRejectsOverflowAcrossRelativeCommandFamilies ensures every
// relative command family rejects finite operands whose accumulated endpoint
// is outside the float64 range.
func TestParsePathRejectsOverflowAcrossRelativeCommandFamilies(t *testing.T) {
	for _, data := range []string{
		"M1.7e308 0 h1.7e308",
		"M1.7e308 0 m1.7e308 0",
		"M1.7e308 0 a1 1 0 0 1 1.7e308 0",
	} {
		t.Run(data, func(t *testing.T) {
			if _, err := parsePath(data); err == nil {
				t.Fatalf("parsePath(%q) unexpectedly accepted coordinate overflow", data)
			}
		})
	}
}

// TestReflectPathControlPointReportsOverflow verifies that reflection does not
// silently turn an unrepresentable control point into a finite-looking value.
func TestReflectPathControlPointReportsOverflow(t *testing.T) {
	const large = 1.7e308
	got := reflectPathControlPoint(pathPoint{x: large, y: 0}, pathPoint{x: -large, y: 0})
	if finitePathPoint(got) {
		t.Fatalf("reflection unexpectedly remained finite: %#v", got)
	}
}
