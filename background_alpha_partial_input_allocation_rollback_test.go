package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestFilterBackgroundAlphaAllocationFailureReleasesEarlierSourceAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 80, G: 40, B: 20, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceAlpha",
				"operator": "in", "result": "source-alpha-result",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "source-alpha-result", "in2": "BackgroundAlpha",
				"operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	// SourceGraphic, SourceAlpha, and the first primitive output fit exactly.
	// BackgroundAlpha is the next allocation and must fail. The failure must
	// release every earlier invocation-owned surface, not only its own input.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("BackgroundAlpha allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("failed filter partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after partial input allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || budget.background != frame {
		t.Fatalf("filter failure leaked caller state: filter=%v background=%p", budget.filterStack, budget.background)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("failed filter mutated its pinned backdrop")
	}

	// Restore capacity and retry without changing the graph. The second
	// attempt must allocate a fresh SourceAlpha and BackgroundAlpha pair.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("filter retry after partial input allocation failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful retry changed caller backdrop state or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish filter output")
	}
}
