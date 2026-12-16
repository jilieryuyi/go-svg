package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
)

// --- Consolidated from background_blend_default_linear_rgb_modes_test.go ---
func TestFeBlendBackdropInputsDefaultToLinearRGBForEveryMode(t *testing.T) {
	modes := []string{"normal", "multiply", "screen", "darken", "lighten"}
	render := func(t *testing.T, mode, filterAttrs string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="backdrop-mode" ` + filterAttrs + `>
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="` + mode + `"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#backdrop-mode)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render backdrop feBlend mode %q with filter attributes %q: %v", mode, filterAttrs, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			defaultOutput := render(t, mode, "")
			explicitLinear := render(t, mode, `color-interpolation-filters="linearRGB"`)
			explicitSRGB := render(t, mode, `color-interpolation-filters="sRGB"`)
			if defaultOutput != explicitLinear {
				t.Fatalf("default %s backdrop feBlend output = %v, explicit linearRGB = %v; default must be linearRGB", mode, defaultOutput, explicitLinear)
			}
			if defaultOutput == explicitSRGB {
				t.Fatalf("default %s backdrop feBlend output unexpectedly matches sRGB: %v; fixture must distinguish interpolation spaces", mode, defaultOutput)
			}
		})
	}
}

// --- Consolidated from background_blend_default_linear_rgb_test.go ---
func TestFeBlendBackgroundInputsDefaultToLinearRGB(t *testing.T) {
	render := func(t *testing.T, filterAttrs string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="default-backdrop" ` + filterAttrs + `>
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="multiply"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#default-backdrop)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render backdrop feBlend with filter attributes %q: %v", filterAttrs, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	defaultOutput := render(t, "")
	explicitLinear := render(t, `color-interpolation-filters="linearRGB"`)
	explicitSRGB := render(t, `color-interpolation-filters="sRGB"`)
	if defaultOutput != explicitLinear {
		t.Fatalf("default backdrop feBlend output = %v, explicit linearRGB = %v; default must be linearRGB", defaultOutput, explicitLinear)
	}
	if defaultOutput == explicitSRGB {
		t.Fatalf("default backdrop feBlend output unexpectedly matches sRGB: %v", defaultOutput)
	}
}

// --- Consolidated from background_blend_dual_input_order_test.go ---
func TestFeBlendPreservesBackgroundImageAndAlphaInputOrder(t *testing.T) {
	render := func(t *testing.T, first, second string) (uint8, uint8, uint8, uint8) {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="blend-backdrop">
					<feBlend in="` + first + `" in2="` + second + `" mode="normal"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="blue" filter="url(#blend-backdrop)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feBlend inputs %s then %s: %v", first, second, err)
		}
		got := dst.RGBAAt(0, 0)
		return got.R, got.G, got.B, got.A
	}

	imageOverAlpha := render(t, "BackgroundImage", "BackgroundAlpha")
	alphaOverImage := render(t, "BackgroundAlpha", "BackgroundImage")

	if imageOverAlpha == alphaOverImage {
		t.Fatalf("reversing BackgroundImage/BackgroundAlpha feBlend inputs produced identical pixels: %#v", imageOverAlpha)
	}
	if imageOverAlpha[0] <= alphaOverImage[0] {
		t.Fatalf("input order did not preserve BackgroundImage contribution: image-first=%#v alpha-first=%#v",
			imageOverAlpha, alphaOverImage)
	}
	if imageOverAlpha[3] == 0 || alphaOverImage[3] == 0 {
		t.Fatalf("feBlend produced transparent output for backdrop inputs: image-first=%#v alpha-first=%#v",
			imageOverAlpha, alphaOverImage)
	}
}

// --- Consolidated from background_blend_linear_rgb_named_result_chain_test.go ---
func TestFeBlendLinearRGBNamedBackdropResultCanFeedAnotherBlend(t *testing.T) {
	render := func(t *testing.T, colorSpace string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="linear-backdrop-chain" color-interpolation-filters="` + colorSpace + `">
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="screen" result="first-backdrop"/>
					<feBlend in="first-backdrop" in2="BackgroundAlpha" mode="multiply"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#linear-backdrop-chain)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render chained backdrop feBlend with %s: %v", colorSpace, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	srgb := render(t, "sRGB")
	linear := render(t, "linearRGB")
	if srgb[3] == 0 || linear[3] == 0 {
		t.Fatalf("chained backdrop output unexpectedly transparent: sRGB=%v linearRGB=%v", srgb, linear)
	}
	if srgb == linear {
		t.Fatalf("linearRGB was not applied across named-result feBlend chain: both outputs=%v", srgb)
	}
	if linear[0] == 0 && linear[1] == 0 && linear[2] == 0 {
		t.Fatalf("linearRGB named-result chain produced black output: %v", linear)
	}
}

// --- Consolidated from background_blend_linear_rgb_output_allocation_failure_test.go ---
func TestFeBlendBackgroundLinearRGBOutputAllocationFailureReleasesAllSurfaces(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 90, B: 30, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha", "mode": "multiply",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 7, G: 11, B: 13, A: 17})
	dstBefore := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-backdrop": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-backdrop")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB BackgroundImage/BackgroundAlpha feBlend error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after final feBlend allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if !bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("destination changed after final linearRGB feBlend allocation failure")
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) || budget.background != background {
		t.Fatal("failed linearRGB feBlend mutated or replaced caller backdrop")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after failed linearRGB feBlend = %v, want empty", budget.filterStack)
	}

	// Retry with sufficient capacity and verify that the same backdrop remains usable.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-backdrop": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-backdrop"); err != nil {
		t.Fatalf("linearRGB BackgroundImage/BackgroundAlpha feBlend retry = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful linearRGB feBlend retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful linearRGB feBlend retry changed caller backdrop state")
	}
	if bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("successful linearRGB feBlend retry did not publish output")
	}
}

// --- Consolidated from background_blend_linear_rgb_refresh_after_failure_test.go ---
func TestFeBlendLinearRGBRefreshesChangedBackdropAfterOutputAllocationFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha", "mode": "multiply",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	// BackgroundAlpha plus both linearRGB conversion surfaces consume twelve
	// pixels. The final feBlend output allocation must fail at this baseline.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-refresh": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-refresh")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("initial linearRGB feBlend error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failed blend = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after failed blend = %v, want empty", budget.filterStack)
	}

	// Change both backdrop color and alpha before retrying in the same scope.
	// The retry must derive both BackgroundImage and BackgroundAlpha afresh.
	backdrop.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-refresh": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-refresh"); err != nil {
		t.Fatalf("linearRGB feBlend retry after backdrop mutation: %v", err)
	}
	got := dst.RGBAAt(0, 0)
	if got.A == 0 || got.G <= got.R || got.G <= got.B {
		t.Fatalf("linearRGB feBlend retry output = %#v, want visible green from refreshed backdrop", got)
	}
	if budget.usedPixels != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("state after successful retry: pixels=%d filter=%v, want zero/empty",
			budget.usedPixels, budget.filterStack)
	}
	if budget.background != background {
		t.Fatal("linearRGB feBlend retry replaced caller Background context")
	}
}

// --- Consolidated from background_blend_linear_rgb_second_input_allocation_failure_test.go ---
func TestFeBlendBackgroundLinearRGBSecondInputAllocationFailureReleasesFirst(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 150, G: 80, B: 25, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 90, G: 120, B: 170, A: 255})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 35, G: 65, B: 95, A: 64})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 210, G: 40, B: 75, A: 192})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha", "mode": "multiply",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	// BackgroundAlpha materialization and the first linearRGB conversion each
	// need four pixels. Leave room for exactly those two allocations.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 5, G: 9, B: 13, A: 17})
	dstBefore := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-backdrop": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-backdrop")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feBlend second input allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after second input allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if !bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("destination changed after second linearRGB input allocation failure")
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) || budget.background != background {
		t.Fatal("second-input allocation failure mutated or replaced caller backdrop")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after second input allocation failure = %v, want empty", budget.filterStack)
	}

	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-backdrop": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-backdrop"); err != nil {
		t.Fatalf("linearRGB feBlend retry after second input allocation failure = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful retry changed caller backdrop state")
	}
	if bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("successful retry did not publish feBlend output")
	}
}

// --- Consolidated from background_blend_named_result_backdrop_chain_test.go ---
func TestFeBlendNamedResultCanFeedAnotherBackdropBlend(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="blend-backdrop-chain">
				<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="normal" result="first-backdrop"/>
				<feBlend in="first-backdrop" in2="BackgroundAlpha" mode="normal"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#blend-backdrop-chain)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render chained feBlend backdrop graph: %v", err)
	}

	got := dst.RGBAAt(0, 0)
	if got.A == 0 || got.R == 0 || got.B != 0 {
		t.Fatalf("chained feBlend output = %#v, want non-transparent red backdrop-derived output without SourceGraphic blue", got)
	}
}

func TestFilterNeedsSourceGraphicForNamedResultBackdropBlendChain(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feBlend", attrs: map[string]string{
			"in": "BackgroundImage", "in2": "BackgroundAlpha", "result": "first-backdrop",
		}},
		{name: "feBlend", attrs: map[string]string{
			"in": "first-backdrop", "in2": "BackgroundAlpha",
		}},
	}}
	if filterNeedsSourceGraphic(filter) {
		t.Fatal("named-result/backdrop-only feBlend chain should not require SourceGraphic")
	}
}

// --- Consolidated from background_blend_primitive_color_interpolation_override_test.go ---
func TestFeBlendPrimitiveColorInterpolationOverridesFilter(t *testing.T) {
	render := func(t *testing.T, filterSpace, primitiveSpace string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="blend" color-interpolation-filters="` + filterSpace + `">
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="multiply" color-interpolation-filters="` + primitiveSpace + `"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#blend)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render filter space %q with primitive space %q: %v", filterSpace, primitiveSpace, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	primitiveSRGB := render(t, "linearRGB", "sRGB")
	filterSRGB := render(t, "sRGB", "sRGB")
	if primitiveSRGB != filterSRGB {
		t.Fatalf("primitive sRGB override = %v, filter sRGB baseline = %v", primitiveSRGB, filterSRGB)
	}

	primitiveLinear := render(t, "sRGB", "linearRGB")
	filterLinear := render(t, "linearRGB", "linearRGB")
	if primitiveLinear != filterLinear {
		t.Fatalf("primitive linearRGB override = %v, filter linearRGB baseline = %v", primitiveLinear, filterLinear)
	}

	if primitiveSRGB == primitiveLinear {
		t.Fatalf("fixture does not distinguish primitive sRGB %v from linearRGB %v", primitiveSRGB, primitiveLinear)
	}
}

// --- Consolidated from background_blend_two_input_regression_test.go ---
func TestFeBlendCanConsumeBackgroundImageAndBackgroundAlphaWithoutSourceGraphic(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="blend-backdrop-inputs">
				<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="normal"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#blend-backdrop-inputs)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feBlend with two backdrop inputs: %v", err)
	}

	got := dst.RGBAAt(0, 0)
	if got.A == 0 {
		t.Fatalf("feBlend output = %#v, want non-transparent backdrop-derived output", got)
	}
	if got.R <= got.B {
		t.Fatalf("feBlend output = %#v, want red-dominant result from BackgroundImage", got)
	}
}

func TestFilterNeedsSourceGraphicForBlendOnlyWhenOneInputRequestsIt(t *testing.T) {
	backdropOnly := &svgNode{name: "filter", children: []*svgNode{
		{name: "feBlend", attrs: map[string]string{"in": "BackgroundImage", "in2": "BackgroundAlpha"}},
	}}
	if filterNeedsSourceGraphic(backdropOnly) {
		t.Fatal("backdrop-only feBlend should not require SourceGraphic")
	}

	sourceInput := &svgNode{name: "filter", children: []*svgNode{
		{name: "feBlend", attrs: map[string]string{"in": "BackgroundImage", "in2": "SourceGraphic"}},
	}}
	if !filterNeedsSourceGraphic(sourceInput) {
		t.Fatal("feBlend with SourceGraphic as its second input must require SourceGraphic")
	}
}

// --- Consolidated from background_alpha_repeated_feBlend_named_result_chain_test.go ---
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
