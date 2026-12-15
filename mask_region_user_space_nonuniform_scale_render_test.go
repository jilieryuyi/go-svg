package svg2image

import "testing"

func TestSVGUserSpaceMaskRegionTracksNonUniformlyScaledTarget(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14">
		<defs>
			<mask id="scaled-region" maskUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="12"
				maskContentUnits="userSpaceOnUse">
				<rect x="-20" y="-20" width="60" height="60" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="4" height="8" fill="blue"
			transform="translate(4 1) scale(2 1)" mask="url(#scaled-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 14
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(non-uniformly scaled userSpaceOnUse mask): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(9, 6); got != 255 {
		t.Errorf("scaled target inside transformed mask region alpha=%d, want 255", got)
	}
	if got := alphaAt(12, 6); got != 0 {
		t.Errorf("scaled target beyond transformed mask region alpha=%d, want 0", got)
	}
	if got := alphaAt(3, 6); got != 0 {
		t.Errorf("pre-transform source position alpha=%d, want 0", got)
	}
}
