package svg2image

import (
	"bytes"
	"image/color"
	"math"
	"strings"
	"testing"
)

// Consolidated from color_test.go
func TestParseCSSColorFunctions(t *testing.T) {
	tests:=[]struct{name,input string;want color.NRGBA}{
		{"rgb comma","rgb(12, 34, 56)",color.NRGBA{R:12,G:34,B:56,A:255}},
		{"rgba comma","rgba(12, 34, 56, 0.5)",color.NRGBA{R:12,G:34,B:56,A:128}},
		{"rgb percentages","rgb(100% 0% 50%)",color.NRGBA{R:255,G:0,B:128,A:255}},
		{"rgb slash alpha","rgb(255 0 0 / 25%)",color.NRGBA{R:255,G:0,B:0,A:64}},
		{"hsl red","hsl(0, 100%, 50%)",color.NRGBA{R:255,G:0,B:0,A:255}},
		{"hsla blue","hsla(240, 100%, 50%, 0.5)",color.NRGBA{R:0,G:0,B:255,A:128}},
		{"hsl turn","hsl(0.5turn 100% 50%)",color.NRGBA{R:0,G:255,B:255,A:255}},
		{"hsl radians","hsl(4.1887902047863905rad 100% 50%)",color.NRGBA{R:0,G:0,B:255,A:255}},
		{"hsl grads","hsl(100grad 100% 50%)",color.NRGBA{R:128,G:255,B:0,A:255}},
		{"rebecca purple","rebeccapurple",color.NRGBA{R:102,G:51,B:153,A:255}},
	}
	for _,tt:=range tests {t.Run(tt.name,func(t *testing.T){got:=parseColor(tt.input);if got==nil{t.Fatalf("parseColor(%q) returned nil",tt.input)};actual:=color.NRGBAModel.Convert(got).(color.NRGBA);if actual!=tt.want{t.Fatalf("parseColor(%q)=%#v want %#v",tt.input,actual,tt.want)}})}
}

func TestParseCSSColorRejectsMalformedFunctions(t *testing.T) {
	for _,input:=range []string{"rgb(1,2)","hsl(0, 50, 50%)","rgba(1,2,3,wat)","rgba(1 2 3 / NaN%)","rgb(NaN 0 0)","#12xz"} {if got:=parseColor(input);got!=nil{t.Errorf("parseColor(%q)=%#v, want nil",input,got)}}
}

func TestParseCSSColorClampsOutOfRangeChannels(t *testing.T) {
	got:=color.NRGBAModel.Convert(parseColor("rgb(300 -10 20)")).(color.NRGBA)
	want:=color.NRGBA{R:255,G:0,B:20,A:255};if got!=want{t.Fatalf("got %#v want %#v",got,want)}
}
func TestParseHexColorPreservesAlpha(t *testing.T) {
	for _,tt:=range []struct{input string;want color.NRGBA}{{"#ff000080",color.NRGBA{R:255,A:128}},{"#f008",color.NRGBA{R:255,A:0x88}}} {
		got:=color.NRGBAModel.Convert(parseColor(tt.input)).(color.NRGBA);if got!=tt.want{t.Errorf("parseColor(%q)=%#v want %#v",tt.input,got,tt.want)}
	}
}
func TestParseExtendedCSSNamedColors(t *testing.T) {
	tests:=map[string]color.NRGBA{
		"aliceblue":{R:240,G:248,B:255,A:255},
		"brown":{R:165,G:42,B:42,A:255},
		"cornflowerblue":{R:100,G:149,B:237,A:255},
		"darkslategray":{R:47,G:79,B:79,A:255},
		"goldenrod":{R:218,G:165,B:32,A:255},
		"hotpink":{R:255,G:105,B:180,A:255},
		"rebeccapurple":{R:102,G:51,B:153,A:255},
		"whitesmoke":{R:245,G:245,B:245,A:255},
	}
	for input,want:=range tests {t.Run(input,func(t *testing.T){got:=color.NRGBAModel.Convert(parseColor(input)).(color.NRGBA);if got!=want{t.Fatalf("parseColor(%q)=%#v want %#v",input,got,want)}})}
}

func TestParseCSSHWBColors(t *testing.T) {
	tests := []struct {
		name string
		input string
		want color.NRGBA
	}{
		{"pure red", "hwb(0 0% 0%)", color.NRGBA{R:255,A:255}},
		{"half white red", "hwb(0 50% 0%)", color.NRGBA{R:255,G:128,B:128,A:255}},
		{"green with white and black", "hwb(120 20% 30% / 50%)", color.NRGBA{R:51,G:179,B:51,A:128}},
		{"normalized gray", "hwb(240 60% 60%)", color.NRGBA{R:128,G:128,B:128,A:255}},
		{"wrapped hue", "hwb(-240deg 0% 0%)", color.NRGBA{R:0,G:255,B:0,A:255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseColor(tt.input)
			if got == nil { t.Fatalf("parseColor(%q) returned nil", tt.input) }
			actual := color.NRGBAModel.Convert(got).(color.NRGBA)
			if actual != tt.want { t.Fatalf("parseColor(%q) = %#v, want %#v", tt.input, actual, tt.want) }
		})
	}
}

func TestParseCSSHWBRejectsMalformedValues(t *testing.T) {
	for _, input := range []string{
		"hwb(0 20 30%)",
		"hwb(0 20% 30% 40%)",
		"hwb(NaN 0% 0%)",
		"hwb(0 0% 0% / NaN)",
	} {
		if got := parseColor(input); got != nil {
			t.Errorf("parseColor(%q) = %#v, want nil", input, got)
		}
	}
}

func TestParseCSSHWBRejectsCommaSyntax(t *testing.T) {
	for _, input := range []string{
		"hwb(0, 20%, 30%)",
		"hwb(0 20%, 30%)",
	} {
		if got := parseColor(input); got != nil {
			t.Errorf("parseColor(%q) = %#v, want nil", input, got)
		}
	}
}

func TestParseCSSColorFunctionSRGB(t *testing.T) {
 tests:=[]struct{name,input string;want color.NRGBA}{
  {"sRGB primaries","color(srgb 1 0 0)",color.NRGBA{R:255,A:255}},
  {"sRGB percentages","color(srgb 100% 0% 50% / 25%)",color.NRGBA{R:255,B:128,A:64}},
  {"sRGB clamps","color(srgb 2 -1 0.5)",color.NRGBA{R:255,B:128,A:255}},
  {"linear sRGB transfer","color(srgb-linear 0.5 0 0)",color.NRGBA{R:188,A:255}},
  {"Display-P3 red converted to sRGB","color(display-p3 1 0 0)",color.NRGBA{R:255,A:255}},
  {"Display-P3 mixed color","color(display-p3 0.8 0.2 0.1)",color.NRGBA{R:222,G:24,A:255}},
  {"Display-P3 neutral gray","color(display-p3 50% 50% 50% / 40%)",color.NRGBA{R:128,G:128,B:128,A:102}},
  {"Adobe RGB mixed color","color(a98-rgb 0.5 0.25 0.75)",color.NRGBA{R:146,G:62,B:196,A:255}},
  {"Adobe RGB neutral gray","color(a98-rgb 0.5 0.5 0.5)",color.NRGBA{R:129,G:129,B:129,A:255}},
  {"Rec.2020 red primary","color(rec2020 1 0 0)",color.NRGBA{R:255,A:255}},
  {"Rec.2020 mixed color","color(rec2020 0.5 0.25 0.75)",color.NRGBA{R:139,G:30,B:196,A:255}},
  {"Rec.2020 neutral gray","color(rec2020 0.5 0.5 0.5)",color.NRGBA{R:120,G:120,B:120,A:255}},
 }
 for _,tt:=range tests { t.Run(tt.name,func(t *testing.T){
  got:=parseColor(tt.input);if got==nil {t.Fatalf("parseColor(%q) returned nil",tt.input)}
  actual:=color.NRGBAModel.Convert(got).(color.NRGBA)
  if actual!=tt.want {t.Fatalf("parseColor(%q)=%#v want %#v",tt.input,actual,tt.want)}
 })}
}

func TestParseCSSColorFunctionRejectsUnsupportedSpaces(t *testing.T) {
 for _,input:=range []string{"color(xyz-d60 1 0 0)","color(srgb 1 0)","color(srgb 1 0 0 0.5)","color(srgb NaN 0 0)"} {
  if got:=parseColor(input);got!=nil {t.Errorf("parseColor(%q)=%#v, want nil",input,got)}
 }
}

func TestParseCSSColorFunctionRejectsCommaSyntax(t *testing.T) {
 if got:=parseColor("color(srgb 1, 0, 0)");got!=nil {
  t.Errorf("comma-separated color() = %#v, want nil",got)
 }
}

// Consolidated from color_css4_wide_gamut_matrix_reference_test.go
func TestCSSColor4WideGamutChromaticMatrixReferenceVectors(t *testing.T) {
	// Reference pixels are independently calculated from the CSS Color 4
	// transfer curves, published RGB-to-XYZ matrices, D50/D65 adaptation,
	// and the standard sRGB output transfer function.
	cases := []struct {
		name, value string
		want        []byte
	}{
		{"a98-rgb", "color(a98-rgb 0.5 0.4 0.3)", []byte{137, 102, 74, 255}},
		{"rec2020", "color(rec2020 0.5 0.4 0.3)", []byte{136, 90, 62, 255}},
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

// Consolidated from color_css4_display_p3_reference_render_test.go
func TestCSSColor4DisplayP3TransferFunctionReferenceVector(t *testing.T) {
	// CSS Color 4 §10.5 gives these as equivalent display-P3 and
	// linear-light display-P3 coordinates.
	encoded := renderCSSColorPixel(t, "color(display-p3 0.591 0.123 0.264)")
	linear := renderCSSColorPixel(t, "color(display-p3-linear 0.3081 0.014 0.0567)")
	want := []byte{165, 5, 66, 255}
	if len(encoded) < 4 || !bytes.Equal(encoded[:4], want) {
		t.Fatalf("encoded Display-P3 pixel = %v, want %v", encoded[:4], want)
	}
	if len(linear) < 4 || !bytes.Equal(linear[:4], want) {
		t.Fatalf("linear Display-P3 pixel = %v, want %v", linear[:4], want)
	}
	if !bytes.Equal(encoded, linear) {
		t.Fatalf("encoded and linear Display-P3 reference forms render differently")
	}
}

func TestCSSColor4DisplayP3WhiteMatchesSRGBWhite(t *testing.T) {
	p3 := renderCSSColorPixel(t, "color(display-p3 1 1 1)")
	srgb := renderCSSColorPixel(t, "#FFFFFF")
	if !bytes.Equal(p3, srgb) {
		t.Fatalf("Display-P3 D65 white differs from sRGB D65 white")
	}
}

// Consolidated from color_css4_wide_gamut_transfer_reference_test.go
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
	// ProPhoto RGB retains its linear toe; CSS Color 4's current Rec.2020
	// definition uses the BT.1886 gamma-2.4 display transfer function.
	cases := []struct {
		name, value string
		want        []byte
	}{
		{"prophoto linear toe", "color(prophoto-rgb 0.01 0.01 0.01)", []byte{2, 2, 2, 255}},
		{"rec2020 gamma 2.4", "color(rec2020 0.04 0.04 0.04)", []byte{1, 1, 1, 255}},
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

// Consolidated from color_css4_local_minde_boundary_test.go
func TestCSSColor4GamutMappingPreservesAlphaAndLightnessEndpoints(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  color.NRGBA
	}{
		// Local-MINDE retains slightly more chroma than a hard chroma-boundary
		// search for Display-P3 yellow; this is the selected CSS Color 4 mapper.
		{"color(display-p3 1 1 0 / 50%)", color.NRGBA{R:254, G:255, B:0, A:128}},
		{"oklch(100% 0.3 40)", color.NRGBA{R:255, G:255, B:255, A:255}},
		{"oklch(100% 0.3 40 / 50%)", color.NRGBA{R:255, G:255, B:255, A:128}},
		{"oklch(0% 0.3 240)", color.NRGBA{A:255}},
		{"oklch(0% 0.3 240 / 25%)", color.NRGBA{A:64}},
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

// Consolidated from color_css4_system_colors_test.go
// CSS Color 4 system colors depend on the user agent's color-scheme and
// environment. The renderer has no such context, so they must not silently
// resolve to host-platform colors or arbitrary hard-coded values.
func TestParseCSSSystemColorsFailClosedWithoutColorSchemeContext(t *testing.T) {
	modern := []string{
		"AccentColor", "AccentColorText", "ActiveText", "ButtonBorder",
		"ButtonFace", "ButtonText", "Canvas", "CanvasText", "Field",
		"FieldText", "GrayText", "Highlight", "HighlightText", "LinkText",
		"Mark", "MarkText", "SelectedItem", "SelectedItemText", "VisitedText",
	}
	legacy := []string{
		"ActiveBorder", "ActiveCaption", "AppWorkspace", "Background",
		"CaptionText", "InactiveBorder", "InactiveCaption",
		"InactiveCaptionText", "InfoBackground", "InfoText", "Menu",
		"MenuText", "Scrollbar", "ThreeDDarkShadow", "ThreeDFace",
		"ThreeDHighlight", "ThreeDLightShadow", "ThreeDShadow", "Window",
		"WindowFrame", "WindowText",
	}

	for _, keyword := range append(modern, legacy...) {
		t.Run(keyword, func(t *testing.T) {
			for _, input := range []string{keyword, strings.ToUpper(keyword)} {
				if got := parseColor(input); got != nil {
					t.Errorf("parseColor(%q) = %#v; want nil without an explicit system color context", input, got)
				}
			}
		})
	}
}

// Consolidated from color_css4_system_color_style_test.go
func TestSystemColorValuesUseInheritedComputedColorWhenUnsupported(t *testing.T) {
	parent := svgStyle{
		currentColor: color.RGBA{R: 210, A: 255},
		fill:         color.RGBA{G: 190, A: 255},
		stroke:       color.RGBA{B: 170, A: 255},
	}
	child := &svgNode{attrs: map[string]string{
		"color":  "CanvasText",
		"fill":   "AccentColor",
		"stroke": "VisitedText",
	}}

	got := styleFor(child, parent)
	for name, pair := range map[string][2]color.Color{
		"color":  {got.currentColor, parent.currentColor},
		"fill":   {got.fill, parent.fill},
		"stroke": {got.stroke, parent.stroke},
	} {
		actual := color.NRGBAModel.Convert(pair[0]).(color.NRGBA)
		want := color.NRGBAModel.Convert(pair[1]).(color.NRGBA)
		if actual != want {
			t.Errorf("%s computed color = %#v, want inherited %#v", name, actual, want)
		}
	}
}

func TestUnsupportedSystemColorIsNotAcceptedAsSVG2PaintFallback(t *testing.T) {
	if got := parsePaintColor("CanvasText", color.Black); got != nil {
		t.Fatalf("parsePaintColor(system color) = %#v, want nil without a color-scheme context", got)
	}
	if reference, fallback, valid := parseSVGPaintReference("url(#paint) CanvasText", color.Black); valid {
		t.Fatalf("parseSVGPaintReference returned (%q, %#v, true); unsupported system-color fallback must invalidate the declaration", reference, fallback)
	}
}

// Consolidated from color_css4_lab_xyz_reference_render_test.go
func TestCSSColor4LabXYZReferenceVectorRendersExpectedSRGB(t *testing.T) {
	// CSS Color 4 §10.9 gives these equivalent representations of #7654CD.
	// Keep the reference values independent of the implementation's matrices.
	values := []struct {
		name  string
		value string
	}{
		{"hex", "#7654CD"},
		{"rgb", "rgb(46.27% 32.94% 80.39%)"},
		{"lab", "lab(44.36% 36.05 -58.99)"},
		{"xyz-d50", "color(xyz-d50 0.2005 0.14089 0.4472)"},
		{"xyz-d65", "color(xyz-d65 0.21661 0.14602 0.59452)"},
	}
	var reference []byte
	for _, tc := range values {
		t.Run(tc.name, func(t *testing.T) {
			pixels := renderCSSColorPixel(t, tc.value)
			if len(pixels) < 4 {
				t.Fatalf("rendered pixel buffer too short: %d", len(pixels))
			}
			want := []byte{0x76, 0x54, 0xCD, 0xFF}
			if !bytes.Equal(pixels[:4], want) {
				t.Fatalf("Render(%q) first pixel = %v, want %v", tc.value, pixels[:4], want)
			}
			if reference == nil {
				reference = append([]byte(nil), pixels...)
			} else if !bytes.Equal(pixels, reference) {
				t.Fatalf("Render(%q) differs from CSS Color 4 equivalent reference", tc.value)
			}
		})
	}
}

func TestCSSColor4XYZWhiteReferenceVectors(t *testing.T) {
	for _, tc := range []struct {
		name, value string
	}{
		{"d50", "color(xyz-d50 0.9643 1 0.8251)"},
		{"d65", "color(xyz-d65 0.9505 1 1.089)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pixels := renderCSSColorPixel(t, tc.value)
			want := []byte{255, 255, 255, 255}
			if len(pixels) < 4 || !bytes.Equal(pixels[:4], want) {
				t.Fatalf("Render(%q) first pixel = %v, want %v", tc.value, pixels[:4], want)
			}
		})
	}
}

// Consolidated from color_css4_function_grammar_test.go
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
			if floats, ok := parseCSSColorFunctionFloat(tt.input); ok {
				floatColor := color.NRGBA{
					R: uint8(clampUnit(floats[0])*255+0.5),
					G: uint8(clampUnit(floats[1])*255+0.5),
					B: uint8(clampUnit(floats[2])*255+0.5),
					A: uint8(clampUnit(floats[3])*255+0.5),
				}
				if floatColor != tt.want {
					t.Fatalf("parseCSSColorFunctionFloat(%q) = %#v, want %#v", tt.input, floatColor, tt.want)
				}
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

// Consolidated from color_css4_lab_numeric_semantics_test.go
func assertCSSColorEquivalent(t *testing.T, left, right string) {
	t.Helper()
	l := parseColor(left)
	r := parseColor(right)
	if l == nil || r == nil {
		t.Fatalf("failed to parse equivalent values %q and %q", left, right)
	}
	got := color.NRGBAModel.Convert(l).(color.NRGBA)
	want := color.NRGBAModel.Convert(r).(color.NRGBA)
	if got != want {
		t.Fatalf("%q = %#v, %q = %#v", left, got, right, want)
	}
}

func TestCSSColorLabFamilyPercentageScaling(t *testing.T) {
	assertCSSColorEquivalent(t, "lch(50 30% 40)", "lch(50 45 40)")
	assertCSSColorEquivalent(t, "oklch(50% 25% 40)", "oklch(0.5 0.1 40)")
	assertCSSColorEquivalent(t, "lab(50% 32% 24%)", "lab(50 40 30)")
	assertCSSColorEquivalent(t, "oklab(50% 25% 12.5%)", "oklab(0.5 0.1 0.05)")
}

func TestCSSColorLabFamilyClampsLightnessAndNegativeChroma(t *testing.T) {
	assertCSSColorEquivalent(t, "lab(-10 0 0)", "lab(0 0 0)")
	assertCSSColorEquivalent(t, "lab(110 0 0)", "lab(100 0 0)")
	assertCSSColorEquivalent(t, "oklab(-0.5 0 0)", "oklab(0 0 0)")
	assertCSSColorEquivalent(t, "oklab(2 0 0)", "oklab(1 0 0)")
	assertCSSColorEquivalent(t, "lch(50 -20 30)", "lch(50 0 30)")
	assertCSSColorEquivalent(t, "oklch(50% -0.2 30)", "oklch(50% 0 30)")
}

func TestCSSColorLabFamilyMissingAndPowerlessHue(t *testing.T) {
	assertCSSColorEquivalent(t, "lch(50 20 none)", "lch(50 20 0)")
	assertCSSColorEquivalent(t, "oklch(50% 0 none)", "oklch(50% 0 123)")
	assertCSSColorEquivalent(t, "lch(50 0 none)", "lch(50 0 270)")
}

func TestCSSColorLabFamilyRejectsNonFiniteComponents(t *testing.T) {
	for _, input := range []string{
		"lab(NaN 0 0)",
		"lab(50 Inf 0)",
		"lch(50 20 -Inf)",
		"oklab(NaN 0 0)",
		"oklch(50% 0.2 NaN)",
		"oklch(50% Inf 0)",
	} {
		if got := parseColor(input); got != nil {
			t.Errorf("parseColor(%q) = %#v, want nil", input, got)
		}
	}
}

// Consolidated from color_css4_numeric_boundary_test.go
func TestCSSColorHueAngleUnitsAndWrapping(t *testing.T) {
	inputs := []string{
		"hsl(120 100% 50%)",
		"hsl(120deg 100% 50%)",
		"hsl(0.3333333333333333turn 100% 50%)",
		"hsl(2.0943951023931953rad 100% 50%)",
		"hsl(133.33333333333334grad 100% 50%)",
		"hsl(-240deg 100% 50%)",
		"hsl(1.2e2deg 100% 50%)",
	}
	want := color.NRGBA{G: 255, A: 255}
	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			got := parseColor(input)
			if got == nil {
				t.Fatalf("parseColor(%q) returned nil", input)
			}
			actual := color.NRGBAModel.Convert(got).(color.NRGBA)
			if actual != want {
				t.Fatalf("parseColor(%q) = %#v, want %#v", input, actual, want)
			}
		})
	}
}

func TestCSSColorLabLightnessEndpointsResolveToNeutralEndpoints(t *testing.T) {
	pairs := [][2]string{
		{"lab(0 50 0)", "lch(0 50 0)"},
		{"lab(100 50 0)", "lch(100 50 0)"},
		{"oklab(0 0.2 0)", "oklch(0 0.2 0)"},
		{"oklab(1 0.2 0)", "oklch(1 0.2 0)"},
	}
	for _, pair := range pairs {
		t.Run(pair[0], func(t *testing.T) {
			left := parseColor(pair[0])
			right := parseColor(pair[1])
			if left == nil || right == nil {
				t.Fatalf("failed to parse equivalent colors %q and %q", pair[0], pair[1])
			}
			got := color.NRGBAModel.Convert(left).(color.NRGBA)
			want := color.NRGBAModel.Convert(right).(color.NRGBA)
			if got != want {
				t.Fatalf("%q = %#v, %q = %#v", pair[0], got, pair[1], want)
			}
			isZero := pair[0] == "lab(0 50 0)" || pair[0] == "oklab(0 0.2 0)"
			if isZero {
				if got != (color.NRGBA{A: 255}) {
					t.Fatalf("%q = %#v, want exact black", pair[0], got)
				}
			} else if got != (color.NRGBA{R: 255, G: 255, B: 255, A: 255}) {
				t.Fatalf("%q = %#v, want exact white", pair[0], got)
			}
		})
	}
}

func TestCSSColorLabNeutralLightnessEndpointsRemainBlackAndWhite(t *testing.T) {
	for _, tt := range []struct {
		input string
		want color.NRGBA
	}{
		{"lab(0 0 0)", color.NRGBA{A: 255}},
		{"lab(100 0 0)", color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
		{"oklab(0 0 0)", color.NRGBA{A: 255}},
		{"oklab(1 0 0)", color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
	} {
		got := parseColor(tt.input)
		if got == nil {
			t.Fatalf("parseColor(%q) returned nil", tt.input)
		}
		actual := color.NRGBAModel.Convert(got).(color.NRGBA)
		if actual != tt.want {
			t.Errorf("parseColor(%q) = %#v, want %#v", tt.input, actual, tt.want)
		}
	}
}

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

func TestParseCSSLabAndLCHColors(t *testing.T) {
	tests := []struct {
		name, input string
		want color.NRGBA
	}{
		{"lab white", "lab(100% 0 0)", color.NRGBA{R:255,G:255,B:255,A:255}},
		{"lab black", "lab(0 0 0)", color.NRGBA{A:255}},
		{"lab neutral midpoint", "lab(50 0 0)", color.NRGBA{R:119,G:119,B:119,A:255}},
		{"lch neutral midpoint", "lch(50 0 270)", color.NRGBA{R:119,G:119,B:119,A:255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseColor(tt.input)
			if got == nil { t.Fatalf("parseColor(%q) returned nil", tt.input) }
			actual := color.NRGBAModel.Convert(got).(color.NRGBA)
			if actual != tt.want { t.Fatalf("parseColor(%q) = %#v, want %#v", tt.input, actual, tt.want) }
		})
	}
}

func TestParseCSSLabAndLCHAreEquivalent(t *testing.T) {
	lab := color.NRGBAModel.Convert(parseColor("lab(50 40 30 / 50%)")).(color.NRGBA)
	lch := color.NRGBAModel.Convert(parseColor("lch(50 50 36.86989764584402 / 0.5)")).(color.NRGBA)
	if lab != lch { t.Fatalf("lab = %#v, lch = %#v", lab, lch) }
	percent := color.NRGBAModel.Convert(parseColor("lab(50% 32% 24%)")).(color.NRGBA)
	numeric := color.NRGBAModel.Convert(parseColor("lab(50 40 30)")).(color.NRGBA)
	if percent != numeric { t.Fatalf("percentage Lab = %#v, numeric Lab = %#v", percent, numeric) }
}

func TestParseCSSOKLabAndOKLCHColors(t *testing.T) {
	tests := []struct {
		name, input string
		want color.NRGBA
	}{
		{"oklab white", "oklab(1 0 0)", color.NRGBA{R:255,G:255,B:255,A:255}},
		{"oklab black", "oklab(0% 0 0)", color.NRGBA{A:255}},
		{"oklab neutral midpoint", "oklab(0.5 0 0)", color.NRGBA{R:99,G:99,B:99,A:255}},
		{"oklch neutral midpoint", "oklch(50% 0 270)", color.NRGBA{R:99,G:99,B:99,A:255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseColor(tt.input)
			if got == nil { t.Fatalf("parseColor(%q) returned nil", tt.input) }
			actual := color.NRGBAModel.Convert(got).(color.NRGBA)
			if actual != tt.want { t.Fatalf("parseColor(%q) = %#v, want %#v", tt.input, actual, tt.want) }
		})
	}
}

func TestParseCSSOKLabAndOKLCHAreEquivalent(t *testing.T) {
	oklab := color.NRGBAModel.Convert(parseColor("oklab(0.5 0.1 0.05 / 25%)")).(color.NRGBA)
	oklch := color.NRGBAModel.Convert(parseColor("oklch(50% 0.1118033988749895 26.56505117707799 / 0.25)")).(color.NRGBA)
	if oklab != oklch { t.Fatalf("oklab = %#v, oklch = %#v", oklab, oklch) }
	percent := color.NRGBAModel.Convert(parseColor("oklab(50% 25% 12.5%)")).(color.NRGBA)
	numeric := color.NRGBAModel.Convert(parseColor("oklab(0.5 0.1 0.05)")).(color.NRGBA)
	if percent != numeric { t.Fatalf("percentage OKLab = %#v, numeric OKLab = %#v", percent, numeric) }
}

func TestParseCSSLabFamiliesClampAndRejectMalformedSyntax(t *testing.T) {
	for _, input := range []string{
		"lab(-10 0 0)", "lab(110 0 0)", "oklab(-1 0 0)", "oklab(2 0 0)",
		"lch(50 -10 30)", "oklch(0.5 -0.1 30)", "lch(50 -1% 30)",
	} {
		if parseColor(input) == nil { t.Errorf("expected clamped valid color for %q", input) }
	}
	for _, input := range []string{
		"lab(50, 0, 0)", "lch(50 20 30 0.5)", "oklab(0.5, 0, 0)",
		"oklch(0.5 0.1 30 0.5)", "lab(50 0)",
		"oklab(NaN 0 0)", "oklch(0.5 0.1 nope)",
	} {
		if got := parseColor(input); got != nil { t.Errorf("parseColor(%q) = %#v, want nil", input, got) }
	}
	if got := parseColor("oklab(0.5 none none)"); got == nil { t.Error("none components should resolve as zero") }
	if got := parseColor("lch(50 0 none)"); got == nil { t.Error("powerless hue none should be accepted") }
}

func TestParseCSSLabW3CReferenceVector(t *testing.T) {
	for _, input := range []string{
		"lab(51.2345% -13.6271 16.2401)",
		"lch(51.2345% 21.2 130)",
	} {
		got := color.NRGBAModel.Convert(parseColor(input)).(color.NRGBA)
		want := color.NRGBA{R:106, G:128, B:93, A:255}
		if got != want { t.Errorf("parseColor(%q) = %#v, want %#v", input, got, want) }
	}
}


func TestSVGStylesheetCompoundSelectorCascade(t *testing.T) {
 root,err:=parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><style>rect { fill: red } .shape { fill: blue } #target { fill: green } rect.shape { fill: yellow }</style><rect id="target" class="shape" fill="black" style="fill: purple"/></svg>`))
 if err!=nil{t.Fatal(err)};n:=root.children[1]
 if got,ok:=styleProperty(n,"fill");!ok||got!="purple"{t.Fatalf("inline fill = %q, %v; want purple",got,ok)}
 delete(n.attrs,"style");if got,_:=styleProperty(n,"fill");got!="green"{t.Fatalf("ID fill = %q",got)}
 delete(n.attrs,"id");if got,_:=styleProperty(n,"fill");got!="yellow"{t.Fatalf("compound fill = %q",got)}
 delete(n.attrs,"class");if got,_:=styleProperty(n,"fill");got!="red"{t.Fatalf("type fill = %q",got)}
}
func TestSVGStylesheetImportantAndSourceOrder(t *testing.T) {
 root,err:=parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><style>.shape { fill: red !important } .shape { fill: blue } rect { stroke: red } rect { stroke: blue }</style><rect class="shape" fill="black"/></svg>`))
 if err!=nil{t.Fatal(err)};n:=root.children[1]
 if got,_:=styleProperty(n,"fill");got!="red"{t.Fatalf("important fill = %q",got)}
 if got,_:=styleProperty(n,"stroke");got!="blue"{t.Fatalf("source order stroke = %q",got)}
}


func TestSVGStylesheetDescendantAndChildSelectors(t *testing.T) {
 root,err:=parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><style>g rect { fill: red } svg > g > rect { stroke: blue } svg rect { opacity: 0.5 }</style><g><rect id="nested"/></g></svg>`))
 if err!=nil{t.Fatal(err)};n:=root.children[1].children[0]
 for property,want:=range map[string]string{"fill":"red","stroke":"blue","opacity":"0.5"}{if got,ok:=styleProperty(n,property);!ok||got!=want{t.Errorf("%s = %q, %v; want %q",property,got,ok,want)}}
}
func TestSVGStylesheetAttributeSelectors(t *testing.T) {
 root,err:=parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><style>[data-role] { fill: red } [data-kind="primary"] { stroke: blue } [class~="active"] { opacity: 0.25 } [lang|="en"] { display: none }</style><rect data-role="shape" data-kind="primary" class="active large" lang="en-US"/></svg>`))
 if err!=nil{t.Fatal(err)};n:=root.children[1]
 for property,want:=range map[string]string{"fill":"red","stroke":"blue","opacity":"0.25","display":"none"}{if got,ok:=styleProperty(n,property);!ok||got!=want{t.Errorf("%s = %q, %v; want %q",property,got,ok,want)}}
}


func TestSVGStylesheetSiblingCombinators(t *testing.T) {
 root,err:=parseSVG(strings.NewReader("<svg xmlns=\"http://www.w3.org/2000/svg\"><style>rect + circle { fill: red } rect ~ path { stroke: blue }</style><g><rect/><circle id=\"adjacent\"/><circle/><path id=\"later\"/></g></svg>"))
 if err!=nil{t.Fatal(err)}
 g:=root.children[1];adjacent:=g.children[1];later:=g.children[3]
 if got,ok:=styleProperty(adjacent,"fill");!ok||got!="red"{t.Fatalf("adjacent sibling fill = %q, %v",got,ok)}
 if got,ok:=styleProperty(later,"stroke");!ok||got!="blue"{t.Fatalf("general sibling stroke = %q, %v",got,ok)}
}
func TestSVGStylesheetStructuralPseudoClasses(t *testing.T) {
 root,err:=parseSVG(strings.NewReader("<svg xmlns=\"http://www.w3.org/2000/svg\"><style>:root { color: red } g > rect:first-child { fill: blue } rect:last-child { stroke: green } rect:only-child { opacity: 0.5 }</style><g><rect id=\"first\"/><rect id=\"last\"/></g><g><rect id=\"only\"/></g></svg>"))
 if err!=nil{t.Fatal(err)}
 if got,_:=styleProperty(root,"color");got!="red"{t.Fatalf(":root color = %q",got)}
 g:=root.children[1];first,last:=g.children[0],g.children[1]
 if got,_:=styleProperty(first,"fill");got!="blue"{t.Fatalf("first-child fill = %q",got)}
 if got,_:=styleProperty(last,"stroke");got!="green"{t.Fatalf("last-child stroke = %q",got)}
 only:=root.children[2].children[0];if got,_:=styleProperty(only,"opacity");got!="0.5"{t.Fatalf("only-child opacity = %q",got)}
}


func TestSVGStylesheetNthStructuralPseudoClasses(t *testing.T) {
 root,err:=parseSVG(strings.NewReader("<svg xmlns=\"http://www.w3.org/2000/svg\"><style>rect:nth-child(2n + 1) { fill: red } rect:nth-child(-n + 2) { stroke: blue } rect:nth-of-type(2n) { opacity: 0.5 } circle:nth-last-child(2) { display: none } rect:nth-last-of-type(1) { visibility: hidden }</style><g><rect id=\"r1\"/><circle id=\"c1\"/><rect id=\"r2\"/><rect id=\"r3\"/><circle id=\"c2\"/><rect id=\"r4\"/></g></svg>"))
 if err!=nil{t.Fatal(err)}
 g:=root.children[1]
 cases:=[]struct{node *svgNode;property,want string}{
  {g.children[0],"fill","red"},
  {g.children[0],"stroke","blue"},
  {g.children[2],"opacity","0.5"},
  {g.children[4],"display","none"},
  {g.children[5],"visibility","hidden"},
 }
 for _,tc:=range cases{if got,ok:=styleProperty(tc.node,tc.property);!ok||got!=tc.want{t.Errorf("%s on %s = %q, %v; want %q",tc.property,tc.node.attrs["id"],got,ok,tc.want)}}
 if _,ok:=styleProperty(g.children[2],"stroke");ok{t.Error("third child unexpectedly matched -n+2")}
}
func TestCSSNthExpressionParsing(t *testing.T) {
 cases:=[]struct{input string;a,b int;ok bool}{
  {"odd",2,1,true},{"even",2,0,true},{"n",1,0,true},{"+n",1,0,true},{"-n",-1,0,true},{"2n+3",2,3,true},{"-2n + 5",-2,5,true},{"4",0,4,true},{"",0,0,false},{"2n+",0,0,false},{"foo",0,0,false},
 }
 for _,tc:=range cases{a,b,ok:=parseCSSNthExpression(tc.input);if a!=tc.a||b!=tc.b||ok!=tc.ok{t.Errorf("parseCSSNthExpression(%q)=(%d,%d,%v), want (%d,%d,%v)",tc.input,a,b,ok,tc.a,tc.b,tc.ok)}}
}


func TestSVGStylesheetFunctionalPseudoClasses(t *testing.T) {
 root,err:=parseSVG(strings.NewReader("<svg xmlns=\"http://www.w3.org/2000/svg\"><style>rect:not(.skip) { fill: red } rect:is(.chosen, #target) { stroke: blue } rect:where(#target) { opacity: 0.25 } rect:first-of-type { color: green } rect:last-of-type { visibility: hidden } g:empty { display: none }</style><g id=\"items\"><rect id=\"first\"/><circle/><rect id=\"target\"/><rect id=\"skip\" class=\"skip\"/></g><g id=\"empty\"/></svg>"))
 if err!=nil{t.Fatal(err)}
 g:=root.children[1]
 cases:=[]struct{node *svgNode;property,want string}{
  {g.children[0],"fill","red"},
  {g.children[2],"fill","red"},
  {g.children[2],"stroke","blue"},
  {g.children[2],"opacity","0.25"},
  {g.children[0],"color","green"},
  {g.children[3],"visibility","hidden"},
  {root.children[2],"display","none"},
 }
 for _,tc:=range cases{if got,ok:=styleProperty(tc.node,tc.property);!ok||got!=tc.want{t.Errorf("%s on %s = %q, %v; want %q",tc.property,tc.node.attrs["id"],got,ok,tc.want)}}
 if _,ok:=styleProperty(g.children[3],"fill");ok{t.Error(":not(.skip) unexpectedly matched .skip")}
}
func TestCSSFunctionalPseudoClassSpecificity(t *testing.T) {
 cases:=[]struct{selector string;ids,classes,types int}{
  {"rect:where(#x)",0,0,1},
  {"rect:is(.a, #x)",1,0,1},
  {"rect:not(.a, #x)",1,0,1},
  {"g rect:first-of-type",0,1,2},
 }
 for _,tc:=range cases{a,b,c,ok:=cssSpecificity(tc.selector);if !ok||a!=tc.ids||b!=tc.classes||c!=tc.types{t.Errorf("specificity(%q)=(%d,%d,%d,%v), want (%d,%d,%d,true)",tc.selector,a,b,c,ok,tc.ids,tc.classes,tc.types)}}
}


func TestSVGStylesheetNthChildOfSelectorList(t *testing.T) {
 root,err:=parseSVG(strings.NewReader("<svg xmlns=\"http://www.w3.org/2000/svg\"><style>rect:nth-child(2n of .pick) { fill: red } rect:nth-last-child(1 of [data-kind='chosen']) { stroke: blue } rect:nth-child(odd of .pick, #special) { opacity: 0.5 }</style><g><rect id=\"a\" class=\"pick\"/><rect id=\"b\"/><rect id=\"c\" class=\"pick\"/><rect id=\"special\"/><rect id=\"d\" class=\"pick\" data-kind=\"chosen\"/></g></svg>"))
 if err!=nil{t.Fatal(err)}
 g:=root.children[1]
 cases:=[]struct{node *svgNode;property,want string}{
  {g.children[2],"fill","red"},
  {g.children[4],"stroke","blue"},
  {g.children[0],"opacity","0.5"},
  {g.children[3],"opacity","0.5"},
 }
 for _,tc:=range cases{if got,ok:=styleProperty(tc.node,tc.property);!ok||got!=tc.want{t.Errorf("%s on %s = %q, %v; want %q",tc.property,tc.node.attrs["id"],got,ok,tc.want)}}
 if _,ok:=styleProperty(g.children[1],"fill");ok{t.Error("non-matching sibling unexpectedly counted in nth-child of filter")}
 if _,ok:=styleProperty(g.children[2],"opacity");ok{t.Error("even filtered position unexpectedly matched odd formula")}
}
func TestCSSNthChildOfSpecificityAndInvalidSyntax(t *testing.T) {
 cases:=[]struct{selector string;ids,classes,types int;valid bool}{
  {"rect:nth-child(2n of .pick)",0,2,1,true},
  {"rect:nth-last-child(odd of #target)",1,1,1,true},
  {"rect:nth-of-type(2 of .pick)",0,0,0,false},
  {"rect:nth-child(of .pick)",0,0,0,false},
 }
 for _,tc:=range cases{a,b,c,ok:=cssSpecificity(tc.selector);if ok!=tc.valid||ok&&(a!=tc.ids||b!=tc.classes||c!=tc.types){t.Errorf("specificity(%q)=(%d,%d,%d,%v), want (%d,%d,%d,%v)",tc.selector,a,b,c,ok,tc.ids,tc.classes,tc.types,tc.valid)}}
}


func TestSVGStylesheetAttributeSelectorOperators(t *testing.T) {
 root,err:=parseSVG(strings.NewReader("<svg xmlns=\"http://www.w3.org/2000/svg\"><style>[a^=pre] { fill: red } [b$=tail] { stroke: blue } [c*=mid] { opacity: 0.5 } [d|=en] { display: none } [e~=token] { color: green } [missing] { visibility: hidden }</style><rect a=\"prefix\" b=\"detail-tail\" c=\"in-middle\" d=\"en-US\" e=\"one token three\"/></svg>"))
 if err!=nil{t.Fatal(err)}
 n:=root.children[1]
 cases:=map[string]string{"fill":"red","stroke":"blue","opacity":"0.5","display":"none","color":"green"}
 for property,want:=range cases{if got,ok:=styleProperty(n,property);!ok||got!=want{t.Errorf("%s = %q, %v; want %q",property,got,ok,want)}}
 if _,ok:=styleProperty(n,"visibility");ok{t.Error("absent attribute unexpectedly matched presence selector")}
}
func TestCSSNthOfClauseWhitespace(t *testing.T) {
 for _,raw:=range []string{"2n of .pick","2n\t of \t.pick","odd\n of\n#chosen","2n\f of \f.pick"} {
  formula,selector,hasOf,ok:=splitCSSNthOfClause(raw)
  if !ok||!hasOf||formula==""||selector==""{t.Errorf("splitCSSNthOfClause(%q)=(%q,%q,%v,%v)",raw,formula,selector,hasOf,ok)}
 }
}


func TestCSSWhitespaceFieldsIncludeFormFeed(t *testing.T) {
	got := cssWhitespaceFields("alpha\fbeta\tgamma\ndelta\repsilon zeta")
	want := []string{"alpha", "beta", "gamma", "delta", "epsilon", "zeta"}
	if len(got) != len(want) {
		t.Fatalf("cssWhitespaceFields() = %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("cssWhitespaceFields()[%d] = %q, want %q (all fields: %#v)", i, got[i], want[i], got)
		}
	}

	n := &svgNode{attrs: map[string]string{"class": "alpha\fbeta"}}
	if !matchCSSSelector(n, ".beta") {
		t.Fatal("class selector did not split class attribute on CSS form-feed whitespace")
	}
	if !matchCSSAttribute(n, "[class~=beta]") {
		t.Fatal("~= attribute selector did not split attribute value on CSS form-feed whitespace")
	}
}


func TestSVGStylesheetAttributeSelectorCaseFlags(t *testing.T) {
 root,err:=parseSVG(strings.NewReader("<svg xmlns=\"http://www.w3.org/2000/svg\"><style>[data-a=\"mixed\" i] { fill: red } [data-b=\"Mixed\" s] { stroke: blue } [data-c=VALUE I] { opacity: 0.5 } [data-a=\"mixed\" s] { color: green }</style><rect data-a=\"MiXeD\" data-b=\"Mixed\" data-c=\"value\"/></svg>"))
 if err!=nil{t.Fatal(err)}
 n:=root.children[1]
 for property,want:=range map[string]string{"fill":"red","stroke":"blue","opacity":"0.5"}{if got,ok:=styleProperty(n,property);!ok||got!=want{t.Errorf("%s = %q, %v; want %q",property,got,ok,want)}}
 if _,ok:=styleProperty(n,"color");ok{t.Error("case-sensitive selector unexpectedly matched different case")}
}
func TestCSSAttributeSelectorFlagParsing(t *testing.T) {
 cases:=[]struct{selector,name,op,value,flag string;valid bool}{
  {"[data-x=\"A B\" i]","data-x","=","A B","i",true},
  {"[data-x=\"value\"\f I]","data-x","=","value","i",true},
  {"[data-x=Value S]","data-x","=","Value","s",true},
  {"[data-x=value q]","","","","",false},
  {"[data-x=\"value\" i s]","","","","",false},
  {"[data-x]","data-x","","","",true},
 }
 for _,tc:=range cases{
  name,op,value,flag,ok:=parseCSSAttributeFlags(tc.selector)
  if testing.Verbose() && !ok && tc.valid {
   inner:=cssTrimWhitespace(tc.selector[1:len(tc.selector)-1])
   rawName:=inner
   rest:=""
   if eq:=strings.IndexByte(inner,'=');eq>=0 { rawName=cssTrimWhitespace(inner[:eq]);rest=cssTrimWhitespace(inner[eq+1:]) }
   budget:=len(tc.selector)*3
   nsName,nsOK:=decodeCSSNamespaceNameWithinBudget(rawName,&budget)
   tokenEnd,tokenOK:=cssIdentifierEnd(rawName,0)
   fields:=cssWhitespaceFields(rest)
   t.Logf("flag parse stages: selector=%q inner=%q rawName=%q nsName=%q nsOK=%t remainingBudget=%d tokenEnd=%d tokenOK=%v rest=%q fields=%q",tc.selector,inner,rawName,nsName,nsOK,budget,tokenEnd,tokenOK,rest,fields)
  }
  if ok!=tc.valid||ok&&(name!=tc.name||op!=tc.op||value!=tc.value||flag!=tc.flag){t.Errorf("parseCSSAttributeFlags(%q)=(%q,%q,%q,%q,%v)",tc.selector,name,op,value,flag,ok)}
 }
}
func TestCSSSelectorRejectsMalformedCombinators(t *testing.T) {
 for _,selector:=range []string{"rect >","rect + + circle","rect ~ > path","> rect","rect >> path"}{if _,ok:=parseCSSSelector(selector);ok{t.Errorf("parseCSSSelector(%q) unexpectedly succeeded",selector)}}
 for _,selector:=range []string{"rect > circle","rect + circle","g rect","rect~path"}{if _,ok:=parseCSSSelector(selector);!ok{t.Errorf("parseCSSSelector(%q) unexpectedly failed",selector)}}
}


func TestSVGStylesheetEscapedIdentifiers(t *testing.T) {
 root,err:=parseSVG(strings.NewReader("<svg xmlns=\"http://www.w3.org/2000/svg\"><style>#my\\:shape { fill: red } .wide\\.name { stroke: blue } r\\65 ct { opacity: 0.5 } #caf\\e9 { color: green }</style><rect id=\"my:shape\" class=\"wide.name\"/><rect id=\"other\" class=\"wide.name\"/><rect id=\"café\"/></svg>"))
 if err!=nil{t.Fatal(err)}
 cases:=[]struct{node *svgNode;property,want string}{
  {root.children[1],"fill","red"},{root.children[1],"stroke","blue"},{root.children[2],"opacity","0.5"},{root.children[3],"color","green"},
 }
 for _,tc:=range cases{if got,ok:=styleProperty(tc.node,tc.property);!ok||got!=tc.want{t.Errorf("%s on %q = %q, %v; want %q",tc.property,tc.node.attrs["id"],got,ok,tc.want)}}
}
func TestCSSIdentifierEscapeDecoding(t *testing.T) {
 cases:=[]struct{raw,want string}{
  {"my\\:shape","my:shape"},
  {"wide\\ name","wide name"},
  {"caf\\e9","café"},
  {"r\\65 ct","rect"},
 }
 for _,tc:=range cases{got,ok:=decodeCSSIdentifier(tc.raw);if !ok||got!=tc.want{t.Errorf("decodeCSSIdentifier(%q)=(%q,%v), want %q",tc.raw,got,ok,tc.want)}}
 if _,ok:=decodeCSSIdentifier("bad\\");ok{t.Error("trailing escape accepted")}
}


func TestCSSSpecificityWithEscapedIdentifiers(t *testing.T) {
 for _,selector:=range []string{ "#my\\:shape", ".wide\\ name", "r\\65 ct" } {
  if _,_,_,ok:=cssSpecificity(selector);!ok{t.Errorf("escaped selector %q rejected by specificity parser",selector)}
 }
}

func TestCSSAttributeSelectorEscapes(t *testing.T) {
 selector:=`[data\2d name="A\20 B" i]`
 name,op,value,flag,ok:=parseCSSAttributeFlags(selector)
 if testing.Verbose() {
  inner:=cssTrimWhitespace(selector[1:len(selector)-1])
  rawName:=cssTrimWhitespace(inner[:strings.IndexByte(inner,'=')])
  identifierEnd,identifierOK:=cssIdentifierEnd(rawName,0)
  identifier,identifierDecodeOK:=decodeCSSIdentifier(rawName)
  namespaceName,namespaceOK:=decodeCSSNamespaceNameWithinBudget(rawName,func()*int{b:=len(selector)*3;return &b}())
  t.Logf("attribute escape stages: inner=%q rawName=%q identifierEnd=%d identifierOK=%v identifier=%q identifierDecodeOK=%v namespaceName=%q namespaceOK=%v",inner,rawName,identifierEnd,identifierOK,identifier,identifierDecodeOK,namespaceName,namespaceOK)
 }
 if !ok||name!="data-name"||op!="="||value!="A B"||flag!="i"{t.Fatalf("escaped attribute parse = %q %q %q %q %v",name,op,value,flag,ok)}
 root,err:=parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><style>[data\2d name="A\20 B" i] { fill: red } [data-label="line\
break"] { stroke: blue }</style><rect data-name="A B" data-label="linebreak"/></svg>`))
 if err!=nil{t.Fatal(err)}
 n:=root.children[1]
 for property,want:=range map[string]string{"fill":"red","stroke":"blue"}{if got,found:=styleProperty(n,property);!found||got!=want{t.Errorf("%s = %q, %v; want %q",property,got,found,want)}}
}
func TestCSSStringEscapeDecoding(t *testing.T) {
 cases:=[]struct{raw,want string}{
  {`A\20 B`,"A B"},{`quote\22 value`,`quote"value`},
  {"line\\\nbreak","linebreak"},{"line\\\r\nbreak","linebreak"},
 }
 for _,tc:=range cases{got,ok:=decodeCSSString(tc.raw);if !ok||got!=tc.want{t.Errorf("decodeCSSString(%q)=(%q,%v), want %q",tc.raw,got,ok,tc.want)}}
}


func TestCSSAttributeSelectorRejectsMalformedIdentifiers(t *testing.T) {
 for _,selector:=range []string{"[data name]","[data name=value]","[data-x=two words]","[data\\]"} {
  if _,_,_,_,ok:=parseCSSAttributeFlags(selector);ok{t.Errorf("malformed attribute selector %q accepted",selector)}
 }
}


func TestSVGStylesheetLangPseudoClass(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xml:lang="zh-Hant-TW"><style>
		rect:lang(zh) { fill: red }
		rect:lang("en", "zh-Hant") { stroke: blue }
		rect:lang(zh-*) { opacity: 0.5 }
		rect:lang(*) { color: green }
		rect:lang(en) { visibility: hidden }
	</style><g><rect id="inherited"/><rect id="overridden" lang="en-US"/><rect id="reset" xml:lang=""/></g></svg>`))
	if err != nil { t.Fatal(err) }
	group := root.children[1]
	inherited, overridden, reset := group.children[0], group.children[1], group.children[2]
	for property, want := range map[string]string{"fill":"red", "stroke":"blue", "opacity":"0.5", "color":"green"} {
		if got, ok := styleProperty(inherited, property); !ok || got != want {
			t.Errorf("inherited :lang %s = %q, %v; want %q", property, got, ok, want)
		}
	}
	if got, ok := styleProperty(overridden, "visibility"); !ok || got != "hidden" {
		t.Errorf("nearest lang override visibility = %q, %v; want hidden", got, ok)
	}
	if _, ok := styleProperty(overridden, "fill"); ok { t.Error("ancestor language unexpectedly overrode nearer lang=en-US") }
	if _, ok := styleProperty(reset, "fill"); ok { t.Error("empty xml:lang should stop language inheritance") }
	if _, ok := styleProperty(reset, "color"); ok { t.Error("wildcard :lang should not match an empty language") }
}

func TestCSSLangPseudoClassSpecificityAndValidation(t *testing.T) {
	for _, selector := range []string{`rect:lang(en)`, `rect:lang("zh-Hant", en)`, `rect:lang(*)`} {
		ids, classes, types, ok := cssSpecificity(selector)
		if !ok || ids != 0 || classes != 1 || types != 1 {
			t.Errorf("specificity(%q) = (%d,%d,%d,%v), want (0,1,1,true)", selector, ids, classes, types, ok)
		}
	}
	for _, selector := range []string{`rect:lang()`, `rect:lang(en,)`, `rect:lang("unterminated)`} {
		if _, _, _, ok := cssSpecificity(selector); ok { t.Errorf("malformed selector %q accepted", selector) }
	}
}


func TestCSSNestedSelectorListsPreserveEscapedAndQuotedDelimiters(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><style>
		rect:is(.escaped\,name, #never) { fill: red }
		rect:is([data-label="comma,value"], .fallback) { stroke: blue }
		rect:not(:is(.skip, #never)) { opacity: 0.5 }
	</style><rect id="first" class="escaped,name" data-label="comma,value"/><rect id="second" class="skip"/></svg>`))
	if err != nil { t.Fatal(err) }
	first, second := root.children[1], root.children[2]
	for property, want := range map[string]string{"fill":"red", "stroke":"blue", "opacity":"0.5"} {
		if got, ok := styleProperty(first, property); !ok || got != want {
			t.Errorf("nested selector %s = %q, %v; want %q", property, got, ok, want)
		}
	}
	if _, ok := styleProperty(second, "opacity"); ok {
		t.Error("nested :not(:is()) unexpectedly matched excluded class")
	}
}

func TestCSSPseudoArgumentNestingLimit(t *testing.T) {
	selector := "rect"
	for i := 0; i < maxCSSNestingDepth+1; i++ { selector = ":not(" + selector + ")" }
	if _, _, _, ok := cssSpecificity(selector); ok {
		t.Fatal("selector exceeding CSS nesting budget was accepted")
	}
}


func TestCSSNamespaceTypeAndAttributeSelectors(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:s="http://www.w3.org/2000/svg" xmlns:c="urn:custom"><style>
		@namespace s url("http://www.w3.org/2000/svg");
		@namespace c "urn:custom";
		s|rect { fill: red }
		c|rect { stroke: blue }
		s|rect[c|role="target"] { opacity: 0.5 }
		s|rect[*|flag] { color: green }
		missing|rect { visibility: hidden }
	</style><rect id="svg" c:role="target" s:flag="yes"/><c:rect id="custom"/><g xmlns=""><rect id="plain" role="target"/></g></svg>`))
	if err != nil { t.Fatal(err) }
	svgRect, customRect, plainRect := root.children[1], root.children[2], root.children[3].children[0]
	for property, want := range map[string]string{"fill":"red", "opacity":"0.5", "color":"green"} {
		if got, ok := styleProperty(svgRect, property); !ok || got != want {
			t.Errorf("SVG namespaced selector %s = %q, %v; want %q", property, got, ok, want)
		}
	}
	if got, ok := styleProperty(customRect, "stroke"); !ok || got != "blue" {
		t.Errorf("custom namespace selector stroke = %q, %v; want blue", got, ok)
	}
	if _, ok := styleProperty(svgRect, "visibility"); ok {
		t.Error("undeclared namespace prefix unexpectedly matched")
	}
	if _, ok := styleProperty(plainRect, "fill"); ok {
		t.Error("SVG namespace selector unexpectedly matched no-namespace element")
	}
}

func TestCSSNamespaceSelectorSpecificityAndEmptyNamespace(t *testing.T) {
	for _, selector := range []string{`{urn:custom}rect`, `{http://www.w3.org/2000/svg}rect`} {
		ids, classes, types, ok := cssSpecificity(selector)
		if !ok || ids != 0 || classes != 0 || types != 1 {
			t.Errorf("specificity(%q) = (%d,%d,%d,%v), want (0,0,1,true)", selector, ids, classes, types, ok)
		}
	}
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><style>@namespace ""; |rect[|role] { fill: blue }</style><g xmlns=""><rect id="plain" role="target"/></g></svg>`))
	if err != nil { t.Fatal(err) }
	if got, ok := styleProperty(root.children[1].children[0], "fill"); !ok || got != "blue" {
		t.Errorf("empty namespace selector fill = %q, %v; want blue", got, ok)
	}
}


func TestCSSDefaultNamespaceAppliesOnlyToTypeSelectors(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:c="urn:custom"><style>
		@namespace "http://www.w3.org/2000/svg";
		rect { fill: orange }
		* { stroke: blue }
	</style><rect id="svg"/><c:rect id="custom"/></svg>`))
	if err != nil { t.Fatal(err) }
	svgRect, customRect := root.children[1], root.children[2]
	for property, want := range map[string]string{"fill":"orange", "stroke":"blue"} {
		if got, ok := styleProperty(svgRect, property); !ok || got != want {
			t.Errorf("default namespace selector %s = %q, %v; want %q", property, got, ok, want)
		}
	}
	if _, ok := styleProperty(customRect, "fill"); ok { t.Error("default namespace type selector matched foreign element") }
	if _, ok := styleProperty(customRect, "stroke"); ok { t.Error("default namespace universal selector matched foreign element") }
}


func TestCSSStylesheetBalancedRuleBlocks(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><style>
		@media screen { rect { fill: red } }
		rect { stroke: blue; --payload: "a } b { c"; }
	</style><rect id="target"/></svg>`))
	if err != nil { t.Fatal(err) }
	rect := root.children[1]
	if got, ok := styleProperty(rect, "stroke"); !ok || got != "blue" {
		t.Errorf("rule after nested at-rule/string braces stroke = %q, %v; want blue", got, ok)
	}
	if _, ok := styleProperty(rect, "fill"); ok {
		t.Error("unsupported @media nested rule should remain unevaluated")
	}
}


func TestCSSAtRulesAreSkippedWithoutDroppingFollowingRules(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><style>
		@import url("ignored.css");
		@namespace s "http://www.w3.org/2000/svg";
		s|rect { stroke: blue }
		@media screen { s|rect { fill: red } }
		s|rect { opacity: 0.5 }
	</style><rect id="target"/></svg>`))
	if err != nil { t.Fatal(err) }
	rect := root.children[1]
	if testing.Verbose() {
		rawStyle := root.children[0].text
		ns, remaining, namespaceOK := parseCSSNamespacePrelude(rawStyle)
		t.Logf("namespace prelude: ok=%v namespaces=%#v remaining=%q", namespaceOK, ns, remaining)
		for _, rule := range collectCSSRules(root) {
			t.Logf("collected rule: selector=%q declarations=%#v namespaces=%#v", rule.selector, rule.declarations, rule.namespaces)
		}
	}
	for property, want := range map[string]string{"stroke":"blue", "opacity":"0.5"} {
		if got, ok := styleProperty(rect, property); !ok || got != want {
			t.Errorf("rule following skipped at-rule %s = %q, %v; want %q", property, got, ok, want)
		}
	}
	if _, ok := styleProperty(rect, "fill"); ok {
		t.Error("unsupported @media block unexpectedly applied nested declaration")
	}
}


func TestCSSDeclarationTokenizationPreservesNestedAndQuotedSeparators(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><style>
		rect {
			--label: "value:semi; !important";
			opacity: calc(1; 2);
			st\72 oke: blue;
			fill: red);
			stroke-width: 3;
		}
	</style><rect id="target"/></svg>`))
	if err != nil { t.Fatal(err) }
	rect := root.children[1]
	for property, want := range map[string]string{"--label":`"value:semi; !important"`, "opacity":"calc(1; 2)", "stroke":"blue", "stroke-width":"3"} {
		if got, ok := styleProperty(rect, property); !ok || got != want {
			t.Errorf("declaration %s = %q, %v; want %q", property, got, ok, want)
		}
	}
	if _, ok := styleProperty(rect, "fill"); ok {
		t.Error("malformed declaration with unmatched closing delimiter was accepted")
	}
}


func TestCSSDirPseudoClassUsesExplicitInheritedDirection(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" dir="RTL"><style>
		rect:dir(rtl) { fill: red }
		rect:dir(ltr) { stroke: blue }
	</style><rect id="inherited"/><rect id="overridden" dir="ltr"/><rect id="automatic" dir="auto"/><rect id="invalid" dir="sideways"/></svg>`))
	if err != nil { t.Fatal(err) }
	inherited, overridden, automatic, invalid := root.children[1], root.children[2], root.children[3], root.children[4]
	if got, ok := styleProperty(inherited, "fill"); !ok || got != "red" {
		t.Errorf("inherited rtl :dir() fill = %q, %v; want red", got, ok)
	}
	if got, ok := styleProperty(overridden, "stroke"); !ok || got != "blue" {
		t.Errorf("nearest ltr :dir() stroke = %q, %v; want blue", got, ok)
	}
	for _, node := range []*svgNode{overridden, automatic, invalid} {
		if _, ok := styleProperty(node, "fill"); ok {
			t.Error("rtl :dir() unexpectedly matched an explicit non-rtl direction")
		}
	}
	for _, node := range []*svgNode{automatic, invalid} {
		if _, ok := styleProperty(node, "stroke"); ok {
			t.Error("ltr :dir() unexpectedly matched unresolved or invalid direction")
		}
	}
}

func TestCSSDirPseudoClassSpecificityAndValidation(t *testing.T) {
	ids, classes, types, ok := cssSpecificity(`rect:dir(rtl)`)
	if !ok || ids != 0 || classes != 1 || types != 1 {
		t.Errorf(":dir() specificity = (%d,%d,%d,%v), want (0,1,1,true)", ids, classes, types, ok)
	}
	for _, selector := range []string{`rect:dir()`, `rect:dir(auto)`, `rect:dir("rtl")`} {
		if _, _, _, ok := cssSpecificity(selector); ok {
			t.Errorf("invalid :dir() selector %q accepted", selector)
		}
	}
}


func TestCSSFunctionalPseudoClassForgivingAndStrictLists(t *testing.T) {
	cases := []struct {
		selector string
		wantOK bool
		wantClasses int
	}{
		{`rect:is(.valid, :unsupported)`, true, 1},
		{`rect:where(.valid, :unsupported)`, true, 0},
		{`rect:not(.valid, :unsupported)`, false, 0},
		{`rect:nth-child(2n of .valid, :unsupported)`, false, 0},
		{`rect:is(:unsupported)`, false, 0},
	}
	for _, tc := range cases {
		_, classes, _, ok := cssSpecificity(tc.selector)
		if ok != tc.wantOK { t.Errorf("cssSpecificity(%q) valid = %v; want %v", tc.selector, ok, tc.wantOK) }
		if ok && classes != tc.wantClasses { t.Errorf("cssSpecificity(%q) classes = %d; want %d", tc.selector, classes, tc.wantClasses) }
	}
}

func TestCSSWhereForgivingListDoesNotAddArgumentSpecificity(t *testing.T) {
	_, classes, types, ok := cssSpecificity(`rect:where(#id, .class, :unsupported)`)
	if !ok || classes != 0 || types != 1 {
		t.Errorf(":where() specificity = (%d,%d,%v), want (0,1,true)", classes, types, ok)
	}
}


func TestCSSAttributeSelectorsEmptyValuesAndCaseFlags(t *testing.T) {
	n := &svgNode{attrs: map[string]string{
		"empty": "",
		"code": "AbC-123",
		"words": "alpha beta gamma",
		"language": "en-US",
	}}
	cases := []struct { selector string; want bool }{
		{`[empty=""]`, true},
		{`[missing=""]`, false},
		{`[code="abc-123" i]`, true},
		{`[code="abc-123" s]`, false},
		{`[code^=""]`, false},
		{`[code$=""]`, false},
		{`[code*=""]`, false},
		{`[words~="beta"]`, true},
		{`[words~=""]`, false},
		{`[language|="en"]`, true},
		{`[language|=""]`, false},
	}
	for _, tc := range cases {
		if got := matchCSSAttribute(n, tc.selector); got != tc.want {
			if testing.Verbose() && tc.selector == `[language|="en"]` {
				name, op, value, flag, parsed := parseCSSAttributeFlags(tc.selector)
				actual, present := n.attrs[name]
				t.Logf("dash-match stages: name=%q op=%q value=%q flag=%q parsed=%v actual=%q present=%v prefix=%v", name, op, value, flag, parsed, actual, present, strings.HasPrefix(actual, value+"-"))
			}
			t.Errorf("matchCSSAttribute(%q) = %v; want %v", tc.selector, got, tc.want)
		}
	}
}

func TestCSSAttributeNamespaceWildcardsMatchAllCandidates(t *testing.T) {
	n := &svgNode{attrs: map[string]string{
		"role": "plain",
		"{urn:first}role": "first",
		"{urn:second}role": "second",
		"{urn:first}kind": "shape",
	}}
	cases := []struct { selector string; want bool }{
		{`[{urn:first}role="first"]`, true},
		{`[{urn:missing}role]`, false},
		{`[{*}role="second"]`, true},
		{`[{*}role="first"]`, true},
		{`[{urn:first}*="shape"]`, true},
		{`[{urn:second}*]`, true},
		{`[*]`, true},
		{`[{*}*]`, true},
		{`[*="plain"]`, false},
	}
	for _, tc := range cases {
		if got := matchCSSAttribute(n, tc.selector); got != tc.want {
			t.Errorf("matchCSSAttribute(%q) = %v; want %v", tc.selector, got, tc.want)
		}
	}
}


func TestCSSNthExpressionWhitespaceAndAnBValidation(t *testing.T) {
	valid := map[string][2]int{
		"odd": {2, 1},
		"even": {2, 0},
		"2n + 1": {2, 1},
		"-n - 3": {-1, -3},
		"+ 4": {0, 4},
		" 5 ": {0, 5},
	}
	for expression, want := range valid {
		a, b, ok := parseCSSNthExpression(expression)
		if !ok || a != want[0] || b != want[1] {
			t.Errorf("parseCSSNthExpression(%q) = (%d,%d,%v), want (%d,%d,true)", expression, a, b, ok, want[0], want[1])
		}
	}
	for _, expression := range []string{"2 n", "1 2", "n n", "2n +", "++n", "n+-1"} {
		if _, _, ok := parseCSSNthExpression(expression); ok {
			t.Errorf("parseCSSNthExpression(%q) unexpectedly accepted malformed formula", expression)
		}
	}
}

func TestCSSNthChildOfSelectorListFiltering(t *testing.T) {
	parent := &svgNode{name: "g"}
	children := []*svgNode{
		{name: "circle"},
		{name: "rect", attrs: map[string]string{"class": "pick"}},
		{name: "rect"},
		{name: "circle", attrs: map[string]string{"class": "pick"}},
	}
	for _, child := range children { child.parent = parent; parent.children = append(parent.children, child) }
	if !cssPseudo(children[2], "nth-child", "2 of rect, .pick") {
		t.Error("second element in filtered selector list did not match :nth-child(2 of ...)")
	}
	if cssPseudo(children[1], "nth-child", "2 of rect, .pick") {
		t.Error("first element in filtered selector list incorrectly matched :nth-child(2 of ...)")
	}
	if !cssPseudo(children[3], "nth-last-child", "1 of rect, .pick") {
		t.Error("last filtered element did not match :nth-last-child(1 of ...)")
	}
}

func TestCSSNthOfTypeSeparatesForeignNamespaceElements(t *testing.T) {
	parent := &svgNode{name: "svg"}
	children := []*svgNode{
		{name: "rect", namespaceURI: "http://www.w3.org/2000/svg"},
		{name: "{urn:custom}rect", namespaceURI: "urn:custom"},
		{name: "rect", namespaceURI: "http://www.w3.org/2000/svg"},
	}
	for _, child := range children { child.parent = parent; parent.children = append(parent.children, child) }
	if !cssPseudo(children[2], "nth-of-type", "2") {
		t.Error("second SVG rect did not match :nth-of-type(2)")
	}
	if !cssPseudo(children[1], "nth-of-type", "1") {
		t.Error("foreign rect did not have an independent :nth-of-type position")
	}
}


func TestCSSNamespaceResolverPreservesEscapedPipeAndLocalNames(t *testing.T) {
	selector, ok := resolveCSSNamespaceSelectors(`.foo\|bar`, map[string]string{})
	if !ok || selector != `.foo\|bar` {
		t.Errorf("escaped pipe selector resolved to %q, %v; want unchanged valid selector", selector, ok)
	}
	selector, ok = resolveCSSNamespaceSelectors(`s|r\65 ct`, map[string]string{"s": "urn:svg"})
	if !ok || selector != `{urn:svg}rect` {
		t.Errorf("escaped namespaced local name resolved to %q, %v; want {urn:svg}rect", selector, ok)
	}
	if _, _, _, ok := cssSpecificity(`.foo\|bar`); !ok {
		t.Error("escaped pipe in class identifier was rejected by specificity parser")
	}
}


func TestCSSNamespaceQualifiedUniversalTypeSelectors(t *testing.T) {
	svg := &svgNode{name: "rect", namespaceURI: "http://www.w3.org/2000/svg"}
	custom := &svgNode{name: "{urn:custom}rect", namespaceURI: "urn:custom"}
	plain := &svgNode{name: "rect"}
	cases := []struct { selector string; node *svgNode; want bool }{
		{`{http://www.w3.org/2000/svg}*`, svg, true},
		{`{http://www.w3.org/2000/svg}*`, custom, false},
		{`{*}*`, custom, true},
		{`{*}*`, plain, true},
		{`{}*`, plain, true},
		{`{}*`, svg, false},
		{"{*}\x00rect", svg, true},
		{"{*}\x00rect", custom, true},
		{"{*}\x00circle", custom, false},
	}
	for _, tc := range cases {
		if got := matchCSSCompoundWithin(tc.node, tc.selector, nil); got != tc.want {
			t.Errorf("matchCSSCompoundWithin(%q, %q, nil) = %v; want %v", tc.selector, tc.node.name, got, tc.want)
		}
	}
}


func TestCSSDefaultNamespaceAppliesInsideFunctionalSelectorLists(t *testing.T) {
	const svgNS = "http://www.w3.org/2000/svg"
	cases := []struct { selector, want string }{
		{":is(rect, circle)", ":is({"+svgNS+"}rect, {"+svgNS+"}circle)"},
		{":not(g > rect)", ":not({"+svgNS+"}g > {"+svgNS+"}rect)"},
		{":where(.shape, path)", ":where(.shape, {"+svgNS+"}path)"},
		{":nth-child(2 of rect, .pick)", ":nth-child(2 of {"+svgNS+"}rect, .pick)"},
	}
	for _, tc := range cases {
		got, ok := applyCSSDefaultNamespace(tc.selector, svgNS)
		if !ok || got != tc.want { t.Errorf("applyCSSDefaultNamespace(%q) = %q, %v; want %q", tc.selector, got, ok, tc.want) }
	}
}

func TestCSSNamespacePrefixHexEscapesAndMalformedEscapes(t *testing.T) {
	namespaces := map[string]string{"svg": "http://www.w3.org/2000/svg"}
	got, ok := resolveCSSNamespaceSelectors("s\\76 g|r\\65 ct", namespaces)
	if !ok || got != "{http://www.w3.org/2000/svg}rect" { t.Errorf("hex-escaped namespace selector = %q, %v", got, ok) }
	if got, ok := resolveCSSNamespaceSelectors("s\\|rect", namespaces); !ok || got != "s\\|rect" {
		t.Errorf("escaped pipe identifier should remain an ordinary selector, got %q, %v", got, ok)
	}
	for _, selector := range []string{"s\\", "missing|rect", "s|"} {
		if _, ok := resolveCSSNamespaceSelectors(selector, namespaces); ok { t.Errorf("malformed or unresolved namespace selector %q unexpectedly resolved", selector) }
	}
}

func TestCSSDefaultNamespaceDoesNotRewriteAttributeSelectors(t *testing.T) {
	const svgNS = "http://www.w3.org/2000/svg"
	got, ok := applyCSSDefaultNamespace("[href]:is(a[href], .external)", svgNS)
	want := "[href]:is({"+svgNS+"}a[href], .external)"
	if !ok || got != want { t.Errorf("default namespace rewrite = %q, %v; want %q", got, ok, want) }
}


func TestCSSDefaultNamespacePreservesForgivingAndStrictPseudoLists(t *testing.T) {
	const svgNS = "http://www.w3.org/2000/svg"
	if got, ok := applyCSSDefaultNamespace(":is(rect, :unsupported)", svgNS); !ok || got != ":is({"+svgNS+"}rect)" {
		t.Errorf(":is() should discard invalid members during namespace resolution, got %q, %v", got, ok)
	}
	if _, ok := applyCSSDefaultNamespace(":not(rect, :unsupported)", svgNS); ok {
		t.Error(":not() must reject a selector list containing an invalid member")
	}
}


func TestCSSNamespacePreludeTokenizesQuotedAndURLValues(t *testing.T) {
	raw := `@charset "utf-8";
@import url("theme.css");
@namespace legacy "urn:svg space";
@namespace bad url(urn:bad space);
@namespace quoted-url url("urn:quoted space");
@namespace s\76 g url(urn:svg-final);
@namespace "urn:default space";
@namespace xmlns "urn:forbidden";
@namespace xml "urn:wrong";
rect { fill: red; }`
	namespaces, remaining, ok := parseCSSNamespacePrelude(raw)
	if !ok { t.Fatal("valid stylesheet prelude was rejected") }
	if namespaces["legacy"] != "urn:svg space" { t.Errorf("quoted URI = %q", namespaces["legacy"]) }
	if namespaces["quoted-url"] != "urn:quoted space" { t.Errorf("quoted url() URI = %q", namespaces["quoted-url"]) }
	if namespaces["svg"] != "urn:svg-final" { t.Errorf("redeclared prefix should use last declaration, got %q", namespaces["svg"]) }
	if namespaces[""] != "urn:default space" { t.Errorf("default namespace = %q", namespaces[""]) }
	if _, exists := namespaces["bad"]; exists { t.Error("invalid unquoted URL containing whitespace was accepted") }
	if namespaces["xml"] != "http://www.w3.org/XML/1998/namespace" { t.Error("reserved xml namespace was overwritten") }
	if !strings.Contains(remaining, "rect { fill: red; }") { t.Errorf("following style rule was lost: %q", remaining) }
}

func TestCSSNamespacePreludeIgnoresMalformedDeclarations(t *testing.T) {
	raw := `@namespace broken;
@namespace xmlns "urn:reserved";
@namespace good url("urn:good");
circle { stroke: blue; }`
	namespaces, remaining, ok := parseCSSNamespacePrelude(raw)
	if !ok { t.Fatal("malformed namespace declarations should not discard the remaining stylesheet") }
	if _, exists := namespaces["broken"]; exists { t.Error("missing URI declaration was accepted") }
	if _, exists := namespaces["xmlns"]; exists { t.Error("reserved xmlns prefix was accepted") }
	if namespaces["good"] != "urn:good" { t.Errorf("valid declaration after invalid declarations = %q", namespaces["good"]) }
	if !strings.Contains(remaining, "circle { stroke: blue; }") { t.Errorf("following rule was lost: %q", remaining) }
}


func TestCSSNamespacePreludeDecodesEscapedWhitespaceInURL(t *testing.T) {
	namespaces, remaining, ok := parseCSSNamespacePrelude(`@namespace svg url(urn:svg\ space); rect { fill: red; }`)
	if !ok { t.Fatal("escaped whitespace in unquoted namespace URL was rejected") }
	if namespaces["svg"] != "urn:svg space" { t.Errorf("decoded namespace URL = %q", namespaces["svg"]) }
	if !strings.Contains(remaining, "rect { fill: red; }") { t.Errorf("following rule was lost: %q", remaining) }
}

func TestCSSNamespaceDeclarationsAreScopedToEachStyleElement(t *testing.T) {
	root := &svgNode{name: "svg"}
	first := &svgNode{name: "style", text: `@namespace x "urn:first"; x|rect { fill: red; }`}
	second := &svgNode{name: "style", text: `@namespace x "urn:second"; x|circle { fill: blue; }`}
	first.parent, second.parent = root, root
	root.children = []*svgNode{first, second}
	rules := collectCSSRules(root)
	if len(rules) != 2 { t.Fatalf("got %d CSS rules, want 2", len(rules)) }
	if rules[0].namespaces["x"] != "urn:first" || rules[1].namespaces["x"] != "urn:second" {
		t.Errorf("namespace maps leaked between style elements: %#v / %#v", rules[0].namespaces, rules[1].namespaces)
	}
}

func TestCSSNamespaceDeclarationsAfterStyleRulesAreIgnored(t *testing.T) {
	root := &svgNode{name: "svg"}
	style := &svgNode{name: "style", text: `rect { fill: red; } @namespace x "urn:late"; x|circle { fill: blue; }`}
	style.parent = root
	root.children = []*svgNode{style}
	rules := collectCSSRules(root)
	if len(rules) != 1 { t.Fatalf("got %d rules after late namespace declaration, want only the leading rule", len(rules)) }
	if rules[0].selector != "rect" { t.Errorf("unexpected selector %q", rules[0].selector) }
}

func TestCSSDefaultNamespaceEmptyURIResetsToNoNamespace(t *testing.T) {
	got, ok := applyCSSDefaultNamespace(`rect`, "")
	if !ok || got != `{}rect` { t.Errorf("empty default namespace transform = %q, %v", got, ok) }
	got, ok = applyCSSDefaultNamespace(`*`, "")
	if !ok || got != `{}*` { t.Errorf("empty default universal namespace transform = %q, %v", got, ok) }
}


func TestCSSUniversalNamespaceSelectorsRespectRemainingCompoundAndValue(t *testing.T) {
	node := &svgNode{name: "{urn:foreign}rect", namespaceURI: "urn:foreign", attrs: map[string]string{
		"class": "shape",
		"{urn:foreign}role": "presentation",
		"{urn:other}title": "target",
	}}
	if !matchCSSCompoundWithin(node, `{*}*.shape`, nil) { t.Error("wildcard namespace type selector should continue checking class constraints") }
	if matchCSSCompoundWithin(node, `{*}*.missing`, nil) { t.Error("wildcard namespace type selector bypassed a failing class constraint") }
	if !matchCSSAttribute(node, `[{*}*="target"]`) { t.Error("universal namespace attribute selector failed to find matching value") }
	if matchCSSAttribute(node, `[{*}*="absent"]`) { t.Error("universal namespace attribute selector matched without a matching value") }
	if !matchCSSAttribute(node, `[{*}*]`) { t.Error("universal namespace attribute presence selector failed") }
	if matchCSSAttribute(&svgNode{attrs: map[string]string{"plain": "other"}}, `[{*}*="target"]`) {
		t.Error("universal namespace attribute value selector matched unrelated value")
	}
}


func TestCSSXMLExpandedNameSelectorsEndToEnd(t *testing.T) {
	const svgNS = "http://www.w3.org/2000/svg"
	const xmlNS = "http://www.w3.org/XML/1998/namespace"
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:c="urn:custom" xmlns:xml="http://www.w3.org/XML/1998/namespace" width="4" height="1">
		<style>
			@namespace s "`+svgNS+`";
			@namespace c "urn:custom";
			@namespace xml "`+xmlNS+`";
			@namespace x url("`+xmlNS+`");
			s|rect[xml|lang="en"] { fill: red }
			s|rect[x|space="preserve"] { stroke: blue }
			*|rect[xml|lang="en"] { opacity: 0.5 }
			|rect[|role="plain"] { color: green }
			s|rect[lang] { visibility: hidden }
			xmlns|rect { display: none }
		</style>
		<rect id="svg" xml:lang="en" xml:space="preserve" c:role="target" width="1" height="1"/>
		<c:rect id="custom" xml:lang="en" width="1" height="1"/>
		<g xmlns=""><rect id="plain" role="plain" lang="en" width="1" height="1"/></g>
	</svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	svgRect, customRect, plainRect := root.children[1], root.children[2], root.children[3].children[0]

	for property, want := range map[string]string{
		"fill": "red", "stroke": "blue", "opacity": "0.5",
	} {
		if got, ok := styleProperty(svgRect, property); !ok || got != want {
			t.Errorf("SVG expanded-name selector %s = %q, %v; want %q", property, got, ok, want)
		}
	}
	if _, ok := styleProperty(svgRect, "visibility"); ok {
		t.Error("unqualified [lang] selector matched the namespaced xml:lang attribute")
	}
	if _, ok := styleProperty(svgRect, "display"); ok {
		t.Error("reserved xmlns prefix unexpectedly resolved as a CSS namespace")
	}
	if got, ok := styleProperty(customRect, "opacity"); !ok || got != "0.5" {
		t.Errorf("wildcard namespace selector opacity = %q, %v; want 0.5", got, ok)
	}
	if got, ok := styleProperty(plainRect, "color"); !ok || got != "green" {
		t.Errorf("empty-namespace element/attribute selector color = %q, %v; want green", got, ok)
	}
	if _, ok := styleProperty(plainRect, "fill"); ok {
		t.Error("SVG namespace selector matched an element in no namespace")
	}

	// Keep the pixel assertion focused on the namespace-selected fill.
	// The stylesheet's blue stroke and half-opacity declarations are checked
	// above; applying both to this one-pixel rectangle would composite them
	// over the red fill and make an opaque-red pixel expectation contradictory.
	renderSource := strings.Replace(source, `s|rect[x|space="preserve"] { stroke: blue }`, `s|rect[x|space="preserve"] { stroke: none }`, 1)
	renderSource = strings.Replace(renderSource, `*|rect[xml|lang="en"] { opacity: 0.5 }`, `*|rect[xml|lang="en"] { opacity: 1 }`, 1)
	img, err := Render([]byte(renderSource), Options{Width: 4, Height: 1})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA)
	if got.R < 250 || got.G > 5 || got.B > 5 || got.A != 255 {
		t.Fatalf("namespace-selected SVG fill pixel = %#v, want opaque red", got)
	}
}

func TestCSSReservedXMLNamespaceSelectorBindings(t *testing.T) {
	const xmlNS = "http://www.w3.org/XML/1998/namespace"
	tests := []struct {
		name, stylesheet string
		want              string
	}{
		{
			name: "implicit xml prefix",
			stylesheet: `@namespace s "http://www.w3.org/2000/svg"; s|rect[xml|lang="en"] { fill: red }`,
			want: "red",
		},
		{
			name: "alternate prefix for xml namespace",
			stylesheet: `@namespace s "http://www.w3.org/2000/svg"; @namespace x "` + xmlNS + `"; s|rect[x|lang="en"] { fill: blue }`,
			want: "blue",
		},
		{
			name: "reserved xmlns prefix is not bindable",
			stylesheet: `@namespace xmlns "urn:forbidden"; xmlns|rect { fill: red }`,
			want: "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg"><style>` + tc.stylesheet + `</style><rect xml:lang="en"/></svg>`
			root, err := parseSVG(strings.NewReader(source))
			if err != nil {
				t.Fatalf("parseSVG() error = %v", err)
			}
			got, ok := styleProperty(root.children[1], "fill")
			if tc.want == "" {
				if ok {
					t.Fatalf("fill = %q, unexpectedly matched reserved xmlns namespace", got)
				}
				return
			}
			if !ok || got != tc.want {
				t.Fatalf("fill = %q, %v; want %q", got, ok, tc.want)
			}
		})
	}
}


func TestCSSNamespaceResolutionInsideFunctionalSelectorLists(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:c="urn:custom">
		<style>
			@namespace s "http://www.w3.org/2000/svg";
			@namespace c "urn:custom";
			:is(s|rect, c|rect, missing|rect).pick { fill: red }
			:where(*|rect).pick { stroke: blue }
			:not(s|circle, missing|circle).pick { opacity: 0.25 }
			:nth-child(2 of :is(s|rect, c|rect), |rect).pick { color: green }
			:is(s|rect, c|rect, |rect).pick { visibility: visible }
		</style>
		<g>
			<rect id="svg" class="pick"/>
			<c:rect id="custom" class="pick"/>
			<rect xmlns="" id="plain" class="pick"/>
			<circle id="circle" class="pick"/>
		</g>
	</svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	children := root.children[1].children
	svgRect, customRect, plainRect, circle := children[0], children[1], children[2], children[3]

	for _, node := range []*svgNode{svgRect, customRect} {
		if got, ok := styleProperty(node, "fill"); !ok || got != "red" {
			t.Errorf("forgiving :is() namespace selector fill = %q, %v; want red", got, ok)
		}
	}
	for _, node := range []*svgNode{svgRect, customRect, plainRect} {
		if got, ok := styleProperty(node, "stroke"); !ok || got != "blue" {
			t.Errorf("wildcard namespace :where() stroke = %q, %v; want blue", got, ok)
		}
		if got, ok := styleProperty(node, "visibility"); !ok || got != "visible" {
			t.Errorf("exact/wildcard/empty namespace :is() visibility = %q, %v; want visible", got, ok)
		}
		if _, ok := styleProperty(node, "opacity"); ok {
			t.Error(":not() with an unresolved namespace member should be invalid as a strict selector list")
		}
	}
	if got, ok := styleProperty(customRect, "color"); !ok || got != "green" {
		t.Errorf("nested :is() in nth-child of-list color = %q, %v; want green", got, ok)
	}
	if _, ok := styleProperty(svgRect, "color"); ok {
		t.Error("first matching child unexpectedly matched :nth-child(2 of ...)")
	}
	if _, ok := styleProperty(plainRect, "color"); ok {
		t.Error("third matching child unexpectedly matched :nth-child(2 of ...)")
	}
	if _, ok := styleProperty(circle, "fill"); ok {
		t.Error(":is() matched an element outside its valid namespace selector members")
	}
}


func TestCSSLangInheritanceAcrossForeignNamespaceBoundaries(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:f="urn:foreign" xml:lang="en">
		<style>
			@namespace s "http://www.w3.org/2000/svg";
			s|rect:lang(en) { fill: red }
			s|rect:lang(fr) { stroke: blue }
			s|rect:lang(ja) { opacity: 0.5 }
			*|widget:lang(ja) { color: green }
			s|rect:lang(en) { visibility: hidden }
			s|rect:lang(eng) { font-weight: bold }
			s|rect[xml|lang=""] { display: none }
		</style>
		<rect id="root-language"/>
		<f:container lang="fr">
			<rect id="foreign-parent-language"/>
			<f:widget lang="de" xml:lang="ja">
				<rect id="xml-language-precedence"/>
			</f:widget>
			<rect id="empty-xml-language" lang="fr" xml:lang=""/>
			<f:widget lang="eng"><rect id="language-boundary"/></f:widget>
		</f:container>
	</svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	rootRect := root.children[1]
	container := root.children[2]
	foreignRect := container.children[0]
	widget := container.children[1]
	xmlLanguageRect := widget.children[0]
	emptyLanguageRect := container.children[2]
	boundaryRect := container.children[3].children[0]

	if got, ok := styleProperty(rootRect, "fill"); !ok || got != "red" {
		t.Errorf("root xml:lang inheritance fill = %q, %v; want red", got, ok)
	}
	if got, ok := styleProperty(foreignRect, "stroke"); !ok || got != "blue" {
		t.Errorf("language inherited through foreign namespace parent stroke = %q, %v; want blue", got, ok)
	}
	if got, ok := styleProperty(widget, "color"); !ok || got != "green" {
		t.Errorf("same-element xml:lang precedence on foreign element color = %q, %v; want green", got, ok)
	}
	if got, ok := styleProperty(xmlLanguageRect, "opacity"); !ok || got != "0.5" {
		t.Errorf("xml:lang inheritance into SVG descendant of foreign element opacity = %q, %v; want 0.5", got, ok)
	}
	if _, ok := styleProperty(xmlLanguageRect, "visibility"); ok {
		t.Error("language prefix en incorrectly matched the unrelated tag ja")
	}
	if got, ok := styleProperty(emptyLanguageRect, "display"); !ok || got != "none" {
		t.Errorf("empty xml:lang attribute selector display = %q, %v; want none", got, ok)
	}
	if _, ok := styleProperty(emptyLanguageRect, "stroke"); ok {
		t.Error("empty xml:lang should stop inheritance from ancestor lang=fr")
	}
	if _, ok := styleProperty(boundaryRect, "visibility"); ok {
		t.Error("language range en incorrectly matched language tag eng")
	}
	if got, ok := styleProperty(boundaryRect, "font-weight"); !ok || got != "bold" {
		t.Errorf("exact language range eng did not match language tag eng: %q, %v; want bold", got, ok)
	}
}


// L917: unsupported at-rules and invalid selectors must not prevent a later
// well-formed SVG style rule from being collected and applied.
func TestCSSStylesheetRecoversAfterUnsupportedAtRuleAndInvalidSelector(t *testing.T) {
	tests := []struct {
		name      string
		stylesheet string
	}{
		{
			name:       "unknown semicolon at-rule",
			stylesheet: `@future-feature sample; rect { fill: lime; }`,
		},
		{
			name:       "unknown block at-rule",
			stylesheet: `@future-feature { ignored: value; } rect { fill: lime; }`,
		},
		{
			name:       "invalid selector rule",
			stylesheet: `rect ??? { fill: red; } rect { fill: lime; }`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
				<style>` + tc.stylesheet + `</style>
				<rect width="10" height="10" fill="red"/>
			</svg>`)
			img, err := Render(src, Options{Width: 10, Height: 10})
			if err != nil {
				t.Fatalf("Render(stylesheet recovery): %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
			if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
				t.Fatalf("later valid stylesheet rule produced %#v, want opaque lime", got)
			}
		})
	}
}


// L918: a normal CSS 2.1 selector list is unforgiving: if any member is
// invalid, the entire rule is discarded, including otherwise valid members.
func TestCSSInvalidSelectorInvalidatesWholeSelectorList(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<style>
			rect { fill: lime; }
			rect, rect ??? { fill: red; }
		</style>
		<rect width="10" height="10" fill="black"/>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render(invalid selector list recovery): %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("valid selector member from an invalid selector list was applied: %#v; want earlier lime rule", got)
	}
}


// L919: namespace resolution is part of selector-list validation. An
// undeclared prefix in one member invalidates the whole rule, even when
// another member has a valid declared SVG namespace prefix.
func TestCSSNamespaceResolutionInvalidatesWholeSelectorList(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<style>
			@namespace svg url("http://www.w3.org/2000/svg");
			svg|rect { fill: lime; }
			svg|rect, missing|rect { fill: red; }
		</style>
		<rect width="10" height="10" fill="black"/>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render(namespace selector-list validation): %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("mixed valid/undeclared namespace selector list was partially applied: %#v; want earlier lime rule", got)
	}
}


// L920: SVG element type selectors are case-sensitive because SVG is an XML
// vocabulary; an uppercase selector must not match a lowercase SVG element.
func TestSVGTypeSelectorsRemainXMLCaseSensitive(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<style>
			rect { fill: lime; }
			RECT { fill: red; }
		</style>
		<rect width="10" height="10" fill="black"/>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render(XML case-sensitive SVG type selector): %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("uppercase RECT selector matched lowercase SVG rect: %#v; want lime", got)
	}
}

 
// L1380: color is inherited, while currentColor in paint properties consumes
// the element's computed color. Layer rollback must expose the XML color hint.
func TestSVGColorRevertLayerRestoresHintForCurrentColorPaint(t *testing.T) {
	render := func(stylesheet string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="22"
			color="#1648c0">
			<style>` + stylesheet + `</style>
			<g color="currentColor">
				<rect x="2" y="2" width="10" height="10" fill="currentColor"/>
				<path d="M15 4 L25 18" fill="none" stroke="currentColor" stroke-width="4"/>
			</g>
		</svg>`)
		img, err := Render(source, Options{Width: 28, Height: 22})
		if err != nil { t.Fatalf("Render(%q): %v", stylesheet, err) }
		return append([]byte(nil), img.Pix...)
	}
	baseline := render("")
	for _, stylesheet := range []string{
		"@layer override { svg { color: revert-layer; } }",
		"@layer override { svg { color: var(--missing, revert-layer); } }",
		"@layer override { g { color: currentColor; } }",
	} {
		got := render(stylesheet)
		if !bytes.Equal(got, baseline) {
			t.Fatalf("currentColor paint changed for stylesheet %q", stylesheet)
		}
	}
	painted := 0
	for i := 3; i < len(baseline); i += 4 {
		if baseline[i] != 0 { painted++ }
	}
	if painted == 0 { t.Fatal("currentColor baseline produced no visible pixels") }
}
