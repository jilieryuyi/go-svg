package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestSVGFilterLinearRGBChainedPrimitivesRollbackWhenSecondOutputAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feColorMatrix", attrs: map[string]string{
				"type": "saturate", "values": "0",
			}},
			{name: "feComponentTransfer"},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 79, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and the first primitive's output remain live for the
	// second primitive. Its converted input fits, but its output must fail.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"linear-chain": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "linear-chain")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("second linearRGB primitive output allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after chained primitive failure = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after chained primitive failure = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after second chained primitive allocation failure")
	}

	// sRGB avoids both per-primitive conversion surfaces and must complete
	// with the same remaining budget after the failed linearRGB execution.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "linear-chain"); err != nil {
		t.Fatalf("sRGB chained primitive retry = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after chained primitive retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after chained primitive retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatal("sRGB chained primitive retry produced a transparent output pixel")
	}
}
