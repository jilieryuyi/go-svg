package svg2image

import (
	"image"
	"testing"
)

func TestApplyComponentTransferRePremultipliesAfterAlphaTransfer(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// Store a 50%-opaque color in Go's premultiplied RGBA representation.
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 100, 50, 25, 128

	functions := [4]componentTransferFunction{
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
		{kind: "linear", slope: 0.5, intercept: 0},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	// RGB is unpremultiplied before the transfer functions and multiplied by
	// the independently transformed alpha afterwards. Halving alpha therefore
	// halves the stored premultiplied RGB bytes without changing straight RGB.
	want := [4]uint8{50, 25, 13, 64}
	for i, value := range want {
		if got := dst.Pix[i]; got != value {
			t.Fatalf("output channel %d = %d, want %d (pixel %v)", i, got, value, dst.Pix[:4])
		}
	}
}

func TestApplyComponentTransferKeepsZeroAlphaRGBTransparent(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// RGB bytes must be zero for a transparent premultiplied input.
	functions := [4]componentTransferFunction{
		{kind: "linear", slope: 1, intercept: 0.5},
		{kind: "linear", slope: 1, intercept: 0.25},
		{kind: "linear", slope: 1, intercept: 0.75},
		{kind: "identity"},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	if got := dst.Pix[:4]; got[0] != 0 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Fatalf("transparent input produced non-transparent output: %v", got)
	}
}

package svg2image

import (
	"image"
	"testing"
)

func TestApplyComponentTransferTableAlphaRePremultipliesRGB(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 100, 50, 25, 128
	functions := [4]componentTransferFunction{
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
		{kind: "table", values: []float64{0, 0.25, 1}},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	// Alpha ~= 0.502 maps to ~= 0.253 in the middle table segment.
	// Straight RGB is preserved and premultiplied by the mapped alpha.
	want := [4]uint8{50, 25, 13, 65}
	for i, value := range want {
		if got := dst.Pix[i]; got != value {
			t.Fatalf("table alpha output channel %d = %d, want %d (pixel %v)", i, got, value, dst.Pix[:4])
		}
	}
}

func TestApplyComponentTransferDiscreteAlphaRePremultipliesRGB(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 100, 50, 25, 128
	functions := [4]componentTransferFunction{
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
		{kind: "discrete", values: []float64{0.2, 0.8}},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	// The input alpha is in the upper half of [0,1], selecting the second
	// discrete entry. RGB must be re-premultiplied by 0.8.
	want := [4]uint8{160, 80, 40, 204}
	for i, value := range want {
		if got := dst.Pix[i]; got != value {
			t.Fatalf("discrete alpha output channel %d = %d, want %d (pixel %v)", i, got, value, dst.Pix[:4])
		}
	}
}
