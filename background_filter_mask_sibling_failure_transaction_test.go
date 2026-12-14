package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestBackgroundFilterMaskFailurePreservesCompletedSiblingForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	parent := &backgroundContext{
		mode: enableBackgroundNew,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
	}
	budget := &temporarySurfaceBudget{
		background: parent,
		viewportWidth: 3,
		viewportHeight: 2,
		filterStack: make(map[string]bool),
		maskStack: make(map[string]bool),
	}
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	first := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "1", "height": "1", "fill": "red",
	}}
	if err := renderNodeWithBackgroundCapture(image.NewRGBA(bounds), first, base,
		identity(), nil, nil, nil, make(map[string]bool), make(map[string]bool), budget); err == nil {
		t.Fatal("rendering the first sibling into a detached destination unexpectedly succeeded")
	}
	// Use the same destination for both siblings so the completed first
	// contribution is observable and must survive a later effect failure.
	dst := image.NewRGBA(bounds)
	if err := renderNodeWithBackgroundCapture(dst, first, base, identity(),
		nil, nil, nil, make(map[string]bool), make(map[string]bool), budget); err != nil {
		t.Fatalf("render first completed sibling: %v", err)
	}
	firstVisible := append([]byte(nil), dst.Pix...)
	if parent.surface == nil {
		t.Fatal("first sibling did not publish a Background surface")
	}
	firstBackdrop := append([]byte(nil), parent.surface.Pix...)

	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "3", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in",
			}},
			{name: "feUnsupported"},
		},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "transaction-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "3", "height": "2",
		},
		children: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "3", "height": "2", "fill": "white",
		}}},
	}
	clip := &svgNode{
		name: "clipPath",
		attrs: map[string]string{"id": "transaction-clip", "clipPathUnits": "userSpaceOnUse"},
		children: []*svgNode{{name: "rect", attrs: map[string]string{
			"x": "1", "width": "2", "height": "2",
		}}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "1", "width": "2", "height": "2", "fill": "lime",
		"filter": "url(#transaction-filter)",
		"mask": "url(#transaction-mask)",
		"clip-path": "url(#transaction-clip)",
	}}
	ids := map[string]*svgNode{
		"transaction-filter": filter,
		"transaction-mask": mask,
		"transaction-clip": clip,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err := renderNodeWithBackgroundCapture(dst, target, base, identity(),
		nil, nil, ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("second sibling Filter/Mask failure = %v, want ErrUnsupportedElement", err)
	}
	if !bytes.Equal(dst.Pix, firstVisible) {
		t.Fatal("failed Filter/Mask sibling changed the already-published visible sibling")
	}
	if !bytes.Equal(parent.surface.Pix, firstBackdrop) {
		t.Fatal("failed Filter/Mask sibling changed the completed Background snapshot")
	}
	if budget.background != parent {
		t.Fatal("failed Filter/Mask sibling changed the active Background frame")
	}
	if budget.usedPixels != bounds.Dx()*bounds.Dy() {
		t.Fatalf("temporary pixels after failed sibling = %d, want retained Background surface %d",
			budget.usedPixels, bounds.Dx()*bounds.Dy())
	}
	if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("effect/reference stacks after failure: filter=%v mask=%v use=%v clip=%v",
			budget.filterStack, budget.maskStack, useStack, clipStack)
	}

	filter.children = filter.children[:1]
	if err := renderNodeWithBackgroundCapture(dst, target, base, identity(),
		nil, nil, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("retry Filter/Mask sibling after repairing primitive: %v", err)
	}
	if budget.background != parent {
		t.Fatal("successful Filter/Mask retry changed the active Background frame")
	}
	if budget.usedPixels != bounds.Dx()*bounds.Dy() {
		t.Fatalf("temporary pixels after successful retry = %d, want retained Background surface %d",
			budget.usedPixels, bounds.Dx()*bounds.Dy())
	}
	if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("effect/reference stacks after retry: filter=%v mask=%v use=%v clip=%v",
			budget.filterStack, budget.maskStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(1, 0); got.A == 0 {
		t.Fatal("successful Filter/Mask retry did not publish visible output")
	}
	if !bytes.Equal(parent.surface.Pix, firstBackdrop) {
		t.Fatal("retry unexpectedly mutated the immutable Background input snapshot")
	}
	parent.release()
	parent.release = nil
	parent.surface = nil
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after final Background cleanup = %d, want 0", budget.usedPixels)
	}
}
