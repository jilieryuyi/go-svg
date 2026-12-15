package svg2image

import "testing"

func TestSVGUserSpaceMaskRegionComposesNestedTargetTransforms(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16">
		<defs>
			<mask id="nested-region" maskUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="8"
				maskContentUnits="userSpaceOnUse">
				<rect x="-20" y="-20" width="60" height="60" fill="white"/>
			</mask>
		</defs>
		<g transform="translate(5 1)">
			<rect x="1" y="1" width="6" height="6" fill="purple"
				transform="translate(2 0)" mask="url(#nested-region)"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 16
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(nested transformed userSpaceOnUse mask): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(9, 4); got != 255 {
		t.Errorf("pixel inside nested transformed mask region alpha=%d, want 255", got)
	}
	if got := alphaAt(12, 4); got != 0 {
		t.Errorf("pixel beyond nested transformed mask region alpha=%d, want 0", got)
	}
	if got := alphaAt(4, 4); got != 0 {
		t.Errorf("pixel at untransformed source position alpha=%d, want 0", got)
	}
}
