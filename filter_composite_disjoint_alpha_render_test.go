package svg2image

import "testing"

func TestSVGCompositePorterDuffPartiallyTransparentDisjointInputs(t *testing.T) {
	tests := []struct {
		operator       string
		sourceVisible  bool
		backdropVisible bool
	}{
		{operator: "over", sourceVisible: true, backdropVisible: true},
		{operator: "in"},
		{operator: "out", sourceVisible: true},
		{operator: "atop", backdropVisible: true},
		{operator: "xor", sourceVisible: true, backdropVisible: true},
		{operator: "lighter", sourceVisible: true, backdropVisible: true},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="2" height="2" result="source"/>
						<feFlood flood-color="blue" flood-opacity="0.25" x="6" y="1" width="2" height="2" result="backdrop"/>
						<feComposite in="source" in2="backdrop" operator="` + tc.operator + `"/>
					</filter>
				</defs>
				<rect width="9" height="4" fill="white" filter="url(#f)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 9, Height: 4})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			for y := 0; y < 4; y++ {
				for x := 0; x < 9; x++ {
					got := img.RGBAAt(x, y)
					switch {
					case y >= 1 && y < 3 && x >= 1 && x < 3:
						if tc.sourceVisible {
							if got.R < 124 || got.R > 132 || got.G > 3 || got.B > 3 || got.A < 124 || got.A > 132 {
								t.Errorf("source-only pixel at (%d,%d) = %#v, want half-alpha red", x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("source-only pixel at (%d,%d) = %#v, want transparent", x, y, got)
						}
					case y >= 1 && y < 3 && x >= 6 && x < 8:
						if tc.backdropVisible {
							if got.B < 60 || got.B > 68 || got.R > 3 || got.G > 3 || got.A < 60 || got.A > 68 {
								t.Errorf("backdrop-only pixel at (%d,%d) = %#v, want quarter-alpha blue", x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("backdrop-only pixel at (%d,%d) = %#v, want transparent", x, y, got)
						}
					default:
						if got.A != 0 {
							t.Errorf("pixel outside disjoint input regions at (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			}
		})
	}
}
