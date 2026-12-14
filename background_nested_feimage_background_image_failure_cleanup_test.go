package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestNestedFeImageBackgroundImageFailureReleasesSurfacesAndStacksForRetry(t *testing.T) {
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
				"in": "SourceGraphic", "in2": "BackgroundImage", "operator": "in",
			}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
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
				"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
			}},
		},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}

	// The outer feImage output, nested SourceGraphic, and first nested
	// primitive output consume 12 pixels. The following primitive must fail.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background:  background,
		usedPixels:  baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested BackgroundImage filter error = %v, want ErrTemporaryPixelLimit", err)
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after nested feImage failure = %#v, want transparent", x, y, got)
			}
		}
	}	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after nested BackgroundImage failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after nested failure = %v, want empty", budget.filterStack)
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after nested failure = %v, want empty", useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after nested failure = %p, want original scope %p", budget.background, background)
	}

	innerFilter.children = innerFilter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested feImage retry after BackgroundImage cleanup = %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after nested retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after nested retry: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after nested retry = %p, want original scope %p", budget.background, background)
	}
}
