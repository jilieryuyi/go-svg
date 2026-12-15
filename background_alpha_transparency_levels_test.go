package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestMakeBackgroundAlphaSurfacePreservesTransparentAndOpaqueCoverage(t *testing.T) {
	bounds := image.Rect(3, 4, 6, 5)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(3, 4, color.RGBA{R: 90, G: 40, B: 20, A: 0})
	backdrop.SetRGBA(4, 4, color.RGBA{R: 80, G: 30, B: 10, A: 96})
	backdrop.SetRGBA(5, 4, color.RGBA{R: 255, G: 255, B: 255, A: 255})

	frame := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		surface:   backdrop,
	}
	budget := &temporarySurfaceBudget{}
	alpha, release, err := makeBackgroundAlphaSurface(budget, bounds, frame)
	if err != nil {
		t.Fatalf("make BackgroundAlpha surface: %v", err)
	}
	defer release()

	want := []color.RGBA{{}, {A: 96}, {A: 255}}
	for i, x := range []int{3, 4, 5} {
		if got := alpha.RGBAAt(x, 4); got != want[i] {
			t.Errorf("BackgroundAlpha pixel (%d,4) = %#v, want alpha-only %#v", x, 4, want[i])
		}
	}
	if got, wantPixels := budget.usedPixels, int64(3); got != wantPixels {
		t.Fatalf("reserved pixels = %d, want %d", got, wantPixels)
	}
}
