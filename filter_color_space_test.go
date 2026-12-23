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
			offset := roundTrip.PixOffset(x, 0) + channel
			// The linear-light intermediate is an 8-bit RGBA surface. For
			// fully transparent pixels, hidden RGB is converted as an
			// unassociated component; quantization in linear space can be
			// amplified by the inverse transfer curve. A three-code-value
			// bound covers that representational loss without masking channel
			// swaps, alpha changes, or materially incorrect conversion.
			if difference := int(roundTrip.Pix[offset]) - int(want); difference < -3 || difference > 3 {
				t.Errorf("round-trip pixel %d channel %d = %d, want %d (±3)", x, channel, roundTrip.Pix[offset], want)
			}
		}
	}
}

func TestFilterColorSpaceConversionSupportsInPlaceBuffers(t *testing.T) {
	bounds := image.Rect(-2, 3, 2, 4)
	src := image.NewRGBA(bounds)
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		i := src.PixOffset(x, 3)
		src.Pix[i], src.Pix[i+1], src.Pix[i+2], src.Pix[i+3] = uint8(40+x*20), uint8(20+x*10), uint8(10+x*5), uint8(96+x*32)
	}

	for _, toLinear := range []bool{true, false} {
		want := image.NewRGBA(bounds)
		convertFilterSurfaceColorSpace(want, src, toLinear)

		inPlace := image.NewRGBA(bounds)
		copy(inPlace.Pix, src.Pix)
		convertFilterSurfaceColorSpace(inPlace, inPlace, toLinear)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				wi, gi := want.PixOffset(x, y), inPlace.PixOffset(x, y)
				for channel := 0; channel < 4; channel++ {
					if inPlace.Pix[gi+channel] != want.Pix[wi+channel] {
						t.Errorf("in-place conversion toLinear=%t pixel (%d,%d) channel %d = %d, want %d",
							toLinear, x, y, channel, inPlace.Pix[gi+channel], want.Pix[wi+channel])
					}
				}
			}
		}
	}
}
