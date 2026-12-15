package svg2image

import "testing"

func TestSVGFilterPrimitiveExplicitSubregionClipsFloodOutput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="lime" x="4" width="2"/>
		</filter></defs>
		<rect width="10" height="10" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if x >= 4 && x < 6 {
				if got.G < 240 || got.A < 240 || got.R > 8 || got.B > 8 {
					t.Fatalf("pixel (%d,%d) = %#v, want opaque lime inside explicit primitive subregion", x, y, got)
				}
			} else if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside explicit primitive subregion", x, y, got)
			}
		}
	}
}

func TestSVGFilterPrimitiveZeroWidthSubregionDisablesOutput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="6">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="6"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="lime" x="2" y="1" width="0" height="4"/>
		</filter></defs>
		<rect width="6" height="6" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 6, Height: 6})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 6; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent output from disabled zero-width primitive", x, y, got)
			}
		}
	}
}
