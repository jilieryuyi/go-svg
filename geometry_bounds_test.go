package svg2image

import (
	"math"
	"testing"
)

func TestGeometryFloatBoundsPreserveFractionalCoordinates(t *testing.T) {
	paths := [][]pathPoint{
		{{10.25, 20.5}, {40.5, 20.5}, {40.5, 36.25}, {10.25, 36.25}},
	}
	got, ok := geometryFloatBounds(paths)
	if !ok { t.Fatal("geometryFloatBounds rejected finite geometry") }
	want := floatBounds{minX: 10.25, minY: 20.5, maxX: 40.5, maxY: 36.25}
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
	want := floatBounds{minX: -2.75, minY: -6.5, maxX: 8.875, maxY: 9.75}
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
		{name: "area", bounds: floatBounds{0, 0, 1, 2}, usable: true},
		{name: "zero width", bounds: floatBounds{1, 0, 1, 2}},
		{name: "zero height", bounds: floatBounds{0, 1, 2, 1}},
		{name: "reversed", bounds: floatBounds{2, 0, 1, 1}},
		{name: "nan", bounds: floatBounds{0, 0, math.NaN(), 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.bounds.usable(); got != tt.usable {
				t.Fatalf("usable() = %v, want %v", got, tt.usable)
			}
		})
	}
}
