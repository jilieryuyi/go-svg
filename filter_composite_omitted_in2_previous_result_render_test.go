package svg2image

import "testing"

func TestSVGCompositeOmittedIn2UsesPreviousPrimitiveResult(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
		<defs><filter id="omitted-in2" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="blue" x="1" y="1" width="2" height="1" result="backdrop"/>
			<feComposite in="SourceGraphic" operator="in"/>
		</filter></defs>
		<rect width="4" height="3" fill="red" filter="url(#omitted-in2)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 4, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 1 && x < 3 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("pixel (%d,%d) = %#v, want opaque red SourceGraphic clipped by previous blue result", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside previous-result region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
