package svg2image

import "testing"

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
