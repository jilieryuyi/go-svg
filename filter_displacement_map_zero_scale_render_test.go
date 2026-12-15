package svg2image

import "testing"

// A zero displacement must preserve the source pixels while the implicit
// primitive region still accounts for both named inputs.
func TestSVGFilterDisplacementMapZeroScaleRendersNamedSource(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<filter id="displacement-zero-scale" filterUnits="userSpaceOnUse"
				x="0" y="0" width="10" height="4" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="white" x="6" y="1" width="2" height="1" result="map"/>
				<feDisplacementMap in="source" in2="map" scale="0"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter>
		</defs>
		<rect width="10" height="4" fill="white" filter="url(#displacement-zero-scale)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 10, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 4; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 1 && x < 3 {
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Errorf("source pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("pixel outside source result (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
