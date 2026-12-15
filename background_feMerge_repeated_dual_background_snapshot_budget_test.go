package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestFeMergeRepeatedDualBackgroundInputsReuseSingleAlphaSnapshot(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 60, B: 30, A: 128})
	before := append([]byte(nil), backdrop.Pix...)

	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feMerge",
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "white",
	}}

	// sRGB feMerge needs only its output surface and one lazily materialized
	// BackgroundAlpha snapshot. Repeated nodes must reuse that snapshot, while
	// BackgroundImage nodes borrow the original immutable backdrop.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		background: &backgroundContext{
			mode: enableBackgroundNew, available: true, surface: backdrop,
		},
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"merge": filter}, make(map[string]bool),
		make(map[string]bool), budget, "merge"); err != nil {
		t.Fatalf("apply feMerge with repeated dual Background inputs: %v", err)
	}

	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after repeated dual-background feMerge = %d, want restored baseline %d",
			budget.usedPixels, baseline)
	}
	if budget.background == nil || budget.background.surface != backdrop {
		t.Fatal("feMerge replaced the caller's Background snapshot")
	}
	if !bytes.Equal(backdrop.Pix, before) {
		t.Fatal("feMerge mutated the caller's BackgroundImage surface")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after feMerge = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("repeated dual-background feMerge produced transparent output")
	}
}
