package svg2image

import (
	"image"
	"math"
	"testing"
)

func TestComponentTransferGammaFunction(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncR",
		attrs: map[string]string{
			"type": "gamma", "amplitude": "0.8", "exponent": "2", "offset": "0.1",
		},
	})
	if err != nil {
		t.Fatalf("parse gamma function: %v", err)
	}
	for _, tt := range []struct {
		input, want float64
	}{
		{input: 0, want: 0.1},
		{input: 0.5, want: 0.3},
		{input: 1, want: 0.9},
	} {
		if got := fn.apply(tt.input); math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("gamma(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestComponentTransferGammaDefaultsAndZeroExponent(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncG", attrs: map[string]string{"type": "gamma"},
	})
	if err != nil {
		t.Fatalf("parse default gamma function: %v", err)
	}
	if got := fn.apply(0.4); got != 0.4 {
		t.Fatalf("default gamma(0.4) = %v, want identity 0.4", got)
	}

	zeroExponent, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncG",
		attrs: map[string]string{"type": "gamma", "amplitude": "0.8", "exponent": "0", "offset": "0.1"},
	})
	if err != nil {
		t.Fatalf("zero exponent should be valid: %v", err)
	}
	if got := zeroExponent.apply(0); got != 0.9 {
		t.Fatalf("gamma with zero exponent at zero = %v, want 0.9", got)
	}
}

func TestComponentTransferGammaRejectsInvalidParameters(t *testing.T) {
	for _, attrs := range []map[string]string{
		{"type": "gamma", "exponent": "-0.1"},
		{"type": "gamma", "amplitude": "NaN"},
		{"type": "gamma", "offset": "Inf"},
		{"type": "gamma", "exponent": "17"},
	} {
		if _, err := parseComponentTransferFunction(&svgNode{name: "feFuncB", attrs: attrs}); err == nil {
			t.Errorf("expected invalid gamma parameters to be rejected: %#v", attrs)
		}
	}
}

func TestApplyComponentTransferGammaIsAppliedPerChannel(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 64, 128, 192, 255
	functions := [4]componentTransferFunction{
		{kind: "gamma", amplitude: 1, exponent: 2, offset: 0},
		{kind: "gamma", amplitude: 1, exponent: 1, offset: 0},
		{kind: "gamma", amplitude: 1, exponent: 0.5, offset: 0},
		{kind: "identity"},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	want := [4]uint8{16, 128, 221, 255}
	for channel, expected := range want {
		if got := dst.Pix[channel]; got != expected {
			t.Errorf("channel %d = %d, want %d; pixel %v", channel, got, expected, dst.Pix[:4])
		}
	}
}
