package svg2image

import (
	"math"
	"testing"
)

// Consolidated from geometry_bounds_test.go
func TestGeometryFloatBoundsPreserveFractionalCoordinates(t *testing.T) {
	paths := [][]pathPoint{
		{{10.25, 20.5}, {40.5, 20.5}, {40.5, 36.25}, {10.25, 36.25}},
	}
	got, ok := geometryFloatBounds(paths)
	if !ok { t.Fatal("geometryFloatBounds rejected finite geometry") }
	want := floatBounds{minX: 10.25, minY: 20.5, maxX: 40.5, maxY: 36.25, valid: true}
	if got != want { t.Fatalf("bounds = %#v, want %#v", got, want) }
	if got.width() != 30.25 || got.height() != 15.75 {
		t.Fatalf("size = %v x %v, want 30.25 x 15.75", got.width(), got.height())
	}
}

func TestGeometryFloatBoundsCombinesSubpaths(t *testing.T) {
	paths := [][]pathPoint{
		{{-2.75, 3.125}, {1.5, 4.25}},
		{{8.875, -6.5}, {2.25, 9.75}},
	}
	got, ok := geometryFloatBounds(paths)
	if !ok { t.Fatal("geometryFloatBounds rejected finite subpaths") }
	want := floatBounds{minX: -2.75, minY: -6.5, maxX: 8.875, maxY: 9.75, valid: true}
	if got != want { t.Fatalf("bounds = %#v, want %#v", got, want) }
}

func TestGeometryFloatBoundsRejectsEmptyAndNonFiniteGeometry(t *testing.T) {
	tests := []struct {
		name string
		paths [][]pathPoint
	}{
		{name: "empty"},
		{name: "empty subpath", paths: [][]pathPoint{{}}},
		{name: "nan", paths: [][]pathPoint{{{math.NaN(), 0}}}},
		{name: "positive infinity", paths: [][]pathPoint{{{0, math.Inf(1)}}}},
		{name: "negative infinity", paths: [][]pathPoint{{{math.Inf(-1), 0}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := geometryFloatBounds(tt.paths); ok {
				t.Fatalf("geometryFloatBounds(%#v) = %#v, true; want false", tt.paths, got)
			}
		})
	}
}

func TestFloatBoundsDistinguishesDegenerateFromUsable(t *testing.T) {
	tests := []struct {
		name string
		bounds floatBounds
		usable bool
	}{
		{name: "area", bounds: floatBounds{minX: 0, minY: 0, maxX: 1, maxY: 2, valid: true}, usable: true},
		{name: "zero width", bounds: floatBounds{minX: 1, minY: 0, maxX: 1, maxY: 2, valid: true}},
		{name: "zero height", bounds: floatBounds{minX: 0, minY: 1, maxX: 2, maxY: 1, valid: true}},
		{name: "reversed", bounds: floatBounds{minX: 2, minY: 0, maxX: 1, maxY: 1, valid: true}},
		{name: "nan", bounds: floatBounds{minX: 0, minY: 0, maxX: math.NaN(), maxY: 1, valid: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.bounds.usable(); got != tt.usable {
				t.Fatalf("usable() = %v, want %v", got, tt.usable)
			}
		})
	}
}

// Consolidated from geometry_bounds_safety_test.go
func TestAddBoundsCheckedRejectsTransformedCoordinateOverflow(t *testing.T) {
	var bounds floatBounds
	source := floatBounds{minX: math.MaxFloat64, maxX: math.MaxFloat64, minY: 0, maxY: 1, valid: true}
	err := bounds.addBoundsChecked(source, matrix{a: 2, d: 1})
	if err == nil {
		t.Fatal("addBoundsChecked accepted overflowing transformed coordinates")
	}
}

func TestNodeGeometryBoundsRejectsUseTransformOverflow(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "8e307", "y": "0", "width": "1e307", "height": "1",
			"transform": "scale(2)",
		},
	}
	use := &svgNode{name: "use", attrs: map[string]string{"href": "#target"}}
	if _, err := nodeGeometryBounds(use, map[string]*svgNode{"target": target}, make(map[string]bool)); err == nil {
		t.Fatal("nodeGeometryBounds accepted overflowing use geometry")
	}
}

func TestNodeGeometryBoundsRejectsGroupTransformOverflow(t *testing.T) {
	child := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "1e308", "y": "0", "width": "1", "height": "1",
			"transform": "scale(2)",
		},
	}
	group := &svgNode{name: "g", children: []*svgNode{child}}
	if _, err := nodeGeometryBounds(group, nil, make(map[string]bool)); err == nil {
		t.Fatal("nodeGeometryBounds accepted overflowing group geometry")
	}
}

// Consolidated from cubic_bounds_regression_test.go
func TestCubicExtremaWithQuadraticDerivative(t *testing.T) {
	var b floatBounds
	p0,p1,p2,p3:=pathPoint{0,0},pathPoint{100,0},pathPoint{-50,0},pathPoint{20,0}
	addCubicExtremaBounds(&b,p0,p1,p2,p3)
	// Dense evaluation independently verifies that the reported interval encloses
	// the curve and that both interior extrema are included.
	minimum,maximum:=math.Inf(1),math.Inf(-1)
	for i:=0;i<=100000;i++ {
		u:=float64(i)/100000
		v:=u*u*u*p0.x+3*u*u*(1-u)*p1.x+3*u*(1-u)*(1-u)*p2.x+(1-u)*(1-u)*(1-u)*p3.x
		if v<minimum {minimum=v};if v>maximum {maximum=v}
	}
	if math.Abs(b.minX-minimum)>1e-5||math.Abs(b.maxX-maximum)>1e-5 {
		t.Fatalf("analytic cubic bounds [%v,%v], sampled [%v,%v]",b.minX,b.maxX,minimum,maximum)
	}
}


// L474 — finite endpoints whose span overflows are not usable layout bounds.
func TestGeometryFloatBoundsRejectsUnrepresentableFiniteSpanAsUsable(t *testing.T) {
	paths := [][]pathPoint{{
		{x: -math.MaxFloat64, y: -10},
		{x: math.MaxFloat64, y: 10},
	}}
	got, ok := geometryFloatBounds(paths)
	if !ok {
		t.Fatal("geometryFloatBounds rejected finite endpoint coordinates")
	}
	if !got.finite() {
		t.Fatalf("bounds coordinates should remain finite: %#v", got)
	}
	if !math.IsInf(got.width(), 1) {
		t.Fatalf("width = %v, want positive infinity for unrepresentable span", got.width())
	}
	if got.usable() {
		t.Fatalf("bounds with overflowing width were marked usable: %#v", got)
	}
}

// L474 — cubic extrema evaluation remains finite across the full coordinate range.
func TestCubicExtremaBoundsWithOppositeExtremeFiniteCoordinates(t *testing.T) {
	max := math.MaxFloat64
	p0 := pathPoint{x: -max, y: -max}
	p1 := pathPoint{x: -max / 2, y: max / 2}
	p2 := pathPoint{x: max / 2, y: -max / 2}
	p3 := pathPoint{x: max, y: max}
	var bounds floatBounds
	if !addCubicExtremaBounds(&bounds, p0, p1, p2, p3) {
		t.Fatal("addCubicExtremaBounds rejected finite extreme coordinates")
	}
	if !bounds.finite() {
		t.Fatalf("cubic extrema produced non-finite bounds: %#v", bounds)
	}
	if bounds.minX > p0.x || bounds.maxX < p3.x || bounds.minY > p0.y || bounds.maxY < p3.y {
		t.Fatalf("cubic bounds do not enclose endpoints: %#v", bounds)
	}
	if bounds.usable() {
		t.Fatalf("cubic bounds with unrepresentable spans were marked usable: %#v", bounds)
	}
}
