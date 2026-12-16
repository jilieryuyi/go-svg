package svg2image

import (
	"errors"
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