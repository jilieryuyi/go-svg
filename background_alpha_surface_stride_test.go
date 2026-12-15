package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestMakeBackgroundAlphaSurfaceRespectsPaddedBackdropStride(t *testing.T) {
	bounds := image.Rect(5, 7, 7, 9)
	const stride = 16 // Two pixels occupy 8 bytes; retain padding per row.
	backdrop := &image.RGBA{
		Pix:    bytes.Repeat([]byte{0xA5}, stride*bounds.Dy()),
		Stride: stride,
		Rect:   bounds,
	}
	backdrop.SetRGBA(5, 7, color.RGBA{R: 240, G: 10, B: 20, A: 32})
	backdrop.SetRGBA(6, 7, color.RGBA{R: 20, G: 240, B: 10, A: 96})
	backdrop.SetRGBA(5, 8, color.RGBA{R: 10, G: 20, B: 240, A: 160})
	backdrop.SetRGBA(6, 8, color.RGBA{R: 80, G: 90, B: 100, A: 224})
	backdropBefore := append([]byte(nil), backdrop.Pix...)

	budget := &temporarySurfaceBudget{}
	alpha, release, err := makeBackgroundAlphaSurface(
		budget, bounds, &backgroundContext{
			mode: enableBackgroundNew, available: true, surface: backdrop,
		},
	)
	if err != nil {
		t.Fatalf("make BackgroundAlpha from padded backdrop: %v", err)
	}
	released := false
	defer func() {
		if !released {
			release()
		}
	}()

	wantAlpha := []uint8{32, 96, 160, 224}
	i := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := alpha.RGBAAt(x, y); got != (color.RGBA{A: wantAlpha[i]}) {
				t.Errorf("BackgroundAlpha at (%d,%d) = %#v, want alpha %d", x, y, got, wantAlpha[i])
			}
			i++
		}
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("BackgroundAlpha materialization modified source pixels or row padding")
	}
	if budget.usedPixels != int64(bounds.Dx()*bounds.Dy()) {
		t.Fatalf("reserved pixels = %d, want %d", budget.usedPixels, bounds.Dx()*bounds.Dy())
	}
	release()
	released = true
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after release = %d, want 0", budget.usedPixels)
	}
}
