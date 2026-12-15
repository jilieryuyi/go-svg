package svg2image

import "testing"

func TestSVGUserSpaceMaskRegionTracksTranslatedTargetTransform(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="16">
		<defs>
			<mask id="translated-region" maskUnits="userSpaceOnUse"
				x="0" y="0" width="6" height="16"
				maskContentUnits="userSpaceOnUse">
				<rect x="-20" y="-20" width="60" height="60" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="3" width="8" height="8" fill="red"
			transform="translate(8 0)" mask="url(#translated-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 28, 16
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(transformed userSpaceOnUse mask): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(11, 6); got != 255 {
		t.Errorf("translated target inside transformed mask region alpha=%d, want 255", got)
	}
	if got := alphaAt(15, 6); got != 0 {
		t.Errorf("translated target beyond transformed mask region alpha=%d, want 0", got)
	}
	if got := alphaAt(5, 6); got != 0 {
		t.Errorf("untransformed source location alpha=%d, want 0", got)
	}
}
