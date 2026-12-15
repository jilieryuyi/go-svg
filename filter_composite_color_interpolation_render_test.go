package svg2image

import "testing"

func TestSVGCompositeArithmeticHonorsFilterColorInterpolation(t *testing.T) {
	tests := []struct {
		name string
		colorSpace string
		want uint8
	}{
		{name: "explicit-sRGB", colorSpace: "sRGB", want: 64},
		{name: "explicit-linearRGB", colorSpace: "linearRGB", want: 92},
		{name: "default-linearRGB", colorSpace: "", want: 92},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			colorInterpolation := ""
			if tc.colorSpace != "" {
				colorInterpolation = ` color-interpolation-filters="` + tc.colorSpace + `"`
			}
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="2" height="2" primitiveUnits="userSpaceOnUse"` + colorInterpolation + `>
						<feFlood flood-color="#808080" result="gray"/>
						<feFlood flood-color="black" result="black"/>
						<feComposite in="gray" in2="black" operator="arithmetic" k2="0.5" k3="0.5"/>
					</filter>
				</defs>
				<rect width="2" height="2" fill="white" filter="url(#f)"/>
			</svg>`

			img, err := Render([]byte(source), Options{Width: 2, Height: 2})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := img.RGBAAt(0, 0)
			if got.A < 250 {
				t.Fatalf("pixel alpha = %d, want opaque arithmetic output", got.A)
			}
			for channel, value := range []uint8{got.R, got.G, got.B} {
				delta := int(value) - int(tc.want)
				if delta < -2 || delta > 2 {
					t.Errorf("channel %d = %d, want approximately %d for %s", channel, value, tc.want, tc.name)
				}
			}
		})
	}
}
