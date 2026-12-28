package svg2image

import (
	"errors"
	"fmt"
	"image/color"
	"math"
	"math/big"
	"reflect"
	"strings"
	"testing"
)

// Consolidated from path_parser_test.go
// --- Consolidated from path_close_curves_test.go ---
func TestCurveAndArcCommandsAfterClosePathStartNewSubpath(t *testing.T) {
	tests := []struct {
		name    string
		command string
		end     pathPoint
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
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 {
		t.Fatalf("got %d subpaths, want 2", len(paths))
	}
	if !paths[0].closed || len(paths[0].points) != 1 {
		t.Fatalf("move-only subpath = %#v, want one-point closed subpath", paths[0])
	}
	if paths[1].closed || len(paths[1].points) != 2 {
		t.Fatalf("post-close subpath = %#v", paths[1])
	}
	if got, want := paths[1].points[0], (pathPoint{x: 1, y: 1}); got != want {
		t.Fatalf("post-close start = %#v, want %#v", got, want)
	}
	if got, want := paths[1].points[1], (pathPoint{x: 2, y: 2}); got != want {
		t.Fatalf("post-close end = %#v, want %#v", got, want)
	}
	bounds, err := exactPathBounds(data)
	if err != nil {
		t.Fatal(err)
	}
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 || bounds.maxX != 2 || bounds.maxY != 2 {
		t.Fatalf("bounds = %#v", bounds)
	}
}

func TestConsecutiveMoveCommandsKeepIndependentSubpaths(t *testing.T) {
	data := "M1 1 M3 4 L5 6"
	paths, err := parsePath(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 {
		t.Fatalf("got %d subpaths, want 2", len(paths))
	}
	if len(paths[0].points) != 1 || paths[0].points[0] != (pathPoint{x: 1, y: 1}) {
		t.Fatalf("first move-only subpath = %#v", paths[0])
	}
	if len(paths[1].points) != 2 || paths[1].points[0] != (pathPoint{x: 3, y: 4}) || paths[1].points[1] != (pathPoint{x: 5, y: 6}) {
		t.Fatalf("second subpath = %#v", paths[1])
	}
	bounds, err := exactPathBounds(data)
	if err != nil {
		t.Fatal(err)
	}
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 || bounds.maxX != 5 || bounds.maxY != 6 {
		t.Fatalf("bounds = %#v", bounds)
	}
}

// --- Consolidated from path_close_followup_test.go ---
func TestDrawingCommandAfterClosePathStartsNewSubpath(t *testing.T) {
	for _, tc := range []struct {
		name    string
		command string
		end     pathPoint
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
	want, err := parsePath("M0 0 C0 10 10 10 10 0 Z C0 0 20 10 30 0")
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
		"M0 0 C10 0 10 10 20 10 C30 10 30 20 40 10 C50 0 50 0 60 10",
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
	t.Run("smooth cubic starts at restored current point", func(t *testing.T) {
		assertPathGeometryEqual(t,
			"M0 0 C10 0 10 10 20 10 Z S30 20 40 10",
			"M0 0 C10 0 10 10 20 10 Z C0 0 30 20 40 10",
		)
	})
	t.Run("smooth quadratic starts at restored current point", func(t *testing.T) {
		assertPathGeometryEqual(t,
			"M0 0 Q10 20 20 0 Z T40 0",
			"M0 0 Q10 20 20 0 Z Q0 0 40 0",
		)
	})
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
	tests := []struct {
		name    string
		command string
	}{
		{name: "cubic", command: "C0 100 100 -100 100 0 "},
		// Repeating an absolute smooth curve with identical endpoints
		// collapses every segment after the first into a degenerate line, so
		// use relative groups that accumulate translation and keep each
		// implicit-start curve genuinely curved.
		{name: "smooth cubic", command: "s100 -100 100 0 "},
		{name: "quadratic", command: "q50 100 100 0 "},
		// Alternate endpoints so reflected T controls form genuinely curved
		// segments; repeated identical endpoints would only exercise a
		// degenerate collinear case and might not reach the aggregate budget.
		{name: "smooth quadratic", command: "T100 0 T100 100 T100 0 "},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := "M0 0 Z " + strings.Repeat(tc.command, 256)
			_, err := parsePathWithTolerance(input, 0.000001)
			if !errors.Is(err, ErrDocumentTooComplex) {
				t.Fatalf("parsePathWithTolerance error = %v, want ErrDocumentTooComplex", err)
			}
		})
	}
}

// An SVG elliptical arc with either radius equal to zero is a straight
// segment; arc flags and x-axis rotation do not change that fallback.
func TestPathArcZeroRadiusFallsBackToLine(t *testing.T) {
	for _, tc := range []struct {
		name, radii string
	}{
		{name: "zero x radius", radii: "0 7"},
		{name: "zero y radius", radii: "7 0"},
		{name: "both radii zero", radii: "0 0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, rotation := range []string{"0", "37", "-123"} {
				for largeArc := 0; largeArc <= 1; largeArc++ {
					for sweep := 0; sweep <= 1; sweep++ {
						name := fmt.Sprintf("rotation=%s largeArc=%d sweep=%d", rotation, largeArc, sweep)
						t.Run(name, func(t *testing.T) {
							data := fmt.Sprintf("M1 2 A%s %s %d %d 20 13", tc.radii, rotation, largeArc, sweep)
							paths, err := parsePath(data)
							if err != nil {
								t.Fatalf("parsePath(%q): %v", data, err)
							}
							if len(paths) != 1 || len(paths[0].points) != 2 {
								t.Fatalf("zero-radius arc geometry = %#v, want one two-point line", paths)
							}
							if got, want := paths[0].points[0], (pathPoint{x: 1, y: 2}); got != want {
								t.Fatalf("line start = %#v, want %#v", got, want)
							}
							if got, want := paths[0].points[1], (pathPoint{x: 20, y: 13}); got != want {
								t.Fatalf("line end = %#v, want %#v", got, want)
							}
							if got, want := paths[0].outgoing[0], (pathPoint{x: 19, y: 11}); got != want {
								t.Fatalf("line tangent = %#v, want %#v", got, want)
							}
						})
					}
				}
			}
		})
	}
}

// An elliptical arc whose endpoint equals its current point is omitted;
// it must not create a duplicate vertex or marker at that position.
// SVG arc flags are single lexical characters, not general numeric values.
// They may be adjacent to each other and to the following coordinate.
func TestPathArcFlagsUseSingleCharacterGrammar(t *testing.T) {
	for _, tc := range []struct {
		name, flags string
	}{
		{name: "zero zero", flags: "00"},
		{name: "zero one", flags: "01"},
		{name: "one zero", flags: "10"},
		{name: "one one", flags: "11"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			compact := "M1 2 A10 5 37 " + tc.flags + "10 13"
			separated := "M1 2 A10 5 37 " + tc.flags[:1] + " " + tc.flags[1:] + " 10 13"
			got, err := parsePath(compact)
			if err != nil {
				t.Fatalf("parse compact flags %q: %v", compact, err)
			}
			want, err := parsePath(separated)
			if err != nil {
				t.Fatalf("parse separated flags %q: %v", separated, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("compact arc flags changed geometry\n got: %#v\nwant: %#v", got, want)
			}
		})
	}
	for _, flag := range []string{"-0", "+0", "+1", "2", "1.0", "0.0", "1e0", "0e0"} {
		t.Run("reject "+flag, func(t *testing.T) {
			data := "M1 2 A10 5 0 " + flag + " 0 20 13"
			if _, err := parsePath(data); err == nil {
				t.Fatalf("parsePath(%q) unexpectedly accepted a non-grammar arc flag", data)
			}
		})
	}
}

func TestPathArcCoincidentEndpointsAreOmitted(t *testing.T) {
	for _, tc := range []struct {
		name, radii string
	}{
		{name: "ordinary radii", radii: "10 5"},
		{name: "zero x radius", radii: "0 5"},
		{name: "zero y radius", radii: "5 0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, rotation := range []string{"0", "37", "-123"} {
				for largeArc := 0; largeArc <= 1; largeArc++ {
					for sweep := 0; sweep <= 1; sweep++ {
						t.Run(fmt.Sprintf("rotation=%s largeArc=%d sweep=%d", rotation, largeArc, sweep), func(t *testing.T) {
							arc := fmt.Sprintf("A%s %s %d %d 1 2", tc.radii, rotation, largeArc, sweep)
							for _, tcPath := range []struct {
								name, data, want string
							}{
								{name: "followed by line", data: "M1 2 " + arc + " L20 13", want: "M1 2 L20 13"},
								{name: "standalone", data: "M1 2 " + arc, want: "M1 2"},
								{name: "after closepath", data: "M1 2 L3 4 Z " + arc + " L20 13", want: "M1 2 L3 4 Z M1 2 L20 13"},
							} {
								t.Run(tcPath.name, func(t *testing.T) {
									got, err := parsePath(tcPath.data)
									if err != nil {
										t.Fatalf("parsePath(%q): %v", tcPath.data, err)
									}
									want, err := parsePath(tcPath.want)
									if err != nil {
										t.Fatalf("parse reference %q: %v", tcPath.want, err)
									}
									if !reflect.DeepEqual(got, want) {
										t.Fatalf("coincident-endpoint arc was not omitted\n got: %#v\nwant: %#v", got, want)
									}
								})
							}
						})
					}
				}
			}
		})
	}
}

// SVG path arc radii are treated as absolute values when either radius is negative.
func TestPathArcNegativeRadiiUseAbsoluteValues(t *testing.T) {
	for _, flags := range []struct {
		name            string
		largeArc, sweep bool
	}{
		{name: "small sweep", largeArc: false, sweep: true},
		{name: "large sweep", largeArc: true, sweep: true},
		{name: "small reverse sweep", largeArc: false, sweep: false},
		{name: "large reverse sweep", largeArc: true, sweep: false},
	} {
		t.Run(flags.name, func(t *testing.T) {
			flagLarge, flagSweep := 0, 0
			if flags.largeArc {
				flagLarge = 1
			}
			if flags.sweep {
				flagSweep = 1
			}
			prefix := fmt.Sprintf("M1 2 A%%s %%s 37 %d %d 20 13", flagLarge, flagSweep)
			positive, err := parsePath(fmt.Sprintf(prefix, "10", "5"))
			if err != nil {
				t.Fatalf("parse positive radii: %v", err)
			}
			for _, tc := range []struct {
				name, rx, ry string
			}{
				{name: "negative x radius", rx: "-10", ry: "5"},
				{name: "negative y radius", rx: "10", ry: "-5"},
				{name: "both negative", rx: "-10", ry: "-5"},
			} {
				t.Run(tc.name, func(t *testing.T) {
					got, parseErr := parsePath(fmt.Sprintf(prefix, tc.rx, tc.ry))
					if parseErr != nil {
						t.Fatalf("parse negative radii: %v", parseErr)
					}
					if !reflect.DeepEqual(got, positive) {
						t.Fatalf("negative arc radii changed path geometry\n got: %#v\nwant: %#v", got, positive)
					}
				})
			}
		})
	}
}

func TestArcToPointsRejectsNonFiniteGeometry(t *testing.T) {
	_, err := arcToPoints(pathPoint{0, 0}, pathPoint{10, 10}, math.Inf(1), 1e308, 0, false, true, 0.25, 4096)
	if err == nil {
		t.Fatal("expected invalid arc geometry error")
	}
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
	if err != nil {
		t.Fatal(err)
	}
	want, err := parsePath("M0 0 C0 10 10 10 10 0 L20 0 C20 0 30 10 40 0")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("smooth cubic after line used stale control point\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestSmoothQuadraticAfterNonCurveCommandDoesNotReflectOldControl(t *testing.T) {
	got, err := parsePath("M0 0 Q10 10 20 0 L30 0 T40 0")
	if err != nil {
		t.Fatal(err)
	}
	want, err := parsePath("M0 0 Q10 10 20 0 L30 0 Q30 0 40 0")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("smooth quadratic after line used stale control point\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestSmoothCurveCommandsStillReflectCompatibleControlPoints(t *testing.T) {
	cubic, err := parsePath("M0 0 C0 10 10 10 10 0 S20 -10 30 0")
	if err != nil {
		t.Fatal(err)
	}
	cubicExplicit, err := parsePath("M0 0 C0 10 10 10 10 0 C10 -10 20 -10 30 0")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cubic, cubicExplicit) {
		t.Fatal("smooth cubic should reflect the preceding cubic control point")
	}

	quadratic, err := parsePath("M0 0 Q10 10 20 0 T40 0")
	if err != nil {
		t.Fatal(err)
	}
	quadraticExplicit, err := parsePath("M0 0 Q10 10 20 0 Q30 -10 40 0")
	if err != nil {
		t.Fatal(err)
	}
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

// Consolidated from path_bounds_test.go
// Consolidated from path_bounds_test.go
func assertNear(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-8 {
		t.Fatalf("got %.12f, want %.12f", got, want)
	}
}

func TestExactPathBoundsCubicBezierExtrema(t *testing.T) {
	b, err := exactPathBounds("M0 0 C0 100 100 100 100 0")
	if err != nil {
		t.Fatal(err)
	}
	assertNear(t, b.minX, 0)
	assertNear(t, b.maxX, 100)
	assertNear(t, b.minY, 0)
	assertNear(t, b.maxY, 75)
}

func TestExactPathBoundsQuadraticBezierExtrema(t *testing.T) {
	b, err := exactPathBounds("M0 0 Q50 100 100 0")
	if err != nil {
		t.Fatal(err)
	}
	assertNear(t, b.minX, 0)
	assertNear(t, b.maxX, 100)
	assertNear(t, b.minY, 0)
	assertNear(t, b.maxY, 50)
}

func TestExactPathBoundsSmoothAndRelativeBezierCommands(t *testing.T) {
	b, err := exactPathBounds("M10 10 c0 40 40 40 40 0 s40 -40 40 0")
	if err != nil {
		t.Fatal(err)
	}
	assertNear(t, b.minX, 10)
	assertNear(t, b.maxX, 90)
	assertNear(t, b.minY, -20)
	assertNear(t, b.maxY, 40)
}

func TestExactPathBoundsRejectsMalformedBezier(t *testing.T) {
	if _, err := exactPathBounds("M0 0 C1 2 3"); err == nil {
		t.Fatal("expected malformed path error")
	}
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
	// Opposite-sign endpoints make the half-chord approach the largest
	// finite float64. Correcting these tiny radii would require a radius
	// larger than MaxFloat64, which cannot be represented.
	err := exactArcBounds(&bounds,
		pathPoint{x: -1.7e308, y: -1.7e308},
		pathPoint{x: 1.7e308, y: 1.7e308},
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
		name     string
		data     string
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
		name           string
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
				paramT := float64(i) / 1000
				u := 1 - paramT
				point := pathPoint{
					x: u*u*u*tc.p0.x + 3*u*u*paramT*tc.p1.x + 3*u*paramT*paramT*tc.p2.x + paramT*paramT*paramT*tc.p3.x,
					y: u*u*u*tc.p0.y + 3*u*u*paramT*tc.p1.y + 3*u*paramT*paramT*tc.p2.y + paramT*paramT*paramT*tc.p3.y,
				}
				if point.x < bounds.minX-1e-9 || point.x > bounds.maxX+1e-9 ||
					point.y < bounds.minY-1e-9 || point.y > bounds.maxY+1e-9 {
					t.Fatalf("sample at t=%g outside analytic bounds: point=%#v bounds=%#v", paramT, point, bounds)
				}
			}
		})
	}
}

// TestQuadraticExtremaBoundsContainSampledCurve verifies that the analytic
// quadratic bounds enclose points evaluated directly from the Bernstein form.
func TestQuadraticExtremaBoundsContainSampledCurve(t *testing.T) {
	cases := []struct {
		name       string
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
		name             string
		start, end       pathPoint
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
				if largeArc {
					name += "/large"
				} else {
					name += "/small"
				}
				if sweep {
					name += "/sweep"
				} else {
					name += "/reverse"
				}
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
		name       string
		start, end pathPoint
		rx, ry     float64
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
func TestExactPathBoundsHandlesLargeFiniteSmoothCubicExtrema(t *testing.T) {
	// Reflecting the previous control point produces 1.5e308, which is still
	// finite. The resulting smooth cubic and its extrema remain representable.
	const data = "M0 0 C0 0 1e307 0 8e307 0 S-1.5e308 0 0 0"
	if _, err := exactPathBounds(data); err != nil {
		t.Fatalf("exactPathBounds rejected finite smooth cubic geometry: %v", err)
	}
}

func TestExactArcBoundsRejectsOverflowingIntermediateProducts(t *testing.T) {
	var bounds floatBounds
	// The corrected radii would exceed MaxFloat64 for this half-chord.
	if err := exactArcBounds(&bounds,
		pathPoint{x: -1.7e308, y: -1.7e308},
		pathPoint{x: 1.7e308, y: 1.7e308},
		1e-308, 1e-308, 0, false, true); err == nil {
		t.Fatal("expected unrepresentable corrected arc radii to be rejected")
	}
}

// Consolidated from path_bounds_numeric_test.go
func TestExactPathBoundsRejectsArcOverflow(t *testing.T) {
	_, err := exactPathBounds("M-1.7e308 -1.7e308 A1e-308 1e-308 0 0 1 1.7e308 1.7e308")
	if err == nil {
		t.Fatal("expected unrepresentable corrected arc bounds to be rejected")
	}
}

func TestExactPathBoundsRejectsRelativeCoordinateOverflow(t *testing.T) {
	_, err := exactPathBounds("M1e308 0 l1e308 0")
	if err == nil {
		t.Fatal("expected overflowing relative coordinate to be rejected")
	}
}

func TestExactPathBoundsRejectsNonFiniteArcRotation(t *testing.T) {
	// 1e308 is finite and is a valid rotation after modulo-360 reduction.
	// Use an exponent that overflows float64 to exercise non-finite input rejection.
	_, err := exactPathBounds("M0 0 A10 10 1e309 0 1 20 0")
	if err == nil {
		t.Fatal("expected non-finite arc rotation to be rejected")
	}
}

// Consolidated from path_bounds_extrema_safety_test.go
func TestExactPathBoundsHandlesLargeFiniteBezierExtremaArithmetic(t *testing.T) {
	// Bezier extrema are convex combinations of finite control points. Large
	// finite controls therefore remain representable; the normalized
	// derivative/root calculations must not reject them as overflowing.
	for _, data := range []string{
		"M0 0 C1.7e308 1.7e308 1.7e308 1.7e308 0 0",
		"M0 0 Q1.7e308 1.7e308 0 0",
	} {
		t.Run(data, func(t *testing.T) {
			if _, err := exactPathBounds(data); err != nil {
				t.Fatalf("exactPathBounds rejected finite Bezier geometry: %v", err)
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
	out := []pathPoint{{0, 0}}
	err := flattenCubic(&out, pathPoint{0, 0}, pathPoint{0, 100}, pathPoint{100, -100}, pathPoint{100, 0}, 0.000001, 0, 2)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("flattenCubic error = %v, want ErrDocumentTooComplex", err)
	}
	if len(out) > 2 {
		t.Fatalf("point count = %d, budget = 2", len(out))
	}
}

func TestFlattenQuadraticEnforcesPointBudgetDuringRecursion(t *testing.T) {
	out := []pathPoint{{0, 0}}
	err := flattenQuadratic(&out, pathPoint{0, 0}, pathPoint{50, 100}, pathPoint{100, 0}, 0.000001, 0, 2)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("flattenQuadratic error = %v, want ErrDocumentTooComplex", err)
	}
	if len(out) > 2 {
		t.Fatalf("point count = %d, budget = 2", len(out))
	}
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
	if err != nil {
		t.Fatalf("tokenizePath returned error: %v", err)
	}
	if len(tokens) != 0 {
		t.Fatalf("token count = %d, want 0", len(tokens))
	}
}

// Consolidated from path_arc_angle_precision_test.go
func TestNearlyCollinearArcVectorsRemainFiniteAndBounded(t *testing.T) {
	cases := []struct {
		name             string
		start, end       pathPoint
		rx, ry, rotation float64
	}{
		{
			name:  "tiny vertical separation",
			start: pathPoint{0, 0}, end: pathPoint{20, 1e-12},
			rx: 10.0000001, ry: 10, rotation: 0,
		},
		{
			name:  "large coordinates with shallow chord",
			start: pathPoint{-1e8, 3}, end: pathPoint{1e8, 3.000001},
			rx: 1e8, ry: 1e8, rotation: 17,
		},
		{
			name:  "almost tangent eccentric ellipse",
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
		name             string
		start, end       pathPoint
		rx, ry, rotation float64
	}{
		{
			name:  "shallow chord",
			start: pathPoint{-1e8, 3},
			end:   pathPoint{1e8, 3.000001},
			rx:    1e8, ry: 1e8, rotation: 17,
		},
		{
			name:  "tiny vertical separation",
			start: pathPoint{0, 0},
			end:   pathPoint{20, 1e-12},
			rx:    10.0000001, ry: 10, rotation: 0,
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
		name             string
		start, end       pathPoint
		rx, ry, rotation float64
		largeArc, sweep  bool
	}{
		{
			name:  "ordinary rotated ellipse",
			start: pathPoint{3, -4}, end: pathPoint{27, 13},
			rx: 18, ry: 9, rotation: 37, sweep: true,
		},
		{
			name:  "highly eccentric ellipse",
			start: pathPoint{0, 0}, end: pathPoint{1e100, 0},
			rx: 1e100, ry: 1e-100, rotation: 0, sweep: true,
		},
		{
			name:  "radius correction just above threshold",
			start: pathPoint{0, 0}, end: pathPoint{20.0000000001, 0},
			rx: 10, ry: 10, rotation: 0, sweep: true,
		},
		{
			name:  "near semicircle with rotation",
			start: pathPoint{-7, 2}, end: pathPoint{7, 2.0000001},
			rx: 7.000001, ry: 3.5, rotation: 89.999, sweep: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tolerance := 0.01
			if tc.name == "highly eccentric ellipse" {
				// This case checks that generated points remain inside the
				// analytic bounds, not sub-centimeter flattening accuracy at
				// a 1e100 coordinate scale. An absolute 0.01 tolerance would
				// require vastly more than maxSVGPathPoints segments.
				tolerance = 1e98
			}
			points, err := arcToPoints(tc.start, tc.end, tc.rx, tc.ry, tc.rotation,
				tc.largeArc, tc.sweep, tolerance, maxSVGPathPoints)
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
		name             string
		start, end       pathPoint
		rx, ry, rotation float64
	}{
		{
			name:  "rotated ellipse",
			start: pathPoint{x: -17, y: 8}, end: pathPoint{x: 29, y: -13},
			rx: 31, ry: 7, rotation: 37,
		},
		{
			name:  "radius correction",
			start: pathPoint{x: 0, y: 0}, end: pathPoint{x: 80, y: 12},
			rx: 9, ry: 4, rotation: 71,
		},
		{
			name:  "high eccentricity",
			start: pathPoint{x: 4, y: -3}, end: pathPoint{x: 44, y: 21},
			rx: 100, ry: 0.25, rotation: -23,
		},
		{
			name:  "large coordinates",
			start: pathPoint{x: -8e199, y: 3e199}, end: pathPoint{x: 7e199, y: -6e199},
			rx: 9e199, ry: 4e199, rotation: 113,
		},
		{
			name:  "small coordinates",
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
		name               string
		xpn, ypn, rxn, ryn float64
		wantX, wantY       float64
	}{
		{
			name: "very small normalized minor axis",
			xpn:  0, ypn: 5e-301, rxn: 1, ryn: 1e-300,
			wantX: math.Sqrt(0.75), wantY: 0,
		},
		{
			name: "very small normalized major axis",
			xpn:  5e-301, ypn: 0, rxn: 1e-300, ryn: 1,
			wantX: 0, wantY: -math.Sqrt(0.75),
		},
		{
			name: "near radius correction boundary",
			xpn:  math.Nextafter(1, 0), ypn: 0, rxn: 1, ryn: 1,
			wantX: 0, wantY: -math.Sqrt((1 - math.Nextafter(1, 0)) * (1 + math.Nextafter(1, 0))),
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

// Consolidated from path_fuzz_test.go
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
func TestArcToPointsHandlesStableExtremeRadii(t *testing.T) {
	const large = 1.7e308
	start, end := pathPoint{x: -1, y: 0}, pathPoint{x: 1, y: 0}
	points, err := arcToPoints(start, end, large, large, 0, false, true, 0.25, 100)
	if err != nil {
		t.Fatalf("arcToPoints rejected finite extreme radii whose arc is within the requested tolerance: %v", err)
	}
	if len(points) == 0 {
		t.Fatal("arcToPoints returned no samples for a non-degenerate arc")
	}
	for i, point := range points {
		if !finitePathPoint(point) {
			t.Fatalf("sample %d is non-finite: %#v", i, point)
		}
	}
	if points[len(points)-1] != end {
		t.Fatalf("last sample = %#v, want endpoint %#v", points[len(points)-1], end)
	}
}

// TestArcToPointsRejectsExcessiveSubdivision ensures the arc tessellator
// reports its complexity limit instead of silently violating the tolerance.
func TestArcToPointsRejectsExcessiveSubdivision(t *testing.T) {
	_, err := arcToPoints(
		pathPoint{x: -1e12, y: 0},
		pathPoint{x: 1e12, y: 0},
		1e12, 1e12, 0, false, true, 0.25, maxSVGPathPoints,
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
		name      string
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

// Consolidated from arc_test.go
func TestExactPathBoundsEllipticalArcSemicircle(t *testing.T) {
	b, err := exactPathBounds("M0 0 A10 10 0 0 1 20 0")
	if err != nil {
		t.Fatal(err)
	}
	assertNear(t, b.minX, 0)
	assertNear(t, b.maxX, 20)
	assertNear(t, b.minY, -10)
	assertNear(t, b.maxY, 0)
}

func TestExactPathBoundsRotatedEllipticalArc(t *testing.T) {
	b, err := exactPathBounds("M-5 0 A10 5 90 0 1 5 0")
	if err != nil {
		t.Fatal(err)
	}
	assertNear(t, b.minX, -5)
	assertNear(t, b.maxX, 5)
	assertNear(t, b.minY, -10)
	assertNear(t, b.maxY, 0)
}

func TestExactPathBoundsArcRadiusCorrection(t *testing.T) {
	b, err := exactPathBounds("M0 0 A5 5 0 0 1 20 0")
	if err != nil {
		t.Fatal(err)
	}
	assertNear(t, b.minX, 0)
	assertNear(t, b.maxX, 20)
	assertNear(t, b.minY, -10)
	assertNear(t, b.maxY, 0)
}

func TestCubicExtremaRootEquation(t *testing.T) {
	var b floatBounds
	addCubicExtremaBounds(&b, pathPoint{0, 0}, pathPoint{0, 100}, pathPoint{100, 100}, pathPoint{100, 0})
	if math.Abs(b.maxY-75) > 1e-8 {
		t.Fatalf("cubic maximum should be 75, got %v", b.maxY)
	}
}

func TestArcRotationNormalizesLargeFiniteDegrees(t *testing.T) {
	for _, rotation := range []string{"1e308", "-1e308"} {
		data := "M0 0 A10 5 " + rotation + " 0 1 20 10"
		paths, err := parsePath(data)
		if err != nil {
			t.Fatalf("parsePath(%q): %v", data, err)
		}
		if len(paths) != 1 || len(paths[0].points) < 2 {
			t.Fatalf("parsePath(%q) returned unexpected geometry: %#v", data, paths)
		}
		for i, point := range paths[0].points {
			if !finitePathPoint(point) {
				t.Fatalf("parsePath(%q) produced non-finite point %d: %#v", data, i, point)
			}
		}
		bounds, err := exactPathBounds(data)
		if err != nil {
			t.Fatalf("exactPathBounds(%q): %v", data, err)
		}
		if !bounds.valid {
			t.Fatalf("exactPathBounds(%q) returned invalid bounds: %#v", data, bounds)
		}
		for _, value := range []float64{bounds.minX, bounds.minY, bounds.maxX, bounds.maxY} {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				t.Fatalf("exactPathBounds(%q) produced non-finite bounds: %#v", data, bounds)
			}
		}
	}
}

func TestExactArcBoundsRotatedEllipseUsesCorrectYExtremum(t *testing.T) {
	const (
		rx  = 10.0
		ry  = 5.0
		phi = math.Pi / 6
	)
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
	if err != nil {
		t.Fatalf("arcToPoints returned error: %v", err)
	}
	if len(points) != 0 {
		t.Fatalf("arc point count = %d, want 0", len(points))
	}
}

// L414 — SVG arc degenerate rendering contract. A zero x- or y-radius
// converts the elliptical arc to a straight segment regardless of the two
// arc flags; coincident endpoints contribute no segment at all.
func TestSVGArcDegenerateRenderingMatchesLineAndNoOp(t *testing.T) {
	for _, radius := range []struct{ name, values string }{
		{name: "zero_x_radius", values: "0 8"},
		{name: "zero_y_radius", values: "8 0"},
	} {
		for _, flags := range []string{"0 0", "0 1", "1 0", "1 1"} {
			t.Run(radius.name+"_flags_"+strings.ReplaceAll(flags, " ", "_"), func(t *testing.T) {
				arc := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M2 3 A` + radius.values + ` 35 ` + flags + ` 12 13" fill="none" stroke="red" stroke-width="1"/></svg>`)
				line := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M2 3 L12 13" fill="none" stroke="red" stroke-width="1"/></svg>`)
				got, err := Render(arc, Options{Width: 20, Height: 20})
				if err != nil {
					t.Fatalf("Render(arc): %v", err)
				}
				want, err := Render(line, Options{Width: 20, Height: 20})
				if err != nil {
					t.Fatalf("Render(line): %v", err)
				}
				if !reflect.DeepEqual(got.Pix, want.Pix) {
					t.Fatalf("zero-radius arc %s with flags %q differs from its required line rendering", radius.name, flags)
				}
			})
		}
	}
	for _, flags := range []string{"0 0", "0 1", "1 0", "1 1"} {
		t.Run("coincident_endpoint_flags_"+strings.ReplaceAll(flags, " ", "_"), func(t *testing.T) {
			arc := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M2 3 A8 5 35 ` + flags + ` 2 3" fill="none" stroke="red" stroke-width="1"/></svg>`)
			move := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M2 3" fill="none" stroke="red" stroke-width="1"/></svg>`)
			got, err := Render(arc, Options{Width: 20, Height: 20})
			if err != nil {
				t.Fatalf("Render(arc): %v", err)
			}
			want, err := Render(move, Options{Width: 20, Height: 20})
			if err != nil {
				t.Fatalf("Render(move): %v", err)
			}
			if !reflect.DeepEqual(got.Pix, want.Pix) {
				t.Fatalf("coincident-endpoint arc with flags %q must be a no-op", flags)
			}
		})
	}
}

// L415 — SVG path arc flags are single-character grammar tokens and may be
// adjacent to each other or to the following coordinate without separators.
func TestSVGArcCompactFlagTokenization(t *testing.T) {
	for _, tc := range []struct {
		name, compact, expanded string
	}{
		{name: "both flags and x coordinate adjacent", compact: "M0 0 A10 8 25 0110 20", expanded: "M0 0 A10 8 25 0 1 10 20"},
		{name: "flags adjacent with signed x coordinate", compact: "M0 0 A10 8 25 01-10 20", expanded: "M0 0 A10 8 25 0 1 -10 20"},
		{name: "relative arc compact flags", compact: "M5 7 a10 8 25 0110 13", expanded: "M5 7 a10 8 25 0 1 10 13"},
		{name: "repeated arc parameter groups", compact: "M0 0 A10 8 25 0110 20 10 8 25 1010 0", expanded: "M0 0 A10 8 25 0 1 10 20 10 8 25 1 0 10 0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.compact)
			if err != nil {
				t.Fatalf("parsePath(compact): %v", err)
			}
			want, err := parsePath(tc.expanded)
			if err != nil {
				t.Fatalf("parsePath(expanded): %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("compact arc path geometry differs from expanded form: got %#v, want %#v", got, want)
			}
		})
	}
}

// L416 — SVG 1.1/2 elliptical-arc radii with a negative sign are interpreted
// by magnitude, not rejected. Verify both parsed geometry and rendered output.
func TestSVGArcNegativeRadiiUseAbsoluteValues(t *testing.T) {
	for _, tc := range []struct {
		name, negative, positive string
	}{
		{name: "negative rx", negative: "M2 3 A-10 8 35 0 1 12 13", positive: "M2 3 A10 8 35 0 1 12 13"},
		{name: "negative ry", negative: "M2 3 A10 -8 35 1 0 12 13", positive: "M2 3 A10 8 35 1 0 12 13"},
		{name: "both radii negative", negative: "M2 3 A-10 -8 35 1 1 12 13", positive: "M2 3 A10 8 35 1 1 12 13"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.negative)
			if err != nil {
				t.Fatalf("parse negative radii: %v", err)
			}
			want, err := parsePath(tc.positive)
			if err != nil {
				t.Fatalf("parse positive radii: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("negative radii geometry = %#v, want absolute-value geometry %#v", got, want)
			}
			gotBounds, err := exactPathBounds(tc.negative)
			if err != nil {
				t.Fatalf("exactPathBounds(negative radii): %v", err)
			}
			wantBounds, err := exactPathBounds(tc.positive)
			if err != nil {
				t.Fatalf("exactPathBounds(positive radii): %v", err)
			}
			if !reflect.DeepEqual(gotBounds, wantBounds) {
				t.Fatalf("negative radii bounds = %#v, want absolute-value bounds %#v", gotBounds, wantBounds)
			}
			negativeSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24"><path d="` + tc.negative + `" fill="none" stroke="red" stroke-width="1"/></svg>`)
			positiveSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24"><path d="` + tc.positive + `" fill="none" stroke="red" stroke-width="1"/></svg>`)
			negativeImage, err := Render(negativeSVG, Options{Width: 24, Height: 24})
			if err != nil {
				t.Fatalf("Render(negative radii): %v", err)
			}
			positiveImage, err := Render(positiveSVG, Options{Width: 24, Height: 24})
			if err != nil {
				t.Fatalf("Render(positive radii): %v", err)
			}
			if !reflect.DeepEqual(negativeImage.Pix, positiveImage.Pix) {
				t.Fatal("negative arc radii must render identically to their absolute values")
			}
		})
	}
}

// L417 — A subpath with zero total length still paints a round or square
// linecap. With no non-zero segment, SVG 2 defines its effective tangent as +X.
func TestSVGZeroLengthSubpathLineCapRendering(t *testing.T) {
	for _, tc := range []struct {
		name, cap               string
		center, corner, outside bool
	}{
		{name: "butt paints nothing", cap: "butt", center: false, corner: false, outside: false},
		{name: "round paints disk", cap: "round", center: true, corner: false, outside: false},
		{name: "square paints centered square", cap: "square", center: true, corner: true, outside: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M10 10 L10 10" fill="none" stroke="red" stroke-width="6" stroke-linecap="` + tc.cap + `"/></svg>`)
			img, err := Render(svg, Options{Width: 20, Height: 20})
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			alpha := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
			if got := alpha(10, 10) > 0; got != tc.center {
				t.Errorf("center painted = %v, want %v", got, tc.center)
			}
			if got := alpha(7, 7) > 0; got != tc.corner {
				t.Errorf("corner painted = %v, want %v", got, tc.corner)
			}
			if got := alpha(6, 10) > 0; got != tc.outside {
				t.Errorf("outside painted = %v, want %v", got, tc.outside)
			}
		})
	}
}

// L418 — A move followed by closepath is a closed zero-length subpath.
// SVG 2 requires the same round/square cap treatment as an explicit
// zero-length line segment; butt must remain invisible.
func TestSVGClosedZeroLengthSubpathLineCapRendering(t *testing.T) {
	for _, tc := range []struct {
		name, cap      string
		center, corner bool
	}{
		{name: "butt", cap: "butt", center: false, corner: false},
		{name: "round", cap: "round", center: true, corner: false},
		{name: "square", cap: "square", center: true, corner: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M10 10 Z" fill="none" stroke="red" stroke-width="6" stroke-linecap="` + tc.cap + `"/></svg>`)
			img, err := Render(svg, Options{Width: 20, Height: 20})
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			if got := img.RGBAAt(10, 10).A > 0; got != tc.center {
				t.Errorf("center painted = %v, want %v", got, tc.center)
			}
			if got := img.RGBAAt(7, 7).A > 0; got != tc.corner {
				t.Errorf("corner painted = %v, want %v", got, tc.corner)
			}
		})
	}
}

// L458 — repeated relative smooth commands accept compact comma/sign-separated groups.
func TestSVGRepeatedRelativeSmoothCommandsCompactGrammar(t *testing.T) {
	tests := []struct {
		name, compact, expanded string
	}{
		{
			name:     "relative quadratic with comma separators",
			compact:  "m8 40 q8,-32 16,-16 t16,0",
			expanded: "M8 40 Q16 8 24 24 T40 24",
		},
		{
			name:     "relative cubic with comma separators",
			compact:  "m8 12 c8,28 16,28 24,12 s16,-16 24,0",
			expanded: "M8 12 C16 40 24 40 32 24 S48 8 56 24",
		},
		{
			name:     "repeated relative quadratic groups",
			compact:  "M8 40 q8,-32 16,-16 16,0 16,16",
			expanded: "M8 40 Q16 8 24 24 Q40 24 40 40",
		},
		{
			name:     "repeated relative cubic groups",
			compact:  "M8 12 c8,28 16,28 24,12 8,-16 16,-16 24,0",
			expanded: "M8 12 C16 40 24 40 32 24 C40 8 48 8 56 24",
		},
		{
			name:     "compact signed coordinates after smooth command",
			compact:  "M8 40 Q16 8 24 24 t+16-0",
			expanded: "M8 40 Q16 8 24 24 t16 0",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.compact)
			if err != nil {
				t.Fatalf("parse compact path %q: %v", tc.compact, err)
			}
			want, err := parsePath(tc.expanded)
			if err != nil {
				t.Fatalf("parse expanded path %q: %v", tc.expanded, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("compact path parsed as %#v, want %#v", got, want)
			}
		})
	}
}

// L460 — relative moveto after closepath resets smooth-control reflection.
func TestSVGRelativeMovetoResetsSmoothCurveControlState(t *testing.T) {
	tests := []struct {
		name, compact, explicit string
	}{
		{
			name:     "relative quadratic after closed subpath",
			compact:  "M8 12 Q16 40 24 24 Z m32 28 t16-16",
			explicit: "M8 12 Q16 40 24 24 Z M40 40 Q40 40 56 24",
		},
		{
			name:     "relative cubic after closed subpath",
			compact:  "M8 12 C16 40 24 40 32 24 Z m32 28 s16-16 24 0",
			explicit: "M8 12 C16 40 24 40 32 24 Z M40 40 C40 40 56 24 64 40",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.compact)
			if err != nil {
				t.Fatalf("parse relative subpath: %v", err)
			}
			want, err := parsePath(tc.explicit)
			if err != nil {
				t.Fatalf("parse explicit subpath: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("relative moveto smooth state parsed as %#v, want %#v", got, want)
			}
		})
	}
}

// L461 — compact smooth-command grammar rejects malformed separators and arity.
func TestSVGCompactSmoothCommandRejectsMalformedArguments(t *testing.T) {
	invalid := []struct {
		name, path string
	}{
		{name: "double comma in T", path: "M0 0 Q1 2 3 4 T5,,6"},
		{name: "comma immediately after T", path: "M0 0 Q1 2 3 4 T,5 6"},
		{name: "trailing comma in T", path: "M0 0 Q1 2 3 4 T5 6,"},
		{name: "incomplete T pair", path: "M0 0 Q1 2 3 4 T5"},
		{name: "double comma in S", path: "M0 0 C1 2 3 4 5 6 S7,,8 9 10"},
		{name: "comma immediately after S", path: "M0 0 C1 2 3 4 5 6 S,7 8 9 10"},
		{name: "trailing comma in S", path: "M0 0 C1 2 3 4 5 6 S7 8 9 10,"},
		{name: "incomplete S group", path: "M0 0 C1 2 3 4 5 6 S7 8 9"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parsePath(tc.path); err == nil {
				t.Fatalf("parsePath(%q) succeeded; expected malformed smooth-command arguments to fail", tc.path)
			}
		})
	}
}

// L462 — SVG number grammar permits sign-delimited and exponent-form coordinates.
func TestSVGPathNumberSeparatorsAndExponents(t *testing.T) {
	tests := []struct {
		name, compact, spaced string
	}{
		{name: "adjacent signed coordinates", compact: "M10-5L20-15", spaced: "M10 -5 L20 -15"},
		{name: "fraction followed by signed fraction", compact: "M.5-.25L1.5-2.5", spaced: "M0.5 -0.25 L1.5 -2.5"},
		{name: "exponent followed by signed exponent", compact: "M1e1-2e0L3E+1-4E-1", spaced: "M10 -2 L30 -0.4"},
		{name: "comma-wsp coordinates", compact: "M1,2L3,4", spaced: "M1 2 L3 4"},
		{name: "mixed relative and absolute smooth commands", compact: "M1 2 Q3 4 5 6t+7-8T2e1,3e1", spaced: "M1 2 Q3 4 5 6 t7 -8 T20 30"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.compact)
			if err != nil {
				t.Fatalf("parse compact %q: %v", tc.compact, err)
			}
			want, err := parsePath(tc.spaced)
			if err != nil {
				t.Fatalf("parse spaced %q: %v", tc.spaced, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("compact numeric syntax parsed as %#v, want %#v", got, want)
			}
		})
	}
}

// L463 — switching curve families clears the unrelated smooth-control point.
func TestSVGCurveFamilyTransitionsResetSmoothControlPoints(t *testing.T) {
	tests := []struct{ name, shorthand, explicit string }{
		{
			name:      "cubic then quadratic then T",
			shorthand: "M4 8 C12 32 20 32 28 16 Q36 0 44 16 T60 16",
			explicit:  "M4 8 C12 32 20 32 28 16 Q36 0 44 16 Q52 32 60 16",
		},
		{
			name:      "quadratic then cubic then S",
			shorthand: "M4 40 Q12 8 20 24 C28 40 36 40 44 24 S60 8 68 24",
			explicit:  "M4 40 Q12 8 20 24 C28 40 36 40 44 24 C52 8 60 8 68 24",
		},
		{
			name:      "arc then quadratic then T",
			shorthand: "M4 8 A12 8 0 0 1 28 16 Q36 32 44 16 T60 16",
			explicit:  "M4 8 A12 8 0 0 1 28 16 Q36 32 44 16 Q52 0 60 16",
		},
		{
			name:      "line then cubic then S",
			shorthand: "M4 8 L20 16 C28 32 36 32 44 16 S60 0 68 16",
			explicit:  "M4 8 L20 16 C28 32 36 32 44 16 C52 0 60 0 68 16",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.shorthand)
			if err != nil {
				t.Fatalf("parse shorthand: %v", err)
			}
			want, err := parsePath(tc.explicit)
			if err != nil {
				t.Fatalf("parse explicit: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("curve-family transition retained stale control point: got %#v, want %#v", got, want)
			}
		})
	}
}

// L464 — closepath, axis-aligned lines, and moveto reset smooth reflection.
func TestSVGNonCurveCommandsResetSmoothControlPoints(t *testing.T) {
	tests := []struct{ name, shorthand, explicit string }{
		{name: "horizontal line before T", shorthand: "M4 8 Q12 32 20 16 H36 T52 16", explicit: "M4 8 Q12 32 20 16 H36 Q36 16 52 16"},
		{name: "vertical line before S", shorthand: "M4 8 C12 32 20 32 28 16 V36 S44 20 52 36", explicit: "M4 8 C12 32 20 32 28 16 V36 C28 36 44 20 52 36"},
		{name: "closepath before T", shorthand: "M4 8 Q12 32 20 16 Z T36 8", explicit: "M4 8 Q12 32 20 16 Z Q4 8 36 8"},
		{name: "absolute moveto before S", shorthand: "M4 8 C12 32 20 32 28 16 M44 36 S60 20 68 36", explicit: "M4 8 C12 32 20 32 28 16 M44 36 C44 36 60 20 68 36"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.shorthand)
			if err != nil {
				t.Fatalf("parse shorthand: %v", err)
			}
			want, err := parsePath(tc.explicit)
			if err != nil {
				t.Fatalf("parse explicit: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("non-curve command retained smooth control state: got %#v, want %#v", got, want)
			}
		})
	}
}

// L465 — absolute and relative smooth commands can alternate in one implicit run.
func TestSVGMixedAbsoluteRelativeSmoothCommandSequences(t *testing.T) {
	tests := []struct{ name, shorthand, explicit string }{
		{
			name:      "quadratic T then relative t then T",
			shorthand: "M4 40 Q12 8 20 24 T36 24 t16 0 T68 24",
			explicit:  "M4 40 Q12 8 20 24 Q28 40 36 24 Q44 8 52 24 Q60 40 68 24",
		},
		{
			name:      "relative t then absolute T then relative t",
			shorthand: "M4 40 q8-32 16-16 t16 0 T52 24 t16 0",
			explicit:  "M4 40 Q12 8 20 24 Q28 40 36 24 Q44 8 52 24 Q60 40 68 24",
		},
		{
			name:      "cubic S then relative s then S",
			shorthand: "M4 12 C12 40 20 40 28 24 S44 8 52 24 s16 16 24 0 S92 8 100 24",
			explicit:  "M4 12 C12 40 20 40 28 24 C36 8 44 8 52 24 C60 40 68 40 76 24 C84 8 92 8 100 24",
		},
		{
			name:      "relative s then absolute S then relative s",
			shorthand: "M4 12 c8 28 16 28 24 12 s16-16 24 0 S68 40 76 24 s16-16 24 0",
			explicit:  "M4 12 C12 40 20 40 28 24 C36 8 44 8 52 24 C60 40 68 40 76 24 C84 8 92 8 100 24",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.shorthand)
			if err != nil {
				t.Fatalf("parse mixed smooth sequence: %v", err)
			}
			want, err := parsePath(tc.explicit)
			if err != nil {
				t.Fatalf("parse explicit curves: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("mixed smooth sequence parsed as %#v, want %#v", got, want)
			}
		})
	}
}

// L466 — malformed SVG numeric tokens must not be partially accepted.
func TestSVGPathRejectsMalformedNumericExponentsAndFractions(t *testing.T) {
	invalid := []struct{ name, path string }{
		{name: "missing exponent digits", path: "M0 0 L1e 2"},
		{name: "missing signed exponent digits", path: "M0 0 L1e+ 2"},
		{name: "repeated exponent sign", path: "M0 0 L1e--2 3"},
		{name: "multiple decimal points", path: "M0 0 L1..2 3"},
		{name: "fraction after exponent", path: "M0 0 L1e2.3 4"},
		{name: "bare decimal point", path: "M0 0 L. 2"},
		{name: "incomplete exponent in smooth command", path: "M0 0 Q1 2 3 4 T5e- 6"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parsePath(tc.path); err == nil {
				t.Fatalf("parsePath(%q) accepted malformed SVG number syntax", tc.path)
			}
		})
	}
}

// L467 — finite SVG coordinates are accepted, while overflowed values are rejected.
func TestSVGPathFiniteCoordinateBoundaries(t *testing.T) {
	t.Run("largest finite exponent coordinate", func(t *testing.T) {
		paths, err := parsePath("M0 0 L1.7976931348623157e308 1.7976931348623157e308")
		if err != nil {
			t.Fatalf("parse largest finite coordinates: %v", err)
		}
		if len(paths) != 1 || len(paths[0].points) < 2 {
			t.Fatalf("parsed paths = %#v, want one finite line subpath", paths)
		}
		for _, point := range paths[0].points {
			if !finitePathPoint(point) {
				t.Fatalf("parser returned non-finite point %#v", point)
			}
		}
	})
	invalid := []struct{ name, path string }{
		{name: "exponent beyond float64 range", path: "M0 0 L1e309 0"},
		{name: "relative x addition overflow", path: "M1e308 0 l1e308 0"},
		{name: "relative y addition overflow", path: "M0 1e308 l0 1e308"},
		{name: "relative moveto addition overflow", path: "M1e308 0 m1e308 0"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parsePath(tc.path); err == nil {
				t.Fatalf("parsePath(%q) accepted a non-finite coordinate", tc.path)
			}
		})
	}
}

// L470 — finite extreme curve coordinates stay finite, and flattening budgets are hard limits.
func TestSVGCurveFlatteningExtremeFiniteCoordinatesAndPointBudgets(t *testing.T) {
	t.Run("quadratic collinear extreme coordinates", func(t *testing.T) {
		out := []pathPoint{}
		err := flattenQuadratic(&out,
			pathPoint{x: 1e300, y: 1e300},
			pathPoint{x: 1.5e300, y: 1.5e300},
			pathPoint{x: 2e300, y: 2e300},
			1, 0, 1)
		if err != nil {
			t.Fatalf("flatten finite collinear quadratic: %v", err)
		}
		if len(out) != 1 || out[0] != (pathPoint{x: 2e300, y: 2e300}) {
			t.Fatalf("quadratic output = %#v, want its single finite endpoint", out)
		}
		if !finitePathPoint(out[0]) {
			t.Fatalf("quadratic emitted non-finite point: %#v", out[0])
		}
	})

	t.Run("cubic collinear extreme coordinates", func(t *testing.T) {
		out := []pathPoint{}
		err := flattenCubic(&out,
			pathPoint{x: -1e300, y: -1e300},
			pathPoint{x: -5e299, y: -5e299},
			pathPoint{x: 5e299, y: 5e299},
			pathPoint{x: 1e300, y: 1e300},
			1, 0, 1)
		if err != nil {
			t.Fatalf("flatten finite collinear cubic: %v", err)
		}
		if len(out) != 1 || out[0] != (pathPoint{x: 1e300, y: 1e300}) {
			t.Fatalf("cubic output = %#v, want its single finite endpoint", out)
		}
		if !finitePathPoint(out[0]) {
			t.Fatalf("cubic emitted non-finite point: %#v", out[0])
		}
	})

	t.Run("quadratic curvature cannot exceed output budget", func(t *testing.T) {
		out := []pathPoint{}
		err := flattenQuadratic(&out,
			pathPoint{x: -1e200, y: 0},
			pathPoint{x: 0, y: 1e200},
			pathPoint{x: 1e200, y: 0},
			1e-200, 0, 4)
		if err != ErrDocumentTooComplex {
			t.Fatalf("quadratic budget error = %v, want ErrDocumentTooComplex", err)
		}
		if len(out) > 4 {
			t.Fatalf("quadratic emitted %d points beyond budget 4", len(out))
		}
	})

	t.Run("cubic curvature cannot exceed output budget", func(t *testing.T) {
		out := []pathPoint{}
		err := flattenCubic(&out,
			pathPoint{x: -1e200, y: 0},
			pathPoint{x: -5e199, y: 1e200},
			pathPoint{x: 5e199, y: -1e200},
			pathPoint{x: 1e200, y: 0},
			1e-200, 0, 4)
		if err != ErrDocumentTooComplex {
			t.Fatalf("cubic budget error = %v, want ErrDocumentTooComplex", err)
		}
		if len(out) > 4 {
			t.Fatalf("cubic emitted %d points beyond budget 4", len(out))
		}
	})

	t.Run("parser accepts finite extreme collinear curves", func(t *testing.T) {
		for _, pathData := range []string{
			"M1e300 1e300 Q1.5e300 1.5e300 2e300 2e300",
			"M-1e300 -1e300 C-5e299 -5e299 5e299 5e299 1e300 1e300",
		} {
			paths, err := parsePath(pathData)
			if err != nil {
				t.Fatalf("parse finite curve %q: %v", pathData, err)
			}
			for _, subpath := range paths {
				for _, point := range subpath.points {
					if !finitePathPoint(point) {
						t.Fatalf("parsePath(%q) emitted non-finite point %#v", pathData, point)
					}
				}
			}
		}
	})
}

// L471 — normalized distance arithmetic preserves finite offsets at extreme scales.
func TestSVGPathPointLineDistanceExtremeFiniteScales(t *testing.T) {
	tests := []struct {
		name              string
		point, start, end pathPoint
		want              float64
	}{
		{
			name:  "horizontal line spanning opposite extremes",
			point: pathPoint{x: 0, y: 1e100},
			start: pathPoint{x: -1e308, y: 0},
			end:   pathPoint{x: 1e308, y: 0},
			want:  1e100,
		},
		{
			name:  "vertical line spanning opposite extremes",
			point: pathPoint{x: -1e100, y: 0},
			start: pathPoint{x: 0, y: -1e308},
			end:   pathPoint{x: 0, y: 1e308},
			want:  1e100,
		},
		{
			name:  "degenerate line with extreme coordinates",
			point: pathPoint{x: 1e100, y: 1e100},
			start: pathPoint{x: -1e308, y: -1e308},
			end:   pathPoint{x: -1e308, y: -1e308},
			want:  math.Hypot(1e308, 1e308),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := pointLineDistance(tc.point, tc.start, tc.end)
			if math.IsNaN(got) || math.IsInf(got, 0) {
				t.Fatalf("pointLineDistance returned non-finite value %v", got)
			}
			tolerance := math.Max(math.Abs(tc.want)*1e-12, 1e-12)
			if math.Abs(got-tc.want) > tolerance {
				t.Fatalf("pointLineDistance = %.17g, want %.17g (tolerance %.3g)", got, tc.want, tolerance)
			}
		})
	}
}

// L471 — depth-limited subdivision must still stop at the caller's point budget.
func TestSVGCurveFlatteningDepthLimitRespectsPointBudget(t *testing.T) {
	t.Run("quadratic", func(t *testing.T) {
		out := []pathPoint{}
		err := flattenQuadratic(&out,
			pathPoint{x: 0, y: 0},
			pathPoint{x: 0.5, y: 1},
			pathPoint{x: 1, y: 0},
			1e-300, 0, 32)
		if err != ErrDocumentTooComplex {
			t.Fatalf("quadratic depth/budget error = %v, want ErrDocumentTooComplex", err)
		}
		if len(out) > 32 {
			t.Fatalf("quadratic emitted %d points beyond budget 32", len(out))
		}
	})

	t.Run("cubic", func(t *testing.T) {
		out := []pathPoint{}
		err := flattenCubic(&out,
			pathPoint{x: 0, y: 0},
			pathPoint{x: 0.25, y: 1},
			pathPoint{x: 0.75, y: -1},
			pathPoint{x: 1, y: 0},
			1e-300, 0, 32)
		if err != ErrDocumentTooComplex {
			t.Fatalf("cubic depth/budget error = %v, want ErrDocumentTooComplex", err)
		}
		if len(out) > 32 {
			t.Fatalf("cubic emitted %d points beyond budget 32", len(out))
		}
	})
}

// L472 — aggregate point-budget arithmetic rejects invalid counts and exact overflow.
func TestSVGPathPointBudgetBoundaries(t *testing.T) {
	tests := []struct {
		name                   string
		pointCount, additional int
		wantExceeded           bool
	}{
		{name: "empty budget", pointCount: 0, additional: 0, wantExceeded: false},
		{name: "first point", pointCount: 0, additional: 1, wantExceeded: false},
		{name: "exact remaining budget", pointCount: maxSVGPathPoints - 1, additional: 1, wantExceeded: false},
		{name: "exact limit with no addition", pointCount: maxSVGPathPoints, additional: 0, wantExceeded: false},
		{name: "one beyond limit", pointCount: maxSVGPathPoints, additional: 1, wantExceeded: true},
		{name: "addition exceeds remaining budget", pointCount: maxSVGPathPoints - 2, additional: 3, wantExceeded: true},
		{name: "negative point count", pointCount: -1, additional: 0, wantExceeded: true},
		{name: "point count already exceeds limit", pointCount: maxSVGPathPoints + 1, additional: 0, wantExceeded: true},
		{name: "negative addition", pointCount: 0, additional: -1, wantExceeded: true},
		{name: "addition exceeds total limit", pointCount: 0, additional: maxSVGPathPoints + 1, wantExceeded: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := pathPointBudgetExceeded(tc.pointCount, tc.additional); got != tc.wantExceeded {
				t.Fatalf("pathPointBudgetExceeded(%d, %d) = %v, want %v", tc.pointCount, tc.additional, got, tc.wantExceeded)
			}
		})
	}
}

// L472 — starting a subpath consumes exactly one unit of the aggregate budget.
func TestSVGPathMovePointConsumesAggregateBudget(t *testing.T) {
	paths := []pathSubpath{}
	count := maxSVGPathPoints - 1
	if _, err := appendMovePath(&paths, pathPoint{x: 1, y: 2}, &count); err != nil {
		t.Fatalf("append final allowed moveto point: %v", err)
	}
	if count != maxSVGPathPoints || len(paths) != 1 || len(paths[0].points) != 1 {
		t.Fatalf("after final allowed moveto: count=%d paths=%#v", count, paths)
	}
	if _, err := appendMovePath(&paths, pathPoint{x: 3, y: 4}, &count); err != ErrDocumentTooComplex {
		t.Fatalf("append moveto beyond aggregate budget error = %v, want ErrDocumentTooComplex", err)
	}
	if count != maxSVGPathPoints || len(paths) != 1 {
		t.Fatalf("rejected moveto changed accounting: count=%d paths=%d", count, len(paths))
	}
}

// L473 — an arc after closepath restores and accounts for the implicit subpath start.
func TestParsePathArcAfterClosePathMatchesExplicitSubpathStart(t *testing.T) {
	tests := []struct {
		name, command string
	}{
		{name: "ordinary arc", command: "A10 10 0 0 1 20 0"},
		{name: "zero-radius arc", command: "A0 10 0 0 1 20 0"},
		{name: "same-endpoint arc", command: "A10 10 0 0 1 0 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			implicit := "M0 0 L10 0 Z " + tc.command
			explicit := "M0 0 L10 0 Z M0 0 " + tc.command
			got, err := parsePath(implicit)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", implicit, err)
			}
			want, err := parsePath(explicit)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", explicit, err)
			}
			if len(got) != 2 || len(want) != 2 {
				t.Fatalf("implicit/explicit subpath counts = %d/%d, want 2/2", len(got), len(want))
			}
			if len(got[1].points) != len(want[1].points) {
				t.Fatalf("implicit/explicit arc point counts = %d/%d", len(got[1].points), len(want[1].points))
			}
			for i := range got[1].points {
				if got[1].points[i] != want[1].points[i] {
					t.Fatalf("implicit/explicit arc point %d = %#v/%#v", i, got[1].points[i], want[1].points[i])
				}
			}
			if len(got[1].points) == 0 || got[1].points[0] != (pathPoint{0, 0}) {
				t.Fatalf("implicit arc start = %#v, want restored closepath point (0, 0)", got[1].points)
			}
		})
	}
}

// L496 — automatic arc radii correction is continuous at the chord feasibility boundary.
func TestCorrectArcRadiiAtChordFeasibilityBoundary(t *testing.T) {
	const rx, ry = 10.0, 2.5
	tests := []struct {
		name      string
		halfChord float64
		wantScale float64
	}{
		{name: "below boundary remains unchanged", halfChord: 9.999999, wantScale: 1},
		{name: "exact boundary remains unchanged", halfChord: 10, wantScale: 1},
		{name: "above boundary scales both radii", halfChord: 10.000001, wantScale: 10.000001 / 10},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotRX, gotRY, err := correctArcRadii(tc.halfChord, 0, rx, ry)
			if err != nil {
				t.Fatalf("correctArcRadii() error = %v", err)
			}
			if !finitePositive(gotRX) || !finitePositive(gotRY) {
				t.Fatalf("corrected radii are invalid: %g, %g", gotRX, gotRY)
			}
			if math.Abs(gotRX/rx-tc.wantScale) > 1e-12 ||
				math.Abs(gotRY/ry-tc.wantScale) > 1e-12 {
				t.Errorf("corrected radii = %g, %g; scale = %g, want %g", gotRX, gotRY, gotRX/rx, tc.wantScale)
			}
		})
	}
}

// L497 — compare automatic radius correction with an independent scaled hypot oracle.
func TestCorrectArcRadiiForTwoComponentRotatedChords(t *testing.T) {
	tests := []struct {
		name           string
		rx, ry         float64
		xRatio, yRatio float64
	}{
		{name: "balanced components below boundary", rx: 10, ry: 2, xRatio: 0.6, yRatio: 0.7},
		{name: "balanced components above boundary", rx: 10, ry: 2, xRatio: 0.800001, yRatio: 0.600001},
		{name: "x normalized component dominates", rx: 1e120, ry: 1e-120, xRatio: 1.000001, yRatio: 1e-6},
		{name: "y normalized component dominates", rx: 1e-120, ry: 1e120, xRatio: 1e-6, yRatio: 1.000001},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			xp, yp := tc.rx*tc.xRatio, tc.ry*tc.yRatio
			// The fixture is parameterized by normalized ellipse coordinates,
			// so this independent oracle avoids reusing production's radius
			// correction and remains safe for extreme eccentricity.
			wantFactor := math.Hypot(tc.xRatio, tc.yRatio)
			if wantFactor < 1 {
				wantFactor = 1
			}
			gotRX, gotRY, err := correctArcRadii(xp, yp, tc.rx, tc.ry)
			if err != nil {
				t.Fatalf("correctArcRadii() error = %v", err)
			}
			if !finitePositive(gotRX) || !finitePositive(gotRY) {
				t.Fatalf("invalid corrected radii: %g, %g", gotRX, gotRY)
			}
			if math.Abs(gotRX/tc.rx-wantFactor) > 1e-11*wantFactor ||
				math.Abs(gotRY/tc.ry-wantFactor) > 1e-11*wantFactor {
				t.Errorf("corrected scale = %g/%g, want %g", gotRX/tc.rx, gotRY/tc.ry, wantFactor)
			}
		})
	}
}

// L503 — valid elliptical arcs remain tessellatable when shared-scale
// normalization underflows the minor radius.
func TestArcToPointsAcrossMinorRadiusRepresentabilityThresholds(t *testing.T) {
	tests := []struct {
		name      string
		rx, ry    float64
		wantRatio float64
	}{
		{name: "smallest normal ratio", rx: 2.2250738585072014e-148, ry: 1e160, wantRatio: 2.2250738585072014e-308},
		{name: "subnormal ratio", rx: 1.1e-148, ry: 1e160, wantRatio: 1.1e-308},
		{name: "deep subnormal ratio", rx: 1e-160, ry: 1e160, wantRatio: 1e-320},
		{name: "least positive subnormal ratio", rx: 5e-164, ry: 1e160, wantRatio: math.SmallestNonzeroFloat64},
		{name: "ratio rounds to zero", rx: 1e-165, ry: 1e160, wantRatio: 0},
	}
	const xRatio, yRatio = 0.5, 0.8
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if ratio := tc.rx / tc.ry; ratio != tc.wantRatio {
				t.Fatalf("minor-radius ratio = %.17g, want %.17g", ratio, tc.wantRatio)
			}
			localX, localY := tc.rx*xRatio, tc.ry*yRatio
			if localX == 0 || localY == 0 {
				t.Fatalf("fixture lost endpoint chord component: local=(%.17g, %.17g)", localX, localY)
			}
			start := pathPoint{x: -localX, y: -localY}
			end := pathPoint{x: localX, y: localY}
			for _, largeArc := range []bool{false, true} {
				for _, sweep := range []bool{false, true} {
					points, err := arcToPoints(start, end, tc.rx, tc.ry, 0, largeArc, sweep, 1e159, 32)
					if err != nil {
						t.Fatalf("arcToPoints(largeArc=%v sweep=%v) error = %v", largeArc, sweep, err)
					}
					if len(points) < 2 {
						t.Fatalf("arcToPoints returned %d point(s), want intermediate tessellation plus endpoint", len(points))
					}
					for i, point := range points {
						if !finitePathPoint(point) {
							t.Errorf("point %d is not finite: %#v", i, point)
						}
					}
					if points[len(points)-1] != end {
						t.Errorf("final point = %#v, want exact endpoint %#v", points[len(points)-1], end)
					}
					if _, err := arcToPoints(start, end, tc.rx, tc.ry, 0, largeArc, sweep, 1e159, 1); err != ErrDocumentTooComplex {
						t.Errorf("one-point budget error = %v, want ErrDocumentTooComplex", err)
					}
				}
			}
		})
	}
}

// L504 — exercise underflow-safe arc tessellation through absolute and
// relative SVG path commands, including radii normalization and following segments.
func TestParsePathArcCommandsAcrossMinorRadiusUnderflow(t *testing.T) {
	tests := []struct {
		name   string
		rx, ry float64
	}{
		{name: "deep subnormal", rx: 1e-160, ry: 1e160},
		{name: "least subnormal", rx: 5e-164, ry: 1e160},
		{name: "normalization underflow", rx: 1e-165, ry: 1e160},
	}
	const xRatio, yRatio = 0.5, 0.8
	for _, tc := range tests {
		for _, largeArc := range []int{0, 1} {
			for _, sweep := range []int{0, 1} {
				for _, relative := range []bool{false, true} {
					name := fmt.Sprintf("%s/large=%d/sweep=%d/relative=%v", tc.name, largeArc, sweep, relative)
					t.Run(name, func(t *testing.T) {
						localX, localY := tc.rx*xRatio, tc.ry*yRatio
						start := pathPoint{x: -localX, y: -localY}
						end := pathPoint{x: localX, y: localY}
						lineEnd := pathPoint{x: end.x, y: end.y + tc.ry*0.1}
						var data string
						if relative {
							data = fmt.Sprintf("M %.17g %.17g a %.17g %.17g 0 %d %d %.17g %.17g l 0 %.17g",
								start.x, start.y, -tc.rx, tc.ry, largeArc, sweep,
								2*localX, 2*localY, tc.ry*0.1)
						} else {
							data = fmt.Sprintf("M %.17g %.17g A %.17g %.17g 0 %d %d %.17g %.17g L %.17g %.17g",
								start.x, start.y, tc.rx, tc.ry, largeArc, sweep,
								end.x, end.y, lineEnd.x, lineEnd.y)
						}
						paths, err := parsePathWithTolerance(data, 1e159)
						if err != nil {
							t.Fatalf("parsePathWithTolerance() error = %v", err)
						}
						if len(paths) != 1 {
							t.Fatalf("subpath count = %d, want 1", len(paths))
						}
						points := paths[0].points
						if len(points) < 3 {
							t.Fatalf("parsed points = %d, want arc tessellation and following line", len(points))
						}
						for i, point := range points {
							if !finitePathPoint(point) {
								t.Errorf("point %d is not finite: %#v", i, point)
							}
						}
						if points[len(points)-2] != end {
							t.Errorf("arc endpoint = %#v, want %#v", points[len(points)-2], end)
						}
						if points[len(points)-1] != lineEnd {
							t.Errorf("following line endpoint = %#v, want %#v", points[len(points)-1], lineEnd)
						}
					})
				}
			}
		}
	}
}

func TestParsePathRotatedArcRemainsFiniteWithTwoAxisChord(t *testing.T) {
	const rx, ry, rotation = 1000.0, 500.0, 31.0
	const xRatio, yRatio = 0.5, 0.8
	phi := rotation * math.Pi / 180
	localX, localY := rx*xRatio, ry*yRatio
	mid := pathPoint{
		x: math.Cos(phi)*localX - math.Sin(phi)*localY,
		y: math.Sin(phi)*localX + math.Cos(phi)*localY,
	}
	start := pathPoint{x: -mid.x, y: -mid.y}
	end := pathPoint{x: mid.x, y: mid.y}
	data := fmt.Sprintf("M %.17g %.17g A %.17g %.17g %.17g 0 1 %.17g %.17g",
		start.x, start.y, rx, ry, rotation, end.x, end.y)
	paths, err := parsePathWithTolerance(data, 100)
	if err != nil {
		t.Fatalf("parsePathWithTolerance(rotated arc) error = %v", err)
	}
	if len(paths) != 1 || len(paths[0].points) < 2 {
		t.Fatalf("parsed paths = %#v, want one tessellated subpath", paths)
	}
	for i, point := range paths[0].points {
		if !finitePathPoint(point) {
			t.Errorf("point %d is not finite: %#v", i, point)
		}
	}
	if got := paths[0].points[len(paths[0].points)-1]; got != end {
		t.Errorf("final endpoint = %#v, want %#v", got, end)
	}
}

// L505 — radius correction must remain scale-consistent when lambda is
// computed through the log-domain path because a direct quotient overflows.
func TestCorrectArcRadiiAcrossExtremeEccentricity(t *testing.T) {
	tests := []struct {
		name           string
		xp, yp, rx, ry float64
	}{
		{name: "ordinary correction", xp: 8, yp: 6, rx: 5, ry: 5},
		{name: "log-domain correction with eccentric radii", xp: 1e160, yp: 2.5e-201, rx: 1e-160, ry: 1e-200},
		{name: "log-domain correction with zero minor chord", xp: 1e160, yp: 0, rx: 1e-160, ry: 1e-200},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotRX, gotRY, err := correctArcRadii(tc.xp, tc.yp, tc.rx, tc.ry)
			if err != nil {
				t.Fatalf("correctArcRadii() error = %v", err)
			}
			if !finitePositive(gotRX) || !finitePositive(gotRY) {
				t.Fatalf("corrected radii are not finite and positive: (%g, %g)", gotRX, gotRY)
			}
			lambda := math.Hypot(tc.xp/gotRX, tc.yp/gotRY)
			if math.IsNaN(lambda) || math.IsInf(lambda, 0) || lambda > 1+1e-12 {
				t.Errorf("corrected endpoint lambda = %.17g, want finite value <= 1", lambda)
			}
			rxScale := math.Log(gotRX) - math.Log(tc.rx)
			ryScale := math.Log(gotRY) - math.Log(tc.ry)
			if math.Abs(rxScale-ryScale) > 1e-12 {
				t.Errorf("radii were not corrected by a common factor: log scales %.17g and %.17g", rxScale, ryScale)
			}
		})
	}
}

func TestArcToPointsAfterExtremeEccentricityRadiusCorrection(t *testing.T) {
	const rx, ry = 1e-160, 1e-200
	const xp, yp = 1e160, 2.5e-201
	start := pathPoint{x: -xp, y: -yp}
	end := pathPoint{x: xp, y: yp}
	for _, largeArc := range []bool{false, true} {
		for _, sweep := range []bool{false, true} {
			points, err := arcToPoints(start, end, rx, ry, 0, largeArc, sweep, 1e159, 64)
			if err != nil {
				t.Fatalf("arcToPoints(largeArc=%v sweep=%v) error = %v", largeArc, sweep, err)
			}
			if len(points) < 2 {
				t.Fatalf("point count = %d, want tessellated arc", len(points))
			}
			for i, point := range points {
				if !finitePathPoint(point) {
					t.Errorf("point %d is not finite: %#v", i, point)
				}
			}
			if points[len(points)-1] != end {
				t.Errorf("final endpoint = %#v, want exact endpoint %#v", points[len(points)-1], end)
			}
		}
	}
}

// L507 — equivalent arcs under common coordinate/radius scaling retain
// normalized geometry and tessellation topology across representable ranges.
func TestArcTessellationIsInvariantUnderCommonScale(t *testing.T) {
	const baseRX, baseRY = 1000.0, 500.0
	const xRatio, yRatio = 0.5, 0.8
	baseStart := pathPoint{-baseRX * xRatio, -baseRY * yRatio}
	baseEnd := pathPoint{baseRX * xRatio, baseRY * yRatio}
	scales := []struct {
		name   string
		factor float64
	}{{"small", 1e-100}, {"unit", 1}, {"large", 1e100}}
	for _, largeArc := range []bool{false, true} {
		for _, sweep := range []bool{false, true} {
			t.Run(fmt.Sprintf("large=%v/sweep=%v", largeArc, sweep), func(t *testing.T) {
				var reference []pathPoint
				for scaleIndex, scale := range scales {
					t.Run(scale.name, func(t *testing.T) {
						factor := scale.factor
						start := pathPoint{baseStart.x * factor, baseStart.y * factor}
						end := pathPoint{baseEnd.x * factor, baseEnd.y * factor}
						points, err := arcToPoints(start, end, baseRX*factor, baseRY*factor, 0, largeArc, sweep, 0.25*factor, 512)
						if err != nil {
							t.Fatalf("arcToPoints() error = %v", err)
						}
						if len(points) < 2 {
							t.Fatalf("point count = %d, want tessellation", len(points))
						}
						for i, point := range points {
							if !finitePathPoint(point) {
								t.Fatalf("point %d is not finite: %#v", i, point)
							}
						}
						if points[len(points)-1] != end {
							t.Fatalf("final endpoint = %#v, want %#v", points[len(points)-1], end)
						}
						normalized := make([]pathPoint, len(points))
						for i, point := range points {
							normalized[i] = pathPoint{point.x / factor, point.y / factor}
						}
						if scaleIndex == 0 {
							reference = normalized
							return
						}
						if len(normalized) != len(reference) {
							t.Fatalf("scaled topology has %d points, reference has %d", len(normalized), len(reference))
						}
						for i := range normalized {
							if math.Hypot(normalized[i].x-reference[i].x, normalized[i].y-reference[i].y) > 1e-8 {
								t.Errorf("normalized point %d = %#v, reference %#v", i, normalized[i], reference[i])
								break
							}
						}
					})
				}
			})
		}
	}
}

// L508 — arc tessellation remains finite on both sides of the chord-diameter
// feasibility boundary, including the exact semicircle case.
func TestArcToPointsNearDiameterFeasibilityBoundary(t *testing.T) {
	const rx, ry = 10.0, 4.0
	tests := []struct {
		name      string
		halfChord float64
	}{
		{name: "just below diameter", halfChord: rx * (1 - 1e-12)},
		{name: "exact diameter", halfChord: rx},
		{name: "just above diameter", halfChord: rx * (1 + 1e-12)},
	}
	for _, tc := range tests {
		for _, largeArc := range []bool{false, true} {
			for _, sweep := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/large=%v/sweep=%v", tc.name, largeArc, sweep), func(t *testing.T) {
					start := pathPoint{-tc.halfChord, 0}
					end := pathPoint{tc.halfChord, 0}
					points, err := arcToPoints(start, end, rx, ry, 0, largeArc, sweep, 0.05, 512)
					if err != nil {
						t.Fatalf("arcToPoints() error = %v", err)
					}
					if len(points) < 2 {
						t.Fatalf("point count = %d, want a tessellated arc", len(points))
					}
					for i, point := range points {
						if !finitePathPoint(point) {
							t.Fatalf("point %d is not finite: %#v", i, point)
						}
					}
					if points[len(points)-1] != end {
						t.Fatalf("final endpoint = %#v, want exact endpoint %#v", points[len(points)-1], end)
					}
				})
			}
		}
	}
}

// L509 — repeated parameter groups are equivalent to explicit command
// repetition for every SVG path command family that accepts parameters.
func TestSVGPathRepeatedParameterGroupsMatchExplicitCommands(t *testing.T) {
	tests := []struct {
		name, compact, explicit string
	}{
		{name: "moveto subsequent pairs become lineto", compact: "M1 2 3 4 5 6", explicit: "M1 2 L3 4 L5 6"},
		{name: "absolute lineto", compact: "M0 0 L2 3 4 5", explicit: "M0 0 L2 3 L4 5"},
		{name: "relative lineto", compact: "M1 1 l2 3 4 5", explicit: "M1 1 l2 3 l4 5"},
		{name: "horizontal lineto", compact: "M0 0 H2 4 6", explicit: "M0 0 H2 H4 H6"},
		{name: "relative vertical lineto", compact: "M0 0 v2 3 4", explicit: "M0 0 v2 v3 v4"},
		{name: "cubic bezier", compact: "M0 0 C1 2 3 4 5 6 7 8 9 10 11 12", explicit: "M0 0 C1 2 3 4 5 6 C7 8 9 10 11 12"},
		{name: "smooth cubic bezier", compact: "M0 0 C1 2 3 4 5 6 S7 8 9 10 11 12 13 14", explicit: "M0 0 C1 2 3 4 5 6 S7 8 9 10 S11 12 13 14"},
		{name: "quadratic bezier", compact: "M0 0 Q1 2 3 4 5 6 7 8", explicit: "M0 0 Q1 2 3 4 Q5 6 7 8"},
		{name: "smooth quadratic bezier", compact: "M0 0 Q1 2 3 4 T5 6 7 8", explicit: "M0 0 Q1 2 3 4 T5 6 T7 8"},
		{name: "elliptical arcs", compact: "M0 0 A5 4 30 0 1 8 9 6 3 45 1 0 12 14", explicit: "M0 0 A5 4 30 0 1 8 9 A6 3 45 1 0 12 14"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.compact)
			if err != nil {
				t.Fatalf("parse compact path %q: %v", tc.compact, err)
			}
			want, err := parsePath(tc.explicit)
			if err != nil {
				t.Fatalf("parse explicit path %q: %v", tc.explicit, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("compact repeated groups = %#v, explicit commands = %#v", got, want)
			}
		})
	}
}

// L509 — SVG number forms and comma-wsp separators are accepted only in
// grammar-valid positions, with malformed or incomplete groups rejected.
func TestSVGPathNumberAndSeparatorGrammarMatrix(t *testing.T) {
	valid := []struct {
		name, compact, explicit string
	}{
		{name: "leading plus and trailing decimal", compact: "M+1. 2.", explicit: "M1 2"},
		{name: "leading decimal and signed fraction", compact: "M.5-.25", explicit: "M0.5 -0.25"},
		{name: "signed exponent forms", compact: "M+1e+2-2E-1", explicit: "M100 -0.2"},
		{name: "comma and whitespace around coordinate separator", compact: "M1 , 2 L3 , 4", explicit: "M1 2 L3 4"},
		{name: "comma-wsp between repeated groups", compact: "M0,0 L1,2, 3,4", explicit: "M0 0 L1 2 L3 4"},
	}
	for _, tc := range valid {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			got, err := parsePath(tc.compact)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.compact, err)
			}
			want, err := parsePath(tc.explicit)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.explicit, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("compact form = %#v, explicit form = %#v", got, want)
			}
		})
	}
	invalid := []struct {
		name, path string
	}{
		{name: "comma immediately after command", path: "M,0 0"},
		{name: "comma before command", path: "M0 0,L1 1"},
		{name: "comma after complete moveto", path: "M0 0,"},
		{name: "comma before closepath", path: "M0 0 L1 1,Z"},
		{name: "comma without following number", path: "M0 0 L1,"},
		{name: "comma between sign and number", path: "M0 0 L+ ,1"},
		{name: "missing digits after decimal", path: "M0 0 L. 1"},
		{name: "missing exponent digits", path: "M0 0 L1e+ 2"},
		{name: "incomplete repeated cubic group", path: "M0 0 C1 2 3 4 5 6 7 8"},
		{name: "incomplete arc flag group", path: "M0 0 A5 4 30 0 1 8"},
	}
	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			got, err := parsePath(tc.path)
			if err == nil {
				t.Fatalf("parsePath(%q) unexpectedly succeeded with %#v", tc.path, got)
			}
			if got != nil {
				t.Fatalf("parsePath(%q) returned partial geometry %#v on error", tc.path, got)
			}
		})
	}
}

// L510 — SVG path numbers retain representable float64 edge values and reject
// values that overflow or underflow the implementation's numeric domain.
func TestSVGPathFloat64RepresentabilityBoundaries(t *testing.T) {
	tests := []struct {
		name, number string
		want         float64
	}{
		{name: "smallest positive subnormal", number: "4.9406564584124654e-324", want: math.SmallestNonzeroFloat64},
		{name: "largest finite", number: "1.7976931348623157e308", want: math.MaxFloat64},
		{name: "negative zero", number: "-0", want: math.Copysign(0, -1)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tokens, err := tokenizePath("M" + tc.number + " 0")
			if err != nil {
				t.Fatalf("tokenizePath(%q): %v", tc.number, err)
			}
			if len(tokens) != 3 || tokens[1].value != tc.want {
				t.Fatalf("parsed number = %#v, want %g", tokens, tc.want)
			}
			if tc.name == "negative zero" && !math.Signbit(tokens[1].value) {
				t.Fatalf("negative zero lost its sign bit")
			}
		})
	}
	for _, tc := range []struct {
		name, number string
	}{
		{name: "positive overflow", number: "1.7976931348623159e308"},
		{name: "negative overflow", number: "-1.7976931348623159e308"},
		{name: "positive underflow", number: "1e-4000"},
		{name: "negative underflow", number: "-1e-4000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tokenizePath("M" + tc.number + " 0"); err == nil {
				t.Fatalf("tokenizePath accepted unrepresentable number %q", tc.number)
			}
		})
	}
}

// L510 — only SVG path command letters and SVG whitespace are accepted as
// lexical separators; unsupported commands and Unicode lookalike whitespace
// must fail rather than being silently normalized.
func TestSVGPathRejectsUnsupportedCommandsAndNonGrammarWhitespace(t *testing.T) {
	invalid := []struct {
		name, path string
	}{
		{name: "unsupported uppercase command", path: "M0 0 R1 2"},
		{name: "unsupported lowercase command", path: "M0 0 r1 2"},
		{name: "non-breaking space", path: "M0\u00a00"},
		{name: "em space", path: "M0\u20030"},
		{name: "form feed", path: "M0\f0"},
		{name: "vertical tab", path: "M0\v0"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parsePath(tc.path); err == nil {
				t.Fatalf("parsePath(%q) accepted non-SVG path syntax", tc.path)
			}
		})
	}
}

// L510 — every parameterized command rejects a truncated final group without
// returning partially parsed path geometry.
func TestSVGPathRejectsTruncatedCommandParameterGroups(t *testing.T) {
	tests := []struct {
		name, suffix string
	}{
		{name: "moveto", suffix: "M1"},
		{name: "lineto", suffix: "L1"},
		{name: "horizontal lineto", suffix: "H"},
		{name: "vertical lineto", suffix: "V"},
		{name: "cubic bezier", suffix: "C1 2 3 4 5"},
		{name: "smooth cubic bezier", suffix: "S1 2 3"},
		{name: "quadratic bezier", suffix: "Q1 2 3"},
		{name: "smooth quadratic bezier", suffix: "T1"},
		{name: "elliptical arc", suffix: "A1 2 3 0 1 4"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := "M0 0 L1 1 " + tc.suffix
			got, err := parsePath(path)
			if err == nil {
				t.Fatalf("parsePath(%q) unexpectedly succeeded with %#v", path, got)
			}
			if got != nil {
				t.Fatalf("parsePath(%q) returned partial geometry %#v on error", path, got)
			}
		})
	}
}

// L511 — repeated closepath commands are idempotent for both spellings and
// must preserve the restored subpath origin for a following relative moveto.
func TestSVGPathRepeatedClosepathStateTransitions(t *testing.T) {
	tests := []struct {
		name, closes string
	}{
		{name: "lowercase repeated", closes: "z z"},
		{name: "uppercase repeated", closes: "Z Z"},
		{name: "lowercase then uppercase", closes: "z Z"},
		{name: "uppercase then lowercase", closes: "Z z"},
		{name: "three mixed closes", closes: "z Z z"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data := "M1 1 L4 1 " + tc.closes + " m2 3 l1 0"
			paths, err := parsePath(data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", data, err)
			}
			if len(paths) != 2 {
				t.Fatalf("subpath count = %d, want 2; paths=%#v", len(paths), paths)
			}
			if !paths[0].closed || paths[1].closed {
				t.Fatalf("closed flags = (%v, %v), want (true, false)", paths[0].closed, paths[1].closed)
			}
			if len(paths[0].points) != 2 {
				t.Fatalf("closed subpath point count = %d, want 2", len(paths[0].points))
			}
			if len(paths[1].points) != 2 {
				t.Fatalf("continuation point count = %d, want 2", len(paths[1].points))
			}
			if got, want := paths[1].points[0], (pathPoint{x: 3, y: 4}); got != want {
				t.Fatalf("relative moveto start = %#v, want restored-origin result %#v", got, want)
			}
			if got, want := paths[1].points[1], (pathPoint{x: 4, y: 4}); got != want {
				t.Fatalf("continuation endpoint = %#v, want %#v", got, want)
			}
			bounds, err := exactPathBounds(data)
			if err != nil {
				t.Fatalf("exactPathBounds(%q): %v", data, err)
			}
			if !bounds.valid || bounds.minX != 1 || bounds.minY != 1 || bounds.maxX != 4 || bounds.maxY != 4 {
				t.Fatalf("bounds = %#v, want [1,1]-[4,4]", bounds)
			}
		})
	}
}

// L512 — command letters may not interrupt an incomplete parameter group;
// each command family must reject the interruption without partial geometry.
func TestSVGPathCommandLettersCannotInterruptParameterGroups(t *testing.T) {
	tests := []struct {
		name, path string
	}{
		{name: "moveto", path: "M0 0 M1"},
		{name: "lineto", path: "M0 0 L1 M2 3"},
		{name: "horizontal lineto", path: "M0 0 H L2 3"},
		{name: "vertical lineto", path: "M0 0 V L2 3"},
		{name: "cubic bezier", path: "M0 0 C1 2 3 4 5 L6 7"},
		{name: "smooth cubic", path: "M0 0 S1 2 3 L4 5"},
		{name: "quadratic bezier", path: "M0 0 Q1 2 3 L4 5"},
		{name: "smooth quadratic", path: "M0 0 T1 L2 3"},
		{name: "elliptical arc", path: "M0 0 A1 2 3 0 1 L4 5"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.path)
			if err == nil {
				t.Fatalf("parsePath(%q) unexpectedly accepted command interruption: %#v", tc.path, got)
			}
			if got != nil {
				t.Fatalf("parsePath(%q) returned partial geometry %#v", tc.path, got)
			}
		})
	}
}

// L512 — after closepath the command state is cleared; numeric data cannot
// silently continue the previous drawing command or create an implicit line.
func TestSVGPathClosepathRequiresNewCommandBeforeFollowingNumbers(t *testing.T) {
	for _, path := range []string{
		"M0 0 L1 1 Z 2 3",
		"M0 0 Z -1 -2",
		"M0 0 L1 1 z .5 .75",
	} {
		t.Run(path, func(t *testing.T) {
			got, err := parsePath(path)
			if err == nil {
				t.Fatalf("parsePath(%q) accepted numeric data after closepath without a command: %#v", path, got)
			}
			if got != nil {
				t.Fatalf("parsePath(%q) returned partial geometry %#v", path, got)
			}
		})
	}
}

// L512 — empty and SVG-whitespace-only path data represent an empty path,
// not a malformed command or a synthetic zero-length subpath.
func TestSVGPathEmptyAndWhitespaceOnlyData(t *testing.T) {
	for _, data := range []string{"", " ", "\t\n\r", " \t\n\r "} {
		t.Run(fmt.Sprintf("%q", data), func(t *testing.T) {
			paths, err := parsePath(data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", data, err)
			}
			if len(paths) != 0 {
				t.Fatalf("parsePath(%q) returned %d subpaths, want none: %#v", data, len(paths), paths)
			}
		})
	}
}

// L513 — compact arc flags are exactly one binary character each and may
// directly abut signed, fractional, or exponent-form endpoint coordinates.
func TestSVGArcCompactFlagCoordinateBoundaryMatrix(t *testing.T) {
	flags := []struct {
		name, large, sweep string
	}{
		{name: "small clockwise", large: "0", sweep: "0"},
		{name: "small counterclockwise", large: "0", sweep: "1"},
		{name: "large clockwise", large: "1", sweep: "0"},
		{name: "large counterclockwise", large: "1", sweep: "1"},
	}
	coordinates := []struct {
		name, compactX, compactY, explicitX, explicitY string
	}{
		{name: "positive integers", compactX: "10", compactY: " 20", explicitX: "10", explicitY: "20"},
		{name: "signed integers", compactX: "-10", compactY: "+20", explicitX: "-10", explicitY: "20"},
		{name: "fractional coordinates", compactX: ".5", compactY: "-.25", explicitX: "0.5", explicitY: "-0.25"},
		{name: "exponent coordinates", compactX: "1e1", compactY: "-2e0", explicitX: "10", explicitY: "-2"},
	}
	for _, flag := range flags {
		for _, coordinate := range coordinates {
			t.Run(flag.name+"/"+coordinate.name, func(t *testing.T) {
				compact := "M0 0 A10 8 30 " + flag.large + flag.sweep + coordinate.compactX + coordinate.compactY
				explicit := "M0 0 A10 8 30 " + flag.large + " " + flag.sweep + " " + coordinate.explicitX + " " + coordinate.explicitY
				got, err := parsePath(compact)
				if err != nil {
					t.Fatalf("parse compact arc %q: %v", compact, err)
				}
				want, err := parsePath(explicit)
				if err != nil {
					t.Fatalf("parse explicit arc %q: %v", explicit, err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("compact arc geometry = %#v, explicit geometry = %#v", got, want)
				}
			})
		}
	}
}

// L513 — arc flags reject values outside the single-character binary grammar,
// including when an invalid digit is adjacent to the next coordinate.
func TestSVGArcCompactFlagsRejectNonBinaryAndMissingValues(t *testing.T) {
	invalid := []struct {
		name, path string
	}{
		{name: "large flag two", path: "M0 0 A10 8 0 2 0 10 20"},
		{name: "sweep flag two", path: "M0 0 A10 8 0 0 2 10 20"},
		{name: "large flag negative", path: "M0 0 A10 8 0 -1 0 10 20"},
		{name: "sweep flag decimal", path: "M0 0 A10 8 0 0 .5 10 20"},
		{name: "missing large flag", path: "M0 0 A10 8 0"},
		{name: "missing sweep flag", path: "M0 0 A10 8 0 0"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.path)
			if err == nil {
				t.Fatalf("parsePath(%q) accepted invalid arc flag syntax: %#v", tc.path, got)
			}
			if got != nil {
				t.Fatalf("parsePath(%q) returned partial geometry %#v", tc.path, got)
			}
		})
	}
}

// L514 — absolute and relative command families must produce identical
// flattened subpaths and exact bounds when their coordinates are equivalent.
func TestSVGPathAbsoluteRelativeCommandFamiliesAreEquivalent(t *testing.T) {
	tests := []struct {
		name, absolute, relative string
	}{
		{name: "moveto and lineto", absolute: "M10 20 L15 25", relative: "M10 20 l5 5"},
		{name: "horizontal lineto", absolute: "M10 20 H15", relative: "M10 20 h5"},
		{name: "vertical lineto", absolute: "M10 20 V25", relative: "M10 20 v5"},
		{name: "cubic bezier", absolute: "M10 20 C12 22 13 23 15 25", relative: "M10 20 c2 2 3 3 5 5"},
		{name: "smooth cubic after cubic", absolute: "M10 20 C12 22 13 23 15 25 S18 28 20 30", relative: "M10 20 c2 2 3 3 5 5 s3 3 5 5"},
		{name: "quadratic bezier", absolute: "M10 20 Q12 24 15 25", relative: "M10 20 q2 4 5 5"},
		{name: "smooth quadratic after quadratic", absolute: "M10 20 Q12 24 15 25 T20 30", relative: "M10 20 q2 4 5 5 t5 5"},
		{name: "elliptical arc", absolute: "M10 20 A8 6 30 0 1 18 25", relative: "M10 20 a8 6 30 0 1 8 5"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.absolute)
			if err != nil {
				t.Fatalf("parse absolute path %q: %v", tc.absolute, err)
			}
			want, err := parsePath(tc.relative)
			if err != nil {
				t.Fatalf("parse relative path %q: %v", tc.relative, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("absolute geometry = %#v, relative geometry = %#v", got, want)
			}
			gotBounds, err := exactPathBounds(tc.absolute)
			if err != nil {
				t.Fatalf("exactPathBounds(%q): %v", tc.absolute, err)
			}
			wantBounds, err := exactPathBounds(tc.relative)
			if err != nil {
				t.Fatalf("exactPathBounds(%q): %v", tc.relative, err)
			}
			if gotBounds != wantBounds {
				t.Fatalf("absolute bounds = %#v, relative bounds = %#v", gotBounds, wantBounds)
			}
		})
	}
}

// L514 — shorthand horizontal/vertical segments and explicit line segments
// are geometrically interchangeable, including repeated parameter groups.
func TestSVGPathHorizontalVerticalCommandsMatchExplicitLines(t *testing.T) {
	tests := []struct {
		name, shorthand, explicit string
	}{
		{name: "absolute horizontal", shorthand: "M2 3 H8", explicit: "M2 3 L8 3"},
		{name: "relative horizontal", shorthand: "M2 3 h6", explicit: "M2 3 l6 0"},
		{name: "absolute vertical", shorthand: "M2 3 V9", explicit: "M2 3 L2 9"},
		{name: "relative vertical", shorthand: "M2 3 v6", explicit: "M2 3 l0 6"},
		{name: "mixed repeated groups", shorthand: "M2 3 H8 V9 h-2 v-3", explicit: "M2 3 L8 3 L8 9 L6 9 L6 6"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.shorthand)
			if err != nil {
				t.Fatalf("parse shorthand %q: %v", tc.shorthand, err)
			}
			want, err := parsePath(tc.explicit)
			if err != nil {
				t.Fatalf("parse explicit lines %q: %v", tc.explicit, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("shorthand geometry = %#v, explicit line geometry = %#v", got, want)
			}
		})
	}
}

// L515 — every arc flag pair has the same geometry in absolute and relative
// form, including the exact endpoint and computed bounds.
func TestSVGArcAbsoluteRelativeGeometryAcrossAllFlags(t *testing.T) {
	for _, large := range []string{"0", "1"} {
		for _, sweep := range []string{"0", "1"} {
			t.Run("large="+large+"/sweep="+sweep, func(t *testing.T) {
				absolute := "M7 11 A9 6 25 " + large + " " + sweep + " 19 18"
				relative := "M7 11 a9 6 25 " + large + " " + sweep + " 12 7"
				got, err := parsePath(absolute)
				if err != nil {
					t.Fatalf("parse absolute arc %q: %v", absolute, err)
				}
				want, err := parsePath(relative)
				if err != nil {
					t.Fatalf("parse relative arc %q: %v", relative, err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("absolute arc geometry = %#v, relative arc geometry = %#v", got, want)
				}
				gotBounds, err := exactPathBounds(absolute)
				if err != nil {
					t.Fatalf("exactPathBounds(%q): %v", absolute, err)
				}
				wantBounds, err := exactPathBounds(relative)
				if err != nil {
					t.Fatalf("exactPathBounds(%q): %v", relative, err)
				}
				if gotBounds != wantBounds {
					t.Fatalf("absolute arc bounds = %#v, relative arc bounds = %#v", gotBounds, wantBounds)
				}
			})
		}
	}
}

// L515 — smooth-curve reflection is retained only after the matching curve
// family; intervening line or other-family commands reset its control point.
func TestSVGPathSmoothCurveReflectionResetsAcrossCommandFamilies(t *testing.T) {
	tests := []struct {
		name, shorthand, explicit string
	}{
		{
			name:      "smooth cubic after line",
			shorthand: "M0 0 C5 10 10 10 15 0 L20 0 S25 10 30 0",
			explicit:  "M0 0 C5 10 10 10 15 0 L20 0 C20 0 25 10 30 0",
		},
		{
			name:      "smooth cubic after quadratic",
			shorthand: "M0 0 Q5 10 10 0 S15 10 20 0",
			explicit:  "M0 0 Q5 10 10 0 C10 0 15 10 20 0",
		},
		{
			name:      "smooth quadratic after line",
			shorthand: "M0 0 Q5 10 10 0 L15 0 T20 0",
			explicit:  "M0 0 Q5 10 10 0 L15 0 Q15 0 20 0",
		},
		{
			name:      "smooth quadratic after cubic",
			shorthand: "M0 0 C5 10 10 10 15 0 T25 0",
			explicit:  "M0 0 C5 10 10 10 15 0 Q15 0 25 0",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertPathGeometryEqual(t, tc.shorthand, tc.explicit)
		})
	}
}

// SVG 2 CSS Geometry Properties: path d.
func TestSVGPathGeometryPropertyCSSPathFunctionOverridesAttribute(t *testing.T) {
	n := &svgNode{name: "path", attrs: map[string]string{
		"d":     "M1 1 H4 V4 H1 Z",
		"style": `d: path("M10 10 H14 V14 H10 Z")`,
	}}
	data, err := svgPathData(n)
	if err != nil {
		t.Fatalf("svgPathData: %v", err)
	}
	if want := "M10 10 H14 V14 H10 Z"; data != want {
		t.Fatalf("resolved path data = %q, want %q", data, want)
	}
	bounds, err := exactPathBounds(data)
	if err != nil {
		t.Fatalf("exactPathBounds: %v", err)
	}
	if !bounds.valid || bounds.minX != 10 || bounds.minY != 10 || bounds.maxX != 14 || bounds.maxY != 14 {
		t.Fatalf("resolved geometry bounds = %#v", bounds)
	}

	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
  <path d="M1 1 H4 V4 H1 Z" style='d: path("M10 10 H14 V14 H10 Z")' fill="red"/>
 </svg>`)
	img, err := Render(svg, Options{Width: 20, Height: 20})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if got := img.RGBAAt(11, 11).A; got == 0 {
		t.Fatal("CSS d path() geometry was not rendered")
	}
	if got := img.RGBAAt(2, 2).A; got != 0 {
		t.Fatalf("presentation-attribute geometry remained visible after CSS override: alpha=%d", got)
	}
}

func TestSVGPathGeometryPropertyNoneAndInvalidPathFunction(t *testing.T) {
	none := &svgNode{name: "path", attrs: map[string]string{
		"d":     "M1 1 H8 V8 H1 Z",
		"style": "d: none",
	}}
	data, err := svgPathData(none)
	if err != nil {
		t.Fatalf("svgPathData(none): %v", err)
	}
	if data != "" {
		t.Fatalf("d:none resolved to %q, want empty geometry", data)
	}

	// CSS declarations with malformed d values are discarded before cascade
	// resolution; the path presentation attribute remains the lower-priority
	// fallback, matching CSS declaration invalidation semantics.
	for _, style := range []string{
		"d: path(unquoted)",
		`d: path("unterminated)`,
		`d: path("M0 0" trailing)`,
	} {
		n := &svgNode{name: "path", attrs: map[string]string{"style": style, "d": "M1 1 H8 V8 H1 Z"}}
		got, err := svgPathData(n)
		if err != nil {
			t.Fatalf("svgPathData(%q): %v", style, err)
		}
		if want := "M1 1 H8 V8 H1 Z"; got != want {
			t.Errorf("invalid CSS d declaration %q = %q, want presentation fallback %q", style, got, want)
		}
	}
}

// Stylesheet rules participate in the SVG 2 CSS Geometry Properties cascade for d.
func TestSVGPathGeometryPropertyStylesheetCascadeAndImportant(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20">
  <style>
   path.css-shape { d: path("M10 2 H16 V8 H10 Z") !important; }
  </style>
  <path class="css-shape" d="M1 2 H7 V8 H1 Z" fill="red"/>
  <path class="css-shape" d="M1 11 H7 V17 H1 Z"
        style='d: path("M20 11 H26 V17 H20 Z") !important' fill="blue"/>
 </svg>`)
	img, err := Render(svg, Options{Width: 32, Height: 20})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if got := img.RGBAAt(12, 4).A; got == 0 {
		t.Fatal("stylesheet d declaration did not override the presentation attribute")
	}
	if got := img.RGBAAt(3, 4).A; got != 0 {
		t.Fatalf("presentation attribute won over stylesheet !important: alpha=%d", got)
	}
	if got := img.RGBAAt(22, 13).A; got == 0 {
		t.Fatal("inline d !important did not override stylesheet d !important")
	}
	if got := img.RGBAAt(12, 13).A; got != 0 {
		t.Fatalf("stylesheet d !important won over inline d !important: alpha=%d", got)
	}
}

func TestSVGPathGeometryPropertyCSSStringEscapesAndNonInheritance(t *testing.T) {
	escaped := &svgNode{name: "path", attrs: map[string]string{
		"style": `d: path("\4D 10 2 H16 V8 H10 Z")`,
	}}
	data, err := svgPathData(escaped)
	if err != nil {
		t.Fatalf("svgPathData(escaped): %v", err)
	}
	if want := "M10 2 H16 V8 H10 Z"; data != want {
		t.Fatalf("CSS-escaped path data = %q, want %q", data, want)
	}

	parent := &svgNode{name: "g", attrs: map[string]string{
		"style": `d: path("M10 2 H16 V8 H10 Z")`,
	}}
	child := &svgNode{name: "path", parent: parent, attrs: map[string]string{
		"d": "M1 2 H7 V8 H1 Z",
	}}
	parent.children = []*svgNode{child}
	childData, err := svgPathData(child)
	if err != nil {
		t.Fatalf("svgPathData(child): %v", err)
	}
	if want := "M1 2 H7 V8 H1 Z"; childData != want {
		t.Fatalf("child inherited non-inherited d property: got %q, want %q", childData, want)
	}
}

// CSS-wide keywords for the non-inherited SVG d geometry property.
func TestSVGPathGeometryPropertyCSSWideKeywords(t *testing.T) {
	tests := []struct {
		name        string
		parentStyle string
		parentD     string
		childStyle  string
		childD      string
		want        string
	}{
		{name: "initial", childStyle: "d: initial", childD: "M1 1 H5 V5 Z", want: ""},
		{name: "unset uses initial for non-inherited d", parentStyle: `d: path("M10 10 H20 V20 Z")`, childStyle: "d: unset", childD: "M1 1 H5 V5 Z", want: ""},
		{name: "inherit explicitly copies parent computed d", parentStyle: `d: path("M10 10 H20 V20 Z")`, childStyle: "d: inherit", childD: "M1 1 H5 V5 Z", want: "M10 10 H20 V20 Z"},
		{name: "revert uses initial user-agent value", childStyle: "d: revert", childD: "M1 1 H5 V5 Z", want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var parent *svgNode
			if tc.parentStyle != "" || tc.parentD != "" {
				parent = &svgNode{name: "g", attrs: map[string]string{"style": tc.parentStyle, "d": tc.parentD}}
			}
			child := &svgNode{name: "path", parent: parent, attrs: map[string]string{"style": tc.childStyle, "d": tc.childD}}
			got, err := svgPathData(child)
			if err != nil {
				t.Fatalf("svgPathData: %v", err)
			}
			if got != tc.want {
				t.Fatalf("computed d = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSVGPathGeometryPropertyExplicitInheritUsesParentPresentationAttribute(t *testing.T) {
	// CSS inherits computed values, including from a parent that acquired its
	// d value through author CSS. The SVG d presentation attribute applies only
	// to <path>, so the parent group supplies d through its style attribute.
	parent := &svgNode{name: "g", attrs: map[string]string{"style": `d: path("M3 4 H9 V10 Z")`}}
	child := &svgNode{name: "path", parent: parent, attrs: map[string]string{"style": "d: inherit", "d": "M0 0 H1 V1 Z"}}
	got, err := svgPathData(child)
	if err != nil {
		t.Fatalf("svgPathData: %v", err)
	}
	if want := "M3 4 H9 V10 Z"; got != want {
		t.Fatalf("inherited computed d = %q, want %q", got, want)
	}
}

func TestSVGPathGeometryPropertyRevertLayerFallsBackToInitialNone(t *testing.T) {
	// Inline style reverting its own stylesheet-unlayered bucket has no lower
	// author declaration on a detached node, so d computes to its initial none.
	n := &svgNode{name: "path", attrs: map[string]string{"style": "d: revert-layer"}}
	got, err := svgPathData(n)
	if err != nil {
		t.Fatalf("svgPathData(revert-layer): %v", err)
	}
	if got != "" {
		t.Fatalf("revert-layer without a lower layer = %q, want empty initial geometry", got)
	}
}

// CSS custom properties used by SVG 2 path geometry d.
func TestSVGPathGeometryPropertyCustomVariables(t *testing.T) {
	tests := []struct {
		name        string
		parentStyle string
		style       string
		want        string
		wantErr     bool
	}{
		{name: "inline custom property", style: `--shape: "M1 2 H8 V9 Z"; d: path(var(--shape))`, want: "M1 2 H8 V9 Z"},
		{name: "fallback", style: `d: path(var(--missing, "M2 3 H9 V10 Z"))`, want: "M2 3 H9 V10 Z"},
		{name: "nested fallback", style: `--outer: var(--missing, var(--inner)); --inner: "M3 4 H10 V11 Z"; d: path(var(--outer))`, want: "M3 4 H10 V11 Z"},
		{name: "inherited custom property", parentStyle: `--shape: "M4 5 H11 V12 Z"`, style: "d: path(var(--shape))", want: "M4 5 H11 V12 Z"},
		{name: "cyclic variable uses fallback", style: `--a: var(--b); --b: var(--a); d: path(var(--a, "M5 6 H12 V13 Z"))`, want: "M5 6 H12 V13 Z"},
		{name: "cyclic variable without fallback resolves to none", style: `--a: var(--a); d: path(var(--a))`, want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var parent *svgNode
			if tc.parentStyle != "" {
				parent = &svgNode{name: "g", attrs: map[string]string{"style": tc.parentStyle}}
			}
			n := &svgNode{name: "path", parent: parent, attrs: map[string]string{"style": tc.style}}
			got, err := svgPathData(n)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected unresolved variable error")
				}
				return
			}
			if err != nil {
				t.Fatalf("svgPathData: %v", err)
			}
			if got != tc.want {
				t.Fatalf("resolved d = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSVGPathGeometryPropertyCustomVariableStylesheetIntegration(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
  <style>
   .shape { --geometry: "M10 10 H16 V16 H10 Z"; d: path(var(--geometry)); }
  </style>
  <path class="shape" d="M1 1 H5 V5 Z" fill="red"/>
 </svg>`)
	img, err := Render(svg, Options{Width: 20, Height: 20})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if got := img.RGBAAt(12, 12).A; got == 0 {
		t.Fatal("stylesheet custom property did not resolve CSS d path geometry")
	}
	if got := img.RGBAAt(2, 2).A; got != 0 {
		t.Fatalf("legacy path attribute remained visible: alpha=%d", got)
	}
}

// CSS d grammar is validated before path-data parsing; malformed declarations
// are ignored, while invalid computed var() substitutions resolve to none.
func TestCSSDDeclarationGrammarAndInvalidComputedValue(t *testing.T) {
	tests := []struct{ name, style, attr, want string }{
		{name: "invalid unquoted path falls back to presentation attribute", style: "d: path(M5 5 H10 V10 Z)", attr: "M1 1 H4 V4 Z", want: "M1 1 H4 V4 Z"},
		{name: "invalid CSS value falls back to earlier inline declaration", style: "d: path(\"M2 2 H8 V8 Z\"); d: path(unquoted)", attr: "M1 1 H4 V4 Z", want: "M2 2 H8 V8 Z"},
		{name: "unresolved var becomes none instead of SVG path data", style: "d: path(var(--missing))", attr: "M1 1 H4 V4 Z", want: ""},
		{name: "valid variable expansion remains CSS path", style: "--shape: \"M3 3 H9 V9 Z\"; d: path(var(--shape))", attr: "M1 1 H4 V4 Z", want: "M3 3 H9 V9 Z"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			n := &svgNode{name: "path", attrs: map[string]string{"style": tc.style, "d": tc.attr}}
			got, err := svgPathData(n)
			if err != nil {
				t.Fatalf("svgPathData: %v", err)
			}
			if got != tc.want {
				t.Fatalf("computed d=%q, want %q", got, tc.want)
			}
		})
	}
}

func TestCSSDDeclarationGrammarValidation(t *testing.T) {
	valid := []string{"none", "path(\"M0 0\")", "path('M0 0')", "path(var(--shape))", "inherit", "initial", "unset", "revert", "revert-layer"}
	for _, value := range valid {
		if !validCSSDDeclaration(value) {
			t.Errorf("valid CSS d value rejected: %q", value)
		}
	}
	invalid := []string{"M0 0", "path(M0 0)", "path(\"M0 0\") trailing", "path()", "url(#shape)", "path(\"unterminated)"}
	for _, value := range invalid {
		if validCSSDDeclaration(value) {
			t.Errorf("invalid CSS d value accepted: %q", value)
		}
	}
}

func TestSVGPathGeometryCustomPropertyCascadeAndEscapedNames(t *testing.T) {
	tests := []struct{ name, parentStyle, style, stylesheet, want string }{
		{name: "inline custom property beats stylesheet normal", style: "--shape: \"M1 1 H4 V4 Z\"; d: path(var(--shape))", stylesheet: ".shape { --shape: \"M5 5 H9 V9 Z\"; }", want: "M1 1 H4 V4 Z"},
		{name: "stylesheet important beats inline normal", style: "--shape: \"M1 1 H4 V4 Z\"; d: path(var(--shape))", stylesheet: ".shape { --shape: \"M5 5 H9 V9 Z\" !important; }", want: "M5 5 H9 V9 Z"},
		{name: "important earlier layer beats later layer", style: "d: path(var(--shape))", stylesheet: "@layer first { .shape { --shape: \"M2 2 H6 V6 Z\" !important; } } @layer second { .shape { --shape: \"M5 5 H9 V9 Z\" !important; } }", want: "M2 2 H6 V6 Z"},
		{name: "escaped custom property reference", style: "d: path(var(--sh\\61 pe))", stylesheet: ".shape { --shape: \"M3 3 H8 V8 Z\"; }", want: "M3 3 H8 V8 Z"},
		{name: "escaped custom property declaration name", style: "d: path(var(--shape))", stylesheet: ".shape { --sh\\61 pe: \"M4 4 H9 V9 Z\"; }", want: "M4 4 H9 V9 Z"},
		{name: "custom property names are case sensitive", style: "--Shape: \"M1 1 H4 V4 Z\"; d: path(var(--shape, \"M6 6 H9 V9 Z\"))", want: "M6 6 H9 V9 Z"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
			if tc.stylesheet != "" {
				style := &svgNode{name: "style", text: tc.stylesheet, parent: root}
				root.children = append(root.children, style)
			}
			n := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape", "style": tc.style}}
			got, err := svgPathData(n)
			if err != nil {
				t.Fatalf("svgPathData: %v", err)
			}
			if got != tc.want {
				t.Fatalf("computed d=%q, want %q", got, tc.want)
			}
		})
	}
}

func TestSVGPathGeometryCustomPropertyCSSWideKeywords(t *testing.T) {
	tests := []struct{ name, parentStyle, style, want string }{
		{name: "unset inherits custom property", parentStyle: "--shape: \"M2 2 H7 V7 Z\"", style: "--shape: unset; d: path(var(--shape))", want: "M2 2 H7 V7 Z"},
		{name: "inherit explicitly inherits custom property", parentStyle: "--shape: \"M3 3 H8 V8 Z\"", style: "--shape: inherit; d: path(var(--shape))", want: "M3 3 H8 V8 Z"},
		{name: "initial makes custom property invalid and uses var fallback", parentStyle: "--shape: \"M2 2 H7 V7 Z\"", style: "--shape: initial; d: path(var(--shape, \"M5 5 H9 V9 Z\"))", want: "M5 5 H9 V9 Z"},
		{name: "initial without fallback invalidates d", style: "--shape: initial; d: path(var(--shape))", want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parent := &svgNode{name: "g", attrs: map[string]string{"style": tc.parentStyle}}
			n := &svgNode{name: "path", parent: parent, attrs: map[string]string{"style": tc.style}}
			got, err := svgPathData(n)
			if err != nil {
				t.Fatalf("svgPathData: %v", err)
			}
			if got != tc.want {
				t.Fatalf("computed d=%q, want %q", got, tc.want)
			}
		})
	}
}

func TestSVGPathGeometryCustomPropertyRevertLayerAndRevert(t *testing.T) {
	tests := []struct{ name, style, stylesheet, parentStyle, want string }{
		{
			name:       "revert-layer reveals previous normal layer",
			style:      "d: path(var(--shape))",
			stylesheet: "@layer base { .shape { --shape: \"M1 1 H4 V4 Z\"; } } @layer override { .shape { --shape: revert-layer; } }",
			want:       "M1 1 H4 V4 Z",
		},
		{
			name:       "revert-layer in unlayered declaration reveals layered value",
			style:      "d: path(var(--shape))",
			stylesheet: "@layer base { .shape { --shape: \"M2 2 H6 V6 Z\"; } } .shape { --shape: revert-layer; }",
			want:       "M2 2 H6 V6 Z",
		},
		{
			name:       "revert removes author origin and activates var fallback",
			style:      "d: path(var(--shape, \"M5 5 H9 V9 Z\"))",
			stylesheet: ".shape { --shape: revert; }",
			want:       "M5 5 H9 V9 Z",
		},
		{
			name:        "revert inherits the parent's computed custom property",
			parentStyle: "--shape: \"M3 3 H8 V8 Z\"",
			style:       "d: path(var(--shape))",
			stylesheet:  ".shape { --shape: revert; }",
			want:        "M3 3 H8 V8 Z",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
			if tc.stylesheet != "" {
				style := &svgNode{name: "style", text: tc.stylesheet, parent: root}
				root.children = append(root.children, style)
			}
			parentNode := &svgNode{name: "g", parent: root, attrs: map[string]string{"style": tc.parentStyle}}
			n := &svgNode{name: "path", parent: parentNode, attrs: map[string]string{"class": "shape", "style": tc.style}}
			got, err := svgPathData(n)
			if err != nil {
				t.Fatalf("svgPathData: %v", err)
			}
			if got != tc.want {
				t.Fatalf("computed d=%q, want %q", got, tc.want)
			}
		})
	}
}

func TestSVGPathGeometryCustomPropertyNestedAndAnonymousLayerRollback(t *testing.T) {
	tests := []struct{ name, style, stylesheet, want string }{
		{
			name:       "nested layer revert-layer reveals sibling in same parent",
			style:      "d: path(var(--shape))",
			stylesheet: "@layer framework { @layer base { .shape { --shape: \"M1 1 H4 V4 Z\"; } } @layer override { .shape { --shape: revert-layer; } } }",
			want:       "M1 1 H4 V4 Z",
		},
		{
			name:       "anonymous layer revert-layer reveals preceding anonymous layer",
			style:      "d: path(var(--shape))",
			stylesheet: "@layer { .shape { --shape: \"M2 2 H6 V6 Z\"; } } @layer { .shape { --shape: revert-layer; } }",
			want:       "M2 2 H6 V6 Z",
		},
		{
			name:       "inline important declaration outranks layered important",
			style:      "--shape: \"M3 3 H8 V8 Z\" !important; d: path(var(--shape))",
			stylesheet: "@layer importantLayer { .shape { --shape: \"M5 5 H9 V9 Z\" !important; } }",
			want:       "M3 3 H8 V8 Z",
		},
		{
			name:       "earlier layer important declaration outranks later layer",
			style:      "d: path(var(--shape))",
			stylesheet: "@layer first { .shape { --shape: \"M1 1 H4 V4 Z\" !important; } } @layer later { .shape { --shape: \"M5 5 H9 V9 Z\" !important; } }",
			want:       "M1 1 H4 V4 Z",
		},
		{
			name:       "layered important declaration outranks unlayered important",
			style:      "d: path(var(--shape))",
			stylesheet: "@layer importantLayer { .shape { --shape: \"M5 5 H9 V9 Z\" !important; } } .shape { --shape: \"M3 3 H8 V8 Z\" !important; }",
			want:       "M5 5 H9 V9 Z",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
			styleNode := &svgNode{name: "style", text: tc.stylesheet, parent: root}
			root.children = append(root.children, styleNode)
			n := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape", "style": tc.style}}
			got, err := svgPathData(n)
			if err != nil {
				t.Fatalf("svgPathData: %v", err)
			}
			if got != tc.want {
				t.Fatalf("computed d=%q, want %q", got, tc.want)
			}
		})
	}
}

func TestStylesheetPropertyCascadeLayerOrdering(t *testing.T) {
	tests := []struct {
		name, stylesheet, want string
		important              bool
	}{
		{
			name:       "normal declarations prefer later layer over earlier layer",
			stylesheet: "@layer first { .shape { fill: red; } } @layer later { .shape { fill: blue; } }",
			want:       "blue",
		},
		{
			name:       "normal unlayered declaration outranks layered declaration",
			stylesheet: "@layer first { .shape { fill: red; } } .shape { fill: blue; }",
			want:       "blue",
		},
		{
			name:       "important declarations prefer earlier layer over later layer",
			stylesheet: "@layer first { .shape { fill: red !important; } } @layer later { .shape { fill: blue !important; } }",
			want:       "red", important: true,
		},
		{
			name:       "layered important declaration outranks unlayered important",
			stylesheet: "@layer first { .shape { fill: red !important; } } .shape { fill: blue !important; }",
			want:       "red", important: true,
		},
		{
			name:       "layer order outranks selector specificity for normal declarations",
			stylesheet: "@layer first { #target { fill: red; } } @layer later { path { fill: blue; } }",
			want:       "blue",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
			style := &svgNode{name: "style", text: tc.stylesheet, parent: root}
			root.children = append(root.children, style)
			n := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape", "id": "target"}}
			got, ok, important, _, _, _, _, _ := stylesheetProperty(n, "fill")
			if !ok {
				t.Fatal("stylesheetProperty did not find fill")
			}
			if got != tc.want {
				t.Fatalf("fill = %q, want %q", got, tc.want)
			}
			if important != tc.important {
				t.Fatalf("important = %v, want %v", important, tc.important)
			}
		})
	}
}

func TestStylesheetPropertyCascadeRollback(t *testing.T) {
	tests := []struct {
		name, stylesheet, want string
		wantOK                 bool
	}{
		{name: "revert-layer exposes previous layer", stylesheet: "@layer base { .shape { fill: red; } } @layer override { .shape { fill: revert-layer; } }", want: "red", wantOK: true},
		{name: "revert-layer skips every declaration in winning layer", stylesheet: "@layer base { .shape { fill: red; } } @layer override { .shape { fill: blue; } .shape { fill: revert-layer; } }", want: "red", wantOK: true},
		{name: "revert removes stylesheet author declaration", stylesheet: ".shape { fill: red; } .shape { fill: revert; }", want: "revert", wantOK: true},
		{name: "revert-layer on unlayered declaration removes unlayered layer", stylesheet: "@layer base { .shape { fill: red; } } .shape { fill: revert-layer; }", want: "red", wantOK: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
			style := &svgNode{name: "style", text: tc.stylesheet, parent: root}
			root.children = append(root.children, style)
			n := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
			got, ok, _, _, _, _, _, _ := stylesheetProperty(n, "fill")
			if ok != tc.wantOK {
				t.Fatalf("found=%v want %v", ok, tc.wantOK)
			}
			if got != tc.want {
				t.Fatalf("fill=%q want %q", got, tc.want)
			}
		})
	}
}

func TestSVGStyleOpacityCSSWideInheritance(t *testing.T) {
	parent := svgStyle{opacity: 0.25, fillOpacity: 0.4}
	tests := []struct {
		name, style                  string
		wantOpacity, wantFillOpacity float64
	}{
		{name: "absent opacity uses initial value while inherited fill opacity remains", wantOpacity: 1, wantFillOpacity: 0.4},
		{name: "opacity inherit explicitly copies parent", style: "opacity: inherit", wantOpacity: 0.25, wantFillOpacity: 0.4},
		{name: "opacity initial uses initial value", style: "opacity: initial", wantOpacity: 1, wantFillOpacity: 0.4},
		{name: "opacity unset uses initial value", style: "opacity: unset", wantOpacity: 1, wantFillOpacity: 0.4},
		{name: "fill opacity unset inherits parent value", style: "fill-opacity: unset", wantOpacity: 1, wantFillOpacity: 0.4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			n := &svgNode{name: "path", attrs: map[string]string{}}
			if tc.style != "" {
				n.attrs["style"] = tc.style
			}
			got := styleFor(n, parent)
			if math.Abs(got.opacity-tc.wantOpacity) > 1e-9 {
				t.Fatalf("opacity=%v want %v", got.opacity, tc.wantOpacity)
			}
			if math.Abs(got.fillOpacity-tc.wantFillOpacity) > 1e-9 {
				t.Fatalf("fill-opacity=%v want %v", got.fillOpacity, tc.wantFillOpacity)
			}
		})
	}
}

func TestSVGStyleStrokeAndVisibilityCSSWideKeywords(t *testing.T) {
	parent := svgStyle{lineCap: "round", lineJoin: "bevel", miterLimit: 7, dashArray: []float64{2, 3}, dashOffset: 5, fillRule: "evenodd", clipRule: "evenodd", visibility: "hidden", nonScalingStroke: true}
	tests := []struct {
		name, style                                string
		wantCap, wantJoin                          string
		wantMiter, wantOffset                      float64
		wantDash                                   []float64
		wantFillRule, wantClipRule, wantVisibility string
		wantNonScaling                             bool
	}{
		{name: "initial restores property initial values", style: "stroke-linecap:initial;stroke-linejoin:initial;stroke-miterlimit:initial;stroke-dasharray:initial;stroke-dashoffset:initial;fill-rule:initial;clip-rule:initial;visibility:initial;vector-effect:initial", wantCap: "butt", wantJoin: "miter", wantMiter: 4, wantOffset: 0, wantFillRule: "nonzero", wantClipRule: "nonzero", wantVisibility: "visible"},
		{name: "unset inherits inherited properties but resets non-inherited vector effect", style: "stroke-linecap:unset;stroke-linejoin:unset;stroke-miterlimit:unset;stroke-dasharray:unset;stroke-dashoffset:unset;fill-rule:unset;clip-rule:unset;visibility:unset;vector-effect:unset", wantCap: "round", wantJoin: "bevel", wantMiter: 7, wantOffset: 5, wantDash: []float64{2, 3}, wantFillRule: "evenodd", wantClipRule: "evenodd", wantVisibility: "hidden"},
		{name: "inherit explicitly copies vector effect too", style: "vector-effect:inherit", wantCap: "round", wantJoin: "bevel", wantMiter: 7, wantOffset: 5, wantDash: []float64{2, 3}, wantFillRule: "evenodd", wantClipRule: "evenodd", wantVisibility: "hidden", wantNonScaling: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			n := &svgNode{name: "path", attrs: map[string]string{"style": tc.style}}
			got := styleFor(n, parent)
			if got.lineCap != tc.wantCap || got.lineJoin != tc.wantJoin || got.miterLimit != tc.wantMiter || got.dashOffset != tc.wantOffset || got.fillRule != tc.wantFillRule || got.clipRule != tc.wantClipRule || got.visibility != tc.wantVisibility || got.nonScalingStroke != tc.wantNonScaling {
				t.Fatalf("computed style mismatch: cap=%q join=%q miter=%v offset=%v fill-rule=%q clip-rule=%q visibility=%q non-scaling=%v", got.lineCap, got.lineJoin, got.miterLimit, got.dashOffset, got.fillRule, got.clipRule, got.visibility, got.nonScalingStroke)
			}
			if len(got.dashArray) != len(tc.wantDash) {
				t.Fatalf("dasharray=%v want %v", got.dashArray, tc.wantDash)
			}
			for i := range tc.wantDash {
				if got.dashArray[i] != tc.wantDash[i] {
					t.Fatalf("dasharray=%v want %v", got.dashArray, tc.wantDash)
				}
			}
		})
	}
}

func TestSVGStylePaintColorAndMarkerCSSWideKeywords(t *testing.T) {
	parent := svgStyle{fill: parseColor("red"), fillRef: "url(#parent-fill)", stroke: parseColor("blue"), strokeRef: "url(#parent-stroke)", currentColor: parseColor("green"), markerStart: "url(#start)", markerMid: "url(#mid)", markerEnd: "url(#end)"}
	tests := []struct {
		name, style                                                               string
		wantFillRef, wantStrokeRef, wantMarkerStart, wantMarkerMid, wantMarkerEnd string
		wantFill, wantStroke, wantColor                                           string
	}{
		{name: "unset inherits paint and current color", style: "fill:unset;stroke:unset;color:unset;marker-start:unset;marker-mid:unset;marker-end:unset", wantFillRef: "url(#parent-fill)", wantStrokeRef: "url(#parent-stroke)", wantMarkerStart: "url(#start)", wantMarkerMid: "url(#mid)", wantMarkerEnd: "url(#end)", wantFill: "red", wantStroke: "blue", wantColor: "green"},
		{name: "initial restores paint and marker initial values", style: "fill:initial;stroke:initial;color:initial;marker-start:initial;marker-mid:initial;marker-end:initial", wantFillRef: "", wantStrokeRef: "", wantMarkerStart: "none", wantMarkerMid: "none", wantMarkerEnd: "none", wantFill: "black", wantStroke: "", wantColor: "black"},
		{name: "explicit inherit restores parent paint and markers", style: "fill:inherit;stroke:inherit;color:inherit;marker-start:inherit;marker-mid:inherit;marker-end:inherit", wantFillRef: "url(#parent-fill)", wantStrokeRef: "url(#parent-stroke)", wantMarkerStart: "url(#start)", wantMarkerMid: "url(#mid)", wantMarkerEnd: "url(#end)", wantFill: "red", wantStroke: "blue", wantColor: "green"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			n := &svgNode{name: "path", attrs: map[string]string{"style": tc.style}}
			got := styleFor(n, parent)
			if got.fillRef != tc.wantFillRef || got.strokeRef != tc.wantStrokeRef || got.markerStart != tc.wantMarkerStart || got.markerMid != tc.wantMarkerMid || got.markerEnd != tc.wantMarkerEnd {
				t.Fatalf("refs/markers: fill=%q stroke=%q markers=%q/%q/%q", got.fillRef, got.strokeRef, got.markerStart, got.markerMid, got.markerEnd)
			}
			sameColor := func(a, b color.Color) bool { return color.NRGBAModel.Convert(a) == color.NRGBAModel.Convert(b) }
			if tc.wantFill != "" && !sameColor(got.fill, parseColor(tc.wantFill)) {
				t.Fatalf("fill=%v want %v", got.fill, parseColor(tc.wantFill))
			}
			if tc.wantStroke == "" {
				if got.stroke != nil {
					t.Fatalf("stroke=%v want nil", got.stroke)
				}
			} else if !sameColor(got.stroke, parseColor(tc.wantStroke)) {
				t.Fatalf("stroke=%v want %v", got.stroke, parseColor(tc.wantStroke))
			}
			if !sameColor(got.currentColor, parseColor(tc.wantColor)) {
				t.Fatalf("currentColor=%v want %v", got.currentColor, parseColor(tc.wantColor))
			}
		})
	}
}

func TestSVGMarkerCascadeCSSWideKeywords(t *testing.T) {
	parent := &svgNode{name: "g", attrs: map[string]string{"marker-start": "url(#parent)"}}
	inherited := markerCascadeProperty(parent, "marker-start", "none")
	if inherited != "url(#parent)" {
		t.Fatalf("parent marker-start=%q want url(#parent)", inherited)
	}
	tests := []struct{ name, value, want string }{{name: "initial", value: "initial", want: "none"}, {name: "unset inherits", value: "unset", want: "url(#parent)"}, {name: "inherit", value: "inherit", want: "url(#parent)"}}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			n := &svgNode{name: "path", parent: parent, attrs: map[string]string{"marker-start": tc.value}}
			if got := markerCascadeProperty(n, "marker-start", inherited); got != tc.want {
				t.Fatalf("marker-start=%q want %q", got, tc.want)
			}
		})
	}
}

func TestSVGMarkerCascadeLayersAndRollback(t *testing.T) {
	tests := []struct {
		name, stylesheet, style, want string
		presentation                  bool
	}{
		{name: "later normal layer wins", stylesheet: "@layer base { .shape { marker-start:url(#base); } } @layer top { .shape { marker-start:url(#top); } }", want: "url(#top)"},
		{name: "earlier important layer wins", stylesheet: "@layer base { .shape { marker-start:url(#base) !important; } } @layer top { .shape { marker-start:url(#top) !important; } }", want: "url(#base)"},
		{name: "important layered declaration beats important unlayered", stylesheet: "@layer base { .shape { marker-start:url(#base) !important; } } .shape { marker-start:url(#plain) !important; }", want: "url(#base)"},
		{name: "revert-layer reveals previous layer", stylesheet: "@layer base { .shape { marker-start:url(#base); } } @layer top { .shape { marker-start:revert-layer; } }", want: "url(#base)"},
		{name: "unlayered revert-layer reveals named layer", stylesheet: "@layer base { .shape { marker-start:url(#base); } } .shape { marker-start:revert-layer; }", want: "url(#base)"},
		{name: "unlayered revert-layer removes presentation hint too", stylesheet: "@layer base { .shape { marker-start:url(#base); } } .shape { marker-start:revert-layer; }", want: "url(#base)", presentation: true},
		{name: "revert-layer removes marker shorthand from winning layer", stylesheet: "@layer base { .shape { marker-start:url(#base); } } @layer top { .shape { marker:url(#top); marker-start:revert-layer; } }", want: "url(#base)"},
		{name: "inline important beats layered important", stylesheet: "@layer base { .shape { marker-start:url(#base) !important; } }", style: "marker-start:url(#inline) !important", want: "url(#inline)"},
		{name: "presentation hint loses to author stylesheet", stylesheet: ".shape { marker-start:url(#css); }", want: "url(#css)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
			if tc.stylesheet != "" {
				root.children = append(root.children, &svgNode{name: "style", text: tc.stylesheet, parent: root})
			}
			attrs := map[string]string{"class": "shape"}
			if tc.style != "" {
				attrs["style"] = tc.style
			}
			if tc.name == "presentation hint loses to author stylesheet" || tc.presentation {
				attrs["marker-start"] = "url(#hint)"
			}
			n := &svgNode{name: "path", parent: root, attrs: attrs}
			if got := markerCascadeProperty(n, "marker-start", "none"); got != tc.want {
				t.Fatalf("marker-start=%q want %q", got, tc.want)
			}
		})
	}
}

// L1161: relative path commands must reject finite operands whose addition
// to the current point overflows float64. Each command family is exercised so
// invalid derived geometry cannot reach bounds calculation or rasterization.
func TestParsePathRejectsRelativeCoordinateOverflowAcrossCommandFamilies(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "lineto", data: "M1e308 0 l1e308 0"},
		{name: "horizontal lineto", data: "M1e308 0 h1e308"},
		{name: "vertical lineto", data: "M0 1e308 v1e308"},
		{name: "quadratic control point", data: "M1e308 0 q1e308 0 0 0"},
		{name: "cubic control point", data: "M1e308 0 c1e308 0 0 0 0 0"},
		{name: "arc endpoint", data: "M1e308 0 a1 1 0 0 1 1e308 0"},
		{name: "relative moveto after close", data: "M1e308 0 L1e308 1 Z m1e308 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if paths, err := parsePath(tc.data); err == nil {
				t.Fatalf("parsePath(%q) succeeded with overflowing derived coordinates: %#v", tc.data, paths)
			}
		})
	}
}

// L1161: textual NaN/Inf spellings, hexadecimal floats, and decimal exponents
// outside float64 range are not valid SVG path numbers.
func TestTokenizePathRejectsNonSVGAndNonFiniteNumericForms(t *testing.T) {
	for _, number := range []string{
		"NaN", "Inf", "Infinity", "-Infinity", "0x1p4", "1e309", "-1e309",
	} {
		t.Run(number, func(t *testing.T) {
			if tokens, err := tokenizePath("M" + number + " 0"); err == nil {
				t.Fatalf("tokenizePath accepted non-SVG or non-finite number %q: %#v", number, tokens)
			}
		})
	}
}

// L1449: arc flattening must honor both its bounded tessellation budget (the
// caller's remaining point budget, ultimately bounded by the aggregate path
// point budget) and its tolerance. The ordinary display pass can remain usable
// when a tighter pathLength-only precision pass exceeds the aggregate path
// point budget.
func TestSVGArcSamplingBudgetBoundaryAndMeasurementTolerance(t *testing.T) {
	const radius = 1e6
	const halfCircle = math.Pi
	const arc = "M-10000000000 0 A10000000000 10000000000 0 0 1 10000000000 0"

	// Derive a tolerance that requires just under 4096 steps. This leaves a
	// small numerical margin while still exercising the hard ceiling.
	boundaryTolerance := 2 * radius * math.Pow(math.Sin(halfCircle/(4*4096)), 2) * 1.000001
	points, err := arcToPoints(
		pathPoint{x: -radius, y: 0}, pathPoint{x: radius, y: 0},
		radius, radius, 0, false, true, boundaryTolerance, 4096,
	)
	if err != nil {
		t.Fatalf("arc at the 4096-step boundary: %v", err)
	}
	if len(points) != 4096 {
		t.Fatalf("boundary arc produced %d points, want 4096", len(points))
	}

	if _, err := arcToPoints(
		pathPoint{x: -radius, y: 0}, pathPoint{x: radius, y: 0},
		radius, radius, 0, false, true, boundaryTolerance, 4095,
	); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("arc with 4095-point caller budget error = %v, want ErrDocumentTooComplex", err)
	}
	if _, err := arcToPoints(
		pathPoint{x: -radius, y: 0}, pathPoint{x: radius, y: 0},
		radius, radius, 0, false, true, boundaryTolerance*0.99, 4096,
	); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("arc requiring more than 4096 steps error = %v, want ErrDocumentTooComplex", err)
	}

	// The normal display tolerance is intentionally coarser than the
	// pathLength measurement tolerance. The latter may hit the bounded
	// tessellation ceiling; the renderer must retain the successful display
	// geometry rather than rejecting the otherwise renderable path.
	display, displayErr := parsePathWithTolerance(arc, 0.25)
	if displayErr != nil {
		t.Fatalf("normal display tessellation unexpectedly failed: %v", displayErr)
	}
	if _, measureErr := parsePathWithTolerance(arc, 0.01); !errors.Is(measureErr, ErrDocumentTooComplex) {
		t.Fatalf("tight pathLength measurement error = %v, want ErrDocumentTooComplex", measureErr)
	}
	if len(display) != 1 || len(display[0].points) == 0 {
		t.Fatalf("normal display tessellation returned no usable geometry: %#v", display)
	}
}

// L1449: extreme but finite affine magnification must fail through the
// documented complexity limit rather than produce non-finite arc samples.
func TestSVGArcSamplingExtremeFiniteTransformBudget(t *testing.T) {
	const radius = 1e6
	const extremeScale = 1e300
	localTolerance := 0.25 / extremeScale
	if localTolerance <= 0 || math.IsInf(localTolerance, 0) || math.IsNaN(localTolerance) {
		t.Fatalf("test precondition produced invalid local tolerance: %g", localTolerance)
	}
	_, err := parsePathWithTolerance(
		"M-1000000 0 A1000000 1000000 0 0 1 1000000 0",
		localTolerance,
	)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("extreme finite transform parse error = %v, want ErrDocumentTooComplex", err)
	}
}

// L1458: the parser must pass the remaining aggregate path-point budget
// into each arc tessellation, not just enforce the limit after appending it.
func TestParsePathEnforcesAggregateArcPointBudget(t *testing.T) {
	const radius = 1e6
	const halfCircle = math.Pi
	boundaryTolerance := 2 * radius * math.Pow(math.Sin(halfCircle/(4*4096)), 2) * 1.000001

	var data strings.Builder
	fmt.Fprintf(&data, "M-%g 0", radius)
	// Each half-circle consumes 4096 flattened points. The initial moveto
	// consumes one more, so the 256th arc has only 4095 points remaining.
	for i := 0; i < 256; i++ {
		end := radius
		if i%2 == 1 {
			end = -radius
		}
		fmt.Fprintf(&data, " A%g %g 0 0 1 %g 0", radius, radius, end)
	}

	paths, err := parsePathWithTolerance(data.String(), boundaryTolerance)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("aggregate arc point-budget error = %v, want ErrDocumentTooComplex", err)
	}
	if paths != nil {
		t.Fatalf("rejected path returned partial geometry: %d subpaths", len(paths))
	}
}

// L1459: arc tessellation and curve flattening share one aggregate path budget.
func TestParsePathEnforcesAggregateMixedCurvePointBudget(t *testing.T) {
	const radius = 1e6
	boundaryTolerance := 2 * radius * math.Pow(math.Sin(math.Pi/(4*4096)), 2) * 1.000001

	var data strings.Builder
	fmt.Fprintf(&data, "M-%g 0", radius)
	// The moveto plus 255 half-circle arcs consume 1,044,481 points,
	// leaving only 4,095 points for the following cubic curve.
	for i := 0; i < 255; i++ {
		end := radius
		if i%2 == 1 {
			end = -radius
		}
		fmt.Fprintf(&data, " A%g %g 0 0 1 %g 0", radius, radius, end)
	}
	// This high-curvature cubic requires substantially more than the
	// remaining budget at the same flattening tolerance.
	fmt.Fprintf(&data, " C%g 1e9 %g 1e9 %g 0", radius, -radius, -radius)

	paths, err := parsePathWithTolerance(data.String(), boundaryTolerance)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("mixed arc/curve point-budget error = %v, want ErrDocumentTooComplex", err)
	}
	if paths != nil {
		t.Fatalf("rejected mixed path returned partial geometry: %d subpaths", len(paths))
	}
}

// L1460: quadratic flattening must not silently accept an unmet tolerance
// when the subdivision depth limit is reached.
func TestFlattenQuadraticRejectsUnmetToleranceAtDepthLimit(t *testing.T) {
	out := []pathPoint{{0, 0}}
	err := flattenQuadratic(
		&out,
		pathPoint{0, 0},
		pathPoint{0.5, 1},
		pathPoint{1, 0},
		1e-300,
		0,
		maxSVGPathPoints,
	)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("quadratic depth-limit error = %v, want ErrDocumentTooComplex", err)
	}
	if len(out) > maxSVGPathPoints {
		t.Fatalf("quadratic emitted %d points beyond budget %d", len(out), maxSVGPathPoints)
	}
}

// L1461: a quadratic that meets tolerance at the depth cap is still valid;
// only an unmet tolerance should be rejected at that cap.
func TestFlattenQuadraticAcceptsToleranceAtDepthLimit(t *testing.T) {
	out := []pathPoint{}
	err := flattenQuadratic(
		&out,
		pathPoint{0, 0},
		pathPoint{0.5, 1},
		pathPoint{1, 0},
		2,
		18,
		1,
	)
	if err != nil {
		t.Fatalf("quadratic meeting tolerance at depth limit: %v", err)
	}
	if len(out) != 1 || out[0] != (pathPoint{1, 0}) {
		t.Fatalf("flattened output = %#v, want one exact endpoint", out)
	}
}

// L1461: a moveto's initial point is charged once, by appendMovePath;
// the parser's post-command accounting must not charge it a second time.
func TestParsePathMovetoProducesOneInitialGeometryPoint(t *testing.T) {
	paths, err := parsePath("M3 4")
	if err != nil {
		t.Fatalf("parsePath moveto: %v", err)
	}
	if len(paths) != 1 || len(paths[0].points) != 1 ||
		paths[0].points[0] != (pathPoint{3, 4}) {
		t.Fatalf("moveto geometry = %#v, want one initial point", paths)
	}
}

// L1462: arc-generated points and explicit line endpoints share one exact
// aggregate budget; the next endpoint must fail without returning geometry.
func TestParsePathAcceptsExactAggregatePointBudgetAfterArcs(t *testing.T) {
	const radius = 1e6
	boundaryTolerance := 2 * radius * math.Pow(math.Sin(math.Pi/(4*4096)), 2) * 1.000001

	var data strings.Builder
	fmt.Fprintf(&data, "M-%g 0", radius)
	for i := 0; i < 255; i++ {
		end := radius
		if i%2 == 1 {
			end = -radius
		}
		fmt.Fprintf(&data, " A%g %g 0 0 1 %g 0", radius, radius, end)
	}
	// Moveto + 255 arcs consume 1,044,481 points; 4,093 line
	// endpoints bring the geometry to maxSVGPathPoints-2.
	for i := 0; i < 4093; i++ {
		data.WriteString(" L1 1")
	}
	// The coincident arc after Z is omitted as a segment, but the drawing
	// command resumes from the closepath current point and creates the
	// implicit subpath's initial moveto point, consuming one aggregate slot.
	data.WriteString(" Z A5 5 0 0 1 -1000000 0")

	paths, err := parsePathWithTolerance(data.String(), boundaryTolerance)
	if err != nil {
		t.Fatalf("path after omitted coincident arc: %v", err)
	}
	totalPoints := 0
	for _, path := range paths {
		totalPoints += len(path.points)
	}
	if len(paths) != 2 || totalPoints != maxSVGPathPoints-1 ||
		!paths[0].closed || paths[1].closed || len(paths[1].points) != 1 {
		t.Fatalf("geometry after omitted arc: subpaths=%d points=%d closed=%v continuation=%d, want 2/%d/true/1",
			len(paths), totalPoints, len(paths) > 0 && paths[0].closed,
			func() int {
				if len(paths) < 2 {
					return 0
				}
				return len(paths[1].points)
			}(),
			maxSVGPathPoints-1)
	}

	// The following line adds only its endpoint to the already-created
	// implicit subpath, consuming the final remaining aggregate slot.
	data.WriteString(" L3 3")
	paths, err = parsePathWithTolerance(data.String(), boundaryTolerance)
	if err != nil {
		t.Fatalf("path at exact aggregate point budget after closepath: %v", err)
	}
	totalPoints = 0
	for _, path := range paths {
		totalPoints += len(path.points)
	}
	if len(paths) != 2 || totalPoints != maxSVGPathPoints || !paths[0].closed || len(paths[1].points) != 2 {
		t.Fatalf("exact-budget geometry after closepath: subpaths=%d points=%d closed=%v continuation-points=%d, want 2/%d/true/2",
			len(paths), totalPoints, len(paths) > 0 && paths[0].closed,
			func() int {
				if len(paths) < 2 {
					return 0
				}
				return len(paths[1].points)
			}(), maxSVGPathPoints)
	}

	data.WriteString(" L4 4")
	paths, err = parsePathWithTolerance(data.String(), boundaryTolerance)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("one point beyond aggregate budget error = %v, want ErrDocumentTooComplex", err)
	}
	if paths != nil {
		t.Fatalf("over-budget path returned partial geometry: %d subpaths", len(paths))
	}
}

// L1463: a coincident-endpoint arc after closepath is omitted as a segment,
// while the drawing command still starts an implicit subpath at the restored
// current point, for either absolute or relative syntax.
func TestParsePathOmitsCoincidentArcAfterClosepath(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "absolute", data: "M0 0 L10 0 Z A5 5 0 0 1 0 0"},
		{name: "relative", data: "M0 0 L10 0 Z a5 5 0 0 1 0 0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := parsePath(tt.data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tt.data, err)
			}
			if len(paths) != 2 {
				t.Fatalf("subpath count = %d, want 2; geometry = %#v", len(paths), paths)
			}
			if !paths[0].closed {
				t.Fatalf("original subpath is not closed: %#v", paths[0])
			}
			if len(paths[0].points) != 2 {
				t.Fatalf("original geometry point count = %d, want 2", len(paths[0].points))
			}
			if paths[1].closed || len(paths[1].points) != 1 ||
				paths[1].points[0] != (pathPoint{0, 0}) {
				t.Fatalf("implicit subpath after omitted arc = %#v, want one open start point at (0,0)", paths[1])
			}
		})
	}
}

// L1464: every drawing-command family starts a new implicit subpath at the
// closepath current point when no intervening moveto is present.
func TestParsePathRestartsImplicitSubpathAfterClosepath(t *testing.T) {
	tests := []struct {
		name string
		data string
		end  pathPoint
	}{
		{name: "line absolute", data: "M0 0 L10 0 Z L20 0", end: pathPoint{20, 0}},
		{name: "line relative", data: "M0 0 L10 0 Z l20 0", end: pathPoint{20, 0}},
		{name: "horizontal absolute", data: "M0 0 L10 0 Z H20", end: pathPoint{20, 0}},
		{name: "horizontal relative", data: "M0 0 L10 0 Z h20", end: pathPoint{20, 0}},
		{name: "vertical absolute", data: "M0 0 L10 0 Z V20", end: pathPoint{0, 20}},
		{name: "vertical relative", data: "M0 0 L10 0 Z v20", end: pathPoint{0, 20}},
		{name: "cubic absolute", data: "M0 0 L10 0 Z C5 0 15 0 20 0", end: pathPoint{20, 0}},
		{name: "cubic smooth absolute", data: "M0 0 L10 0 Z S15 0 20 0", end: pathPoint{20, 0}},
		{name: "quadratic absolute", data: "M0 0 L10 0 Z Q10 0 20 0", end: pathPoint{20, 0}},
		{name: "quadratic smooth absolute", data: "M0 0 L10 0 Z T20 0", end: pathPoint{20, 0}},
		{name: "arc absolute", data: "M0 0 L10 0 Z A5 5 0 0 1 20 0", end: pathPoint{20, 0}},
		{name: "arc relative", data: "M0 0 L10 0 Z a5 5 0 0 1 20 0", end: pathPoint{20, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := parsePath(tt.data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tt.data, err)
			}
			if len(paths) != 2 {
				t.Fatalf("subpath count = %d, want 2", len(paths))
			}
			if !paths[0].closed {
				t.Fatal("first subpath should remain closed")
			}
			second := paths[1].points
			if len(second) < 2 {
				t.Fatalf("implicit subpath has %d points, want at least 2", len(second))
			}
			if second[0] != (pathPoint{0, 0}) || second[len(second)-1] != tt.end {
				t.Fatalf("implicit subpath endpoints = %#v .. %#v, want (0,0) .. %#v", second[0], second[len(second)-1], tt.end)
			}
		})
	}
}

// L1467: a zero-radius arc after closepath is a straight-line segment. Its
// implicit subpath start and endpoint consume two aggregate geometry points;
// exact capacity succeeds and one point less fails without partial geometry.
func TestParsePathZeroRadiusArcAfterClosepathRespectsAggregatePointBudget(t *testing.T) {
	const radius = 1e6
	boundaryTolerance := 2 * radius * math.Pow(math.Sin(math.Pi/(4*4096)), 2) * 1.000001

	buildPath := func(lineCount int, relative bool) string {
		var data strings.Builder
		fmt.Fprintf(&data, "M-%g 0", radius)
		for i := 0; i < 255; i++ {
			end := radius
			if i%2 == 1 {
				end = -radius
			}
			fmt.Fprintf(&data, " A%g %g 0 0 1 %g 0", radius, radius, end)
		}
		for i := 0; i < lineCount; i++ {
			data.WriteString(" L1 1")
		}
		// After Z, rx=0 makes this arc a straight line from the restored
		// subpath start to a distinct endpoint. Exercise both absolute and
		// relative endpoint coordinates without changing the point budget.
		if relative {
			data.WriteString(" Z a0 5 0 0 1 1 0")
		} else {
			data.WriteString(" Z A0 5 0 0 1 -999999 0")
		}
		return data.String()
	}

	for _, tc := range []struct {
		name     string
		relative bool
	}{
		{name: "absolute"},
		{name: "relative", relative: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("exact aggregate budget", func(t *testing.T) {
				paths, err := parsePathWithTolerance(buildPath(4093, tc.relative), boundaryTolerance)
				if err != nil {
					t.Fatalf("zero-radius arc at exact aggregate budget: %v", err)
				}
				totalPoints := 0
				for _, path := range paths {
					totalPoints += len(path.points)
				}
				if len(paths) != 2 || !paths[0].closed || paths[1].closed ||
					len(paths[1].points) != 2 || totalPoints != maxSVGPathPoints {
					t.Fatalf("exact-budget geometry: subpaths=%d points=%d paths=%#v; want closed path plus two-point open line subpath totaling %d",
						len(paths), totalPoints, paths, maxSVGPathPoints)
				}
				if got, want := paths[1].points[0], (pathPoint{-radius, 0}); got != want {
					t.Fatalf("implicit line start = %#v, want %#v", got, want)
				}
				if got, want := paths[1].points[1], (pathPoint{-999999, 0}); got != want {
					t.Fatalf("zero-radius arc endpoint = %#v, want %#v", got, want)
				}
			})

			t.Run("one point beyond aggregate budget", func(t *testing.T) {
				paths, err := parsePathWithTolerance(buildPath(4094, tc.relative), boundaryTolerance)
				if !errors.Is(err, ErrDocumentTooComplex) {
					t.Fatalf("zero-radius arc over aggregate budget error = %v, want ErrDocumentTooComplex", err)
				}
				if paths != nil {
					t.Fatalf("over-budget zero-radius arc returned partial geometry: %d subpaths", len(paths))
				}
			})
		})
	}
}

// L1468: repeated closepath is a no-op after the first close, and a
// subsequent relative moveto is based on the restored subpath start.
func TestParsePathRepeatedClosepathAndMovetoAccounting(t *testing.T) {
	paths, err := parsePath("M0 0 L1 0 Z Z m2 3 Z Z")
	if err != nil {
		t.Fatalf("parsePath repeated closepath/moveto: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("subpath count = %d, want 2: %#v", len(paths), paths)
	}
	if !paths[0].closed || len(paths[0].points) != 2 {
		t.Fatalf("first subpath after repeated closepath = %#v, want one closed two-point subpath", paths[0])
	}
	if !paths[1].closed || len(paths[1].points) != 1 ||
		paths[1].points[0] != (pathPoint{2, 3}) {
		t.Fatalf("relative moveto after closepath = %#v, want one closed subpath at (2,3)", paths[1])
	}
}

// L1469: additional coordinate pairs after moveto are implicit lineto
// segments; relative pairs advance from the endpoint of the previous pair.
func TestParsePathMovetoAdditionalPairsBecomeLineto(t *testing.T) {
	tests := []struct {
		name, data, expanded string
	}{
		{name: "absolute repeated pairs", data: "M0 0 10 10 20 5", expanded: "M0 0 L10 10 L20 5"},
		{name: "relative repeated pairs", data: "m5 5 10 10 10 -5", expanded: "M5 5 l10 10 l10 -5"},
		{name: "relative moveto after close", data: "M1 2 L3 4 Z m5 6 7 8", expanded: "M1 2 L3 4 Z M6 8 L13 16"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.data, err)
			}
			want, err := parsePath(tc.expanded)
			if err != nil {
				t.Fatalf("parsePath(expanded %q): %v", tc.expanded, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("implicit lineto geometry = %#v, expanded geometry = %#v", got, want)
			}
			gotBounds, err := exactPathBounds(tc.data)
			if err != nil {
				t.Fatalf("exactPathBounds(%q): %v", tc.data, err)
			}
			wantBounds, err := exactPathBounds(tc.expanded)
			if err != nil {
				t.Fatalf("exactPathBounds(%q): %v", tc.expanded, err)
			}
			if gotBounds != wantBounds {
				t.Fatalf("implicit bounds = %#v, expanded bounds = %#v", gotBounds, wantBounds)
			}
		})
	}
}

// L1469: SVG path comma-wsp may separate numeric arguments, while leading,
// trailing, doubled, command-adjacent, and nonnumeric commas are invalid.
func TestParsePathCommaWSPSeparatorMatrix(t *testing.T) {
	valid := []struct {
		name, data, expanded string
	}{
		{name: "comma between moveto coordinates", data: "M0,0 L10,10", expanded: "M0 0 L10 10"},
		{name: "comma with whitespace", data: "M0 , 0 L10 , 10", expanded: "M0 0 L10 10"},
		{name: "comma before signed number", data: "M0, +2 L-3, -4", expanded: "M0 2 L-3 -4"},
		{name: "comma after decimal", data: "M1.,.5 L2.,3.", expanded: "M1 0.5 L2 3"},
		{name: "comma in repeated groups", data: "M0,0 10,10 20,0", expanded: "M0 0 L10 10 L20 0"},
		{name: "comma before arc flag", data: "M0 0 A5 5 0, 0 1 10 10", expanded: "M0 0 A5 5 0 0 1 10 10"},
	}
	for _, tc := range valid {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			got, err := parsePath(tc.data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.data, err)
			}
			want, err := parsePath(tc.expanded)
			if err != nil {
				t.Fatalf("parsePath(expanded %q): %v", tc.expanded, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("comma-wsp geometry = %#v, expanded geometry = %#v", got, want)
			}
		})
	}
	invalid := []struct {
		name, data string
	}{
		{name: "leading comma", data: "M,0 0"},
		{name: "trailing comma", data: "M0 0,"},
		{name: "doubled comma", data: "M0,,0"},
		{name: "comma before command", data: "M0 0, L1 1"},
		{name: "comma after command", data: "M0 0 L,1 1"},
		{name: "comma before closepath", data: "M0 0 L1 1," + "Z"},
		{name: "comma before exponent", data: "M0, e2"},
	}
	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			got, err := parsePath(tc.data)
			if err == nil {
				t.Fatalf("parsePath(%q) accepted invalid comma-wsp syntax: %#v", tc.data, got)
			}
			if got != nil {
				t.Fatalf("parsePath(%q) returned partial geometry: %#v", tc.data, got)
			}
		})
	}
}

// L1470: SVG number tokens may be adjacent when a sign or a second decimal
// point unambiguously starts the next number; exponent signs belong to the
// exponent, while a following sign starts the next coordinate.
func TestParsePathAdjacentNumberGrammar(t *testing.T) {
	valid := []struct {
		name, compact, expanded string
	}{
		{name: "sign adjacent integer", compact: "M10-20", expanded: "M10 -20"},
		{name: "plus adjacent integer", compact: "M10+20", expanded: "M10 20"},
		{name: "decimal adjacent decimal", compact: "M1.2.3", expanded: "M1.2 .3"},
		{name: "leading decimal adjacency", compact: "M.6.5", expanded: "M.6 .5"},
		{name: "exponent followed by signed coordinate", compact: "M1e2-3e-1", expanded: "M100 -0.3"},
		{name: "exponent sign and next coordinate", compact: "M1e-2+3e+1", expanded: "M0.01 30"},
		{name: "adjacency in repeated moveto pairs", compact: "M0 0 10-5 20.5.25", expanded: "M0 0 L10 -5 L20.5 .25"},
	}
	for _, tc := range valid {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			got, err := parsePath(tc.compact)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.compact, err)
			}
			want, err := parsePath(tc.expanded)
			if err != nil {
				t.Fatalf("parsePath(expanded %q): %v", tc.expanded, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("compact-number geometry = %#v, expanded geometry = %#v", got, want)
			}
		})
	}
	invalid := []struct {
		name, data string
	}{
		{name: "exponent without digits", data: "M1e 2"},
		{name: "exponent sign without digits", data: "M1e+ 2"},
		{name: "exponent missing mantissa", data: "Me2 3"},
		{name: "multiple exponent markers", data: "M1e2e3 4"},
		{name: "bare sign", data: "M+ 2"},
		{name: "bare decimal point", data: "M. 2"},
		{name: "second decimal without digits", data: "M1.. 2"},
	}
	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			got, err := parsePath(tc.data)
			if err == nil {
				t.Fatalf("parsePath(%q) accepted malformed number syntax: %#v", tc.data, got)
			}
			if got != nil {
				t.Fatalf("parsePath(%q) returned partial geometry: %#v", tc.data, got)
			}
		})
	}
}

// L1471: each SVG path command requires a complete parameter group. A
// truncated group, including one interrupted by another command, is invalid
// and must not leak partially parsed geometry.
func TestParsePathRejectsTruncatedCommandParameterGroups(t *testing.T) {
	tests := []struct {
		name, data string
	}{
		{name: "moveto one coordinate", data: "M0"},
		{name: "lineto one coordinate", data: "M0 0 L1"},
		{name: "horizontal without coordinate", data: "M0 0 H"},
		{name: "vertical without coordinate", data: "M0 0 V"},
		{name: "cubic five of six coordinates", data: "M0 0 C1 2 3 4 5"},
		{name: "smooth cubic three of four coordinates", data: "M0 0 S1 2 3"},
		{name: "quadratic three of four coordinates", data: "M0 0 Q1 2 3"},
		{name: "smooth quadratic without coordinate", data: "M0 0 T"},
		{name: "arc six of seven parameters", data: "M0 0 A5 5 0 0 1 10"},
		{name: "moveto interrupted by command", data: "M0 L1 1"},
		{name: "cubic interrupted by command", data: "M0 0 C1 2 3 4 L5 6"},
		{name: "arc interrupted by command", data: "M0 0 A5 5 0 0 1 L10 10"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.data)
			if err == nil {
				t.Fatalf("parsePath(%q) accepted incomplete parameter group: %#v", tc.data, got)
			}
			if got != nil {
				t.Fatalf("parsePath(%q) returned partial geometry: %#v", tc.data, got)
			}
		})
	}
}

// L1471: repeated moveto commands create independent subpaths, and every
// initial moveto point is charged to the same aggregate point budget.
func TestParsePathMovetoCreatedSubpathsRespectAggregatePointBudget(t *testing.T) {
	buildPath := func(movetoCount int) string {
		const radius = 1e6
		var data strings.Builder
		fmt.Fprintf(&data, "M-%g 0", radius)
		for i := 0; i < 255; i++ {
			end := radius
			if i%2 == 1 {
				end = -radius
			}
			fmt.Fprintf(&data, " A%g %g 0 0 1 %g 0", radius, radius, end)
		}
		for i := 0; i < movetoCount; i++ {
			data.WriteString(" M0 0")
		}
		return data.String()
	}
	const radius = 1e6
	boundaryTolerance := 2 * radius * math.Pow(math.Sin(math.Pi/(4*4096)), 2) * 1.000001

	t.Run("exact aggregate budget", func(t *testing.T) {
		paths, err := parsePathWithTolerance(buildPath(4095), boundaryTolerance)
		if err != nil {
			t.Fatalf("moveto-created subpaths at exact aggregate budget: %v", err)
		}
		total := 0
		for _, path := range paths {
			total += len(path.points)
		}
		if total != maxSVGPathPoints || len(paths) != 4096 {
			t.Fatalf("subpaths=%d points=%d, want 4096 subpaths and %d points", len(paths), total, maxSVGPathPoints)
		}
	})
	t.Run("one point beyond aggregate budget", func(t *testing.T) {
		paths, err := parsePathWithTolerance(buildPath(4096), boundaryTolerance)
		if !errors.Is(err, ErrDocumentTooComplex) {
			t.Fatalf("moveto over-budget error = %v, want ErrDocumentTooComplex", err)
		}
		if paths != nil {
			t.Fatalf("over-budget moveto path returned partial geometry: %d subpaths", len(paths))
		}
	})
}

// L1472: after a complete parameter group, commands other than moveto may
// consume further groups using the same command; each group must preserve its
// own relative-coordinate and smooth-control semantics.
func TestParsePathRepeatedCommandParameterGroups(t *testing.T) {
	tests := []struct {
		name, compact, expanded string
	}{
		{name: "absolute lineto", compact: "M0 0 L10 0 10 10 20 10", expanded: "M0 0 L10 0 L10 10 L20 10"},
		{name: "relative lineto", compact: "M1 2 l3 4 5 6 -2 1", expanded: "M1 2 l3 4 l5 6 l-2 1"},
		{name: "horizontal", compact: "M0 0 H5 10 -2", expanded: "M0 0 H5 H10 H-2"},
		{name: "vertical", compact: "M0 0 V5 10 -2", expanded: "M0 0 V5 V10 V-2"},
		{name: "cubic", compact: "M0 0 C1 2 3 4 5 6 7 8 9 10 11 12", expanded: "M0 0 C1 2 3 4 5 6 C7 8 9 10 11 12"},
		{name: "smooth cubic", compact: "M0 0 C1 2 3 4 5 6 S9 8 11 10 15 12 17 14", expanded: "M0 0 C1 2 3 4 5 6 S9 8 11 10 S15 12 17 14"},
		{name: "quadratic", compact: "M0 0 Q2 4 4 0 6 -4 8 0", expanded: "M0 0 Q2 4 4 0 Q6 -4 8 0"},
		{name: "smooth quadratic", compact: "M0 0 Q2 4 4 0 T8 0 12 0", expanded: "M0 0 Q2 4 4 0 T8 0 T12 0"},
		{name: "elliptical arc", compact: "M0 0 A5 5 0 0 1 10 0 5 5 0 0 1 20 0", expanded: "M0 0 A5 5 0 0 1 10 0 A5 5 0 0 1 20 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.compact)
			if err != nil {
				t.Fatalf("parsePath(compact %q): %v", tc.compact, err)
			}
			want, err := parsePath(tc.expanded)
			if err != nil {
				t.Fatalf("parsePath(expanded %q): %v", tc.expanded, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("repeated-group geometry = %#v, expanded geometry = %#v", got, want)
			}
		})
	}
}

// L1472: a non-compatible command breaks smooth-curve reflection history;
// the following S/T segment starts with its current point as first control.
func TestParsePathNonCurveCommandResetsSmoothControlReflection(t *testing.T) {
	tests := []struct {
		name, data, explicit string
	}{
		{name: "lineto resets cubic", data: "M0 0 C1 2 3 4 5 6 L7 8 S9 10 11 12", explicit: "M0 0 C1 2 3 4 5 6 L7 8 C7 8 9 10 11 12"},
		{name: "arc resets cubic", data: "M0 0 C1 2 3 4 5 6 A2 2 0 0 1 7 8 S9 10 11 12", explicit: "M0 0 C1 2 3 4 5 6 A2 2 0 0 1 7 8 C7 8 9 10 11 12"},
		{name: "lineto resets quadratic", data: "M0 0 Q2 4 4 0 L6 2 T8 4", explicit: "M0 0 Q2 4 4 0 L6 2 Q6 2 8 4"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.data, err)
			}
			want, err := parsePath(tc.explicit)
			if err != nil {
				t.Fatalf("parsePath(explicit %q): %v", tc.explicit, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("smooth-control geometry = %#v, explicit geometry = %#v", got, want)
			}
		})
	}
}

// L1473: SVG arc flags are single-character 0/1 tokens. They may be adjacent
// to one another and to the following coordinate, including in repeated A
// parameter groups; non-flag numeric spellings are not accepted as flags.
func TestParsePathCompactArcFlagBoundaries(t *testing.T) {
	valid := []struct {
		name, compact, expanded string
	}{
		{name: "adjacent flags and coordinate", compact: "M0 0 A5 5 0 0110 0", expanded: "M0 0 A5 5 0 0 1 10 0"},
		{name: "adjacent flags and negative coordinate", compact: "M0 0 A5 5 0 01-10 0", expanded: "M0 0 A5 5 0 0 1 -10 0"},
		{name: "repeated compact arc groups", compact: "M0 0 A5 5 0 0110 0 5 5 0 0120 0", expanded: "M0 0 A5 5 0 0 1 10 0 A5 5 0 0 1 20 0"},
		{name: "comma before compact flags", compact: "M0 0 A5 5 0,01 10 0", expanded: "M0 0 A5 5 0 0 1 10 0"},
	}
	for _, tc := range valid {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			got, err := parsePath(tc.compact)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.compact, err)
			}
			want, err := parsePath(tc.expanded)
			if err != nil {
				t.Fatalf("parsePath(expanded %q): %v", tc.expanded, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("compact arc geometry = %#v, expanded geometry = %#v", got, want)
			}
		})
	}
	invalid := []struct {
		name, data string
	}{
		{name: "large arc flag two", data: "M0 0 A5 5 0 2 1 10 0"},
		{name: "sweep flag two", data: "M0 0 A5 5 0 0 2 10 0"},
		{name: "negative flag", data: "M0 0 A5 5 0 -1 0 10 0"},
		{name: "decimal flag", data: "M0 0 A5 5 0 0.0 1 10 0"},
		{name: "exponent flag", data: "M0 0 A5 5 0 0 1e0 10 0"},
		{name: "missing second flag", data: "M0 0 A5 5 0 0 +10 0"},
	}
	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			got, err := parsePath(tc.data)
			if err == nil {
				t.Fatalf("parsePath(%q) accepted invalid arc flag spelling: %#v", tc.data, got)
			}
			if got != nil {
				t.Fatalf("parsePath(%q) returned partial geometry: %#v", tc.data, got)
			}
		})
	}
}

// L1474: marker metadata is kept per subpath and records command vertices
// separately from flattened stroke points. Closing and implicit post-close
// continuation must preserve the direction information at the closed join.
func TestParsePathMarkerVertexAndTangentMetadata(t *testing.T) {
	t.Run("open polyline endpoints and mid vertex", func(t *testing.T) {
		paths, err := parsePath("M0 0 L10 0 L10 10")
		if err != nil {
			t.Fatal(err)
		}
		if len(paths) != 1 {
			t.Fatalf("subpaths = %d, want 1", len(paths))
		}
		p := paths[0]
		if len(p.vertices) != 3 || len(p.incoming) != 3 || len(p.outgoing) != 3 {
			t.Fatalf("marker arrays must align: vertices=%v incoming=%v outgoing=%v", p.vertices, p.incoming, p.outgoing)
		}
		if p.vertices[0] != (pathPoint{0, 0}) || p.vertices[1] != (pathPoint{10, 0}) || p.vertices[2] != (pathPoint{10, 10}) {
			t.Fatalf("marker vertices = %#v", p.vertices)
		}
		if p.incoming[0] != (pathPoint{}) || p.outgoing[0] != (pathPoint{10, 0}) ||
			p.incoming[1] != (pathPoint{10, 0}) || p.outgoing[1] != (pathPoint{0, 10}) ||
			p.incoming[2] != (pathPoint{0, 10}) || p.outgoing[2] != (pathPoint{}) {
			t.Fatalf("open marker tangents incoming=%#v outgoing=%#v", p.incoming, p.outgoing)
		}
	})
	t.Run("closed join records closing and first directions", func(t *testing.T) {
		paths, err := parsePath("M0 0 L10 0 L10 10 Z")
		if err != nil {
			t.Fatal(err)
		}
		p := paths[0]
		if !p.closed || len(p.vertices) != 4 || len(p.incoming) != 4 || len(p.outgoing) != 4 {
			t.Fatalf("closed marker metadata shape: %#v", p)
		}
		closing := pathPoint{-10, -10}
		first := pathPoint{10, 0}
		if p.vertices[0] != (pathPoint{0, 0}) || p.vertices[3] != p.vertices[0] {
			t.Fatalf("closed marker endpoints = %#v", p.vertices)
		}
		if p.incoming[0] != closing || p.incoming[3] != closing || p.outgoing[0] != first || p.outgoing[3] != first {
			t.Fatalf("closed join tangents incoming=%#v outgoing=%#v, want first tangent %#v at both coincident endpoints", p.incoming, p.outgoing, first)
		}
	})
	t.Run("explicit moveto keeps closed subpath tangent independent", func(t *testing.T) {
		paths, err := parsePath("M0 0 L10 0 L10 10 Z M20 20 L20 30")
		if err != nil {
			t.Fatal(err)
		}
		if len(paths) != 2 {
			t.Fatalf("subpaths = %d, want 2", len(paths))
		}
		if paths[0].outgoing[0] != (pathPoint{10, 0}) {
			t.Fatalf("explicit moveto leaked into closed outgoing tangent: %#v", paths[0].outgoing)
		}
		if paths[1].outgoing[0] != (pathPoint{0, 10}) {
			t.Fatalf("second subpath start tangent = %#v", paths[1].outgoing[0])
		}
	})
	t.Run("implicit post-close continuation shares closed boundary direction", func(t *testing.T) {
		paths, err := parsePath("M0 0 L10 0 L10 10 Z L0 10")
		if err != nil {
			t.Fatal(err)
		}
		if len(paths) != 2 || !paths[0].closed || paths[1].closed {
			t.Fatalf("closed continuation subpaths = %#v", paths)
		}
		// After closepath the current point is restored to the subpath
		// start (0,0), so L0 10 travels along the positive Y axis.
		continuation := pathPoint{0, 10}
		if paths[0].outgoing[0] != continuation || paths[0].outgoing[len(paths[0].outgoing)-1] != continuation {
			t.Fatalf("closed boundary outgoing tangents = %#v, want continuation %#v", paths[0].outgoing, continuation)
		}
		if paths[1].outgoing[0] != continuation {
			t.Fatalf("continuation outgoing tangent = %#v, want %#v", paths[1].outgoing[0], continuation)
		}
	})
}

// L1475: endpoint marker tangents must use the first available non-zero
// derivative/control-point direction for degenerate cubic and quadratic ends;
// elliptical arcs use analytic endpoint tangents, while zero-radius arcs
// reduce to their endpoint chord.
func TestParsePathDegenerateCurveAndArcEndpointTangents(t *testing.T) {
	tests := []struct {
		name            string
		data            string
		startOut, endIn pathPoint
	}{
		{name: "cubic start falls through first control", data: "M0 0 C0 0 5 0 10 0", startOut: pathPoint{5, 0}, endIn: pathPoint{5, 0}},
		{name: "cubic end falls through second control", data: "M0 0 C5 0 10 0 10 0", startOut: pathPoint{5, 0}, endIn: pathPoint{5, 0}},
		{name: "quadratic start falls through control", data: "M0 0 Q0 0 10 0", startOut: pathPoint{10, 0}, endIn: pathPoint{10, 0}},
		{name: "quadratic end falls through control", data: "M0 0 Q10 0 10 0", startOut: pathPoint{10, 0}, endIn: pathPoint{10, 0}},
		{name: "zero-radius arc uses chord", data: "M0 0 A0 5 0 0 1 10 0", startOut: pathPoint{10, 0}, endIn: pathPoint{10, 0}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			paths, err := parsePath(tc.data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.data, err)
			}
			if len(paths) != 1 || len(paths[0].vertices) != 2 {
				t.Fatalf("expected one segment with two marker vertices, got %#v", paths)
			}
			p := paths[0]
			if p.outgoing[0] != tc.startOut || p.incoming[1] != tc.endIn {
				t.Fatalf("endpoint tangents outgoing=%#v incoming=%#v, want %#v / %#v", p.outgoing[0], p.incoming[1], tc.startOut, tc.endIn)
			}
		})
	}
	t.Run("fully collapsed cubic retains zero derivatives", func(t *testing.T) {
		paths, err := parsePath("M3 4 C3 4 3 4 3 4")
		if err != nil {
			t.Fatal(err)
		}
		p := paths[0]
		if p.outgoing[0] != (pathPoint{}) || p.incoming[1] != (pathPoint{}) {
			t.Fatalf("collapsed cubic tangents = %#v / %#v, want zero vectors", p.outgoing[0], p.incoming[1])
		}
	})
}

// L1476: smooth cubic commands contribute the same analytic endpoint
// tangent metadata as explicit cubic commands, including coincident controls.
func TestParsePathSmoothCubicMarkerEndpointTangents(t *testing.T) {
	tests := []struct {
		name, data      string
		startOut, endIn pathPoint
	}{
		{
			name:     "reflected first control falls through to second control",
			data:     "M0 0 C5 0 10 0 10 0 S15 0 20 0",
			startOut: pathPoint{5, 0},
			endIn:    pathPoint{5, 0},
		},
		{
			name:     "coincident second control falls through to first control",
			data:     "M0 0 C5 0 5 0 10 0 S20 0 20 0",
			startOut: pathPoint{5, 0},
			endIn:    pathPoint{5, 0},
		},
		{
			name:     "both smooth controls collapse and endpoint chord is fallback",
			data:     "M0 0 C5 0 10 0 10 0 S10 0 15 0",
			startOut: pathPoint{5, 0},
			endIn:    pathPoint{5, 0},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			paths, err := parsePath(tc.data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.data, err)
			}
			if len(paths) != 1 || len(paths[0].vertices) != 3 ||
				len(paths[0].incoming) != 3 || len(paths[0].outgoing) != 3 {
				t.Fatalf("unexpected smooth cubic marker metadata: %#v", paths)
			}
			p := paths[0]
			if p.outgoing[1] != tc.startOut || p.incoming[2] != tc.endIn {
				t.Fatalf("S endpoint tangents outgoing=%#v incoming=%#v, want %#v / %#v",
					p.outgoing[1], p.incoming[2], tc.startOut, tc.endIn)
			}
		})
	}
}

// L1477: smooth quadratic commands preserve analytic marker tangents,
// including reflected controls, degenerate fallback, and reflection resets.
func TestParsePathSmoothQuadraticMarkerEndpointTangents(t *testing.T) {
	tests := []struct {
		name, data                string
		vertexCount, tangentIndex int
		startOut, endIn           pathPoint
	}{
		{
			name:        "reflected control joins the preceding quadratic tangent",
			data:        "M0 0 Q5 10 10 0 T20 0",
			vertexCount: 3, tangentIndex: 1,
			startOut: pathPoint{5, -10},
			endIn:    pathPoint{5, 10},
		},
		{
			name:        "coincident reflected control falls back to endpoint chord",
			data:        "M0 0 Q10 0 10 0 T20 0",
			vertexCount: 3, tangentIndex: 1,
			startOut: pathPoint{10, 0},
			endIn:    pathPoint{10, 0},
		},
		{
			name:        "line command resets smooth quadratic reflection",
			data:        "M0 0 Q5 5 10 0 L12 0 T20 0",
			vertexCount: 4, tangentIndex: 2,
			startOut: pathPoint{8, 0},
			endIn:    pathPoint{8, 0},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			paths, err := parsePath(tc.data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.data, err)
			}
			if len(paths) != 1 || len(paths[0].vertices) != tc.vertexCount ||
				len(paths[0].incoming) != tc.vertexCount || len(paths[0].outgoing) != tc.vertexCount {
				t.Fatalf("unexpected smooth quadratic marker metadata: %#v", paths)
			}
			p := paths[0]
			if p.outgoing[tc.tangentIndex] != tc.startOut ||
				p.incoming[tc.tangentIndex+1] != tc.endIn {
				t.Fatalf("T endpoint tangents outgoing=%#v incoming=%#v, want %#v / %#v",
					p.outgoing[tc.tangentIndex], p.incoming[tc.tangentIndex+1], tc.startOut, tc.endIn)
			}
		})
	}
}

// L1477 also checks that the Marker consumer uses the parser's analytic
// smooth-quadratic tangents at a Q/T junction rather than flattened chords.
func TestMarkerOrientationUsesSmoothQuadraticParserTangents(t *testing.T) {
	paths, err := parsePath("M0 0 Q5 10 10 0 T20 0")
	if err != nil {
		t.Fatalf("parsePath(): %v", err)
	}
	if len(paths) != 1 || len(paths[0].vertices) != 3 {
		t.Fatalf("parsePath() geometry = %#v, want one three-vertex subpath", paths)
	}
	p := paths[0]
	mid := markerOrientation("auto", p.vertices, p.incoming, p.outgoing, 1, false, 1)
	wantMid := math.Atan2(-10, 5) * 180 / math.Pi
	if math.Abs(mid-wantMid) > 1e-9 {
		t.Fatalf("Q/T junction Marker angle = %.12f, want %.12f", mid, wantMid)
	}
	end := markerOrientation("auto", p.vertices, p.incoming, p.outgoing, 2, false, 2)
	wantEnd := math.Atan2(10, 5) * 180 / math.Pi
	if math.Abs(end-wantEnd) > 1e-9 {
		t.Fatalf("T endpoint Marker angle = %.12f, want %.12f", end, wantEnd)
	}
}

// L1478: elliptical-arc marker tangents are analytic endpoint derivatives,
// independent of the adaptive points used to flatten the arc for rasterization.
func TestParsePathEllipticalArcMarkerEndpointTangents(t *testing.T) {
	tests := []struct {
		name, data      string
		startOut, endIn pathPoint
	}{
		{
			name:     "semicircle clockwise sweep",
			data:     "M0 0 A5 5 0 0 1 10 0",
			startOut: pathPoint{0, -5},
			endIn:    pathPoint{0, 5},
		},
		{
			name:     "semicircle counterclockwise sweep",
			data:     "M0 0 A5 5 0 0 0 10 0",
			startOut: pathPoint{0, 5},
			endIn:    pathPoint{0, -5},
		},
		{
			name:     "undersized radii are corrected before tangent calculation",
			data:     "M0 0 A2 2 0 0 1 10 0",
			startOut: pathPoint{0, -5},
			endIn:    pathPoint{0, 5},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			paths, err := parsePath(tc.data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.data, err)
			}
			if len(paths) != 1 || len(paths[0].vertices) != 2 {
				t.Fatalf("arc path geometry = %#v, want one segment with two marker vertices", paths)
			}
			p := paths[0]
			if p.outgoing[0] != tc.startOut || p.incoming[1] != tc.endIn {
				t.Fatalf("arc endpoint tangents = %#v / %#v, want %#v / %#v",
					p.outgoing[0], p.incoming[1], tc.startOut, tc.endIn)
			}
		})
	}
}

// Closed subpath start/end Markers use the wrapped seam join tangents;
// a middle Marker at an ordinary join uses the incoming/outgoing bisector.
func TestClosedPathMarkerEndpointOrientationsUseAdjacentSegments(t *testing.T) {
	paths, err := parsePath("M0 0 L10 0 L10 10 Z")
	if err != nil {
		t.Fatalf("parsePath(): %v", err)
	}
	if len(paths) != 1 || !paths[0].closed {
		t.Fatalf("closed path geometry = %#v", paths)
	}
	p := paths[0]
	start := markerOrientation("auto", p.vertices, p.incoming, p.outgoing, 0, true, 0)
	end := markerOrientation("auto", p.vertices, p.incoming, p.outgoing, len(p.vertices)-1, true, 2)
	mid := markerOrientation("auto", p.vertices, p.incoming, p.outgoing, 1, true, 1)
	// At the seam, the closing segment (-10,-10) and first segment (10,0)
	// combine into a -67.5 degree join bisector.
	if math.Abs(start-(-67.5)) > 1e-9 {
		t.Errorf("closed-path marker-start orientation = %.12f degrees, want -67.5 at the wrapped seam", start)
	}
	if math.Abs(end-(-67.5)) > 1e-9 {
		t.Errorf("closed-path marker-end orientation = %.12f degrees, want -67.5 at the wrapped seam", end)
	}
	if math.Abs(mid-45) > 1e-9 {
		t.Errorf("closed-path marker-mid orientation = %.12f degrees, want 45-degree join bisector", mid)
	}
	reversedStart := markerOrientation("auto-start-reverse", p.vertices, p.incoming, p.outgoing, 0, true, 0)
	if math.Abs(reversedStart-112.5) > 1e-9 {
		t.Errorf("closed-path auto-start-reverse orientation = %.12f degrees, want 112.5", reversedStart)
	}
}

// A coincident-endpoint arc is omitted and must not insert a duplicate
// Marker vertex or disturb the join tangent at the surrounding line segments.
func TestParsePathCoincidentArcPreservesAdjacentMarkerJoin(t *testing.T) {
	const data = "M0 0 L10 0 A5 5 0 0 1 10 0 L10 10"
	paths, err := parsePath(data)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", data, err)
	}
	if len(paths) != 1 || len(paths[0].vertices) != 3 {
		t.Fatalf("coincident arc produced path geometry %#v; want exactly three Marker vertices", paths)
	}
	p := paths[0]
	if p.incoming[1] != (pathPoint{10, 0}) || p.outgoing[1] != (pathPoint{0, 10}) {
		t.Fatalf("adjacent Marker join tangents = %#v / %#v, want positive-x / positive-y vectors",
			p.incoming[1], p.outgoing[1])
	}
	angle := markerOrientation("auto", p.vertices, p.incoming, p.outgoing, 1, false, 1)
	if math.Abs(angle-45) > 1e-9 {
		t.Fatalf("coincident-arc middle Marker orientation = %.12f degrees, want 45", angle)
	}
}

func TestMarkerOrientationUsesEllipticalArcEndpointTangents(t *testing.T) {
	paths, err := parsePath("M0 0 A5 5 0 0 1 10 0")
	if err != nil {
		t.Fatalf("parsePath(): %v", err)
	}
	if len(paths) != 1 || len(paths[0].vertices) != 2 {
		t.Fatalf("arc path geometry = %#v, want one two-vertex subpath", paths)
	}
	p := paths[0]
	start := markerOrientation("auto", p.vertices, p.incoming, p.outgoing, 0, false, 0)
	end := markerOrientation("auto", p.vertices, p.incoming, p.outgoing, 1, false, 2)
	if math.Abs(start+90) > 1e-9 || math.Abs(end-90) > 1e-9 {
		t.Fatalf("arc Marker orientations = %.12f / %.12f degrees, want -90 / 90", start, end)
	}

	// SVG 2 auto-start-reverse changes only the start Marker orientation;
	// the same analytic arc tangent is retained at the end Marker.
	reversedStart := markerOrientation("auto-start-reverse", p.vertices, p.incoming, p.outgoing, 0, false, 0)
	reversedEnd := markerOrientation("auto-start-reverse", p.vertices, p.incoming, p.outgoing, 1, false, 2)
	if math.Abs(reversedStart-90) > 1e-9 || math.Abs(reversedEnd-90) > 1e-9 {
		t.Fatalf("arc auto-start-reverse orientations = %.12f / %.12f degrees, want 90 / 90", reversedStart, reversedEnd)
	}
}

func TestArcEndpointTangentsDistinguishLargeArcSelection(t *testing.T) {
	start, end := pathPoint{0, 0}, pathPoint{10, 0}
	smallStart, smallEnd := arcEndpointTangents(start, end, 8, 5, 30, false, true)
	largeStart, largeEnd := arcEndpointTangents(start, end, 8, 5, 30, true, true)
	for name, tangent := range map[string]pathPoint{
		"small-arc start": smallStart, "small-arc end": smallEnd,
		"large-arc start": largeStart, "large-arc end": largeEnd,
	} {
		if !finitePathPoint(tangent) || tangent == (pathPoint{}) {
			t.Fatalf("%s tangent = %#v, want finite non-zero direction", name, tangent)
		}
	}
	if smallStart == largeStart || smallEnd == largeEnd {
		t.Fatalf("large-arc selection did not change endpoint tangents: small=%#v/%#v large=%#v/%#v",
			smallStart, smallEnd, largeStart, largeEnd)
	}
}

func TestArcEndpointTangentsAreRotationCovariant(t *testing.T) {
	start, end := pathPoint{0, 0}, pathPoint{10, 0}
	baseStart, baseEnd := arcEndpointTangents(start, end, 8, 5, 0, false, true)
	rotatedStart, rotatedEnd := arcEndpointTangents(
		pathPoint{0, 0}, pathPoint{0, 10}, 8, 5, 90, false, true)
	rotate := func(p pathPoint) pathPoint { return pathPoint{-p.y, p.x} }
	wantStart, wantEnd := rotate(baseStart), rotate(baseEnd)
	if math.Hypot(rotatedStart.x-wantStart.x, rotatedStart.y-wantStart.y) > 1e-9 ||
		math.Hypot(rotatedEnd.x-wantEnd.x, rotatedEnd.y-wantEnd.y) > 1e-9 {
		t.Fatalf("90-degree rotated arc tangents = %#v/%#v, want rotated base tangents %#v/%#v",
			rotatedStart, rotatedEnd, wantStart, wantEnd)
	}
}

// L1470 — L/H/V commands after closepath create an implicit subpath whose
// restored start and explicit endpoint both consume the aggregate point budget.
func TestParsePathImplicitLineStartCountsTowardPointBudget(t *testing.T) {
	const radius = 1e6
	boundaryTolerance := 2 * radius * math.Pow(math.Sin(math.Pi/(4*4096)), 2) * 1.000001
	tests := []struct {
		name, command, overflow string
	}{
		{name: "lineto", command: "L3 3", overflow: "L4 4"},
		{name: "horizontal lineto", command: "H3", overflow: "H4"},
		{name: "vertical lineto", command: "V3", overflow: "V4"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var data strings.Builder
			fmt.Fprintf(&data, "M-%g 0", radius)
			for i := 0; i < 255; i++ {
				end := radius
				if i%2 == 1 {
					end = -radius
				}
				fmt.Fprintf(&data, " A%g %g 0 0 1 %g 0", radius, radius, end)
			}
			for i := 0; i < 4093; i++ {
				data.WriteString(" L1 1")
			}
			data.WriteString(" Z ")
			data.WriteString(tc.command)

			paths, err := parsePathWithTolerance(data.String(), boundaryTolerance)
			if err != nil {
				t.Fatalf("exact-budget post-close %s: %v", tc.name, err)
			}
			total := 0
			for _, path := range paths {
				total += len(path.points)
			}
			if len(paths) != 2 || !paths[0].closed || paths[1].closed ||
				len(paths[1].points) != 2 || total != maxSVGPathPoints {
				t.Fatalf("exact-budget geometry: subpaths=%d closed=%v/%v continuation=%d total=%d, want 2/true/false/2/%d",
					len(paths), len(paths) > 0 && paths[0].closed,
					len(paths) > 1 && paths[1].closed,
					func() int {
						if len(paths) < 2 {
							return 0
						}
						return len(paths[1].points)
					}(),
					total, maxSVGPathPoints)
			}

			data.WriteString(" ")
			data.WriteString(tc.overflow)
			paths, err = parsePathWithTolerance(data.String(), boundaryTolerance)
			if !errors.Is(err, ErrDocumentTooComplex) {
				t.Fatalf("one point over aggregate budget error = %v, want ErrDocumentTooComplex", err)
			}
			if paths != nil {
				t.Fatalf("over-budget path returned partial geometry: %d subpaths", len(paths))
			}
		})
	}
}

// Drawing commands after closepath resume at the restored subpath start.
// Relative coordinates must use that point, and S/T must not reflect control
// points from the closed subpath.
func TestParsePathRelativeAndSmoothCurvesRestartAfterClosepath(t *testing.T) {
	tests := []struct {
		name                             string
		data                             string
		wantStart, wantEnd, wantOutgoing pathPoint
	}{
		{name: "relative cubic", data: "M10 10 L20 10 Z c0 10 10 10 10 0", wantStart: pathPoint{10, 10}, wantEnd: pathPoint{20, 10}, wantOutgoing: pathPoint{0, 10}},
		{name: "smooth cubic resets reflected control", data: "M10 10 C10 20 20 20 20 10 Z s10 -10 10 0", wantStart: pathPoint{10, 10}, wantEnd: pathPoint{20, 10}, wantOutgoing: pathPoint{10, -10}},
		{name: "relative quadratic", data: "M10 10 L20 10 Z q5 10 10 0", wantStart: pathPoint{10, 10}, wantEnd: pathPoint{20, 10}, wantOutgoing: pathPoint{5, 10}},
		{name: "smooth quadratic resets reflected control", data: "M10 10 Q15 20 20 10 Z t10 0", wantStart: pathPoint{10, 10}, wantEnd: pathPoint{20, 10}, wantOutgoing: pathPoint{10, 0}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			paths, err := parsePathWithTolerance(tc.data, 0.001)
			if err != nil {
				t.Fatalf("parsePathWithTolerance(%q): %v", tc.data, err)
			}
			if len(paths) != 2 {
				t.Fatalf("subpath count = %d, want 2: %#v", len(paths), paths)
			}
			got := paths[1]
			if len(got.points) < 2 || got.points[0] != tc.wantStart || got.points[len(got.points)-1] != tc.wantEnd {
				t.Fatalf("continued subpath points = %#v, want start/end %#v/%#v", got.points, tc.wantStart, tc.wantEnd)
			}
			if len(got.outgoing) < 1 || got.outgoing[0] != tc.wantOutgoing {
				t.Fatalf("continued subpath initial tangent = %#v, want %#v", got.outgoing, tc.wantOutgoing)
			}
		})
	}
}

// SVG number grammar permits a decimal point without following fractional
// digits. The comma-wsp separator may immediately follow such a number.
func TestPathCommaSeparatorAfterTrailingDecimalPoint(t *testing.T) {
	for _, data := range []string{
		"M1.,2. L3.,4.",
		"M1. , 2. L3. , 4.",
	} {
		t.Run(data, func(t *testing.T) {
			paths, err := parsePath(data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", data, err)
			}
			if len(paths) != 1 || len(paths[0].points) != 2 {
				t.Fatalf("parsed geometry = %#v, want one two-point subpath", paths)
			}
			if got, want := paths[0].points[0], (pathPoint{x: 1, y: 2}); got != want {
				t.Fatalf("start point = %#v, want %#v", got, want)
			}
			if got, want := paths[0].points[1], (pathPoint{x: 3, y: 4}); got != want {
				t.Fatalf("end point = %#v, want %#v", got, want)
			}
		})
	}
	for _, data := range []string{"M.,1", "M1.,", "M1..,2", "M1.2.3 4", "M1..2 3", "M1e2.3 4"} {
		t.Run("reject "+data, func(t *testing.T) {
			if _, err := parsePath(data); err == nil {
				t.Fatalf("parsePath(%q) unexpectedly succeeded", data)
			}
		})
	}
}

func TestPathMarkerTangentsRemainFiniteForExtremeFiniteCoordinates(t *testing.T) {
	tests := []struct {
		name string
		data string
		want pathPoint
	}{
		{name: "line", data: "M-1e308 0 L1e308 0", want: pathPoint{2, 0}},
		{name: "horizontal", data: "M-1e308 0 H1e308", want: pathPoint{2, 0}},
		{name: "vertical", data: "M0 -1e308 V1e308", want: pathPoint{0, 2}},
		{name: "cubic", data: "M-1e308 0 C1e308 0 1e308 0 1e308 0", want: pathPoint{2, 0}},
		{name: "smooth cubic", data: "M-1e308 0 S1e308 0 1e308 0", want: pathPoint{2, 0}},
		{name: "quadratic", data: "M-1e308 0 Q1e308 0 1e308 0", want: pathPoint{2, 0}},
		{name: "smooth quadratic", data: "M-1e308 0 T1e308 0", want: pathPoint{2, 0}},
		{name: "zero-radius arc", data: "M-1e308 0 A0 1 0 0 1 1e308 0", want: pathPoint{2, 0}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			paths, err := parsePath(tc.data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.data, err)
			}
			if len(paths) != 1 || len(paths[0].outgoing) < 1 || len(paths[0].incoming) < 2 {
				t.Fatalf("path geometry/tangents = %#v; want one path with endpoint tangents", paths)
			}
			if got := paths[0].outgoing[0]; got != tc.want {
				t.Fatalf("outgoing tangent = %#v, want %#v", got, tc.want)
			}
			if got := paths[0].incoming[1]; got != tc.want {
				t.Fatalf("incoming tangent = %#v, want %#v", got, tc.want)
			}
			for _, tangent := range append(append([]pathPoint(nil), paths[0].incoming...), paths[0].outgoing...) {
				if !finitePathPoint(tangent) {
					t.Fatalf("non-finite marker tangent in %#v", paths[0])
				}
			}
		})
	}
	t.Run("closepath", func(t *testing.T) {
		paths, err := parsePath("M-1e308 0 L1e308 0 Z")
		if err != nil {
			t.Fatalf("parsePath closepath: %v", err)
		}
		if len(paths) != 1 || len(paths[0].incoming) < 3 {
			t.Fatalf("closed path geometry = %#v; want closing tangent", paths)
		}
		if got, want := paths[0].incoming[2], (pathPoint{-2, 0}); got != want {
			t.Fatalf("closing tangent = %#v, want %#v", got, want)
		}
		for _, tangent := range append(append([]pathPoint(nil), paths[0].incoming...), paths[0].outgoing...) {
			if !finitePathPoint(tangent) {
				t.Fatalf("non-finite closing marker tangent in %#v", paths[0])
			}
		}
	})
}

func TestPathNumbersMayTouchOnlyAtSignBoundaries(t *testing.T) {
	for _, data := range []string{"M10-20", "M10+20", "M1e2-3"} {
		t.Run("valid "+data, func(t *testing.T) {
			if _, err := parsePath(data); err != nil {
				t.Fatalf("parsePath(%q): %v", data, err)
			}
		})
	}
	for _, data := range []string{"M1.2.3 4", "M1..2 3", "M1e2.3 4"} {
		t.Run("invalid "+data, func(t *testing.T) {
			if _, err := parsePath(data); err == nil {
				t.Fatalf("parsePath(%q) unexpectedly succeeded", data)
			}
		})
	}
}
