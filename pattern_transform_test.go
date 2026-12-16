package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"strings"
	"testing"
)

// Pattern transform composition, coordinate mapping, and CSS cascade tests.
func TestPatternCSSInlineTransformAcceptsImportant(t *testing.T) {
	render := func(priority string) []color.NRGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
			<defs>
				<pattern id="p" patternUnits="userSpaceOnUse" width="2" height="2"
					patternTransform="translate(0 0)" style="transform:translate(1px, 0px) PRIORITY">
					<rect width="1" height="2" fill="red"/>
				</pattern>
			</defs>
			<rect width="8" height="4" fill="url(#p)"/>
		</svg>`)
		src = []byte(strings.ReplaceAll(string(src), "PRIORITY", priority))
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 4
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(priority=%q) error = %v", priority, err)
		}
		pixels := make([]color.NRGBA, 0, 8*4)
		for y := 0; y < 4; y++ {
			for x := 0; x < 8; x++ {
				pixels = append(pixels, color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA))
			}
		}
		return pixels
	}

	want := render("")
	for _, priority := range []string{"!important", "! IMPORTANT", "!  ImPoRtAnT  "} {
		got := render(priority)
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("pixel %d differs with priority %q: got %#v, want %#v", i, priority, got[i], want[i])
			}
		}
	}
}

func TestPatternObjectBoundingBoxTransformOrderWithTranslateThenScale(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="0.5" height="1" patternTransform="translate(0.25 0) scale(2)">
				<rect width="0.25" height="1" fill="green"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="8" height="2" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []int{4, 5, 6, 7} {
		if got := img.RGBAAt(x, 2); got.G < 240 || got.A < 240 {
			t.Fatalf("post-multiplied Pattern transform should paint x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 8, 9} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("Pattern transform order should leave x=%d transparent: %#v", x, got)
		}
	}
}


// A non-uniform scale and translation do not commute. The two fixtures below
// intentionally reverse their transform-list order: with an 8-unit-wide
// object box, scale(2 1) translate(.25 0) paints the right half of the host,
// while translate(.25 0) scale(2 1) paints the middle half. These absolute
// samples guard against implementations that accidentally compare two
// equally misplaced Pattern outputs.
func TestPatternObjectBoundingBoxNonCommutingScaleTranslationOrder(t *testing.T) {
	render := func(transform string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
			<defs>
				<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
					x="0" y="0" width="0.5" height="1" patternTransform="` + transform + `">
					<rect width="0.25" height="1" fill="green"/>
				</pattern>
			</defs>
			<rect x="2" y="1" width="8" height="2" fill="url(#p)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 12, Height: 4})
		if err != nil {
			t.Fatalf("Render(%q): %v", transform, err)
		}
		return img
	}

	assertRow := func(img *image.RGBA, painted, transparent []int, label string) {
		t.Helper()
		for _, x := range painted {
			got := img.RGBAAt(x, 2)
			if got.G < 240 || got.A < 240 {
				t.Errorf("%s: expected opaque green at (%d,2), got %#v", label, x, got)
			}
		}
		for _, x := range transparent {
			got := img.RGBAAt(x, 2)
			if got.A != 0 {
				t.Errorf("%s: expected transparency at (%d,2), got %#v", label, x, got)
			}
		}
	}

	scaleThenTranslate := render("scale(2 1) translate(0.25 0)")
	translateThenScale := render("translate(0.25 0) scale(2 1)")
	assertRow(scaleThenTranslate, []int{6, 7, 8, 9}, []int{2, 3, 4, 5}, "scale then translate")
	assertRow(translateThenScale, []int{4, 5, 6, 7}, []int{2, 3, 8, 9}, "translate then scale")
	if bytes.Equal(scaleThenTranslate.Pix, translateThenScale.Pix) {
		t.Fatal("reversing non-commuting Pattern transforms produced identical pixels")
	}
}

func renderPatternTransformComposition(t *testing.T, transformAttr string) *image.RGBA {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" `+transformAttr+`>
				<rect width="1" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect width="16" height="4" fill="url(#p)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 4
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	return img
}

func assertPatternTransformCompositionPixels(t *testing.T, img *image.RGBA) {
	t.Helper()
	for _, x := range []int{2, 3, 10, 11} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Errorf("transformed tile should paint red at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{0, 1, 4, 5, 6, 7, 8, 9, 12, 13, 14, 15} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("transformed tile should leave x=%d transparent, got %#v", x, got)
		}
	}
}

func TestPatternTransformAttributeComposesTranslateThenScale(t *testing.T) {
	img := renderPatternTransformComposition(t, `patternTransform="translate(2 0) scale(2)"`)
	assertPatternTransformCompositionPixels(t, img)
}

func TestPatternCSSInlineTransformComposesTranslateThenScale(t *testing.T) {
	img := renderPatternTransformComposition(t, `style="transform: translate(2px, 0px) scale(2)"`)
	assertPatternTransformCompositionPixels(t, img)
}

func renderPatternCoordinateSystemFixture(t *testing.T, patternAttrs, child string, width, height int) *image.RGBA {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<defs><pattern id="p" `+patternAttrs+`>`+child+`</pattern></defs>
		<rect width="16" height="4" fill="url(#p)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = width, height
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	return img
}

func assertRedAndTransparentX(t *testing.T, img *image.RGBA, redX, clearX []int) {
	t.Helper()
	for _, x := range redX {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.A < 240 { t.Errorf("expected red at (%d,2), got %#v", x, got) }
	}
	for _, x := range clearX {
		got := img.RGBAAt(x, 2)
		if got.A != 0 { t.Errorf("expected transparency at (%d,2), got %#v", x, got) }
	}
}

func TestPatternTransformKeepsViewBoxContentMappingSeparateFromTilePlacement(t *testing.T) {
	img := renderPatternCoordinateSystemFixture(t,
		`patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" viewBox="0 0 2 2" patternTransform="translate(2 0)"`,
		`<rect width="1" height="2" fill="red"/>`, 16, 4)
	assertRedAndTransparentX(t, img,
		[]int{2, 3, 6, 7, 10, 11, 14, 15},
		[]int{0, 1, 4, 5, 8, 9, 12, 13})
}

func TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement(t *testing.T) {
	img := renderPatternCoordinateSystemFixture(t,
		`patternUnits="userSpaceOnUse" contentUnits="objectBoundingBox" x="0" y="0" width="4" height="4" patternTransform="translate(2 0)"`,
		`<rect width="0.125" height="1" fill="red"/>`, 16, 4)
	assertRedAndTransparentX(t, img,
		[]int{2, 3, 6, 7, 10, 11, 14, 15},
		[]int{0, 1, 4, 5, 8, 9, 12, 13})
}
