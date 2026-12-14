package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestRenderNodeContentNestedBackgroundScopesRestoreAfterSuccess(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{
		background: root,
		viewportWidth: 10,
		viewportHeight: 10,
	}
	node := &svgNode{
		name: "g",
		attrs: map[string]string{"enable-background": "new"},
		children: []*svgNode{
			{
				name: "svg",
				attrs: map[string]string{
					"x": "0", "y": "0", "width": "10", "height": "10",
					"enable-background": "inherit",
				},
				children: []*svgNode{
					{name: "rect", attrs: map[string]string{"x": "1", "y": "1", "width": "3", "height": "3"}},
				},
			},
		},
	}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if err := renderNodeContent(dst, node, base, identity(), nil, nil, nil, nil, nil, budget); err != nil {
		t.Fatalf("renderNodeContent() error = %v", err)
	}
	if budget.background != root {
		t.Fatal("nested container scopes were not fully restored after successful rendering")
	}
	if got := dst.RGBAAt(2, 2); got != (color.RGBA{A: 255}) {
		t.Fatalf("nested child was not rendered; pixel = %#v, want black", got)
	}
}
