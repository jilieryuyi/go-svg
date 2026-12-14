package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestCompletedBackgroundSiblingRemainsPublishedWhenLaterSiblingFails(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg">
		<rect x="0" y="0" width="1" height="1" fill="green"/>
		<rect x="2" y="0" width="-1" height="1" fill="red"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse sibling transaction fixture: %v", err)
	}
	dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
	parent := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
	}
	budget := &temporarySurfaceBudget{background: parent}
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	gradients := parseGradients(root)
	patterns := map[string]*svgPattern{}
	ids := map[string]*svgNode{}

	if err := renderNodeWithBackgroundCapture(dst, root.children[0], base, identity(),
		gradients, patterns, ids, make(map[string]bool), make(map[string]bool), budget); err != nil {
		t.Fatalf("render first valid sibling: %v", err)
	}
	if parent.surface == nil {
		t.Fatal("first completed sibling did not initialize the parent Background surface")
	}
	firstVisible := dst.RGBAAt(0, 0)
	firstBackdrop := parent.surface.RGBAAt(0, 0)
	if firstVisible.A == 0 || firstBackdrop.A == 0 {
		t.Fatalf("first sibling was not published: visible=%#v backdrop=%#v", firstVisible, firstBackdrop)
	}
	backdropBeforeFailure := append([]byte(nil), parent.surface.Pix...)
	visibleBeforeFailure := append([]byte(nil), dst.Pix...)

	err = renderNodeWithBackgroundCapture(dst, root.children[1], base, identity(),
		gradients, patterns, ids, make(map[string]bool), make(map[string]bool), budget)
	if err == nil || !strings.Contains(err.Error(), "negative rectangle dimensions") {
		t.Fatalf("second sibling error = %v, want negative rectangle dimensions", err)
	}
	if budget.background != parent {
		t.Fatal("later sibling failure changed the active parent Background frame")
	}
	if !equalBytes(dst.Pix, visibleBeforeFailure) {
		t.Fatal("failed sibling partially changed the visible destination")
	}
	if !equalBytes(parent.surface.Pix, backdropBeforeFailure) {
		t.Fatal("failed sibling partially changed the already-published Background contribution")
	}
	if budget.usedPixels != int64(dst.Bounds().Dx()*dst.Bounds().Dy()) {
		t.Fatalf("temporary pixels after sibling failure = %d, want only the retained parent surface (%d)",
			budget.usedPixels, dst.Bounds().Dx()*dst.Bounds().Dy())
	}
	if parent.release == nil {
		t.Fatal("parent Background surface lost its release callback")
	}
	parent.release()
	parent.release = nil
	parent.surface = nil
	if budget.usedPixels != 0 {
		t.Fatalf("parent cleanup leaked %d temporary pixels", budget.usedPixels)
	}
}

func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
