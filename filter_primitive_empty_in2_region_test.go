package svg2image

import (
	"image"
	"testing"
)

func TestFilterPrimitiveMultiInputEmptyNamedIn2KeepsCurrentRegion(t *testing.T) {
	current := image.Rect(2, 3, 5, 7)
	filterRegion := image.Rect(0, 0, 10, 10)
	named := map[string]image.Rectangle{"empty": image.Rectangle{}}
	for _, name := range []string{"feBlend", "feComposite", "feDisplacementMap"} {
		t.Run(name, func(t *testing.T) {
			primitive := &svgNode{name: name, attrs: map[string]string{"in2": "empty"}}
			if got := filterPrimitiveInputRegion(primitive, current, filterRegion, named); got != current {
				t.Fatalf("region with empty named in2 = %v, want current region %v", got, current)
			}
		})
	}
}
