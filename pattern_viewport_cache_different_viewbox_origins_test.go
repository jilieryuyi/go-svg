package svg2image

import "testing"

func TestPatternViewportCacheSeparatesSiblingViewBoxesWithDifferentOrigins(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="12" viewBox="0 0 40 12">
		<defs>
			<pattern id="origin-sensitive" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="25%" y="0"
				width="50%" height="100%">
				<rect width="2" height="100%" fill="red"/>
			</pattern>
		</defs>
		<svg x="4" y="0" width="12" height="8" viewBox="0 0 12 8">
			<rect width="12" height="8" fill="url(#origin-sensitive)"/>
		</svg>
		<svg x="24" y="0" width="12" height="8" viewBox="10 20 12 8">
			<rect x="10" y="20" width="12" height="8" fill="url(#origin-sensitive)"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 12})
	if err != nil {
		t.Fatalf("Render() failed: %v", err)
	}
	red := func(x, y int) bool {
		got := img.RGBAAt(x, y)
		return got.R >= 240 && got.A >= 240
	}
	clear := func(x, y int) bool { return img.RGBAAt(x, y).A == 0 }

	// The two nested SVGs have identical physical dimensions but different
	// viewBox origins. Their percentage-based Pattern tiles must be resolved
	// in each local coordinate system, not reused across the sibling scopes.
	for _, point := range [][2]int{{7, 3}, {13, 3}, {27, 3}, {33, 3}} {
		if !red(point[0], point[1]) {
			t.Errorf("viewBox-specific Pattern mark missing at (%d,%d): %#v",
				point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	for _, point := range [][2]int{{10, 3}, {30, 3}, {17, 3}} {
		if !clear(point[0], point[1]) {
			t.Errorf("Pattern tile leaked across different viewBox origins at (%d,%d): %#v",
				point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
}
