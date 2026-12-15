package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestGaussianBlurRGBAUsesPremultipliedChannelsAtNonzeroOrigin(t *testing.T) {
	bounds := image.Rect(-3, 5, 2, 6)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-1, 5, color.RGBA{R: 64, A: 128})
	tmp := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)

	gaussianBlurRGBA(dst, tmp, src, 1, 0)

	foundContribution := false
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		got := dst.RGBAAt(x, 5)
		if got.R > got.A || got.G > got.A || got.B > got.A {
			t.Fatalf("blurred pixel (%d,5) = %#v, violates premultiplied channel bounds", x, got)
		}
		if got.A > 0 {
			foundContribution = true
		}
	}
	if !foundContribution {
		t.Fatal("blur produced no contribution from the semi-transparent source pixel")
	}
	if got := dst.RGBAAt(bounds.Min.X, 5); got != (color.RGBA{}) {
		t.Fatalf("far edge pixel = %#v, want transparent outside kernel support", got)
	}
}

func TestGaussianBlurRGBAZeroDeviationIsIdentity(t *testing.T) {
	bounds := image.Rect(4, -2, 7, 1)
	src := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			src.SetRGBA(x, y, color.RGBA{R: uint8(20 + x), G: uint8(40 + y), B: 30, A: 128})
		}
	}
	tmp := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)
	gaussianBlurRGBA(dst, tmp, src, 0, 0)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got, want := dst.RGBAAt(x, y), src.RGBAAt(x, y); got != want {
				t.Fatalf("zero-deviation pixel (%d,%d) = %#v, want %#v", x, y, got, want)
			}
		}
	}
}
