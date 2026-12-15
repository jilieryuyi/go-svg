package svg2image

import "testing"

func TestSVGUserSpaceMaskRegionRotationDoesNotExpandToAxisAlignedBounds(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
		<defs>
			<mask id="rotated-region" maskUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="8"
				maskContentUnits="userSpaceOnUse">
				<rect x="-20" y="-20" width="60" height="60" fill="white"/>
			</mask>
		</defs>
		<rect x="-10" y="-10" width="20" height="20" fill="green"
			transform="rotate(45)" mask="url(#rotated-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 16
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(rotated userSpaceOnUse mask): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(1, 5); got != 255 {
		t.Errorf("pixel inside rotated mask quadrilateral alpha=%d, want 255", got)
	}
	if got := alphaAt(5, 1); got != 0 {
		t.Errorf("pixel in AABB but outside rotated mask quadrilateral alpha=%d, want 0", got)
	}
}
