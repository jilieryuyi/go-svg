package svg2image

import (
	"bytes"
	"image/color"
	"testing"
)

func TestParseCSSColor4MissingComponentsInModernSyntax(t *testing.T) {
	tests := []struct {
		name, input string
		want color.NRGBA
	}{
		{"rgb missing red", "rgb(none 0 0)", color.NRGBA{A: 255}},
		{"rgb missing green", "rgb(255 none 0)", color.NRGBA{R: 255, A: 255}},
		{"rgb missing blue and alpha", "rgb(255 0 none / none)", color.NRGBA{R: 255}},
		{"hsl missing hue", "hsl(none 100% 50%)", color.NRGBA{R: 255, A: 255}},
		{"hsl missing saturation", "hsl(120 none 50%)", color.NRGBA{R: 128, G: 128, B: 128, A: 255}},
		{"hsl missing lightness", "hsl(120 100% none)", color.NRGBA{A: 255}},
		{"hwb missing whiteness", "hwb(0 none 0%)", color.NRGBA{R: 255, A: 255}},
		{"hwb missing blackness", "hwb(0 0% none)", color.NRGBA{R: 255, A: 255}},
		{"hwb missing hue and alpha", "hwb(none 20% 30% / none)", color.NRGBA{R: 140, G: 13, B: 13}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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

func TestParseCSSColor4MissingComponentsRemainInvalidInLegacySyntax(t *testing.T) {
	for _, input := range []string{
		"rgb(none, 0, 0)",
		"rgba(255, 0, 0, none)",
		"hsl(none, 100%, 50%)",
		"hsla(120, none, 50%, 1)",
	} {
		if got := parseColor(input); got != nil {
			t.Errorf("parseColor(%q) = %#v, want nil for legacy comma syntax", input, got)
		}
	}
}

func renderCSSColorPixel(t *testing.T, value string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2"><rect width="2" height="2" fill="` + value + `"/></svg>`)
	img, err := Render(source, Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("Render fill %q: %v", value, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestCSSColor4MissingComponentsRenderAsZero(t *testing.T) {
	cases := []struct {
		name, missing, zero string
	}{
		{"rgb", "rgb(none 20 30 / 50%)", "rgb(0 20 30 / 50%)"},
		{"hsl", "hsl(120 none 50%)", "hsl(120 0% 50%)"},
		{"hwb", "hwb(240 20% none)", "hwb(240 20% 0%)"},
		{"color", "color(srgb none 0.25 0.5 / none)", "color(srgb 0 0.25 0.5 / 0)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := renderCSSColorPixel(t, tc.missing)
			want := renderCSSColorPixel(t, tc.zero)
			if !bytes.Equal(got, want) {
				t.Fatalf("%s missing-component rendering differs from zero-component rendering", tc.name)
			}
		})
	}
}
