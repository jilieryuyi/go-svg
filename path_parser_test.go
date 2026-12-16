package svg2image

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

// --- Consolidated from path_close_curves_test.go ---
func TestCurveAndArcCommandsAfterClosePathStartNewSubpath(t *testing.T) {
	tests := []struct {
		name string
		command string
		end pathPoint
	}{
		{name: "cubic", command: "C3 1 4 2 5 1", end: pathPoint{x: 5, y: 1}},
		{name: "smooth cubic", command: "S3 1 4 2", end: pathPoint{x: 4, y: 2}},
		{name: "quadratic", command: "Q3 3 5 1", end: pathPoint{x: 5, y: 1}},
		{name: "smooth quadratic", command: "T5 1", end: pathPoint{x: 5, y: 1}},
		{name: "arc", command: "A2 2 0 0 1 5 1", end: pathPoint{x: 5, y: 1}},
		{name: "relative cubic", command: "c2 0 3 1 4 0", end: pathPoint{x: 5, y: 1}},
		{name: "relative quadratic", command: "q2 2 4 0", end: pathPoint{x: 5, y: 1}},
		{name: "relative arc", command: "a2 2 0 0 1 4 0", end: pathPoint{x: 5, y: 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data := "M1 1 L2 1 Z " + tc.command
			paths, err := parsePath(data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", data, err)
			}
			if len(paths) != 2 {
				t.Fatalf("subpath count = %d, want 2", len(paths))
			}
			if !paths[0].closed || paths[1].closed {
				t.Fatalf("closed flags = (%v, %v), want (true, false)", paths[0].closed, paths[1].closed)
			}
			if len(paths[1].points) < 2 {
				t.Fatalf("second subpath has too few points: %#v", paths[1].points)
			}
			if got, want := paths[1].points[0], (pathPoint{x: 1, y: 1}); got != want {
				t.Fatalf("new subpath start = %#v, want %#v", got, want)
			}
			if got := paths[1].points[len(paths[1].points)-1]; got != tc.end {
				t.Fatalf("new subpath endpoint = %#v, want %#v", got, tc.end)
			}
			bounds, err := exactPathBounds(data)
			if err != nil {
				t.Fatalf("exactPathBounds(%q): %v", data, err)
			}
			if !bounds.valid || bounds.minX > 1 || bounds.minY > 1 || bounds.maxX < tc.end.x || bounds.maxY < tc.end.y {
				t.Fatalf("bounds %#v do not contain both subpath endpoints", bounds)
			}
		})
	}
}

// --- Consolidated from path_close_empty_subpath_test.go ---
func TestClosePathOnMoveOnlySubpathAndRepeatedClose(t *testing.T) {
	data := "M1 1 Z Z L2 2"
	paths, err := parsePath(data)
	if err != nil { t.Fatal(err) }
	if len(paths) != 2 { t.Fatalf("got %d subpaths, want 2", len(paths)) }
	if !paths[0].closed || len(paths[0].points) != 1 { t.Fatalf("move-only subpath = %#v, want one-point closed subpath", paths[0]) }
	if paths[1].closed || len(paths[1].points) != 2 { t.Fatalf("post-close subpath = %#v", paths[1]) }
	if got, want := paths[1].points[0], (pathPoint{x:1,y:1}); got != want { t.Fatalf("post-close start = %#v, want %#v", got, want) }
	if got, want := paths[1].points[1], (pathPoint{x:2,y:2}); got != want { t.Fatalf("post-close end = %#v, want %#v", got, want) }
	bounds, err := exactPathBounds(data)
	if err != nil { t.Fatal(err) }
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 || bounds.maxX != 2 || bounds.maxY != 2 { t.Fatalf("bounds = %#v", bounds) }
}

func TestConsecutiveMoveCommandsKeepIndependentSubpaths(t *testing.T) {
	data := "M1 1 M3 4 L5 6"
	paths, err := parsePath(data)
	if err != nil { t.Fatal(err) }
	if len(paths) != 2 { t.Fatalf("got %d subpaths, want 2", len(paths)) }
	if len(paths[0].points) != 1 || paths[0].points[0] != (pathPoint{x:1,y:1}) { t.Fatalf("first move-only subpath = %#v", paths[0]) }
	if len(paths[1].points) != 2 || paths[1].points[0] != (pathPoint{x:3,y:4}) || paths[1].points[1] != (pathPoint{x:5,y:6}) { t.Fatalf("second subpath = %#v", paths[1]) }
	bounds, err := exactPathBounds(data)
	if err != nil { t.Fatal(err) }
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 || bounds.maxX != 5 || bounds.maxY != 6 { t.Fatalf("bounds = %#v", bounds) }
}

// --- Consolidated from path_close_followup_test.go ---
func TestDrawingCommandAfterClosePathStartsNewSubpath(t *testing.T) {
	for _, tc := range []struct {
		name string
		command string
		end pathPoint
	}{
		{name: "lineto", command: "L4 5", end: pathPoint{x: 4, y: 5}},
		{name: "horizontal lineto", command: "H4", end: pathPoint{x: 4, y: 1}},
		{name: "vertical lineto", command: "V5", end: pathPoint{x: 1, y: 5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := "M1 1 L2 1 Z " + tc.command
			paths, err := parsePath(data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", data, err)
			}
			if len(paths) != 2 {
				t.Fatalf("subpath count = %d, want 2: %#v", len(paths), paths)
			}
			if !paths[0].closed || paths[1].closed {
				t.Fatalf("closed flags = (%v, %v), want (true, false)", paths[0].closed, paths[1].closed)
			}
			if len(paths[1].points) != 2 {
				t.Fatalf("second subpath points = %#v, want start and endpoint", paths[1].points)
			}
			if got, want := paths[1].points[0], (pathPoint{x: 1, y: 1}); got != want {
				t.Fatalf("new subpath start = %#v, want %#v", got, want)
			}
			if got := paths[1].points[1]; got != tc.end {
				t.Fatalf("new subpath endpoint = %#v, want %#v", got, tc.end)
			}
		})
	}
}

// --- Consolidated from path_close_state_test.go ---
func TestRelativeMoveToAfterCloseUsesClosedSubpathStart(t *testing.T) {
	const data = "M1 1 l2 0 z m3 4 l1 0"

	paths, err := parsePath(data)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", data, err)
	}
	if len(paths) != 2 {
		t.Fatalf("subpath count = %d, want 2", len(paths))
	}
	if !paths[0].closed {
		t.Fatal("first subpath should be closed")
	}
	if paths[1].closed {
		t.Fatal("second subpath should remain open")
	}
	if len(paths[1].points) != 2 {
		t.Fatalf("second subpath point count = %d, want 2", len(paths[1].points))
	}
	if got, want := paths[1].points[0], (pathPoint{x: 4, y: 5}); got != want {
		t.Fatalf("second subpath start = %#v, want %#v", got, want)
	}
	if got, want := paths[1].points[1], (pathPoint{x: 5, y: 5}); got != want {
		t.Fatalf("second subpath end = %#v, want %#v", got, want)
	}

	bounds, err := exactPathBounds(data)
	if err != nil {
		t.Fatalf("exactPathBounds(%q): %v", data, err)
	}
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 ||
		bounds.maxX != 5 || bounds.maxY != 5 {
		t.Fatalf("bounds = %#v, want [1,1]-[5,5]", bounds)
	}
}

func TestClosePathResetsSmoothCurveReflectionState(t *testing.T) {
	got, err := parsePath("M0 0 C0 10 10 10 10 0 Z S20 10 30 0")
	if err != nil {
		t.Fatalf("parsePath with smooth cubic after close: %v", err)
	}
	want, err := parsePath("M0 0 C0 10 10 10 10 0 Z C10 0 20 10 30 0")
	if err != nil {
		t.Fatalf("parsePath with explicit cubic after close: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("subpath count = %d, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i].closed != want[i].closed || len(got[i].points) != len(want[i].points) {
			t.Fatalf("subpath %d differs after closepath", i)
		}
		for j := range got[i].points {
			if got[i].points[j] != want[i].points[j] {
				t.Fatalf("subpath %d point %d = %#v, want %#v", i, j, got[i].points[j], want[i].points[j])
			}
		}
	}
}

// --- Consolidated from path_curve_regression_test.go ---
func assertPathGeometryEqual(t *testing.T, shorthand, explicit string) {
	t.Helper()
	got, err := parsePath(shorthand)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", shorthand, err)
	}
	want, err := parsePath(explicit)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", explicit, err)
	}
	if len(got) != len(want) {
		t.Fatalf("subpath count = %d, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i].closed != want[i].closed {
			t.Fatalf("subpath %d closed = %v, want %v", i, got[i].closed, want[i].closed)
		}
		if len(got[i].points) != len(want[i].points) {
			t.Fatalf("subpath %d point count = %d, want %d", i, len(got[i].points), len(want[i].points))
		}
		for j := range got[i].points {
			if got[i].points[j] != want[i].points[j] {
				t.Fatalf("subpath %d point %d = %#v, want %#v", i, j, got[i].points[j], want[i].points[j])
			}
		}
	}
}

func TestParsePathSmoothCubicReflectsCompatibleControlPoint(t *testing.T) {
	assertPathGeometryEqual(t,
		"M0 0 C10 0 10 10 20 10 S30 20 40 10",
		"M0 0 C10 0 10 10 20 10 C30 10 30 20 40 10",
	)
	assertPathGeometryEqual(t,
		"M0 0 C10 0 10 10 20 10 s10 10 20 0",
		"M0 0 C10 0 10 10 20 10 c10 0 10 10 20 0",
	)
}

func TestParsePathSmoothQuadraticReflectsCompatibleControlPoint(t *testing.T) {
	assertPathGeometryEqual(t,
		"M0 0 Q10 20 20 0 T40 0",
		"M0 0 Q10 20 20 0 Q30 -20 40 0",
	)
	assertPathGeometryEqual(t,
		"M0 0 Q10 20 20 0 t20 0",
		"M0 0 Q10 20 20 0 q10 -20 20 0",
	)
}

func TestParsePathNonCurveCommandsBreakSmoothControlHistory(t *testing.T) {
	assertPathGeometryEqual(t,
		"M0 0 C10 0 10 10 20 10 L25 10 S35 20 45 10",
		"M0 0 C10 0 10 10 20 10 L25 10 C25 10 35 20 45 10",
	)
	assertPathGeometryEqual(t,
		"M0 0 Q10 20 20 0 L25 0 T45 0",
		"M0 0 Q10 20 20 0 L25 0 Q25 0 45 0",
	)
}

func TestParsePathSwitchingCurveFamiliesBreaksSmoothControlHistory(t *testing.T) {
	assertPathGeometryEqual(t,
		"M0 0 C10 0 10 10 20 10 Q25 20 30 10 S40 20 50 10",
		"M0 0 C10 0 10 10 20 10 Q25 20 30 10 C30 10 40 20 50 10",
	)
	assertPathGeometryEqual(t,
		"M0 0 Q10 20 20 0 C25 0 25 10 30 10 T50 10",
		"M0 0 Q10 20 20 0 C25 0 25 10 30 10 Q30 10 50 10",
	)
}


func TestParsePathRepeatedSmoothCubicParameterGroups(t *testing.T) {
	assertPathGeometryEqual(t,
		"M0 0 C10 0 10 10 20 10 S30 20 40 10 50 0 60 10",
		"M0 0 C10 0 10 10 20 10 C30 10 30 20 40 10 C50 10 50 0 60 10",
	)
}

func TestParsePathRepeatedSmoothQuadraticParameterGroups(t *testing.T) {
	assertPathGeometryEqual(t,
		"M0 0 Q10 20 20 0 T40 0 60 0",
		"M0 0 Q10 20 20 0 Q30 -20 40 0 Q50 20 60 0",
	)
}

func TestParsePathRelativeRepeatedCurveParameterGroups(t *testing.T) {
	assertPathGeometryEqual(t,
		"m5 5 c5 0 5 5 10 5 5 0 5 5 10 5",
		"M5 5 C10 5 10 10 15 10 C20 10 20 15 25 15",
	)
	assertPathGeometryEqual(t,
		"m5 5 q5 10 10 0 5 -10 10 0",
		"M5 5 Q10 15 15 5 Q20 -5 25 5",
	)
}

func TestParsePathCloseCommandBreaksSmoothCurveHistory(t *testing.T) {
	assertPathGeometryEqual(t,
		"M0 0 C10 0 10 10 20 10 Z S30 20 40 10",
		"M0 0 C10 0 10 10 20 10 Z C20 0 30 20 40 10",
	)
	assertPathGeometryEqual(t,
		"M0 0 Q10 20 20 0 Z T40 0",
		"M0 0 Q10 20 20 0 Z Q0 0 40 0",
	)
}

// --- Consolidated from path_initial_moveto_test.go ---
func TestPathParsersRequireInitialMoveTo(t *testing.T) {
	for _, command := range []string{
		"L10 10",
		"l10 10",
		"H10",
		"v10",
		"C1 2 3 4 5 6",
		"S1 2 3 4",
		"Q1 2 3 4",
		"T3 4",
		"A5 5 0 0 1 10 10",
		"Z",
		"z",
	} {
		t.Run(command, func(t *testing.T) {
			if _, err := parsePath(command); err == nil || !strings.Contains(err.Error(), "moveto") {
				t.Fatalf("parsePath(%q) error = %v, want initial moveto error", command, err)
			}
			if _, err := exactPathBounds(command); err == nil || !strings.Contains(err.Error(), "moveto") {
				t.Fatalf("exactPathBounds(%q) error = %v, want initial moveto error", command, err)
			}
		})
	}
}

func TestPathParsersAcceptInitialMoveToAndFollowingCommands(t *testing.T) {
	for _, data := range []string{
		"M0 0 L10 10",
		"m1 2 l3 4 z",
		"M0 0 10 10 20 20",
	} {
		t.Run(data, func(t *testing.T) {
			if _, err := parsePath(data); err != nil {
				t.Fatalf("parsePath(%q): %v", data, err)
			}
			if _, err := exactPathBounds(data); err != nil {
				t.Fatalf("exactPathBounds(%q): %v", data, err)
			}
		})
	}
}

// --- Consolidated from path_move_budget_test.go ---
func TestAppendMovePathCountsInitialSubpathPoint(t *testing.T) {
	paths := make([]pathSubpath, 0, 1)
	pointCount := 0

	got, err := appendMovePath(&paths, pathPoint{3, 4}, &pointCount)
	if err != nil {
		t.Fatalf("appendMovePath: %v", err)
	}
	if pointCount != 1 {
		t.Fatalf("point count = %d, want 1", pointCount)
	}
	if len(paths) != 1 || got != &paths[0] || len(got.points) != 1 || got.points[0] != (pathPoint{3, 4}) {
		t.Fatalf("unexpected subpath after move: %#v", paths)
	}
}

func TestAppendMovePathEnforcesAggregatePointBudget(t *testing.T) {
	paths := make([]pathSubpath, 0, 1)
	pointCount := maxSVGPathPoints

	_, err := appendMovePath(&paths, pathPoint{1, 2}, &pointCount)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("appendMovePath error = %v, want ErrDocumentTooComplex", err)
	}
	if len(paths) != 0 {
		t.Fatalf("created %d subpaths after budget was exhausted", len(paths))
	}
	if pointCount != maxSVGPathPoints {
		t.Fatalf("point count changed to %d after rejection", pointCount)
	}
}

// --- Consolidated from path_numeric_safety_test.go ---
func TestParsePathImplicitCurveStartCountsTowardPointBudget(t *testing.T) {
 input := strings.Repeat("C0 100 100 -100 100 0 ",256)
 _,err:=parsePathWithTolerance(input,0.000001)
 if !errors.Is(err,ErrDocumentTooComplex) { t.Fatalf("parsePathWithTolerance error = %v, want ErrDocumentTooComplex",err) }
}

func TestArcToPointsRejectsNonFiniteGeometry(t *testing.T) {
 _,err:=arcToPoints(pathPoint{0,0},pathPoint{10,10},1e308,1e308,0,false,true,0.25,4096)
 if err==nil { t.Fatal("expected invalid arc geometry error") }
}

func TestParsePathRejectsOverflowingSmoothControlReflection(t *testing.T) {
	for _, tc := range []struct {
		name string
		data string
	}{
		{
			name: "smooth cubic",
			data: "M-1e308 0 C-1e308 0 -1e308 0 1e308 0 S1e308 0 1e308 0",
		},
		{
			name: "smooth quadratic",
			data: "M-1e308 0 Q-1e308 0 1e308 0 T1e308 0",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parsePath(tc.data); err == nil {
				t.Fatalf("parsePath(%q) succeeded with an overflowing reflected control point", tc.data)
			}
		})
	}
}

// --- Consolidated from path_parser_curve_reflection_test.go ---
func assertEquivalentPathGeometry(t *testing.T, shorthand, expanded string) {
	t.Helper()

	got, err := parsePath(shorthand)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", shorthand, err)
	}
	want, err := parsePath(expanded)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", expanded, err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("flattened geometry differs\nshorthand: %#v\nexpanded:  %#v", got, want)
	}

	gotBounds, err := exactPathBounds(shorthand)
	if err != nil {
		t.Fatalf("exactPathBounds(%q): %v", shorthand, err)
	}
	wantBounds, err := exactPathBounds(expanded)
	if err != nil {
		t.Fatalf("exactPathBounds(%q): %v", expanded, err)
	}
	if !reflect.DeepEqual(gotBounds, wantBounds) {
		t.Fatalf("exact bounds differ\nshorthand: %#v\nexpanded:  %#v", gotBounds, wantBounds)
	}
}

func TestSmoothCubicReflectsImmediatelyPreviousCubicControl(t *testing.T) {
	t.Run("after cubic", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 C0 10 10 10 10 0 S20 -10 20 0",
			"M0 0 C0 10 10 10 10 0 C10 -10 20 -10 20 0",
		)
	})

	t.Run("after smooth cubic", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 C0 10 10 10 10 0 S20 -10 20 0 S30 10 30 0",
			"M0 0 C0 10 10 10 10 0 C10 -10 20 -10 20 0 C20 10 30 10 30 0",
		)
	})
}

func TestSmoothCubicDoesNotReflectAcrossNonCubicCommand(t *testing.T) {
	assertEquivalentPathGeometry(t,
		"M0 0 C0 10 10 10 10 0 L15 0 S20 5 25 0",
		"M0 0 C0 10 10 10 10 0 L15 0 C15 0 20 5 25 0",
	)
}

func TestSmoothQuadraticReflectsImmediatelyPreviousQuadraticControl(t *testing.T) {
	t.Run("after quadratic", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 Q5 10 10 0 T20 0",
			"M0 0 Q5 10 10 0 Q15 -10 20 0",
		)
	})

	t.Run("after smooth quadratic", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 Q5 10 10 0 T20 0 T30 0",
			"M0 0 Q5 10 10 0 Q15 -10 20 0 Q25 10 30 0",
		)
	})
}

func TestSmoothQuadraticDoesNotReflectAcrossNonQuadraticCommand(t *testing.T) {
	assertEquivalentPathGeometry(t,
		"M0 0 Q5 10 10 0 L15 0 T25 0",
		"M0 0 Q5 10 10 0 L15 0 Q15 0 25 0",
	)
}

func TestSmoothCurveDoesNotReflectControlFromOtherCurveFamily(t *testing.T) {
	t.Run("smooth cubic after quadratic", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 Q5 10 10 0 S20 5 25 0",
			"M0 0 Q5 10 10 0 C10 0 20 5 25 0",
		)
	})

	t.Run("smooth quadratic after cubic", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 C0 10 10 10 10 0 T20 0",
			"M0 0 C0 10 10 10 10 0 Q10 0 20 0",
		)
	})
}

func TestSmoothCurveAfterClosePathStartsWithNoPreviousControl(t *testing.T) {
	t.Run("smooth cubic after close", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 C0 10 10 10 10 0 Z S20 5 25 0",
			"M0 0 C0 10 10 10 10 0 Z C0 0 20 5 25 0",
		)
	})

	t.Run("smooth quadratic after close", func(t *testing.T) {
		assertEquivalentPathGeometry(t,
			"M0 0 Q5 10 10 0 Z T20 0",
			"M0 0 Q5 10 10 0 Z Q0 0 20 0",
		)
	})
}

// --- Consolidated from path_parser_regression_test.go ---
func TestParsePathAcceptsCompactNumberSeparators(t *testing.T) {
	tests := []struct {
		name string
		data string
		want pathPoint
	}{
		{
			name: "sign separates adjacent coordinates",
			data: "M10-5L.5.6",
			want: pathPoint{x: 0.5, y: 0.6},
		},
		{
			name: "exponent followed by signed coordinate",
			data: "M1e2-3e1",
			want: pathPoint{x: 100, y: -30},
		},
		{
			name: "adjacent arc flags and coordinate",
			data: "M0 0A10 10 0 0110 20",
			want: pathPoint{x: 10, y: 20},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := parsePath(tt.data)
			if err != nil {
				t.Fatalf("parsePath(%q) returned error: %v", tt.data, err)
			}
			if len(paths) == 0 || len(paths[len(paths)-1].points) == 0 {
				t.Fatalf("parsePath(%q) returned no geometry", tt.data)
			}
			got := paths[len(paths)-1].points[len(paths[len(paths)-1].points)-1]
			if got != tt.want {
				t.Fatalf("final point = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestTokenizePathRejectsMalformedCommaSeparators(t *testing.T) {
	for _, data := range []string{
		",M0 0",
		"M0 0,",
		"M0,,0",
		"M0 , L1 1",
		"M0 0,L1 1",
		"M0 0L1, Z",
	} {
		t.Run(data, func(t *testing.T) {
			if _, err := tokenizePath(data); err == nil {
				t.Fatalf("tokenizePath(%q) unexpectedly accepted malformed separators", data)
			}
		})
	}
}


func TestParsePathRelativeMovetoPairsUseImplicitLineto(t *testing.T) {
	paths, err := parsePath("m10 10 5 0 0 5")
	if err != nil {
		t.Fatalf("parsePath: %v", err)
	}
	want := []pathPoint{{10, 10}, {15, 10}, {15, 15}}
	if len(paths) != 1 || len(paths[0].points) != len(want) {
		t.Fatalf("parsed paths = %#v, want one subpath with %#v", paths, want)
	}
	for i := range want {
		if paths[0].points[i] != want[i] {
			t.Fatalf("point %d = %#v, want %#v", i, paths[0].points[i], want[i])
		}
	}
}

func TestParsePathRelativeMovetoAfterCloseStartsAtSubpathOrigin(t *testing.T) {
	paths, err := parsePath("M10 10 L20 10 Z m2 3")
	if err != nil {
		t.Fatalf("parsePath: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("got %d subpaths, want 2: %#v", len(paths), paths)
	}
	if !paths[0].closed {
		t.Fatal("first subpath should be closed")
	}
	if len(paths[1].points) != 1 {
		t.Fatalf("second subpath points = %#v, want one point", paths[1].points)
	}
	want := pathPoint{12, 13}
	if got := paths[1].points[0]; got != want {
		t.Fatalf("second subpath starts at %#v, want %#v", got, want)
	}
}

// --- Consolidated from path_parser_fuzz_test.go ---
// FuzzParsePath checks parser safety and the geometry invariants relied on by
// the renderer for arbitrary, potentially malformed path data.
func FuzzParsePath(f *testing.F) {
	for _, seed := range []string{
		"M0 0",
		"M10-5L.5.6",
		"M0 0A10 10 0 0110 20",
		"m10 10 5 0 0 5",
		"M0 0 C1 2 3 4 5 6",
		"M0 0 Q1 2 3 4 T5 6",
		"M0 0Z",
		"M0 0L1,,2",
		"M1e999 0",
		"M0 0 A-1 2 0 0 1 3 4",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data string) {
		paths, err := parsePath(data)
		if err != nil {
			return
		}

		pointCount := 0
		for pathIndex, subpath := range paths {
			if len(subpath.points) == 0 {
				t.Fatalf("successful parse returned empty subpath %d", pathIndex)
			}
			pointCount += len(subpath.points)
			if pointCount > maxSVGPathPoints {
				t.Fatalf("successful parse returned %d points; limit is %d", pointCount, maxSVGPathPoints)
			}
			for pointIndex, point := range subpath.points {
				if math.IsNaN(point.x) || math.IsInf(point.x, 0) ||
					math.IsNaN(point.y) || math.IsInf(point.y, 0) {
					t.Fatalf("successful parse returned non-finite point at [%d][%d]: %#v",
						pathIndex, pointIndex, point)
				}
			}
		}
	})
}

// --- Consolidated from path_point_budget_test.go ---
func TestPathPointBudgetExceeded(t *testing.T) {
	tests := []struct {
		name       string
		count      int
		additional int
		want       bool
	}{
		{name: "empty budget usage", count: 0, additional: 1, want: false},
		{name: "exact limit", count: maxSVGPathPoints - 1, additional: 1, want: false},
		{name: "one point over", count: maxSVGPathPoints, additional: 1, want: true},
		{name: "implicit subpath needs two points", count: maxSVGPathPoints - 2, additional: 2, want: false},
		{name: "implicit subpath exceeds remaining budget", count: maxSVGPathPoints - 1, additional: 2, want: true},
		{name: "negative count", count: -1, additional: 1, want: true},
		{name: "count beyond limit", count: maxSVGPathPoints + 1, additional: 0, want: true},
		{name: "negative addition", count: 0, additional: -1, want: true},
		{name: "negative remaining allowance", count: maxSVGPathPoints, additional: -1, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pathPointBudgetExceeded(tt.count, tt.additional); got != tt.want {
				t.Fatalf("pathPointBudgetExceeded(%d, %d) = %v, want %v",
					tt.count, tt.additional, got, tt.want)
			}
		})
	}
}

func FuzzPathPointBudgetExceededNeverAcceptsInvalidCounts(f *testing.F) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	for _, seed := range [][2]int{
		{0, 0},
		{maxSVGPathPoints - 1, 1},
		{maxSVGPathPoints, 1},
		{-1, 1},
		{maxInt, maxInt},
		{minInt, minInt},
		{maxSVGPathPoints, -1},
	} {
		f.Add(seed[0], seed[1])
	}
	f.Fuzz(func(t *testing.T, count, additional int) {
		if pathPointBudgetExceeded(count, additional) {
			return
		}
		if count < 0 || count > maxSVGPathPoints || additional < 0 ||
			additional > maxSVGPathPoints-count {
			t.Fatalf("accepted invalid budget values: count=%d additional=%d", count, additional)
		}
	})
}

// --- Consolidated from path_separator_test.go ---
func TestPathTokenizerRejectsMalformedCommaSeparators(t *testing.T) {
	for _, input := range []string{
		"M,0 0",
		"M0,,0",
		"M0 0,",
		"M0 0,L1 1",
		"M0 0, L1 1",
		"M0 0 , L1 1",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := tokenizePath(input); err == nil {
				t.Fatalf("tokenizePath(%q) unexpectedly accepted malformed comma separator", input)
			}
		})
	}
}

func TestPathTokenizerAcceptsValidCommaSeparators(t *testing.T) {
	for _, input := range []string{
		"M0,0 L10,10",
		"M0 0 L10, 10",
		"M0 0 L10 ,10",
		"M0 0L10-10",
		"M0,0,10,10",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parsePath(input); err != nil {
				t.Fatalf("parsePath(%q) returned error: %v", input, err)
			}
		})
	}
}

func TestPathTokenizerAcceptsWhitespaceAroundComma(t *testing.T) {
	for _, input := range []string{
		"M0,\n0 L10,\t10",
		"M0\r,0 L10,10",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parsePath(input); err != nil {
				t.Fatalf("parsePath(%q) returned error: %v", input, err)
			}
		})
	}
}


func TestPathTokenizerAcceptsCompactArcFlags(t *testing.T) {
	for _, input := range []string{
		"M0 0 A10 10 0 0110 10",
		"M0 0 A10 10 0 01 10 10",
		"M0 0 a10 10 0 10-10-10",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parsePath(input); err != nil {
				t.Fatalf("parsePath(%q) rejected compact arc flags: %v", input, err)
			}
		})
	}
}

func TestPathTokenizerRejectsInvalidCompactArcFlags(t *testing.T) {
	for _, input := range []string{
		"M0 0 A10 10 0 0210 10",
		"M0 0 A10 10 0 0x10 10",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parsePath(input); err == nil {
				t.Fatalf("parsePath(%q) accepted an invalid arc flag", input)
			}
		})
	}
}


func TestPathTokenizerHandlesRepeatedCompactArcParameterGroups(t *testing.T) {
	input := "M0 0 A10 10 0 0110 10 10 10 0 0110 20"
	paths, err := parsePath(input)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", input, err)
	}
	if len(paths) != 1 || len(paths[0].points) < 3 {
		t.Fatalf("parsePath(%q) returned unexpected geometry: %#v", input, paths)
	}
	last := paths[0].points[len(paths[0].points)-1]
	if last.x != 10 || last.y != 20 {
		t.Fatalf("last arc endpoint = %#v, want (10, 20)", last)
	}

	bounds, err := exactPathBounds(input)
	if err != nil {
		t.Fatalf("exactPathBounds(%q): %v", input, err)
	}
	if !bounds.valid || bounds.minX > 0 || bounds.maxX < 10 || bounds.minY > 0 || bounds.maxY < 20 {
		t.Fatalf("exactPathBounds(%q) did not cover both arc segments: %#v", input, bounds)
	}
}

// --- Consolidated from path_smooth_control_test.go ---
func TestSmoothCubicAfterNonCurveCommandDoesNotReflectOldControl(t *testing.T) {
	got, err := parsePath("M0 0 C0 10 10 10 10 0 L20 0 S30 10 40 0")
	if err != nil { t.Fatal(err) }
	want, err := parsePath("M0 0 C0 10 10 10 10 0 L20 0 C20 0 30 10 40 0")
	if err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("smooth cubic after line used stale control point\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestSmoothQuadraticAfterNonCurveCommandDoesNotReflectOldControl(t *testing.T) {
	got, err := parsePath("M0 0 Q10 10 20 0 L30 0 T40 0")
	if err != nil { t.Fatal(err) }
	want, err := parsePath("M0 0 Q10 10 20 0 L30 0 Q30 0 40 0")
	if err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("smooth quadratic after line used stale control point\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestSmoothCurveCommandsStillReflectCompatibleControlPoints(t *testing.T) {
	cubic, err := parsePath("M0 0 C0 10 10 10 10 0 S20 -10 30 0")
	if err != nil { t.Fatal(err) }
	cubicExplicit, err := parsePath("M0 0 C0 10 10 10 10 0 C10 -10 20 -10 30 0")
	if err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(cubic, cubicExplicit) {
		t.Fatal("smooth cubic should reflect the preceding cubic control point")
	}

	quadratic, err := parsePath("M0 0 Q10 10 20 0 T40 0")
	if err != nil { t.Fatal(err) }
	quadraticExplicit, err := parsePath("M0 0 Q10 10 20 0 Q30 -10 40 0")
	if err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(quadratic, quadraticExplicit) {
		t.Fatal("smooth quadratic should reflect the preceding quadratic control point")
	}
}

// --- Consolidated from path_tokenizer_syntax_test.go ---
func TestTokenizePathCompactNumberSeparators(t *testing.T) {
	for _, data := range []string{
		"M.5.6L1e2-3e1",
		"M+1-2L3. 4.",
		"M1e-3,2E+2",
	} {
		if _, err := tokenizePath(data); err != nil {
			t.Errorf("tokenizePath(%q): %v", data, err)
		}
	}
}

func TestTokenizePathCompactArcFlags(t *testing.T) {
	data := "M0 0 A10 10 0 0110 20"
	paths, err := parsePath(data)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", data, err)
	}
	if len(paths) != 1 || len(paths[0].points) < 2 {
		t.Fatalf("unexpected parsed arc: %#v", paths)
	}
	if got, want := paths[0].points[len(paths[0].points)-1], (pathPoint{x: 10, y: 20}); got != want {
		t.Fatalf("arc endpoint = %#v, want %#v", got, want)
	}
	if _, err := exactPathBounds(data); err != nil {
		t.Fatalf("exactPathBounds(%q): %v", data, err)
	}
}

func TestTokenizePathRejectsInvalidCommaAndArcFlags(t *testing.T) {
	for _, data := range []string{
		"M,1 2",
		"M1,,2",
		"M1, 2,",
		"M1 2,L3 4",
		"M0 0 A10 10 0 2 0 20 20",
		"M0 0 A10 10 0 0 3 20 20",
		"M0 0 A10 10 0 .0 1 20 20",
	} {
		if _, err := tokenizePath(data); err == nil {
			t.Errorf("tokenizePath(%q) unexpectedly succeeded", data)
		}
	}
}

// --- Consolidated from path_bounds_parser_consistency_test.go ---
// exactPathBounds is a second path-data walker used for clipping and sizing.
// It must reject command tokens embedded in a parameter group just like
// parsePath does; otherwise malformed input can produce misleading bounds.
func TestExactPathBoundsRejectsCommandInsideParameterGroup(t *testing.T) {
	for _, data := range []string{
		"M0 0 L10 Z 20 30",
		"M0 0 C1 2 L3 4 5 6 7",
		"M0 0 A10 10 0 0 Z 20 20",
		"M0 0 Q10 20 M30 40 50 60",
	} {
		t.Run(data, func(t *testing.T) {
			if _, err := parsePath(data); err == nil {
				t.Fatalf("parsePath(%q) unexpectedly accepted malformed parameter group", data)
			}
			if _, err := exactPathBounds(data); err == nil {
				t.Fatalf("exactPathBounds(%q) unexpectedly accepted malformed parameter group", data)
			}
		})
	}
}

func TestExactPathBoundsAcceptsCompleteParameterGroups(t *testing.T) {
	for _, data := range []string{
		"M0 0 L10 20",
		"M0 0 C1 2 3 4 5 6",
		"M0 0 A10 10 0 0 1 20 20",
		"M0 0 Q10 20 30 40",
	} {
		t.Run(data, func(t *testing.T) {
			if _, err := parsePath(data); err != nil {
				t.Fatalf("parsePath(%q): %v", data, err)
			}
			if _, err := exactPathBounds(data); err != nil {
				t.Fatalf("exactPathBounds(%q): %v", data, err)
			}
		})
	}
}

// --- Consolidated from path_bounds_consistency_fuzz_test.go ---
// FuzzExactPathBoundsContainsFlattenedPoints checks the key contract shared
// by the analytic bounds walker and renderer: every point emitted by path
// flattening must lie inside the exact geometry bounds.
func FuzzExactPathBoundsContainsFlattenedPoints(f *testing.F) {
	for _, seed := range []string{
		"M0 0 L10 10 Z",
		"M0 0 C10 30 20 -30 40 0",
		"M0 0 Q20 40 40 0 T80 0",
		"M-10 -20 h40 v30 a5 8 15 0 1 10 12z",
		"M0 0 A30 10 45 1 1 60 20",
		"M10 10 c0 40 40 40 40 0 s40 -40 40 0",
		"M0 0 A100 0.25 -23 1 0 40 24",
		"M0 0 C1e200 1e200 -1e200 1e200 0 0",
		"M0 0 Q5e-200 1e-199 1e-199 0",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data string) {
		if len(data) > 1<<16 {
			return
		}
		paths, parseErr := parsePathWithTolerance(data, 0.5)
		bounds, boundsErr := exactPathBounds(data)
		if parseErr != nil || boundsErr != nil {
			return
		}
		if bounds.valid && (!finitePathPoint(pathPoint{x: bounds.minX, y: bounds.minY}) ||
			!finitePathPoint(pathPoint{x: bounds.maxX, y: bounds.maxY})) {
			t.Fatalf("exact bounds contain non-finite coordinates: %#v", bounds)
		}
		if !bounds.valid {
			for _, path := range paths {
				if len(path.points) != 0 {
					t.Fatalf("renderer produced points but exact bounds are invalid")
				}
			}
			return
		}

		scale := math.Max(math.Max(math.Abs(bounds.minX), math.Abs(bounds.minY)),
			math.Max(math.Abs(bounds.maxX), math.Abs(bounds.maxY)))
		margin := math.Max(scale*1e-12, math.SmallestNonzeroFloat64)
		for pathIndex, path := range paths {
			for pointIndex, point := range path.points {
				if !finitePathPoint(point) {
					t.Fatalf("flattened point %d:%d is non-finite: %#v", pathIndex, pointIndex, point)
				}
				if point.x < bounds.minX-margin || point.x > bounds.maxX+margin ||
					point.y < bounds.minY-margin || point.y > bounds.maxY+margin {
					t.Fatalf("flattened point %d:%d %#v escaped exact bounds %#v (margin %g)",
						pathIndex, pointIndex, point, bounds, margin)
				}
			}
		}
	})
}

func TestRelativeDrawingCommandsAfterCloseUseSubpathStart(t *testing.T) {
	for _, command := range []string{
		"l3 4",
		"h3",
		"v4",
		"c1 2 3 4 5 6",
		"s3 4 5 6",
		"q1 2 3 4",
		"t3 4",
		"a5 5 0 0 1 10 10",
	} {
		t.Run(command, func(t *testing.T) {
			implicit := "M1 1 L2 1 Z " + command
			explicit := "M1 1 L2 1 Z M1 1 " + command

			got, err := parsePath(implicit)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", implicit, err)
			}
			want, err := parsePath(explicit)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", explicit, err)
			}
			if len(got) != 2 || len(want) != 2 {
				t.Fatalf("subpath counts = (%d, %d), want (2, 2)", len(got), len(want))
			}
			if !got[0].closed || got[1].closed {
				t.Fatalf("closed flags = (%v, %v), want (true, false)", got[0].closed, got[1].closed)
			}
			if got[1].points[0] != (pathPoint{x: 1, y: 1}) {
				t.Fatalf("implicit post-close start = %#v, want (1, 1)", got[1].points[0])
			}
			if len(got[1].points) != len(want[1].points) {
				t.Fatalf("post-close point counts = (%d, %d)", len(got[1].points), len(want[1].points))
			}
			for i := range got[1].points {
				if got[1].points[i] != want[1].points[i] {
					t.Fatalf("post-close point %d = %#v, want %#v", i, got[1].points[i], want[1].points[i])
				}
			}

			gotBounds, err := exactPathBounds(implicit)
			if err != nil {
				t.Fatalf("exactPathBounds(%q): %v", implicit, err)
			}
			wantBounds, err := exactPathBounds(explicit)
			if err != nil {
				t.Fatalf("exactPathBounds(%q): %v", explicit, err)
			}
			if gotBounds != wantBounds {
				t.Fatalf("implicit bounds = %#v, explicit bounds = %#v", gotBounds, wantBounds)
			}
		})
	}
}
