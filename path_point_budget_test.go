package svg2image

import "testing"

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
