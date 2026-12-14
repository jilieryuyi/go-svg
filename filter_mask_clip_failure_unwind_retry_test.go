package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestFilterMaskClipFailureUnwindsAllScopesAndCanRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	rootBackground := &backgroundContext{
		mode: enableBackgroundAccumulate,
		value: enableBackground{mode: enableBackgroundAccumulate, regionValid: true},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "4", "height": "4",
		},
		children: []*svgNode{{name: "feUnsupported"}},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"mask-type": "alpha",
			"maskUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "4", "height": "4",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "4", "height": "4", "fill": "white",
			},
		}},
	}
	clip := &svgNode{
		name: "clipPath",
		attrs: map[string]string{"clipPathUnits": "userSpaceOnUse"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "4", "height": "4"},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "4", "height": "4", "fill": "red",
			"filter": "url(#filter)",
			"mask": "url(#mask)",
			"clip-path": "url(#clip)",
		},
	}
	ids := map[string]*svgNode{
		"filter": filter, "mask": mask, "clip": clip,
	}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	budget := &temporarySurfaceBudget{
		background: rootBackground,
		viewportWidth: 4,
		viewportHeight: 4,
		filterStack: make(map[string]bool),
		maskStack: make(map[string]bool),
	}
	clipStack := make(map[string]bool)
	dst := image.NewRGBA(bounds)

	err := renderNode(dst, target, base, identity(), nil, nil,
		ids, make(map[string]bool), clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("renderNode() error = %v, want ErrUnsupportedElement from nested Filter", err)
	}
	if budget.background != rootBackground {
		t.Fatal("nested Filter failure changed the caller's Background context")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Filter failure = %d, want 0", budget.usedPixels)
	}
	if len(clipStack) != 0 {
		t.Fatalf("ClipPath recursion state after failure = %v, want empty", clipStack)
	}
	if len(budget.maskStack) != 0 {
		t.Fatalf("Mask recursion state after failure = %v, want empty", budget.maskStack)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion state after failure = %v, want empty", budget.filterStack)
	}

	// Repair the failing primitive and retry with the same node, references,
	// recursion maps, and budget. Stale state from any outer effect would make
	// this render fail closed or retain temporary-surface reservations.
	filter.children[0] = &svgNode{
		name: "feFlood",
		attrs: map[string]string{"flood-color": "lime"},
	}
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, make(map[string]bool), clipStack, budget); err != nil {
		t.Fatalf("renderNode() retry after nested Filter failure = %v", err)
	}
	if budget.background != rootBackground {
		t.Fatal("successful retry changed the caller's Background context")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful retry = %d, want 0", budget.usedPixels)
	}
	if len(clipStack) != 0 || len(budget.maskStack) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("recursion state after successful retry: clip=%v mask=%v filter=%v",
			clipStack, budget.maskStack, budget.filterStack)
	}
	if got := dst.RGBAAt(1, 1); got.A == 0 {
		t.Fatal("successful retry produced no visible filtered, masked, and clipped output")
	}
}
