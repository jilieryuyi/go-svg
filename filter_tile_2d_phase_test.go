package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestTileFilterSurfaceRepeatsTwoDimensionalPatternAcrossNegativeOrigin(t *testing.T) {
	src := image.NewRGBA(image.Rect(-3, 5, 2, 8))
	src.SetRGBA(-2, 5, color.RGBA{R: 40, A: 255})
	src.SetRGBA(0, 5, color.RGBA{B: 60, A: 255})
	src.SetRGBA(-1, 6, color.RGBA{G: 80, A: 255})

	dst := image.NewRGBA(image.Rect(-1, 4, 5, 8))
	tileFilterSurface(dst, src)

	// The non-transparent source extent is 3x2, including its transparent
	// holes. The destination starts one pixel before the tile's Y origin.
	want := [][]color.RGBA{
		{
			{G: 80, A: 255}, {}, {G: 80, A: 255},
			{G: 80, A: 255}, {}, {G: 80, A: 255},
		},
		{
			{}, {B: 60, A: 255}, {R: 40, A: 255},
			{}, {B: 60, A: 255}, {R: 40, A: 255},
		},
		{
			{G: 80, A: 255}, {}, {G: 80, A: 255},
			{G: 80, A: 255}, {}, {G: 80, A: 255},
		},
		{
			{}, {B: 60, A: 255}, {R: 40, A: 255},
			{}, {B: 60, A: 255}, {R: 40, A: 255},
		},
	}

	for row, y := range want {
		for column, expected := range y {
			x := dst.Bounds().Min.X + column
			py := dst.Bounds().Min.Y + row
			if got := dst.RGBAAt(x, py); got != expected {
				t.Errorf("tiled pixel at (%d,%d) = %#v, want %#v", x, py, got, expected)
			}
		}
	}
}
