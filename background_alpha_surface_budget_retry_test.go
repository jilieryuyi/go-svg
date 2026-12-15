package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestMakeBackgroundAlphaSurfaceBudgetFailureDoesNotLeakReservation(t *testing.T) {
	bounds := image.Rect(2, 3, 4, 5)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(2, 3, color.RGBA{R: 255, A: 96})
	backdrop.SetRGBA(3, 3, color.RGBA{G: 255, A: 160})
	backdrop.SetRGBA(2, 4, color.RGBA{B: 255, A: 224})
	backdrop.SetRGBA(3, 4, color.RGBA{R: 10, G: 20, B: 30, A: 32})
	backdropBefore := append([]byte(nil), backdrop.Pix...)

	budget := &temporarySurfaceBudget{}
	pressure, err := budget.reservePixels(maxTemporarySurfacePixels - 3)
	if err != nil {
		t.Fatalf("reserve synthetic budget pressure: %v", err)
	}

	alpha, release, err := makeBackgroundAlphaSurface(
		budget, bounds, &backgroundContext{
			mode: enableBackgroundNew, available: true, surface: backdrop,
		},
	)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("make BackgroundAlpha error = %v, want %v", err, ErrTemporaryPixelLimit)
	}
	if alpha != nil || release != nil {
		t.Fatalf("failed materialization returned alpha=%v release-nil=%t", alpha, release == nil)
	}
	if budget.usedPixels != maxTemporarySurfacePixels-3 {
		t.Fatalf("reserved pixels after failed allocation = %d, want %d", budget.usedPixels, maxTemporarySurfacePixels-3)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("failed BackgroundAlpha materialization modified its source")
	}

	pressure()
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after releasing pressure = %d, want 0", budget.usedPixels)
	}

	alpha, release, err = makeBackgroundAlphaSurface(
		budget, bounds, &backgroundContext{
			mode: enableBackgroundNew, available: true, surface: backdrop,
		},
	)
	if err != nil {
		t.Fatalf("retry BackgroundAlpha materialization after capacity recovery: %v", err)
	}
	if alpha == nil || release == nil {
		t.Fatal("successful retry returned a nil alpha surface or release function")
	}
	if budget.usedPixels != int64(bounds.Dx()*bounds.Dy()) {
		t.Fatalf("reserved pixels after retry = %d, want %d", budget.usedPixels, bounds.Dx()*bounds.Dy())
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after successful retry release = %d, want 0", budget.usedPixels)
	}
}
