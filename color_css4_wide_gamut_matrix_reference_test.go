package svg2image

import (
	"bytes"
	"testing"
)

func TestCSSColor4WideGamutChromaticMatrixReferenceVectors(t *testing.T) {
	// Reference pixels are independently calculated from the CSS Color 4
	// transfer curves, published RGB-to-XYZ matrices, D50/D65 adaptation,
	// and the standard sRGB output transfer function.
	cases := []struct {
		name, value string
		want        []byte
	}{
		{"a98-rgb", "color(a98-rgb 0.5 0.4 0.3)", []byte{137, 102, 74, 255}},
		{"rec2020", "color(rec2020 0.5 0.4 0.3)", []byte{154, 112, 87, 255}},
		{"prophoto-rgb", "color(prophoto-rgb 0.5 0.4 0.3)", []byte{171, 115, 90, 255}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pixels := renderCSSColorPixel(t, tc.value)
			if len(pixels) < 4 || !bytes.Equal(pixels[:4], tc.want) {
				t.Fatalf("Render(%q) first pixel = %v, want %v", tc.value, pixels[:4], tc.want)
			}
		})
	}
}
