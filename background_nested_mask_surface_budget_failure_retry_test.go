package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestNestedMaskInnerSurfaceBudgetFailureReleasesOuterAndRetries(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 11, B: 19, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 23, G: 255, B: 37, A: 96})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 41, G: 53, B: 255, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 67, G: 79, B: 89, A: 224})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}

	makeMask := func(id, childMask string) *svgNode {
		attrs := map[string]string{
			"id": id, "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		}
		childAttrs := map[string]string{
			"width": "2", "height": "2", "fill": "white",
		}
		if childMask != "" {
			childAttrs["mask"] = "url(#" + childMask + ")"
		}
		return &svgNode{
			name: "mask", attrs: attrs,
			children: []*svgNode{{name: "rect", attrs: childAttrs}},
		}
	}
	innerMask := makeMask("inner-mask", "")
	outerMask := makeMask("outer-mask", "inner-mask")
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"mask": "url(#outer-mask)",
		},
	}
	ids := map[string]*svgNode{
		"inner-mask": innerMask, "outer-mask": outerMask,
	}
	// The outer Mask reserves two destination-sized surfaces. Permit one
	// additional inner-Mask surface, then force its second allocation to fail.
	baseline := maxTemporarySurfacePixels - 3*int64(bounds.Dx()*bounds.Dy())
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
		viewportWidth: 2, viewportHeight: 2,
	}
	releaseReservation, err := budget.reservePixels(baseline)
	if err != nil {
		t.Fatal(err)
	}
	dst := image.NewRGBA(bounds)
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err = renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested Mask allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("destination after inner Mask allocation failure = %#v, want transparent", got)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after inner Mask allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background {
		t.Fatal("inner Mask allocation failure changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("inner Mask allocation failure mutated caller backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after inner Mask allocation failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	// Repeat the same forced failure while the synthetic reservation remains
	// active. Each attempt must return to exactly the same budget baseline.
	for attempt := 2; attempt <= 4; attempt++ {
		dst = image.NewRGBA(bounds)
		err = renderNode(dst, target, base, identity(), nil, nil,
			ids, useStack, clipStack, budget)
		if !errors.Is(err, ErrTemporaryPixelLimit) {
			t.Fatalf("nested Mask allocation attempt %d error = %v, want ErrTemporaryPixelLimit", attempt, err)
		}
		if budget.usedPixels != baseline {
			t.Fatalf("temporary pixels after failed attempt %d = %d, want baseline %d", attempt, budget.usedPixels, baseline)
		}
		if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("scope state after failed attempt %d: mask=%v filter=%v use=%v clip=%v",
				attempt, budget.maskStack, budget.filterStack, useStack, clipStack)
		}
		if !bytes.Equal(backdrop.Pix, backdropPixels) || budget.background != background {
			t.Fatalf("failed attempt %d changed caller background state", attempt)
		}
	}

	// Release the synthetic pressure and retry the same nested graph.
	releaseReservation()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after releasing synthetic reservation = %d, want 0", budget.usedPixels)
	}
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("nested Mask retry after budget recovery = %v", err)
	}
	if budget.background != background {
		t.Fatal("successful nested Mask retry changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("successful nested Mask retry mutated caller backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Mask retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Mask retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested Mask retry produced no visible output")
	}
	successPixels := append([]byte(nil), dst.Pix...)

	// Re-render repeatedly with fresh destinations to detect retained
	// temporary surfaces or state that accumulates across successful renders.
	for attempt := 2; attempt <= 4; attempt++ {
		dst = image.NewRGBA(bounds)
		if err := renderNode(dst, target, base, identity(), nil, nil,
			ids, useStack, clipStack, budget); err != nil {
			t.Fatalf("nested Mask successful render %d = %v", attempt, err)
		}
		if !bytes.Equal(dst.Pix, successPixels) {
			t.Fatalf("nested Mask render %d differs from first successful output: got %v, want %v",
				attempt, dst.Pix, successPixels)
		}
		if budget.usedPixels != 0 {
			t.Fatalf("temporary pixels after successful render %d = %d, want 0", attempt, budget.usedPixels)
		}
		if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("scope state after successful render %d: mask=%v filter=%v use=%v clip=%v",
				attempt, budget.maskStack, budget.filterStack, useStack, clipStack)
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
			t.Fatalf("successful render %d changed caller background state", attempt)
		}
	}
}
