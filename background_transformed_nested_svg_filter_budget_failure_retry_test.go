package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestTransformedNestedSVGBackgroundAlphaAllocationFailureRollsBackAndRetries(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 17, B: 29, A: 128})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 31, G: 255, B: 43, A: 192})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "4", "height": "4"},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
		},
	}
	nested := &svgNode{
		name: "svg",
		attrs: map[string]string{
			"x": "0", "y": "0", "width": "4", "height": "4",
			"transform": "translate(1 0) rotate(90 2 2)",
			"overflow": "hidden", "filter": "url(#nested-filter)",
		},
		children: []*svgNode{
			{name: "rect", attrs: map[string]string{
				"x": "0", "y": "0", "width": "4", "height": "4", "fill": "lime",
			}},
		},
	}
	ids := map[string]*svgNode{"nested-filter": filter}
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
		viewportWidth: 4, viewportHeight: 4,
	}
	// SourceGraphic and BackgroundAlpha each need one full-canvas surface.
	// Leave room for exactly those two allocations, then fail the primitive
	// output allocation while the transformed nested viewport is active.
	baseline := maxTemporarySurfacePixels - 2*int64(bounds.Dx()*bounds.Dy())
	releasePressure, err := budget.reservePixels(baseline)
	if err != nil {
		t.Fatal(err)
	}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 7, G: 11, B: 13, A: 17})
	dst.SetRGBA(3, 3, color.RGBA{R: 19, G: 23, B: 29, A: 31})
	before := append([]byte(nil), dst.Pix...)
	useStack, clipStack := make(map[string]bool), make(map[string]bool)

	render := func() error {
		return applySVGFilter(dst, nested, base, identity(), nil, nil, ids,
			useStack, clipStack, budget, "nested-filter")
	}
	for attempt := 1; attempt <= 3; attempt++ {
		err = render()
		if !errors.Is(err, ErrTemporaryPixelLimit) {
			t.Fatalf("transformed nested Filter allocation attempt %d error = %v, want ErrTemporaryPixelLimit", attempt, err)
		}
		if !bytes.Equal(dst.Pix, before) {
			t.Fatalf("failed transformed nested Filter attempt %d partially changed destination: got %v, want %v", attempt, dst.Pix, before)
		}
		if budget.usedPixels != baseline {
			t.Fatalf("temporary pixels after failed attempt %d = %d, want baseline %d", attempt, budget.usedPixels, baseline)
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
			t.Fatalf("failed attempt %d changed caller Background context or backdrop", attempt)
		}
		if len(budget.filterStack) != 0 || len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("scope state after failed attempt %d: filter=%v use=%v clip=%v",
				attempt, budget.filterStack, useStack, clipStack)
		}
	}

	releasePressure()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after releasing synthetic pressure = %d, want 0", budget.usedPixels)
	}
	if err := render(); err != nil {
		t.Fatalf("transformed nested Filter retry after budget recovery = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("successful retry changed caller Background context or backdrop")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after successful retry: filter=%v use=%v clip=%v",
			budget.filterStack, useStack, clipStack)
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful transformed nested Filter retry did not publish output")
	}
}
