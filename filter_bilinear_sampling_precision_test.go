package svg2image

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestSampleFilterBilinearPreservesPixelCentersAroundNegativeOrigin(t *testing.T) {
	source := image.NewRGBA(image.Rect(-2, 4, 1, 5))
	source.SetRGBA(-2, 4, color.RGBA{R: 255, A: 255})
	source.SetRGBA(-1, 4, color.RGBA{G: 255, A: 255})
	source.SetRGBA(0, 4, color.RGBA{B: 255, A: 255})

	coordinates := []struct {
		name string
		x    float64
	}{
		{name: "exact pixel center", x: -1},
		{name: "one ULP below center", x: math.Nextafter(-1, math.Inf(-1))},
		{name: "one ULP above center", x: math.Nextafter(-1, math.Inf(1))},
	}

	for _, tt := range coordinates {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			sampleFilterBilinear(dst, 0, 0, source, tt.x, 4)
			if got := dst.RGBAAt(0, 0); got != (color.RGBA{G: 255, A: 255}) {
				t.Fatalf("sample at x=%.17g = %#v, want exact green pixel", tt.x, got)
			}
		})
	}
}

func TestSampleFilterBilinearBlendsTransparentOutsideNonZeroOrigin(t *testing.T) {
	source := image.NewRGBA(image.Rect(7, -3, 8, -2))
	source.SetRGBA(7, -3, color.RGBA{R: 255, A: 255})

	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	sampleFilterBilinear(dst, 0, 0, source, 6.5, -3)
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 128, A: 128}) {
		t.Fatalf("half-outside sample = %#v, want half-alpha red", got)
	}
}
