package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestDisplacementMapNegativeScaleReversesSelectedOffset(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 5, 3))
	for x, c := range []color.RGBA{
		{R: 255, A: 255},
		{G: 255, A: 255},
		{B: 255, A: 255},
		{R: 255, G: 255, A: 255},
		{R: 255, B: 255, A: 255},
	} {
		for y := 0; y < 3; y++ { source.SetRGBA(x, y, c) }
	}
	mapImage := image.NewRGBA(source.Bounds())
	for x := 0; x < 5; x++ {
		for y := 0; y < 3; y++ { mapImage.SetRGBA(x, y, color.RGBA{R: 255, G: 128, A: 255}) }
	}

	positive := image.NewRGBA(source.Bounds())
	negative := image.NewRGBA(source.Bounds())
	displacementMapRGBA(positive, source, mapImage, 2, 0, 1)
	displacementMapRGBA(negative, source, mapImage, -2, 0, 1)

	if got := positive.RGBAAt(2, 1); got != source.RGBAAt(3, 1) {
		t.Fatalf("positive scale sample = %#v, want source x=3 %#v", got, source.RGBAAt(3, 0))
	}
	if got := negative.RGBAAt(2, 1); got != source.RGBAAt(1, 1) {
		t.Fatalf("negative scale sample = %#v, want source x=1 %#v", got, source.RGBAAt(1, 0))
	}
}

func TestDisplacementMapMaximumScaleClipsSamplesOutsideSource(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	source := image.NewRGBA(bounds)
	mapImage := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			source.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
			mapImage.SetRGBA(x, y, color.RGBA{R: 255, G: 255, A: 255})
		}
	}

	// The parser's viewport-derived maximum is 4 * max(width,height) = 12.
	// At this scale the selected positive displacement sends every sample
	// outside the small source surface, which must resolve to transparent.
	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 12, 0, 1)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("maximum-scale sample at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
