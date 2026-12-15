package svg2image

import "testing"

// SVG 2 rendering model: display:none on a referenced graphical-effect
// element does not disable the effect; display:none on a filter primitive
// child excludes that primitive from the filter primitive list.
func TestSVGFilterDisplayNoneOnReferencedFilterDoesNotDisableEffect(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" display="none" color-interpolation-filters="sRGB">
			<feFlood flood-color="red"/>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.R < 250 || got.G > 5 || got.B > 5 || got.A < 250 {
		t.Fatalf("center pixel = %#v, want opaque red from referenced filter; display:none on filter element must not disable the effect", got)
	}
}

func TestSVGFilterPrimitiveInlineStyleDisplayNoneDoesNotPublishResult(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" result="current"/>
			<feFlood flood-color="blue" style="display: none" result="hidden"/>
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
