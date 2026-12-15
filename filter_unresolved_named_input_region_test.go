package svg2image

import (
	"image"
	"testing"
)

func TestFilterPrimitiveInputRegionUnresolvedNamedInputFallsBackToCurrent(t *testing.T) {
	filterRegion := image.Rect(0, 0, 20, 20)
	current := image.Rect(2, 3, 6, 8)
	far := image.Rect(12, 11, 16, 15)
	named := map[string]image.Rectangle{"far": far}

	tests := []struct {
		name string
		primitive *svgNode
		want image.Rectangle
	}{
		{
			name: "unresolved primary blend input and named second input",
			primitive: &svgNode{name: "feBlend", attrs: map[string]string{"in": "future", "in2": "far"}},
			want: current.Union(far),
		},
		{
			name: "named primary input and unresolved second blend input",
			primitive: &svgNode{name: "feBlend", attrs: map[string]string{"in": "far", "in2": "future"}},
			want: far.Union(current),
		},
		{
			name: "unresolved merge node alongside named result",
			primitive: &svgNode{name: "feMerge", children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "far"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "future"}},
			}},
			want: far.Union(current),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterPrimitiveInputRegion(tt.primitive, current, filterRegion, named); got != tt.want {
				t.Fatalf("filterPrimitiveInputRegion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterPrimitiveInputRegionDefinedEmptyNamedInputDoesNotFallback(t *testing.T) {
	filterRegion := image.Rect(0, 0, 20, 20)
	current := image.Rect(2, 3, 6, 8)
	named := map[string]image.Rectangle{
		"empty": {},
		"far": image.Rect(12, 11, 16, 15),
	}
	primitive := &svgNode{name: "feBlend", attrs: map[string]string{"in": "empty", "in2": "far"}}
	want := named["far"]
	if got := filterPrimitiveInputRegion(primitive, current, filterRegion, named); got != want {
		t.Fatalf("defined empty result region = %v, want %v (must not fall back to CURRENT)", got, want)
	}
}
