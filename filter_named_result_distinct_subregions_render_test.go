package svg2image

import "testing"

func TestSVGFilterNamedResultsPreserveDistinctPrimitiveSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="5">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="5"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" x="1" y="1" width="2" height="3" result="left"/>
			<feFlood flood-color="blue" x="6" y="1" width="2" height="3" result="right"/>
			<feMerge>
				<feMergeNode in="left"/>
				<feMergeNode in="right"/>
			</feMerge>
		</filter></defs>
		<rect width="9" height="5" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 5})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			if y >= 1 && y < 4 && x >= 1 && x < 3 {
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Fatalf("left result pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if y >= 1 && y < 4 && x >= 6 && x < 8 {
				if got.B < 240 || got.R > 8 || got.G > 8 || got.A < 240 {
					t.Fatalf("right result pixel (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside merged named subregions", x, y, got)
			}
		}
	}
}
