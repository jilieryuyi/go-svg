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
