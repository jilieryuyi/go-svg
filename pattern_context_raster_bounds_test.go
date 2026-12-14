package svg2image

import (
	"image"
	"math"
	"testing"
)

func TestPatternContextRasterBoundsUsesAllTransformedCorners(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 2, valid: true}
	// The shear makes the lower-left corner determine minX and the
	// upper-right corner determine maxX; all four corners are required.
	target := matrix{a: 1, b: 0.5, c: -0.25, d: 1, e: 3, f: -2}
	clip := image.Rect(0, 0, 8, 8)

	got, ok := patternContextRasterBounds(bounds, target, clip)
	if !ok {
		t.Fatal("valid sheared target produced no raster bounds")
	}
	want := image.Rect(2, 0, 7, 2)
	if got != want {
		t.Fatalf("sheared raster bounds = %v, want %v", got, want)
	}
}

func TestPatternContextRasterBoundsRoundsOutwardAndClips(t *testing.T) {
	bounds := floatBounds{minX: -1.25, minY: 2.5, maxX: 4.1, maxY: 7.2, valid: true}
	got, ok := patternContextRasterBounds(bounds, identity(), image.Rect(0, 0, 5, 6))
	if !ok {
		t.Fatal("partially clipped target produced no raster bounds")
	}
	want := image.Rect(0, 2, 5, 6)
	if got != want {
		t.Fatalf("outward-rounded clipped bounds = %v, want %v", got, want)
	}
}

func TestPatternContextRasterBoundsRejectsInvalidOrInvisibleTargets(t *testing.T) {
	clip := image.Rect(0, 0, 10, 10)
	valid := floatBounds{minX: 1, minY: 1, maxX: 3, maxY: 3, valid: true}
	tests := []struct {
		name string
		bounds floatBounds
		target matrix
		clip image.Rectangle
	}{
		{name: "invalid bounds", bounds: floatBounds{}, target: identity(), clip: clip},
		{name: "non-finite transform", bounds: valid, target: matrix{a: 1, d: 1, e: math.NaN()}, clip: clip},
		{name: "empty clip", bounds: valid, target: identity(), clip: image.Rectangle{}},
		{name: "outside clip", bounds: floatBounds{minX: 20, minY: 20, maxX: 30, maxY: 30, valid: true}, target: identity(), clip: clip},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := patternContextRasterBounds(tt.bounds, tt.target, tt.clip); ok {
				t.Fatalf("invalid/invisible target unexpectedly produced bounds %v", got)
			}
		})
	}
}
