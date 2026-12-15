package svg2image

import "testing"

func TestSVGCompositeArithmeticConstantHonorsFractionalPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
		<defs>
			<filter id="arithmetic-fractional" filterUnits="userSpaceOnUse"
				x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
				<feFlood flood-color="blue" x="4" y="2" width="1" height="1" result="right"/>
				<feComposite in="left" in2="right" operator="arithmetic"
					k4="0.25" x="1.25" y="0.25" width="2.5" height="1.5"/>
			</filter>
		</defs>
		<rect width="5" height="3" fill="white" filter="url(#arithmetic-fractional)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 3; y++ {
		for x := 0; x < 5; x++ {
			got := img.RGBAAt(x, y)
			// The constant k4 term is independent of either input's
			// disjoint bounds, but remains clipped by the primitive subregion.
			inside := x >= 1 && x < 4 && y >= 0 && y < 2
			if inside {
				for channel, value := range []uint8{got.R, got.G, got.B, got.A} {
					if value < 62 || value > 66 {
						t.Errorf("fractional arithmetic constant channel %d at (%d,%d) = %d, want approximately 64", channel, x, y, value)
					}
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside fractional arithmetic subregion at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
