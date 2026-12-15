package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterDropShadowOneAxisBlurFitsWithoutScratchSurface(t *testing.T) {
	for _, tc := range []struct {
		name, deviation string
	}{
		{name: "horizontal", deviation: "1 0"},
		{name: "vertical", deviation: "0 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			filter := &svgNode{
				name: "filter",
				attrs: map[string]string{
					"filterUnits": "userSpaceOnUse",
					"x": "0", "y": "0", "width": "2", "height": "2",
				},
				children: []*svgNode{
					{name: "feDropShadow", attrs: map[string]string{
						"dx": "0.25", "dy": "-0.25", "stdDeviation": tc.deviation,
						"color-interpolation-filters": "sRGB",
					}},
				},
			}
			target := &svgNode{name: "rect", attrs: map[string]string{
				"width": "2", "height": "2", "fill": "red",
			}}

			// A one-axis blur writes directly into the primitive output. Only
			// SourceGraphic, the initial output, and the alpha surface are live
			// at peak; unlike a two-axis blur, it must not allocate scratch.
			baseline := maxTemporarySurfacePixels - 12
			budget := &temporarySurfaceBudget{
				usedPixels: baseline,
				filterStack: make(map[string]bool),
			}
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			ref := "one-axis-shadow-" + tc.name
			if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
				map[string]*svgNode{ref: filter}, make(map[string]bool),
				make(map[string]bool), budget, ref); err != nil {
				t.Fatalf("one-axis feDropShadow at exact surface budget: %v", err)
			}
			if got := budget.usedPixels; got != baseline {
				t.Fatalf("temporary pixels after one-axis blur = %d, want baseline %d", got, baseline)
			}
			if len(budget.filterStack) != 0 {
				t.Fatalf("filter recursion stack after one-axis blur = %v, want empty", budget.filterStack)
			}
			if got := dst.RGBAAt(0, 0); got.A == 0 {
				t.Fatal("one-axis DropShadow produced a transparent output for an opaque source")
			}
		})
	}
}
