package svg2image

import "testing"

// Reusing a result name replaces both its pixels and its primitive subregion.
// A later consumer of that name must see the most recently defined result.
func TestSVGFilterNamedResultRedefinitionReplacesSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="result-redefinition" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="1" result="reused"/>
				<feFlood flood-color="blue" x="5" y="1" width="2" height="1" result="reused"/>
				<feColorMatrix in="reused" type="saturate" values="0"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#result-redefinition)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			insideLatest := x >= 5 && x < 7 && y == 1
			if insideLatest {
				// Saturation zero converts the latest blue result to opaque gray.
				if got.R < 110 || got.R > 145 || got.G < 110 || got.G > 145 ||
					got.B < 110 || got.B > 145 || got.A < 240 {
					t.Errorf("latest named-result pixel (%d,%d) = %#v, want opaque gray", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside latest named-result subregion (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
