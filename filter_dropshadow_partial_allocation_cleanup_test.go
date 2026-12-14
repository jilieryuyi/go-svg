package svg2image

import (
	"errors"
	"image"
	"testing"
)

func TestSVGFilterDropShadowReleasesSurfacesWhenBlurAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "sRGB",
		},
		children: []*svgNode{
			{name: "feDropShadow", attrs: map[string]string{
				"dx": "0", "dy": "0", "stdDeviation": "1",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red",
	}}
	budget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels - 12,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"shadow": filter}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("blurred feDropShadow error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after failed drop-shadow blur = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed drop shadow = %v, want empty", budget.filterStack)
	}

	// A zero-radius sRGB shadow does not need the extra blur or conversion
	// surfaces, so it can reuse the exact budget after the failed attempt.
	filter.children[0].attrs["stdDeviation"] = "0"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow"); err != nil {
		t.Fatalf("zero-radius feDropShadow retry = %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after drop-shadow retry = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after drop-shadow retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("drop-shadow retry output pixel = %#v, want opaque red", got)
	}
}
