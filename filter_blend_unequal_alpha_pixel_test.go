package svg2image

import (
	"image"
	"testing"
)

func TestBlendFilterSurfacesModesWithUnequalAlpha(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"normal", [4]uint8{100, 104, 124, 207}},
		{"multiply", [4]uint8{64, 92, 121, 207}},
		{"screen", [4]uint8{100, 116, 151, 207}},
		{"darken", [4]uint8{64, 104, 124, 207}},
		{"lighten", [4]uint8{100, 104, 148, 207}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			// Both samples are premultiplied. Their alpha values are
			// approximately 25% and 75%, respectively.
			a.Pix = []uint8{64, 32, 16, 64}
			b.Pix = []uint8{48, 96, 144, 191}

			blendFilterSurfaces(dst, a, b, tc.mode)
			for channel, want := range tc.want {
				if got := dst.Pix[channel]; got != want {
					t.Errorf("%s channel %d = %d, want %d (pixel %v)", tc.mode, channel, got, want, dst.Pix)
				}
			}
		})
	}
}
