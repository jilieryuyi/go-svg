package svg2image

import "testing"

func TestSVGBoundedMaskSurfaceRendersNestedClipPathAndFilter(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="36">
		<defs>
			<clipPath id="clip" clipPathUnits="userSpaceOnUse">
				<rect x="22" y="14" width="4" height="5"/>
			</clipPath>
			<filter id="shift"><feOffset dx="1" dy="0"/></filter>
			<mask id="m" maskUnits="userSpaceOnUse" x="20" y="12" width="10" height="9"
				maskContentUnits="userSpaceOnUse" mask-type="alpha">
				<g clip-path="url(#clip)">
					<rect x="20" y="12" width="8" height="9" fill="white" filter="url(#shift)"/>
				</g>
			</mask>
		</defs>
		<rect width="48" height="36" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 48, 36
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render bounded mask with nested clipPath and filter: %v", err)
	}
	for _, point := range [][2]int{{22, 14}, {24, 16}, {25, 18}} {
		if got := img.RGBAAt(point[0], point[1]).A; got != 255 {
			t.Errorf("expected visible clipped/filter output at %v, alpha=%d", point, got)
		}
	}
	for _, point := range [][2]int{{21, 16}, {26, 16}, {24, 20}, {31, 16}, {40, 30}} {
		if got := img.RGBAAt(point[0], point[1]).A; got != 0 {
			t.Errorf("expected transparent pixel outside clipped/filter output at %v, alpha=%d", point, got)
		}
	}
}
