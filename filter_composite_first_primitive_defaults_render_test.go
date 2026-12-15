package svg2image

import "testing"

func TestSVGCompositeFirstPrimitiveDefaultsBothInputsToSourceGraphic(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
		<defs>
			<filter id="first-composite-defaults" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feComposite operator="in"/>
			</filter>
		</defs>
		<rect x="1" y="1" width="2" height="1" fill="red" filter="url(#first-composite-defaults)"/>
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
					t.Errorf("first primitive default intersection at (%d,%d) = %#v, want opaque red SourceGraphic", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("pixel outside SourceGraphic at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
