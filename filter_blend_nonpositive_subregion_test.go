package svg2image

import "testing"

func TestSVGBlendNonPositivePrimitiveSubregionDisablesEffect(t *testing.T) {
	tests := []struct {
		name, width, height string
	}{
		{name: "zero-width", width: "0", height: "4"},
		{name: "zero-height", width: "4", height: "0"},
		{name: "negative-width", width: "-1", height: "4"},
		{name: "negative-height", width: "4", height: "-1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs>
					<filter id="disabled-blend" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" result="source"/>
						<feFlood flood-color="blue" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="normal" x="1" y="0" width="` + tc.width + `" height="` + tc.height + `"/>
					</filter>
				</defs>
				<rect width="8" height="4" fill="white" filter="url(#disabled-blend)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 8; x++ {
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Errorf("pixel at (%d,%d) = %#v, want transparent because feBlend subregion is disabled", x, y, got)
					}
				}
			}
		})
	}
}
