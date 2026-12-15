package svg2image

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestSampleFilterBilinearRejectsNonFiniteAndExtremeCoordinates(t *testing.T) {
	source := image.NewRGBA(image.Rect(-1, 2, 2, 4))
	for y := 2; y < 4; y++ {
		for x := -1; x < 2; x++ {
			source.SetRGBA(x, y, color.RGBA{R: 255, G: 64, B: 32, A: 255})
		}
	}

	coordinates := []struct {
		name string
		x    float64
		y    float64
	}{
		{name: "NaN x", x: math.NaN(), y: 2},
		{name: "positive infinity x", x: math.Inf(1), y: 2},
		{name: "negative infinity y", x: 0, y: math.Inf(-1)},
		{name: "maximum finite x", x: math.MaxFloat64, y: 2},
		{name: "minimum finite y", x: 0, y: -math.MaxFloat64},
	}

	for _, tt := range coordinates {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst.SetRGBA(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
			sampleFilterBilinear(dst, 0, 0, source, tt.x, tt.y)
			if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
				t.Fatalf("out-of-range sample = %#v, want transparent black", got)
			}
		})
	}
}
