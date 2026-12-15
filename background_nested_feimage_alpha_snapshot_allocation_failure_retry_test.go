package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestNestedFeImageBackgroundAlphaSnapshotAllocationFailureReleasesOuterAndNestedSurfacesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 17, B: 29, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feComposite",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			},
		}},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feImage",
			attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
			},
		}},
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

	// The outer feImage result and nested SourceGraphic consume eight pixels.
	// Leave room for exactly those surfaces so the nested BackgroundAlpha
	// snapshot allocation itself fails before its first primitive can run.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline, filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	originalDestination := []color.RGBA{
		{R: 3, G: 5, B: 7, A: 11}, {R: 13, G: 17, B: 19, A: 23},
		{R: 29, G: 31, B: 37, A: 41}, {R: 43, G: 47, B: 53, A: 59},
	}
	for i, pixel := range originalDestination {
		dst.SetRGBA(i%2, i/2, pixel)
	}
	before := append([]byte(nil), dst.Pix...)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested BackgroundAlpha snapshot allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("nested BackgroundAlpha allocation failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after nested snapshot allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background {
		t.Fatal("nested snapshot allocation failure changed caller background context")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after nested snapshot allocation failure: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if got := backdrop.RGBAAt(0, 0); got != (color.RGBA{R: 255, G: 17, B: 29, A: 128}) {
		t.Fatalf("caller backdrop after nested snapshot allocation failure = %#v, want original pixel", got)
	}

	// Remove the synthetic pressure and retry the unchanged nested graph.
	// All reservations created by the failed attempt must have been released.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested feImage retry after BackgroundAlpha snapshot allocation failure = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful nested retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("state after successful nested retry: background=%p filter=%v feImage=%v", budget.background, budget.filterStack, useStack)
	}
	if dst.RGBAAt(0, 0).A == 0 {
		t.Fatal("successful nested retry produced no visible output")
	}
}
