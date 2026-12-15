package svg2image

import "testing"

func TestSVGFilterTwoNamedInputsUseUnionAsDefaultPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
			<feFlood flood-color="blue" x="4" y="0" width="1" height="1" result="right"/>
			<feComposite in="left" in2="right" operator="arithmetic" k2="1" k3="1"/>
		</filter></defs>
		<rect width="5" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	left, middle, right := img.RGBAAt(0, 0), img.RGBAAt(2, 0), img.RGBAAt(4, 0)
	if left.R < 240 || left.B > 8 || left.A < 240 { t.Errorf("left input pixel = %#v, want opaque red", left) }
	if middle.A != 0 { t.Errorf("outside union pixel = %#v, want transparent", middle) }
	if right.B < 240 || right.R > 8 || right.A < 240 { t.Errorf("right input pixel = %#v, want opaque blue", right) }
}

func TestSVGFilterExplicitPrimitiveSubregionOverridesInputUnion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
			<feFlood flood-color="blue" x="4" y="0" width="1" height="1" result="right"/>
			<feComposite in="left" in2="right" operator="arithmetic" k4="0.25" x="0" y="0" width="5" height="1"/>
		</filter></defs>
		<rect width="5" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for x := 0; x < 5; x++ {
		got := img.RGBAAt(x, 0)
		if got.R < 62 || got.R > 66 || got.G < 62 || got.G > 66 || got.B < 62 || got.B > 66 || got.A < 62 || got.A > 66 {
			t.Errorf("explicit-region pixel x=%d = %#v, want approximately rgba(64,64,64,64)", x, got)
		}
	}
}

func TestSVGFilterEmptyNamedResultKeepsEmptyDefaultPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="1" y="0" width="0" height="1" result="empty"/>
			<feColorMatrix in="empty" type="matrix" values="1 0 0 0 0  0 1 0 0 0  0 0 1 0 0  0 0 0 1 0"/>
		</filter></defs>
		<rect width="3" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for x := 0; x < 3; x++ {
		if got := img.RGBAAt(x, 0); got.A != 0 { t.Errorf("empty-result consumer pixel x=%d = %#v, want transparent", x, got) }
	}
}
