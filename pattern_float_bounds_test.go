package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestPatternSamplingUsesFractionalObjectBounds(t *testing.T) {
	tile := image.NewRGBA(image.Rect(0, 0, 2, 1))
	tile.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	tile.SetRGBA(1, 0, color.RGBA{B: 255, A: 255})
	pattern := &svgPattern{
		width: 1, height: 1, scaleX: 2, scaleY: 1,
		units: "objectBoundingBox", transform: identity(), tile: tile,
	}
	bounds := floatBounds{minX: 0.75, minY: 0.6, maxX: 10.8, maxY: 4.2, valid: true}

	// With exact bounds, this sample maps just left of the tile midpoint.
	// Rounding the bounds to image.Rect(0, 0, 11, 5) moves it to the
	// opposite half and would incorrectly select the blue texel.
	got := color.NRGBAModel.Convert(pattern.sampleWithBounds(5.7, 0.8, bounds, identity())).(color.NRGBA)
	if got.R < 240 || got.B > 10 || got.A < 240 {
		t.Fatalf("fractional object bounds selected wrong tile texel: %#v", got)
	}
}
