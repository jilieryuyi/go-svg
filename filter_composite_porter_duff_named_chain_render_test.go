package svg2image

import "testing"

func TestSVGCompositeDefaultOverAndPorterDuffNamedResultChain(t *testing.T) {
	tests := []struct {
		name     string
		operator string
		want     [4]uint8
	}{
		{name: "default-over", operator: "", want: [4]uint8{128, 0, 32, 160}},
		{name: "explicit-over-chain", operator: "over", want: [4]uint8{128, 0, 32, 160}},
		{name: "xor-chain", operator: "xor", want: [4]uint8{96, 0, 32, 128}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			operatorAttribute := ""
			if tc.operator != "" {
				operatorAttribute = ` operator="` + tc.operator + `"`
			}
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
				<defs>
					<filter id="porter-duff-chain" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="source"/>
						<feFlood flood-color="blue" flood-opacity="0.25" x="1" y="1" width="1" height="1" result="backdrop"/>
						<feFlood flood-color="white" flood-opacity="0" x="1" y="1" width="1" height="1" result="transparent"/>
						<feComposite in="source" in2="backdrop"` + operatorAttribute + ` result="first"/>
						<feComposite in="first" in2="transparent" operator="over"/>
					</filter>
				</defs>
				<rect width="3" height="3" fill="white" filter="url(#porter-duff-chain)"/>
			</svg>`

			img, err := Render([]byte(source), Options{Width: 3, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := img.RGBAAt(1, 1)
			actual := [4]uint8{got.R, got.G, got.B, got.A}
			for channel, want := range tc.want {
				delta := int(actual[channel]) - int(want)
				if delta < -2 || delta > 2 {
					t.Errorf("chained pixel = %v, want %v (channel %d)", actual, tc.want, channel)
					break
				}
			}
			for y := 0; y < 3; y++ {
				for x := 0; x < 3; x++ {
					if x == 1 && y == 1 {
						continue
					}
					if outside := img.RGBAAt(x, y); outside.A != 0 {
						t.Errorf("pixel outside named-result region at (%d,%d) = %#v, want transparent", x, y, outside)
					}
				}
			}
		})
	}
}
