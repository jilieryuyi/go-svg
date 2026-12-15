package svg2image

import "testing"

func TestSVGUserSpaceMaskRegionUsesBoundedSurfacesWithNonZeroOrigin(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48">
		<defs>
			<mask id="small-region" maskUnits="userSpaceOnUse"
				x="20" y="15" width="8" height="6"
				maskContentUnits="userSpaceOnUse">
				<rect x="-100" y="-100" width="300" height="300" fill="white"/>
			</mask>
		</defs>
		<rect x="0" y="0" width="64" height="48" fill="navy"
			mask="url(#small-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 64, 48
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(small non-zero-origin mask region): %v", err)
	}
	for _, point := range [][2]int{{20, 15}, {24, 18}, {27, 20}} {
		if got := img.RGBAAt(point[0], point[1]).A; got != 255 {
			t.Errorf("inside region at %v alpha=%d, want 255", point, got)
		}
	}
	for _, point := range [][2]int{{19, 18}, {28, 18}, {24, 14}, {24, 21}, {40, 30}} {
		if got := img.RGBAAt(point[0], point[1]).A; got != 0 {
			t.Errorf("outside region at %v alpha=%d, want 0", point, got)
		}
	}
}
