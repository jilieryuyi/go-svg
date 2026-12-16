package svg2image

import (
	"image/color"
	"testing"
)

func TestNestedUseInheritsComputedPaintForContextFillAndContextStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<symbol id="context-symbol" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<rect x="1" y="1" width="4" height="2" fill="context-fill" stroke="context-stroke" stroke-width="1"/>
			</symbol>
			<use id="inner-context-use" href="#context-symbol"/>
		</defs>
		<use href="#inner-context-use" x="2" y="2" fill="blue" stroke="red" stroke-width="1"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested use context paints): %v", err)
	}

	blue := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	if blue.B < 200 || blue.R > 30 || blue.G > 30 || blue.A < 240 {
		t.Errorf("nested use interior = %#v, want opaque blue from inherited context-fill", blue)
	}
	red := color.NRGBAModel.Convert(img.At(3, 4)).(color.NRGBA)
	if red.R < 200 || red.G > 40 || red.B > 40 || red.A < 240 {
		t.Errorf("nested use outline = %#v, want opaque red from inherited context-stroke", red)
	}
	outside := color.NRGBAModel.Convert(img.At(2, 4)).(color.NRGBA)
	if outside.A != 0 {
		t.Errorf("pixel outside nested use = %#v, want transparent", outside)
	}
}

func TestNestedUseContextPaintUsesNearestExplicitUsePaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<symbol id="nearest-context-symbol" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<rect x="1" y="1" width="4" height="2" fill="context-fill" stroke="context-stroke" stroke-width="1"/>
			</symbol>
			<use id="inner-explicit-context-use" href="#nearest-context-symbol" fill="green" stroke="yellow" stroke-width="1"/>
		</defs>
		<use href="#inner-explicit-context-use" x="2" y="2" fill="blue" stroke="red" stroke-width="1"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nearest nested use context paints): %v", err)
	}

	green := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	if green.G < 100 || green.R > 30 || green.B > 30 || green.A < 240 {
		t.Errorf("nested use interior = %#v, want opaque green from nearest use context-fill", green)
	}
	yellow := color.NRGBAModel.Convert(img.At(3, 4)).(color.NRGBA)
	if yellow.R < 200 || yellow.G < 200 || yellow.B > 40 || yellow.A < 240 {
		t.Errorf("nested use outline = %#v, want opaque yellow from nearest use context-stroke", yellow)
	}
}

func TestNestedUseContextFillPreservesGradientPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<linearGradient id="context-gradient" x1="0%" y1="0%" x2="100%" y2="0%">
				<stop offset="0%" stop-color="red"/>
				<stop offset="100%" stop-color="blue"/>
			</linearGradient>
			<symbol id="gradient-context-symbol" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<rect x="1" y="1" width="4" height="2" fill="context-fill"/>
			</symbol>
		</defs>
		<use href="#gradient-context-symbol" x="2" y="2" fill="url(#context-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(context-fill gradient): %v", err)
	}

	left := color.NRGBAModel.Convert(img.At(3, 4)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(6, 4)).(color.NRGBA)
	if left.R <= left.B {
		t.Errorf("left context-gradient sample = %#v, want red-dominant", left)
	}
	if right.B <= right.R {
		t.Errorf("right context-gradient sample = %#v, want blue-dominant", right)
	}
}

func TestNestedUseContextStrokePreservesGradientPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<linearGradient id="context-stroke-gradient" x1="0%" y1="0%" x2="100%" y2="0%">
				<stop offset="0%" stop-color="red"/>
				<stop offset="100%" stop-color="blue"/>
			</linearGradient>
			<symbol id="stroke-gradient-symbol" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<rect x="1" y="1" width="4" height="2" fill="none" stroke="context-stroke" stroke-width="1"/>
			</symbol>
		</defs>
		<use href="#stroke-gradient-symbol" x="2" y="2" stroke="url(#context-stroke-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(context-stroke gradient): %v", err)
	}

	left := color.NRGBAModel.Convert(img.At(3, 3)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if left.A == 0 || right.A == 0 {
		t.Fatalf("context-stroke gradient samples must be painted: left=%#v right=%#v", left, right)
	}
	if left.R <= left.B {
		t.Errorf("left context-stroke gradient sample = %#v, want red-dominant", left)
	}
	if right.B <= right.R {
		t.Errorf("right context-stroke gradient sample = %#v, want blue-dominant", right)
	}
}

func TestUseContextFillUserSpaceGradientTracksUseTranslation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<linearGradient id="user-space-context-gradient" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="6" y2="0">
				<stop offset="0%" stop-color="red"/>
				<stop offset="100%" stop-color="blue"/>
			</linearGradient>
			<symbol id="user-space-context-symbol" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<rect x="0" y="0" width="6" height="4" fill="context-fill"/>
			</symbol>
		</defs>
		<use href="#user-space-context-symbol" x="2" y="2" fill="url(#user-space-context-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(userSpaceOnUse context-fill gradient): %v", err)
	}

	left := color.NRGBAModel.Convert(img.At(2, 3)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 3)).(color.NRGBA)
	if left.A == 0 || right.A == 0 {
		t.Fatalf("translated context gradient samples must be painted: left=%#v right=%#v", left, right)
	}
	if left.R <= left.B {
		t.Errorf("left userSpaceOnUse context sample = %#v, want red-dominant", left)
	}
	if right.B <= right.R {
		t.Errorf("right userSpaceOnUse context sample = %#v, want blue-dominant", right)
	}
}

func TestNestedUseContextFillUserSpaceGradientPreservesOuterTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10" viewBox="0 0 16 10">
		<defs>
			<linearGradient id="nested-user-space-gradient" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="6" y2="0">
				<stop offset="0%" stop-color="red"/>
				<stop offset="100%" stop-color="blue"/>
			</linearGradient>
			<symbol id="nested-paint-target" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<rect x="0" y="0" width="6" height="4" fill="context-fill"/>
			</symbol>
			<symbol id="nested-use-wrapper" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<use href="#nested-paint-target"/>
			</symbol>
		</defs>
		<use href="#nested-use-wrapper" transform="translate(2 2) scale(1.5 1)" fill="url(#nested-user-space-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested use userSpaceOnUse context gradient): %v", err)
	}

	left := color.NRGBAModel.Convert(img.At(2, 3)).(color.NRGBA)
	middle := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(10, 3)).(color.NRGBA)
	for label, sample := range map[string]color.NRGBA{"left": left, "middle": middle, "right": right} {
		if sample.A == 0 {
			t.Errorf("%s nested context-gradient sample is transparent: %#v", label, sample)
		}
	}
	if left.R <= left.B {
		t.Errorf("left nested context-gradient sample = %#v, want red-dominant", left)
	}
	if middle.R <= middle.B || middle.B <= 0 {
		t.Errorf("middle nested context-gradient sample = %#v, want an intermediate gradient color", middle)
	}
	if right.B <= right.R {
		t.Errorf("right nested context-gradient sample = %#v, want blue-dominant", right)
	}
}

func TestUseContextFillUserSpaceGradientFollowsRotation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10">
		<defs>
			<linearGradient id="rotated-user-space-gradient" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="6" y2="0">
				<stop offset="0%" stop-color="red"/>
				<stop offset="100%" stop-color="blue"/>
			</linearGradient>
			<symbol id="rotated-context-symbol" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<rect x="0" y="0" width="6" height="4" fill="context-fill"/>
			</symbol>
		</defs>
		<use href="#rotated-context-symbol" transform="translate(8 1) rotate(90)" fill="url(#rotated-user-space-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(rotated userSpaceOnUse context gradient): %v", err)
	}

	top := color.NRGBAModel.Convert(img.At(9, 2)).(color.NRGBA)
	bottom := color.NRGBAModel.Convert(img.At(9, 6)).(color.NRGBA)
	if top.A == 0 || bottom.A == 0 {
		t.Fatalf("rotated context-gradient samples must be painted: top=%#v bottom=%#v", top, bottom)
	}
	if top.R <= top.B {
		t.Errorf("top rotated context-gradient sample = %#v, want red-dominant", top)
	}
	if bottom.B <= bottom.R {
		t.Errorf("bottom rotated context-gradient sample = %#v, want blue-dominant", bottom)
	}
}

func TestUseContextStrokeUserSpaceGradientFollowsRotation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10">
		<defs>
			<linearGradient id="rotated-user-space-stroke-gradient" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="6" y2="0">
				<stop offset="0%" stop-color="red"/>
				<stop offset="100%" stop-color="blue"/>
			</linearGradient>
			<symbol id="rotated-context-stroke-symbol" viewBox="0 0 6 4" width="6" height="4" preserveAspectRatio="none">
				<path d="M1 2 H5" fill="none" stroke="context-stroke" stroke-width="1"/>
			</symbol>
		</defs>
		<use href="#rotated-context-stroke-symbol" transform="translate(8 1) rotate(90)" stroke="url(#rotated-user-space-stroke-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(rotated userSpaceOnUse context-stroke gradient): %v", err)
	}

	top := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
	bottom := color.NRGBAModel.Convert(img.At(6, 6)).(color.NRGBA)
	if top.A == 0 || bottom.A == 0 {
		t.Fatalf("rotated context-stroke samples must be painted: top=%#v bottom=%#v", top, bottom)
	}
	if top.R <= top.B {
		t.Errorf("top rotated context-stroke sample = %#v, want red-dominant", top)
	}
	if bottom.B <= bottom.R {
		t.Errorf("bottom rotated context-stroke sample = %#v, want blue-dominant", bottom)
	}
}

// --- Consolidated from nested_use_context_fill_paint_server_coordinates_render_test.go ---
// A paint server inherited through context-fill on a nested use remains
// anchored to the outer use context, not the referenced group's transform.
func TestNestedUseContextFillUserSpaceGradientKeepsOuterUseCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="3">
		<defs>
			<linearGradient id="nested-use-context-fill-gradient" gradientUnits="userSpaceOnUse"
				x1="1" y1="0" x2="3" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="nested-use-context-fill-leaf" transform="translate(4 0)">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="nested-use-context-fill-wrapper">
				<use href="#nested-use-context-fill-leaf" fill="context-fill"/>
			</g>
		</defs>
		<use href="#nested-use-context-fill-wrapper" fill="url(#nested-use-context-fill-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("nested context-fill userSpace gradient pixel = %#v, want blue from outer-use coordinates", got)
	}
}

// Pattern phase is likewise inherited from the original context element
// through both nested use levels; the leaf transform must not rebase it.
func TestNestedUseContextFillUserSpacePatternKeepsOuterUseCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="3">
		<defs>
			<pattern id="nested-use-context-fill-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="3" height="2">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<g id="nested-use-context-fill-pattern-leaf" transform="translate(4 0)">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="nested-use-context-fill-pattern-wrapper">
				<use href="#nested-use-context-fill-pattern-leaf" fill="context-fill"/>
			</g>
		</defs>
		<use href="#nested-use-context-fill-pattern-wrapper" fill="url(#nested-use-context-fill-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// At device x=5, the outer-use coordinate has Pattern phase 2 (empty).
	// Rebasing through translate(4 0) would incorrectly select the red phase.
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.A > 20 {
		t.Fatalf("nested context-fill userSpace Pattern pixel = %#v, want transparent phase", got)
	}
}

// --- Consolidated from nested_use_context_paint_multilevel_transform_order_render_test.go ---
// The wrapper's skew and the nested use's scale are composed before the
// outer use's rotation. Context paint must keep the outer use's gradient
// frame instead of adopting either descendant transform as its own frame.
func TestNestedUseContextFillPreservesMultilevelTransformOrder(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="16">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect width="8" height="2" fill="context-fill"/></g>
			<g id="wrapper" transform="translate(1 0) skewX(20)">
				<use href="#leaf" transform="scale(1.5 1)" fill="context-fill"/>
			</g>
		</defs>
		<use href="#wrapper" transform="translate(10 1) rotate(90)" fill="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	start := color.NRGBAModel.Convert(img.At(9, 3)).(color.NRGBA)
	end := color.NRGBAModel.Convert(img.At(9, 8)).(color.NRGBA)
	if start.R <= start.B || start.A < 240 {
		t.Fatalf("multilevel transformed fill start = %#v, want opaque red-dominant", start)
	}
	if end.B <= end.R || end.A < 240 {
		t.Fatalf("multilevel transformed fill end = %#v, want opaque blue-dominant", end)
	}
}

func TestNestedUseContextStrokePreservesMultilevelTransformOrder(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="16">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect x="0.5" y="0.5" width="7" height="1" fill="none" stroke="context-stroke" stroke-width="1"/></g>
			<g id="wrapper" transform="translate(1 0) skewX(20)">
				<use href="#leaf" transform="scale(1.5 1)" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#wrapper" transform="translate(10 1) rotate(90)" stroke="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	start := color.NRGBAModel.Convert(img.At(9, 3)).(color.NRGBA)
	end := color.NRGBAModel.Convert(img.At(9, 8)).(color.NRGBA)
	if start.R <= start.B || start.A < 180 {
		t.Fatalf("multilevel transformed stroke start = %#v, want red-dominant", start)
	}
	if end.B <= end.R || end.A < 180 {
		t.Fatalf("multilevel transformed stroke end = %#v, want blue-dominant", end)
	}
}

// --- Consolidated from nested_use_context_paint_noncommuting_affine_render_test.go ---
// A rotation followed by a translation is intentionally non-commuting. The
// userSpaceOnUse Gradient must remain in the outer <use> coordinate frame
// while the nested <use> forwards context paint to the leaf geometry.
func TestNestedUseContextFillGradientPreservesRotatedOuterFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect width="8" height="2" fill="context-fill"/></g>
			<g id="wrapper"><use href="#leaf" fill="context-fill"/></g>
		</defs>
		<use href="#wrapper" transform="translate(10 1) rotate(90)" fill="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	start := color.NRGBAModel.Convert(img.At(9, 2)).(color.NRGBA)
	end := color.NRGBAModel.Convert(img.At(9, 8)).(color.NRGBA)
	if start.R <= start.B || start.A < 240 {
		t.Fatalf("rotated gradient start = %#v, want opaque red-dominant", start)
	}
	if end.B <= end.R || end.A < 240 {
		t.Fatalf("rotated gradient end = %#v, want opaque blue-dominant", end)
	}
}

func TestNestedUseContextStrokeGradientPreservesRotatedOuterFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect x="0.5" y="0.5" width="7" height="1" fill="none" stroke="context-stroke" stroke-width="1"/></g>
			<g id="wrapper"><use href="#leaf" stroke="context-stroke"/></g>
		</defs>
		<use href="#wrapper" transform="translate(10 1) rotate(90)" stroke="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	start := color.NRGBAModel.Convert(img.At(9, 2)).(color.NRGBA)
	end := color.NRGBAModel.Convert(img.At(9, 8)).(color.NRGBA)
	if start.R <= start.B || start.A < 180 {
		t.Fatalf("rotated gradient stroke start = %#v, want red-dominant", start)
	}
	if end.B <= end.R || end.A < 180 {
		t.Fatalf("rotated gradient stroke end = %#v, want blue-dominant", end)
	}
}

// --- Consolidated from nested_use_context_paint_object_bounding_box_gradient_render_test.go ---
// A nested use forwarding context-fill must retain the outer instance's
// objectBoundingBox Gradient frame rather than rebasing it to each leaf.
func TestNestedUseContextFillObjectBoundingBoxGradientUsesOuterInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="3">
		<defs>
			<linearGradient id="nested-context-fill-bbox-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="nested-context-fill-gradient-leaf">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="nested-context-fill-gradient-wrapper">
				<use href="#nested-context-fill-gradient-leaf" fill="context-fill"/>
			</g>
		</defs>
		<use href="#nested-context-fill-gradient-wrapper" fill="url(#nested-context-fill-bbox-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 {
		t.Fatalf("nested context-fill objectBoundingBox Gradient left pixel = %#v, want opaque red-dominant", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Fatalf("nested context-fill objectBoundingBox Gradient right pixel = %#v, want opaque blue-dominant", right)
	}
}

// The same nested shared-frame requirement applies to context-stroke paints.
func TestNestedUseContextStrokeObjectBoundingBoxGradientUsesOuterInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<linearGradient id="nested-context-stroke-bbox-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="nested-context-stroke-gradient-leaf">
				<rect x="0" y="1" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
				<rect x="6" y="1" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
			</g>
			<g id="nested-context-stroke-gradient-wrapper">
				<use href="#nested-context-stroke-gradient-leaf" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#nested-context-stroke-gradient-wrapper" stroke="url(#nested-context-stroke-bbox-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(0, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 200 {
		t.Fatalf("nested context-stroke objectBoundingBox Gradient left pixel = %#v, want red-dominant stroke", left)
	}
	if right.B <= right.R || right.A < 200 {
		t.Fatalf("nested context-stroke objectBoundingBox Gradient right pixel = %#v, want blue-dominant stroke", right)
	}
}

// --- Consolidated from nested_use_context_paint_object_bounding_box_render_test.go ---
// objectBoundingBox context-fill must keep the outer use instance bounds
// when the paint is forwarded through an intermediate nested use.
func TestNestedUseContextFillObjectBoundingBoxPatternUsesOuterInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="3">
		<defs>
			<pattern id="nested-context-fill-bbox-pattern" patternUnits="objectBoundingBox"
				patternContentUnits="objectBoundingBox" x="0" y="0"
				width="0.5" height="1">
				<rect x="0" y="0" width="0.25" height="1" fill="red"/>
			</pattern>
			<g id="nested-context-fill-bbox-leaf">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="nested-context-fill-bbox-wrapper">
				<use href="#nested-context-fill-bbox-leaf" fill="context-fill"/>
			</g>
		</defs>
		<use href="#nested-context-fill-bbox-wrapper" fill="url(#nested-context-fill-bbox-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R < 200 || left.G > 30 || left.B > 30 || left.A < 240 {
		t.Fatalf("nested context-fill objectBoundingBox left pixel = %#v, want opaque red", left)
	}
	if right.A > 20 {
		t.Fatalf("nested context-fill objectBoundingBox right pixel = %#v, want transparent shared-frame region", right)
	}
}

// objectBoundingBox context-stroke must use the outer use's whole-instance
// bounds even when stroke is recursively forwarded by a nested use.
func TestNestedUseContextStrokeObjectBoundingBoxPatternUsesOuterInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<pattern id="nested-context-stroke-bbox-pattern" patternUnits="objectBoundingBox"
				patternContentUnits="objectBoundingBox" x="0" y="0"
				width="0.5" height="1">
				<rect x="0" y="0" width="0.25" height="1" fill="red"/>
			</pattern>
			<g id="nested-context-stroke-bbox-leaf">
				<rect x="0" y="1" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
				<rect x="6" y="1" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
			</g>
			<g id="nested-context-stroke-bbox-wrapper">
				<use href="#nested-context-stroke-bbox-leaf" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#nested-context-stroke-bbox-wrapper" stroke="url(#nested-context-stroke-bbox-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 0)).(color.NRGBA)
	if left.R < 200 || left.G > 30 || left.B > 30 || left.A < 200 {
		t.Fatalf("nested context-stroke objectBoundingBox left pixel = %#v, want red-dominant stroke", left)
	}
	if right.A > 20 {
		t.Fatalf("nested context-stroke objectBoundingBox right pixel = %#v, want transparent shared-frame region", right)
	}
}

// --- Consolidated from nested_use_context_paint_skew_reflection_render_test.go ---
func TestNestedUseContextFillGradientPreservesSkewedOuterFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="1" y1="0" x2="9" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect width="8" height="2" fill="context-fill"/></g>
			<g id="wrapper"><use href="#leaf" fill="context-fill"/></g>
		</defs>
		<use href="#wrapper" transform="translate(1 1) skewX(30)" fill="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	start := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	end := color.NRGBAModel.Convert(img.At(8, 2)).(color.NRGBA)
	if start.R <= start.B || start.A < 240 {
		t.Fatalf("skewed gradient start = %#v, want opaque red-dominant", start)
	}
	if end.B <= end.R || end.A < 240 {
		t.Fatalf("skewed gradient end = %#v, want opaque blue-dominant", end)
	}
}

func TestNestedUseContextStrokeGradientPreservesReflectedOuterFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="leaf"><rect x="0.5" y="0.5" width="7" height="1" fill="none" stroke="context-stroke" stroke-width="1"/></g>
			<g id="wrapper"><use href="#leaf" stroke="context-stroke"/></g>
		</defs>
		<use href="#wrapper" transform="translate(10 1) scale(-1 1)" stroke="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	reflectedStart := color.NRGBAModel.Convert(img.At(9, 2)).(color.NRGBA)
	reflectedEnd := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
	if reflectedStart.R <= reflectedStart.B || reflectedStart.A < 180 {
		t.Fatalf("reflected gradient start = %#v, want red-dominant", reflectedStart)
	}
	if reflectedEnd.B <= reflectedEnd.R || reflectedEnd.A < 180 {
		t.Fatalf("reflected gradient end = %#v, want blue-dominant", reflectedEnd)
	}
}

// --- Consolidated from nested_use_context_paint_transform_composition_render_test.go ---
// The context paint frame includes the referencing use transform and x/y placement.
func TestNestedUseContextFillGradientComposesUseTransformAndXY(t *testing.T) {
	src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"4\">" +
		"<defs><linearGradient id=\"g\"><stop offset=\"0\" stop-color=\"red\"/><stop offset=\"1\" stop-color=\"blue\"/></linearGradient>" +
		"<g id=\"leaf\"><rect x=\"0\" y=\"1\" width=\"2\" height=\"2\" fill=\"context-fill\"/><rect x=\"6\" y=\"1\" width=\"2\" height=\"2\" fill=\"context-fill\"/></g>" +
		"<g id=\"wrapper\"><use href=\"#leaf\" fill=\"context-fill\"/></g>" +
		"<use href=\"#wrapper\" x=\"2\" y=\"0\" transform=\"scale(2 1)\" fill=\"url(#g)\"/></svg>")
	opts := DefaultOptions(); opts.Width, opts.Height = 20, 4
	img, err := Render(src, opts); if err != nil { t.Fatalf("Render() error = %v", err) }
	left := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(16, 2)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 { t.Fatalf("left pixel = %#v, want opaque red-dominant", left) }
	if right.B <= right.R || right.A < 240 { t.Fatalf("right pixel = %#v, want opaque blue-dominant", right) }
}

// context-stroke must compose the same transformed instance frame.
func TestNestedUseContextStrokeGradientComposesUseTransformAndXY(t *testing.T) {
	src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"5\">" +
		"<defs><linearGradient id=\"g\"><stop offset=\"0\" stop-color=\"red\"/><stop offset=\"1\" stop-color=\"blue\"/></linearGradient>" +
		"<g id=\"leaf\"><rect x=\"0\" y=\"1\" width=\"2\" height=\"2\" fill=\"none\" stroke=\"context-stroke\" stroke-width=\"1\"/><rect x=\"6\" y=\"1\" width=\"2\" height=\"2\" fill=\"none\" stroke=\"context-stroke\" stroke-width=\"1\"/></g>" +
		"<g id=\"wrapper\"><use href=\"#leaf\" stroke=\"context-stroke\"/></g>" +
		"<use href=\"#wrapper\" x=\"2\" y=\"0\" transform=\"scale(2 1)\" stroke=\"url(#g)\"/></svg>")
	opts := DefaultOptions(); opts.Width, opts.Height = 20, 5
	img, err := Render(src, opts); if err != nil { t.Fatalf("Render() error = %v", err) }
	left := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(16, 2)).(color.NRGBA)
	if left.R <= left.B || left.A < 200 { t.Fatalf("left stroke pixel = %#v, want red-dominant", left) }
	if right.B <= right.R || right.A < 200 { t.Fatalf("right stroke pixel = %#v, want blue-dominant", right) }
}

// --- Consolidated from nested_use_context_stroke_paint_server_coordinates_render_test.go ---
// context-stroke forwarded through a nested use must retain the original
// use-element userSpaceOnUse Gradient coordinate frame.
func TestNestedUseContextStrokeUserSpaceGradientKeepsOuterUseCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4">
		<defs>
			<linearGradient id="nested-use-context-stroke-gradient" gradientUnits="userSpaceOnUse"
				x1="1" y1="0" x2="3" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="nested-use-context-stroke-leaf" transform="translate(4 0)">
				<rect x="0" y="1.5" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="2"/>
			</g>
			<g id="nested-use-context-stroke-wrapper">
				<use href="#nested-use-context-stroke-leaf" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#nested-use-context-stroke-wrapper" stroke="url(#nested-use-context-stroke-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 200 {
		t.Fatalf("nested context-stroke userSpace Gradient pixel = %#v, want blue from outer-use coordinates", got)
	}
}

// The nested context-stroke Pattern phase is defined by the outer use
// context; the leaf's translation must not shift that phase.
func TestNestedUseContextStrokeUserSpacePatternKeepsOuterUseCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4">
		<defs>
			<pattern id="nested-use-context-stroke-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="3" height="2">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<g id="nested-use-context-stroke-pattern-leaf" transform="translate(4 0)">
				<rect x="0" y="1.5" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="2"/>
			</g>
			<g id="nested-use-context-stroke-pattern-wrapper">
				<use href="#nested-use-context-stroke-pattern-leaf" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#nested-use-context-stroke-pattern-wrapper" stroke="url(#nested-use-context-stroke-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// Outer-use x=5 is in the transparent phase; a leaf-relative shift
	// would incorrectly map it to the red stripe.
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.A > 20 {
		t.Fatalf("nested context-stroke userSpace Pattern pixel = %#v, want transparent phase", got)
	}
}
