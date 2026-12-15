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

	for _, mode := range []string{"duplicate", "wrap", "none"} {
		t.Run(mode, func(t *testing.T) {
			ordinary := image.NewRGBA(bounds)
			preserved := image.NewRGBA(bounds)
			kernel := []float64{1, 1, 1}
			convolveMatrixRGBA(ordinary, src, kernel, 3, 1, 1, 0, 3, 0, mode, false)
			convolveMatrixRGBA(preserved, src, kernel, 3, 1, 1, 0, 3, 0, mode, true)

			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				got := preserved.RGBAAt(x, 3)
				baseline := ordinary.RGBAAt(x, 3)
				if got.R != baseline.R || got.G != baseline.G || got.B != baseline.B {
					t.Errorf("preserveAlpha changed convolved RGB at x=%d: got %#v, ordinary %#v", x, got, baseline)
				}
				if want := src.RGBAAt(x, 3).A; got.A != want {
					t.Errorf("preserveAlpha output alpha at x=%d = %d, want source alpha %d", x, got.A, want)
				}
			}
		})
	}
}
