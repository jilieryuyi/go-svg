package svg2image

import "testing"

func TestSharedPatternDefinitionSeparatesSameBoundsAcrossCTMs(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="4" viewBox="0 0 20 4">
		<defs>
			<pattern id="shared-ctm" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="25%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="url(#shared-ctm)"/>
		<g transform="translate(12 0)">
			<rect x="0" y="0" width="8" height="4" fill="url(#shared-ctm)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 4})
	if err != nil {
		t.Fatalf("render shared Pattern under distinct CTMs: %v", err)
	}

	// Both targets have identical local geometry and therefore identical
	// target-local Pattern content. The second target is translated by its
	// parent; its painted and transparent intervals must move with it without
	// reusing a device-space tile from the first CTM.
	for _, offset := range []int{0, 12} {
		for _, x := range []int{0, 1, 4, 5} {
			got := img.RGBAAt(offset+x, 1)
			if got.R < 240 || got.A < 240 {
				t.Errorf("expected translated target-local Pattern paint at x=%d, got %#v", offset+x, got)
			}
		}
		for _, x := range []int{2, 3, 6, 7} {
			got := img.RGBAAt(offset+x, 1)
			if got.A != 0 {
				t.Errorf("Pattern paint leaked into target-local gap at x=%d: %#v", offset+x, got)
			}
		}
	}
	for x := 8; x < 12; x++ {
		if got := img.RGBAAt(x, 1); got.A != 0 {
			t.Errorf("translated Pattern painted between targets at x=%d: %#v", x, got)
		}
	}
}
