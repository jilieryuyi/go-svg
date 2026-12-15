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

func TestSVGFilterCompositeOverPreservesNonOverlappingInputPixels(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(1, 0, 2, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	a.Pix = []uint8{255, 0, 0, 255}
	b.Pix = []uint8{0, 0, 255, 255}

	compositeFilterSurfaces(dst, a, b, "over", [4]float64{})
	want := [8]uint8{255, 0, 0, 255, 0, 0, 255, 255}
	for i, expected := range want {
		if got := dst.Pix[i]; got != expected {
			t.Errorf("pixel byte %d = %d, want %d (pixels %v)", i, got, expected, dst.Pix)
		}
	}
}

func TestSVGFilterCompositeArithmeticClampsNegativeComponents(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	a.Pix = []uint8{64, 0, 0, 128}
	b.Pix = []uint8{0, 64, 0, 128}

	compositeFilterSurfaces(dst, a, b, "arithmetic", [4]float64{0, 0, 0, -1})
	want := [4]uint8{0, 0, 0, 0}
	for channel, expected := range want {
		if got := dst.Pix[channel]; got != expected {
			t.Errorf("channel %d = %d, want lower-clamped value %d (pixel %v)", channel, got, expected, dst.Pix)
		}
	}
}

func TestSVGFilterCompositeArithmeticClampsChannelsIndependently(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	a.Pix = []uint8{64, 0, 0, 128}
	b.Pix = []uint8{0, 64, 0, 128}

	// The arithmetic result is component-wise: RGB may exceed alpha.
	compositeFilterSurfaces(dst, a, b, "arithmetic", [4]float64{0, -1, 0, 0.5})
	want := [4]uint8{64, 128, 128, 0}
	for channel, expected := range want {
		if got := dst.Pix[channel]; got != expected {
			t.Errorf("channel %d = %d, want independently clamped value %d (pixel %v)", channel, got, expected, dst.Pix)
		}
	}
}

func TestSVGFilterCompositePorterDuffTransparentOpaqueBoundaries(t *testing.T) {
	tests := []struct {
		name string
		op   string
		src  [4]uint8
		dst  [4]uint8
		want [4]uint8
	}{
		{name: "transparent-source-over-opaque-destination", op: "over", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{0, 0, 255, 255}},
		{name: "transparent-source-in-opaque-destination", op: "in", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{}},
		{name: "transparent-source-out-opaque-destination", op: "out", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{}},
		{name: "transparent-source-atop-opaque-destination", op: "atop", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{0, 0, 255, 255}},
		{name: "transparent-source-xor-opaque-destination", op: "xor", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{0, 0, 255, 255}},
		{name: "opaque-source-over-transparent-destination", op: "over", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{255, 0, 0, 255}},
		{name: "opaque-source-in-transparent-destination", op: "in", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{}},
		{name: "opaque-source-out-transparent-destination", op: "out", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{255, 0, 0, 255}},
		{name: "opaque-source-atop-transparent-destination", op: "atop", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{}},
		{name: "opaque-source-xor-transparent-destination", op: "xor", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{255, 0, 0, 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			out := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(a.Pix, tt.src[:])
			copy(b.Pix, tt.dst[:])
			compositeFilterSurfaces(out, a, b, tt.op, [4]float64{})
			for channel, expected := range tt.want {
				if got := out.Pix[channel]; got != expected {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got, expected, out.Pix)
				}
			}
		})
	}
}

func TestSVGFilterCompositeLighterAddsPremultipliedChannels(t *testing.T) {
	tests := []struct {
		name string
		src  [4]uint8
		dst  [4]uint8
		want [4]uint8
	}{
		{name: "unsaturated", src: [4]uint8{64, 0, 0, 64}, dst: [4]uint8{0, 64, 0, 64}, want: [4]uint8{64, 64, 0, 128}},
		{name: "saturated", src: [4]uint8{200, 0, 0, 200}, dst: [4]uint8{100, 50, 0, 100}, want: [4]uint8{255, 50, 0, 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			out := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(a.Pix, tt.src[:])
			copy(b.Pix, tt.dst[:])
			compositeFilterSurfaces(out, a, b, "lighter", [4]float64{})
			for channel, expected := range tt.want {
				if got := out.Pix[channel]; got != expected {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got, expected, out.Pix)
				}
			}
		})
	}
}
