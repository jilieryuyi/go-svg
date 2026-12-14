package svg2image

import "testing"

func TestPatternHrefMultiLevelTransformComposesWithInheritedViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"
				viewBox="0 0 2 2">
				<rect width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" patternTransform="translate(2 0)"/>
			<pattern id="leaf" href="#middle"/>
		</defs>
		<rect width="8" height="4" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The base contributes the viewBox content mapping; the middle contributes
	// tile placement. The leaf must inherit both independently. The viewBox
	// scales the child to 2px wide, then patternTransform shifts the repeated
	// tile origin by 2px without changing the content mapping.
	for _, x := range []int{2, 3, 6, 7} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("inherited viewBox and patternTransform should paint red at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("tile placement transform should leave x=%d transparent, got %#v", x, got)
		}
	}
}
