package svg2image

import "testing"

// SVG 2 Rendering Model §3.2.3 limits visibility's direct effect to graphics
// elements, text content elements, and the relevant text-child links. Filter
// primitive elements are not graphics elements: visibility:hidden/collapse
// must not remove a primitive from the filter primitive list.
func TestSVGFilterPrimitiveVisibilityHiddenDoesNotSuppressPrimitive(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" visibility="hidden"/>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.R < 250 || got.G > 5 || got.B > 5 || got.A < 250 {
		t.Fatalf("center pixel = %#v, want opaque red; visibility on a filter primitive does not suppress its filter operation", got)
	}
}

func TestSVGFilterPrimitiveInlineVisibilityCollapseDoesNotSuppressPrimitive(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="blue" style="visibility: collapse"/>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.R < 5 || got.G > 5 || got.B < 250 || got.A < 250 {
		t.Fatalf("center pixel = %#v, want opaque blue; inline visibility on a filter primitive does not suppress its filter operation", got)
	}
}
