package svg2image

import (
	"errors"
	"image/color"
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


func TestRootSVGNegativeViewBoxExtentIsTreatedAsAbsent(t *testing.T) {
	for _, viewBox := range []string{"0 0 -10 10", "0 0 10 -10"} {
		t.Run(viewBox, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="` + viewBox + `">
				<rect x="0" y="0" width="5" height="5" fill="red"/>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 40})
			if err != nil {
				t.Fatalf("Render() error = %v; negative viewBox extent should be treated as absent", err)
			}
			if got := img.RGBAAt(1, 1); got != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("fallback root pixel = %#v, want opaque red", got)
			}
		})
	}
}

func TestRootSVGZeroViewBoxExtentDisablesRendering(t *testing.T) {
	for _, viewBox := range []string{"0 0 0 10", "0 0 10 0"} {
		t.Run(viewBox, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="` + viewBox + `">
				<rect width="40" height="40" fill="blue"/>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 40})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 40; y++ {
				for x := 0; x < 40; x++ {
					if got := img.RGBAAt(x, y); got != (color.RGBA{}) {
						t.Fatalf("zero-viewBox root painted pixel (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}
