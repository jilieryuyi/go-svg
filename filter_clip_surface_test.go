package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestClipFilterSurfaceClearsOutsideRegion(t *testing.T) {
	surface := image.NewRGBA(image.Rect(3, 4, 8, 7))
	for y := 4; y < 7; y++ {
		for x := 3; x < 8; x++ {
			surface.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}

	clipFilterSurface(surface, image.Rect(5, 5, 7, 6))

	for y := 4; y < 7; y++ {
		for x := 3; x < 8; x++ {
			got := surface.RGBAAt(x, y)
			inside := x >= 5 && x < 7 && y == 5
			if inside && got != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("pixel (%d,%d) = %#v, want preserved", x, y, got)
			}
			if !inside && got != (color.RGBA{}) {
				t.Fatalf("pixel (%d,%d) = %#v, want cleared", x, y, got)
			}
		}
	}
}

func TestClipFilterSurfaceClearsWhenRegionDoesNotIntersect(t *testing.T) {
	surface := image.NewRGBA(image.Rect(3, 4, 8, 7))
	for i := 3; i < len(surface.Pix); i += 4 {
		surface.Pix[i] = 255
		surface.Pix[i-3] = 255
	}

	clipFilterSurface(surface, image.Rect(20, 20, 24, 24))
	for i, value := range surface.Pix {
		if value != 0 {
			t.Fatalf("surface byte %d = %d, want zero for empty clip", i, value)
		}
	}
}

func TestClipFilterSurfaceIntersectsPartiallyOutsideBounds(t *testing.T) {
	surface := image.NewRGBA(image.Rect(3, 4, 8, 7))
	for y := 4; y < 7; y++ {
		for x := 3; x < 8; x++ {
			surface.SetRGBA(x, y, color.RGBA{G: 255, A: 255})
		}
	}

	clipFilterSurface(surface, image.Rect(1, 5, 5, 9))

	for y := 4; y < 7; y++ {
		for x := 3; x < 8; x++ {
			got := surface.RGBAAt(x, y)
			inside := x == 3 || x == 4
			if inside && y == 5 {
				if got != (color.RGBA{G: 255, A: 255}) {
					t.Fatalf("pixel (%d,%d) = %#v, want preserved", x, y, got)
				}
				continue
			}
			if got != (color.RGBA{}) {
				t.Fatalf("pixel (%d,%d) = %#v, want cleared", x, y, got)
			}
		}
	}
}
