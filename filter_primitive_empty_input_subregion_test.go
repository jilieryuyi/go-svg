package svg2image

import (
	"image"
	"testing"
)

func TestFilterPrimitiveInputRegionPreservesEmptyNamedResult(t *testing.T) {
	current := image.Rect(1, 1, 5, 5)
	filterRegion := image.Rect(0, 0, 8, 8)
	got := filterPrimitiveInputRegion(&svgNode{name: "feOffset", attrs: map[string]string{"in": "empty"}}, current, filterRegion, map[string]image.Rectangle{"empty": {}})
	if !got.Empty() { t.Fatalf("empty named input region = %v, want empty", got) }
}

func TestFilterPrimitiveInputRegionUnionsEmptyAndNonEmptyNamedResults(t *testing.T) {
	current := image.Rect(1, 1, 5, 5)
	filterRegion := image.Rect(0, 0, 8, 8)
	named := map[string]image.Rectangle{"empty": {}, "visible": image.Rect(6, 2, 8, 4)}
	primitive := &svgNode{name: "feBlend", attrs: map[string]string{"in": "empty", "in2": "visible"}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(6, 2, 8, 4)
	if got != want { t.Fatalf("union with empty named input = %v, want %v", got, want) }
}

func TestFilterPrimitiveInputRegionRetainsTransparentResultSubregion(t *testing.T) {
	filterRegion := image.Rect(0, 0, 10, 8)
	transparentButBounded := image.Rect(2, 3, 5, 6)
	got := filterPrimitiveInputRegion(&svgNode{name: "feOffset", attrs: map[string]string{"in": "transparent"}}, image.Rect(7, 1, 9, 3), filterRegion, map[string]image.Rectangle{"transparent": transparentButBounded})
	if got != transparentButBounded { t.Fatalf("transparent named result region = %v, want declared subregion %v", got, transparentButBounded) }
}

func TestFilterPrimitiveInputRegionUsesCurrentOnlyWhenNoInputResolves(t *testing.T) {
	current := image.Rect(1, 2, 4, 6)
	got := filterPrimitiveInputRegion(&svgNode{name: "feOffset"}, current, image.Rect(0, 0, 8, 8), nil)
	if got != current { t.Fatalf("implicit current region = %v, want %v", got, current) }
}
