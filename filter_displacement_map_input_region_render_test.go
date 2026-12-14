package svg2image

import "testing"

func TestSVGDisplacementMapOmittedInputWithDisjointMapRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
		<defs>
			<filter id="displacement-map-input-union" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="6" y="1" width="2" height="2" result="map"/>
				<feFlood flood-color="blue" x="1" y="1" width="2" height="2"/>
				<feDisplacementMap in2="map" scale="0"/>
			</filter>
		</defs>
		<rect width="9" height="4" fill="white" filter="url(#displacement-map-input-union)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 9, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			if x >= 1 && x < 3 && y >= 1 && y < 3 {
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("displacement source at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside displacement source at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
