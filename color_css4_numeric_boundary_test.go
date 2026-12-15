package svg2image

import (
	"image/color"
	"testing"
)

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
