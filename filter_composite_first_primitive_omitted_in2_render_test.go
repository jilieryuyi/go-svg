package svg2image

import "testing"

func TestSVGCompositeFirstPrimitiveOmittedIn2DefaultsToSourceGraphic(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs><filter id="composite-first-default" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="2" color-interpolation-filters="sRGB">
			<feComposite in="SourceGraphic" operator="in"/>
		</filter></defs>
		<rect width="3" height="2" fill="red" filter="url(#composite-first-default)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 2})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want opaque red from SourceGraphic used as default in2", x, y, got)
			}
		}
	}
}
