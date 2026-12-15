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

func TestBlendFilterSurfacesClampsOutputRGBToAlpha(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	a.Pix = []uint8{255, 0, 0, 32}
	b.Pix = []uint8{0, 0, 0, 0}

	blendFilterSurfaces(dst, a, b, "normal")
	if dst.Pix[0] != dst.Pix[3] {
		t.Fatalf("normal blend output red = %d, want premultiplied alpha bound %d", dst.Pix[0], dst.Pix[3])
	}
}
