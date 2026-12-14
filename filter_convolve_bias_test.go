package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestConvolveMatrixAppliesBiasAfterDividingKernelResult(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{R: 40, G: 20, B: 10, A: 128})

	dst := image.NewRGBA(bounds)
	// The source channels are divided by two, then bias adds 0.25 * 255
	// to each channel. The resulting premultiplied RGB remains below alpha.
	convolveMatrixRGBA(dst, src, []float64{1}, 1, 1, 2, 0.25, 0, 0, "none", false)

	got := dst.Pix[:4]
	want := []uint8{84, 74, 69, 128}
	for channel := range want {
		if got[channel] != want[channel] {
			t.Fatalf("biased convolution premultiplied channel %d = %d, want %d (all channels: %v)", channel, got[channel], want[channel], got)
		}
	}
}

func TestParseConvolveMatrixReadsBias(t *testing.T) {
	node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
		"order": "1",
		"kernelMatrix": "1",
		"divisor": "2",
		"bias": "0.25",
	}}
	_, _, _, _, bias, _, _, _, _, err := parseConvolveMatrix(node)
	if err != nil {
		t.Fatalf("parseConvolveMatrix() error = %v", err)
	}
	if bias != 0.25 {
		t.Fatalf("parsed bias = %v, want 0.25", bias)
	}
}

func TestConvolveMatrixPreserveAlphaKeepsCenterAlphaWithBias(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{R: 40, G: 20, B: 10, A: 128})

	dst := image.NewRGBA(bounds)
	// Bias affects the convolved color channels, but preserveAlpha keeps
	// the destination alpha equal to the unfiltered center pixel.
	convolveMatrixRGBA(dst, src, []float64{1}, 1, 1, 4, 0.25, 0, 0, "none", true)

	got := dst.Pix[:4]
	want := []uint8{74, 69, 66, 128}
	for channel := range want {
		if got[channel] != want[channel] {
			t.Fatalf("preserveAlpha convolution channel %d = %d, want %d (all channels: %v)", channel, got[channel], want[channel], got)
		}
	}
}
