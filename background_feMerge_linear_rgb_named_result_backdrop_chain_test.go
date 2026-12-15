package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestFeMergeLinearRGBNamedAlphaResultAndBackdropInputsRemainReusable(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 72, B: 24, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-derived",
			}},
			{name: "feMerge", attrs: map[string]string{
				"color-interpolation-filters": "linearRGB",
			}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "alpha-derived"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "alpha-derived"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "blue"}}
	// SourceGraphic, the named feComposite result, one lazy BackgroundAlpha
	// snapshot, the feMerge output, and its reusable linearRGB conversion
	// scratch are allocated alongside the two feComposite conversion inputs.
	// The exact seven-surface budget prevents duplicate backdrop snapshots
	// and per-node conversion scratch allocations.
	baseline := maxTemporarySurfacePixels - 28
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge with named alpha result and backdrop inputs: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after named-result backdrop merge = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("named-result backdrop merge mutated or replaced caller background")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after named-result backdrop merge = %v, want empty", budget.filterStack)
	}
	if dst.RGBAAt(0, 0).A == 0 {
		t.Fatal("named-result backdrop merge produced no output")
	}
}
