package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestConvolveMatrixEdgeModesAtInputBoundary(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	src.SetRGBA(1, 0, color.RGBA{B: 255, A: 255})

	tests := []struct {
		name string
		mode string
		want color.RGBA
	}{
		{name: "none", mode: "none", want: color.RGBA{R: 128, A: 128}},
		{name: "duplicate", mode: "duplicate", want: color.RGBA{R: 255, A: 255}},
		{name: "wrap", mode: "wrap", want: color.RGBA{R: 128, B: 128, A: 255}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(src.Bounds())
			convolveMatrixRGBA(dst, src, []float64{1, 1}, 2, 1, 2, 0, 1, 0, tc.mode, false)
			got := dst.RGBAAt(0, 0)
			if got != tc.want {
				t.Fatalf("left-edge convolution pixel = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestConvolveMatrixNonCentralTargetUsesSpecifiedKernelCell(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	src.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	src.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})

	dst := image.NewRGBA(src.Bounds())
	convolveMatrixRGBA(dst, src, []float64{1, 0}, 2, 1, 1, 0, 0, 0, "none", false)
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("targetX=0 output at origin = %#v, want red from current cell", got)
	}
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("targetX=0 output at x=1 = %#v, want green from current cell", got)
	}
}
