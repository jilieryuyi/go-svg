package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestUnavailableBackgroundInputsReuseOneTransparentSurface(t *testing.T) {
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
				"operator": "over", "result": "image-first",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundAlpha", "in2": "BackgroundImage",
				"operator": "over",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	dst := image.NewRGBA(bounds)
	// Two primitive outputs plus one cached transparent fallback each need
	// four pixels. Repeated input lookups must not allocate another fallback.
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels - 12}
	ids := map[string]*svgNode{"filter": filter}

	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "filter"); err != nil {
		t.Fatalf("apply filter with repeated unavailable backdrop inputs: %v", err)
	}
	if budget.usedPixels != maxTemporarySurfacePixels-12 {
		t.Fatalf("temporary pixels after filter = %d, want baseline %d",
			budget.usedPixels, maxTemporarySurfacePixels-12)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel (%d,%d) = %#v, want transparent black", x, y, got)
			}
		}
	}
}
