package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestBackgroundCaptureLayerBudgetFailureDoesNotPublishChild(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	dst := image.NewRGBA(bounds)
	budget, restore := backgroundCaptureTestBudget()

	// The backdrop snapshot fits exactly, leaving no capacity for the
	// foreground transaction surface. The child must not be rendered directly
	// into the visible destination or published to the snapshot.
	const pixels = int64(4)
	budget.usedPixels = maxTemporarySurfacePixels - pixels

	err := renderBackgroundCaptureTestNode(t, dst, budget, &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red",
		},
	})
	if err != ErrTemporaryPixelLimit {
		t.Fatalf("capture error = %v, want %v", err, ErrTemporaryPixelLimit)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("budget failure changed visible destination: %#v", got)
	}
	if budget.background.surface == nil {
		t.Fatal("expected the successfully reserved backdrop snapshot")
	}
	if got := budget.background.surface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("budget failure published child pixels: %#v", got)
	}
	if budget.backgroundCaptureOwner != nil {
		t.Fatal("budget failure leaked active capture owner")
	}
	if budget.usedPixels != maxTemporarySurfacePixels {
		t.Fatalf("used pixels after failed foreground allocation = %d, want %d", budget.usedPixels, maxTemporarySurfacePixels)
	}

	restore()
	if budget.usedPixels != maxTemporarySurfacePixels-pixels {
		t.Fatalf("scope cleanup did not release backdrop reservation: used=%d", budget.usedPixels)
	}
}
