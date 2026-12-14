package svg2image

import "testing"

func TestSVGFilterMergeWithEmptyNamedInputKeepsNonEmptyInputRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6">
		<defs>
			<filter id="merge-empty-and-visible" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="6" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="0" height="2" result="empty"/>
				<feFlood flood-color="blue" x="7" y="2" width="2" height="2" result="visible"/>
				<feMerge><feMergeNode in="empty"/><feMergeNode in="visible"/></feMerge>
			</filter>
		</defs>
		<rect width="10" height="6" fill="white" filter="url(#merge-empty-and-visible)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 6})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 7 && x < 9 && y >= 2 && y < 4
			if inside {
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("visible merge input at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside non-empty merge input region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
