package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterEmptyRegionDoesNotAllocateSourceGraphic(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"width":       "0",
			"height":      "0",
		},
	}
	target := &svgNode{
		name:  "rect",
		attrs: map[string]string{"width": "2", "height": "2"},
	}
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool), budget, "filter",
	)
	if err != nil {
		t.Fatalf("applySVGFilter() with an empty region failed: %v", err)
	}
	if budget.usedPixels != maxTemporarySurfacePixels {
		t.Fatalf("temporary pixel budget = %d, want unchanged %d", budget.usedPixels, maxTemporarySurfacePixels)
	}
}
