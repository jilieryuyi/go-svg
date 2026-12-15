package svg2image

import (
	"image"
	"testing"
)

func TestFilterPrimitiveInputRegionIgnoresIrrelevantIn2(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 12)
	currentRegion := filterRegion
	narrow := image.Rect(4, 5, 7, 8)
	primitive := &svgNode{
		name: "feOffset",
		attrs: map[string]string{
			"in":  "narrow",
			"in2": "SourceGraphic",
		},
	}

	got := filterPrimitiveInputRegion(
		primitive,
		currentRegion,
		filterRegion,
		map[string]image.Rectangle{"narrow": narrow},
	)
	if got != narrow {
		t.Fatalf("single-input primitive region = %v, want %v; irrelevant in2 must not widen the input region", got, narrow)
	}
}

func TestFilterPrimitiveInputRegionStillUnionsBothBlendInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 12)
	first := image.Rect(1, 2, 3, 4)
	second := image.Rect(8, 7, 10, 9)
	primitive := &svgNode{
		name: "feBlend",
		attrs: map[string]string{
			"in":  "first",
			"in2": "second",
		},
	}

	got := filterPrimitiveInputRegion(
		primitive,
		image.Rectangle{},
		filterRegion,
		map[string]image.Rectangle{"first": first, "second": second},
	)
	want := first.Union(second)
	if got != want {
		t.Fatalf("two-input blend region = %v, want union %v", got, want)
	}
}
