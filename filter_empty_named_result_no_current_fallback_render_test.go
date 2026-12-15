package svg2image

import "testing"

// An explicitly defined empty named result must remain empty when consumed;
// it must not be treated like an unresolved name that falls back to CURRENT.
func TestSVGFilterEmptyNamedResultDoesNotFallbackToCurrentRegion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="3">
		<defs>
			<filter id="empty-named-result" filterUnits="userSpaceOnUse"
				x="0" y="0" width="9" height="3" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="0" height="1" result="empty"/>
				<feFlood flood-color="red" x="1" y="1" width="2" height="1"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="1" result="blue"/>
				<feFlood flood-color="lime" x="3" y="1" width="2" height="1"/>
				<feComposite in="empty" in2="blue" operator="over"/>
			</filter>
		</defs>
		<rect width="9" height="3" fill="white" filter="url(#empty-named-result)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 6 && x < 8 {
				if got.B < 240 || got.R > 8 || got.G > 8 || got.A < 240 {
					t.Errorf("blue named input pixel (%d,%d) = %#v, want opaque blue", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("pixel outside non-empty named input (%d,%d) = %#v, want transparent; empty result must not fall back to CURRENT", x, y, got)
			}
		}
	}
}
