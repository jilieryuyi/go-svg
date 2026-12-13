package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestCompositeFilterSurfacesPorterDuffOperators(t *testing.T) {
	// Both inputs use premultiplied RGBA storage.
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(a.Pix, []byte{100, 0, 0, 128})
	copy(b.Pix, []byte{0, 80, 0, 160})

	tests := []struct {
		name string
		op   string
		want [4]uint8
	}{
		{name: "over", op: "over", want: [4]uint8{100, 40, 0, 208}},
		{name: "in", op: "in", want: [4]uint8{63, 0, 0, 80}},
		{name: "out", op: "out", want: [4]uint8{37, 0, 0, 48}},
		{name: "atop", op: "atop", want: [4]uint8{63, 40, 0, 160}},
		{name: "xor", op: "xor", want: [4]uint8{37, 40, 0, 127}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := image.NewRGBA(a.Bounds())
			compositeFilterSurfaces(got, a, b, tc.op, [4]float64{})
			for i, want := range tc.want {
				if delta := int(got.Pix[i]) - int(want); delta < -1 || delta > 1 {
					t.Fatalf("pixel channel %d = %d, want %d (pixel %v)", i, got.Pix[i], want, got.Pix)
				}
			}
		})
	}
}

func TestCompositeFilterSurfacesArithmeticIdentityAndClamping(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(a.Pix, []byte{90, 20, 10, 120})
	copy(b.Pix, []byte{30, 60, 80, 100})

	t.Run("k2 copies first input", func(t *testing.T) {
		got := image.NewRGBA(a.Bounds())
		compositeFilterSurfaces(got, a, b, "arithmetic", [4]float64{0, 1, 0, 0})
		for i := range a.Pix {
			if got.Pix[i] != a.Pix[i] {
				t.Fatalf("channel %d = %d, want %d", i, got.Pix[i], a.Pix[i])
			}
		}
	})

	t.Run("clamps RGB to output alpha", func(t *testing.T) {
		got := image.NewRGBA(a.Bounds())
		compositeFilterSurfaces(got, a, b, "arithmetic", [4]float64{0, 0, 0, 0.5})
		if got.Pix[3] != 128 {
			t.Fatalf("alpha = %d, want 128", got.Pix[3])
		}
		for channel := 0; channel < 3; channel++ {
			if got.Pix[channel] > got.Pix[3] {
				t.Fatalf("premultiplied channel %d = %d exceeds alpha %d", channel, got.Pix[channel], got.Pix[3])
			}
		}
	})
}


func TestFilterCompositorsTreatMissingInputPixelsAsTransparent(t *testing.T) {
	a := image.NewRGBA(image.Rect(1, 0, 2, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	a.SetRGBA(1, 0, color.RGBA{R: 100, A: 100})
	b.SetRGBA(0, 0, color.RGBA{G: 80, A: 80})

	t.Run("blend", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
		blendFilterSurfaces(dst, a, b, "normal")
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{G: 80, A: 80}) {
			t.Fatalf("pixel supplied only by second input = %#v", got)
		}
		if got := dst.RGBAAt(1, 0); got != (color.RGBA{R: 100, A: 100}) {
			t.Fatalf("pixel supplied only by first input = %#v", got)
		}
	})

	t.Run("composite", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
		compositeFilterSurfaces(dst, a, b, "over", [4]float64{})
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{G: 80, A: 80}) {
			t.Fatalf("pixel supplied only by second input = %#v", got)
		}
		if got := dst.RGBAAt(1, 0); got != (color.RGBA{R: 100, A: 100}) {
			t.Fatalf("pixel supplied only by first input = %#v", got)
		}
	})

	t.Run("merge", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
		dst.SetRGBA(0, 0, color.RGBA{B: 40, A: 255})
		dst.SetRGBA(1, 0, color.RGBA{B: 60, A: 255})
		src := image.NewRGBA(image.Rect(1, 0, 2, 1))
		src.SetRGBA(1, 0, color.RGBA{R: 100, A: 128})
		mergeFilterSurface(dst, src)
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{B: 40, A: 255}) {
			t.Fatalf("destination outside source bounds changed: %#v", got)
		}
		if got := dst.RGBAAt(1, 0); got == (color.RGBA{B: 60, A: 255}) {
			t.Fatalf("overlapping destination pixel was not merged: %#v", got)
		}
	})
}
