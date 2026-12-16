package svg2image

import (
	"errors"
	"image"
	"testing"
)

func TestSVGFilterFailureReleasesSurfacesAndReferenceStackForRetry(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feFlood", attrs: map[string]string{"flood-color": "red", "result": "first"}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	budget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels - 4,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"f": filter}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("first applySVGFilter() error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != maxTemporarySurfacePixels-4 {
		t.Fatalf("temporary pixel budget after failed filter = %d, want restored baseline %d", got, maxTemporarySurfacePixels-4)
	}
	if budget.filterStack["f"] {
		t.Fatal("filter reference remained on recursion stack after failed render")
	}

	// Retry the same reference with a single primitive. This must not be
	// rejected as recursive, and the released surface reservation must be
	// available again.
	filter.children = filter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("retry applySVGFilter() after allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != maxTemporarySurfacePixels-4 {
		t.Fatalf("temporary pixel budget after successful retry = %d, want restored baseline %d", got, maxTemporarySurfacePixels-4)
	}
	if budget.filterStack["f"] {
		t.Fatal("filter reference remained on recursion stack after successful render")
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("retry output pixel = %#v, want opaque red", got)
	}
}

// Nested filter retry cleanup regression coverage.
func TestSVGFilterNestedFailureReleasesAllSurfacesAndStacksForRetry(t *testing.T) {
	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feFlood", attrs: map[string]string{"flood-color": "red", "result": "first"}},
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
			"width": "2", "height": "2", "filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}
	budget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels - 8,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested applySVGFilter() error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-8; got != want {
		t.Fatalf("temporary pixel budget after nested failure = %d, want baseline %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after nested failure = %v, want empty", budget.filterStack)
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after nested failure = %v, want empty", useStack)
	}

	// Make the nested filter fit the remaining budget and retry the same
	// outer reference. Both nested and outer reference stacks must be clean.
	innerFilter.children = innerFilter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested retry after allocation failure = %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-8; got != want {
		t.Fatalf("temporary pixel budget after nested retry = %d, want baseline %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after nested retry = %v, want empty", budget.filterStack)
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after nested retry = %v, want empty", useStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("nested retry output pixel = %#v, want opaque red", got)
	}
}
