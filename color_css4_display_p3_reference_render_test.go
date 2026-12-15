package svg2image

import (
	"bytes"
	"testing"
)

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
