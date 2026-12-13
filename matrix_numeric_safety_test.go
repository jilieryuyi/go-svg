package svg2image

import (
	"math"
	"testing"
)

func TestMatrixPointUsesFusedMultiplyAdd(t *testing.T) {
	m := matrix{a: 1e16, c: -1e16, d: 1}
	x, _ := m.point(1.0000000000000002, 1)
	want := math.FMA(1e16, 1.0000000000000002, -1e16)
	if x != want || x == 0 {
		t.Fatalf("matrix point x = %.17g, want fused result %.17g", x, want)
	}
}

func TestMatrixMultiplyUsesFusedMultiplyAdd(t *testing.T) {
	m := matrix{a: 1e16, c: -1e16, d: 1}
	n := matrix{a: 1.0000000000000002, b: 1, d: 1}
	got := m.mul(n).a
	want := math.FMA(1e16, 1.0000000000000002, -1e16)
	if got != want || got == 0 {
		t.Fatalf("matrix product a = %.17g, want fused result %.17g", got, want)
	}
}

func TestMatrixMaxScaleHandlesExtremeAnisotropy(t *testing.T) {
	m := matrix{a: 1e308, d: 1e-308}
	got := matrixMaxScale(m)
	if math.IsInf(got, 0) || math.IsNaN(got) || got != 1e308 {
		t.Fatalf("matrixMaxScale() = %g, want 1e308", got)
	}
}

func TestMatrixMaxScaleMatchesKnownRotationScale(t *testing.T) {
	m := matrix{a: 0, b: 3, c: -3, d: 0}
	if got := matrixMaxScale(m); math.Abs(got-3) > 1e-14 {
		t.Fatalf("matrixMaxScale() = %g, want 3", got)
	}
}
