package svg2image

import (
	"math"
	"testing"
)

func TestMakeTransformNormalizesLargeAngles(t *testing.T) {
	for _, name := range []string{"rotate", "skewX", "skewY"} {
		t.Run(name, func(t *testing.T) {
			m, err := makeTransform(name, []float64{1e308})
			if err != nil {
				t.Fatalf("makeTransform(%q) error = %v", name, err)
			}
			if !m.finite() {
				t.Fatalf("makeTransform(%q) returned non-finite matrix: %#v", name, m)
			}
		})
	}
}

func TestParseTransformListRejectsOverflowedComposition(t *testing.T) {
	for _, input := range []string{
		"scale(1e308) scale(1e308)",
		"matrix(1e308 0 0 1 0 0) translate(1e308 0)",
		"rotate(1e308) scale(1e308) scale(1e308)",
	} {
		t.Run(input, func(t *testing.T) {
			if m, err := parseTransformList(input); err == nil {
				t.Fatalf("parseTransformList(%q) = %#v, want an overflow error", input, m)
			}
		})
	}
}

func TestParseTransformListAcceptsLargeFiniteRotation(t *testing.T) {
	m, err := parseTransformList("rotate(1e308)")
	if err != nil {
		t.Fatalf("parseTransformList() error = %v", err)
	}
	if !m.finite() || math.Abs(m.a*m.a+m.b*m.b-1) > 1e-12 {
		t.Fatalf("unexpected rotation matrix: %#v", m)
	}
}

func TestMatrixFiniteRejectsNonFiniteComponents(t *testing.T) {
	m := identity()
	if !m.finite() {
		t.Fatal("identity matrix should be finite")
	}
	m.e = math.Inf(1)
	if m.finite() {
		t.Fatal("matrix with infinite translation should not be finite")
	}
}

func TestMultiplyFiniteMatricesRejectsNestedOverflow(t *testing.T) {
	parent := matrix{a: 1e308, d: 1}
	child := matrix{a: 2, d: 1}
	if got, err := multiplyFiniteMatrices(parent, child); err == nil {
		t.Fatalf("multiplyFiniteMatrices() = %#v, want overflow error", got)
	}
}

func TestMultiplyFiniteMatricesAcceptsFiniteComposition(t *testing.T) {
	parent := matrix{a: 2, d: 3, e: 4, f: 5}
	child := matrix{a: 7, d: 11, e: 13, f: 17}
	got, err := multiplyFiniteMatrices(parent, child)
	if err != nil {
		t.Fatalf("multiplyFiniteMatrices() error = %v", err)
	}
	if !got.finite() || got.a != 14 || got.d != 33 || got.e != 30 || got.f != 56 {
		t.Fatalf("unexpected composed matrix: %#v", got)
	}
}
