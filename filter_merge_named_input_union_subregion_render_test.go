package svg2image

import "testing"

// feMerge's default primitive subregion is the union of every feMergeNode
// input, including independently named results with disjoint bounds.
func TestSVGFilterMergeDefaultSubregionUnionsNamedInputs(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="3">
		<defs>
			<filter id="merge-two-input-union" filterUnits="userSpaceOnUse"
				x="0" y="0" width="9" height="3" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="1" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="1" result="right"/>
				<feMerge>
					<feMergeNode in="left"/>
					<feMergeNode in="right"/>
				</feMerge>
			</filter>
		</defs>
		<rect width="9" height="3" fill="white" filter="url(#merge-two-input-union)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x >= 1 && x < 3:
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Errorf("left merge pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case y == 1 && x >= 6 && x < 8:
				if got.B < 240 || got.R > 8 || got.G > 8 || got.A < 240 {
					t.Errorf("right merge pixel (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside merge input union (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}
