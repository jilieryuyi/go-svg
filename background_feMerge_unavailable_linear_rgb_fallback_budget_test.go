package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestUnavailableBackdropFeMergeLinearRGBReusesOneFallbackAndScratch(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feMerge",
			attrs: map[string]string{"color-interpolation-filters": "linearRGB"},
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "white",
	}}
	dst := image.NewRGBA(bounds)
	// The invocation needs exactly one merge output, one shared transparent
	// fallback for both backdrop keywords, and one reusable linearRGB scratch
	// surface. Repeated nodes must not allocate additional fallback copies.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge with unavailable backdrop inputs: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after unavailable linearRGB merge = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion stack after merge = %v, want empty", budget.filterStack)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel (%d,%d) = %#v, want transparent black", x, y, got)
			}
		}
	}
}
