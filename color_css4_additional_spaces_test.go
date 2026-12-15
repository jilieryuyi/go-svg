package svg2image

import (
	"image/color"
	"testing"
)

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
