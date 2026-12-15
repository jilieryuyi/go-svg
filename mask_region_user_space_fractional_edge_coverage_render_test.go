package svg2image

import "testing"

func TestSVGUserSpaceMaskRegionFractionalEdgesUseSubpixelCoverage(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<mask id="fractional-region" maskUnits="userSpaceOnUse"
				x="2.25" y="2" width="4.5" height="4"
				maskContentUnits="userSpaceOnUse">
				<rect x="-20" y="-20" width="60" height="60" fill="white"/>
			</mask>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="red"
			mask="url(#fractional-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(fractional userSpaceOnUse mask region): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	for _, point := range [][2]int{{4, 4}} {
		if got := alphaAt(point[0], point[1]); got != 255 {
			t.Errorf("fully covered mask-region pixel at %v alpha=%d, want 255", point, got)
		}
	}
	for _, x := range []int{2, 6} {
		got := alphaAt(x, 4)
		if got < 175 || got > 205 {
			t.Errorf("fractional horizontal boundary pixel x=%d alpha=%d, want approximately 191 (3/4 coverage)", x, got)
		}
	}
	for _, point := range [][2]int{{1, 4}, {7, 4}, {4, 1}, {4, 6}} {
		if got := alphaAt(point[0], point[1]); got != 0 {
			t.Errorf("outside fractional mask region at %v alpha=%d, want 0", point, got)
		}
	}
}
