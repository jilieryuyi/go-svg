package svg2image

import (
	"image/color"
	"testing"
)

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
