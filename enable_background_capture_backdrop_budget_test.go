package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestBackgroundSnapshotBudgetFailureDoesNotStartCapture(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	budget, restore := backgroundCaptureTestBudget()
	defer restore()
	budget.usedPixels = maxTemporarySurfacePixels

	err := renderBackgroundCaptureTestNode(t, dst, budget, &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red",
		},
	})
	if err != ErrTemporaryPixelLimit {
		t.Fatalf("capture error = %v, want %v", err, ErrTemporaryPixelLimit)
	}
	if budget.background.surface != nil {
		t.Fatal("failed backdrop allocation published a surface")
	}
	if budget.backgroundCaptureOwner != nil {
		t.Fatal("failed backdrop allocation started a capture owner")
	}
	if budget.usedPixels != maxTemporarySurfacePixels {
		t.Fatalf("failed backdrop allocation changed pixel accounting: %d", budget.usedPixels)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("failed backdrop allocation changed visible destination: %#v", got)
	}
}