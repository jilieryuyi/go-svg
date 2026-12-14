package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestConvolveMatrixEdgeModesWithNonZeroBounds(t *testing.T) {
	bounds := image.Rect(-1, 4, 2, 5)
	src := image.NewRGBA(bounds)
	for x, red := range []uint8{10, 20, 30} {
		src.SetRGBA(bounds.Min.X+x, bounds.Min.Y, color.RGBA{R: red, A: 255})
	}

	tests := []struct {
		name string
		want [3]color.RGBA
	}{
		{
			name: "duplicate",
			want: [3]color.RGBA{
				{R: 10, A: 255},
				{R: 10, A: 255},
				{R: 20, A: 255},
			},
		},
		{
			name: "wrap",
			want: [3]color.RGBA{
				{R: 30, A: 255},
				{R: 10, A: 255},
				{R: 20, A: 255},
			},
		},
		{
			name: "none",
			want: [3]color.RGBA{
				{},
				{R: 10, A: 255},
				{R: 20, A: 255},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(bounds)
			convolveMatrixRGBA(dst, src, []float64{1, 0, 0}, 3, 1, 1, 0, 1, 0, tc.name, false)

			for x, want := range tc.want {
				point := image.Pt(bounds.Min.X+x, bounds.Min.Y)
				if got := dst.RGBAAt(point.X, point.Y); got != want {
					t.Errorf("pixel at (%d,%d) = %#v, want %#v", point.X, point.Y, got, want)
				}
			}
		})
	}
}
