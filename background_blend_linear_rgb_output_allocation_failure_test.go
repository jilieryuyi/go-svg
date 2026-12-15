package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestFeBlendBackgroundLinearRGBOutputAllocationFailureReleasesAllSurfaces(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 90, B: 30, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha", "mode": "multiply",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 7, G: 11, B: 13, A: 17})
	dstBefore := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-backdrop": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-backdrop")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB BackgroundImage/BackgroundAlpha feBlend error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after final feBlend allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if !bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("destination changed after final linearRGB feBlend allocation failure")
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) || budget.background != background {
		t.Fatal("failed linearRGB feBlend mutated or replaced caller backdrop")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after failed linearRGB feBlend = %v, want empty", budget.filterStack)
	}

	// Retry with sufficient capacity and verify that the same backdrop remains usable.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-backdrop": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-backdrop"); err != nil {
		t.Fatalf("linearRGB BackgroundImage/BackgroundAlpha feBlend retry = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful linearRGB feBlend retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful linearRGB feBlend retry changed caller backdrop state")
	}
	if bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("successful linearRGB feBlend retry did not publish output")
	}
}
