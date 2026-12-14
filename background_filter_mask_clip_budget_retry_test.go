package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestBackgroundFilterBudgetFailureUnwindsNestedMaskClipScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "1", "height": "1",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
		},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "budget-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "1", "height": "1",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "1", "height": "1", "fill": "white"},
		}},
	}
	clip := &svgNode{
		name: "clipPath",
		attrs: map[string]string{"id": "budget-clip", "clipPathUnits": "userSpaceOnUse"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "1", "height": "1"},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "1", "height": "1", "fill": "lime",
			"filter": "url(#budget-filter)",
			"mask": "url(#budget-mask)",
			"clip-path": "url(#budget-clip)",
		},
	}
	ids := map[string]*svgNode{
		"budget-filter": filter,
		"budget-mask": mask,
		"budget-clip": clip,
	}
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
		viewportWidth: 1, viewportHeight: 1,
	}
	dst := image.NewRGBA(bounds)
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	// The outer ClipPath layer and the Mask's target/content layers consume
	// three pixels. Leave no capacity for the Filter's SourceGraphic surface:
	// its allocation is the first one that must fail, while both outer scopes
	// are active.
	baseline := maxTemporarySurfacePixels - 3
	releaseReservation, err := budget.reservePixels(baseline)
	if err != nil {
		t.Fatal(err)
	}
	err = renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested Mask/ClipPath Background Filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("destination after nested Filter budget failure = %#v, want transparent (failed child must not publish partial output)", got)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after nested Filter budget failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background {
		t.Fatal("nested Filter budget failure changed the caller's Background context")
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Filter budget failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	releaseReservation()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel reservation after release = %d, want 0", budget.usedPixels)
	}
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("nested Mask/ClipPath Background Filter retry after budget recovery = %v", err)
	}
	if budget.background != background {
		t.Fatal("successful nested Filter retry changed the caller's Background context")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Filter retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Filter retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested Mask/ClipPath Filter retry produced no visible output")
	}
}
