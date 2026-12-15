package svg2image

import (
	"image"
	"testing"
)

func TestFilterPrimitiveInputRegionBackdropInputsCoverFilterRegion(t *testing.T) {
	current := image.Rect(2, 2, 3, 3)
	filterRegion := image.Rect(0, 0, 12, 8)
	named := map[string]image.Rectangle{
		"small": image.Rect(5, 3, 7, 5),
		"empty": image.Rectangle{},
	}

	tests := []struct {
		name      string
		primitive *svgNode
	}{
		{
			name: "feBlend BackgroundAlpha plus named result",
			primitive: &svgNode{name: "feBlend", attrs: map[string]string{
				"in": "BackgroundAlpha", "in2": "small",
			}},
		},
		{
			name: "feComposite BackgroundImage plus empty named result",
			primitive: &svgNode{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "empty",
			}},
			},
		{
			name: "feDisplacementMap BackgroundAlpha plus named result",
			primitive: &svgNode{name: "feDisplacementMap", attrs: map[string]string{
				"in": "small", "in2": "BackgroundAlpha",
			}},
		},
		{
			name: "feMerge BackgroundImage plus named result",
			primitive: &svgNode{name: "feMerge", children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "small"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
			}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := filterPrimitiveInputRegion(tc.primitive, current, filterRegion, named)
			if got != filterRegion {
				t.Fatalf("filterPrimitiveInputRegion() = %v, want full filter region %v", got, filterRegion)
			}
		})
	}
}

func TestFilterPrimitiveInputRegionBackdropOnlyRemainsFullWhenNamedInputIsEmpty(t *testing.T) {
	filterRegion := image.Rect(1, 2, 9, 7)
	for _, input := range []string{"BackgroundImage", "BackgroundAlpha"} {
		t.Run(input, func(t *testing.T) {
			primitive := &svgNode{name: "feComposite", attrs: map[string]string{
				"in": input, "in2": "empty",
			}}
			got := filterPrimitiveInputRegion(primitive, image.Rect(3, 3, 4, 4), filterRegion,
				map[string]image.Rectangle{"empty": {}})
			if got != filterRegion {
				t.Fatalf("backdrop plus empty named input region = %v, want %v", got, filterRegion)
			}
		})
	}
}
