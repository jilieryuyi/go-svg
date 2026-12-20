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

// --- Consolidated from matrix_inverse_safety_test.go ---
func TestMatrixInverseHandlesVerySmallUniformScale(t *testing.T) {
	m := matrix{a: 1e-200, d: 1e-200}
	inv, ok := m.inverse()
	if !ok {
		t.Fatal("inverse() rejected a finite, invertible small-scale matrix")
	}
	if math.Abs(inv.a/1e200-1) > 1e-14 || math.Abs(inv.d/1e200-1) > 1e-14 {
		t.Fatalf("inverse() = %#v, want diagonal 1e200", inv)
	}
}

func TestMatrixInverseHandlesVeryLargeUniformScale(t *testing.T) {
	m := matrix{a: 1e200, d: 1e200}
	inv, ok := m.inverse()
	if !ok {
		t.Fatal("inverse() rejected a finite, invertible large-scale matrix")
	}
	if math.Abs(inv.a/1e-200-1) > 1e-14 || math.Abs(inv.d/1e-200-1) > 1e-14 {
		t.Fatalf("inverse() = %#v, want diagonal 1e-200", inv)
	}
}

func TestMatrixInverseAcceptsSmallNonzeroDeterminant(t *testing.T) {
	m := matrix{a: 1, b: 1, c: 1, d: 1 + 1e-14}
	inv, ok := m.inverse()
	if !ok {
		t.Fatal("inverse() rejected a non-singular matrix with a small determinant")
	}
	product := m.mul(inv)
	if math.Abs(product.a-1) > 1e-2 || math.Abs(product.d-1) > 1e-2 ||
		math.Abs(product.b) > 1e-2 || math.Abs(product.c) > 1e-2 {
		t.Fatalf("matrix multiplied by its inverse = %#v, want identity", product)
	}
}

func TestMatrixInverseRejectsSingularAndNonFiniteMatrices(t *testing.T) {
	for _, m := range []matrix{
		{a: 1, b: 2, c: 2, d: 4},
		{a: math.Inf(1), d: 1},
		{a: math.NaN(), d: 1},
	} {
		if inv, ok := m.inverse(); ok {
			t.Fatalf("inverse(%#v) = %#v, true; want rejection", m, inv)
		}
	}
}

func TestMatrixInversePreservesExtremeAnisotropy(t *testing.T) {
	m := matrix{a: 1e308, d: 1e-308}
	inv, ok := m.inverse()
	if !ok {
		t.Fatal("inverse() rejected an invertible, highly anisotropic matrix")
	}
	if math.Abs(inv.a/1e-308-1) > 1e-14 || math.Abs(inv.d/1e308-1) > 1e-14 {
		t.Fatalf("inverse() = %#v, want diagonal 1e-308 and 1e308", inv)
	}
}


func TestAffineInverseRoundTripsTransformedPoints(t *testing.T) {
	tests := []struct {
		name string
		transform matrix
		x, y float64
	}{
		{name: "rotation-and-shear", transform: matrix{a: 0.8, b: 1.2, c: -2.1, d: 0.7, e: 13, f: -9}, x: 3.25, y: -4.5},
		{name: "large-uniform-scale", transform: matrix{a: 1e200, d: 1e200, e: 2e199, f: -3e199}, x: 0.25, y: 0.75},
		{name: "small-uniform-scale", transform: matrix{a: 1e-200, d: 1e-200, e: 5e-201, f: -2e-201}, x: 0.25, y: 0.75},
		{name: "extreme-anisotropy", transform: matrix{a: 1e308, d: 1e-308}, x: 0.5, y: 0.5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inverse, ok := newAffineInverse(tt.transform)
			if !ok {
				t.Fatal("newAffineInverse rejected an invertible transform")
			}
			px, py := tt.transform.point(tt.x, tt.y)
			gotX, gotY, ok := inverse.point(tt.transform, px, py)
			if !ok {
				t.Fatal("inverse point mapping rejected a finite point")
			}
			if math.Abs(gotX-tt.x) > 1e-10*math.Max(1, math.Abs(tt.x)) ||
				math.Abs(gotY-tt.y) > 1e-10*math.Max(1, math.Abs(tt.y)) {
				t.Fatalf("inverse point = (%g, %g), want (%g, %g)", gotX, gotY, tt.x, tt.y)
			}
		})
	}
}

func TestAffineInverseRejectsSingularAndNonFiniteTransforms(t *testing.T) {
	for _, transform := range []matrix{
		{a: 1, b: 2, c: 2, d: 4},
		{},
		{a: math.Inf(1), d: 1},
		{a: 1, d: math.NaN()},
	} {
		if inverse, ok := newAffineInverse(transform); ok {
			t.Errorf("newAffineInverse(%#v) = %#v, true; want rejection", transform, inverse)
		}
	}
}

// --- Consolidated from matrix_numeric_safety_test.go ---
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