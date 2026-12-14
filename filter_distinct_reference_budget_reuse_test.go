package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestSVGFiltersWithDistinctReferencesCanReuseBudget(t *testing.T) {
	makeFilter := func(color string) *svgNode {
		return &svgNode{
			name: "filter",
			attrs: map[string]string{
				"filterUnits": "userSpaceOnUse",
				"x": "0", "y": "0", "width": "2", "height": "2",
			},
			children: []*svgNode{
				{name: "feFlood", attrs: map[string]string{"flood-color": color}},
			},
		}
	}
	ids := map[string]*svgNode{
		"first":  makeFilter("red"),
		"second": makeFilter("blue"),
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	budget := &temporarySurfaceBudget{filterStack: make(map[string]bool)}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	for _, tc := range []struct {
		ref string
		want color.RGBA
	}{
		{ref: "first", want: color.RGBA{R: 255, A: 255}},
		{ref: "second", want: color.RGBA{B: 255, A: 255}},
	} {
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
			ids, useStack, clipStack, budget, tc.ref); err != nil {
			t.Fatalf("applySVGFilter(%q) = %v", tc.ref, err)
		}
		if got := dst.RGBAAt(0, 0); got != tc.want {
			t.Fatalf("applySVGFilter(%q) pixel = %#v, want %#v", tc.ref, got, tc.want)
		}
		if budget.usedPixels != 0 {
			t.Fatalf("temporary pixel budget after %q = %d, want 0", tc.ref, budget.usedPixels)
		}
		if len(budget.filterStack) != 0 {
			t.Fatalf("filter recursion stack after %q = %v, want empty", tc.ref, budget.filterStack)
		}
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after distinct filters = %v, want empty", useStack)
	}
	if len(clipStack) != 0 {
		t.Fatalf("clip reference stack after distinct filters = %v, want empty", clipStack)
	}
}
