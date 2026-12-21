package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestConvolveMatrixWithUnitLengthUsesAnisotropicAxisSteps(t *testing.T) {
	t.Run("horizontal step", func(t *testing.T) {
		bounds := image.Rect(-2, 5, 3, 6)
		src, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
		for x, value := range []uint8{10, 20, 30, 40, 50} {
			src.SetRGBA(bounds.Min.X+x, 5, color.RGBA{R: value, A: 255})
		}
		convolveMatrixRGBAWithUnitLength(dst, src, []float64{1, 0, 0}, 3, 1,
			1, 0, 1, 0, "duplicate", false,
			matrix{a: 2}, matrix{a: 0, b: 1})
		if got := dst.RGBAAt(-1, 5).R; got != 40 {
			t.Fatalf("horizontal anisotropic sample = %d, want 40 (two raster pixels to the right)", got)
		}
	})

	t.Run("vertical step", func(t *testing.T) {
		bounds := image.Rect(4, -3, 5, 2)
		src, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
		for y, value := range []uint8{10, 20, 30, 40, 50} {
			src.SetRGBA(4, bounds.Min.Y+y, color.RGBA{R: value, A: 255})
		}
		convolveMatrixRGBAWithUnitLength(dst, src, []float64{1, 0, 0}, 1, 3,
			1, 0, 0, 1, "duplicate", false,
			matrix{a: 1, b: 0}, matrix{a: 0, b: 2})
		if got := dst.RGBAAt(4, -2).R; got != 40 {
			t.Fatalf("vertical anisotropic sample = %d, want 40 (two raster pixels down)", got)
		}
	})
}

func TestConvolveMatrixWithUnitLengthInterpolatesFractionalAxisSteps(t *testing.T) {
	t.Run("fractional horizontal step", func(t *testing.T) {
		bounds := image.Rect(-2, 7, 3, 8)
		src, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
		for x, value := range []uint8{10, 20, 30, 40, 50} {
			src.SetRGBA(bounds.Min.X+x, 7, color.RGBA{R: value, A: 255})
		}
		convolveMatrixRGBAWithUnitLength(dst, src, []float64{1, 0, 0}, 3, 1,
			1, 0, 1, 0, "duplicate", false,
			matrix{a: 1.5}, matrix{a: 0, b: 1})
		if got := dst.RGBAAt(-1, 7).R; got != 35 {
			t.Fatalf("fractional horizontal sample = %d, want 35", got)
		}
	})

	t.Run("fractional vertical step", func(t *testing.T) {
		bounds := image.Rect(6, -3, 7, 2)
		src, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
		for y, value := range []uint8{10, 20, 30, 40, 50} {
			src.SetRGBA(6, bounds.Min.Y+y, color.RGBA{R: value, A: 255})
		}
		convolveMatrixRGBAWithUnitLength(dst, src, []float64{1, 0, 0}, 1, 3,
			1, 0, 0, 1, "duplicate", false,
			matrix{a: 1, b: 0}, matrix{a: 0, b: 1.5})
		if got := dst.RGBAAt(6, -2).R; got != 35 {
			t.Fatalf("fractional vertical sample = %d, want 35", got)
		}
	})
}
