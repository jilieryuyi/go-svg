package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterCompositePorterDuffOperators(t *testing.T) {
	tests := []struct {
		name string
		op   string
		want [4]uint8
	}{
		{name: "over", op: "over", want: [4]uint8{64, 32, 0, 192}},
		{name: "in", op: "in", want: [4]uint8{32, 0, 0, 64}},
		{name: "out", op: "out", want: [4]uint8{32, 0, 0, 64}},
		{name: "atop", op: "atop", want: [4]uint8{32, 32, 0, 128}},
		{name: "xor", op: "xor", want: [4]uint8{32, 32, 0, 64}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			// Both inputs use valid premultiplied-alpha pixel values.
			a.Pix = []uint8{64, 0, 0, 128}
			b.Pix = []uint8{0, 64, 0, 128}

			compositeFilterSurfaces(dst, a, b, tt.op, [4]float64{})
			for channel, want := range tt.want {
				if got := dst.Pix[channel]; got != want {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got, want, dst.Pix)
				}
			}
		})
	}
}

func TestSVGFilterCompositeArithmeticClampsComponents(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	a.Pix = []uint8{64, 0, 0, 128}
	b.Pix = []uint8{0, 64, 0, 128}

	compositeFilterSurfaces(dst, a, b, "arithmetic", [4]float64{0, 0, 0, 2})
	want := [4]uint8{255, 255, 255, 255}
	for channel, expected := range want {
		if got := dst.Pix[channel]; got != expected {
			t.Errorf("channel %d = %d, want clamped value %d (pixel %v)", channel, got, expected, dst.Pix)
		}
	}
}
