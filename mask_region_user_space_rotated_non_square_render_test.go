package svg2image

import "testing"

func TestSVGUserSpaceMaskRegionRotatedNonSquareBounds(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
		<defs>
			<mask id="rotated-nonsquare" maskUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="3"
				maskContentUnits="userSpaceOnUse">
				<rect x="-40" y="-40" width="100" height="100" fill="white"/>
			</mask>
		</defs>
		<rect x="-20" y="-20" width="56" height="56" fill="orange"
			transform="rotate(30 8 8)" mask="url(#rotated-nonsquare)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 16
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(rotated non-square userSpaceOnUse mask): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(7, 1); got != 255 {
		t.Errorf("pixel inside rotated non-square region alpha=%d, want 255", got)
	}
	if got := alphaAt(4, 1); got != 0 {
		t.Errorf("pixel in rotated region AABB but outside quadrilateral alpha=%d, want 0", got)
	}
}
