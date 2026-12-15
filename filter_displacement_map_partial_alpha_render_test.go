package svg2image

import "testing"

func TestSVGDisplacementMapUnpremultipliesPartialAlphaMapInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs>
			<filter id="partial-alpha-displacement" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="2" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" flood-opacity="0.5" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="A"/>
			</filter>
		</defs>
		<g filter="url(#partial-alpha-displacement)">
			<rect x="0" y="0" width="1" height="2" fill="red"/>
			<rect x="1" y="0" width="1" height="2" fill="lime"/>
			<rect x="2" y="0" width="1" height="2" fill="blue"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// The map's stored premultiplied red is about 128 at alpha 128.
	// SVG channel selection uses the unpremultiplied red value (255),
	// yielding +1px; alpha remains 128 and therefore gives zero Y offset.
	got := img.RGBAAt(0, 0)
	if got.G < 245 || got.R > 10 || got.B > 10 || got.A < 245 {
		t.Fatalf("displaced pixel = %#v, want opaque green source pixel at x=1", got)
	}
}
