package svg2image

import "testing"

func TestSVGFilterPartialPrimitiveRegionInheritsNamedInputSubregion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
		<defs>
			<filter id="chain" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="small"/>
				<feOffset in="small" dx="2" x="3"/>
			</filter>
		</defs>
		<rect width="8" height="6" fill="blue" filter="url(#chain)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 3 && x < 5 && y >= 1 && y < 3
			if inside {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("pixel inside inherited primitive region at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside inherited primitive region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
