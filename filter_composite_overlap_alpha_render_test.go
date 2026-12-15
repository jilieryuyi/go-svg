package svg2image

import "testing"

func TestSVGCompositePorterDuffPartiallyTransparentOverlap(t *testing.T) {
	tests := []struct {
		operator string
		sourceOnly [4]uint8
		overlap [4]uint8
		backdropOnly [4]uint8
	}{
		{operator: "over", sourceOnly: [4]uint8{128, 0, 0, 128}, overlap: [4]uint8{128, 0, 32, 160}, backdropOnly: [4]uint8{0, 0, 64, 64}},
		{operator: "in", overlap: [4]uint8{32, 0, 0, 32}},
		{operator: "out", sourceOnly: [4]uint8{128, 0, 0, 128}, overlap: [4]uint8{96, 0, 0, 96}},
		{operator: "atop", overlap: [4]uint8{32, 0, 32, 64}, backdropOnly: [4]uint8{0, 0, 64, 64}},
		{operator: "xor", sourceOnly: [4]uint8{128, 0, 0, 128}, overlap: [4]uint8{96, 0, 32, 128}, backdropOnly: [4]uint8{0, 0, 64, 64}},
		{operator: "lighter", sourceOnly: [4]uint8{128, 0, 0, 128}, overlap: [4]uint8{128, 0, 64, 192}, backdropOnly: [4]uint8{0, 0, 64, 64}},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="2" height="1" result="source"/>
						<feFlood flood-color="blue" flood-opacity="0.25" x="2" y="1" width="2" height="1" result="backdrop"/>
						<feComposite in="source" in2="backdrop" operator="` + tc.operator + `"/>
					</filter>
				</defs>
				<rect width="5" height="3" fill="white" filter="url(#f)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 5, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			assertPixel := func(x int, want [4]uint8, region string) {
				t.Helper()
				got := img.RGBAAt(x, 1)
				actual := [4]uint8{got.R, got.G, got.B, got.A}
				for channel := range want {
					delta := int(actual[channel]) - int(want[channel])
					if delta < -2 || delta > 2 {
						t.Errorf("%s pixel at x=%d = %v, want %v (channel %d)", region, x, actual, want, channel)
						return
					}
				}
			}
			assertPixel(1, tc.sourceOnly, "source-only")
			assertPixel(2, tc.overlap, "overlap")
			assertPixel(3, tc.backdropOnly, "backdrop-only")
			for y := 0; y < 3; y++ {
				for x := 0; x < 5; x++ {
					if y == 1 && x >= 1 && x <= 3 {
						continue
					}
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Errorf("pixel outside input regions at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}
