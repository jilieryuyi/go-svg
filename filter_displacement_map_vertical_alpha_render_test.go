package svg2image

import "testing"

func TestSVGDisplacementMapUsesAlphaForPositiveVerticalOffset(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="vertical-alpha-displacement" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="#8080ff" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="A"/>
			</filter>
		</defs>
		<g filter="url(#vertical-alpha-displacement)">
			<rect x="0" y="0" width="3" height="1" fill="blue"/>
			<rect x="0" y="1" width="3" height="1" fill="red"/>
			<rect x="0" y="2" width="3" height="1" fill="lime"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// R=128 is neutral on X; A=255 produces a +1px Y offset.
	got := img.RGBAAt(1, 1)
	if got.G < 245 || got.R > 10 || got.B > 10 || got.A < 245 {
		t.Fatalf("center pixel = %#v, want opaque green pixel sampled from (1,2)", got)
	}
}
