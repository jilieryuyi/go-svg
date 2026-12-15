package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestBackgroundImageRepeatedPrimitiveLookupsReuseImmutableBackdrop(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 100, G: 20, B: 40, A: 128})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "sRGB",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "SourceGraphic",
				"operator": "in", "result": "first-image-read",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "first-image-read", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-gated-image",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "alpha-gated-image",
				"operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "white",
	}}

	// SourceGraphic, one derived BackgroundAlpha materialization, and three
	// primitive outputs account for exactly twenty pixels. BackgroundImage
	// reads borrow the active immutable backdrop and must not allocate copies.
	baseline := maxTemporarySurfacePixels - 20
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"repeated-image": filter}, make(map[string]bool),
		make(map[string]bool), budget, "repeated-image"); err != nil {
		t.Fatalf("filter with repeated BackgroundImage reads around BackgroundAlpha: %v", err)
	}
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{R: 25, G: 5, B: 10, A: 32}); got != want {
		t.Fatalf("repeated BackgroundImage output = %#v, want %#v", got, want)
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) || budget.background != background {
		t.Fatal("repeated BackgroundImage lookups mutated or replaced the caller backdrop")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after repeated BackgroundImage lookups = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after repeated BackgroundImage lookups = %v, want empty", budget.filterStack)
	}
}
