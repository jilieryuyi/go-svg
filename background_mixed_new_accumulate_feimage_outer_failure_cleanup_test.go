package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestMixedNewAccumulateScopesRestoreAfterNestedFeImageOuterFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	originalBackdrop := []color.RGBA{
		{R: 255, G: 13, B: 29, A: 128}, {R: 17, G: 255, B: 31, A: 96},
		{R: 43, G: 59, B: 255, A: 192}, {R: 71, G: 83, B: 97, A: 224},
	}
	for i, pixel := range originalBackdrop {
		backdrop.SetRGBA(i%2, i/2, pixel)
	}
	root := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}

	innerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in"}},
		{name: "feBlend", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundImage", "mode": "multiply"}},
	}}
	middleFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{{name: "feImage", attrs: map[string]string{
		"href": "#inner-target", "x": "0", "y": "0", "width": "2", "height": "2",
	}}}}
	outerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{
		{name: "feImage", attrs: map[string]string{"href": "#middle-target", "x": "0", "y": "0", "width": "2", "height": "2"}},
		{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
	}}
	innerTarget := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)"}}
	middleTarget := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red", "filter": "url(#middle)"}}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "middle": middleFilter, "inner": innerFilter,
		"middle-target": middleTarget, "inner-target": innerTarget,
	}

	// Reserve room for the nested feImage chain to finish and force failure
	// only when the outer Filter reaches its final feFlood allocation.
	baseline := maxTemporarySurfacePixels - 24
	budget := &temporarySurfaceBudget{background: root, usedPixels: baseline, filterStack: make(map[string]bool)}
	restoreAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	accumulate := budget.background
	restoreNew := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	nestedNew := budget.background
	restoreInnerAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	innerAccumulate := budget.background
	if innerAccumulate == nil || innerAccumulate.parent != nestedNew ||
		nestedNew == nil || nestedNew.parent != accumulate ||
		accumulate == nil || accumulate.parent != root {
		t.Fatal("mixed new/accumulate fixture did not establish the expected parent chain")
	}

	dst := image.NewRGBA(bounds)
	originalDestination := []color.RGBA{{R: 3, G: 5, B: 7, A: 11}, {R: 13, G: 17, B: 19, A: 23},
		{R: 29, G: 31, B: 37, A: 41}, {R: 43, G: 47, B: 53, A: 59}}
	for i, pixel := range originalDestination {
		dst.SetRGBA(i%2, i/2, pixel)
	}
	useStack := make(map[string]bool)
	apply := func() error {
		return applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
			ids, useStack, make(map[string]bool), budget, "outer")
	}
	err := apply()
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("outer-stage failure = %v, want ErrTemporaryPixelLimit", err)
	}
	for i, want := range originalDestination {
		if got := dst.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("destination pixel (%d,%d) after failure = %#v, want %#v", i%2, i/2, got, want)
		}
	}
	if budget.background != innerAccumulate {
		t.Fatal("nested feImage failure did not restore the caller's innermost accumulate frame")
	}
	if budget.usedPixels != baseline || len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("failure cleanup: reserved=%d filter=%v feImage=%v", budget.usedPixels, budget.filterStack, useStack)
	}
	for i, want := range originalBackdrop {
		if got := backdrop.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("root backdrop pixel (%d,%d) after failure = %#v, want %#v", i%2, i/2, got, want)
		}
	}

	// Remove the outer failure and retry while the same mixed scope chain is
	// active; then unwind each caller-owned frame and verify exact restoration.
	outerFilter.children = outerFilter.children[:1]
	if err := apply(); err != nil {
		t.Fatalf("retry with mixed scopes active: %v", err)
	}
	if budget.background != innerAccumulate || budget.usedPixels != baseline ||
		len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("retry state: background=%p want=%p reserved=%d filter=%v feImage=%v",
			budget.background, innerAccumulate, budget.usedPixels, budget.filterStack, useStack)
	}

	restoreInnerAccumulate()
	if budget.background != nestedNew {
		t.Fatal("popping inner accumulate did not restore nested new")
	}
	restoreNew()
	if budget.background != accumulate {
		t.Fatal("popping nested new did not restore outer accumulate")
	}
	restoreAccumulate()
	if budget.background != root {
		t.Fatal("popping outer accumulate did not restore root Background")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("scope unwind changed caller-owned temporary baseline: got %d want %d", budget.usedPixels, baseline)
	}
}
