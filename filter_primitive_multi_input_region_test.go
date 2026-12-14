package svg2image

import (
	"image"
	"testing"
)

func TestFilterPrimitiveInputRegionMultiInputUnion(t *testing.T) {
	current := image.Rect(1, 2, 4, 5)
	first := image.Rect(6, 1, 8, 3)
	second := image.Rect(2, 7, 5, 9)
	filterRegion := image.Rect(0, 0, 10, 10)
	named := map[string]image.Rectangle{"first": first, "second": second}

	tests := []struct {
		name string
		primitive *svgNode
		want image.Rectangle
	}{
		{
			name: "blend omitted in includes current and in2",
			primitive: &svgNode{name: "feBlend", attrs: map[string]string{"in2": "first"}},
			want: current.Union(first),
		},
		{
			name: "composite explicit inputs union",
			primitive: &svgNode{name: "feComposite", attrs: map[string]string{"in": "first", "in2": "second"}},
			want: first.Union(second),
		},
		{
			name: "displacement omitted in includes current and map",
			primitive: &svgNode{name: "feDisplacementMap", attrs: map[string]string{"in2": "second"}},
			want: current.Union(second),
		},
		{
			name: "single input ignores irrelevant in2",
			primitive: &svgNode{name: "feGaussianBlur", attrs: map[string]string{"in2": "first"}},
			want: current,
		},
		{
			name: "empty named input does not widen union",
			primitive: &svgNode{name: "feBlend", attrs: map[string]string{"in": "empty", "in2": "first"}},
			want: first,
		},
		{
			name: "union is clipped to filter region",
			primitive: &svgNode{name: "feComposite", attrs: map[string]string{"in": "first", "in2": "second"}},
			want: first.Union(second).Intersect(filterRegion),
		},
	}
	named["empty"] = image.Rectangle{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filterPrimitiveInputRegion(tt.primitive, current, filterRegion, named)
			if got != tt.want {
				t.Fatalf("filterPrimitiveInputRegion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterPrimitiveInputRegionMultiInputUnknownNamedInput(t *testing.T) {
	current := image.Rect(1, 1, 3, 3)
	filterRegion := image.Rect(0, 0, 8, 8)
	primitive := &svgNode{name: "feBlend", attrs: map[string]string{"in2": "missing"}}
	if got, want := filterPrimitiveInputRegion(primitive, current, filterRegion, nil), current; got != want {
		t.Fatalf("unknown in2 fallback region = %v, want current input region %v", got, want)
	}
}
