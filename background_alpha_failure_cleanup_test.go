package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestBackgroundAlphaCacheReleasedAfterLaterPrimitiveAllocationFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	filter := &svgNode{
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
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	budget := &temporarySurfaceBudget{
		background: &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop},
		usedPixels: maxTemporarySurfacePixels - 12,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"f": filter}
	dst := image.NewRGBA(bounds)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("filter error = %v, want ErrTemporaryPixelLimit from the later primitive", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after failed filter = %d, want restored baseline %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed evaluation = %v, want empty", budget.filterStack)
	}

	filter.children = filter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("retry after BackgroundAlpha cache cleanup = %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after successful retry = %d, want restored baseline %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after successful retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 120 {
		t.Fatalf("retry output pixel = %#v, want red masked by half-alpha backdrop", got)
	}
}
