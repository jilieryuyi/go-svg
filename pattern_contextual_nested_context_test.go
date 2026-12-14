package svg2image

import "testing"

func TestContextualPatternContentCanUseNestedContextualPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="inner" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="4">
				<rect width="0.5" height="1" fill="blue"/>
			</pattern>
			<pattern id="outer" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect width="0.5" height="1" fill="url(#inner)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#outer)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("render nested contextual Patterns: %v", err)
	}

	for _, x := range []int{0, 4} {
		if got := img.RGBAAt(x, 2); got.B < 240 || got.A < 240 {
			t.Errorf("nested contextual Pattern should paint opaque blue at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{1, 2, 3, 5, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("nested contextual Pattern should preserve target-local content and tile gaps at x=%d, got %#v", x, got)
		}
	}
}
