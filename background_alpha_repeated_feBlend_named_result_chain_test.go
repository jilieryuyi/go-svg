package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestBackgroundAlphaRepeatedFeBlendNamedResultChainUsesStableSnapshot(t *testing.T) {
	tests := []struct {
		name       string
		alpha      uint8
		modes      []string
		wantOpaque bool
	}{
		{
			name:       "semi-transparent backdrop",
			alpha:      128,
			modes:      []string{"screen", "multiply", "lighten"},
			wantOpaque: true,
		},
		{
			name:       "fully transparent backdrop",
			alpha:      0,
			modes:      []string{"normal", "darken", "screen"},
			wantOpaque: true,
		},
	}

	buildFilter := func(modes []string, useNamedAlpha bool) *svgNode {
		filter := &svgNode{name: "filter", attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "1", "height": "1",
		}}
		alphaInput := "BackgroundAlpha"
		if useNamedAlpha {
			filter.children = append(filter.children, &svgNode{name: "feOffset", attrs: map[string]string{
				"in": "BackgroundAlpha", "dx": "0", "dy": "0", "result": "alpha-snapshot",
			}})
			alphaInput = "alpha-snapshot"
		}
		previous := "SourceGraphic"
		for i, mode := range modes {
			result := ""
			if i != len(modes)-1 {
				result = []string{"blend-one", "blend-two"}[i]
			}
			attrs := map[string]string{"in": previous, "in2": alphaInput, "mode": mode}
			if result != "" {
				attrs["result"] = result
			}
			filter.children = append(filter.children, &svgNode{name: "feBlend", attrs: attrs})
			if result != "" {
				previous = result
			}
		}
		return filter
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bounds := image.Rect(0, 0, 1, 1)
			backdrop := image.NewRGBA(bounds)
			backdrop.SetRGBA(0, 0, color.RGBA{R: 220, G: 40, B: 10, A: tt.alpha})
			target := &svgNode{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "blue",
			}}

			render := func(filter *svgNode) *image.RGBA {
				t.Helper()
				budget := &temporarySurfaceBudget{
					background: &backgroundContext{
						mode: enableBackgroundNew, available: true, surface: backdrop,
					},
					usedPixels: maxTemporarySurfacePixels - 16,
					filterStack: make(map[string]bool),
				}
				dst := image.NewRGBA(bounds)
				err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
					map[string]*svgNode{"f": filter}, make(map[string]bool),
					make(map[string]bool), budget, "f")
				if err != nil {
					t.Fatalf("apply filter: %v", err)
				}
				if got := budget.usedPixels; got != maxTemporarySurfacePixels-16 {
					t.Fatalf("temporary pixel budget after filter = %d, want restored baseline %d",
						got, maxTemporarySurfacePixels-16)
				}
				if len(budget.filterStack) != 0 {
					t.Fatalf("filter recursion stack after filter = %v, want empty", budget.filterStack)
				}
				return dst
			}

			repeated := render(buildFilter(tt.modes, false))
			snapshotted := render(buildFilter(tt.modes, true))
			if !bytes.Equal(repeated.Pix, snapshotted.Pix) {
				t.Fatalf("repeated BackgroundAlpha chain = %v, named snapshot chain = %v",
					repeated.Pix, snapshotted.Pix)
			}
			if tt.wantOpaque && repeated.RGBAAt(0, 0).A == 0 {
				t.Fatal("feBlend named-result chain produced no visible output")
			}
		})
	}
}
