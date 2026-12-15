package svg2image

import (
	"errors"
	"image"
	"testing"
)

func TestSVGFilterDropShadowBlurScratchReleasesBeforeNextPrimitive(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feDropShadow", attrs: map[string]string{
				"dx": "0.25", "dy": "-0.25", "stdDeviation": "1",
			}},
			{name: "feOffset", attrs: map[string]string{
				"dx": "0.5", "dy": "0",
				"color-interpolation-filters": "linearRGB",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	// The first primitive temporarily needs SourceGraphic, its initial output,
	// the alpha surface promoted to the final DropShadow output, and a blur
	// scratch surface. The scratch must be released before the next primitive.
	// The second primitive then needs exactly three additional surfaces beyond
	// SourceGraphic and the retained DropShadow output. Leave only 15 pixels.
	baseline := maxTemporarySurfacePixels - 15
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	ids := map[string]*svgNode{"shadow": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("fractional linearRGB Offset error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after rejected chain = %d, want baseline %d",
			budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after rejected chain = %v, want empty", budget.filterStack)
	}

	// Removing the fractional offset avoids its extra linearRGB input surface.
	// The same budget must permit a retry after every transient and promoted
	// surface from the failed invocation has been released.
	filter.children[1].attrs["dx"] = "0"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow"); err != nil {
		t.Fatalf("integer Offset retry after budget rejection = %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after successful retry = %d, want baseline %d",
			budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after retry = %v, want empty", budget.filterStack)
	}
}
