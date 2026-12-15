package svg2image

import (
	"image"
	"testing"
)

func TestCompositeFilterSurfacesArithmeticCoefficientMatrix(t *testing.T) {
	tests := []struct {
		name string
		k    [4]float64
		want [4]uint8
	}{
		{name: "k1 product", k: [4]float64{1, 0, 0, 0}, want: [4]uint8{0, 0, 0, 64}},
		{name: "k2 source", k: [4]float64{0, 1, 0, 0}, want: [4]uint8{128, 0, 0, 128}},
		{name: "k3 backdrop", k: [4]float64{0, 0, 1, 0}, want: [4]uint8{0, 0, 128, 128}},
		{name: "k4 constant", k: [4]float64{0, 0, 0, 0.25}, want: [4]uint8{64, 64, 64, 64}},
		{name: "negative result clamps to zero", k: [4]float64{0, 0, 0, -0.5}, want: [4]uint8{}},
		{name: "result above one clamps to one", k: [4]float64{0, 0, 0, 1.5}, want: [4]uint8{255, 255, 255, 255}},
		{name: "all coefficients combined", k: [4]float64{1, -0.5, 0.25, 0.1}, want: [4]uint8{0, 26, 58, 42}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 1, 1))
			backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(source.Pix, []byte{128, 0, 0, 128})
			copy(backdrop.Pix, []byte{0, 0, 128, 128})

			compositeFilterSurfaces(dst, source, backdrop, "arithmetic", tc.k)
			got := [4]uint8{dst.Pix[0], dst.Pix[1], dst.Pix[2], dst.Pix[3]}
			for channel := range tc.want {
				if got[channel] != tc.want[channel] {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got[channel], tc.want[channel], got)
				}
			}
		})
	}
}
