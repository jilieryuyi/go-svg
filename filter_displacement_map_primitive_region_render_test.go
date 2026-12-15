package svg2image

import "testing"

func TestSVGDisplacementMapClipsOutputToPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="displacement-output-region" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="white" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="G"
					x="1" y="1" width="1" height="1"/>
			</filter>
		</defs>
		<g filter="url(#displacement-output-region)">
			<rect width="1" height="1" fill="red"/>
			<rect x="1" width="1" height="1" fill="lime"/>
			<rect x="2" width="1" height="1" fill="blue"/>
			<rect y="1" width="1" height="1" fill="yellow"/>
			<rect x="1" y="1" width="1" height="1" fill="cyan"/>
			<rect x="2" y="1" width="1" height="1" fill="magenta"/>
			<rect y="2" width="1" height="1" fill="black"/>
			<rect x="1" y="2" width="1" height="1" fill="white"/>
			<rect x="2" y="2" width="1" height="1" fill="orange"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			got := img.RGBAAt(x, y)
			if x == 1 && y == 1 {
				if got.R < 245 || got.G < 155 || got.G > 175 || got.B > 10 || got.A < 245 {
					t.Errorf("primitive-region pixel = %#v, want opaque orange sampled from (2,2)", got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside primitive subregion at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGDisplacementMapTransparentMapPixelUsesZeroChannels(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="transparent-map-pixel" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="white" result="opaque-map"/>
				<feFlood flood-color="red" flood-opacity="0" x="1" y="1" width="1" height="1" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="A"/>
			</filter>
		</defs>
		<g filter="url(#transparent-map-pixel)">
			<rect width="1" height="1" fill="red"/>
			<rect x="1" width="1" height="1" fill="lime"/>
			<rect x="2" width="1" height="1" fill="blue"/>
			<rect y="1" width="1" height="1" fill="yellow"/>
			<rect x="1" y="1" width="1" height="1" fill="cyan"/>
			<rect x="2" y="1" width="1" height="1" fill="magenta"/>
			<rect y="2" width="1" height="1" fill="black"/>
			<rect x="1" y="2" width="1" height="1" fill="white"/>
			<rect x="2" y="2" width="1" height="1" fill="orange"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// At (1,1), alpha is zero, so both selected channels are zero.
	// scale=2 therefore samples one pixel up and left: the red source pixel.
	got := img.RGBAAt(1, 1)
	if got.R < 245 || got.G > 10 || got.B > 10 || got.A < 245 {
		t.Fatalf("center pixel = %#v, want opaque red sampled from (0,0)", got)
	}
}
