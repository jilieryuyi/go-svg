package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestAccumulateNestedGroupChildFilterSeesEarlierSiblingBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="read-prior-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<g enable-background="accumulate" opacity="0.5">
				<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#read-prior-alpha)"/>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested accumulate child-filter backdrop fixture: %v", err)
	}

	// The blue child filter must see the preceding half-alpha red sibling in
	// the nearest new ancestor's snapshot. The nested group's own opacity is a
	// post-render effect and must not be applied to that child-level snapshot.
	got := dst.RGBAAt(0, 0)
	if got.R == 0 {
		t.Fatalf("prior red sibling was not retained in final group output: %+v", got)
	}
	if got.B < 20 {
		t.Fatalf("child filter did not see preceding sibling BackgroundAlpha: %+v", got)
	}
}


func TestContainerHasDescendantBackgroundFilterFollowsUseReference(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundAlpha"}},
	}}
	definition := &svgNode{name: "g", children: []*svgNode{
		{name: "rect", attrs: map[string]string{"filter": "url(#backdrop-filter)"}},
	}}
	container := &svgNode{name: "g", children: []*svgNode{
		{name: "use", attrs: map[string]string{"href": "#reused-content"}},
	}}
	ids := map[string]*svgNode{
		"backdrop-filter": filter,
		"reused-content":  definition,
	}
	if !containerHasDescendantBackgroundFilter(container, ids) {
		t.Fatal("descendant filter in locally referenced use content was not detected")
	}
}


func TestContainerHasDescendantBackgroundFilterIgnoresUninstantiatedDefs(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundAlpha"}},
	}}
	container := &svgNode{name: "g", children: []*svgNode{
		{name: "defs", children: []*svgNode{
			{name: "filter", attrs: map[string]string{"id": "unused-backdrop-filter"}},
				filter,
			}},
		{name: "rect", attrs: map[string]string{"fill": "red"}},
	}}
	if containerHasDescendantBackgroundFilter(container, map[string]*svgNode{
		"unused-backdrop-filter": filter,
	}) {
		t.Fatal("uninstantiated filter definition caused an unnecessary backdrop snapshot")
	}
}


func TestContainerHasDescendantBackgroundFilterIgnoresUnusedSymbol(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundImage"}},
	}}
	symbol := &svgNode{name: "symbol", children: []*svgNode{
		{name: "rect", attrs: map[string]string{"filter": "url(#backdrop-filter)"}},
	}}
	container := &svgNode{name: "g", children: []*svgNode{symbol}}
	if containerHasDescendantBackgroundFilter(container, map[string]*svgNode{
		"backdrop-filter": filter,
	}) {
		t.Fatal("uninstantiated symbol caused an unnecessary backdrop snapshot")
	}
}

func TestContainerHasDescendantBackgroundFilterFollowsUseIntoSymbol(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundImage"}},
	}}
	symbol := &svgNode{name: "symbol", children: []*svgNode{
		{name: "rect", attrs: map[string]string{"filter": "url(#backdrop-filter)"}},
	}}
	container := &svgNode{name: "g", children: []*svgNode{
		{name: "use", attrs: map[string]string{"href": "#reusable-symbol"}},
	}}
	if !containerHasDescendantBackgroundFilter(container, map[string]*svgNode{
		"backdrop-filter": filter,
		"reusable-symbol": symbol,
	}) {
		t.Fatal("filter in instantiated symbol was not detected through use")
	}
}


func TestContainerHasDescendantBackgroundFilterRecognizesAllPrimitiveInputSlots(t *testing.T) {
	tests := []struct {
		name      string
		primitive *svgNode
		want      bool
	}{
		{
			name: "primitive in",
			primitive: &svgNode{name: "feGaussianBlur", attrs: map[string]string{
				"in": " BackgroundImage ",
			}},
			want: true,
		},
		{
			name: "primitive in2",
			primitive: &svgNode{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
			}},
			want: true,
		},
		{
			name: "feMergeNode input",
			primitive: &svgNode{name: "feMerge", children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
			}},
			want: true,
		},
		{
			name: "feMerge ignores primitive input attributes",
			primitive: &svgNode{name: "feMerge", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha",
			}, children: []*svgNode{{name: "feMergeNode", attrs: map[string]string{"in": "SourceGraphic"}}}},
			want: false,
		},
		{
			name: "feFlood ignores input attributes",
			primitive: &svgNode{name: "feFlood", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha",
			}},
			want: false,
		},
		{
			name: "feTurbulence ignores input attributes",
			primitive: &svgNode{name: "feTurbulence", attrs: map[string]string{
				"in": "BackgroundAlpha", "in2": "BackgroundImage",
			}},
			want: false,
		},
		{
			name: "single-input primitive ignores in2",
			primitive: &svgNode{name: "feGaussianBlur", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
			}},
			want: false,
		},
		{
			name: "feMerge reads only merge-node inputs",
			primitive: &svgNode{name: "feMerge", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha",
			}},
			want: false,
		},
		{
			name: "ordinary named result",
			primitive: &svgNode{name: "feBlend", attrs: map[string]string{
				"in": "prior-result", "in2": "SourceGraphic",
			}},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter := &svgNode{name: "filter", children: []*svgNode{tt.primitive}}
			container := &svgNode{name: "g", children: []*svgNode{
				{name: "rect", attrs: map[string]string{"filter": "url(#f)"}},
			}}
			got := containerHasDescendantBackgroundFilter(container, map[string]*svgNode{"f": filter})
			if got != tt.want {
				t.Fatalf("containerHasDescendantBackgroundFilter() = %t, want %t", got, tt.want)
			}
		})
	}
}
