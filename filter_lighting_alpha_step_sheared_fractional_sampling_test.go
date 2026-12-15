package svg2image

import (
	"image"
	"math"
	"testing"
)

func TestSVGFilterLightingAlphaStepFractionalSamplesAcrossShearedBoundary(t *testing.T) {
	// A hand-authored vertical alpha step: the two columns on the left are
	// transparent and the two on the right are opaque. Both rows are equal,
	// making the independently calculated bilinear edge samples unambiguous.
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 2; x < 4; x++ {
			i := src.PixOffset(x, y)
			src.Pix[i+3] = 255
		}
	}

	// These are pixel-edge coordinates after mapping device-space sample
	// positions through the inverse of a shear. The mapped x coordinates
	// straddle the alpha discontinuity at the boundary between columns 1 and 2.
	// y is held at a pixel center so the expected values reduce to 1-D lerps.
	cases := []struct {
		name string
		x    float64
		want float64
	}{
		{name: "transparent side", x: 1.25, want: 0},
		{name: "quarter across step", x: 1.75, want: 0.5},
		{name: "middle of step", x: 2.0, want: 1},
		{name: "three quarters across step", x: 2.25, want: 1.5},
		{name: "opaque side", x: 2.75, want: 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := svgFilterAlphaHeightAt(src, tc.x, 0.5, 2)
			if math.Abs(got-tc.want) > 1e-12 {
				t.Fatalf("height at sheared fractional sample (%v,0.5) = %.15f, want %.15f", tc.x, got, tc.want)
			}
		})
	}
}
