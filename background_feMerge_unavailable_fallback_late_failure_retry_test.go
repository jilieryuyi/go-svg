package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestUnavailableBackdropFeMergeFallbackReleasedAfterLateFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"color-interpolation-filters": "sRGB",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feMerge", attrs: map[string]string{"result": "merged-fallback"}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "merged-fallback", "in2": "MissingMergeResult", "mode": "normal",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	parent := svgStyle{
		fill: color.RGBA{R: 220, G: 40, B: 10, A: 255},
		currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	// The merge output, shared transparent fallback, and final blend output
	// each need four pixels. Keep exactly that capacity for the retry.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{usedPixels: baseline}
	ids := map[string]*svgNode{"f": filter}
	apply := func() error {
		return applySVGFilter(dst, target, parent, identity(), nil, nil,
			ids, make(map[string]bool), make(map[string]bool), budget, "f")
	}

	err := apply()
	if err == nil || errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("late unresolved merge result error = %v, want unresolved-input error", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("late feMerge Filter failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after late feMerge failure = %d, want %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion stack leaked after feMerge failure: %v", budget.filterStack)
	}

	// Repair only the second primitive's input and retry with the same budget.
	filter.children[1].attrs["in2"] = "BackgroundImage"
	if err := apply(); err != nil {
		t.Fatalf("retry after feMerge fallback cleanup: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after successful feMerge retry = %d, want %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion stack leaked after feMerge retry: %v", budget.filterStack)
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful feMerge retry did not publish Filter output")
	}
}
