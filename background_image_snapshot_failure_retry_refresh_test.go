package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestBackgroundImageSnapshotIsRestoredAndRefreshedAfterFilterFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2"},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "SourceGraphic", "operator": "in",
			}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "lime"}}
	ids := map[string]*svgNode{"retry-filter": filter}
	// SourceGraphic and the first primitive output each reserve four pixels;
	// the following flood allocation must exceed the remaining budget.
	baseline := maxTemporarySurfacePixels - 8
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

	// A retry in the same scope must observe the changed BackgroundImage,
	// rather than retaining any state from the failed invocation.
	backdrop.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	filter.children = filter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil, ids, useStack, make(map[string]bool), budget, "retry-filter"); err != nil {
		t.Fatalf("retry after changing backdrop: %v", err)
	}
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{G: 255, A: 255}); got != want {
		t.Fatalf("retry output = %#v, want refreshed BackgroundImage %#v", got, want)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after successful retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after retry: filter=%v feImage=%v, want empty", budget.filterStack, useStack)
	}
}
