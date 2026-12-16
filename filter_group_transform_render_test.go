package svg2image

import "testing"

func TestSVGFilterOnTranslatedGroupUsesTargetTransformForRegion(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="6">
				<feFlood flood-color="red"/>
			</filter>
		</defs>
		<g transform="translate(4 2)" filter="url(#f)">
			<rect x="0" y="0" width="6" height="6" fill="blue"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(5, 3); got.R < 240 || got.A < 240 || got.B > 10 {
		t.Fatalf("pixel inside translated group filter region = %#v, want opaque red", got)
	}
	for _, point := range []struct{x, y int}{
		{3, 3},  // before target translation
		{10, 3}, // right edge of translated filter region
		{5, 8},  // bottom edge of translated filter region
	} {
		if got := img.RGBAAt(point.x, point.y); got.A != 0 {
			t.Errorf("pixel outside translated group filter region at (%d,%d) = %#v, want transparent", point.x, point.y, got)
		}
	}
}
