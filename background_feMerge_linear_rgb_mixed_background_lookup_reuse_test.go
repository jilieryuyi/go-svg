package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestFeMergeLinearRGBAlternatingBackgroundInputsReuseSnapshotsAndScratch(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 160, G: 48, B: 24, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feMerge",
			attrs: map[string]string{"color-interpolation-filters": "linearRGB"},
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "white"}}
	// Only the merge output, one lazily materialized BackgroundAlpha snapshot,
	// and one reusable linearRGB conversion scratch surface are required.
	// Repeated BackgroundAlpha nodes must share the snapshot; BackgroundImage
	// nodes borrow the immutable backdrop and must not allocate copies.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge with alternating BackgroundImage/BackgroundAlpha inputs: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after mixed backdrop merge = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("mixed backdrop merge mutated or replaced caller backdrop state")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after mixed backdrop merge = %v, want empty", budget.filterStack)
	}
	if dst.RGBAAt(0, 0).A == 0 {
		t.Fatal("mixed backdrop merge produced no output")
	}
}
