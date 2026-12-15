package svg2image

import (
	"image"
	"testing"
)

func TestCompositeFilterSurfacesPorterDuffOperators(t *testing.T) {
	tests := []struct {
		operator string
		want     [4]uint8
	}{
		{operator: "over", want: [4]uint8{128, 0, 64, 192}},
		{operator: "in", want: [4]uint8{64, 0, 0, 64}},
		{operator: "out", want: [4]uint8{64, 0, 0, 64}},
		{operator: "atop", want: [4]uint8{64, 0, 64, 128}},
		{operator: "xor", want: [4]uint8{64, 0, 64, 128}},
		{operator: "lighter", want: [4]uint8{128, 0, 128, 255}},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 1, 1))
			backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(source.Pix, []byte{128, 0, 0, 128})
			copy(backdrop.Pix, []byte{0, 0, 128, 128})

			compositeFilterSurfaces(dst, source, backdrop, tc.operator, [4]float64{})
			got := [4]uint8{dst.Pix[0], dst.Pix[1], dst.Pix[2], dst.Pix[3]}
			for channel := range tc.want {
				if got[channel] != tc.want[channel] {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got[channel], tc.want[channel], got)
				}
			}
		})
	}
}

func TestCompositeFilterSurfacesArithmeticComponentFormula(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(source.Pix, []byte{128, 0, 0, 128})
	copy(backdrop.Pix, []byte{0, 0, 128, 128})

	// k2=1 and k3=1 produce the component-wise sum A+B; alpha is
	// independently clamped to the valid channel range.
	compositeFilterSurfaces(dst, source, backdrop, "arithmetic", [4]float64{0, 1, 1, 0})
	want := [4]uint8{128, 0, 128, 255}
	got := [4]uint8{dst.Pix[0], dst.Pix[1], dst.Pix[2], dst.Pix[3]}
	for channel := range want {
		if got[channel] != want[channel] {
			t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got[channel], want[channel], got)
		}
	}
}
