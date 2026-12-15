package svg2image

import "testing"

func TestSVGCompositeOmittedInputsArithmeticAndLighter(t *testing.T) {
	tests := []struct {
		name      string
		operator  string
		coeffs    string
		inside    [4]uint8
		outside   [4]uint8
	}{
		{
			name: "arithmetic-uses-default-source-and-previous-result",
			operator: "arithmetic",
			coeffs: ` k3="1"`,
			inside: [4]uint8{0, 0, 255, 255},
			outside: [4]uint8{},
		},
		{
			name: "lighter-adds-default-source-and-previous-result",
			operator: "lighter",
			inside: [4]uint8{255, 0, 255, 255},
			outside: [4]uint8{255, 0, 0, 255},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
				<defs><filter id="default-inputs" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feFlood flood-color="blue" x="1" y="1" width="2" height="1" result="backdrop"/>
					<feComposite operator="` + tc.operator + `"` + tc.coeffs + `/>
				</filter></defs>
				<rect width="4" height="3" fill="red" filter="url(#default-inputs)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 4, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			for y := 0; y < 3; y++ {
				for x := 0; x < 4; x++ {
					got := img.RGBAAt(x, y)
					want := tc.outside
					if y == 1 && x >= 1 && x < 3 {
						want = tc.inside
					}
					actual := [4]uint8{got.R, got.G, got.B, got.A}
					for channel, expected := range want {
						delta := int(actual[channel]) - int(expected)
						if delta < -2 || delta > 2 {
							t.Errorf("pixel (%d,%d) = %v, want %v", x, y, actual, want)
							break
						}
					}
				}
			}
		})
	}
}
