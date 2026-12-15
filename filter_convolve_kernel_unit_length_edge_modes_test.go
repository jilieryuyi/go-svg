package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestConvolveKernelUnitLengthFractionalSpacingAcrossEdgeModes(t *testing.T) {
	bounds := image.Rect(-3, 2, -1, 3)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-3, 2, color.RGBA{R: 20, G: 20, B: 20, A: 255})
	src.SetRGBA(-2, 2, color.RGBA{R: 100, G: 100, B: 100, A: 255})

	tests := []struct {
		mode string
		want uint8
		wantAlpha uint8
	}{
		{mode: "duplicate", want: 100, wantAlpha: 255},
		{mode: "wrap", want: 60, wantAlpha: 255},
		{mode: "none", want: 0, wantAlpha: 0},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			dst := image.NewRGBA(bounds)
			convolveMatrixRGBAWithUnitLength(
				dst, src, []float64{0, 1}, 2, 1, 1, 0, 0, 0, tc.mode, false,
				matrix{a: 1.5, d: 1}, matrix{},
			)
			got := dst.RGBAAt(-2, 2)
			if got.R != tc.want || got.G != tc.want || got.B != tc.want || got.A != tc.wantAlpha {
				t.Fatalf("fractional sample at right edge = %#v, want grayscale %d alpha %d", got, tc.want, tc.wantAlpha)
			}
		})
	}
}
