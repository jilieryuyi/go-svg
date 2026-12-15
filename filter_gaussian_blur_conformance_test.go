package svg2image

import (
	"math"
	"strconv"
	"testing"
)

func TestParseFilterDeviationSVGNumberPairs(t *testing.T) {
	tests := []struct {
		name string
		input string
		wantX, wantY float64
		wantErr bool
	}{
		{name: "empty defaults to zero"},
		{name: "single value", input: "2.5", wantX: 2.5, wantY: 2.5},
		{name: "whitespace pair", input: "2 3", wantX: 2, wantY: 3},
		{name: "comma pair", input: "2, 3", wantX: 2, wantY: 3},
		{name: "signed exponent", input: "+2e-1 -0", wantX: 0.2, wantY: 0},
		{name: "negative X", input: "-1 2", wantErr: true},
		{name: "negative Y", input: "1 -2", wantErr: true},
		{name: "missing second value", input: "1,", wantErr: true},
		{name: "extra value", input: "1 2 3", wantErr: true},
		{name: "missing separator", input: "1.2.3", wantErr: true},
		{name: "trailing comma", input: "1 2,", wantErr: true},
		{name: "non-finite", input: "NaN", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y, err := parseFilterDeviation(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseFilterDeviation(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if err == nil && (math.Abs(x-tt.wantX) > 1e-12 || math.Abs(y-tt.wantY) > 1e-12) {
				t.Fatalf("parseFilterDeviation(%q) = (%v,%v), want (%v,%v)", tt.input, x, y, tt.wantX, tt.wantY)
			}
		})
	}
}

func TestGaussianKernelIsNormalizedSymmetricAndFinite(t *testing.T) {
	for _, sigma := range []float64{0, 0.1, 0.5, 1, 2.25, 8} {
		t.Run(fmtFloat(sigma), func(t *testing.T) {
			kernel := gaussianKernel(sigma)
			if len(kernel) == 0 || len(kernel)%2 != 1 {
				t.Fatalf("kernel length = %d, want positive odd length", len(kernel))
			}
			sum := 0.0
			for i, weight := range kernel {
				if math.IsNaN(weight) || math.IsInf(weight, 0) || weight < 0 {
					t.Fatalf("kernel[%d] = %v, want finite nonnegative weight", i, weight)
				}
				sum += weight
				if math.Abs(weight-kernel[len(kernel)-1-i]) > 1e-15 {
					t.Fatalf("kernel is not symmetric at index %d", i)
				}
			}
			if math.Abs(sum-1) > 1e-12 {
				t.Fatalf("kernel sum = %.17g, want 1", sum)
			}
			if sigma == 0 && (len(kernel) != 1 || kernel[0] != 1) {
				t.Fatalf("zero-sigma kernel = %v, want [1]", kernel)
			}
		})
	}
}

func fmtFloat(value float64) string {
	return strconv.FormatFloat(value, 'g', -1, 64)
}
