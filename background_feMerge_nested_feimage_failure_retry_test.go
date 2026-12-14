package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestNestedFeImageFeMergeFailureRestoresSurfacesAndStacksForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		surface:   backdrop,
	}

	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-masked",
			}},
		},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feImage", attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0",
				"width": "2", "height": "2", "result": "nested-image",
			}},
			{name: "feMerge", attrs: map[string]string{"result": "merged"}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "nested-image"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
			}},
			{name: "feUnsupported"},
		},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}
	budget := &temporarySurfaceBudget{
		background:  background,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	feImageStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, feImageStack, clipStack, budget, "outer")
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("nested feImage/feMerge filter error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after nested feImage failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested feMerge failure = %d, want 0", budget.usedPixels)
	}
	if budget.background != background {
		t.Fatal("nested feImage/feMerge failure changed the caller's Background context")
	}
	if len(budget.filterStack) != 0 || len(feImageStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("recursion state after failure: filter=%v feImage=%v clip=%v",
			budget.filterStack, feImageStack, clipStack)
	}

	// Remove only the injected failure. Reuse the same graph, references,
	// recursion maps, and budget to prove the failed evaluation left no stale state.
	outerFilter.children = outerFilter.children[:2]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, feImageStack, clipStack, budget, "outer"); err != nil {
		t.Fatalf("nested feImage/feMerge retry = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested feMerge retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background {
		t.Fatal("successful nested feImage/feMerge retry changed the caller's Background context")
	}
	if len(budget.filterStack) != 0 || len(feImageStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("recursion state after retry: filter=%v feImage=%v clip=%v",
			budget.filterStack, feImageStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatal("successful nested feImage/feMerge retry produced no visible output")
	}
}
