package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestRepeatedBackgroundAlphaSnapshotsAreStableAndReleaseBudget(t *testing.T) {
	bounds := image.Rect(2, 3, 4, 5)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(2, 3, color.RGBA{R: 255, A: 64})
	backdrop.SetRGBA(3, 4, color.RGBA{B: 255, A: 192})
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	budget := &temporarySurfaceBudget{}

	first, releaseFirst, err := makeBackgroundAlphaSurface(budget, bounds, frame)
	if err != nil {
		t.Fatalf("first BackgroundAlpha snapshot: %v", err)
	}
	if budget.usedPixels != 4 {
		t.Fatalf("budget after first snapshot = %d, want 4", budget.usedPixels)
	}
	firstPixels := append([]byte(nil), first.Pix...)

	// The derived alpha input is an immutable snapshot, not a live view of
	// the backdrop. Mutating the source while the input is retained must not
	// change the materialized filter input.
	backdrop.SetRGBA(2, 3, color.RGBA{R: 255, A: 17})
	if got, want := first.Pix[3], byte(64); got != want {
		t.Fatalf("materialized BackgroundAlpha changed with source backdrop: got %d, want snapshot alpha %d", got, want)
	}
	backdrop.SetRGBA(2, 3, color.RGBA{R: 255, A: 64})

	releaseFirst()
	releaseFirst()
	if budget.usedPixels != 0 {
		t.Fatalf("budget after repeated first release = %d, want 0", budget.usedPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after first release = %d, want 0", budget.usedPixels)
	}

	// A second filter evaluation must materialize the same immutable backdrop
	// alpha, even after the first temporary input has been released.
	second, releaseSecond, err := makeBackgroundAlphaSurface(budget, bounds, frame)
	if err != nil {
		t.Fatalf("second BackgroundAlpha snapshot: %v", err)
	}
	defer releaseSecond()
	if got := second.Pix; len(got) != len(firstPixels) {
		t.Fatalf("second snapshot length = %d, want %d", len(got), len(firstPixels))
	} else {
		for i := range firstPixels {
			if got[i] != firstPixels[i] {
				t.Fatalf("snapshot byte %d = %d, want stable value %d", i, got[i], firstPixels[i])
			}
		}
	}
	if got := backdrop.RGBAAt(2, 3); got != (color.RGBA{R: 255, A: 64}) {
		t.Fatalf("source backdrop mutated by repeated alpha snapshots: %#v", got)
	}
	if budget.usedPixels != 4 {
		t.Fatalf("budget during second snapshot = %d, want 4", budget.usedPixels)
	}
	releaseSecond()
	if budget.usedPixels != 0 {
		t.Fatalf("budget after second release = %d, want 0", budget.usedPixels)
	}
}
