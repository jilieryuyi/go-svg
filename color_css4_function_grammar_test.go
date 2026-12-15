package svg2image

import (
	"image/color"
	"testing"
)

func TestParseCSSColor4RejectsMixedLegacyAndModernGrammar(t *testing.T) {
	invalid := []string{
		"rgb(1, 2 3)",
		"rgb(1 2, 3)",
		"rgb(1, 2, 3 / 0.5)",
		"rgba(1, 2, 3 / 0.5)",
		"hsl(0, 100% 50%)",
		"hsl(0 100%, 50%)",
		"hsla(120, 100%, 50% / 0.5)",
		"rgb(1 2 3 0.5)",
		"hsl(120 50% 50% 0.5)",
		"rgb(1, 2, 3, 0.5)",
		"hsl(120, 50%, 50%, 0.5)",
		"rgb(100%, 0, 0)",
		"rgba(100%, 0%, 0%, 0.5)",
		"color(srgb, 1, 0, 0)",
		"hwb(0, 0%, 0%)",
	}
	for _, input := range invalid {
		if got := parseColor(input); got != nil {
			t.Errorf("parseColor(%q) = %#v, want nil", input, got)
		}
	}
}

func TestParseCSSColor4AcceptsLegacyRGBAndHSLForms(t *testing.T) {
	tests := []struct {
		input string
		want color.NRGBA
	}{
		{"rgb(100%, 0%, 0%)", color.NRGBA{R: 255, A: 255}},
		{"rgba(255, 0, 0, 50%)", color.NRGBA{R: 255, A: 128}},
		{"hsl(120, 100%, 50%)", color.NRGBA{G: 255, A: 255}},
		{"hsla(240, 100%, 50%, 0.25)", color.NRGBA{B: 255, A: 64}},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := parseColor(tt.input)
			if got == nil {
				t.Fatalf("parseColor(%q) returned nil", tt.input)
			}
			actual := color.NRGBAModel.Convert(got).(color.NRGBA)
			if actual != tt.want {
				t.Fatalf("parseColor(%q) = %#v, want %#v", tt.input, actual, tt.want)
			}
		})
	}
}

func TestParseCSSColor4AcceptsModernRGBHSLAndHWBForms(t *testing.T) {
	for _, input := range []string{
		"rgb(100% 0 0 / 50%)",
		"rgba(255 0 0 / none)",
		"hsl(120 100% 50% / 25%)",
		"hsla(240 100% 50% / none)",
		"hwb(30 10% 20% / 0.5)",
	} {
		if got := parseColor(input); got == nil {
			t.Errorf("parseColor(%q) returned nil", input)
		}
	}
}
