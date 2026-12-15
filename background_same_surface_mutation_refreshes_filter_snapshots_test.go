package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestFilterRefreshesBothBackgroundInputsAfterInPlaceSurfaceMutation(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 220, G: 30, B: 20, A: 64})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-gated",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "alpha-gated", "in2": "BackgroundImage", "mode": "screen",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "#4080c0",
	}}
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"same-surface-filter": filter}
	render := func() *image.RGBA {
		t.Helper()
		dst := image.NewRGBA(bounds)
		if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
			ids, make(map[string]bool), make(map[string]bool), budget, "same-surface-filter"); err != nil {
			t.Fatalf("apply Filter against current in-place Background surface: %v", err)
		}
		return dst
	}

	first := render()
	firstPixels := append([]byte(nil), first.Pix...)
	firstBackdropPixels := append([]byte(nil), backdrop.Pix...)

	// Keep both the backgroundContext and its surface pointer stable while
	// changing the pixels. A later Filter invocation must create a fresh
	// BackgroundAlpha snapshot and read the current BackgroundImage pixels.
	backdrop.SetRGBA(0, 0, color.RGBA{R: 20, G: 210, B: 70, A: 224})
	if bytes.Equal(firstBackdropPixels, backdrop.Pix) {
		t.Fatal("test setup did not mutate the backdrop pixels")
	}
	second := render()
	if bytes.Equal(firstPixels, second.Pix) {
		t.Fatalf("second Filter invocation reused stale BackgroundAlpha/BackgroundImage data: first=%v second=%v",
			firstPixels, second.Pix)
	}
	if budget.background != background || background.surface != backdrop {
		t.Fatal("Filter invocation replaced the caller's Background context or surface")
	}
	if !bytes.Equal(backdrop.Pix, []byte{
		20, 210, 70, 224, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
	}) {
		t.Fatalf("Filter invocation mutated the caller's in-place Background surface: %v", backdrop.Pix)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after repeated Filter invocations = %d, want 0", budget.usedPixels)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after repeated invocations = %v, want empty", budget.filterStack)
	}
	if second.RGBAAt(0, 0).A == 0 {
		t.Fatal("second Filter invocation produced transparent output")
	}
}
