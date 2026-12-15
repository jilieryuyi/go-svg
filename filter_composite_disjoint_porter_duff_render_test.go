package svg2image

import "testing"

func TestSVGCompositePorterDuffOperatorsOnDisjointInputRegions(t *testing.T) {
	tests := []struct {
		operator string
		left     bool
		right    bool
	}{
		{operator: "over", left: true, right: true},
		{operator: "in"},
		{operator: "out", left: true},
		{operator: "atop", right: true},
		{operator: "xor", left: true, right: true},
		{operator: "lighter", left: true, right: true},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
						<feFlood flood-color="blue" x="6" y="1" width="2" height="2" result="right"/>
						<feComposite in="left" in2="right" operator="` + tc.operator + `"/>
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
					case y == 1 || y == 2:
						if x >= 1 && x < 3 {
							if tc.left {
								if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
									t.Errorf("left output at (%d,%d) = %#v, want opaque red", x, y, got)
								}
							} else if got.A != 0 {
								t.Errorf("left output at (%d,%d) = %#v, want transparent", x, y, got)
							}
						} else if x >= 6 && x < 8 {
							if tc.right {
								if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
									t.Errorf("right output at (%d,%d) = %#v, want opaque blue", x, y, got)
								}
							} else if got.A != 0 {
								t.Errorf("right output at (%d,%d) = %#v, want transparent", x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("outside output at (%d,%d) = %#v, want transparent", x, y, got)
						}
					default:
						if got.A != 0 {
							t.Errorf("outside output at (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			}
		})
	}
}
