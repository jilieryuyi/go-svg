package svg2image

import (
	"image"
	"testing"
)

func TestBlendFilterSurfacesPixelModes(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"normal", [4]uint8{80, 64, 64, 192}},
		{"multiply", [4]uint8{56, 56, 62, 192}},
		{"screen", [4]uint8{88, 88, 106, 192}},
		{"darken", [4]uint8{64, 64, 64, 192}},
		{"lighten", [4]uint8{80, 80, 104, 192}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			// Both inputs are valid premultiplied RGBA samples.
			a.Pix = []uint8{64, 32, 16, 128}
			b.Pix = []uint8{32, 64, 96, 128}

			blendFilterSurfaces(dst, a, b, tc.mode)
			for channel, want := range tc.want {
				if got := dst.Pix[channel]; got != want {
					t.Fatalf("%s channel %d = %d, want %d (pixel %v)", tc.mode, channel, got, want, dst.Pix)
				}
			}
		})
	}
}

func TestBlendFilterSurfacesNormalMatchesCompositeOver(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 2, 1))
	b := image.NewRGBA(image.Rect(0, 0, 2, 1))
	blend := image.NewRGBA(image.Rect(0, 0, 2, 1))
	over := image.NewRGBA(image.Rect(0, 0, 2, 1))
	a.Pix = []uint8{
		64, 32, 16, 128,
		0, 0, 0, 0,
	}
	b.Pix = []uint8{
		32, 64, 96, 128,
		20, 40, 60, 96,
	}

	blendFilterSurfaces(blend, a, b, "normal")
	compositeFilterSurfaces(over, a, b, "over", [4]float64{})
	for i, want := range over.Pix {
		if got := blend.Pix[i]; got != want {
			t.Fatalf("normal feBlend differs from feComposite over at byte %d: got %d, want %d (blend %v, over %v)", i, got, want, blend.Pix, over.Pix)
		}
	}
}

func TestBlendFilterSurfacesPreservesPremultipliedOutputBounds(t *testing.T) {
	modes := []string{"normal", "multiply", "screen", "darken", "lighten"}
	samples := []struct {
		a, b [4]uint8
	}{
		{[4]uint8{0, 0, 0, 0}, [4]uint8{0, 0, 0, 0}},
		{[4]uint8{255, 0, 0, 255}, [4]uint8{0, 0, 0, 0}},
		{[4]uint8{0, 128, 0, 128}, [4]uint8{32, 16, 64, 128}},
		{[4]uint8{64, 32, 16, 128}, [4]uint8{32, 64, 96, 128}},
		{[4]uint8{0, 0, 0, 0}, [4]uint8{20, 40, 60, 96}},
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			for i, sample := range samples {
				a := image.NewRGBA(image.Rect(0, 0, 1, 1))
				b := image.NewRGBA(image.Rect(0, 0, 1, 1))
				dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
				a.Pix = append([]uint8(nil), sample.a[:]...)
				b.Pix = append([]uint8(nil), sample.b[:]...)

				blendFilterSurfaces(dst, a, b, mode)
				alpha := dst.Pix[3]
				for channel := 0; channel < 3; channel++ {
					if got := dst.Pix[channel]; got > alpha {
						t.Errorf("sample %d channel %d = %d exceeds alpha %d (pixel %v)", i, channel, got, alpha, dst.Pix)
					}
				}
			}
		})
	}
}
