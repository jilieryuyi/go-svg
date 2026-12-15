package svg2image

import "testing"

// feTile repeats the exact subregion belonging to its named input result,
// rather than using the full filter region or the latest unrelated result.
func TestSVGFilterTileUsesNamedResultSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="tile-named-region" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="1" height="1" result="tile-source"/>
				<feFlood flood-color="green" x="2" y="1" width="1" height="1" result="other"/>
				<feTile in="tile-source"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#tile-named-region)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 {
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Errorf("tiled pixel (%d,%d) = %#v, want repeated opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside tile primitive's vertical row (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
