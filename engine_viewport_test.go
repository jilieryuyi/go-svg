package svg2image

import (
	"errors"
	"testing"
)

func TestNestedSVGViewportIsRestoredWhenDescendantRenderingFails(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth:     80,
		viewportHeight:    60,
		viewportOriginX:   3,
		viewportOriginY:   4,
	}
	nested := &svgNode{
		name: "svg",
		attrs: map[string]string{
			"width":   "20",
			"height":  "10",
			"viewBox": "5 7 20 10",
		},
		children: []*svgNode{{name: "foreignObject"}},
	}

	err := renderNodeContent(
		nil,
		nested,
		svgStyle{},
		identity(),
		nil,
		nil,
		nil,
		make(map[string]bool),
		make(map[string]bool),
		budget,
	)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("renderNodeContent error = %v, want %v", err, ErrUnsupportedElement)
	}

	if budget.viewportWidth != 80 || budget.viewportHeight != 60 ||
		budget.viewportOriginX != 3 || budget.viewportOriginY != 4 {
		t.Fatalf("nested viewport leaked after descendant error: size=(%g,%g) origin=(%g,%g), want size=(80,60) origin=(3,4)",
			budget.viewportWidth, budget.viewportHeight,
			budget.viewportOriginX, budget.viewportOriginY)
	}
}
