package svg2image

import "testing"

func TestSVGBoundedMaskFilterCanShiftSourceIntoMaskRegion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="36">
		<defs>
			<clipPath id="clip" clipPathUnits="userSpaceOnUse">
				<rect x="19" y="14" width="1" height="1"/>
			</clipPath>
			<filter id="shift" filterUnits="userSpaceOnUse" x="19" y="12" width="12" height="9">
				<feOffset dx="1" dy="0"/>
			</filter>
			<mask id="m" maskUnits="userSpaceOnUse" x="20" y="12" width="10" height="9"
				maskContentUnits="userSpaceOnUse" mask-type="alpha">
				<g clip-path="url(#clip)">
					<rect x="19" y="14" width="1" height="1" fill="white" filter="url(#shift)"/>
				</g>
			</mask>
		</defs>
		<rect width="48" height="36" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 48, 36
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render bounded Mask with source outside region shifted inward: %v", err)
	}
	if got := img.RGBAAt(20, 14).A; got != 255 {
		t.Fatalf("filtered source just outside Mask region should shift into pixel (20,14), alpha=%d", got)
	}
	for _, point := range [][2]int{{19, 14}, {21, 14}, {20, 13}, {20, 15}, {31, 14}} {
		if got := img.RGBAAt(point[0], point[1]).A; got != 0 {
			t.Errorf("expected transparent pixel outside shifted Mask output at %v, alpha=%d", point, got)
		}
	}
}
