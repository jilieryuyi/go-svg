package svg2image

import (
	"image/color"
	"testing"
)

func TestCSSColor4GamutMappingPreservesAlphaAndLightnessEndpoints(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  color.NRGBA
	}{
		{"color(display-p3 1 1 0 / 50%)", color.NRGBA{R:253, G:254, B:0, A:128}},
		{"oklch(100% 0.3 40)", color.NRGBA{R:255, G:255, B:255, A:255}},
		{"oklch(0% 0.3 240)", color.NRGBA{A:255}},
	} {
		t.Run(tc.value, func(t *testing.T) {
			got := parseColor(tc.value)
			if got == nil {
				t.Fatalf("parseColor(%q) returned nil", tc.value)
			}
			actual := color.NRGBAModel.Convert(got).(color.NRGBA)
			if actual != tc.want {
				t.Fatalf("parseColor(%q) = %#v, want %#v", tc.value, actual, tc.want)
			}
		})
	}
}

func TestCSSColor4GamutMappingLeavesInGamutEncodedSRGBUntouched(t *testing.T) {
	input := [3]float64{0.25, 0.5, 0.75}
	got := mapSRGBGamutOKLCH(input)
	if got != input {
		t.Fatalf("in-gamut color changed: got %v, want %v", got, input)
	}
}

func TestCSSColor4LocalMINDEUsesOKLabDeltaE(t *testing.T) {
	a := [3]float64{0.5, 0.1, -0.2}
	b := [3]float64{0.5, 0.1, -0.2}
	if got := deltaEOK(a, b); got != 0 {
		t.Fatalf("deltaEOK identical colors = %v, want 0", got)
	}
	b[2] += 0.02
	if got := deltaEOK(a, b); got < 0.019999 || got > 0.020001 {
		t.Fatalf("deltaEOK difference = %v, want 0.02", got)
	}
}
