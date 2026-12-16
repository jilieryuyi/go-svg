package svg2image

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestSplitDashRunsBoundsFragmentationWork(t *testing.T) {
	points := []pathPoint{{0, 0}, {1, 0}}
	// This would otherwise create tens of millions of alternating dash runs.
	if runs := splitDashRuns(points, false, []float64{1e-8, 1e-8}, 0); len(runs) != 0 {
		t.Fatalf("splitDashRuns returned %d runs for over-budget dash pattern, want rejection", len(runs))
	}
}

func TestSplitDashRunsBoundsTinyDashIntervals(t *testing.T) {
	points := []pathPoint{{0, 0}, {1e300, 0}}
	if runs := splitDashRuns(points, false, []float64{1e-300, 1e-300}, 0); len(runs) != 0 {
		t.Fatalf("splitDashRuns returned %d runs for non-advancing dash steps, want rejection", len(runs))
	}
}

// FuzzSplitDashRunsRejectsMalformedGeometryWithoutProducingInvalidPoints
// exercises the dash splitter with arbitrary finite paths, zero-length dash
// entries, odd-length patterns, and positive or negative offsets.
func FuzzSplitDashRunsRejectsMalformedGeometryWithoutProducingInvalidPoints(f *testing.F) {
	f.Add([]byte{0, 0, 0, 8, 0, 2, 10, 5, 2})
	f.Add([]byte{1, 2, 3, 4, 0, 2, 2, 0, 255})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 6 {
			return
		}

		pointCount := 2 + int(data[0]%4)
		required := 1 + pointCount*2
		if len(data) <= required {
			return
		}

		points := make([]pathPoint, pointCount)
		for i := range points {
			x := float64(int8(data[1+i*2]))
			y := float64(int8(data[2+i*2]))
			points[i] = pathPoint{x: x, y: y}
		}

		patternStart := required
		patternCount := 1 + int(data[patternStart]%8)
		if len(data) < patternStart+1+patternCount {
			return
		}
		pattern := make([]float64, patternCount)
		for i := range pattern {
			pattern[i] = float64(data[patternStart+1+i] % 16)
		}

		offsetByte := data[len(data)-1]
		offset := float64(int8(offsetByte)) / 2
		closed := data[0]&1 != 0

		runs := splitDashRuns(points, closed, pattern, offset)
		for runIndex, run := range runs {
			if len(run) < 2 {
				t.Fatalf("run %d has fewer than two points: %#v", runIndex, run)
			}
			for pointIndex, point := range run {
				if math.IsNaN(point.x) || math.IsInf(point.x, 0) ||
					math.IsNaN(point.y) || math.IsInf(point.y, 0) {
					t.Fatalf("run %d point %d is non-finite: %#v", runIndex, pointIndex, point)
				}
			}
		}
	})
}

func TestSplitDashRunsCarriesPatternAcrossVertices(t *testing.T) {
	points := []pathPoint{{0, 0}, {5, 0}, {10, 0}}
	runs := splitDashRuns(points, false, []float64{7, 3}, 0)
	if len(runs) != 1 {
		t.Fatalf("got %d dash runs, want 1", len(runs))
	}
	want := []pathPoint{{0, 0}, {5, 0}, {7, 0}}
	if len(runs[0]) != len(want) {
		t.Fatalf("run has %d points, want %d: %#v", len(runs[0]), len(want), runs[0])
	}
	for i := range want {
		if runs[0][i] != want[i] {
			t.Fatalf("run point %d = %#v, want %#v", i, runs[0][i], want[i])
		}
	}
}

func TestSplitDashRunsMergesClosedSubpathAcrossSeam(t *testing.T) {
	points := []pathPoint{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}
	runs := splitDashRuns(points, true, []float64{15, 5}, 5)
	if len(runs) != 2 {
		t.Fatalf("got %d dash runs, want 2 (including one merged across the seam): %#v", len(runs), runs)
	}
	seamRun := runs[0]
	if len(seamRun) != 3 {
		t.Fatalf("merged seam run has %d points, want 3: %#v", len(seamRun), seamRun)
	}
	want := []pathPoint{{0, 5}, {0, 0}, {10, 0}}
	for i := range want {
		if seamRun[i] != want[i] {
			t.Fatalf("seam run point %d = %#v, want %#v", i, seamRun[i], want[i])
		}
	}
}

func TestSplitDashRunsPreservesTinyPathIntervals(t *testing.T) {
	points := []pathPoint{{0, 0}, {5e-11, 0}}
	runs := splitDashRuns(points, false, []float64{2.5e-11, 2.5e-11}, 0)
	if len(runs) != 1 || len(runs[0]) != 2 {
		t.Fatalf("got tiny dash runs %#v, want one two-point run", runs)
	}
	if runs[0][0] != (pathPoint{0, 0}) || runs[0][1] != (pathPoint{2.5e-11, 0}) {
		t.Fatalf("tiny dash endpoints = %#v, want (0,0) and (2.5e-11,0)", runs[0])
	}
}

func TestSplitDashRunsDoesNotBridgeTinyGaps(t *testing.T) {
	points := []pathPoint{{0, 0}, {4e-12, 0}}
	runs := splitDashRuns(points, false, []float64{1e-12, 1e-12}, 0)
	if len(runs) != 2 {
		t.Fatalf("got %d dash runs (%#v), want two runs separated by a tiny gap", len(runs), runs)
	}
	want := [][]pathPoint{
		{{0, 0}, {1e-12, 0}},
		{{2e-12, 0}, {3e-12, 0}},
	}
	for i := range want {
		if len(runs[i]) != len(want[i]) || runs[i][0] != want[i][0] || runs[i][1] != want[i][1] {
			t.Fatalf("run %d = %#v, want %#v", i, runs[i], want[i])
		}
	}
}

func TestSplitDashRunsSkipsZeroLengthPatternEntries(t *testing.T) {
	points := []pathPoint{{0, 0}, {6, 0}}
	runs := splitDashRuns(points, false, []float64{0, 2, 2, 0}, 0)
	if len(runs) != 1 || len(runs[0]) != 2 {
		t.Fatalf("got zero-entry dash runs %#v, want one two-point run", runs)
	}
	if runs[0][0] != (pathPoint{2, 0}) || runs[0][1] != (pathPoint{4, 0}) {
		t.Fatalf("zero-entry dash endpoints = %#v, want (2,0) and (4,0)", runs[0])
	}
}

func TestSplitDashRunsPreservesExactPolylineVertex(t *testing.T) {
	points := []pathPoint{{0.1, 0.2}, {1.3, 2.7}, {3.1, 4.2}}
	runs := splitDashRuns(points, false, []float64{10, 1}, 0)
	if len(runs) != 1 || len(runs[0]) != 3 {
		t.Fatalf("got vertex-spanning runs %#v, want one three-point run", runs)
	}
	if runs[0][1] != points[1] {
		t.Fatalf("shared vertex = %#v, want exact input vertex %#v", runs[0][1], points[1])
	}
}

func TestSplitDashRunsMergesDashAcrossClosedSeam(t *testing.T) {
	points := []pathPoint{{0, 0}, {8, 0}, {8, 8}, {0, 8}}
	runs := splitDashRuns(points, true, []float64{10, 5}, 0)
	if len(runs) != 2 {
		t.Fatalf("got %d closed dash runs (%#v), want one seam-spanning run and one interior run", len(runs), runs)
	}
	seamRun := runs[0]
	if seamRun[0] != (pathPoint{0, 2}) || seamRun[len(seamRun)-1] != (pathPoint{2, 0}) {
		t.Fatalf("seam-spanning run endpoints = %#v, want (0,2) through (2,0)", seamRun)
	}
	foundSeam := false
	for _, point := range seamRun {
		if point == (pathPoint{0, 0}) {
			foundSeam = true
			break
		}
	}
	if !foundSeam {
		t.Fatalf("seam-spanning run does not retain the exact closed-path seam: %#v", seamRun)
	}
}

func TestSplitDashRunsZeroLengthGeometryDoesNotConsumePattern(t *testing.T) {
	points := []pathPoint{{0, 0}, {0, 0}, {6, 0}}
	runs := splitDashRuns(points, false, []float64{2, 2}, 0)
	if len(runs) != 2 {
		t.Fatalf("got %d runs across zero-length geometry (%#v), want two", len(runs), runs)
	}
	if runs[0][0] != (pathPoint{0, 0}) || runs[0][1] != (pathPoint{2, 0}) ||
		runs[1][0] != (pathPoint{4, 0}) || runs[1][1] != (pathPoint{6, 0}) {
		t.Fatalf("zero-length geometry changed dash phase: %#v", runs)
	}
}

func TestSplitDashRunsMergesOffsetDashAcrossClosedSeam(t *testing.T) {
	// A negative offset is normalized into the same phase as +2. The first
	// and last on-intervals must form one run with the seam as an interior join.
	points := []pathPoint{{0, 0}, {0, 0}, {8, 0}, {8, 8}, {0, 8}}
	runs := splitDashRuns(points, true, []float64{10, 5}, -13)
	if len(runs) != 2 {
		t.Fatalf("got %d runs for a closed path with a negative dash offset: %#v", len(runs), runs)
	}
	seamRun := runs[0]
	want := []pathPoint{{0, 4}, {0, 0}, {8, 0}}
	if len(seamRun) != len(want) {
		t.Fatalf("seam-spanning run = %#v, want %#v", seamRun, want)
	}
	for i := range want {
		if seamRun[i] != want[i] {
			t.Fatalf("seam-spanning run point %d = %#v, want %#v", i, seamRun[i], want[i])
		}
	}
}

func TestStyledPolylineDashUsesBoundedSplitter(t *testing.T) {
	for _, tc := range []struct {
		name string
		draw func(*image.RGBA, []pathPoint, bool, color.Color, float64, svgStyle)
	}{
		{
			name: "float",
			draw: drawStyledPolylineFloat,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
			style := svgStyle{dashArray: []float64{1e-12, 1e-12}, lineCap: "round", lineJoin: "round", miterLimit: 4}
			tc.draw(dst, []pathPoint{{1, 4}, {1 + 4e-12, 4}}, false, color.White, 2, style)
		})
	}
}

func TestIntegerStyledPolylineDashUsesBoundedSplitter(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	style := svgStyle{dashArray: []float64{1, 1}, lineCap: "butt", lineJoin: "round", miterLimit: 4}
	drawStyledPolyline(dst, []image.Point{{1, 4}, {7, 4}}, false, color.White, 2, style)
	if dst.RGBAAt(1, 4).A == 0 {
		t.Fatal("expected first dash to render")
	}
	if dst.RGBAAt(2, 4).A != 0 {
		t.Fatal("expected dash gap to remain transparent")
	}
}

func TestClosedDashWithoutGapsUsesJoinAtSeam(t *testing.T) {
	floatPath := []pathPoint{{2, 2}, {10, 2}, {10, 10}, {2, 10}}
	floatSolid := image.NewRGBA(image.Rect(0, 0, 14, 14))
	floatDashed := image.NewRGBA(image.Rect(0, 0, 14, 14))
	solidStyle := svgStyle{lineCap: "round", lineJoin: "miter", miterLimit: 4}
	dashedStyle := solidStyle
	dashedStyle.dashArray = []float64{100, 10}
	drawStyledPolylineFloat(floatSolid, floatPath, true, color.White, 4, solidStyle)
	drawStyledPolylineFloat(floatDashed, floatPath, true, color.White, 4, dashedStyle)
	if string(floatSolid.Pix) != string(floatDashed.Pix) {
		t.Fatal("fully dashed closed float stroke differs from solid closed stroke")
	}

	intPath := []image.Point{{2, 2}, {10, 2}, {10, 10}, {2, 10}}
	intSolid := image.NewRGBA(image.Rect(0, 0, 14, 14))
	intDashed := image.NewRGBA(image.Rect(0, 0, 14, 14))
	drawStyledPolyline(intSolid, intPath, true, color.White, 4, solidStyle)
	drawStyledPolyline(intDashed, intPath, true, color.White, 4, dashedStyle)
	if string(intSolid.Pix) != string(intDashed.Pix) {
		t.Fatal("fully dashed closed integer stroke differs from solid closed stroke")
	}
}

func TestAffineDashDoesNotCloseRunAcrossTinyRealGap(t *testing.T) {
	path := []pathPoint{{2, 2}, {8, 2}, {8, 8}, {2, 8}, {2, 2 + 1e-10}}
	style := svgStyle{
		dashArray: []float64{23.9999999999, 1},
		lineCap: "butt",
		lineJoin: "round",
		miterLimit: 4,
	}
	runs := splitDashRuns(path, true, style.dashArray, 0)
	if len(runs) != 1 || runs[0][0] == runs[0][len(runs[0])-1] {
		t.Fatalf("fixture should produce one open dash run near the seam, got %#v", runs)
	}
	style.dashArray = nil
	want := image.NewRGBA(image.Rect(0, 0, 12, 12))
	got := image.NewRGBA(image.Rect(0, 0, 12, 12))
	affineStrokeSolid(want, runs[0], false, func(_, _ float64) color.Color { return color.White }, 2, style, identity())
	style.dashArray = []float64{23.9999999999, 1}
	affineStrokePolygon(got, path, true, color.White, 2, style, identity())
	if string(got.Pix) != string(want.Pix) {
		t.Fatal("dash run separated from the closed seam by a real gap was rendered as closed")
	}
}

func TestSplitDashRunsRejectsNonFiniteInputs(t *testing.T) {
	tests := []struct {
		name    string
		points  []pathPoint
		pattern []float64
		offset  float64
	}{
		{name: "nan offset", points: []pathPoint{{0, 0}, {10, 0}}, pattern: []float64{2, 2}, offset: math.NaN()},
		{name: "infinite offset", points: []pathPoint{{0, 0}, {10, 0}}, pattern: []float64{2, 2}, offset: math.Inf(1)},
		{name: "nan pattern", points: []pathPoint{{0, 0}, {10, 0}}, pattern: []float64{2, math.NaN()}, offset: 0},
		{name: "negative pattern", points: []pathPoint{{0, 0}, {10, 0}}, pattern: []float64{2, -1}, offset: 0},
		{name: "non finite point", points: []pathPoint{{0, 0}, {math.Inf(1), 0}}, pattern: []float64{2, 2}, offset: 0},
		{name: "overflowing segment", points: []pathPoint{{-1e308, 0}, {1e308, 0}}, pattern: []float64{2, 2}, offset: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := splitDashRuns(tt.points, false, tt.pattern, tt.offset); len(got) != 0 {
				t.Fatalf("splitDashRuns returned %d runs for invalid input, want none", len(got))
			}
		})
	}
}

func TestSplitDashRunsRetainsValidPattern(t *testing.T) {
	points := []pathPoint{{0, 0}, {10, 0}}
	runs := splitDashRuns(points, false, []float64{2, 2}, 0)
	if len(runs) != 3 {
		t.Fatalf("splitDashRuns returned %d runs, want 3", len(runs))
	}
	for i, run := range runs {
		if len(run) != 2 {
			t.Fatalf("run %d has %d points, want 2", i, len(run))
		}
	}
}
