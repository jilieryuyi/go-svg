package svg2image

import "testing"

func TestSVGCompositeNonArithmeticIgnoresMalformedArithmeticCoefficients(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs><filter id="ignored-arithmetic-coefficients" filterUnits="userSpaceOnUse" x="0" y="0" width="2" height="2" primitiveUnits="userSpaceOnUse">
			<feComposite in="SourceGraphic" in2="SourceGraphic" operator="over" k1="not-a-number" k2="NaN" k3="Infinity" k4="-Infinity"/>
		</filter></defs>
		<rect width="2" height="2" fill="red" filter="url(#ignored-arithmetic-coefficients)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v; arithmetic coefficients must not affect non-arithmetic operators", err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want opaque red; malformed arithmetic coefficients must be ignored", x, y, got)
			}
		}
	}
}
