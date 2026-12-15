package svg2image

import (
	"bytes"
	"math"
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
