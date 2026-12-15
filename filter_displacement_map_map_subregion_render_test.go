package svg2image

import "testing"

func TestSVGDisplacementMapUsesTransparentSamplesOutsideMapSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="map-subregion" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="0" width="1" height="3" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="G"
					x="0" y="0" width="3" height="3"/>
			</filter>
		</defs>
		<g filter="url(#map-subregion)">
			<rect x="0" y="0" width="1" height="3" fill="red"/>
			<rect x="1" y="0" width="1" height="3" fill="lime"/>
			<rect x="2" y="0" width="1" height="3" fill="blue"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// Outside the map subregion the map is transparent black: R=0 gives
	// -1px X displacement. Inside it, opaque red gives +1px X displacement.
	// G=0 is neutral vertically only when the map channel is 128, so use
	// the center row below to assert horizontal behavior without edge mixing.
	cases := []struct {
		x    int
		want [3]uint8
	}{
		{x: 1, want: [3]uint8{0, 0, 255}},
		{x: 2, want: [3]uint8{0, 255, 0}},
	}
	for _, tc := range cases {
		got := img.RGBAAt(tc.x, 1)
		if got.R != tc.want[0] || got.G != tc.want[1] || got.B != tc.want[2] || got.A < 245 {
			t.Errorf("pixel at (%d,1) = %#v, want opaque RGB(%d,%d,%d)", tc.x, got, tc.want[0], tc.want[1], tc.want[2])
		}
	}
	if got := img.RGBAAt(0, 1); got.A != 0 {
		t.Errorf("pixel at (0,1) = %#v, want transparent after sampling outside SourceGraphic", got)
	}
}
