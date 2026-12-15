package svg2image

import (
	"bytes"
	"testing"
)

func TestCSSColor4A98Rec2020ProPhotoNeutralReferenceValues(t *testing.T) {
	cases := []struct {
		name, value string
		want        []byte
	}{
		{"a98-rgb gamma", "color(a98-rgb 0.5 0.5 0.5)", []byte{129, 129, 129, 255}},
		{"rec2020 gamma", "color(rec2020 0.5 0.5 0.5)", []byte{120, 120, 120, 255}},
		{"prophoto gamma", "color(prophoto-rgb 0.5 0.5 0.5)", []byte{146, 146, 146, 255}},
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

func TestCSSColor4WideGamutTransferFunctionLinearToes(t *testing.T) {
	cases := []struct {
		name, value string
		want        []byte
	}{
		{"prophoto linear toe", "color(prophoto-rgb 0.01 0.01 0.01)", []byte{2, 2, 2, 255}},
		{"rec2020 linear toe", "color(rec2020 0.04 0.04 0.04)", []byte{24, 24, 24, 255}},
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
