package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterMultiInputRegionsPreserveNonEmptyPeers(t *testing.T) {
	filterRegion := image.Rect(0, 0, 16, 8)
	current := image.Rect(2, 2, 5, 5)
	empty := image.Rectangle{}
	peer := image.Rect(10, 3, 14, 6)

	tests := []struct {
		name      string
		primitive *svgNode
		named     map[string]image.Rectangle
		want      image.Rectangle
	}{
		{
			name: "feBlend",
			primitive: &svgNode{name: "feBlend", attrs: map[string]string{
				"in": "empty", "in2": "peer",
			}},
			named: map[string]image.Rectangle{"empty": empty, "peer": peer},
			want:  peer,
		},
		{
			name: "feComposite",
			primitive: &svgNode{name: "feComposite", attrs: map[string]string{
				"in": "empty", "in2": "peer",
			}},
			named: map[string]image.Rectangle{"empty": empty, "peer": peer},
			want:  peer,
		},
		{
			name: "feDisplacementMap",
			primitive: &svgNode{name: "feDisplacementMap", attrs: map[string]string{
				"in": "empty", "in2": "peer",
			}},
			named: map[string]image.Rectangle{"empty": empty, "peer": peer},
			want:  peer,
		},
		{
			name: "feMerge",
			primitive: &svgNode{name: "feMerge", children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "empty"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "peer"}},
			}},
			named: map[string]image.Rectangle{"empty": empty, "peer": peer},
			want:  peer,
		},
		{
			name: "unresolved input falls back to current",
			primitive: &svgNode{name: "feComposite", attrs: map[string]string{
				"in": "not-defined", "in2": "peer",
			}},
			named: map[string]image.Rectangle{"peer": peer},
			want:  current.Union(peer),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filterPrimitiveInputRegion(tt.primitive, current, filterRegion, tt.named)
			if got != tt.want {
				t.Fatalf("filterPrimitiveInputRegion() = %v, want %v", got, tt.want)
			}
		})
	}
}
