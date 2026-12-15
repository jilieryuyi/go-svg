package svg2image

import "testing"

// Standard filter inputs take precedence over a result attribute with the
// same spelling. Whitespace around the result value is normalized before
// publication, so " SourceGraphic " must not shadow the reserved input.
func TestSVGFilterResultCannotShadowReservedSourceGraphic(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" result=" SourceGraphic "/>
			<feMerge><feMergeNode in=" SourceGraphic "/></feMerge>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.R < 5 || got.G < 250 || got.B > 5 || got.A < 250 {
		t.Fatalf("center pixel = %#v, want opaque lime SourceGraphic; a result must not shadow the reserved keyword", got)
	}
}
