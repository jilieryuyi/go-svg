package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterMergeNodeOmittedInputUsesCurrentResultRegion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
			<feFlood flood-color="blue" x="4" y="0" width="1" height="1"/>
			<feMerge><feMergeNode in="left"/><feMergeNode/></feMerge>
		</filter></defs>
		<rect width="5" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	left, middle, right := img.RGBAAt(0, 0), img.RGBAAt(2, 0), img.RGBAAt(4, 0)
	if left.R < 240 || left.B > 8 || left.A < 240 { t.Errorf("named merge input = %#v, want opaque red", left) }
	if middle.A != 0 { t.Errorf("outside merge input union = %#v, want transparent", middle) }
	if right.B < 240 || right.R > 8 || right.A < 240 { t.Errorf("default CURRENT merge input = %#v, want opaque blue", right) }
}

func TestSVGFilterBlendOmittedPrimaryInputUsesCurrentResultRegion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
			<feFlood flood-color="blue" x="4" y="0" width="1" height="1"/>
			<feBlend in2="left" mode="normal"/>
		</filter></defs>
		<rect width="5" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	left, middle, right := img.RGBAAt(0, 0), img.RGBAAt(2, 0), img.RGBAAt(4, 0)
	if left.R < 240 || left.B > 8 || left.A < 240 { t.Errorf("explicit second blend input = %#v, want opaque red", left) }
	if middle.A != 0 { t.Errorf("outside blend input union = %#v, want transparent", middle) }
	if right.B < 240 || right.R > 8 || right.A < 240 { t.Errorf("default CURRENT blend input = %#v, want opaque blue", right) }
}

// Consolidated related SVG filter tests.
func TestFilterPrimitiveInputRegionBothBlendInputsDefaultToCurrent(t *testing.T) {
	current := image.Rect(1, 2, 4, 6)
	filterRegion := image.Rect(0, 0, 10, 10)
	primitive := &svgNode{name: "feBlend", attrs: map[string]string{}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, nil)
	if got != current { t.Fatalf("default feBlend input region = %v, want current region %v", got, current) }
}

func TestFilterPrimitiveInputRegionMultipleMergeNodesDefaultToCurrent(t *testing.T) {
	current := image.Rect(2, 1, 5, 4)
	filterRegion := image.Rect(0, 0, 10, 10)
	primitive := &svgNode{name: "feMerge", children: []*svgNode{
		{name: "feMergeNode", attrs: map[string]string{}},
		{name: "feMergeNode", attrs: map[string]string{}},
		{name: "feMergeNode", attrs: map[string]string{}},
	}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, nil)
	if got != current { t.Fatalf("multiple default feMergeNode input region = %v, want current region %v", got, current) }
}

func TestFilterPrimitiveInputRegionCurrentAndNamedMergeInputsUnion(t *testing.T) {
	current := image.Rect(1, 1, 3, 3)
	filterRegion := image.Rect(0, 0, 10, 10)
	primitive := &svgNode{name: "feMerge", children: []*svgNode{
		{name: "feMergeNode", attrs: map[string]string{}},
		{name: "feMergeNode", attrs: map[string]string{"in": "far"}},
	}}
	named := map[string]image.Rectangle{"far": image.Rect(7, 6, 9, 8)}
	want := image.Rect(1, 1, 9, 8)
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	if got != want { t.Fatalf("mixed feMergeNode input region = %v, want union %v", got, want) }
}
