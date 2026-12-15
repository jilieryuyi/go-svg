package svg2image

import (
	"image/color"
	"testing"
)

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
	} {
		if parseColor(input) == nil { t.Errorf("expected clamped valid color for %q", input) }
	}
	for _, input := range []string{
		"lab(50, 0, 0)", "lch(50 20 30 0.5)", "oklab(0.5, 0, 0)",
		"oklch(0.5 0.1 30 0.5)", "lab(50 0)", "lch(50 -10 30)",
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
