package svg2image

import "testing"

func TestSVGSingleInputPrimitiveDoesNotWidenEmptyNamedRegionWithIn2(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="lime" x="0" y="0" width="0" height="8" result="empty"/>
			<feFlood flood-color="blue" x="4" y="0" width="4" height="8" result="current"/>
			<feOffset in="empty" in2="SourceGraphic" dx="0" dy="0"/>
		</filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent output from the empty named input; irrelevant in2 must not widen the primitive region", x, y, got)
			}
		}
	}
}
