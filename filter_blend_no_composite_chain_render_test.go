package svg2image

import "testing"

func TestSVGBlendNoCompositeNamedResultChainingAndRegions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="3">
		<defs>
			<filter id="chain" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="2" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="multiply" no-composite="no-composite" result="first-pass"/>
				<feBlend in="first-pass" in2="backdrop" mode="screen" no-composite="no-composite"/>
			</filter>
		</defs>
		<rect width="6" height="3" fill="white" filter="url(#chain)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 6, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// The first no-composite blend is named and consumed by the next
	// primitive. The final primitive must retain the first input's alpha
	// and must not expand into the backdrop-only part of the region.
	for y := 0; y < 3; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x == 1:
				if got.A < 124 || got.A > 132 || got.R < 124 || got.R > 132 || got.G > 3 || got.B > 3 {
					t.Errorf("source-only pixel (%d,%d) = %#v, want half-alpha red", x, y, got)
				}
			case y == 1 && x == 2:
				if got.A < 124 || got.A > 132 {
					t.Errorf("overlap pixel (%d,%d) alpha = %d, want retained half source alpha", x, y, got.A)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside chained source region (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}
