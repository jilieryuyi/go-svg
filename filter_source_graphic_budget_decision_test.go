package svg2image

import "testing"

func TestFilterNeedsSourceGraphicTracksActualBuiltInInputs(t *testing.T) {
	tests := []struct {
		name   string
		filter *svgNode
		want   bool
	}{
		{
			name: "flood followed by implicit current input",
			filter: &svgNode{children: []*svgNode{
				{name: "feFlood"},
				{name: "feGaussianBlur"},
			}},
			want: false,
		},
		{
			name: "image followed by implicit current input",
			filter: &svgNode{children: []*svgNode{
				{name: "feImage", attrs: map[string]string{"href": "data:image/png;base64,"}},
				{name: "feColorMatrix"},
			}},
			want: false,
		},
		{
			name: "first tile defaults to source graphic",
			filter: &svgNode{children: []*svgNode{
				{name: "feTile"},
			}},
			want: true,
		},
		{
			name: "explicit source graphic on later primitive",
			filter: &svgNode{children: []*svgNode{
				{name: "feFlood"},
				{name: "feComposite", attrs: map[string]string{"in": "SourceGraphic", "in2": "previous"}},
			}},
			want: true,
		},
		{
			name: "explicit source alpha on later primitive",
			filter: &svgNode{children: []*svgNode{
				{name: "feFlood"},
				{name: "feTile", attrs: map[string]string{"in": "SourceAlpha"}},
			}},
			want: true,
		},
		{
			name: "merge node source alpha",
			filter: &svgNode{children: []*svgNode{
				{name: "feFlood"},
				{name: "feMerge", children: []*svgNode{
					{name: "feMergeNode", attrs: map[string]string{"in": "SourceAlpha"}},
				}},
			}},
			want: true,
		},
		{
			name: "first merge node explicitly reads source graphic",
			filter: &svgNode{children: []*svgNode{
				{name: "feMerge", children: []*svgNode{
					{name: "feMergeNode", attrs: map[string]string{"in": "SourceGraphic"}},
				}},
			}},
			want: true,
		},
		{
			name: "later merge node omitted input reads current result",
			filter: &svgNode{children: []*svgNode{
				{name: "feFlood"},
				{name: "feMerge", children: []*svgNode{
					{name: "feMergeNode"},
				}},
			}},
			want: false,
		},
		{
			name: "empty filter preserves source graphic",
			filter: &svgNode{children: []*svgNode{
				{name: "title"},
				{name: "desc"},
			}},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterNeedsSourceGraphic(tt.filter); got != tt.want {
				t.Fatalf("filterNeedsSourceGraphic() = %v, want %v", got, tt.want)
			}
		})
	}
}
