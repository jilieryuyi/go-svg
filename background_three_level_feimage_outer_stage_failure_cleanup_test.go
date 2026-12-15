package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestThreeLevelFeImageOuterStageFailureRestoresCompletedNestedScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	originalBackdrop := []color.RGBA{
		{R: 255, G: 13, B: 29, A: 128},
		{R: 17, G: 255, B: 31, A: 96},
		{R: 43, G: 59, B: 255, A: 192},
		{R: 71, G: 83, B: 97, A: 224},
	}
	for i, pixel := range originalBackdrop {
		backdrop.SetRGBA(i%2, i/2, pixel)
	}
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}

	innerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{
			"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
		}},
		{name: "feBlend", attrs: map[string]string{
			"in": "SourceGraphic", "in2": "BackgroundImage", "mode": "multiply",
		}},
	}}
	middleFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{{name: "feImage", attrs: map[string]string{
		"href": "#inner-target", "x": "0", "y": "0", "width": "2", "height": "2",
	}}}}
	outerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{
		{name: "feImage", attrs: map[string]string{
			"href": "#middle-target", "x": "0", "y": "0", "width": "2", "height": "2",
		}},
		{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
	}}
	innerTarget := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
	}}
	middleTarget := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red", "filter": "url(#middle)",
	}}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "middle": middleFilter, "inner": innerFilter,
		"middle-target": middleTarget, "inner-target": innerTarget,
	}

	// The complete three-level feImage chain, including both innermost backdrop
	// primitives, completes before the outer Filter's flood allocation fails.
	// Its live outputs account for 24 pixels at the failure boundary.
	baseline := maxTemporarySurfacePixels - 24
	budget := &temporarySurfaceBudget{background: background, usedPixels: baseline, filterStack: make(map[string]bool)}
	dst := image.NewRGBA(bounds)
	originalDestination := []color.RGBA{
		{R: 3, G: 5, B: 7, A: 11},
		{R: 13, G: 17, B: 19, A: 23},
		{R: 29, G: 31, B: 37, A: 41},
		{R: 43, G: 47, B: 53, A: 59},
	}
	for i, pixel := range originalDestination {
		dst.SetRGBA(i%2, i/2, pixel)
	}
	useStack := make(map[string]bool)
	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("three-level combined-background filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	for i, want := range originalDestination {
		if got := dst.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("destination pixel (%d,%d) after failure = %#v, want %#v", i%2, i/2, got, want)
		}
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after failure: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after failure = %p, want original %p", budget.background, background)
	}
	for i, want := range originalBackdrop {
		if got := backdrop.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("backdrop pixel (%d,%d) after failure = %#v, want %#v", i%2, i/2, got, want)
		}
	}

	outerFilter.children = outerFilter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("three-level combined-background retry = %v", err)
	}
	if budget.usedPixels != baseline || len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("state after retry: pixels=%d filter=%v feImage=%v", budget.usedPixels, budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after retry = %p, want original %p", budget.background, background)
	}
	for i, want := range originalBackdrop {
		if got := backdrop.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("backdrop pixel (%d,%d) after retry = %#v, want %#v", i%2, i/2, got, want)
		}
	}
}
