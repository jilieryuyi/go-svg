package svg2image

import "testing"

func TestSVGDisplacementMapSignedOffsetsWithNamedInputs(t *testing.T) {
	tests := []struct {
		name      string
		mapColor  string
		want      [3]uint8
	}{
		{name: "positive offset samples right", mapColor: "red", want: [3]uint8{0, 0, 255}},
		{name: "negative offset samples left", mapColor: "black", want: [3]uint8{255, 0, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
				<defs>
					<filter id="named-displacement" filterUnits="userSpaceOnUse"
						x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
						<feOffset in="SourceGraphic" dx="0" dy="0" result="source"/>
						<feFlood flood-color="` + tt.mapColor + `" result="map"/>
						<feDisplacementMap in="source" in2="map" scale="2"
							xChannelSelector="R" yChannelSelector="A"/>
					</filter>
				</defs>
				<g filter="url(#named-displacement)">
					<rect x="0" y="0" width="1" height="3" fill="red"/>
					<rect x="1" y="0" width="1" height="3" fill="lime"/>
					<rect x="2" y="0" width="1" height="3" fill="blue"/>
				</g>
			</svg>`)
			img, err := Render(source, Options{Width: 3, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := img.RGBAAt(1, 1)
			if got.R != tt.want[0] || got.G != tt.want[1] || got.B != tt.want[2] || got.A < 250 {
				t.Fatalf("center pixel = %#v, want opaque RGB(%d,%d,%d)", got, tt.want[0], tt.want[1], tt.want[2])
			}
		})
	}
}
