package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterDisplacementMapDefaultSubregionUnionsBothInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 6)
	current := image.Rect(1, 1, 3, 3)
	named := map[string]image.Rectangle{
		"source": image.Rect(1, 1, 3, 3),
		"map":    image.Rect(8, 2, 11, 5),
	}
	primitive := &svgNode{
		name: "feDisplacementMap",
		attrs: map[string]string{
			"in":  "source",
			"in2": "map",
		},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(1, 1, 11, 5)
	if got != want {
		t.Fatalf("filterPrimitiveInputRegion() = %v, want union %v", got, want)
	}
}

func TestSVGFilterDisplacementMapEmptyNamedInputKeepsOtherInputRegion(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 6)
	current := image.Rect(4, 1, 6, 3)
	named := map[string]image.Rectangle{
		"empty": image.Rectangle{},
		"map":   image.Rect(8, 2, 11, 5),
	}
	primitive := &svgNode{
		name: "feDisplacementMap",
		attrs: map[string]string{
			"in":  "empty",
			"in2": "map",
		},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(8, 2, 11, 5)
	if got != want {
		t.Fatalf("filterPrimitiveInputRegion() = %v, want non-empty input region %v", got, want)
	}
}
