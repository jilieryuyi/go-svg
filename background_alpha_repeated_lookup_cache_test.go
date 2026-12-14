package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestBackgroundAlphaRepeatedPrimitiveLookupsShareOneMaterialization(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 240, G: 80, B: 20, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "first-alpha-mask",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "first-alpha-mask", "in2": "BackgroundAlpha",
				"operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	baseline := maxTemporarySurfacePixels - 16
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f")
	if err != nil {
		t.Fatalf("filter with repeated BackgroundAlpha lookups: %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixel budget after repeated lookups = %d, want restored baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after repeated lookups = %v, want empty", budget.filterStack)
	}
	if got, want := dst.RGBAAt(0, 0).A, uint8(128); got != want {
		t.Fatalf("repeated BackgroundAlpha result alpha = %d, want %d", got, want)
	}
}
