package svg2image

import "testing"

func TestPatternViewBoxSliceClippingSurvivesTranslatedGroup(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="xMinYMid slice">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(2 1)">
			<rect width="8" height="4" fill="url(#p)"/>
		</g>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The Pattern's local slice viewport is clipped before the target's
	// translated group transform is applied to the composed paint.
	for _, x := range []int{4, 5, 8, 9} {
		got := img.RGBAAt(x, 3)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("translated slice content should paint red at (%d,3), got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7, 10, 11} {
		if got := img.RGBAAt(x, 3); got.A != 0 {
			t.Errorf("translated slice should leave (%d,3) transparent, got %#v", x, got)
		}
	}
	for _, y := range []int{0, 1, 2, 4, 5, 6, 7} {
		for x := 0; x < 12; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("translated slice should not paint outside transformed target at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}
