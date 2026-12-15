package svg2image

import (
	"image"
	"testing"
)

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
