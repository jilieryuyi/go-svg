package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestUnavailableBackdropFallbackReleasedAfterLateFilterFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"color-interpolation-filters": "sRGB",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha",
				"operator": "over", "result": "fallback-read",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "MissingBackdropResult", "mode": "normal",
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
	// SourceGraphic, both primitive outputs, and the shared transparent
	// fallback require sixteen pixels on retry. The first attempt fails before
	// allocating its second primitive output.
	baseline := maxTemporarySurfacePixels - 16
	budget := &temporarySurfaceBudget{usedPixels: baseline}
	ids := map[string]*svgNode{"f": filter}

	err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if err == nil || errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("late unresolved input error = %v, want unresolved-input error", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("late Filter failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after late Filter failure = %d, want %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion stack leaked after failure: %v", budget.filterStack)
	}

	// Repair only the later input and retry with the exact same budget.
	filter.children[1].attrs["in2"] = "BackgroundImage"
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("retry after unavailable-backdrop fallback cleanup: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after successful retry = %d, want %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion stack leaked after retry: %v", budget.filterStack)
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish Filter output")
	}
}
