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
