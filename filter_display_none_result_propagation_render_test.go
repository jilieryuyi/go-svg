package svg2image

import "testing"

// A display:none primitive is absent from the filter primitive list: it must
// neither replace the current result nor publish its result name. A later
// unresolved reference consequently uses the preceding primitive result.
func TestSVGFilterDisplayNoneDoesNotPublishNamedResult(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" result="current"/>
			<feFlood flood-color="blue" display="none" result="hidden"/>
			<feMerge><feMergeNode in="hidden"/></feMerge>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.R < 250 || got.G > 5 || got.B > 5 || got.A < 250 {
		t.Fatalf("center pixel = %#v, want opaque red from preceding result", got)
	}
}
