package svg2image

import "testing"

func TestContextualPatternHrefContentUsesDerivedHostStyles(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<g fill="green">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="4" height="4">
					<rect width="25%" height="100%"/>
				</pattern>
				<pattern id="derived" href="#base"/>
				<pattern id="blue-derived" href="#base" fill="blue"/>
			</defs>
		</g>
		<rect x="0" y="0" width="8" height="4" fill="url(#derived)"/>
		<rect x="8" y="0" width="8" height="4" fill="url(#blue-derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 16, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	for _, x := range []int{0, 1, 4, 5} {
		got := img.RGBAAt(x, 2)
		if got.G < 180 || got.R > 80 || got.B > 80 || got.A < 240 {
			t.Errorf("contextual inherited content should use derived host green at x=%d; got %#v", x, got)
		}
	}
	for _, x := range []int{8, 9, 12, 13} {
		got := img.RGBAAt(x, 2)
		if got.B < 180 || got.R > 80 || got.G > 80 || got.A < 240 {
			t.Errorf("derived Pattern fill should override host green for contextual content at x=%d; got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7, 10, 11, 14, 15} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("contextual inherited tile gap should remain transparent at x=%d; got %#v", x, got)
		}
	}
}
