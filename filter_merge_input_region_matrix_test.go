package svg2image

import (
	"image"
	"testing"
)

func TestFilterMergeInputRegionUsesOnlyMergeNodes(t *testing.T) {
	filterRegion := image.Rect(0, 0, 30, 24)
	current := image.Rect(2, 3, 7, 9)
	first := image.Rect(10, 4, 14, 8)
	second := image.Rect(20, 13, 25, 18)
	named := map[string]image.Rectangle{
		"first": first,
		"second": second,
		"empty": {},
	}
	tests := []struct {
		name string
		children []*svgNode
		want image.Rectangle
	}{
		{
			name: "union named nodes",
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "first"}},
				{name: "title"},
				{name: "feMergeNode", attrs: map[string]string{"in": "second"}},
			},
			want: first.Union(second),
		},
		{
			name: "omitted node input defaults to current",
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "first"}},
				{name: "feMergeNode"},
			},
			want: first.Union(current),
		},
		{
			name: "unresolved and forward node inputs default to current",
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "not-yet-defined"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "defined-later"}},
			},
			want: current,
		},
		{
			name: "defined empty node remains empty",
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "empty"}},
			},
			want: image.Rectangle{},
		},
		{
			name: "empty named node plus nonempty node unions only nonempty bounds",
			children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "empty"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "second"}},
			},
			want: second,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			primitive := &svgNode{name: "feMerge", children: tc.children}
			got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
			if got != tc.want {
				t.Fatalf("feMerge input region = %v, want %v", got, tc.want)
			}
		})
	}
}
