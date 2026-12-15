package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestDisplacementMapFractionalDiagonalBlendsFourNeighbors(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 3))
	source.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})
	source.SetRGBA(2, 1, color.RGBA{G: 255, A: 255})
	source.SetRGBA(1, 2, color.RGBA{B: 255, A: 255})
	source.SetRGBA(2, 2, color.RGBA{R: 255, G: 255, B: 255, A: 255})

	mapImage := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			mapImage.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 128, A: 255})
		}
	}

	dst := image.NewRGBA(image.Rect(0, 0, 3, 3))
	displacementMapRGBA(dst, source, mapImage, 1, 0, 1)

	got := dst.RGBAAt(1, 1)
	want := color.RGBA{R: 128, G: 128, B: 128, A: 255}
	if got != want {
		t.Fatalf("diagonal half-pixel sample = %#v, want %#v (equal four-neighbor blend)", got, want)
	}
}

func TestDisplacementMapFractionalDiagonalBlendsTransparentCorner(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 2, 2))
	source.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})

	mapImage := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			mapImage.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 128, A: 255})
		}
	}

	dst := image.NewRGBA(image.Rect(1, 1, 2, 2))
	displacementMapRGBA(dst, source, mapImage, 1, 0, 1)

	got := dst.RGBAAt(1, 1)
	want := color.RGBA{R: 64, A: 64}
	if got != want {
		t.Fatalf("diagonal transparent-corner sample = %#v, want %#v (one quarter opaque red)", got, want)
	}
}
