package svg2image

import "testing"

func TestFilterNeedsSourceGraphicForBuiltinInputKeywordMatrix(t *testing.T) {
	builtins := []string{
		"SourceGraphic",
		"SourceAlpha",
		"BackgroundImage",
		"BackgroundAlpha",
		"FillPaint",
		"StrokePaint",
	}
	for _, input := range builtins {
		t.Run("first single input "+input, func(t *testing.T) {
			filter := &svgNode{children: []*svgNode{
				{name: "feOffset", attrs: map[string]string{"in": input}},
			}}
			want := input == "SourceGraphic" || input == "SourceAlpha"
			if got := filterNeedsSourceGraphic(filter); got != want {
				t.Fatalf("filterNeedsSourceGraphic(%q) = %v, want %v", input, got, want)
			}
		})
		t.Run("first dual primary "+input, func(t *testing.T) {
			filter := &svgNode{children: []*svgNode{
				{name: "feBlend", attrs: map[string]string{"in": input, "in2": "BackgroundAlpha"}},
			}}
			want := input == "SourceGraphic" || input == "SourceAlpha"
			if got := filterNeedsSourceGraphic(filter); got != want {
				t.Fatalf("filterNeedsSourceGraphic(primary %q) = %v, want %v", input, got, want)
			}
		})
		t.Run("first dual secondary "+input, func(t *testing.T) {
			filter := &svgNode{children: []*svgNode{
				{name: "feComposite", attrs: map[string]string{"in": "BackgroundImage", "in2": input}},
			}}
			want := input == "SourceGraphic" || input == "SourceAlpha"
			if got := filterNeedsSourceGraphic(filter); got != want {
				t.Fatalf("filterNeedsSourceGraphic(secondary %q) = %v, want %v", input, got, want)
			}
		})
		t.Run("first merge node "+input, func(t *testing.T) {
			filter := &svgNode{children: []*svgNode{
				{name: "feMerge", children: []*svgNode{
					{name: "feMergeNode", attrs: map[string]string{"in": input}},
				}},
			}}
			want := input == "SourceGraphic" || input == "SourceAlpha"
			if got := filterNeedsSourceGraphic(filter); got != want {
				t.Fatalf("filterNeedsSourceGraphic(merge %q) = %v, want %v", input, got, want)
			}
		})
	}
}

func TestFilterNeedsSourceGraphicBuiltinInputsDoNotHideLaterSourceInputs(t *testing.T) {
	for _, input := range []string{"SourceGraphic", "SourceAlpha"} {
		t.Run(input, func(t *testing.T) {
			filter := &svgNode{children: []*svgNode{
				{name: "feOffset", attrs: map[string]string{"in": "FillPaint"}},
				{name: "feOffset", attrs: map[string]string{"in": input}},
			}}
			if !filterNeedsSourceGraphic(filter) {
				t.Fatalf("filterNeedsSourceGraphic() = false, want true for later %s input", input)
			}
		})
	}
}
