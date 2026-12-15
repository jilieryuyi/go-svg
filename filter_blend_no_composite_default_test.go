package svg2image

import "testing"

func TestSVGBlendNoCompositeOmittedAndEmptyUseSourceOver(t *testing.T) {
	render := func(attribute string) [4]uint8 {
		t.Helper()
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
			<defs>
				<filter id="blend" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="source"/>
					<feFlood flood-color="blue" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="backdrop"/>
					<feBlend in="source" in2="backdrop" mode="multiply" ` + attribute + `/>
				</filter>
			</defs>
			<rect width="3" height="3" fill="white" filter="url(#blend)"/>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 3, Height: 3})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		got := img.RGBAAt(1, 1)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	want := [4]uint8{64, 0, 64, 191}
	for _, tc := range []struct {
		name      string
		attribute string
	}{
		{name: "omitted"},
		{name: "empty", attribute: `no-composite=""`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.attribute)
			for channel := range want {
				delta := int(got[channel]) - int(want[channel])
				if delta < 0 {
					delta = -delta
				}
				if delta > 4 {
					t.Errorf("channel %d = %d, want %d ± 4 (pixel %v)", channel, got[channel], want[channel], got)
				}
			}
		})
	}
}
