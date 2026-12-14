package svg2image

import "testing"

func TestSVGMultiInputPrimitiveEmptyNamedIn2KeepsCurrentPixels(t *testing.T) {
	for _, primitive := range []struct {
		name string
		markup string
	}{
		{name: "feBlend", markup: `<feBlend in2="empty"/>`},
		{name: "feComposite", markup: `<feComposite in2="empty" operator="over"/>`},
		{name: "feDisplacementMap", markup: `<feDisplacementMap in2="empty" scale="0"/>`},
	} {
		t.Run(primitive.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
				<defs>
					<filter id="empty-second-input" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="0" x="1" y="1" width="2" height="2" result="empty"/>
						<feFlood flood-color="blue" x="6" y="1" width="2" height="2"/>
						` + primitive.markup + `
					</filter>
				</defs>
				<rect width="9" height="4" fill="white" filter="url(#empty-second-input)"/>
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
							t.Errorf("current input at (%d,%d) = %#v, want opaque blue", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("pixel outside current input region at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}

func TestSVGMultiInputPrimitiveZeroWidthPartialRegionIsEmpty(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
		<defs>
			<filter id="zero-width-multi-input" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="2"/>
				<feBlend in2="left" x="5" width="0"/>
			</filter>
		</defs>
		<rect width="9" height="4" fill="white" filter="url(#zero-width-multi-input)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 9, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 9; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("pixel at (%d,%d) = %#v, want transparent for zero-width primitive region", x, y, got)
			}
		}
	}
}
