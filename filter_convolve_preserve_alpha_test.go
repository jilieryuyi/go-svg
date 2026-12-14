package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestConvolveMatrixPreserveAlphaStillConvolvesColorChannels(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{R: 32, G: 16, B: 8, A: 64})
	src.SetRGBA(1, 0, color.RGBA{R: 64, G: 32, B: 16, A: 128})
	src.SetRGBA(2, 0, color.RGBA{R: 96, G: 48, B: 24, A: 192})

	kernel := []float64{0.5, 0.5, 0}
	preserved := image.NewRGBA(bounds)
	convolveMatrixRGBA(preserved, src, kernel, 3, 1, 1, 0, 1, 0, "duplicate", true)

	got := preserved.RGBAAt(1, 0)
	if got != (color.RGBA{R: 48, G: 24, B: 12, A: 128}) {
		t.Fatalf("preserveAlpha center pixel = %#v, want RGB convolution with original alpha", got)
	}

	convolved := image.NewRGBA(bounds)
	convolveMatrixRGBA(convolved, src, kernel, 3, 1, 1, 0, 1, 0, "duplicate", false)
	got = convolved.RGBAAt(1, 0)
	if got != (color.RGBA{R: 48, G: 24, B: 12, A: 96}) {
		t.Fatalf("ordinary convolution center pixel = %#v, want all four channels convolved", got)
	}
}
