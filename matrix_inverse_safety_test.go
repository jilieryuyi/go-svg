package svg2image

import (
	"math"
	"testing"
)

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
