package svg2image

import "testing"

func TestSVGFilterPartialBlendRegionInheritsUnionOfNamedInputs(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
		<defs>
			<filter id="partial-blend" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="2" result="right"/>
				<feBlend in="left" in2="right" x="0"/>
			</filter>
		</defs>
		<rect width="8" height="6" fill="white" filter="url(#partial-blend)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 6})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y >= 1 && y < 3 && x >= 1 && x < 3:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 { t.Errorf("left named input at (%d,%d) = %#v, want opaque red", x, y, got) }
			case y >= 1 && y < 3 && x == 6:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 { t.Errorf("right named input at (%d,%d) = %#v, want opaque blue", x, y, got) }
			default:
				if got.A != 0 { t.Errorf("pixel outside partial blend region at (%d,%d) = %#v, want transparent", x, y, got) }
			}
		}
	}
}

func TestSVGFilterPartialTileRegionUsesFilterRegionDefaults(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
		<defs>
			<filter id="partial-tile" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="tile"/>
				<feTile in="tile" x="2"/>
			</filter>
		</defs>
		<rect width="8" height="6" fill="white" filter="url(#partial-tile)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 6})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x >= 2 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 { t.Errorf("tiled pixel at (%d,%d) = %#v, want opaque red", x, y, got) }
			} else if got.A != 0 {
				t.Errorf("pixel before partial tile region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGFilterPartialMergeRegionInheritsNamedInputUnion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
		<defs>
			<filter id="partial-merge" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="top"/>
				<feFlood flood-color="blue" x="5" y="3" width="2" height="2" result="bottom"/>
				<feMerge x="0">
					<feMergeNode in="top"/>
					<feMergeNode in="bottom"/>
				</feMerge>
			</filter>
		</defs>
		<rect width="8" height="6" fill="white" filter="url(#partial-merge)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case x >= 1 && x < 3 && y >= 1 && y < 3:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("top merge input at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case x >= 5 && x < 7 && y >= 3 && y < 5:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("bottom merge input at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside partial merge region at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

func TestSVGFilterPartialCompositeRegionInheritsNamedInputUnion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
		<defs>
			<filter id="partial-composite" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="top"/>
				<feFlood flood-color="blue" x="5" y="3" width="2" height="2" result="bottom"/>
				<feComposite in="top" in2="bottom" operator="over" width="6"/>
			</filter>
		</defs>
		<rect width="8" height="6" fill="white" filter="url(#partial-composite)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case x >= 1 && x < 3 && y >= 1 && y < 3:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("top composite input at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case x >= 5 && x < 7 && y >= 3 && y < 5:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("bottom composite input at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside partial composite region at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}
