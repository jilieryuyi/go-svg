package svg2image

import (
	"image"
	"testing"
)

func TestFilterPrimitiveInputRegionInputIndependentFamiliesUseFilterRegion(t *testing.T) {
	filterRegion := image.Rect(0, 0, 30, 24)
	currentRegion := image.Rect(4, 5, 8, 9)
	namedRegion := image.Rect(18, 12, 22, 16)
	named := map[string]image.Rectangle{
		"named": namedRegion,
		"SourceGraphic": filterRegion,
	}
	for _, name := range []string{"feFlood", "feImage", "feTurbulence", "feTile"} {
		t.Run(name, func(t *testing.T) {
			primitive := &svgNode{
				name: name,
				attrs: map[string]string{
					"in":  "named",
					"in2": "SourceGraphic",
				},
			}
			got := filterPrimitiveInputRegion(primitive, currentRegion, filterRegion, named)
			if got != filterRegion {
				t.Fatalf("%s default region = %v, want complete filter region %v", name, got, filterRegion)
			}
		})
	}
}

func TestFilterPrimitiveInputRegionDualInputFamilies(t *testing.T) {
	filterRegion := image.Rect(0, 0, 30, 24)
	currentRegion := image.Rect(2, 3, 6, 7)
	first := image.Rect(10, 4, 13, 8)
	second := image.Rect(20, 14, 25, 18)
	named := map[string]image.Rectangle{
		"first": first,
		"second": second,
	}
	tests := []struct {
		name string
		attrs map[string]string
		want image.Rectangle
	}{
		{name: "both explicit", attrs: map[string]string{"in": "first", "in2": "second"}, want: first.Union(second)},
		{name: "first omitted", attrs: map[string]string{"in2": "second"}, want: currentRegion.Union(second)},
		{name: "second omitted", attrs: map[string]string{"in": "first"}, want: first.Union(currentRegion)},
		{name: "both omitted", attrs: map[string]string{}, want: currentRegion},
	}
	for _, primitiveName := range []string{"feBlend", "feComposite", "feDisplacementMap"} {
		for _, tc := range tests {
			t.Run(primitiveName+"/"+tc.name, func(t *testing.T) {
				primitive := &svgNode{name: primitiveName, attrs: tc.attrs}
				got := filterPrimitiveInputRegion(primitive, currentRegion, filterRegion, named)
				if got != tc.want {
					t.Fatalf("%s region = %v, want %v", primitiveName, got, tc.want)
				}
			})
		}
	}
}
