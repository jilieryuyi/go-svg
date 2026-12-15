package svg2image

import "testing"

func TestSVGDisplacementMapHalfPixelUsesBilinearInterpolation(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="half-pixel" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="1" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="#bf8080" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter>
		</defs>
		<g filter="url(#half-pixel)">
			<rect width="1" height="1" fill="red"/>
			<rect x="1" width="1" height="1" fill="lime"/>
			<rect x="2" width="1" height="1" fill="blue"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 1})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(1, 0)
	if got.R > 10 || got.G < 115 || got.G > 140 || got.B < 115 || got.B > 140 || got.A < 245 {
		t.Fatalf("half-pixel sample = %#v, want opaque ~50%% green + ~50%% blue", got)
	}
}

func TestSVGDisplacementMapFractionalSampleBlendsTransparentEdge(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="fractional-edge" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="1" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="#bf8080" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter>
		</defs>
		<g filter="url(#fractional-edge)">
			<rect width="1" height="1" fill="red"/>
			<rect x="1" width="1" height="1" fill="lime"/>
			<rect x="2" width="1" height="1" fill="blue"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 1})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(2, 0)
	// Sampling at x=2.5 combines the last opaque blue pixel with transparent
	// space outside the source bounds; premultiplied blue and alpha are halved.
	if got.R > 10 || got.G > 10 || got.B < 115 || got.B > 140 || got.A < 115 || got.A > 140 {
		t.Fatalf("fractional edge sample = %#v, want half-alpha blue", got)
	}
}
