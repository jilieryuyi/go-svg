package svg2image

import "testing"

func TestSVGCompositeArithmeticOmittedCoefficientsDefaultToZero(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs><filter id="arithmetic-zero-defaults" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="2" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="blue" result="backdrop"/>
			<feComposite operator="arithmetic"/>
		</filter></defs>
		<rect width="3" height="2" fill="red" filter="url(#arithmetic-zero-defaults)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 3, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("pixel (%d,%d) = %#v, want transparent output when k1-k4 are omitted", x, y, got)
			}
		}
	}
}
