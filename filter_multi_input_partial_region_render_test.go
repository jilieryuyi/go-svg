package svg2image

import "testing"

func TestSVGMultiInputPrimitiveExplicitXClipsInputRegionUnion(t *testing.T) {
	for _, primitive := range []struct {
		name string
		markup string
	}{
		{
			name: "feBlend",
			markup: `<feBlend in2="left" x="5"/>`,
		},
		{
			name: "feComposite",
			markup: `<feComposite in2="left" operator="arithmetic" k2="1" k3="1" x="5"/>`,
		},
	} {
		t.Run(primitive.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
				<defs>
					<filter id="partial-input-union" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
						<feFlood flood-color="blue" x="6" y="1" width="2" height="2"/>
						` + primitive.markup + `
					</filter>
				</defs>
				<rect width="9" height="4" fill="white" filter="url(#partial-input-union)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 9, Height: 4})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 9; x++ {
					got := img.RGBAAt(x, y)
					if x >= 6 && x < 8 && y >= 1 && y < 3 {
						if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
							t.Errorf("retained current input at (%d,%d) = %#v, want opaque blue", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("pixel outside explicit primitive region at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}
