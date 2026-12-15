package svg2image

import "testing"

func TestSVGFilterTileNamedInputWhollyOutsideFilterRegionIsTransparent(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<filter id="tile-disjoint-input" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="20" y="1" width="2" height="2" result="offscreen"/>
				<feTile in="offscreen"/>
			</filter>
		</defs>
		<rect width="8" height="5" fill="white" filter="url(#tile-disjoint-input)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("pixel tiled from disjoint named input at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGFilterTileNamedInputPartiallyOutsideFilterRegionUsesClippedSubregion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="tile-partial-input" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="#e02010" x="-2" y="1" width="4" height="2" result="partial"/>
				<feTile in="partial"/>
			</filter>
		</defs>
		<rect width="8" height="4" fill="white" filter="url(#tile-partial-input)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if y >= 1 && y < 3 {
				if got.R < 220 || got.G > 40 || got.B > 30 || got.A < 240 {
					t.Errorf("pixel in clipped named-input tile at (%d,%d) = %#v, want opaque flood color", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside clipped named-input rows at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
