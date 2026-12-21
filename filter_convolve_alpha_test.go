package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestConvolvePreserveAlphaSamplesUnpremultipliedColors(t *testing.T) {
	src := image.NewRGBA(image.Rect(4, -2, 6, -1))
	src.SetRGBA(4, -2, color.RGBA{R: 64, G: 32, B: 16, A: 128})
	src.SetRGBA(5, -2, color.RGBA{R: 0, G: 0, B: 0, A: 0})

	got := convolveSampleRGBA(src, 4, -2, "duplicate", true)
	want := [4]float64{127.5, 63.75, 31.875, 128}
	if got != want {
		t.Fatalf("preserveAlpha sample = %v, want %v", got, want)
	}

	transparent := convolveSampleRGBA(src, 5, -2, "duplicate", true)
	if transparent != ([4]float64{}) {
		t.Fatalf("fully transparent preserveAlpha sample = %v, want zero", transparent)
	}
}

func TestConvolvePreserveAlphaBilinearInterpolation(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 64, G: 32, B: 16, A: 128})
	src.SetRGBA(1, 0, color.RGBA{R: 0, G: 0, B: 0, A: 0})

	got := convolveSampleRGBA(src, 0.5, 0, "duplicate", true)
	want := [4]float64{63.75, 31.875, 15.9375, 64}
	if got != want {
		t.Fatalf("bilinear preserveAlpha sample = %v, want %v", got, want)
	}
}

func TestConvolveWritePreserveAlphaKeepsCenterAlpha(t *testing.T) {
	bounds := image.Rect(-3, 8, -2, 9)
	src := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)
	src.SetRGBA(-3, 8, color.RGBA{R: 64, G: 32, B: 16, A: 128})

	writeConvolvePixel(dst, src, -3, 8, [4]float64{100, 80, 60, 0}, 1, 0, true)
	got := dst.RGBAAt(-3, 8)
	if got.A != 128 {
		t.Fatalf("preserveAlpha destination alpha = %d, want original center alpha 128", got.A)
	}
	// Straight output channels are re-premultiplied by the original 128/255
	// alpha. Allow one unit for the implementation's byte rounding.
	for channel, pair := range [][2]uint8{{got.R, 50}, {got.G, 40}, {got.B, 30}} {
		if pair[0]+1 < pair[1] || pair[0] > pair[1]+1 {
			t.Fatalf("preserveAlpha premultiplied channel %d = %d, want approximately %d", channel, pair[0], pair[1])
		}
	}
}

func TestConvolveWriteWithoutPreserveAlphaConvolvesAlpha(t *testing.T) {
	bounds := image.Rect(2, 5, 3, 6)
	src := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)
	src.SetRGBA(2, 5, color.RGBA{R: 40, G: 30, B: 20, A: 100})

	writeConvolvePixel(dst, src, 2, 5, [4]float64{25, 20, 15, 60}, 1, 0, false)
	got := dst.RGBAAt(2, 5)
	if got.A != 60 || got.R != 25 || got.G != 20 || got.B != 15 {
		t.Fatalf("non-preserveAlpha output = %#v, want RGBA(25,20,15,60)", got)
	}
}
