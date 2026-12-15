package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestGaussianBlurColorInterpolationChangesMidpointAsExpected(t *testing.T) {
	bounds := image.Rect(0, 0, 9, 3)
	source := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if x >= 4 {
				source.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
			} else {
				source.SetRGBA(x, y, color.RGBA{A: 255})
			}
		}
	}

	sRGB := image.NewRGBA(bounds)
	sRGBTmp := image.NewRGBA(bounds)
	gaussianBlurRGBA(sRGB, sRGBTmp, source, 1, 0)

	linearInput := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linearInput, source, true)
	linearOutput := image.NewRGBA(bounds)
	linearTmp := image.NewRGBA(bounds)
	gaussianBlurRGBA(linearOutput, linearTmp, linearInput, 1, 0)
	convertFilterSurfaceColorSpace(linearOutput, linearOutput, false)

	sRGBMidpoint := sRGB.RGBAAt(4, 1)
	linearMidpoint := linearOutput.RGBAAt(4, 1)
	if linearMidpoint.R <= sRGBMidpoint.R+20 {
		t.Fatalf("linearRGB midpoint red = %d, sRGB = %d; want visibly brighter linear-light blur", linearMidpoint.R, sRGBMidpoint.R)
	}
	if linearMidpoint.R != linearMidpoint.G || linearMidpoint.G != linearMidpoint.B {
		t.Fatalf("linearRGB midpoint is not neutral gray: %#v", linearMidpoint)
	}
	if linearMidpoint.A != 255 || sRGBMidpoint.A != 255 {
		t.Fatalf("opaque input blur alpha changed: linear=%d sRGB=%d", linearMidpoint.A, sRGBMidpoint.A)
	}
}
