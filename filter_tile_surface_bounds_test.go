package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestTileFilterSurfaceUsesSourceRegionOriginForNegativeDestinationCoordinates(t *testing.T) {
	src := image.NewRGBA(image.Rect(10, 20, 13, 22))
	for y := src.Bounds().Min.Y; y < src.Bounds().Max.Y; y++ {
		for x := src.Bounds().Min.X; x < src.Bounds().Max.X; x++ {
			src.SetRGBA(x, y, color.RGBA{R: uint8(x), G: uint8(y), A: 255})
		}
	}

	dst := image.NewRGBA(image.Rect(-1, 19, 5, 23))
	tileFilterSurface(dst, src, src.Bounds())

	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			sourceX := 10 + ((x-10)%3+3)%3
			sourceY := 20 + ((y-20)%2+2)%2
			want := color.RGBA{R: uint8(sourceX), G: uint8(sourceY), A: 255}
			if got := dst.RGBAAt(x, y); got != want {
				t.Errorf("tiled pixel (%d,%d) = %#v, want source (%d,%d) value %#v", x, y, got, sourceX, sourceY, want)
			}
		}
	}
}

func TestTileFilterSurfaceClearsDestinationWhenSourceRegionIsEmpty(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst := image.NewRGBA(image.Rect(-2, 3, 2, 5))
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			dst.SetRGBA(x, y, color.RGBA{R: 255, G: 10, A: 255})
		}
	}

	tileFilterSurface(dst, src, image.Rect(4, 4, 6, 6))
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("destination pixel (%d,%d) after empty tile = %#v, want transparent", x, y, got)
			}
		}
	}
}
