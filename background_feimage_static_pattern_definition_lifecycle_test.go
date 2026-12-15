package svg2image

import (
	"bytes"
	"errors"
	"image"
	"testing"
)

func TestNestedFeImageFailureAndRetryRetainStaticPatternDefinition(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	patternNode := &svgNode{
		name: "pattern",
		attrs: map[string]string{
			"id": "static-feimage-pattern",
			"width": "2", "height": "2",
			"patternUnits": "userSpaceOnUse",
			"patternContentUnits": "userSpaceOnUse",
		},
		children: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "2", "height": "2", "fill": "blue",
		}}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "4", "height": "4",
			"fill": "url(#static-feimage-pattern)",
			"filter": "url(#nested-static-pattern-filter)",
		},
	}
	brokenFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "4", "height": "4",
		},
		children: []*svgNode{{name: "feUnsupported"}},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "4", "height": "4",
		},
		children: []*svgNode{{name: "feImage", attrs: map[string]string{
			"href": "#static-pattern-target",
			"x": "0", "y": "0", "width": "4", "height": "4",
		}}},
	}
	ids := map[string]*svgNode{
		"static-feimage-pattern": patternNode,
		"static-pattern-target": target,
		"nested-static-pattern-filter": brokenFilter,
		"outer-static-pattern-filter": outerFilter,
	}
	root := &svgNode{name: "svg", children: []*svgNode{patternNode}}
	patterns, releasePatterns := buildPatterns(root, nil, ids, budget)
	defer releasePatterns()
	pattern := patterns["static-feimage-pattern"]
	if pattern == nil || pattern.tile == nil {
		t.Fatal("build static Pattern definition")
	}
	staticTile := pattern.tile
	staticTilePixels := append([]byte(nil), staticTile.Pix...)
	staticTileRect := staticTile.Rect
	staticTileStride := staticTile.Stride
	assertStaticTileUnchanged := func(stage string) {
		t.Helper()
		if pattern.tile != staticTile || !bytes.Equal(staticTile.Pix, staticTilePixels) ||
			staticTile.Rect != staticTileRect || staticTile.Stride != staticTileStride {
			t.Fatalf("%s mutated or replaced the pre-rasterized Pattern tile", stage)
		}
	}
	staticPixels := int64(staticTile.Bounds().Dx() * staticTile.Bounds().Dy())
	if budget.usedPixels != staticPixels {
		t.Fatalf("static Pattern reservation = %d, want %d", budget.usedPixels, staticPixels)
	}

	caller := &svgNode{name: "rect", attrs: map[string]string{
		"width": "4", "height": "4", "fill": "red",
	}}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)
	render := func() error {
		return applySVGFilter(dst, caller, svgStyle{}, identity(), nil, patterns,
			ids, useStack, make(map[string]bool), budget, "outer-static-pattern-filter")
	}
	if err := render(); !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("nested feImage Filter failure = %v, want ErrUnsupportedElement", err)
	}
	assertStaticTileUnchanged("nested feImage failure")
	if budget.usedPixels != staticPixels {
		t.Fatalf("nested failure changed static Pattern reservation: got %d want %d", budget.usedPixels, staticPixels)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("nested failure leaked recursion state: filters=%v feImage=%v", budget.filterStack, useStack)
	}

	delete(target.attrs, "filter")
	if err := render(); err != nil {
		t.Fatalf("nested feImage retry after removing injected failure: %v", err)
	}
	assertStaticTileUnchanged("successful nested feImage retry")
	if budget.usedPixels != staticPixels {
		t.Fatalf("successful retry changed static Pattern reservation: got %d want %d", budget.usedPixels, staticPixels)
	}
	painted := false
	for y := 0; y < dst.Bounds().Dy(); y++ {
		for x := 0; x < dst.Bounds().Dx(); x++ {
			pixel := dst.RGBAAt(x, y)
			if pixel.B > 200 && pixel.A > 200 {
				painted = true
				break
			}
		}
	}
	if !painted {
		t.Fatal("retried nested feImage did not render the static Pattern")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("successful retry leaked recursion state: filters=%v feImage=%v", budget.filterStack, useStack)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != staticPixels {
		t.Fatalf("closing contextual cache changed static Pattern reservation: got %d want %d",
			budget.usedPixels, staticPixels)
	}
	releasePatterns()
	if budget.usedPixels != 0 {
		t.Fatalf("releasing static Pattern definitions retained %d temporary pixels", budget.usedPixels)
	}
}
