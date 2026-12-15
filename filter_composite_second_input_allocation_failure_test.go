package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestSVGFilterCompositeReleasesFirstLinearInputWhenSecondAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feComposite",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic", "operator": "over",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 83, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and the first linearRGB conversion fit; the second
	// converted input allocation must fail.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"composite-second-input": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite-second-input")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feComposite second input allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed second input allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed composite = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after second linearRGB composite input allocation failure")
	}

	// Without linearRGB conversion surfaces, the same remaining budget is
	// sufficient for an sRGB retry and confirms the first scratch was released.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite-second-input"); err != nil {
		t.Fatalf("sRGB feComposite retry after second input allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB composite retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after composite retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("sRGB composite retry output pixel = %#v, want opaque red", got)
	}
}

func TestSVGFilterCompositeReleasesBothLinearInputsWhenOutputAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feComposite",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic", "operator": "over",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 79, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and both linearRGB input conversions fit; the
	// feComposite output allocation must fail and release both conversions.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"composite-output": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite-output")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feComposite output allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed composite output allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed composite output = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB composite output allocation failure")
	}

	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite-output"); err != nil {
		t.Fatalf("sRGB feComposite retry after output allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB composite output retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after composite output retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("sRGB composite output retry pixel = %#v, want opaque red", got)
	}
}
