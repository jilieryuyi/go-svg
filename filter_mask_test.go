package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

// --- Consolidated from filter_mask_clip_color_interpolation_render_test.go ---
func TestSVGFilterMaskClipCompositionPreservesPartialAlpha(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12">
		<defs>
			<mask id="half" mask-type="alpha">
				<rect width="1" height="1" fill="white" opacity=".5"/>
			</mask>
			<clipPath id="left">
				<rect x="2" y="2" width="8" height="8"/>
			</clipPath>
			<filter id="paint" color-interpolation-filters="sRGB"
				x="0" y="0" width="24" height="12" filterUnits="userSpaceOnUse">
				<feFlood flood-color="#00ff00" flood-opacity=".5"/>
			</filter>
		</defs>
		<rect x="2" y="2" width="8" height="8" fill="#ff0000"
			filter="url(#paint)" mask="url(#half)" clip-path="url(#left)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(filter + mask + clip): %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if inside.A < 62 || inside.A > 65 {
		t.Fatalf("composed interior pixel = %#v, want approximately 25%% alpha after filter output and mask", inside)
	}
	for _, point := range [][2]int{{1, 5}, {11, 5}, {5, 1}, {5, 11}, {20, 5}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside clip/target pixel %v = %#v, want transparent", point, got)
		}
	}
}

func TestSVGFilterColorInterpolationChangesBlurredEdgeButPreservesAlpha(t *testing.T) {
	render := func(mode string) color.NRGBA {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
			<defs><filter id="f" x="0" y="0" width="16" height="8"
				filterUnits="userSpaceOnUse" ` + mode + `>
				<feGaussianBlur stdDeviation="1"/>
			</filter></defs>
			<rect x="4" y="1" width="8" height="6" fill="#808080" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(color-interpolation-filters=%q): %v", mode, err)
		}
		return color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	}

	linear := render("")
	srgb := render(`color-interpolation-filters="sRGB"`)
	if linear.A == 0 || srgb.A == 0 {
		t.Fatalf("blurred edge should retain partial coverage: linearRGB=%#v sRGB=%#v", linear, srgb)
	}
	if linear.A != srgb.A {
		t.Fatalf("color interpolation changed blur alpha: linearRGB=%#v sRGB=%#v", linear, srgb)
	}
	if linear.R <= srgb.R {
		t.Fatalf("linearRGB blur edge should be brighter than sRGB: linearRGB=%#v sRGB=%#v", linear, srgb)
	}
}

// --- Consolidated from filter_mask_clip_failure_preserves_destination_test.go ---
func TestFilterMaskClipFailurePreservesExistingDestinationPixels(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	dst := image.NewRGBA(bounds)
	original := color.RGBA{R: 17, G: 83, B: 149, A: 211}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			dst.SetRGBA(x, y, original)
		}
	}

	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "3", "height": "3",
		},
		children: []*svgNode{{name: "feUnsupported"}},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"mask-type": "alpha", "maskUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "3", "height": "3",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "3", "height": "3", "fill": "white"},
		}},
	}
	clip := &svgNode{
		name: "clipPath",
		attrs: map[string]string{"clipPathUnits": "userSpaceOnUse"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "3", "height": "3"},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "3", "height": "3", "fill": "red",
			"filter": "url(#filter)", "mask": "url(#mask)",
			"clip-path": "url(#clip)",
		},
	}
	ids := map[string]*svgNode{"filter": filter, "mask": mask, "clip": clip}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 3, viewportHeight: 3,
		filterStack: make(map[string]bool),
		maskStack: make(map[string]bool),
	}
	err := renderNode(dst, target, base, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("renderNode() error = %v, want ErrUnsupportedElement", err)
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != original {
				t.Errorf("destination pixel (%d,%d) after failed Filter+Mask+ClipPath = %#v, want original %#v",
					x, y, got, original)
			}
		}
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after failure = %d, want 0", budget.usedPixels)
	}
	if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 {
		t.Fatalf("reference stacks after failure: filter=%v mask=%v, want empty",
			budget.filterStack, budget.maskStack)
	}
}

// --- Consolidated from filter_mask_clip_failure_unwind_retry_test.go ---
func TestFilterMaskClipFailureUnwindsAllScopesAndCanRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	rootBackground := &backgroundContext{
		mode: enableBackgroundAccumulate,
		value: enableBackground{mode: enableBackgroundAccumulate, regionValid: true},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "4", "height": "4",
		},
		children: []*svgNode{{name: "feUnsupported"}},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"mask-type": "alpha",
			"maskUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "4", "height": "4",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "4", "height": "4", "fill": "white",
			},
		}},
	}
	clip := &svgNode{
		name: "clipPath",
		attrs: map[string]string{"clipPathUnits": "userSpaceOnUse"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "4", "height": "4"},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "4", "height": "4", "fill": "red",
			"filter": "url(#filter)",
			"mask": "url(#mask)",
			"clip-path": "url(#clip)",
		},
	}
	ids := map[string]*svgNode{
		"filter": filter, "mask": mask, "clip": clip,
	}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	budget := &temporarySurfaceBudget{
		background: rootBackground,
		viewportWidth: 4,
		viewportHeight: 4,
		filterStack: make(map[string]bool),
		maskStack: make(map[string]bool),
	}
	clipStack := make(map[string]bool)
	dst := image.NewRGBA(bounds)

	err := renderNode(dst, target, base, identity(), nil, nil,
		ids, make(map[string]bool), clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("renderNode() error = %v, want ErrUnsupportedElement from nested Filter", err)
	}
	if budget.background != rootBackground {
		t.Fatal("nested Filter failure changed the caller's Background context")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Filter failure = %d, want 0", budget.usedPixels)
	}
	if len(clipStack) != 0 {
		t.Fatalf("ClipPath recursion state after failure = %v, want empty", clipStack)
	}
	if len(budget.maskStack) != 0 {
		t.Fatalf("Mask recursion state after failure = %v, want empty", budget.maskStack)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("Filter recursion state after failure = %v, want empty", budget.filterStack)
	}

	// Repair the failing primitive and retry with the same node, references,
	// recursion maps, and budget. Stale state from any outer effect would make
	// this render fail closed or retain temporary-surface reservations.
	filter.children[0] = &svgNode{
		name: "feFlood",
		attrs: map[string]string{"flood-color": "lime"},
	}
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, make(map[string]bool), clipStack, budget); err != nil {
		t.Fatalf("renderNode() retry after nested Filter failure = %v", err)
	}
	if budget.background != rootBackground {
		t.Fatal("successful retry changed the caller's Background context")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful retry = %d, want 0", budget.usedPixels)
	}
	if len(clipStack) != 0 || len(budget.maskStack) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("recursion state after successful retry: clip=%v mask=%v filter=%v",
			clipStack, budget.maskStack, budget.filterStack)
	}
	if got := dst.RGBAAt(1, 1); got.A == 0 {
		t.Fatal("successful retry produced no visible filtered, masked, and clipped output")
	}
}

// --- Consolidated from filter_mask_clip_order_test.go ---
func TestFilterMaskAndClipPathComposeInOrder(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10">
		<defs>
			<filter id="blur"><feGaussianBlur stdDeviation="1"/></filter>
			<clipPath id="clip"><rect x="2" y="1" width="8" height="8"/></clipPath>
			<mask id="mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="16" height="10">
				<rect x="2" y="1" width="4" height="8" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="10" height="6" fill="red"
			filter="url(#blur)" clip-path="url(#clip)" mask="url(#mask)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	visible := img.RGBAAt(3, 4)
	outsideMask := img.RGBAAt(7, 4)
	outsideClip := img.RGBAAt(11, 4)
	if visible.R < 80 || visible.A < 80 {
		t.Fatalf("filter output inside both mask and clip should remain visible: %#v", visible)
	}
	if outsideMask.A != 0 {
		t.Fatalf("filter output outside mask should be transparent: %#v", outsideMask)
	}
	if outsideClip.A != 0 {
		t.Fatalf("filter output outside clip should be transparent: %#v", outsideClip)
	}
}

func TestFilteredObjectBoundingBoxClipUsesUnfilteredGeometry(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12">
		<defs>
			<filter id="blur"><feGaussianBlur stdDeviation="1"/></filter>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="4" y="2" width="12" height="8" fill="blue"
			filter="url(#blur)" clip-path="url(#half)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	inside := img.RGBAAt(6, 5)
	outside := img.RGBAAt(11, 5)
	if inside.B < 80 || inside.A < 80 {
		t.Fatalf("first half of filtered object bbox should remain visible: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("second half of object bbox must remain clipped after filtering: %#v", outside)
	}
}

// --- Consolidated from filter_mask_composition_render_test.go ---
func TestSVGFilterOutputIsConstrainedByTargetMask(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs>
			<filter id="f" x="0" y="0" width="1" height="1" filterUnits="objectBoundingBox">
				<feFlood flood-color="red"/>
			</filter>
			<mask id="m" maskUnits="userSpaceOnUse" x="2" y="1" width="4" height="4" mask-type="luminance">
				<rect x="2" y="1" width="2" height="4" fill="white"/>
				<rect x="4" y="1" width="2" height="4" fill="black"/>
			</mask>
		</defs>
		<rect x="2" y="1" width="4" height="4" fill="blue" mask="url(#m)" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(2, 2); got.R < 240 || got.A < 240 || got.B > 10 {
		t.Fatalf("pixel in opaque mask half of Filter output = %#v, want opaque red", got)
	}
	for _, point := range []struct{x, y int}{
		{4, 2}, // transparent half of the mask
		{1, 2}, // outside target
		{6, 2}, // beyond target and mask
	} {
		if got := img.RGBAAt(point.x, point.y); got.A != 0 {
			t.Errorf("pixel outside opaque mask coverage at (%d,%d) = %#v, want transparent", point.x, point.y, got)
		}
	}
}
