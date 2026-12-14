package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestMultiLevelFeImageBackgroundAlphaFailureRestoresAllScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	originalBackdropPixels := []color.RGBA{
		{R: 255, G: 11, B: 19, A: 128},
		{R: 23, G: 255, B: 37, A: 96},
		{R: 41, G: 53, B: 255, A: 192},
		{R: 67, G: 79, B: 89, A: 224},
	}
	for i, pixel := range originalBackdropPixels {
		backdrop.SetRGBA(i%2, i/2, pixel)
	}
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
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	middleFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feImage", attrs: map[string]string{
				"href": "#inner-target", "x": "0", "y": "0", "width": "2", "height": "2",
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
				"href": "#middle-target", "x": "0", "y": "0", "width": "2", "height": "2",
			}},
		},
	}
	innerTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
		},
	}
	middleTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "red", "filter": "url(#middle)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "middle": middleFilter, "inner": innerFilter,
		"middle-target": middleTarget, "inner-target": innerTarget,
	}

	// The two feImage outputs, nested SourceGraphic, BackgroundAlpha snapshot,
	// and first inner primitive output account for 20 live pixels. The next
	// inner primitive must fail without leaking any of those reservations.
	baseline := maxTemporarySurfacePixels - 20
	budget := &temporarySurfaceBudget{
		background:  background,
		usedPixels:  baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	originalPixels := []color.RGBA{
		{R: 17, G: 31, B: 47, A: 63},
		{R: 71, G: 89, B: 107, A: 127},
		{R: 131, G: 149, B: 167, A: 191},
		{R: 193, G: 211, B: 229, A: 251},
	}
	for i, pixel := range originalPixels {
		dst.SetRGBA(i%2, i/2, pixel)
	}
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("multi-level nested filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	for i, want := range originalPixels {
		if got := dst.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("destination pixel (%d,%d) after failed nested filter = %#v, want original %#v", i%2, i/2, got, want)
		}
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after multi-level failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after multi-level failure = %v, want empty", budget.filterStack)
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after multi-level failure = %v, want empty", useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after multi-level failure = %p, want original scope %p", budget.background, background)
	}
	for i, want := range originalBackdropPixels {
		if got := backdrop.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("backdrop snapshot pixel (%d,%d) after failed nested filter = %#v, want original %#v", i%2, i/2, got, want)
		}
	}

	innerFilter.children = innerFilter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("multi-level nested filter retry after cleanup = %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after multi-level retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after multi-level retry: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after multi-level retry = %p, want original scope %p", budget.background, background)
	}
	for i, want := range originalBackdropPixels {
		if got := backdrop.RGBAAt(i%2, i/2); got != want {
			t.Fatalf("backdrop snapshot pixel (%d,%d) after nested filter retry = %#v, want original %#v", i%2, i/2, got, want)
		}
	}
}
