package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
)

// --- Consolidated from background_feMerge_background_inputs_order_test.go ---
func TestFeMergePreservesBackgroundImageAndAlphaInputOrder(t *testing.T) {
	render := func(t *testing.T, first, second string) uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="merge-backdrop">
					<feMerge>
						<feMergeNode in="` + first + `"/>
						<feMergeNode in="` + second + `"/>
					</feMerge>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="blue" filter="url(#merge-backdrop)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feMerge inputs %s then %s: %v", first, second, err)
		}
		return dst.RGBAAt(0, 0).R
	}

	// feMergeNode order is painter order: the second input is composited
	// over the first. BackgroundAlpha is transparent black carrying only
	// the backdrop's 128 alpha; BackgroundImage retains the red color.
	imageOverAlpha := render(t, "BackgroundAlpha", "BackgroundImage")
	alphaOverImage := render(t, "BackgroundImage", "BackgroundAlpha")

	if imageOverAlpha < 250 {
		t.Fatalf("BackgroundImage over BackgroundAlpha red channel = %d, want near 255", imageOverAlpha)
	}
	if alphaOverImage < 100 || alphaOverImage > 120 {
		t.Fatalf("BackgroundAlpha over BackgroundImage red channel = %d, want approximately 109", alphaOverImage)
	}
	if imageOverAlpha <= alphaOverImage+100 {
		t.Fatalf("reversing BackgroundImage/BackgroundAlpha merge order had insufficient effect: image-over-alpha=%d alpha-over-image=%d", imageOverAlpha, alphaOverImage)
	}
}

// --- Consolidated from background_feMerge_default_source_input_test.go ---
func TestFilterNeedsSourceGraphicForOmittedFirstFeMergeNode(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			{name: "feMergeNode"},
		}},
	}}
	if !filterNeedsSourceGraphic(filter) {
		t.Fatal("filterNeedsSourceGraphic() = false, want true for omitted first-primitive feMergeNode input")
	}
}

func TestFilterDoesNotNeedSourceGraphicForBackdropOnlyFirstFeMerge(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
		}},
	}}
	if filterNeedsSourceGraphic(filter) {
		t.Fatal("filterNeedsSourceGraphic() = true, want false when first feMerge consumes only backdrop inputs")
	}
}

func TestFeMergeOmittedFirstNodeUsesSourceGraphicAlongsideBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="merge-default-source">
				<feMerge>
					<feMergeNode in="BackgroundAlpha"/>
					<feMergeNode/>
				</feMerge>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#merge-default-source)"/>
		</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feMerge with omitted first-primitive input: %v", err)
	}
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{B: 255, A: 255}); got != want {
		t.Fatalf("merged pixel = %#v, want opaque blue SourceGraphic painted after BackgroundAlpha", got)
	}
}

// --- Consolidated from background_feMerge_dual_background_then_default_input_test.go ---
func TestFeMergeDualBackgroundReadsKeepDefaultNodeInputAsPreviousResult(t *testing.T) {
	render := func(t *testing.T, explicitDefault bool) *image.RGBA {
		t.Helper()
		defaultInput := ""
		if explicitDefault {
			defaultInput = ` in="alpha-gated"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="merge-dual-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha"
						operator="in" result="alpha-gated"/>
					<feMerge>
						<feMergeNode in="BackgroundImage"/>
						<feMergeNode in="BackgroundAlpha"/>
						<feMergeNode` + defaultInput + `/>
					</feMerge>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="#2860d0"
					filter="url(#merge-dual-background)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feMerge with explicitDefault=%t: %v", explicitDefault, err)
		}
		return dst
	}

	implicit := render(t, false)
	explicit := render(t, true)
	if !bytes.Equal(implicit.Pix, explicit.Pix) {
		t.Fatalf("omitted feMergeNode in did not reuse previous primitive result: implicit=%v explicit=%v",
			implicit.Pix, explicit.Pix)
	}
}

// --- Consolidated from background_feMerge_feComposite_feBlend_background_chain_test.go ---
func TestDualBackgroundSnapshotAcrossFeMergeCompositeBlendChain(t *testing.T) {
	render := func(t *testing.T, explicitBlendInput bool) *image.RGBA {
		t.Helper()
		blendInput := ""
		if explicitBlendInput {
			blendInput = ` in="composited-backdrop"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
			<defs>
				<filter id="dual-background-chain">
					<feMerge result="merged-backdrop">
						<feMergeNode in="BackgroundImage"/>
						<feMergeNode in="BackgroundAlpha"/>
					</feMerge>
					<feComposite result="composited-backdrop"
						in2="BackgroundAlpha" operator="in"/>
					<feBlend` + blendInput + ` in2="BackgroundImage" mode="screen"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="3" height="2" fill="#d04020" opacity="0.5"/>
				<rect width="3" height="2" fill="#2860d0"
					filter="url(#dual-background-chain)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render dual-background feMerge/feComposite/feBlend chain (explicitBlendInput=%t): %v", explicitBlendInput, err)
		}
		return dst
	}

	implicit := render(t, false)
	explicit := render(t, true)
	if !bytes.Equal(implicit.Pix, explicit.Pix) {
		t.Fatalf("default feBlend input diverged from previous feComposite result: implicit=%v explicit=%v",
			implicit.Pix, explicit.Pix)
	}
	if implicit.RGBAAt(1, 0).A == 0 {
		t.Fatal("three-primitive dual-background chain unexpectedly produced transparent output")
	}
}

// --- Consolidated from background_feMerge_linear_rgb_mixed_background_lookup_reuse_test.go ---
func TestFeMergeLinearRGBAlternatingBackgroundInputsReuseSnapshotsAndScratch(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 160, G: 48, B: 24, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feMerge",
			attrs: map[string]string{"color-interpolation-filters": "linearRGB"},
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "white"}}
	// Only the merge output, one lazily materialized BackgroundAlpha snapshot,
	// and one reusable linearRGB conversion scratch surface are required.
	// Repeated BackgroundAlpha nodes must share the snapshot; BackgroundImage
	// nodes borrow the immutable backdrop and must not allocate copies.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge with alternating BackgroundImage/BackgroundAlpha inputs: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after mixed backdrop merge = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("mixed backdrop merge mutated or replaced caller backdrop state")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after mixed backdrop merge = %v, want empty", budget.filterStack)
	}
	if dst.RGBAAt(0, 0).A == 0 {
		t.Fatal("mixed backdrop merge produced no output")
	}
}

// --- Consolidated from background_feMerge_linear_rgb_named_result_backdrop_chain_test.go ---
func TestFeMergeLinearRGBNamedAlphaResultAndBackdropInputsRemainReusable(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 72, B: 24, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-derived",
			}},
			{name: "feMerge", attrs: map[string]string{
				"color-interpolation-filters": "linearRGB",
			}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "alpha-derived"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "alpha-derived"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "blue"}}
	// SourceGraphic, the named feComposite result, one lazy BackgroundAlpha
	// snapshot, the feMerge output, and its reusable linearRGB conversion
	// scratch are allocated alongside the two feComposite conversion inputs.
	// The exact seven-surface budget prevents duplicate backdrop snapshots
	// and per-node conversion scratch allocations.
	baseline := maxTemporarySurfacePixels - 28
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge with named alpha result and backdrop inputs: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after named-result backdrop merge = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("named-result backdrop merge mutated or replaced caller background")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after named-result backdrop merge = %v, want empty", budget.filterStack)
	}
	if dst.RGBAAt(0, 0).A == 0 {
		t.Fatal("named-result backdrop merge produced no output")
	}
}

// --- Consolidated from background_feMerge_linear_rgb_node_limit_rollback_test.go ---
func TestFeMergeLinearRGBNodeLimitReleasesScratchAndAllowsRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 7, G: 11, B: 13, A: 17})
	before := append([]byte(nil), dst.Pix...)
	nodes := make([]*svgNode, 33)
	for i := range nodes {
		nodes[i] = &svgNode{name: "feMergeNode"}
	}
	merge := &svgNode{
		name: "feMerge",
		attrs: map[string]string{"color-interpolation-filters": "linearRGB"},
		children: nodes,
	}
	filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: []*svgNode{merge}}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
	budget := &temporarySurfaceBudget{filterStack: make(map[string]bool)}
	ids := map[string]*svgNode{"f": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("linearRGB feMerge with 33 nodes error = %v, want ErrDocumentTooComplex", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after linearRGB node-limit failure = %d, want 0 (including conversion scratch)", budget.usedPixels)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after node-limit failure = %v, want empty", budget.filterStack)
	}
	if string(dst.Pix) != string(before) {
		t.Fatal("linearRGB feMerge node-limit failure partially changed destination")
	}

	merge.children = merge.children[:32]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge retry with supported node count: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful linearRGB retry = %d, want 0", budget.usedPixels)
	}
	if dst.RGBAAt(0, 0).A == 0 {
		t.Fatal("successful linearRGB feMerge retry produced no output")
	}
}

// --- Consolidated from background_feMerge_linear_rgb_scratch_allocation_rollback_test.go ---
func TestFeMergeLinearRGBScratchAllocationFailureRollsBackInputsAndOutput(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 90, G: 40, B: 20, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feMerge",
			attrs: map[string]string{"color-interpolation-filters": "linearRGB"},
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "SourceAlpha"}},
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
	// SourceGraphic, BackgroundAlpha, and the merge output each reserve four
	// pixels. The linearRGB per-node conversion scratch surface is next and
	// must fail at this limit, rolling back all three earlier allocations.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{background: frame, usedPixels: baseline, filterStack: make(map[string]bool)}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	ids := map[string]*svgNode{"f": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feMerge scratch allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("failed linearRGB feMerge partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after linearRGB scratch allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || budget.background != frame {
		t.Fatalf("linearRGB feMerge failure leaked caller state: filter=%v background=%p", budget.filterStack, budget.background)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("failed linearRGB feMerge mutated caller backdrop")
	}

	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge retry after scratch allocation failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after successful linearRGB feMerge retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful linearRGB retry changed caller backdrop state or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful linearRGB feMerge retry did not publish output")
	}
}

// --- Consolidated from background_feMerge_named_alpha_result_order_test.go ---
func TestFeMergePreservesNamedBackgroundAlphaResultOrder(t *testing.T) {
	render := func(t *testing.T, first, second string) color.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="named-merge">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-derived"/>
					<feMerge>
						<feMergeNode in="` + first + `"/>
						<feMergeNode in="` + second + `"/>
					</feMerge>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="blue" filter="url(#named-merge)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render named BackgroundAlpha result merge %s then %s: %v", first, second, err)
		}
		got := dst.RGBAAt(0, 0)
		return got
	}

	// The named result contains the BackgroundAlpha-masked blue source.
	// Reversing its position relative to BackgroundImage must reverse which
	// color dominates while retaining the same combined coverage.
	namedOverImage := render(t, "BackgroundImage", "alpha-derived")
	imageOverNamed := render(t, "alpha-derived", "BackgroundImage")

	if namedOverImage.A < 185 || namedOverImage.A > 200 {
		t.Fatalf("named result over BackgroundImage alpha = %d, want approximately 192", namedOverImage.A)
	}
	if imageOverNamed.A < 185 || imageOverNamed.A > 200 {
		t.Fatalf("BackgroundImage over named result alpha = %d, want approximately 192", imageOverNamed.A)
	}
	if namedOverImage.B <= namedOverImage.R {
		t.Fatalf("named result should dominate blue when painted last: RGBA=(%d,%d,%d,%d)", namedOverImage.R, namedOverImage.G, namedOverImage.B, namedOverImage.A)
	}
	if imageOverNamed.R <= imageOverNamed.B {
		t.Fatalf("BackgroundImage should dominate red when painted last: RGBA=(%d,%d,%d,%d)", imageOverNamed.R, imageOverNamed.G, imageOverNamed.B, imageOverNamed.A)
	}
}

// --- Consolidated from background_feMerge_named_alpha_subregion_test.go ---
func TestFeMergeNamedBackgroundAlphaResultRespectsPrimitiveSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<filter id="merge-subregion" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4" primitiveUnits="userSpaceOnUse">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha"
					operator="in" result="alpha-derived"/>
				<feMerge x="1" y="1" width="2" height="2">
					<feMergeNode in="BackgroundImage"/>
					<feMergeNode in="alpha-derived"/>
				</feMerge>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="4" height="4" fill="red"/>
			<rect width="4" height="4" fill="blue" filter="url(#merge-subregion)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render named BackgroundAlpha result in feMerge subregion: %v", err)
	}

	inside := dst.RGBAAt(1, 1)
	if inside != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("pixel inside feMerge subregion = %#v, want opaque blue named result over backdrop", inside)
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {1, 3}, {3, 3}} {
		got := dst.RGBAAt(point[0], point[1])
		if got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("pixel outside feMerge subregion (%d,%d) = %#v, want unchanged opaque red backdrop", point[0], point[1], got)
		}
	}
}
