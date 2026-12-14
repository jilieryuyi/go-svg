package svg2image

import "testing"

func TestThreeLevelContextualPatternContentKeepsNestedBoundsIsolated(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="inner" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="4">
				<rect width="0.5" height="1" fill="blue"/>
			</pattern>
			<pattern id="middle" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="4">
				<rect width="0.5" height="1" fill="url(#inner)"/>
			</pattern>
			<pattern id="outer" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect width="0.5" height="1" fill="url(#middle)"/>
			</pattern>
		</defs>
		<rect width="12" height="4" fill="url(#outer)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("render three-level contextual Pattern chain: %v", err)
	}

	for _, x := range []int{0, 4, 8} {
		if got := img.RGBAAt(x, 2); got.B < 240 || got.A < 240 {
			t.Errorf("three-level contextual Pattern should paint opaque blue at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{1, 2, 3, 5, 6, 7, 9, 10, 11} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("three-level contextual Pattern should preserve nested transparent gaps at x=%d, got %#v", x, got)
		}
	}
}
