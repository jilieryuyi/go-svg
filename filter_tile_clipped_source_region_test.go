package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestTileFilterSurfaceClipsPartiallyOutOfBoundsSourceRegion(t *testing.T) {
	src := image.NewRGBA(image.Rect(2, 3, 5, 5))
	for y := src.Bounds().Min.Y; y < src.Bounds().Max.Y; y++ {
		for x := src.Bounds().Min.X; x < src.Bounds().Max.X; x++ {
			src.SetRGBA(x, y, color.RGBA{R: uint8(x * 10), G: uint8(y * 10), A: 255})
		}
	}

	// The requested source region extends beyond the image on every side.
	// Only its intersection with src.Bounds() is available to feTile.
	sourceRegion := image.Rect(1, 2, 6, 6)
	dst := image.NewRGBA(image.Rect(0, 0, 7, 4))
	tileFilterSurface(dst, src, sourceRegion)

	clipped := sourceRegion.Intersect(src.Bounds())
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			sx := clipped.Min.X + ((x-clipped.Min.X)%clipped.Dx()+clipped.Dx())%clipped.Dx()
			sy := clipped.Min.Y + ((y-clipped.Min.Y)%clipped.Dy()+clipped.Dy())%clipped.Dy()
			want := src.RGBAAt(sx, sy)
			if got := dst.RGBAAt(x, y); got != want {
				t.Errorf("clipped tile pixel (%d,%d) = %#v, want source (%d,%d) %#v", x, y, got, sx, sy, want)
			}
		}
	}
}

func TestTileFilterSurfaceDoesNotReadOutsideClippedSourceBounds(t *testing.T) {
	src := image.NewRGBA(image.Rect(4, -2, 6, 0))
	src.SetRGBA(4, -2, color.RGBA{R: 255, A: 255})
	src.SetRGBA(5, -2, color.RGBA{G: 255, A: 255})
	src.SetRGBA(4, -1, color.RGBA{B: 255, A: 255})
	src.SetRGBA(5, -1, color.RGBA{R: 255, G: 255, A: 255})

	dst := image.NewRGBA(image.Rect(-3, -3, 3, 2))
	tileFilterSurface(dst, src, image.Rect(3, -3, 7, 1))

	clipped := image.Rect(4, -2, 6, 0)
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			sx := clipped.Min.X + ((x-clipped.Min.X)%clipped.Dx()+clipped.Dx())%clipped.Dx()
			sy := clipped.Min.Y + ((y-clipped.Min.Y)%clipped.Dy()+clipped.Dy())%clipped.Dy()
			if got, want := dst.RGBAAt(x, y), src.RGBAAt(sx, sy); got != want {
				t.Errorf("negative-origin clipped tile pixel (%d,%d) = %#v, want %#v", x, y, got, want)
			}
		}
	}
}
