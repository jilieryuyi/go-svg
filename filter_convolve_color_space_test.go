package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestConvolveMatrixHonorsLinearRGB(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{A: 255})
	src.SetRGBA(1, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	src.SetRGBA(2, 0, color.RGBA{A: 255})

	kernel := []float64{0, 0.5, 0.5}
	srgb := image.NewRGBA(bounds)
	convolveMatrixRGBA(srgb, src, kernel, 3, 1, 1, 0, 1, 0, "duplicate", false)

	linearInput := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linearInput, src, true)
	linearConvolved := image.NewRGBA(bounds)
	convolveMatrixRGBA(linearConvolved, linearInput, kernel, 3, 1, 1, 0, 1, 0, "duplicate", false)
	linear := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linear, linearConvolved, false)

	gotSRGB := srgb.RGBAAt(1, 0)
	gotLinear := linear.RGBAAt(1, 0)
	if gotSRGB.R < 126 || gotSRGB.R > 129 {
		t.Fatalf("sRGB convolution red = %d, want approximately 128", gotSRGB.R)
	}
	if gotLinear.R < 186 || gotLinear.R > 190 {
		t.Fatalf("linearRGB convolution red = %d, want approximately 188", gotLinear.R)
	}
	if gotLinear.A != 255 || gotSRGB.A != 255 {
		t.Fatalf("convolution changed opaque alpha: linearRGB=%d sRGB=%d", gotLinear.A, gotSRGB.A)
	}
}
