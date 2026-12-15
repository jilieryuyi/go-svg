package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestSVGFilterMergeReleasesLinearRGBScratchWhenAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feMerge",
			children: []*svgNode{{name: "feMergeNode", attrs: map[string]string{"in": "SourceGraphic"}}},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, colorRGBAForMergeBudgetSentinel())
	before := append([]byte(nil), dst.Pix...)
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"merge-budget": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "merge-budget")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feMerge scratch allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed linearRGB feMerge = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed feMerge = %v, want empty", budget.filterStack)
	}
	if !bytesEqualForMergeBudget(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB feMerge scratch allocation failure")
	}

	// sRGB reuses the same merge output without allocating a converted-input
	// scratch surface, so it must fit the exact same remaining budget.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "merge-budget"); err != nil {
		t.Fatalf("sRGB feMerge retry after scratch allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB feMerge retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after feMerge retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 || got.R < 240 {
		t.Fatalf("feMerge retry output pixel = %#v, want opaque red", got)
	}
}

func colorRGBAForMergeBudgetSentinel() color.RGBA {
	return color.RGBA{B: 91, A: 255}
}

func bytesEqualForMergeBudget(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
