package svg2image

import "testing"

func TestContextualPatternContentCanUseHrefDerivedNestedPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base-inner" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived-inner" href="#base-inner" width="4"/>
			<pattern id="outer" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect width="0.5" height="1" fill="url(#derived-inner)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#outer)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("render contextual Pattern with href-derived nested Pattern: %v", err)
	}

	for _, x := range []int{0, 4} {
		if got := img.RGBAAt(x, 2); got.B < 240 || got.A < 240 {
			t.Errorf("href-derived nested Pattern should inherit opaque blue content at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{1, 2, 3, 5, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("derived nested Pattern should preserve inherited content width and transparent tile gaps at x=%d, got %#v", x, got)
		}
	}
}
