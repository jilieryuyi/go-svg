package svg2image

import (
	"errors"
	"image"
	"testing"
)

func TestClipPathStackRestoredWhenMaskSurfaceAllocationFails(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width":     "1",
			"height":    "1",
			"fill":      "red",
			"clip-path": "url(#clip)",
		},
	}
	clip := &svgNode{
		name: "clipPath",
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width":  "1",
				"height": "1",
			},
		}},
	}
	ids := map[string]*svgNode{"clip": clip}
	clipStack := make(map[string]bool)
	budget := &temporarySurfaceBudget{}

	// Leave room for exactly the target layer. The clip mask allocation must
	// fail after clipStack has been entered.
	releaseReservation, err := budget.reservePixels(maxTemporarySurfacePixels - 1)
	if err != nil {
		t.Fatal(err)
	}
	err = renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("renderNode error=%v, want ErrTemporaryPixelLimit", err)
	}
	if clipStack["clip"] {
		t.Fatal("clipPath recursion state remained set after mask allocation failure")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-1 {
		t.Fatalf("temporary pixel accounting=%d after failed render, want %d",
			budget.usedPixels, maxTemporarySurfacePixels-1)
	}

	releaseReservation()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel reservation was not released: %d", budget.usedPixels)
	}

	// The same target and clip definition must be renderable after the budget
	// becomes available again; a stale recursion marker would skip clipping.
	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget); err != nil {
		t.Fatalf("retry after restoring temporary-surface budget failed: %v", err)
	}
	if clipStack["clip"] {
		t.Fatal("clipPath recursion state remained set after successful retry")
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful retry did not composite clipped target content")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("successful retry retained %d temporary pixels", budget.usedPixels)
	}
}
