package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestFeMergeRepeatedDualBackgroundSnapshotReleasedAfterLaterFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 60, B: 30, A: 128})
	beforeBackdrop := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feMerge", attrs: map[string]string{"result": "merged-backdrop"}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "merged-backdrop", "in2": "SourceGraphic", "mode": "normal",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "blue",
	}}
	// SourceGraphic, the merge output, and one shared BackgroundAlpha snapshot\n\t// consume twelve pixels. The following feBlend output must fail.\n\tbaseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	beforeDst := append([]byte(nil), dst.Pix...)
	ids := map[string]*svgNode{"f": filter}
	apply := func() error {
		return applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
			ids, make(map[string]bool), make(map[string]bool), budget, "f")
	}

	err := apply()
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("later primitive allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, beforeDst) {
		t.Fatal("later primitive failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after later failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != frame || len(budget.filterStack) != 0 {
		t.Fatalf("later failure leaked caller state: background=%p filter=%v", budget.background, budget.filterStack)
	}
	if !bytes.Equal(backdrop.Pix, beforeBackdrop) {
		t.Fatal("later primitive failure mutated the pinned BackgroundImage")
	}

	// The failed invocation must release its cached alpha and merge output.
	// A retry with the same graph and restored capacity must rematerialize the
	// alpha from the still-current caller backdrop and publish the final result.
	budget.usedPixels = 0
	if err := apply(); err != nil {
		t.Fatalf("retry after repeated dual-background feMerge failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || len(budget.filterStack) != 0 {
		t.Fatalf("successful retry leaked caller state: background=%p filter=%v", budget.background, budget.filterStack)
	}
	if !bytes.Equal(backdrop.Pix, beforeBackdrop) {
		t.Fatal("successful retry mutated caller BackgroundImage")
	}
	if bytes.Equal(dst.Pix, beforeDst) {
		t.Fatal("successful retry did not publish output")
	}
}
