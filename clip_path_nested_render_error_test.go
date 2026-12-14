package svg2image

import (
	"errors"
	"image"
	"testing"
)

func TestNestedClipPathStacksRestoreAfterDescendantRenderError(t *testing.T) {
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
			name: "foreignObject",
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

	err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("renderNode error=%v, want ErrUnsupportedElement", err)
	}
	if clipStack["outer"] || clipStack["inner"] {
		t.Fatalf("nested clip recursion state leaked after descendant error: %#v", clipStack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary surfaces leaked after descendant error: %d pixels", budget.usedPixels)
	}

	// Repair the failing definition and retry with the same recursion map and
	// budget. A leaked marker would silently bypass one of the clip paths.
	inner.children = []*svgNode{{
		name: "rect",
		attrs: map[string]string{"width": "1", "height": "1"},
	}}
	if err := renderNode(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, clipStack, budget); err != nil {
		t.Fatalf("nested clip retry after descendant error failed: %v", err)
	}
	if clipStack["outer"] || clipStack["inner"] {
		t.Fatalf("nested clip recursion state leaked after successful retry: %#v", clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested clip retry did not composite target content")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("successful retry retained %d temporary pixels", budget.usedPixels)
	}
}
