package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestConvolveMatrixEdgeModesCombinedWithPreserveAlpha(t *testing.T) {
	bounds := image.Rect(-2, 3, 0, 4)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-2, 3, color.RGBA{R: 20, G: 10, B: 5, A: 64})
	src.SetRGBA(-1, 3, color.RGBA{R: 40, G: 20, B: 10, A: 128})

	tests := []struct {
		mode string
		preserveAlpha bool
		want color.RGBA
	}{
		{mode: "duplicate", want: color.RGBA{R: 27, G: 13, B: 7, A: 85}},
		{mode: "duplicate", preserveAlpha: true, want: color.RGBA{R: 27, G: 13, B: 7, A: 64}},
		{mode: "wrap", want: color.RGBA{R: 33, G: 17, B: 8, A: 107}},
		{mode: "wrap", preserveAlpha: true, want: color.RGBA{R: 33, G: 17, B: 8, A: 64}},
		{mode: "none", want: color.RGBA{R: 20, G: 10, B: 5, A: 64}},
		{mode: "none", preserveAlpha: true, want: color.RGBA{R: 20, G: 10, B: 5, A: 64}},
	}
	for _, tc := range tests {
		t.Run(tc.mode+"/preserveAlpha="+boolString(tc.preserveAlpha), func(t *testing.T) {
			dst := image.NewRGBA(bounds)
			convolveMatrixRGBA(dst, src, []float64{1, 1, 1}, 3, 1, 1, 0, 3, 0, tc.mode, tc.preserveAlpha)
			if got := dst.RGBAAt(-2, 3); got != tc.want {
				t.Fatalf("left edge pixel = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func boolString(value bool) string {
	if value { return "true" }
	return "false"
}
