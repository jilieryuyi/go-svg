package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestDisplacementMapOutsideSourceSurfaceProducesTransparentSamples(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 1))
	source.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	source.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	source.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})

	displacement := image.NewRGBA(source.Bounds())
	for x := 0; x < 3; x++ {
		displacement.SetRGBA(x, 0, color.RGBA{R: 255, G: 128, A: 255})
	}
	dst := image.NewRGBA(source.Bounds())
	displacementMapRGBA(dst, source, displacement, 2, 0, 1)

	if got := dst.RGBAAt(0, 0); got.G < 240 || got.A < 240 {
		t.Fatalf("left output = %#v, want source green displaced into the first pixel", got)
	}
	if got := dst.RGBAAt(1, 0); got.B < 240 || got.A < 240 {
		t.Fatalf("middle output = %#v, want source blue displaced into the middle pixel", got)
	}
	if got := dst.RGBAAt(2, 0); got.A != 0 {
		t.Fatalf("right output = %#v, want transparent when displaced source coordinate is outside", got)
	}
}

func TestDisplacementMapMissingMapPixelsUseTransparentBlackChannels(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 1))
	source.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	source.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	source.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})

	// Only the first destination pixel has a displacement-map sample.
	displacement := image.NewRGBA(image.Rect(0, 0, 1, 1))
	displacement.SetRGBA(0, 0, color.RGBA{R: 128, G: 128, A: 255})
	dst := image.NewRGBA(source.Bounds())
	displacementMapRGBA(dst, source, displacement, 2, 0, 1)

	if got := dst.RGBAAt(1, 0); got.A != 0 {
		t.Fatalf("pixel without map input = %#v, want transparent source sample after transparent-black map displacement", got)
	}
}
