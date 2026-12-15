package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestFeMergeNamedResultsAndBackdropSnapshotRollbackAfterLaterAllocationFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 72, B: 24, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 90, G: 120, B: 40, A: 192})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 30, G: 80, B: 160, A: 64})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 70, G: 60, B: 50, A: 255})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in", "result": "alpha-derived",
			}},
			{name: "feMerge", attrs: map[string]string{"result": "merged-backdrop"}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "alpha-derived"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "alpha-derived", "in2": "merged-backdrop", "operator": "over",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "#2860d0"}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	// Before the final primitive's output allocation, the invocation needs:
	// SourceGraphic (4), the first composite's two conversion inputs and output
	// (12), BackgroundAlpha (4), the merge output and conversion scratch (8),
	// and the final composite's two conversion inputs (8): 36 pixels total.
	// Leave exactly that capacity so the final output allocation must fail.
	baseline := maxTemporarySurfacePixels - 36
	budget := &temporarySurfaceBudget{background: background, usedPixels: baseline, filterStack: make(map[string]bool)}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	dstBefore := append([]byte(nil), dst.Pix...)
	ids := map[string]*svgNode{"f": filter}
	apply := func() error {
		return applySVGFilter(dst, target, parent, identity(), nil, nil, ids,
			make(map[string]bool), make(map[string]bool), budget, "f")
	}

	err := apply()
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("later named-result composite allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("late allocation failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after late allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background || len(budget.filterStack) != 0 {
		t.Fatalf("late allocation failure leaked caller state: background=%p filter=%v", budget.background, budget.filterStack)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("late allocation failure mutated caller backdrop")
	}

	// Recover capacity without changing the filter graph; the same named
	// results and backdrop snapshot must be recreated successfully.
	budget.usedPixels = 0
	if err := apply(); err != nil {
		t.Fatalf("retry after late named-result allocation failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || len(budget.filterStack) != 0 || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful retry changed caller backdrop or leaked filter state")
	}
	if bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("successful retry did not publish filter output")
	}
}
