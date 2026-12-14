package svg2image

import "testing"

func TestPatternHrefInvalidTailUsesPatternInitialValues(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
		width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" href="#missing" width="50%" height="100%">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<pattern id="derived" href="#base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	// With no inherited patternUnits, the initial value is objectBoundingBox:
	// 50% of the 8px target gives a 4px tile. patternContentUnits defaults to
	// userSpaceOnUse, so the 2px child occupies half of each tile.
	for _, x := range []int{0, 1, 4, 5} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("initial-value tile should paint red at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("initial-value content coordinate system should leave tile gap at x=%d transparent, got %#v", x, got)
		}
	}
}
