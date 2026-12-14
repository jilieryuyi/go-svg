package svg2image

import (
	"errors"
	"image"
	"testing"
)

func TestNestedClipPathStacksRestoreAfterInnerMaskBudgetFailure(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
			"clip-path": "url(#outer)",
		},
	}
	inner := &svgNode{
		name: "clipPath",
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "1", "height": "1"},
		}},
	}
	outer := &svgNode{
		name: "clipPath",
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "1", "height": "1",
				"clip-path": "url(#inner)",
			},
		}},
	}
	ids := map[string]*svgNode{"outer": outer, "inner": inner}
	clipStack := make(map[string]bool)
	budget := &temporarySurfaceBudget{}

	// The outer target layer, outer mask, and inner target layer fit. The
	// inner mask allocation is the first allocation that must exceed budget.
	releaseReservation, err := budget.reservePixels(maxTemporarySurfacePixels - 3)
	if err != nil {
		t.Fatal(err)
	}
	err = renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("renderNode error=%v, want ErrTemporaryPixelLimit", err)
	}
	if clipStack["outer"] || clipStack["inner"] {
		t.Fatalf("nested clip recursion state leaked after allocation failure: %#v", clipStack)
	}
	if budget.usedPixels != maxTemporarySurfacePixels-3 {
		t.Fatalf("temporary pixel accounting=%d after failure, want %d",
			budget.usedPixels, maxTemporarySurfacePixels-3)
	}

	releaseReservation()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel reservation was not released: %d", budget.usedPixels)
	}

	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget); err != nil {
		t.Fatalf("nested clip retry after restoring budget failed: %v", err)
	}
	if clipStack["outer"] || clipStack["inner"] {
		t.Fatalf("nested clip recursion state leaked after successful retry: %#v", clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested clip retry did not composite target content")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("successful nested clip retained %d temporary pixels", budget.usedPixels)
	}
}
