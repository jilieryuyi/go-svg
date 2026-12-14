package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestRenderNodeContentBackgroundScopeRestoresAfterChildError(t *testing.T) {
	parentValue := enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 1, y: 2, width: 8, height: 7},
		hasRegion: true,
		regionValid: true,
	}
	parent := &backgroundContext{mode: parentValue.mode, region: parentValue.region, hasRegion: parentValue.hasRegion, value: parentValue, available: true}
	budget := &temporarySurfaceBudget{background: parent}
	node := &svgNode{
		name: "g",
		attrs: map[string]string{"enable-background": "new 0 0 5 5"},
		children: []*svgNode{{name: "text", attrs: map[string]string{}}},
	}
	base := svgStyle{fill: color.Black, visibility: "visible", opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	err := renderNodeContent(image.NewRGBA(image.Rect(0, 0, 10, 10)), node, base, identity(), nil, nil, nil, nil, nil, budget)
	if err == nil {
		t.Fatal("renderNodeContent() error = nil, want unsupported text child error")
	}
	if budget.background != parent {
		t.Fatal("container scope was not restored after child rendering failed")
	}
}

func TestRenderNodeContentNonContainerDoesNotPushBackgroundScope(t *testing.T) {
	parentValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	parent := &backgroundContext{mode: parentValue.mode, value: parentValue}
	budget := &temporarySurfaceBudget{background: parent}
	node := &svgNode{name: "rect", attrs: map[string]string{"width": "1", "height": "1"}}
	base := svgStyle{fill: colorBlackForBackgroundTest(), visibility: "visible", opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	if err := renderNodeContent(image.NewRGBA(image.Rect(0, 0, 2, 2)), node, base, identity(), nil, nil, nil, nil, nil, budget); err != nil {
		t.Fatalf("renderNodeContent() error = %v", err)
	}
	if budget.background != parent {
		t.Fatal("non-container element changed the active background scope")
	}
}
