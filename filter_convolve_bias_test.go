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
	// The kernel result is unchanged by division; bias adds 0.25 * 255
	// independently to each convolved channel.
	convolveMatrixRGBA(dst, src, []float64{1}, 1, 1, 2, 0.25, 0, 0, "none", false)

	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 84, G: 74, B: 69, A: 128}) {
		t.Fatalf("biased convolution = %#v, want %#v", got, color.RGBA{R: 84, G: 74, B: 69, A: 128})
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
