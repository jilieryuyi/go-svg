package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestGaussianBlurRGBATransparentColoredPixelsDoNotCreateColorHalo(t *testing.T) {
	bounds := image.Rect(-4, 2, 5, 3)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 2, color.RGBA{R: 128, A: 128})
	tmp := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)

	gaussianBlurRGBA(dst, tmp, src, 1.2, 0)
	found := false
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		got := dst.RGBAAt(x, 2)
		if got.B != 0 || got.G != 0 {
			t.Fatalf("blurred pixel (%d,2) = %#v; transparent blue/green must not bleed into red", x, got)
		}
		if got.A > 0 {
			found = true
		}
		if got.R > got.A {
			t.Fatalf("blurred pixel (%d,2) = %#v; premultiplied red exceeds alpha", x, got)
		}
	}
	if !found {
		t.Fatal("semi-transparent red impulse produced no blur contribution")
	}
}

func TestGaussianBlurRGBAFullyTransparentColoredStorageStaysTransparent(t *testing.T) {
	bounds := image.Rect(0, 0, 5, 1)
	src := image.NewRGBA(bounds)
	// Deliberately place nonzero RGB under zero alpha to detect accidental
	// straight-alpha convolution. Such storage is invalid premultiplied RGBA
	// input, so the filter's premultiplied invariant must suppress the color.
	src.Pix[src.PixOffset(2, 0)] = 255
	tmp := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)
	gaussianBlurRGBA(dst, tmp, src, 1, 0)
	for x := 0; x < 5; x++ {
		if got := dst.RGBAAt(x, 0); got != (color.RGBA{}) {
			t.Fatalf("pixel (%d,0) = %#v, want transparent black", x, got)
		}
	}
}
