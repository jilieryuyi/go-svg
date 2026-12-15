package svg2image

import (\n\t"bytes"\n\t"image"\n\t"testing"\n)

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
