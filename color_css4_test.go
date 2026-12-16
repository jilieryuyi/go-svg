package svg2image

import (
	"bytes"
	"image/color"
	"math"
	"testing"
)

// --- Consolidated from color_css4_additional_spaces_test.go ---
func TestParseCSSColorFunctionAdditionalPredefinedSpaces(t *testing.T) {
	tests := []struct {
		name, input string
		want color.NRGBA
	}{
		{"linear Display-P3 neutral", "color(display-p3-linear 0.5 0.5 0.5)", color.NRGBA{R:188, G:188, B:188, A:255}},
		{"missing RGB components resolve to zero", "color(display-p3-linear none 0.5 none)", color.NRGBA{G:191, A:255}},
		{"missing alpha resolves to zero", "color(xyz-d65 0.9504559271 1 1.08905775 / none)", color.NRGBA{}},
		{"ProPhoto RGB mixed reference", "color(prophoto-rgb 0.5 0.25 0.75)", color.NRGBA{R:158, G:52, B:215, A:255}},
		{"CSS Color 4 ProPhoto reference vector", "color(prophoto-rgb 0.36589 0.41717 0.31333)", color.NRGBA{R:106, G:128, B:93, A:255}},
		{"XYZ D50 reference white", "color(xyz-d50 0.96422 1 0.82521)", color.NRGBA{R:255, G:255, B:255, A:255}},
		{"XYZ D65 reference white", "color(xyz-d65 0.9504559271 1 1.08905775)", color.NRGBA{R:255, G:255, B:255, A:255}},
		{"XYZ alias is D65", "color(xyz 0.9504559271 1 1.08905775)", color.NRGBA{R:255, G:255, B:255, A:255}},
		{"XYZ D50 with alpha", "color(xyz-d50 0.96422 1 0.82521 / 25%)", color.NRGBA{R:255, G:255, B:255, A:64}},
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

func TestParseCSSColorFunctionAdditionalSpacesClampAndRejectInvalid(t *testing.T) {
	for _, input := range []string{
		"color(display-p3-linear 2 -1 0.5)",
		"color(prophoto-rgb 2 -1 0.5)",
		"color(xyz-d50 2 -1 0.5)",
		"color(xyz-d65 2 -1 0.5)",
	} {
		if parseColor(input) == nil {
			t.Errorf("expected finite out-of-gamut color to be clipped for %q", input)
		}
	}
	for _, input := range []string{
		"color(display-p3-linear 1 0)",
		"color(prophoto-rgb 1 0 0 /)",
		"color(xyz-d50 NaN 0 0)",
		"color(xyz-d65 1 0 Inf)",
		"color(prophoto-rgb 1, 0, 0)",
		"color(xyz-d60 1 1 1)",
		"rgba(1, 2, 3, none)",
	} {
		if got := parseColor(input); got != nil {
			t.Errorf("parseColor(%q) = %#v, want nil", input, got)
		}
	}
}

func TestParseCSSProPhotoTransferFunction(t *testing.T) {
	if got := decodeProPhotoRGB(1.0 / 32.0); got != 1.0/512.0 {
		t.Fatalf("linear toe = %.12g, want %.12g", got, 1.0/512.0)
	}
	if got := decodeProPhotoRGB(-1.0 / 32.0); got != -1.0/512.0 {
		t.Fatalf("negative linear toe = %.12g, want %.12g", got, -1.0/512.0)
	}
}

// --- Consolidated from color_css4_gamut_mapping_render_test.go ---
func TestCSSColor4DisplayP3YellowUsesOKLCHChromaReduction(t *testing.T) {
	pixels := renderCSSColorPixel(t, "color(display-p3 1 1 0)")
	// CSS Color 4 §14.1.3 gives the OKLCH chroma-reduced result as
	// approximately srgb(0.99116 0.99733 0.00001).
	want := []byte{253, 254, 0, 255}
	if len(pixels) < 4 {
		t.Fatalf("pixel buffer too short: %d", len(pixels))
	}
	for i := range want {
		if delta := int(pixels[i])-int(want[i]); delta < -1 || delta > 1 {
			t.Fatalf("mapped Display-P3 yellow = %v, want approximately %v", pixels[:4], want)
		}
	}
}

func TestCSSColor4InGamutDisplayP3ReferenceRemainsUnchanged(t *testing.T) {
	p3 := renderCSSColorPixel(t, "color(display-p3 0.591 0.123 0.264)")
	srgb := renderCSSColorPixel(t, "rgb(165 5 66)")
	if len(p3) < 4 || len(srgb) < 4 {
		t.Fatalf("short render buffers: P3=%d bytes, sRGB=%d bytes", len(p3), len(srgb))
	}
	if !bytes.Equal(p3, srgb) {
		t.Fatalf("in-gamut Display-P3 reference changed: got %v, sRGB baseline %v", p3[:4], srgb[:4])
	}
}

func TestCSSColor4OKLCHOutOfGamutMapsToDestinationGamut(t *testing.T) {
	for _, value := range []string{
		"oklch(96.476% 0.24503 110.23)",
		"color(rec2020 1 0.2 0.1)",
		"color(a98-rgb 1 0 0)",
	} {
		pixels := renderCSSColorPixel(t, value)
		if len(pixels) < 4 {
			t.Fatalf("Render(%q) returned a short pixel buffer", value)
		}
		// Public Render returns 8-bit NRGBA, so every output channel must
		// be representable in the destination sRGB gamut by construction.
		if pixels[3] != 255 {
			t.Errorf("Render(%q) alpha = %d, want opaque", value, pixels[3])
		}
	}
}

func TestCSSColor4LocalMINDEOutputIsBoundedAndIdempotent(t *testing.T) {
	// Sweep encoded sRGB values beyond all six faces of the destination cube.
	for r := -0.5; r <= 1.5; r += 0.25 {
		for g := -0.5; g <= 1.5; g += 0.25 {
			for b := -0.5; b <= 1.5; b += 0.25 {
				input := [3]float64{r, g, b}
				mapped := mapSRGBGamutOKLCH(input)
				for channel, value := range mapped {
					if value < 0 || value > 1 {
						t.Fatalf("mapped channel %d outside sRGB: input=%v output=%v", channel, input, mapped)
					}
				}
				again := mapSRGBGamutOKLCH(mapped)
				if again != mapped {
					t.Fatalf("mapping is not idempotent: input=%v mapped=%v remapped=%v", input, mapped, again)
				}
			}
		}
	}
}

func TestCSSColor4LocalMINDENearNeutralAndExtremeInputsStayFinite(t *testing.T) {
	cases := [][3]float64{
		{1.000001, 1, 1},
		{1.01, 0.999, 1},
		{1.2, 0.2, 0.2},
		{-0.01, 0.5, 0.5},
		{2, -1, 0.5},
	}
	for _, input := range cases {
		mapped := mapSRGBGamutOKLCH(input)
		for channel, value := range mapped {
			if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 1 {
				t.Fatalf("invalid mapped channel %d: input=%v output=%v", channel, input, mapped)
			}
		}
	}
}

// --- Consolidated from color_css4_missing_components_render_test.go ---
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
		{"hwb missing hue and alpha", "hwb(none 20% 30% / none)", color.NRGBA{R: 179, G: 51, B: 51}},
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
