package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestDisplacementMapFractionalOffsetUsesBilinearSampling(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	source := image.NewRGBA(bounds)
	displacement := image.NewRGBA(bounds)
	for y := 0; y < 2; y++ {
		source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
		source.SetRGBA(1, y, color.RGBA{B: 255, A: 255})
		for x := 0; x < 2; x++ {
			displacement.SetRGBA(x, y, color.RGBA{R: 191, G: 128, A: 255})
		}
	}
	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, displacement, 2, 0, 1)

	got := dst.RGBAAt(0, 0)
	if got.R < 110 || got.R > 145 || got.B < 110 || got.B > 145 || got.A < 245 {
		t.Fatalf("fractional displacement output = %#v, want opaque bilinear red/blue blend", got)
	}
}

func TestDisplacementMapUnpremultipliesLowAlphaMapChannels(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	source := image.NewRGBA(bounds)
	displacement := image.NewRGBA(bounds)
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			source.SetRGBA(x, y, color.RGBA{R: 32, G: 64, B: 96, A: 128})
			// Stored premultiplied channel values 64/128 represent an
			// unpremultiplied channel value of 127.5, i.e. neutral 0.5.
			displacement.SetRGBA(x, y, color.RGBA{R: 64, G: 64, A: 128})
		}
	}
	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, displacement, 4, 0, 1)

	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			got := dst.RGBAAt(x, y)
			want := source.RGBAAt(x, y)
			if displacementTestAbsInt(int(got.R)-int(want.R)) > 1 ||
				displacementTestAbsInt(int(got.G)-int(want.G)) > 1 ||
				displacementTestAbsInt(int(got.B)-int(want.B)) > 1 ||
				displacementTestAbsInt(int(got.A)-int(want.A)) > 1 {
				t.Fatalf("low-alpha neutral map output (%d,%d) = %#v, want approximately %#v", x, y, got, want)
			}
		}
	}
}

func displacementTestAbsInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
