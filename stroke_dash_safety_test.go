package svg2image

import (
	"math"
	"testing"
)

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
