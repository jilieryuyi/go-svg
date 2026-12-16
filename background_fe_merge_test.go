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

// --- Consolidated from background_feMerge_named_result_late_allocation_failure_retry_test.go ---
func TestFeMergeNamedResultsAndBackdropSnapshotRollbackAfterLaterAllocationFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 72, B: 24, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 90, G: 120, B: 40, A: 192})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 30, G: 80, B: 160, A: 64})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 70, G: 60, B: 50, A: 255})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in", "result": "alpha-derived",
			}},
			{name: "feMerge", attrs: map[string]string{"result": "merged-backdrop"}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "alpha-derived"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "alpha-derived", "in2": "merged-backdrop", "operator": "over",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "#2860d0"}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	// Before the final primitive's output allocation, the invocation needs:
	// SourceGraphic (4), the first composite's two conversion inputs and output
	// (12), BackgroundAlpha (4), the merge output and conversion scratch (8),
	// and the final composite's two conversion inputs (8): 36 pixels total.
	// Leave exactly that capacity so the final output allocation must fail.
	baseline := maxTemporarySurfacePixels - 36
	budget := &temporarySurfaceBudget{background: background, usedPixels: baseline, filterStack: make(map[string]bool)}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	dstBefore := append([]byte(nil), dst.Pix...)
	ids := map[string]*svgNode{"f": filter}
	apply := func() error {
		return applySVGFilter(dst, target, parent, identity(), nil, nil, ids,
			make(map[string]bool), make(map[string]bool), budget, "f")
	}

	err := apply()
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("later named-result composite allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("late allocation failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after late allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background || len(budget.filterStack) != 0 {
		t.Fatalf("late allocation failure leaked caller state: background=%p filter=%v", budget.background, budget.filterStack)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("late allocation failure mutated caller backdrop")
	}

	// Recover capacity without changing the filter graph; the same named
	// results and backdrop snapshot must be recreated successfully.
	budget.usedPixels = 0
	if err := apply(); err != nil {
		t.Fatalf("retry after late named-result allocation failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || len(budget.filterStack) != 0 || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful retry changed caller backdrop or leaked filter state")
	}
	if bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("successful retry did not publish filter output")
	}
}

// --- Consolidated from background_feMerge_named_results_survive_linear_rgb_followup_test.go ---
func TestFeMergeLinearRGBPreservesEarlierAndMergeNamedResultsForLaterPrimitive(t *testing.T) {
	render := func(t *testing.T, colorSpace string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="merge-result-lifetime">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-derived"/>
					<feMerge color-interpolation-filters="` + colorSpace + `" result="merged-backdrop">
						<feMergeNode in="alpha-derived"/>
						<feMergeNode in="BackgroundImage"/>
						<feMergeNode in="BackgroundAlpha"/>
					</feMerge>
					<feComposite in="alpha-derived" in2="merged-backdrop" operator="over" color-interpolation-filters="` + colorSpace + `"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="#2860d0" filter="url(#merge-result-lifetime)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render %s feMerge named-result follow-up: %v", colorSpace, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	srgb := render(t, "sRGB")
	linear := render(t, "linearRGB")
	for name, got := range map[string][4]uint8{"sRGB": srgb, "linearRGB": linear} {
		if got[3] == 0 {
			t.Fatalf("%s follow-up primitive could not read named results: output=%v", name, got)
		}
		if got[0] == 0 && got[1] == 0 && got[2] == 0 {
			t.Fatalf("%s follow-up primitive produced black from named results: output=%v", name, got)
		}
	}
	if srgb == linear {
		t.Fatalf("linearRGB merge/follow-up did not affect named-result chain: both outputs=%v", srgb)
	}
}

// --- Consolidated from background_feMerge_nested_feimage_failure_retry_test.go ---
func TestNestedFeImageFeMergeFailureRestoresSurfacesAndStacksForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		surface:   backdrop,
	}

	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-masked",
			}},
		},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feImage", attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0",
				"width": "2", "height": "2", "result": "nested-image",
			}},
			{name: "feMerge", attrs: map[string]string{"result": "merged"}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "nested-image"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
			}},
			{name: "feUnsupported"},
		},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}
	budget := &temporarySurfaceBudget{
		background:  background,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	feImageStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, feImageStack, clipStack, budget, "outer")
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("nested feImage/feMerge filter error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after nested feImage failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested feMerge failure = %d, want 0", budget.usedPixels)
	}
	if budget.background != background {
		t.Fatal("nested feImage/feMerge failure changed the caller's Background context")
	}
	if len(budget.filterStack) != 0 || len(feImageStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("recursion state after failure: filter=%v feImage=%v clip=%v",
			budget.filterStack, feImageStack, clipStack)
	}

	// Remove only the injected failure. Reuse the same graph, references,
	// recursion maps, and budget to prove the failed evaluation left no stale state.
	outerFilter.children = outerFilter.children[:2]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, feImageStack, clipStack, budget, "outer"); err != nil {
		t.Fatalf("nested feImage/feMerge retry = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested feMerge retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background {
		t.Fatal("successful nested feImage/feMerge retry changed the caller's Background context")
	}
	if len(budget.filterStack) != 0 || len(feImageStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("recursion state after retry: filter=%v feImage=%v clip=%v",
			budget.filterStack, feImageStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatal("successful nested feImage/feMerge retry produced no visible output")
	}
}

// --- Consolidated from background_feMerge_nested_feimage_order_test.go ---
func TestFeMergePreservesNestedFeImageAndBackgroundImageOrder(t *testing.T) {
	render := func(t *testing.T, first, second string) color.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="inner-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<filter id="outer-merge">
					<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="nested-image"/>
					<feMerge>
						<feMergeNode in="` + first + `"/>
						<feMergeNode in="` + second + `"/>
					</feMerge>
				</filter>
				<rect id="nested-target" width="2" height="2" fill="lime" filter="url(#inner-alpha)"/>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="blue" filter="url(#outer-merge)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage feMerge inputs %s then %s: %v", first, second, err)
		}
		got := dst.RGBAAt(0, 0)
		return got
	}

	// The referenced lime element is rendered in an isolated feImage surface.
	// Its inner filter consumes the caller's BackgroundAlpha snapshot, but
	// must not publish its intermediate surface into the caller's backdrop.
	nestedOverBackdrop := render(t, "BackgroundImage", "nested-image")
	backdropOverNested := render(t, "nested-image", "BackgroundImage")

	if nestedOverBackdrop.A < 185 || nestedOverBackdrop.A > 200 {
		t.Fatalf("nested feImage over BackgroundImage alpha = %d, want approximately 192", nestedOverBackdrop.A)
	}
	if backdropOverNested.A < 185 || backdropOverNested.A > 200 {
		t.Fatalf("BackgroundImage over nested feImage alpha = %d, want approximately 192", backdropOverNested.A)
	}
	if nestedOverBackdrop.G <= nestedOverBackdrop.R {
		t.Fatalf("nested lime feImage should dominate green when painted last: RGBA=(%d,%d,%d,%d)", nestedOverBackdrop.R, nestedOverBackdrop.G, nestedOverBackdrop.B, nestedOverBackdrop.A)
	}
	if backdropOverNested.R <= backdropOverNested.G {
		t.Fatalf("red BackgroundImage should dominate red when painted last: RGBA=(%d,%d,%d,%d)", backdropOverNested.R, backdropOverNested.G, backdropOverNested.B, backdropOverNested.A)
	}
}

// --- Consolidated from background_feMerge_nested_feimage_subregion_test.go ---
func TestNestedFeImageFeMergeRespectsPrimitiveSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<filter id="inner-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="outer-merge" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4" primitiveUnits="userSpaceOnUse">
				<feImage href="#nested-target" x="0" y="0" width="4" height="4"
					result="nested-image"/>
				<feMerge x="1" y="1" width="2" height="2">
					<feMergeNode in="BackgroundImage"/>
					<feMergeNode in="nested-image"/>
				</feMerge>
			</filter>
			<rect id="nested-target" width="4" height="4" fill="lime"
				filter="url(#inner-alpha)"/>
		</defs>
		<g enable-background="new">
			<rect width="4" height="4" fill="red"/>
			<rect width="4" height="4" fill="blue" filter="url(#outer-merge)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested feImage merge primitive subregion: %v", err)
	}

	inside := dst.RGBAAt(1, 1)
	if inside != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel inside nested feImage feMerge subregion = %#v, want opaque lime", inside)
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {1, 3}, {3, 3}} {
		got := dst.RGBAAt(point[0], point[1])
		if got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("pixel outside nested feImage feMerge subregion (%d,%d) = %#v, want unchanged opaque red backdrop",
				point[0], point[1], got)
		}
	}
}

// --- Consolidated from background_feMerge_partial_background_input_allocation_rollback_test.go ---
func TestFeMergeSourceAlphaAllocationFailureReleasesEarlierBackgroundAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 80, G: 30, B: 10, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2"},
		children: []*svgNode{{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			{name: "feMergeNode", attrs: map[string]string{"in": "SourceAlpha"}},
		}}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
	// SourceGraphic, the feMerge output, and BackgroundAlpha fit. The
	// subsequent SourceAlpha lookup inside the merge-node loop must fail.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{background: frame, usedPixels: baseline, filterStack: make(map[string]bool)}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	ids := map[string]*svgNode{"f": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("feMerge SourceAlpha allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("failed feMerge filter partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after partial feMerge input failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || budget.background != frame {
		t.Fatalf("feMerge failure leaked caller state: filter=%v background=%p", budget.filterStack, budget.background)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("failed feMerge filter mutated pinned backdrop")
	}

	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("feMerge retry after partial input failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("budget after successful feMerge retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful feMerge retry changed caller backdrop state or pixels")
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful feMerge retry did not publish output")
	}
}

// --- Consolidated from background_feMerge_repeated_dual_background_late_failure_retry_test.go ---
func TestFeMergeRepeatedDualBackgroundSnapshotReleasedAfterLaterFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 60, B: 30, A: 128})
	beforeBackdrop := append([]byte(nil), backdrop.Pix...)
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feMerge", attrs: map[string]string{"result": "merged-backdrop"}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "merged-backdrop", "in2": "SourceGraphic", "mode": "normal",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "blue",
	}}
	// SourceGraphic, the merge output, and one shared BackgroundAlpha snapshot\n\t// consume twelve pixels. The following feBlend output must fail.\n\tbaseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	beforeDst := append([]byte(nil), dst.Pix...)
	ids := map[string]*svgNode{"f": filter}
	apply := func() error {
		return applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
			ids, make(map[string]bool), make(map[string]bool), budget, "f")
	}

	err := apply()
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("later primitive allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, beforeDst) {
		t.Fatal("later primitive failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after later failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != frame || len(budget.filterStack) != 0 {
		t.Fatalf("later failure leaked caller state: background=%p filter=%v", budget.background, budget.filterStack)
	}
	if !bytes.Equal(backdrop.Pix, beforeBackdrop) {
		t.Fatal("later primitive failure mutated the pinned BackgroundImage")
	}

	// The failed invocation must release its cached alpha and merge output.
	// A retry with the same graph and restored capacity must rematerialize the
	// alpha from the still-current caller backdrop and publish the final result.
	budget.usedPixels = 0
	if err := apply(); err != nil {
		t.Fatalf("retry after repeated dual-background feMerge failure: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != frame || len(budget.filterStack) != 0 {
		t.Fatalf("successful retry leaked caller state: background=%p filter=%v", budget.background, budget.filterStack)
	}
	if !bytes.Equal(backdrop.Pix, beforeBackdrop) {
		t.Fatal("successful retry mutated caller BackgroundImage")
	}
	if bytes.Equal(dst.Pix, beforeDst) {
		t.Fatal("successful retry did not publish output")
	}
}

// --- Consolidated from background_feMerge_repeated_dual_background_snapshot_budget_test.go ---
func TestFeMergeRepeatedDualBackgroundInputsReuseSingleAlphaSnapshot(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 60, B: 30, A: 128})
	before := append([]byte(nil), backdrop.Pix...)

	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feMerge",
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "white",
	}}

	// sRGB feMerge needs only its output surface and one lazily materialized
	// BackgroundAlpha snapshot. Repeated nodes must reuse that snapshot, while
	// BackgroundImage nodes borrow the original immutable backdrop.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		background: &backgroundContext{
			mode: enableBackgroundNew, available: true, surface: backdrop,
		},
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"merge": filter}, make(map[string]bool),
		make(map[string]bool), budget, "merge"); err != nil {
		t.Fatalf("apply feMerge with repeated dual Background inputs: %v", err)
	}

	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after repeated dual-background feMerge = %d, want restored baseline %d",
			budget.usedPixels, baseline)
	}
	if budget.background == nil || budget.background.surface != backdrop {
		t.Fatal("feMerge replaced the caller's Background snapshot")
	}
	if !bytes.Equal(backdrop.Pix, before) {
		t.Fatal("feMerge mutated the caller's BackgroundImage surface")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after feMerge = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("repeated dual-background feMerge produced transparent output")
	}
}

// --- Consolidated from background_feMerge_then_feComposite_background_alpha_test.go ---
func TestFeMergeDualBackgroundSnapshotIsSharedWithFollowingFeComposite(t *testing.T) {
	render := func(t *testing.T, explicitPrimary bool) *image.RGBA {
		t.Helper()
		primary := ""
		if explicitPrimary {
			primary = ` in="merged-backdrop"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="merge-then-composite">
					<feMerge result="merged-backdrop">
						<feMergeNode in="BackgroundImage"/>
						<feMergeNode in="BackgroundAlpha"/>
					</feMerge>
					<feComposite` + primary + ` in2="BackgroundAlpha"
						operator="in"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#d04020" opacity="0.5"/>
				<rect width="2" height="2" fill="#2860d0"
					filter="url(#merge-then-composite)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feMerge followed by feComposite (explicitPrimary=%t): %v", explicitPrimary, err)
		}
		return dst
	}

	implicit := render(t, false)
	explicit := render(t, true)
	if !bytes.Equal(implicit.Pix, explicit.Pix) {
		t.Fatalf("default feComposite input diverged from named feMerge result: implicit=%v explicit=%v",
			implicit.Pix, explicit.Pix)
	}
	if implicit.RGBAAt(0, 0).A == 0 {
		t.Fatal("feMerge/feComposite pipeline unexpectedly produced a transparent result")
	}
}

// --- Consolidated from background_feMerge_unavailable_fallback_late_failure_retry_test.go ---
func TestUnavailableBackdropFeMergeFallbackReleasedAfterLateFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"color-interpolation-filters": "sRGB",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feMerge", attrs: map[string]string{"result": "merged-fallback"}, children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "merged-fallback", "in2": "MissingMergeResult", "mode": "normal",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	parent := svgStyle{
		fill: color.RGBA{R: 220, G: 40, B: 10, A: 255},
		currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	// The merge output, shared transparent fallback, and final blend output
	// each need four pixels. Keep exactly that capacity for the retry.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{usedPixels: baseline}
	ids := map[string]*svgNode{"f": filter}
	apply := func() error {
		return applySVGFilter(dst, target, parent, identity(), nil, nil,
			ids, make(map[string]bool), make(map[string]bool), budget, "f")
	}

	err := apply()
	if err == nil || errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("late unresolved merge result error = %v, want unresolved-input error", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("late feMerge Filter failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after late feMerge failure = %d, want %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion stack leaked after feMerge failure: %v", budget.filterStack)
	}

	// Repair only the second primitive's input and retry with the same budget.
	filter.children[1].attrs["in2"] = "BackgroundImage"
	if err := apply(); err != nil {
		t.Fatalf("retry after feMerge fallback cleanup: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after successful feMerge retry = %d, want %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion stack leaked after feMerge retry: %v", budget.filterStack)
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful feMerge retry did not publish Filter output")
	}
}

// --- Consolidated from background_feMerge_unavailable_linear_rgb_fallback_budget_test.go ---
func TestUnavailableBackdropFeMergeLinearRGBReusesOneFallbackAndScratch(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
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
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "white",
	}}
	dst := image.NewRGBA(bounds)
	// The invocation needs exactly one merge output, one shared transparent
	// fallback for both backdrop keywords, and one reusable linearRGB scratch
	// surface. Repeated nodes must not allocate additional fallback copies.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool),
		make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge with unavailable backdrop inputs: %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after unavailable linearRGB merge = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion stack after merge = %v, want empty", budget.filterStack)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel (%d,%d) = %#v, want transparent black", x, y, got)
			}
		}
	}
}
