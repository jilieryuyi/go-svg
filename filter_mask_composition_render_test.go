package svg2image

import "testing"

func TestSVGFilterOutputIsConstrainedByTargetMask(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs>
			<filter id="f" x="0" y="0" width="1" height="1" filterUnits="objectBoundingBox">
				<feFlood flood-color="red"/>
			</filter>
			<mask id="m" maskUnits="userSpaceOnUse" x="2" y="1" width="4" height="4" mask-type="luminance">
				<rect x="2" y="1" width="2" height="4" fill="white"/>
				<rect x="4" y="1" width="2" height="4" fill="black"/>
			</mask>
		</defs>
		<rect x="2" y="1" width="4" height="4" fill="blue" mask="url(#m)" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(2, 2); got.R < 240 || got.A < 240 || got.B > 10 {
		t.Fatalf("pixel in opaque mask half of Filter output = %#v, want opaque red", got)
	}
	for _, point := range []struct{x, y int}{
		{4, 2}, // transparent half of the mask
		{1, 2}, // outside target
		{6, 2}, // beyond target and mask
	} {
		if got := img.RGBAAt(point.x, point.y); got.A != 0 {
			t.Errorf("pixel outside opaque mask coverage at (%d,%d) = %#v, want transparent", point.x, point.y, got)
		}
	}
}
