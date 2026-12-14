package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestConvolveMatrixNoneLeavesOutOfBoundsTapsTransparentIn2D(t *testing.T) {
	bounds := image.Rect(-4, 3, -1, 5)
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
	// The upper-left tap samples (x-1,y-1). With edgeMode=none,
	// samples outside either axis contribute transparent black.
	convolveMatrixRGBA(dst, src, []float64{1, 0, 0, 0}, 2, 2, 1, 0, 1, 1, "none", false)

	want := [][]color.RGBA{
		{{}, {}, {}},
		{{}, {R: 10, A: 255}, {R: 20, A: 255}},
	}
	for y, row := range want {
		for x, expected := range row {
			point := image.Pt(bounds.Min.X+x, bounds.Min.Y+y)
			if got := dst.RGBAAt(point.X, point.Y); got != expected {
				t.Errorf("pixel at %v = %#v, want %#v", point, got, expected)
			}
		}
	}
}
