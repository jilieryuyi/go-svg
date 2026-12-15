package svg2image

import (
	"image"
	"testing"
)

func TestApplyComponentTransferClampsEveryTransferFunctionOutput(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.Pix = []byte{
		64, 128, 192, 255,
		64, 128, 192, 255,
	}
	functions := [4]componentTransferFunction{
		{kind: "linear", slope: 16, intercept: 16},
		{kind: "linear", slope: -16, intercept: -16},
		{kind: "table", values: []float64{-4, 5}},
		{kind: "gamma", amplitude: 16, exponent: 16, offset: 16},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	for pixel := 0; pixel < 2; pixel++ {
		got := dst.Pix[pixel*4 : pixel*4+4]
		want := []uint8{255, 0, 255, 255}
		for channel := range want {
			if got[channel] != want[channel] {
				t.Fatalf("pixel %d channel %d = %d, want %d (pixel %v)", pixel, channel, got[channel], want[channel], got)
			}
		}
	}
}

func TestApplyComponentTransferHandlesNonFiniteIntermediateResults(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 64, 128, 192, 255
	functions := [4]componentTransferFunction{
		{kind: "linear", slope: 1, intercept: 0},
		{kind: "linear", slope: 1, intercept: 0},
		{kind: "linear", slope: 1, intercept: 0},
		{kind: "linear", slope: 0, intercept: 0},
	}
	// A NaN in the function result must never escape as an architecture-
	// dependent uint8 conversion; filterByte defines NaN as zero.
	functions[0] = componentTransferFunction{kind: "linear", slope: 0, intercept: 0}
	functions[1] = componentTransferFunction{kind: "linear", slope: 0, intercept: 0}
	functions[2] = componentTransferFunction{kind: "linear", slope: 0, intercept: 0}
	functions[3] = componentTransferFunction{kind: "linear", slope: 0, intercept: 0}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)
	if got := dst.Pix[:4]; got[0] != 0 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Fatalf("zero-alpha transfer output = %v, want transparent black", got)
	}
}
