package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestFeMergeLinearRGBScratchAllocationFailureRollsBackInputsAndOutput(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 90, G: 40, B: 20, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feMerge",
			attrs: map[string]string{"color-interpolation-filters": "linearRGB"},
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "SourceAlpha"}},
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
	// SourceGraphic, BackgroundAlpha, and the merge output each reserve four
	// pixels. The linearRGB per-node conversion scratch surface is next and
	// must fail at this limit, rolling back all three earlier allocations.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{background: frame, usedPixels: baseline, filterStack: make(map[string]bool)}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	ids := map[string]*svgNode{"f": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feMerge scratch allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("failed linearRGB feMerge partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after linearRGB scratch allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || budget.background != frame {
		t.Fatalf("linearRGB feMerge failure leaked caller state: filter=%v background=%p", budget.filterStack, budget.background)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("failed linearRGB feMerge mutated caller backdrop")
	}

	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge retry after scratch allocation failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after successful linearRGB feMerge retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful linearRGB retry changed caller backdrop state or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful linearRGB feMerge retry did not publish output")
	}
}
