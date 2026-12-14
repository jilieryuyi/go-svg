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

func TestClipFilterSurfaceEmptyRegionPreservesSubImageBackingPixels(t *testing.T) {
	parent := image.NewRGBA(image.Rect(0, 0, 6, 6))
	for y := 0; y < 6; y++ {
		for x := 0; x < 6; x++ {
			parent.SetRGBA(x, y, color.RGBA{B: 255, A: 255})
		}
	}

	sub := parent.SubImage(image.Rect(2, 2, 4, 4)).(*image.RGBA)
	clipFilterSurface(sub, image.Rect(10, 10, 12, 12))

	for y := 0; y < 6; y++ {
		for x := 0; x < 6; x++ {
			got := parent.RGBAAt(x, y)
			insideSubImage := x >= 2 && x < 4 && y >= 2 && y < 4
			if insideSubImage && got != (color.RGBA{}) {
				t.Fatalf("subimage pixel (%d,%d) = %#v, want cleared", x, y, got)
			}
			if !insideSubImage && got != (color.RGBA{B: 255, A: 255}) {
				t.Fatalf("backing pixel (%d,%d) = %#v, want preserved", x, y, got)
			}
		}
	}
}

func TestClipFilterSurfaceSubImagePreservesPixelsOutsideView(t *testing.T) {
	parent := image.NewRGBA(image.Rect(0, 0, 7, 6))
	for y := 0; y < 6; y++ {
		for x := 0; x < 7; x++ {
			parent.SetRGBA(x, y, color.RGBA{G: 255, A: 255})
		}
	}

	sub := parent.SubImage(image.Rect(2, 1, 5, 5)).(*image.RGBA)
	clipFilterSurface(sub, image.Rect(3, 2, 4, 4))

	for y := 0; y < 6; y++ {
		for x := 0; x < 7; x++ {
			got := parent.RGBAAt(x, y)
			insideClip := x == 3 && y >= 2 && y < 4
			insideSubImage := x >= 2 && x < 5 && y >= 1 && y < 5
			if insideClip {
				if got != (color.RGBA{G: 255, A: 255}) {
					t.Fatalf("clipped-in pixel (%d,%d) = %#v, want preserved", x, y, got)
				}
				continue
			}
			if insideSubImage && got != (color.RGBA{}) {
				t.Fatalf("subimage pixel (%d,%d) = %#v, want cleared", x, y, got)
			}
			if !insideSubImage && got != (color.RGBA{G: 255, A: 255}) {
				t.Fatalf("backing pixel (%d,%d) = %#v, want preserved", x, y, got)
			}
		}
	}
}

func TestClipFilterSurfaceSubImageWithNonZeroParentBounds(t *testing.T) {
	parent := image.NewRGBA(image.Rect(-3, 5, 4, 11))
	for y := 5; y < 11; y++ {
		for x := -3; x < 4; x++ {
			parent.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}

	sub := parent.SubImage(image.Rect(-1, 6, 2, 10)).(*image.RGBA)
	clipFilterSurface(sub, image.Rect(0, 7, 2, 9))

	for y := 5; y < 11; y++ {
		for x := -3; x < 4; x++ {
			got := parent.RGBAAt(x, y)
			insideClip := x >= 0 && x < 2 && y >= 7 && y < 9
			insideSubImage := x >= -1 && x < 2 && y >= 6 && y < 10
			if insideClip {
				if got != (color.RGBA{R: 255, A: 255}) {
					t.Fatalf("clipped-in pixel (%d,%d) = %#v, want preserved", x, y, got)
				}
				continue
			}
			if insideSubImage && got != (color.RGBA{}) {
				t.Fatalf("subimage pixel (%d,%d) = %#v, want cleared", x, y, got)
			}
			if !insideSubImage && got != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("backing pixel (%d,%d) = %#v, want preserved", x, y, got)
			}
		}
	}
}
