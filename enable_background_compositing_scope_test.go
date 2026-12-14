package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestRenderNodeOpacityGroupRestoresBackgroundScope(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root, viewportWidth: 10, viewportHeight: 10}
	group := &svgNode{
		name: "g",
		attrs: map[string]string{"opacity": "0.5", "enable-background": "new"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "1", "y": "1", "width": "4", "height": "4"},
		}},
	}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if err := renderNode(dst, group, base, identity(), nil, nil, nil, nil, make(map[string]bool), budget); err != nil {
		t.Fatalf("renderNode() opacity group error = %v", err)
	}
	if budget.background != root {
		t.Fatal("opacity group leaked its background scope")
	}
	if got := dst.RGBAAt(2, 2); got.A < 126 || got.A > 129 {
		t.Fatalf("opacity group pixel alpha = %d, want approximately 128", got.A)
	}
}

func TestRenderNodeNestedViewportClipRestoresBackgroundScope(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root, viewportWidth: 10, viewportHeight: 10}
	nested := &svgNode{
		name: "svg",
		attrs: map[string]string{
			"x": "1", "y": "1", "width": "3", "height": "3",
			"enable-background": "new",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "6", "height": "6"},
		}},
	}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if err := renderNode(dst, nested, base, identity(), nil, nil, nil, nil, make(map[string]bool), budget); err != nil {
		t.Fatalf("renderNode() nested viewport error = %v", err)
	}
	if budget.background != root {
		t.Fatal("nested viewport leaked its background scope")
	}
	if got := dst.RGBAAt(2, 2); got.A != 255 {
		t.Fatalf("inside nested viewport alpha = %d, want 255", got.A)
	}
	if got := dst.RGBAAt(5, 2); got.A != 0 {
		t.Fatalf("outside nested viewport alpha = %d, want 0", got.A)
	}
}
