package svg2image

import (
	"image"
	"testing"
)

func TestFilterPrimitiveInputRegionCompositeUnionsBothInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 100)
	sourceRegion := image.Rect(5, 10, 20, 30)
	backdropRegion := image.Rect(60, 65, 80, 90)
	named := map[string]image.Rectangle{
		"sourceResult":   sourceRegion,
		"backdropResult": backdropRegion,
	}
	primitive := &svgNode{
		name: "feComposite",
		attrs: map[string]string{
			"in":   "sourceResult",
			"in2":  "backdropResult",
		},
	}

	got := filterPrimitiveInputRegion(primitive, image.Rect(0, 0, 1, 1), filterRegion, named)
	want := sourceRegion.Union(backdropRegion)
	if got != want {
		t.Fatalf("composite input region = %v, want union %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionCompositeDefaultInputUnionsCurrentAndIn2(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 100)
	currentRegion := image.Rect(10, 15, 25, 35)
	backdropRegion := image.Rect(65, 70, 85, 95)
	primitive := &svgNode{
		name: "feComposite",
		attrs: map[string]string{"in2": "backdropResult"},
	}

	got := filterPrimitiveInputRegion(primitive, currentRegion, filterRegion, map[string]image.Rectangle{
		"backdropResult": backdropRegion,
	})
	want := currentRegion.Union(backdropRegion)
	if got != want {
		t.Fatalf("composite input region = %v, want union %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionCompositeClipsUnionToFilterRegion(t *testing.T) {
	filterRegion := image.Rect(0, 0, 50, 50)
	sourceRegion := image.Rect(10, 10, 70, 70)
	backdropRegion := image.Rect(40, 40, 80, 80)
	primitive := &svgNode{
		name: "feComposite",
		attrs: map[string]string{"in": "sourceResult", "in2": "backdropResult"},
	}

	got := filterPrimitiveInputRegion(primitive, image.Rectangle{}, filterRegion, map[string]image.Rectangle{
		"sourceResult":   sourceRegion,
		"backdropResult": backdropRegion,
	})
	want := sourceRegion.Union(backdropRegion).Intersect(filterRegion)
	if got != want {
		t.Fatalf("composite input region = %v, want clipped union %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionCompositePreservesEmptyNamedInput(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 100)
	currentRegion := image.Rect(10, 10, 30, 30)
	primitive := &svgNode{
		name: "feComposite",
		attrs: map[string]string{"in": "emptyResult"},
	}

	got := filterPrimitiveInputRegion(primitive, currentRegion, filterRegion, map[string]image.Rectangle{
		"emptyResult": {},
	})
	if !got.Empty() {
		t.Fatalf("composite input region = %v, want empty named-result region", got)
	}
}
