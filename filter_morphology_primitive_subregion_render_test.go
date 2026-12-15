package svg2image

import "testing"

func TestSVGFilterMorphologyDilationIsClippedByExplicitPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="9"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feMorphology operator="dilate" radius="2" x="4" y="4" width="1" height="1"/>
		</filter></defs>
		<rect x="4" y="4" width="1" height="1" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 9})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}

	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			if x == 4 && y == 4 {
				if got.R < 240 || got.A < 240 {
					t.Fatalf("primitive-subregion pixel = %#v, want opaque red", got)
				}
			} else if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside the 1x1 primitive subregion", x, y, got)
			}
		}
	}
}
