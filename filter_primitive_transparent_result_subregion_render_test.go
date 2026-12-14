package svg2image

import "testing"

func TestSVGFilterTransparentNamedResultRetainsDeclaredSubregion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<filter id="transparent-result" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0" x="2" y="1" width="3" height="2" result="transparent"/>
				<feComposite in="transparent" in2="transparent" operator="arithmetic" k4="1"/>
			</filter>
		</defs>
		<rect width="8" height="5" fill="white" filter="url(#transparent-result)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 2 && x < 5 && y >= 1 && y < 3
			if inside {
				if got.R < 240 || got.G < 240 || got.B < 240 || got.A < 240 {
					t.Errorf("pixel inside transparent named result's declared region at (%d,%d) = %#v, want opaque white", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside transparent named result's declared region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
