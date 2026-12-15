package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestSVGFilterLinearRGBSingleInputScratchRollsBackOnOutputAllocationFailure(t *testing.T) {
	tests := []struct {
		name      string
		primitive *svgNode
	}{
		{
			name: "feColorMatrix",
			primitive: &svgNode{name: "feColorMatrix", attrs: map[string]string{
				"type": "saturate", "values": "0",
			}},
		},
		{
			name: "feComponentTransfer",
			primitive: &svgNode{name: "feComponentTransfer"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter := &svgNode{
				name: "filter",
				attrs: map[string]string{
					"filterUnits": "userSpaceOnUse",
					"x": "0", "y": "0", "width": "2", "height": "2",
					"color-interpolation-filters": "linearRGB",
				},
				children: []*svgNode{tt.primitive},
			}
			target := &svgNode{name: "rect", attrs: map[string]string{
				"width": "2", "height": "2", "fill": "red",
			}}
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			dst.SetRGBA(0, 0, color.RGBA{B: 73, A: 255})
			before := append([]byte(nil), dst.Pix...)
			baseline := maxTemporarySurfacePixels - 12
			budget := &temporarySurfaceBudget{
				usedPixels: baseline,
				filterStack: make(map[string]bool),
			}
			ids := map[string]*svgNode{"single-input": filter}

			err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
				ids, make(map[string]bool), make(map[string]bool), budget, "single-input")
			if !errors.Is(err, ErrTemporaryPixelLimit) {
				t.Fatalf("linearRGB primitive output allocation error = %v, want ErrTemporaryPixelLimit", err)
			}
			if got := budget.usedPixels; got != baseline {
				t.Fatalf("temporary pixels after failed linearRGB primitive = %d, want baseline %d", got, baseline)
			}
			if len(budget.filterStack) != 0 {
				t.Fatalf("filter recursion stack after failed primitive = %v, want empty", budget.filterStack)
			}
			if !bytes.Equal(dst.Pix, before) {
				t.Fatal("destination changed after linearRGB primitive allocation failure")
			}

			filter.attrs["color-interpolation-filters"] = "sRGB"
			if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
				ids, make(map[string]bool), make(map[string]bool), budget, "single-input"); err != nil {
				t.Fatalf("sRGB retry after linearRGB scratch allocation failure = %v", err)
			}
			if got := budget.usedPixels; got != baseline {
				t.Fatalf("temporary pixels after sRGB retry = %d, want baseline %d", got, baseline)
			}
			if len(budget.filterStack) != 0 {
				t.Fatalf("filter recursion stack after retry = %v, want empty", budget.filterStack)
			}
			if got := dst.RGBAAt(0, 0); got.A == 0 {
				t.Fatal("sRGB retry produced a transparent output pixel")
			}
		})
	}
}
