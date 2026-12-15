package svg2image

import "testing"

func TestSVGUserSpaceMaskPercentageRegionUsesViewportAxes(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
		<defs>
			<mask id="viewport-region" maskUnits="userSpaceOnUse"
				x="25%" y="25%" width="50%" height="50%"
				maskContentUnits="userSpaceOnUse">
				<rect x="0" y="0" width="40" height="20" fill="white"/>
			</mask>
		</defs>
		<rect x="4" y="2" width="32" height="16" fill="green" mask="url(#viewport-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 20
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(percentage mask region): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(20, 10); got != 255 {
		t.Errorf("inside 25%%/50%% viewport region alpha=%d, want 255", got)
	}
	for _, point := range [][2]int{{8, 10}, {32, 10}, {20, 4}, {20, 16}} {
		if got := alphaAt(point[0], point[1]); got != 0 {
			t.Errorf("outside viewport-relative mask region at %v alpha=%d, want 0", point, got)
		}
	}
}
