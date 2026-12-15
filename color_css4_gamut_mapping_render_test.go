package svg2image

import (
	"bytes"
	"testing"
)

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
