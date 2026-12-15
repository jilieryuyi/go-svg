package svg2image

import "testing"

func TestSVGBlendPrimitiveSubregionIsClippedToFilterRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="blend-filter-intersection" filterUnits="userSpaceOnUse" x="2" y="1" width="4" height="2" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" result="source"/>
				<feFlood flood-color="blue" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal" x="0" y="0" width="8" height="4"/>
			</filter>
		</defs>
		<rect width="8" height="4" fill="white" filter="url(#blend-filter-intersection)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x >= 2 && x < 6 && y >= 1 && y < 3 {
				if got.R > 15 || got.G > 15 || got.B < 240 || got.A < 240 {
					t.Errorf("pixel inside filter/primitive intersection at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside filter/primitive intersection at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
