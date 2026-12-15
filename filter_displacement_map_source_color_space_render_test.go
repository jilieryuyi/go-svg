package svg2image

import "testing"

func TestSVGFilterDisplacementMapLinearRGBOnlyConvertsMapInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs>
			<filter id="displacement-source-space" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="2" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="linearRGB">
				<feFlood flood-color="white" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="1"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter>
		</defs>
		<g filter="url(#displacement-source-space)">
			<rect x="0" y="0" width="1" height="2" fill="black"/>
			<rect x="1" y="0" width="1" height="2" fill="white"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// scale=1 and a white R channel sample the source halfway between
	// the black and white pixels. Source colors stay in their original
	// sRGB space, so the interpolated result is approximately 128, not 188.
	got := img.RGBAAt(0, 0)
	if got.R < 126 || got.R > 130 || got.G < 126 || got.G > 130 ||
		got.B < 126 || got.B > 130 || got.A < 250 {
		t.Fatalf("halfway displaced source pixel = %#v, want opaque sRGB gray near 128", got)
	}
}
