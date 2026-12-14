package svg2image

import (
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestNestedNewBackgroundScopeRenderErrorRestoresParentAndReleasesChildSurfaces(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg">
		<g id="nested" enable-background="new">
			<rect x="0" y="0" width="-1" height="2" fill="red"/>
		</g>
	</svg>`
	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse nested Background error fixture: %v", err)
	}
	nested := root.children[0]
	ids := map[string]*svgNode{"nested": nested}
	dst := image.NewRGBA(image.Rect(0, 0, 4, 3))
	parentSurface := image.NewRGBA(dst.Bounds())
	parentSurface.SetRGBA(0, 0, color.RGBA{B: 90, A: 255})
	parent := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: parentSurface,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
	}
	budget := &temporarySurfaceBudget{
		background: parent,
		filterStack: make(map[string]bool),
	}
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	err = renderNodeWithBackgroundCapture(
		dst, nested, base, identity(), parseGradients(root),
		map[string]*svgPattern{}, ids, make(map[string]bool),
		make(map[string]bool), budget,
	)
	if err == nil || !strings.Contains(err.Error(), "negative rectangle dimensions") {
		t.Fatalf("nested render error = %v, want negative rectangle dimensions", err)
	}
	if budget.background != parent {
		t.Fatal("nested render error did not restore the exact parent Background frame")
	}
	if parent.surface != parentSurface {
		t.Fatal("nested render error replaced or released the parent-owned Background surface")
	}
	// The parent surface is caller-owned and is not budget-reserved here.
	// All allocations made by the failing nested traversal (capture layer,
	// nested Background surface) must have been released.
	if budget.usedPixels != 0 {
		t.Fatalf("nested render error leaked %d temporary pixels", budget.usedPixels)
	}
	if got, want := parentSurface.RGBAAt(0, 0), (color.RGBA{B: 90, A: 255}); got != want {
		t.Fatalf("nested render error mutated parent Background surface: got %#v want %#v", got, want)
	}
	if !errors.Is(err, err) {
		t.Fatal("unreachable error identity guard")
	}
}
