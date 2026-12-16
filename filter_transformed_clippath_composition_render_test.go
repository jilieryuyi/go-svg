package svg2image

import "testing"

func TestSVGFilterOutputIsConstrainedByTransformedClipPath(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="7" viewBox="0 0 10 7">
		<defs>
			<filter id="f" x="0" y="0" width="1" height="1" filterUnits="objectBoundingBox">
				<feFlood flood-color="red"/>
			</filter>
			<clipPath id="c" clipPathUnits="userSpaceOnUse" transform="translate(1 0)">
				<rect x="1" y="1" width="2" height="4"/>
			</clipPath>
		</defs>
		<rect x="1" y="1" width="6" height="4" fill="blue"
			clip-path="url(#c)" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 7
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(2, 2); got.R < 240 || got.A < 240 || got.B > 10 {
		t.Fatalf("pixel inside transformed ClipPath and Filter output = %#v, want opaque red", got)
	}
	for _, point := range []struct{x, y int}{
		{1, 2}, // before transformed clip geometry
		{4, 2}, // after transformed clip geometry
		{5, 2}, // within target, outside clip
		{2, 5}, // below clip geometry
	} {
		if got := img.RGBAAt(point.x, point.y); got.A != 0 {
			t.Errorf("pixel outside transformed ClipPath at (%d,%d) = %#v, want transparent", point.x, point.y, got)
		}
	}
}
