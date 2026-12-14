package svg2image

import "testing"

func TestPatternHrefMultiLevelViewBoxOverridesInheritedContentUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"
				patternContentUnits="objectBoundingBox">
				<rect width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" viewBox="0 0 4 2" preserveAspectRatio="none"/>
			<pattern id="leaf" href="#middle"/>
		</defs>
		<rect width="8" height="4" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// patternContentUnits comes from the base, while viewBox comes from the
	// middle. The inherited viewBox establishes the child coordinate system,
	// so the 1-unit-wide rectangle stays 1px wide instead of being scaled to
	// the full 4px object-bounding-box tile.
	for _, x := range []int{0, 4} {
		for y := 0; y < 4; y++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("viewBox content should paint the narrow inherited child at (%d,%d), got %#v", x, y, got)
			}
		}
		for _, dx := range []int{1, 2, 3} {
			if got := img.RGBAAt(x+dx, 2); got.A != 0 {
				t.Errorf("inherited patternContentUnits must not scale content under viewBox at (%d,2): %#v", x+dx, got)
			}
		}
	}
}
