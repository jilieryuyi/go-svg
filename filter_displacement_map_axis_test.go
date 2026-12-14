package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestDisplacementMapUsesIndependentSelectedChannelsForAxes(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	source := image.NewRGBA(bounds)
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			source.SetRGBA(x, y, color.RGBA{R: uint8(x + 10*y), A: 255})
		}
	}

	mapImage := image.NewRGBA(bounds)
	// R=0 selects a -1 horizontal displacement; G=255 selects +1 vertically.
	mapImage.SetRGBA(1, 1, color.RGBA{R: 0, G: 255, B: 128, A: 255})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

	if got := dst.RGBAAt(1, 1); got != (color.RGBA{R: 20, A: 255}) {
		t.Fatalf("center pixel = %#v, want source pixel at (0,2)", got)
	}
}

func TestDisplacementMapNegativeScaleReversesDisplacement(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 1)
	source := image.NewRGBA(bounds)
	for x := 0; x < 3; x++ {
		source.SetRGBA(x, 0, color.RGBA{R: uint8(x * 80), A: 255})
	}

	mapImage := image.NewRGBA(bounds)
	mapImage.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, -2, 0, 3)

	if got := dst.RGBAAt(1, 0); got != (color.RGBA{R: 0, A: 255}) {
		t.Fatalf("center pixel with negative scale = %#v, want source pixel at (0,0)", got)
	}
}
