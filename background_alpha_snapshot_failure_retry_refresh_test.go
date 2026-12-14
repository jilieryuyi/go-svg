package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestBackgroundAlphaSnapshotIsReleasedAndRefreshedAfterFilterFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 64})
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2"},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "lime"}}
	ids := map[string]*svgNode{"retry-filter": filter}
	// SourceGraphic, the BackgroundAlpha materialization, and the first
	// primitive output each reserve four pixels. The following flood must
	// fail, exercising cleanup after the snapshot has been cached.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil, ids, useStack, make(map[string]bool), budget, "retry-filter")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("first filter evaluation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failed evaluation = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after failed evaluation = %v, want empty", budget.filterStack)
	}

	// A retry in the same background scope must materialize a fresh alpha
	// surface from the changed backdrop, not retain the failed invocation's
	// cached 64-alpha snapshot.
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 192})
	filter.children = filter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil, ids, useStack, make(map[string]bool), budget, "retry-filter"); err != nil {
		t.Fatalf("retry after changing backdrop: %v", err)
	}
	if got := dst.RGBAAt(0, 0).A; got != 192 {
		t.Fatalf("retry output alpha = %d, want refreshed BackgroundAlpha 192", got)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after successful retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after retry: filter=%v feImage=%v, want empty", budget.filterStack, useStack)
	}
}
