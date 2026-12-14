package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestTileFilterSurfacePreservesTransparentGapsAndPhase(t *testing.T) {
	sourceBounds := image.Rect(-2, 3, 4, 5)
	src := image.NewRGBA(sourceBounds)
	src.SetRGBA(-1, 3, color.RGBA{R: 10, A: 255})
	src.SetRGBA(1, 3, color.RGBA{B: 30, A: 255})

	dst := image.NewRGBA(image.Rect(0, 0, 7, 2))
	tileFilterSurface(dst, src, src.Bounds())

	want := []color.RGBA{
		{},                         // x=0 maps to the transparent middle cell
		{B: 30, A: 255},            // x=1 maps to source x=1
		{R: 10, A: 255},            // x=2 wraps to source x=-1
		{},                         // the transparent gap repeats
		{B: 30, A: 255},
		{R: 10, A: 255},
		{},
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x, expected := range want {
			if got := dst.RGBAAt(x, y); got != expected {
				t.Errorf("tiled pixel at (%d,%d) = %#v, want %#v", x, y, got, expected)
			}
		}
	}
}

func TestTileFilterSurfaceClearsDestinationForTransparentInput(t *testing.T) {
	src := image.NewRGBA(image.Rect(-1, 2, 2, 4))
	dst := image.NewRGBA(image.Rect(3, -2, 6, 0))
	for i := range dst.Pix {
		dst.Pix[i] = 0xff
	}

	tileFilterSurface(dst, src, src.Bounds())

	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("transparent tile output at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
