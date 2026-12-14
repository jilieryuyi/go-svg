package svg2image

import "testing"

func TestSharedPatternDefinitionSeparatesSameSizeTargetsAtDifferentOrigins(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="4" viewBox="0 0 20 4">
		<defs>
			<pattern id="shared-origin" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="25%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="url(#shared-origin)"/>
		<rect x="12" y="0" width="8" height="4" fill="url(#shared-origin)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	// The targets have identical dimensions but distinct object-bounding-box
	// origins. The shared Pattern must build/use the correct target context
	// for each one rather than treating equal-sized bounds as interchangeable.
	for _, x := range []int{0, 1, 4, 5, 12, 13, 16, 17} {
		if got := img.RGBAAt(x, 1); got.R < 240 || got.A < 240 {
			t.Errorf("expected target-relative Pattern content at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7, 14, 15, 18, 19} {
		if got := img.RGBAAt(x, 1); got.A != 0 {
			t.Errorf("expected target-relative Pattern gap at x=%d, got %#v", x, got)
		}
	}
}
