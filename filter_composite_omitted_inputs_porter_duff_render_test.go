package svg2image

import "testing"

func TestSVGCompositeOmittedInputsAcrossPorterDuffOperators(t *testing.T) {
	tests := []struct {
		operator string
		inside   bool
		outside  bool
	}{
		{operator: "over", inside: true, outside: true},
		{operator: "in", inside: true, outside: false},
		{operator: "out", inside: false, outside: true},
		{operator: "atop", inside: true, outside: false},
		{operator: "xor", inside: false, outside: true},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
				<defs><filter id="omitted-inputs" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feFlood flood-color="blue" x="1" y="1" width="2" height="1" result="backdrop"/>
					<feComposite operator="` + tc.operator + `"/>
				</filter></defs>
				<rect width="4" height="3" fill="red" filter="url(#omitted-inputs)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 4, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 3; y++ {
				for x := 0; x < 4; x++ {
					got := img.RGBAAt(x, y)
					inside := y == 1 && x >= 1 && x < 3
					wantVisible := (inside && tc.inside) || (!inside && tc.outside)
					if wantVisible {
						if got.A < 240 {
							t.Errorf("pixel (%d,%d) = %#v, want visible output", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("pixel (%d,%d) = %#v, want transparent output", x, y, got)
					}
				}
			}
		})
	}
}
