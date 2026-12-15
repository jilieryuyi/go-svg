package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterCompositeDefaultSubregionUnionsBothInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 10, 10)
	current := image.Rect(2, 2, 4, 4)
	named := map[string]image.Rectangle{
		"left":  image.Rect(1, 1, 3, 3),
		"right": image.Rect(6, 6, 9, 9),
	}
	primitive := &svgNode{
		name:  "feComposite",
		attrs: map[string]string{"in": "left", "in2": "right"},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(1, 1, 9, 9)
	if got != want {
		t.Fatalf("feComposite default subregion = %v, want union %v", got, want)
	}
}

func TestSVGFilterCompositeDefaultSubregionIncludesCurrentWhenInIsOmitted(t *testing.T) {
	filterRegion := image.Rect(0, 0, 10, 10)
	current := image.Rect(2, 2, 4, 4)
	named := map[string]image.Rectangle{
		"right": image.Rect(6, 6, 12, 12),
	}
	primitive := &svgNode{
		name:  "feComposite",
		attrs: map[string]string{"in2": "right"},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(2, 2, 10, 10)
	if got != want {
		t.Fatalf("feComposite default subregion = %v, want clipped union %v", got, want)
	}
}
