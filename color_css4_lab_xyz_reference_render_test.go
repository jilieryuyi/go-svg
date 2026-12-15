package svg2image

import (
	"bytes"
	"testing"
)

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
