package svg2image

import "testing"

func TestSVGMaskRegionNegativeOffsetAndOversizedObjectBoundingBoxExtent(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="14">
		<defs>
			<mask id="expanded" maskUnits="objectBoundingBox"
				x="-25%" y="-25%" width="150%" height="150%"
				maskContentUnits="objectBoundingBox">
				<rect x="0" y="0" width="1" height="1" fill="white"/>
			</mask>
			<mask id="user-region" maskUnits="userSpaceOnUse"
				x="-2" y="0" width="20" height="14"
				maskContentUnits="userSpaceOnUse">
				<rect x="-10" y="0" width="40" height="14" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="8" height="8" fill="red" mask="url(#expanded)"/>
		<rect x="14" y="2" width="8" height="8" fill="blue" mask="url(#user-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 28, 14
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(mask region boundaries): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(5, 5); got != 255 {
		t.Errorf("negative/oversized objectBoundingBox region clipped target interior: alpha=%d, want 255", got)
	}
	if got := alphaAt(16, 5); got != 255 {
		t.Errorf("userSpaceOnUse region should retain target portion inside x<=18: alpha=%d, want 255", got)
	}
	if got := alphaAt(20, 5); got != 0 {
		t.Errorf("userSpaceOnUse region should clip target portion beyond x=18: alpha=%d, want 0", got)
	}
	if got := alphaAt(25, 5); got != 0 {
		t.Errorf("outside both masked targets alpha=%d, want 0", got)
	}
}
