package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestRenderNodeMaskAndClipFailuresRestoreBackgroundScopeForRetry(t *testing.T) {
	tests := []struct {
		name      string
		attribute string
		definition *svgNode
	}{
		{
			name:      "mask",
			attribute: "mask",
			definition: &svgNode{
				name: "mask",
				attrs: map[string]string{"id": "effect", "mask-type": "alpha"},
				children: []*svgNode{{
					name: "rect",
					attrs: map[string]string{"width": "10", "height": "10", "fill": "white"},
				}},
			},
		},
		{
			name:      "clip-path",
			attribute: "clip-path",
			definition: &svgNode{
				name: "clipPath",
				attrs: map[string]string{"id": "effect"},
				children: []*svgNode{{
					name: "rect",
					attrs: map[string]string{"width": "10", "height": "10"},
				}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rootValue := enableBackground{
				mode: enableBackgroundAccumulate, regionValid: true,
			}
			root := &backgroundContext{
				mode: rootValue.mode,
				value: rootValue,
			}
			target := &svgNode{
				name: "g",
				attrs: map[string]string{
					tt.attribute: "url(#effect)",
					"enable-background": "new",
				},
				children: []*svgNode{{
					name: "rect",
					attrs: map[string]string{
						"x": "1", "y": "1", "width": "4", "height": "4",
					},
				}},
			}
			base := svgStyle{
				fill: color.Black, visibility: "visible", opacity: 1,
				fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
				lineCap: "butt", lineJoin: "miter", miterLimit: 4,
			}
			dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
			baseline := maxTemporarySurfacePixels - 1
			budget := &temporarySurfaceBudget{
				background: root,
				usedPixels: baseline,
			}
			ids := map[string]*svgNode{"effect": tt.definition}

			err := renderNode(dst, target, base, identity(), nil, nil,
				ids, nil, make(map[string]bool), budget)
			if !errors.Is(err, ErrTemporaryPixelLimit) {
				t.Fatalf("renderNode() error = %v, want ErrTemporaryPixelLimit", err)
			}
			if budget.background != root {
				t.Fatal("failed effect evaluation leaked its cloned Background scope")
			}
			if budget.usedPixels != baseline {
				t.Fatalf("pixel budget after failed effect = %d, want baseline %d", budget.usedPixels, baseline)
			}

			// Retry the exact same node after restoring available capacity.
			// The previous failure must not leave a stale scope or reservation.
			budget.usedPixels = 0
			if err := renderNode(dst, target, base, identity(), nil, nil,
				ids, nil, make(map[string]bool), budget); err != nil {
				t.Fatalf("renderNode() retry after %s allocation failure = %v", tt.name, err)
			}
			if budget.background != root {
				t.Fatal("successful retry leaked its cloned Background scope")
			}
			if budget.usedPixels != 0 {
				t.Fatalf("pixel budget after successful retry = %d, want 0", budget.usedPixels)
			}
			if got := dst.RGBAAt(2, 2).A; got == 0 {
				t.Fatal("successful retry produced no visible target pixel")
			}
		})
	}
}
