package svg2image

import "testing"

func TestParseConvolveMatrixDefaults(t *testing.T) {
	tests := []struct {
		name       string
		attrs      map[string]string
		columns    int
		rows       int
		divisor    float64
		targetX    int
		targetY    int
	}{
		{
			name:    "default order uses centered 3x3 kernel",
			attrs:   map[string]string{"kernelMatrix": "1 2 1 2 4 2 1 2 1"},
			columns: 3,
			rows:    3,
			divisor: 16,
			targetX: 1,
			targetY: 1,
		},
		{
			name:    "zero kernel sum defaults divisor to one",
			attrs:   map[string]string{"order": "2 1", "kernelMatrix": "1 -1"},
			columns: 2,
			rows:    1,
			divisor: 1,
			targetX: 1,
			targetY: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: tc.attrs}
			_, columns, rows, divisor, _, targetX, targetY, edgeMode, preserveAlpha, err := parseConvolveMatrix(node)
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			if columns != tc.columns || rows != tc.rows {
				t.Errorf("kernel dimensions = %dx%d, want %dx%d", columns, rows, tc.columns, tc.rows)
			}
			if divisor != tc.divisor {
				t.Errorf("default divisor = %v, want %v", divisor, tc.divisor)
			}
			if targetX != tc.targetX || targetY != tc.targetY {
				t.Errorf("default target = (%d,%d), want (%d,%d)", targetX, targetY, tc.targetX, tc.targetY)
			}
			if edgeMode != "duplicate" {
				t.Errorf("default edgeMode = %q, want duplicate", edgeMode)
			}
			if preserveAlpha {
				t.Error("default preserveAlpha = true, want false")
			}
		})
	}
}
