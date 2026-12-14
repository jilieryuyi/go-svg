package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestCompositeSurfaceOverUsesCompletedForegroundAndClipsBounds(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(1, 1, color.RGBA{B: 255, A: 255})
	foreground := image.NewRGBA(image.Rect(1, 1, 3, 2))
	foreground.SetRGBA(1, 1, color.RGBA{R: 128, A: 128})

	compositeSurfaceOver(dst, foreground, 0.5)

	if got := dst.RGBAAt(1, 1); got.R < 63 || got.R > 65 || got.B < 190 || got.B > 192 || got.A != 255 {
		t.Fatalf("composited overlap pixel = %#v, want approximately (64,0,191,255)", got)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel outside foreground bounds = %#v, want transparent", got)
	}
}

func TestCompositeSurfaceOverZeroOpacityIsNoop(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	foreground := image.NewRGBA(image.Rect(0, 0, 1, 1))
	foreground.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})

	compositeSurfaceOver(dst, foreground, 0)

	if got := dst.RGBAAt(0, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("zero-opacity composite changed destination: %#v", got)
	}
}
