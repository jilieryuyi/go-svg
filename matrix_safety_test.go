package svg2image

import (
	"math"
	"testing"
)

func TestMatrixMaxScaleUsesNormalizedCoefficients(t *testing.T) {
	tests := []struct {
		name string
		m matrix
		want float64
	}{
		{name: "identity", m: identity(), want: 1},
		{name: "uniform large", m: matrix{a: 1e200, d: 1e200}, want: 1e200},
		{name: "uniform small", m: matrix{a: 1e-200, d: 1e-200}, want: 1e-200},
		{name: "rotation scale", m: matrix{a: 0, b: 3, c: -3, d: 0}, want: 3},
		{name: "shear", m: matrix{a: 1, c: 1, d: 1}, want: (math.Sqrt(5) + 1) / 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := matrixMaxScale(tt.m)
			if math.IsInf(got, 0) || math.IsNaN(got) || math.Abs(got-tt.want) > math.Abs(tt.want)*1e-12 {
				t.Fatalf("matrixMaxScale(%+v) = %g, want %g", tt.m, got, tt.want)
			}
		})
	}
}

func TestMatrixMaxScaleHandlesNonFiniteAndZeroMatrices(t *testing.T) {
	if got := matrixMaxScale(matrix{}); got != 0 {
		t.Fatalf("zero matrix scale = %g, want 0", got)
	}
	for _, m := range []matrix{
		{a: math.NaN(), d: 1},
		{b: math.Inf(1), c: 1},
	} {
		if got := matrixMaxScale(m); !math.IsInf(got, 1) {
			t.Fatalf("matrixMaxScale(%+v) = %g, want +Inf", m, got)
		}
	}
}

func TestAdaptiveEllipseSegmentsRejectsOverflowedScale(t *testing.T) {
	m := matrix{a: math.MaxFloat64, d: math.MaxFloat64}
	if got := adaptiveEllipseSegments(2, 2, m); got != 12 {
		t.Fatalf("adaptiveEllipseSegments with overflowing radius = %d, want minimum 12", got)
	}
}
