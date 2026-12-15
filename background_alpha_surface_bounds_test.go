package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestMakeBackgroundAlphaSurfaceClipsOffsetBackdropBounds(t *testing.T) {
	backdropBounds := image.Rect(1, 2, 4, 4)
	backdrop := image.NewRGBA(backdropBounds)
	backdrop.SetRGBA(1, 2, color.RGBA{R: 220, G: 30, B: 10, A: 64})
	backdrop.SetRGBA(2, 2, color.RGBA{R: 10, G: 200, B: 30, A: 128})
	backdrop.SetRGBA(3, 3, color.RGBA{B: 240, A: 192})
	backdropBefore := append([]byte(nil), backdrop.Pix...)

	// The requested filter surface begins before the backdrop and extends
	// beyond its right edge. Only the intersection may receive alpha values.
	requestedBounds := image.Rect(-1, 1, 5, 5)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	budget := &temporarySurfaceBudget{}

	alpha, release, err := makeBackgroundAlphaSurface(budget, requestedBounds, frame)
	if err != nil {
		t.Fatalf("make offset BackgroundAlpha surface: %v", err)
	}
	released := false
	defer func() {
		if !released {
			release()
		}
	}()

	if alpha.Bounds() != requestedBounds {
		t.Fatalf("alpha bounds = %v, want %v", alpha.Bounds(), requestedBounds)
	}
	for y := requestedBounds.Min.Y; y < requestedBounds.Max.Y; y++ {
		for x := requestedBounds.Min.X; x < requestedBounds.Max.X; x++ {
			got := alpha.RGBAAt(x, y)
			want := color.RGBA{}
			if backdropBounds := backdrop.Bounds(); image.Pt(x, y).In(backdropBounds) {
				want = color.RGBA{A: backdrop.RGBAAt(x, y).A}
			}
			if got != want {
				t.Errorf("BackgroundAlpha at (%d,%d) = %#v, want %#v", x, y, got, want)
			}
		}
	}
	if budget.usedPixels != int64(requestedBounds.Dx()*requestedBounds.Dy()) {
		t.Fatalf("reserved pixels = %d, want %d", budget.usedPixels, requestedBounds.Dx()*requestedBounds.Dy())
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("BackgroundAlpha snapshot mutated the offset backdrop")
	}
	release()
	released = true
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestMakeBackgroundAlphaSurfaceWithDisjointOffsetBoundsIsTransparent(t *testing.T) {
	backdrop := image.NewRGBA(image.Rect(4, 5, 7, 8))
	backdrop.SetRGBA(4, 5, color.RGBA{R: 255, A: 255})
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	requestedBounds := image.Rect(-3, -2, -1, 0)
	budget := &temporarySurfaceBudget{}

	alpha, release, err := makeBackgroundAlphaSurface(budget, requestedBounds, frame)
	if err != nil {
		t.Fatalf("make disjoint BackgroundAlpha surface: %v", err)
	}
	released := false
	defer func() { if !released { release() } }()

	for y := requestedBounds.Min.Y; y < requestedBounds.Max.Y; y++ {
		for x := requestedBounds.Min.X; x < requestedBounds.Max.X; x++ {
			if got := alpha.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("disjoint BackgroundAlpha at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.usedPixels != int64(requestedBounds.Dx()*requestedBounds.Dy()) {
		t.Fatalf("reserved pixels = %d, want %d", budget.usedPixels, requestedBounds.Dx()*requestedBounds.Dy())
	}
	release()
	released = true
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after release = %d, want 0", budget.usedPixels)
	}
}
