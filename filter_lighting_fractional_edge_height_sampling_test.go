package svg2image

import (
	"image"
	"math"
	"testing"
)

func TestSVGFilterAlphaHeightAtFractionalSamplesAcrossAllBoundaries(t *testing.T) {
	bounds := image.Rect(7, 11, 9, 13)
	src := image.NewRGBA(bounds)
	setLightingAlpha(src, 7, 11, 255)
	setLightingAlpha(src, 8, 11, 64)
	setLightingAlpha(src, 7, 12, 128)
	setLightingAlpha(src, 8, 12, 0)

	// Coordinates are in pixel-edge space. Expected values below are computed
	// from the four source alpha values and transparent samples outside bounds;
	// they intentionally do not call the production interpolation helper.
	cases := []struct {
		name string
		x, y float64
		want float64
	}{
		{name: "top-left corner", x: 7, y: 11, want: 0.5},
		{name: "top edge fractional x", x: 7.75, y: 11, want: 0.5*(255*0.25+64*0.75)/255},
		{name: "top-right corner", x: 9, y: 11, want: 0.5*64*0.25/255},
		{name: "left edge fractional y", x: 7, y: 11.75, want: 0.5*(255*0.25+128*0.75)/255},
		{name: "interior fractional x and y", x: 7.75, y: 11.25, want: 2*(255*0.75*0.25+64*0.25*0.25+128*0.75*0.75)/255},
		{name: "right edge fractional y", x: 9, y: 11.75, want: 0.5*64*0.25*0.25/255},
		{name: "bottom-left corner", x: 7, y: 13, want: 0.5*128*0.25/255},
		{name: "bottom edge fractional x", x: 7.75, y: 13, want: 0.5*128*0.25*0.75/255},
		{name: "bottom-right corner", x: 9, y: 13, want: 0},
		{name: "outside left", x: 6.25, y: 12, want: 0},
		{name: "outside bottom", x: 8, y: 13.75, want: 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := svgFilterAlphaHeightAt(src, tc.x, tc.y, 2)
			if math.Abs(got-tc.want) > 1e-12 {
				t.Fatalf("height at (%v,%v) = %.15f, want %.15f", tc.x, tc.y, got, tc.want)
			}
		})
	}
}
