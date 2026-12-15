package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestFeBlendLinearRGBRefreshesChangedBackdropAfterOutputAllocationFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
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
	// BackgroundAlpha plus both linearRGB conversion surfaces consume twelve
	// pixels. The final feBlend output allocation must fail at this baseline.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-refresh": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-refresh")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("initial linearRGB feBlend error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failed blend = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after failed blend = %v, want empty", budget.filterStack)
	}

	// Change both backdrop color and alpha before retrying in the same scope.
	// The retry must derive both BackgroundImage and BackgroundAlpha afresh.
	backdrop.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-refresh": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-refresh"); err != nil {
		t.Fatalf("linearRGB feBlend retry after backdrop mutation: %v", err)
	}
	got := dst.RGBAAt(0, 0)
	if got.A == 0 || got.G <= got.R || got.G <= got.B {
		t.Fatalf("linearRGB feBlend retry output = %#v, want visible green from refreshed backdrop", got)
	}
	if budget.usedPixels != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("state after successful retry: pixels=%d filter=%v, want zero/empty",
			budget.usedPixels, budget.filterStack)
	}
	if budget.background != background {
		t.Fatal("linearRGB feBlend retry replaced caller Background context")
	}
}
