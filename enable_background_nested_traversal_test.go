package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestRenderNodeContentNestedBackgroundScopesRestoreOnError(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root}
	node := &svgNode{
		name: "g",
		attrs: map[string]string{"enable-background": "new"},
		children: []*svgNode{
			{
				name: "svg",
				attrs: map[string]string{"enable-background": "inherit"},
				children: []*svgNode{{name: "text", attrs: map[string]string{}}},
			},
		},
	}
	base := svgStyle{fill: color.Black, visibility: "visible", opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	err := renderNodeContent(image.NewRGBA(image.Rect(0, 0, 10, 10)), node, base, identity(), nil, nil, nil, nil, nil, budget)
	if err == nil {
		t.Fatal("renderNodeContent() error = nil, want unsupported text descendant error")
	}
	if budget.background != root {
		t.Fatal("nested container scopes were not fully restored after descendant error")
	}
}
