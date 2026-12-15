package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestFeMergeSourceAlphaAllocationFailureReleasesEarlierBackgroundAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 80, G: 30, B: 10, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2"},
		children: []*svgNode{{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			{name: "feMergeNode", attrs: map[string]string{"in": "SourceAlpha"}},
		}}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
	// SourceGraphic, the feMerge output, and BackgroundAlpha fit. The
	// subsequent SourceAlpha lookup inside the merge-node loop must fail.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{background: frame, usedPixels: baseline, filterStack: make(map[string]bool)}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	ids := map[string]*svgNode{"f": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("feMerge SourceAlpha allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("failed feMerge filter partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after partial feMerge input failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || budget.background != frame {
		t.Fatalf("feMerge failure leaked caller state: filter=%v background=%p", budget.filterStack, budget.background)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("failed feMerge filter mutated pinned backdrop")
	}

	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("feMerge retry after partial input failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after successful feMerge retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful feMerge retry changed caller backdrop state or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful feMerge retry did not publish output")
	}
}
