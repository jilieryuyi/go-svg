package svg2image

import "testing"

func TestSVGFilterBlendUsesUnionOfNamedInputSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
			<feFlood flood-color="blue" x="4" y="0" width="1" height="1" result="right"/>
			<feBlend in="left" in2="right" mode="normal"/>
		</filter></defs>
		<rect width="5" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	left, middle, right := img.RGBAAt(0, 0), img.RGBAAt(2, 0), img.RGBAAt(4, 0)
	if left.R < 240 || left.B > 8 || left.A < 240 { t.Errorf("left blend input = %#v, want opaque red", left) }
	if middle.A != 0 { t.Errorf("outside blend input union = %#v, want transparent", middle) }
	if right.B < 240 || right.R > 8 || right.A < 240 { t.Errorf("right blend input = %#v, want opaque blue", right) }
}

func TestSVGFilterMergeUsesUnionOfNamedMergeNodeSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
			<feFlood flood-color="blue" x="4" y="0" width="1" height="1" result="right"/>
			<feMerge><feMergeNode in="left"/><feMergeNode in="right"/></feMerge>
		</filter></defs>
		<rect width="5" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	left, middle, right := img.RGBAAt(0, 0), img.RGBAAt(2, 0), img.RGBAAt(4, 0)
	if left.R < 240 || left.B > 8 || left.A < 240 { t.Errorf("left merge node = %#v, want opaque red", left) }
	if middle.A != 0 { t.Errorf("outside merge-node union = %#v, want transparent", middle) }
	if right.B < 240 || right.R > 8 || right.A < 240 { t.Errorf("right merge node = %#v, want opaque blue", right) }
}
