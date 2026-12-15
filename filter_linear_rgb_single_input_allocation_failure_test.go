package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func assertSVGFilterLinearRGBPrimitiveOutputAllocationRollback(t *testing.T, primitive *svgNode, filterID string) {
	t.Helper()
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{primitive},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 43, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and the linearRGB conversion fit, but the primitive
	// output allocation must fail.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{filterID: filter}
	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, filterID)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("%s linearRGB output allocation error = %v, want ErrTemporaryPixelLimit", primitive.name, err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("%s temporary pixels after output allocation failure = %d, want baseline %d", primitive.name, got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("%s filter recursion stack after output allocation failure = %v, want empty", primitive.name, budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatalf("%s changed destination after output allocation failure", primitive.name)
	}

	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, filterID); err != nil {
		t.Fatalf("%s sRGB retry after output allocation failure = %v", primitive.name, err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("%s temporary pixels after sRGB retry = %d, want baseline %d", primitive.name, got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("%s filter recursion stack after sRGB retry = %v, want empty", primitive.name, budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatalf("%s sRGB retry produced transparent output", primitive.name)
	}
}

func TestSVGFilterColorMatrixReleasesLinearInputWhenOutputAllocationFails(t *testing.T) {
	assertSVGFilterLinearRGBPrimitiveOutputAllocationRollback(t,
		&svgNode{name: "feColorMatrix", attrs: map[string]string{"type": "saturate", "values": "0.5"}},
		"color-matrix-output")
}

func TestSVGFilterComponentTransferReleasesLinearInputWhenOutputAllocationFails(t *testing.T) {
	assertSVGFilterLinearRGBPrimitiveOutputAllocationRollback(t,
		&svgNode{name: "feComponentTransfer"},
		"component-transfer-output")
}

func TestSVGFilterConvolveMatrixReleasesLinearInputWhenOutputAllocationFails(t *testing.T) {
	assertSVGFilterLinearRGBPrimitiveOutputAllocationRollback(t,
		&svgNode{name: "feConvolveMatrix", attrs: map[string]string{
			"order": "3", "kernelMatrix": "0 0 0 0 1 0 0 0 0",
		}},
		"convolve-matrix-output")
}

func TestSVGFilterOffsetReleasesLinearInputWhenOutputAllocationFails(t *testing.T) {
	assertSVGFilterLinearRGBPrimitiveOutputAllocationRollback(t,
		&svgNode{name: "feOffset", attrs: map[string]string{"dx": "0.5", "dy": "0"}},
		"offset-output")
}
