package svg2image

import "testing"

func TestSVGCompositeArithmeticTransparentRGBSurvivesLinearColorMatrixChain(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="linearRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="red"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="blue"/>
				<feComposite in="red" in2="blue" operator="arithmetic" k2="1" k3="-1" result="zero-alpha"/>
				<feColorMatrix in="zero-alpha" type="matrix" values="
					1 0 0 0 0
					0 1 0 0 0
					0 0 1 0 0
					0 0 0 1 0" result="identity-linear"/>
				<feComposite in="identity-linear" in2="SourceGraphic" operator="arithmetic" k2="1" k4="0.25"/>
			</filter>
		</defs>
		<rect width="3" height="3" fill="white" filter="url(#f)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.A == 0 {
		t.Fatalf("pixel after transparent arithmetic -> linearRGB identity matrix -> arithmetic chain = %#v, want visible output", got)
	}
	if got.R <= got.G || got.R <= got.B {
		t.Errorf("pixel after linearRGB identity matrix chain = %#v, want red contribution to remain dominant", got)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			if x == 1 && y == 1 { continue }
			if outside := img.RGBAAt(x, y); outside.A != 0 {
				t.Errorf("pixel outside primitive region at (%d,%d) = %#v, want transparent", x, y, outside)
			}
		}
	}
}
