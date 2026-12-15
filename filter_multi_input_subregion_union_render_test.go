package svg2image

import "testing"

func assertFilterPixel(t *testing.T, img interface{ At(x, y int) interface{} }, x, y int) {
	t.Helper()
	_ = img
}

// TestSVGFilterMergeUnionsNonEmptyInputSubregions exercises the multi-input
// subregion rule through the public Render API. The two inputs occupy disjoint
// regions, so both islands must survive and the gap must remain transparent.
func TestSVGFilterMergeUnionsNonEmptyInputSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="13" height="9" primitiveUnits="userSpaceOnUse">
			<feFlood x="7" y="5" width="2" height="2" flood-color="red" result="island"/>
			<feMerge>
				<feMergeNode in="island"/>
				<feMergeNode in="SourceGraphic"/>
			</feMerge>
		</filter></defs>
		<rect x="1" y="1" width="2" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 13, Height: 9})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	for y := 0; y < 9; y++ {
		for x := 0; x < 13; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			switch {
			case x >= 1 && x < 3 && y >= 1 && y < 3:
				if r != 0xffff || g != 0xffff || b != 0xffff || a != 0xffff {
					t.Fatalf("SourceGraphic island at (%d,%d) = %#04x %#04x %#04x %#04x, want opaque white", x, y, r, g, b, a)
				}
			case x >= 7 && x < 9 && y >= 5 && y < 7:
				if r != 0xffff || g != 0 || b != 0 || a != 0xffff {
					t.Fatalf("flood island at (%d,%d) = %#04x %#04x %#04x %#04x, want opaque red", x, y, r, g, b, a)
				}
			default:
				if r != 0 || g != 0 || b != 0 || a != 0 {
					t.Fatalf("unexpected pixel outside input-subregion union at (%d,%d): %#04x %#04x %#04x %#04x", x, y, r, g, b, a)
				}
			}
		}
	}
}

// TestSVGFilterMergeMixedEmptyAndNonEmptyInputSubregions ensures an explicitly
// empty named input does not erase or widen the non-empty input's subregion.
func TestSVGFilterMergeMixedEmptyAndNonEmptyInputSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="13" height="9" primitiveUnits="userSpaceOnUse">
			<feFlood x="7" y="5" width="0" height="2" flood-color="red" result="empty"/>
			<feMerge>
				<feMergeNode in="empty"/>
				<feMergeNode in="SourceGraphic"/>
			</feMerge>
		</filter></defs>
		<rect x="1" y="1" width="2" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 13, Height: 9})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	for y := 0; y < 9; y++ {
		for x := 0; x < 13; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if x >= 1 && x < 3 && y >= 1 && y < 3 {
				if r != 0xffff || g != 0xffff || b != 0xffff || a != 0xffff {
					t.Fatalf("non-empty input lost at (%d,%d): %#04x %#04x %#04x %#04x", x, y, r, g, b, a)
				}
			} else if r != 0 || g != 0 || b != 0 || a != 0 {
				t.Fatalf("empty input widened merged subregion at (%d,%d): %#04x %#04x %#04x %#04x", x, y, r, g, b, a)
			}
		}
	}
}
