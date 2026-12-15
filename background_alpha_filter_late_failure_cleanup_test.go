package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestFilterBackgroundAlphaSnapshotReleasedAfterLaterPrimitiveFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 90, G: 40, B: 20, A: 64})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 30, G: 80, B: 10, A: 128})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 20, G: 30, B: 90, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 70, G: 60, B: 50, A: 255})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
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
	budget := &temporarySurfaceBudget{
		background: frame,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f")
	if err == nil {
		t.Fatal("Filter with unresolved later primitive input unexpectedly succeeded")
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("late Filter failure partially changed destination")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after late Filter failure = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || len(budget.filterStack) != 0 {
		t.Fatalf("late Filter failure leaked caller state: background=%p filter=%v",
			budget.background, budget.filterStack)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("late Filter failure mutated pinned backdrop")
	}

	// Repair only the invalid second input and retry with the same budget and
	// backdrop. This proves the failed invocation released its alpha snapshot.
	filter.children[1].attrs["in2"] = "BackgroundAlpha"
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("Filter retry after late primitive failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels retained after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful retry changed caller backdrop state or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish Filter output")
	}
}
