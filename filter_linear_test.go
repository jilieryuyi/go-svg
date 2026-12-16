package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

// Source: filter_linear_rgb_chained_primitive_budget_test.go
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

// Source: filter_linear_rgb_color_matrix_chain_test.go
func TestSVGFilterLinearRGBColorMatrixFeedsNamedComponentTransfer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" color-interpolation-filters="linearRGB">
			<feColorMatrix type="saturate" values="0" result="grayLinear"/>
			<feComponentTransfer in="grayLinear">
				<feFuncG type="linear" slope="0.5" intercept="0"/>
			</feComponentTransfer>
		</filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render linearRGB color-matrix/component-transfer chain: %v", err)
	}

	got := img.RGBAAt(4, 4)
	// Saturation zero maps linear-light red to its Rec.709 luminance
	// (~0.2126) in all RGB channels. Halving only green in linear light
	// then encoding to sRGB yields approximately (127, 91, 127).
	if got.R < 121 || got.R > 133 || got.G < 85 || got.G > 98 || got.B < 121 || got.B > 133 || got.A < 240 {
		t.Fatalf("linearRGB color-matrix chain pixel = %#v, want approximately (127,91,127,255)", got)
	}
}

// Source: filter_linear_rgb_color_matrix_named_chain_test.go
func TestSVGFilterLinearRGBColorMatrixNamedResultChainConvertsBetweenPrimitives(t *testing.T) {
	render := func(interpolation string) [4]uint8 {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f" color-interpolation-filters="` + interpolation + `">
				<feColorMatrix type="matrix" values="
					0.5 0 0 0 0
					0 1 0 0 0
					0 0 1 0 0
					0 0 0 1 0" result="halfRed"/>
				<feColorMatrix in="halfRed" type="matrix" values="
					0.5 0 0 0 0
					0 1 0 0 0
					0 0 1 0 0
					0 0 0 1 0"/>
			</filter></defs>
			<rect width="8" height="8" fill="#808080" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render %s color-matrix chain: %v", interpolation, err)
		}
		got := img.RGBAAt(4, 4)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	linear := render("linearRGB")
	srgb := render("sRGB")

	// The two matrix primitives each halve red. In linearRGB, #80 decodes
	// to about 0.216, so the final 0.054 encodes to about 65. In sRGB,
	// the encoded channel is halved twice, producing about 32.
	if linear[0] < 61 || linear[0] > 69 || linear[1] < 123 || linear[1] > 133 ||
		linear[2] < 123 || linear[2] > 133 || linear[3] < 240 {
		t.Fatalf("linearRGB named color-matrix chain = %v, want approximately [65 128 128 255]", linear)
	}
	if srgb[0] < 29 || srgb[0] > 35 || srgb[1] < 123 || srgb[1] > 133 ||
		srgb[2] < 123 || srgb[2] > 133 || srgb[3] < 240 {
		t.Fatalf("sRGB named color-matrix chain = %v, want approximately [32 128 128 255]", srgb)
	}
	if linear[0] <= srgb[0]+20 {
		t.Fatalf("linearRGB chain should retain a brighter encoded red channel than sRGB: linearRGB=%v sRGB=%v", linear, srgb)
	}
}

// Source: filter_linear_rgb_named_chain_test.go
func TestSVGFilterLinearRGBNamedResultChainConvertsBetweenPrimitives(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" color-interpolation-filters="linearRGB">
			<feComponentTransfer result="halfLinear">
				<feFuncR type="linear" slope="0.5" intercept="0"/>
			</feComponentTransfer>
			<feComponentTransfer in="halfLinear">
				<feFuncR type="gamma" amplitude="1" exponent="2" offset="0"/>
			</feComponentTransfer>
		</filter></defs>
		<rect width="8" height="8" fill="#808080" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render chained linearRGB component transfers: %v", err)
	}

	got := img.RGBAAt(4, 4)
	// #808080 is decoded to linear light before the first primitive.
	// Halving linear red and then squaring it produces ~0.0117 linear,
	// which encodes to ~28 sRGB. Green and blue pass through unchanged.
	if got.R < 24 || got.R > 32 || got.G < 123 || got.G > 133 || got.B < 123 || got.B > 133 || got.A < 240 {
		t.Fatalf("chained linearRGB named-result pixel = %#v, want approximately (28,128,128,255)", got)
	}
}

// Source: filter_linear_rgb_single_input_allocation_failure_test.go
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

// Source: filter_linear_rgb_single_input_scratch_budget_test.go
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
