package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestConvolveMatrixWrapsBothAxesWithNonZeroBounds(t *testing.T) {
	bounds := image.Rect(-2, 5, 1, 7)
	src := image.NewRGBA(bounds)
	values := [][]uint8{
		{10, 20, 30},
		{40, 50, 60},
	}
	for y, row := range values {
		for x, red := range row {
			src.SetRGBA(bounds.Min.X+x, bounds.Min.Y+y, color.RGBA{R: red, A: 255})
		}
	}

	dst := image.NewRGBA(bounds)
	// target (1,1) makes the only non-zero kernel tap sample the
	// upper-left diagonal neighbor. Wrap must apply independently to X and Y.
	convolveMatrixRGBA(dst, src, []float64{1, 0, 0, 0}, 2, 2, 1, 0, 1, 1, "wrap", false)

	want := [][]uint8{
		{60, 40, 50},
		{20, 30, 10},
	}
	for y, row := range want {
		for x, red := range row {
			point := image.Pt(bounds.Min.X+x, bounds.Min.Y+y)
			got := dst.RGBAAt(point.X, point.Y)
			expected := color.RGBA{R: red, A: 255}
			if got != expected {
				t.Errorf("pixel at %v = %#v, want %#v", point, got, expected)
			}
		}
	}
}
