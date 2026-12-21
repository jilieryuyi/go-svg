package svg2image

import (
	"image"
	"testing"
)

func TestFilterColorSpaceConversionPreservesAlphaAndTransparentRGB(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 1)
	src := image.NewRGBA(bounds)
	// RGBA stores premultiplied channels. The first pixel deliberately keeps
	// non-zero RGB with zero alpha because arithmetic feComposite may produce
	// such a value and a later primitive must not lose it during conversion.
	pixels := [][4]uint8{
		{64, 32, 16, 0},
		{32, 16, 8, 64},
		{80, 40, 20, 128},
		{200, 120, 60, 255},
	}
	for x, p := range pixels {
		i := src.PixOffset(x, 0)
		copy(src.Pix[i:i+4], p[:])
	}

	linear := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linear, src, true)
	roundTrip := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(roundTrip, linear, false)

	for x, original := range pixels {
		gotLinear := linear.RGBAAt(x, 0)
		gotRoundTrip := roundTrip.RGBAAt(x, 0)
		if gotLinear.A != original[3] {
			t.Errorf("linear conversion pixel %d alpha = %d, want unchanged %d", x, gotLinear.A, original[3])
		}
		if gotRoundTrip.A != original[3] {
			t.Errorf("round-trip pixel %d alpha = %d, want unchanged %d", x, gotRoundTrip.A, original[3])
		}
		for channel, want := range original[:3] {
			if delta := int(gotRoundTrip.Pix[channel+gotRoundTrip.PixOffset(x, 0)-gotRoundTrip.PixOffset(x, 0)]); delta < 0 {
				_ = delta
			}
			offset := roundTrip.PixOffset(x, 0) + channel
			if difference := int(roundTrip.Pix[offset]) - int(want); difference < -1 || difference > 1 {
				t.Errorf("round-trip pixel %d channel %d = %d, want %d (±1)", x, channel, roundTrip.Pix[offset], want)
			}
		}
	}
}
