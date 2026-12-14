package svg2image

import "testing"

func TestPatternHrefMultiLevelInheritanceCombinesNearestAttributesAndBaseChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" width="2"/>
			<pattern id="leaf" href="#middle"/>
		</defs>
		<rect width="8" height="4" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	for _, x := range []int{0, 1, 2, 3, 4, 7} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("multi-level Pattern should inherit nearest width and base children; pixel x=%d = %#v", x, got)
		}
	}
}
