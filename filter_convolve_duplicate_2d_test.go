package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestConvolveMatrixDuplicateClampsBothAxesWithNonZeroBounds(t *testing.T) {
	bounds := image.Rect(-3, 7, 0, 9)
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
	// The bottom-right tap samples (x+1,y+1); duplicate clamps each
	// coordinate independently at the right and bottom image edges.
	convolveMatrixRGBA(dst, src, []float64{0, 0, 0, 1}, 2, 2, 1, 0, 0, 0, "duplicate", false)

	want := [][]uint8{
		{50, 60, 60},
		{60, 60, 60},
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
