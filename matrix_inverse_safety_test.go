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
