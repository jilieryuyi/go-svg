package svg2image

import "testing"

func TestSVGBlendNoCompositeDisjointAndTransparentSourceRegions(t *testing.T) {
	tests := []struct {
		name         string
		sourceX      string
		sourceWidth  string
		sourceAlpha  string
		backdropX    string
		backdropWidth string
		check        func(t *testing.T, got [4]uint8)
	}{
		{
			name: "disjoint inputs retain source-only pixels",
			sourceX: "1", sourceWidth: "1", sourceAlpha: "0.5",
			backdropX: "3", backdropWidth: "1",
			check: func(t *testing.T, got [4]uint8) {
				if got[0] < 124 || got[0] > 132 || got[1] > 3 || got[2] > 3 || got[3] < 124 || got[3] > 132 {
					t.Errorf("source-only pixel = %v, want half-alpha red", got)
				}
			},
		},
		{
			name: "transparent source suppresses opaque backdrop",
			sourceX: "2", sourceWidth: "1", sourceAlpha: "0",
			backdropX: "2", backdropWidth: "1",
			check: func(t *testing.T, got [4]uint8) {
				if got != [4]uint8{} {
					t.Errorf("transparent-source overlap = %v, want transparent", got)
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
				<defs>
					<filter id="regions" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="` + tc.sourceAlpha + `" x="` + tc.sourceX + `" y="1" width="` + tc.sourceWidth + `" height="1" result="source"/>
						<feFlood flood-color="blue" flood-opacity="1" x="` + tc.backdropX + `" y="1" width="` + tc.backdropWidth + `" height="1" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="normal" no-composite="no-composite"/>
					</filter>
				</defs>
				<rect width="5" height="3" fill="white" filter="url(#regions)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 5, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			for y := 0; y < 3; y++ {
				for x := 0; x < 5; x++ {
					got := img.RGBAAt(x, y)
					values := [4]uint8{got.R, got.G, got.B, got.A}
					if y == 1 && x == 1 && tc.name == "disjoint inputs retain source-only pixels" {
						tc.check(t, values)
						continue
					}
					if y == 1 && x == 2 && tc.name == "transparent source suppresses opaque backdrop" {
						tc.check(t, values)
						continue
					}
					if got.A != 0 {
						t.Errorf("unexpected non-transparent pixel (%d,%d) = %#v", x, y, got)
					}
				}
			}
		})
	}
}
