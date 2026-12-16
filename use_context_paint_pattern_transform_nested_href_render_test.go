package svg2image

import (
	"image"
	"testing"
)

func assertUseContextPatternPixels(t *testing.T, img *image.RGBA, points []image.Point, wantRed bool) {
	t.Helper()
	for _, point := range points {
		got := img.RGBAAt(point.X, point.Y)
		if wantRed {
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("Pattern paint at %v = %#v, want opaque red", point, got)
			}
		} else if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
			t.Errorf("Pattern paint at %v = %#v, want opaque blue", point, got)
		}
	}
}

func assertUseContextPatternTransparent(t *testing.T, img *image.RGBA, points []image.Point) {
	t.Helper()
	for _, point := range points {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Errorf("Pattern gap at %v = %#v, want transparent", point, got)
		}
	}
}

func TestUseContextFillPatternTransformUsesPatternCoordinateFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				patternTransform="translate(2 0) scale(2)">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<g id="shape"><rect width="16" height="4" fill="context-fill"/></g>
		</defs>
		<use href="#shape" fill="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertUseContextPatternPixels(t, img, []image.Point{{2, 2}, {3, 2}, {10, 2}, {11, 2}}, true)
	assertUseContextPatternTransparent(t, img, []image.Point{{0, 2}, {1, 2}, {4, 2}, {8, 2}, {12, 2}, {15, 2}})
}

func TestUseContextStrokePatternTransformUsesPatternCoordinateFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				patternTransform="translate(2 0) scale(2)">
				<rect width="1" height="4" fill="blue"/>
			</pattern>
			<g id="shape"><rect x="0" y="1" width="16" height="2" fill="none"
				stroke="context-stroke" stroke-width="1"/></g>
		</defs>
		<use href="#shape" stroke="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertUseContextPatternPixels(t, img, []image.Point{{2, 1}, {3, 1}, {10, 1}, {11, 1}}, false)
	assertUseContextPatternTransparent(t, img, []image.Point{{0, 1}, {1, 1}, {4, 1}, {8, 1}, {12, 1}, {15, 1}})
}

func TestUseContextFillPatternResolvesHrefDerivedNestedPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="inner-base" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="blue"/>
			</pattern>
			<pattern id="inner-derived" href="#inner-base" width="4"/>
			<pattern id="outer" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect width="0.5" height="1" fill="url(#inner-derived)"/>
			</pattern>
			<g id="shape"><rect width="8" height="4" fill="context-fill"/></g>
		</defs>
		<use href="#shape" fill="url(#outer)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertUseContextPatternPixels(t, img, []image.Point{{0, 2}, {4, 2}}, false)
	assertUseContextPatternTransparent(t, img, []image.Point{{1, 2}, {2, 2}, {3, 2}, {5, 2}, {6, 2}, {7, 2}})
}

func TestNestedUseContextFillPatternComposesPatternAndUseTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="8">
		<defs>
			<pattern id="composed-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				patternTransform="translate(1 0) scale(2 1)">
				<rect x="0" y="0" width="1" height="4" fill="red"/>
			</pattern>
			<g id="composed-pattern-leaf">
				<rect width="8" height="4" fill="context-fill"/>
			</g>
			<g id="composed-pattern-wrapper">
				<use href="#composed-pattern-leaf" transform="scale(1.5 1)"/>
			</g>
		</defs>
		<use href="#composed-pattern-wrapper" transform="translate(2 1)"
			fill="url(#composed-context-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 8})
	if err != nil {
		t.Fatalf("Render(composed nested Pattern transforms): %v", err)
	}
	// The patternTransform maps the one-unit red stripe to two user units;
	// the nested use scales the target geometry, and the outer use translates it.
	for _, point := range []image.Point{{4, 2}, {5, 2}, {10, 2}, {11, 2}} {
		got := img.RGBAAt(point.X, point.Y)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("composed context Pattern at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range []image.Point{{2, 2}, {3, 2}, {8, 2}, {9, 2}, {14, 2}} {
		got := img.RGBAAt(point.X, point.Y)
		if got.A != 0 {
			t.Errorf("composed context Pattern gap at %v = %#v, want transparent", point, got)
		}
	}
}


func assertUseContextPatternImagesEqual(t *testing.T, want, got *image.RGBA) {
	t.Helper()
	if want.Bounds() != got.Bounds() {
		t.Fatalf("image bounds differ: direct=%v context=%v", want.Bounds(), got.Bounds())
	}
	for y := want.Bounds().Min.Y; y < want.Bounds().Max.Y; y++ {
		for x := want.Bounds().Min.X; x < want.Bounds().Max.X; x++ {
			if a, b := want.RGBAAt(x, y), got.RGBAAt(x, y); a != b {
				t.Errorf("pixel (%d,%d) differs: direct=%#v context=%#v", x, y, a, b)
				return
			}
		}
	}
}

func TestNestedUseContextFillPatternNonCommutingTransformsMatchDirectPaint(t *testing.T) {
	const pattern = `<defs>
		<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="0" y="0" width="4" height="4"
			patternTransform="translate(1 0) rotate(90) scale(2 1)">
			<rect width="1" height="4" fill="red"/>
		</pattern>
	</defs>`
	direct := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">` + pattern + `
		<g transform="translate(12 2) rotate(90) skewX(12)">
			<rect width="8" height="4" fill="url(#paint)"/>
		</g>
	</svg>`)
	context := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4"
				patternTransform="translate(1 0) rotate(90) scale(2 1)">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<g id="leaf"><rect width="8" height="4" fill="context-fill"/></g>
			<g id="wrapper"><use href="#leaf" transform="skewX(12)"/></g>
		</defs>
		<use href="#wrapper" transform="translate(12 2) rotate(90)" fill="url(#paint)"/>
	</svg>`)
	want, err := Render(direct, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render(direct Pattern paint): %v", err)
	}
	got, err := Render(context, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render(nested context-fill Pattern): %v", err)
	}
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestNestedUseContextStrokePatternNonCommutingTransformsMatchDirectPaint(t *testing.T) {
	direct := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4"
				patternTransform="translate(1 0) rotate(90) scale(2 1)">
				<rect width="1" height="4" fill="blue"/>
			</pattern>
		</defs>
		<g transform="translate(12 2) rotate(90) skewX(12)">
			<path d="M0 1 H8" fill="none" stroke="url(#paint)" stroke-width="2"/>
		</g>
	</svg>`)
	context := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4"
				patternTransform="translate(1 0) rotate(90) scale(2 1)">
				<rect width="1" height="4" fill="blue"/>
			</pattern>
			<g id="leaf"><path d="M0 1 H8" fill="none" stroke="context-stroke" stroke-width="2"/></g>
			<g id="wrapper"><use href="#leaf" transform="skewX(12)"/></g>
		</defs>
		<use href="#wrapper" transform="translate(12 2) rotate(90)" stroke="url(#paint)"/>
	</svg>`)
	want, err := Render(direct, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render(direct Pattern stroke): %v", err)
	}
	got, err := Render(context, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render(nested context-stroke Pattern): %v", err)
	}
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternHrefInheritsPatternTransformFromReferencedPattern(t *testing.T) {
	base := `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="0" y="0" width="4" height="4" patternTransform="translate(1 0) rotate(90) scale(2 1)">
		<rect width="1" height="4" fill="red"/>
	</pattern>`
	direct := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs>` + base + `
	</defs><rect x="2" y="2" width="12" height="8" fill="url(#base)"/></svg>`)
	derived := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs>` + base + `
		<pattern id="derived" href="#base"/>
	</defs><rect x="2" y="2" width="12" height="8" fill="url(#derived)"/></svg>`)
	want, err := Render(direct, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(base Pattern): %v", err)
	}
	got, err := Render(derived, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(href-derived Pattern): %v", err)
	}
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefLocalPatternTransformOverridesReferencedValue(t *testing.T) {
	const content = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="0" y="0" width="4" height="4" patternTransform="translate(1 0) rotate(90) scale(2 1)">
		<rect width="1" height="4" fill="blue"/>
	</pattern>`
	derived := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs>` + content + `
		<pattern id="derived" href="#base" patternTransform="translate(0 1) rotate(180)"/>
	</defs><rect x="2" y="2" width="12" height="8" fill="url(#derived)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="0" y="0" width="4" height="4" patternTransform="translate(0 1) rotate(180)">
			<rect width="1" height="4" fill="blue"/>
		</pattern>
	</defs><rect x="2" y="2" width="12" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(explicit Pattern transform): %v", err)
	}
	got, err := Render(derived, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(overridden href-derived Pattern): %v", err)
	}
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternHrefMultiHopInheritsTransformGeometryAndChildren(t *testing.T) {
	const defs = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="1" y="0" width="4" height="4" patternTransform="translate(1 0) rotate(90) scale(2 1)">
		<rect width="1" height="4" fill="red"/>
	</pattern>`
	direct := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs>` + defs +
		`</defs><rect x="2" y="2" width="12" height="8" fill="url(#base)"/></svg>`)
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs>` + defs + `
		<pattern id="middle" href="#base"/>
		<pattern id="leaf" href="#middle"/>
	</defs><rect x="2" y="2" width="12" height="8" fill="url(#leaf)"/></svg>`)
	want, err := Render(direct, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(base Pattern): %v", err)
	}
	got, err := Render(chained, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(two-hop href Pattern): %v", err)
	}
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefCycleTerminatesWithoutPainting(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="a" href="#b"/>
		<pattern id="b" href="#a"/>
	</defs><rect width="8" height="8" fill="url(#a)"/></svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render(cyclic Pattern href): %v", err)
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("cyclic Pattern href painted pixel (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}


func TestPatternHrefIntermediateNodeOverridesInheritedAttributes(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="0" y="0" width="4" height="4" patternTransform="translate(1 0)">
		<rect width="1" height="4" fill="red"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>` + base + `
		<pattern id="middle" href="#base" width="6" patternTransform="translate(2 0)"/>
		<pattern id="leaf" href="#middle"/>
	</defs><rect width="16" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="0" y="0" width="6" height="4" patternTransform="translate(2 0)">
			<rect width="1" height="4" fill="red"/>
		</pattern>
	</defs><rect width="16" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(explicit Pattern): %v", err) }
	got, err := Render(chained, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(intermediate override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefLeafOverridesIntermediatePatternTransform(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		width="4" height="4" patternTransform="translate(1 0)">
		<rect width="1" height="4" fill="blue"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>` + base + `
		<pattern id="middle" href="#base" patternTransform="translate(2 0)"/>
		<pattern id="leaf" href="#middle" patternTransform="translate(3 0)"/>
	</defs><rect width="16" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4" patternTransform="translate(3 0)">
			<rect width="1" height="4" fill="blue"/>
		</pattern>
	</defs><rect width="16" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(explicit Pattern): %v", err) }
	got, err := Render(chained, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(leaf override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefLeafChildrenReplaceInheritedPatternContent(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		width="4" height="4">
		<rect width="4" height="4" fill="red"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4"><defs>` + base + `
		<pattern id="middle" href="#base"/>
		<pattern id="leaf" href="#middle"><rect width="2" height="4" fill="blue"/></pattern>
	</defs><rect width="8" height="4" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4">
			<rect width="2" height="4" fill="blue"/>
		</pattern>
	</defs><rect width="8" height="4" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(explicit leaf content): %v", err) }
	got, err := Render(chained, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(leaf content override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefMiddleChildrenReplaceBasePatternContent(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		width="4" height="4">
		<rect width="4" height="4" fill="red"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4"><defs>` + base + `
		<pattern id="middle" href="#base"><rect width="1" height="4" fill="green"/></pattern>
		<pattern id="leaf" href="#middle"/>
	</defs><rect width="8" height="4" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4">
			<rect width="1" height="4" fill="green"/>
		</pattern>
	</defs><rect width="8" height="4" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(explicit middle content): %v", err) }
	got, err := Render(chained, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(middle content override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternHrefPatternUnitsOverridesIndependently(t *testing.T) {
	const base = `<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"
		x="0.25" y="0" width="0.5" height="1">
		<rect width="1" height="4" fill="red"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base" patternUnits="userSpaceOnUse"/>
	</defs><rect x="2" y="1" width="8" height="4" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="0.25" y="0" width="0.5" height="1"><rect width="1" height="4" fill="red"/></pattern>
	</defs><rect x="2" y="1" width="8" height="4" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(patternUnits override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefPatternContentUnitsOverridesIndependently(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		width="4" height="4"><rect width="1" height="4" fill="blue"/></pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base" patternContentUnits="objectBoundingBox"/>
	</defs><rect x="2" y="2" width="4" height="4" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
			width="4" height="4"><rect width="1" height="4" fill="blue"/></pattern>
	</defs><rect x="2" y="2" width="4" height="4" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(patternContentUnits override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefXOverrideDoesNotChangeOtherGeometry(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="1" y="2" width="4" height="3"><rect width="1" height="3" fill="red"/></pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base" x="3"/>
	</defs><rect width="12" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="3" y="2" width="4" height="3"><rect width="1" height="3" fill="red"/></pattern>
	</defs><rect width="12" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(x override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefYOverrideDoesNotChangeOtherGeometry(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="1" y="1" width="4" height="3"><rect width="1" height="3" fill="green"/></pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base" y="2"/>
	</defs><rect width="12" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="1" y="2" width="4" height="3"><rect width="1" height="3" fill="green"/></pattern>
	</defs><rect width="12" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(y override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefWidthOverrideDoesNotChangeOtherGeometry(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="1" y="1" width="4" height="3"><rect width="1" height="3" fill="blue"/></pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base" width="6"/>
	</defs><rect width="12" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="1" y="1" width="6" height="3"><rect width="1" height="3" fill="blue"/></pattern>
	</defs><rect width="12" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(width override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefHeightOverrideDoesNotChangeOtherGeometry(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="1" y="1" width="4" height="3"><rect width="1" height="3" fill="purple"/></pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base" height="5"/>
	</defs><rect width="12" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="1" y="1" width="4" height="5"><rect width="1" height="3" fill="purple"/></pattern>
	</defs><rect width="12" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(height override): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternHrefMultiHopMixedAttributeOverrides(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="1" y="2" width="4" height="3" patternTransform="translate(1 0)">
		<rect width="1" height="3" fill="red"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10"><defs>` + base + `
		<pattern id="middle" href="#base" y="3" width="6"/>
		<pattern id="leaf" href="#middle" x="2" height="5" patternTransform="translate(2 0)"/>
	</defs><rect width="16" height="10" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="2" y="3" width="6" height="5" patternTransform="translate(2 0)">
			<rect width="1" height="3" fill="red"/>
		</pattern>
	</defs><rect width="16" height="10" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 10})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 16, Height: 10})
	if err != nil { t.Fatalf("Render(mixed multi-hop overrides): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefInheritedViewBoxOverridesPatternContentUnits(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		width="4" height="4" viewBox="0 0 2 2" preserveAspectRatio="none">
		<rect width="1" height="2" fill="blue"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base" patternContentUnits="objectBoundingBox"/>
	</defs><rect width="12" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
			width="4" height="4" viewBox="0 0 2 2" preserveAspectRatio="none">
			<rect width="1" height="2" fill="blue"/>
		</pattern>
	</defs><rect width="12" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(inherited viewBox): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefUserSpacePercentGeometryInheritsAndResolvesInViewport(t *testing.T) {
	const base = `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
		x="25%" y="25%" width="50%" height="50%">
		<rect width="2" height="2" fill="green"/>
	</pattern>`
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>` + base + `
		<pattern id="leaf" href="#base"/>
	</defs><rect width="16" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="25%" y="25%" width="50%" height="50%">
			<rect width="2" height="2" fill="green"/>
		</pattern>
	</defs><rect width="16" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(inherited percentage geometry): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefExternalReferenceDoesNotDisableSelfContainedPattern(t *testing.T) {
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="paint" href="https://example.invalid/patterns.svg#remote"
			patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="0" y="0" width="4" height="4">
			<rect width="4" height="4" fill="orange"/>
		</pattern>
	</defs><rect width="8" height="8" fill="url(#paint)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="0" y="0" width="4" height="4"><rect width="4" height="4" fill="orange"/></pattern>
	</defs><rect width="8" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(self-contained Pattern with external href): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternHrefMissingLocalTargetPreservesOwnContent(t *testing.T) {
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="paint" href="#missing" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="red"/></pattern>
	</defs><rect width="8" height="8" fill="url(#paint)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="red"/></pattern>
	</defs><rect width="8" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(missing local target): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefSelfReferencePreservesOwnContent(t *testing.T) {
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="paint" href="#paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="blue"/></pattern>
	</defs><rect width="8" height="8" fill="url(#paint)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="blue"/></pattern>
	</defs><rect width="8" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(self-reference): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefLegacyXLinkUsedWhenSVG2HrefAbsent(t *testing.T) {
	chained := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="8" height="8"><defs>
		<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="green"/></pattern>
		<pattern id="paint" xlink:href="#base"/>
	</defs><rect width="8" height="8" fill="url(#paint)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="green"/></pattern>
	</defs><rect width="8" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(chained, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(xlink fallback): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternHrefEmptySVG2HrefDoesNotFallBackToXLink(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="8" height="8"><defs>
		<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="green"/></pattern>
		<pattern id="paint" href="" xlink:href="#base" patternUnits="userSpaceOnUse"
			patternContentUnits="userSpaceOnUse" width="4" height="4">
			<rect width="4" height="4" fill="red"/>
		</pattern>
	</defs><rect width="8" height="8" fill="url(#paint)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			width="4" height="4"><rect width="4" height="4" fill="red"/></pattern>
	</defs><rect width="8" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(explicit): %v", err) }
	got, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(empty SVG2 href): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternObjectBoundingBoxPercentagesMatchFractions(t *testing.T) {
	percent := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><defs>
		<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"
			x="10%" y="20%" width="50%" height="40%"><rect width="2" height="2" fill="purple"/></pattern>
	</defs><rect x="2" y="1" width="16" height="8" fill="url(#paint)"/></svg>`)
	fraction := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><defs>
		<pattern id="expected" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"
			x=".1" y=".2" width=".5" height=".4"><rect width="2" height="2" fill="purple"/></pattern>
	</defs><rect x="2" y="1" width="16" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(fraction, Options{Width: 20, Height: 10})
	if err != nil { t.Fatalf("Render(fraction): %v", err) }
	got, err := Render(percent, Options{Width: 20, Height: 10})
	if err != nil { t.Fatalf("Render(percent): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternNegativeObjectBoundingBoxOffsetIsAllowed(t *testing.T) {
	percent := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>
		<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
			x="-25%" y="0" width="50%" height="50%"><rect width=".5" height=".5" fill="orange"/></pattern>
	</defs><rect width="12" height="8" fill="url(#paint)"/></svg>`)
	fraction := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs>
		<pattern id="expected" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
			x="-.25" y="0" width=".5" height=".5"><rect width=".5" height=".5" fill="orange"/></pattern>
	</defs><rect width="12" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(fraction, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(fraction): %v", err) }
	got, err := Render(percent, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(negative offset): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternZeroWidthDisablesPainting(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="paint" patternUnits="userSpaceOnUse" width="0" height="4">
			<rect width="4" height="4" fill="red"/></pattern>
	</defs><rect width="8" height="8" fill="url(#paint)"/></svg>`)
	transparent := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<rect width="8" height="8" fill="none"/></svg>`)
	want, err := Render(transparent, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(transparent): %v", err) }
	got, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(zero-width Pattern): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestPatternNegativeHeightDisablesInvalidPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>
		<pattern id="paint" patternUnits="userSpaceOnUse" width="4" height="-1">
			<rect width="4" height="4" fill="red"/></pattern>
	</defs><rect width="8" height="8" fill="url(#paint)"/></svg>`)
	transparent := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<rect width="8" height="8" fill="none"/></svg>`)
	want, err := Render(transparent, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(transparent): %v", err) }
	got, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(negative-height Pattern): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternHrefInheritedPercentagesResolvePerNestedViewport(t *testing.T) {
	inherited := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16" viewBox="0 0 32 16"><defs>
		<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="25%" y="25%" width="50%" height="50%"><rect width="1" height="1" fill="red"/></pattern>
		<pattern id="shared" href="#base"/>
	</defs>
	<svg x="0" y="0" width="16" height="8" viewBox="10 20 16 8">
		<rect x="10" y="20" width="16" height="8" fill="url(#shared)"/>
	</svg>
	<svg x="16" y="0" width="16" height="8" viewBox="30 40 8 4">
		<rect x="30" y="40" width="8" height="4" fill="url(#shared)"/>
	</svg></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16" viewBox="0 0 32 16"><defs>
		<pattern id="first" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="25%" y="25%" width="50%" height="50%"><rect width="1" height="1" fill="red"/></pattern>
		<pattern id="second" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="25%" y="25%" width="50%" height="50%"><rect width="1" height="1" fill="red"/></pattern>
	</defs>
	<svg x="0" y="0" width="16" height="8" viewBox="10 20 16 8">
		<rect x="10" y="20" width="16" height="8" fill="url(#first)"/>
	</svg>
	<svg x="16" y="0" width="16" height="8" viewBox="30 40 8 4">
		<rect x="30" y="40" width="8" height="4" fill="url(#second)"/>
	</svg></svg>`)
	want, err := Render(explicit, Options{Width: 32, Height: 16})
	if err != nil { t.Fatalf("Render(explicit viewport-specific definitions): %v", err) }
	got, err := Render(inherited, Options{Width: 32, Height: 16})
	if err != nil { t.Fatalf("Render(shared inherited definition): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}
