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
