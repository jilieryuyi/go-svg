package svg2image

import (
	"bytes"
	"image/color"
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
		{"hsl grads","hsl(100grad 100% 50%)",color.NRGBA{R:0,G:255,B:0,A:255}},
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
  {"Rec.2020 mixed color","color(rec2020 0.5 0.25 0.75)",color.NRGBA{R:158,G:64,B:206,A:255}},
  {"Rec.2020 neutral gray","color(rec2020 0.5 0.5 0.5)",color.NRGBA{R:139,G:139,B:139,A:255}},
 }
 for _,tt:=range tests { t.Run(tt.name,func(t *testing.T){
  got:=parseColor(tt.input);if got==nil {t.Fatalf("parseColor(%q) returned nil",tt.input)}
  actual:=color.NRGBAModel.Convert(got).(color.NRGBA)
  if actual!=tt.want {t.Fatalf("parseColor(%q)=%#v want %#v",tt.input,actual,tt.want)}
 })}
}

func TestParseCSSColorFunctionRejectsUnsupportedSpaces(t *testing.T) {
 for _,input:=range []string{"color(xyz-d65 1 0 0)","color(srgb 1 0)","color(srgb 1 0 0 0.5)","color(srgb NaN 0 0)"} {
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

// Consolidated from color_css4_local_minde_boundary_test.go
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

func TestCSSColorLabLightnessEndpointsPreserveChroma(t *testing.T) {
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
			if got.R == 0 && got.G == 0 && got.B == 0 {
				t.Fatalf("%q incorrectly collapsed chromatic L=0 to black", pair[0])
			}
			if got.R == 255 && got.G == 255 && got.B == 255 {
				t.Fatalf("%q incorrectly collapsed chromatic maximum lightness to white", pair[0])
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
