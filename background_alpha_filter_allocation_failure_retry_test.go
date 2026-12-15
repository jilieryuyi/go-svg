package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestFilterBackgroundAlphaAllocationFailureReleasesSourceForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 80, G: 120, B: 160, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 40, G: 90, B: 130, A: 255})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 20, G: 60, B: 100, A: 64})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 10, G: 30, B: 50, A: 192})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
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
			{name: "feBlend", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "mode": "normal",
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
		usedPixels: maxTemporarySurfacePixels - int64(bounds.Dx()*bounds.Dy()),
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("BackgroundAlpha materialization error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("BackgroundAlpha allocation failure partially changed destination")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-int64(bounds.Dx()*bounds.Dy()) {
		t.Fatalf("budget after BackgroundAlpha allocation failure = %d, want original baseline %d",
			budget.usedPixels, maxTemporarySurfacePixels-int64(bounds.Dx()*bounds.Dy()))
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("BackgroundAlpha allocation failure mutated immutable backdrop")
	}
	if budget.background != frame || len(budget.filterStack) != 0 {
		t.Fatalf("BackgroundAlpha allocation failure leaked Filter/background state: background=%p filter=%v",
			budget.background, budget.filterStack)
	}

	// Restore capacity and retry the same Filter against the same backdrop.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, parent, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("BackgroundAlpha Filter retry after budget recovery: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after successful BackgroundAlpha retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("successful BackgroundAlpha retry changed caller backdrop context or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful BackgroundAlpha retry did not publish Filter output")
	}
}
