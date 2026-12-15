package svg2image

import (
	"image"
	"testing"
)

func TestFilterPrimitiveInputRegionIgnoresIn2AcrossSingleInputPrimitives(t *testing.T) {
	filterRegion := image.Rect(0, 0, 20, 20)
	currentRegion := image.Rect(2, 3, 18, 17)
	narrow := image.Rect(6, 7, 9, 11)
	named := map[string]image.Rectangle{
		"narrow": narrow,
		"SourceGraphic": filterRegion,
	}
	singleInputPrimitives := []string{
		"feGaussianBlur",
		"feColorMatrix",
		"feComponentTransfer",
		"feConvolveMatrix",
		"feMorphology",
		"feOffset",
		"feDropShadow",
		"feDiffuseLighting",
		"feSpecularLighting",
	}
	for _, name := range singleInputPrimitives {
		t.Run(name, func(t *testing.T) {
			primitive := &svgNode{
				name: name,
				attrs: map[string]string{
					"in":  "narrow",
					"in2": "SourceGraphic",
				},
			}
			got := filterPrimitiveInputRegion(primitive, currentRegion, filterRegion, named)
			if got != narrow {
				t.Fatalf("%s input region = %v, want %v; in2 is not part of this primitive's input model", name, got, narrow)
			}
		})
	}
}

func TestFilterPrimitiveInputRegionOmittedSingleInputUsesCurrent(t *testing.T) {
	filterRegion := image.Rect(0, 0, 20, 20)
	currentRegion := image.Rect(2, 3, 18, 17)
	for _, name := range []string{"feGaussianBlur", "feColorMatrix", "feComponentTransfer", "feConvolveMatrix", "feMorphology", "feOffset", "feDropShadow", "feDiffuseLighting", "feSpecularLighting"} {
		t.Run(name, func(t *testing.T) {
			got := filterPrimitiveInputRegion(&svgNode{name: name}, currentRegion, filterRegion, nil)
			if got != currentRegion {
				t.Fatalf("%s omitted-input region = %v, want CURRENT %v", name, got, currentRegion)
			}
		})
	}
}
