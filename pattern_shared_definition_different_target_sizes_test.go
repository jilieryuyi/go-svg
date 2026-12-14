package svg2image

import "testing"

func TestSharedPatternDefinitionRendersContentAgainstEachTargetBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="4" viewBox="0 0 20 4">
		<defs>
			<pattern id="shared" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="25%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="url(#shared)"/>
		<rect x="12" y="0" width="4" height="4" fill="url(#shared)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	// The same Pattern definition is painted onto two target boxes with
	// different widths. Its objectBoundingBox content must be recomputed for
	// each target: 25% is two user units in the first box and one in the
	// second. The user-space tile remains four units wide in both cases.
	for _, x := range []int{0, 1, 4, 5, 12} {
		if got := img.RGBAAt(x, 1); got.R < 240 || got.A < 240 {
			t.Errorf("shared Pattern should paint target-specific content at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7, 13, 14, 15} {
		if got := img.RGBAAt(x, 1); got.A != 0 {
			t.Errorf("shared Pattern should leave target-specific gap at x=%d, got %#v", x, got)
		}
	}
}
