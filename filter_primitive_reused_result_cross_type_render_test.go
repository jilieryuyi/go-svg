package svg2image

import "testing"

func TestSVGFilterRepeatedResultNameAcrossPrimitiveTypesReplacesSurfaceAndRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="replace-named-result" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="reused"/>
				<feComposite in="SourceGraphic" in2="SourceGraphic" operator="arithmetic" k4="1" x="5" y="1" width="2" height="2" result="reused"/>
				<feTile in="reused"/>
			</filter>
		</defs>
		<rect width="8" height="4" fill="white" filter="url(#replace-named-result)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G < 240 || got.B < 240 || got.A < 240 {
				t.Errorf("pixel from latest reused result at (%d,%d) = %#v, want opaque white from the replacement surface", x, y, got)
			}
		}
	}
}
