package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestSampleFilterBilinearInterpolatesAgainstTransparentOutsideBounds(t *testing.T) {
	src := image.NewRGBA(image.Rect(10, 20, 12, 22))
	src.SetRGBA(10, 20, color.RGBA{R: 200, A: 255})

	tests := []struct {
		name string
		x, y float64
		want color.RGBA
	}{
		{
			name: "top-left fractional fringe",
			x:    9.5,
			y:    19.5,
			want: color.RGBA{R: 50, A: 64},
		},
		{
			name: "right edge fractional fringe",
			x:    10.5,
			y:    20.5,
			want: color.RGBA{R: 50, A: 64},
		},
		{
			name: "fully outside interpolation fringe",
			x:    8.9,
			y:    19.5,
			want: color.RGBA{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
			sampleFilterBilinear(dst, 0, 0, src, tt.x, tt.y)
			if got := dst.RGBAAt(0, 0); got != tt.want {
				t.Fatalf("sampleFilterBilinear() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestSampleFilterBilinearUsesSourceBoundsOrigin(t *testing.T) {
	src := image.NewRGBA(image.Rect(-4, 7, -2, 9))
	src.SetRGBA(-3, 8, color.RGBA{G: 180, A: 255})

	dst := image.NewRGBA(image.Rect(5, 6, 6, 7))
	sampleFilterBilinear(dst, 5, 6, src, -3, 8)

	if got := dst.RGBAAt(5, 6); got != (color.RGBA{G: 180, A: 255}) {
		t.Fatalf("sample at source's non-zero origin = %#v, want opaque green pixel", got)
	}
}

func TestSampleFilterBilinearInterpolatesPremultipliedChannels(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	// A fully transparent source pixel must contribute no hidden RGB.
	src.SetRGBA(1, 0, color.RGBA{R: 255, G: 80, B: 40, A: 0})

	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	sampleFilterBilinear(dst, 0, 0, src, 0.5, 0)

	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 128, A: 128}) {
		t.Fatalf("midpoint sample = %#v, want premultiplied red with half alpha", got)
	}
}
