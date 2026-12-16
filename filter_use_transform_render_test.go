package svg2image

import "testing"

func TestSVGFilterOnTransformedUseTracksInstancePlacement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<rect id="shape" width="4" height="4" fill="blue"/>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<feFlood flood-color="red"/>
			</filter>
		</defs>
		<use href="#shape" x="3" y="2" transform="translate(2 1)" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(6, 4); got.R < 240 || got.A < 240 || got.B > 10 {
		t.Fatalf("pixel inside transformed use Filter region = %#v, want opaque red", got)
	}
	for _, point := range []struct{x, y int}{
		{3, 4},  // before use x plus transform
		{10, 4}, // beyond the translated four-unit region
		{6, 9},  // below the translated four-unit region
	} {
		if got := img.RGBAAt(point.x, point.y); got.A != 0 {
			t.Errorf("pixel outside transformed use Filter region at (%d,%d) = %#v, want transparent", point.x, point.y, got)
		}
	}
}
