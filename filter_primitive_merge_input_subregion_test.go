package svg2image

import (
	"image"
	"testing"
)

func TestFilterPrimitiveInputRegionUnionsFeMergeNodeSubregions(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 8)
	current := image.Rect(1, 1, 3, 3)
	named := map[string]image.Rectangle{"left": image.Rect(2, 2, 4, 4), "right": image.Rect(8, 2, 10, 4)}
	primitive := &svgNode{name: "feMerge", children: []*svgNode{
		{name: "feMergeNode", attrs: map[string]string{"in": "left"}},
		{name: "feMergeNode", attrs: map[string]string{"in": "right"}},
	}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(2, 2, 10, 4)
	if got != want { t.Fatalf("feMerge input region = %v, want %v", got, want) }
}

func TestFilterPrimitiveInputRegionFeMergeKeepsEmptyNamedNode(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 8)
	current := image.Rect(1, 1, 3, 3)
	named := map[string]image.Rectangle{"empty": {}, "right": image.Rect(8, 2, 10, 4)}
	primitive := &svgNode{name: "feMerge", children: []*svgNode{
		{name: "feMergeNode", attrs: map[string]string{"in": "empty"}},
		{name: "feMergeNode", attrs: map[string]string{"in": "right"}},
	}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(8, 2, 10, 4)
	if got != want { t.Fatalf("feMerge with empty input region = %v, want %v", got, want) }
}

func TestFilterPrimitiveInputRegionFeMergeDefaultsOmittedNodeInputToCurrent(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 8)
	current := image.Rect(1, 1, 3, 3)
	named := map[string]image.Rectangle{"right": image.Rect(8, 2, 10, 4)}
	primitive := &svgNode{name: "feMerge", children: []*svgNode{
		{name: "feMergeNode", attrs: map[string]string{"in": "right"}},
		{name: "feMergeNode"},
	}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := current.Union(named["right"])
	if got != want { t.Fatalf("feMerge implicit current input region = %v, want %v", got, want) }
}

func TestFilterPrimitiveInputRegionFeMergeWithoutNodesFallsBackToCurrent(t *testing.T) {
	current := image.Rect(1, 1, 3, 3)
	primitive := &svgNode{name: "feMerge"}
	got := filterPrimitiveInputRegion(primitive, current, image.Rect(0, 0, 12, 8), nil)
	if got != current { t.Fatalf("empty feMerge input list region = %v, want current %v", got, current) }
}
