package svg2image

import "testing"

func TestSVGFeMergeEmptyNamedNodeDoesNotWidenNonEmptyNodeRegion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="lime" x="0" y="0" width="0" height="4" result="empty"/>
			<feFlood flood-color="blue" x="5" y="0" width="3" height="4" result="right"/>
			<feMerge>
				<feMergeNode in="empty"/>
				<feMergeNode in="right"/>
			</feMerge>
		</filter></defs>
		<rect width="8" height="4" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x < 5 {
				if got.A != 0 {
					t.Fatalf("pixel (%d,%d) = %#v, want transparent outside the non-empty merge-node region", x, y, got)
				}
				continue
			}
			if got.B < 240 || got.A < 240 || got.R > 8 || got.G > 8 {
				t.Fatalf("pixel (%d,%d) = %#v, want opaque blue from the non-empty merge node", x, y, got)
			}
		}
	}
}
