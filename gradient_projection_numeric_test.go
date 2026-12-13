package svg2image

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestLinearGradientParameterExtremeScales(t *testing.T) {
	tests := []struct {
		name                 string
		x, x1, x2            float64
	}{
		{name: "ordinary", x: 5, x1: 0, x2: 10},
		{name: "very large", x: 5e199, x1: 0, x2: 1e200},
		{name: "very small", x: 5e-201, x1: 0, x2: 1e-200},
		{name: "overflowing endpoint difference", x: 0, x1: -1e308, x2: 1e308},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := linearGradientParameter(tt.x, 0, tt.x1, 0, tt.x2, 0); math.Abs(got-0.5) > 1e-14 {
				t.Fatalf("linearGradientParameter() = %g, want 0.5", got)
			}
		})
	}
}

func TestLinearGradientSampleAvoidsSquaredLengthOverflowAndUnderflow(t *testing.T) {
	stops := []gradientStop{
		{offset: 0, col: color.NRGBA{R: 255, A: 255}},
		{offset: 1, col: color.NRGBA{B: 255, A: 255}},
	}
	for _, scale := range []float64{1e-200, 1, 1e200} {
		g := &svgGradient{
			kind: "linearGradient", units: "userSpaceOnUse", spread: "pad",
			x1: 0, y1: 0, x2: scale, y2: 0, stops: stops,
		}
		got := color.NRGBAModel.Convert(g.sample(scale/2, 0, image.Rect(0, 0, 1, 1), identity())).(color.NRGBA)
		if got.A != 255 || got.R < 127 || got.R > 128 || got.B < 127 || got.B > 128 {
			t.Fatalf("sample at %g midpoint = %#v, want opaque purple midpoint", scale, got)
		}
	}
}


func TestZeroLengthLinearGradientUsesLastStopColor(t *testing.T) {
	stops := []gradientStop{
		{offset: 0, col: color.NRGBA{R: 255, A: 255}},
		{offset: 1, col: color.NRGBA{B: 255, A: 255}},
	}
	g := &svgGradient{
		kind: "linearGradient", units: "userSpaceOnUse", spread: "pad",
		x1: 7, y1: -3, x2: 7, y2: -3, stops: stops,
	}
	for _, point := range [][2]float64{{0, 0}, {7, -3}, {1e200, -1e200}} {
		for _, transform := range []matrix{identity(), {}} {
			got := color.NRGBAModel.Convert(g.sample(point[0], point[1], image.Rect(0, 0, 1, 1), transform)).(color.NRGBA)
			if got != stops[len(stops)-1].col {
				t.Fatalf("zero-length gradient at %v with transform %#v = %#v, want final stop %#v", point, transform, got, stops[len(stops)-1].col)
			}
		}
	}
}
