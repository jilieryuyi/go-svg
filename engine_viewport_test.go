package svg2image

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

// Consolidated from engine_viewport_test.go

func TestAddBoundsCheckedIsAtomic(t *testing.T) {
	base := floatBounds{minX: -2, minY: -3, maxX: 2, maxY: 3, valid: true}
	source := floatBounds{minX: 1, minY: 2, maxX: 4, maxY: 6, valid: true}
	rotated := matrix{a: 0, b: 1, c: -1, d: 0}
	var got floatBounds
	if err := got.addBoundsChecked(source, rotated); err != nil {
		t.Fatalf("addBoundsChecked(rotation) error = %v", err)
	}
	want := floatBounds{minX: -6, minY: 1, maxX: -2, maxY: 4, valid: true}
	if got != want {
		t.Fatalf("rotated bounds = %+v, want %+v", got, want)
	}

	got = base
	bad := matrix{a: math.MaxFloat64, d: 1}
	if err := got.addBoundsChecked(source, bad); err == nil {
		t.Fatal("addBoundsChecked(overflow) error = nil, want error")
	}
	if got != base {
		t.Fatalf("receiver changed after failed transform: got %+v, want %+v", got, base)
	}
}

func TestAddBoundsCheckedRejectsInvalidSourceBounds(t *testing.T) {
	base := floatBounds{minX: 0, minY: 0, maxX: 1, maxY: 1, valid: true}
	got := base
	invalid := floatBounds{minX: 2, minY: 0, maxX: 1, maxY: 1, valid: true}
	if err := got.addBoundsChecked(invalid, identity()); err == nil {
		t.Fatal("addBoundsChecked(invalid source) error = nil, want error")
	}
	if got != base {
		t.Fatalf("receiver changed for invalid source: got %+v, want %+v", got, base)
	}
}





func TestNodeGeometryBoundsWithViewportKeepsGeometryOnlyByDefault(t *testing.T) {
	node := &svgNode{name: "rect", attrs: map[string]string{
		"width": "10", "height": "4", "stroke": "black", "stroke-width": "2",
	}}
	got, err := nodeGeometryBoundsWithViewport(node, nil, nil, 100, 100, 16, 16, nil)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
	}
	want := floatBounds{minX: 0, minY: 0, maxX: 10, maxY: 4, valid: true}
	if got != want {
		t.Fatalf("geometry bounds = %+v, want %+v", got, want)
	}
}


func TestNodeGeometryBoundsWithViewportIncludesUseInstanceStroke(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{
		"id": "shape", "width": "10", "height": "4",
	}}
	use := &svgNode{name: "use", attrs: map[string]string{
		"href": "#shape", "x": "5", "y": "7", "stroke": "black", "stroke-width": "2",
	}}
	parent := svgStyle{fill: color.Black, visibility: "visible", strokeWidth: 1, lineCap: "butt", lineJoin: "round", miterLimit: 4, fontSize: 16}
	got, err := nodeGeometryBoundsWithViewport(use, map[string]*svgNode{"shape": target}, nil, 100, 100, 16, 16, nil,
		svgBoundsOptions{parentStyle: parent, includeStroke: true})
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport(use) error = %v", err)
	}
	want := floatBounds{minX: 4, minY: 6, maxX: 16, maxY: 12, valid: true}
	if got != want {
		t.Fatalf("use painted bounds = %+v, want %+v", got, want)
	}
}

func TestNodeGeometryBoundsWithViewportUseInheritsStrokeFromParent(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"id": "shape", "width": "10", "height": "4"}}
	use := &svgNode{name: "use", attrs: map[string]string{"href": "#shape", "x": "3"}}
	parent := svgStyle{fill: color.Black, visibility: "visible", stroke: color.Black, strokeWidth: 4, lineCap: "butt", lineJoin: "round", miterLimit: 4, fontSize: 16}
	got, err := nodeGeometryBoundsWithViewport(use, map[string]*svgNode{"shape": target}, nil, 100, 100, 16, 16, nil,
		svgBoundsOptions{parentStyle: parent, includeStroke: true})
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport(use inherited stroke) error = %v", err)
	}
	want := floatBounds{minX: 1, minY: -2, maxX: 15, maxY: 6, valid: true}
	if got != want {
		t.Fatalf("use painted bounds = %+v, want %+v", got, want)
	}
}

func TestNodeGeometryBoundsWithViewportIncludesNestedUseStroke(t *testing.T) {
	shape := &svgNode{name: "rect", attrs: map[string]string{"id": "shape", "width": "10", "height": "4"}}
	group := &svgNode{name: "g", attrs: map[string]string{"id": "group"}, children: []*svgNode{
		{name: "use", attrs: map[string]string{"href": "#shape", "x": "2", "y": "3"}},
	}}
	outerUse := &svgNode{name: "use", attrs: map[string]string{
		"href": "#group", "x": "10", "y": "20", "stroke": "black", "stroke-width": "2",
	}}
	parent := svgStyle{fill: color.Black, visibility: "visible", strokeWidth: 1, lineCap: "butt", lineJoin: "round", miterLimit: 4, fontSize: 16}
	got, err := nodeGeometryBoundsWithViewport(outerUse, map[string]*svgNode{"shape": shape, "group": group}, nil, 100, 100, 16, 16, nil,
		svgBoundsOptions{parentStyle: parent, includeStroke: true})
	if err != nil {
		t.Fatalf("nested use stroke bounds error = %v", err)
	}
	want := floatBounds{minX: 11, minY: 22, maxX: 23, maxY: 28, valid: true}
	if got != want {
		t.Fatalf("nested use painted bounds = %+v, want %+v", got, want)
	}
}

func TestNodeGeometryBoundsWithViewportUseTargetTransformPrecedesUsePlacement(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{
		"id": "shape", "width": "10", "height": "4", "transform": "translate(4 6)",
	}}
	use := &svgNode{name: "use", attrs: map[string]string{
		"href": "#shape", "x": "5", "y": "7", "stroke": "black", "stroke-width": "2",
	}}
	parent := svgStyle{fill: color.Black, visibility: "visible", strokeWidth: 1, lineCap: "butt", lineJoin: "round", miterLimit: 4, fontSize: 16}
	got, err := nodeGeometryBoundsWithViewport(use, map[string]*svgNode{"shape": target}, nil, 100, 100, 16, 16, nil,
		svgBoundsOptions{parentStyle: parent, includeStroke: true})
	if err != nil {
		t.Fatalf("transformed use stroke bounds error = %v", err)
	}
	want := floatBounds{minX: 8, minY: 12, maxX: 20, maxY: 18, valid: true}
	if got != want {
		t.Fatalf("transformed use painted bounds = %+v, want %+v", got, want)
	}
}

func TestNodeGeometryBoundsWithViewportUseStrokeNoneOverridesInheritedStroke(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{
		"id": "shape", "width": "10", "height": "4",
	}}
	use := &svgNode{name: "use", attrs: map[string]string{"href": "#shape", "stroke": "none"}}
	parent := svgStyle{fill: color.Black, visibility: "visible", stroke: color.Black, strokeWidth: 4, lineCap: "butt", lineJoin: "round", miterLimit: 4, fontSize: 16}
	got, err := nodeGeometryBoundsWithViewport(use, map[string]*svgNode{"shape": target}, nil, 100, 100, 16, 16, nil,
		svgBoundsOptions{parentStyle: parent, includeStroke: true})
	if err != nil {
		t.Fatalf("use stroke=none bounds error = %v", err)
	}
	want := floatBounds{minX: 0, minY: 0, maxX: 10, maxY: 4, valid: true}
	if got != want {
		t.Fatalf("use stroke=none bounds = %+v, want %+v", got, want)
	}
}

func TestNodeGeometryBoundsWithViewportIncludesInheritedStroke(t *testing.T) {
	parent := svgStyle{fill: color.Black, visibility: "visible", stroke: color.Black, strokeWidth: 4, lineCap: "butt", lineJoin: "round", miterLimit: 4, fontSize: 16}
	node := &svgNode{name: "g", children: []*svgNode{
		{name: "rect", attrs: map[string]string{"x": "2", "y": "3", "width": "10", "height": "8"}},
	}}
	got, err := nodeGeometryBoundsWithViewport(node, nil, nil, 100, 100, 16, 16, nil, svgBoundsOptions{parentStyle: parent, includeStroke: true})
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
	}
	want := floatBounds{minX: 0, minY: 1, maxX: 14, maxY: 13, valid: true}
	if got != want {
		t.Fatalf("bounds = %+v, want %+v", got, want)
	}
}

func TestNodeGeometryBoundsWithViewportIncludesLeafStrokeBeforeParentTransform(t *testing.T) {
	parent := svgStyle{fill: color.Black, visibility: "visible", strokeWidth: 1, lineCap: "butt", lineJoin: "round", miterLimit: 4, fontSize: 16}
	node := &svgNode{name: "g", children: []*svgNode{
		{name: "rect", attrs: map[string]string{"width": "10", "height": "4", "stroke": "black", "stroke-width": "2", "transform": "rotate(90)"}},
	}}
	got, err := nodeGeometryBoundsWithViewport(node, nil, nil, 100, 100, 16, 16, nil, svgBoundsOptions{parentStyle: parent, includeStroke: true})
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
	}
	want := floatBounds{minX: -5, minY: -1, maxX: 1, maxY: 11, valid: true}
	if got != want {
		t.Fatalf("bounds = %+v, want %+v", got, want)
	}
}

func TestSVGNodeTransformStrokeBounds(t *testing.T) {
	base := svgStyle{fill: color.Black, visibility: "visible", strokeWidth: 2, lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16}
	geometry := floatBounds{minX: 0, minY: 0, maxX: 10, maxY: 4, valid: true}
	node := &svgNode{name: "rect", attrs: map[string]string{
		"stroke": "black", "stroke-width": "2", "transform": "rotate(90)",
	}}
	got, err := svgNodeTransformStrokeBounds(node, base, geometry)
	if err != nil {
		t.Fatalf("svgNodeTransformStrokeBounds() error = %v", err)
	}
	want := floatBounds{minX: -5, minY: -1, maxX: 1, maxY: 11, valid: true}
	if got != want {
		t.Fatalf("bounds = %+v, want %+v", got, want)
	}
}

func TestSVGNodeTransformStrokeBoundsFailsClosedForUnsupportedPaint(t *testing.T) {
	base := svgStyle{fill: color.Black, visibility: "visible", strokeWidth: 2, lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16}
	geometry := floatBounds{minX: 0, minY: 0, maxX: 10, maxY: 4, valid: true}
	for _, attrs := range []map[string]string{
		{"stroke": "black", "vector-effect": "non-scaling-stroke"},
		{"stroke": "black", "marker-end": "url(#arrow)"},
	} {
		node := &svgNode{name: "path", attrs: attrs}
		if _, err := svgNodeTransformStrokeBounds(node, base, geometry); err == nil {
			t.Fatalf("svgNodeTransformStrokeBounds(%v) error = nil, want unsupported paint error", attrs)
		}
	}
}

func TestSVGTransformStrokeBounds(t *testing.T) {
	local := floatBounds{minX: 1, minY: 2, maxX: 4, maxY: 6, valid: true}
	cases := []struct {
		name string
		transform matrix
		want floatBounds
	}{
		{name: "quarter turn", transform: matrix{a: 0, b: 1, c: -1, d: 0}, want: floatBounds{minX: -7, minY: 0, maxX: -1, maxY: 5, valid: true}},
		{name: "shear", transform: matrix{a: 1, b: 0, c: 1, d: 1}, want: floatBounds{minX: 1, minY: 1, maxX: 12, maxY: 7, valid: true}},
		{name: "non-uniform scale", transform: matrix{a: 2, d: 3}, want: floatBounds{minX: 0, minY: 3, maxX: 10, maxY: 21, valid: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := svgTransformStrokeBounds(local, 1, tc.transform)
			if err != nil {
				t.Fatalf("svgTransformStrokeBounds() error = %v", err)
			}
			if got != tc.want {
				t.Fatalf("bounds = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestSVGTransformStrokeBoundsRejectsOverflow(t *testing.T) {
	local := floatBounds{minX: 1, minY: 2, maxX: 4, maxY: 6, valid: true}
	got, err := svgTransformStrokeBounds(local, 1, matrix{a: math.MaxFloat64, d: 1})
	if err == nil {
		t.Fatal("svgTransformStrokeBounds() error = nil, want overflow error")
	}
	if got.valid {
		t.Fatalf("overflow returned valid bounds: %+v", got)
	}
}

func TestSVGExpandFloatBoundsForStroke(t *testing.T) {
	cases := []struct {
		name string
		bounds floatBounds
		padding float64
		want floatBounds
		ok bool
	}{
		{name: "ordinary expansion", bounds: floatBounds{minX: 2, minY: 3, maxX: 8, maxY: 9, valid: true}, padding: 1.5, want: floatBounds{minX: 0.5, minY: 1.5, maxX: 9.5, maxY: 10.5, valid: true}, ok: true},
		{name: "zero padding", bounds: floatBounds{minX: 2, minY: 3, maxX: 8, maxY: 9, valid: true}, padding: 0, want: floatBounds{minX: 2, minY: 3, maxX: 8, maxY: 9, valid: true}, ok: true},
		{name: "empty geometry", bounds: floatBounds{}, padding: 2, want: floatBounds{}, ok: true},
		{name: "zero-area geometry expands", bounds: floatBounds{minX: 4, minY: 5, maxX: 4, maxY: 5, valid: true}, padding: 1, want: floatBounds{minX: 3, minY: 4, maxX: 5, maxY: 6, valid: true}, ok: true},
		{name: "inverted bounds rejected", bounds: floatBounds{minX: 2, minY: 0, maxX: 1, maxY: 1, valid: true}, padding: 1, ok: false},
		{name: "non-finite endpoint rejected", bounds: floatBounds{minX: math.NaN(), minY: 0, maxX: 1, maxY: 1, valid: true}, padding: 1, ok: false},
		{name: "negative padding", bounds: floatBounds{minX: 0, minY: 0, maxX: 1, maxY: 1, valid: true}, padding: -1, ok: false},
		{name: "non finite padding", bounds: floatBounds{minX: 0, minY: 0, maxX: 1, maxY: 1, valid: true}, padding: math.Inf(1), ok: false},
		{name: "overflow", bounds: floatBounds{minX: math.MaxFloat64 / 2, minY: 0, maxX: math.MaxFloat64 / 1.5, maxY: 1, valid: true}, padding: math.MaxFloat64, ok: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := svgExpandFloatBoundsForStroke(tc.bounds, tc.padding)
			if ok != tc.ok {
				t.Fatalf("svgExpandFloatBoundsForStroke() ok = %v, want %v (bounds=%+v)", ok, tc.ok, got)
			}
			if ok && got != tc.want {
				t.Fatalf("svgExpandFloatBoundsForStroke() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestSVGStrokeBoundsExpansion(t *testing.T) {
	base := svgStyle{fill: color.Black, visibility: "visible", strokeWidth: 2, lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16}
	cases := []struct {
		name string
		node *svgNode
		parent svgStyle
		want float64
		ok bool
	}{
		{name: "no stroke", node: &svgNode{name: "rect"}, parent: base, want: 0, ok: true},
		{name: "ordinary stroke", node: &svgNode{name: "rect", attrs: map[string]string{"stroke": "black", "stroke-width": "6", "stroke-linejoin": "round"}}, parent: base, want: 3, ok: true},
		{name: "square cap conservative extent", node: &svgNode{name: "line", attrs: map[string]string{"stroke": "black", "stroke-width": "4", "stroke-linecap": "square"}}, parent: base, want: 2 * math.Sqrt2, ok: true},
		{name: "invalid line cap rejected", node: &svgNode{name: "line", attrs: map[string]string{"stroke": "black", "stroke-linecap": "unknown"}}, parent: base, ok: false},
		{name: "invalid line join rejected", node: &svgNode{name: "path", attrs: map[string]string{"stroke": "black", "stroke-linejoin": "unknown"}}, parent: base, ok: false},
		{name: "miter limit", node: &svgNode{name: "path", attrs: map[string]string{"stroke": "black", "stroke-width": "2", "stroke-linejoin": "miter", "stroke-miterlimit": "5"}}, parent: base, want: 5, ok: true},
		{name: "inherited stroke", node: &svgNode{name: "rect"}, parent: svgStyle{stroke: color.Black, strokeWidth: 4, lineJoin: "bevel", miterLimit: 4}, want: 2, ok: true},
		{name: "non scaling stroke", node: &svgNode{name: "path", attrs: map[string]string{"stroke": "black", "vector-effect": "non-scaling-stroke"}}, parent: base, ok: false},
		{name: "marker", node: &svgNode{name: "path", attrs: map[string]string{"marker-end": "url(#arrow)"}}, parent: base, ok: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := svgStrokeBoundsExpansion(tc.node, tc.parent)
			if ok != tc.ok || (ok && math.Abs(got-tc.want) > 1e-9) {
				t.Fatalf("svgStrokeBoundsExpansion() = (%g, %v), want (%g, %v)", got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestSVGSubtreeHasGeometryOnlyPaintBounds(t *testing.T) {
	base := svgStyle{fill: color.Black, visibility: "visible", opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16}
	cases := []struct {
		name string
		node *svgNode
		want bool
	}{
		{name: "filled primitives", node: &svgNode{name: "g", children: []*svgNode{
			{name: "rect", attrs: map[string]string{"width": "10", "height": "8"}},
			{name: "path", attrs: map[string]string{"d": "M0 0 L4 4"}},
		}}, want: true},
		{name: "stroke", node: &svgNode{name: "rect", attrs: map[string]string{"width": "10", "height": "8", "stroke": "black"}}, want: false},
		{name: "marker", node: &svgNode{name: "path", attrs: map[string]string{"d": "M0 0 L4 4", "marker-end": "url(#arrow)"}}, want: false},
		{name: "filter", node: &svgNode{name: "rect", attrs: map[string]string{"width": "10", "height": "8", "filter": "url(#blur)"}}, want: false},
		{name: "text", node: &svgNode{name: "text", text: "label"}, want: false},
		{name: "use", node: &svgNode{name: "use", attrs: map[string]string{"href": "#shape"}}, want: false},
		{name: "display none subtree", node: &svgNode{name: "g", attrs: map[string]string{"display": "none"}, children: []*svgNode{{name: "text", text: "hidden"}}}, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := svgSubtreeHasGeometryOnlyPaintBounds(tc.node, base); got != tc.want {
				t.Fatalf("svgSubtreeHasGeometryOnlyPaintBounds() = %v, want %v", got, tc.want)
			}
		})
	}
}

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

// Consolidated from engine_css_declarations_test.go
func TestCSSDeclarationsIgnoreCommentsWithoutSplittingQuotedContent(t *testing.T) {
	got := cssDeclarations(`fill:red; /* semicolon ; and colon : are comment text */ stroke:blue; transform:translate(1px, 0px) ! /* priority comment ; */ important; content:"/* keep ; this */"`)
	if got["fill"] != "red" {
		t.Fatalf("fill = %q, want red", got["fill"])
	}
	if got["stroke"] != "blue" {
		t.Fatalf("stroke = %q, want blue", got["stroke"])
	}
	if got["transform"] != "translate(1px, 0px)" {
		t.Fatalf("transform = %q, want translate(1px, 0px)", got["transform"])
	}
	if got["content"] != `"/* keep ; this */"` {
		t.Fatalf("content = %q, want quoted comment text preserved", got["content"])
	}
}

func TestCSSDeclarationsRespectNestedAndQuotedSeparators(t *testing.T) {
	got := cssDeclarations(`filter:url("data:image/svg+xml;a:b"); content:"left;middle:right"; transform:translate(calc(1px + 2px), 0px)`)
	if got["filter"] != `url("data:image/svg+xml;a:b")` {
		t.Fatalf("filter = %q, want URL value preserved", got["filter"])
	}
	if got["content"] != `"left;middle:right"` {
		t.Fatalf("content = %q, want quoted separators preserved", got["content"])
	}
	if got["transform"] != "translate(calc(1px + 2px), 0px)" {
		t.Fatalf("transform = %q, want nested function value preserved", got["transform"])
	}
}

func TestCSSDeclarationsRecoverAfterMalformedDelimiters(t *testing.T) {
	got := cssDeclarations(`fill:red; stroke:rgb(1, 2, 3]; opacity:0.5; color:blue)`)
	if got["fill"] != "red" {
		t.Fatalf("fill = %q, want red", got["fill"])
	}
	if _, ok := got["stroke"]; ok {
		t.Fatalf("malformed stroke declaration was accepted: %q", got["stroke"])
	}
	if got["opacity"] != "0.5" {
		t.Fatalf("opacity = %q, want 0.5 after malformed declaration", got["opacity"])
	}
	if _, ok := got["color"]; ok {
		t.Fatalf("declaration with unmatched closer was accepted: %q", got["color"])
	}
}

func TestCSSDeclarationsRejectUnterminatedQuotedValue(t *testing.T) {
	got := cssDeclarations(`fill:red; content:"unterminated; stroke:blue`)
	if got["fill"] != "red" {
		t.Fatalf("fill = %q, want red", got["fill"])
	}
	if _, ok := got["content"]; ok {
		t.Fatalf("unterminated quoted declaration was accepted: %q", got["content"])
	}
	if _, ok := got["stroke"]; ok {
		t.Fatalf("text inside unterminated string was parsed as a declaration: %q", got["stroke"])
	}
}

func TestCSSDeclarationsDoNotTreatImportantTextInsideValuesAsPriority(t *testing.T) {
	got := cssDeclarations(`content:"literal !important"; filter:url("data:text/plain,!important"); opacity:calc(1 !important)`)
	if got["content"] != `"literal !important"` {
		t.Fatalf("content = %q, want quoted !important preserved", got["content"])
	}
	if got["filter"] != `url("data:text/plain,!important")` {
		t.Fatalf("filter = %q, want nested !important preserved", got["filter"])
	}
	if got["opacity"] != "calc(1 !important)" {
		t.Fatalf("opacity = %q, want nested priority-like text preserved", got["opacity"])
	}
}

func TestCSSDeclarationsStripTopLevelImportantVariants(t *testing.T) {
	for _, suffix := range []string{"!important", "! IMPORTANT", "!ImPoRtAnT"} {
		got := cssDeclarations("transform:translate(1px, 0px) " + suffix)
		if got["transform"] != "translate(1px, 0px)" {
			t.Errorf("suffix %q: transform = %q, want priority flag stripped", suffix, got["transform"])
		}
	}
}

func TestCSSDeclarationsDecodeEscapedPropertyNames(t *testing.T) {
	got := cssDeclarations(`f\69 ll:red; --ThemeColor:blue; --themecolor:green; 9fill:black`)
	if got["fill"] != "red" {
		t.Fatalf("escaped fill property = %q, want red", got["fill"])
	}
	if got["--ThemeColor"] != "blue" || got["--themecolor"] != "green" {
		t.Fatalf("custom properties lost case-sensitive identity: %#v", got)
	}
	if _, ok := got["9fill"]; ok {
		t.Fatalf("unescaped leading digit property was accepted: %#v", got)
	}
}

func TestDecodeCSSPropertyNameHexEscapeAtStart(t *testing.T) {
	got, ok := decodeCSSPropertyName(`\31 foo`)
	if !ok || got != "1foo" {
		t.Fatalf("decodeCSSPropertyName = %q, %v; want 1foo, true", got, ok)
	}
}

func TestDecodeCSSPropertyNameRejectsInvalidTokens(t *testing.T) {
	for _, raw := range []string{"", "9fill", "fill name", "fill\\", "fill:value"} {
		if got, ok := decodeCSSPropertyName(raw); ok {
			t.Errorf("decodeCSSPropertyName(%q) = %q, true; want rejection", raw, got)
		}
	}
}

func TestCSSDeclarationsRespectEscapedSeparators(t *testing.T) {
	got := cssDeclarations(`foo\;bar:value; content:left\;middle; f\3A ill:red; fill:blue`)
	if got["foo;bar"] != "value" {
		t.Fatalf("escaped-semicolon property = %q, want value", got["foo;bar"])
	}
	if got["content"] != `left\;middle` {
		t.Fatalf("content = %q, want escaped semicolon preserved", got["content"])
	}
	if got["f:ill"] != "red" {
		t.Fatalf("escaped-colon property = %q, want red", got["f:ill"])
	}
	if got["fill"] != "blue" {
		t.Fatalf("fill = %q, want blue after escaped separators", got["fill"])
	}
}

func TestStripCSSCommentsPreservesEscapedCommentOpener(t *testing.T) {
	got := stripCSSComments(`--value: \/\*not-a-comment*/; fill:red`)
	if !strings.Contains(got, `\/\*not-a-comment*/`) {
		t.Fatalf("escaped comment opener was altered: %q", got)
	}
}

func TestCSSDeclarationsDoNotStripEscapedImportantMarker(t *testing.T) {
	got := cssDeclarations(`content:literal\!important; fill:red`)
	if got["content"] != `literal\!important` {
		t.Fatalf("content = %q, want escaped exclamation preserved", got["content"])
	}
	if got["fill"] != "red" {
		t.Fatalf("fill = %q, want red", got["fill"])
	}
}

func TestDecodeCSSPropertyNameConsumesCRLFTerminatorAsOneWhitespace(t *testing.T) {
	got, ok := decodeCSSPropertyName(`f\69` + "\r\n" + "ll")
	if !ok || got != "fill" {
		t.Fatalf("decodeCSSPropertyName with CRLF terminator = %q, %v; want fill, true", got, ok)
	}
}

func TestDecodeCSSPropertyNameRejectsEscapedNewline(t *testing.T) {
	for _, raw := range []string{`f` + "\n" + "ill", `f` + "\r" + "ill", `f` + "\f" + "ill"} {
		if got, ok := decodeCSSPropertyName(raw); ok {
			t.Errorf("decodeCSSPropertyName(%q) = %q, true; want rejection", raw, got)
		}
	}
}

func TestCSSDeclarationsDecodePropertyWithCRLFTerminator(t *testing.T) {
	got := cssDeclarations(`f\69` + "\r\n" + "ll:red; stroke:blue")
	if got["fill"] != "red" || got["stroke"] != "blue" {
		t.Fatalf("declarations = %#v, want fill:red and stroke:blue", got)
	}
}

func TestDecodeCSSPropertyNameReplacesInvalidHexEscapeCodePoints(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "zero", raw: `f\0oo`, want: "f\uFFFDoo"},
		{name: "surrogate", raw: `f\D800oo`, want: "f\uFFFDoo"},
		{name: "above unicode maximum", raw: `f\110000oo`, want: "f\uFFFDoo"},
		{name: "maximum valid code point", raw: `f\10FFFFoo`, want: "f\U0010FFFFoo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := decodeCSSPropertyName(tt.raw)
			if !ok || got != tt.want {
				t.Fatalf("decodeCSSPropertyName(%q) = %q, %v; want %q, true", tt.raw, got, ok, tt.want)
			}
		})
	}
}

func TestDecodeCSSPropertyNameConsumesOnlyOneHexEscapeTerminator(t *testing.T) {
	got, ok := decodeCSSPropertyName(`f\69  ll`)
	if ok || got != "" {
		t.Fatalf("decodeCSSPropertyName with a second raw space = %q, %v; want rejection", got, ok)
	}
}

func TestDecodeCSSPropertyNameRejectsInvalidUTF8(t *testing.T) {
	raw := string([]byte{'f', 0xff, 'l', 'l'})
	if got, ok := decodeCSSPropertyName(raw); ok {
		t.Fatalf("decodeCSSPropertyName with invalid UTF-8 = %q, true; want rejection", got)
	}
}

func TestDecodeCSSPropertyNameAllowsEscapedWhitespaceCodePoint(t *testing.T) {
	got, ok := decodeCSSPropertyName(`f\20 oo`)
	if !ok || got != "f oo" {
		t.Fatalf("decodeCSSPropertyName with escaped space = %q, %v; want escaped space preserved", got, ok)
	}
}

func TestDecodeCSSPropertyNameFoldsASCIIOnly(t *testing.T) {
	got, ok := decodeCSSPropertyName("ÄBC")
	if !ok || got != "Äbc" {
		t.Fatalf("decodeCSSPropertyName(ÄBC) = %q, %v; want Äbc, true", got, ok)
	}
}

func TestCSSDeclarationsMatchASCIIPropertyCaseWithoutUnicodeFolding(t *testing.T) {
	got := cssDeclarations("FILL:red; ÄBC:blue; äbc:green")
	if got["fill"] != "red" {
		t.Fatalf("ASCII property name was not folded: %#v", got)
	}
	if got["Äbc"] != "blue" || got["äbc"] != "green" {
		t.Fatalf("non-ASCII property names were Unicode-folded or conflated: %#v", got)
	}
}

func TestDecodeCSSPropertyNameValidatesIdentifierStart(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
		ok   bool
	}{
		{name: "single hyphen", raw: "-", ok: false},
		{name: "hyphen followed by digit", raw: "-9fill", ok: false},
		{name: "hyphen followed by name start", raw: "-webkit-fill", want: "-webkit-fill", ok: true},
		{name: "double hyphen", raw: "--Theme", want: "--Theme", ok: true},
		{name: "escaped digit after hyphen", raw: `-\31 foo`, want: "-1foo", ok: true},
		{name: "escaped initial digit", raw: `\31 foo`, want: "1foo", ok: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := decodeCSSPropertyName(tt.raw)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("decodeCSSPropertyName(%q) = %q, %v; want %q, %v", tt.raw, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestCSSDeclarationsRejectExcessiveNestingAndRecover(t *testing.T) {
	nested := strings.Repeat("(", maxCSSNestingDepth+1) + "value" + strings.Repeat(")", maxCSSNestingDepth+1)
	got := cssDeclarations("fill:" + nested + ";stroke:blue")
	if _, ok := got["fill"]; ok {
		t.Fatalf("declaration beyond nesting limit was accepted: %#v", got)
	}
	if got["stroke"] != "blue" {
		t.Fatalf("parser did not recover after excessive nesting: %#v", got)
	}
}

func TestSplitCSSPropertyValueRejectsExcessiveNesting(t *testing.T) {
	nested := strings.Repeat("(", maxCSSNestingDepth+1) + "value" + strings.Repeat(")", maxCSSNestingDepth+1)
	if property, value, ok := splitCSSPropertyValue("fill:" + nested); ok {
		t.Fatalf("splitCSSPropertyValue accepted excessive nesting: %q:%q", property, value)
	}
}

func TestCSSDeclarationsDoNotStripImportantAfterMismatchedDelimiters(t *testing.T) {
	for _, raw := range []string{
		"fill:rgb(1, 2] !important",
		"fill:rgb[1, 2) !important",
		"fill:rgb(1, 2 !important",
		"fill:rgb] !important",
	} {
		got := cssDeclarations(raw)
		if value, ok := got["fill"]; ok && value != strings.TrimSpace(strings.TrimPrefix(raw, "fill:")) {
			t.Errorf("cssDeclarations(%q) stripped priority from malformed value: %q", raw, value)
		}
	}
}

func TestStripCSSImportantDeclarationRejectsExcessiveNesting(t *testing.T) {
	nested := strings.Repeat("(", maxCSSNestingDepth+1) + "value" + strings.Repeat(")", maxCSSNestingDepth+1)
	raw := nested + " !important"
	got, important := stripCSSImportantDeclaration(raw)
	if important || got != raw {
		t.Fatalf("stripCSSImportantDeclaration(excessive nesting) = %q, %v; want unchanged value", got, important)
	}
}

func TestStripCSSImportantDeclarationRespectsBackslashParity(t *testing.T) {
	tests := []struct {
		name      string
		raw       string
		want      string
		important bool
	}{
		{name: "one backslash escapes bang", raw: "value\\!important", want: "value\\!important", important: false},
		{name: "two backslashes leave bang active", raw: "value\\\\!important", want: "value\\\\", important: true},
		{name: "three backslashes escape bang", raw: "value\\\\\\!important", want: "value\\\\\\!important", important: false},
		{name: "four backslashes leave bang active", raw: "value\\\\\\\\!important", want: "value\\\\\\\\", important: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, important := stripCSSImportantDeclaration(tt.raw)
			if got != tt.want || important != tt.important {
				t.Fatalf("stripCSSImportantDeclaration(%q) = %q, %v; want %q, %v", tt.raw, got, important, tt.want, tt.important)
			}
		})
	}
}

func TestStripCSSCommentsUsesBackslashParityBeforeCommentOpener(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "one backslash escapes slash", raw: "x\\/*comment*/y", want: "x\\/*comment*/y"},
		{name: "two backslashes allow comment", raw: "x\\\\/*comment*/y", want: "x\\\\ y"},
		{name: "three backslashes escape slash", raw: "x\\\\\\/*comment*/y", want: "x\\\\\\/*comment*/y"},
		{name: "four backslashes allow comment", raw: "x\\\\\\\\/*comment*/y", want: "x\\\\\\\\ y"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stripCSSComments(tt.raw); got != tt.want {
				t.Fatalf("stripCSSComments(%q) = %q; want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestStripCSSCommentsDropsUnterminatedCommentThroughEOF(t *testing.T) {
	got := stripCSSComments("fill:red; /* unterminated ; stroke:blue")
	if got != "fill:red; " {
		t.Fatalf("stripCSSComments() = %q; want comment and trailing text removed", got)
	}
}

func TestStripCSSCommentsPreservesCommentMarkersInEscapedQuotedStrings(t *testing.T) {
	raw := "content:\"one\\\"/*still-string*/\"; fill:red"
	got := stripCSSComments(raw)
	if got != raw {
		t.Fatalf("stripCSSComments() = %q; want quoted escaped content unchanged", got)
	}
}

func TestCSSDeclarationsRecoverAfterUnescapedStringNewline(t *testing.T) {
	for _, newline := range []string{"\n", "\r", "\f"} {
		raw := "content:\"unterminated" + newline + "; fill:red"
		got := cssDeclarations(raw)
		if _, ok := got["content"]; ok {
			t.Errorf("newline %q: malformed content declaration was accepted: %q", newline, got["content"])
		}
		if got["fill"] != "red" {
			t.Errorf("newline %q: fill = %q, want red", newline, got["fill"])
		}
	}
}

func TestCSSDeclarationsKeepEscapedStringNewlineContinuation(t *testing.T) {
	for _, newline := range []string{"\n", "\r\n", "\f"} {
		raw := "content:\"left\\" + newline + "right;middle\"; fill:red"
		got := cssDeclarations(raw)
		if got["content"] != "\"left\\"+newline+"right;middle\"" {
			t.Errorf("newline %q: content = %q, want escaped continuation preserved", newline, got["content"])
		}
		if got["fill"] != "red" {
			t.Errorf("newline %q: fill = %q, want red", newline, got["fill"])
		}
	}
}

func TestSplitCSSPropertyValueRejectsUnescapedStringNewline(t *testing.T) {
	for _, newline := range []string{"\n", "\r", "\f"} {
		if property, value, ok := splitCSSPropertyValue("content:\"bad" + newline + "value\""); ok {
			t.Errorf("newline %q: splitCSSPropertyValue = %q, %q, true; want rejection", newline, property, value)
		}
	}
}

func TestStripCSSImportantDeclarationRejectsUnescapedStringNewline(t *testing.T) {
	for _, newline := range []string{"\n", "\r", "\f"} {
		raw := "\"bad" + newline + "string\" !important"
		if got, important := stripCSSImportantDeclaration(raw); important || got != raw {
			t.Errorf("newline %q: stripCSSImportantDeclaration = %q, %v; want unchanged value", newline, got, important)
		}
	}
}

func TestStripCSSCommentsDoNotNestOrInterpretCommentContents(t *testing.T) {
	raw := "fill:/* quote \" and slash \\ /* inner opener */red;stroke:blue"
	want := "fill: red;stroke:blue"
	if got := stripCSSComments(raw); got != want {
		t.Fatalf("stripCSSComments() = %q, want %q", got, want)
	}
	got := cssDeclarations(raw)
	if got["fill"] != "red" || got["stroke"] != "blue" {
		t.Fatalf("cssDeclarations() = %#v, want fill=red and stroke=blue", got)
	}
}

func TestStripCSSCommentsStopsAtFirstClosingDelimiter(t *testing.T) {
	raw := "fill:/* first */red/* second */;stroke:blue"
	want := "fill: red ;stroke:blue"
	if got := stripCSSComments(raw); got != want {
		t.Fatalf("stripCSSComments() = %q, want %q", got, want)
	}
}


// L409: nested SVG viewport and use coordinates share SVG/CSS absolute
// length conversion (CSS px at 96 dpi) as well as viewport-relative percent.
func TestNestedSVGLengthResolvesAbsoluteUnitsAndPercentages(t *testing.T) {
	cases := []struct {
		input string
		reference float64
		want float64
	}{
		{"12", 200, 12},
		{"12px", 200, 12},
		{"1in", 200, 96},
		{"2.54cm", 200, 96},
		{"25.4mm", 200, 96},
		{"101.6Q", 200, 96},
		{"72pt", 200, 96},
		{"6pc", 200, 96},
		{"25%", 200, 50},
		{"-10%", 200, -20},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			got := nestedSVGLength(tc.input, -999, tc.reference)
			if math.Abs(got-tc.want) > 1e-10 {
				t.Fatalf("nestedSVGLength(%q) = %g, want %g", tc.input, got, tc.want)
			}
		})
	}
}

func TestNestedSVGLengthRejectsUnsupportedOrNonFiniteUnits(t *testing.T) {
	for _, input := range []string{"1em", "1rem", "1vw", "1e999px", "NaNpx", "Infpx", "12p x"} {
		t.Run(input, func(t *testing.T) {
			if got := nestedSVGLength(input, 37, 200); got != 37 {
				t.Fatalf("nestedSVGLength(%q) = %g, want fallback 37", input, got)
			}
		})
	}
}

func TestNestedSVGViewportSizeAndOriginResolveAbsoluteUnits(t *testing.T) {
	n := &svgNode{name: "svg", attrs: map[string]string{
		"x": "1in", "y": "25.4mm", "width": "2.54cm", "height": "72pt",
	}}
	width, height := nestedSVGViewportSizeInParent(n, 300, 200)
	if math.Abs(width-96) > 1e-10 || math.Abs(height-96) > 1e-10 {
		t.Fatalf("viewport size = (%g,%g), want (96,96)", width, height)
	}
	x, y := nestedSVGViewportOrigin(n, 300, 200)
	if math.Abs(x-96) > 1e-10 || math.Abs(y-96) > 1e-10 {
		t.Fatalf("viewport origin = (%g,%g), want (96,96)", x, y)
	}
}


// L410: transformed nested viewports must clip in the transformed viewport
// coordinate space, while overflow="visible" must retain painted overflow.
func TestNestedSVGViewportClipHonorsTransformAndOverflow(t *testing.T) {
	render := func(overflow string) *image.RGBA {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="60" height="60">
			<svg x="20" y="20" width="20" height="20" overflow="` + overflow + `" transform="rotate(45 10 10)">
				<rect x="-10" y="0" width="40" height="20" fill="red"/>
			</svg>
		</svg>`)
		img, err := Render(src, Options{Width: 60, Height: 60})
		if err != nil {
			t.Fatalf("Render(overflow=%q) error = %v", overflow, err)
		}
		return img
	}

	hidden := render("hidden")
	visible := render("visible")
	if got := hidden.RGBAAt(10, 38); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("transformed viewport center = %#v, want opaque red", got)
	}
	if got := hidden.RGBAAt(2, 30); got != (color.RGBA{}) {
		t.Fatalf("pixel outside rotated hidden viewport = %#v, want transparent", got)
	}
	if got := visible.RGBAAt(2, 30); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("overflow-visible pixel outside viewport = %#v, want opaque red", got)
	}
}


// L1494: foreignObject establishes a viewport and applies the SVG 1.1
// non-inherited clip rectangle in that viewport before device-space painting.
func TestForeignObjectViewportClipIntersectsLegacyClipRect(t *testing.T) {
	node := &svgNode{name: "foreignObject", namespaceURI: svgNamespaceURI, attrs: map[string]string{
		"x": "10", "y": "20", "width": "40", "height": "30",
	}}
	transform := matrix{a: 1, d: 1, e: 3, f: 4}
	got, err := foreignObjectViewportDeviceClip(node, 100, 100, 16, 16,
		"rect(5, 30, 25, 10)", transform, image.Rect(0, 0, 100, 100))
	if err != nil {
		t.Fatalf("foreignObjectViewportDeviceClip() error = %v", err)
	}
	want := []foreignLayoutPoint{{23, 29}, {43, 29}, {43, 49}, {23, 49}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("clipped polygon = %#v, want %#v", got, want)
	}
}

func TestForeignObjectViewportClipScalesLegacyClipRect(t *testing.T) {
	node := &svgNode{name: "foreignObject", namespaceURI: svgNamespaceURI, attrs: map[string]string{
		"x": "10", "y": "20", "width": "40", "height": "30",
	}}
	transform := matrix{a: 2, d: 3, e: 5, f: 7}
	got, err := foreignObjectViewportDeviceClip(node, 100, 100, 16, 16,
		"rect(5, 30, 25, 10)", transform, image.Rect(0, 0, 200, 200))
	if err != nil {
		t.Fatalf("foreignObjectViewportDeviceClip() error = %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("scaled clip polygon has %d vertices, want 4: %#v", len(got), got)
	}
	for _, point := range got {
		if point.x < 45-1e-9 || point.x > 85+1e-9 || point.y < 82-1e-9 || point.y > 142+1e-9 {
			t.Errorf("scaled clip vertex outside expected rectangle: %+v", point)
		}
	}
}

func TestForeignObjectViewportClipResolvesLengthUnits(t *testing.T) {
	node := &svgNode{name: "foreignObject", namespaceURI: svgNamespaceURI, attrs: map[string]string{
		"x": "10", "y": "20", "width": "40", "height": "30",
	}}
	tests := []struct {
		name string
		clip string
		fontSize float64
		want []foreignLayoutPoint
	}{
		{
			name: "font-relative ex and em with physical point",
			clip: "rect(1ex, 30px, 2em, 5pt)",
			fontSize: 10,
			want: []foreignLayoutPoint{{x: 10 + 5*96.0/72, y: 25}, {x: 40, y: 25}, {x: 40, y: 40}, {x: 10 + 5*96.0/72, y: 40}},
		},
		{
			name: "auto edges use viewport boundaries",
			clip: "rect(auto, 30, 20, auto)",
			fontSize: 16,
			want: []foreignLayoutPoint{{x: 10, y: 20}, {x: 40, y: 20}, {x: 40, y: 40}, {x: 10, y: 40}},
		},
		{
			name: "physical millimeter and centimeter",
			clip: "rect(1mm, 1cm, 2mm, 2mm)",
			fontSize: 16,
			want: []foreignLayoutPoint{{x: 10 + 2*96.0/25.4, y: 20 + 96.0/25.4}, {x: 10 + 96.0/2.54, y: 20 + 96.0/25.4}, {x: 10 + 96.0/2.54, y: 20 + 2*96.0/25.4}, {x: 10 + 2*96.0/25.4, y: 20 + 2*96.0/25.4}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := foreignObjectViewportDeviceClip(node, 100, 100, tc.fontSize, 16,
				tc.clip, identity(), image.Rect(0, 0, 100, 100))
			if err != nil {
				t.Fatalf("foreignObjectViewportDeviceClip() error = %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("clip polygon = %#v, want %#v", got, tc.want)
			}
			for i := range got {
				if math.Abs(got[i].x-tc.want[i].x) > 1e-8 || math.Abs(got[i].y-tc.want[i].y) > 1e-8 {
					t.Errorf("clip vertex %d = %+v, want %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestForeignObjectViewportClipRejectsEmptyAndReversedRectangles(t *testing.T) {
	node := &svgNode{name: "foreignObject", namespaceURI: svgNamespaceURI, attrs: map[string]string{
		"x": "10", "y": "20", "width": "40", "height": "30",
	}}
	for _, clip := range []string{
		"rect(20, 5, 25, 10)", // right is left of the left edge
		"rect(35, 50, 40, 45)", // entirely to the right of the viewport
	} {
		t.Run(clip, func(t *testing.T) {
			got, err := foreignObjectViewportDeviceClip(node, 100, 100, 16, 16,
				clip, identity(), image.Rect(0, 0, 100, 100))
			if err != nil {
				t.Fatalf("foreignObjectViewportDeviceClip() error = %v", err)
			}
			if len(got) != 0 {
				t.Fatalf("non-intersecting clip polygon = %#v, want empty", got)
			}
		})
	}
}

func TestForeignObjectViewportClipEmptyAndInvalidValues(t *testing.T) {
	node := &svgNode{name: "foreignObject", namespaceURI: svgNamespaceURI, attrs: map[string]string{
		"x": "10", "y": "20", "width": "40", "height": "30",
	}}
	bounds := image.Rect(0, 0, 100, 100)
	for _, tc := range []struct {
		name      string
		clip      string
		wantCount int
	}{
		{name: "empty rectangle", clip: "rect(10, 10, 10, 10)", wantCount: 0},
		{name: "auto leaves viewport", clip: "auto", wantCount: 4},
		{name: "invalid percentage is ignored", clip: "rect(0%, 20, 20, 0)", wantCount: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := foreignObjectViewportDeviceClip(node, 100, 100, 16, 16,
				tc.clip, matrix{a: 1, d: 1}, bounds)
			if err != nil {
				t.Fatalf("foreignObjectViewportDeviceClip() error = %v", err)
			}
			if len(got) != tc.wantCount {
				t.Fatalf("polygon vertex count = %d, want %d (%#v)", len(got), tc.wantCount, got)
			}
		})
	}
}

// L411: use x/y are resolved against the active SVG viewport and accept
// absolute CSS/SVG lengths, including when the use node is transformed.
func TestUseCoordinatesResolveAgainstActiveViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs><rect id="target" width="8" height="8" fill="red"/></defs>
		<use href="#target" x="50%" y="50%"/>
		<use href="#target" x="1in" y="0" transform="translate(0 10)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, tc := range []struct {
		name string
		x, y int
	}{
		{"percentage use origin", 51, 41},
		{"absolute-unit use origin with transform", 97, 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := img.RGBAAt(tc.x, tc.y); got != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("pixel (%d,%d) = %#v, want opaque red", tc.x, tc.y, got)
			}
		})
	}
	if got := img.RGBAAt(1, 1); got != (color.RGBA{}) {
		t.Fatalf("unreferenced origin pixel = %#v, want transparent", got)
	}
}


// L412: use-instantiated symbols establish a viewport from use width/height,
// with percentages resolved against the containing SVG viewport and viewBox
// meet alignment applied to the referenced symbol contents.
func TestUseSymbolViewportDimensionsAndViewBoxAlignment(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<symbol id="tile" viewBox="0 0 10 10">
				<rect width="10" height="10" fill="red"/>
			</symbol>
		</defs>
		<use href="#tile" x="10" y="10" width="40" height="20"/>
		<use href="#tile" x="60" y="10" width="50%" height="25%"/>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, tc := range []struct {
		name string
		x, y int
	}{
		{"absolute use viewport with meet alignment", 21, 11},
		{"percentage use viewport with meet alignment", 76, 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := img.RGBAAt(tc.x, tc.y); got != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("pixel (%d,%d) = %#v, want opaque red", tc.x, tc.y, got)
			}
		})
	}
	for _, point := range [][2]int{{11, 11}, {61, 11}, {99, 31}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Fatalf("outside symbol content pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L413: nested use instances must resolve percentages in the symbol's
// viewBox coordinate system, then restore the containing root viewport.
func TestNestedUseSymbolViewportContextRestores(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<rect id="mark" width="4" height="4" fill="red"/>
			<symbol id="outer" viewBox="0 0 20 20">
				<use href="#mark" x="50%" y="50%"/>
			</symbol>
		</defs>
		<use href="#outer" x="10" y="10" width="40" height="40"/>
		<use href="#mark" x="50%" y="50%"/>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, tc := range []struct {
		name string
		x, y int
	}{
		{"inner use uses symbol viewBox", 31, 31},
		{"following use restores root viewport", 51, 41},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := img.RGBAAt(tc.x, tc.y); got != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("pixel (%d,%d) = %#v, want opaque red", tc.x, tc.y, got)
			}
		})
	}
}

// L413: symbol viewport overrides accept zero and valid percentages/absolute
// units, but reject negative, malformed, and non-finite values.
func TestUseViewportDimensionOverrideValidation(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  bool
	}{
		{"0", true},
		{"12", true},
		{"50%", true},
		{"1in", true},
		{"-1", false},
		{"-10%", false},
		{"NaN", false},
		{"Inf", false},
		{"12p x", false},
	} {
		t.Run(tc.value, func(t *testing.T) {
			if got := validUseViewportDimensionOverride(tc.value); got != tc.want {
				t.Fatalf("validUseViewportDimensionOverride(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}


// L414: when viewport context is unavailable, recover the source dimensions
// from the transformed destination extents, including skew and non-uniform
// scale. Singular absolute-extent matrices retain the finite legacy fallback.
func TestNestedSVGParentViewportSizeRecoversAffineExtents(t *testing.T) {
	tests := []struct {
		name string
		parent matrix
		bounds image.Rectangle
		wantWidth, wantHeight float64
	}{
		{
			name: "horizontal skew",
			parent: matrix{a: 1, b: 0, c: 0.5, d: 1},
			bounds: image.Rect(0, 0, 120, 80),
			wantWidth: 80, wantHeight: 80,
		},
		{
			name: "combined skew and non-uniform scale",
			parent: matrix{a: 2, b: 0.5, c: 1, d: 2},
			bounds: image.Rect(0, 0, 240, 200),
			wantWidth: 80, wantHeight: 80,
		},
		{
			name: "reflected axes",
			parent: matrix{a: -2, b: 0, c: 0, d: -4},
			bounds: image.Rect(0, 0, 120, 80),
			wantWidth: 60, wantHeight: 20,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			width, height := nestedSVGParentViewportSize(tc.parent, tc.bounds)
			if math.Abs(width-tc.wantWidth) > 1e-9 || math.Abs(height-tc.wantHeight) > 1e-9 {
				t.Fatalf("nestedSVGParentViewportSize() = (%g,%g), want (%g,%g)",
					width, height, tc.wantWidth, tc.wantHeight)
			}
		})
	}
}

func TestNestedSVGParentViewportSizeSingularFallbackIsFinite(t *testing.T) {
	// A 45-degree rotation makes the absolute-extent system singular, so the
	// helper must use its deterministic fallback rather than divide by zero.
	rootHalf := math.Sqrt(0.5)
	parent := matrix{a: rootHalf, b: rootHalf, c: -rootHalf, d: rootHalf}
	width, height := nestedSVGParentViewportSize(parent, image.Rect(0, 0, 120, 80))
	if !finiteMatrixValue(width) || !finiteMatrixValue(height) || width <= 0 || height <= 0 {
		t.Fatalf("singular fallback dimensions = (%g,%g), want finite positive values", width, height)
	}
}


// L415: viewBox coordinates must not replace the CSS-pixel viewport dimensions
// when a nested SVG omits width/height. The nested viewport defaults to the
// containing viewport and its clipping region must match the viewBox mapping.
func TestNestedSVGViewBoxUsesDefaultContainingViewportDimensions(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60">
		<svg x="20" y="10" viewBox="0 0 10 10">
			<rect width="10" height="10" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 80, Height: 60})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// The 10x10 viewBox is mapped into the default 80x60 nested viewport
	// using meet alignment. The painted square is 60x60 and centered.
	for _, point := range [][2]int{{31, 11}, {40, 20}, {79, 50}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("pixel (%d,%d) = %#v, want opaque red", point[0], point[1], got)
		}
	}
	if got := img.RGBAAt(25, 20); got != (color.RGBA{}) {
		t.Fatalf("meet-alignment gutter pixel = %#v, want transparent", got)
	}
}

// L415: a nested SVG without explicit dimensions or viewBox still establishes
// a default containing-viewport-sized clip; overflow="visible" disables it.
func TestNestedSVGDefaultViewportClippingWithoutDimensionsOrViewBox(t *testing.T) {
	render := func(overflow string) *image.RGBA {
		overflowAttr := ""
		if overflow != "" {
			overflowAttr = ` overflow="` + overflow + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60">
			<svg x="-10" y="-10"` + overflowAttr + `>
				<rect x="-20" y="-20" width="120" height="100" fill="red"/>
			</svg>
		</svg>`)
		img, err := Render(src, Options{Width: 80, Height: 60})
		if err != nil {
			t.Fatalf("Render(overflow=%q) error = %v", overflow, err)
		}
		return img
	}
	hidden := render("")
	visible := render("visible")
	if got := hidden.RGBAAt(65, 25); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("pixel inside default nested viewport = %#v, want opaque red", got)
	}
	if got := hidden.RGBAAt(75, 25); got != (color.RGBA{}) {
		t.Fatalf("pixel outside default nested viewport = %#v, want transparent", got)
	}
	if got := visible.RGBAAt(75, 25); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("overflow-visible pixel = %#v, want opaque red", got)
	}
}


// L422: the root viewBox defines user coordinates, while the requested raster
// dimensions define the destination viewport. meet, slice, and none must map
// the same viewBox differently without changing the output surface dimensions.
func TestRootViewBoxPreserveAspectRatioModesOnNonSquareSurface(t *testing.T) {
	tests := []struct {
		name string
		preserve string
		points [][2]int
		transparent [][2]int
	}{
		{
			name: "meet centers square content and leaves horizontal gutters",
			preserve: "xMidYMid meet",
			points: [][2]int{{25, 5}, {60, 40}, {99, 75}},
			transparent: [][2]int{{5, 40}, {115, 40}},
		},
		{
			name: "slice fills surface and crops vertical content",
			preserve: "xMidYMid slice",
			points: [][2]int{{5, 5}, {60, 5}, {115, 75}},
		},
		{
			name: "none maps axes independently",
			preserve: "none",
			points: [][2]int{{5, 5}, {60, 40}, {115, 75}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 100 100" preserveAspectRatio="` + tc.preserve + `"><rect width="100" height="100" fill="red"/></svg>`)
			img, err := Render(src, Options{Width: 120, Height: 80})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			if img.Bounds().Dx() != 120 || img.Bounds().Dy() != 80 {
				t.Fatalf("output bounds = %v, want 120x80", img.Bounds())
			}
			for _, point := range tc.points {
				if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{R:255,A:255}) {
					t.Errorf("expected painted pixel (%d,%d), got %#v", point[0], point[1], got)
				}
			}
			for _, point := range tc.transparent {
				if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
					t.Errorf("expected transparent pixel (%d,%d), got %#v", point[0], point[1], got)
				}
			}
		})
	}
}

// L422: zero viewBox extents are present but suppress rendering; malformed
// syntax is an error; negative extents invalidate the viewBox and fall back
// to the root dimensions rather than being treated as a zero-sized viewBox.
func TestRootViewBoxZeroMalformedAndNegativeExtents(t *testing.T) {
	for _, tc := range []struct {
		name string
		viewBox string
		wantError bool
		wantPaint bool
	}{
		{name: "zero width extent disables painting", viewBox: "0 0 0 10", wantPaint: false},
		{name: "zero height extent disables painting", viewBox: "0 0 10 0", wantPaint: false},
		{name: "malformed viewBox returns error", viewBox: "0 0 10", wantError: true},
		{name: "negative extent invalidates viewBox", viewBox: "0 0 -10 10", wantPaint: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="` + tc.viewBox + `"><rect width="100" height="100" fill="red"/></svg>`)
			img, err := Render(src, Options{Width: 40, Height: 40})
			if tc.wantError {
				if err == nil { t.Fatal("Render() error = nil, want malformed viewBox error") }
				return
			}
			if err != nil { t.Fatalf("Render() error = %v", err) }
			painted := img.RGBAAt(20, 20) == (color.RGBA{R:255,A:255})
			if painted != tc.wantPaint {
				t.Fatalf("center painted = %v, want %v", painted, tc.wantPaint)
			}
		})
	}
}


// L423: root preserveAspectRatio is a presentation attribute and participates
// in the same CSS cascade as other supported presentation properties.
func TestRootPreserveAspectRatioUsesCSSCascade(t *testing.T) {
	tests := []struct {
		name string
		prefix string
		attribute string
		inline string
		painted [2]int
		transparent [2]int
	}{
		{
			name: "presentation attribute default alignment",
			attribute: "xMidYMid meet",
			painted: [2]int{60, 40},
			transparent: [2]int{5, 40},
		},
		{
			name: "stylesheet overrides presentation attribute",
			prefix: "<style>#root { preserveAspectRatio: xMinYMin meet; }</style>",
			attribute: "xMidYMid meet",
			painted: [2]int{5, 40},
			transparent: [2]int{115, 40},
		},
		{
			name: "inline style overrides stylesheet",
			prefix: "<style>#root { preserveAspectRatio: xMinYMin meet; }</style>",
			attribute: "xMinYMin meet",
			inline: "preserveAspectRatio: xMaxYMax meet",
			painted: [2]int{115, 40},
			transparent: [2]int{5, 40},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			style := ""
			if tc.inline != "" { style = ` style="` + tc.inline + `"` }
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 100 100" id="root" preserveAspectRatio="` + tc.attribute + `"` + style + `>` + tc.prefix + `<rect width="100" height="100" fill="red"/></svg>`)
			img, err := Render(src, Options{Width: 120, Height: 80})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			if got := img.RGBAAt(tc.painted[0], tc.painted[1]); got != (color.RGBA{R:255,A:255}) {
				t.Errorf("painted point (%d,%d) = %#v", tc.painted[0], tc.painted[1], got)
			}
			if got := img.RGBAAt(tc.transparent[0], tc.transparent[1]); got != (color.RGBA{}) {
				t.Errorf("gutter point (%d,%d) = %#v, want transparent", tc.transparent[0], tc.transparent[1], got)
			}
		})
	}
}

// L423: SVG 2 preserveAspectRatio grammar does not include the SVG 1.1
// compatibility token defer; reject it rather than silently dropping it.
func TestRootPreserveAspectRatioRejectsDefer(t *testing.T) {
	value := "defer xMinYMin meet"
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100" preserveAspectRatio="` + value + `"><rect width="100" height="100" fill="red"/></svg>`)
	if _, err := Render(src, Options{Width: 120, Height: 80}); err == nil {
		t.Fatalf("Render(%q) error = nil, want SVG 2 grammar error", value)
	}
}


// L424: invalid alignment/mode tokens are rejected rather than silently
// normalized; SVG 2 rejects the legacy defer token and none still accepts
// only the defined optional meetOrSlice token.
func TestPreserveAspectRatioParserBoundaries(t *testing.T) {
	for _, tc := range []struct {
		value string
		wantError bool
	}{
		{value: ""},
		{value: "xMidYMid"},
		{value: "xMinYMax slice"},
		{value: "none meet"},
		{value: "none slice"},
		{value: "defer xMaxYMax meet", wantError: true},
		{value: "defer", wantError: true},
		{value: "defer xMidYMid extra", wantError: true},
		{value: "xCenterYMid"},
		{value: "xMinYMin stretch"},
		{value: "xMinYMin meet slice"},
		{value: "none stretch"},
	} {
		t.Run(tc.value, func(t *testing.T) {
			_, _, err := parsePreserveAspectRatio(tc.value)
			if (err != nil) != tc.wantError {
				t.Fatalf("parsePreserveAspectRatio(%q) error = %v, wantError %v", tc.value, err, tc.wantError)
			}
		})
	}
}

// L424: nested SVG viewBox mapping uses the same cascade as the root mapping.
// Inline style wins over a matching stylesheet declaration.
func TestNestedSVGPreserveAspectRatioUsesCSSCascade(t *testing.T) {
	for _, tc := range []struct {
		name string
		inline string
		painted [2]int
		gutter [2]int
	}{
		{name: "stylesheet left alignment", painted: [2]int{5, 40}, gutter: [2]int{115, 40}},
		{name: "inline right alignment", inline: ` style="preserveAspectRatio: xMaxYMax meet"`, painted: [2]int{115, 40}, gutter: [2]int{5, 40}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80"><style>#nested { preserveAspectRatio: xMinYMin meet; }</style><svg id="nested" width="120" height="80" viewBox="0 0 100 100"` + tc.inline + `><rect width="100" height="100" fill="red"/></svg></svg>`)
			img, err := Render(src, Options{Width: 120, Height: 80})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			if got := img.RGBAAt(tc.painted[0], tc.painted[1]); got != (color.RGBA{R:255,A:255}) {
				t.Errorf("painted point (%d,%d) = %#v", tc.painted[0], tc.painted[1], got)
			}
			if got := img.RGBAAt(tc.gutter[0], tc.gutter[1]); got != (color.RGBA{}) {
				t.Errorf("gutter point (%d,%d) = %#v, want transparent", tc.gutter[0], tc.gutter[1], got)
			}
		})
	}
}

// Invalid winning preserveAspectRatio values use the property's initial
// computed value instead of failing root viewport rendering.
func TestInvalidRootPreserveAspectRatioUsesInitialMapping(t *testing.T) {
	for _, declaration := range []string{
		`preserveAspectRatio="xCenterYMid"`,
		`style="preserveAspectRatio: xMinYMin stretch"`,
		`style="preserveAspectRatio: defer"`,
	} {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80" viewBox="0 0 100 100" ` + declaration + `><rect width="100" height="100" fill="red"/></svg>`)
		img, err := Render(src, Options{Width: 120, Height: 80})
		if err != nil {
			t.Errorf("Render(%s) error = %v, want initial-value fallback", declaration, err)
			continue
		}
		if got := img.RGBAAt(25, 40); got != (color.RGBA{R:255,A:255}) {
			t.Errorf("default-centered painted pixel = %#v, want opaque red", got)
		}
		if got := img.RGBAAt(5, 40); got != (color.RGBA{}) {
			t.Errorf("default-centered gutter pixel = %#v, want transparent", got)
		}
	}
}


// L425: stylesheet !important outranks a normal inline declaration; ID
// specificity outranks a later class rule; equal-specificity later rules win.
func TestRootPreserveAspectRatioCascadePrecedence(t *testing.T) {
	for _, tc := range []struct {
		name string
		style string
		inline string
		painted [2]int
		gutter [2]int
	}{
		{
			name: "important stylesheet beats normal inline",
			style: `#root { preserveAspectRatio: xMinYMin meet !important; }`,
			inline: ` style="preserveAspectRatio: xMaxYMax meet"`,
			painted: [2]int{5,40}, gutter: [2]int{115,40},
		},
		{
			name: "id specificity beats later class selector",
			style: `#root { preserveAspectRatio: xMinYMin meet; } .viewport { preserveAspectRatio: xMaxYMax meet; }`,
			inline: ` class="viewport"`,
			painted: [2]int{5,40}, gutter: [2]int{115,40},
		},
		{
			name: "later equal specificity rule wins",
			style: `.viewport { preserveAspectRatio: xMinYMin meet; } .viewport { preserveAspectRatio: xMaxYMax meet; }`,
			inline: ` class="viewport"`,
			painted: [2]int{115,40}, gutter: [2]int{5,40},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 100 100" id="root"` + tc.inline + `><style>` + tc.style + `</style><rect width="100" height="100" fill="red"/></svg>`)
			img, err := Render(src, Options{Width:120, Height:80})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			if got:=img.RGBAAt(tc.painted[0],tc.painted[1]); got!=(color.RGBA{R:255,A:255}) { t.Errorf("painted pixel = %#v",got) }
			if got:=img.RGBAAt(tc.gutter[0],tc.gutter[1]); got!=(color.RGBA{}) { t.Errorf("gutter pixel = %#v, want transparent",got) }
		})
	}
}

// L425: preserveAspectRatio is not inherited. An omitted nested declaration
// starts from xMidYMid meet, and sibling viewport mappings remain independent.
func TestNestedSVGPreserveAspectRatioInitialValueAndSiblingIsolation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="240" height="80">
		<svg x="0" width="120" height="80" viewBox="0 0 100 100" preserveAspectRatio="xMinYMin meet"><rect width="100" height="100" fill="red"/></svg>
		<svg x="120" width="120" height="80" viewBox="0 0 100 100"><rect width="100" height="100" fill="blue"/></svg>
	</svg>`)
	img, err := Render(src, Options{Width:240, Height:80})
	if err != nil { t.Fatalf("Render() error = %v",err) }
	checks:=[]struct{x,y int; want color.RGBA}{
		{5,40,color.RGBA{R:255,A:255}},
		{115,40,color.RGBA{}},
		{125,40,color.RGBA{}},
		{180,40,color.RGBA{B:255,A:255}},
		{235,40,color.RGBA{}},
	}
	for _,tc:=range checks { if got:=img.RGBAAt(tc.x,tc.y); got!=tc.want { t.Errorf("pixel (%d,%d) = %#v, want %#v",tc.x,tc.y,got,tc.want) } }
}


// L426: CSS-wide keywords use the property's initial value unless inherit is
// explicitly requested. Empty declarations do not mask a presentation attribute.
func TestPreserveAspectRatioCSSWideKeywords(t *testing.T) {
	for _, tc := range []struct {
		name string
		attribute string
		style string
		painted [2]int
		gutter [2]int
	}{
		{name:"initial overrides presentation attribute",attribute:"xMinYMin meet",style:` style="preserveAspectRatio: initial"`,painted:[2]int{60,40},gutter:[2]int{5,40}},
		{name:"unset uses non-inherited initial value",attribute:"xMinYMin meet",style:` style="preserveAspectRatio: unset"`,painted:[2]int{60,40},gutter:[2]int{5,40}},
		{name:"revert returns to initial value in current author-only cascade",attribute:"xMinYMin meet",style:` style="preserveAspectRatio: revert"`,painted:[2]int{60,40},gutter:[2]int{5,40}},
		{name:"empty declaration leaves presentation attribute effective",attribute:"xMinYMin meet",style:` style="preserveAspectRatio: "`,painted:[2]int{5,40},gutter:[2]int{115,40}},
	} {
		t.Run(tc.name,func(t *testing.T){
			src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 100 100" preserveAspectRatio="`+tc.attribute+`"`+tc.style+`><rect width="100" height="100" fill="red"/></svg>`)
			img,err:=Render(src,Options{Width:120,Height:80})
			if err!=nil {t.Fatalf("Render() error = %v",err)}
			if got:=img.RGBAAt(tc.painted[0],tc.painted[1]);got!=(color.RGBA{R:255,A:255}){t.Errorf("painted pixel = %#v",got)}
			if got:=img.RGBAAt(tc.gutter[0],tc.gutter[1]);got!=(color.RGBA{}){t.Errorf("gutter pixel = %#v",got)}
		})
	}
}

func TestNestedPreserveAspectRatioExplicitInheritAndUnset(t *testing.T) {
	for _,tc:=range []struct{name,keyword string; painted,gutter [2]int}{
		{name:"inherit",keyword:"inherit",painted:[2]int{5,40},gutter:[2]int{115,40}},
		{name:"unset",keyword:"unset",painted:[2]int{60,40},gutter:[2]int{5,40}},
	} {
		t.Run(tc.name,func(t *testing.T){
			src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80" preserveAspectRatio="xMinYMin meet"><svg width="120" height="80" viewBox="0 0 100 100" style="preserveAspectRatio: `+tc.keyword+`"><rect width="100" height="100" fill="red"/></svg></svg>`)
			img,err:=Render(src,Options{Width:120,Height:80})
			if err!=nil {t.Fatalf("Render() error = %v",err)}
			if got:=img.RGBAAt(tc.painted[0],tc.painted[1]);got!=(color.RGBA{R:255,A:255}){t.Errorf("painted pixel = %#v",got)}
			if got:=img.RGBAAt(tc.gutter[0],tc.gutter[1]);got!=(color.RGBA{}){t.Errorf("gutter pixel = %#v",got)}
		})
	}
}


// L427: CSS-wide keywords survive stylesheet parsing, and explicit inherit
// follows computed values through intermediate elements without declarations.
func TestNestedPreserveAspectRatioStylesheetKeywordsAndIntermediateInheritance(t *testing.T) {
	for _,tc:=range []struct{name,keyword string; painted,gutter [2]int; wantError bool}{
		{name:"stylesheet inherit through group",keyword:"inherit",painted:[2]int{5,40},gutter:[2]int{115,40}},
		{name:"stylesheet initial",keyword:"initial",painted:[2]int{60,40},gutter:[2]int{5,40}},
		{name:"stylesheet unset",keyword:"unset",painted:[2]int{60,40},gutter:[2]int{5,40}},
		{name:"invalid child value is rejected",keyword:"sideways",wantError:true},
	} {
		t.Run(tc.name,func(t *testing.T){
			src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80" preserveAspectRatio="xMinYMin meet">
			<style>#nested { preserveAspectRatio: `+tc.keyword+`; }</style>
			<g><svg id="nested" width="120" height="80" viewBox="0 0 100 100"><rect width="100" height="100" fill="red"/></svg></g>
			</svg>`)
			img,err:=Render(src,Options{Width:120,Height:80})
			if tc.wantError {if err==nil {t.Fatal("Render() error = nil, want invalid preserveAspectRatio error")};return}
			if err!=nil {t.Fatalf("Render() error = %v",err)}
			if got:=img.RGBAAt(tc.painted[0],tc.painted[1]);got!=(color.RGBA{R:255,A:255}){t.Errorf("painted pixel = %#v",got)}
			if got:=img.RGBAAt(tc.gutter[0],tc.gutter[1]);got!=(color.RGBA{}){t.Errorf("gutter pixel = %#v",got)}
		})
	}
}

// L427: a root-level inherit has no parent computed value and therefore uses
// the property's initial value.
func TestRootPreserveAspectRatioInheritUsesInitialValue(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 100 100" style="preserveAspectRatio: inherit"><rect width="100" height="100" fill="red"/></svg>`)
	img,err:=Render(src,Options{Width:120,Height:80})
	if err!=nil {t.Fatalf("Render() error = %v",err)}
	if got:=img.RGBAAt(60,40);got!=(color.RGBA{R:255,A:255}){t.Errorf("center pixel = %#v, want opaque red",got)}
	if got:=img.RGBAAt(5,40);got!=(color.RGBA{}){t.Errorf("left gutter = %#v, want transparent",got)}
}

// L428: CSS property names are ASCII-case-insensitive, duplicate declarations
// retain !important priority, and later declarations win within equal priority.
func TestPreserveAspectRatioCSSCaseAndDuplicateDeclarationCascade(t *testing.T) {
	for _, tc := range []struct {
		name, style, stylesheet string
		painted, gutter [2]int
	}{
		{
			name: "uppercase inline property name",
			style: `PRESERVEASPECTRATIO: xMinYMin meet`,
			painted: [2]int{5, 40}, gutter: [2]int{115, 40},
		},
		{
			name: "uppercase stylesheet property name",
			stylesheet: `#root { PRESERVEASPECTRATIO: xMinYMin meet; }`,
			painted: [2]int{5, 40}, gutter: [2]int{115, 40},
		},
		{
			name: "escaped inline property name",
			style: `preserve\41 spectRatio: xMinYMin meet`,
			painted: [2]int{5, 40}, gutter: [2]int{115, 40},
		},
		{
			name: "important inline declaration survives later normal duplicate",
			style: `preserveAspectRatio: xMinYMin meet !important; preserveAspectRatio: xMaxYMax meet`,
			painted: [2]int{5, 40}, gutter: [2]int{115, 40},
		},
		{
			name: "escaped important priority survives later normal duplicate",
			style: "preserveAspectRatio: xMinYMin meet !impor\\74 ant; preserveAspectRatio: xMaxYMax meet",
			painted: [2]int{5, 40}, gutter: [2]int{115, 40},
		},
		{
			name: "escaped important priority after comment remains important",
			style: "preserveAspectRatio: xMinYMin meet ! /* priority */ impor\\74 ant; preserveAspectRatio: xMaxYMax meet",
			painted: [2]int{5, 40}, gutter: [2]int{115, 40},
		},
		{
			name: "escaped important near match is not a priority flag",
			style: "preserveAspectRatio: xMinYMin meet !impor\\74 antX; preserveAspectRatio: xMaxYMax meet",
			painted: [2]int{115, 40}, gutter: [2]int{5, 40},
		},
		{
			name: "later important inline duplicate wins",
			style: `preserveAspectRatio: xMinYMin meet !important; preserveAspectRatio: xMaxYMax meet !ImPoRtAnT`,
			painted: [2]int{115, 40}, gutter: [2]int{5, 40},
		},
		{
			name: "important stylesheet duplicate survives later normal rule",
			stylesheet: `#root { preserveAspectRatio: xMinYMin meet !important; preserveAspectRatio: xMaxYMax meet; }`,
			painted: [2]int{5, 40}, gutter: [2]int{115, 40},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			styleAttr := ""
			if tc.style != "" { styleAttr = ` style="` + tc.style + `"` }
			styleElement := ""
			if tc.stylesheet != "" { styleElement = "<style>" + tc.stylesheet + "</style>" }
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 100 100" id="root"` + styleAttr + `>` + styleElement + `<rect width="100" height="100" fill="red"/></svg>`)
			img, err := Render(src, Options{Width: 120, Height: 80})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			if got := img.RGBAAt(tc.painted[0], tc.painted[1]); got != (color.RGBA{R: 255, A: 255}) {
				t.Errorf("painted pixel = %#v, want opaque red", got)
			}
			if got := img.RGBAAt(tc.gutter[0], tc.gutter[1]); got != (color.RGBA{}) {
				t.Errorf("gutter pixel = %#v, want transparent", got)
			}
		})
	}
}

// L428: explicit inherit follows a computed value from a styled intermediate
// group, while an adjacent viewport without a declaration uses the initial value.
func TestNestedPreserveAspectRatioStyledAncestorInheritanceAndSiblingIsolation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="240" height="80">
		<style>
			#host { preserveAspectRatio: xMaxYMax meet; }
			#inherited { preserveAspectRatio: inherit; }
		</style>
		<g id="host">
			<svg id="inherited" width="120" height="80" viewBox="0 0 100 100">
				<rect width="100" height="100" fill="red"/>
			</svg>
			<svg x="120" width="120" height="80" viewBox="0 0 100 100">
				<rect width="100" height="100" fill="blue"/>
			</svg>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 240, Height: 80})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	checks := []struct { x, y int; want color.RGBA }{
		{5, 40, color.RGBA{}},
		{45, 40, color.RGBA{R: 255, A: 255}},
		{125, 40, color.RGBA{}},
		{180, 40, color.RGBA{B: 255, A: 255}},
		{235, 40, color.RGBA{}},
	}
	for _, tc := range checks {
		if got := img.RGBAAt(tc.x, tc.y); got != tc.want {
			t.Errorf("pixel (%d,%d) = %#v, want %#v", tc.x, tc.y, got, tc.want)
		}
	}
}

// L428: CSS-wide keywords use CSS identifier escape decoding and ASCII case folding.
func TestPreserveAspectRatioEscapedAndCaseInsensitiveCSSWideKeywords(t *testing.T) {
	for _, tc := range []struct { name, declaration string }{
		{name: "uppercase initial", declaration: "INITIAL"},
		{name: "uppercase unset", declaration: "UNSET"},
		{name: "escaped inherit", declaration: `in\68 erit`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 100 100" style="preserveAspectRatio: ` + tc.declaration + `"><rect width="100" height="100" fill="red"/></svg>`)
			img, err := Render(src, Options{Width: 120, Height: 80})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			if got := img.RGBAAt(60, 40); got != (color.RGBA{R: 255, A: 255}) { t.Errorf("center pixel = %#v, want opaque red", got) }
			if got := img.RGBAAt(5, 40); got != (color.RGBA{}) { t.Errorf("left gutter = %#v, want transparent", got) }
		})
	}
}

func TestPreserveAspectRatioEscapedInheritUsesParentComputedValue(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80"><g style="preserveAspectRatio: xMaxYMax meet"><svg width="120" height="80" viewBox="0 0 100 100" style="preserveAspectRatio: in\68 erit"><rect width="100" height="100" fill="red"/></svg></g></svg>`)
	img, err := Render(src, Options{Width: 120, Height: 80})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.RGBAAt(5, 40); got != (color.RGBA{}) { t.Errorf("left gutter = %#v, want transparent", got) }
	if got := img.RGBAAt(45, 40); got != (color.RGBA{R: 255, A: 255}) { t.Errorf("right-aligned content = %#v, want opaque red", got) }
}

func TestPreserveAspectRatioCSSWideKeywordsInStylesheet(t *testing.T) {
	t.Run("uppercase initial overrides presentation attribute", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" id="root" width="200" height="100" viewBox="0 0 100 100" preserveAspectRatio="xMinYMin meet"><style>#root { preserveAspectRatio: INITIAL; }</style><rect width="100" height="100" fill="red"/></svg>`)
		img, err := Render(src, Options{Width: 120, Height: 80})
		if err != nil { t.Fatalf("Render() error = %v", err) }
		if got := img.RGBAAt(5, 40); got != (color.RGBA{}) { t.Errorf("left gutter = %#v, want transparent", got) }
	})
	t.Run("uppercase inherit follows stylesheet parent", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80"><style>#parent { preserveAspectRatio: xMaxYMax meet; } #child { preserveAspectRatio: INHERIT; }</style><g id="parent"><svg id="child" width="120" height="80" viewBox="0 0 100 100"><rect width="100" height="100" fill="red"/></svg></g></svg>`)
		img, err := Render(src, Options{Width: 120, Height: 80})
		if err != nil { t.Fatalf("Render() error = %v", err) }
		if got := img.RGBAAt(5, 40); got != (color.RGBA{}) { t.Errorf("left gutter = %#v, want transparent", got) }
		if got := img.RGBAAt(45, 40); got != (color.RGBA{R: 255, A: 255}) { t.Errorf("right-aligned content = %#v, want opaque red", got) }
	})
}


// L522: nested SVG overflow values clip in the transformed viewport coordinate
// space. A non-zero viewBox origin and a translated nested viewport make sure
// clipping is not accidentally applied in the viewBox or untransformed space.
func TestNestedSVGOverflowClippingValueMatrix(t *testing.T) {
	tests := []struct {
		name        string
		overflow    string
		wantOutside bool
	}{
		{name: "initial hidden", overflow: ""},
		{name: "explicit hidden", overflow: "hidden"},
		{name: "clip", overflow: "clip"},
		{name: "scroll", overflow: "scroll"},
		{name: "visible", overflow: "visible", wantOutside: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overflowAttr := ""
			if tt.overflow != "" {
				overflowAttr = " overflow=\"" + tt.overflow + "\""
			}
			src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"100\" height=\"80\">" +
				"<svg x=\"10\" y=\"10\" width=\"30\" height=\"20\" viewBox=\"10 20 10 10\" " +
				"preserveAspectRatio=\"none\" transform=\"translate(5 3)\"" + overflowAttr + ">" +
				"<rect x=\"10\" y=\"20\" width=\"30\" height=\"10\" fill=\"red\"/>" +
				"</svg></svg>")
			img, err := Render(src, Options{Width: 100, Height: 80})
			if err != nil {
				t.Fatalf("Render(overflow=%q) error = %v", tt.overflow, err)
			}
			inside := img.RGBAAt(30, 20)
			if inside != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("inside transformed viewport pixel = %#v, want opaque red", inside)
			}
			outside := img.RGBAAt(50, 20)
			if tt.wantOutside {
				if outside != (color.RGBA{R: 255, A: 255}) {
					t.Fatalf("overflow=%q outside pixel = %#v, want opaque red", tt.overflow, outside)
				}
			} else if outside != (color.RGBA{}) {
				t.Fatalf("overflow=%q outside pixel = %#v, want transparent", tt.overflow, outside)
			}
		})
	}
}



// L641: circle radii use the normalized viewport diagonal; ellipse axes and
// line endpoints use their respective horizontal/vertical viewport bases.
func TestViewportPercentageLengthsForCircleEllipseAndLine(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
		<circle cx="25%" cy="25%" r="25%" fill="red"/>
		<ellipse cx="75%" cy="50%" rx="10%" ry="20%" fill="blue"/>
		<line x1="10%" y1="90%" x2="90%" y2="90%" stroke="green" stroke-width="2"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	bounds, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 100, 60, 16, 16)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
	}
	radius := math.Hypot(100, 60) / math.Sqrt2 * 0.25
	if !bounds.valid ||
		math.Abs(bounds.minX-(25-radius)) > 1e-9 ||
		math.Abs(bounds.minY-(15-radius)) > 1e-9 ||
		bounds.maxX != 90 || bounds.maxY != 54 {
		t.Fatalf("percentage basic-shape bounds = %#v, want min=(%g,%g) max=(90,54)", bounds, 25-radius, 15-radius)
	}

	img, err := Render(src, Options{Width: 100, Height: 60})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	red := color.NRGBAModel.Convert(img.At(25, 15)).(color.NRGBA)
	if red.R < 200 || red.G > 30 || red.B > 30 || red.A < 240 {
		t.Fatalf("percentage circle center = %#v, want opaque red", red)
	}
	if got := color.NRGBAModel.Convert(img.At(47, 15)).(color.NRGBA); got.A != 0 {
		t.Fatalf("outside percentage circle = %#v, want transparent", got)
	}
	blue := color.NRGBAModel.Convert(img.At(75, 30)).(color.NRGBA)
	if blue.B < 200 || blue.R > 30 || blue.G > 30 || blue.A < 240 {
		t.Fatalf("percentage ellipse center = %#v, want opaque blue", blue)
	}
	if got := color.NRGBAModel.Convert(img.At(86, 30)).(color.NRGBA); got.A != 0 {
		t.Fatalf("outside percentage ellipse = %#v, want transparent", got)
	}
	green := color.NRGBAModel.Convert(img.At(50, 54)).(color.NRGBA)
	if green.G < 100 || green.R > 80 || green.A < 200 {
		t.Fatalf("percentage line sample = %#v, want visible green stroke", green)
	}
}


func TestRectCornerRadiiUseSVG2AutoPercentagesAndClamping(t *testing.T) {
	tests := []struct {
		name, rx, ry string
		wantRX, wantRY float64
	}{
		{name:"both auto", wantRX:0, wantRY:0},
		{name:"rx percentage and ry auto", rx:"20%", ry:"auto", wantRX:20, wantRY:20},
		{name:"rx auto and ry percentage", rx:"auto", ry:"25%", wantRX:15, wantRY:15},
		{name:"independent viewport axes", rx:"10%", ry:"25%", wantRX:10, wantRY:15},
		{name:"clamped to half dimensions", rx:"40%", ry:"40%", wantRX:20, wantRY:15},
		{name:"negative resolves as auto", rx:"-4", ry:"8", wantRX:8, wantRY:8},
	}
	for _, tt := range tests {
		t.Run(tt.name,func(t *testing.T){
			rx,ry:=svgRectCornerRadii(tt.rx,tt.ry,100,60,40,30,16,16)
			if math.Abs(rx-tt.wantRX)>1e-9||math.Abs(ry-tt.wantRY)>1e-9 {
				t.Fatalf("radii=(%g,%g), want (%g,%g)",rx,ry,tt.wantRX,tt.wantRY)
			}
		})
	}

	// CSS geometry properties override presentation attributes, and the
	// resulting used radii are applied by the actual rectangle rasterizer.
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
		<rect x="10" y="10" width="40" height="30" rx="1" ry="1"
			style="rx:10%; ry:25%;" fill="red"/>
	</svg>`)
	img,err:=Render(src,Options{Width:100,Height:60})
	if err!=nil{t.Fatalf("Render() error = %v",err)}
	corner:=color.NRGBAModel.Convert(img.At(11,11)).(color.NRGBA)
	if corner.A!=0{t.Fatalf("rounded corner pixel = %#v, want transparent",corner)}
	center:=color.NRGBAModel.Convert(img.At(30,25)).(color.NRGBA)
	if center.R<200||center.G>30||center.B>30||center.A<240{
		t.Fatalf("rectangle center = %#v, want opaque red",center)
	}
}


func TestEllipseAutoRadiiUseSVG2GeometryProperties(t *testing.T) {
	tests := []struct {
		name, rx, ry string
		wantRX, wantRY float64
	}{
		{name:"both auto", wantRX:0, wantRY:0},
		{name:"horizontal percentage and vertical auto", rx:"20%", ry:"auto", wantRX:20, wantRY:20},
		{name:"horizontal auto and vertical percentage", rx:"auto", ry:"25%", wantRX:15, wantRY:15},
		{name:"negative horizontal resolves as auto", rx:"-4", ry:"8", wantRX:8, wantRY:8},
		{name:"negative vertical resolves as auto", rx:"12", ry:"-4", wantRX:12, wantRY:12},
		{name:"no rectangle-specific clamping", rx:"80%", ry:"auto", wantRX:80, wantRY:80},
		{name:"both negative resolve to zero", rx:"-4", ry:"-8", wantRX:0, wantRY:0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rx, ry := svgEllipseRadii(tt.rx, tt.ry, 100, 60, 16, 16)
			if math.Abs(rx-tt.wantRX)>1e-9 || math.Abs(ry-tt.wantRY)>1e-9 {
				t.Fatalf("ellipse radii=(%g,%g), want (%g,%g)", rx, ry, tt.wantRX, tt.wantRY)
			}
		})
	}

	// CSS geometry properties override presentation attributes for both
	// geometry measurement and painting.
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
		<ellipse cx="50" cy="30" rx="1" ry="1"
			style="rx:20%; ry:auto;" fill="blue"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 100, 60, 16, 16)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
	if !bounds.valid || bounds.minX != 30 || bounds.maxX != 70 || bounds.minY != 10 || bounds.maxY != 50 {
		t.Fatalf("ellipse bounds = %#v, want [30,10]-[70,50]", bounds)
	}
	img, err := Render(src, Options{Width:100, Height:60})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	center := color.NRGBAModel.Convert(img.At(50,30)).(color.NRGBA)
	if center.B < 200 || center.R > 30 || center.G > 30 || center.A < 240 {
		t.Fatalf("ellipse center = %#v, want opaque blue", center)
	}
	outside := color.NRGBAModel.Convert(img.At(25,30)).(color.NRGBA)
	if outside.A != 0 { t.Fatalf("ellipse outside pixel = %#v, want transparent", outside) }
}


func TestCircleGeometryPropertiesUseCSSCascadeAndNormalizedDiagonal(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
		<circle cx="0" cy="0" r="1" style="cx:25%; cy:50%; r:25%;" fill="red"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	circle := root.children[0]
	bounds, err := nodeGeometryBoundsWithViewport(circle, nil, make(map[string]bool), 100, 60, 16, 16)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
	radius := math.Hypot(100,60)/math.Sqrt2*0.25
	if !bounds.valid || math.Abs(bounds.minX-(25-radius))>1e-9 || math.Abs(bounds.maxX-(25+radius))>1e-9 ||
		math.Abs(bounds.minY-(30-radius))>1e-9 || math.Abs(bounds.maxY-(30+radius))>1e-9 {
		t.Fatalf("CSS circle bounds = %#v, want center (25,30) radius %g",bounds,radius)
	}
	img, err := Render(src,Options{Width:100,Height:60})
	if err != nil { t.Fatalf("Render() error = %v",err) }
	center:=color.NRGBAModel.Convert(img.At(25,30)).(color.NRGBA)
	if center.R<200||center.G>30||center.B>30||center.A<240 { t.Fatalf("circle center = %#v, want opaque red",center) }

	for _, invalid := range []string{`<circle cx="50" cy="30" r="-5" fill="blue"/>`,
		`<circle cx="50" cy="30" r="20" style="r:-5" fill="blue"/>`} {
		badSrc:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">`+invalid+`</svg>`)
		badRoot,parseErr:=parseSVG(strings.NewReader(string(badSrc)))
		if parseErr!=nil { t.Fatalf("parse invalid-radius SVG: %v",parseErr) }
		badBounds,boundsErr:=nodeGeometryBoundsWithViewport(badRoot.children[0],nil,make(map[string]bool),100,60,16,16)
		if boundsErr!=nil { t.Fatalf("negative circle radius must not error: %v",boundsErr) }
		if badBounds.valid { t.Fatalf("negative circle radius bounds = %#v, want empty",badBounds) }
		badImg,renderErr:=Render(badSrc,Options{Width:100,Height:60})
		if renderErr!=nil { t.Fatalf("Render() with negative radius: %v",renderErr) }
		if got:=color.NRGBAModel.Convert(badImg.At(50,30)).(color.NRGBA);got.A!=0 {
			t.Fatalf("negative-radius circle pixel = %#v, want transparent",got)
		}
	}
}


func TestLegacyGeometryBoundsUseCSSShapeProperties(t *testing.T) {
	circle := &svgNode{name:"circle",attrs:map[string]string{
		"cx":"1","cy":"2","r":"3","style":"cx:20; cy:30; r:10",
	}}
	bounds,err:=nodeGeometryBounds(circle,nil,nil)
	if err!=nil { t.Fatalf("nodeGeometryBounds(circle) error = %v",err) }
	if !bounds.valid||bounds.minX!=10||bounds.maxX!=30||bounds.minY!=20||bounds.maxY!=40 {
		t.Fatalf("circle bounds = %#v, want [10,20]-[30,40]",bounds)
	}

	ellipse:=&svgNode{name:"ellipse",attrs:map[string]string{
		"cx":"50","cy":"40","rx":"2","ry":"3","style":"rx:12; ry:auto",
	}}
	bounds,err=nodeGeometryBounds(ellipse,nil,nil)
	if err!=nil { t.Fatalf("nodeGeometryBounds(ellipse) error = %v",err) }
	if !bounds.valid||bounds.minX!=38||bounds.maxX!=62||bounds.minY!=28||bounds.maxY!=52 {
		t.Fatalf("ellipse bounds = %#v, want [38,28]-[62,52]",bounds)
	}

	negative:=&svgNode{name:"circle",attrs:map[string]string{"cx":"10","cy":"10","r":"-2"}}
	bounds,err=nodeGeometryBounds(negative,nil,nil)
	if err!=nil { t.Fatalf("negative circle radius should disable shape, got %v",err) }
	if bounds.valid { t.Fatalf("negative circle bounds = %#v, want empty",bounds) }

	percent:=&svgNode{name:"circle",attrs:map[string]string{"cx":"50%","cy":"50%","r":"25%"}}
	budget:=&temporarySurfaceBudget{viewportWidth:100,viewportHeight:60}
	bounds,err=nodeGeometryBounds(percent,nil,nil,budget)
	if err!=nil { t.Fatalf("percentage circle bounds error = %v",err) }
	r:=math.Hypot(100,60)/math.Sqrt2*.25
	if !bounds.valid||math.Abs(bounds.minX-(50-r))>1e-9||math.Abs(bounds.maxX-(50+r))>1e-9||
		math.Abs(bounds.minY-(30-r))>1e-9||math.Abs(bounds.maxY-(30+r))>1e-9 {
		t.Fatalf("percentage circle bounds = %#v, want radius %g around (50,30)",bounds,r)
	}
}


// L681: preserveAspectRatio accepts CSS custom-property substitution on both
// root and nested SVG viewports, including inherited values and var() fallback.
func TestPreserveAspectRatioResolvesCSSCustomProperties(t *testing.T) {
	tests := []struct {
		name, markup string
		painted, transparent image.Point
	}{
		{
			name: "root custom property",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 100 100"
				style="--viewport-fit: xMinYMin meet; preserveAspectRatio: var(--viewport-fit)">
				<rect width="100" height="100" fill="red"/>
			</svg>`,
			painted: image.Pt(10, 50), transparent: image.Pt(150, 50),
		},
		{
			name: "root nested fallback",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 100 100"
				style="preserveAspectRatio: var(--missing, xMinYMin meet)">
				<rect width="100" height="100" fill="red"/>
			</svg>`,
			painted: image.Pt(10, 50), transparent: image.Pt(150, 50),
		},
		{
			name: "nested viewport inherited custom property",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
				<g style="--viewport-fit: xMaxYMax meet">
					<svg width="200" height="100" viewBox="0 0 100 100"
						style="preserveAspectRatio: var(--viewport-fit)">
						<rect width="100" height="100" fill="red"/>
					</svg>
				</g>
			</svg>`,
			painted: image.Pt(150, 50), transparent: image.Pt(50, 50),
		},
		{
			name: "cyclic variable uses initial value",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 100 100"
				style="--fit-a: var(--fit-b); --fit-b: var(--fit-a); preserveAspectRatio: var(--fit-a, xMinYMin meet)">
				<rect width="100" height="100" fill="red"/>
			</svg>`,
			painted: image.Pt(100, 50), transparent: image.Pt(10, 50),
		},
		{
			name: "unresolved variable uses initial value",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 100 100"
				style="preserveAspectRatio: var(--missing)">
				<rect width="100" height="100" fill="red"/>
			</svg>`,
			painted: image.Pt(100, 50), transparent: image.Pt(10, 50),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render([]byte(tt.markup), Options{Width: 200, Height: 100})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			painted := color.NRGBAModel.Convert(img.At(tt.painted.X, tt.painted.Y)).(color.NRGBA)
			if painted.R < 200 || painted.G > 30 || painted.B > 30 || painted.A < 240 {
				t.Fatalf("painted pixel at %v = %#v, want opaque red", tt.painted, painted)
			}
			transparent := color.NRGBAModel.Convert(img.At(tt.transparent.X, tt.transparent.Y)).(color.NRGBA)
			if transparent.A != 0 {
				t.Fatalf("transparent pixel at %v = %#v, want transparent", tt.transparent, transparent)
			}
		})
	}
}


// L683: nested SVG x/y/width/height use computed CSS custom-property values,
// while percentage lengths remain relative to the containing viewport.
func TestNestedSVGViewportLengthsResolveCSSCustomProperties(t *testing.T) {
	tests := []struct {
		name, markup string
		inside, outsideLeft, outsideRight, outsideBottom image.Point
	}{
		{
			name: "inherited variables under transformed parent",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80" viewBox="0 0 100 80">
				<g transform="translate(2 3)" style="--nested-x: 20%; --nested-y: 10%; --nested-width: 60%; --nested-height: 80%">
					<svg viewBox="0 0 30 20" preserveAspectRatio="none"
						style="x: var(--nested-x); y: var(--nested-y); width: var(--nested-width); height: var(--nested-height)">
						<rect width="30" height="20" fill="red"/>
					</svg>
				</g>
			</svg>`,
			inside: image.Pt(30, 20), outsideLeft: image.Pt(21, 20),
			outsideRight: image.Pt(82, 20), outsideBottom: image.Pt(30, 75),
		},
		{
			name: "fallback chain and invalid value auto behavior",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80" viewBox="0 0 100 80">
				<svg viewBox="0 0 30 20" preserveAspectRatio="none"
					style="x: var(--missing-x, 20%); y: var(--missing-y); width: var(--missing-width, 60%); height: 80%">
					<rect width="30" height="20" fill="blue"/>
				</svg>
			</svg>`,
			inside: image.Pt(30, 20), outsideLeft: image.Pt(19, 20),
			outsideRight: image.Pt(80, 20), outsideBottom: image.Pt(30, 64),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render([]byte(tt.markup), Options{Width: 100, Height: 80})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			inside := color.NRGBAModel.Convert(img.At(tt.inside.X, tt.inside.Y)).(color.NRGBA)
			if inside.A < 240 {
				t.Fatalf("inside pixel at %v = %#v, want opaque paint", tt.inside, inside)
			}
			for _, point := range []image.Point{tt.outsideLeft, tt.outsideRight, tt.outsideBottom} {
				outside := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
				if outside.A != 0 {
					t.Fatalf("outside pixel at %v = %#v, want transparent", point, outside)
				}
			}
		})
	}
}


// L685: line geometry uses the same computed CSS geometry-property resolver
// in both the bounds prepass and rasterization.
func TestLineGeometryResolvesCSSCustomProperties(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
		<g style="--line-x1:10%; --line-y1:20%; --line-x2:80%; --line-y2:80%">
			<line x1="0" y1="0" x2="100" y2="60"
				style="x1:var(--line-x1); y1:var(--line-y1); x2:var(--line-x2); y2:var(--line-y2)"
				stroke="red" stroke-width="2"/>
		</g>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	line := root.children[0].children[0]
	bounds, err := nodeGeometryBoundsWithViewport(line, nil, make(map[string]bool), 100, 60, 16, 16)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
	if !bounds.valid || bounds.minX != 10 || bounds.minY != 12 || bounds.maxX != 80 || bounds.maxY != 48 {
		t.Fatalf("line custom-property bounds = %#v, want [10,12]-[80,48]", bounds)
	}
	img, err := Render(src, Options{Width: 100, Height: 60})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, point := range [][2]int{{10,12},{45,30},{80,48}} {
		got := color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("line custom-property pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{5,12},{85,48},{45,20}} {
		got := color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA)
		if got.A != 0 { t.Errorf("line custom-property exterior %v = %#v, want transparent", point, got) }
	}
}


// Invalid computed CSS geometry values use the initial value instead of
// reviving a lower-priority presentation attribute.
func TestLineGeometryInvalidCustomPropertiesUseInitialValues(t *testing.T) {
	tests := []struct {
		name, style string
	}{
		{name: "missing variable", style: "x1:var(--missing); y1:var(--missing); x2:80; y2:48"},
		{name: "cyclic variable", style: "--a:var(--b); --b:var(--a); x1:var(--a); y1:var(--a); x2:80; y2:48"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
				<line x1="90" y1="50" x2="100" y2="60" style="` + tt.style + `" stroke="red" stroke-width="2"/>
			</svg>`)
			root, err := parseSVG(strings.NewReader(string(src)))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 100, 60, 16, 16)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
			if !bounds.valid || bounds.minX != 0 || bounds.minY != 0 || bounds.maxX != 80 || bounds.maxY != 48 {
				t.Fatalf("invalid custom-property line bounds = %#v, want [0,0]-[80,48]", bounds)
			}
		})
	}
}


// CSS-wide keywords are applied at computed-value time for non-inherited SVG
// geometry properties: inherit explicitly reads the parent; initial/unset use
// the property's initial geometry value rather than its presentation attr.
func TestLineGeometryCSSWideKeywords(t *testing.T) {
	tests := []struct {
		name, markup string
		want image.Rectangle
	}{
		{
			name: "explicit inherit",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
				<g style="x1:20; y1:10; x2:80; y2:40">
					<line x1="90" y1="50" x2="5" y2="5"
						style="x1:inherit; y1:inherit; x2:inherit; y2:inherit"
						stroke="red" stroke-width="2"/>
				</g>
			</svg>`,
			want: image.Rect(20, 10, 81, 41),
		},
		{
			name: "initial and unset do not revive attributes",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
				<line x1="90" y1="50" x2="80" y2="40"
					style="x1:initial; y1:unset; x2:initial; y2:unset"
					stroke="red" stroke-width="2"/>
			</svg>`,
			want: image.Rect(0, 0, 1, 1),
		},
		{
			name: "stylesheet declaration beats presentation attribute",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
				<style>line { x1: 15; y1: 12; x2: 75; y2: 42 }</style>
				<line x1="90" y1="50" x2="80" y2="55" stroke="red" stroke-width="2"/>
			</svg>`,
			want: image.Rect(15, 12, 76, 43),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tt.markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			var line *svgNode
			var find func(*svgNode)
			find = func(n *svgNode) {
				if n == nil || line != nil { return }
				if n.name == "line" { line = n; return }
				for _, child := range n.children { find(child) }
			}
			find(root)
			if line == nil { t.Fatal("line element not found") }
			bounds, err := nodeGeometryBoundsWithViewport(line, nil, make(map[string]bool), 100, 60, 16, 16)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
			if !bounds.valid { t.Fatal("line bounds are invalid") }
			got := image.Rect(int(bounds.minX), int(bounds.minY), int(bounds.maxX)+1, int(bounds.maxY)+1)
			if got != tt.want { t.Fatalf("line bounds = %v, want %v", got, tt.want) }
		})
	}
}


func TestLineGeometryInlineRevertLayerUsesPreviousCascadeLayer(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
		<style>
			@layer base { line { x1: 10; y1: 11; x2: 70; y2: 41 } }
			line { x1: 30; y1: 31; x2: 90; y2: 51 }
		</style>
		<line x1="5" y1="6" x2="7" y2="8"
			style="x1: revert-layer; y1: revert-layer; x2: revert-layer; y2: revert-layer"
			stroke="red" stroke-width="2"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	var line *svgNode
	var find func(*svgNode)
	find = func(n *svgNode) {
		if n == nil || line != nil { return }
		if n.name == "line" { line = n; return }
		for _, child := range n.children { find(child) }
	}
	find(root)
	if line == nil { t.Fatal("line element not found") }
	for key, want := range map[string]string{"x1":"10", "y1":"11", "x2":"70", "y2":"41"} {
		if got := svgGeometryProperty(line, key); got != want {
			t.Errorf("%s = %q, want previous cascade layer value %q", key, got, want)
		}
	}
}

func TestLineGeometryInlineDeclarationImportanceAndDuplicates(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			@layer base { line { x1: 10 } }
			line { x1: 30 }
		</style>
		<line id="important" style="x1: 15 !important; x1: revert-layer"/>
		<line id="duplicate" style="x1: revert-layer; x1: 22"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	if got := svgGeometryProperty(findByID("important"), "x1"); got != "15" {
		t.Errorf("important declaration winner = %q, want 15", got)
	}
	if got := svgGeometryProperty(findByID("duplicate"), "x1"); got != "22" {
		t.Errorf("last same-importance declaration = %q, want 22", got)
	}
}


func TestGeometryRevertLayerAcrossElementFamilies(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
		<style>
			@layer base {
				rect { x: 11 }
				image { x: 12 }
				use { x: 13 }
				line { x1: 14 }
			}
			rect, image, use, line { x: 31; x1: 34 }
		</style>
		<rect id="shape" x="1" style="x: revert-layer"/>
		<image id="image" x="2" width="5" height="5" href="data:image/png;base64," style="x: revert-layer"/>
		<use id="use" x="3" href="#target" style="x: revert-layer"/>
		<line id="line" x1="4" y1="0" x2="5" y2="0" style="x1: revert-layer"/>
		<rect id="target" width="1" height="1"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tt := range []struct{ id, property, want string }{
		{"shape", "x", "11"},
		{"image", "x", "12"},
		{"use", "x", "3"},
		{"line", "x1", "14"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			node := findByID(tt.id)
			if node == nil { t.Fatalf("element %q not found", tt.id) }
			if got := svgGeometryProperty(node, tt.property); got != tt.want {
				t.Errorf("%s = %q, want previous layer value %q", tt.property, got, tt.want)
			}
		})
	}
}

func TestInlineImportantGeometryOutranksImportantCascadeLayers(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			@layer first { rect { x: 17 !important } }
			@layer second { rect { x: 27 !important } }
		</style>
		<rect id="target" x="3" style="x: 37 !important" width="5" height="5"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	var target *svgNode
	var walk func(*svgNode)
	walk = func(n *svgNode) {
		if n == nil || target != nil { return }
		if n.attrs["id"] == "target" { target = n; return }
		for _, child := range n.children { walk(child) }
	}
	walk(root)
	if target == nil { t.Fatal("target rect not found") }
	if got := svgGeometryProperty(target, "x"); got != "37" {
		t.Errorf("inline important x = %q, want 37 because element-attached styles outrank stylesheet layers", got)
	}
}


// L690: named nested, anonymous, and repeated layer rollback share the same
// geometry cascade resolver. These cases deliberately stay in this existing
// geometry test file rather than creating per-layer test files.
func TestGeometryNestedAndAnonymousCascadeLayerRollback(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			@layer outer {
				@layer first { rect#nested { x: 10 } }
				@layer second { rect#nested { x: 20 } }
			}
			@layer { rect#anonymous { x: 11 } }
			@layer { rect#anonymous { x: 22 } }
			@layer outerRollback {
				@layer first { rect#nestedRollback { x: 10 } }
				@layer second { rect#nestedRollback { x: 20 } }
			}
			@layer firstRollback { rect#multiRollback { x: 10 } }
			@layer secondRollback { rect#multiRollback { x: revert-layer } }
			@layer thirdRollback { rect#multiRollback { x: revert-layer } }
			@layer importantOuter {
				@layer first { rect#importantNested { x: 10 !important } }
				@layer second { rect#importantNested { x: 20 !important } }
			}
			@layer importantFirst { rect#importantInline { x: 10 !important } }
			@layer importantSecond { rect#importantInline { x: 20 !important } }
			rect#importantInline { x: 30 !important }
		</style>
		<rect id="nested" x="1" style="x: revert-layer"/>
		<rect id="anonymous" x="2" style="x: revert-layer"/>
		<rect id="nestedRollback" x="3" style="x: revert-layer"/>
		<rect id="multiRollback" x="4"/>
		<rect id="importantNested" x="5"/>
		<rect id="importantInline" x="6" style="x: 40 !important"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, want string }{
		{"nested", "20"},
		{"anonymous", "22"},
		{"nestedRollback", "20"},
		{"multiRollback", "10"},
		{"importantNested", "10"},
		{"importantInline", "10"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			if got := svgGeometryProperty(node, "x"); got != tc.want {
				t.Errorf("computed x = %q, want %q", got, tc.want)
			}
		})
	}
}


// L691: layer-order statements and layer identities are shared across style
// elements. Keep the regression matrix with the existing geometry tests.
func TestGeometryCascadeLayerOrderingAcrossStyleElements(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			@layer early, late;
			@layer early {
				rect#normal { x: 10 }
				rect#important { x: 10 !important }
				rect#merged { x: 10 }
			}
		</style>
		<style>
			@layer late {
				rect#normal { x: 20 }
				rect#important { x: 20 !important }
			}
		</style>
		<style>@layer early { rect#merged { x: 30 } }</style>
		<style>@layer { rect#anonymousRollback { x: 11 } }</style>
		<style>@layer { rect#anonymousRollback { x: revert-layer } }</style>
		<rect id="normal" x="1"/>
		<rect id="important" x="2"/>
		<rect id="merged" x="3"/>
		<rect id="anonymousRollback" x="4"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, want string }{
		{"normal", "20"},
		{"important", "10"},
		{"merged", "30"},
		{"anonymousRollback", "11"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			if got := svgGeometryProperty(node, "x"); got != tc.want {
				t.Errorf("computed x = %q, want %q", got, tc.want)
			}
		})
	}
}


// L692: malformed layer names/order statements must not create partial layer
// identities or poison parsing of later valid at-rules.
func TestGeometryCascadeLayerMalformedNamesAndRecovery(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			@layer later { rect#invalidList { x: 20 } }
			@layer first,,later;
			@layer first { rect#invalidList { x: 10 } }
			@layer parent {
				@layer second, first;
				@layer first { rect#nestedOrder { x: 10 } }
				@layer second { rect#nestedOrder { x: 20 } }
			}
			@layer malformed name { rect#malformedBlock { x: 99 } }
			@layer recovered { rect#malformedBlock { x: 44 } }
			@layer valid..empty { rect#invalidName { x: 99 } }
			@layer afterInvalidName { rect#invalidName { x: 55 } }
		</style>
		<rect id="invalidList" x="1"/>
		<rect id="nestedOrder" x="2"/>
		<rect id="malformedBlock" x="3"/>
		<rect id="invalidName" x="4"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, want string }{
		{"invalidList", "10"},
		{"nestedOrder", "10"},
		{"malformedBlock", "44"},
		{"invalidName", "55"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			if got := svgGeometryProperty(node, "x"); got != tc.want {
				t.Errorf("computed x = %q, want %q", got, tc.want)
			}
		})
	}
}


// L693: escaped dots are part of a layer identifier, not nesting separators.
// Layer names are also case-sensitive, and anonymous nested layers retain
// independent identities.
func TestGeometryCascadeLayerEscapedIdentityAndCaseSensitivity(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			@layer a\.b { rect#escapedIdentity { x: 10 } }
			@layer a {
				rect#escapedIdentity { x: 15 }
				@layer b { rect#escapedIdentity { x: revert-layer } }
			}
			@layer Case { rect#caseSensitive { x: 21 } }
			@layer case { rect#caseSensitive { x: 31 } }
			@layer anonymousParent {
				@layer { rect#anonymousNested { x: 41 } }
				@layer { rect#anonymousNested { x: 51 } }
			}
		</style>
		<rect id="escapedIdentity" x="1"/>
		<rect id="caseSensitive" x="2"/>
		<rect id="anonymousNested" x="3"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, want string }{
		{"escapedIdentity", "15"},
		{"caseSensitive", "31"},
		{"anonymousNested", "51"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			if got := svgGeometryProperty(node, "x"); got != tc.want {
				t.Errorf("computed x = %q, want %q", got, tc.want)
			}
		})
	}
}


func TestCSSLayerNameSegmentsAndCommentedPreludes(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw string
		want []string
	}{
		{"escaped dot stays in identifier", `alpha\.beta`, []string{"alpha.beta"}},
		{"literal dot separates nesting", "alpha.beta", []string{"alpha", "beta"}},
		{"case remains significant", "Alpha", []string{"Alpha"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := parseCSSLayerName(tc.raw)
			if !ok { t.Fatalf("parseCSSLayerName(%q) rejected valid name", tc.raw) }
			if strings.Join(got, "\x00") != strings.Join(tc.want, "\x00") {
				t.Errorf("parseCSSLayerName(%q) = %#v, want %#v", tc.raw, got, tc.want)
			}
		})
	}
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			@layer /* before */ commented /* after */, second;
			@layer /* block */ commented { rect#commented { x: 17 } }
			@layer second { rect#commented { x: 27 } }
		</style>
		<rect id="commented" x="1"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	var target *svgNode
	var walk func(*svgNode)
	walk = func(n *svgNode) {
		if n == nil || target != nil { return }
		if n.attrs["id"] == "commented" { target = n; return }
		for _, child := range n.children { walk(child) }
	}
	walk(root)
	if target == nil { t.Fatal("target rect not found") }
	if got := svgGeometryProperty(target, "x"); got != "27" {
		t.Errorf("computed x = %q, want 27", got)
	}
}


// L694: custom properties used by geometry values must follow the same
// reversed important layer order as ordinary declarations.
func TestGeometryCustomPropertyImportantLayerOrdering(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			@layer first {
				rect#layered { --geometry-x: 11 !important }
				rect#inlineImportant { --geometry-x: 11 !important }
			}
			@layer second {
				rect#layered { --geometry-x: 22 !important }
				rect#inlineImportant { --geometry-x: 22 !important }
			}
			rect#layered { --geometry-x: 33 !important }
			rect#inlineImportant { --geometry-x: 33 !important }
			@layer first { rect#inlineNormal { --geometry-x: 10 } }
			@layer second { rect#inlineNormal { --geometry-x: 20 } }
		</style>
		<rect id="layered" style="x: var(--geometry-x)"/>
		<rect id="inlineImportant" style="--geometry-x: 44 !important; x: var(--geometry-x)"/>
		<rect id="inlineNormal" style="--geometry-x: 55; x: var(--geometry-x)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, want string }{
		{"layered", "11"},
		{"inlineImportant", "44"},
		{"inlineNormal", "55"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			if got := svgGeometryProperty(node, "x"); got != tc.want {
				t.Errorf("computed x = %q, want %q", got, tc.want)
			}
		})
	}
}

// L694: declarations in the implicit parent layer follow its nested layers
// for normal cascade order, but precede them for important cascade order.
func TestGeometryCascadeLayerParentOwnDeclarations(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			@layer outer {
				rect#normalParent { x: 10 }
				@layer child { rect#normalParent { x: 20 } }
				rect#importantParent { x: 10 !important }
				@layer child { rect#importantParent { x: 20 !important } }
			}
		</style>
		<rect id="normalParent" x="1"/>
		<rect id="importantParent" x="2"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, want string }{
		{"normalParent", "20"},
		{"importantParent", "20"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			if got := svgGeometryProperty(node, "x"); got != tc.want {
				t.Errorf("computed x = %q, want %q", got, tc.want)
			}
		})
	}
}


// L695: revert-layer on an element-attached declaration rolls back that
// declaration without skipping the stylesheet's own layer cascade.
func TestGeometryInlineRevertLayerBoundaries(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			@layer first {
				rect#normal { x: 10 }
				rect#important { x: 10 !important }
				rect#customNormal { --geometry-x: 10 }
				rect#customImportant { --geometry-x: 10 !important }
			}
			rect#normal { x: 20 }
			rect#important { x: 20 !important }
			rect#customNormal { --geometry-x: 20 }
			rect#customImportant { --geometry-x: 20 !important }
			rect#importantUnlayered { x: 20 !important }
			rect#customImportantUnlayered { --geometry-x: 20 !important }
		</style>
		<rect id="normal" x="1" style="x: revert-layer"/>
		<rect id="important" x="2" style="x: revert-layer !important"/>
		<rect id="customNormal" style="--geometry-x: revert-layer; x: var(--geometry-x)"/>
		<rect id="customImportant" style="--geometry-x: revert-layer !important; x: var(--geometry-x)"/>
		<rect id="importantUnlayered" x="2" style="x: revert-layer !important"/>
		<rect id="customImportantUnlayered" style="--geometry-x: revert-layer !important; x: var(--geometry-x)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, want string }{
		{"normal", "20"},
		{"important", "10"},
		{"customNormal", "20"},
		{"customImportant", "10"},
		{"importantUnlayered", "20"},
		{"customImportantUnlayered", "20"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			if got := svgGeometryProperty(node, "x"); got != tc.want {
				t.Errorf("computed x = %q, want %q", got, tc.want)
			}
		})
	}
}

// L695: CSS-wide keywords on custom properties inherit or become invalid at
// the computed-value stage, and var() fallbacks observe that invalidity.
func TestGeometryCustomPropertyCSSWideKeywordResolution(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<g style="--local: 17">
			<rect id="inherit" style="--local: inherit; x: var(--local)"/>
			<rect id="unset" style="--local: unset; x: var(--local)"/>
			<rect id="revert" style="--local: revert; x: var(--local)"/>
		</g>
		<rect id="initial" style="--local: initial; x: var(--local, 29)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, want string }{
		{"inherit", "17"},
		{"unset", "17"},
		{"revert", "17"},
		{"initial", "29"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			if got := svgGeometryProperty(node, "x"); got != tc.want {
				t.Errorf("computed x = %q, want %q", got, tc.want)
			}
		})
	}
}


// L696: layer precedence is resolved before selector specificity; a
// revert-layer winner removes the whole winning layer, not just its selector.
func TestGeometryCascadeLayerRollbackBeforeSpecificity(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			@layer first { #normalRollback { x: 10 } }
			@layer second { rect { x: 20 } }
			#normalRollback { x: revert-layer }
			@layer first { #importantRollback { x: revert-layer !important } }
			@layer second { rect { x: 21 !important } }
			@layer first { #customRollback { --geometry-x: 31 } }
			@layer second { rect { --geometry-x: 32 } }
			#customRollback { --geometry-x: revert-layer }
		</style>
		<rect id="normalRollback" x="1"/>
		<rect id="importantRollback" x="2"/>
		<rect id="customRollback" style="x: var(--geometry-x)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, want string }{
		{"normalRollback", "20"},
		{"importantRollback", "21"},
		{"customRollback", "32"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			if got := svgGeometryProperty(node, "x"); got != tc.want {
				t.Errorf("computed x = %q, want %q", got, tc.want)
			}
		})
	}
}

// L696: same-named descendants beneath distinct anonymous parents are
// separate rollback identities; invalid-at-computed-value does not recascade.
func TestGeometryAnonymousLayerRollbackIdentityAndInvalidVar(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			@layer {
				@layer child { rect#anonymousIdentity { x: 10 } }
			}
			@layer {
				@layer child { rect#anonymousIdentity { x: 20 } }
			}
			@layer {
				@layer child { rect#anonymousIdentity { x: revert-layer } }
			}
			@layer first { rect#invalidAfterRollback { --geometry-x: 11 } }
			@layer second { rect#invalidAfterRollback { --geometry-x: var(--missing) } }
			@layer third { rect#invalidAfterRollback { --geometry-x: revert-layer } }
		</style>
		<rect id="anonymousIdentity" x="1"/>
		<rect id="invalidAfterRollback" style="x: var(--geometry-x, 29)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, want string }{
		{"anonymousIdentity", "20"},
		{"invalidAfterRollback", "29"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			if got := svgGeometryProperty(node, "x"); got != tc.want {
				t.Errorf("computed x = %q, want %q", got, tc.want)
			}
		})
	}
}


// L697: stylesheet revert-layer removes the winning layer across both
// importance levels, then re-runs the cascade against the remaining layers.
func TestGeometryStylesheetRevertLayerAcrossImportanceLevels(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			@layer first {
				rect#direct { x: 10 }
				rect#direct { x: revert-layer !important }
				rect#custom { --geometry-x: 11 }
				rect#custom { --geometry-x: revert-layer !important }
			}
			@layer second {
				rect#direct { x: 20 !important }
				rect#custom { --geometry-x: 21 !important }
			}
		</style>
		<rect id="direct" x="3"/>
		<rect id="custom" style="x: var(--geometry-x)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, want string }{
		{"direct", "20"},
		{"custom", "21"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			if got := svgGeometryProperty(node, "x"); got != tc.want {
				t.Errorf("computed x = %q, want %q", got, tc.want)
			}
		})
	}
}

// L697: stylesheet revert excludes author declarations on the element;
// custom properties then inherit the ancestor's already-computed value.
func TestGeometryStylesheetRevertAndCustomPropertyInheritance(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			rect#geometryRollback { x: revert }
			rect#customRollback { --geometry-x: revert }
		</style>
		<g style="--geometry-x: 17">
			<rect id="geometryRollback" x="9"/>
			<rect id="customRollback" x="9" style="x: var(--geometry-x)"/>
		</g>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, want string }{
		{"geometryRollback", ""},
		{"customRollback", "17"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			if got := svgGeometryProperty(node, "x"); got != tc.want {
				t.Errorf("computed x = %q, want %q", got, tc.want)
			}
		})
	}
}


// L698: SVG presentation attributes participate as author presentational
// hints: stylesheet declarations override them, while revert-layer can expose
// the hint and revert removes the author hint along with author declarations.
func TestGeometryPresentationAttributeCascadeAndRollback(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			rect#normal { x: 12 }
			rect#important { x: 13 !important }
			rect#inlineNormal { x: 14 }
			rect#inlineImportant { x: 15 !important }
			rect#rollbackLayer { x: revert-layer }
			rect#rollbackRevert { x: revert }
			@layer only { rect#layerRollback { x: revert-layer } }		</style>
		<rect id="normal" x="1"/>
		<rect id="important" x="2"/>
		<rect id="inlineNormal" x="3" style="x: 16"/>
		<rect id="inlineImportant" x="4" style="x: 17 !important"/>
		<rect id="rollbackLayer" x="41"/>
		<rect id="rollbackRevert" x="42"/>
		<rect id="layerRollback" x="43"/>
		<rect id="caseInsensitive" x="5" style="X: 53"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, want string }{
		{"normal", "12"},
		{"important", "13"},
		{"inlineNormal", "16"},
		{"inlineImportant", "17"},
		{"rollbackLayer", "41"},
		{"rollbackRevert", ""},
		{"layerRollback", "43"},
		{"caseInsensitive", "53"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			if got := svgGeometryProperty(node, "x"); got != tc.want {
				t.Errorf("computed x = %q, want %q", got, tc.want)
			}
		})
	}
}

// L698: XML attributes that resemble CSS custom properties are not
// presentation attributes and must not become var() custom-property sources.
func TestGeometryPresentationAttributeDoesNotDefineCustomProperty(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<rect id="custom" x="1" --geometry-x="77"
			style="x: var(--geometry-x, 29)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	var target *svgNode
	var walk func(*svgNode)
	walk = func(n *svgNode) {
		if n == nil || target != nil { return }
		if n.attrs["id"] == "custom" { target = n; return }
		for _, child := range n.children { walk(child) }
	}
	walk(root)
	if target == nil { t.Fatal("custom-property fixture not found") }
	if got := svgGeometryProperty(target, "x"); got != "29" {
		t.Errorf("computed x = %q, want var() fallback 29", got)
	}
}


// L699: geometry presentation attributes are element- and namespace-specific.
// CSS declarations still apply independently when the XML attribute is not a
// presentation attribute on that element.
func TestGeometryPresentationAttributeElementAndNamespaceMatrix(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg"
		xmlns:foreign="urn:example:foreign">
		<style>
			g#styled { x: 10 }
		</style>
		<g id="group" x="88"/>
		<g id="styled" x="89"/>
		<radialGradient id="gradient" r="12"/>
		<circle id="circle" r="5" cx="6" cy="7"/>
		<ellipse id="ellipse" cx="8" cy="9"/>
		<rect id="rect" x="11" y="12" width="13" height="14"/>
		<foreignObject id="foreignObject" x="17"/>
		<image id="image" x="18"/>
		<svg id="nestedSVG" x="19"/>
		<symbol id="symbol" x="20"/>
		<use id="use" x="21"/>
		<foreign:rect id="foreignRect" x="15" style="x: 16"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, property, want string }{
		{"group", "x", ""},
		{"styled", "x", "10"},
		{"gradient", "r", ""},
		{"circle", "r", "5"},
		{"circle", "cx", "6"},
		{"circle", "cy", "7"},
		{"ellipse", "cx", "8"},
		{"ellipse", "cy", "9"},
		{"ellipse", "r", ""},
		{"rect", "x", "11"},
		{"rect", "y", "12"},
		{"rect", "width", "13"},
		{"rect", "height", "14"},
		{"foreignObject", "x", "17"},
		{"image", "x", "18"},
		{"nestedSVG", "x", "19"},
		{"symbol", "x", "20"},
		{"use", "x", "21"},
		{"foreignRect", "x", "16"},
	} {
		t.Run(tc.id+"/"+tc.property, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			if got := svgGeometryProperty(node, tc.property); got != tc.want {
				t.Errorf("computed %s = %q, want %q", tc.property, got, tc.want)
			}
		})
	}
}


// L700: only SVG 2 §6.6 presentation attributes may feed the XML-attribute
// fallback; CSS declarations remain eligible independently of that whitelist.
func TestSVGPresentationAttributeWhitelistAndSpecialCases(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			g#cssOnly { font-kerning: normal }
			g#cssTransform { transform: translate(5) }
		</style>
		<g id="ordinary" font-kerning="none" fill="red" mask-type="alpha"/>
		<rect id="wrongCase" FILL="red"/>
		<g id="cssOnly" font-kerning="none"/>
		<g id="cssTransform"/>
		<g id="ordinaryTransform" transform="translate(6)"/>
		<pattern id="wrongPatternTransform" transform="translate(7)"/>
		<linearGradient id="wrongGradientTransform" transform="translate(8)"/>
		<g id="namespacedFill" xmlns:foreign="urn:example:foreign" foreign:fill="red"/>
		<path id="path" d="M0 0L1 1"/>
		<rect id="rect" rx="3" ry="4"/>
		<ellipse id="ellipse" rx="5" ry="6"/>
		<set id="animation" fill="freeze"/>
		<pattern id="pattern" transform="translate(1)" patternTransform="translate(2)"/>
		<linearGradient id="gradient" transform="translate(3)" gradientTransform="translate(4)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id string; want float64 }{
		{"pattern", 2},
		{"gradient", 4},
		{"cssTransform", 5},
		{"ordinaryTransform", 6},
	} {
		t.Run(tc.id+"/transform-consumer", func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			got, err := nodeTransform(node)
			if err != nil { t.Fatalf("nodeTransform() error = %v", err) }
			if got.e != tc.want { t.Errorf("transform translateX = %v, want %v", got.e, tc.want) }
		})
	}
	for _, tc := range []struct {
		id, property, want string
		present bool
	}{
		{"ordinary", "font-kerning", "", false},
		{"ordinary", "mask-type", "", false},
		{"ordinary", "fill", "red", true},
		{"wrongCase", "fill", "", false},
		{"cssOnly", "font-kerning", "normal", true},
		{"path", "d", "M0 0L1 1", true},
		{"rect", "rx", "3", true},
		{"rect", "ry", "4", true},
		{"ellipse", "rx", "5", true},
		{"ellipse", "ry", "6", true},
		{"animation", "fill", "", false},
		{"pattern", "transform", "translate(2)", true},
		{"gradient", "transform", "translate(4)", true},
		{"wrongPatternTransform", "transform", "", false},
		{"wrongGradientTransform", "transform", "", false},
		{"namespacedFill", "fill", "", false},
	} {
		t.Run(tc.id+"/"+tc.property, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			got, ok := styleProperty(node, tc.property)
			if ok != tc.present || got != tc.want {
				t.Errorf("styleProperty() = (%q, %v), want (%q, %v)", got, ok, tc.want, tc.present)
			}
		})
	}
}

// L700: presentation attributes are CSS values, not declaration lists.
// !important invalidates the attribute value and cannot change its cascade rank.
func TestSVGPresentationAttributeImportantIsInvalid(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>rect#styled { fill: blue }</style>
		<rect id="invalid" fill="red !important"/>
		<rect id="styled" fill="red !important"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	invalid := findByID("invalid")
	if invalid == nil { t.Fatal("invalid presentation-attribute fixture not found") }
	if got, ok := styleProperty(invalid, "fill"); !ok || got != "" {
		t.Errorf("invalid presentation attribute = (%q, %v), want (empty, true)", got, ok)
	}
	styled := findByID("styled")
	if styled == nil { t.Fatal("stylesheet precedence fixture not found") }
	if got, ok := styleProperty(styled, "fill"); !ok || got != "blue" {
		t.Errorf("stylesheet winner = (%q, %v), want (blue, true)", got, ok)
	}
}


// L1501: ex lengths use the selected font's x-height when the caller has it.
func TestSVGExLengthUsesSelectedFontXHeightAndFallback(t *testing.T) {
	const fontSize = 20.0
	if got := svgExLengthScale(fontSize, []float64{12.4}); math.Abs(got-12.4) > 1e-9 { t.Fatalf("selected x-height scale=%v, want 12.4", got) }
	if got := svgExLengthScale(fontSize, nil); got != 10 { t.Fatalf("missing x-height fallback=%v, want 10", got) }
	if got := svgExLengthScale(fontSize, []float64{math.NaN()}); got != 10 { t.Fatalf("invalid x-height fallback=%v, want 10", got) }
	if got, ok := svgCSSMathLength("calc(1ex + 2px)", 100, fontSize, fontSize, 12.4); !ok || math.Abs(got-14.4) > 1e-9 { t.Fatalf("CSS math ex result=%v valid=%v, want 14.4", got, ok) }
	if got := nestedSVGLengthWithFont("2ex", math.NaN(), 100, fontSize, fontSize, 12.4); math.Abs(got-24.8) > 1e-9 { t.Fatalf("nested SVG ex result=%v, want 24.8", got) }
	if got := svgViewportLength("2ex", math.NaN(), 100, fontSize, fontSize, 12.4); math.Abs(got-24.8) > 1e-9 { t.Fatalf("viewport ex result=%v, want 24.8", got) }
}

func TestSVG11ClipBoundsUsesSelectedFontXHeight(t *testing.T) {
	node := &svgNode{attrs: map[string]string{"viewBox": "0 0 100 100"}}
	got, applies := svg11ClipBounds("rect(1ex, 10ex, 10ex, 1ex)", node, 100, 100, 20, 12.4)
	if !applies || !got.valid || math.Abs(got.minX-12.4) > 1e-9 || math.Abs(got.minY-12.4) > 1e-9 || math.Abs(got.maxX-124) > 1e-9 || math.Abs(got.maxY-124) > 1e-9 {
		t.Fatalf("clip bounds=%#v applies=%v; expected x/y 12.4 and right/bottom 124", got, applies)
	}
}

// L702: SVG geometry CSS lengths accept the CSS absolute-unit family using
// the 96dpi CSS reference pixel.
func TestSVGGeometryAbsoluteCSSLengthUnits(t *testing.T) {
	for _, tc := range []struct {
		name, raw string
		want float64
	}{
		{"inch", "1in", 96},
		{"centimeter", "2.54cm", 96},
		{"millimeter", "25.4mm", 96},
		{"quarter-millimeter", "101.6q", 96},
		{"uppercase quarter-millimeter", "101.6Q", 96},
		{"point", "72pt", 96},
		{"pica", "6pc", 96},
		{"pixel", "96px", 96},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := svgViewportLength(tc.raw, math.NaN(), 100, 16, 16); math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("svgViewportLength(%q) = %v, want %v", tc.raw, got, tc.want)
			}
		})
	}
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<rect id="absolute" x="1in" width="2.54cm" style="height:72pt"/>
	</svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	node := root.children[0]
	if got := svgViewportLength(svgGeometryProperty(node, "x"), math.NaN(), 100, 16, 16); got != 96 {
		t.Errorf("geometry x = %v, want 96 CSS px", got)
	}
	if got := svgViewportLength(svgGeometryProperty(node, "width"), math.NaN(), 100, 16, 16); got != 96 {
		t.Errorf("geometry width = %v, want 96 CSS px", got)
	}
	if got := svgViewportLength(svgGeometryProperty(node, "height"), math.NaN(), 100, 16, 16); got != 96 {
		t.Errorf("geometry height = %v, want 96 CSS px", got)
	}
}


// L703: invalid negative rectangle dimensions suppress only that geometry;
// they must not abort rendering of otherwise valid siblings.
func TestSVGNegativeRectangleDimensionsDoNotAbortDocument(t *testing.T) {
	for _, tc := range []struct {
		name, rect string
	}{
		{"negative width", `<rect x="5" y="5" width="-1" height="20" fill="red"/>`},
		{"negative height", `<rect x="5" y="5" width="20" height="-1" fill="red"/>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40">` + tc.rect +
				`<rect x="25" y="25" width="10" height="10" fill="blue"/></svg>`)
			img, err := Render(src, Options{Width: 40, Height: 40})
			if err != nil { t.Fatalf("Render() error = %v; invalid rect must not abort siblings", err) }
			invalid := color.NRGBAModel.Convert(img.At(10, 10)).(color.NRGBA)
			if invalid.A != 0 { t.Errorf("invalid rectangle pixel = %#v, want transparent", invalid) }
			valid := color.NRGBAModel.Convert(img.At(30, 30)).(color.NRGBA)
			if valid.B < 200 || valid.R > 30 || valid.G > 30 || valid.A < 240 {
				t.Errorf("valid sibling pixel = %#v, want opaque blue", valid)
			}
		})
	}
}


// L704: invalid CSS geometry declarations are discarded before cascade
// selection, while presentation attributes retain SVG's unitless-number rule.
func TestSVGGeometryInvalidCSSDeclarationsAreIgnored(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg">
		<style>
			#sheetFallback { width: -1px }
			rect.fallback { width: 12px }
			#inlineFallback { width: 13px }
			#malformedFallback { width: banana }
			#unitlessFallback { width: 5 }
		#sameRuleFallback { width: 9px; width: banana }
		#negativeX { x: -2px }
			#negativeRadius { r: -2px }
			#negativeRX { rx: -3px }
			#negativeRY { ry: -4px }
		</style>
		<rect id="sheetFallback" class="fallback" width="20" height="10"/>
		<rect id="inlineFallback" width="20" height="10" style="width:-1px"/>
		<rect id="malformedFallback" class="fallback" width="20" height="10" style="width:banana"/>
		<rect id="unitlessFallback" class="fallback" width="20" height="10" style="width:5"/>
		<rect id="sameRuleFallback" width="20" height="10"/>
		<rect id="negativeX" x="0" width="20" height="10"/>
		<circle id="negativeRadius" r="8"/>
		<rect id="negativeRX" rx="8" ry="8" width="20" height="20"/>
		<rect id="negativeRY" rx="8" ry="8" width="20" height="20"/>
		<rect id="badPresentation" width="-2" height="10"/>
		<rect id="unitlessPresentation" width="5" height="10"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		var found *svgNode
		var walk func(*svgNode)
		walk = func(n *svgNode) {
			if n == nil || found != nil { return }
			if n.attrs["id"] == id { found = n; return }
			for _, child := range n.children { walk(child) }
		}
		walk(root)
		return found
	}
	for _, tc := range []struct{ id, property, want string; present bool }{
		{"sheetFallback", "width", "-1px", true},
		{"inlineFallback", "width", "-1px", true},
		{"malformedFallback", "width", "12px", true},
		{"unitlessFallback", "width", "12px", true},
		{"sameRuleFallback", "width", "9px", true},
		{"negativeX", "x", "-2px", true},
		{"negativeRadius", "r", "-2px", true},
		{"negativeRX", "rx", "-3px", true},
		{"negativeRY", "ry", "-4px", true},
		{"badPresentation", "width", "", true},
		{"unitlessPresentation", "width", "5", true},
	} {
		t.Run(tc.id, func(t *testing.T) {
			node := findByID(tc.id)
			if node == nil { t.Fatalf("element %q not found", tc.id) }
			got, ok := styleProperty(node, tc.property)
			if got != tc.want || ok != tc.present {
				t.Errorf("styleProperty(%s) = (%q, %v), want (%q, %v)", tc.property, got, ok, tc.want, tc.present)
			}
		})
	}

	// A syntactically valid but negative CSS width computes to the SVG initial
	// value for rect (auto, whose used value is zero), without aborting siblings.
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40">
		<style>#invalidCSSWidth { width: -1px }</style>
		<rect id="invalidCSSWidth" x="5" y="5" width="20" height="20" fill="red"/>
		<rect x="25" y="25" width="10" height="10" fill="blue"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 40})
	if err != nil { t.Fatalf("Render() error = %v; negative CSS geometry must use its initial value", err) }
	if got := color.NRGBAModel.Convert(img.At(10, 10)).(color.NRGBA); got.A != 0 {
		t.Errorf("negative CSS width pixel = %#v, want transparent", got)
	}
	if got := color.NRGBAModel.Convert(img.At(30, 30)).(color.NRGBA); got.B < 200 || got.A < 240 {
		t.Errorf("valid sibling pixel = %#v, want opaque blue", got)
	}
}


// L705: negative SVG width/height compute to auto, then resolve according
// to the host element's sizing rules (zero for rect, parent size for svg,
// intrinsic sizing for image).
func TestSVGNegativeDimensionsResolveAsHostSpecificAuto(t *testing.T) {
	for _, tc := range []struct {
		name, width, height string
		wantWidth, wantHeight float64
	}{
		{"both negative image dimensions", "-1px", "-2px", 20, 10},
		{"negative width image dimension", "-1px", "5px", 10, 5},
		{"negative height image dimension", "10px", "-1px", 10, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, h, err := svgImageConcreteSize(tc.width, tc.height, 100, 100, 16, 16, 20, 10)
			if err != nil { t.Fatalf("svgImageConcreteSize() error = %v", err) }
			if math.Abs(w-tc.wantWidth) > 1e-9 || math.Abs(h-tc.wantHeight) > 1e-9 {
				t.Errorf("image size = (%g,%g), want (%g,%g)", w, h, tc.wantWidth, tc.wantHeight)
			}
		})
	}

	n := &svgNode{name: "svg", attrs: map[string]string{"width": "-10px", "height": "-20px"}}
	w, h := nestedSVGViewportSizeInParent(n, 320, 180, 16, 16)
	if w != 320 || h != 180 {
		t.Errorf("negative SVG viewport size = (%g,%g), want parent size (320,180)", w, h)
	}

	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><rect id="negative" width="-1" height="20"/></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	var rect *svgNode
	for _, child := range root.children { if child.attrs["id"] == "negative" { rect = child; break } }
	if rect == nil { t.Fatal("negative rect not found") }
	bounds, err := nodeGeometryBoundsWithViewport(rect, nil, nil, 100, 100, 16, 16)
	if err != nil { t.Fatalf("negative rect bounds must not abort geometry measurement: %v", err) }
	if bounds.valid { t.Errorf("negative rect bounds = %#v, want empty bounds", bounds) }

	viewportSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40">
		<svg x="0" y="0" width="-1" height="-1">
			<rect width="100%" height="100%" fill="red"/>
		</svg>
		<image width="-1" height="20"/>
	</svg>`)
	img, err := Render(viewportSVG, Options{Width: 40, Height: 40})
	if err != nil { t.Fatalf("negative auto-sized SVG/image elements must not abort rendering: %v", err) }
	if got := color.NRGBAModel.Convert(img.At(20, 20)).(color.NRGBA); got.R < 200 || got.A < 240 {
		t.Errorf("nested SVG auto viewport pixel = %#v, want opaque red", got)
	}
}


func TestSVGRadiiNegativeValuesResolveAsAuto(t *testing.T) {
	for _, tc := range []struct {
		name, rx, ry string
		wantRX, wantRY float64
	}{
		{"negative rx copies ry", "-1px", "6px", 6, 6},
		{"negative ry copies rx", "4px", "-1px", 4, 4},
		{"both negative resolve to zero", "-1px", "-2px", 0, 0},
		{"auto rx copies ry", "auto", "7px", 7, 7},
		{"auto ry copies rx", "5px", "auto", 5, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rx, ry := svgEllipseRadii(tc.rx, tc.ry, 100, 100, 16, 16)
			if rx != tc.wantRX || ry != tc.wantRY {
				t.Errorf("radii = (%g,%g), want (%g,%g)", rx, ry, tc.wantRX, tc.wantRY)
			}
		})
	}
}


// L706: CSS width/height declarations do not size nested SVG or use hosts;
// those hosts retain their XML attribute dimensions. The outermost SVG and
// rect/image/foreignObject sizing remain CSS geometry-property consumers.
func TestSVGGeometrySizingPropertyHostApplicability(t *testing.T) {
	parent := &svgNode{name: "svg", attrs: map[string]string{}}
	nested := &svgNode{name: "svg", parent: parent, attrs: map[string]string{
		"width": "30", "height": "20", "style": "width:10px;height:5px;x:6px;y:7px",
	}}
	w, h := nestedSVGViewportSizeInParent(nested, 100, 80, 16, 16)
	if w != 30 || h != 20 {
		t.Errorf("nested SVG sizing = (%g,%g), want XML attribute dimensions (30,20)", w, h)
	}
	if got := nestedSVGViewportProperty(nested, "x"); got != "6px" {
		t.Errorf("nested SVG CSS x = %q, want 6px", got)
	}

	outermost := &svgNode{name: "svg", attrs: map[string]string{"style": "width:10px;height:5px"}}
	if got := nestedSVGViewportProperty(outermost, "width"); got != "10px" {
		t.Errorf("outermost SVG CSS width = %q, want 10px", got)
	}

	use := &svgNode{name: "use", attrs: map[string]string{
		"x": "3", "y": "4", "width": "40", "height": "50",
		"style": "x:9px;y:8px;width:10px;height:20px",
	}}
	for key, want := range map[string]string{"x": "3", "y": "4", "width": "40", "height": "50"} {
		if got := svgUseGeometryAttribute(use, key); got != want {
			t.Errorf("use %s attribute = %q, want %q", key, got, want)
		}
	}
}


// L707: SVG 2 §6.6 XML presentation-attribute mapping is independent of the
// CSS geometry-property host matrix. The use and symbol XML attributes remain
// mapped even where a CSS geometry property is not accepted.
func TestSVGGeometryPresentationAttributeHostMatrix(t *testing.T) {
	const svgNS = "http://www.w3.org/2000/svg"
	tests := []struct {
		property string
		element  string
		root     bool
		want     bool
	}{
		{"cx", "circle", false, true}, {"cx", "ellipse", false, true},
		{"cx", "rect", false, false}, {"cy", "ellipse", false, true},
		{"cy", "line", false, false}, {"r", "circle", false, true},
		{"r", "ellipse", false, false},
		{"rx", "rect", false, true}, {"rx", "ellipse", false, true},
		{"rx", "circle", false, false}, {"ry", "rect", false, true},
		{"ry", "ellipse", false, true}, {"ry", "circle", false, false},
		{"x", "svg", true, true}, {"x", "svg", false, true},
		{"x", "rect", false, true}, {"x", "image", false, true},
		{"x", "foreignObject", false, true}, {"x", "use", false, true},
		{"x", "symbol", false, true}, {"y", "use", false, true},
		{"width", "svg", true, true}, {"height", "svg", true, true},
		{"width", "svg", false, true}, {"height", "svg", false, true},
		{"width", "rect", false, true}, {"height", "rect", false, true},
		{"width", "image", false, true}, {"height", "foreignObject", false, true},
		{"width", "use", false, true}, {"height", "use", false, true},
		{"width", "symbol", false, true}, {"height", "symbol", false, true},
	}
	for _, tc := range tests {
		t.Run(tc.property+"/"+tc.element, func(t *testing.T) {
			n := &svgNode{name: tc.element, namespaceURI: svgNS, attrs: map[string]string{}}
			if !tc.root && tc.element == "svg" {
				n.parent = &svgNode{name: "g", namespaceURI: svgNS}
			}
			got := svgPresentationAttributeApplies(n, tc.property)
			if got != tc.want {
				t.Errorf("svgPresentationAttributeApplies(%s on %s, root=%v) = %v, want %v",
					tc.property, tc.element, tc.root, got, tc.want)
			}
		})
	}
}

func TestSVGUseViewportAttributesRemainAvailableAlongsideCSSGeometryProperties(t *testing.T) {
	const svgNS = "http://www.w3.org/2000/svg"
	use := &svgNode{name: "use", namespaceURI: svgNS, attrs: map[string]string{
		"x": "3", "y": "4", "width": "40", "height": "50",
	}}
	for property, want := range map[string]string{"x": "3", "y": "4", "width": "40", "height": "50"} {
		if !svgPresentationAttributeApplies(use, property) {
			t.Errorf("use %s XML attribute must be recognized as a presentation attribute", property)
		}
		if !svgGeometryCSSPropertyApplies(use, property) {
			t.Errorf("use %s must be accepted as a CSS geometry property", property)
		}
		if got := svgUseGeometryAttribute(use, property); got != want {
			t.Errorf("use XML %s = %q, want %q", property, got, want)
		}
	}

	symbol := &svgNode{name: "symbol", namespaceURI: svgNS, attrs: map[string]string{
		"x": "2", "y": "3", "width": "24", "height": "16",
	}}
	for _, property := range []string{"x", "y", "width", "height"} {
		if !svgPresentationAttributeApplies(symbol, property) {
			t.Errorf("symbol %s XML attribute must be recognized as a presentation attribute", property)
		}
		if svgGeometryCSSPropertyApplies(symbol, property) {
			t.Errorf("symbol %s must remain outside the CSS geometry-property host matrix", property)
		}
	}
}


// L708: CSS geometry properties have their own host matrix, independent of
// the XML presentation-attribute mapping.
func TestSVGGeometryCSSPropertyHostApplicability(t *testing.T) {
	const svgNS = "http://www.w3.org/2000/svg"
	tests := []struct {
		property, element string
		root, want        bool
	}{
		{"cx", "circle", false, true}, {"cx", "ellipse", false, true},
		{"cx", "rect", false, false}, {"cy", "ellipse", false, true},
		{"r", "circle", false, true}, {"r", "ellipse", false, false},
		{"rx", "rect", false, true}, {"ry", "ellipse", false, true},
		{"rx", "circle", false, false}, {"ry", "line", false, false},
		{"x", "svg", false, true}, {"y", "rect", false, true},
		{"x", "image", false, true}, {"y", "foreignObject", false, true},
		{"x", "use", false, true}, {"y", "symbol", false, false},
		{"width", "svg", true, true}, {"height", "svg", false, true},
		{"width", "rect", false, true}, {"height", "image", false, true},
		{"width", "foreignObject", false, true}, {"width", "use", false, true},
		{"height", "symbol", false, false},
	}
	for _, tc := range tests {
		t.Run(tc.property+"/"+tc.element, func(t *testing.T) {
			n := &svgNode{name: tc.element, namespaceURI: svgNS, attrs: map[string]string{}}
			if tc.element == "svg" && !tc.root {
				n.parent = &svgNode{name: "g", namespaceURI: svgNS}
			}
			if got := svgGeometryCSSPropertyApplies(n, tc.property); got != tc.want {
				t.Errorf("CSS %s applicability on %s (root=%v) = %v, want %v",
					tc.property, tc.element, tc.root, got, tc.want)
			}
		})
	}
}

func TestSVGGeometryCSSDeclarationsAreIgnoredOnUnsupportedHosts(t *testing.T) {
	const svgNS = "http://www.w3.org/2000/svg"
	tests := []struct {
		element, property, value string
	}{
		{"rect", "cx", "12px"},
		{"ellipse", "r", "9px"},
		{"circle", "rx", "8px"},
		{"line", "x", "7px"},
		{"use", "cx", "40px"},
		{"symbol", "height", "30px"},
	}
	for _, tc := range tests {
		t.Run(tc.element+"/"+tc.property, func(t *testing.T) {
			n := &svgNode{name: tc.element, namespaceURI: svgNS, attrs: map[string]string{
				"style": tc.property + ":" + tc.value,
			}}
			if got := svgGeometryProperty(n, tc.property); got != "" {
				t.Errorf("unsupported CSS geometry declaration resolved to %q, want initial/absent value", got)
			}
		})
	}

	circle := &svgNode{name: "circle", namespaceURI: svgNS, attrs: map[string]string{
		"style": "cx:12px;r:9px",
	}}
	if got := svgGeometryProperty(circle, "cx"); got != "12px" {
		t.Errorf("circle cx = %q, want 12px", got)
	}
	if got := svgGeometryProperty(circle, "r"); got != "9px" {
		t.Errorf("circle r = %q, want 9px", got)
	}
}


// L709: stylesheet declarations must pass through the CSS geometry host
// matrix, while XML presentation attributes keep their broader SVG 2 §6.6 map.
func TestSVGGeometryStylesheetCascadeAndNegativeRadiusValues(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
		<style>
			#rounded { rx: 20%; ry: 25%; }
			#oval { rx: 20%; ry: -4px; }
			#unsupported { cx: 30px; }
		</style>
		<rect id="rounded" x="10" y="10" width="40" height="30" fill="red"/>
		<ellipse id="oval" cx="50" cy="30" rx="1" ry="1" fill="blue"/>
		<rect id="unsupported" x="70" y="10" width="20" height="20" fill="green"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		for _, child := range root.children {
			if child.attrs["id"] == id { return child }
		}
		return nil
	}
	rounded, oval, unsupported := findByID("rounded"), findByID("oval"), findByID("unsupported")
	if rounded == nil || oval == nil || unsupported == nil {
		t.Fatal("expected stylesheet test shapes were not found in the parsed tree")
	}
	if got := svgGeometryProperty(rounded, "rx"); got != "20%" {
		t.Fatalf("stylesheet rect rx = %q, want 20%%", got)
	}
	if got := svgGeometryProperty(oval, "ry"); got != "-4px" {
		t.Fatalf("stylesheet ellipse ry = %q, want -4px", got)
	}
	if got := svgGeometryProperty(unsupported, "cx"); got != "" {
		t.Fatalf("unsupported stylesheet rect cx = %q, want ignored", got)
	}
	rx, ry := svgEllipseRadii(svgGeometryProperty(oval, "rx"),
		svgGeometryProperty(oval, "ry"), 100, 60, 16, 16)
	if rx != 20 || ry != 20 {
		t.Fatalf("negative stylesheet ry used radii = (%g,%g), want (20,20)", rx, ry)
	}

	img, err := Render(src, Options{Width:100, Height:60})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	roundedCorner := color.NRGBAModel.Convert(img.At(11,11)).(color.NRGBA)
	if roundedCorner.A != 0 {
		t.Fatalf("stylesheet rounded rect corner = %#v, want transparent", roundedCorner)
	}
	ovalCenter := color.NRGBAModel.Convert(img.At(50,30)).(color.NRGBA)
	if ovalCenter.B < 200 || ovalCenter.R > 30 || ovalCenter.G > 30 || ovalCenter.A < 240 {
		t.Fatalf("stylesheet ellipse center = %#v, want opaque blue", ovalCenter)
	}
}


// L710: stylesheet geometry values must produce identical used geometry for
// analytical bounds and raster painting across rect, ellipse, and circle.
func TestSVGStylesheetGeometryBoundsMatchRenderedPixels(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80" viewBox="0 0 100 80">
		<style>
			#rect { x: 10%; y: 10%; width: 20%; height: 15%; }
			#ellipse { cx: 55%; cy: 40%; rx: 10%; ry: 10%; }
			#circle { cx: 85%; cy: 25%; r: 6%; }
		</style>
		<rect id="rect" fill="red"/>
		<ellipse id="ellipse" fill="blue"/>
		<circle id="circle" fill="green"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	findByID := func(id string) *svgNode {
		for _, child := range root.children {
			if child.attrs["id"] == id { return child }
		}
		return nil
	}
	circleRadius := 0.06 * svgViewportNormalizedDiagonal(100, 80)
	for _, tc := range []struct {
		id string
		want floatBounds
	}{
		{"rect", floatBounds{minX:10, minY:8, maxX:30, maxY:20, valid:true}},
		{"ellipse", floatBounds{minX:45, minY:24, maxX:65, maxY:40, valid:true}},
		{"circle", floatBounds{minX:85-circleRadius, minY:20-circleRadius, maxX:85+circleRadius, maxY:20+circleRadius, valid:true}},
	} {
		node := findByID(tc.id)
		if node == nil { t.Fatalf("missing %s node", tc.id) }
		got, err := nodeGeometryBoundsWithViewport(node, nil, nil, 100, 80, 16, 16)
		if err != nil { t.Fatalf("%s bounds error = %v", tc.id, err) }
		if !got.valid || math.Abs(got.minX-tc.want.minX) > 1e-9 ||
			math.Abs(got.minY-tc.want.minY) > 1e-9 ||
			math.Abs(got.maxX-tc.want.maxX) > 1e-9 ||
			math.Abs(got.maxY-tc.want.maxY) > 1e-9 {
			t.Errorf("%s bounds = %#v, want %#v", tc.id, got, tc.want)
		}
	}
	img, err := Render(src, Options{Width:100, Height:80})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, tc := range []struct {
		id string
		x, y int
		check func(color.NRGBA) bool
	}{
		{"rect", 15, 12, func(c color.NRGBA) bool { return c.R > 200 && c.G < 40 && c.B < 40 && c.A > 240 }},
		{"ellipse", 55, 32, func(c color.NRGBA) bool { return c.B > 200 && c.R < 40 && c.G < 40 && c.A > 240 }},
		{"circle", 85, 20, func(c color.NRGBA) bool { return c.G > 80 && c.R < 40 && c.B < 40 && c.A > 240 }},
	} {
		got := color.NRGBAModel.Convert(img.At(tc.x, tc.y)).(color.NRGBA)
		if !tc.check(got) { t.Errorf("%s pixel (%d,%d) = %#v, unexpected fill", tc.id, tc.x, tc.y, got) }
	}
}


// L711: CSS min/max constraints alter the used geometry size on SVG hosts
// that accept width/height, and are shared by measurement and raster paint.
func TestSVGGeometryMinMaxSizingConstraints(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80" viewBox="0 0 120 80">
		<style>
			#box { x: 10px; y: 10px; width: 60px; height: 30px;
				min-width: 70px; max-width: 80px; min-height: 25px; max-height: 20px; }
		</style>
		<rect id="box" fill="red"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	var box *svgNode
	for _, child := range root.children {
		if child.attrs["id"] == "box" { box = child; break }
	}
	if box == nil { t.Fatal("missing constrained rect") }
	if got := svgConstrainGeometrySize(box, "width", 60, 120, 16, 16); got != 70 {
		t.Errorf("constrained width = %g, want min-width 70", got)
	}
	// CSS sizing constraints resolve contradictory min/max by honoring min.
	if got := svgConstrainGeometrySize(box, "height", 30, 80, 16, 16); got != 25 {
		t.Errorf("constrained height = %g, want min-height 25 to win over max-height 20", got)
	}
	bounds, err := nodeGeometryBoundsWithViewport(box, nil, nil, 120, 80, 16, 16)
	if err != nil { t.Fatalf("bounds error = %v", err) }
	if !bounds.valid || bounds.minX != 10 || bounds.minY != 10 || bounds.maxX != 80 || bounds.maxY != 35 {
		t.Fatalf("constrained rect bounds = %#v, want (10,10)-(80,35)", bounds)
	}
	img, err := Render(src, Options{Width:120, Height:80})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(75, 30)).(color.NRGBA)
	if inside.R < 200 || inside.G > 40 || inside.B > 40 || inside.A < 240 {
		t.Fatalf("pixel inside min/max-expanded rect = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(85, 30)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("pixel outside max-width-constrained rect = %#v, want transparent", outside)
	}
}

func TestSVGGeometryMinMaxConstraintsIgnoreUnsupportedCSSHosts(t *testing.T) {
	parent := &svgNode{name:"svg", namespaceURI:svgNS}
	nested := &svgNode{name:"svg", namespaceURI:svgNS, parent:parent,
		attrs:map[string]string{"width":"30", "height":"20", "style":"width:90px; min-width:100px; max-width:120px"}}
	use := &svgNode{name:"use", namespaceURI:svgNS,
		attrs:map[string]string{"width":"30", "height":"20", "style":"width:90px; min-width:100px"}}
	for _, node := range []*svgNode{nested, use} {
		if got := svgConstrainGeometrySize(node, "width", 30, 200, 16, 16); got != 30 {
			t.Errorf("%s CSS min/max width changed XML-only width: got %g, want 30", node.name, got)
		}
	}
	parent.attrs["style"] = "min-width:55px"
	child := &svgNode{name:"rect", namespaceURI:svgNS, parent:parent,
		attrs:map[string]string{"style":"min-width:inherit"}}
	if got := svgConstrainGeometrySize(child, "width", 30, 200, 16, 16); got != 55 {
		t.Errorf("inherited min-width = %g, want 55", got)
	}
	for _, name := range []string{"rect", "image", "foreignObject", "svg"} {
		node := &svgNode{name:name, namespaceURI:svgNS, attrs:map[string]string{"style":"min-width:40px"}}
		if got := svgConstrainGeometrySize(node, "width", 30, 200, 16, 16); got != 40 {
			t.Errorf("%s min-width = %g, want 40 on a CSS sizing host", name, got)
		}
	}
	symbol := &svgNode{name:"symbol", namespaceURI:svgNS, attrs:map[string]string{"style":"min-width:40px"}}
	if got := svgConstrainGeometrySize(symbol, "width", 30, 200, 16, 16); got != 30 {
		t.Errorf("symbol min-width changed XML-only sizing: got %g, want 30", got)
	}
}


func TestForeignObjectGeometryBoundsApplyCSSMinMaxWithoutHTMLLayout(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
		<foreignObject x="10" y="5" width="20" height="10"
			style="min-width:30px; max-height:8px">
			<div xmlns="http://www.w3.org/1999/xhtml">content is not laid out by this renderer</div>
		</foreignObject>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	foreignObject := root.children[0]
	bounds, err := nodeGeometryBoundsWithViewport(foreignObject, nil, make(map[string]bool), 100, 60, 16, 16)
	if err != nil { t.Fatalf("foreignObject geometry bounds error = %v", err) }
	if !bounds.valid || bounds.minX != 10 || bounds.minY != 5 || bounds.maxX != 40 || bounds.maxY != 13 {
		t.Fatalf("foreignObject geometry bounds = %#v, want [10,5]-[40,13]", bounds)
	}
}

// L713: preserveAspectRatio token grammar is shared by root and nested SVG viewports.
// SVG 2 excludes the legacy defer prefix; none accepts but ignores meetOrSlice.
func TestPreserveAspectRatioGrammarMatrix(t *testing.T) {
	alignments := []string{
		"xMinYMin", "xMidYMin", "xMaxYMin",
		"xMinYMid", "xMidYMid", "xMaxYMid",
		"xMinYMax", "xMidYMax", "xMaxYMax",
	}
	for _, align := range alignments {
		for _, mode := range []string{"meet", "slice"} {
			value := align + " " + mode
			t.Run(value, func(t *testing.T) {
				gotAlign, gotMode, err := parsePreserveAspectRatio(value)
				if err != nil { t.Fatalf("parsePreserveAspectRatio(%q) error = %v", value, err) }
				if gotAlign != align || gotMode != mode {
					t.Errorf("parsePreserveAspectRatio(%q) = (%q,%q), want (%q,%q)", value, gotAlign, gotMode, align, mode)
				}
			})
		}
	}
	valid := []struct { value, align, mode string }{
		{"xMidYMid", "xMidYMid", "meet"},
		{"none", "none", "meet"},
		{"none slice", "none", "slice"},
	}
	for _, tc := range valid {
		t.Run(tc.value, func(t *testing.T) {
			gotAlign, gotMode, err := parsePreserveAspectRatio(tc.value)
			if err != nil { t.Fatalf("parsePreserveAspectRatio(%q) error = %v", tc.value, err) }
			if gotAlign != tc.align || gotMode != tc.mode {
				t.Errorf("parsePreserveAspectRatio(%q) = (%q,%q), want (%q,%q)", tc.value, gotAlign, gotMode, tc.align, tc.mode)
			}
		})
	}
	invalid := []string{"defer xMidYMid", "defer xMaxYMin slice", "defer", "xMinYMin meet slice", "xCenterYMid", "xMinYMin stretch", "none meet slice"}
	for _, value := range invalid {
		t.Run("invalid/"+value, func(t *testing.T) {
			if align, mode, err := parsePreserveAspectRatio(value); err == nil {
				t.Errorf("parsePreserveAspectRatio(%q) = (%q,%q), want an error", value, align, mode)
			}
		})
	}
}

 
// SVG 2 defines the image positioning rectangle as its bounding box even
// when overflow:visible lets a sliced image-rendering rectangle paint beyond it.
func TestImageGeometryBoundsRemainPositioningRectangleForVisibleSlice(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4"><image x="1" y="0" width="4" height="4" preserveAspectRatio="xMinYMid slice" overflow="visible"/></svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	if len(root.children) != 1 || root.children[0].name != "image" { t.Fatalf("parsed root children = %#v, want one image child", root.children) }
	imageNode := root.children[0]
	bounds, err := nodeGeometryBoundsWithViewport(imageNode, nil, make(map[string]bool), 10, 4, 16, 16)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
	if !bounds.valid || bounds.minX != 1 || bounds.minY != 0 || bounds.maxX != 5 || bounds.maxY != 4 {
		t.Fatalf("image geometry bounds = %#v, want positioning rectangle [1,0]-[5,4]", bounds)
	}
}


func TestSVGSubtreeHasSupportedPaintBoundsIncludesOrdinaryStrokeAndUse(t *testing.T) {
	shape := &svgNode{name: "rect", attrs: map[string]string{"id": "shape", "width": "10", "height": "4", "stroke": "black", "stroke-width": "2"}}
	use := &svgNode{name: "use", attrs: map[string]string{"href": "#shape"}}
	parent := svgStyle{fill: color.Black, visibility: "visible", strokeWidth: 1, lineCap: "butt", lineJoin: "round", miterLimit: 4, fontSize: 16}
	if !svgSubtreeHasSupportedPaintBounds(shape, parent, nil, nil) {
		t.Fatal("ordinary stroked geometry should have supported painted bounds")
	}
	if !svgSubtreeHasSupportedPaintBounds(use, parent, map[string]*svgNode{"shape": shape}, nil) {
		t.Fatal("resolvable use instance should have supported painted bounds")
	}
}

func TestSVGSubtreeHasSupportedPaintBoundsRejectsUnmodeledEffectsAndReferences(t *testing.T) {
	parent := svgStyle{fill: color.Black, visibility: "visible", strokeWidth: 1, lineCap: "butt", lineJoin: "round", miterLimit: 4, fontSize: 16}
	tests := []struct {
		name string
		node *svgNode
		ids map[string]*svgNode
	}{
		{name: "non-scaling stroke", node: &svgNode{name: "rect", attrs: map[string]string{"width": "10", "height": "4", "stroke": "black", "vector-effect": "non-scaling-stroke"}}},
		{name: "marker", node: &svgNode{name: "path", attrs: map[string]string{"d": "M0 0L10 10", "marker-end": "url(#arrow)"}}},
		{name: "filter", node: &svgNode{name: "rect", attrs: map[string]string{"width": "10", "height": "4", "filter": "url(#blur)"}}},
		{name: "missing use target", node: &svgNode{name: "use", attrs: map[string]string{"href": "#missing"}}},
		{name: "cyclic use", node: &svgNode{name: "use", attrs: map[string]string{"id": "loop", "href": "#loop"}}, ids: map[string]*svgNode{"loop": {name: "use", attrs: map[string]string{"href": "#loop"}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if svgSubtreeHasSupportedPaintBounds(tc.node, parent, tc.ids, nil) {
				t.Fatal("unsupported painted bounds classified as supported")
			}
		})
	}
}


func TestEmbeddedSVGOverflowViewBoxExpandsForPaintedStroke(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><rect x="8" y="2" width="5" height="4" fill="none" stroke="black" stroke-width="2"/></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	viewport, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok { t.Fatal("embeddedSVGOverflowViewBox() did not expand supported overflow-visible content") }
	if viewport != (floatBounds{minX: 0, minY: 0, maxX: 10, maxY: 10, valid: true}) {
		t.Fatalf("intrinsic viewport = %#v", viewport)
	}
	want := floatBounds{minX: 0, minY: 0, maxX: 18, maxY: 10, valid: true}
	if expanded != want { t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want) }
}

func TestEmbeddedSVGOverflowViewBoxFailsClosedForUnmodeledPaint(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><rect x="8" y="2" width="5" height="4" filter="url(#blur)"/></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	if _, _, ok := embeddedSVGOverflowViewBox(root); ok {
		t.Fatal("unmodeled filter paint must not be used for raster expansion")
	}
}

func TestEmbeddedSVGOverflowViewBoxIgnoresHiddenOverflow(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="hidden"><rect x="8" y="2" width="5" height="4"/></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	if _, _, ok := embeddedSVGOverflowViewBox(root); ok {
		t.Fatal("overflow hidden must retain the intrinsic raster viewport")
	}
}


func TestEmbeddedSVGOverflowViewBoxExpandsNegativePaintCoordinates(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><rect x="-4" y="-2" width="6" height="5" fill="red"/></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	viewport, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok { t.Fatal("negative painted coordinates should expand overflow-visible raster") }
	if viewport.minX != 0 || viewport.minY != 0 || viewport.maxX != 10 || viewport.maxY != 10 {
		t.Fatalf("intrinsic viewport = %#v", viewport)
	}
	want := floatBounds{minX: -4, minY: -2, maxX: 10, maxY: 10, valid: true}
	if expanded != want { t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want) }
}

func TestEmbeddedSVGOverflowViewBoxIncludesNestedGroupTransform(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><g transform="translate(-5,-3)"><g transform="scale(2)"><rect x="0" y="0" width="2" height="2" fill="red"/></g></g></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok { t.Fatal("nested transformed groups should contribute to overflow bounds") }
	want := floatBounds{minX: -5, minY: -3, maxX: 10, maxY: 10, valid: true}
	if expanded != want { t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want) }
}

func TestEmbeddedSVGOverflowViewBoxAllowsIntrinsicRatioDifferentFromViewBox(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="0 0 10 10" overflow="visible"><rect x="8" y="1" width="4" height="4" fill="red"/></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	viewport, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok { t.Fatal("independent intrinsic and viewBox ratios should still permit safe raster expansion") }
	if viewport.maxX-viewport.minX != 10 || viewport.maxY-viewport.minY != 10 {
		t.Fatalf("intrinsic viewport = %#v", viewport)
	}
	want := floatBounds{minX: 0, minY: 0, maxX: 12, maxY: 10, valid: true}
	if expanded != want { t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want) }
}


func TestEmbeddedSVGOverflowViewBoxIncludesTransformedUseInstance(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><rect id="tile" x="0" y="0" width="2" height="2" fill="red"/></defs><use href="#tile" x="8" y="3" transform="translate(1,0)"/></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok { t.Fatal("supported transformed use instance should expand overflow bounds") }
	want := floatBounds{minX: 0, minY: 0, maxX: 11, maxY: 10, valid: true}
	if expanded != want { t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want) }
}

func TestEmbeddedSVGOverflowViewBoxRejectsCyclicUseReference(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><g id="cycle"><use href="#cycle"/></g></defs><use href="#cycle"/></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	if _, _, ok := embeddedSVGOverflowViewBox(root); ok {
		t.Fatal("cyclic use references must fail closed rather than provide incomplete paint bounds")
	}
}


func TestEmbeddedSVGOverflowViewBoxMapsSymbolUseViewport(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><symbol id="icon" viewBox="0 0 4 4"><rect x="3" y="1" width="2" height="2" fill="red"/></symbol></defs><use href="#icon" x="8" y="0" width="8" height="8"/></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok { t.Fatal("symbol use with a viewBox and explicit viewport should expand overflow bounds") }
	want := floatBounds{minX: 0, minY: 0, maxX: 14, maxY: 10, valid: true}
	if expanded != want { t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want) }
}


func TestEmbeddedSVGOverflowViewBoxMapsSymbolPreserveAspectRatio(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><symbol id="icon" viewBox="0 0 4 4" preserveAspectRatio="xMinYMin"><rect x="3" y="1" width="2" height="2" fill="red"/></symbol></defs><use href="#icon" x="8" y="0" width="8" height="4"/></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok { t.Fatal("symbol preserveAspectRatio should produce supported overflow bounds") }
	want := floatBounds{minX: 0, minY: 0, maxX: 13, maxY: 10, valid: true}
	if expanded != want { t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want) }
}

func TestEmbeddedSVGOverflowViewBoxResolvesSymbolUsePercentageViewport(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><symbol id="icon" viewBox="0 0 4 4"><rect x="3" y="1" width="2" height="2" fill="red"/></symbol></defs><use href="#icon" x="8" y="0" width="80%" height="40%"/></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok { t.Fatal("percentage symbol viewport dimensions should produce supported overflow bounds") }
	want := floatBounds{minX: 0, minY: 0, maxX: 15, maxY: 10, valid: true}
	if expanded != want { t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want) }
}


func TestEmbeddedSVGOverflowViewBoxIncludesNestedSVGVisibleOverflow(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><svg x="8" y="0" width="4" height="4" viewBox="0 0 4 4" overflow="visible"><rect x="3" y="1" width="2" height="2" fill="red"/></svg></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok { t.Fatal("nested SVG overflow visible should expand supported paint bounds") }
	want := floatBounds{minX: 0, minY: 0, maxX: 13, maxY: 10, valid: true}
	if expanded != want { t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want) }
}

func TestEmbeddedSVGOverflowViewBoxClipsNestedSVGHiddenOverflow(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><svg x="8" y="0" width="4" height="4" viewBox="0 0 4 4" overflow="hidden"><rect x="3" y="1" width="2" height="2" fill="red"/></svg></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok { t.Fatal("nested SVG overflow hidden should retain supported clipped paint bounds") }
	want := floatBounds{minX: 0, minY: 0, maxX: 12, maxY: 10, valid: true}
	if expanded != want { t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want) }
}


func TestEmbeddedSVGOverflowViewBoxClipsTransformedNestedSVG(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><svg x="2" y="0" width="4" height="4" viewBox="0 0 4 4" overflow="hidden" transform="translate(3 0)"><rect x="3" y="1" width="2" height="2" fill="red"/></svg></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok { t.Fatal("transformed nested SVG clipping should produce supported bounds") }
	want := floatBounds{minX: 0, minY: 0, maxX: 9, maxY: 10, valid: true}
	if expanded != want { t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want) }
}

func TestEmbeddedSVGOverflowViewBoxMapsSymbolPreserveAspectRatioNone(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><symbol id="icon" viewBox="0 0 4 4" preserveAspectRatio="none"><rect x="3" y="1" width="2" height="2" fill="red"/></symbol></defs><use href="#icon" x="8" y="0" width="8" height="4"/></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok { t.Fatal("symbol preserveAspectRatio none should produce supported bounds") }
	want := floatBounds{minX: 0, minY: 0, maxX: 18, maxY: 10, valid: true}
	if expanded != want { t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want) }
}

func TestEmbeddedSVGOverflowViewBoxMapsSymbolPreserveAspectRatioSlice(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><symbol id="icon" viewBox="0 0 4 4" preserveAspectRatio="xMaxYMax slice"><rect x="3" y="1" width="2" height="2" fill="red"/></symbol></defs><use href="#icon" x="8" y="0" width="8" height="4"/></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok { t.Fatal("symbol preserveAspectRatio slice should produce supported bounds") }
	want := floatBounds{minX: 0, minY: 0, maxX: 18, maxY: 10, valid: true}
	if expanded != want { t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want) }
}


func TestNestedSVGViewportMatrixAllPreserveAspectRatioAlignments(t *testing.T) {
	alignments := []struct {
		name string
		xFactor, yFactor float64
	}{
		{"xMinYMin", 0, 0}, {"xMidYMin", .5, 0}, {"xMaxYMin", 1, 0},
		{"xMinYMid", 0, .5}, {"xMidYMid", .5, .5}, {"xMaxYMid", 1, .5},
		{"xMinYMax", 0, 1}, {"xMidYMax", .5, 1}, {"xMaxYMax", 1, 1},
	}
	for _, mode := range []string{"meet", "slice"} {
		for _, viewport := range []struct{ name string; width, height float64 }{
			{"wide", 8, 4}, {"tall", 4, 8},
		} {
			for _, alignment := range alignments {
				t.Run(mode+"/"+viewport.name+"/"+alignment.name, func(t *testing.T) {
					node := &svgNode{name: "symbol", attrs: map[string]string{
						"viewBox": "0 0 4 4", "width": "8", "height": "4",
						"preserveAspectRatio": alignment.name + " " + mode,
					}}
					mapped, visible, err := nestedSVGViewportMatrix(node, identity(), viewport.width, viewport.height, 10, 10, 16, 16)
					if err != nil { t.Fatalf("nestedSVGViewportMatrix() error = %v", err) }
					if !visible { t.Fatal("viewport unexpectedly invisible") }
					scale := math.Min(viewport.width/4, viewport.height/4)
					if mode == "slice" { scale = math.Max(viewport.width/4, viewport.height/4) }
					extraX, extraY := viewport.width-4*scale, viewport.height-4*scale
					wantX, wantY := extraX*alignment.xFactor, extraY*alignment.yFactor
					if math.Abs(mapped.e-wantX) > 1e-9 || math.Abs(mapped.f-wantY) > 1e-9 {
						t.Fatalf("viewport translation = (%v,%v), want (%v,%v)", mapped.e, mapped.f, wantX, wantY)
					}
					if math.Abs(mapped.a-scale) > 1e-9 || math.Abs(mapped.d-scale) > 1e-9 {
						t.Fatalf("viewport scale = (%v,%v), want (%v,%v)", mapped.a, mapped.d, scale, scale)
					}
				})
			}
		}
	}
}


func TestEmbeddedSVGOverflowViewBoxMapsNestedSVGInsideSymbolUse(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><symbol id="icon" viewBox="0 0 4 4"><svg x="3" y="0" width="4" height="4" viewBox="0 0 4 4" overflow="visible"><rect x="3" y="1" width="2" height="2" fill="red"/></svg></symbol></defs><use href="#icon" x="8" y="0" width="8" height="8"/></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok {
		t.Fatal("nested SVG overflow inside a symbol instance should produce supported paint bounds")
	}
	want := floatBounds{minX: 0, minY: 0, maxX: 24, maxY: 10, valid: true}
	if expanded != want {
		t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want)
	}
}

func TestEmbeddedSVGOverflowViewBoxAccumulatesChainedUseInstances(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><rect id="shape" x="3" y="1" width="2" height="2"/><g id="middle"><use href="#shape" x="2" y="0"/></g></defs><use href="#middle" x="8" y="0"/></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok {
		t.Fatal("chained local use instances should produce supported paint bounds")
	}
	want := floatBounds{minX: 0, minY: 0, maxX: 15, maxY: 10, valid: true}
	if expanded != want {
		t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want)
	}
}


func TestNestedSVGViewportHiddenOverflowClipsGeometryBounds(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><svg x="2" y="1" width="4" height="4" viewBox="0 0 4 4" overflow="hidden"><rect x="3" y="1" width="2" height="2"/></svg></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	got, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 20, 10, 16, 16, nil)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
	}
	want := floatBounds{minX: 5, minY: 2, maxX: 6, maxY: 4, valid: true}
	if got != want {
		t.Fatalf("nested hidden-overflow bounds = %#v, want %#v", got, want)
	}
}


func TestNestedSVGViewportPercentageDimensionsComposeWithPreserveAspectRatio(t *testing.T) {
	node := &svgNode{name: "svg", attrs: map[string]string{
		"x": "10%", "y": "6.25%", "width": "50%", "height": "25%",
		"viewBox": "0 0 10 10", "preserveAspectRatio": "xMaxYMid meet",
	}}
	width, height := nestedSVGViewportSizeInParent(node, 100, 80, 16, 16)
	if width != 50 || height != 20 {
		t.Fatalf("nested viewport size = (%v,%v), want (50,20)", width, height)
	}
	mapped, visible, err := nestedSVGViewportMatrix(node, identity(), width, height, 100, 80, 16, 16)
	if err != nil {
		t.Fatalf("nestedSVGViewportMatrix() error = %v", err)
	}
	if !visible {
		t.Fatal("percentage-sized nested viewport unexpectedly invisible")
	}
	// x=10, y=5; meet scale=2 leaves 30 horizontal units, aligned to xMax.
	if mapped.a != 2 || mapped.d != 2 || mapped.e != 40 || mapped.f != 5 {
		t.Fatalf("nested viewport mapping = %#v, want scale (2,2) and translation (40,5)", mapped)
	}
}


func TestNestedSVGViewportPreserveAspectRatioNoneComposesParentTransform(t *testing.T) {
	node := &svgNode{name: "svg", attrs: map[string]string{
		"x": "10", "y": "5", "width": "50", "height": "20",
		"viewBox": "10 20 10 10", "preserveAspectRatio": "none",
	}}
	parent := matrix{a: 2, d: 3, e: 7, f: 11}
	mapped, visible, err := nestedSVGViewportMatrix(node, parent, 50, 20, 100, 80, 16, 16)
	if err != nil {
		t.Fatalf("nestedSVGViewportMatrix() error = %v", err)
	}
	if !visible {
		t.Fatal("nested viewport unexpectedly invisible")
	}
	// Non-uniform viewBox mapping is (5,2), then the parent scale is applied.
	// The nested x/y origin and viewBox minimum are included before parent translation.
	want := matrix{a: 10, d: 6, e: -73, f: -94}
	if mapped != want {
		t.Fatalf("nested viewport mapping = %#v, want %#v", mapped, want)
	}
}


func TestNestedSVGSliceOverflowClipsAfterViewBoxMapping(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><svg x="2" y="1" width="8" height="4" viewBox="0 0 4 4" preserveAspectRatio="xMaxYMid slice" overflow="hidden"><rect x="1" y="-1" width="2" height="4"/></svg></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	got, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 20, 10, 16, 16, nil)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
	}
	want := floatBounds{minX: 4, minY: 1, maxX: 8, maxY: 5, valid: true}
	if got != want {
		t.Fatalf("nested slice overflow bounds = %#v, want %#v", got, want)
	}
}


func TestNestedSVGSliceOverflowClippingComposesRotation(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><svg x="2" y="1" width="8" height="4" viewBox="0 0 4 4" preserveAspectRatio="xMaxYMid slice" overflow="hidden" transform="rotate(90)"><rect x="1" y="-1" width="2" height="4"/></svg></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	got, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 20, 10, 16, 16, nil)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
	}
	// The slice-mapped content is clipped in the nested viewport, then both
	// the clipped bounds and viewport are transformed by the 90-degree rotation.
	want := floatBounds{minX: -5, minY: 4, maxX: -1, maxY: 8, valid: true}
	if got != want {
		t.Fatalf("rotated nested slice overflow bounds = %#v, want %#v", got, want)
	}
}


func TestEmbeddedSVGOverflowViewBoxResolvesUseReferencedSVGPercentageViewport(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><svg id="nested" width="50%" height="50%" viewBox="0 0 5 5" overflow="visible"><rect x="4" y="1" width="2" height="2" fill="red"/></svg></defs><use href="#nested" x="8" y="0"/></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok {
		t.Fatal("use-referenced SVG with percentage viewport dimensions should produce supported bounds")
	}
	want := floatBounds{minX: 0, minY: 0, maxX: 14, maxY: 10, valid: true}
	if expanded != want {
		t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want)
	}
}


func TestEmbeddedSVGOverflowViewBoxUseDimensionsOverrideReferencedSVGViewport(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10" overflow="visible"><defs><svg id="nested" width="50%" height="50%" viewBox="0 0 5 5" overflow="visible"><rect x="4" y="1" width="2" height="2" fill="red"/></svg></defs><use href="#nested" x="1" y="0" width="8" height="8"/></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok {
		t.Fatal("use width and height should override the referenced SVG viewport")
	}
	want := floatBounds{minX: 0, minY: 0, maxX: 10.6, maxY: 10, valid: true}
	if expanded != want {
		t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want)
	}
}


func TestEmbeddedSVGOverflowViewBoxResolvesUseViewportGeometryFromXMLAttributes(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><svg id="nested" width="50%" height="50%" viewBox="0 0 5 5" overflow="visible"><rect x="4" y="1" width="2" height="2" fill="red"/></svg></defs><use href="#nested" x="20%" y="0" width="80%" height="40%"/></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok {
		t.Fatal("CSS-resolved use viewport geometry should produce supported bounds")
	}
	want := floatBounds{minX: 0, minY: 0, maxX: 8.8, maxY: 10, valid: true}
	if expanded != want {
		t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want)
	}
}


func TestEmbeddedSVGOverflowViewBoxComposesReferencedSVGTransformWithUsePosition(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><svg id="nested" width="5" height="5" viewBox="0 0 5 5" overflow="visible" transform="translate(3 2)"><rect x="4" y="1" width="2" height="2" fill="red"/></svg></defs><use href="#nested" x="1" y="1"/></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	_, expanded, ok := embeddedSVGOverflowViewBox(root)
	if !ok {
		t.Fatal("transformed referenced SVG should produce supported bounds")
	}
	want := floatBounds{minX: 0, minY: 0, maxX: 10, maxY: 10, valid: true}
	if expanded != want {
		t.Fatalf("expanded viewBox = %#v, want %#v", expanded, want)
	}
}

func TestEmbeddedSVGOverflowViewBoxIgnoresUnsupportedUseCSSGeometry(t *testing.T) {
	withCSS, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><style>#instance { --use-x: 20%; x: var(--use-x, 5%); y: 0; width: 80%; height: 40%; }</style><defs><svg id="nested" width="50%" height="50%" viewBox="0 0 5 5" overflow="visible"><rect x="4" y="1" width="2" height="2" fill="red"/></svg></defs><use id="instance" href="#nested"/></svg>`))
	if err != nil { t.Fatalf("parseSVG(CSS use geometry): %v", err) }
	withoutCSS, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><svg id="nested" width="50%" height="50%" viewBox="0 0 5 5" overflow="visible"><rect x="4" y="1" width="2" height="2" fill="red"/></svg></defs><use id="instance" href="#nested"/></svg>`))
	if err != nil { t.Fatalf("parseSVG(without CSS use geometry): %v", err) }
	_, got, gotOK := embeddedSVGOverflowViewBox(withCSS)
	_, want, wantOK := embeddedSVGOverflowViewBox(withoutCSS)
	if gotOK != wantOK || got != want {
		t.Fatalf("unsupported CSS geometry changed use overflow bounds: got %#v/%v, want %#v/%v", got, gotOK, want, wantOK)
	}
}
func TestEmbeddedSVGOverflowViewBoxIgnoresUnsupportedUseCSSVariableFallbacks(t *testing.T) {
	withCSS, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><svg id="nested" width="50%" height="50%" viewBox="0 0 5 5" overflow="visible"><rect x="4" y="1" width="2" height="2" fill="red"/></svg></defs><use href="#nested" style="x:var(--missing-x, 20%); y:var(--missing-y, 0); width:var(--missing-width, 80%); height:var(--missing-height, 40%)"/></svg>`))
	if err != nil { t.Fatalf("parseSVG(CSS variable geometry): %v", err) }
	withoutCSS, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" overflow="visible"><defs><svg id="nested" width="50%" height="50%" viewBox="0 0 5 5" overflow="visible"><rect x="4" y="1" width="2" height="2" fill="red"/></svg></defs><use href="#nested"/></svg>`))
	if err != nil { t.Fatalf("parseSVG(without CSS geometry): %v", err) }
	_, got, gotOK := embeddedSVGOverflowViewBox(withCSS)
	_, want, wantOK := embeddedSVGOverflowViewBox(withoutCSS)
	if gotOK != wantOK || got != want {
		t.Fatalf("unsupported CSS variable geometry changed use overflow bounds: got %#v/%v, want %#v/%v", got, gotOK, want, wantOK)
	}
}
func TestUseReferencedSVGComposesTargetAndUseAffineTransforms(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><svg id="nested" width="5" height="5" viewBox="0 0 5 5" overflow="visible" transform="translate(3 2)"><rect width="2" height="1"/></svg></defs><use href="#nested" x="1" y="1" transform="scale(2)"/></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	got, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 100, 100, 16, 16, nil)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
	}
	// The referenced SVG translation is applied inside the instance; the
	// use x/y offset follows it, and the use element's scale transforms the
	// completed instance bounds in its parent coordinate system.
	want := floatBounds{minX: 8, minY: 6, maxX: 12, maxY: 8, valid: true}
	if got != want {
		t.Fatalf("composed referenced-SVG/use transform bounds = %#v, want %#v", got, want)
	}
}

func TestUseReferencedSVGComposesStylesheetTransformWithUseTransform(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><style>#nested { transform: translate(3px, 2px); } #instance { transform: scale(2); }</style><defs><svg id="nested" width="5" height="5" viewBox="0 0 5 5" overflow="visible"><rect width="2" height="1"/></svg></defs><use id="instance" href="#nested" x="1" y="1"/></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	got, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 100, 100, 16, 16, nil)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
	}
	want := floatBounds{minX: 8, minY: 6, maxX: 12, maxY: 8, valid: true}
	if got != want {
		t.Fatalf("stylesheet transform composition bounds = %#v, want %#v", got, want)
	}
}

func TestUseReferencedSVGComposesRotateAndSkewTransforms(t *testing.T) {
	tests := []struct {
		name, targetTransform, useTransform string
		want floatBounds
	}{
		{
			name: "target rotation then use scale",
			targetTransform: "rotate(90)",
			useTransform: "scale(2)",
			want: floatBounds{minX: 4, minY: 8, maxX: 6, maxY: 12, valid: true},
		},
		{
			name: "target skew then use rotation",
			targetTransform: "skewX(45)",
			useTransform: "rotate(90)",
			want: floatBounds{minX: -5, minY: 3, maxX: -4, maxY: 6, valid: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg"><defs><svg id="nested" width="5" height="5" viewBox="0 0 5 5" overflow="visible" transform="%s"><rect width="2" height="1"/></svg></defs><use href="#nested" x="3" y="4" transform="%s"/></svg>`, tt.targetTransform, tt.useTransform)
			root, err := parseSVG(strings.NewReader(source))
			if err != nil {
				t.Fatalf("parseSVG() error = %v", err)
			}
			got, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 100, 100, 16, 16, nil)
			if err != nil {
				t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("composed transform bounds = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestUseTransformCascadePrecedenceAcrossAttributeInlineAndStylesheet(t *testing.T) {
	tests := []struct {
		name, stylesheet, useAttrs string
		want floatBounds
	}{
		{
			name: "stylesheet overrides presentation attribute",
			stylesheet: "#instance { transform: translate(3px, 0); }",
			useAttrs: `transform="translate(1 0)"`,
			want: floatBounds{minX: 3, minY: 0, maxX: 5, maxY: 1, valid: true},
		},
		{
			name: "inline overrides normal stylesheet",
			stylesheet: "#instance { transform: translate(3px, 0); }",
			useAttrs: `style="transform: translate(2px, 0)"`,
			want: floatBounds{minX: 2, minY: 0, maxX: 4, maxY: 1, valid: true},
		},
		{
			name: "important stylesheet overrides normal inline",
			stylesheet: "#instance { transform: translate(3px, 0) !important; }",
			useAttrs: `style="transform: translate(2px, 0)"`,
			want: floatBounds{minX: 3, minY: 0, maxX: 5, maxY: 1, valid: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg"><style>%s</style><defs><svg id="nested" width="5" height="5" viewBox="0 0 5 5" overflow="visible"><rect width="2" height="1"/></svg></defs><use id="instance" href="#nested" %s/></svg>`, tt.stylesheet, tt.useAttrs)
			root, err := parseSVG(strings.NewReader(source))
			if err != nil {
				t.Fatalf("parseSVG() error = %v", err)
			}
			got, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 100, 100, 16, 16, nil)
			if err != nil {
				t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("cascade-resolved use transform bounds = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestUseReferencedSVGPreserveAspectRatioViewportMapping(t *testing.T) {
	tests := []struct {
		name, preserveAspectRatio, overflow string
		want floatBounds
	}{
		{
			name: "meet centers content in viewport",
			preserveAspectRatio: "xMidYMid meet",
			overflow: "visible",
			want: floatBounds{minX: 6, minY: 7, maxX: 8, maxY: 9, valid: true},
		},
		{
			name: "slice keeps overflow visible",
			preserveAspectRatio: "xMidYMid slice",
			overflow: "visible",
			want: floatBounds{minX: 5, minY: 6, maxX: 9, maxY: 10, valid: true},
		},
		{
			name: "slice clips to referenced viewport",
			preserveAspectRatio: "xMidYMid slice",
			overflow: "hidden",
			want: floatBounds{minX: 5, minY: 7, maxX: 9, maxY: 9, valid: true},
		},
		{
			name: "none uses nonuniform scaling",
			preserveAspectRatio: "none",
			overflow: "visible",
			want: floatBounds{minX: 5, minY: 7, maxX: 9, maxY: 9, valid: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg"><defs><svg id="nested" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="%s" overflow="%s"><rect width="2" height="2"/></svg></defs><use href="#nested" x="5" y="7" width="4" height="2"/></svg>`, tt.preserveAspectRatio, tt.overflow)
			root, err := parseSVG(strings.NewReader(source))
			if err != nil {
				t.Fatalf("parseSVG() error = %v", err)
			}
			got, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 100, 100, 16, 16, nil)
			if err != nil {
				t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("referenced viewport bounds = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestUseReferencedSVGPreserveAspectRatioCascade(t *testing.T) {
	tests := []struct {
		name, stylesheet, nestedAttrs string
		want floatBounds
	}{
		{
			name: "stylesheet overrides presentation attribute",
			stylesheet: "#nested { preserveAspectRatio: xMinYMin meet; }",
			nestedAttrs: `preserveAspectRatio="xMaxYMax meet"`,
			want: floatBounds{minX: 5, minY: 7, maxX: 7, maxY: 9, valid: true},
		},
		{
			name: "inline style overrides normal stylesheet",
			stylesheet: "#nested { preserveAspectRatio: xMinYMin meet; }",
			nestedAttrs: `style="preserveAspectRatio: xMaxYMax meet"`,
			want: floatBounds{minX: 7, minY: 7, maxX: 9, maxY: 9, valid: true},
		},
		{
			name: "important stylesheet overrides normal inline",
			stylesheet: "#nested { preserveAspectRatio: xMinYMin meet !important; }",
			nestedAttrs: `style="preserveAspectRatio: xMaxYMax meet"`,
			want: floatBounds{minX: 5, minY: 7, maxX: 7, maxY: 9, valid: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg"><style>%s</style><defs><svg id="nested" width="4" height="2" viewBox="0 0 2 2" overflow="visible" %s><rect width="2" height="2"/></svg></defs><use href="#nested" x="5" y="7" width="4" height="2"/></svg>`, tt.stylesheet, tt.nestedAttrs)
			root, err := parseSVG(strings.NewReader(source))
			if err != nil {
				t.Fatalf("parseSVG() error = %v", err)
			}
			got, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 100, 100, 16, 16, nil)
			if err != nil {
				t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("cascade-resolved referenced viewport bounds = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestUseReferencedSVGPreserveAspectRatioEdgeAlignment(t *testing.T) {
	tests := []struct {
		name, align string
		width, height float64
		want floatBounds
	}{
		{name: "xMin", align: "xMinYMid", width: 4, height: 2, want: floatBounds{minX: 5, minY: 7, maxX: 7, maxY: 9, valid: true}},
		{name: "xMax", align: "xMaxYMid", width: 4, height: 2, want: floatBounds{minX: 7, minY: 7, maxX: 9, maxY: 9, valid: true}},
		{name: "yMin", align: "xMidYMin", width: 2, height: 4, want: floatBounds{minX: 5, minY: 7, maxX: 7, maxY: 9, valid: true}},
		{name: "yMax", align: "xMidYMax", width: 2, height: 4, want: floatBounds{minX: 5, minY: 9, maxX: 7, maxY: 11, valid: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg"><defs><svg id="nested" width="%g" height="%g" viewBox="0 0 2 2" preserveAspectRatio="%s meet" overflow="visible"><rect width="2" height="2"/></svg></defs><use href="#nested" x="5" y="7" width="%g" height="%g"/></svg>`, tt.width, tt.height, tt.align, tt.width, tt.height)
			root, err := parseSVG(strings.NewReader(source))
			if err != nil {
				t.Fatalf("parseSVG() error = %v", err)
			}
			got, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 100, 100, 16, 16, nil)
			if err != nil {
				t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("edge-aligned referenced viewport bounds = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestUseReferencedSVGPreserveAspectRatioNoneIgnoresMeetOrSlice(t *testing.T) {
	for _, mode := range []string{"meet", "slice"} {
		t.Run(mode, func(t *testing.T) {
			source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg"><defs><svg id="nested" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none %s" overflow="visible"><rect width="2" height="2"/></svg></defs><use href="#nested" x="5" y="7" width="4" height="2"/></svg>`, mode)
			root, err := parseSVG(strings.NewReader(source))
			if err != nil {
				t.Fatalf("parseSVG() error = %v", err)
			}
			got, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 100, 100, 16, 16, nil)
			if err != nil {
				t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
			}
			want := floatBounds{minX: 5, minY: 7, maxX: 9, maxY: 9, valid: true}
			if got != want {
				t.Fatalf("preserveAspectRatio none %s bounds = %#v, want %#v", mode, got, want)
			}
		})
	}
}

func TestParsePreserveAspectRatioRejectsMalformedValues(t *testing.T) {
	tests := []struct {
		name string
		value string
	}{
		{name: "unknown alignment", value: "xCenterYMid meet"},
		{name: "unknown mode", value: "xMidYMid stretch"},
		{name: "extra token", value: "xMidYMid meet slice"},
		{name: "missing alignment", value: "meet"},
		{name: "case-sensitive alignment", value: "xmidymid meet"},
		{name: "case-sensitive mode", value: "xMidYMid Meet"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if align, mode, err := parsePreserveAspectRatio(tt.value); err == nil {
				t.Fatalf("parsePreserveAspectRatio(%q) = (%q, %q, nil), want error", tt.value, align, mode)
			}
		})
	}
}

func TestParsePreserveAspectRatioAcceptsEveryAlignment(t *testing.T) {
	alignments := []string{
		"none",
		"xMinYMin", "xMidYMin", "xMaxYMin",
		"xMinYMid", "xMidYMid", "xMaxYMid",
		"xMinYMax", "xMidYMax", "xMaxYMax",
	}
	for _, alignment := range alignments {
		for _, mode := range []string{"", "meet", "slice"} {
			value := alignment
			if mode != "" {
				value += " " + mode
			}
			t.Run(value, func(t *testing.T) {
				gotAlign, gotMode, err := parsePreserveAspectRatio(value)
				if err != nil {
					t.Fatalf("parsePreserveAspectRatio(%q) error = %v", value, err)
				}
				wantMode := mode
				if wantMode == "" {
					wantMode = "meet"
				}
				if gotAlign != alignment || gotMode != wantMode {
					t.Fatalf("parsePreserveAspectRatio(%q) = (%q, %q), want (%q, %q)", value, gotAlign, gotMode, alignment, wantMode)
				}
			})
		}
	}
}

func TestParsePreserveAspectRatioEmptyValueUsesInitialMapping(t *testing.T) {
	for _, value := range []string{"", "   "} {
		align, mode, err := parsePreserveAspectRatio(value)
		if err != nil {
			t.Fatalf("parsePreserveAspectRatio(%q) error = %v", value, err)
		}
		if align != "xMidYMid" || mode != "meet" {
			t.Fatalf("parsePreserveAspectRatio(%q) = (%q, %q), want (xMidYMid, meet)", value, align, mode)
		}
	}
}

func TestComputedPreserveAspectRatioInvalidValuesUseInitial(t *testing.T) {
	tests := []struct {
		name string
		markup string
	}{
		{
			name: "invalid presentation attribute",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><svg id="target" preserveAspectRatio="xCenterYMid"/></svg>`,
		},
		{
			name: "invalid inline declaration",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><svg id="target" preserveAspectRatio="xMaxYMax" style="preserveAspectRatio: xCenterYMid"/></svg>`,
		},
		{
			name: "invalid winning stylesheet declaration",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><style>svg#target { preserveAspectRatio: xCenterYMid; }</style><svg id="target" preserveAspectRatio="xMaxYMax"/></svg>`,
		},
		{
			name: "unresolved variable",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><svg id="target" preserveAspectRatio="xMaxYMax" style="preserveAspectRatio: var(--missing)"/></svg>`,
		},
		{
			name: "invalid variable substitution",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><svg id="target" style="--bad: xCenterYMid; preserveAspectRatio: var(--bad)"/></svg>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tt.markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			var target *svgNode
			var walk func(*svgNode)
			walk = func(n *svgNode) {
				if n == nil || target != nil { return }
				if n.attrs["id"] == "target" { target = n; return }
				for _, child := range n.children { walk(child) }
			}
			walk(root)
			if target == nil { t.Fatal("target SVG element not found") }
			got, err := computedPreserveAspectRatio(target)
			if err != nil { t.Fatalf("computedPreserveAspectRatio() error = %v", err) }
			if got != "xMidYMid meet" {
				t.Fatalf("computedPreserveAspectRatio() = %q, want initial value", got)
			}
		})
	}
}

func TestComputedPreserveAspectRatioExplicitInheritAndInitial(t *testing.T) {
	tests := []struct {
		name string
		parent string
		child string
		want string
	}{
		{name: "explicit inherit uses parent value", parent: `preserveAspectRatio="xMaxYMin slice"`, child: `style="preserveAspectRatio: inherit"`, want: "xMaxYMin slice"},
		{name: "initial ignores parent value", parent: `preserveAspectRatio="xMaxYMin slice"`, child: `style="preserveAspectRatio: initial"`, want: "xMidYMid meet"},
		{name: "unset uses non-inherited initial value", parent: `preserveAspectRatio="xMaxYMin slice"`, child: `style="preserveAspectRatio: unset"`, want: "xMidYMid meet"},
		{name: "inherit resolves invalid parent to initial", parent: `preserveAspectRatio="xCenterYMid"`, child: `style="preserveAspectRatio: inherit"`, want: "xMidYMid meet"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			markup := `<svg xmlns="http://www.w3.org/2000/svg" ` + tt.parent + `><svg id="target" ` + tt.child + `/></svg>`
			root, err := parseSVG(strings.NewReader(markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			got, err := computedPreserveAspectRatio(root.children[0])
			if err != nil { t.Fatalf("computedPreserveAspectRatio() error = %v", err) }
			if got != tt.want { t.Fatalf("computedPreserveAspectRatio() = %q, want %q", got, tt.want) }
		})
	}
}

func TestPreserveAspectRatioNoneIgnoresMeetOrSlice(t *testing.T) {
	base := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40"><svg width="80" height="40" viewBox="0 0 20 20" preserveAspectRatio="none MODE"><rect width="20" height="20" fill="red"/></svg></svg>`
	meet, err := Render([]byte(strings.Replace(base, "MODE", "meet", 1)), Options{Width: 80, Height: 40})
	if err != nil { t.Fatalf("Render(none meet) error = %v", err) }
	slice, err := Render([]byte(strings.Replace(base, "MODE", "slice", 1)), Options{Width: 80, Height: 40})
	if err != nil { t.Fatalf("Render(none slice) error = %v", err) }
	if !bytes.Equal(meet.Pix, slice.Pix) {
		t.Fatal("preserveAspectRatio=none produced different pixels for meet and slice")
	}
}

func TestComputedPreserveAspectRatioRevertLayerUsesInitial(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><svg id="target" preserveAspectRatio="xMaxYMax" style="preserveAspectRatio: revert-layer"/></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	target := root.children[0]
	got, err := computedPreserveAspectRatio(target)
	if err != nil { t.Fatalf("computedPreserveAspectRatio() error = %v", err) }
	if got != "xMidYMid meet" {
		t.Fatalf("computedPreserveAspectRatio() = %q, want initial value", got)
	}
}

func TestInvalidNestedSVGPreserveAspectRatioUsesInitialGeometryAndRendering(t *testing.T) {
	for _, value := range []string{"xCenterYMid", "xMinYMin stretch", "defer"} {
		t.Run(value, func(t *testing.T) {
			markup := `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80"><svg id="nested" width="120" height="80" viewBox="0 0 100 100" preserveAspectRatio="` + value + `"><rect width="100" height="100" fill="red"/></svg></svg>`
			root, err := parseSVG(strings.NewReader(markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			got, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 120, 80, 16, 16, nil)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
			want := floatBounds{minX: 20, minY: 0, maxX: 100, maxY: 80, valid: true}
			if got != want { t.Fatalf("nested invalid-value bounds = %#v, want %#v", got, want) }
			img, err := Render([]byte(markup), Options{Width: 120, Height: 80})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			if px := img.RGBAAt(25, 40); px != (color.RGBA{R:255,A:255}) {
				t.Errorf("centered painted pixel = %#v, want opaque red", px)
			}
			if px := img.RGBAAt(5, 40); px != (color.RGBA{}) {
				t.Errorf("left gutter pixel = %#v, want transparent", px)
			}
		})
	}
}



func TestNestedSVGInvalidPreserveAspectRatioUsesInitialMappingBeforeOverflowClip(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="150" height="100"><svg x="10" y="5" width="120" height="80" viewBox="0 0 100 100" preserveAspectRatio="xCenterYMid meet" overflow="hidden"><rect x="-10" y="-10" width="120" height="120" fill="red"/></svg></svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	got, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 150, 100, 16, 16, nil)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
	}
	// Invalid preserveAspectRatio falls back to xMidYMid meet: scale 0.8,
	// with 20 user units of horizontal letterboxing. The child is mapped
	// first, then clipped to the physical nested viewport [10,130]×[5,85].
	want := floatBounds{minX: 22, minY: 5, maxX: 118, maxY: 85, valid: true}
	if got != want {
		t.Fatalf("invalid-value nested viewport bounds = %#v, want %#v", got, want)
	}

	img, err := Render([]byte(markup), Options{Width: 150, Height: 100})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, tc := range []struct {
		name string
		x, y int
		want color.RGBA
	}{
		{name: "inside clipped content", x: 23, y: 6, want: color.RGBA{R: 255, A: 255}},
		{name: "left letterbox remains transparent", x: 15, y: 6, want: color.RGBA{}},
		{name: "outside physical viewport remains transparent", x: 23, y: 4, want: color.RGBA{}},
		{name: "right side outside mapped content remains transparent", x: 125, y: 40, want: color.RGBA{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if px := img.RGBAAt(tc.x, tc.y); px != tc.want {
				t.Fatalf("pixel (%d,%d) = %#v, want %#v", tc.x, tc.y, px, tc.want)
			}
		})
	}
}


func TestCSSTransformCascadeMatchesGeometryAndRasterRendering(t *testing.T) {
	tests := []struct {
		name, stylesheet, attrs string
		wantX int
	}{
		{
			name: "stylesheet transform",
			stylesheet: "#shape { transform: translate(5px, 0); }",
			wantX: 5,
		},
		{
			name: "inline transform overrides normal stylesheet",
			stylesheet: "#shape { transform: translate(5px, 0); }",
			attrs: `style="transform: translate(8px, 0)"`,
			wantX: 8,
		},
		{
			name: "important stylesheet overrides normal inline",
			stylesheet: "#shape { transform: translate(5px, 0) !important; }",
			attrs: `style="transform: translate(8px, 0)"`,
			wantX: 5,
		},
		{
			name: "inline transform overrides presentation attribute",
			attrs: `transform="translate(5 0)" style="transform: translate(8px, 0)"`,
			wantX: 8,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			markup := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><style>%s</style><rect id="shape" width="2" height="2" fill="red" %s/></svg>`, tt.stylesheet, tt.attrs)
			root, err := parseSVG(strings.NewReader(markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			bounds, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 20, 10, 16, 16, nil)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
			wantBounds := floatBounds{minX: float64(tt.wantX), minY: 0, maxX: float64(tt.wantX+2), maxY: 2, valid: true}
			if bounds != wantBounds { t.Fatalf("geometry bounds = %#v, want %#v", bounds, wantBounds) }

			img, err := Render([]byte(markup), Options{Width: 20, Height: 10})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			if got := img.RGBAAt(tt.wantX, 0); got != (color.RGBA{R: 255, A: 255}) {
				t.Errorf("translated pixel = %#v, want opaque red", got)
			}
			if tt.wantX > 0 {
				if got := img.RGBAAt(0, 0); got != (color.RGBA{}) {
					t.Errorf("untransformed origin pixel = %#v, want transparent", got)
				}
			}
		})
	}
}


func TestCSSCascadeTransformIsSharedByLegacyGeometryAndClipPathRendering(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><style>#group { transform: translate(4px, 0); }</style><g id="group"><rect width="2" height="2"/></g></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	bounds, err := nodeGeometryBounds(root, nil, make(map[string]bool), nil)
	if err != nil { t.Fatalf("nodeGeometryBounds() error = %v", err) }
	want := floatBounds{minX: 4, minY: 0, maxX: 6, maxY: 2, valid: true}
	if bounds != want { t.Fatalf("legacy geometry bounds = %#v, want %#v", bounds, want) }
	markup := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><style>#clip { transform: translate(5px, 0); }</style><defs><clipPath id="clip"><rect width="5" height="10"/></clipPath></defs><rect width="10" height="10" fill="red" clip-path="url(#clip)"/></svg>`)
	img, err := Render(markup, Options{Width: 20, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, tc := range []struct{name string; x int; want color.RGBA}{
		{name: "inside CSS-transformed clip", x: 6, want: color.RGBA{R:255, A:255}},
		{name: "outside original clip position", x: 1, want: color.RGBA{}},
		{name: "outside translated clip", x: 11, want: color.RGBA{}},
	} { t.Run(tc.name, func(t *testing.T) { if got := img.RGBAAt(tc.x, 2); got != tc.want { t.Fatalf("pixel x=%d = %#v, want %#v", tc.x, got, tc.want) } }) }
}


func TestNodeTransformContextUsesUntransformedLocalReferenceBoxes(t *testing.T) {
	n:=&svgNode{name:"rect",attrs:map[string]string{"x":"10","y":"20","width":"30","height":"40","stroke":"black","stroke-width":"4","transform":"translate(100 200)"}}
	ctx,err:=nodeTransformContextForNode(n,nil,nil,200,200,16,16,nil,svgStyle{fontSize:16},floatBounds{},false)
	if err!=nil{t.Fatalf("nodeTransformContextForNode() error = %v",err)}
	wantFill:=floatBounds{minX:10,minY:20,maxX:40,maxY:60,valid:true}
	if ctx.localFillBox!=wantFill{t.Fatalf("fill box=%+v want %+v",ctx.localFillBox,wantFill)}
	if ctx.localStrokeBox.minX>=wantFill.minX||ctx.localStrokeBox.maxX<=wantFill.maxX{t.Fatalf("stroke box did not expand local geometry: %+v",ctx.localStrokeBox)}
	m,err:=resolveSVGTransform("rotate(90)","center","fill-box",ctx)
	if err!=nil{t.Fatalf("resolveSVGTransform() error = %v",err)}
	x,y:=m.point(25,40)
	if math.Abs(x-25)>1e-9||math.Abs(y-40)>1e-9{t.Fatalf("local pivot moved to (%g,%g)",x,y)}
}


func TestTransformOriginAndBoxMatchViewportGeometryAndRaster(t *testing.T) {
	tests := []struct {
		name, transformBox, origin, stroke string
		want floatBounds
	}{
		{
			name: "fill-box center",
			transformBox: "fill-box", origin: "50% 50%",
			want: floatBounds{minX: 15, minY: 5, maxX: 25, maxY: 25, valid: true},
		},
		{
			name: "stroke-box edge",
			transformBox: "stroke-box", origin: "0 0",
			stroke: `stroke="black" stroke-width="4"`,
			want: floatBounds{minX: -4, minY: 10, maxX: 6, maxY: 30, valid: true},
		},
		{
			name: "view-box center",
			transformBox: "view-box", origin: "50% 50%",
			want: floatBounds{minX: 50, minY: 0, maxX: 60, maxY: 20, valid: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			markup := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60"><rect x="10" y="10" width="20" height="10" fill="red" ` + tt.stroke + ` transform="rotate(90)" style="transform-origin: ` + tt.origin + `; transform-box: ` + tt.transformBox + `"/></svg>`
			root, err := parseSVG(strings.NewReader(markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			bounds, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 80, 60, 16, 16, nil)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
			if bounds != tt.want { t.Fatalf("geometry bounds = %#v, want %#v", bounds, tt.want) }

			img, err := Render([]byte(markup), Options{Width: 80, Height: 60})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			insideX := int(math.Floor((tt.want.minX + tt.want.maxX) / 2))
			insideY := int(math.Floor((tt.want.minY + tt.want.maxY) / 2))
			if got := img.RGBAAt(insideX, insideY); got != (color.RGBA{R: 255, A: 255}) {
				t.Errorf("transformed interior pixel (%d,%d) = %#v, want opaque red", insideX, insideY, got)
			}
			if got := img.RGBAAt(11, 10); got != (color.RGBA{}) {
				t.Errorf("original untransformed location pixel = %#v, want transparent", got)
			}
		})
	}
}


// L715: transform-origin on a referenced graphics element is resolved in the
// referenced element's own fill-box, identically for use-instance bounds and
// raster output, before the use x/y translation is applied.
func TestUseInstanceTransformOriginMatchesGeometryAndRaster(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="50">
		<defs>
			<rect id="rotated" x="10" y="10" width="20" height="10" fill="red"
				transform="rotate(90)" style="transform-origin: 50% 50%; transform-box: fill-box"/>
		</defs>
		<use href="#rotated" x="20" y="0"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	ids := make(map[string]*svgNode)
	var collect func(*svgNode)
	collect = func(n *svgNode) {
		if n == nil { return }
		if id := n.attrs["id"]; id != "" { ids[id] = n }
		for _, child := range n.children { collect(child) }
	}
	collect(root)
	bounds, err := nodeGeometryBoundsWithViewport(root, ids, make(map[string]bool), 80, 50, 16, 16, nil)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
	want := floatBounds{minX: 35, minY: 5, maxX: 45, maxY: 25, valid: true}
	if bounds != want { t.Fatalf("use instance bounds = %#v, want %#v", bounds, want) }

	img, err := Render([]byte(markup), Options{Width: 80, Height: 50})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.RGBAAt(40, 15); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("transformed use interior pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(30, 10); got != (color.RGBA{}) {
		t.Errorf("untransformed use location pixel = %#v, want transparent", got)
	}
}


// L715: clipPath transform-origin is resolved from the clipPath's own geometry,
// not from the clipped target's object bounds.
func TestClipPathTransformOriginUsesClipGeometry(t *testing.T) {
	markup := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<clipPath id="clip" style="transform: rotate(90deg); transform-origin: 50% 50%; transform-box: fill-box">
				<rect width="4" height="10"/>
			</clipPath>
		</defs>
		<rect width="10" height="10" fill="red" clip-path="url(#clip)"/>
	</svg>`)
	img, err := Render(markup, Options{Width: 12, Height: 12})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.RGBAAt(5, 5); got != (color.RGBA{R:255, A:255}) {
		t.Errorf("inside transformed clip pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(1, 1); got != (color.RGBA{}) {
		t.Errorf("outside transformed clip pixel = %#v, want transparent", got)
	}
}


// L715: the legacy geometry entry point must use the same reference-box
// resolver as viewport-aware traversal for transformed descendants.
func TestLegacyGeometryBoundsUsesTransformOriginContext(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60">
		<rect x="10" y="10" width="20" height="10" fill="red"
			transform="rotate(90)" style="transform-origin: 50% 50%; transform-box: fill-box"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	bounds, err := nodeGeometryBounds(root, nil, make(map[string]bool), nil)
	if err != nil { t.Fatalf("nodeGeometryBounds() error = %v", err) }
	want := floatBounds{minX:15,minY:5,maxX:25,maxY:25,valid:true}
	if bounds != want { t.Fatalf("legacy geometry bounds = %#v, want %#v", bounds, want) }
}


// L715: mask transforms use the mask element's own content bounds as the
// transform reference box before mask content is rasterized.
func TestMaskTransformOriginUsesMaskContentGeometry(t *testing.T) {
	markup := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<mask id="m" style="transform: rotate(90deg); transform-origin: 50% 50%; transform-box: fill-box">
				<rect width="4" height="10" fill="white"/>
			</mask>
		</defs>
		<rect width="10" height="10" fill="red" mask="url(#m)"/>
	</svg>`)
	img, err := Render(markup, Options{Width: 12, Height: 12})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.RGBAAt(5, 5); got != (color.RGBA{R:255, A:255}) {
		t.Errorf("inside transformed mask pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(1, 1); got != (color.RGBA{}) {
		t.Errorf("outside transformed mask pixel = %#v, want transparent", got)
	}
}


// L715: geometry-only traversal must scope a nested SVG's non-zero viewBox
// origin to its descendants and restore the caller's viewport afterward.
func TestNestedSVGGeometryViewportScopeRestoresNonZeroViewBoxOrigin(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" x="5" y="7" width="100" height="50" viewBox="10 20 100 50">
		<rect x="10" y="20" width="10" height="10" fill="red"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	budget := &temporarySurfaceBudget{
		viewportWidth: 80, viewportHeight: 60,
		viewportOriginX: 3, viewportOriginY: 4,
	}
	bounds, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool),
		80, 60, 16, 16, budget)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
	want := floatBounds{minX: 5, minY: 7, maxX: 15, maxY: 17, valid: true}
	if bounds != want { t.Fatalf("nested SVG geometry bounds = %#v, want %#v", bounds, want) }
	if budget.viewportWidth != 80 || budget.viewportHeight != 60 ||
		budget.viewportOriginX != 3 || budget.viewportOriginY != 4 {
		t.Fatalf("nested geometry viewport leaked: size=(%g,%g) origin=(%g,%g)",
			budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
}


// L715: descendants using transform-box:view-box must resolve the active
// nested SVG viewBox, including its non-zero origin, in both geometry and paint.
func TestNestedSVGDescendantTransformUsesActiveNonZeroViewBox(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
		<svg x="20" y="10" width="40" height="20" viewBox="10 20 20 10" preserveAspectRatio="none">
			<rect x="10" y="20" width="10" height="5" fill="red"
				transform="rotate(90)" style="transform-origin: 50% 50%; transform-box: view-box"/>
		</svg>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 100, 60, 16, 16, nil)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
	want := floatBounds{minX: 40, minY: 10, maxX: 50, maxY: 20, valid: true}
	if bounds != want { t.Fatalf("nested viewBox transformed bounds = %#v, want %#v", bounds, want) }

	img, err := Render([]byte(markup), Options{Width: 100, Height: 60})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.RGBAAt(45, 15); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("visible transformed pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(45, 5); got != (color.RGBA{}) {
		t.Errorf("pixel outside nested viewport = %#v, want transparent", got)
	}
}


// L715: use width/height override the viewport of a referenced svg element,
// not only symbol instances; geometry and raster output must agree.
func TestUseReferencedSVGViewportDimensionOverrides(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
		<defs>
			<svg id="tile" width="10" height="10" viewBox="0 0 10 10" preserveAspectRatio="none">
				<rect width="10" height="10" fill="red"/>
			</svg>
		</defs>
		<use href="#tile" x="10" y="10" width="40" height="20"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	ids := make(map[string]*svgNode)
	var collect func(*svgNode)
	collect = func(n *svgNode) {
		if n == nil { return }
		if id := n.attrs["id"]; id != "" { ids[id] = n }
		for _, child := range n.children { collect(child) }
	}
	collect(root)
	bounds, err := nodeGeometryBoundsWithViewport(root, ids, make(map[string]bool), 100, 60, 16, 16, nil)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
	want := floatBounds{minX: 10, minY: 10, maxX: 50, maxY: 30, valid: true}
	if bounds != want { t.Fatalf("referenced svg geometry bounds = %#v, want %#v", bounds, want) }

	img, err := Render([]byte(markup), Options{Width: 100, Height: 60})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, point := range [][2]int{{11, 11}, {30, 20}, {49, 29}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("overridden referenced svg pixel (%d,%d) = %#v, want opaque red", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{9, 10}, {50, 20}, {30, 30}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("outside overridden referenced svg pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L715: nested use instances resolve percentage x/y/width/height against the
// referenced SVG's active viewBox viewport, then map through the outer use.
func TestNestedUsePercentageViewportUsesReferencedSVGContext(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<symbol id="inner" viewBox="0 0 10 10">
				<rect width="10" height="10" fill="red"/>
			</symbol>
			<svg id="outer" width="20" height="20" viewBox="0 0 20 20" preserveAspectRatio="none">
				<use href="#inner" x="50%" y="50%" width="50%" height="50%"/>
			</svg>
		</defs>
		<use href="#outer" x="10" y="10" width="40" height="40"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	ids := make(map[string]*svgNode)
	var collect func(*svgNode)
	collect = func(n *svgNode) {
		if n == nil { return }
		if id := n.attrs["id"]; id != "" { ids[id] = n }
		for _, child := range n.children { collect(child) }
	}
	collect(root)
	bounds, err := nodeGeometryBoundsWithViewport(root, ids, make(map[string]bool), 100, 80, 16, 16, nil)
	if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
	want := floatBounds{minX: 30, minY: 30, maxX: 50, maxY: 50, valid: true}
	if bounds != want { t.Fatalf("nested use geometry bounds = %#v, want %#v", bounds, want) }

	img, err := Render([]byte(markup), Options{Width: 100, Height: 80})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, point := range [][2]int{{31, 31}, {40, 40}, {49, 49}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("nested use pixel (%d,%d) = %#v, want opaque red", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{29, 30}, {50, 40}, {40, 50}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("outside nested use pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L715: CSS-wide reset keywords restore overflow's initial visible value;
// referenced nested SVG instances must not clip their content at the viewport.
func TestUseReferencedSVGOverflowInitialAndUnsetRemainVisible(t *testing.T) {
	for _, tc := range []struct {
		name, overflow, rootOverflow, rootStyle, targetElement, targetStyle, useStyle, stylesheet string
		wantMaxX float64
		outsideViewportVisible bool
	}{
		{name: "default nested viewport clips", overflow: "", wantMaxX: 20},
		{name: "initial restores visible", overflow: "initial", wantMaxX: 24, outsideViewportVisible: true},
		{name: "unset restores visible", overflow: "unset", wantMaxX: 24, outsideViewportVisible: true},
		{name: "inherit uses visible parent", overflow: "inherit", rootOverflow: "visible", wantMaxX: 24, outsideViewportVisible: true},
		{name: "inherit uses hidden parent", overflow: "inherit", rootOverflow: "hidden", wantMaxX: 20},
		{name: "custom property resolves visible", overflow: "var(--nested-overflow)", rootStyle: "--nested-overflow: visible", wantMaxX: 24, outsideViewportVisible: true},
		{name: "custom property resolves hidden", overflow: "var(--nested-overflow)", rootStyle: "--nested-overflow: hidden", wantMaxX: 20},
		{name: "custom property fallback resolves visible", overflow: "var(--missing-overflow, visible)", wantMaxX: 24, outsideViewportVisible: true},
		{name: "unresolved custom property uses initial value", overflow: "var(--missing-overflow)", rootOverflow: "hidden", wantMaxX: 24, outsideViewportVisible: true},
		{name: "symbol default nested viewport clips", targetElement: "symbol", overflow: "", wantMaxX: 20},
		{name: "symbol visible overflow remains visible", targetElement: "symbol", overflow: "visible", wantMaxX: 24, outsideViewportVisible: true},
		{name: "inline revert-layer exposes layered visible overflow", targetStyle: "overflow: revert-layer", stylesheet: "@layer base { #tile { overflow: visible; } }", wantMaxX: 24, outsideViewportVisible: true},
		{name: "inline revert-layer rolls back unlayered stylesheet", targetStyle: "overflow: revert-layer", stylesheet: "#tile { overflow: visible; }", wantMaxX: 20},
		{name: "layered important beats inline important", targetStyle: "overflow: hidden !important", stylesheet: "@layer base { #tile { overflow: visible !important; } }", wantMaxX: 24, outsideViewportVisible: true},
		{name: "inline important beats unlayered stylesheet important", targetStyle: "overflow: visible !important", stylesheet: "#tile { overflow: hidden !important; }", wantMaxX: 24, outsideViewportVisible: true},
		{name: "layered custom property important beats inline important", overflow: "var(--nested-overflow)", targetStyle: "--nested-overflow: hidden !important", stylesheet: "@layer base { #tile { --nested-overflow: visible !important; } }", wantMaxX: 24, outsideViewportVisible: true},
		{name: "inline custom property important beats unlayered important", overflow: "var(--nested-overflow)", targetStyle: "--nested-overflow: visible !important", stylesheet: "#tile { --nested-overflow: hidden !important; }", wantMaxX: 24, outsideViewportVisible: true},
		{name: "custom property revert-layer rolls back unlayered layer", overflow: "var(--nested-overflow)", targetStyle: "--nested-overflow: revert-layer", stylesheet: "@layer base { #tile { --nested-overflow: visible; } } #tile { --nested-overflow: hidden; }", wantMaxX: 24, outsideViewportVisible: true},
		{name: "nested normal sublayer order uses later child", stylesheet: "@layer framework { @layer base { #tile { overflow: hidden; } } @layer theme { #tile { overflow: visible; } } }", wantMaxX: 24, outsideViewportVisible: true},
		{name: "nested important sublayer order is reversed", stylesheet: "@layer framework { @layer base { #tile { overflow: visible !important; } } @layer theme { #tile { overflow: hidden !important; } } }", wantMaxX: 24, outsideViewportVisible: true},
		{name: "layer order statement precedes block encounter order", stylesheet: "@layer first, second; @layer second { #tile { overflow: hidden; } } @layer first { #tile { overflow: visible; } }", wantMaxX: 20},
		{name: "important layer order statement reverses precedence", stylesheet: "@layer first, second; @layer second { #tile { overflow: hidden !important; } } @layer first { #tile { overflow: visible !important; } }", wantMaxX: 24, outsideViewportVisible: true},
		{name: "named layer order is shared across style elements", stylesheet: "@layer first { #tile { overflow: hidden; } } </style><style>@layer second { #tile { overflow: hidden; } }</style><style>@layer first { #tile { overflow: visible; } }", wantMaxX: 20},
		{name: "later anonymous layer wins normal cascade", stylesheet: "@layer { #tile { overflow: hidden; } } @layer { #tile { overflow: visible; } }", wantMaxX: 24, outsideViewportVisible: true},
		{name: "earlier anonymous layer wins important cascade", stylesheet: "@layer { #tile { overflow: visible !important; } } @layer { #tile { overflow: hidden !important; } }", wantMaxX: 24, outsideViewportVisible: true},
		{name: "anonymous sublayers keep independent nested order", stylesheet: "@layer framework { @layer { #tile { overflow: hidden; } } @layer { #tile { overflow: visible; } } }", wantMaxX: 24, outsideViewportVisible: true},
		{name: "inline revert-layer reveals anonymous layer winner", targetStyle: "overflow: revert-layer", stylesheet: "@layer { #tile { overflow: visible; } } @layer { #tile { overflow: hidden; } }", wantMaxX: 20},
		{name: "nested revert-layer falls back to sibling sublayer", stylesheet: "@layer framework { @layer base { #tile { overflow: hidden; } } @layer theme { #tile { overflow: revert-layer; } } }", wantMaxX: 20},
		{name: "nested important revert-layer falls back to later important sublayer", stylesheet: "@layer framework { @layer base { #tile { overflow: revert-layer !important; } } @layer theme { #tile { overflow: hidden !important; } } }", wantMaxX: 20},
		{name: "use inherits custom property from use host", overflow: "var(--nested-overflow)", useStyle: "--nested-overflow: visible", wantMaxX: 24, outsideViewportVisible: true},
		{name: "referenced viewport overrides inherited use custom property", overflow: "var(--nested-overflow)", targetStyle: "--nested-overflow: hidden", useStyle: "--nested-overflow: visible", wantMaxX: 20},
		{name: "use custom property inherits through fallback chain", overflow: "var(--missing-overflow, var(--nested-overflow))", useStyle: "--nested-overflow: visible", wantMaxX: 24, outsideViewportVisible: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			overflowAttr := ""
			if tc.overflow != "" { overflowAttr = ` overflow="` + tc.overflow + `"` }
			rootOverflowAttr := ""
			if tc.rootOverflow != "" { rootOverflowAttr = ` overflow="` + tc.rootOverflow + `"` }
			rootStyleAttr := ""
			if tc.rootStyle != "" { rootStyleAttr = ` style="` + tc.rootStyle + `"` }
			targetStyleAttr := ""
			if tc.targetStyle != "" { targetStyleAttr = ` style="` + tc.targetStyle + `"` }
			useStyleAttr := ""
			if tc.useStyle != "" { useStyleAttr = ` style="` + tc.useStyle + `"` }
			styleElement := ""
			if tc.stylesheet != "" { styleElement = `<style>` + tc.stylesheet + `</style>` }
			targetElement := tc.targetElement
			if targetElement == "" { targetElement = "svg" }
			markup := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20"` + rootOverflowAttr + rootStyleAttr + `>` + styleElement + `
				<defs>
					<` + targetElement + ` id="tile" width="10" height="10" viewBox="0 0 10 10"` + overflowAttr + targetStyleAttr + `>
						<rect x="8" y="0" width="6" height="10" fill="red"/>
					</` + targetElement + `>
				</defs>
				<use href="#tile" x="10" y="0" width="10" height="10"` + useStyleAttr + `/>
			</svg>`
			root, err := parseSVG(strings.NewReader(markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			ids := make(map[string]*svgNode)
			var collect func(*svgNode)
			collect = func(n *svgNode) {
				if n == nil { return }
				if id := n.attrs["id"]; id != "" { ids[id] = n }
				for _, child := range n.children { collect(child) }
			}
			collect(root)
			bounds, err := nodeGeometryBoundsWithViewport(root, ids, make(map[string]bool), 40, 20, 16, 16, nil)
			if err != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err) }
			if !bounds.valid || bounds.minX != 18 || bounds.maxX != tc.wantMaxX || bounds.minY != 0 || bounds.maxY != 10 {
				t.Fatalf("referenced SVG geometry bounds = %#v, want x=[18,%v] y=[0,10]", bounds, tc.wantMaxX)
			}

			img, err := Render([]byte(markup), Options{Width: 40, Height: 20})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			if got := img.RGBAAt(19, 5); got != (color.RGBA{R: 255, A: 255}) {
				t.Errorf("inside viewport pixel = %#v, want opaque red", got)
			}
			gotOutside := img.RGBAAt(22, 5)
			if tc.outsideViewportVisible {
				if gotOutside != (color.RGBA{R: 255, A: 255}) { t.Errorf("overflow-visible pixel = %#v, want opaque red", gotOutside) }
			} else if gotOutside != (color.RGBA{}) {
				t.Errorf("default clipped pixel = %#v, want transparent", gotOutside)
			}
		})
	}
}


// L715: SVG's default transform-origin is the viewport origin (0,0) in the
// active viewBox coordinate system, not the element's fill-box origin or the
// document's absolute user-space origin. A non-zero viewBox origin makes the
// distinction observable in both geometry and raster output.
func TestNestedSVGDefaultTransformOriginUsesViewBoxOrigin(t *testing.T) {
	for _, tc := range []struct {
		name, style string
		want floatBounds
		pixelX, pixelY int
	}{
		{
			name: "SVG user-agent default uses viewBox origin",
			want: floatBounds{minX: 0, minY: 10, maxX: 10, maxY: 20, valid: true},
			pixelX: 5, pixelY: 15,
		},
		{
			name: "CSS initial uses center origin",
			style: "transform-origin: initial",
			want: floatBounds{minX: 90, minY: 0, maxX: 100, maxY: 10, valid: true},
			pixelX: 95, pixelY: 5,
		},
		{
			name: "CSS unset uses center origin",
			style: "transform-origin: unset",
			want: floatBounds{minX: 90, minY: 0, maxX: 100, maxY: 10, valid: true},
			pixelX: 95, pixelY: 5,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			style := ""
			if tc.style != "" {
				style = ` style="` + tc.style + `"`
			}
			markup := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
				<svg x="0" y="0" width="100" height="80" viewBox="10 20 100 80" preserveAspectRatio="none">
					<rect x="20" y="10" width="10" height="10" fill="red" transform="rotate(90)"` + style + `/>
				</svg>
			</svg>`
			root, err := parseSVG(strings.NewReader(markup))
			if err != nil {
				t.Fatalf("parseSVG() error = %v", err)
			}
			bounds, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 100, 80, 16, 16, nil)
			if err != nil {
				t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
			}
			if bounds != tc.want {
				t.Fatalf("viewBox-origin transform bounds = %#v, want %#v", bounds, tc.want)
			}

			img, err := Render([]byte(markup), Options{Width: 100, Height: 80})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if got := img.RGBAAt(tc.pixelX, tc.pixelY); got != (color.RGBA{R: 255, A: 255}) {
				t.Errorf("transformed pixel = %#v, want opaque red", got)
			}
			if got := img.RGBAAt(25, 15); got != (color.RGBA{}) {
				t.Errorf("untransformed pixel = %#v, want transparent", got)
			}
		})
	}
}


// L716: stroke-box resolves to fill-box when the element uses
// vector-effect: non-scaling-stroke. The value is per-element and uses the
// computed vector-effect, including presentation attributes and inheritance.
func TestComputedSVGTransformBoxAccountsForNonScalingStroke(t *testing.T) {
	for _, tc := range []struct {
		name, transformBox, vectorEffect string
		parent svgStyle
		want string
	}{
		{name: "stroke box with non-scaling stroke attribute", transformBox: "stroke-box", vectorEffect: "non-scaling-stroke", want: "fill-box"},
		{name: "border box with non-scaling stroke CSS", transformBox: "border-box", vectorEffect: "non-scaling-stroke", want: "fill-box"},
		{name: "stroke box with scaling stroke", transformBox: "stroke-box", vectorEffect: "none", want: "stroke-box"},
		{name: "stroke box without vector effect", transformBox: "stroke-box", want: "stroke-box"},
		{name: "CSS vector effect overrides presentation attribute", transformBox: "stroke-box", vectorEffect: "non-scaling-stroke", want: "stroke-box"},
		{name: "inherited non-scaling stroke", transformBox: "stroke-box", vectorEffect: "inherit", parent: svgStyle{nonScalingStroke: true}, want: "fill-box"},
		{name: "initial transform box remains view box", transformBox: "initial", vectorEffect: "non-scaling-stroke", want: "view-box"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{"transform-box": tc.transformBox}
			if tc.vectorEffect != "" {
				if tc.name == "CSS vector effect overrides presentation attribute" {
					attrs["vector-effect"] = "non-scaling-stroke"
					attrs["style"] = "vector-effect: none"
				} else {
					attrs["vector-effect"] = tc.vectorEffect
				}
			}
			n := &svgNode{name: "rect", attrs: attrs}
			if got := computedSVGTransformBox(n, 0, tc.parent); got != tc.want {
				t.Fatalf("computedSVGTransformBox() = %q, want %q", got, tc.want)
			}
		})
	}
}

// L716: with non-scaling-stroke, stroke-box and fill-box must select the same
// transform reference geometry. Assert both geometry traversal and raster
// output, keeping the regression beside the existing transform-box cases.
func TestNonScalingStrokeUsesFillBoxForStrokeBoxTransform(t *testing.T) {
	render := func(transformBox string) (floatBounds, *image.RGBA, error) {
		markup := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50">
			<rect x="10" y="10" width="20" height="10" fill="red"
				stroke="black" stroke-width="4" transform="rotate(90)"
				style="transform-origin: 0 0; transform-box: ` + transformBox + `; vector-effect: non-scaling-stroke"/>
		</svg>`
		root, err := parseSVG(strings.NewReader(markup))
		if err != nil { return floatBounds{}, nil, err }
		bounds, err := nodeGeometryBoundsWithViewport(root, nil, make(map[string]bool), 50, 50, 16, 16, nil)
		if err != nil { return floatBounds{}, nil, err }
		img, err := Render([]byte(markup), Options{Width: 50, Height: 50})
		if err != nil { return floatBounds{}, nil, err }
		rgba, ok := img.(*image.RGBA)
		if !ok { return floatBounds{}, nil, fmt.Errorf("Render() returned %T, want *image.RGBA", img) }
		return bounds, rgba, nil
	}
	fillBounds, fillImage, err := render("fill-box")
	if err != nil { t.Fatalf("fill-box render: %v", err) }
	strokeBounds, strokeImage, err := render("stroke-box")
	if err != nil { t.Fatalf("stroke-box render: %v", err) }
	if strokeBounds != fillBounds {
		t.Fatalf("non-scaling stroke-box geometry = %#v, fill-box geometry = %#v", strokeBounds, fillBounds)
	}
	for y := 0; y < 50; y++ {
		for x := 0; x < 50; x++ {
			if got, want := strokeImage.RGBAAt(x, y), fillImage.RGBAAt(x, y); got != want {
				t.Fatalf("non-scaling stroke-box pixel (%d,%d) = %#v, fill-box pixel = %#v", x, y, got, want)
			}
		}
	}
}


// L717: SVG 2 defines transform on an svg element as an outer transform,
// equivalent to placing a parent around the viewport. The transform must
// therefore precede the viewBox mapping in the resulting coordinate chain.
func TestSVGElementTransformIsOutsideViewBoxMapping(t *testing.T) {
	for _, tc := range []struct {
		name, markup string
	}{
		{
			name: "outermost svg",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80"
				viewBox="10 20 50 40" preserveAspectRatio="none" transform="translate(10 0)">
				<rect x="10" y="20" width="5" height="5" fill="red"/>
			</svg>`,
		},
		{
			name: "nested svg",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
				<svg x="0" y="0" width="100" height="80" viewBox="10 20 50 40"
					preserveAspectRatio="none" transform="translate(10 0)">
					<rect x="10" y="20" width="5" height="5" fill="red"/>
				</svg>
			</svg>`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img, err := Render([]byte(tc.markup), Options{Width: 100, Height: 80})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			if got := img.RGBAAt(15, 5); got != (color.RGBA{R: 255, A: 255}) {
				t.Errorf("pixel after outer SVG transform = %#v, want opaque red", got)
			}
			if got := img.RGBAAt(25, 5); got != (color.RGBA{}) {
				t.Errorf("pixel at viewBox-first transform location = %#v, want transparent", got)
			}
		})
	}
}


// L718: raster-level parity for use-instantiated SVG and symbol viewports.
// Geometry-only tests can miss a mismatch in the actual nested viewport
// transform or its clipping, so exercise the same non-zero viewBox origin
// through both kinds of referenced viewport and all preserveAspectRatio modes.
func TestUseReferencedViewportRasterMappingParity(t *testing.T) {
	tests := []struct {
		name, target, preserveAspectRatio string
		redPixels, clearPixels [][2]int
	}{
		{
			name: "referenced svg meet",
			target: "svg",
			preserveAspectRatio: "xMidYMid meet",
			redPixels: [][2]int{{21, 11}, {39, 29}},
			clearPixels: [][2]int{{11, 11}, {41, 11}, {21, 9}},
		},
		{
			name: "referenced symbol meet",
			target: "symbol",
			preserveAspectRatio: "xMidYMid meet",
			redPixels: [][2]int{{21, 11}, {39, 29}},
			clearPixels: [][2]int{{11, 11}, {41, 11}, {21, 9}},
		},
		{
			name: "referenced svg none",
			target: "svg",
			preserveAspectRatio: "none",
			redPixels: [][2]int{{11, 11}, {49, 29}},
			clearPixels: [][2]int{{9, 11}, {50, 11}, {11, 30}},
		},
		{
			name: "referenced symbol none",
			target: "symbol",
			preserveAspectRatio: "none",
			redPixels: [][2]int{{11, 11}, {49, 29}},
			clearPixels: [][2]int{{9, 11}, {50, 11}, {11, 30}},
		},
		{
			name: "referenced svg slice",
			target: "svg",
			preserveAspectRatio: "xMidYMid slice",
			redPixels: [][2]int{{11, 11}, {49, 29}},
			clearPixels: [][2]int{{9, 11}, {50, 11}, {11, 30}},
		},
		{
			name: "referenced symbol slice",
			target: "symbol",
			preserveAspectRatio: "xMidYMid slice",
			redPixels: [][2]int{{11, 11}, {49, 29}},
			clearPixels: [][2]int{{9, 11}, {50, 11}, {11, 30}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
				<defs><%s id="target" viewBox="10 20 10 10" preserveAspectRatio="%s">
					<rect x="10" y="20" width="10" height="10" fill="red"/>
				</%s></defs>
				<use href="#target" x="10" y="10" width="40" height="20"/>
			</svg>`, tc.target, tc.preserveAspectRatio, tc.target)
			img, err := Render([]byte(src), Options{Width: 100, Height: 80})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for _, point := range tc.redPixels {
				if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{R: 255, A: 255}) {
					t.Errorf("pixel (%d,%d) = %#v, want opaque red", point[0], point[1], got)
				}
			}
			for _, point := range tc.clearPixels {
				if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
					t.Errorf("pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
				}
			}
		})
	}
}


// L719: clipPath transform is evaluated in the clipPath's declared
// coordinate system after the target's objectBoundingBox mapping.
func TestClipPathObjectBoundingBoxTransformRasterMapping(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<clipPath id="clip" clipPathUnits="objectBoundingBox" transform="translate(0.25 0)">
				<rect x="0" y="0" width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="20" y="20" width="40" height="20" fill="red" clip-path="url(#clip)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{31, 25}, {49, 35}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("clipped pixel (%d,%d) = %#v, want opaque red", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{25, 25}, {55, 25}, {31, 19}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("outside clip pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L719: mask region and mask content can use different coordinate systems.
// The region is expressed in the active user space, while the white mask
// content is positioned relative to the target's object bounding box.
func TestMaskUserSpaceRegionWithObjectBoundingBoxContent(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="objectBoundingBox"
				x="20" y="20" width="40" height="20" mask-type="alpha">
				<rect x="0.25" y="0" width="0.5" height="1" fill="white"/>
			</mask>
		</defs>
		<rect x="20" y="20" width="40" height="20" fill="red" mask="url(#m)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{31, 25}, {49, 35}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("masked pixel (%d,%d) = %#v, want opaque red", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{25, 25}, {55, 25}, {31, 19}, {31, 41}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("outside mask content/region pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L720: the inverse mixed-unit combination keeps the mask region in
// objectBoundingBox coordinates while its content remains in user space.
func TestMaskObjectBoundingBoxRegionWithUserSpaceContent(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<mask id="m" maskUnits="objectBoundingBox" maskContentUnits="userSpaceOnUse"
				x="0.25" y="0" width="0.5" height="1" mask-type="alpha">
				<rect x="20" y="20" width="40" height="20" fill="white"/>
			</mask>
		</defs>
		<rect x="20" y="20" width="40" height="20" fill="red" mask="url(#m)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{31, 25}, {49, 35}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("masked pixel (%d,%d) = %#v, want opaque red", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{25, 25}, {55, 25}, {31, 19}, {31, 41}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("outside mask region/content pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

// L720: clipPath and mask are both applied to one target. Their independent
// coordinate mappings must intersect rather than widen either effect.
func TestClipPathAndMaskCoordinateSystemsIntersect(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<clipPath id="c" clipPathUnits="userSpaceOnUse">
				<rect x="20" y="20" width="30" height="20"/>
			</clipPath>
			<mask id="m" maskUnits="objectBoundingBox" maskContentUnits="userSpaceOnUse"
				x="0.25" y="0" width="0.5" height="1" mask-type="alpha">
				<rect x="20" y="20" width="40" height="20" fill="white"/>
			</mask>
		</defs>
		<rect x="20" y="20" width="40" height="20" fill="red"
			clip-path="url(#c)" mask="url(#m)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{31, 25}, {45, 35}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("intersection pixel (%d,%d) = %#v, want opaque red", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{25, 25}, {55, 25}, {31, 19}, {31, 41}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("outside clip/mask intersection pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L721: a transform on the mask maps its content independently of the mask
// region. The target transform is composed outside that mask-content mapping.
func TestMaskTransformMapsContentWithinTransformedTargetRegion(t *testing.T) {
	tests := []struct {
		name, targetTransform string
		visible, transparent [][2]int
	}{
		{
			name: "mask transform only",
			visible: [][2]int{{12, 10}},
			transparent: [][2]int{{7, 10}, {22, 10}},
		},
		{
			name: "target and mask transforms",
			targetTransform: "translate(10 0)",
			visible: [][2]int{{22, 10}},
			transparent: [][2]int{{17, 10}, {32, 10}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			targetTransform := ""
			if tt.targetTransform != "" {
				targetTransform = ` transform="` + tt.targetTransform + `"`
			}
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="25">
				<defs>
					<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
						x="5" y="5" width="20" height="10" mask-type="alpha"
						transform="translate(5 0)">
						<rect x="5" y="5" width="10" height="10" fill="white"/>
					</mask>
				</defs>
				<rect x="5" y="5" width="20" height="10" fill="red"` + targetTransform + ` mask="url(#m)"/>
			</svg>`
			img, err := Render([]byte(src), Options{Width: 50, Height: 25})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for _, point := range tt.visible {
				if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{R: 255, A: 255}) {
					t.Errorf("visible mask pixel (%d,%d) = %#v, want opaque red", point[0], point[1], got)
				}
			}
			for _, point := range tt.transparent {
				if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
					t.Errorf("outside transformed mask content/region pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
				}
			}
		})
	}
}

// L721: clip geometry may itself carry a clip-path. The final coverage is the
// intersection of the outer and inner clipping paths; recursive cycles fail closed.
func TestNestedClipPathReferencesIntersectAndRejectCycles(t *testing.T) {
	t.Run("nested references intersect", func(t *testing.T) {
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40">
			<defs>
				<clipPath id="inner" clipPathUnits="userSpaceOnUse">
					<rect x="10" y="10" width="10" height="10"/>
				</clipPath>
				<clipPath id="outer" clipPathUnits="userSpaceOnUse">
					<rect x="5" y="5" width="20" height="20" clip-path="url(#inner)"/>
				</clipPath>
			</defs>
			<rect width="40" height="40" fill="red" clip-path="url(#outer)"/>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 40, Height: 40})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		if got := img.RGBAAt(15, 15); got != (color.RGBA{R: 255, A: 255}) {
			t.Fatalf("nested clip intersection pixel = %#v, want opaque red", got)
		}
		for _, point := range [][2]int{{7, 7}, {22, 22}, {30, 15}} {
			if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
				t.Errorf("outside nested clip pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
			}
		}
	})

	t.Run("cyclic reference fails closed", func(t *testing.T) {
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
			<defs>
				<clipPath id="cycle" clipPathUnits="userSpaceOnUse">
					<rect width="20" height="20" clip-path="url(#cycle)"/>
				</clipPath>
			</defs>
			<rect width="20" height="20" fill="red" clip-path="url(#cycle)"/>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 20, Height: 20})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		if got := img.RGBAAt(10, 10); got != (color.RGBA{}) {
			t.Fatalf("cyclic clip reference pixel = %#v, want transparent", got)
		}
	})
}


// L722: clipPath object-bounding-box mapping must remain in target-local space
// when the target has a composed affine transform.
func TestObjectBoundingBoxClipPathComposesTargetTranslationAndScale(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="60" height="30">
		<defs><clipPath id="first-half" clipPathUnits="objectBoundingBox"><rect width="0.5" height="1"/></clipPath></defs>
		<rect x="10" y="5" width="20" height="10" fill="red"
			transform="translate(5 3) scale(1.5 1)" clip-path="url(#first-half)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 60, Height: 30})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(25, 12); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("inside transformed object-bounding-box clip = %#v, want opaque red", got)
	}
	for _, point := range [][2]int{{17, 12}, {42, 12}, {25, 20}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("outside transformed object-bounding-box clip at (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

// A nested clipPath's own transform participates in the inner clip before
// intersecting it with the outer clip geometry.
func TestNestedClipPathTransformComposesBeforeIntersection(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30">
		<defs>
			<clipPath id="inner" clipPathUnits="userSpaceOnUse" transform="translate(5 0)">
				<rect x="10" y="5" width="10" height="10"/>
			</clipPath>
			<clipPath id="outer" clipPathUnits="userSpaceOnUse">
				<rect x="5" y="5" width="20" height="10" clip-path="url(#inner)"/>
			</clipPath>
		</defs>
		<rect width="40" height="30" fill="blue" clip-path="url(#outer)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 40, Height: 30})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(17, 10); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("nested transformed clip intersection = %#v, want opaque blue", got)
	}
	for _, point := range [][2]int{{12, 10}, {27, 10}, {17, 20}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("outside nested transformed clip at (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L722: transformed mask regions must remain quadrilaterals rather than
// expanding to their axis-aligned raster bounds under rotation or shear.
func TestMaskRegionDoesNotWidenUnderRotatedOrShearedTarget(t *testing.T) {
	tests := []struct {
		name, transform string
		visible, transparent [][2]int
	}{
		{
			name: "rotated target",
			transform: "rotate(30 15 10)",
			visible: [][2]int{{17, 11}},
			transparent: [][2]int{{8, 11}, {25, 11}},
		},
		{
			name: "sheared target",
			transform: "skewX(30)",
			visible: [][2]int{{23, 10}},
			transparent: [][2]int{{7, 10}, {35, 10}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="60" height="35">
				<defs>
					<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
						x="5" y="5" width="20" height="10" mask-type="alpha"
						transform="translate(5 0)">
						<rect x="5" y="5" width="10" height="10" fill="white"/>
					</mask>
				</defs>
				<rect x="5" y="5" width="20" height="10" fill="red" transform="` + tt.transform + `" mask="url(#m)"/>
			</svg>`
			img, err := Render([]byte(src), Options{Width: 60, Height: 35})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for _, point := range tt.visible {
				if got := img.RGBAAt(point[0], point[1]); got.R != 255 || got.A < 240 {
					t.Errorf("visible transformed mask pixel (%d,%d) = %#v, want nearly opaque red", point[0], point[1], got)
				}
			}
			for _, point := range tt.transparent {
				if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
					t.Errorf("outside transformed mask region/content at (%d,%d) = %#v, want transparent", point[0], point[1], got)
				}
			}
		})
	}
}


// L723: mask region units and mask content units are independent coordinate
// systems; exercise both mixed-unit directions on the same target bounds.
func TestMaskUnitsAndContentUnitsUseIndependentCoordinateSystems(t *testing.T) {
	tests := []struct {
		name, maskUnits, contentUnits, region, content string
	}{
		{
			name: "user-space region with object-bounding-box content",
			maskUnits: "userSpaceOnUse",
			contentUnits: "objectBoundingBox",
			region: `x="10" y="5" width="20" height="10"`,
			content: `<rect x="0" y="0" width="0.5" height="1" fill="white"/>`,
		},
		{
			name: "object-bounding-box region with user-space content",
			maskUnits: "objectBoundingBox",
			contentUnits: "userSpaceOnUse",
			region: `x="0" y="0" width="1" height="1"`,
			content: `<rect x="10" y="5" width="10" height="10" fill="white"/>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
				<defs>
					<mask id="m" mask-type="alpha" maskUnits="` + tt.maskUnits + `"
						maskContentUnits="` + tt.contentUnits + `" ` + tt.region + `>` + tt.content + `</mask>
				</defs>
				<rect x="10" y="5" width="20" height="10" fill="red" mask="url(#m)"/>
			</svg>`
			img, err := Render([]byte(src), Options{Width: 40, Height: 20})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if got := img.RGBAAt(15, 10); got != (color.RGBA{R: 255, A: 255}) {
				t.Errorf("inside mixed-unit mask = %#v, want opaque red", got)
			}
			if got := img.RGBAAt(25, 10); got != (color.RGBA{}) {
				t.Errorf("outside mixed-unit mask content = %#v, want transparent", got)
			}
		})
	}
}


// L724: temporary mask surfaces must be released when mask descendants fail.
// Exercise renderNodeContent with a deliberately unsupported descendant and
// inspect the render-scoped pixel budget after the deferred cleanup runs.
func TestMaskTemporarySurfacesReleasedWhenDescendantRenderingFails(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 20, 20))
	budget := &temporarySurfaceBudget{viewportWidth: 20, viewportHeight: 20}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "2", "y": "2", "width": "12", "height": "12",
			"fill": "red", "mask": "url(#broken-mask)",
		},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"maskUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "20", "height": "20",
			"mask-type": "alpha",
		},
		children: []*svgNode{{name: "foreignObject"}},
	}
	err := renderNodeContent(dst, target, svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
	}, identity(), nil, nil, map[string]*svgNode{"broken-mask": mask},
		make(map[string]bool), make(map[string]bool), budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("renderNodeContent() error = %v, want %v", err, ErrUnsupportedElement)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary surface pixel budget leaked after mask descendant failure: usedPixels=%d, want 0", budget.usedPixels)
	}
}


// L725: nested mask references must unwind their shared reference stack when
// a later mask descendant fails. The self-reference is rejected while active;
// the following unsupported child then exercises the outer deferred unwind.
func TestNestedMaskReferenceStackUnwindsAfterDescendantFailure(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 20, 20))
	budget := &temporarySurfaceBudget{viewportWidth: 20, viewportHeight: 20}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "2", "y": "2", "width": "12", "height": "12",
		"fill": "red", "mask": "url(#m)",
	}}
	mask := &svgNode{name: "mask", attrs: map[string]string{
		"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
		"width": "20", "height": "20", "mask-type": "alpha",
	}, children: []*svgNode{
		{name: "rect", attrs: map[string]string{
			"x": "0", "y": "0", "width": "20", "height": "20",
			"fill": "white", "mask": "url(#m)",
		}},
		{name: "foreignObject"},
	}}
	err := renderNodeContent(dst, target, svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
	}, identity(), nil, nil, map[string]*svgNode{"m": mask},
		make(map[string]bool), make(map[string]bool), budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("renderNodeContent() error = %v, want %v", err, ErrUnsupportedElement)
	}
	if len(budget.maskStack) != 0 {
		t.Fatalf("mask reference stack leaked after descendant failure: %#v", budget.maskStack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary surface budget leaked after nested mask failure: usedPixels=%d, want 0", budget.usedPixels)
	}
}


// L763: a nested SVG that fails after entering its viewport scope must restore
// the caller's viewport dimensions and origin before sibling traversal resumes.
func TestNestedSVGViewportScopeRestoresAfterTransformFailure(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 120, viewportHeight: 80,
		viewportOriginX: 7, viewportOriginY: 9,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 120, 80))
	bad := &svgNode{
		name: "svg",
		attrs: map[string]string{
			"width": "30", "height": "20",
			"viewBox": "2 3 15 10",
			"transform": "translate(1 2",
		},
	}
	err := renderNodeContent(dst, bad, svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
	}, identity(), nil, nil, nil, make(map[string]bool), make(map[string]bool), budget)
	if !errors.Is(err, ErrUnsupportedTransform) {
		t.Fatalf("renderNodeContent() error = %v, want %v", err, ErrUnsupportedTransform)
	}
	if budget.viewportWidth != 120 || budget.viewportHeight != 80 ||
		budget.viewportOriginX != 7 || budget.viewportOriginY != 9 {
		t.Fatalf("viewport scope leaked after nested SVG transform failure: got (%g, %g) origin (%g, %g), want (120, 80) origin (7, 9)",
			budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
}


// L764: after a failed nested SVG, the next sibling must render with the
// caller's viewport basis, exactly as it does with a fresh render budget.
func TestNestedSVGViewportSiblingMatchesFreshBudgetAfterFailure(t *testing.T) {
	renderSibling := func(failFirst bool) *image.RGBA {
		budget := &temporarySurfaceBudget{
			viewportWidth: 120, viewportHeight: 80,
			viewportOriginX: 7, viewportOriginY: 9,
		}
		dst := image.NewRGBA(image.Rect(0, 0, 120, 80))
		style := svgStyle{
			fill: color.Black, currentColor: color.Black, visibility: "visible",
			strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
			lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
		}
		if failFirst {
			bad := &svgNode{name: "svg", attrs: map[string]string{
				"width": "30", "height": "20", "viewBox": "2 3 15 10",
				"transform": "translate(1 2",
			}}
			err := renderNodeContent(dst, bad, style, identity(), nil, nil, nil,
				make(map[string]bool), make(map[string]bool), budget)
			if !errors.Is(err, ErrUnsupportedTransform) {
				t.Fatalf("failed sibling render error = %v, want %v", err, ErrUnsupportedTransform)
			}
		}

		rect := &svgNode{name: "rect", attrs: map[string]string{
			"width": "100%", "height": "100%", "fill": "red",
		}}
		sibling := &svgNode{name: "svg", attrs: map[string]string{
			"width": "30", "height": "20", "viewBox": "0 0 10 10",
		}, children: []*svgNode{rect}}
		rect.parent = sibling
		if err := renderNodeContent(dst, sibling, style, identity(), nil, nil, nil,
			make(map[string]bool), make(map[string]bool), budget); err != nil {
			t.Fatalf("render valid sibling after failure=%t: %v", failFirst, err)
		}
		return dst
	}

	afterFailure := renderSibling(true)
	freshBudget := renderSibling(false)
	if !bytes.Equal(afterFailure.Pix, freshBudget.Pix) {
		t.Fatal("valid nested SVG sibling differs after a failed viewport scope from fresh-budget rendering")
	}
}


// L765: malformed viewBox parsing happens before a nested viewport scope is
// entered, so it must leave the caller's dimensions and origin untouched.
func TestNestedSVGMalformedViewBoxLeavesViewportUnchanged(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 96, viewportHeight: 64,
		viewportOriginX: -3, viewportOriginY: 5,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 96, 64))
	bad := &svgNode{name: "svg", attrs: map[string]string{
		"width": "24", "height": "16", "viewBox": "0 0 10",
	}}
	err := renderNodeContent(dst, bad, svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
	}, identity(), nil, nil, nil, make(map[string]bool), make(map[string]bool), budget)
	if err == nil {
		t.Fatal("renderNodeContent() error = nil, want malformed viewBox error")
	}
	if budget.viewportWidth != 96 || budget.viewportHeight != 64 ||
		budget.viewportOriginX != -3 || budget.viewportOriginY != 5 {
		t.Fatalf("malformed viewBox changed caller viewport: got (%g, %g) origin (%g, %g), want (96, 64) origin (-3, 5)",
			budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
}


// L766: a zero-extent nested viewBox disables only that SVG viewport; the
// following sibling must still render in the enclosing viewport.
func TestZeroExtentNestedSVGViewBoxDoesNotAffectFollowingSibling(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<svg x="0" y="0" width="10" height="10" viewBox="0 0 0 10">
			<rect width="10" height="10" fill="red"/>
		</svg>
		<svg x="10" y="0" width="10" height="10" viewBox="0 0 10 10">
			<rect width="10" height="10" fill="blue"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 10})
	if err != nil {
		t.Fatalf("Render(zero-extent nested viewBox followed by sibling): %v", err)
	}
	if got := img.RGBAAt(5, 5); got != (color.RGBA{}) {
		t.Fatalf("zero-extent viewBox pixel = %#v, want transparent", got)
	}
	if got := img.RGBAAt(15, 5); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("following sibling pixel = %#v, want opaque blue", got)
	}
}


// L767: a negative viewBox extent invalidates the viewBox rather than
// disabling the nested SVG. Its descendants therefore use the physical
// nested viewport coordinate system, just as when viewBox is omitted.
func TestNegativeExtentNestedSVGViewBoxUsesViewportCoordinates(t *testing.T) {
	for _, viewBox := range []string{"0 0 -10 10", "0 0 10 -10"} {
		t.Run(viewBox, func(t *testing.T) {
			render := func(attribute string) *image.RGBA {
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
					<svg x="10" y="0" width="20" height="20" ` + attribute + `>
						<rect width="100%" height="100%" fill="red"/>
					</svg>
				</svg>`)
				img, err := Render(src, Options{Width: 40, Height: 20})
				if err != nil {
					t.Fatalf("Render(viewBox=%q): %v", attribute, err)
				}
				return img
			}
			got := render(`viewBox="` + viewBox + `"`)
			want := render("")
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatalf("negative-extent viewBox %q differs from rendering with no viewBox", viewBox)
			}
			if pixel := got.RGBAAt(20, 10); pixel != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("nested viewport center pixel = %#v, want opaque red", pixel)
			}
		})
	}
}


// L768: percentage dimensions at three nested SVG levels use the immediate
// parent's user-space viewport, including non-zero viewBox origins. Returning
// from the deepest viewport must restore the middle and outer percentage bases
// before later siblings are rendered.
func TestThreeLevelNestedSVGViewBoxPercentageScopesRestoreForSiblings(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80">
		<svg x="10" y="10" width="80" height="60"
			viewBox="10 20 40 30" preserveAspectRatio="none">
			<svg x="50%" y="50%" width="50%" height="50%"
				viewBox="100 200 20 15" preserveAspectRatio="none">
				<svg x="110" y="207.5" width="50%" height="100%"
					viewBox="300 400 10 15" preserveAspectRatio="none">
					<rect x="300" y="400" width="100%" height="100%" fill="red"/>
				</svg>
			</svg>
			<rect x="10" y="20" width="25%" height="25%" fill="blue"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 120, Height: 80})
	if err != nil {
		t.Fatalf("Render(three-level nested SVG percentage scopes): %v", err)
	}

	// Deepest child: 10x15 user units in the third viewBox maps to
	// 10x15 units in the middle viewport, then 2x into root pixels.
	if got := img.RGBAAt(55, 50); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("deep nested viewport pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(69, 74); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("deep nested viewport far-edge pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(70, 50); got != (color.RGBA{}) {
		t.Errorf("pixel beyond deepest viewport = %#v, want transparent", got)
	}

	// This sibling is resolved in the outer nested SVG's 40x30 viewBox,
	// not the deepest 10x15 viewBox or middle 20x15 viewBox.
	if got := img.RGBAAt(15, 15); got != (color.RGBA{B: 255, A: 255}) {
		t.Errorf("outer-scope sibling pixel = %#v, want opaque blue", got)
	}
	if got := img.RGBAAt(30, 15); got != (color.RGBA{}) {
		t.Errorf("pixel beyond outer-scope sibling = %#v, want transparent", got)
	}
}


// L769: leaving the deepest nested SVG restores the middle viewBox basis for
// its following sibling; leaving the middle SVG then restores the outer basis
// for the outer sibling. Compare each sibling against an isolated render so a
// leaked descendant viewport cannot accidentally satisfy a local pixel check.
func TestNestedSVGViewportScopesRestoreAtMiddleAndOuterSiblingBoundaries(t *testing.T) {
	render := func(includeDeep, includeMiddle bool) *image.RGBA {
		middleChild := ""
		if includeDeep {
			middleChild = `<svg x="110" y="207.5" width="50%" height="100%"
				viewBox="300 400 10 15" preserveAspectRatio="none">
				<rect x="300" y="400" width="100%" height="100%" fill="red"/>
			</svg>`
		}
		middleSibling := `<rect x="100" y="200" width="25%" height="25%" fill="green"/>`
		middle := ""
		if includeMiddle {
			middle = `<svg x="30" y="12.5" width="20" height="15"
				viewBox="100 200 20 15" preserveAspectRatio="none">` +
				middleChild + middleSibling + `</svg>`
		}
		outerSibling := `<rect x="10" y="5" width="25%" height="25%" fill="blue"/>`
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80">
			<svg x="10" y="10" width="80" height="60"
				viewBox="10 5 40 30" preserveAspectRatio="none">` +
			middle + outerSibling + `</svg>
		</svg>`)
		img, err := Render(src, Options{Width: 120, Height: 80})
		if err != nil {
			t.Fatalf("Render(includeDeep=%t, includeMiddle=%t): %v", includeDeep, includeMiddle, err)
		}
		return img
	}

	combined := render(true, true)
	withoutDeep := render(false, true)
	withoutMiddle := render(false, false)

	// The green middle-level sibling occupies root pixels [50,60) x [25,32.5).
	for _, point := range [][2]int{{52, 27}, {58, 31}} {
		got, want := combined.RGBAAt(point[0], point[1]), withoutDeep.RGBAAt(point[0], point[1])
		if got != want || got != (color.RGBA{G: 255, A: 255}) {
			t.Errorf("middle sibling at (%d,%d): combined=%#v isolated=%#v; want matching opaque green", point[0], point[1], got, want)
		}
	}

	// The blue outer-level sibling occupies root pixels [10,30) x [10,25).
	for _, point := range [][2]int{{12, 12}, {28, 23}} {
		got, want := combined.RGBAAt(point[0], point[1]), withoutMiddle.RGBAAt(point[0], point[1])
		if got != want || got != (color.RGBA{B: 255, A: 255}) {
			t.Errorf("outer sibling at (%d,%d): combined=%#v isolated=%#v; want matching opaque blue", point[0], point[1], got, want)
		}
	}

	// Deepest red viewport should not overwrite either sibling's region.
	for _, point := range [][2]int{{52, 27}, {12, 12}} {
		if got := combined.RGBAAt(point[0], point[1]); got.R == 255 {
			t.Errorf("deep descendant leaked into sibling point (%d,%d): %#v", point[0], point[1], got)
		}
	}
}


// L770: a root-defined userSpaceOnUse gradient is sampled through a <use>
// instance in a nested SVG viewport, then again by a root-level sibling.
// Compare each region with an isolated render so a nested viewport cannot
// leak its percentage basis into the following root-level instance.
func TestNestedSVGUseGradientPercentageViewportScopeAndSiblingRestoration(t *testing.T) {
	const defs = `<defs>
		<linearGradient id="viewportGradient" gradientUnits="userSpaceOnUse"
			x1="0%" y1="0%" x2="100%" y2="0%">
			<stop offset="0" stop-color="red"/>
			<stop offset="1" stop-color="blue"/>
		</linearGradient>
		<rect id="gradientShape" x="0" y="0" width="40" height="20"
			fill="url(#viewportGradient)"/>
	</defs>`

	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">` +
		defs + `
		<svg x="10" y="10" width="80" height="40" viewBox="0 0 40 20">
			<use href="#gradientShape"/>
		</svg>
		<use href="#gradientShape" x="110" y="10"/>
	</svg>`
	nestedReferenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="0 0 40 20">` +
		defs + `<use href="#gradientShape"/></svg>`
	rootReferenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">` +
		defs + `<use href="#gradientShape" x="110" y="10"/></svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(combined) error = %v", err)
	}
	nestedReference, err := Render([]byte(nestedReferenceSVG), Options{Width: 80, Height: 40})
	if err != nil {
		t.Fatalf("Render(nested reference) error = %v", err)
	}
	rootReference, err := Render([]byte(rootReferenceSVG), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(root reference) error = %v", err)
	}

	// The nested <use> region is scaled 2x by its 40x20 viewBox. Its
	// gradient percentages must resolve in that nested viewport, not 200x100.
	for _, point := range [][2]int{{0, 0}, {20, 10}, {79, 39}} {
		combinedPoint := [2]int{point[0] + 10, point[1] + 10}
		got := combined.RGBAAt(combinedPoint[0], combinedPoint[1])
		want := nestedReference.RGBAAt(point[0], point[1])
		if got != want {
			t.Errorf("nested use/gradient pixel (%d,%d): combined=%#v isolated=%#v",
				combinedPoint[0], combinedPoint[1], got, want)
		}
	}

	// The root-level sibling follows the nested SVG. It must use the restored
	// root viewport percentage basis, exactly as it does without the nested
	// branch in the document.
	for _, point := range [][2]int{{110, 10}, {130, 20}, {149, 29}} {
		got := combined.RGBAAt(point[0], point[1])
		want := rootReference.RGBAAt(point[0], point[1])
		if got != want {
			t.Errorf("root sibling use/gradient pixel (%d,%d): combined=%#v isolated=%#v",
				point[0], point[1], got, want)
		}
	}

	nestedStart := color.NRGBAModel.Convert(combined.At(11, 30)).(color.NRGBA)
	nestedEnd := color.NRGBAModel.Convert(combined.At(88, 30)).(color.NRGBA)
	if nestedStart.R <= nestedStart.B || nestedEnd.B <= nestedEnd.R {
		t.Errorf("nested gradient endpoints = %#v -> %#v, want red-to-blue progression",
			nestedStart, nestedEnd)
	}
}

// L771: a symbol instantiated in a nested SVG contains another SVG viewport.
// A root-defined percentage Gradient is consumed through a nested <use> chain;
// a later root-level symbol instance must not inherit the descendant viewport.
func TestNestedSVGSymbolUseGradientViewportScopesRestoreForSibling(t *testing.T) {
	const defs = `<defs>
		<linearGradient id="scopeGradient" gradientUnits="userSpaceOnUse"
			x1="0%" y1="0%" x2="100%" y2="0%">
			<stop offset="0" stop-color="red"/>
			<stop offset="1" stop-color="blue"/>
		</linearGradient>
		<rect id="scopeShape" width="20" height="10" fill="url(#scopeGradient)"/>
		<symbol id="viewportSymbol" viewBox="0 0 40 20">
			<svg x="0" y="0" width="40" height="20" viewBox="0 0 20 10"
				preserveAspectRatio="none">
				<use href="#scopeShape"/>
			</svg>
		</symbol>
	</defs>`

	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">` +
		defs + `
		<svg x="10" y="10" width="80" height="40" viewBox="0 0 40 20">
			<use href="#viewportSymbol" width="40" height="20"/>
		</svg>
		<use href="#viewportSymbol" x="110" y="10" width="40" height="20"/>
	</svg>`
	nestedReferenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="0 0 40 20">` +
		defs + `<use href="#viewportSymbol" width="40" height="20"/></svg>`
	rootReferenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">` +
		defs + `<use href="#viewportSymbol" x="110" y="10" width="40" height="20"/></svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(combined) error = %v", err)
	}
	nestedReference, err := Render([]byte(nestedReferenceSVG), Options{Width: 80, Height: 40})
	if err != nil {
		t.Fatalf("Render(nested reference) error = %v", err)
	}
	rootReference, err := Render([]byte(rootReferenceSVG), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(root reference) error = %v", err)
	}

	for _, point := range [][2]int{{1, 1}, {20, 10}, {78, 38}} {
		got := combined.RGBAAt(point[0]+10, point[1]+10)
		want := nestedReference.RGBAAt(point[0], point[1])
		if got != want {
			t.Errorf("nested symbol viewport pixel (%d,%d): combined=%#v isolated=%#v",
				point[0]+10, point[1]+10, got, want)
		}
	}
	for _, point := range [][2]int{{111, 11}, {130, 20}, {148, 28}} {
		got := combined.RGBAAt(point[0], point[1])
		want := rootReference.RGBAAt(point[0], point[1])
		if got != want {
			t.Errorf("root sibling symbol pixel (%d,%d): combined=%#v isolated=%#v",
				point[0], point[1], got, want)
		}
	}

	nestedStart := color.NRGBAModel.Convert(combined.At(11, 30)).(color.NRGBA)
	nestedEnd := color.NRGBAModel.Convert(combined.At(88, 30)).(color.NRGBA)
	if nestedStart.R <= nestedStart.B || nestedEnd.B <= nestedEnd.R {
		t.Errorf("nested symbol gradient endpoints = %#v -> %#v, want red-to-blue progression",
			nestedStart, nestedEnd)
	}
}


// L787: computed stylesheet overflow clips both a nested SVG viewport and a
// referenced SVG instance. The later sibling must remain in the restored
// parent coordinate scope and must not be affected by either clip.
func TestNestedUseViewportStylesheetOverflowClipsAndRestoresSibling(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="70">
		<style>
			.viewport-clip { overflow: hidden; }
			#clip-reference { overflow: hidden; }
		</style>
		<defs>
			<svg id="clip-reference" viewBox="100 200 80 40">
				<rect x="80" y="180" width="120" height="80" fill="red"/>
			</svg>
		</defs>
		<svg x="10" y="10" width="40" height="20"
			viewBox="100 200 80 40" class="viewport-clip"
			preserveAspectRatio="none">
			<use href="#clip-reference" x="80" y="180" width="120" height="80"/>
		</svg>
		<rect x="60" y="10" width="20" height="20" fill="blue"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 120, Height: 70})
	if err != nil {
		t.Fatalf("Render(stylesheet overflow viewport clips): %v", err)
	}

	for _, point := range [][2]int{{11, 11}, {48, 28}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("inside nested/reference clip at (%d,%d) = %#v, want opaque red", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{9, 15}, {50, 15}, {55, 15}, {85, 15}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("outside nested viewport clip at (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{61, 11}, {78, 28}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{B: 255, A: 255}) {
			t.Errorf("following sibling at (%d,%d) = %#v, want opaque blue after viewport restoration", point[0], point[1], got)
		}
	}
}


// L788: CSS custom properties are substituted in nested SVG x/y/width/height
// XML geometry attributes and in stylesheet-computed overflow. A cyclic or
// unresolved custom property invalidates the winning value at computed-value
// time, using the nested viewport's auto/zero and overflow initial behavior.
func TestNestedSVGViewportCustomPropertiesResolveDimensionsAndOverflow(t *testing.T) {
	variableSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="70"
		style="--viewport-x:10px; --viewport-y:10px; --viewport-width:40px; --viewport-height:20px; --viewport-overflow:hidden">
		<style>.variable-viewport { overflow:var(--viewport-overflow); }</style>
		<svg x="var(--viewport-x)" y="var(--viewport-y)"
			width="var(--viewport-width)" height="var(--viewport-height)"
			viewBox="0 0 40 20" class="variable-viewport">
			<rect x="-10" y="-5" width="60" height="30" fill="red"/>
		</svg>
		<rect x="60" y="10" width="20" height="20" fill="blue"/>
	</svg>`
	explicitSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="70">
		<svg x="10" y="10" width="40" height="20"
			viewBox="0 0 40 20" overflow="hidden">
			<rect x="-10" y="-5" width="60" height="30" fill="red"/>
		</svg>
		<rect x="60" y="10" width="20" height="20" fill="blue"/>
	</svg>`

	got, err := Render([]byte(variableSVG), Options{Width: 120, Height: 70})
	if err != nil {
		t.Fatalf("Render(custom-property nested viewport): %v", err)
	}
	want, err := Render([]byte(explicitSVG), Options{Width: 120, Height: 70})
	if err != nil {
		t.Fatalf("Render(explicit nested viewport): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("custom properties in nested SVG geometry attributes or computed overflow differ from explicit values")
	}
}

func TestNestedSVGViewportInvalidCustomPropertyUsesInitialValues(t *testing.T) {
	invalidSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="50"
		style="--broken:var(--missing)">
		<style>.invalid-viewport { overflow:var(--broken); }</style>
		<svg x="var(--broken)" y="0" width="var(--broken)" height="10"
			class="invalid-viewport">
			<rect x="-5" y="0" width="110" height="10" fill="red"/>
		</svg>
	</svg>`
	explicitSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="50">
		<svg x="0" y="0" width="100%" height="10" overflow="visible">
			<rect x="-5" y="0" width="110" height="10" fill="red"/>
		</svg>
	</svg>`

	got, err := Render([]byte(invalidSVG), Options{Width: 100, Height: 50})
	if err != nil {
		t.Fatalf("Render(invalid custom-property nested viewport): %v", err)
	}
	want, err := Render([]byte(explicitSVG), Options{Width: 100, Height: 50})
	if err != nil {
		t.Fatalf("Render(explicit initial-value nested viewport): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("invalid-at-computed-value custom properties did not use nested SVG initial geometry and overflow behavior")
	}
}


// L789: nested viewport dimensions accept percentage custom-property values,
// inherited tokens, local overrides, and recursively evaluated var() fallbacks.
// A cyclic variable with a valid fallback must recover at computed-value time.
func TestNestedSVGViewportCustomPropertyPercentagesOverridesAndFallbacks(t *testing.T) {
	variableSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100"
		style="--shared-x:10%; --shared-width:50%; --shared-height:50%; --cycle-a:var(--cycle-b); --cycle-b:var(--cycle-a)">
		<svg x="var(--missing-x, var(--shared-x, 5%))" y="0"
			width="var(--shared-width)" height="var(--shared-height)" viewBox="0 0 100 100"
			preserveAspectRatio="none">
			<rect width="100" height="100" fill="red"/>
		</svg>
		<svg x="110" y="0" width="var(--shared-width)" height="var(--shared-height)"
			style="--shared-width:25%; --shared-height:40%" viewBox="0 0 100 100"
			preserveAspectRatio="none">
			<rect width="100" height="100" fill="blue"/>
		</svg>
		<svg x="var(--cycle-a, var(--shared-x, 5%))" y="60"
			width="var(--missing-width, var(--shared-width, 25%))" height="30"
			viewBox="0 0 100 30" preserveAspectRatio="none">
			<rect width="100" height="30" fill="green"/>
		</svg>
	</svg>`
	explicitSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<svg x="20" y="0" width="100" height="50" viewBox="0 0 100 100"
			preserveAspectRatio="none">
			<rect width="100" height="100" fill="red"/>
		</svg>
		<svg x="110" y="0" width="50" height="40" viewBox="0 0 100 100"
			preserveAspectRatio="none">
			<rect width="100" height="100" fill="blue"/>
		</svg>
		<svg x="20" y="60" width="100" height="30" viewBox="0 0 100 30"
			preserveAspectRatio="none">
			<rect width="100" height="30" fill="green"/>
		</svg>
	</svg>`

	got, err := Render([]byte(variableSVG), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(custom-property percentage viewports): %v", err)
	}
	want, err := Render([]byte(explicitSVG), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(explicit percentage viewport references): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("inherited/local percentage custom properties or nested/cyclic var() fallbacks differ from explicit viewport geometry")
	}
}


// L791: a successfully substituted custom-property token can still be invalid
// for nested SVG width/height. Such values use the SVG auto sizing behavior,
// unlike unresolved var() references, and must match explicit auto dimensions.
func TestNestedSVGViewportPropertyInvalidCustomPropertyTokensUseAuto(t *testing.T) {
	variableSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="70"
		style="--bad-width:10px 20px; --bad-height:calc(2px); --valid-x:10px">
		<svg x="var(--valid-x)" y="0" width="var(--bad-width)" height="var(--bad-height)"
			viewBox="0 0 120 70" preserveAspectRatio="none">
			<rect width="120" height="70" fill="red"/>
		</svg>
	</svg>`
	explicitSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="70">
		<svg x="10" y="0" width="100%" height="100%"
			viewBox="0 0 120 70" preserveAspectRatio="none">
			<rect width="120" height="70" fill="red"/>
		</svg>
	</svg>`

	got, err := Render([]byte(variableSVG), Options{Width: 120, Height: 70})
	if err != nil {
		t.Fatalf("Render(property-invalid substituted dimensions): %v", err)
	}
	want, err := Render([]byte(explicitSVG), Options{Width: 120, Height: 70})
	if err != nil {
		t.Fatalf("Render(explicit auto dimensions): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("successfully substituted but property-invalid nested SVG dimensions did not use auto sizing")
	}
}


// L791: inherited and locally overridden custom-property overflow values
// preserve nested viewport clipping under composed affine transforms and do
// not leak their clip state into a following sibling.
func TestNestedSVGCustomPropertyOverflowClipsUnderAffineTransformAndRestoresSibling(t *testing.T) {
	variableSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="140" height="90"
		style="--viewport-overflow:hidden">
		<style>
			.variable-clip { overflow:var(--viewport-overflow); }
			.local-visible { --viewport-overflow:visible; }
		</style>
		<g transform="translate(12 4) rotate(8 65 40) scale(1.1 0.9)">
			<svg x="10" y="10" width="40" height="30" viewBox="0 0 40 30"
				class="variable-clip" preserveAspectRatio="none">
				<rect x="-12" y="-8" width="64" height="46" fill="red"/>
			</svg>
			<svg x="65" y="10" width="40" height="30" viewBox="0 0 40 30"
				class="variable-clip local-visible" preserveAspectRatio="none">
				<rect x="-12" y="-8" width="64" height="46" fill="green"/>
			</svg>
			<rect x="115" y="10" width="18" height="18" fill="blue"/>
		</g>
	</svg>`
	explicitSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="140" height="90">
		<g transform="translate(12 4) rotate(8 65 40) scale(1.1 0.9)">
			<svg x="10" y="10" width="40" height="30" viewBox="0 0 40 30"
				overflow="hidden" preserveAspectRatio="none">
				<rect x="-12" y="-8" width="64" height="46" fill="red"/>
			</svg>
			<svg x="65" y="10" width="40" height="30" viewBox="0 0 40 30"
				overflow="visible" preserveAspectRatio="none">
				<rect x="-12" y="-8" width="64" height="46" fill="green"/>
			</svg>
			<rect x="115" y="10" width="18" height="18" fill="blue"/>
		</g>
	</svg>`

	got, err := Render([]byte(variableSVG), Options{Width: 140, Height: 90})
	if err != nil {
		t.Fatalf("Render(custom-property overflow under affine transform): %v", err)
	}
	want, err := Render([]byte(explicitSVG), Options{Width: 140, Height: 90})
	if err != nil {
		t.Fatalf("Render(explicit overflow under affine transform): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("inherited/local custom-property overflow clipping under affine transforms differs from explicit overflow values")
	}
}


// L793: invalid overflow values and CSS-wide keywords use their computed
// initial/inherited behavior after custom-property substitution.
func TestNestedSVGCustomPropertyOverflowInvalidAndCSSWideKeywords(t *testing.T) {
	variableSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="130" height="55">
		<style>
			.invalid-overflow { overflow:var(--invalid-overflow); }
			.initial-overflow { overflow:initial; }
			.inherited-overflow { overflow:inherit; }
		</style>
		<g overflow="hidden" style="--invalid-overflow:sideways">
			<svg class="invalid-overflow" x="5" y="10" width="25" height="25"
				viewBox="0 0 25 25" preserveAspectRatio="none">
				<rect width="40" height="40" fill="red"/>
			</svg>
			<svg class="initial-overflow" x="45" y="10" width="25" height="25"
				viewBox="0 0 25 25" preserveAspectRatio="none">
				<rect width="40" height="40" fill="green"/>
			</svg>
			<svg class="inherited-overflow" x="85" y="10" width="25" height="25"
				viewBox="0 0 25 25" preserveAspectRatio="none">
				<rect width="40" height="40" fill="blue"/>
			</svg>
		</g>
	</svg>`
	explicitSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="130" height="55">
		<g overflow="hidden">
			<svg x="5" y="10" width="25" height="25" viewBox="0 0 25 25"
				overflow="visible" preserveAspectRatio="none">
				<rect width="40" height="40" fill="red"/>
			</svg>
			<svg x="45" y="10" width="25" height="25" viewBox="0 0 25 25"
				overflow="visible" preserveAspectRatio="none">
				<rect width="40" height="40" fill="green"/>
			</svg>
			<svg x="85" y="10" width="25" height="25" viewBox="0 0 25 25"
				overflow="hidden" preserveAspectRatio="none">
				<rect width="40" height="40" fill="blue"/>
			</svg>
		</g>
	</svg>`

	got, err := Render([]byte(variableSVG), Options{Width: 130, Height: 55})
	if err != nil {
		t.Fatalf("Render(custom-property invalid/CSS-wide overflow): %v", err)
	}
	want, err := Render([]byte(explicitSVG), Options{Width: 130, Height: 55})
	if err != nil {
		t.Fatalf("Render(explicit invalid/CSS-wide overflow references): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("invalid custom-property overflow, initial, or inherited overflow differs from explicit computed values")
	}
	for _, sample := range []struct {
		point [2]int
		color color.RGBA
	}{
		{[2]int{32, 20}, color.RGBA{R: 255, A: 255}},
		{[2]int{72, 20}, color.RGBA{G: 128, A: 255}},
		{[2]int{112, 20}, color.RGBA{}},
	} {
		gotPixel := got.RGBAAt(sample.point[0], sample.point[1])
		if gotPixel != sample.color {
			t.Errorf("pixel %v = %#v, want %#v", sample.point, gotPixel, sample.color)
		}
	}
}


// L794: custom properties in nested SVG XML geometry attributes preserve
// absolute CSS lengths and unitless user units through viewport mapping.
func TestNestedSVGViewportXMLGeometryCustomPropertiesAbsoluteAndUnitlessLengths(t *testing.T) {
	variableSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="160" height="100"
		style="--nested-x:0.25in; --nested-y:6pt; --nested-width:2.54cm; --nested-height:48">
		<svg x="var(--nested-x)" y="var(--nested-y)"
			width="var(--nested-width)" height="var(--nested-height)"
			viewBox="0 0 96 48" preserveAspectRatio="none" overflow="hidden">
			<rect x="-1" y="-1" width="98" height="50" fill="red"/>
		</svg>
	</svg>`
	explicitSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="160" height="100">
		<svg x="24" y="8" width="96" height="48"
			viewBox="0 0 96 48" preserveAspectRatio="none" overflow="hidden">
			<rect x="-1" y="-1" width="98" height="50" fill="red"/>
		</svg>
	</svg>`

	got, err := Render([]byte(variableSVG), Options{Width: 160, Height: 100})
	if err != nil {
		t.Fatalf("Render(custom-property absolute/unitless nested SVG lengths): %v", err)
	}
	want, err := Render([]byte(explicitSVG), Options{Width: 160, Height: 100})
	if err != nil {
		t.Fatalf("Render(explicit nested SVG lengths): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("custom-property absolute and unitless nested SVG XML lengths differ from their explicit user-unit equivalents")
	}
	for _, point := range [][2]int{{24, 8}, {119, 55}} {
		if pixel := got.RGBAAt(point[0], point[1]); pixel != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("nested viewport interior pixel %v = %#v, want opaque red", point, pixel)
		}
	}
	for _, point := range [][2]int{{23, 20}, {120, 20}, {30, 7}, {30, 56}} {
		if pixel := got.RGBAAt(point[0], point[1]); pixel.A != 0 {
			t.Errorf("nested viewport exterior pixel %v = %#v, want transparent", point, pixel)
		}
	}
}

// L794: fractional nested SVG viewport edges are clipped using pixel-center
// coverage after var() substitution, without rounding the viewport rectangle.
func TestNestedSVGViewportCustomPropertyFractionalOverflowEdges(t *testing.T) {
	variableSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="30"
		style="--clip-x:10.25px; --clip-y:5.5px; --clip-width:20.5px; --clip-height:12.25px">
		<svg x="var(--clip-x)" y="var(--clip-y)"
			width="var(--clip-width)" height="var(--clip-height)"
			viewBox="0 0 20.5 12.25" preserveAspectRatio="none" overflow="hidden">
			<rect x="-2" y="-2" width="24.5" height="16.25" fill="green"/>
		</svg>
	</svg>`
	explicitSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="30">
		<svg x="10.25" y="5.5" width="20.5" height="12.25"
			viewBox="0 0 20.5 12.25" preserveAspectRatio="none" overflow="hidden">
			<rect x="-2" y="-2" width="24.5" height="16.25" fill="green"/>
		</svg>
	</svg>`

	got, err := Render([]byte(variableSVG), Options{Width: 50, Height: 30})
	if err != nil {
		t.Fatalf("Render(fractional custom-property viewport edges): %v", err)
	}
	want, err := Render([]byte(explicitSVG), Options{Width: 50, Height: 30})
	if err != nil {
		t.Fatalf("Render(explicit fractional viewport edges): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("fractional custom-property viewport clipping differs from explicit fractional geometry")
	}
	for _, point := range [][2]int{{10, 6}, {30, 6}, {10, 17}, {30, 17}} {
		if pixel := got.RGBAAt(point[0], point[1]); pixel.G < 250 || pixel.A != 255 {
			t.Errorf("inside fractional viewport pixel %v = %#v, want opaque green", point, pixel)
		}
	}
	for _, point := range [][2]int{{9, 6}, {31, 6}, {10, 5}, {10, 18}} {
		if pixel := got.RGBAAt(point[0], point[1]); pixel.A != 0 {
			t.Errorf("outside fractional viewport pixel %v = %#v, want transparent", point, pixel)
		}
	}
}


// L796: verify the complete SVG 2 CSS geometry-property host matrix against
// the normative applies-to list, including SVG namespace rejection.
func TestSVGGeometryCSSPropertyCompleteHostMatrix(t *testing.T) {
	const svgNS = "http://www.w3.org/2000/svg"
	tests := []struct {
		property, element string
		root, want bool
	}{
		{"cx", "circle", false, true}, {"cx", "ellipse", false, true},
		{"cy", "circle", false, true}, {"cy", "ellipse", false, true},
		{"r", "circle", false, true},
		{"rx", "rect", false, true}, {"rx", "ellipse", false, true},
		{"ry", "rect", false, true}, {"ry", "ellipse", false, true},
		{"x", "svg", true, true}, {"x", "svg", false, true},
		{"x", "rect", false, true}, {"x", "image", false, true}, {"x", "foreignObject", false, true},
		{"y", "svg", true, true}, {"y", "svg", false, true},
		{"y", "rect", false, true}, {"y", "image", false, true}, {"y", "foreignObject", false, true},
		{"width", "svg", true, true}, {"height", "svg", true, true},
		{"width", "rect", false, true}, {"height", "rect", false, true},
		{"width", "image", false, true}, {"height", "image", false, true},
		{"width", "foreignObject", false, true}, {"height", "foreignObject", false, true},
		{"cx", "rect", false, false}, {"r", "ellipse", false, false},
		{"rx", "circle", false, false}, {"ry", "line", false, false},
		{"x", "g", false, false}, {"x", "use", false, false}, {"y", "use", false, false}, {"x", "symbol", false, false},
		{"y", "symbol", false, false},
		{"width", "svg", false, false}, {"height", "svg", false, false},
		{"width", "use", false, false}, {"height", "use", false, false},
		{"width", "symbol", false, false}, {"height", "symbol", false, false},
		{"width", "g", false, false},
	}
	for _, tc := range tests {
		t.Run(tc.property+"/"+tc.element, func(t *testing.T) {
			n := &svgNode{name: tc.element, namespaceURI: svgNS, attrs: map[string]string{}}
			if tc.element == "svg" && !tc.root {
				n.parent = &svgNode{name: "g", namespaceURI: svgNS}
			}
			if got := svgGeometryCSSPropertyApplies(n, tc.property); got != tc.want {
				t.Fatalf("CSS %s applicability on %s (root=%v) = %v, want %v",
					tc.property, tc.element, tc.root, got, tc.want)
			}
		})
	}

	foreignNamespace := &svgNode{name: "rect", namespaceURI: "urn:example:foreign", attrs: map[string]string{
		"style": "x:12px;width:30px",
	}}
	for _, property := range []string{"x", "width"} {
		if svgGeometryCSSPropertyApplies(foreignNamespace, property) {
			t.Errorf("CSS %s must not apply to a non-SVG namespace element", property)
		}
		if got := svgGeometryProperty(foreignNamespace, property); got != "" {
			t.Errorf("foreign-namespace %s = %q, want ignored", property, got)
		}
	}
}


// L797: image dimensions and min/max constraints accept custom-property
// percentages, with each constraint resolved against its corresponding axis.
func TestImageCustomPropertyPercentagesApplyAxisSpecificMinMax(t *testing.T) {
	dataURI := embeddedPNG(t)
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<image href="` + dataURI + `" style="
			--image-x:10%; --image-y:20%;
			--image-width:50%; --image-height:25%;
			--image-min-width:60%; --image-max-height:20%;
			x:var(--image-x); y:var(--image-y);
			width:var(--image-width); height:var(--image-height);
			min-width:var(--image-min-width); max-height:var(--image-max-height)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG(): %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 200, 100, 16, 16)
	if err != nil { t.Fatalf("image bounds: %v", err) }
	want := floatBounds{minX:20, minY:20, maxX:140, maxY:40, valid:true}
	if bounds != want {
		t.Fatalf("image custom-property percentage bounds = %#v, want %#v", bounds, want)
	}
}

// L797: foreignObject width/height and min/max constraints use horizontal
// and vertical viewport references after var() substitution.
func TestForeignObjectCustomPropertyPercentagesApplyAxisSpecificMinMax(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<foreignObject style="
			--x:10%; --y:20%; --w:50%; --h:25%;
			--min-w:60%; --max-h:10%;
			x:var(--x); y:var(--y); width:var(--w); height:var(--h);
			min-width:var(--min-w); max-height:var(--max-h)"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG(): %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 200, 100, 16, 16)
	if err != nil { t.Fatalf("foreignObject bounds: %v", err) }
	want := floatBounds{minX:20, minY:20, maxX:140, maxY:30, valid:true}
	if bounds != want {
		t.Fatalf("foreignObject custom-property percentage bounds = %#v, want %#v", bounds, want)
	}
}

// L797: an explicit zero-sized foreignObject remains non-rendering when its
// matching minimum constraint is zero; no content-based shrink wrapping occurs.
func TestForeignObjectZeroDimensionsRemainEmptyWithZeroMinimums(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
		<foreignObject x="10" y="5" width="0" height="0"
			style="min-width:0; min-height:0">
			<div xmlns="http://www.w3.org/1999/xhtml">content</div>
		</foreignObject>
	</svg>`
	root, err := parseSVG(strings.NewReader(markup))
	if err != nil { t.Fatalf("parseSVG(): %v", err) }
	bounds, err := nodeGeometryBoundsWithViewport(root.children[0], nil, make(map[string]bool), 100, 60, 16, 16)
	if err != nil { t.Fatalf("foreignObject zero-size bounds: %v", err) }
	if bounds.valid {
		t.Fatalf("zero-sized foreignObject bounds = %#v, want empty bounds", bounds)
	}
}


// L838: CSS transform-origin and transform-box must move the nested SVG
// viewport clip together with its rendered descendants. The asymmetric
// viewport makes the rotated clip distinguishable from its untransformed box.
func TestNestedSVGViewportClipFollowsCSSTransformOriginAndViewBox(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="50">
		<svg x="20" y="10" width="30" height="20" viewBox="0 0 30 20"
			preserveAspectRatio="none"
			style="overflow:hidden; transform:rotate(90deg);
				transform-origin:50% 50%; transform-box:view-box">
			<rect x="-10" y="-10" width="50" height="40" fill="red"/>
		</svg>
	</svg>`
	img, err := Render([]byte(markup), Options{Width: 80, Height: 50})
	if err != nil {
		t.Fatalf("Render(CSS-transformed nested viewport): %v", err)
	}
	for _, point := range [][2]int{{35, 8}, {35, 12}, {28, 20}, {42, 20}, {35, 32}} {
		if got := img.RGBAAt(point[0], point[1]); got.R < 250 || got.A != 255 {
			t.Errorf("inside transformed viewport at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{48, 20}, {22, 20}, {35, 36}, {19, 20}} {
		if got := img.RGBAAt(point[0], point[1]); got.A != 0 {
			t.Errorf("outside transformed viewport at %v = %#v, want transparent", point, got)
		}
	}
}


// L839: stylesheet declarations must resolve to the same nested viewport
// transform as inline declarations. fill-box and view-box use different
// reference rectangles for this asymmetric child geometry.
func TestNestedSVGViewportClipStylesheetTransformBoxVariants(t *testing.T) {
	const prefix = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="50">
		<svg class="nested" x="20" y="10" width="30" height="20"
			viewBox="0 0 30 20" preserveAspectRatio="none">
			<rect x="-5" y="-5" width="35" height="20" fill="red"/>
		</svg>
	</svg>`
	render := func(markup string) *image.RGBA {
		t.Helper()
		img, err := Render([]byte(markup), Options{Width: 80, Height: 50})
		if err != nil {
			t.Fatalf("Render(nested SVG transform-box variant): %v", err)
		}
		return img
	}
	stylesheet := func(box string) string {
		return strings.Replace(prefix, `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="50">`,
			`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="50">
			<style>.nested { overflow:hidden; transform:rotate(90deg);
				transform-origin:50% 50%; transform-box:`+box+`; }</style>`, 1)
	}
	inline := strings.Replace(prefix, `<svg class="nested"`,
		`<svg style="overflow:hidden; transform:rotate(90deg);
			transform-origin:50% 50%; transform-box:view-box" class="nested"`, 1)

	fromStylesheet := render(stylesheet("view-box"))
	fromInline := render(inline)
	if !bytes.Equal(fromStylesheet.Pix, fromInline.Pix) {
		t.Fatal("stylesheet and inline view-box transforms rendered different pixels")
	}
	fillBox := render(stylesheet("fill-box"))
	if bytes.Equal(fromStylesheet.Pix, fillBox.Pix) {
		t.Fatal("fill-box and view-box transforms rendered identical pixels for asymmetric geometry")
	}
}


// L840: stroke-box must include the painted stroke in the transform reference
// bounds. Non-zero viewBox origins and preserveAspectRatio alignment are also
// varied independently so the cases stay localized to nested viewport setup.
func TestNestedSVGViewportClipStrokeBoxAndViewBoxAlignment(t *testing.T) {
	const base = `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<svg x="15" y="10" width="60" height="50"
			viewBox="10 20 30 20" preserveAspectRatio="%s"
			style="overflow:hidden; transform:rotate(17deg);
				transform-origin:50%% 50%%; transform-box:%s">
			<rect x="12" y="22" width="12" height="8"
				fill="none" stroke="red" stroke-width="8"/>
		</svg>
	</svg>`
	render := func(box, aspect string) *image.RGBA {
		t.Helper()
		markup := fmt.Sprintf(base, aspect, box)
		img, err := Render([]byte(markup), Options{Width: 100, Height: 80})
		if err != nil {
			t.Fatalf("Render(transform-box=%s, preserveAspectRatio=%s): %v", box, aspect, err)
		}
		return img
	}

	fill := render("fill-box", "xMidYMid meet")
	stroke := render("stroke-box", "xMidYMid meet")
	if bytes.Equal(fill.Pix, stroke.Pix) {
		t.Error("stroke-box and fill-box produced identical pixels for stroked geometry")
	}

	meet := render("view-box", "xMidYMid meet")
	slice := render("view-box", "xMidYMid slice")
	if bytes.Equal(meet.Pix, slice.Pix) {
		t.Error("meet and slice produced identical pixels for a non-matching viewport/viewBox ratio")
	}

	// The base viewport leaves vertical slack under meet, so the three
	// Y alignments must differ while X alignments correctly coincide.
	for _, y := range []string{"YMin", "YMid", "YMax"} {
		for _, x := range []string{"xMin", "xMid", "xMax"} {
			_ = render("view-box", x+y+" meet")
		}
	}
	yMin := render("view-box", "xMidYMin meet")
	yMid := render("view-box", "xMidYMid meet")
	yMax := render("view-box", "xMidYMax meet")
	if bytes.Equal(yMin.Pix, yMid.Pix) || bytes.Equal(yMid.Pix, yMax.Pix) || bytes.Equal(yMin.Pix, yMax.Pix) {
		t.Error("YMin/YMid/YMax meet alignments did not produce distinct vertical placement")
	}
	for _, x := range []string{"xMin", "xMid", "xMax"} {
		if got := render("view-box", x+"YMid meet"); !bytes.Equal(got.Pix, yMid.Pix) {
			t.Errorf("%sYMid meet changed raster despite no horizontal meet slack", x)
		}
	}
}


// L841: slice alignment has horizontal overflow for this viewport/viewBox
// ratio. X alignment must move the painted content; Y alignment has no slack
// and must therefore leave the raster unchanged.
func TestNestedSVGViewportSliceAlignmentWithFractionalNegativeViewBoxOrigin(t *testing.T) {
	const base = `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<svg x="15" y="10" width="60" height="50"
			viewBox="-3.5 2.25 30 20" preserveAspectRatio="%s"
			style="overflow:hidden">
			<rect x="-2.5" y="3.25" width="8" height="8" fill="red"/>
		</svg>
	</svg>`
	render := func(alignment string) *image.RGBA {
		t.Helper()
		img, err := Render([]byte(fmt.Sprintf(base, alignment)), Options{Width: 100, Height: 80})
		if err != nil {
			t.Fatalf("Render(preserveAspectRatio=%s): %v", alignment, err)
		}
		return img
	}

	xMin := render("xMinYMid slice")
	xMid := render("xMidYMid slice")
	xMax := render("xMaxYMid slice")
	if bytes.Equal(xMin.Pix, xMid.Pix) || bytes.Equal(xMid.Pix, xMax.Pix) || bytes.Equal(xMin.Pix, xMax.Pix) {
		t.Error("xMin/xMid/xMax slice alignments did not move content across horizontal overflow")
	}

	yMin := render("xMidYMin slice")
	yMid := render("xMidYMid slice")
	yMax := render("xMidYMax slice")
	if !bytes.Equal(yMin.Pix, yMid.Pix) || !bytes.Equal(yMid.Pix, yMax.Pix) {
		t.Error("Y alignment changed raster despite zero vertical slice overflow")
	}
}


// L842: with a tall viewBox, slice overflows vertically instead of
// horizontally. Y alignment must move content while X alignment has no slack.
func TestNestedSVGViewportSliceVerticalAlignmentWithFractionalViewBoxOrigin(t *testing.T) {
	const base = `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<svg x="15" y="10" width="60" height="50"
			viewBox="-3.5 2.25 30 40" preserveAspectRatio="%s"
			style="overflow:hidden">
			<rect x="-2.5" y="3.25" width="8" height="8" fill="red"/>
		</svg>
	</svg>`
	render := func(alignment string) *image.RGBA {
		t.Helper()
		img, err := Render([]byte(fmt.Sprintf(base, alignment)), Options{Width: 100, Height: 80})
		if err != nil {
			t.Fatalf("Render(preserveAspectRatio=%s): %v", alignment, err)
		}
		return img
	}

	yMin := render("xMidYMin slice")
	yMid := render("xMidYMid slice")
	yMax := render("xMidYMax slice")
	if bytes.Equal(yMin.Pix, yMid.Pix) || bytes.Equal(yMid.Pix, yMax.Pix) || bytes.Equal(yMin.Pix, yMax.Pix) {
		t.Error("YMin/YMid/YMax slice alignments did not move content across vertical overflow")
	}

	xMin := render("xMinYMid slice")
	xMid := render("xMidYMid slice")
	xMax := render("xMaxYMid slice")
	if !bytes.Equal(xMin.Pix, xMid.Pix) || !bytes.Equal(xMid.Pix, xMax.Pix) {
		t.Error("X alignment changed raster despite zero horizontal slice overflow")
	}
}


// L843: meet leaves vertical slack for this viewport ratio. With a negative,
// fractional viewBox origin, Y alignment must position content within that slack.
func TestNestedSVGViewportMeetAlignmentWithFractionalNegativeViewBoxOrigin(t *testing.T) {
	const base = `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<svg x="15" y="10" width="60" height="50"
			viewBox="-3.5 2.25 30 20" preserveAspectRatio="%s"
			style="overflow:hidden">
			<rect x="-2.5" y="3.25" width="8" height="8" fill="red"/>
		</svg>
	</svg>`
	render := func(alignment string) *image.RGBA {
		t.Helper()
		img, err := Render([]byte(fmt.Sprintf(base, alignment)), Options{Width: 100, Height: 80})
		if err != nil {
			t.Fatalf("Render(preserveAspectRatio=%s): %v", alignment, err)
		}
		return img
	}

	yMin := render("xMidYMin meet")
	yMid := render("xMidYMid meet")
	yMax := render("xMidYMax meet")
	if bytes.Equal(yMin.Pix, yMid.Pix) || bytes.Equal(yMid.Pix, yMax.Pix) || bytes.Equal(yMin.Pix, yMax.Pix) {
		t.Error("YMin/YMid/YMax meet alignments did not use available vertical slack")
	}

	for _, x := range []string{"xMin", "xMid", "xMax"} {
		if got := render(x + "YMid meet"); !bytes.Equal(got.Pix, yMid.Pix) {
			t.Errorf("%sYMid meet changed raster despite zero horizontal meet slack", x)
		}
	}
}


// L844: root and nested SVG viewports with identical dimensions and mapping
// inputs must rasterize the same user-space content. This cross-checks the two
// viewport-matrix paths without relying on hard-coded expected pixels.
func TestNestedSVGViewportMappingMatchesRootViewportRaster(t *testing.T) {
	const viewBox = "-3.5 2.25 30 20"
	const content = `<rect x="-2.5" y="3.25" width="8" height="8" fill="red"/>
		<circle cx="18" cy="15" r="3" fill="blue"/>`
	const root = `<svg xmlns="http://www.w3.org/2000/svg" width="60" height="50"
		viewBox="` + viewBox + `" preserveAspectRatio="%s">` + content + `</svg>`
	const nested = `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<svg x="15" y="10" width="60" height="50" viewBox="` + viewBox + `"
			preserveAspectRatio="%s" style="overflow:hidden">` + content + `</svg>
	</svg>`

	for _, aspect := range []string{
		"none",
		"xMinYMin meet", "xMidYMin meet", "xMaxYMin meet",
		"xMinYMid meet", "xMidYMid meet", "xMaxYMid meet",
		"xMinYMax meet", "xMidYMax meet", "xMaxYMax meet",
		"xMinYMin slice", "xMidYMin slice", "xMaxYMin slice",
		"xMinYMid slice", "xMidYMid slice", "xMaxYMid slice",
		"xMinYMax slice", "xMidYMax slice", "xMaxYMax slice",
	} {
		t.Run(aspect, func(t *testing.T) {
			rootImage, err := Render([]byte(fmt.Sprintf(root, aspect)), Options{Width: 60, Height: 50})
			if err != nil {
				t.Fatalf("Render(root viewport): %v", err)
			}
			nestedImage, err := Render([]byte(fmt.Sprintf(nested, aspect)), Options{Width: 100, Height: 80})
			if err != nil {
				t.Fatalf("Render(nested viewport): %v", err)
			}
			for y := 0; y < 50; y++ {
				for x := 0; x < 60; x++ {
					if got, want := nestedImage.RGBAAt(15+x, 10+y), rootImage.RGBAAt(x, y); got != want {
						t.Fatalf("nested/root pixel mismatch at (%d,%d) for %q: got %#v, want %#v", x, y, aspect, got, want)
					}
				}
			}
		})
	}
}


// L845: nested SVG viewports clip overflow by default, while an explicit
// visible value allows descendants to paint outside the viewport rectangle.
func TestNestedSVGViewportDefaultOverflowClipAndVisibleOverride(t *testing.T) {
	const base = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="50">
		<svg x="20" y="10" width="30" height="20" %s>
			<rect x="-10" y="5" width="50" height="10" fill="red"/>
		</svg>
	</svg>`
	render := func(attributes string) *image.RGBA {
		t.Helper()
		img, err := Render([]byte(fmt.Sprintf(base, attributes)), Options{Width: 80, Height: 50})
		if err != nil {
			t.Fatalf("Render(nested SVG attributes=%q): %v", attributes, err)
		}
		return img
	}

	defaultOverflow := render("")
	hiddenOverflow := render(`style="overflow:hidden"`)
	visibleOverflow := render(`style="overflow:visible"`)

	// This point lies inside the painted rectangle but to the left of the
	// nested viewport. The default and hidden cases must clip it.
	for name, img := range map[string]*image.RGBA{
		"default": defaultOverflow,
		"hidden":  hiddenOverflow,
	} {
		if got := img.RGBAAt(15, 20); got.A != 0 {
			t.Errorf("%s overflow painted outside nested viewport: %#v", name, got)
		}
	}

	// Explicit visible must expose the same outside point, while a point
	// inside the viewport remains painted for all three cases.
	if got := visibleOverflow.RGBAAt(15, 20); got.A == 0 {
		t.Error("overflow:visible did not paint outside nested viewport")
	}
	for name, img := range map[string]*image.RGBA{
		"default": defaultOverflow,
		"hidden":  hiddenOverflow,
		"visible": visibleOverflow,
	} {
		if got := img.RGBAAt(25, 20); got.A == 0 {
			t.Errorf("%s overflow failed to paint inside nested viewport", name)
		}
	}
}


// L846: SVG 2 requires overflow:auto to expose all child content when the
// user agent has no scrolling mechanism. The nested SVG UA default remains
// hidden, while explicit CSS-wide and invalid computed values use the initial
// value (visible). Keep this matrix in the shared viewport test module.
func TestNestedSVGViewportOverflowComputedValueMatrix(t *testing.T) {
	const base = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="50">
		%s
		<svg class="nested" x="20" y="10" width="30" height="20" %s>
			<rect x="-10" y="5" width="50" height="10" fill="red"/>
		</svg>
		%s
	</svg>`
	render := func(parent, attributes string) *image.RGBA {
		t.Helper()
		parentEnd := ""
		if parent != "" { parentEnd = "</g>" }
		markup := fmt.Sprintf(base, parent, attributes, parentEnd)
		img, err := Render([]byte(markup), Options{Width: 80, Height: 50})
		if err != nil {
			t.Fatalf("Render(nested SVG overflow attributes=%q): %v", attributes, err)
		}
		return img
	}
	outsidePainted := func(img *image.RGBA) bool { return img.RGBAAt(15, 20).A != 0 }
	insidePainted := func(img *image.RGBA) bool { return img.RGBAAt(25, 20).A != 0 }

	cases := []struct {
		name       string
		parent     string
		attributes string
		wantClip   bool
	}{
		{name: "auto-without-scroll-mechanism", attributes: `style="overflow:auto"`},
		{name: "clip", attributes: `style="overflow:clip"`, wantClip: true},
		{name: "scroll-fallback", attributes: `style="overflow:scroll"`, wantClip: true},
		{name: "initial", attributes: `style="overflow:initial"`},
		{name: "unset", attributes: `style="overflow:unset"`},
		{name: "inherit-hidden", parent: `style="overflow:hidden"`, attributes: `style="overflow:inherit"`, wantClip: true},
		{name: "invalid-var-uses-initial", attributes: `style="overflow:var(--missing-overflow)"`},
		{name: "custom-property-auto", attributes: `style="--nested-overflow:auto; overflow:var(--nested-overflow)"`},
		{name: "css-visible-overrides-presentation-hidden", attributes: `overflow="hidden" style="overflow:visible"`},
		{name: "css-hidden-overrides-presentation-visible", attributes: `overflow="visible" style="overflow:hidden"`, wantClip: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			img := render(tc.parent, tc.attributes)
			if got := outsidePainted(img); got == tc.wantClip {
				t.Fatalf("outside viewport painted=%v, want %v (clip=%v)", got, !tc.wantClip, tc.wantClip)
			}
			if !insidePainted(img) {
				t.Fatal("overflow handling unexpectedly clipped content inside the viewport")
			}
		})
	}

	// The UA default is specific to nested SVG viewports; an omitted value
	// must not be confused with the CSS initial value on ordinary containers.
	defaultNested := render("", "")
	if outsidePainted(defaultNested) {
		t.Fatal("omitted nested SVG overflow did not use the UA hidden default")
	}
}


// L847: nested viewport clipping must be applied before an ancestor effect
// consumes the subtree. A child extending beyond the viewport must be
// indistinguishable from the same child pre-clipped to the viewport, even
// when the ancestor applies a clipPath, mask, or filter after transforms.
func TestNestedSVGViewportClipComposesBeforeAncestorEffects(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="70">
		<defs>
			<clipPath id="ancestor-clip" clipPathUnits="userSpaceOnUse">
				<rect x="25" y="8" width="35" height="32"/>
			</clipPath>
			<mask id="ancestor-mask" maskUnits="userSpaceOnUse"
				maskContentUnits="userSpaceOnUse" x="10" y="5" width="65" height="50">
				<rect x="10" y="5" width="65" height="50" fill="white"/>
				<rect x="42" y="5" width="8" height="50" fill="black"/>
			</mask>
			<filter id="ancestor-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="100" height="70">
				<feGaussianBlur stdDeviation="1"/>
			</filter>
		</defs>
		<g %s transform="translate(3 2) rotate(4 40 25)">
			<svg x="20" y="10" width="30" height="20" overflow="hidden"
				viewBox="0 0 30 20" preserveAspectRatio="none">
				<rect x="%s" y="5" width="%s" height="10" fill="red"/>
			</svg>
		</g>
	</svg>`
	effects := []struct { name, attribute string }{
		{name: "clipPath", attribute: `clip-path="url(#ancestor-clip)"`},
		{name: "mask", attribute: `mask="url(#ancestor-mask)"`},
		{name: "filter", attribute: `filter="url(#ancestor-filter)"`},
	}
	for _, effect := range effects {
		t.Run(effect.name, func(t *testing.T) {
			render := func(x, width string) *image.RGBA {
				t.Helper()
				markup := fmt.Sprintf(document, effect.attribute, x, width)
				img, err := Render([]byte(markup), Options{Width: 100, Height: 70})
				if err != nil { t.Fatalf("Render(%s nested viewport composition): %v", effect.name, err) }
				return img
			}
			overflowing := render("-10", "50")
			preClipped := render("0", "30")
			if !bytes.Equal(overflowing.Pix, preClipped.Pix) {
				t.Fatalf("%s output changed when child paint outside the hidden nested viewport was added; viewport clipping must precede ancestor effects", effect.name)
			}
		})
	}
}


// L847 follow-up: stylesheet declarations and !important must participate
// in the nested SVG overflow computed value before viewport compositing.
func TestNestedSVGViewportOverflowStylesheetCascade(t *testing.T) {
	const base = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="50">
		<style>%s</style>
		<svg class="nested" x="20" y="10" width="30" height="20" %s>
			<rect x="-10" y="5" width="50" height="10" fill="red"/>
		</svg>
	</svg>`
	cases := []struct { name, css, attributes string; wantOutside bool }{
		{name:"stylesheet-hidden-overrides-presentation-visible", css:".nested { overflow: hidden }", attributes:`overflow="visible"`},
		{name:"stylesheet-visible-overrides-presentation-hidden", css:".nested { overflow: visible }", attributes:`overflow="hidden"`, wantOutside:true},
		{name:"important-stylesheet-overrides-inline-normal", css:".nested { overflow: visible !important }", attributes:`style="overflow:hidden"`, wantOutside:true},
		{name:"inline-important-overrides-stylesheet-important", css:".nested { overflow: visible !important }", attributes:`style="overflow:hidden !important"`},
		{name:"id-specific-important-rule", css:"#viewport { overflow: visible !important } .nested { overflow:hidden }", attributes:`id="viewport"`, wantOutside:true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			markup := fmt.Sprintf(base, tc.css, tc.attributes)
			img, err := Render([]byte(markup), Options{Width:80, Height:50})
			if err != nil { t.Fatalf("Render(stylesheet overflow cascade): %v", err) }
			if got := img.RGBAAt(15,20).A != 0; got != tc.wantOutside {
				t.Fatalf("outside viewport painted=%v, want %v", got, tc.wantOutside)
			}
			if img.RGBAAt(25,20).A == 0 { t.Fatal("cascade unexpectedly clipped content inside nested viewport") }
		})
	}
}


// L847 follow-up: the viewport clip is expressed in the nested SVG's
// user-space viewBox, not at the origin of the outer document. Verify that a
// non-zero viewBox origin composes identically with ancestor effects and that
// the filter's own region remains an independent bound.
func TestNestedSVGViewportClipWithNonZeroViewBoxOriginAndEffectRegions(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="70">
		<defs>
			<clipPath id="clip" clipPathUnits="userSpaceOnUse">
				<rect x="25" y="8" width="35" height="32"/>
			</clipPath>
			<mask id="mask" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="20" y="5" width="45" height="35">
				<rect x="20" y="5" width="45" height="35" fill="white"/>
				<rect x="43" y="5" width="7" height="35" fill="black"/>
			</mask>
			<filter id="bounded-filter" filterUnits="userSpaceOnUse"
				x="24" y="9" width="22" height="16">
				<feGaussianBlur stdDeviation="1.5"/>
			</filter>
		</defs>
		<g %s transform="translate(2 1) rotate(3 40 25)">
			<svg x="20" y="10" width="30" height="20"
				viewBox="-10 5 30 20" preserveAspectRatio="none"
				overflow="hidden">
				<rect x="%s" y="10" width="%s" height="10" fill="red"/>
			</svg>
		</g>
	</svg>`
	effects := []struct { name, attribute string }{
		{name:"clipPath", attribute:`clip-path="url(#clip)"`},
		{name:"mask", attribute:`mask="url(#mask)"`},
		{name:"bounded-filter", attribute:`filter="url(#bounded-filter)"`},
	}
	for _, effect := range effects {
		t.Run(effect.name, func(t *testing.T) {
			render := func(x, width string) *image.RGBA {
				t.Helper()
				markup := fmt.Sprintf(document, effect.attribute, x, width)
				img, err := Render([]byte(markup), Options{Width:100, Height:70})
				if err != nil { t.Fatalf("Render(non-zero viewBox + %s): %v", effect.name, err) }
				return img
			}
			// The nested viewBox spans x=-10..20. The first rect extends
			// beyond both horizontal edges; the second is pre-clipped.
			overflowing := render("-20", "50")
			preClipped := render("-10", "30")
			if !bytes.Equal(overflowing.Pix, preClipped.Pix) {
				t.Fatalf("%s output differs for non-zero viewBox origin when only out-of-viewport child paint is added", effect.name)
			}
		})
	}
}


// L847 follow-up: overflow:visible must bypass the nested viewport input clip,
// while the UA/default hidden value clips before an ancestor filter runs.
// This distinguishes input clipping from clipping the final filtered output.
func TestNestedSVGOverflowVisibleChangesAncestorFilterInput(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="70">
		<defs>
			<filter id="ancestor-blur" filterUnits="userSpaceOnUse"
				x="0" y="0" width="100" height="70">
				<feGaussianBlur stdDeviation="2"/>
			</filter>
		</defs>
		<g filter="url(#ancestor-blur)">
			<svg x="20" y="10" width="30" height="20"
				viewBox="0 0 30 20" preserveAspectRatio="none" %s>
				<rect x="-10" y="5" width="50" height="10" fill="red"/>
			</svg>
		</g>
	</svg>`
	render := func(overflow string) *image.RGBA {
		t.Helper()
		img, err := Render([]byte(fmt.Sprintf(document, overflow)), Options{Width:100, Height:70})
		if err != nil { t.Fatalf("Render(overflow=%q with ancestor filter): %v", overflow, err) }
		return img
	}
	hidden := render(`overflow="hidden"`)
	visible := render(`style="overflow:visible"`)
	if bytes.Equal(hidden.Pix, visible.Pix) {
		t.Fatal("overflow:visible produced the same ancestor-filter input/output as overflow:hidden")
	}
}


// L847 follow-up: the renderNode wrapper allocates a viewport-clip surface
// before descending. If a descendant fails after the nested viewport scope is
// entered, both the temporary surface and viewport context must be restored.
func TestNestedSVGViewportClipSurfaceAndScopeUnwindAfterDescendantFailure(t *testing.T) {
	style := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 120, viewportHeight: 80,
		viewportOriginX: 7, viewportOriginY: 9,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 120, 80))
	bad := &svgNode{
		name: "svg",
		attrs: map[string]string{
			"x": "5", "y": "6", "width": "30", "height": "20",
			"viewBox": "2 3 15 10",
		},
		children: []*svgNode{{name: "foreignObject"}},
	}
	bad.children[0].parent = bad
	err := renderNode(dst, bad, style, identity(), nil, nil, nil,
		make(map[string]bool), make(map[string]bool), budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("renderNode() error = %v, want %v", err, ErrUnsupportedElement)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("viewport clip surface leaked after descendant failure: usedPixels=%d, want 0", budget.usedPixels)
	}
	if budget.viewportWidth != 120 || budget.viewportHeight != 80 ||
		budget.viewportOriginX != 7 || budget.viewportOriginY != 9 {
		t.Fatalf("viewport scope leaked after descendant failure: got (%g, %g) origin (%g, %g), want (120, 80) origin (7, 9)",
			budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}

	renderSibling := func(b *temporarySurfaceBudget) *image.RGBA {
		t.Helper()
		img := image.NewRGBA(image.Rect(0, 0, 120, 80))
		rect := &svgNode{name: "rect", attrs: map[string]string{
			"width": "100%", "height": "100%", "fill": "red",
		}}
		sibling := &svgNode{name: "svg", attrs: map[string]string{
			"x": "10", "y": "10", "width": "30", "height": "20",
			"viewBox": "0 0 10 10",
		}, children: []*svgNode{rect}}
		rect.parent = sibling
		if err := renderNode(img, sibling, style, identity(), nil, nil, nil,
			make(map[string]bool), make(map[string]bool), b); err != nil {
			t.Fatalf("render valid sibling: %v", err)
		}
		return img
	}
	afterFailure := renderSibling(budget)
	fresh := renderSibling(&temporarySurfaceBudget{
		viewportWidth: 120, viewportHeight: 80,
		viewportOriginX: 7, viewportOriginY: 9,
	})
	if !bytes.Equal(afterFailure.Pix, fresh.Pix) {
		t.Fatal("nested SVG sibling raster changed after viewport-clip descendant failure")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("viewport clip surface leaked after sibling retry: usedPixels=%d, want 0", budget.usedPixels)
	}
}


// L847 follow-up: an ancestor filter failure while rendering a clipped nested
// SVG must release both the filter's intermediate surfaces and the nested
// viewport wrapper surface, and restore the caller's viewport before retry.
func TestAncestorFilterFailureUnwindsNestedSVGViewportSurfaceAndScope(t *testing.T) {
	style := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
	}
	filter := &svgNode{name: "filter", attrs: map[string]string{"id": "ancestor-filter"},
		children: []*svgNode{{name: "feGaussianBlur", attrs: map[string]string{"stdDeviation": "1"}}}}
	nested := &svgNode{name: "svg", attrs: map[string]string{
		"x": "5", "y": "6", "width": "30", "height": "20", "viewBox": "2 3 15 10",
	}, children: []*svgNode{{name: "foreignObject"}}}
	nested.children[0].parent = nested
	target := &svgNode{name: "g", attrs: map[string]string{"filter": "url(#ancestor-filter)"},
		children: []*svgNode{nested}}
	nested.parent = target
	budget := &temporarySurfaceBudget{
		viewportWidth: 120, viewportHeight: 80,
		viewportOriginX: 7, viewportOriginY: 9,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 120, 80))
	ids := map[string]*svgNode{"ancestor-filter": filter}
	err := renderNode(dst, target, style, identity(), nil, nil, ids,
		make(map[string]bool), make(map[string]bool), budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("renderNode(ancestor filter with failing nested SVG): error = %v, want %v", err, ErrUnsupportedElement)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary surfaces leaked after ancestor-filter descendant failure: usedPixels=%d, want 0", budget.usedPixels)
	}
	if budget.viewportWidth != 120 || budget.viewportHeight != 80 ||
		budget.viewportOriginX != 7 || budget.viewportOriginY != 9 {
		t.Fatalf("viewport scope leaked after ancestor-filter descendant failure: got (%g, %g) origin (%g, %g), want (120, 80) origin (7, 9)",
			budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}

	rect := &svgNode{name: "rect", attrs: map[string]string{
		"width": "100%", "height": "100%", "fill": "red",
	}}
	sibling := &svgNode{name: "svg", attrs: map[string]string{
		"x": "10", "y": "10", "width": "30", "height": "20", "viewBox": "0 0 10 10",
	}, children: []*svgNode{rect}}
	rect.parent = sibling
	retry := image.NewRGBA(image.Rect(0, 0, 120, 80))
	if err := renderNode(retry, sibling, style, identity(), nil, nil, nil,
		make(map[string]bool), make(map[string]bool), budget); err != nil {
		t.Fatalf("render sibling after ancestor-filter failure: %v", err)
	}
	fresh := image.NewRGBA(image.Rect(0, 0, 120, 80))
	freshBudget := &temporarySurfaceBudget{
		viewportWidth: 120, viewportHeight: 80,
		viewportOriginX: 7, viewportOriginY: 9,
	}
	if err := renderNode(fresh, sibling, style, identity(), nil, nil, nil,
		make(map[string]bool), make(map[string]bool), freshBudget); err != nil {
		t.Fatalf("render sibling with fresh budget: %v", err)
	}
	if !bytes.Equal(retry.Pix, fresh.Pix) {
		t.Fatal("sibling raster changed after ancestor-filter failure and budget reuse")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary surfaces leaked after retry: usedPixels=%d, want 0", budget.usedPixels)
	}
}


// L848: CSS transform-origin/transform-box must move the nested viewport clip
// together with its content before an ancestor filter consumes the subtree.
// The overflowing child and its already-clipped equivalent must therefore
// produce identical filtered output, including for a non-zero viewBox origin.
func TestNestedSVGViewportCSSViewBoxTransformClipPrecedesAncestorFilter(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="70">
		<defs>
			<filter id="ancestor-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="100" height="70">
				<feGaussianBlur stdDeviation="1.25"/>
			</filter>
		</defs>
		<style>
			.nested {
				transform-box: view-box;
				transform-origin: 50% 50%;
				transform: rotate(17deg);
			}
		</style>
		<g transform="translate(3 2)" filter="url(#ancestor-filter)">
			<svg class="nested" x="20" y="10" width="30" height="20"
				viewBox="-10 5 30 20" preserveAspectRatio="none"
				overflow="hidden">
				<rect x="%s" y="10" width="%s" height="10" fill="red"/>
			</svg>
		</g>
	</svg>`
	render := func(x, width string) *image.RGBA {
		t.Helper()
		markup := fmt.Sprintf(document, x, width)
		img, err := Render([]byte(markup), Options{Width: 100, Height: 70})
		if err != nil {
			t.Fatalf("Render(CSS-transformed nested viewport with ancestor filter): %v", err)
		}
		return img
	}
	overflowing := render("-20", "50")
	preClipped := render("-10", "30")
	if !bytes.Equal(overflowing.Pix, preClipped.Pix) {
		t.Fatal("CSS transform-box/view-box clip was not applied to nested SVG content before ancestor filter input")
	}
}


// L849: non-commuting CSS transform functions on a nested SVG must transform
// its viewport clip in the same order and coordinate context as its content.
func TestNestedSVGViewportCSSNonCommutingTransformListClipPrecedesAncestorFilter(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="110" height="80">
		<defs>
			<filter id="ancestor-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="110" height="80">
				<feGaussianBlur stdDeviation="1.1"/>
			</filter>
		</defs>
		<style>
			.nested {
				transform-box: view-box;
				transform-origin: 50% 50%;
				transform: translate(2px, 1px) rotate(17deg) skewX(8deg);
			}
		</style>
		<g transform="rotate(5 45 30) translate(3 2)" filter="url(#ancestor-filter)">
			<svg class="nested" x="20" y="10" width="34" height="22"
				viewBox="-10 5 30 20" preserveAspectRatio="none"
				overflow="hidden">
				<rect x="%s" y="10" width="%s" height="10" fill="blue"/>
			</svg>
		</g>
	</svg>`
	render := func(x, width string) *image.RGBA {
		t.Helper()
		markup := fmt.Sprintf(document, x, width)
		img, err := Render([]byte(markup), Options{Width: 110, Height: 80})
		if err != nil {
			t.Fatalf("Render(non-commuting CSS nested viewport transforms): %v", err)
		}
		return img
	}
	overflowing := render("-20", "50")
	preClipped := render("-10", "30")
	if !bytes.Equal(overflowing.Pix, preClipped.Pix) {
		t.Fatal("non-commuting CSS transform list changed ancestor-filter output when only out-of-viewport child paint was added")
	}
}


// L850: absolute CSS transform-origin lengths and simultaneous edge/corner
// overflow must preserve the viewport clip for a negative fractional viewBox.
func TestNestedSVGViewportCSSLengthOriginClipsAllViewBoxEdgesBeforeAncestorFilter(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="110" height="85">
		<defs>
			<filter id="ancestor-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="110" height="85">
				<feGaussianBlur stdDeviation="1.4"/>
			</filter>
		</defs>
		<style>
			.nested {
				transform-box: view-box;
				transform-origin: 11px 7px;
				transform: rotate(23deg);
			}
		</style>
		<g transform="translate(4 3) rotate(6 45 35)" filter="url(#ancestor-filter)">
			<svg class="nested" x="24" y="12" width="34" height="24"
				viewBox="-3.5 2.25 30 20" preserveAspectRatio="none"
				overflow="hidden">
				<rect x="%s" y="%s" width="%s" height="%s" fill="purple"/>
			</svg>
		</g>
		<rect x="88%" y="87%" width="10%" height="11%" fill="royalblue"/>
	</svg>`
	render := func(x, y, width, height string) *image.RGBA {
		t.Helper()
		markup := fmt.Sprintf(document, x, y, width, height)
		img, err := Render([]byte(markup), Options{Width: 110, Height: 85})
		if err != nil {
			t.Fatalf("Render(length-origin nested viewport edge clipping): %v", err)
		}
		return img
	}
	overflowing := render("-10", "-5", "50", "35")
	preClipped := render("-3.5", "2.25", "30", "20")
	if !bytes.Equal(overflowing.Pix, preClipped.Pix) {
		t.Fatal("CSS length transform-origin or nested viewport edge/corner clipping changed ancestor-filter output")
	}
}


// L924: selector nesting is bounded at the parser boundary and specificity
// accumulation remains exact for long, otherwise valid compound selectors.
func TestCSSSelectorNestingDepthBoundaryAndSpecificityAccumulation(t *testing.T) {
	makeNested := func(n int) string {
		return strings.Repeat(":is(", n) + "#target" + strings.Repeat(")", n)
	}

	// parseCSSPseudoAt counts the outer function as level one. Therefore 255
	// nested function calls inside it reach the configured limit of 256.
	withinLimit := makeNested(maxCSSNestingDepth)
	if _, _, _, ok := parseCSSPseudoAt(withinLimit, 0); !ok {
		t.Fatalf("selector at CSS nesting limit (%d) was rejected", maxCSSNestingDepth)
	}
	if ids, classes, types, ok := cssSpecificity(withinLimit); !ok || ids != 1 || classes != 0 || types != 0 {
		t.Fatalf("specificity at nesting limit = (%d,%d,%d,%v), want (1,0,0,true)", ids, classes, types, ok)
	}

	beyondLimit := makeNested(maxCSSNestingDepth + 1)
	if _, _, _, ok := parseCSSPseudoAt(beyondLimit, 0); ok {
		t.Fatalf("selector beyond CSS nesting limit (%d) was accepted", maxCSSNestingDepth)
	}
	if _, _, _, ok := cssSpecificity(beyondLimit); ok {
		t.Fatal("specificity parser accepted a selector beyond the CSS nesting limit")
	}

	const repeatedIDs = 100_000
	longSelector := strings.Repeat("#x", repeatedIDs)
	ids, classes, types, ok := cssSpecificity(longSelector)
	if !ok || ids != repeatedIDs || classes != 0 || types != 0 {
		t.Fatalf("long-selector specificity = (%d,%d,%d,%v), want (%d,0,0,true)", ids, classes, types, ok, repeatedIDs)
	}
}


// L925: stylesheet selector lists are unforgiving at the rule-set boundary;
// forgiving :is() lists remain local to their functional pseudo-class.
func TestCSSStylesheetSelectorListValidationAndCascade(t *testing.T) {
	cases := []struct {
		name string
		css  string
		want color.RGBA
	}{
		{
			name: "invalid top-level member invalidates entire rule",
			css:  `#target, :unsupported-pseudo { fill: red } .shape { fill: blue }`,
			want: color.RGBA{B: 255, A: 255},
		},
		{
			name: "strict not list rejects malformed member",
			css:  `:not(#other, :unsupported-pseudo) { fill: red } .shape { fill: blue }`,
			want: color.RGBA{B: 255, A: 255},
		},
		{
			name: "forgiving is list discards invalid nested member",
			css:  `:is(#target, :unsupported-pseudo) { fill: red } .shape { fill: blue }`,
			want: color.RGBA{R: 255, A: 255},
		},
		{
			name: "selector-list members retain independent specificity",
			css:  `.shape, #target { fill: red } .shape { fill: blue }`,
			want: color.RGBA{R: 255, A: 255},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			markup := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<style>` + tc.css + `</style>
				<rect id="target" class="shape" x="1" y="1" width="10" height="10" fill="black"/>
			</svg>`
			img, err := Render([]byte(markup), Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render(stylesheet selector-list case): %v", err)
			}
			got := img.RGBAAt(5, 5)
			if got != tc.want {
				t.Errorf("center pixel = %#v, want %#v", got, tc.want)
			}
		})
	}
}


// L926: escaped commas and malformed string recovery must not split or swallow
// neighboring stylesheet rules.
func TestCSSStylesheetSelectorTokenizationAndMalformedStringRecovery(t *testing.T) {
	cases := []struct {
		name string
		css  string
		id   string
		attr string
		want color.RGBA
	}{
		{
			name: "escaped comma in identifier and quoted comma in attribute",
			css:  `#a\,b, [data-note="x,y"] { fill: red } .shape { fill: blue }`,
			id:   "a,b",
			attr: `data-note="x,y"`,
			want: color.RGBA{R: 255, A: 255},
		},
		{
			name: "unterminated string does not swallow following valid rule",
			css:  "#target, [data-note=\"broken\n { fill: red } .shape { fill: blue }",
			id:   "target",
			want: color.RGBA{B: 255, A: 255},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			markup := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<style>` + tc.css + `</style>
				<rect id="` + tc.id + `" class="shape" ` + tc.attr + ` x="1" y="1" width="10" height="10" fill="black"/>
			</svg>`
			img, err := Render([]byte(markup), Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render(stylesheet tokenization case): %v", err)
			}
			if got := img.RGBAAt(5, 5); got != tc.want {
				t.Errorf("center pixel = %#v, want %#v", got, tc.want)
			}
		})
	}
}


// L927: unmatched closing selector delimiters invalidate only their rule and
// must leave subsequent qualified rules available to the stylesheet parser.
func TestCSSStylesheetMalformedClosingDelimiterRecovery(t *testing.T) {
	cases := []struct {
		name string
		css  string
	}{
		{
			name: "unmatched closing bracket",
			css:  `#target], .other { fill: red } .shape { fill: blue }`,
		},
		{
			name: "unmatched closing parenthesis",
			css:  `#target), .other { fill: red } .shape { fill: blue }`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			markup := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<style>` + tc.css + `</style>
				<rect id="target" class="shape" x="1" y="1" width="10" height="10" fill="black"/>
			</svg>`
			img, err := Render([]byte(markup), Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render(malformed closing delimiter case): %v", err)
			}
			if got, want := img.RGBAAt(5, 5), (color.RGBA{B: 255, A: 255}); got != want {
				t.Errorf("center pixel = %#v, want following valid rule color %#v", got, want)
			}
		})
	}
}


// L928: CSS comments are removed without creating token boundaries, while
// escaped selector braces remain identifier data rather than rule delimiters.
func TestCSSStylesheetCommentsAndEscapedBraceBoundaries(t *testing.T) {
	cases := []struct {
		name string
		css  string
		id   string
	}{
		{
			name: "comment between identifier fragments",
			css:  `#tar/**/get { fill: red } .shape { fill: blue }`,
			id:   "target",
		},
		{
			name: "braces and comma inside selector comment",
			css:  `#target/* , { ignored } */ { fill: red } .shape { fill: blue }`,
			id:   "target",
		},
		{
			name: "escaped opening brace in identifier",
			css:  `#target\{name { fill: red } .shape { fill: blue }`,
			id:   "target{name",
		},
		{
			name: "escaped closing brace in identifier",
			css:  `#target\}name { fill: red } .shape { fill: blue }`,
			id:   "target}name",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			markup := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<style>` + tc.css + `</style>
				<rect id="` + tc.id + `" class="shape" x="1" y="1" width="10" height="10" fill="black"/>
			</svg>`
			img, err := Render([]byte(markup), Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render(comment/escaped-brace selector case): %v", err)
			}
			if got, want := img.RGBAAt(5, 5), (color.RGBA{R: 255, A: 255}); got != want {
				t.Errorf("center pixel = %#v, want red from the parsed selector %#v", got, want)
			}
		})
	}
}


// L929: comment preprocessing must preserve quoted text and concatenate
// surrounding tokens in attributes, functional selectors, and declarations.
func TestCSSCommentsAcrossSelectorsAttributesAndDeclarations(t *testing.T) {
	cases := []struct {
		name string
		css  string
		id   string
		attr string
	}{
		{
			name: "comment removal inside functional selector identifier",
			css:  `:is(#tar/**/get, .other) { fill: red } .shape { fill: blue }`,
			id:   "target",
		},
		{
			name: "comment-like text retained inside attribute string",
			css:  `[data-note="a/*b*/c"] { fill: red } .shape { fill: blue }`,
			id:   "target",
			attr: `data-note="a/*b*/c"`,
		},
		{
			name: "comment removal concatenates declaration value",
			css:  `.shape { fill: r/**/ed }`,
			id:   "target",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			markup := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<style>` + tc.css + `</style>
				<rect id="` + tc.id + `" class="shape" ` + tc.attr + ` x="1" y="1" width="10" height="10" fill="black"/>
			</svg>`
			img, err := Render([]byte(markup), Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render(CSS comment context case): %v", err)
			}
			if got, want := img.RGBAAt(5, 5), (color.RGBA{R: 255, A: 255}); got != want {
				t.Errorf("center pixel = %#v, want red after context-aware comment handling %#v", got, want)
			}
		})
	}
}


// L930: comment stripping must respect escaped quotes and CSS string
// continuations, including CRLF, and consume an unterminated comment to EOF.
func TestCSSCommentStrippingStringEscapesAndLineContinuations(t *testing.T) {
	cases := []struct {
		name string
		input string
		want string
	}{
		{
			name: "escaped quote keeps comment-like text inside string",
			input: `content: "before\"/*literal*/after"; /*removed*/ fill: red`,
			want: `content: "before\"/*literal*/after";  fill: red`,
		},
		{
			name: "escaped LF continuation preserves comment-like text",
			input: "content: \"before\\\n/*literal*/after\";/*removed*/fill:red",
			want: "content: \"before\\\n/*literal*/after\";fill:red",
		},
		{
			name: "escaped CRLF continuation preserves comment-like text",
			input: "content: \"before\\\r\n/*literal*/after\";/*removed*/fill:red",
			want: "content: \"before\\\r\n/*literal*/after\";fill:red",
		},
		{
			name: "unterminated comment consumes remainder",
			input: "fill:red;/* unterminated { }",
			want: "fill:red;",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := stripCSSComments(tc.input); got != tc.want {
				t.Errorf("stripCSSComments() = %q, want %q", got, tc.want)
			}
		})
	}
}

// L930 also checks that inline style declarations use the same comment
// preprocessing rules as declarations collected from style elements.
func TestCSSInlineStyleCommentPreprocessing(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<rect class="shape" style="fill: r/**/ed" x="1" y="1" width="10" height="10" fill="black"/>
	</svg>`
	img, err := Render([]byte(markup), Options{Width: 12, Height: 12})
	if err != nil {
		t.Fatalf("Render(inline style comment case): %v", err)
	}
	if got, want := img.RGBAAt(5, 5), (color.RGBA{R: 255, A: 255}); got != want {
		t.Errorf("center pixel = %#v, want red from inline declaration %#v", got, want)
	}
}


// L931: comments around qualified-rule boundaries and inside declaration
// blocks must not disturb brace matching or neighboring-rule recovery.
func TestCSSStylesheetCommentRuleAndDeclarationBoundaries(t *testing.T) {
	cases := []struct {
		name string
		css  string
		want color.RGBA
	}{
		{
			name: "comment between selector and opening brace",
			css:  `.shape/**/{ fill: red } .shape { fill: blue }`,
			want: color.RGBA{R: 255, A: 255},
		},
		{
			name: "comment contains braces and declaration separator",
			css:  `.shape { /* } ; { ignored */ fill: red } .shape { fill: blue }`,
			want: color.RGBA{R: 255, A: 255},
		},
		{
			name: "quoted braces and comment-like text stay literal",
			css:  `.shape { content: "/* } { */"; fill: red } .shape { fill: blue }`,
			want: color.RGBA{R: 255, A: 255},
		},
		{
			name: "malformed string declaration does not poison later rule",
			css:  ".shape { content: \"broken\n; fill: red } .shape { fill: blue }",
			want: color.RGBA{B: 255, A: 255},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			markup := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<style>` + tc.css + `</style>
				<rect class="shape" x="1" y="1" width="10" height="10" fill="black"/>
			</svg>`
			img, err := Render([]byte(markup), Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render(CSS rule/declaration boundary case): %v", err)
			}
			if got := img.RGBAAt(5, 5); got != tc.want {
				t.Errorf("center pixel = %#v, want %#v", got, tc.want)
			}
		})
	}
}


// L932: comment removal must preserve at-rule token boundaries while
// malformed namespace declarations remain isolated at their semicolon.
func TestCSSAtRuleCommentPreludes(t *testing.T) {
	t.Run("namespace comments preserve prefix and URI tokens", func(t *testing.T) {
		raw := stripCSSComments(`@namespace/**/svg/**/"urn:example:svg"; @namespace/**/"urn:example:default"; .shape { fill: red }`)
		namespaces, remaining, ok := parseCSSNamespacePrelude(raw)
		if !ok {
			t.Fatal("parseCSSNamespacePrelude rejected comment-separated namespace rules")
		}
		if got := namespaces["svg"]; got != "urn:example:svg" {
			t.Errorf("svg namespace = %q, want %q", got, "urn:example:svg")
		}
		if got := namespaces[""]; got != "urn:example:default" {
			t.Errorf("default namespace = %q, want %q", got, "urn:example:default")
		}
		if !strings.Contains(remaining, ".shape") {
			t.Errorf("remaining stylesheet = %q, want qualified rule", remaining)
		}
	})

	t.Run("malformed namespace does not hide later declaration", func(t *testing.T) {
		raw := stripCSSComments(`@namespace bad/**/extra "urn:invalid"; @namespace good "urn:good"; .shape { fill: red }`)
		namespaces, remaining, ok := parseCSSNamespacePrelude(raw)
		if !ok {
			t.Fatal("malformed namespace should be skipped through its semicolon")
		}
		if _, exists := namespaces["bad"]; exists {
			t.Fatal("malformed namespace prefix was unexpectedly registered")
		}
		if got := namespaces["good"]; got != "urn:good" {
			t.Errorf("good namespace = %q, want %q", got, "urn:good")
		}
		if !strings.Contains(remaining, ".shape") {
			t.Errorf("remaining stylesheet = %q, want qualified rule", remaining)
		}
	})

	t.Run("layer name list comments preserve comma boundaries", func(t *testing.T) {
		raw := stripCSSComments(`base/**/,/**/theme.dark, icons`)
		names, ok := splitCSSLayerNameList(raw)
		if !ok || len(names) != 3 {
			t.Fatalf("splitCSSLayerNameList(%q) = %#v, %v; want three names", raw, names, ok)
		}
		want := []string{"base", "theme.dark", " icons"}
		for i := range want {
			if names[i] != want[i] {
				t.Errorf("layer name %d = %q, want %q", i, names[i], want[i])
			}
			if _, valid := parseCSSLayerName(strings.TrimSpace(names[i])); !valid {
				t.Errorf("layer name %q did not parse", names[i])
			}
		}
	})

	t.Run("comment inside identifier joins layer-name token", func(t *testing.T) {
		raw := stripCSSComments(`theme/**/dark, icons`)
		names, ok := splitCSSLayerNameList(raw)
		if !ok || len(names) != 2 {
			t.Fatalf("splitCSSLayerNameList(%q) = %#v, %v", raw, names, ok)
		}
		parts, valid := parseCSSLayerName(names[0])
		if !valid || len(parts) != 1 || parts[0] != "themedark" {
			t.Errorf("first layer name = %#v, %v; want [themedark], true", parts, valid)
		}
	})
}


// L933: at-rule scanning must ignore separators nested in strings/functions,
// and nested layer blocks must leave following stylesheet rules reachable.
func TestCSSAtRuleScannerAndNestedLayerRecovery(t *testing.T) {
	t.Run("skip at-rule ignores quoted and functional separators", func(t *testing.T) {
		raw := `@supports (content: "semi; { brace }") { .inside { fill: red } } .after { fill: blue }`
		remaining, ok := skipCSSAtRule(raw)
		if !ok {
			t.Fatal("skipCSSAtRule rejected a balanced at-rule block")
		}
		if !strings.Contains(remaining, ".after") {
			t.Errorf("remaining = %q, want following qualified rule", remaining)
		}
		if strings.Contains(remaining, ".inside") {
			t.Errorf("at-rule body was not fully skipped: %q", remaining)
		}
	})

	t.Run("skip statement at-rule ignores semicolons in strings and functions", func(t *testing.T) {
		raw := `@unknown test("one;two") and fn(a;b); .after { fill: blue }`
		remaining, ok := skipCSSAtRule(raw)
		if !ok {
			t.Fatal("skipCSSAtRule rejected a terminated statement at-rule")
		}
		if !strings.Contains(remaining, ".after") {
			t.Errorf("remaining = %q, want following qualified rule", remaining)
		}
	})

	t.Run("nested layer block preserves following qualified rule", func(t *testing.T) {
		markup := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
			<style>
				@layer outer {
					@layer inner { .shape { fill: red } }
				}
				.shape { fill: blue }
			</style>
			<rect class="shape" x="1" y="1" width="10" height="10" fill="black"/>
		</svg>`
		img, err := Render([]byte(markup), Options{Width: 12, Height: 12})
		if err != nil {
			t.Fatalf("Render(nested layer case): %v", err)
		}
		if got, want := img.RGBAAt(5, 5), (color.RGBA{B: 255, A: 255}); got != want {
			t.Errorf("center pixel = %#v, want %#v", got, want)
		}
	})
}


// L934: malformed declaration delimiters must be isolated without
// discarding valid declarations that follow at the next top-level semicolon.
func TestCSSDeclarationBlockMalformedDelimiterRecovery(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want []string
	}{
		{
			name: "mismatched parenthesis and bracket",
			raw:  `bad: fn([value)]; fill: red; stroke: blue`,
			want: []string{"", " fill: red", " stroke: blue"},
		},
		{
			name: "unmatched closing delimiter",
			raw:  `bad: value]); fill: red`,
			want: []string{"", " fill: red"},
		},
		{
			name: "balanced nesting beyond supported depth",
			raw:  "bad: fn(" + strings.Repeat("(", maxCSSNestingDepth+1) + "x" + strings.Repeat(")", maxCSSNestingDepth+1) + "); fill: red",
			want: []string{"", " fill: red"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := splitCSSDeclarations(tc.raw)
			if len(got) != len(tc.want) {
				t.Fatalf("splitCSSDeclarations() = %#v, want %#v", got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Errorf("declaration %d = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}

	t.Run("invalid declaration does not override later valid property", func(t *testing.T) {
		markup := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
			<style>.shape { fill: red; stroke: fn([broken)]; fill: blue }</style>
			<rect class="shape" x="1" y="1" width="10" height="10" fill="black"/>
		</svg>`
		img, err := Render([]byte(markup), Options{Width: 12, Height: 12})
		if err != nil {
			t.Fatalf("Render(malformed declaration recovery): %v", err)
		}
		if got, want := img.RGBAAt(5, 5), (color.RGBA{B: 255, A: 255}); got != want {
			t.Errorf("center pixel = %#v, want %#v", got, want)
		}
	})
}


// L935: escaped separators and quoted delimiters must not split CSS declarations.
func TestCSSDeclarationEscapedAndQuotedDelimiterBoundaries(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want []string
	}{
		{
			name: "escaped semicolon remains in declaration",
			raw:  `--token: first\;second; fill: red`,
			want: []string{`--token: first\;second`, " fill: red"},
		},
		{
			name: "semicolon and delimiters inside strings",
			raw:  `content: "a;([{}])"; fill: blue`,
			want: []string{`content: "a;([{}])"`, " fill: blue"},
		},
		{
			name: "escaped closing delimiter does not close nesting",
			raw:  `fill: fn(value\)); stroke: red`,
			want: []string{`fill: fn(value\))`, " stroke: red"},
		},
		{
			name: "unterminated function consumes remaining declaration input",
			raw:  `fill: fn(value; stroke: red`,
			want: []string{`fill: fn(value; stroke: red`},
		},
		{
			name: "unterminated string consumes remaining declaration input",
			raw:  "content: \"unterminated; fill: red",
			want: []string{"content: \"unterminated; fill: red"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := splitCSSDeclarations(tc.raw)
			if len(got) != len(tc.want) {
				t.Fatalf("splitCSSDeclarations() = %#v, want %#v", got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Errorf("declaration %d = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}

	if property, value, ok := splitCSSPropertyValue(`content\:label: prefix\:suffix`); !ok || property != `content\:label` || value != ` prefix\:suffix` {
		t.Errorf("splitCSSPropertyValue() = (%q, %q, %v), want escaped colons preserved", property, value, ok)
	}
}


// L936: property-name escapes and !important parsing preserve token boundaries.
func TestCSSPropertyEscapesAndImportantPriority(t *testing.T) {
	propertyCases := []struct {
		raw  string
		want string
		ok   bool
	}{
		{raw: "FILL", want: "fill", ok: true},
		{raw: "--ThemeColor", want: "--ThemeColor", ok: true},
		{raw: "--theme\\43 olor", want: "--themeColor", ok: true},
		{raw: "f\\69 ll", want: "fill", ok: true},
		{raw: "1fill", ok: false},
		{raw: "fill\\", ok: false},
	}
	for _, tc := range propertyCases {
		got, ok := decodeCSSPropertyName(tc.raw)
		if got != tc.want || ok != tc.ok {
			t.Errorf("decodeCSSPropertyName(%q) = (%q, %v), want (%q, %v)", tc.raw, got, ok, tc.want, tc.ok)
		}
	}

	priorityCases := []struct {
		name      string
		raw       string
		wantValue string
		important bool
	}{
		{name: "case insensitive keyword", raw: "red !IMPORTANT", wantValue: "red", important: true},
		{name: "escaped keyword", raw: `red !impor\74 ant`, wantValue: "red", important: true},
		{name: "priority whitespace", raw: "red ! important", wantValue: "red", important: true},
		{name: "bang inside string", raw: `"text !important"`, wantValue: `"text !important"`},
		{name: "bang inside function", raw: "fn(!important)", wantValue: "fn(!important)"},
		{name: "keyword is not trailing", raw: "red !important blue", wantValue: "red !important blue"},
		{name: "escaped bang is not priority marker", raw: `red \!important`, wantValue: `red \!important`},
	}
	for _, tc := range priorityCases {
		t.Run(tc.name, func(t *testing.T) {
			got, important := stripCSSImportantDeclaration(tc.raw)
			if got != tc.wantValue || important != tc.important {
				t.Errorf("stripCSSImportantDeclaration(%q) = (%q, %v), want (%q, %v)", tc.raw, got, important, tc.wantValue, tc.important)
			}
		})
	}
}


// L787: nested SVG viewport overflow follows the SVG/CSS initial, inherited,
// and explicit clipping values used by the geometry and raster traversals.
func TestNestedSVGViewportOverflowClippingValues(t *testing.T) {
	parent := &svgNode{name: "svg", attrs: map[string]string{"overflow": "hidden"}}
	visibleParent := &svgNode{name: "svg", attrs: map[string]string{"overflow": "visible"}}
	cases := []struct {
		name string
		node *svgNode
		want bool
	}{
		{name: "nested svg default clips", node: &svgNode{name: "svg"}, want: true},
		{name: "non viewport default is visible", node: &svgNode{name: "g"}, want: false},
		{name: "explicit visible", node: &svgNode{name: "svg", attrs: map[string]string{"overflow": "visible"}}, want: false},
		{name: "initial", node: &svgNode{name: "svg", attrs: map[string]string{"overflow": "initial"}}, want: false},
		{name: "unset", node: &svgNode{name: "svg", attrs: map[string]string{"overflow": "unset"}}, want: false},
		{name: "hidden", node: &svgNode{name: "svg", attrs: map[string]string{"overflow": "hidden"}}, want: true},
		{name: "scroll", node: &svgNode{name: "svg", attrs: map[string]string{"overflow": "scroll"}}, want: true},
		{name: "clip", node: &svgNode{name: "svg", attrs: map[string]string{"overflow": "clip"}}, want: true},
		{name: "auto is visible without scrolling", node: &svgNode{name: "svg", attrs: map[string]string{"overflow": "auto"}}, want: false},
		{name: "invalid value uses visible initial", node: &svgNode{name: "svg", attrs: map[string]string{"overflow": "sideways"}}, want: false},
		{name: "inherit hidden", node: &svgNode{name: "svg", attrs: map[string]string{"overflow": "inherit"}, parent: parent}, want: true},
		{name: "inherit visible", node: &svgNode{name: "svg", attrs: map[string]string{"overflow": "inherit"}, parent: visibleParent}, want: false},
		{name: "inherit without parent", node: &svgNode{name: "svg", attrs: map[string]string{"overflow": "inherit"}}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := nestedSVGViewportClipsOverflow(tc.node); got != tc.want {
				t.Errorf("nestedSVGViewportClipsOverflow() = %v, want %v", got, tc.want)
			}
		})
	}
}


// L788: nested viewport overflow clipping must be applied in viewport space
// before a transformed ancestor moves both the clip and descendant geometry.
func TestNestedSVGViewportOverflowRasterAndBoundsUnderTransformedParent(t *testing.T) {
	for _, tc := range []struct {
		name, overflow string
		clip bool
	}{
		{name: "omitted default", overflow: "", clip: true},
		{name: "visible", overflow: "visible", clip: false},
		{name: "hidden", overflow: "hidden", clip: true},
		{name: "auto", overflow: "auto", clip: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			overflowAttr := ""
			if tc.overflow != "" {
				overflowAttr = " overflow=\"" + tc.overflow + "\""
			}
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
				<g transform="translate(5 3)">
					<svg x="20" y="15" width="30" height="25" viewBox="0 0 30 25"` + overflowAttr + `>
						<rect x="-10" y="-10" width="50" height="45" fill="crimson"/>
					</svg>
				</g>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil {
				t.Fatalf("parseSVG(): %v", err)
			}
			bounds, err := nodeGeometryBoundsWithViewport(root, map[string]*svgNode{}, make(map[string]bool), 100, 80, 16, 16, nil)
			if err != nil {
				t.Fatalf("nodeGeometryBoundsWithViewport(): %v", err)
			}
			want := floatBounds{minX: 15, minY: 8, maxX: 65, maxY: 53, valid: true}
			if tc.clip {
				want = floatBounds{minX: 25, minY: 18, maxX: 55, maxY: 43, valid: true}
			}
			if !bounds.valid || math.Abs(bounds.minX-want.minX) > 1e-9 ||
				math.Abs(bounds.minY-want.minY) > 1e-9 ||
				math.Abs(bounds.maxX-want.maxX) > 1e-9 ||
				math.Abs(bounds.maxY-want.maxY) > 1e-9 {
				t.Fatalf("geometry bounds = %#v, want %#v", bounds, want)
			}

			img, err := Render([]byte(src), Options{Width: 100, Height: 80})
			if err != nil {
				t.Fatalf("Render(nested overflow viewport): %v", err)
			}
			inside := color.NRGBAModel.Convert(img.At(30, 25)).(color.NRGBA)
			if inside.R < 200 || inside.G > 80 || inside.B > 80 || inside.A < 240 {
				t.Errorf("interior pixel = %#v, want opaque crimson", inside)
			}
			outside := color.NRGBAModel.Convert(img.At(20, 20)).(color.NRGBA)
			if tc.clip && outside.A != 0 {
				t.Errorf("pixel outside transformed viewport clip = %#v, want transparent", outside)
			}
			if !tc.clip && (outside.R < 200 || outside.G > 80 || outside.B > 80 || outside.A < 240) {
				t.Errorf("visible overflow pixel = %#v, want opaque crimson", outside)
			}
		})
	}
}


// L789: transformed nested viewport clips remain aligned for rotation,
// non-uniform scale, fractional geometry, and cascaded CSS overflow.
func TestNestedSVGViewportOverflowUnderRotationAndNonUniformScale(t *testing.T) {
	transforms := []struct {
		name, transform string
	}{
		{name: "rotation", transform: "translate(55.25 12.5) rotate(27)"},
		{name: "non-uniform scale", transform: "translate(18.5 9.25) scale(1.7 0.65)"},
	}
	for _, tc := range transforms {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="140" height="110">
				<g transform="` + tc.transform + `">
					<svg x="12.25" y="8.5" width="30.5" height="24.25"
						viewBox="0 0 30.5 24.25" overflow="hidden">
						<rect x="-8" y="-6" width="48" height="38" fill="crimson"/>
					</svg>
				</g>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil {
				t.Fatalf("parseSVG(): %v", err)
			}
			bounds, err := nodeGeometryBoundsWithViewport(root, map[string]*svgNode{}, make(map[string]bool), 140, 110, 16, 16, nil)
			if err != nil {
				t.Fatalf("nodeGeometryBoundsWithViewport(): %v", err)
			}
			parentMatrix, err := parseTransformList(tc.transform)
			if err != nil {
				t.Fatalf("parseTransformList(): %v", err)
			}
			// The nested viewport clips its child to [0,0]-[30.5,24.25]
			// before the ancestor transform is applied.
			want := floatBounds{}
			for _, point := range [][2]float64{
				{12.25, 8.5}, {42.75, 8.5}, {42.75, 32.75}, {12.25, 32.75},
			} {
				x := parentMatrix.a*point[0] + parentMatrix.c*point[1] + parentMatrix.e
				y := parentMatrix.b*point[0] + parentMatrix.d*point[1] + parentMatrix.f
				want.addPoint(x, y)
			}
			if !bounds.valid || math.Abs(bounds.minX-want.minX) > 1e-8 ||
				math.Abs(bounds.minY-want.minY) > 1e-8 ||
				math.Abs(bounds.maxX-want.maxX) > 1e-8 ||
				math.Abs(bounds.maxY-want.maxY) > 1e-8 {
				t.Fatalf("transformed clipped bounds = %#v, want %#v", bounds, want)
			}

			img, err := Render([]byte(src), Options{Width: 140, Height: 110})
			if err != nil {
				t.Fatalf("Render(transformed fractional viewport): %v", err)
			}
			// Probe the transformed viewport center and a point just outside
			// its left edge, where the oversized child would otherwise paint.
			centerX := parentMatrix.a*27.5 + parentMatrix.c*20.625 + parentMatrix.e
			centerY := parentMatrix.b*27.5 + parentMatrix.d*20.625 + parentMatrix.f
			outX := parentMatrix.a*10.25 + parentMatrix.c*20.625 + parentMatrix.e
			outY := parentMatrix.b*10.25 + parentMatrix.d*20.625 + parentMatrix.f
			inside := color.NRGBAModel.Convert(img.At(int(math.Round(centerX)), int(math.Round(centerY)))).(color.NRGBA)
			if inside.R < 200 || inside.G > 80 || inside.B > 80 || inside.A < 240 {
				t.Errorf("transformed viewport interior = %#v, want opaque crimson", inside)
			}
			outside := color.NRGBAModel.Convert(img.At(int(math.Round(outX)), int(math.Round(outY)))).(color.NRGBA)
			if outside.A != 0 {
				t.Errorf("transformed viewport exterior = %#v, want transparent", outside)
			}
		})
	}
}

func TestNestedSVGViewportOverflowUsesCSSCascade(t *testing.T) {
	for _, tc := range []struct {
		name, cssOverflow, attributeOverflow string
		wantClip bool
	}{
		{name: "stylesheet hidden overrides visible attribute", cssOverflow: "hidden", attributeOverflow: "visible", wantClip: true},
		{name: "stylesheet visible overrides hidden attribute", cssOverflow: "visible", attributeOverflow: "hidden", wantClip: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60">
				<style>.viewport { overflow: ` + tc.cssOverflow + `; }</style>
				<svg class="viewport" x="20" y="15" width="30" height="25"
					viewBox="0 0 30 25" overflow="` + tc.attributeOverflow + `">
					<rect x="-10" y="-8" width="50" height="41" fill="crimson"/>
				</svg>
			</svg>`
			img, err := Render([]byte(src), Options{Width: 80, Height: 60})
			if err != nil {
				t.Fatalf("Render(CSS overflow cascade): %v", err)
			}
			outside := color.NRGBAModel.Convert(img.At(15, 20)).(color.NRGBA)
			if tc.wantClip && outside.A != 0 {
				t.Errorf("stylesheet hidden overflow pixel = %#v, want transparent", outside)
			}
			if !tc.wantClip && (outside.R < 200 || outside.G > 80 || outside.B > 80 || outside.A < 240) {
				t.Errorf("stylesheet visible overflow pixel = %#v, want opaque crimson", outside)
			}
		})
	}
}


// L790: stylesheet overflow cascade must drive geometry bounds as well as
// the raster clip, independently of a conflicting presentation attribute.
func TestNestedSVGViewportCSSOverflowCascadeGeometryBounds(t *testing.T) {
	for _, tc := range []struct {
		name, cssOverflow, attributeOverflow string
		want floatBounds
	}{
		{name: "stylesheet hidden wins", cssOverflow: "hidden", attributeOverflow: "visible",
			want: floatBounds{minX: 20, minY: 15, maxX: 50, maxY: 40, valid: true}},
		{name: "stylesheet visible wins", cssOverflow: "visible", attributeOverflow: "hidden",
			want: floatBounds{minX: 10, minY: 7, maxX: 60, maxY: 48, valid: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60">
				<style>.viewport { overflow: ` + tc.cssOverflow + `; }</style>
				<svg class="viewport" x="20" y="15" width="30" height="25"
					viewBox="0 0 30 25" overflow="` + tc.attributeOverflow + `">
					<rect x="-10" y="-8" width="50" height="41" fill="crimson"/>
				</svg>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil {
				t.Fatalf("parseSVG(): %v", err)
			}
			bounds, err := nodeGeometryBoundsWithViewport(root, map[string]*svgNode{}, make(map[string]bool), 80, 60, 16, 16, nil)
			if err != nil {
				t.Fatalf("nodeGeometryBoundsWithViewport(): %v", err)
			}
			if !bounds.valid || math.Abs(bounds.minX-tc.want.minX) > 1e-9 ||
				math.Abs(bounds.minY-tc.want.minY) > 1e-9 ||
				math.Abs(bounds.maxX-tc.want.maxX) > 1e-9 ||
				math.Abs(bounds.maxY-tc.want.maxY) > 1e-9 {
				t.Fatalf("geometry bounds = %#v, want %#v", bounds, tc.want)
			}

			img, err := Render([]byte(src), Options{Width: 80, Height: 60})
			if err != nil {
				t.Fatalf("Render(CSS overflow cascade): %v", err)
			}
			inside := color.NRGBAModel.Convert(img.At(35, 25)).(color.NRGBA)
			if inside.R < 200 || inside.G > 80 || inside.B > 80 || inside.A < 240 {
				t.Errorf("interior pixel = %#v, want opaque crimson", inside)
			}
			outside := color.NRGBAModel.Convert(img.At(15, 20)).(color.NRGBA)
			if tc.cssOverflow == "hidden" && outside.A != 0 {
				t.Errorf("hidden overflow exterior = %#v, want transparent", outside)
			}
			if tc.cssOverflow == "visible" && (outside.R < 200 || outside.G > 80 || outside.B > 80 || outside.A < 240) {
				t.Errorf("visible overflow exterior = %#v, want opaque crimson", outside)
			}
		})
	}
}


// L791: referenced non-zero-origin SVG viewports preserve meet/slice
// mapping, transformed clipping, geometry bounds, and raster output.
func TestUseNonZeroViewBoxMeetSliceUnderTransformedAncestor(t *testing.T) {
	for _, tc := range []struct {
		name, align string
	}{
		{name: "meet letterboxing", align: "xMidYMid meet"},
		{name: "slice viewport crop", align: "xMaxYMin slice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="150" height="120">
				<defs>
					<svg id="viewport-use-target" viewBox="10 20 60 30"
						preserveAspectRatio="` + tc.align + `">
						<rect x="5" y="15" width="70" height="40" fill="darkorange"/>
					</svg>
				</defs>
				<g transform="translate(48.5 18.25) rotate(19)">
					<use href="#viewport-use-target" x="12.25" y="9.5" width="42.5" height="38.25"/>
				</g>
			</svg>`
			expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="150" height="120">
				<g transform="translate(48.5 18.25) rotate(19)">
					<svg x="12.25" y="9.5" width="42.5" height="38.25"
						viewBox="10 20 60 30" preserveAspectRatio="` + tc.align + `">
						<rect x="5" y="15" width="70" height="40" fill="darkorange"/>
					</svg>
				</g>
			</svg>`

			geometryBounds := func(markup string) (floatBounds, error) {
				root, err := parseSVG(strings.NewReader(markup))
				if err != nil {
					return floatBounds{}, err
				}
				ids := make(map[string]*svgNode)
				var index func(*svgNode)
				index = func(n *svgNode) {
					if id := n.attrs["id"]; id != "" {
						ids[id] = n
					}
					for _, child := range n.children {
						index(child)
					}
				}
				index(root)
				return nodeGeometryBoundsWithViewport(root, ids, make(map[string]bool), 150, 120, 16, 16, nil)
			}
			gotBounds, err := geometryBounds(src)
			if err != nil {
				t.Fatalf("geometry bounds for Use: %v", err)
			}
			wantBounds, err := geometryBounds(expanded)
			if err != nil {
				t.Fatalf("geometry bounds for explicit viewport: %v", err)
			}
			if !gotBounds.valid || !wantBounds.valid ||
				math.Abs(gotBounds.minX-wantBounds.minX) > 1e-8 ||
				math.Abs(gotBounds.minY-wantBounds.minY) > 1e-8 ||
				math.Abs(gotBounds.maxX-wantBounds.maxX) > 1e-8 ||
				math.Abs(gotBounds.maxY-wantBounds.maxY) > 1e-8 {
				t.Fatalf("Use bounds = %#v, explicit viewport bounds = %#v", gotBounds, wantBounds)
			}

			gotImage, err := Render([]byte(src), Options{Width: 150, Height: 120})
			if err != nil {
				t.Fatalf("Render(Use): %v", err)
			}
			wantImage, err := Render([]byte(expanded), Options{Width: 150, Height: 120})
			if err != nil {
				t.Fatalf("Render(explicit viewport): %v", err)
			}
			for y := 0; y < 120; y++ {
				for x := 0; x < 150; x++ {
					if got, want := gotImage.RGBAAt(x, y), wantImage.RGBAAt(x, y); got != want {
						t.Fatalf("Use and explicit viewport differ at (%d,%d): got %#v, want %#v", x, y, got, want)
					}
				}
			}
		})
	}
}


// L792: root percentage geometry after a transformed Use viewport must use
// the root viewport basis, while referenced viewport overflow stays equivalent
// to an explicit nested-svg expansion.
func TestUseViewportOverflowAndRootPercentageSibling(t *testing.T) {
	for _, tc := range []struct {
		name, align, overflow string
	}{
		{name: "meet default overflow", align: "xMidYMid meet"},
		{name: "meet visible overflow", align: "xMidYMid meet", overflow: "visible"},
		{name: "slice default overflow", align: "xMaxYMin slice"},
		{name: "slice visible overflow", align: "xMaxYMin slice", overflow: "visible"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			overflowAttr := ""
			if tc.overflow != "" {
				overflowAttr = ` overflow="` + tc.overflow + `"`
			}
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="150" height="120">
				<defs>
					<svg id="viewport-overflow-target" viewBox="10 20 60 30"
						preserveAspectRatio="` + tc.align + `"` + overflowAttr + `>
						<rect x="5" y="15" width="70" height="40" fill="darkorange"/>
					</svg>
				</defs>
				<g transform="translate(48.5 18.25) rotate(19)">
					<use href="#viewport-overflow-target" x="12.25" y="9.5" width="42.5" height="38.25"/>
				</g>
				<rect x="90%" y="90%" width="10%" height="10%" fill="royalblue"/>
			</svg>`
			expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="150" height="120">
				<g transform="translate(48.5 18.25) rotate(19)">
					<svg x="12.25" y="9.5" width="42.5" height="38.25"
						viewBox="10 20 60 30" preserveAspectRatio="` + tc.align + `"` + overflowAttr + `>
						<rect x="5" y="15" width="70" height="40" fill="darkorange"/>
					</svg>
				</g>
				<rect x="90%" y="90%" width="10%" height="10%" fill="royalblue"/>
			</svg>`

			parseBounds := func(markup string) (floatBounds, error) {
				root, err := parseSVG(strings.NewReader(markup))
				if err != nil {
					return floatBounds{}, err
				}
				return nodeGeometryBoundsWithViewport(root, map[string]*svgNode{}, make(map[string]bool), 150, 120, 16, 16, nil)
			}
			gotBounds, err := parseBounds(src)
			if err != nil {
				t.Fatalf("geometry bounds for Use: %v", err)
			}
			wantBounds, err := parseBounds(expanded)
			if err != nil {
				t.Fatalf("geometry bounds for explicit viewport: %v", err)
			}
			if !gotBounds.valid || !wantBounds.valid ||
				math.Abs(gotBounds.minX-wantBounds.minX) > 1e-8 ||
				math.Abs(gotBounds.minY-wantBounds.minY) > 1e-8 ||
				math.Abs(gotBounds.maxX-wantBounds.maxX) > 1e-8 ||
				math.Abs(gotBounds.maxY-wantBounds.maxY) > 1e-8 {
				t.Fatalf("Use bounds = %#v, explicit viewport bounds = %#v", gotBounds, wantBounds)
			}

			gotImage, err := Render([]byte(src), Options{Width: 150, Height: 120})
			if err != nil {
				t.Fatalf("Render(Use): %v", err)
			}
			wantImage, err := Render([]byte(expanded), Options{Width: 150, Height: 120})
			if err != nil {
				t.Fatalf("Render(explicit viewport): %v", err)
			}
			for y := 0; y < 120; y++ {
				for x := 0; x < 150; x++ {
					if got, want := gotImage.RGBAAt(x, y), wantImage.RGBAAt(x, y); got != want {
						t.Fatalf("Use and explicit viewport differ at (%d,%d): got %#v, want %#v", x, y, got, want)
					}
				}
			}
			rootSibling := gotImage.RGBAAt(145, 115)
			if rootSibling.B == 0 || rootSibling.A == 0 {
				t.Errorf("root percentage sibling must paint at root viewport coordinates, got %#v", rootSibling)
			}
		})
	}
}


// L793: percentage-valued Use viewport geometry and preserveAspectRatio=none
// must match an explicitly expanded nested SVG under the same ancestor.
func TestUsePercentageViewportPreserveAspectRatioNone(t *testing.T) {
	for _, tc := range []struct {
		name, align string
	}{
		{name: "none non-zero origin", align: "none"},
		{name: "meet non-zero origin", align: "xMidYMid meet"},
		{name: "slice non-zero origin", align: "xMaxYMin slice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="160" height="120">
				<defs>
					<svg id="percentage-use-target" viewBox="-12 7 48 24"
						preserveAspectRatio="` + tc.align + `">
						<rect x="-18" y="1" width="60" height="36" fill="seagreen"/>
					</svg>
				</defs>
				<g transform="translate(8.5 6.25) scale(1.1 0.9)">
					<use href="#percentage-use-target" x="10%" y="12.5%" width="35%" height="45%"/>
				</g>
			</svg>`
			expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="160" height="120">
				<g transform="translate(8.5 6.25) scale(1.1 0.9)">
					<svg x="10%" y="12.5%" width="35%" height="45%"
						viewBox="-12 7 48 24" preserveAspectRatio="` + tc.align + `">
						<rect x="-18" y="1" width="60" height="36" fill="seagreen"/>
					</svg>
				</g>
			</svg>`

			parseBounds := func(markup string) (floatBounds, error) {
				root, err := parseSVG(strings.NewReader(markup))
				if err != nil {
					return floatBounds{}, err
				}
				return nodeGeometryBoundsWithViewport(root, map[string]*svgNode{}, make(map[string]bool), 160, 120, 16, 16, nil)
			}
			gotBounds, err := parseBounds(src)
			if err != nil {
				t.Fatalf("geometry bounds for percentage Use: %v", err)
			}
			wantBounds, err := parseBounds(expanded)
			if err != nil {
				t.Fatalf("geometry bounds for percentage viewport: %v", err)
			}
			if !gotBounds.valid || !wantBounds.valid ||
				math.Abs(gotBounds.minX-wantBounds.minX) > 1e-8 ||
				math.Abs(gotBounds.minY-wantBounds.minY) > 1e-8 ||
				math.Abs(gotBounds.maxX-wantBounds.maxX) > 1e-8 ||
				math.Abs(gotBounds.maxY-wantBounds.maxY) > 1e-8 {
				t.Fatalf("percentage Use bounds = %#v, explicit viewport bounds = %#v", gotBounds, wantBounds)
			}

			gotImage, err := Render([]byte(src), Options{Width: 160, Height: 120})
			if err != nil {
				t.Fatalf("Render(percentage Use): %v", err)
			}
			wantImage, err := Render([]byte(expanded), Options{Width: 160, Height: 120})
			if err != nil {
				t.Fatalf("Render(explicit percentage viewport): %v", err)
			}
			for y := 0; y < 120; y++ {
				for x := 0; x < 160; x++ {
					if got, want := gotImage.RGBAAt(x, y), wantImage.RGBAAt(x, y); got != want {
						t.Fatalf("percentage Use and explicit viewport differ at (%d,%d): got %#v, want %#v", x, y, got, want)
					}
				}
			}
		})
	}
}


// L794: percentage-valued Use dimensions inside a nested SVG must resolve
// against that nested viewport, then restore the root basis for later siblings.
func TestUsePercentageViewportInsideNestedSVGRestoresRootBasis(t *testing.T) {
	for _, tc := range []struct {
		name, align string
	}{
		{name: "meet", align: "xMidYMid meet"},
		{name: "slice", align: "xMaxYMin slice"},
		{name: "none", align: "none"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="180" height="140">
				<defs>
					<svg id="nested-percentage-target" viewBox="-8 6 40 24"
						preserveAspectRatio="` + tc.align + `">
						<rect x="-14" y="0" width="52" height="36" fill="darkslateblue"/>
					</svg>
				</defs>
				<svg x="20" y="15" width="100" height="80" viewBox="0 0 100 80">
					<g transform="translate(3.5 2.25) rotate(7)">
						<use href="#nested-percentage-target" x="12%" y="10%"
							width="55%" height="60%"/>
					</g>
				</svg>
				<rect x="90%" y="90%" width="10%" height="10%" fill="royalblue"/>
			</svg>`
			expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="180" height="140">
				<svg x="20" y="15" width="100" height="80" viewBox="0 0 100 80">
					<g transform="translate(3.5 2.25) rotate(7)">
						<svg x="12%" y="10%" width="55%" height="60%"
							viewBox="-8 6 40 24" preserveAspectRatio="` + tc.align + `">
							<rect x="-14" y="0" width="52" height="36" fill="darkslateblue"/>
						</svg>
					</g>
				</svg>
				<rect x="90%" y="90%" width="10%" height="10%" fill="royalblue"/>
			</svg>`

			parseBounds := func(markup string) (floatBounds, error) {
				root, err := parseSVG(strings.NewReader(markup))
				if err != nil {
					return floatBounds{}, err
				}
				return nodeGeometryBoundsWithViewport(root, map[string]*svgNode{}, make(map[string]bool), 180, 140, 16, 16, nil)
			}
			gotBounds, err := parseBounds(src)
			if err != nil {
				t.Fatalf("geometry bounds for nested Use: %v", err)
			}
			wantBounds, err := parseBounds(expanded)
			if err != nil {
				t.Fatalf("geometry bounds for explicit nested viewport: %v", err)
			}
			if !gotBounds.valid || !wantBounds.valid ||
				math.Abs(gotBounds.minX-wantBounds.minX) > 1e-8 ||
				math.Abs(gotBounds.minY-wantBounds.minY) > 1e-8 ||
				math.Abs(gotBounds.maxX-wantBounds.maxX) > 1e-8 ||
				math.Abs(gotBounds.maxY-wantBounds.maxY) > 1e-8 {
				t.Fatalf("nested Use bounds = %#v, explicit expansion = %#v", gotBounds, wantBounds)
			}

			gotImage, err := Render([]byte(src), Options{Width: 180, Height: 140})
			if err != nil {
				t.Fatalf("Render(nested Use): %v", err)
			}
			wantImage, err := Render([]byte(expanded), Options{Width: 180, Height: 140})
			if err != nil {
				t.Fatalf("Render(explicit nested viewport): %v", err)
			}
			for y := 0; y < 140; y++ {
				for x := 0; x < 180; x++ {
					if got, want := gotImage.RGBAAt(x, y), wantImage.RGBAAt(x, y); got != want {
						t.Fatalf("nested Use and explicit viewport differ at (%d,%d): got %#v, want %#v", x, y, got, want)
					}
				}
			}
			rootSibling := gotImage.RGBAAt(172, 134)
			if rootSibling.B == 0 || rootSibling.A == 0 {
				t.Errorf("root percentage sibling must use root viewport basis, got %#v", rootSibling)
			}
		})
	}
}


// L795: percentage viewport state must remain local to nested SVG traversal
// and must not depend on whether percentage siblings precede or follow Use.
func TestNestedPercentageViewportTraversalOrderAroundUse(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="150">
		<defs>
			<svg id="traversal-order-target" viewBox="-5 10 30 20"
				preserveAspectRatio="xMidYMid meet">
				<rect x="-10" y="5" width="40" height="30" fill="darkorange"/>
			</svg>
		</defs>
		<rect x="2%" y="2%" width="6%" height="6%" fill="crimson"/>
		<svg x="10%" y="12%" width="70%" height="65%" viewBox="-20 5 140 90">
			<rect x="5%" y="8%" width="12%" height="15%" fill="seagreen"/>
			<use href="#traversal-order-target" x="22%" y="18%" width="38%" height="42%"/>
			<rect x="72%" y="68%" width="18%" height="20%" fill="purple"/>
		</svg>
		<rect x="90%" y="90%" width="8%" height="8%" fill="royalblue"/>
	</svg>`
	expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="150">
		<rect x="2%" y="2%" width="6%" height="6%" fill="crimson"/>
		<svg x="10%" y="12%" width="70%" height="65%" viewBox="-20 5 140 90">
			<rect x="5%" y="8%" width="12%" height="15%" fill="seagreen"/>
			<svg x="22%" y="18%" width="38%" height="42%"
				viewBox="-5 10 30 20" preserveAspectRatio="xMidYMid meet">
				<rect x="-10" y="5" width="40" height="30" fill="darkorange"/>
			</svg>
			<rect x="72%" y="68%" width="18%" height="20%" fill="purple"/>
		</svg>
		<rect x="90%" y="90%" width="8%" height="8%" fill="royalblue"/>
	</svg>`

	parseBounds := func(markup string) (floatBounds, error) {
		root, err := parseSVG(strings.NewReader(markup))
		if err != nil {
			return floatBounds{}, err
		}
		return nodeGeometryBoundsWithViewport(root, map[string]*svgNode{}, make(map[string]bool), 200, 150, 16, 16, nil)
	}
	gotBounds, err := parseBounds(src)
	if err != nil {
		t.Fatalf("geometry bounds for nested Use: %v", err)
	}
	wantBounds, err := parseBounds(expanded)
	if err != nil {
		t.Fatalf("geometry bounds for explicit nested viewport: %v", err)
	}
	if !gotBounds.valid || !wantBounds.valid ||
		math.Abs(gotBounds.minX-wantBounds.minX) > 1e-8 ||
		math.Abs(gotBounds.minY-wantBounds.minY) > 1e-8 ||
		math.Abs(gotBounds.maxX-wantBounds.maxX) > 1e-8 ||
		math.Abs(gotBounds.maxY-wantBounds.maxY) > 1e-8 {
		t.Fatalf("nested Use bounds = %#v, explicit expansion = %#v", gotBounds, wantBounds)
	}

	gotImage, err := Render([]byte(src), Options{Width: 200, Height: 150})
	if err != nil {
		t.Fatalf("Render(nested Use): %v", err)
	}
	wantImage, err := Render([]byte(expanded), Options{Width: 200, Height: 150})
	if err != nil {
		t.Fatalf("Render(explicit nested viewport): %v", err)
	}
	for y := 0; y < 150; y++ {
		for x := 0; x < 200; x++ {
			if got, want := gotImage.RGBAAt(x, y), wantImage.RGBAAt(x, y); got != want {
				t.Fatalf("nested Use and explicit expansion differ at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
	for _, point := range []struct {
		x, y int
		name string
	}{
		{x: 5, y: 5, name: "root percentage sibling before nested viewport"},
		{x: 190, y: 140, name: "root percentage sibling after nested viewport"},
	} {
		pixel := gotImage.RGBAAt(point.x, point.y)
		if pixel.A == 0 {
			t.Errorf("%s did not paint at root viewport coordinates: %#v", point.name, pixel)
		}
	}
}


// L796: percentage geometry in a nested viewport with a non-zero viewBox
// origin must use that viewport's user coordinate system under outer transforms.
func TestNestedViewportPercentageGeometryNonZeroViewBoxUnderTransform(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="220" height="160">
		<svg x="18" y="14" width="150" height="100" viewBox="-30 12 120 50"
			preserveAspectRatio="xMidYMid meet">
			<g transform="translate(4.5 3.25) rotate(11)">
				<rect x="10%" y="15%" width="35%" height="40%" fill="tomato"/>
			</g>
		</svg>
	</svg>`
	expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="220" height="160">
		<g transform="translate(18 14)">
			<svg width="150" height="100" viewBox="-30 12 120 50"
				preserveAspectRatio="xMidYMid meet">
				<g transform="translate(4.5 3.25) rotate(11)">
					<rect x="10%" y="15%" width="35%" height="40%" fill="tomato"/>
				</g>
			</svg>
		</g>
	</svg>`

	parseBounds := func(markup string) (floatBounds, error) {
		root, err := parseSVG(strings.NewReader(markup))
		if err != nil {
			return floatBounds{}, err
		}
		return nodeGeometryBoundsWithViewport(root, map[string]*svgNode{}, make(map[string]bool), 220, 160, 16, 16, nil)
	}
	gotBounds, err := parseBounds(src)
	if err != nil {
		t.Fatalf("geometry bounds for nested percentage viewport: %v", err)
	}
	wantBounds, err := parseBounds(expanded)
	if err != nil {
		t.Fatalf("geometry bounds for explicit transformed viewport: %v", err)
	}
	if !gotBounds.valid || !wantBounds.valid ||
		math.Abs(gotBounds.minX-wantBounds.minX) > 1e-8 ||
		math.Abs(gotBounds.minY-wantBounds.minY) > 1e-8 ||
		math.Abs(gotBounds.maxX-wantBounds.maxX) > 1e-8 ||
		math.Abs(gotBounds.maxY-wantBounds.maxY) > 1e-8 {
		t.Fatalf("nested percentage bounds = %#v, explicit expansion = %#v", gotBounds, wantBounds)
	}

	gotImage, err := Render([]byte(src), Options{Width: 220, Height: 160})
	if err != nil {
		t.Fatalf("Render(nested percentage viewport): %v", err)
	}
	wantImage, err := Render([]byte(expanded), Options{Width: 220, Height: 160})
	if err != nil {
		t.Fatalf("Render(explicit transformed viewport): %v", err)
	}
	for y := 0; y < 160; y++ {
		for x := 0; x < 220; x++ {
			if got, want := gotImage.RGBAAt(x, y), wantImage.RGBAAt(x, y); got != want {
				t.Fatalf("nested percentage viewport differs from explicit expansion at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
}


// L797: percentage geometry must resolve in the innermost viewBox coordinate
// system when outer and inner viewport aspect ratios differ.
func TestNestedViewportPercentageGeometryAcrossAspectRatios(t *testing.T) {
	for _, tc := range []struct {
		name, outerPAR, innerPAR string
	}{
		{name: "outer meet inner slice", outerPAR: "xMidYMid meet", innerPAR: "xMaxYMin slice"},
		{name: "outer slice inner meet", outerPAR: "xMinYMax slice", innerPAR: "xMidYMid meet"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="180">
				<svg x="12" y="9" width="190" height="135" viewBox="-40 10 120 80"
					preserveAspectRatio="` + tc.outerPAR + `">
					<svg x="15%" y="12%" width="62%" height="58%"
						viewBox="25 -15 30 90" preserveAspectRatio="` + tc.innerPAR + `">
						<rect x="8%" y="12%" width="72%" height="65%" fill="mediumseagreen"/>
						<circle cx="55%" cy="48%" r="9%" fill="goldenrod"/>
					</svg>
				</svg>
			</svg>`
			expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="180">
				<g transform="translate(12 9)">
					<svg width="190" height="135" viewBox="-40 10 120 80"
						preserveAspectRatio="` + tc.outerPAR + `">
						<svg x="15%" y="12%" width="62%" height="58%"
							viewBox="25 -15 30 90" preserveAspectRatio="` + tc.innerPAR + `">
							<rect x="8%" y="12%" width="72%" height="65%" fill="mediumseagreen"/>
							<circle cx="55%" cy="48%" r="9%" fill="goldenrod"/>
						</svg>
					</svg>
				</g>
			</svg>`

			parseBounds := func(markup string) (floatBounds, error) {
				root, err := parseSVG(strings.NewReader(markup))
				if err != nil {
					return floatBounds{}, err
				}
				return nodeGeometryBoundsWithViewport(root, map[string]*svgNode{}, make(map[string]bool), 240, 180, 16, 16, nil)
			}
			gotBounds, err := parseBounds(src)
			if err != nil {
				t.Fatalf("geometry bounds for nested viewports: %v", err)
			}
			wantBounds, err := parseBounds(expanded)
			if err != nil {
				t.Fatalf("geometry bounds for expanded viewports: %v", err)
			}
			if !gotBounds.valid || !wantBounds.valid ||
				math.Abs(gotBounds.minX-wantBounds.minX) > 1e-8 ||
				math.Abs(gotBounds.minY-wantBounds.minY) > 1e-8 ||
				math.Abs(gotBounds.maxX-wantBounds.maxX) > 1e-8 ||
				math.Abs(gotBounds.maxY-wantBounds.maxY) > 1e-8 {
				t.Fatalf("nested viewport bounds = %#v, expanded bounds = %#v", gotBounds, wantBounds)
			}

			gotImage, err := Render([]byte(src), Options{Width: 240, Height: 180})
			if err != nil {
				t.Fatalf("Render(nested viewports): %v", err)
			}
			wantImage, err := Render([]byte(expanded), Options{Width: 240, Height: 180})
			if err != nil {
				t.Fatalf("Render(expanded viewports): %v", err)
			}
			for y := 0; y < 180; y++ {
				for x := 0; x < 240; x++ {
					if got, want := gotImage.RGBAAt(x, y), wantImage.RGBAAt(x, y); got != want {
						t.Fatalf("nested viewports differ from expansion at (%d,%d): got %#v, want %#v", x, y, got, want)
					}
				}
			}
		})
	}
}


// L798: percentage geometry and viewport clipping remain equivalent when
// either nested viewport uses non-uniform viewBox scaling.
func TestNestedViewportPercentageGeometryNoneAndOverflowClipping(t *testing.T) {
	for _, tc := range []struct {
		name, outerPAR, innerPAR, overflow string
	}{
		{name: "outer none inner meet clipped", outerPAR: "none", innerPAR: "xMidYMid meet", overflow: "hidden"},
		{name: "outer meet inner none visible", outerPAR: "xMidYMid meet", innerPAR: "none", overflow: "visible"},
		{name: "outer slice inner none clipped", outerPAR: "xMaxYMin slice", innerPAR: "none", overflow: "hidden"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			overflowAttr := ""
			if tc.overflow != "" {
				overflowAttr = ` overflow="` + tc.overflow + `"`
			}
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="230" height="170">
				<svg x="16" y="11" width="180" height="130" viewBox="-35 8 110 75"
					preserveAspectRatio="` + tc.outerPAR + `">
					<svg x="12%" y="9%" width="68%" height="72%"
						viewBox="18 -22 28 84" preserveAspectRatio="` + tc.innerPAR + `"` + overflowAttr + `>
						<rect x="-12%" y="-8%" width="125%" height="118%" fill="darkcyan"/>
						<circle cx="55%" cy="48%" r="12%" fill="orange"/>
					</svg>
				</svg>
			</svg>`
			expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="230" height="170">
				<g transform="translate(16 11)">
					<svg width="180" height="130" viewBox="-35 8 110 75"
						preserveAspectRatio="` + tc.outerPAR + `">
						<svg x="12%" y="9%" width="68%" height="72%"
							viewBox="18 -22 28 84" preserveAspectRatio="` + tc.innerPAR + `"` + overflowAttr + `>
							<rect x="-12%" y="-8%" width="125%" height="118%" fill="darkcyan"/>
							<circle cx="55%" cy="48%" r="12%" fill="orange"/>
						</svg>
					</svg>
				</g>
			</svg>`

			parseBounds := func(markup string) (floatBounds, error) {
				root, err := parseSVG(strings.NewReader(markup))
				if err != nil {
					return floatBounds{}, err
				}
				return nodeGeometryBoundsWithViewport(root, map[string]*svgNode{}, make(map[string]bool), 230, 170, 16, 16, nil)
			}
			gotBounds, err := parseBounds(src)
			if err != nil {
				t.Fatalf("geometry bounds for nested percentage clipping: %v", err)
			}
			wantBounds, err := parseBounds(expanded)
			if err != nil {
				t.Fatalf("geometry bounds for expanded percentage clipping: %v", err)
			}
			if !gotBounds.valid || !wantBounds.valid ||
				math.Abs(gotBounds.minX-wantBounds.minX) > 1e-8 ||
				math.Abs(gotBounds.minY-wantBounds.minY) > 1e-8 ||
				math.Abs(gotBounds.maxX-wantBounds.maxX) > 1e-8 ||
				math.Abs(gotBounds.maxY-wantBounds.maxY) > 1e-8 {
				t.Fatalf("nested clipping bounds = %#v, expanded bounds = %#v", gotBounds, wantBounds)
			}

			gotImage, err := Render([]byte(src), Options{Width: 230, Height: 170})
			if err != nil {
				t.Fatalf("Render(nested percentage clipping): %v", err)
			}
			wantImage, err := Render([]byte(expanded), Options{Width: 230, Height: 170})
			if err != nil {
				t.Fatalf("Render(expanded percentage clipping): %v", err)
			}
			for y := 0; y < 170; y++ {
				for x := 0; x < 230; x++ {
					if got, want := gotImage.RGBAAt(x, y), wantImage.RGBAAt(x, y); got != want {
						t.Fatalf("nested percentage clipping differs at (%d,%d): got %#v, want %#v", x, y, got, want)
					}
				}
			}
		})
	}
}


// L799: nested viewports both using non-uniform viewBox scaling must retain
// percentage geometry and overflow clipping under fractional ancestor transforms.
func TestNestedViewportPercentageGeometryBothNoneUnderTransform(t *testing.T) {
	for _, tc := range []struct {
		name, overflow string
	}{
		{name: "hidden overflow", overflow: "hidden"},
		{name: "visible overflow", overflow: "visible"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="175">
				<g transform="translate(7.5 5.25) rotate(8 90 65) scale(1.08 0.93)">
					<svg x="13.5" y="9.25" width="176.5" height="124.75"
						viewBox="-32.5 7.25 105 72" preserveAspectRatio="none">
						<svg x="11%" y="13%" width="71%" height="69%"
							viewBox="19.5 -21.25 31 86" preserveAspectRatio="none"
							overflow="` + tc.overflow + `">
							<rect x="-15%" y="-9%" width="132%" height="121%" fill="teal"/>
							<circle cx="53%" cy="47%" r="13%" fill="coral"/>
						</svg>
					</svg>
				</g>
			</svg>`
			expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="175">
				<g transform="translate(7.5 5.25) rotate(8 90 65) scale(1.08 0.93)">
					<g transform="translate(13.5 9.25)">
						<svg width="176.5" height="124.75"
							viewBox="-32.5 7.25 105 72" preserveAspectRatio="none">
							<svg x="11%" y="13%" width="71%" height="69%"
								viewBox="19.5 -21.25 31 86" preserveAspectRatio="none"
								overflow="` + tc.overflow + `">
								<rect x="-15%" y="-9%" width="132%" height="121%" fill="teal"/>
								<circle cx="53%" cy="47%" r="13%" fill="coral"/>
							</svg>
						</svg>
					</g>
				</g>
			</svg>`

			parseBounds := func(markup string) (floatBounds, error) {
				root, err := parseSVG(strings.NewReader(markup))
				if err != nil {
					return floatBounds{}, err
				}
				return nodeGeometryBoundsWithViewport(root, map[string]*svgNode{}, make(map[string]bool), 240, 175, 16, 16, nil)
			}
			gotBounds, err := parseBounds(src)
			if err != nil {
				t.Fatalf("geometry bounds for nested none viewports: %v", err)
			}
			wantBounds, err := parseBounds(expanded)
			if err != nil {
				t.Fatalf("geometry bounds for expanded none viewports: %v", err)
			}
			if !gotBounds.valid || !wantBounds.valid ||
				math.Abs(gotBounds.minX-wantBounds.minX) > 1e-8 ||
				math.Abs(gotBounds.minY-wantBounds.minY) > 1e-8 ||
				math.Abs(gotBounds.maxX-wantBounds.maxX) > 1e-8 ||
				math.Abs(gotBounds.maxY-wantBounds.maxY) > 1e-8 {
				t.Fatalf("nested none viewport bounds = %#v, expanded bounds = %#v", gotBounds, wantBounds)
			}

			gotImage, err := Render([]byte(src), Options{Width: 240, Height: 175})
			if err != nil {
				t.Fatalf("Render(nested none viewports): %v", err)
			}
			wantImage, err := Render([]byte(expanded), Options{Width: 240, Height: 175})
			if err != nil {
				t.Fatalf("Render(expanded none viewports): %v", err)
			}
			for y := 0; y < 175; y++ {
				for x := 0; x < 240; x++ {
					if got, want := gotImage.RGBAAt(x, y), wantImage.RGBAAt(x, y); got != want {
						t.Fatalf("nested none viewports differ at (%d,%d): got %#v, want %#v", x, y, got, want)
					}
				}
			}
		})
	}
}


// L800: nested viewport clipping under a non-commuting ancestor transform list
// must not alter percentage geometry in root-level siblings.
func TestNestedViewportOverflowTransformOrderPreservesRootPercentageBasis(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="210" height="155">
		<rect x="3%" y="4%" width="8%" height="9%" fill="crimson"/>
		<g transform="translate(13.5 8.25) rotate(17 70 48) scale(1.12 0.86)">
			<svg x="18.5" y="12.25" width="126.5" height="91.75"
				viewBox="-18 6 84 52" preserveAspectRatio="xMaxYMin meet"
				overflow="hidden">
				<rect x="-25%" y="-18%" width="150%" height="145%" fill="darkslateblue"/>
			</svg>
		</g>
		<rect x="87%" y="86%" width="10%" height="11%" fill="royalblue"/>
	</svg>`
	expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="210" height="155">
		<rect x="3%" y="4%" width="8%" height="9%" fill="crimson"/>
		<g transform="translate(13.5 8.25) rotate(17 70 48) scale(1.12 0.86)">
			<g transform="translate(18.5 12.25)">
				<svg width="126.5" height="91.75"
					viewBox="-18 6 84 52" preserveAspectRatio="xMaxYMin meet"
					overflow="hidden">
					<rect x="-25%" y="-18%" width="150%" height="145%" fill="darkslateblue"/>
				</svg>
			</g>
		</g>
		<rect x="87%" y="86%" width="10%" height="11%" fill="royalblue"/>
	</svg>`

	parseBounds := func(markup string) (floatBounds, error) {
		root, err := parseSVG(strings.NewReader(markup))
		if err != nil {
			return floatBounds{}, err
		}
		return nodeGeometryBoundsWithViewport(root, map[string]*svgNode{}, make(map[string]bool), 210, 155, 16, 16, nil)
	}
	gotBounds, err := parseBounds(src)
	if err != nil {
		t.Fatalf("geometry bounds for nested viewport: %v", err)
	}
	wantBounds, err := parseBounds(expanded)
	if err != nil {
		t.Fatalf("geometry bounds for explicit nested viewport: %v", err)
	}
	if !gotBounds.valid || !wantBounds.valid ||
		math.Abs(gotBounds.minX-wantBounds.minX) > 1e-8 ||
		math.Abs(gotBounds.minY-wantBounds.minY) > 1e-8 ||
		math.Abs(gotBounds.maxX-wantBounds.maxX) > 1e-8 ||
		math.Abs(gotBounds.maxY-wantBounds.maxY) > 1e-8 {
		t.Fatalf("nested viewport bounds = %#v, explicit expansion = %#v", gotBounds, wantBounds)
	}

	gotImage, err := Render([]byte(src), Options{Width: 210, Height: 155})
	if err != nil {
		t.Fatalf("Render(nested viewport): %v", err)
	}
	wantImage, err := Render([]byte(expanded), Options{Width: 210, Height: 155})
	if err != nil {
		t.Fatalf("Render(explicit nested viewport): %v", err)
	}
	for y := 0; y < 155; y++ {
		for x := 0; x < 210; x++ {
			if got, want := gotImage.RGBAAt(x, y), wantImage.RGBAAt(x, y); got != want {
				t.Fatalf("nested viewport differs from expansion at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
	for _, point := range []struct {
		x, y int
		name string
	}{
		{x: 8, y: 8, name: "root percentage sibling before nested viewport"},
		{x: 195, y: 145, name: "root percentage sibling after nested viewport"},
	} {
		if pixel := gotImage.RGBAAt(point.x, point.y); pixel.A == 0 {
			t.Errorf("%s did not paint in root viewport coordinates: %#v", point.name, pixel)
		}
	}
}


// L801: CSS transform cascade and transform-origin on a nested SVG viewport
// must not move overflow paint beyond its viewport clip before ancestor filters.
func TestNestedSVGViewportCSSTransformCascadeOriginClipsBeforeAncestorFilter(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="124" height="92">
		<defs>
			<filter id="viewport-ancestor-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="124" height="92">
				<feGaussianBlur stdDeviation="1.2"/>
			</filter>
		</defs>
		<style>
			.nested {
				transform-box: view-box;
				transform-origin: 50% 50%;
				transform: rotate(19deg) translate(2.5px, -1.75px);
			}
		</style>
		<rect x="2%" y="3%" width="8%" height="9%" fill="crimson"/>
		<g transform="translate(5.5 4.25) rotate(7 48 35)"
			filter="url(#viewport-ancestor-filter)">
			<svg class="nested" x="25.5" y="14.25" width="43.5" height="31.75"
				viewBox="-4.5 2.25 32 21" preserveAspectRatio="none"
				overflow="hidden" transform="translate(40 30)">
				<rect x="%s" y="%s" width="%s" height="%s" fill="purple"/>
			</svg>
		</g>
	</svg>`
	render := func(x, y, width, height string) *image.RGBA {
		t.Helper()
		markup := fmt.Sprintf(document, x, y, width, height)
		img, err := Render([]byte(markup), Options{Width: 124, Height: 92})
		if err != nil {
			t.Fatalf("Render(CSS transformed nested viewport): %v", err)
		}
		return img
	}

	overflowing := render("-15", "-8", "55", "38")
	viewportContained := render("-4.5", "2.25", "32", "21")
	if !bytes.Equal(overflowing.Pix, viewportContained.Pix) {
		t.Fatal("CSS transform cascade/origin or nested viewport clipping changed ancestor-filter output when only out-of-viewport paint was added")
	}
	for _, point := range []struct {
		x, y int
		name string
	}{
		{x: 6, y: 6, name: "root percentage sibling before filtered viewport"},
		{x: 116, y: 85, name: "root percentage sibling after filtered viewport"},
	} {
		if pixel := overflowing.RGBAAt(point.x, point.y); pixel.A == 0 {
			t.Errorf("%s did not paint at root viewport coordinates: %#v", point.name, pixel)
		}
	}
}

 
// L946: clip:rect() clips nested SVG content in viewBox user coordinates and
// participates in CSS cascade rather than being treated as overflow.
func TestSVG11ClipRectNestedSVGUserSpaceAndCSSCascade(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="24">
		<style>.legacy-clip { clip: rect(2, 5, 12, -5); }</style>
		<svg x="10" y="5" width="20" height="10" viewBox="-5 2 20 10"
			preserveAspectRatio="none" overflow="visible" clip="rect(2, 15, 12, -5)"
			class="legacy-clip">
			<rect x="-5" y="2" width="20" height="10" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 48, Height: 24})
	if err != nil { t.Fatalf("Render(SVG 1.1 clip rect): %v", err) }
	for _, point := range [][2]int{{12, 8}, {18, 12}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.A < 240 { t.Errorf("clip interior %v = %#v, want opaque red", point, got) }
	}
	for _, point := range [][2]int{{8, 8}, {26, 8}, {18, 4}, {18, 18}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 { t.Errorf("clip exterior %v = %#v, want transparent", point, got) }
	}
}

// L946: clip:rect() composes with overflow:hidden and the nested SVG element
// transform; it must not leak content outside either clipping region.
func TestSVG11ClipRectIntersectsOverflowAfterTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="28">
		<svg x="10" y="5" width="20" height="10" viewBox="0 0 20 10"
			preserveAspectRatio="none" overflow="hidden" transform="translate(3 0)"
			clip="rect(0, 12, 10, 2)">
			<rect x="-5" y="0" width="30" height="10" fill="blue"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 48, Height: 28})
	if err != nil { t.Fatalf("Render(transformed SVG 1.1 clip rect): %v", err) }
	for _, point := range [][2]int{{16, 8}, {24, 8}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.B < 200 || got.A < 240 { t.Errorf("transformed clip interior %v = %#v, want opaque blue", point, got) }
	}
	for _, point := range [][2]int{{12, 8}, {29, 8}, {20, 3}, {20, 17}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 { t.Errorf("transformed clip exterior %v = %#v, want transparent", point, got) }
	}
}

 
// SVG 1.1 clip:auto creates a viewport-bounds clipping path independently
// from overflow; explicitly visible overflow does not disable this clip.
func TestSVG11ClipAutoClipsNestedSVGViewportWithVisibleOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
		<svg x="10" y="4" width="12" height="10" viewBox="0 0 12 10"
			preserveAspectRatio="none" overflow="visible" clip="auto">
			<rect x="-8" y="-4" width="32" height="18" fill="green"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 20})
	if err != nil { t.Fatalf("Render(clip:auto): %v", err) }
	for _, point := range [][2]int{{10, 4}, {15, 8}, {21, 13}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.G < 150 || got.A < 240 { t.Errorf("clip:auto viewport interior %v = %#v, want opaque green", point, got) }
	}
	for _, point := range [][2]int{{8, 8}, {9, 8}, {22, 8}, {15, 3}, {15, 14}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 { t.Errorf("clip:auto viewport exterior %v = %#v, want transparent", point, got) }
	}
}


// L952: a zero-sized foreignObject has an empty viewport and contributes no
// rendered content; positive-sized HTML integration remains explicitly gated.
func TestForeignObjectZeroSizedViewportIsNonRendering(t *testing.T) {
	tests := []struct {
		name, dimensions string
	}{
		{name: "zero width", dimensions: `width="0" height="8"`},
		{name: "zero height", dimensions: `width="8" height="0"`},
		{name: "zero width from CSS geometry", dimensions: `style="width: 0px; height: 8px"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
				<rect width="16" height="12" fill="red"/>
				<foreignObject x="2" y="2" ` + tc.dimensions + `>
					<div xmlns="http://www.w3.org/1999/xhtml" style="background: blue; width: 20px; height: 20px"/>
				</foreignObject>
			</svg>`)
			img, err := Render(src, Options{Width: 16, Height: 12})
			if err != nil {
				t.Fatalf("Render(zero-sized foreignObject): %v", err)
			}
			pixel := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
			if pixel.R < 200 || pixel.A < 240 || pixel.B > 40 {
				t.Fatalf("underlying SVG paint = %#v, want unchanged opaque red", pixel)
			}
		})
	}
}

func TestForeignObjectPositiveViewportReportsUnsupportedHTMLIntegration(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<foreignObject x="2" y="2" width="8" height="6">
			<div xmlns="http://www.w3.org/1999/xhtml">HTML content</div>
		</foreignObject>
	</svg>`)
	_, err := Render(src, Options{Width: 16, Height: 12})
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("Render(positive foreignObject) error = %v, want ErrUnsupportedElement", err)
	}
}


// L953: foreignObject descendants need an ordered mixed-content representation
// before an HTML fragment layout stage can preserve text/element order.
func TestForeignObjectFragmentPreservesOrderedMixedContent(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
		<foreignObject x="1" y="2" width="30" height="12">
			<div xmlns="http://www.w3.org/1999/xhtml">before <span>inside</span> after<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><rect width="4" height="4"/></svg>end</div>
		</foreignObject>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parseSVG(foreignObject fragment): %v", err)
	}
	if len(root.children) != 1 || root.children[0].name != "foreignObject" {
		t.Fatalf("root children = %#v, want one foreignObject", root.children)
	}
	foreign := root.children[0]
	if !foreign.preserveMixedContent || len(foreign.content) != 1 || foreign.content[0].child == nil {
		t.Fatalf("foreignObject content = %#v, want ordered child reference", foreign.content)
	}
	div := foreign.content[0].child
	if div.namespaceURI != "http://www.w3.org/1999/xhtml" || len(div.content) != 5 {
		t.Fatalf("XHTML div namespace/content = %q/%#v, want XHTML namespace and five ordered parts", div.namespaceURI, div.content)
	}
	if div.content[0].text != "before " || div.content[1].child == nil ||
		div.content[2].text != " after" || div.content[3].child == nil || div.content[4].text != "end" {
		t.Fatalf("mixed content order = %#v, want text/span/text/SVG/text sequence", div.content)
	}
	span := div.content[1].child
	if span.namespaceURI != "http://www.w3.org/1999/xhtml" || len(span.content) != 1 || span.content[0].text != "inside" {
		t.Fatalf("span content = %#v, want XHTML text node", span)
	}
	nestedSVG := div.content[3].child
	if nestedSVG.namespaceURI != "http://www.w3.org/2000/svg" || nestedSVG.name != "svg" {
		t.Fatalf("nested SVG namespace/name = %q/%q", nestedSVG.namespaceURI, nestedSVG.name)
	}
}

func TestForeignObjectFragmentTextBudgetIsBounded(t *testing.T) {
	textContent := strings.Repeat("x", (1<<20)+1)
	src := `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><div xmlns="http://www.w3.org/1999/xhtml">` + textContent + `</div></foreignObject></svg>`
	if _, err := parseSVG(strings.NewReader(src)); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("parseSVG(oversized foreignObject text) error = %v, want ErrDocumentTooComplex", err)
	}
}


// L954: construct a bounded XHTML-only layout tree without enabling painting.
func TestForeignObjectBuildsBoundedXHTMLLayoutTree(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject>
		<div xmlns="http://www.w3.org/1999/xhtml" style="display: block; color: navy">Hello <span style="font-weight: bold">world</span><p style="margin-top: 2px">next line</p><svg xmlns="http://www.w3.org/2000/svg" width="2" height="2"><rect width="2" height="2"/></svg></div>
	</foreignObject></svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil { t.Fatalf("parseSVG: %v", err) }
	layout, err := buildForeignLayoutTree(root.children[0])
	if err != nil { t.Fatalf("buildForeignLayoutTree: %v", err) }
	if len(layout.children) != 1 || layout.children[0].kind != foreignLayoutBlock || layout.children[0].tag != "div" {
		t.Fatalf("layout root children = %#v, want one block div", layout.children)
	}
	div := layout.children[0]
	if div.style["display"] != "block" || div.style["color"] != "navy" {
		t.Fatalf("div style = %#v", div.style)
	}
	if len(div.children) != 4 || div.children[0].kind != foreignLayoutText ||
		div.children[1].kind != foreignLayoutInline || div.children[2].kind != foreignLayoutBlock ||
		div.children[3].kind != foreignLayoutNestedSVG {
		t.Fatalf("div child sequence = %#v, want text/span/p/nested-SVG sequence", div.children)
	}
	if div.children[1].style["font-weight"] != "bold" || div.children[2].style["margin-top"] != "2px" {
		t.Fatalf("inline/block child styles not retained: %#v / %#v", div.children[1].style, div.children[2].style)
	}
}

func TestForeignObjectLayoutRejectsUnsupportedNamespace(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><widget xmlns="urn:unsupported">x</widget></foreignObject></svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil { t.Fatalf("parseSVG: %v", err) }
	if _, err := buildForeignLayoutTree(root.children[0]); !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("buildForeignLayoutTree error = %v, want ErrUnsupportedElement", err)
	}
}



// L997: XHTML descendants inside foreignObject may cross back into SVG only
// through an SVG <svg> viewport; arbitrary foreign elements and non-root SVG
// graphics elements must not be silently admitted into the XHTML layout tree.
func TestForeignObjectRejectsForeignAndNonRootSVGDescendants(t *testing.T) {
	fixtures := []struct {
		name string
		src  string
	}{
		{
			name: "foreign namespace descendant",
			src: `<svg xmlns="http://www.w3.org/2000/svg" xmlns:h="http://www.w3.org/1999/xhtml" xmlns:ext="urn:extension"><foreignObject><h:div><ext:widget>ignored?</ext:widget></h:div></foreignObject></svg>`,
		},
		{
			name: "SVG graphics element without nested viewport",
			src: `<svg xmlns="http://www.w3.org/2000/svg" xmlns:h="http://www.w3.org/1999/xhtml"><foreignObject><h:div><rect width="2" height="2"/></h:div></foreignObject></svg>`,
		},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(fixture.src))
			if err != nil {
				t.Fatalf("parseSVG: %v", err)
			}
			if _, err := buildForeignLayoutTree(root.children[0]); !errors.Is(err, ErrUnsupportedElement) {
				t.Fatalf("buildForeignLayoutTree error = %v, want ErrUnsupportedElement", err)
			}
		})
	}
}

func TestForeignObjectInlineStyleBudgetAndFiltering(t *testing.T) {
	style, err := parseForeignInlineStyle("color: navy; unknown-prop: ignored; font-weight: bold")
	if err != nil { t.Fatalf("parseForeignInlineStyle: %v", err) }
	if style["color"] != "navy" || style["font-weight"] != "bold" {
		t.Fatalf("filtered style = %#v", style)
	}
	if _, err := parseForeignInlineStyle(strings.Repeat("x", maxForeignObjectStyleBytes+1)); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("oversized style error = %v, want ErrDocumentTooComplex", err)
	}
}


func TestForeignObjectLayoutRejectsActiveXHTMLElement(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><div xmlns="http://www.w3.org/1999/xhtml"><script>not executed</script></div></foreignObject></svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil { t.Fatalf("parseSVG: %v", err) }
	if _, err := buildForeignLayoutTree(root.children[0]); !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("buildForeignLayoutTree(script) error = %v, want ErrUnsupportedElement", err)
	}
}


func TestForeignObjectLayoutBuildsBlockBoxesAndWrapsText(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><div xmlns="http://www.w3.org/1999/xhtml">alpha beta gamma<p>second block</p></div></foreignObject></svg>`
	root,err:=parseSVG(strings.NewReader(src));if err!=nil{t.Fatalf("parseSVG: %v",err)}
	tree,err:=buildForeignLayoutTree(root.children[0]);if err!=nil{t.Fatalf("build tree: %v",err)}
	box,err:=layoutForeignObject(tree,64,200);if err!=nil{t.Fatalf("layoutForeignObject: %v",err)}
	if len(box.children)!=1 {t.Fatalf("root boxes=%d, want one",len(box.children))}
	div:=box.children[0]
	if len(div.lines)<2 {t.Fatalf("div lines=%#v, want wrapped text",div.lines)}
	if len(div.children)!=1 || div.children[0].tag!="p" {t.Fatalf("block children=%#v, want p",div.children)}
	if div.children[0].y < div.y+div.height-div.children[0].height {
		t.Fatalf("block child y=%v inconsistent with parent flow height=%v",div.children[0].y,div.height)
	}
}

func TestForeignObjectLayoutWhitespaceAndLengthValidation(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><div xmlns="http://www.w3.org/1999/xhtml"> a   b </div></foreignObject></svg>`
	root,err:=parseSVG(strings.NewReader(src));if err!=nil{t.Fatalf("parseSVG: %v",err)}
	tree,err:=buildForeignLayoutTree(root.children[0]);if err!=nil{t.Fatalf("build tree: %v",err)}
	box,err:=layoutForeignObject(tree,200,100);if err!=nil{t.Fatalf("layout: %v",err)}
	line:=box.children[0].lines[0]
	if line.text!="a b" {t.Fatalf("collapsed whitespace=%q, want %q",line.text,"a b")}
	if got,ok:=parseForeignCSSLength("12em",false);!ok||got!=192 {t.Fatalf("default em length=(%v,%v), want 192px",got,ok)}
	if _,ok:=parseForeignCSSLength("-2px",false);ok {t.Fatal("negative length unexpectedly accepted")}
	if _,ok:=parseForeignCSSLength("12pt",false);!ok {t.Fatal("absolute point length rejected")}
	for _,tc:=range []struct{raw string;want float64}{
		{"2em",40},{"2ex",20},{"1.5rem",30},{"12pt",16},
	} {
		got,ok:=parseForeignCSSLengthWithFont(tc.raw,false,20,8,20)
		if !ok||math.Abs(got-tc.want)>1e-9 {t.Errorf("parseForeignCSSLengthWithFont(%q)=(%v,%v), want %v",tc.raw,got,ok,tc.want)}
	}
	if got,ok:=parseForeignCSSLengthWithFont("2ex",false,20,math.NaN(),20);!ok||got!=20 {
		t.Fatalf("missing x-height fallback=(%v,%v), want 20",got,ok)
	}
	if got,ok:=parseForeignCSSLengthWithFont("1.5em",false,20,8,20);!ok||got!=30 {
		t.Fatalf("font-relative size=(%v,%v), want 30",got,ok)
	}
}

// text-align is an allowlisted XHTML inline style and must affect the
// positioned text line rather than being silently accepted and ignored.
func TestForeignObjectLayoutTextAlignPositionsLines(t *testing.T) {
	for _, tc := range []struct {
		name, align string
		want float64
	}{
		{name: "default left", want: 0},
		{name: "explicit left", align: "left", want: 0},
		{name: "center", align: "center", want: 46},
		{name: "right", align: "right", want: 92},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rawStyle := "width:100px"
			if tc.align != "" { rawStyle += ";text-align:" + tc.align }
			src := `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject width="100" height="30"><div xmlns="http://www.w3.org/1999/xhtml" style="` + rawStyle + `">A</div></foreignObject></svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil { t.Fatalf("parseSVG: %v", err) }
			tree, err := buildForeignLayoutTree(root.children[0])
			if err != nil { t.Fatalf("build tree: %v", err) }
			layout, err := layoutForeignObject(tree, 100, 30)
			if err != nil { t.Fatalf("layout: %v", err) }
			line := layout.children[0].lines[0]
			if math.Abs(line.x-tc.want) > 1e-9 {
				t.Fatalf("text-align %q line x = %v, want %v", tc.align, line.x, tc.want)
			}
		})
	}
}

func TestForeignObjectLayoutTextAlignRejectsUnsupportedValues(t *testing.T) {
	raw := `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject width="100" height="30"><div xmlns="http://www.w3.org/1999/xhtml" style="width:100px;text-align:justify">A</div></foreignObject></svg>`
	root, err := parseSVG(strings.NewReader(raw))
	if err != nil { t.Fatalf("parseSVG: %v", err) }
	tree, err := buildForeignLayoutTree(root.children[0])
	if err != nil { t.Fatalf("build tree: %v", err) }
	if _, err := layoutForeignObject(tree, 100, 30); err == nil || !strings.Contains(err.Error(), "text-align") {
		t.Fatalf("unsupported text-align error = %v, want explicit text-align rejection", err)
	}
}

func TestForeignObjectLayoutResolvesFontRelativeBoxLengths(t *testing.T) {
	root:=&foreignLayoutNode{kind:foreignLayoutBlock,tag:"root",children:[]*foreignLayoutNode{
		{kind:foreignLayoutBlock,tag:"div",style:map[string]string{
			"font-size":"1.5em","width":"2ex","padding":"1em",
		}},
	}}
	box,err:=layoutForeignObjectWithMetrics(root,200,100,foreignLayoutMetrics{
		fontSize:20,lineHeight:24,whiteSpace:"normal",
	})
	if err!=nil {t.Fatalf("layout relative lengths: %v",err)}
	if len(box.children)!=1 {t.Fatalf("children=%d, want 1",len(box.children))}
	div:=box.children[0]
	// 1.5em font-size inherits 20px => 30px. Until glyph-selected
	// x-height is available during layout, 2ex uses the specified 0.5em fallback.
	if math.Abs(div.width-90)>1e-9 {
		t.Fatalf("box width=%v, want 2ex (30px) plus horizontal 2em padding (60px)",div.width)
	}
	if math.Abs(div.height-96)>1e-9 {
		t.Fatalf("box height=%v, want 36px line plus 2em vertical padding (60px)",div.height)
	}
}

type mappedForeignLayoutFontProvider map[string]FontFace

func (p mappedForeignLayoutFontProvider) Resolve(family, weight, style string) (FontFace, bool, error) {
	face, ok := p[family]
	return face, ok, nil
}

func TestForeignObjectLayoutUsesFallbackSelectedFontXHeight(t *testing.T) {
	primary := &fallbackMetricsTestFontFace{supported:map[rune]bool{'A':true}}
	fallback := &fallbackMetricsTestFontFace{supported:map[rune]bool{'x':true},xHeightRatio:0.62}
	budget := &temporarySurfaceBudget{}
	budget.fontProvider = foreignFontProviderAdapter{
		provider:mappedForeignLayoutFontProvider{"Primary":primary,"Fallback":fallback},
		budget:budget,
	}
	root := &foreignLayoutNode{kind:foreignLayoutBlock,tag:"root",style:map[string]string{
		"font-family":"Primary, Fallback",
		"width":"2ex",
		"height":"2ex",
	},children:[]*foreignLayoutNode{
		{kind:foreignLayoutBlock,tag:"child",style:map[string]string{"font-size":"2ex","width":"1ex","height":"1ex"}},
	}}
	box,err:=layoutForeignObjectWithMetricsAndBudget(root,200,100,foreignLayoutMetrics{
		fontSize:20,rootFontSize:20,xHeight:10,lineHeight:24,whiteSpace:"normal",
	},budget)
	if err!=nil {t.Fatalf("layout with fallback x-height: %v",err)}
	if math.Abs(box.width-24.8)>1e-9 {
		t.Fatalf("2ex width=%v, want 24.8px from fallback face x-height 12.4px",box.width)
	}
	if math.Abs(box.height-24.8)>1e-9 {
		t.Fatalf("2ex height=%v, want 24.8px from fallback face x-height 12.4px",box.height)
	}
	if len(box.children)!=1 {t.Fatalf("child boxes=%d, want 1",len(box.children))}
	childXHeight:=24.8*0.62
	if math.Abs(box.children[0].width-childXHeight)>1e-9 || math.Abs(box.children[0].height-childXHeight)>1e-9 {
		t.Fatalf("child 1ex dimensions=(%v,%v), want (%v,%v) using parent-selected ex for font-size and child-selected x-height",box.children[0].width,box.children[0].height,childXHeight,childXHeight)
	}
	if got:=fallback.xHeightRatio; got!=0.62 {t.Fatalf("fallback x-height ratio mutated: %v",got)}
	if err:=budget.closeForeignFontFaces();err!=nil {t.Fatal(err)}
}

type lazyXHeightTestProvider struct {
	face FontFace
	calls map[string]int
}
func (p *lazyXHeightTestProvider) Resolve(family,weight,style string)(FontFace,bool,error) {
	if p.calls==nil {p.calls=make(map[string]int)}
	p.calls[family]++
	if family=="Primary" {return p.face,true,nil}
	if family=="Unused" {return nil,false,errors.New("unused fallback should not be resolved")}
	return nil,false,nil
}

func TestForeignObjectXHeightDoesNotResolveUnusedFallback(t *testing.T) {
	face:=&fallbackMetricsTestFontFace{supported:map[rune]bool{'x':true},xHeightRatio:0.38}
	provider:=&lazyXHeightTestProvider{face:face}
	budget:=&temporarySurfaceBudget{}
	budget.fontProvider=foreignFontProviderAdapter{provider:provider,budget:budget}
	got,err:=foreignLayoutSelectedXHeight(foreignLayoutMetrics{
		fontSize:20,style:map[string]string{"font-family":"Primary, Unused"},
	},budget)
	if err!=nil {t.Fatalf("selected x-height lookup: %v",err)}
	if math.Abs(got-7.6)>1e-9 {t.Fatalf("selected x-height=%v, want 7.6px",got)}
	if provider.calls["Primary"]!=1 {t.Fatalf("primary resolves=%d, want 1",provider.calls["Primary"])}
	if provider.calls["Unused"]!=0 {t.Fatalf("unused fallback resolved %d times",provider.calls["Unused"])}
	if err:=budget.closeForeignFontFaces();err!=nil {t.Fatal(err)}
}

func TestForeignObjectLayoutSelectedXHeightFallbackAndErrors(t *testing.T) {
	layout := func(face *fallbackMetricsTestFontFace) (*foreignLayoutBox, error, *temporarySurfaceBudget) {
		budget := &temporarySurfaceBudget{}
		budget.fontProvider = foreignFontProviderAdapter{
			provider:mappedForeignLayoutFontProvider{"Fallback":face},
			budget:budget,
		}
		root := &foreignLayoutNode{kind:foreignLayoutBlock,tag:"root",style:map[string]string{
			"font-family":"Fallback",
			"width":"2ex",
		}}
		box,err:=layoutForeignObjectWithMetricsAndBudget(root,200,100,foreignLayoutMetrics{
			fontSize:20,rootFontSize:20,xHeight:10,lineHeight:24,whiteSpace:"normal",
		},budget)
		return box,err,budget
	}

	unsupported := &fallbackMetricsTestFontFace{supported:map[rune]bool{'x':true}}
	box,err,budget:=layout(unsupported)
	if err!=nil {t.Fatalf("unsupported optional x-height: %v",err)}
	if math.Abs(box.width-20)>1e-9 {t.Fatalf("fallback 2ex width=%v, want 20px",box.width)}
	if err:=budget.closeForeignFontFaces();err!=nil {t.Fatal(err)}

	providerErr := errors.New("x-height provider failure")
	failing := &fallbackMetricsTestFontFace{supported:map[rune]bool{'x':true},xHeightErr:providerErr}
	_,err,budget=layout(failing)
	if !errors.Is(err,providerErr) {t.Fatalf("provider x-height error=%v, want %v",err,providerErr)}
	if closeErr:=budget.closeForeignFontFaces();closeErr!=nil {t.Fatal(closeErr)}

	invalid := &fallbackMetricsTestFontFace{supported:map[rune]bool{'x':true},xHeightRatio:math.NaN()}
	_,err,budget=layout(invalid)
	if err==nil || !strings.Contains(err.Error(),"x-height") {
		t.Fatalf("invalid x-height metric error=%v, want validation failure",err)
	}
	if closeErr:=budget.closeForeignFontFaces();closeErr!=nil {t.Fatal(closeErr)}
}

func TestSVGImageSizingUsesSelectedFontXHeight(t *testing.T) {
	const fontSize=20.0
	const xHeight=12.4
	node:=&svgNode{name:"image",attrs:map[string]string{
		"x":"1ex","y":"2ex","width":"3ex","height":"4ex",
		"min-width":"2ex","max-height":"5ex",
	}}
	x:=svgViewportLength(svgGeometryProperty(node,"x"),0,200,fontSize,fontSize,xHeight)
	y:=svgViewportLength(svgGeometryProperty(node,"y"),0,100,fontSize,fontSize,xHeight)
	if math.Abs(x-12.4)>1e-9||math.Abs(y-24.8)>1e-9 {
		t.Fatalf("image origin=(%v,%v), want (12.4,24.8)",x,y)
	}
	width,height,err:=svgImageConcreteSize("3ex","4ex",200,100,fontSize,fontSize,0,0,false,false,false,xHeight)
	if err!=nil {t.Fatalf("resolve explicit image size: %v",err)}
	if math.Abs(width-37.2)>1e-9||math.Abs(height-49.6)>1e-9 {
		t.Fatalf("image size=(%v,%v), want (37.2,49.6)",width,height)
	}
	minW,maxW,hasMin,hasMax:=svgGeometrySizeConstraintValues(node,"width",200,fontSize,fontSize,xHeight)
	if !hasMin||hasMax||math.Abs(minW-24.8)>1e-9 {
		t.Fatalf("image width constraints=(%v,%v,%v,%v), want min 24.8 and no max",minW,maxW,hasMin,hasMax)
	}
	minH,maxH,hasMin,hasMax:=svgGeometrySizeConstraintValues(node,"height",100,fontSize,fontSize,xHeight)
	if hasMin||!hasMax||math.Abs(maxH-62)>1e-9 {
		t.Fatalf("image height constraints=(%v,%v,%v,%v), want max 62 and no min",minH,maxH,hasMin,hasMax)
	}
	if svgDimensionIsNegative("calc(1ex - 2ex)",100,fontSize,fontSize,xHeight)!=true {
		t.Fatal("negative image dimension calc() did not use selected x-height")
	}
}

func TestSVGShapeGeometryUsesSelectedFontXHeight(t *testing.T) {
	const fontSize=20.0
	const xHeight=12.4 // 0.62em from the selected face
	node:=&svgNode{name:"line",attrs:map[string]string{
		"x1":"1ex","y1":"2ex","x2":"3ex","y2":"4ex",
	}}
	points:=svgLineEndpoints(node,200,100,fontSize,fontSize,xHeight)
	want:=[]pathPoint{{12.4,24.8},{37.2,49.6}}
	if len(points)!=len(want) {t.Fatalf("line endpoints=%v, want %v",points,want)}
	for i:=range want {
		if math.Abs(points[i].x-want[i].x)>1e-9||math.Abs(points[i].y-want[i].y)>1e-9 {
			t.Fatalf("line endpoint %d=%v, want %v",i,points[i],want[i])
		}
	}
	radius:=svgCircleRadius("2ex",200,100,fontSize,fontSize,xHeight)
	if math.Abs(radius-24.8)>1e-9 {t.Fatalf("circle radius=%v, want 24.8px",radius)}
	rx,ry:=svgEllipseRadii("1ex","2ex",200,100,fontSize,fontSize,xHeight)
	if math.Abs(rx-12.4)>1e-9||math.Abs(ry-24.8)>1e-9 {
		t.Fatalf("ellipse radii=(%v,%v), want (12.4,24.8)",rx,ry)
	}
	rx,ry=svgRectCornerRadii("1ex","2ex",200,100,100,80,fontSize,fontSize,xHeight)
	if math.Abs(rx-12.4)>1e-9||math.Abs(ry-24.8)>1e-9 {
		t.Fatalf("rect corner radii=(%v,%v), want (12.4,24.8)",rx,ry)
	}
	useX:=nestedSVGLengthWithFont("1ex",0,200,fontSize,fontSize,xHeight)
	useY:=nestedSVGLengthWithFont("2ex",0,100,fontSize,fontSize,xHeight)
	if math.Abs(useX-12.4)>1e-9||math.Abs(useY-24.8)>1e-9 {
		t.Fatalf("use offset=(%v,%v), want (12.4,24.8)",useX,useY)
	}
}

func TestNestedSVGViewportUsesSelectedFontXHeight(t *testing.T) {
	face:=&fallbackMetricsTestFontFace{supported:map[rune]bool{'x':true},xHeightRatio:0.62}
	budget:=&temporarySurfaceBudget{}
	budget.fontProvider=foreignFontProviderAdapter{
		provider:mappedForeignLayoutFontProvider{"ViewportFace":face},
		budget:budget,
	}
	style:=svgStyle{fontSize:20,fontFamily:"ViewportFace",fontWeight:"normal",fontStyle:"normal"}
	xHeight,err:=svgComputedFontXHeight(style,budget)
	if err!=nil {t.Fatalf("resolve SVG x-height: %v",err)}
	if math.Abs(xHeight-12.4)>1e-9 {t.Fatalf("selected x-height=%v, want 12.4px",xHeight)}
	parent:=&svgNode{name:"svg"}
	nested:=&svgNode{name:"svg",parent:parent,attrs:map[string]string{"x":"1ex","y":"1ex","width":"2ex","height":"2ex"}}
	width,height:=nestedSVGViewportSizeInParent(nested,200,100,style.fontSize,20,xHeight)
	if math.Abs(width-24.8)>1e-9||math.Abs(height-24.8)>1e-9 {
		t.Fatalf("nested viewport=(%v,%v), want (24.8,24.8)",width,height)
	}
	x,y:=nestedSVGViewportOrigin(nested,200,100,style.fontSize,20,xHeight)
	if math.Abs(x-12.4)>1e-9||math.Abs(y-12.4)>1e-9 {
		t.Fatalf("nested viewport origin=(%v,%v), want (12.4,12.4)",x,y)
	}
	if err:=budget.closeForeignFontFaces();err!=nil {t.Fatal(err)}
}

func TestForeignObjectLayoutHeightRemUsesRootFontSize(t *testing.T) {
	root := &foreignLayoutNode{kind:foreignLayoutBlock, tag:"root", children:[]*foreignLayoutNode{
		{kind:foreignLayoutBlock, tag:"div", style:map[string]string{
			"font-size":"1.5em",
			"height":"2rem",
		}},
	}}
	box, err := layoutForeignObjectWithMetrics(root, 200, 100, foreignLayoutMetrics{
		fontSize:20, rootFontSize:20, lineHeight:24, whiteSpace:"normal",
	})
	if err != nil { t.Fatalf("layout rem height: %v", err) }
	if len(box.children) != 1 { t.Fatalf("children=%d, want 1", len(box.children)) }
	if got := box.children[0].height; math.Abs(got-40) > 1e-9 {
		t.Fatalf("descendant height=%v, want 40px (2rem at 20px root size, not 2rem at 30px current size)", got)
	}
}

func TestForeignObjectLayoutRejectsInvalidViewportAndBounds(t *testing.T) {
	root:=&foreignLayoutNode{kind:foreignLayoutBlock,tag:"root"}
	if _,err:=layoutForeignObject(root,0,100);err==nil {t.Fatal("zero width viewport unexpectedly accepted")}
	if _,err:=layoutForeignObject(root,maxForeignObjectLayoutExtent+1,100);err==nil {t.Fatal("oversized viewport unexpectedly accepted")}
}


func TestForeignObjectLayoutLineBudgetIsBounded(t *testing.T) {
	textNode:=&foreignLayoutNode{kind:foreignLayoutText,text:strings.Repeat("x",maxForeignObjectLayoutLines+2)}
	root:=&foreignLayoutNode{kind:foreignLayoutBlock,tag:"root",children:[]*foreignLayoutNode{textNode}}
	if _,err:=layoutForeignObject(root,1,100);!errors.Is(err,ErrDocumentTooComplex) {
		t.Fatalf("layoutForeignObject(line budget) error=%v, want ErrDocumentTooComplex",err)
	}
}

func TestForeignObjectLayoutKeepsNestedSVGExplicitlyUnsupported(t *testing.T) {
	root:=&foreignLayoutNode{kind:foreignLayoutBlock,tag:"root",children:[]*foreignLayoutNode{{kind:foreignLayoutNestedSVG,tag:"svg"}}}
	if _,err:=layoutForeignObject(root,100,100);!errors.Is(err,ErrUnsupportedElement) {
		t.Fatalf("layoutForeignObject(nested SVG) error=%v, want ErrUnsupportedElement",err)
	}
}


// L956: inline foreignObject styles participate in inherited text metrics.
func TestForeignObjectInlineTextInheritsAndOverridesMetrics(t *testing.T) {
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
		{kind: foreignLayoutInline, tag: "span", style: map[string]string{"font-size": "32px"}, children: []*foreignLayoutNode{
			{kind: foreignLayoutText, text: "wide"},
			{kind: foreignLayoutInline, tag: "b", children: []*foreignLayoutNode{{kind: foreignLayoutText, text: "!"}}},
		}},
	}}
	box, err := layoutForeignObject(root, 200, 100)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	if len(box.lines) != 1 { t.Fatalf("lines = %#v, want one line", box.lines) }
	if got, want := box.lines[0].width, 80.0; got != want {
		t.Fatalf("inline text advance = %v, want %v (32px inherited through nested inline)", got, want)
	}
}

// L956: inline descendants with unsupported metric values fail closed.
func TestForeignObjectInlineTextRejectsUnsupportedInheritedMetrics(t *testing.T) {
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
		{kind: foreignLayoutInline, tag: "span", style: map[string]string{"font-size": "1.5em"}, children: []*foreignLayoutNode{{kind: foreignLayoutText, text: "text"}}},
	}}
	if _, err := layoutForeignObject(root, 200, 100); err == nil {
		t.Fatal("unsupported inline em font-size unexpectedly accepted")
	}
}


// L957: collapsible whitespace is continuous across text and inline-node boundaries.
func TestForeignObjectLayoutCollapsesWhitespaceAcrossInlineBoundaries(t *testing.T) {
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
		{kind: foreignLayoutText, text: "a "},
		{kind: foreignLayoutInline, tag: "span", children: []*foreignLayoutNode{
			{kind: foreignLayoutText, text: " "},
			{kind: foreignLayoutInline, tag: "b", children: []*foreignLayoutNode{{kind: foreignLayoutText, text: "b  "}}},
		}},
		{kind: foreignLayoutText, text: " c "},
	}}
	box, err := layoutForeignObject(root, 200, 100)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	if len(box.lines) != 1 { t.Fatalf("lines = %#v, want one", box.lines) }
	if got, want := box.lines[0].text, "a b c"; got != want {
		t.Fatalf("collapsed text = %q, want %q", got, want)
	}
}

// L957: pre preserves tabs and spaces while pre-wrap preserves them with wrapping.
func TestForeignObjectLayoutPreservesPreWhitespaceAndTabAdvance(t *testing.T) {
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
		{kind: foreignLayoutInline, tag: "pre", style: map[string]string{"white-space": "pre"}, children: []*foreignLayoutNode{{kind: foreignLayoutText, text: " a\tb\nc "}}},
	}}
	box, err := layoutForeignObject(root, 200, 100)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	if len(box.lines) != 2 { t.Fatalf("lines = %#v, want two explicit pre lines", box.lines) }
	if got, want := box.lines[0].text, " a\tb"; got != want { t.Fatalf("first pre line = %q, want %q", got, want) }
	if got, want := box.lines[0].width, 56.0; got != want { t.Fatalf("first pre line width = %v, want %v", got, want) }
	if got, want := box.lines[1].text, "c "; got != want { t.Fatalf("second pre line = %q, want %q", got, want) }

	wrapRoot := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
		{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "pre-wrap"}, children: []*foreignLayoutNode{{kind: foreignLayoutText, text: "a\tb"}}},
	}}
	wrapped, err := layoutForeignObject(wrapRoot, 24, 100)
	if err != nil { t.Fatalf("pre-wrap layout: %v", err) }
	if len(wrapped.lines) < 2 { t.Fatalf("pre-wrap lines = %#v, want tab-aware wrapping", wrapped.lines) }
}


// L958: explicit pre newlines retain empty lines, including repeated and trailing breaks.
func TestForeignObjectPrePreservesRepeatedAndTrailingNewlines(t *testing.T) {
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
		{kind: foreignLayoutInline, tag: "pre", style: map[string]string{"white-space": "pre"}, children: []*foreignLayoutNode{{kind: foreignLayoutText, text: "a\n\n"}}},
	}}
	box, err := layoutForeignObject(root, 200, 100)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	if got, want := len(box.lines), 3; got != want {
		t.Fatalf("line count = %d, want %d (including repeated and trailing empty lines)", got, want)
	}
	if box.lines[0].text != "a" || box.lines[1].text != "" || box.lines[2].text != "" {
		t.Fatalf("pre lines = %#v, want [a, empty, empty]", box.lines)
	}
}

// L958: wrapping at a collapsible space must not carry that space to the next line.
func TestForeignObjectNormalWhitespaceWrapDropsLineLeadingSpace(t *testing.T) {
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
		{kind: foreignLayoutText, text: "ab cd"},
	}}
	box, err := layoutForeignObject(root, 24, 100)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	if len(box.lines) != 2 { t.Fatalf("lines = %#v, want two", box.lines) }
	if box.lines[0].text != "ab" || box.lines[1].text != "cd" {
		t.Fatalf("wrapped lines = %#v, want [ab, cd] without leading space", box.lines)
	}
}

// L958: explicit blank lines count against the layout line budget.
func TestForeignObjectExplicitNewlinesRespectLineBudget(t *testing.T) {
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
		{kind: foreignLayoutInline, tag: "pre", style: map[string]string{"white-space": "pre"}, children: []*foreignLayoutNode{{kind: foreignLayoutText, text: strings.Repeat("\n", maxForeignObjectLayoutLines+1)}}},
	}}
	if _, err := layoutForeignObject(root, 200, 100); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("layoutForeignObject(newline budget) error = %v, want ErrDocumentTooComplex", err)
	}
}


// L959: fixed content height controls the box height and hidden overflow records a padding-box clip.
func TestForeignObjectFixedHeightAndOverflowClipGeometry(t *testing.T) {
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", style: map[string]string{
		"height": "20px", "padding": "4px", "overflow": "hidden",
	}, children: []*foreignLayoutNode{{kind: foreignLayoutText, text: strings.Repeat("line ", 20)}}}
	box, err := layoutForeignObject(root, 100, 200)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	if got, want := box.height, 28.0; got != want { t.Fatalf("box height = %v, want %v", got, want) }
	if !box.clip { t.Fatal("overflow hidden did not enable clipping metadata") }
	if box.clipX != box.x || box.clipY != box.y || box.clipWidth != box.width || box.clipHeight != box.height {
		t.Fatalf("clip rect = (%v,%v %v×%v), want padding-box (%v,%v %v×%v)", box.clipX, box.clipY, box.clipWidth, box.clipHeight, box.x, box.y, box.width, box.height)
	}
	if len(box.lines) < 2 { t.Fatalf("expected overflowing content lines, got %#v", box.lines) }
}

// L959: nested block flow positions following siblings after the child's bottom margin.
func TestForeignObjectNestedBlockFlowIncludesBottomMargin(t *testing.T) {
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
		{kind: foreignLayoutBlock, tag: "section", style: map[string]string{"height": "10px", "margin-bottom": "7px"}},
		{kind: foreignLayoutBlock, tag: "aside", style: map[string]string{"height": "5px"}},
	}}
	box, err := layoutForeignObject(root, 100, 200)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	if len(box.children) != 2 { t.Fatalf("children = %#v, want two block children", box.children) }
	first, second := box.children[0], box.children[1]
	if got, want := second.y, first.y+first.height+7; got != want {
		t.Fatalf("second block y = %v, want %v (including first block bottom margin)", got, want)
	}
}


// L959: unsupported overflow modes are rejected instead of being treated as hidden.
func TestForeignObjectRejectsUnsupportedOverflowMode(t *testing.T) {
	for _, mode := range []string{"auto", "scroll", "clip"} {
		root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", style: map[string]string{"overflow": mode}}
		if _, err := layoutForeignObject(root, 100, 100); err == nil {
			t.Errorf("overflow:%s unexpectedly accepted", mode)
		}
	}
}


// L960: descendant clips are intersected with ancestor clips and the foreignObject viewport.
func TestForeignObjectNestedOverflowClipsIntersect(t *testing.T) {
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", style: map[string]string{
		"width": "80px", "height": "60px", "overflow": "hidden",
	}, children: []*foreignLayoutNode{
		{kind: foreignLayoutBlock, tag: "section", style: map[string]string{
			"width": "60px", "height": "40px", "margin-left": "30px", "overflow": "hidden",
		}},
	}}
	box, err := layoutForeignObject(root, 100, 50)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	child := box.children[0]
	if !child.effectiveClip { t.Fatal("child has no effective clip") }
	want := foreignLayoutClip{x:30, y:0, width:50, height:40}
	got := foreignLayoutClip{x:child.effectiveClipX, y:child.effectiveClipY, width:child.effectiveClipWidth, height:child.effectiveClipHeight}
	if got != want { t.Fatalf("effective child clip = %+v, want %+v", got, want) }
}

// L960: the viewport clip applies even when no element declares overflow:hidden.
func TestForeignObjectViewportClipIsInherited(t *testing.T) {
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
		{kind: foreignLayoutBlock, tag: "child", style: map[string]string{"width": "30px", "height": "20px"}},
	}}
	box, err := layoutForeignObject(root, 100, 50)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	child := box.children[0]
	want := foreignLayoutClip{x:0, y:0, width:100, height:50}
	got := foreignLayoutClip{x:child.effectiveClipX, y:child.effectiveClipY, width:child.effectiveClipWidth, height:child.effectiveClipHeight}
	if got != want { t.Fatalf("effective child clip = %+v, want viewport %+v", got, want) }
}


// L961: affine clip mapping retains a quadrilateral instead of widening rotated clips to an AABB.
func TestForeignObjectClipTransformPreservesRotatedCorners(t *testing.T) {
	clip := foreignLayoutClip{x:2, y:3, width:10, height:4}
	rotation := matrix{a:0, b:1, c:-1, d:0}
	polygon, err := transformForeignLayoutClip(clip, rotation)
	if err != nil { t.Fatalf("transformForeignLayoutClip: %v", err) }
	want := foreignLayoutPolygon{{x:-3,y:2},{x:-3,y:12},{x:-7,y:12},{x:-7,y:2}}
	if polygon != want { t.Fatalf("transformed clip = %#v, want %#v", polygon, want) }
}

// L961: transformed clip mapping rejects non-finite matrices and overflowed coordinates.
func TestForeignObjectClipTransformRejectsInvalidGeometry(t *testing.T) {
	cases := []struct{name string; clip foreignLayoutClip; transform matrix}{
		{name:"non-finite matrix",clip:foreignLayoutClip{x:0,y:0,width:1,height:1},transform:matrix{a:math.NaN(),d:1}},
		{name:"negative extent",clip:foreignLayoutClip{x:0,y:0,width:-1,height:1},transform:identity()},
		{name:"coordinate overflow",clip:foreignLayoutClip{x:1e308,y:0,width:1e308,height:1},transform:matrix{a:2,d:1}},
	}
	for _, tc := range cases {
		t.Run(tc.name,func(t *testing.T){
			if _,err:=transformForeignLayoutClip(tc.clip,tc.transform);err==nil {
				t.Fatal("expected invalid clip geometry to be rejected")
			}
		})
	}
}


// L962: nested transformed overflow clips retain their convex intersection.
func TestForeignObjectClipPolygonIntersection(t *testing.T) {
	rect:=func(x1,y1,x2,y2 float64)[]foreignLayoutPoint{return []foreignLayoutPoint{{x1,y1},{x2,y1},{x2,y2},{x1,y2}}}
	cases:=[]struct{name string;subject,clip,want []foreignLayoutPoint}{
		{"overlap",rect(0,0,4,4),rect(2,1,6,3),rect(2,1,4,3)},
		{"contained",rect(0,0,8,8),rect(2,2,4,4),rect(2,2,4,4)},
		{"reversed winding",rect(0,0,4,4),[]foreignLayoutPoint{{2,1},{2,3},{6,3},{6,1}},rect(2,1,4,3)},
		{"disjoint",rect(0,0,1,1),rect(2,2,3,3),nil},
		{"edge touching",rect(0,0,1,1),rect(1,0,2,1),nil},
	}
	for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
		got,err:=intersectForeignLayoutPolygons(tc.subject,tc.clip);if err!=nil{t.Fatalf("intersection: %v",err)}
		if len(got)!=len(tc.want){t.Fatalf("got %#v, want %#v",got,tc.want)}
		for i:=range got{if math.Abs(got[i].x-tc.want[i].x)>1e-9||math.Abs(got[i].y-tc.want[i].y)>1e-9{t.Fatalf("point %d = %+v, want %+v",i,got[i],tc.want[i])}}
	})}
}

func TestForeignObjectClipPolygonIntersectionPreservesRotatedEdges(t *testing.T) {
	subject:=[]foreignLayoutPoint{{0,0},{4,0},{4,4},{0,4}}
	diamond:=[]foreignLayoutPoint{{2,0},{4,2},{2,4},{0,2}}
	got,err:=intersectForeignLayoutPolygons(subject,diamond);if err!=nil{t.Fatalf("intersection: %v",err)}
	if len(got)!=8{t.Fatalf("got %d vertices, want 8: %#v",len(got),got)}
	for _,p:=range got{
		if p.x < -1e-9||p.x>4+1e-9||p.y < -1e-9||p.y>4+1e-9||p.x+p.y<1-1e-9||p.x+p.y>7+1e-9||p.x-p.y < -3-1e-9||p.x-p.y>3+1e-9{
			t.Fatalf("intersection point escaped an input polygon: %+v",p)
		}
	}
}

func TestForeignObjectClipPolygonIntersectionRejectsInvalidInput(t *testing.T) {
	rect:=[]foreignLayoutPoint{{0,0},{4,0},{4,4},{0,4}}
	tooMany:=make([]foreignLayoutPoint,maxForeignLayoutClipPolygonVertices+1)
	for i:=range tooMany{tooMany[i]=foreignLayoutPoint{float64(i),float64(i%3)}}
	nonConvex:=[]foreignLayoutPoint{{0,0},{4,0},{1,1},{4,4},{0,4}}
	cases:=[]struct{name string;polygon []foreignLayoutPoint}{
		{"non-finite",[]foreignLayoutPoint{{0,0},{1,0},{math.NaN(),1}}},
		{"non-convex",nonConvex},{"vertex budget",tooMany},
	}
	for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){if _,err:=intersectForeignLayoutPolygons(rect,tc.polygon);err==nil{t.Fatal("expected invalid polygon rejection")}})}
}


// L963: pixel-center clip masks are bounds-clamped and budget-accounted.
func TestForeignObjectClipMaskRasterization(t *testing.T) {
	polygon:=[]foreignLayoutPoint{{1,1},{5,1},{5,5},{1,5}}
	budget:=&temporarySurfaceBudget{}
	mask,release,err:=rasterizeForeignLayoutClipMask(image.Rect(0,0,8,8),polygon,budget)
	if err!=nil{t.Fatalf("rasterize mask: %v",err)}
	defer release()
	if mask.Bounds()!=image.Rect(1,1,5,5){t.Fatalf("mask bounds = %v",mask.Bounds())}
	if budget.usedPixels!=16{t.Fatalf("budget used = %d, want 16",budget.usedPixels)}
	for y:=0;y<8;y++{for x:=0;x<8;x++{
		want:=uint8(0);if x>=1&&x<5&&y>=1&&y<5{want=255}
		got:=uint8(0);if mask.Bounds().In(image.Pt(x,y)){got=mask.Pix[mask.PixOffset(x,y)]}
		if got!=want{t.Fatalf("mask(%d,%d) = %d, want %d",x,y,got,want)}
	}}
}

func TestForeignObjectClipMaskTransformedPolygonAndBounds(t *testing.T) {
	diamond:=[]foreignLayoutPoint{{2,0},{4,2},{2,4},{0,2}}
	budget:=&temporarySurfaceBudget{}
	mask,release,err:=rasterizeForeignLayoutClipMask(image.Rect(0,0,4,4),diamond,budget)
	if err!=nil{t.Fatalf("rasterize rotated mask: %v",err)}
	defer release()
	if mask.Bounds()!=image.Rect(0,0,4,4){t.Fatalf("clamped bounds = %v",mask.Bounds())}
	if got:=mask.Pix[mask.PixOffset(1,1)];got!=255{t.Fatalf("interior pixel = %d, want 255",got)}
	if got:=mask.Pix[mask.PixOffset(0,0)];got!=0{t.Fatalf("outside pixel = %d, want 0",got)}
}

func TestForeignObjectClipMaskBudgetAndEmptyIntersection(t *testing.T) {
	polygon:=[]foreignLayoutPoint{{0,0},{10,0},{10,10},{0,10}}
	budget:=&temporarySurfaceBudget{usedPixels:maxTemporarySurfacePixels}
	if _,_,err:=rasterizeForeignLayoutClipMask(image.Rect(0,0,10,10),polygon,budget);!errors.Is(err,ErrTemporaryPixelLimit){t.Fatalf("budget error = %v",err)}
	budget=&temporarySurfaceBudget{}
	mask,release,err:=rasterizeForeignLayoutClipMask(image.Rect(20,20,30,30),polygon,budget)
	if err!=nil{t.Fatalf("empty mask: %v",err)}
	defer release()
	if !mask.Bounds().Empty(){t.Fatalf("empty mask bounds = %v",mask.Bounds())}
	if budget.usedPixels!=0{t.Fatalf("empty mask consumed %d pixels",budget.usedPixels)}
}

func TestForeignObjectClipMaskAppliesPremultipliedCoverage(t *testing.T) {
	src:=image.NewRGBA(image.Rect(0,0,2,1))
	src.SetRGBA(0,0,color.RGBA{R:100,G:50,B:25,A:128})
	src.SetRGBA(1,0,color.RGBA{R:100,G:50,B:25,A:128})
	mask:=image.NewAlpha(image.Rect(0,0,2,1))
	mask.Pix[mask.PixOffset(0,0)]=255
	applyForeignLayoutClipMask(src,mask)
	if got:=src.RGBAAt(0,0);got!=(color.RGBA{R:100,G:50,B:25,A:128}){t.Fatalf("inside pixel = %+v",got)}
	if got:=src.RGBAAt(1,0);got!=(color.RGBA{}){t.Fatalf("outside pixel = %+v",got)}
}


// L964: fixed-grid supersampling gives deterministic fractional edge coverage.
func TestForeignObjectClipMaskAntialiasCoverageAndWinding(t *testing.T) {
	triangle:=[]foreignLayoutPoint{{0,0},{4,0},{0,4}}
	reversed:=[]foreignLayoutPoint{{0,4},{4,0},{0,0}}
	budgetA,budgetB:=&temporarySurfaceBudget{},&temporarySurfaceBudget{}
	maskA,releaseA,err:=rasterizeForeignLayoutClipMask(image.Rect(0,0,4,4),triangle,budgetA)
	if err!=nil{t.Fatalf("rasterize triangle: %v",err)}
	defer releaseA()
	maskB,releaseB,err:=rasterizeForeignLayoutClipMask(image.Rect(0,0,4,4),reversed,budgetB)
	if err!=nil{t.Fatalf("rasterize reversed triangle: %v",err)}
	defer releaseB()
	if !bytes.Equal(maskA.Pix,maskB.Pix){t.Fatal("mask differs when polygon winding is reversed")}
	edge:=maskA.Pix[maskA.PixOffset(2,1)]
	if edge==0||edge==255{t.Fatalf("slanted edge coverage = %d, want fractional alpha",edge)}
	if got:=maskA.Pix[maskA.PixOffset(0,0)];got!=255{t.Fatalf("interior coverage = %d, want 255",got)}
	if got:=maskA.Pix[maskA.PixOffset(3,3)];got!=0{t.Fatalf("exterior coverage = %d, want 0",got)}
}

func TestForeignObjectClipMaskBudgetReleasedAfterAntialias(t *testing.T) {
	polygon:=[]foreignLayoutPoint{{0,0},{4,0},{0,4}}
	budget:=&temporarySurfaceBudget{}
	_,release,err:=rasterizeForeignLayoutClipMask(image.Rect(0,0,4,4),polygon,budget)
	if err!=nil{t.Fatalf("rasterize: %v",err)}
	if budget.usedPixels==0{t.Fatal("mask allocation was not charged")}
	release()
	if budget.usedPixels!=0{t.Fatalf("budget after release = %d, want 0",budget.usedPixels)}
}


func TestForeignObjectClipMaskClearsPixelsOutsideMaskBounds(t *testing.T) {
	src:=image.NewRGBA(image.Rect(-1,0,3,1))
	for x:=-1;x<3;x++{src.SetRGBA(x,0,color.RGBA{R:80,G:40,B:20,A:255})}
	mask:=image.NewAlpha(image.Rect(0,0,1,1))
	mask.Pix[mask.PixOffset(0,0)]=255
	applyForeignLayoutClipMask(src,mask)
	for x:=-1;x<3;x++{
		got:=src.RGBAAt(x,0)
		if x==0 { if got.A!=255 {t.Fatalf("inside alpha = %d",got.A)} } else if got!=(color.RGBA{}) {t.Fatalf("outside pixel at x=%d = %+v",x,got)}
	}
}

func TestForeignObjectSurfaceCompositeAppliesClipAndOpacity(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,4,2))
	layer:=image.NewRGBA(dst.Bounds())
	for y:=0;y<2;y++{for x:=0;x<4;x++{layer.SetRGBA(x,y,color.RGBA{R:200,G:40,B:20,A:255})}}
	polygon:=[]foreignLayoutPoint{{0,0},{2,0},{2,2},{0,2}}
	budget:=&temporarySurfaceBudget{}
	if err:=compositeForeignLayoutSurface(dst,layer,polygon,budget,0.5);err!=nil{t.Fatalf("composite: %v",err)}
	if budget.usedPixels!=0{t.Fatalf("mask budget after composite = %d, want 0",budget.usedPixels)}
	inside:=dst.RGBAAt(0,0)
	if inside.A<127||inside.A>128{t.Fatalf("inside alpha = %d, want about 128",inside.A)}
	if outside:=dst.RGBAAt(3,0);outside.A!=0{t.Fatalf("outside alpha = %d, want 0",outside.A)}
}

func TestForeignObjectSurfaceCompositeRejectsInvalidOpacity(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,1,1))
	layer:=image.NewRGBA(dst.Bounds())
	for _,opacity:=range []float64{-0.1,1.1,math.NaN(),math.Inf(1)}{
		if err:=compositeForeignLayoutSurface(dst,layer,[]foreignLayoutPoint{{0,0},{1,0},{1,1}},&temporarySurfaceBudget{},opacity);err==nil{
			t.Fatalf("opacity %v accepted",opacity)
		}
	}
}


func TestForeignLayoutBoxDeviceClipTransformsAndIntersectsInherited(t *testing.T) {
	box:=&foreignLayoutBox{effectiveClip:true,effectiveClipX:0,effectiveClipY:0,effectiveClipWidth:4,effectiveClipHeight:4}
	transform:=matrix{a:1,b:0.5,c:0.5,d:1,e:2,f:3}
	inherited:=[]foreignLayoutPoint{{3,3},{7,3},{7,7},{3,7}}
	got,err:=foreignLayoutBoxDeviceClip(box,transform,inherited)
	if err!=nil{t.Fatalf("resolve transformed clip: %v",err)}
	if len(got)<3{t.Fatalf("intersection has %d vertices",len(got))}
	if _,err:=validateForeignLayoutConvexPolygon(got);err!=nil{t.Fatalf("result is not convex: %v",err)}
	for _,p:=range got{
		if p.x<3-1e-8||p.x>7+1e-8||p.y<3-1e-8||p.y>7+1e-8{t.Fatalf("point %+v escaped inherited clip",p)}
	}
}

func TestForeignLayoutBoxDeviceClipEmptyAndInvalid(t *testing.T) {
	box:=&foreignLayoutBox{effectiveClip:true,effectiveClipX:20,effectiveClipY:20,effectiveClipWidth:2,effectiveClipHeight:2}
	inherited:=[]foreignLayoutPoint{{0,0},{4,0},{4,4},{0,4}}
	got,err:=foreignLayoutBoxDeviceClip(box,matrix{a:1,d:1},inherited)
	if err!=nil{t.Fatalf("disjoint clip: %v",err)}
	if len(got)!=0{t.Fatalf("disjoint clip returned %d points",len(got))}
	box.effectiveClipWidth=0
	got,err=foreignLayoutBoxDeviceClip(box,matrix{a:1,d:1},nil)
	if err!=nil||len(got)!=0{t.Fatalf("zero-area clip = %v, %v",got,err)}
	box.effectiveClipWidth=2
	if _,err:=foreignLayoutBoxDeviceClip(box,matrix{a:math.NaN(),d:1},nil);!errors.Is(err,ErrUnsupportedTransform){t.Fatalf("invalid transform error = %v",err)}
}

func TestAllocateForeignLayoutSurfaceUsesSharedBudget(t *testing.T) {
	budget:=&temporarySurfaceBudget{}
	bounds:=image.Rect(-2,3,2,8)
	surface,release,err:=allocateForeignLayoutSurface(budget,bounds)
	if err!=nil{t.Fatalf("allocate intermediate: %v",err)}
	if surface.Bounds()!=bounds{t.Fatalf("surface bounds = %v, want %v",surface.Bounds(),bounds)}
	if budget.usedPixels!=20{t.Fatalf("reserved pixels = %d, want 20",budget.usedPixels)}
	release()
	release()
	if budget.usedPixels!=0{t.Fatalf("pixels after release = %d, want 0",budget.usedPixels)}
	if _,_,err:=allocateForeignLayoutSurface(nil,bounds);!errors.Is(err,ErrTemporaryPixelLimit){t.Fatalf("nil budget error = %v",err)}
}


// L967: layout nodes retain their originating XML nodes for ordered paint planning.
func TestForeignObjectLayoutRetainsSourceNodeIdentity(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:html="http://www.w3.org/1999/xhtml"><foreignObject><html:div>before<html:span>inside</html:span><svg xmlns="http://www.w3.org/2000/svg"><rect width="2" height="2"/></svg>after</html:div></foreignObject></svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil { t.Fatalf("parseSVG: %v", err) }
	foreign := root.children[0]
	layout, err := buildForeignLayoutTree(foreign)
	if err != nil { t.Fatalf("buildForeignLayoutTree: %v", err) }
	div := layout.children[0]
	if div.source == nil || div.source.name != "div" || div.source.namespaceURI != xhtmlNamespaceURI {
		t.Fatalf("XHTML source identity = %#v, want original XHTML div", div.source)
	}
	var nested *foreignLayoutNode
	for _, child := range div.children { if child.kind == foreignLayoutNestedSVG { nested = child; break } }
	if nested == nil { t.Fatal("nested SVG layout item missing") }
	if nested.source == nil || nested.source.name != "svg" || nested.source.namespaceURI != svgNamespaceURI {
		t.Fatalf("nested SVG source identity = %#v, want original SVG node", nested.source)
	}
	if len(nested.source.children) != 1 || nested.source.children[0].name != "rect" {
		t.Fatalf("nested SVG source children = %#v, want original rect subtree retained", nested.source.children)
	}
}


// L967: layout paint items retain source order across inline text and block children.
func TestForeignObjectLayoutPaintItemsPreserveSourceOrder(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:html="http://www.w3.org/1999/xhtml"><foreignObject><html:div style="background-color:#eeeeee">before<html:span>inside</html:span><html:p>block</html:p>after</html:div></foreignObject></svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil { t.Fatalf("parseSVG: %v", err) }
	layout, err := buildForeignLayoutTree(root.children[0])
	if err != nil { t.Fatalf("buildForeignLayoutTree: %v", err) }
	box, err := layoutForeignObject(layout, 200, 200)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	if len(box.children) != 1 { t.Fatalf("root child boxes = %d, want 1", len(box.children)) }
	div := box.children[0]
	if len(div.paintItems) != 4 { t.Fatalf("div paint item count = %d, want 4: %#v", len(div.paintItems), div.paintItems) }
	if div.source == nil || div.source.name != "div" { t.Fatalf("layout box source = %#v, want original div", div.source) }
	if got := div.style["background-color"]; got != "#eeeeee" { t.Fatalf("layout box background style = %q, want #eeeeee", got) }
	if div.paintItems[0].box != div { t.Fatal("first box paint item does not reference its owning layout box") }
	wantKinds := []foreignLayoutPaintKind{foreignPaintBox, foreignPaintTextLine, foreignPaintChild, foreignPaintTextLine}
	for i, want := range wantKinds { if div.paintItems[i].kind != want { t.Fatalf("paint item %d kind = %d, want %d", i, div.paintItems[i].kind, want) } }
	if got := div.paintItems[1].line.text; got != "beforeinside" { t.Fatalf("first text operation = %q, want %q", got, "beforeinside") }
	if div.paintItems[2].box == nil || div.paintItems[2].box.tag != "p" { t.Fatalf("block child operation = %#v, want p box", div.paintItems[2].box) }
	if got := div.paintItems[3].line.text; got != "after" { t.Fatalf("trailing text operation = %q, want after", got) }
}


// L968: background painting is transformed, clipped, and budget-accounted.
func TestPaintForeignLayoutBoxBackground(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0,0,8,8))
	box := &foreignLayoutBox{x:1,y:1,width:4,height:4,style:map[string]string{"background-color":"#ff0000"}}
	budget := &temporarySurfaceBudget{}
	if err:=paintForeignLayoutBoxBackground(dst,box,identity(),nil,budget);err!=nil{t.Fatalf("paint background: %v",err)}
	if got:=color.RGBAModel.Convert(dst.At(2,2)).(color.RGBA);got.R!=255||got.G!=0||got.B!=0||got.A!=255{t.Fatalf("interior pixel = %#v, want opaque red",got)}
	if got:=color.RGBAModel.Convert(dst.At(0,0)).(color.RGBA);got.A!=0{t.Fatalf("outside pixel = %#v, want transparent",got)}
	if budget.usedPixels!=0{t.Fatalf("mask budget after paint = %d, want released",budget.usedPixels)}
}

func TestPaintForeignLayoutBoxBackgroundRespectsInheritedClip(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,8,8))
	box:=&foreignLayoutBox{x:1,y:1,width:6,height:6,style:map[string]string{"background-color":"blue"}}
	clip:=[]foreignLayoutPoint{{0,0},{4,0},{4,8},{0,8}}
	if err:=paintForeignLayoutBoxBackground(dst,box,identity(),clip,&temporarySurfaceBudget{});err!=nil{t.Fatalf("paint clipped background: %v",err)}
	if got:=color.RGBAModel.Convert(dst.At(2,3)).(color.RGBA);got.B!=255||got.A!=255{t.Fatalf("inside clip pixel = %#v, want opaque blue",got)}
	if got:=color.RGBAModel.Convert(dst.At(5,3)).(color.RGBA);got.A!=0{t.Fatalf("outside clip pixel = %#v, want transparent",got)}
}

func TestPaintForeignLayoutBoxBackgroundRejectsInvalidInput(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,4,4))
	box:=&foreignLayoutBox{x:0,y:0,width:2,height:2,style:map[string]string{"background-color":"not-a-color"}}
	if err:=paintForeignLayoutBoxBackground(dst,box,identity(),nil,&temporarySurfaceBudget{});err==nil{t.Fatal("invalid color accepted")}
	box.style["background-color"]="red"
	if err:=paintForeignLayoutBoxBackground(dst,box,matrix{a:math.NaN(),d:1},nil,&temporarySurfaceBudget{});!errors.Is(err,ErrUnsupportedTransform){t.Fatalf("invalid transform error = %v",err)}
	if err:=paintForeignLayoutBoxBackground(dst,box,identity(),nil,nil);!errors.Is(err,ErrTemporaryPixelLimit){t.Fatalf("nil budget error = %v",err)}
}


// L968: ordered paint traversal stages supported work and rolls back on unsupported text.
func TestPaintForeignLayoutTreeBackgroundOrderAndRollback(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,12,8))
	root:=&foreignLayoutBox{x:0,y:0,width:10,height:6,effectiveClip:true,effectiveClipWidth:10,effectiveClipHeight:6,paintItems:[]foreignLayoutPaintItem{{kind:foreignPaintBox}}}
	root.paintItems[0].box=root
	child:=&foreignLayoutBox{x:2,y:2,width:4,height:3,effectiveClip:true,effectiveClipX:2,effectiveClipY:2,effectiveClipWidth:4,effectiveClipHeight:3,style:map[string]string{"background-color":"#00ff00"}}
	child.paintItems=[]foreignLayoutPaintItem{{kind:foreignPaintBox,box:child}}
	root.paintItems=append(root.paintItems,foreignLayoutPaintItem{kind:foreignPaintChild,box:child})
	budget:=&temporarySurfaceBudget{}
	if err:=paintForeignLayoutTree(dst,root,identity(),budget);err!=nil{t.Fatalf("paint tree: %v",err)}
	if got:=color.RGBAModel.Convert(dst.At(3,3)).(color.RGBA);got.G!=255||got.A!=255{t.Fatalf("child background pixel = %#v, want green",got)}
	if budget.usedPixels!=0{t.Fatalf("temporary pixels after paint = %d, want 0",budget.usedPixels)}

	before:=image.NewRGBA(dst.Bounds());copy(before.Pix,dst.Pix)
	root.paintItems=append(root.paintItems,foreignLayoutPaintItem{kind:foreignPaintTextLine,line:foreignLayoutLine{text:"unsupported"}})
	if err:=paintForeignLayoutTree(dst,root,identity(),budget);!errors.Is(err,ErrUnsupportedElement){t.Fatalf("unsupported text error = %v",err)}
	for i:=range dst.Pix{if dst.Pix[i]!=before.Pix[i]{t.Fatalf("destination mutated on failed traversal at byte %d",i)}}
	if budget.usedPixels!=0{t.Fatalf("temporary pixels after rollback = %d, want 0",budget.usedPixels)}
}

func TestPaintForeignLayoutTreeRejectsInvalidOperationsAndBudget(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,4,4))
	root:=&foreignLayoutBox{effectiveClip:true,effectiveClipWidth:4,effectiveClipHeight:4,paintItems:[]foreignLayoutPaintItem{{kind:foreignPaintBox}}}
	root.paintItems[0].box=root
	if err:=paintForeignLayoutTree(dst,root,identity(),nil);!errors.Is(err,ErrTemporaryPixelLimit){t.Fatalf("nil budget error = %v",err)}
	budget:=&temporarySurfaceBudget{usedPixels:maxTemporarySurfacePixels}
	if err:=paintForeignLayoutTree(dst,root,identity(),budget);!errors.Is(err,ErrTemporaryPixelLimit){t.Fatalf("exhausted budget error = %v",err)}
	root.paintItems=[]foreignLayoutPaintItem{{kind:foreignLayoutPaintKind(255)}}
	if err:=paintForeignLayoutTree(dst,root,identity(),&temporarySurfaceBudget{});!errors.Is(err,ErrUnsupportedElement){t.Fatalf("unknown operation error = %v",err)}
}


// L969 groundwork: transformed and translucent box backgrounds must retain
// the same bounded mask/compositing behavior as axis-aligned opaque boxes.
func TestPaintForeignLayoutBoxBackgroundTransformedAndTranslucent(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,10,8))
	box:=&foreignLayoutBox{x:1,y:1,width:3,height:2,style:map[string]string{"background-color":"#ff000080"}}
	// Rotate 90 degrees around the origin, then translate into the target.
	transform:=matrix{a:0,b:1,c:-1,d:0,e:8,f:0}
	budget:=&temporarySurfaceBudget{}
	if err:=paintForeignLayoutBoxBackground(dst,box,transform,nil,budget);err!=nil{t.Fatalf("transformed translucent background: %v",err)}
	inside:=color.RGBAModel.Convert(dst.At(6,2)).(color.RGBA)
	if inside.R<240||inside.G>8||inside.B>8||inside.A<120||inside.A>136{t.Fatalf("transformed translucent pixel = %#v",inside)}
	outside:=color.RGBAModel.Convert(dst.At(2,2)).(color.RGBA)
	if outside.A!=0{t.Fatalf("outside transformed box alpha = %d, want 0",outside.A)}
	if budget.usedPixels!=0{t.Fatalf("temporary pixels after transformed paint = %d, want 0",budget.usedPixels)}
}

func TestPaintForeignLayoutTreeRejectsInvalidClipBeforeCommit(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,8,8))
	before:=image.NewRGBA(dst.Bounds());copy(before.Pix,dst.Pix)
	root:=&foreignLayoutBox{x:0,y:0,width:4,height:4,effectiveClip:true,effectiveClipWidth:math.NaN(),effectiveClipHeight:4,paintItems:[]foreignLayoutPaintItem{{kind:foreignPaintBox}}}
	root.paintItems[0].box=root
	if err:=paintForeignLayoutTree(dst,root,identity(),&temporarySurfaceBudget{});!errors.Is(err,ErrUnsupportedTransform){t.Fatalf("invalid clip error = %v",err)}
	for i:=range dst.Pix{if dst.Pix[i]!=before.Pix[i]{t.Fatalf("destination mutated despite invalid clip at byte %d",i)}}
}


// L970: inline text runs retain inherited and overridden computed style.
func TestForeignLayoutTextRunsPreserveInlineStyleAndOrder(t *testing.T) {
	parent, err := foreignNodeMetrics(&foreignLayoutNode{style:map[string]string{
		"font-size":"18px", "color":"#123456", "white-space":"pre-wrap",
	}}, foreignLayoutMetrics{fontSize:16,lineHeight:19.2,whiteSpace:"normal"})
	if err != nil { t.Fatalf("parent metrics: %v",err) }
	child, err := foreignNodeMetrics(&foreignLayoutNode{style:map[string]string{
		"font-size":"12px", "font-weight":"bold",
	}}, parent)
	if err != nil { t.Fatalf("child metrics: %v",err) }
	line := foreignLayoutLine{}
	runCount := 0
	if err:=appendForeignTextRun(&line,"A",parent,&runCount);err!=nil{t.Fatal(err)}
	if err:=appendForeignTextRun(&line,"B",parent,&runCount);err!=nil{t.Fatal(err)}
	if err:=appendForeignTextRun(&line,"C",child,&runCount);err!=nil{t.Fatal(err)}
	if err:=appendForeignTextRun(&line,"D",child,&runCount);err!=nil{t.Fatal(err)}
	if line.text!="ABCD" { t.Fatalf("line text = %q",line.text) }
	if len(line.runs)!=2 || runCount!=2 { t.Fatalf("runs=%d aggregate=%d, want 2",len(line.runs),runCount) }
	if line.runs[0].text!="AB" || line.runs[0].fontSize!=18 || line.runs[0].whiteSpace!="pre-wrap" || line.runs[0].style["color"]!="#123456" {
		t.Fatalf("inherited run = %#v",line.runs[0])
	}
	if line.runs[1].text!="CD" || line.runs[1].fontSize!=12 || line.runs[1].style["font-weight"]!="bold" || line.runs[1].style["color"]!="#123456" {
		t.Fatalf("overridden run = %#v",line.runs[1])
	}
	child.style["font-weight"]="normal"
	if line.runs[1].style["font-weight"]!="bold" { t.Fatal("run style aliases mutable source declarations") }
}

func TestForeignLayoutTextRunsTrimCollapsedSpaceAndEnforceBudget(t *testing.T) {
	metrics:=foreignLayoutMetrics{fontSize:10,lineHeight:12,whiteSpace:"normal",style:map[string]string{"color":"black"}}
	line:=foreignLayoutLine{}
	count:=0
	if err:=appendForeignTextRun(&line,"word ",metrics,&count);err!=nil{t.Fatal(err)}
	trimForeignLayoutLineSpace(&line)
	if line.text!="word" || len(line.runs)!=1 || line.runs[0].text!="word" { t.Fatalf("trimmed line=%#v",line) }
	count=maxForeignObjectTextRuns
	if err:=appendForeignTextRun(&line,"!",foreignLayoutMetrics{fontSize:10,lineHeight:12,whiteSpace:"normal",style:map[string]string{"color":"red"}},&count);!errors.Is(err,ErrDocumentTooComplex) {
		t.Fatalf("run budget error = %v, want ErrDocumentTooComplex",err)
	}
}


func TestForeignInlineStylePreservesFontFamilyForDeferredGlyphResolution(t *testing.T) {
	style,err:=parseForeignInlineStyle("font-family: sans-serif; font-size: 14px; font-weight: 600")
	if err!=nil { t.Fatal(err) }
	if style["font-family"]!="sans-serif" || style["font-size"]!="14px" || style["font-weight"]!="600" {
		t.Fatalf("font declarations were not retained: %#v",style)
	}
	metrics,err:=foreignNodeMetrics(&foreignLayoutNode{style:style},foreignLayoutMetrics{
		fontSize:16,lineHeight:19.2,whiteSpace:"normal",
	})
	if err!=nil { t.Fatal(err) }
	line:=foreignLayoutLine{}
	count:=0
	if err:=appendForeignTextRun(&line,"glyph",metrics,&count);err!=nil { t.Fatal(err) }
	if len(line.runs)!=1 || line.runs[0].style["font-family"]!="sans-serif" {
		t.Fatalf("font-family missing from retained run: %#v",line.runs)
	}
}


func TestForeignFontResourceSnapshotBoundsAndDeterministicDescriptors(t *testing.T) {
	source := []byte{1, 2, 3, 4}
	resources, err := cloneForeignFontResources([]foreignFontResource{{
		family: " Example Sans ", weight: "400", style: "NORMAL", data: source,
	}})
	if err != nil { t.Fatal(err) }
	if len(resources) != 1 || resources[0].family != "Example Sans" ||
		resources[0].weight != "400" || resources[0].style != "normal" {
		t.Fatalf("normalized font resource = %#v", resources)
	}
	source[0] = 99
	if resources[0].data[0] != 1 {
		t.Fatal("font resource snapshot aliases caller-owned bytes")
	}
	resources[0].data[1] = 88
	if source[1] != 2 {
		t.Fatal("font resource snapshot mutation leaked to caller")
	}

	for _, tc := range []struct {
		name string
		resources []foreignFontResource
		want error
	}{
		{name: "empty bytes", resources: []foreignFontResource{{family:"A",data:nil}}},
		{name: "oversized resource", resources: []foreignFontResource{{family:"A",data:make([]byte,maxForeignFontResourceBytes+1)}}},
		{name: "invalid weight", resources: []foreignFontResource{{family:"A",weight:"450",data:[]byte{1}}}},
		{name: "invalid style", resources: []foreignFontResource{{family:"A",style:"oblique 12deg",data:[]byte{1}}}},
		{name: "duplicate descriptor", resources: []foreignFontResource{{family:"A",data:[]byte{1}},{family:"a",weight:"normal",style:"normal",data:[]byte{2}}}},
	} {
		t.Run(tc.name,func(t *testing.T) {
			if _,err:=cloneForeignFontResources(tc.resources);err==nil {
				t.Fatal("invalid font resource set accepted")
			}
		})
	}
	tooMany := make([]foreignFontResource,maxForeignFontResources+1)
	for i := range tooMany { tooMany[i]=foreignFontResource{family:fmt.Sprintf("Font %d",i),data:[]byte{1}} }
	if _,err:=cloneForeignFontResources(tooMany);!errors.Is(err,ErrDocumentTooComplex) {
		t.Fatalf("resource-count budget error=%v",err)
	}
	if _,err:=cloneForeignFontResources([]foreignFontResource{{
		family:"A",data:make([]byte,maxForeignFontResourceBytes),
	},{family:"B",data:make([]byte,maxForeignFontResourceBytes),
	},{family:"C",data:[]byte{1}}});!errors.Is(err,ErrInputTooLarge) {
		t.Fatalf("aggregate resource budget error=%v",err)
	}
}

func TestForeignGlyphResultValidationBoundsAndMaskContract(t *testing.T) {
	valid := foreignGlyphResult{
		mask:image.NewAlpha(image.Rect(0,0,3,5)),
		bounds:image.Rect(0,0,3,5),
		advance:4.5,
	}
	if err:=validateForeignGlyphResult(valid);err!=nil { t.Fatalf("valid glyph rejected: %v",err) }
	space:=foreignGlyphResult{advance:5}
	if err:=validateForeignGlyphResult(space);err!=nil { t.Fatalf("spacing glyph rejected: %v",err) }
	cases:=[]struct{name string; value foreignGlyphResult}{
		{name:"negative advance",value:foreignGlyphResult{advance:-1}},
		{name:"non-finite advance",value:foreignGlyphResult{advance:math.Inf(1)}},
		{name:"mask mismatch",value:foreignGlyphResult{mask:image.NewAlpha(image.Rect(0,0,2,2)),bounds:image.Rect(0,0,1,1),advance:1}},
		{name:"bounds without mask",value:foreignGlyphResult{bounds:image.Rect(0,0,1,1),advance:1}},
		{name:"oversized dimensions",value:foreignGlyphResult{bounds:image.Rect(0,0,maxForeignGlyphDimension+1,1),advance:1}},
		{name:"oversized area",value:foreignGlyphResult{bounds:image.Rect(0,0,maxForeignGlyphPixels,2),advance:1}},
	}
	for _,tc:=range cases { t.Run(tc.name,func(t *testing.T){
		if err:=validateForeignGlyphResult(tc.value);err==nil { t.Fatal("expected invalid glyph result to be rejected") }
	}) }
}


func TestForeignFontFamilyListParsingAndUnicodeScalars(t *testing.T) {
	got,err:=parseForeignFontFamilyList(`"Noto Sans", serif, 'Example, Display'`)
	if err!=nil { t.Fatal(err) }
	want:=[]string{"Noto Sans","serif","Example, Display"}
	if !reflect.DeepEqual(got,want) { t.Fatalf("families=%#v want %#v",got,want) }
	for _,raw:=range []string{"", "serif,", "'unterminated", "serif, \"bad'"} {
		if _,err:=parseForeignFontFamilyList(raw);err==nil { t.Errorf("expected invalid family list %q to fail",raw) }
	}
	if _,err:=parseForeignFontFamilyList(strings.Repeat("x",maxForeignFontFamilyListBytes+1));!errors.Is(err,ErrDocumentTooComplex) {
		t.Fatalf("family-list byte budget error=%v",err)
	}
	if _,err:=parseForeignFontFamilyList(strings.Repeat("x",maxForeignFontFamilyNameBytes+1));!errors.Is(err,ErrDocumentTooComplex) {
		t.Fatalf("family-name byte budget error=%v",err)
	}
	if _,err:=parseForeignFontFamilyList(string([]byte{0xff}));err==nil {
		t.Fatal("invalid UTF-8 family list must be rejected")
	}
	for _,tc:=range []struct{value rune; valid bool}{
		{value:0,valid:true},{value:'A',valid:true},{value:0x1F642,valid:true},
		{value:-1,valid:false},{value:0xD800,valid:false},{value:0xDFFF,valid:false},{value:utf8.MaxRune+1,valid:false},
	} {
		if got:=validForeignUnicodeScalar(tc.value);got!=tc.valid { t.Errorf("validForeignUnicodeScalar(%U)=%v want %v",tc.value,got,tc.valid) }
	}
}


type testForeignFontFace struct {
	glyphs map[rune]foreignGlyphResult
	missing map[rune]bool
	kern float64
	err error
}

func (f *testForeignFontFace) Glyph(value rune) (foreignGlyphResult,bool,error) {
	if f.err!=nil { return foreignGlyphResult{},false,f.err }
	if f.missing[value] { return foreignGlyphResult{},false,nil }
	glyph,ok:=f.glyphs[value]
	return glyph,ok,nil
}
func (f *testForeignFontFace) Kern(left,right rune) float64 { return f.kern }

type testForeignFontProvider struct {
	faces map[string]foreignFontFace
	missing map[string]bool
	order []string
	errFamily string
	err error
}
func (p *testForeignFontProvider) Resolve(family,weight,style string) (foreignFontFace,bool,error) {
	p.order=append(p.order,family)
	if family==p.errFamily && p.err!=nil { return nil,false,p.err }
	if p.missing[family] { return nil,false,nil }
	face,ok:=p.faces[family]
	return face,ok,nil
}

func TestForeignFontResolutionFallbackOrderAndProviderErrors(t *testing.T) {
	face:=&testForeignFontFace{}
	provider:=&testForeignFontProvider{
		faces:map[string]foreignFontFace{"Noto Sans":face},
		missing:map[string]bool{"Missing":true},
	}
	got,name,err:=resolveForeignFontFace(provider,[]string{"Missing","Noto Sans","serif"},"400","normal")
	if err!=nil || got!=face || name!="Noto Sans" { t.Fatalf("resolved face=%v family=%q err=%v",got,name,err) }
	if !reflect.DeepEqual(provider.order,[]string{"Missing","Noto Sans"}) { t.Fatalf("resolution order=%v",provider.order) }

	provider=&testForeignFontProvider{missing:map[string]bool{"first":true,"second":true}}
	got,name,err=resolveForeignFontFace(provider,[]string{"first","second"},"400","normal")
	if err!=nil || got!=nil || name!="" { t.Fatalf("missing families result=(%v,%q,%v)",got,name,err) }

	provider=&testForeignFontProvider{errFamily:"broken",err:errors.New("font decode failed")}
	if _,_,err:=resolveForeignFontFace(provider,[]string{"broken","fallback"},"400","normal");err==nil {
		t.Fatal("provider error must not silently fall through to another family")
	}
	if _,_,err:=resolveForeignFontFace(nil,[]string{"sans-serif"},"400","normal");err==nil { t.Fatal("nil provider must fail") }
}

func TestForeignGlyphLookupAndKerningValidation(t *testing.T) {
	face:=&testForeignFontFace{
		glyphs:map[rune]foreignGlyphResult{'A':{mask:image.NewAlpha(image.Rect(0,0,2,3)),bounds:image.Rect(0,0,2,3),advance:2.5}},
		kern:-0.25,
	}
	glyph,found,err:=lookupForeignGlyph(face,'A')
	if err!=nil || !found || glyph.advance!=2.5 { t.Fatalf("glyph=(%#v,%v,%v)",glyph,found,err) }
	if _,found,err:=lookupForeignGlyph(face,'Z');err!=nil || found { t.Fatalf("missing glyph=(%v,%v)",found,err) }
	if _,_,err:=lookupForeignGlyph(face,rune(0xD800));err==nil { t.Fatal("surrogate lookup must fail") }
	if kern,err:=foreignGlyphKerning(face,'A','V');err!=nil || kern!=-0.25 { t.Fatalf("kerning=(%v,%v)",kern,err) }
	face.kern=math.Inf(1)
	if _,err:=foreignGlyphKerning(face,'A','V');err==nil { t.Fatal("non-finite kerning must fail") }
}


func TestForeignGlyphPerCharacterFallbackKeepsWinningFace(t *testing.T) {
	primary:=&testForeignFontFace{
		glyphs:map[rune]foreignGlyphResult{'A':{advance:5}},
		missing:map[rune]bool{'界':true},
		kern:0.5,
	}
	fallback:=&testForeignFontFace{
		glyphs:map[rune]foreignGlyphResult{'界':{advance:9}},
		kern:-0.25,
	}
	glyph,index,found,err:=lookupForeignGlyphWithFallback([]foreignFontFace{primary,fallback},'A')
	if err!=nil || !found || index!=0 || glyph.advance!=5 { t.Fatalf("primary glyph=(%#v,%d,%v,%v)",glyph,index,found,err) }
	glyph,index,found,err=lookupForeignGlyphWithFallback([]foreignFontFace{primary,fallback},'界')
	if err!=nil || !found || index!=1 || glyph.advance!=9 { t.Fatalf("fallback glyph=(%#v,%d,%v,%v)",glyph,index,found,err) }
	if kern,err:=foreignGlyphKerning([]foreignFontFace{primary,fallback}[index],'界','文');err!=nil || kern!=-0.25 {
		t.Fatalf("fallback-face kerning=(%v,%v)",kern,err)
	}
	if _,index,found,err:=lookupForeignGlyphWithFallback([]foreignFontFace{primary,fallback},'Z');err!=nil || found || index!=-1 {
		t.Fatalf("missing fallback result=(%d,%v,%v)",index,found,err)
	}
	if _,_,_,err:=lookupForeignGlyphWithFallback([]foreignFontFace{primary,fallback},rune(0xD800));err==nil {
		t.Fatal("invalid scalar must fail before fallback iteration")
	}
}


func TestForeignTextRunMeasurementPlacesGlyphsAndAppliesSameFaceKerning(t *testing.T) {
	face:=&testForeignFontFace{
		glyphs:map[rune]foreignGlyphResult{'A':{advance:5},'V':{advance:5},'界':{advance:8}},
		kern:-0.25,
	}
	measured,err:=measureForeignTextRun("AV",[]foreignFontFace{face},12,false)
	if err!=nil { t.Fatal(err) }
	if measured.advance!=9.75 || len(measured.placements)!=2 {
		t.Fatalf("measurement advance=%v placements=%#v",measured.advance,measured.placements)
	}
	if measured.placements[0].originX!=0 || measured.placements[1].originX!=4.75 || measured.placements[1].baseline!=12 {
		t.Fatalf("glyph placements=%#v",measured.placements)
	}
}

func TestForeignTextRunMeasurementDoesNotKernAcrossFallbackFaces(t *testing.T) {
	primary:=&testForeignFontFace{glyphs:map[rune]foreignGlyphResult{'A':{advance:5}},kern:-1}
	fallback:=&testForeignFontFace{glyphs:map[rune]foreignGlyphResult{'V':{advance:7}},kern:-2}
	measured,err:=measureForeignTextRun("AV",[]foreignFontFace{primary,fallback},0,false)
	if err!=nil { t.Fatal(err) }
	if measured.advance!=12 || measured.placements[1].originX!=5 || measured.placements[1].faceIndex!=1 {
		t.Fatalf("cross-face kerning occurred: %#v",measured)
	}
}

func TestForeignTextRunMeasurementMissingGlyphAndInputLimits(t *testing.T) {
	face:=&testForeignFontFace{glyphs:map[rune]foreignGlyphResult{'A':{advance:3}}}
	if _,err:=measureForeignTextRun("AZ",[]foreignFontFace{face},0,false);err==nil {
		t.Fatal("missing glyph must fail when omissions are disabled")
	}
	measured,err:=measureForeignTextRun("AZ",[]foreignFontFace{face},0,true)
	if err!=nil || len(measured.missing)!=1 || measured.missing[0]!='Z' || measured.advance!=3 {
		t.Fatalf("allowed missing glyph result=(%#v,%v)",measured,err)
	}
	for _,value:=range []string{string([]byte{0xff}),"A"} {
		baseline:=0.0
		if value=="A" { baseline=math.Inf(1) }
		if _,err:=measureForeignTextRun(value,[]foreignFontFace{face},baseline,false);err==nil {
			t.Errorf("invalid text/baseline accepted: %q baseline=%v",value,baseline)
		}
	}
	if _,err:=measureForeignTextRun(strings.Repeat("A",maxForeignGlyphPlacements+1),[]foreignFontFace{face},0,false);!errors.Is(err,ErrDocumentTooComplex) {
		t.Fatalf("placement budget error=%v",err)
	}
}


func TestCompositeForeignGlyphMaskAppliesTransformClipAndOpacity(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,6,5))
	mask:=image.NewAlpha(image.Rect(0,0,2,2))
	for y:=0;y<2;y++ { for x:=0;x<2;x++ { mask.SetAlpha(x,y,color.Alpha{A:255}) } }
	glyph:=foreignGlyphResult{mask:mask,bounds:mask.Bounds(),advance:2}
	transform:=matrix{a:1,d:1,e:2,f:1}
	clip:=floatBounds{minX:0,minY:0,maxX:1,maxY:2,valid:true}
	if err:=compositeForeignGlyphMask(dst,glyph,transform,clip,color.NRGBA{R:255,A:255},0.5);err!=nil { t.Fatal(err) }
	if got:=dst.RGBAAt(2,1);got.R!=255||got.A!=128 { t.Fatalf("clipped glyph pixel=%#v",got) }
	if got:=dst.RGBAAt(3,1);got.A!=0 { t.Fatalf("pixel outside local clip was painted: %#v",got) }
	if got:=dst.RGBAAt(2,2);got.R!=255||got.A!=128 { t.Fatalf("second clipped row=%#v",got) }
	if got:=dst.RGBAAt(4,4);got.A!=0 { t.Fatalf("pixel outside glyph was painted: %#v",got) }
}

func TestCompositeForeignGlyphMaskSupportsScaleAndRejectsInvalidOpacity(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,8,8))
	mask:=image.NewAlpha(image.Rect(0,0,1,1))
	mask.SetAlpha(0,0,color.Alpha{A:255})
	glyph:=foreignGlyphResult{mask:mask,bounds:mask.Bounds(),advance:1}
	transform:=matrix{a:2,d:2,e:2,f:2}
	if err:=compositeForeignGlyphMask(dst,glyph,transform,floatBounds{},color.Black,1);err!=nil { t.Fatal(err) }
	if dst.RGBAAt(2,2).A==0 || dst.RGBAAt(3,3).A==0 { t.Fatalf("scaled glyph did not cover expected pixels") }
	if err:=compositeForeignGlyphMask(dst,glyph,identity(),floatBounds{},color.Black,math.NaN());err==nil {
		t.Fatal("NaN opacity must be rejected")
	}
	if err:=compositeForeignGlyphMask(dst,glyph,identity(),floatBounds{},color.Black,1.1);err==nil {
		t.Fatal("opacity above one must be rejected")
	}
}


func TestCompositeForeignGlyphMaskRejectsInvalidClipAndBoundsExtremeTransform(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,4,4))
	mask:=image.NewAlpha(image.Rect(0,0,1,1))
	mask.SetAlpha(0,0,color.Alpha{A:255})
	glyph:=foreignGlyphResult{mask:mask,bounds:mask.Bounds(),advance:1}
	invalidClip:=floatBounds{minX:0,minY:0,maxX:math.NaN(),maxY:1,valid:true}
	if err:=compositeForeignGlyphMask(dst,glyph,identity(),invalidClip,color.Black,1);err==nil {
		t.Fatal("non-finite clip bounds must be rejected")
	}
	extreme:=matrix{a:1,d:1,e:1e300,f:-1e300}
	if err:=compositeForeignGlyphMask(dst,glyph,extreme,floatBounds{},color.Black,1);err!=nil {
		t.Fatalf("finite offscreen transform should clip safely: %v",err)
	}
	for _,pixel:=range dst.Pix {
		if pixel!=0 { t.Fatal("offscreen glyph unexpectedly modified destination") }
	}
}

type testPublicFontFace struct {
	closed bool
}

func (f *testPublicFontFace) Glyph(value rune) (Glyph,bool,error) {
	if f.closed { return Glyph{},false,errors.New("closed") }
	mask:=image.NewAlpha(image.Rect(0,0,1,1))
	mask.SetAlpha(0,0,color.Alpha{A:255})
	return Glyph{Mask:mask,Bounds:mask.Bounds(),Advance:1},value=='A',nil
}
func (f *testPublicFontFace) Kern(left,right rune) float64 { return -0.25 }
func (f *testPublicFontFace) GlyphAtSize(value rune, fontSize float64) (Glyph,bool,error) {
 if f.closed { return Glyph{},false,errors.New("closed") }
 if value!='A' { return Glyph{},false,nil }
 width,height:=int(math.Ceil(fontSize)),int(math.Ceil(fontSize))
 mask:=image.NewAlpha(image.Rect(0,0,width,height))
 for y:=0;y<height;y++ { for x:=0;x<width;x++ { mask.SetAlpha(x,y,color.Alpha{A:255}) } }
 return Glyph{Mask:mask,Bounds:mask.Bounds(),Advance:fontSize},true,nil
}
func (f *testPublicFontFace) KernAtSize(left,right rune,fontSize float64) float64 { return -0.25*fontSize }
func (f *testPublicFontFace) MetricsAtSize(fontSize float64) (FontMetrics,error) {
 if f.closed { return FontMetrics{},errors.New("closed") }
 return FontMetrics{Ascent:fontSize*0.75,Descent:fontSize*0.2,LineGap:fontSize*0.05},nil
}
func (f *testPublicFontFace) XHeightAtSize(fontSize float64) (float64,error) {
 if f.closed { return 0,errors.New("closed") }
 return fontSize*0.62,nil
}
func (f *testPublicFontFace) Close() error { f.closed=true;return nil }

type testPublicFontProvider struct { face *testPublicFontFace }
func (p testPublicFontProvider) Resolve(family,weight,style string)(FontFace,bool,error) {
	if family!="Example Sans" { return nil,false,nil }
	return p.face,true,nil
}

type countingPublicFontProvider struct {
	face FontFace
	calls map[string]int
}

func (p *countingPublicFontProvider) Resolve(family, weight, style string) (FontFace, bool, error) {
	if p.calls == nil { p.calls = make(map[string]int) }
	key := family + "|" + weight + "|" + style
	p.calls[key]++
	if family != "Cached Sans" { return nil, false, nil }
	return p.face, true, nil
}

func TestRenderScopedForeignFontProviderCachesFoundAndMissingFaces(t *testing.T) {
	face := &closeTrackingFontFace{}
	public := &countingPublicFontProvider{face: face}
	budget := &temporarySurfaceBudget{}
	provider := foreignFontProviderAdapter{provider: public, budget: budget}

	first, found, err := provider.Resolve("Cached Sans", "400", "normal")
	if err != nil || !found { t.Fatalf("first found-font resolution: found=%v err=%v", found, err) }
	second, found, err := provider.Resolve("Cached Sans", "400", "normal")
	if err != nil || !found { t.Fatalf("cached found-font resolution: found=%v err=%v", found, err) }
	if first != second { t.Fatal("cached resolution returned a different face adapter") }
	if got := public.calls["Cached Sans|400|normal"]; got != 1 {
		t.Fatalf("found face provider calls=%d, want 1", got)
	}
	if len(budget.ownedFontFaces) != 1 { t.Fatalf("owned font faces=%d, want 1", len(budget.ownedFontFaces)) }

	for i := 0; i < 2; i++ {
		if _, found, err := provider.Resolve("Missing Sans", "400", "normal"); err != nil || found {
			t.Fatalf("missing-font resolution %d: found=%v err=%v", i, found, err)
		}
	}
	if got := public.calls["Missing Sans|400|normal"]; got != 1 {
		t.Fatalf("missing family provider calls=%d, want 1", got)
	}
	if err := budget.closeForeignFontFaces(); err != nil { t.Fatal(err) }
	if face.calls != 1 { t.Fatalf("cached face close calls=%d, want exactly 1", face.calls) }
	if _, _, err := provider.Resolve("Cached Sans", "400", "normal"); err == nil {
		t.Fatal("closed render-scoped provider unexpectedly returned a cached face")
	}
}

func TestPublicFontProviderBridgeExposesSelectedFontXHeight(t *testing.T) {
	publicFace := &testPublicFontFace{}
	provider := foreignFontProviderAdapter{provider: testPublicFontProvider{face: publicFace}}
	face, found, err := provider.Resolve("Example Sans", "normal", "normal")
	if err != nil || !found { t.Fatalf("resolve public face: found=%v err=%v", found, err) }
	got, err := lookupForeignFontXHeightAtSize(face, 20)
	if err != nil { t.Fatalf("lookup selected-font x-height: %v", err) }
	if math.Abs(got-12.4) > 1e-9 { t.Fatalf("x-height=%v, want 12.4 CSS px", got) }
	publicFace.Close()
	if _, err := lookupForeignFontXHeightAtSize(face, 20); err == nil { t.Fatal("closed face x-height lookup unexpectedly succeeded") }
}

func TestValidateForeignFontXHeight(t *testing.T) {
	for _, tc := range []struct{name string; xHeight, fontSize float64; valid bool}{
		{"valid", 8, 16, true},
		{"zero", 0, 16, false},
		{"negative", -1, 16, false},
		{"greater than em", 17, 16, false},
		{"infinite", math.Inf(1), 16, false},
		{"nan", math.NaN(), 16, false},
		{"invalid font size", 8, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateForeignFontXHeight(tc.xHeight, tc.fontSize)
			if (err == nil) != tc.valid { t.Fatalf("validation error=%v, valid=%v", err, tc.valid) }
		})
	}
}

func TestPublicFontProviderBridgePreservesGlyphContract(t *testing.T) {
	publicFace:=&testPublicFontFace{}
	provider:=foreignFontProviderAdapter{provider:testPublicFontProvider{face:publicFace}}
	face,found,err:=provider.Resolve("Example Sans","normal","normal")
	if err!=nil||!found { t.Fatalf("resolve public face: found=%v err=%v",found,err) }
	glyph,found,err:=lookupForeignGlyph(face,'A')
	if err!=nil||!found { t.Fatalf("lookup public glyph: found=%v err=%v",found,err) }
	if glyph.bounds!=image.Rect(0,0,1,1)||glyph.advance!=1||glyph.mask.AlphaAt(0,0).A!=255 {
		t.Fatalf("adapted glyph mismatch: %#v",glyph)
	}
	if got:=face.Kern('A','V');got!=-0.25 { t.Fatalf("kerning=%v",got) }
	publicFace.Close()
	if _,found,err:=provider.Resolve("Missing","normal","normal");err!=nil||found {
		t.Fatalf("missing family result: found=%v err=%v",found,err)
	}
}

func TestPublicFontProviderBridgePropagatesErrorsAndRejectsNilFace(t *testing.T) {
	provider:=foreignFontProviderAdapter{provider:testPublicFontProvider{face:nil}}
	if _,found,err:=provider.Resolve("Example Sans","normal","normal");err==nil||!found {
		t.Fatalf("nil face must be rejected: found=%v err=%v",found,err)
	}
	if _,found,err:=(foreignFontProviderAdapter{}).Resolve("Example Sans","normal","normal");err==nil||found {
		t.Fatalf("nil provider must be rejected: found=%v err=%v",found,err)
	}
}

type closeTrackingFontFace struct { calls int; closeErr error }
func (f *closeTrackingFontFace) Glyph(rune)(Glyph,bool,error){return Glyph{},false,nil}
func (f *closeTrackingFontFace) Kern(rune,rune)float64{return 0}
func (f *closeTrackingFontFace) Close()error{f.calls++;return f.closeErr}

func TestRenderScopedFontFaceOwnershipClosesInReverseOrder(t *testing.T) {
	first:=&closeTrackingFontFace{}
	second:=&closeTrackingFontFace{closeErr:errors.New("close second")}
	budget:=&temporarySurfaceBudget{}
	if err:=budget.ownForeignFontFace(first);err!=nil{t.Fatal(err)}
	if err:=budget.ownForeignFontFace(second);err!=nil{t.Fatal(err)}
	if err:=budget.closeForeignFontFaces();err==nil||!strings.Contains(err.Error(),"close second"){
		t.Fatalf("expected aggregated close error, got %v",err)
	}
	if first.calls!=1||second.calls!=1{t.Fatalf("close calls first=%d second=%d",first.calls,second.calls)}
	if err:=budget.closeForeignFontFaces();err!=nil{t.Fatalf("second close must be idempotent: %v",err)}
	if first.calls!=1||second.calls!=1{t.Fatal("faces closed more than once")}
	if err:=budget.ownForeignFontFace(&closeTrackingFontFace{});err==nil{t.Fatal("closed budget accepted a new face")}
}

func TestRenderAcceptsOptionalFontProviderWithoutTakingProviderOwnership(t *testing.T) {
	provider:=testPublicFontProvider{face:&testPublicFontFace{}}
	opts:=DefaultOptions()
	opts.FontProvider=provider
	if _,err:=Render([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2"><rect width="2" height="2" fill="red"/></svg>`),opts);err!=nil{
		t.Fatalf("render with optional font provider: %v",err)
	}
	if provider.face.closed{t.Fatal("renderer closed a provider-owned font face that it never resolved")}
}

func TestForeignLayoutTextLinePaintsRegisteredGlyph(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,8,8))
	face:=&testPublicFontFace{}
	budget:=&temporarySurfaceBudget{}
	budget.fontProvider=foreignFontProviderAdapter{provider:testPublicFontProvider{face:face},budget:budget}
	box:=&foreignLayoutBox{effectiveClip:true,effectiveClipX:0,effectiveClipY:0,effectiveClipWidth:8,effectiveClipHeight:8}
	line:=foreignLayoutLine{x:1,y:2,text:"A",runs:[]foreignLayoutTextRun{{text:"A",fontSize:1,style:map[string]string{"font-family":`Missing, "Example Sans"`,"color":"#ff0000"}}}}
	if err:=paintForeignLayoutTextLine(dst,box,line,identity(),nil,budget);err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(dst.At(1,2)).(color.NRGBA)
	if got.R<250||got.G!=0||got.B!=0||got.A<250{t.Fatalf("glyph pixel=%#v",got)}
	if face.closed { t.Fatal("font face was closed before render cleanup") }
	if err:=budget.closeForeignFontFaces();err!=nil{t.Fatal(err)}
	if !face.closed { t.Fatal("font face not closed") }
}

func TestForeignLayoutTextLineRejectsMissingProviderAndFontFamily(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,4,4))
	box:=&foreignLayoutBox{effectiveClip:true,effectiveClipWidth:4,effectiveClipHeight:4}
	line:=foreignLayoutLine{text:"A",runs:[]foreignLayoutTextRun{{text:"A",style:map[string]string{}}}}
	if err:=paintForeignLayoutTextLine(dst,box,line,identity(),nil,&temporarySurfaceBudget{});!errors.Is(err,ErrUnsupportedElement){
		t.Fatalf("missing provider error=%v",err)
	}
	budget:=&temporarySurfaceBudget{fontProvider:foreignFontProviderAdapter{provider:testPublicFontProvider{face:&testPublicFontFace{}}}}
	if err:=paintForeignLayoutTextLine(dst,box,line,identity(),nil,budget);!errors.Is(err,ErrUnsupportedElement){
		t.Fatalf("missing font-family error=%v",err)
	}
	if !reflect.DeepEqual(dst.Pix,make([]byte,len(dst.Pix))){t.Fatal("failed text paint modified destination")}
}

func TestForeignObjectViewportGeometryResolvesLengthsAndZeroSize(t *testing.T) {
 node := &svgNode{name:"foreignObject",namespaceURI:svgNamespaceURI,attrs:map[string]string{
  "x":"10%","y":"2em","width":"50%","height":"0",
 }}
 got,err:=foreignObjectViewportGeometry(node,200,100,10,16)
 if err!=nil { t.Fatal(err) }
 if got.x!=20 || got.y!=20 || got.width!=100 || got.height!=0 {
  t.Fatalf("resolved foreignObject geometry=%#v",got)
 }
}

func TestForeignObjectViewportGeometryRejectsInvalidContextAndNode(t *testing.T) {
 valid:=&svgNode{name:"foreignObject",namespaceURI:svgNamespaceURI,attrs:map[string]string{"width":"10","height":"10"}}
 if _,err:=foreignObjectViewportGeometry(valid,math.NaN(),100,16,16);err==nil {
  t.Fatal("non-finite viewport must be rejected")
 }
 if _,err:=foreignObjectViewportGeometry(&svgNode{name:"rect",namespaceURI:svgNamespaceURI},100,100,16,16);err==nil {
  t.Fatal("non-foreignObject node must be rejected")
 }
 if _,err:=foreignObjectViewportGeometry(valid,100,100,16,16);err!=nil {
  t.Fatalf("valid geometry rejected: %v",err)
 }
}

func TestForeignObjectViewportDeviceClipTransformsAndIntersectsSurface(t *testing.T) {
 node:=&svgNode{name:"foreignObject",namespaceURI:svgNamespaceURI,attrs:map[string]string{
  "x":"-5","y":"5","width":"20","height":"10",
 }}
 // Rotate the local viewport around the origin, then translate it into the
 // destination surface. The resulting polygon must remain clipped, not AABB-expanded.
 transform:=matrix{a:0,b:1,c:-1,d:0,e:15,f:0}
 got,err:=foreignObjectViewportDeviceClip(node,100,100,16,16,"auto",transform,image.Rect(0,0,20,20))
 if err!=nil {t.Fatal(err)}
 if len(got)<3 {t.Fatalf("device clip has too few vertices: %#v",got)}
 for _,p:=range got {
  if p.x < -1e-9 || p.y < -1e-9 || p.x > 20+1e-9 || p.y > 20+1e-9 {
   t.Fatalf("clip vertex outside destination bounds: %+v",p)
  }
 }
}

func TestForeignObjectViewportDeviceClipHandlesEmptyAndOffSurface(t *testing.T) {
 node:=&svgNode{name:"foreignObject",namespaceURI:svgNamespaceURI,attrs:map[string]string{
  "width":"0","height":"10",
 }}
 got,err:=foreignObjectViewportDeviceClip(node,100,100,16,16,"auto",identity(),image.Rect(0,0,10,10))
 if err!=nil {t.Fatal(err)}
 if len(got)!=0 {t.Fatalf("zero-width viewport clip=%#v, want empty",got)}
 node.attrs["x"]="1000"
 node.attrs["width"]="10"
 got,err=foreignObjectViewportDeviceClip(node,100,100,16,16,"auto",identity(),image.Rect(0,0,10,10))
 if err!=nil {t.Fatal(err)}
 if len(got)!=0 {t.Fatalf("off-surface viewport clip=%#v, want empty",got)}
}

func TestPaintForeignLayoutTreeClipsToOuterViewportTransactionally(t *testing.T) {
 dst:=image.NewRGBA(image.Rect(0,0,10,8))
 root:=&foreignLayoutBox{x:0,y:0,width:10,height:8,effectiveClip:true,effectiveClipWidth:10,effectiveClipHeight:8,style:map[string]string{"background-color":"#00ff00"}}
 root.paintItems=[]foreignLayoutPaintItem{{kind:foreignPaintBox,box:root}}
 viewport:=[]foreignLayoutPoint{{x:0,y:0},{x:5,y:0},{x:5,y:8},{x:0,y:8}}
 budget:=&temporarySurfaceBudget{}
 if err:=paintForeignLayoutTreeClipped(dst,root,identity(),viewport,budget);err!=nil {t.Fatalf("clipped paint: %v",err)}
 inside:=color.RGBAModel.Convert(dst.At(2,4)).(color.RGBA)
 outside:=color.RGBAModel.Convert(dst.At(7,4)).(color.RGBA)
 if inside.G!=255||inside.A!=255 {t.Fatalf("inside viewport pixel=%#v",inside)}
 if outside.A!=0 {t.Fatalf("outside viewport pixel=%#v, want transparent",outside)}
 if budget.usedPixels!=0 {t.Fatalf("temporary pixels after clipped paint=%d",budget.usedPixels)}

 before:=image.NewRGBA(dst.Bounds());copy(before.Pix,dst.Pix)
 invalid:=[]foreignLayoutPoint{{x:0,y:0},{x:5,y:5},{x:0,y:5},{x:5,y:0}}
 if err:=paintForeignLayoutTreeClipped(dst,root,identity(),invalid,budget);!errors.Is(err,ErrUnsupportedTransform) {t.Fatalf("invalid outer clip error=%v",err)}
 for i:=range dst.Pix {if dst.Pix[i]!=before.Pix[i] {t.Fatalf("invalid outer clip modified destination at byte %d",i)}}
 if budget.usedPixels!=0 {t.Fatalf("temporary pixels after rejected clip=%d",budget.usedPixels)}
}

func TestForeignObjectInheritedTextMetricsResolveSVGHostChain(t *testing.T) {
 root:=&svgNode{name:"svg",namespaceURI:svgNamespaceURI,attrs:map[string]string{"font-family":"'Noto Sans', serif","font-weight":"bold","white-space":"pre-wrap","letter-spacing":"1.5px","word-spacing":"2px","font-kerning":"none"}}
 group:=&svgNode{name:"g",namespaceURI:svgNamespaceURI,attrs:map[string]string{"font-style":"italic"},parent:root}
 foreign:=&svgNode{name:"foreignObject",namespaceURI:svgNamespaceURI,attrs:map[string]string{"color":"#123456"},parent:group}
 host:=styleFor(foreign,styleFor(group,styleFor(root,svgStyle{fontSize:16,currentColor:color.Black})))
 got,err:=foreignObjectInheritedTextMetrics(foreign,host)
 if err!=nil {t.Fatalf("inherited text context: %v",err)}
 if got.fontSize!=16 || got.lineHeight!=19.2 || got.whiteSpace!="pre-wrap" {t.Fatalf("metrics=%#v",got)}
 want:=map[string]string{"font-family":"'Noto Sans', serif","font-weight":"bold","font-style":"italic","font-kerning":"none","white-space":"pre-wrap","letter-spacing":"1.5px","word-spacing":"2px","color":"#123456","font-size":"16px"}
 for key,value:=range want {if got.style[key]!=value {t.Errorf("%s=%q, want %q",key,got.style[key],value)}}
 if _,ok:=got.style["fill"];ok {t.Fatal("SVG fill paint property leaked into XHTML text style")}
}

func TestForeignObjectInheritedTextMetricsRejectUnsupportedHostValue(t *testing.T) {
 root:=&svgNode{name:"foreignObject",namespaceURI:svgNamespaceURI,attrs:map[string]string{"white-space":"break-spaces"}}
 host:=styleFor(root,svgStyle{fontSize:14,currentColor:color.Black})
 if _,err:=foreignObjectInheritedTextMetrics(root,host);err==nil {t.Fatal("unsupported inherited white-space must fail closed")}
}

func TestResolveForeignObjectDeviceFontMetricsAffineBasis(t *testing.T) {
 tests:=[]struct{name string; transform matrix; size float64; x,y,min,max float64}{
  {name:"identity",transform:identity(),size:16,x:16,y:16,min:16,max:16},
  {name:"non-uniform",transform:matrix{a:2,d:3},size:10,x:20,y:30,min:20,max:30},
  {name:"rotation",transform:matrix{a:0,b:1,c:-1,d:0},size:12,x:12,y:12,min:12,max:12},
  {name:"shear",transform:matrix{a:1,b:0,c:1,d:1},size:10,x:10,y:math.Sqrt2*10,min:(math.Sqrt5-1)/2*10,max:(math.Sqrt5+1)/2*10},
 }
 for _,tt:=range tests {t.Run(tt.name,func(t *testing.T){
  got,err:=resolveForeignObjectDeviceFontMetrics(tt.transform,tt.size);if err!=nil {t.Fatalf("metrics: %v",err)}
  for name,pair:=range map[string][2]float64{"x-axis":{got.xAxis,tt.x},"y-axis":{got.yAxis,tt.y},"min-singular":{got.minScale,tt.min},"max-singular":{got.maxScale,tt.max}} {
   if math.Abs(pair[0]-pair[1])>1e-9 {t.Errorf("%s=%g, want %g",name,pair[0],pair[1])}
  }
 })}
}

func TestResolveForeignObjectDeviceFontMetricsRejectsInvalidInputs(t *testing.T) {
 for _,tt:=range []struct{name string; transform matrix; size float64}{
  {name:"zero-font-size",transform:identity(),size:0},
  {name:"nan-font-size",transform:identity(),size:math.NaN()},
  {name:"singular",transform:matrix{a:1,d:0},size:12},
  {name:"non-finite-transform",transform:matrix{a:math.Inf(1),d:1},size:12},
 } {t.Run(tt.name,func(t *testing.T){if _,err:=resolveForeignObjectDeviceFontMetrics(tt.transform,tt.size);!errors.Is(err,ErrUnsupportedTransform){t.Fatalf("error=%v, want ErrUnsupportedTransform",err)}})}
}

type explicitSizeTestFontFace struct { requested []float64 }

func (f *explicitSizeTestFontFace) Glyph(r rune) (Glyph, bool, error) { return Glyph{}, false, nil }
func (f *explicitSizeTestFontFace) Kern(left, right rune) float64 { return 0 }
func (f *explicitSizeTestFontFace) Close() error { return nil }
func (f *explicitSizeTestFontFace) GlyphAtSize(r rune, size float64) (Glyph, bool, error) {
 f.requested=append(f.requested,size)
 mask:=image.NewAlpha(image.Rect(0,0,2,3))
 return Glyph{Mask:mask,Bounds:mask.Bounds(),Advance:size*0.5},true,nil
}
func (f *explicitSizeTestFontFace) KernAtSize(left,right rune,size float64) float64 {
 f.requested=append(f.requested,size)
 return -size*0.05
}

func TestForeignFontFaceAdapterExplicitSizeContract(t *testing.T) {
 face:=&explicitSizeTestFontFace{}
 adapter:=foreignFontFaceAdapter{face:face}
 glyph,found,err:=adapter.GlyphAtSize('A',20)
 if err!=nil||!found {t.Fatalf("GlyphAtSize = (%v,%v), want found without error",found,err)}
 if glyph.advance!=10||glyph.bounds!=image.Rect(0,0,2,3) {t.Fatalf("sized glyph = %+v",glyph)}
 if got:=adapter.KernAtSize('A','V',20);got!=-1 {t.Fatalf("KernAtSize=%g, want -1",got)}
 if len(face.requested)!=2||face.requested[0]!=20||face.requested[1]!=20 {t.Fatalf("requested sizes = %v",face.requested)}
}

func TestForeignFontFaceAdapterRejectsLegacyFaceForSizedText(t *testing.T) {
 adapter:=foreignFontFaceAdapter{face:legacyOnlyTestFontFace{}}
 if _,_,err:=adapter.GlyphAtSize('A',16);!errors.Is(err,ErrUnsupportedElement) {t.Fatalf("GlyphAtSize error=%v, want ErrUnsupportedElement",err)}
 if _,err:=foreignGlyphKerningAtSize(adapter,'A','V',16);!errors.Is(err,ErrUnsupportedElement) {t.Fatalf("KernAtSize error=%v, want ErrUnsupportedElement",err)}
}

func TestMeasureForeignTextRunAtSizeUsesOneMetricUnit(t *testing.T) {
 face:=&explicitSizeTestFontFace{}
 adapter:=foreignFontFaceAdapter{face:face}
 got,err:=measureForeignTextRunAtSize("AV",[]foreignFontFace{adapter},18,24,false)
 if err!=nil {t.Fatalf("measureForeignTextRunAtSize: %v",err)}
 if got.advance!=22.8 {t.Fatalf("advance=%g, want 22.8",got.advance)}
 if len(got.placements)!=2||got.placements[1].originX!=10.8 {t.Fatalf("placements=%+v",got.placements)}
 for _,size:=range face.requested {if size!=24 {t.Fatalf("font size request=%g, want 24",size)}}
}

type legacyOnlyTestFontFace struct{}
func (legacyOnlyTestFontFace) Glyph(r rune) (Glyph,bool,error) { return Glyph{},false,nil }
func (legacyOnlyTestFontFace) Kern(left,right rune) float64 { return 0 }
func (legacyOnlyTestFontFace) Close() error { return nil }

func TestForeignLayoutTextLineRasterizesRequestedFontSizeThroughAffineTransform(t *testing.T) {
 dst:=image.NewRGBA(image.Rect(0,0,16,16))
 face:=&testPublicFontFace{}
 budget:=&temporarySurfaceBudget{}
 budget.fontProvider=foreignFontProviderAdapter{provider:testPublicFontProvider{face:face},budget:budget}
 box:=&foreignLayoutBox{effectiveClip:true,effectiveClipX:0,effectiveClipY:0,effectiveClipWidth:16,effectiveClipHeight:16}
 line:=foreignLayoutLine{x:1,y:2,top:1,height:3,text:"A",runs:[]foreignLayoutTextRun{{text:"A",fontSize:2,style:map[string]string{"font-family":"Example Sans","color":"#ff0000"}}}}
 transform:=matrix{a:2,d:3}
 if err:=paintForeignLayoutTextLine(dst,box,line,transform,nil,budget);err!=nil {t.Fatalf("paint sized glyph: %v",err)}
 for y:=9;y<15;y++ { for x:=2;x<6;x++ {
  got:=color.NRGBAModel.Convert(dst.At(x,y)).(color.NRGBA)
  if got.R<250||got.G!=0||got.B!=0||got.A<250 {t.Fatalf("transformed glyph pixel (%d,%d)=%#v",x,y,got)}
 }}
 outside:=color.NRGBAModel.Convert(dst.At(1,1)).(color.NRGBA)
 if outside.A!=0 {t.Fatalf("outside glyph pixel=%#v, want transparent",outside)}
 if err:=budget.closeForeignFontFaces();err!=nil {t.Fatal(err)}
}

func TestForeignLayoutTextLineRejectsInsufficientVerticalMetricsBeforePaint(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,8,8))
	face:=&testPublicFontFace{}
	budget:=&temporarySurfaceBudget{}
	budget.fontProvider=foreignFontProviderAdapter{provider:testPublicFontProvider{face:face},budget:budget}
	box:=&foreignLayoutBox{effectiveClip:true,effectiveClipWidth:8,effectiveClipHeight:8}
	line:=foreignLayoutLine{x:1,y:2,top:1,height:1,text:"A",runs:[]foreignLayoutTextRun{{text:"A",fontSize:2,style:map[string]string{"font-family":"Example Sans"}}}}
	if err:=paintForeignLayoutTextLine(dst,box,line,identity(),nil,budget);!errors.Is(err,ErrUnsupportedElement) {
		t.Fatalf("undersized line box error=%v, want ErrUnsupportedElement",err)
	}
	if !reflect.DeepEqual(dst.Pix,make([]byte,len(dst.Pix))) {t.Fatal("undersized line box partially painted destination")}
	if err:=budget.closeForeignFontFaces();err!=nil {t.Fatal(err)}
}

func TestForeignLayoutTextLineRejectsLegacyFontFaceWithoutPartialPaint(t *testing.T) {
 dst:=image.NewRGBA(image.Rect(0,0,8,8))
 box:=&foreignLayoutBox{effectiveClip:true,effectiveClipWidth:8,effectiveClipHeight:8}
 face:=&legacyOnlyTestFontFace{}
 budget:=&temporarySurfaceBudget{fontProvider:foreignFontProviderAdapter{provider:legacyOnlyTestFontProvider{face:face}}}
 line:=foreignLayoutLine{x:1,y:1,text:"A",runs:[]foreignLayoutTextRun{{text:"A",fontSize:16,style:map[string]string{"font-family":"Legacy"}}}}
 if err:=paintForeignLayoutTextLine(dst,box,line,identity(),nil,budget);!errors.Is(err,ErrUnsupportedElement) {t.Fatalf("legacy face error=%v, want ErrUnsupportedElement",err)}
 if !reflect.DeepEqual(dst.Pix,make([]byte,len(dst.Pix))) {t.Fatal("legacy sized-font rejection partially painted destination")}
}

type legacyOnlyTestFontProvider struct { face FontFace }
func (p legacyOnlyTestFontProvider) Resolve(string,string,string)(FontFace,bool,error) { return p.face,true,nil }

func TestAppendForeignTextRunExpandsLineBoxForLargerInlineRun(t *testing.T) {
	line:=foreignLayoutLine{height:12}
	count:=0
	metrics:=foreignLayoutMetrics{fontSize:24,lineHeight:28.8,whiteSpace:"normal",style:map[string]string{"font-family":"Example Sans"}}
	if err:=appendForeignTextRun(&line,"B",metrics,&count);err!=nil {t.Fatal(err)}
	if line.height!=28.8 {t.Fatalf("line height=%v, want 28.8",line.height)}
}

func TestForeignTextLineBaselineCombinesMixedRunMetrics(t *testing.T) {
	metrics:=[]FontMetrics{{Ascent:18,Descent:4,LineGap:2},{Ascent:12,Descent:3,LineGap:1}}
	baseline,err:=foreignTextLineBaseline(10,30,metrics)
	if err!=nil {t.Fatalf("mixed run baseline: %v",err)}
	if baseline!=31 {t.Fatalf("baseline=%v, want 31",baseline)}
	if _,err:=foreignTextLineBaseline(10,20,metrics);!errors.Is(err,ErrUnsupportedElement) {
		t.Fatalf("undersized line box error=%v, want ErrUnsupportedElement",err)
	}
	if _,err:=foreignTextLineBaseline(math.NaN(),30,metrics);err==nil {
		t.Fatal("non-finite line top accepted")
	}
}

func TestForeignFontMetricsAtSizeContractAndValidation(t *testing.T) {
 face:=&testPublicFontFace{}
 adapter:=foreignFontFaceAdapter{face:face}
 got,err:=lookupForeignFontMetricsAtSize(adapter,20)
 if err!=nil {t.Fatalf("sized metrics: %v",err)}
 want:=FontMetrics{Ascent:15,Descent:4,LineGap:1}
 if got!=want {t.Fatalf("metrics=%+v, want %+v",got,want)}
 for _,size:=range []float64{0,-1,math.NaN(),math.Inf(1)} {
  if _,err:=adapter.MetricsAtSize(size);err==nil {t.Errorf("invalid size %v accepted",size)}
 }
 if _,err:=lookupForeignFontMetricsAtSize(foreignFontFaceAdapter{face:legacyOnlyTestFontFace{}},16);!errors.Is(err,ErrUnsupportedElement) {
  t.Fatalf("legacy metrics error=%v, want ErrUnsupportedElement",err)
 }
 invalid:=invalidVerticalMetricsTestFace{}
 if _,err:=lookupForeignFontMetricsAtSize(foreignFontFaceAdapter{face:&invalid},16);err==nil {
  t.Fatal("negative descent accepted")
 }
}

type invalidVerticalMetricsTestFace struct { testPublicFontFace }
func (f invalidVerticalMetricsTestFace) MetricsAtSize(float64) (FontMetrics,error) {
 return FontMetrics{Ascent:12,Descent:-1,LineGap:0},nil
}


type fallbackMetricsTestFontFace struct {
	supported map[rune]bool
	advanceRatios map[rune]float64
	kernAdjustments map[[2]rune]float64
	metrics FontMetrics
	metricCalls int
	xHeightRatio float64
	xHeightErr error
}

func (f *fallbackMetricsTestFontFace) Glyph(rune) (Glyph, bool, error) {
	return Glyph{}, false, nil
}
func (f *fallbackMetricsTestFontFace) Kern(rune, rune) float64 { return 0 }
func (f *fallbackMetricsTestFontFace) Close() error { return nil }
func (f *fallbackMetricsTestFontFace) GlyphAtSize(value rune, size float64) (Glyph, bool, error) {
	if !f.supported[value] {
		return Glyph{}, false, nil
	}
	mask := image.NewAlpha(image.Rect(0, 0, 1, 1))
	mask.SetAlpha(0, 0, color.Alpha{A: 255})
	ratio := f.advanceRatios[value]
	if ratio <= 0 { ratio = 0.5 }
	return Glyph{Mask: mask, Bounds: mask.Bounds(), Advance: size * ratio}, true, nil
}
func (f *fallbackMetricsTestFontFace) KernAtSize(left, right rune, _ float64) float64 { return f.kernAdjustments[[2]rune{left, right}] }
func (f *fallbackMetricsTestFontFace) MetricsAtSize(float64) (FontMetrics, error) {
	f.metricCalls++
	return f.metrics, nil
}
func (f *fallbackMetricsTestFontFace) XHeightAtSize(fontSize float64) (float64, error) {
	if f.xHeightErr != nil {
		return 0, f.xHeightErr
	}
	if f.xHeightRatio <= 0 {
		return 0, fmt.Errorf("%w: test face has no x-height", ErrUnsupportedElement)
	}
	return fontSize * f.xHeightRatio, nil
}



func TestForeignTextRunMetricsFollowPerGlyphFallbackFaces(t *testing.T) {
	primary := &fallbackMetricsTestFontFace{
		supported: map[rune]bool{'A': true},
		metrics: FontMetrics{Ascent: 8, Descent: 2, LineGap: 1},
	}
	fallback := &fallbackMetricsTestFontFace{
		supported: map[rune]bool{'B': true},
		metrics: FontMetrics{Ascent: 15, Descent: 4, LineGap: 2},
	}
	unused := &fallbackMetricsTestFontFace{
		metrics: FontMetrics{Ascent: 0, Descent: -1, LineGap: 0},
	}
	faces := []foreignFontFace{
		foreignFontFaceAdapter{face: primary},
		foreignFontFaceAdapter{face: fallback},
		foreignFontFaceAdapter{face: unused},
	}
	metrics, err := foreignTextRunMetricsAtSize("AB", faces, 20)
	if err != nil {
		t.Fatalf("foreignTextRunMetricsAtSize: %v", err)
	}
	if len(metrics) != 2 {
		t.Fatalf("metrics count=%d, want 2: %+v", len(metrics), metrics)
	}
	if metrics[0] != primary.metrics || metrics[1] != fallback.metrics {
		t.Fatalf("metrics=%+v, want primary then glyph fallback metrics", metrics)
	}
	if primary.metricCalls != 1 || fallback.metricCalls != 1 || unused.metricCalls != 0 {
		t.Fatalf("metric calls primary/fallback/unused=%d/%d/%d, want 1/1/0",
			primary.metricCalls, fallback.metricCalls, unused.metricCalls)
	}
	baseline, err := foreignTextLineBaseline(10, 24, metrics)
	if err != nil {
		t.Fatalf("mixed fallback baseline: %v", err)
	}
	if baseline != 26.5 {
		t.Fatalf("baseline=%v, want 26.5", baseline)
	}
}

func TestForeignTextRunMetricsSkipUnusedFallbackFaces(t *testing.T) {
	primary := &fallbackMetricsTestFontFace{
		supported: map[rune]bool{'A': true},
		metrics: FontMetrics{Ascent: 8, Descent: 2, LineGap: 1},
	}
	unused := &fallbackMetricsTestFontFace{
		metrics: FontMetrics{Ascent: 0, Descent: -1, LineGap: 0},
	}
	metrics, err := foreignTextRunMetricsAtSize("A", []foreignFontFace{
		foreignFontFaceAdapter{face: primary},
		foreignFontFaceAdapter{face: unused},
	}, 16)
	if err != nil {
		t.Fatalf("unused fallback face should not affect metrics: %v", err)
	}
	if len(metrics) != 1 || metrics[0] != primary.metrics || unused.metricCalls != 0 {
		t.Fatalf("metrics=%+v unused metric calls=%d", metrics, unused.metricCalls)
	}
}


func TestForeignTextRunXHeightsFollowPerGlyphFallbackFaces(t *testing.T) {
	primary := &fallbackMetricsTestFontFace{
		supported: map[rune]bool{'A': true},
		xHeightRatio: 0.62,
	}
	fallback := &fallbackMetricsTestFontFace{
		supported: map[rune]bool{'B': true},
		xHeightRatio: 0.38,
	}
	unused := &fallbackMetricsTestFontFace{
		xHeightErr: errors.New("unused face must not be queried"),
	}
	faces := []foreignFontFace{
		foreignFontFaceAdapter{face: primary},
		foreignFontFaceAdapter{face: fallback},
		foreignFontFaceAdapter{face: unused},
	}
	got, err := foreignTextRunXHeightsAtSize("AB", faces, 20)
	if err != nil {
		t.Fatalf("foreignTextRunXHeightsAtSize: %v", err)
	}
	if len(got) != 2 || math.Abs(got[0]-12.4) > 1e-9 || math.Abs(got[1]-7.6) > 1e-9 {
		t.Fatalf("x-heights=%v, want face 0:12.4 and face 1:7.6", got)
	}
}

func TestForeignTextRunXHeightsUseFallbackWhenMetricUnsupported(t *testing.T) {
	primary := &fallbackMetricsTestFontFace{
		supported: map[rune]bool{'A': true},
	}
	got, err := foreignTextRunXHeightsAtSize("A", []foreignFontFace{
		foreignFontFaceAdapter{face: primary},
	}, 20)
	if err != nil {
		t.Fatalf("unsupported optional x-height should use CSS fallback: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("unsupported x-height map=%v, want empty map for 0.5em fallback", got)
	}
}

func TestForeignTextRunXHeightsPropagateMetricErrors(t *testing.T) {
	wantErr := errors.New("font metric backend failed")
	primary := &fallbackMetricsTestFontFace{
		supported: map[rune]bool{'A': true},
		xHeightErr: wantErr,
	}
	_, err := foreignTextRunXHeightsAtSize("A", []foreignFontFace{
		foreignFontFaceAdapter{face: primary},
	}, 20)
	if !errors.Is(err, wantErr) {
		t.Fatalf("x-height error=%v, want provider error %v", err, wantErr)
	}
}

func TestForeignObjectRendersXHTMLThroughSVGTraversal(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20" style="font-family: Example Sans">
		<foreignObject x="3" y="4" width="16" height="12">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;background-color:#00ff00">A</div>
		</foreignObject>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 20
	opts.FontProvider = testPublicFontProvider{face: &testPublicFontFace{}}
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render foreignObject: %v", err)
	}
	if got := img.RGBAAt(4, 5); got.G < 240 || got.R > 10 || got.B > 10 {
		t.Fatalf("XHTML background pixel at translated position = %#v, want green", got)
	}
	if got := img.RGBAAt(1, 1); got != (color.RGBA{}) {
		t.Fatalf("foreignObject painted outside its x/y viewport: %#v", got)
	}
}

func TestForeignObjectTraversalFailsClosedWithoutFontProvider(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
		<foreignObject width="16" height="12">
			<div xmlns="http://www.w3.org/1999/xhtml">A</div>
		</foreignObject>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 20, 20
	if _, err := Render(src, opts); !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("Render without an explicit font provider error = %v, want ErrUnsupportedElement", err)
	}
}


// L985: foreignObject is a leaf at the SVG traversal boundary, so its own
// clip-path must constrain the completed XHTML staging surface.
func TestForeignObjectSVGClipPathConstrainsXHTMLSurface(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="10">
		<defs><clipPath id="fo-clip" clipPathUnits="userSpaceOnUse">
			<rect x="4" y="2" width="4" height="5"/>
		</clipPath></defs>
		<foreignObject x="1" y="1" width="10" height="7" clip-path="url(#fo-clip)">
			<div xmlns="http://www.w3.org/1999/xhtml"
				style="display:block;width:10px;height:7px;background-color:#00ff00"/>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:14, Height:10})
	if err != nil { t.Fatalf("Render(foreignObject clip-path): %v",err) }
	inside := color.NRGBAModel.Convert(img.At(5,4)).(color.NRGBA)
	if inside.G < 240 || inside.R > 10 || inside.A < 240 {
		t.Fatalf("inside SVG clip = %#v, want opaque green",inside)
	}
	for _, point := range [][2]int{{2,4},{9,4},{5,1},{5,8}} {
		got := color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA)
		if got.A != 0 { t.Errorf("outside SVG clip at %v = %#v, want transparent",point,got) }
	}
}

// L985: opacity belongs to the foreignObject as a composited SVG graphics
// object; it must be applied once to the completed XHTML subtree, not once
// per XHTML box or text paint operation.
func TestForeignObjectOpacityCompositesCompletedXHTMLSurface(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<foreignObject x="1" y="1" width="8" height="7" opacity="0.5">
			<div xmlns="http://www.w3.org/1999/xhtml"
				style="display:block;width:8px;height:7px;background-color:#00ff00"/>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:12, Height:10})
	if err != nil { t.Fatalf("Render(foreignObject opacity): %v",err) }
	got := color.NRGBAModel.Convert(img.At(3,3)).(color.NRGBA)
	if got.G < 240 || got.R > 10 || got.A < 120 || got.A > 136 {
		t.Fatalf("foreignObject opacity pixel = %#v, want green with alpha about 128",got)
	}
}


// L985: mask application wraps the foreignObject's complete SVG paint result;
// XHTML descendants must not bypass the mask's target geometry or alpha.
func TestForeignObjectSVGMaskConstrainsXHTMLSurface(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="10">
		<defs><mask id="fo-mask" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
			x="1" y="1" width="8" height="7" mask-type="alpha">
			<rect x="1" y="1" width="4" height="7" fill="white"/>
		</mask></defs>
		<foreignObject x="1" y="1" width="8" height="7" mask="url(#fo-mask)">
			<div xmlns="http://www.w3.org/1999/xhtml"
				style="display:block;width:8px;height:7px;background-color:#00ff00"/>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:14, Height:10})
	if err != nil { t.Fatalf("Render(foreignObject mask): %v",err) }
	inside := color.NRGBAModel.Convert(img.At(2,4)).(color.NRGBA)
	if inside.G < 240 || inside.A < 240 { t.Fatalf("inside mask = %#v, want opaque green",inside) }
	outside := color.NRGBAModel.Convert(img.At(7,4)).(color.NRGBA)
	if outside.A != 0 { t.Fatalf("outside mask = %#v, want transparent",outside) }
}


// L985: a foreignObject referenced through SVG use must enter the same
// bounded XHTML layout and staged-paint path as a directly traversed node.
func TestForeignObjectUseReferenceRendersXHTMLAtUsePosition(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="14">
		<defs>
			<foreignObject id="xhtml-fragment" width="8" height="6">
				<div xmlns="http://www.w3.org/1999/xhtml"
					style="display:block;width:8px;height:6px;background-color:#00ff00"/>
			</foreignObject>
		</defs>
		<use href="#xhtml-fragment" x="5" y="3"/>
	</svg>`)
	img, err := Render(src, Options{Width:20, Height:14})
	if err != nil { t.Fatalf("Render(use foreignObject): %v",err) }
	inside := color.NRGBAModel.Convert(img.At(7,5)).(color.NRGBA)
	if inside.G < 240 || inside.R > 10 || inside.B > 10 || inside.A < 240 {
		t.Fatalf("referenced foreignObject pixel = %#v, want opaque green",inside)
	}
	origin := color.NRGBAModel.Convert(img.At(1,1)).(color.NRGBA)
	if origin.A != 0 {
		t.Fatalf("referenced foreignObject unexpectedly painted at definition origin: %#v",origin)
	}
}


// L986: nested SVG source nodes and fixed viewport geometry enter the ordered
// XHTML paint plan; staged delegated painting is covered by the later L987-L989 cases.
func TestForeignObjectNestedSVGLayoutPlansFixedViewportInMixedContent(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg">
		<foreignObject width="40" height="30">
			<div xmlns="http://www.w3.org/1999/xhtml">before<svg width="8" height="6" viewBox="0 0 8 6"><rect width="8" height="6" fill="red"/></svg>after</div>
		</foreignObject>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil { t.Fatalf("parseSVG: %v",err) }
	tree, err := buildForeignLayoutTree(root.children[0])
	if err != nil { t.Fatalf("buildForeignLayoutTree: %v",err) }
	div := tree.children[0]
	if len(div.children) != 3 || div.children[1].kind != foreignLayoutNestedSVG {
		t.Fatalf("mixed XHTML/SVG children = %#v, want text/nested-SVG/text",div.children)
	}
	nested := div.children[1]
	if nested.source == nil || nested.source.name != "svg" ||
		len(nested.source.children) != 1 || nested.source.children[0].name != "rect" {
		t.Fatalf("nested SVG source subtree = %#v, want original svg/rect nodes",nested.source)
	}
	layout, err := layoutForeignObject(tree,40,30)
	if err != nil { t.Fatalf("layoutForeignObject fixed nested viewport: %v",err) }
	divBox := layout.children[0]
	var nestedItem *foreignLayoutPaintItem
	for i := range divBox.paintItems {
		if divBox.paintItems[i].kind == foreignPaintNestedSVG { nestedItem=&divBox.paintItems[i]; break }
	}
	if nestedItem == nil || nestedItem.box == nil {
		t.Fatalf("nested SVG paint plan missing from ordered items: %#v",divBox.paintItems)
	}
	nestedIndex := -1
	for i := range divBox.paintItems { if &divBox.paintItems[i] == nestedItem { nestedIndex=i; break } }
	if nestedIndex < 1 || nestedIndex+1 >= len(divBox.paintItems) ||
		divBox.paintItems[nestedIndex-1].kind != foreignPaintTextLine ||
		divBox.paintItems[nestedIndex+1].kind != foreignPaintTextLine {
		t.Fatalf("nested SVG paint order = %#v, want text line / SVG / text line",divBox.paintItems)
	}
	if nestedItem.box.width != 8 || nestedItem.box.height != 6 || nestedItem.box.y <= divBox.y {
		t.Fatalf("nested SVG planned viewport = %#v, want 8x6 after preceding text",nestedItem.box)
	}
	if _, err := foreignNestedSVGFixedViewport(&svgNode{name:"svg",namespaceURI:svgNamespaceURI,attrs:map[string]string{"width":"50%","height":"6"}}); !errors.Is(err,ErrUnsupportedElement) {
		t.Fatalf("percentage nested SVG viewport error = %v, want ErrUnsupportedElement",err)
	}
}


// L987: a fixed nested SVG viewport must remain inside the bounded XHTML
// flow coordinate space before it can become a delegated paint operation.
func TestForeignObjectNestedSVGLayoutRejectsFlowExtentOverflow(t *testing.T) {
	root := &foreignLayoutNode{
		kind: foreignLayoutBlock,
		tag: "foreign-root",
		children: []*foreignLayoutNode{
			{
				kind: foreignLayoutBlock,
				tag: "div",
					style: map[string]string{"height": "1000000px"},
			},
			{
				kind: foreignLayoutNestedSVG,
				source: &svgNode{
					name: "svg",
					namespaceURI: svgNamespaceURI,
					attrs: map[string]string{"width": "10", "height": "10"},
				},
			},
		},
	}
	if _, err := layoutForeignObject(root, 40, maxForeignObjectLayoutExtent); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("nested SVG flow extent error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestForeignNestedSVGFixedViewportRejectsOversizedDimensions(t *testing.T) {
	for _, attrs := range []map[string]string{
		{"width": "1000001", "height": "10"},
		{"width": "10", "height": "1000001"},
	} {
		node := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: attrs}
		if _, _, err := foreignNestedSVGFixedViewport(node); !errors.Is(err, ErrUnsupportedElement) {
			t.Errorf("oversized nested SVG viewport %v error = %v, want ErrUnsupportedElement", attrs, err)
		}
	}
}


// L987: a nested SVG is delegated through the ordinary SVG renderer while
// retaining the XHTML replaced-content position and the foreignObject clip.


// L997: the nested-SVG delegation used by foreignObject must apply the same
// namespace rendering gate as the outer SVG traversal.
func TestForeignObjectNestedSVGIgnoresForeignNamespaceSubtree(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:h="http://www.w3.org/1999/xhtml" xmlns:ext="urn:extension" width="16" height="10">
		<foreignObject x="1" y="1" width="14" height="8">
			<h:div style="display:block;width:14px;height:8px">
				<svg width="10" height="6" viewBox="0 0 10 6">
					<ext:g><rect width="3" height="6" fill="#0000ff"/></ext:g>
					<ext:rect x="3" width="3" height="6" fill="#0000ff"/>
					<rect x="6" width="4" height="6" fill="#ff0000"/>
				</svg>
			</h:div>
		</foreignObject>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 10
	opts.FontProvider = testPublicFontProvider{face: &testPublicFontFace{}}
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render nested SVG with foreign namespace descendants: %v", err)
	}
	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Errorf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
		}
	}
	assert(3, 4, color.NRGBA{})
	assert(5, 4, color.NRGBA{})
	assert(9, 4, color.NRGBA{R: 255, A: 255})
}

func TestForeignObjectNestedSVGDelegatesSVGRendering(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<foreignObject x="2" y="2" width="12" height="8">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:12px;height:8px">
				<svg width="6" height="4" viewBox="0 0 6 4"><rect width="6" height="4" fill="#ff0000"/></svg>
			</div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:20, Height:12})
	if err != nil { t.Fatalf("Render nested SVG in foreignObject: %v",err) }
	inside := color.NRGBAModel.Convert(img.At(4,4)).(color.NRGBA)
	if inside.R < 240 || inside.G > 10 || inside.B > 10 || inside.A < 240 {
		t.Fatalf("nested SVG pixel = %#v, want opaque red at flow position",inside)
	}
	outside := color.NRGBAModel.Convert(img.At(1,1)).(color.NRGBA)
	if outside.A != 0 { t.Fatalf("nested SVG escaped foreignObject viewport: %#v",outside) }
}


// L988: nested SVG viewport mapping owns its non-zero viewBox origin and
// preserveAspectRatio behavior, while the XHTML flow offset and SVG x/y are
// composed once and the nested viewport remains clipped.
func TestForeignObjectNestedSVGViewBoxPreserveAspectRatioAndViewportClip(t *testing.T) {
	cases := []struct {
		name string
		preserve string
		inside [2]int
		outside [2]int
	}{
		{name:"meet", preserve:"xMidYMid meet", inside:[2]int{6,3}, outside:[2]int{4,3}},
		{name:"slice", preserve:"xMidYMid slice", inside:[2]int{4,3}, outside:[2]int{2,3}},
		{name:"none", preserve:"none", inside:[2]int{4,3}, outside:[2]int{2,3}},
	}
	for _, tc := range cases {
		t.Run(tc.name,func(t *testing.T) {
			src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
				<foreignObject x="1" y="1" width="14" height="9">
					<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:14px;height:9px">
						<svg x="2" y="1" width="8" height="4" viewBox="10 20 4 4" preserveAspectRatio="`+tc.preserve+`">
							<rect x="10" y="20" width="4" height="4" fill="#ff0000"/>
						</svg>
					</div>
				</foreignObject>
			</svg>`)
			opts:=DefaultOptions();opts.Width,opts.Height=20,12;opts.FontProvider=testPublicFontProvider{face:&testPublicFontFace{}}
			img,err:=Render(src,opts)
			if err!=nil {t.Fatalf("Render nested SVG %s: %v",tc.name,err)}
			inside:=color.NRGBAModel.Convert(img.At(tc.inside[0],tc.inside[1])).(color.NRGBA)
			if inside.R<240||inside.G>10||inside.B>10||inside.A<240 {t.Fatalf("inside mapped viewport pixel at %v = %#v, want opaque red",tc.inside,inside)}
			outside:=color.NRGBAModel.Convert(img.At(tc.outside[0],tc.outside[1])).(color.NRGBA)
			if outside.A!=0 {t.Fatalf("outside mapped viewport pixel at %v = %#v, want transparent",tc.outside,outside)}
			outer:=color.NRGBAModel.Convert(img.At(2,3)).(color.NRGBA)
			if outer.A!=0 {t.Fatalf("nested SVG painted before its x/y viewport origin: %#v",outer)}
		})
	}
}


// L989: nested SVG-local paint servers use the shared document reference maps
// while remaining staged inside the foreignObject flow position.
func TestForeignObjectNestedSVGResolvesLocalGradient(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
		<foreignObject x="1" y="1" width="14" height="9">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:14px;height:9px">
				<svg width="8" height="6" viewBox="0 0 8 6">
					<defs><linearGradient id="nested-paint"><stop offset="0" stop-color="#ff0000"/><stop offset="1" stop-color="#ff0000"/></linearGradient></defs>
					<rect width="8" height="6" fill="url(#nested-paint)"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=18,12;opts.FontProvider=testPublicFontProvider{face:&testPublicFontFace{}}
	img,err:=Render(src,opts)
	if err!=nil {t.Fatalf("Render nested SVG local gradient: %v",err)}
	got:=color.NRGBAModel.Convert(img.At(3,3)).(color.NRGBA)
	if got.R<240||got.G>10||got.B>10||got.A<240 {t.Fatalf("nested local gradient pixel = %#v, want opaque red",got)}
}

// L989: a delegated nested-SVG failure after an earlier XHTML background paint
// must not publish any part of the foreignObject staging surface to the caller.
func TestForeignObjectNestedSVGFailureRollsBackEarlierXHTMLPaint(t *testing.T) {
	bounds:=image.Rect(0,0,8,6)
	dst:=image.NewRGBA(bounds)
	for i:=range dst.Pix {dst.Pix[i]=byte((i*37+11)%256)}
	before:=append([]byte(nil),dst.Pix...)
	nested:=&foreignLayoutBox{tag:"svg",source:&svgNode{name:"svg",namespaceURI:svgNamespaceURI,attrs:map[string]string{"width":"2","height":"2"}},x:2,y:1,width:2,height:2}
	root:=&foreignLayoutBox{tag:"div",style:map[string]string{"background-color":"#00ff00"},x:0,y:0,width:8,height:6}
	root.paintItems=[]foreignLayoutPaintItem{{kind:foreignPaintBox,box:root},{kind:foreignPaintNestedSVG,box:nested}}
	budget:=&temporarySurfaceBudget{}
	delegateErr:=errors.New("injected nested SVG paint failure")
	err:=paintForeignLayoutTreeClippedOpacityWithNestedSVG(dst,root,identity(),nil,budget,1,
		func(stage *image.RGBA, box *foreignLayoutBox, transform matrix, clip []foreignLayoutPoint, shared *temporarySurfaceBudget) error {
			blend(stage,3,2,color.NRGBA{B:255,A:255})
			return delegateErr
		})
	if !errors.Is(err,delegateErr) {t.Fatalf("nested delegate error = %v, want injected failure",err)}
	if !bytes.Equal(dst.Pix,before) {t.Fatal("foreignObject destination changed after nested SVG failure; staged XHTML paint was partially committed")}
	if budget.usedPixels!=0 {t.Fatalf("temporary pixel budget after rollback = %d, want 0",budget.usedPixels)}

	// Reuse the same destination, layout plan, and budget after the injected
	// failure. A successful commit proves the failed transaction left no stale
	// reservation or poisoned staging state behind.
	err = paintForeignLayoutTreeClippedOpacityWithNestedSVG(dst, root, identity(), nil, budget, 1,
		func(stage *image.RGBA, box *foreignLayoutBox, transform matrix, clip []foreignLayoutPoint, shared *temporarySurfaceBudget) error {
			blend(stage, 3, 2, color.NRGBA{R: 255, A: 255})
			return nil
		})
	if err != nil { t.Fatalf("valid nested SVG render after rollback: %v", err) }
	if got := dst.RGBAAt(3, 2); got.R != 255 || got.G != 0 || got.B != 0 || got.A != 255 {
		t.Fatalf("post-rollback committed pixel = %#v, want opaque red", got)
	}
	if budget.usedPixels != 0 { t.Fatalf("temporary pixel budget after recovery = %d, want 0", budget.usedPixels) }
}


// L990: references declared by the outer SVG document remain available to
// nested SVG descendants rendered through the foreignObject delegate.
func TestForeignObjectNestedSVGResolvesOuterDocumentGradient(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
		<defs><linearGradient id="outer-paint"><stop offset="0" stop-color="#00ff00"/><stop offset="1" stop-color="#00ff00"/></linearGradient></defs>
		<foreignObject x="1" y="1" width="14" height="9">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:14px;height:9px">
				<svg width="8" height="6" viewBox="0 0 8 6"><rect width="8" height="6" fill="url(#outer-paint)"/></svg>
			</div>
		</foreignObject>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=18,12;opts.FontProvider=testPublicFontProvider{face:&testPublicFontFace{}}
	img,err:=Render(src,opts)
	if err!=nil {t.Fatalf("Render nested SVG outer gradient reference: %v",err)}
	got:=color.NRGBAModel.Convert(img.At(3,3)).(color.NRGBA)
	if got.G<240||got.R>10||got.B>10||got.A<240 {t.Fatalf("outer gradient pixel = %#v, want opaque green",got)}
}

// L990: SVG presentation inheritance crosses the foreignObject replaced-content
// boundary for the SVG subtree without applying SVG paint to XHTML backgrounds.
func TestForeignObjectNestedSVGInheritsCurrentColorWithoutPaintingXHTML(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
		<foreignObject x="1" y="1" width="14" height="9" color="#0000ff">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:14px;height:9px;background-color:#00ff00">
				<svg width="8" height="6" viewBox="0 0 8 6"><rect width="8" height="6" fill="currentColor"/></svg>
			</div>
		</foreignObject>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=18,12;opts.FontProvider=testPublicFontProvider{face:&testPublicFontFace{}}
	img,err:=Render(src,opts)
	if err!=nil {t.Fatalf("Render nested SVG currentColor inheritance: %v",err)}
	paint:=color.NRGBAModel.Convert(img.At(3,3)).(color.NRGBA)
	if paint.B<240||paint.R>10||paint.G>10||paint.A<240 {t.Fatalf("nested SVG currentColor pixel = %#v, want opaque blue",paint)}
	background:=color.NRGBAModel.Convert(img.At(11,8)).(color.NRGBA)
	if background.G<240||background.R>10||background.B>10||background.A<240 {t.Fatalf("XHTML background pixel = %#v, want green without SVG paint leakage",background)}
}


// L990: a cyclic use graph inside nested SVG content terminates cleanly and
// does not leak pixels outside the staged foreignObject viewport.
func TestForeignObjectNestedSVGUseCycleTerminates(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
		<foreignObject x="1" y="1" width="14" height="9">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:14px;height:9px">
				<svg width="8" height="6" viewBox="0 0 8 6">
					<defs><g id="cycle-a"><use href="#cycle-b"/></g><g id="cycle-b"><use href="#cycle-a"/></g></defs>
					<use href="#cycle-a"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=18,12;opts.FontProvider=testPublicFontProvider{face:&testPublicFontFace{}}
	img,err:=Render(src,opts)
	if err!=nil {t.Fatalf("Render nested SVG cyclic use graph: %v",err)}
	for y:=0;y<12;y++ { for x:=0;x<18;x++ {
		if got:=img.RGBAAt(x,y);got.A!=0 {t.Fatalf("cyclic use unexpectedly painted pixel (%d,%d) = %#v",x,y,got)}
	} }
}


// L991: nested SVG delegation must retain the outer foreignObject clip and
// mask together with the nested SVG viewport clip.
func TestForeignObjectNestedSVGIntersectsOuterClipPathAndMask(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
		<defs>
			<clipPath id="outer-clip"><rect x="3" y="2" width="5" height="5"/></clipPath>
			<mask id="outer-mask" maskUnits="userSpaceOnUse" x="1" y="1" width="14" height="9">
				<rect x="4" y="1" width="4" height="9" fill="white"/>
			</mask>
		</defs>
		<foreignObject x="1" y="1" width="14" height="9" clip-path="url(#outer-clip)" mask="url(#outer-mask)">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:14px;height:9px">
				<svg width="8" height="6" viewBox="0 0 8 6">
					<rect width="8" height="6" fill="#ff0000"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 18, 12
	opts.FontProvider = testPublicFontProvider{face: &testPublicFontFace{}}
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render nested SVG with outer clipPath and mask: %v", err)
	}

	assertRed := func(x, y int) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240 {
			t.Fatalf("pixel (%d,%d) = %#v, want opaque red in clip/mask intersection", x, y, got)
		}
	}
	assertTransparent := func(x, y int) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got.A != 0 {
			t.Fatalf("pixel (%d,%d) = %#v, want transparent outside clip/mask intersection", x, y, got)
		}
	}

	// Inside both the host clipPath and mask, and inside the nested SVG viewport.
	assertRed(5, 3)
	assertRed(6, 5)
	// Excluded independently by the mask, the clipPath, and the nested SVG viewport.
	assertTransparent(3, 3)
	assertTransparent(8, 3)
	assertTransparent(5, 7)
	assertTransparent(10, 3)
}


// L991: CSS custom properties inherit from the foreignObject host into the
// delegated SVG tree, while a nested SVG declaration overrides that value.
func TestForeignObjectNestedSVGCustomPropertyScopeAndFallback(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
		<foreignObject x="1" y="1" width="14" height="9" style="--host-paint:#0000ff">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:14px;height:9px;background-color:#00ff00">
				<svg width="8" height="6" viewBox="0 0 8 6">
					<rect width="3" height="6" fill="var(--host-paint)"/>
					<g style="--host-paint:#ff0000"><rect x="3" width="3" height="6" fill="var(--host-paint)"/></g>
					<rect x="6" width="2" height="6" fill="var(--missing-paint, #ffff00)"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 18, 12
	opts.FontProvider = testPublicFontProvider{face: &testPublicFontFace{}}
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render nested SVG custom-property inheritance: %v", err)
	}

	assertColor := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got.R != want.R || got.G != want.G || got.B != want.B || got.A < 240 {
			t.Fatalf("pixel (%d,%d) = %#v, want opaque %#v", x, y, got, want)
		}
	}
	assertColor(2, 2, color.NRGBA{B: 255, A: 255}) // inherited from foreignObject
	assertColor(5, 2, color.NRGBA{R: 255, A: 255}) // overridden inside nested SVG
	assertColor(8, 2, color.NRGBA{R: 255, G: 255, A: 255}) // var() fallback
	// SVG custom properties must not change the separately resolved XHTML background.
	assertColor(12, 8, color.NRGBA{G: 255, A: 255})
}


// L991: an empty host clip intersection and an alpha-zero mask must suppress
// delegated nested SVG pixels without allowing paint outside foreignObject.
func TestForeignObjectNestedSVGEmptyClipAndTransparentMask(t *testing.T) {
	tests := []struct {
		name string
		defs string
		attrs string
	}{
		{
			name: "empty clip intersection",
			defs: `<clipPath id="empty-clip" clipPathUnits="userSpaceOnUse"><rect x="30" y="30" width="2" height="2"/></clipPath>`,
			attrs: `clip-path="url(#empty-clip)"`,
		},
		{
			name: "zero alpha mask",
			defs: `<mask id="zero-mask" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="1" y="1" width="14" height="9" mask-type="alpha"><rect x="1" y="1" width="14" height="9" fill="none"/></mask>`,
			attrs: `mask="url(#zero-mask)"`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
				<defs>` + tc.defs + `</defs>
				<foreignObject x="1" y="1" width="14" height="9" ` + tc.attrs + `>
					<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:14px;height:9px">
						<svg width="8" height="6" viewBox="0 0 8 6"><rect width="8" height="6" fill="#ff0000"/></svg>
					</div>
				</foreignObject>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 18, 12
			opts.FontProvider = testPublicFontProvider{face: &testPublicFontFace{}}
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render nested SVG with %s: %v", tc.name, err)
			}
			for y := 0; y < 12; y++ {
				for x := 0; x < 18; x++ {
					if got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); got.A != 0 {
						t.Fatalf("%s unexpectedly painted pixel (%d,%d) = %#v; want fully transparent output", tc.name, x, y, got)
					}
				}
			}
		})
	}
}


// L991: custom-property cycles and missing values follow var() fallback rules.
// Keep this resolver-level matrix beside the foreignObject nested-SVG cases;
// it isolates computed-value behavior from pixel-layout concerns.
func TestForeignObjectNestedSVGCustomPropertyCyclesAndMissingValues(t *testing.T) {
	root := &svgNode{name:"svg", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"style":"--inherited-paint:#0000ff;--cycle-a:var(--cycle-b);--cycle-b:var(--cycle-a)",
	}}
	nested := &svgNode{name:"svg", namespaceURI:svgNamespaceURI, parent:root, attrs:map[string]string{
		"style":"--nested-paint:var(--missing-paint, var(--inherited-paint))",
	}}
	tests := []struct {
		name string
		node *svgNode
		raw string
		want string
		wantErr bool
	}{
		{name:"cycle without fallback", node:nested, raw:"var(--cycle-a)", wantErr:true},
		{name:"cycle with fallback", node:nested, raw:"var(--cycle-a, #ff0000)", want:"#ff0000"},
		{name:"missing without fallback", node:nested, raw:"var(--not-defined)", wantErr:true},
		{name:"missing with nested fallback", node:nested, raw:"var(--nested-paint)", want:"#0000ff"},
		{name:"inherited custom property", node:nested, raw:"var(--inherited-paint)", want:"#0000ff"},
		{name:"quoted var text is not substituted", node:nested, raw:`"var(--not-defined)"`, want:`"var(--not-defined)"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveCSSVariables(tc.node, tc.raw)
			if tc.wantErr {
				if err == nil { t.Fatalf("resolveCSSVariables(%q) = %q, want an error", tc.raw, got) }
				return
			}
			if err != nil { t.Fatalf("resolveCSSVariables(%q): %v", tc.raw, err) }
			if got != tc.want { t.Fatalf("resolveCSSVariables(%q) = %q, want %q", tc.raw, got, tc.want) }
		})
	}
}


// L991: a fixed nested SVG viewport may touch all four foreignObject edges;
// its boundary pixels are included while immediately adjacent pixels remain
// excluded by the replaced-content viewport transaction.
func TestForeignObjectNestedSVGViewportTouchesAllForeignObjectEdges(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="12">
		<foreignObject x="3" y="2" width="8" height="6">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:8px;height:6px">
				<svg width="8" height="6" viewBox="0 0 8 6">
					<rect width="8" height="6" fill="#ff0000"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 12
	opts.FontProvider = testPublicFontProvider{face:&testPublicFontFace{}}
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render edge-aligned nested SVG viewport: %v", err) }
	for _, point := range [][2]int{{3,2},{10,2},{3,7},{10,7}} {
		got := color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240 {
			t.Errorf("nested SVG edge pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{2,4},{11,4},{6,1},{6,8}} {
		got := color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA)
		if got.A != 0 { t.Errorf("pixel outside edge-aligned foreignObject at %v = %#v, want transparent", point, got) }
	}
}


// L991: a delegated nested SVG can enter a use-reference scope and then fail
// while rendering the referenced subtree. The reference stack and temporary
// surface budget must both unwind so the same use instance can be retried.
func TestForeignObjectNestedSVGUseReferenceStackUnwindsAfterFailure(t *testing.T) {
	style := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
	}
	target := &svgNode{name:"g", attrs:map[string]string{"id":"nested-target"},
		children:[]*svgNode{{name:"foreignObject"}}}
	target.children[0].parent = target
	use := &svgNode{name:"use", attrs:map[string]string{"href":"#nested-target"}}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)
	budget := &temporarySurfaceBudget{viewportWidth:24, viewportHeight:18}
	dst := image.NewRGBA(image.Rect(0,0,24,18))
	ids := map[string]*svgNode{"nested-target":target}
	err := renderNode(dst,use,style,identity(),nil,nil,ids,useStack,clipStack,budget)
	if !errors.Is(err,ErrUnsupportedElement) {
		t.Fatalf("render use with failing nested foreignObject: error = %v, want %v",err,ErrUnsupportedElement)
	}
	if len(useStack)!=0 { t.Fatalf("use reference stack leaked after failure: %#v",useStack) }
	if len(clipStack)!=0 { t.Fatalf("clip reference stack changed after failure: %#v",clipStack) }
	if budget.usedPixels!=0 { t.Fatalf("temporary surface budget leaked after failure: %d",budget.usedPixels) }

	// Replace the failing subtree with a supported shape and retry with the
	// exact same maps and budget, proving the reference scope is reusable.
	rect := &svgNode{name:"rect",attrs:map[string]string{"width":"8","height":"6","fill":"#ff0000"}}
	target.children=[]*svgNode{rect}
	rect.parent=target
	retry := image.NewRGBA(image.Rect(0,0,24,18))
	if err:=renderNode(retry,use,style,identity(),nil,nil,ids,useStack,clipStack,budget);err!=nil {
		t.Fatalf("retry use after nested failure: %v",err)
	}
	if len(useStack)!=0 { t.Fatalf("use reference stack not empty after retry: %#v",useStack) }
	if budget.usedPixels!=0 { t.Fatalf("temporary surface budget leaked after retry: %d",budget.usedPixels) }
	pixel:=color.NRGBAModel.Convert(retry.At(0,0)).(color.NRGBA)
	if pixel.R<240||pixel.G>10||pixel.B>10||pixel.A<240 {
		t.Fatalf("retry pixel = %#v, want opaque red",pixel)
	}
}


// L991: cross-kind SVG references share one complexity budget. Exercise the
// accounting helper directly so use, clipPath, mask, filter and contextual
// pattern scopes cannot silently be counted as independent per-kind limits.
func TestActiveSVGReferenceDepthCombinesReferenceKinds(t *testing.T) {
	tests := []struct {
		name string
		use, clip, mask, filter, pattern, active int
		want int
	}{
		{name:"all reference kinds", use:2, clip:1, mask:1, filter:1, pattern:1, want:6},
		{name:"active contextual scopes cover local maps", use:1, clip:1, mask:1, filter:0, pattern:0, active:7, want:7},
		{name:"visible maps exceed contextual scope snapshot", use:2, clip:2, mask:1, filter:1, pattern:1, active:3, want:7},
		{name:"empty reference state", want:0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			makeStack := func(prefix string, count int) map[string]bool {
				stack := make(map[string]bool, count)
				for i:=0;i<count;i++ { stack[fmt.Sprintf("%s-%d",prefix,i)] = true }
				return stack
			}
			budget := &temporarySurfaceBudget{
				maskStack: makeStack("mask",tc.mask),
				filterStack: makeStack("filter",tc.filter),
				activeReferenceScopes: tc.active,
				patternContexts: &patternContextCache{buildingDefinitions:makeStack("pattern",tc.pattern)},
			}
			got := activeSVGReferenceDepth(makeStack("use",tc.use),makeStack("clip",tc.clip),budget)
			if got!=tc.want { t.Fatalf("activeSVGReferenceDepth() = %d, want %d",got,tc.want) }
		})
	}
}


// L991: cross-kind references must consume the same depth allowance at the
// actual use traversal boundary, not merely in the accounting helper.
func TestUseReferenceRejectsDepthConsumedByOtherReferenceKinds(t *testing.T) {
	style := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
	}
	useStack := make(map[string]bool, maxSVGReferenceDepth-1)
	for i:=0;i<maxSVGReferenceDepth-1;i++ {
		useStack[fmt.Sprintf("active-use-%d",i)] = true
	}
	clipStack := make(map[string]bool)
	budget := &temporarySurfaceBudget{
		viewportWidth:20, viewportHeight:16,
		maskStack:map[string]bool{"active-mask":true},
	}
	target := &svgNode{name:"rect",attrs:map[string]string{"width":"5","height":"5","fill":"red"}}
	use := &svgNode{name:"use",attrs:map[string]string{"href":"#target"}}
	dst := image.NewRGBA(image.Rect(0,0,20,16))
	before := append([]byte(nil),dst.Pix...)
	err := renderNode(dst,use,style,identity(),nil,nil,map[string]*svgNode{"target":target},useStack,clipStack,budget)
	if !errors.Is(err,ErrDocumentTooComplex) {
		t.Fatalf("renderNode() error = %v, want %v",err,ErrDocumentTooComplex)
	}
	if len(useStack)!=maxSVGReferenceDepth-1 {
		t.Fatalf("use stack changed at rejected boundary: len=%d, want %d",len(useStack),maxSVGReferenceDepth-1)
	}
	if len(clipStack)!=0 { t.Fatalf("clip stack changed at rejected boundary: %#v",clipStack) }
	if len(budget.maskStack)!=1 || !budget.maskStack["active-mask"] {
		t.Fatalf("mask stack changed at rejected boundary: %#v",budget.maskStack)
	}
	if budget.usedPixels!=0 { t.Fatalf("temporary pixels reserved at rejected boundary: %d",budget.usedPixels) }
	if !bytes.Equal(dst.Pix,before) { t.Fatal("destination changed although use reference depth was rejected") }
}


// L992: clipPath entry must account for references already active in other
// mechanisms. Reject at the shared boundary before changing pixels or stacks.
func TestClipPathReferenceRejectsDepthConsumedByOtherReferenceKinds(t *testing.T) {
	style := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool, maxSVGReferenceDepth-1)
	for i := 0; i < maxSVGReferenceDepth-1; i++ {
		clipStack[fmt.Sprintf("active-clip-%d", i)] = true
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 20, viewportHeight: 16,
		maskStack: map[string]bool{"active-mask": true},
	}
	clip := &svgNode{name: "clipPath", attrs: map[string]string{
		"id": "clip", "clipPathUnits": "userSpaceOnUse",
	}}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "5", "height": "5", "fill": "red", "clip-path": "url(#clip)",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 20, 16))
	before := append([]byte(nil), dst.Pix...)

	err := renderNode(dst, target, style, identity(), nil, nil,
		map[string]*svgNode{"clip": clip}, useStack, clipStack, budget)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("renderNode() error = %v, want %v", err, ErrDocumentTooComplex)
	}
	if len(useStack) != 0 {
		t.Fatalf("use stack changed at rejected boundary: %#v", useStack)
	}
	if len(clipStack) != maxSVGReferenceDepth-1 {
		t.Fatalf("clip stack changed at rejected boundary: len=%d", len(clipStack))
	}
	if len(budget.maskStack) != 1 || !budget.maskStack["active-mask"] {
		t.Fatalf("mask stack changed at rejected boundary: %#v", budget.maskStack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels reserved at rejected boundary: %d", budget.usedPixels)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed although clipPath reference depth was rejected")
	}
}


// L993: mask entry must count already-active mask scopes at the shared
// cross-kind limit and reject before allocating or mutating render state.
func TestMaskReferenceRejectsDepthAtSharedBoundary(t *testing.T) {
	style := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)
	maskStack := make(map[string]bool, maxSVGReferenceDepth)
	for i := 0; i < maxSVGReferenceDepth; i++ {
		maskStack[fmt.Sprintf("active-mask-%d", i)] = true
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 20, viewportHeight: 16, maskStack: maskStack,
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "5", "height": "5", "fill": "red", "mask": "url(#mask)",
	}}
	mask := &svgNode{name: "mask", attrs: map[string]string{
		"id": "mask", "maskUnits": "userSpaceOnUse",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 20, 16))
	before := append([]byte(nil), dst.Pix...)

	err := renderNode(dst, target, style, identity(), nil, nil,
		map[string]*svgNode{"mask": mask}, useStack, clipStack, budget)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("renderNode() error = %v, want %v", err, ErrDocumentTooComplex)
	}
	if len(maskStack) != maxSVGReferenceDepth {
		t.Fatalf("mask stack changed at rejected boundary: len=%d", len(maskStack))
	}
	if len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("other reference stacks changed: use=%#v clip=%#v", useStack, clipStack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels reserved at rejected boundary: %d", budget.usedPixels)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed although mask reference depth was rejected")
	}
}

// L993: filter entry uses the same aggregate depth limit as use, clipPath,
// mask and contextual pattern references.
func TestFilterReferenceRejectsDepthConsumedByOtherReferenceKinds(t *testing.T) {
	filterStack := make(map[string]bool, maxSVGReferenceDepth)
	for i := 0; i < maxSVGReferenceDepth; i++ {
		filterStack[fmt.Sprintf("active-filter-%d", i)] = true
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 20, viewportHeight: 16, filterStack: filterStack,
	}
	filter := &svgNode{name: "filter", attrs: map[string]string{"id": "filter"}}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "5", "height": "5",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 20, 16))
	before := append([]byte(nil), dst.Pix...)
	useStack, clipStack := map[string]bool{}, map[string]bool{}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter}, useStack, clipStack, budget, "filter")
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("applySVGFilter() error = %v, want %v", err, ErrDocumentTooComplex)
	}
	if len(filterStack) != maxSVGReferenceDepth {
		t.Fatalf("filter stack changed at rejected boundary: len=%d", len(filterStack))
	}
	if len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("other reference stacks changed: use=%#v clip=%#v", useStack, clipStack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels reserved at rejected boundary: %d", budget.usedPixels)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed although filter reference depth was rejected")
	}
}


// L994: contextual Pattern recursion must honor scopes already active in
// other reference mechanisms, and a rejected build must not leak its scope.
func TestContextualPatternRejectsSharedDepthAndPreservesScopes(t *testing.T) {
	budget := &temporarySurfaceBudget{
		activeReferenceScopes: maxSVGReferenceDepth,
	}
	pattern := &svgPattern{
		contextual: true,
		definitionID: "nested-pattern",
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 8, valid: true}
	beforeGeneration := budget.patternContextFailureGeneration

	if got := pattern.contextualTile(bounds, identity()); got != nil {
		t.Fatal("contextualTile() returned a tile at the shared reference-depth boundary")
	}
	if budget.activeReferenceScopes != maxSVGReferenceDepth {
		t.Fatalf("active reference scopes changed after rejection: %d", budget.activeReferenceScopes)
	}
	if budget.patternContexts == nil {
		t.Fatal("contextual pattern cache was not initialized for this render")
	}
	if len(budget.patternContexts.buildingDefinitions) != 0 {
		t.Fatalf("pattern definition stack leaked after rejection: %#v", budget.patternContexts.buildingDefinitions)
	}
	if len(budget.patternContexts.entries) != 0 {
		t.Fatalf("rejected pattern build published cache entries: %#v", budget.patternContexts.entries)
	}
	if budget.patternContextFailureGeneration != beforeGeneration+1 {
		t.Fatalf("pattern failure generation = %d, want %d", budget.patternContextFailureGeneration, beforeGeneration+1)
	}
}


// L995: build an alternating reference graph that traverses the real renderer
// entry points in order: use -> clipPath -> mask -> filter -> contextual
// Pattern -> use. Each generated layer points at the next layer.
func buildAlternatingSVGReferenceChain(depth int) []byte {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8"><defs>`)
	for i := 0; i < depth; i++ {
		fmt.Fprintf(&source, `<g id="u%d"><rect width="4" height="4" fill="url(#p%d)" clip-path="url(#c%d)" mask="url(#m%d)" filter="url(#f%d)"/></g>`, i, i, i, i, i)
		fmt.Fprintf(&source, `<clipPath id="c%d"><rect width="4" height="4"/></clipPath>`, i)
		fmt.Fprintf(&source, `<mask id="m%d" maskUnits="userSpaceOnUse" x="0" y="0" width="8" height="8"><rect width="8" height="8" fill="white"/></mask>`, i)
		fmt.Fprintf(&source, `<filter id="f%d"><feGaussianBlur stdDeviation="0"/></filter>`, i)
		fmt.Fprintf(&source, `<pattern id="p%d" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4"><use href="#u%d"/></pattern>`, i, i+1)
	}
	fmt.Fprintf(&source, `<g id="u%d"><rect width="4" height="4" fill="red"/></g>`, depth)
	source.WriteString(`</defs><use href="#u0"/></svg>`)
	return []byte(source.String())
}

func TestAlternatingSVGReferenceChainUsesSharedDepthLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8

	// One complete cross-kind layer is a positive control: all five reference
	// mechanisms must be traversable when comfortably below the global limit.
	positive, err := Render(buildAlternatingSVGReferenceChain(1), opts)
	if err != nil {
		t.Fatalf("Render() for one alternating reference layer returned error: %v", err)
	}
	// A nil error alone could hide a traversal that silently paints nothing.
	// The terminal referenced group paints red through the full use/clip/mask/
	// filter/Pattern chain, so assert a pixel from that positive control.
	got := color.NRGBAModel.Convert(positive.At(1, 1)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("one-layer alternating reference pixel = %#v, want opaque red", got)
	}

	// Every layer consumes several shared reference scopes. This chain is
	// deliberately longer than the configured limit and must fail closed.
	if _, err := Render(buildAlternatingSVGReferenceChain(maxSVGReferenceDepth), opts); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render() for over-depth alternating reference chain error = %v, want ErrDocumentTooComplex", err)
	}

	// A rejected document must not poison later independent render attempts.
	if _, err := Render(buildAlternatingSVGReferenceChain(1), opts); err != nil {
		t.Fatalf("Render() after over-depth rejection returned error: %v", err)
	}
}


// L996: exercise the real renderer immediately below and above the shared
// cross-kind reference-depth boundary, rather than only using a comfortably
// shallow positive case and a much deeper rejection case.
func TestAlternatingSVGReferenceChainRejectsImmediatelyBeyondBoundary(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8

	lastAccepted := 0
	firstRejected := 0
	for layers := 1; layers <= maxSVGReferenceDepth; layers++ {
		_, err := Render(buildAlternatingSVGReferenceChain(layers), opts)
		if errors.Is(err, ErrDocumentTooComplex) {
			firstRejected = layers
			break
		}
		if err != nil {
			t.Fatalf("Render() for %d alternating layers returned unexpected error: %v", layers, err)
		}
		lastAccepted = layers
	}
	if lastAccepted == 0 || firstRejected == 0 {
		t.Fatalf("failed to observe both sides of reference-depth boundary: last accepted=%d first rejected=%d (limit=%d)",
			lastAccepted, firstRejected, maxSVGReferenceDepth)
	}
	if firstRejected != lastAccepted+1 {
		t.Fatalf("reference-depth transition is not adjacent: last accepted=%d first rejected=%d",
			lastAccepted, firstRejected)
	}

	// The deepest accepted chain must still paint its terminal geometry; a nil
	// error with a transparent result would be a false-positive boundary pass.
	accepted, err := Render(buildAlternatingSVGReferenceChain(lastAccepted), opts)
	if err != nil {
		t.Fatalf("boundary-adjacent accepted render: %v", err)
	}
	got := color.NRGBAModel.Convert(accepted.At(1, 1)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("last accepted reference-chain pixel = %#v, want opaque red", got)
	}

	// Re-run the exact boundary pair to ensure rejection does not leave shared
	// state behind or make the immediately valid document fail on a fresh render.
	if _, err := Render(buildAlternatingSVGReferenceChain(firstRejected), opts); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("boundary rejection error = %v, want ErrDocumentTooComplex", err)
	}
	again, err := Render(buildAlternatingSVGReferenceChain(lastAccepted), opts)
	if err != nil {
		t.Fatalf("boundary-adjacent accepted render after rejection: %v", err)
	}
	got = color.NRGBAModel.Convert(again.At(1, 1)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("accepted reference-chain pixel after rejection = %#v, want opaque red", got)
	}
}


// L996 boundary matrix: fail at each nesting level, not only at the deepest
// callback, and preserve the caller-owned reference scope in every case.
func TestSVGReferenceScopesUnwindAtEveryFailureDepth(t *testing.T) {
	for failAt := 1; failAt <= 4; failAt++ {
		t.Run(fmt.Sprintf("failure-depth-%d", failAt), func(t *testing.T) {
			failure := fmt.Errorf("injected failure at reference depth %d", failAt)
			useStack := map[string]bool{"caller-use": true}
			clipStack := make(map[string]bool)
			maskStack := make(map[string]bool)
			filterStack := make(map[string]bool)
			stacks := []map[string]bool{useStack, clipStack, maskStack, filterStack}
			keys := []string{"nested-use", "nested-clip", "nested-mask", "nested-filter"}
			budget := &temporarySurfaceBudget{
				maskStack: maskStack, filterStack: filterStack,
				activeReferenceScopes: 1,
			}

			var visit func(int) error
			visit = func(level int) error {
				return renderWithSVGReferenceStack(stacks[level], keys[level], func() error {
					if level+1 == failAt {
						return failure
					}
					return visit(level + 1)
				}, budget)
			}
			if err := visit(0); !errors.Is(err, failure) {
				t.Fatalf("nested traversal error = %v, want %v", err, failure)
			}
			if len(useStack) != 1 || !useStack["caller-use"] ||
				len(clipStack) != 0 || len(maskStack) != 0 || len(filterStack) != 0 {
				t.Fatalf("reference stacks after failure at depth %d: use=%v clip=%v mask=%v filter=%v",
					failAt, useStack, clipStack, maskStack, filterStack)
			}
			if budget.activeReferenceScopes != 1 ||
				activeSVGReferenceDepth(useStack, clipStack, budget) != 1 {
				t.Fatalf("caller scope baseline not restored after failure at depth %d: active=%d depth=%d",
					failAt, budget.activeReferenceScopes, activeSVGReferenceDepth(useStack, clipStack, budget))
			}

			if err := renderWithSVGReferenceStack(useStack, "retry-use", func() error {
				if got := activeSVGReferenceDepth(useStack, clipStack, budget); got != 2 {
					t.Fatalf("retry depth = %d, want caller baseline plus retry scope (2)", got)
				}
				return nil
			}, budget); err != nil {
				t.Fatalf("same-budget retry after failure at depth %d: %v", failAt, err)
			}
			if len(useStack) != 1 || !useStack["caller-use"] ||
				len(clipStack) != 0 || len(maskStack) != 0 || len(filterStack) != 0 ||
				budget.activeReferenceScopes != 1 {
				t.Fatalf("retry leaked reference state after failure at depth %d", failAt)
			}
		})
	}
}

// L996: all nested per-kind reference scopes must unwind on an error, and
// the same render budget must remain usable for a subsequent traversal.
func TestSVGReferenceScopesUnwindAfterNestedFailureAndRetrySameBudget(t *testing.T) {
	renderFailure := errors.New("injected nested reference failure")
	useStack := map[string]bool{"caller-use": true}
	clipStack := make(map[string]bool)
	maskStack := make(map[string]bool)
	filterStack := make(map[string]bool)
	budget := &temporarySurfaceBudget{
		maskStack:   maskStack,
		filterStack: filterStack,
		// Model an already-active caller-owned scope. Nested failure must
		// unwind only scopes acquired by this traversal.
		activeReferenceScopes: 1,
	}

	err := renderWithSVGReferenceStack(useStack, "outer-use", func() error {
		return renderWithSVGReferenceStack(clipStack, "inner-clip", func() error {
			return renderWithSVGReferenceStack(maskStack, "inner-mask", func() error {
				return renderWithSVGReferenceStack(filterStack, "inner-filter", func() error {
					if got := activeSVGReferenceDepth(useStack, clipStack, budget); got != 5 {
						t.Fatalf("active reference depth inside nested traversal = %d, want 5", got)
					}
					return renderFailure
				}, budget)
			}, budget)
		}, budget)
	}, budget)
	if !errors.Is(err, renderFailure) {
		t.Fatalf("nested reference traversal error = %v, want injected failure", err)
	}

	if len(useStack) != 1 || !useStack["caller-use"] || len(clipStack) != 0 ||
		len(maskStack) != 0 || len(filterStack) != 0 {
		t.Fatalf("reference stacks leaked after failure: use=%#v clip=%#v mask=%#v filter=%#v",
			useStack, clipStack, maskStack, filterStack)
	}
	if budget.activeReferenceScopes != 1 {
		t.Fatalf("active reference scope count after failure = %d, want caller baseline 1", budget.activeReferenceScopes)
	}
	if got := activeSVGReferenceDepth(useStack, clipStack, budget); got != 1 {
		t.Fatalf("active reference depth after failure = %d, want caller baseline 1", got)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after failed traversal = %d, want 0", budget.usedPixels)
	}

	// Retry with the exact same maps and budget. A leaked scope would either
	// inflate the depth or leave a cycle key that blocks this traversal.
	err = renderWithSVGReferenceStack(useStack, "retry-use", func() error {
		if got := activeSVGReferenceDepth(useStack, clipStack, budget); got != 2 {
			t.Fatalf("active reference depth during same-budget retry = %d, want caller baseline plus retry scope (2)", got)
		}
		return nil
	}, budget)
	if err != nil {
		t.Fatalf("same-budget retry returned error: %v", err)
	}
	if len(useStack) != 1 || !useStack["caller-use"] || len(clipStack) != 0 ||
		len(maskStack) != 0 || len(filterStack) != 0 ||
		budget.activeReferenceScopes != 1 {
		t.Fatalf("reference state leaked after retry: use=%#v clip=%#v mask=%#v filter=%#v active=%d",
			useStack, clipStack, maskStack, filterStack, budget.activeReferenceScopes)
	}
}


// L997: SVG 1.1 §23.1 foreign extension elements and attributes are retained
// by parsing but must not participate in SVG rendering. The foreign element's
// SVG-namespaced descendants are part of its ignored subtree, while ordinary
// SVG siblings continue to paint.
func TestForeignNamespaceElementsAndAttributesAreIgnoredForSVGRendering(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:ext="urn:example:extension" width="20" height="8">
		<defs><rect id="foreign-target" width="4" height="8" fill="#0000ff"/></defs>
		<rect x="0" y="0" width="4" height="8" fill="#00ff00" ext:fill="#ff0000"/>
		<ext:rect x="4" y="0" width="4" height="8" fill="#ff0000">
			<rect x="4" y="0" width="4" height="8" fill="#0000ff"/>
		</ext:rect>
		<rect x="8" y="0" width="4" height="8" fill="#00ff00" ext:transform="translate(8 0)" ext:style="fill:#ff0000"/>
		<use x="12" y="0" ext:href="#foreign-target"/>
		<rect x="16" y="0" width="4" height="8" fill="#ffff00"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 20, 8
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render() with foreign extension content: %v", err)
	}
	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Errorf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
		}
	}
	assert(2, 4, color.NRGBA{R: 0, G: 255, B: 0, A: 255})
	assert(6, 4, color.NRGBA{})
	// Foreign transform and style attributes must not alter SVG geometry or paint.
	assert(10, 4, color.NRGBA{R: 0, G: 255, B: 0, A: 255})
	// A foreign href is not a use reference and must not paint the referenced target.
	assert(14, 4, color.NRGBA{})
	assert(18, 4, color.NRGBA{R: 255, G: 255, B: 0, A: 255})
}


// L1495: the computed SVG 1.1 clip value must reach the foreignObject
// device-space viewport clip through presentation attributes and CSS cascade.
func TestForeignObjectLegacyClipRectRenderCascade(t *testing.T) {
	cases := []struct {
		name  string
		style string
		attr  string
	}{
		{name: "presentation attribute", attr: `clip="rect(0, 5, 8, 0)"`},
		{name: "inline style", attr: `style="clip: rect(0, 5, 8, 0)"`},
		{name: "stylesheet", style: `<style>.fo { clip: rect(0, 5, 8, 0); }</style>`, attr: `class="fo"`},
		{name: "stylesheet custom property", style: `<style>.fo { --fo-clip: rect(0, 5, 8, 0); clip: var(--fo-clip); }</style>`, attr: `class="fo"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">` + tc.style + `
				<foreignObject x="2" y="2" width="10" height="8" ` + tc.attr + `>
					<div xmlns="http://www.w3.org/1999/xhtml"
						style="display:block;width:10px;height:8px;background-color:#00ff00"/>
				</foreignObject>
			</svg>`)
			img, err := Render(src, Options{Width: 16, Height: 12})
			if err != nil {
				t.Fatalf("Render(foreignObject %s): %v", tc.name, err)
			}
			inside := color.NRGBAModel.Convert(img.At(4, 5)).(color.NRGBA)
			if inside.G < 240 || inside.R > 10 || inside.A < 240 {
				t.Fatalf("clip interior pixel = %#v, want opaque green", inside)
			}
			for _, point := range [][2]int{{8, 5}, {4, 1}, {4, 10}} {
				got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
				if got.A != 0 {
					t.Errorf("clip exterior at %v = %#v, want transparent", point, got)
				}
			}
		})
	}
}

// L997: foreign-namespaced XHTML attributes must not enter the XHTML inline
// style map. Only the unqualified style attribute participates in this bounded
// foreignObject integration path.
func TestForeignObjectIgnoresForeignNamespaceStyleAttributes(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:h="http://www.w3.org/1999/xhtml" xmlns:ext="urn:extension">
		<foreignObject width="40" height="20">
			<h:div style="color: navy" ext:style="color: red" ext:class="hostile" ext:id="not-an-id">
				<h:span ext:style="font-weight: bold">content</h:span>
			</h:div>
		</foreignObject>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parseSVG: %v", err)
	}
	layout, err := buildForeignLayoutTree(root.children[0])
	if err != nil {
		t.Fatalf("buildForeignLayoutTree: %v", err)
	}
	if len(layout.children) != 1 {
		t.Fatalf("layout children = %d, want one XHTML div", len(layout.children))
	}
	div := layout.children[0]
	if got := div.style["color"]; got != "navy" {
		t.Fatalf("unqualified XHTML style color = %q, want navy", got)
	}
	if _, ok := div.style["font-weight"]; ok {
		t.Fatal("foreign style attribute leaked into XHTML computed inline declarations")
	}
	if len(div.children) != 1 || div.children[0].tag != "span" {
		t.Fatalf("XHTML child layout = %#v, want one span", div.children)
	}
	if len(div.children[0].style) != 0 {
		t.Fatalf("foreign style on XHTML span was applied: %#v", div.children[0].style)
	}
	if div.source == nil || div.source.attrs["{urn:extension}style"] != "color: red" {
		t.Fatalf("parser did not retain source foreign attribute: %#v", div.source)
	}
}

// L992: nested SVG transforms are composed with the XHTML flow offset and
// foreignObject origin exactly once by normal SVG traversal.
func TestForeignObjectNestedSVGTransformComposesWithFlowOffset(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<foreignObject x="2" y="2" width="12" height="8">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:12px;height:8px">
				<svg x="1" y="1" width="4" height="3" transform="translate(2 0)" viewBox="0 0 4 3">
					<rect width="4" height="3" fill="#ff0000"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:16, Height:12})
	if err != nil {
		t.Fatalf("Render transformed nested SVG in foreignObject: %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(5, 3)).(color.NRGBA)
	if inside.R < 240 || inside.G > 10 || inside.B > 10 || inside.A < 240 {
		t.Fatalf("transformed nested SVG pixel = %#v, want opaque red at composed flow position", inside)
	}
	untranslated := color.NRGBAModel.Convert(img.At(3, 3)).(color.NRGBA)
	if untranslated.A != 0 {
		t.Fatalf("nested SVG painted before its local transform: %#v", untranslated)
	}
	outside := color.NRGBAModel.Convert(img.At(2, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("nested SVG escaped its foreignObject viewport: %#v", outside)
	}
}

// L993: a transformed ancestor group must move nested SVG foreign content,
// while group opacity is applied once to the completed foreignObject result.
func TestForeignObjectNestedSVGRespectsAncestorTransformAndGroupOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
		<g transform="translate(1 0)" opacity="0.5">
			<foreignObject x="2" y="2" width="10" height="6">
				<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:10px;height:6px">
					<svg width="4" height="3" viewBox="0 0 4 3">
						<rect width="4" height="3" fill="#ff0000"/>
					</svg>
				</div>
			</foreignObject>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width:18, Height:12})
	if err != nil {
		t.Fatalf("Render nested SVG under transformed/transparent group: %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.R < 240 || inside.G > 10 || inside.B > 10 || inside.A < 120 || inside.A > 136 {
		t.Fatalf("nested SVG pixel = %#v, want red with one 0.5 group-opacity application", inside)
	}
	beforeTransform := color.NRGBAModel.Convert(img.At(3, 3)).(color.NRGBA)
	if beforeTransform.A != 0 {
		t.Fatalf("nested SVG ignored ancestor translation: %#v", beforeTransform)
	}
	outsideViewport := color.NRGBAModel.Convert(img.At(14, 3)).(color.NRGBA)
	if outsideViewport.A != 0 {
		t.Fatalf("nested SVG escaped transformed foreignObject viewport: %#v", outsideViewport)
	}
}

// L994: an invalid transform in delegated nested SVG content aborts the
// complete Render transaction instead of returning a partially painted image.
func TestForeignObjectNestedSVGInvalidTransformAbortsRender(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
		<rect width="18" height="12" fill="#00ff00"/>
		<foreignObject x="1" y="1" width="14" height="9">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:14px;height:9px;background-color:#0000ff">
				<svg width="8" height="6" viewBox="0 0 8 6" transform="rotate(not-a-number)">
					<rect width="8" height="6" fill="#ff0000"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:18, Height:12})
	if !errors.Is(err, ErrUnsupportedTransform) {
		t.Fatalf("Render(invalid nested SVG transform) error = %v, want ErrUnsupportedTransform", err)
	}
	if img != nil {
		t.Fatalf("Render(invalid nested SVG transform) returned a partially committed image with bounds %v", img.Bounds())
	}
}

// L994: the outer XHTML staging surface and nested SVG delegate share one
// temporary-pixel budget; exhaustion at the nested allocation fails closed.
func TestForeignObjectNestedSVGTemporarySurfaceBudgetExhaustion(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3000" height="3000">
		<foreignObject x="0" y="0" width="3000" height="3000">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:3000px;height:3000px;background-color:#0000ff">
				<svg width="3000" height="3000" viewBox="0 0 3000 3000">
					<rect width="3000" height="3000" fill="#ff0000"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:3000, Height:3000, MaxPixels:9_000_000})
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("Render(nested SVG temporary surface exhaustion) error = %v, want ErrTemporaryPixelLimit", err)
	}
	if img != nil {
		t.Fatalf("Render(nested SVG temporary surface exhaustion) returned a partially committed image with bounds %v", img.Bounds())
	}
}

// L995: reservations owned by a nested-SVG delegate must be released when
// the delegate fails, and the same shared budget must support a clean retry.
func TestForeignObjectNestedSVGDelegateReleasesNestedSurfaceOnFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 8, 6)
	dst := image.NewRGBA(bounds)
	for i := range dst.Pix { dst.Pix[i] = byte((i*19 + 7) % 256) }
	before := append([]byte(nil), dst.Pix...)
	nested := &foreignLayoutBox{
		tag: "svg",
		source: &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{"width": "2", "height": "2"}},
		x: 2, y: 1, width: 2, height: 2,
	}
	root := &foreignLayoutBox{tag: "div", style: map[string]string{"background-color": "#00ff00"}, x: 0, y: 0, width: 8, height: 6}
	root.paintItems = []foreignLayoutPaintItem{{kind: foreignPaintBox, box: root}, {kind: foreignPaintNestedSVG, box: nested}}
	budget := &temporarySurfaceBudget{}
	delegateErr := errors.New("injected failure after nested surface allocation")
	callback := func(fail bool) func(*image.RGBA, *foreignLayoutBox, matrix, []foreignLayoutPoint, *temporarySurfaceBudget) error {
		return func(stage *image.RGBA, box *foreignLayoutBox, transform matrix, clip []foreignLayoutPoint, shared *temporarySurfaceBudget) error {
			surface, release, err := shared.allocate(image.Rect(0, 0, 2, 2))
			if err != nil { return err }
			defer release()
			blend(surface, 0, 0, color.NRGBA{R: 255, A: 255})
			compositeSurfaceOver(stage, surface, 1)
			if fail { return delegateErr }
			return nil
		}
	}
	err := paintForeignLayoutTreeClippedOpacityWithNestedSVG(dst, root, identity(), nil, budget, 1, callback(true))
	if !errors.Is(err, delegateErr) { t.Fatalf("nested delegate error = %v, want injected failure", err) }
	if !bytes.Equal(dst.Pix, before) { t.Fatal("destination changed after delegate failed with an allocated nested surface") }
	if budget.usedPixels != 0 { t.Fatalf("temporary pixel budget after delegate failure = %d, want 0", budget.usedPixels) }

	if err := paintForeignLayoutTreeClippedOpacityWithNestedSVG(dst, root, identity(), nil, budget, 1, callback(false)); err != nil {
		t.Fatalf("successful nested delegate retry: %v", err)
	}
	if got := dst.RGBAAt(2, 1); got.R != 255 || got.G != 0 || got.B != 0 || got.A != 255 {
		t.Fatalf("retry committed pixel = %#v, want opaque red", got)
	}
	if budget.usedPixels != 0 { t.Fatalf("temporary pixel budget after successful retry = %d, want 0", budget.usedPixels) }
}

// L996: a nested SVG-local definition shadows an outer document definition
// only inside that nested SVG; a following sibling nested SVG still resolves
// the original outer definition with the same ID.
func TestForeignObjectNestedSVGLocalIDShadowingDoesNotLeakToSibling(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
		<defs><linearGradient id="shared-paint"><stop offset="0" stop-color="#00ff00"/><stop offset="1" stop-color="#00ff00"/></linearGradient></defs>
		<foreignObject x="1" y="1" width="14" height="9">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:14px;height:9px">
				<svg width="8" height="3" viewBox="0 0 8 3">
					<defs><linearGradient id="shared-paint"><stop offset="0" stop-color="#ff0000"/><stop offset="1" stop-color="#ff0000"/></linearGradient></defs>
					<rect width="8" height="3" fill="url(#shared-paint)"/>
				</svg>
				<svg width="8" height="3" viewBox="0 0 8 3">
					<rect width="8" height="3" fill="url(#shared-paint)"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:18, Height:12})
	if err != nil { t.Fatalf("Render nested SVG ID shadowing: %v", err) }
	assertPaint := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got.R != want.R || got.G != want.G || got.B != want.B || got.A < 240 {
			t.Fatalf("pixel (%d,%d) = %#v, want opaque %#v", x, y, got, want)
		}
	}
	assertPaint(2, 2, color.NRGBA{R:255, A:255}) // local nested definition wins
	assertPaint(2, 5, color.NRGBA{G:255, A:255}) // sibling sees outer definition
}

// L997: unresolved and wrong-type paint-server references in nested SVGs
// fail closed to transparency or their explicit SVG2 fallback, without
// poisoning a later sibling that resolves a valid outer-document server.
func TestForeignObjectNestedSVGInvalidPaintReferencesDoNotPoisonSibling(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
		<defs>
			<rect id="not-a-gradient" width="2" height="2" fill="#ff00ff"/>
			<linearGradient id="outer-valid"><stop offset="0" stop-color="#00ff00"/><stop offset="1" stop-color="#00ff00"/></linearGradient>
		</defs>
		<foreignObject x="1" y="1" width="14" height="9">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:14px;height:9px">
				<svg width="8" height="2" viewBox="0 0 8 2">
					<rect width="8" height="2" fill="url(#missing-paint)"/>
				</svg>
				<svg width="8" height="2" viewBox="0 0 8 2">
					<rect width="8" height="2" fill="url(#not-a-gradient) #0000ff"/>
				</svg>
				<svg width="8" height="2" viewBox="0 0 8 2">
					<rect width="8" height="2" fill="url(#outer-valid)"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:18, Height:12})
	if err != nil { t.Fatalf("Render nested SVG invalid paint references: %v", err) }
	if got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA); got.A != 0 {
		t.Fatalf("missing paint server without fallback = %#v, want transparent", got)
	}
	if got := color.NRGBAModel.Convert(img.At(2, 4)).(color.NRGBA); got.B < 240 || got.R > 10 || got.G > 10 || got.A < 240 {
		t.Fatalf("wrong-type paint server fallback = %#v, want opaque blue", got)
	}
	if got := color.NRGBAModel.Convert(img.At(2, 6)).(color.NRGBA); got.G < 240 || got.R > 10 || got.B > 10 || got.A < 240 {
		t.Fatalf("valid outer paint server after failures = %#v, want opaque green", got)
	}
	if got := color.NRGBAModel.Convert(img.At(16, 6)).(color.NRGBA); got.A != 0 {
		t.Fatalf("nested SVG reference painted outside foreignObject = %#v", got)
	}
}

// L998: unresolved and wrong-type use references paint nothing, while a
// subsequent valid use in the same nested SVG still renders its target.
func TestForeignObjectNestedSVGUseMissingAndWrongTypeReferences(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
		<defs>
			<linearGradient id="not-graphics"><stop offset="0" stop-color="#ff00ff"/></linearGradient>
			<g id="valid-shape"><rect width="3" height="3" fill="#00ff00"/></g>
		</defs>
		<foreignObject x="1" y="1" width="14" height="9">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:14px;height:9px">
				<svg width="12" height="4" viewBox="0 0 12 4">
					<use href="#missing-use" x="0"/>
					<use href="#not-graphics" x="4"/>
					<use href="#valid-shape" x="8"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:18, Height:12})
	if err != nil { t.Fatalf("Render nested SVG missing/wrong-type use references: %v", err) }
	for _, point := range [][2]int{{2,2},{6,2}} {
		if got:=color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA);got.A!=0 {
			t.Fatalf("invalid use reference painted pixel %v = %#v, want transparent",point,got)
		}
	}
	if got:=color.NRGBAModel.Convert(img.At(10,2)).(color.NRGBA);got.G<240||got.R>10||got.B>10||got.A<240 {
		t.Fatalf("valid sibling use pixel = %#v, want opaque green",got)
	}
}

// L998: missing and wrong-type clip-path URLs behave as an absent clip
// resource; they must not corrupt the following valid clipPath scope.
func TestForeignObjectNestedSVGClipPathMissingAndWrongTypeReferences(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
		<defs>
			<linearGradient id="not-a-clip"><stop offset="0" stop-color="#ff00ff"/></linearGradient>
			<clipPath id="valid-clip" clipPathUnits="userSpaceOnUse"><rect x="0" y="0" width="2" height="4"/></clipPath>
		</defs>
		<foreignObject x="1" y="1" width="14" height="9">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:14px;height:9px">
				<svg width="12" height="4" viewBox="0 0 12 4">
					<rect width="3" height="4" fill="#ff0000" clip-path="url(#missing-clip)"/>
					<rect x="4" width="3" height="4" fill="#0000ff" clip-path="url(#not-a-clip)"/>
					<rect x="8" width="3" height="4" fill="#00ff00" clip-path="url(#valid-clip)"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:18, Height:12})
	if err != nil { t.Fatalf("Render nested SVG missing/wrong-type clipPath references: %v", err) }
	assert := func(x,y int,want color.NRGBA) {
		t.Helper(); got:=color.NRGBAModel.Convert(img.At(x,y)).(color.NRGBA)
		if got.R!=want.R||got.G!=want.G||got.B!=want.B||got.A<240 { t.Fatalf("pixel (%d,%d) = %#v, want opaque %#v",x,y,got,want) }
	}
	assert(2,2,color.NRGBA{R:255,A:255})
	assert(6,2,color.NRGBA{B:255,A:255})
	assert(10,2,color.NRGBA{G:255,A:255})
	if got:=color.NRGBAModel.Convert(img.At(12,2)).(color.NRGBA);got.A!=0 { t.Fatalf("valid clip leaked outside its geometry: %#v",got) }
}

// L999: a cyclic use graph in one nested SVG must terminate without poisoning
// a later sibling nested SVG that resolves a valid target from the outer tree.
func TestForeignObjectNestedSVGUseCycleDoesNotPoisonSibling(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<defs>
			<g id="cycle-a"><use href="#cycle-b"/></g>
			<g id="cycle-b"><use href="#cycle-a"/></g>
			<g id="outer-valid"><rect width="4" height="4" fill="#00ff00"/></g>
		</defs>
		<foreignObject x="1" y="1" width="8" height="6">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:8px;height:6px">
				<svg width="6" height="4" viewBox="0 0 6 4"><use href="#cycle-a"/></svg>
			</div>
		</foreignObject>
		<foreignObject x="11" y="1" width="8" height="6">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:8px;height:6px">
				<svg width="6" height="4" viewBox="0 0 6 4"><use href="#outer-valid"/></svg>
			</div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:20, Height:12})
	if err != nil { t.Fatalf("Render nested SVG cycle followed by valid sibling: %v", err) }
	for y:=1;y<5;y++ { for x:=1;x<7;x++ {
		if got:=color.NRGBAModel.Convert(img.At(x,y)).(color.NRGBA);got.A!=0 {
			t.Fatalf("cyclic nested use painted pixel (%d,%d) = %#v, want transparent",x,y,got)
		}
	} }
	got:=color.NRGBAModel.Convert(img.At(12,2)).(color.NRGBA)
	if got.G<240||got.R>10||got.B>10||got.A<240 {
		t.Fatalf("valid sibling after cyclic use = %#v, want opaque green",got)
	}
}

// L1000: percentage nested-SVG viewport dimensions and origin resolve against
// the XHTML containing viewport, then map the viewBox exactly once.
func TestForeignObjectNestedSVGPercentageViewportUsesContainingBlock(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="14">
		<foreignObject x="2" y="2" width="12" height="8">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:12px;height:8px">
				<svg x="25%" y="25%" width="50%" height="50%" viewBox="10 20 6 4" preserveAspectRatio="none">
					<rect x="10" y="20" width="6" height="4" fill="#ff0000"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:20, Height:14})
	if err != nil { t.Fatalf("Render percentage nested SVG viewport: %v", err) }
	inside := color.NRGBAModel.Convert(img.At(5,4)).(color.NRGBA)
	if inside.R<240||inside.G>10||inside.B>10||inside.A<240 {
		t.Fatalf("percentage viewport interior = %#v, want opaque red",inside)
	}
	before := color.NRGBAModel.Convert(img.At(4,4)).(color.NRGBA)
	if before.A!=0 { t.Fatalf("percentage nested SVG painted before its resolved x origin: %#v",before) }
	outside := color.NRGBAModel.Convert(img.At(11,4)).(color.NRGBA)
	if outside.A!=0 { t.Fatalf("percentage nested SVG escaped its 6px viewport: %#v",outside) }
}

// L1000: zero-sized nested SVG viewports are non-rendering and cannot leak
// staged pixels into the following valid nested-SVG sibling.
func TestForeignObjectNestedSVGZeroViewportDoesNotPoisonSibling(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<foreignObject x="1" y="1" width="16" height="8">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:16px;height:8px">
				<svg width="0" height="4" viewBox="0 0 4 4"><rect width="4" height="4" fill="#ff0000"/></svg>
				<svg width="4" height="4" viewBox="0 0 4 4"><rect width="4" height="4" fill="#00ff00"/></svg>
			</div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:20, Height:12})
	if err != nil { t.Fatalf("Render zero-sized nested SVG followed by valid sibling: %v",err) }
	if got:=color.NRGBAModel.Convert(img.At(2,2)).(color.NRGBA);got.A!=0 {
		t.Fatalf("zero-width nested SVG painted pixels: %#v",got)
	}
	if got:=color.NRGBAModel.Convert(img.At(3,2)).(color.NRGBA);got.G<240||got.R>10||got.B>10||got.A<240 {
		t.Fatalf("valid nested SVG after zero viewport = %#v, want opaque green",got)
	}
}

// L1001: negative nested SVG viewport dimensions compute to auto (100% of
// the XHTML containing block), while the nested viewport still clips exactly
// at the containing block's four edges.
func TestForeignObjectNestedSVGNegativeViewportDimensionsUseAutoSize(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="12">
		<foreignObject x="3" y="2" width="8" height="6">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:8px;height:6px">
				<svg width="-1" height="-2" viewBox="0 0 8 6" preserveAspectRatio="none">
					<rect x="-2" y="-2" width="12" height="10" fill="#ff0000"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:14, Height:12})
	if err != nil { t.Fatalf("Render negative nested SVG viewport dimensions: %v",err) }
	for _, point := range [][2]int{{3,2},{10,2},{3,7},{10,7}} {
		got:=color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA)
		if got.R<240||got.G>10||got.B>10||got.A<240 {
			t.Errorf("auto-sized nested SVG edge pixel %v = %#v, want opaque red",point,got)
		}
	}
	for _, point := range [][2]int{{2,4},{11,4},{6,1},{6,8}} {
		got:=color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA)
		if got.A!=0 { t.Errorf("negative-sized nested SVG escaped containing block at %v: %#v",point,got) }
	}
}

// L1002: physical CSS/SVG units on a nested SVG inside foreignObject resolve
// to CSS pixels before flow offsets are composed. Fractional x positioning
// exercises raster coverage at the viewport's left edge; all four edges clip.
func TestForeignObjectNestedSVGPhysicalUnitViewportLengths(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="110" height="100">
		<foreignObject x="4" y="4" width="100" height="80">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:100px;height:80px">
				<svg x="0.255in" y="6.35mm" width="1.905cm" height="36pt"
					viewBox="0 0 72 48" preserveAspectRatio="none">
					<rect x="-10" y="-10" width="100" height="100" fill="#ff0000"/>
				</svg>
			</div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width:110, Height:100})
	if err != nil { t.Fatalf("Render physical-unit nested SVG viewport: %v",err) }
	for _, point := range [][2]int{{29,29},{99,29},{29,75},{99,75}} {
		got:=color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA)
		if got.R<240||got.G>10||got.B>10||got.A<240 {
			t.Errorf("physical-unit nested viewport interior edge %v = %#v, want opaque red",point,got)
		}
	}
	for _, point := range [][2]int{{28,29},{100,29},{29,27},{29,76},{3,40},{104,40}} {
		got:=color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA)
		if got.A!=0 { t.Errorf("physical-unit nested viewport outside edge %v = %#v, want transparent",point,got) }
	}
}

// L1003: malformed, unsupported, and non-finite nested viewport lengths use
// the established axis-specific fallback (zero for x/y, containing size for
// width/height). Compare public foreignObject rendering with explicit values.
func TestForeignObjectNestedSVGInvalidViewportLengthsUseFallbacks(t *testing.T) {
	cases := []struct {
		name, x, y, width, height, style string
	}{
		{name:"unsupported units", x:"1vw", y:"2vh", width:"10vw", height:"5vh"},
		{name:"malformed suffixes", x:"12p x", y:"3pixels", width:"8p x", height:"4pixels"},
		{name:"non-finite values", x:"NaNpx", y:"Infpx", width:"1e999px", height:"-Infpx"},
		{name:"computed invalid custom properties", x:"var(--bad-x)", y:"var(--bad-y)", width:"var(--bad-width)", height:"var(--bad-height)", style:"--bad-x:calc(2px);--bad-y:10px 20px;--bad-width:calc(2px);--bad-height:10px 20px;"},
	}
	for _, tc := range cases {
		t.Run(tc.name,func(t *testing.T) {
			invalid := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="14">
				<foreignObject x="2" y="2" width="12" height="8">
					<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:12px;height:8px">
						<svg x="`+tc.x+`" y="`+tc.y+`" width="`+tc.width+`" height="`+tc.height+`" style="`+tc.style+`" viewBox="0 0 12 8" preserveAspectRatio="none">
							<rect width="12" height="8" fill="#ff0000"/>
						</svg>
					</div>
				</foreignObject>
			</svg>`)
			explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="14">
				<foreignObject x="2" y="2" width="12" height="8">
					<div xmlns="http://www.w3.org/1999/xhtml" style="display:block;width:12px;height:8px">
						<svg x="0" y="0" width="100%" height="100%" viewBox="0 0 12 8" preserveAspectRatio="none">
							<rect width="12" height="8" fill="#ff0000"/>
						</svg>
					</div>
				</foreignObject>
			</svg>`)
			got,err:=Render(invalid,Options{Width:20,Height:14})
			if err!=nil {t.Fatalf("Render invalid viewport lengths: %v",err)}
			want,err:=Render(explicit,Options{Width:20,Height:14})
			if err!=nil {t.Fatalf("Render explicit fallback viewport: %v",err)}
			if !bytes.Equal(got.Pix,want.Pix) {
				t.Fatal("invalid nested viewport lengths did not match explicit zero-origin, auto-sized viewport")
			}
		})
	}
}


// L1004: nested SVG viewport dimensions honor CSS min/max geometry constraints.
func TestForeignObjectNestedSVGViewportMinMaxConstraints(t *testing.T) {
	cases := []struct {
		name, width, height, style, wantWidth, wantHeight string
	}{
		{name: "percentage constraints", width: "50%", height: "50%",
			style: "min-width:75%;max-width:80%;min-height:50%;max-height:60%",
			wantWidth: "9px", wantHeight: "4px"},
		{name: "physical units and max below min", width: "2px", height: "2px",
			style: "min-width:0.125in;max-width:8px;min-height:6pt;max-height:4pt",
			wantWidth: "12px", wantHeight: "8px"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\">" +
				"<foreignObject x=\"2\" y=\"2\" width=\"12\" height=\"8\">" +
				"<div xmlns=\"http://www.w3.org/1999/xhtml\" style=\"display:block;width:12px;height:8px\">" +
				"<svg x=\"25%\" y=\"25%\" width=\"" + tc.width + "\" height=\"" + tc.height +
				"\" style=\"" + tc.style + "\" viewBox=\"0 0 12 8\" preserveAspectRatio=\"none\">" +
				"<rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/>" +
				"</svg></div></foreignObject></svg>")
			want := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\">" +
				"<foreignObject x=\"2\" y=\"2\" width=\"12\" height=\"8\">" +
				"<div xmlns=\"http://www.w3.org/1999/xhtml\" style=\"display:block;width:12px;height:8px\">" +
				"<svg x=\"3px\" y=\"2px\" width=\"" + tc.wantWidth + "\" height=\"" + tc.wantHeight +
				"\" viewBox=\"0 0 12 8\" preserveAspectRatio=\"none\">" +
				"<rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/>" +
				"</svg></div></foreignObject></svg>")
			gotImage, err := Render(src, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render constrained nested SVG: %v", err) }
			wantImage, err := Render(want, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render explicit constrained viewport: %v", err) }
			if !bytes.Equal(gotImage.Pix, wantImage.Pix) {
				t.Fatal("nested SVG min/max constraints differ from explicit used viewport dimensions")
			}
		})
	}
}

// L1005: use-instantiated SVG and symbol viewports apply their own min/max constraints.
func TestUseInstanceViewportMinMaxConstraints(t *testing.T) {
	cases := []struct { name, target string }{
		{name: "symbol", target: "<symbol id=\"target\" viewBox=\"0 0 12 8\" style=\"min-width:50%;max-width:75%;min-height:50%;max-height:60%\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></symbol>"},
		{name: "referenced svg", target: "<svg id=\"target\" width=\"6\" height=\"4\" viewBox=\"0 0 12 8\" style=\"min-width:50%;max-width:75%;min-height:50%;max-height:60%\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			useSource := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><defs>" + tc.target + "</defs><use href=\"#target\" x=\"3\" y=\"2\" width=\"6\" height=\"4\"/></svg>")
			explicitSource := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"10\" height=\"7\" viewBox=\"0 0 12 8\" preserveAspectRatio=\"xMidYMid meet\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
			got, err := Render(useSource, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render use viewport: %v", err) }
			want, err := Render(explicitSource, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render explicit constrained viewport: %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("use-instantiated viewport min/max constraints differ from explicit constrained SVG viewport") }
		})
	}
}

// L1006: CSS cascade and computed-value handling on use-instantiated viewport roots.
func TestUseInstanceViewportMinMaxCascadeAndVariables(t *testing.T) {
	cases := []struct { name, style, stylesheet, wantWidth, wantHeight string }{
		{name: "stylesheet constraints", stylesheet: "#target { min-width: 12px; min-height: 7px }", wantWidth: "12", wantHeight: "7"},
		{name: "inline overrides stylesheet", style: "min-width:12px;min-height:7px", stylesheet: "#target { min-width: 10px; min-height: 6px }", wantWidth: "12", wantHeight: "7"},
		{name: "custom property", style: "--viewport-min:12px;--viewport-min-height:7px;min-width:var(--viewport-min);min-height:var(--viewport-min-height)", wantWidth: "12", wantHeight: "7"},
		{name: "cyclic custom property falls back to auto constraints", style: "--viewport-min:var(--viewport-min);min-width:var(--viewport-min)", wantWidth: "6", wantHeight: "4"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			styleElement := ""
			if tc.stylesheet != "" { styleElement = "<style>" + tc.stylesheet + "</style>" }
			target := "<svg id=\"target\" width=\"6\" height=\"4\" viewBox=\"0 0 12 8\" style=\"" + tc.style + "\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg>"
			source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\">" + styleElement + "<defs>" + target + "</defs><use href=\"#target\" x=\"3\" y=\"2\" width=\"6\" height=\"4\"/></svg>")
			expected := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"" + tc.wantWidth + "\" height=\"" + tc.wantHeight + "\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
			got, err := Render(source, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render use instance with cascade: %v", err) }
			want, err := Render(expected, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render explicit used viewport: %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("use-instantiated viewport did not use the expected CSS cascade/computed min constraints") }
		})
	}
}

// L1007: min-width/min-height are CSS properties, not SVG presentation attributes.
func TestNestedSVGMinMaxXMLAttributesAreNotPresentationHints(t *testing.T) {
	source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"6\" height=\"4\" min-width=\"12\" min-height=\"7\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
	expected := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"6\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
	got, err := Render(source, Options{Width: 20, Height: 14})
	if err != nil { t.Fatalf("Render nested SVG with non-presentation min/max attributes: %v", err) }
	want, err := Render(expected, Options{Width: 20, Height: 14})
	if err != nil { t.Fatalf("Render nested SVG without min/max attributes: %v", err) }
	if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("min-width/min-height XML attributes were incorrectly applied as SVG presentation hints") }
}

 
// L1008: important declarations and axis-specific percentage constraint bases.
func TestUseInstanceViewportImportantMinMaxCascade(t *testing.T) {
	cases := []struct { name, style, stylesheet, wantWidth, wantHeight string }{
		{name: "stylesheet important beats inline normal", style: "min-width:8px;min-height:5px", stylesheet: "#target { min-width:12px !important; min-height:7px !important }", wantWidth: "12", wantHeight: "7"},
		{name: "inline important beats stylesheet important", style: "min-width:12px !important;min-height:7px !important", stylesheet: "#target { min-width:8px !important; min-height:5px !important }", wantWidth: "12", wantHeight: "7"},
		{name: "percentage constraints use each containing axis", style: "min-width:50%;min-height:50%", wantWidth: "10", wantHeight: "7"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			styleElement := ""
			if tc.stylesheet != "" { styleElement = "<style>" + tc.stylesheet + "</style>" }
			target := "<svg id=\"target\" width=\"6\" height=\"4\" viewBox=\"0 0 12 8\" style=\"" + tc.style + "\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg>"
			source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\">" + styleElement + "<defs>" + target + "</defs><use href=\"#target\" x=\"3\" y=\"2\" width=\"6\" height=\"4\"/></svg>")
			expected := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"" + tc.wantWidth + "\" height=\"" + tc.wantHeight + "\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
			got, err := Render(source, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render use viewport with important declarations: %v", err) }
			want, err := Render(expected, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render explicit viewport: %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("use viewport min constraints differ from expected important cascade or axis-specific percentage result") }
		})
	}
}

 
// L1009: named cascade-layer order reverses for important declarations.
func TestUseInstanceViewportCascadeLayerOrdering(t *testing.T) {
	cases := []struct { name, stylesheet, wantWidth string }{
		{name: "later layer wins normal declarations", stylesheet: "@layer early, late; @layer early { #target { min-width:8px } } @layer late { #target { min-width:12px } }", wantWidth: "12"},
		{name: "earlier layer wins important declarations", stylesheet: "@layer early, late; @layer early { #target { min-width:12px !important } } @layer late { #target { min-width:8px !important } }", wantWidth: "12"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := "<svg id=\"target\" width=\"6\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg>"
			source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><style>" + tc.stylesheet + "</style><defs>" + target + "</defs><use href=\"#target\" x=\"3\" y=\"2\" width=\"6\" height=\"4\"/></svg>")
			expected := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"" + tc.wantWidth + "\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
			got, err := Render(source, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render layered use viewport: %v", err) }
			want, err := Render(expected, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render explicit layered viewport: %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("cascade layer ordering produced an unexpected use viewport min-width") }
		})
	}
}


// L1010: selector specificity, source order, and max-size constraints on use roots.
func TestUseInstanceViewportSpecificitySourceOrderAndMaxConstraints(t *testing.T) {
	cases := []struct { name, stylesheet string; useWidth, useHeight, wantWidth, wantHeight string }{
		{name: "higher specificity wins despite earlier source order", stylesheet: "svg#target { min-width:12px } #target { min-width:8px }", useWidth: "6", useHeight: "4", wantWidth: "12", wantHeight: "4"},
		{name: "later equal-specificity rule wins", stylesheet: "#target { min-width:8px } #target { min-width:12px }", useWidth: "6", useHeight: "4", wantWidth: "12", wantHeight: "4"},
		{name: "percentage maximums resolve per axis", stylesheet: "#target { max-width:50%; max-height:50% }", useWidth: "16", useHeight: "10", wantWidth: "10", wantHeight: "7"},
		{name: "minimum takes precedence when maximum is smaller", stylesheet: "#target { min-width:12px; max-width:8px; min-height:9px; max-height:6px }", useWidth: "6", useHeight: "4", wantWidth: "12", wantHeight: "9"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := "<svg id=\"target\" width=\"6\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg>"
			source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><style>" + tc.stylesheet + "</style><defs>" + target + "</defs><use href=\"#target\" x=\"3\" y=\"2\" width=\"" + tc.useWidth + "\" height=\"" + tc.useHeight + "\"/></svg>")
			expected := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"" + tc.wantWidth + "\" height=\"" + tc.wantHeight + "\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
			got, err := Render(source, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render use viewport with selector/max constraints: %v", err) }
			want, err := Render(expected, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render explicit constrained viewport: %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("use viewport differs from expected selector cascade or max-size constraint result") }
		})
	}
}


// L1011: CSS-wide keywords restore the expected lower-priority constraint state.
func TestUseInstanceViewportCSSWideConstraintKeywords(t *testing.T) {
	cases := []struct { name, stylesheet string; style, wantWidth string }{
		{name: "initial removes minimum constraint", stylesheet: "#target { min-width:12px }", style: "min-width:initial", wantWidth: "6"},
		{name: "unset removes non-inherited minimum constraint", stylesheet: "#target { min-width:12px }", style: "min-width:unset", wantWidth: "6"},
		{name: "revert-layer exposes earlier layer", stylesheet: "@layer base, override; @layer base { #target { min-width:12px } } @layer override { #target { min-width:revert-layer } }", wantWidth: "12"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := "<svg id=\"target\" width=\"6\" height=\"4\" viewBox=\"0 0 12 8\" style=\"" + tc.style + "\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg>"
			source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><style>" + tc.stylesheet + "</style><defs>" + target + "</defs><use href=\"#target\" x=\"3\" y=\"2\" width=\"6\" height=\"4\"/></svg>")
			expected := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"" + tc.wantWidth + "\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
			got, err := Render(source, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render use viewport with CSS-wide keyword: %v", err) }
			want, err := Render(expected, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render explicit CSS-wide viewport: %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("CSS-wide keyword produced an unexpected use viewport minimum") }
		})
	}
}


// L1012: selector-list specificity and stable nested/repeated layer registration.
func TestUseInstanceViewportSelectorListAndNestedLayerOrdering(t *testing.T) {
	cases := []struct { name, styles, wantWidth string }{
		{name: "selector list retains the matching selector specificity", styles: "<style>svg#target, #target { min-width:12px }</style><style>#target { min-width:8px }</style>", wantWidth: "12"},
		{name: "is pseudo uses maximum argument specificity", styles: "<style>:is(#target, svg) { min-width:12px }</style><style>svg { min-width:8px }</style>", wantWidth: "12"},
		{name: "nested later sublayer wins", styles: "<style>@layer framework { @layer base, override; @layer base { #target { min-width:8px } } @layer override { #target { min-width:12px } } }</style>", wantWidth: "12"},
		{name: "repeated layer declaration preserves first registration", styles: "<style>@layer early, late; @layer early { #target { min-width:12px } }</style><style>@layer late { #target { min-width:8px } } @layer early { #target { min-width:6px } }</style>", wantWidth: "8"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := "<svg id=\"target\" width=\"6\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg>"
			source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\">" + tc.styles + "<defs>" + target + "</defs><use href=\"#target\" x=\"3\" y=\"2\" width=\"6\" height=\"4\"/></svg>")
			expected := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"" + tc.wantWidth + "\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
			got, err := Render(source, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render use viewport with selector/layer rules: %v", err) }
			want, err := Render(expected, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render explicit selector/layer viewport: %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("selector-list specificity or nested/repeated layer ordering produced an unexpected use viewport") }
		})
	}
}

// L1012: inherit and revert semantics for viewport min-size constraints.
func TestUseInstanceViewportInheritAndRevertConstraintKeywords(t *testing.T) {
	cases := []struct { name, stylesheet, style, wantWidth string }{
		{name: "inherit uses parent computed minimum", stylesheet: "defs { min-width:12px }", style: "min-width:inherit", wantWidth: "12"},
		{name: "revert exposes no modeled lower-origin minimum", stylesheet: "#target { min-width:12px }", style: "min-width:revert", wantWidth: "6"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := "<svg id=\"target\" width=\"6\" height=\"4\" viewBox=\"0 0 12 8\" style=\"" + tc.style + "\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg>"
			source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><style>" + tc.stylesheet + "</style><defs>" + target + "</defs><use href=\"#target\" x=\"3\" y=\"2\" width=\"6\" height=\"4\"/></svg>")
			expected := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"" + tc.wantWidth + "\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
			got, err := Render(source, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render use viewport with inherit/revert: %v", err) }
			want, err := Render(expected, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render explicit inherit/revert viewport: %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("inherit/revert produced an unexpected use viewport minimum") }
		})
	}
}


// L1013: CSS math functions and invalid-at-computed-value constraints.
func TestUseInstanceViewportCSSMathAndInvalidComputedConstraint(t *testing.T) {
	cases := []struct { name, declaration, wantWidth string }{
		{name: "calc addition", declaration: "min-width:calc(6px + 6px)", wantWidth: "12"},
		{name: "min function", declaration: "min-width:min(12px, 14px)", wantWidth: "12"},
		{name: "max function", declaration: "min-width:max(10px, 12px)", wantWidth: "12"},
		{name: "clamp function", declaration: "min-width:clamp(10px, 12px, 14px)", wantWidth: "12"},
		{name: "missing variable invalid at computed value", declaration: "min-width:var(--missing-viewport-limit)", wantWidth: "6"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := "<svg id=\"target\" width=\"6\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg>"
			source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><style>#target { " + tc.declaration + " }</style><defs>" + target + "</defs><use href=\"#target\" x=\"3\" y=\"2\" width=\"6\" height=\"4\"/></svg>")
			expected := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"" + tc.wantWidth + "\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
			got, err := Render(source, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render use viewport with CSS math constraint: %v", err) }
			want, err := Render(expected, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render explicit CSS math viewport: %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("CSS math or invalid-at-computed-value constraint produced an unexpected viewport") }
		})
	}
}

// L1013: revert-layer on an unlayered author rule exposes the last named layer.
func TestUseInstanceViewportUnlayeredRevertLayer(t *testing.T) {
	target := "<svg id=\"target\" width=\"6\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg>"
	source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><style>@layer base { #target { min-width:12px } } #target { min-width:revert-layer }</style><defs>" + target + "</defs><use href=\"#target\" x=\"3\" y=\"2\" width=\"6\" height=\"4\"/></svg>")
	expected := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"12\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
	got, err := Render(source, Options{Width: 20, Height: 14})
	if err != nil { t.Fatalf("Render unlayered revert-layer use viewport: %v", err) }
	want, err := Render(expected, Options{Width: 20, Height: 14})
	if err != nil { t.Fatalf("Render explicit reverted viewport: %v", err) }
	if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("unlayered revert-layer did not expose the named-layer minimum") }
}


// L1014: mixed-unit math, custom-property fallback/cycles, and height-axis constraints.
func TestUseInstanceViewportMixedMathAndCustomPropertyFallback(t *testing.T) {
	cases := []struct { name, css, wantWidth string }{
		{name: "percentage plus absolute length", css: "min-width:calc(25% + 7px)", wantWidth: "12"},
		{name: "nested math functions", css: "min-width:max(8px, min(12px, 14px))", wantWidth: "12"},
		{name: "custom property fallback", css: "min-width:var(--missing, 12px)", wantWidth: "12"},
		{name: "cyclic custom properties become invalid", css: "--a:var(--b); --b:var(--a); min-width:var(--a)", wantWidth: "6"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := "<svg id=\"target\" width=\"6\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg>"
			source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><style>#target { " + tc.css + " }</style><defs>" + target + "</defs><use href=\"#target\" x=\"3\" y=\"2\" width=\"6\" height=\"4\"/></svg>")
			expected := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"" + tc.wantWidth + "\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
			got, err := Render(source, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render mixed math/custom-property use viewport: %v", err) }
			want, err := Render(expected, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render expected mixed math viewport: %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("mixed math or custom-property substitution produced an unexpected viewport") }
		})
	}
}

func TestUseInstanceViewportHeightAxisMathAndPercentageConstraints(t *testing.T) {
	cases := []struct { name, css, wantHeight string }{
		{name: "percentage min-height", css: "min-height:50%", wantHeight: "7"},
		{name: "percentage max-height", css: "max-height:50%", wantHeight: "7"},
		{name: "calc height constraint", css: "min-height:calc(25% + 3.5px)", wantHeight: "7"},
		{name: "height custom property fallback", css: "--limit:7px; min-height:var(--limit)", wantHeight: "7"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := "<svg id=\"target\" width=\"6\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg>"
			source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><style>#target { " + tc.css + " }</style><defs>" + target + "</defs><use href=\"#target\" x=\"3\" y=\"2\" width=\"6\" height=\"4\"/></svg>")
			expected := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"6\" height=\"" + tc.wantHeight + "\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
			got, err := Render(source, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render height-axis constrained use viewport: %v", err) }
			want, err := Render(expected, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render expected height-axis viewport: %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("height-axis constraint produced an unexpected use viewport") }
		})
	}
}


// L1015: inherited custom properties, invalid math, and non-negative sizing ranges.
func TestUseInstanceViewportInheritedCustomPropertyAndCycleFallback(t *testing.T) {
	cases := []struct { name, declarations, wantWidth string }{
		{name: "inherited custom property", declarations: "defs { --viewport-limit:12px } #target { min-width:var(--viewport-limit) }", wantWidth: "12"},
		{name: "cyclic variable uses fallback", declarations: "defs { --a:var(--b); --b:var(--a) } #target { min-width:var(--a, 12px) }", wantWidth: "12"},
		{name: "invalid math leaves constraint unset", declarations: "#target { min-width:calc(12px / 0) }", wantWidth: "6"},
		{name: "negative math sizing value clamps to zero", declarations: "#target { max-width:calc(5px - 10px) }", wantWidth: "0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := "<svg id=\"target\" width=\"6\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg>"
			source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><style>" + tc.declarations + "</style><defs>" + target + "</defs><use href=\"#target\" x=\"3\" y=\"2\" width=\"6\" height=\"4\"/></svg>")
			expected := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"14\"><svg x=\"3\" y=\"2\" width=\"" + tc.wantWidth + "\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg>")
			got, err := Render(source, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render inherited/invalid viewport constraint: %v", err) }
			want, err := Render(expected, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render expected inherited/invalid viewport: %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("inherited custom property or math range handling produced an unexpected viewport") }
		})
	}
}

func TestUseInstanceViewportNestedContainingViewportPercentages(t *testing.T) {
	target := "<svg id=\"target\" width=\"2\" height=\"2\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg>"
	source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"30\" height=\"20\"><svg x=\"4\" y=\"3\" width=\"12\" height=\"8\"><style>#target { min-width:50%; min-height:50% }</style><defs>" + target + "</defs><use href=\"#target\" width=\"2\" height=\"2\"/></svg></svg>")
	expected := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"30\" height=\"20\"><svg x=\"4\" y=\"3\" width=\"12\" height=\"8\"><svg width=\"6\" height=\"4\" viewBox=\"0 0 12 8\"><rect x=\"-2\" y=\"-2\" width=\"20\" height=\"14\" fill=\"#ff0000\"/></svg></svg></svg>")
	got, err := Render(source, Options{Width: 30, Height: 20})
	if err != nil { t.Fatalf("Render nested containing viewport constraints: %v", err) }
	want, err := Render(expected, Options{Width: 30, Height: 20})
	if err != nil { t.Fatalf("Render expected nested containing viewport: %v", err) }
	if !bytes.Equal(got.Pix, want.Pix) { t.Fatal("nested viewport percentages did not resolve against the local containing viewport") }
}


// L1016: SVG 2 does not define CSS geometry properties for <use>;
// stylesheet, inline, and custom-property declarations must not change
// the placement or sizing provided by XML geometry attributes.
func TestUseInstanceViewportIgnoresCSSGeometryCascade(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<style>#instance { x:4px; y:3px; width:8px; height:6px }</style>
		<defs><svg id="target" width="5" height="3" viewBox="0 0 5 3"><rect width="5" height="3" fill="#ff0000"/></svg></defs>
		<use id="instance" href="#target" style="--use-x:4px; x:var(--use-x); y:3px; width:8px; height:6px"/>
	</svg>`
	withoutCSS := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><svg id="target" width="5" height="3" viewBox="0 0 5 3"><rect width="5" height="3" fill="#ff0000"/></svg></defs>
		<use id="instance" href="#target"/>
	</svg>`
	got, err := Render([]byte(markup), Options{Width: 16, Height: 12})
	if err != nil { t.Fatalf("Render use with unsupported CSS geometry: %v", err) }
	want, err := Render([]byte(withoutCSS), Options{Width: 16, Height: 12})
	if err != nil { t.Fatalf("Render use without CSS geometry: %v", err) }
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("stylesheet/inline CSS geometry declarations unexpectedly affected <use>")
	}
	pixel := color.NRGBAModel.Convert(got.At(1, 1)).(color.NRGBA)
	if pixel.R < 240 || pixel.G > 10 || pixel.B > 10 || pixel.A < 240 {
		t.Fatalf("default-positioned use pixel = %#v, want opaque red at origin", pixel)
	}
}

// L1017: keep the SVG 2 geometry-property host matrix explicit for <use>.
func TestSVGGeometryCSSPropertyApplicabilityForUse(t *testing.T) {
	use := &svgNode{name: "use", namespaceURI: svgNamespaceURI}
	for _, property := range []string{"x", "y", "width", "height", "cx", "cy", "r", "rx", "ry"} {
		if svgGeometryCSSPropertyApplies(use, property) {
			t.Errorf("SVG geometry CSS property %q must not apply to <use>", property)
		}
	}
	foreignUse := &svgNode{name: "use", namespaceURI: "urn:example:extension"}
	for _, property := range []string{"x", "y", "width", "height"} {
		if svgGeometryCSSPropertyApplies(foreignUse, property) {
			t.Errorf("SVG geometry property %q must not apply to foreign-namespace <use>", property)
		}
	}
	group := &svgNode{name: "g", namespaceURI: svgNamespaceURI}
	for _, property := range []string{"x", "y", "width", "height"} {
		if svgGeometryCSSPropertyApplies(group, property) {
			t.Errorf("SVG geometry property %q must not apply to <g>", property)
		}
	}
}


// L1018: CSS-wide keywords and invalid-at-computed-value handling for <use>
// geometry share the common SVG geometry-property resolver.
func TestUseGeometryPropertyCSSDeclarationsAreIgnoredButXMLAttributesRemain(t *testing.T) {
	parent := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"style": "x:7px"}}
	cases := []struct {
		name, style, attrX, want string
	}{
		{name: "normal CSS declaration ignored", style: "x:9px", attrX: "13px", want: "13px"},
		{name: "important CSS declaration ignored", style: "x:21px !important", attrX: "13px", want: "13px"},
		{name: "inherit keyword ignored as CSS", style: "x:inherit", attrX: "13px", want: "13px"},
		{name: "var fallback ignored as CSS", style: "x:var(--missing, 9px)", attrX: "13px", want: "13px"},
		{name: "invalid variable ignored as CSS", style: "x:var(--missing)", attrX: "13px", want: "13px"},
		{name: "no CSS and no XML attribute", style: "x:9px", want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{"style": tc.style}
			if tc.attrX != "" { attrs["x"] = tc.attrX }
			use := &svgNode{name: "use", namespaceURI: svgNamespaceURI, parent: parent, attrs: attrs}
			if got := svgGeometryProperty(use, "x"); got != tc.want {
				t.Fatalf("svgGeometryProperty(<use>, x) = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUseUnsupportedCSSGeometryDoesNotOverrideXMLPosition(t *testing.T) {
	target := `<svg id="target" width="4" height="4" viewBox="0 0 4 4"><rect width="4" height="4" fill="#ff0000"/></svg>`
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>` + target +
		`</defs><use href="#target" x="6" style="x:var(--missing-x)"/></svg>`)
	expected := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8"><defs>` + target +
		`</defs><use href="#target" x="6"/></svg>`)
	got, err := Render(source, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render use with unsupported CSS geometry: %v", err) }
	want, err := Render(expected, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render use with XML geometry only: %v", err) }
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("unsupported CSS x declaration changed the use element's XML x position")
	}
	pixel := color.NRGBAModel.Convert(got.At(7, 1)).(color.NRGBA)
	if pixel.R < 240 || pixel.G > 10 || pixel.B > 10 || pixel.A < 240 {
		t.Fatalf("use XML position pixel = %#v, want opaque red at x=6", pixel)
	}
}

// L1019: CSS geometry declarations on <use> are ignored; its XML geometry
// attributes remain available and continue to control instance placement.
func TestUseGeometryPropertyCSSDeclarationsIgnored(t *testing.T) {
	target := `<svg id="target" width="4" height="2" viewBox="0 0 4 2"><rect width="4" height="2" fill="#ff0000"/></svg>`
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><defs>` + target +
		`</defs><use href="#target" style="x:50%;y:50%;width:50%;height:50%"/></svg>`)
	expected := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><defs>` + target +
		`</defs><use href="#target"/></svg>`)
	got, err := Render(source, Options{Width: 20, Height: 10})
	if err != nil { t.Fatalf("Render use with unsupported CSS geometry: %v", err) }
	want, err := Render(expected, Options{Width: 20, Height: 10})
	if err != nil { t.Fatalf("Render use without CSS geometry: %v", err) }
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("CSS x/y/width/height declarations unexpectedly affected <use>")
	}
	pixel := color.NRGBAModel.Convert(got.At(1, 1)).(color.NRGBA)
	if pixel.R < 240 || pixel.G > 10 || pixel.B > 10 || pixel.A < 240 {
		t.Fatalf("default-positioned use pixel = %#v, want opaque red at origin", pixel)
	}
}


// L1022: nested SVG CSS geometry percentages use the immediate parent viewport
// axes, and remain equivalent to presentation geometry under parent transforms.
func TestNestedSVGGeometryCSSPercentagesUseImmediateViewport(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="90">
		<style>
			.nested {
				x: 10%;
				y: 10%;
				width: 20%;
				height: 20%;
			}
		</style>
		<g transform="translate(4 3) rotate(11 50 35)">
			<svg x="20" y="15" width="60" height="40" viewBox="0 0 60 40">
				<svg class="nested" style="x:25%; y:25%; width:50%; height:50%"
					viewBox="0 0 30 20" preserveAspectRatio="none">
					<rect width="30" height="20" fill="#ff0000"/>
				</svg>
			</svg>
		</g>
	</svg>`
	const equivalent = `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="90">
		<g transform="translate(4 3) rotate(11 50 35)">
			<svg x="20" y="15" width="60" height="40" viewBox="0 0 60 40">
				<svg x="15" y="10" width="30" height="20"
					viewBox="0 0 30 20" preserveAspectRatio="none">
					<rect width="30" height="20" fill="#ff0000"/>
				</svg>
			</svg>
		</g>
	</svg>`

	got, err := Render([]byte(document), Options{Width: 120, Height: 90})
	if err != nil {
		t.Fatalf("Render(CSS nested SVG geometry): %v", err)
	}
	want, err := Render([]byte(equivalent), Options{Width: 120, Height: 90})
	if err != nil {
		t.Fatalf("Render(attribute nested SVG geometry): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("nested SVG CSS percentages differ from equivalent geometry attributes under a transformed parent")
	}

	redPixels := 0
	for y := 0; y < got.Bounds().Dy(); y++ {
		for x := 0; x < got.Bounds().Dx(); x++ {
			pixel := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
			if pixel.R > 240 && pixel.G < 10 && pixel.B < 10 && pixel.A > 240 {
				redPixels++
			}
		}
	}
	if redPixels == 0 {
		t.Fatal("nested SVG CSS geometry fixture painted no red pixels")
	}
}


// L1023: nested SVG geometry uses the shared computed-value rules, including
// CSS-wide keywords and invalid-at-computed-value custom property handling.
func TestNestedSVGGeometryComputedValueKeywordsAndInvalidVariables(t *testing.T) {
	parent := &svgNode{
		name: "svg", namespaceURI: svgNamespaceURI,
		attrs: map[string]string{"style": "x:7px"},
	}
	cases := []struct {
		name, value, attrX, want string
	}{
		{name: "inherit", value: "inherit", want: "7px"},
		{name: "initial", value: "initial", want: ""},
		{name: "unset", value: "unset", want: ""},
		{name: "revert", value: "revert", attrX: "13px", want: ""},
		{name: "revert-layer", value: "revert-layer", attrX: "13px", want: "13px"},
		{name: "valid custom property fallback", value: "var(--missing-x, 9px)", want: "9px"},
		{name: "invalid unresolved custom property", value: "var(--missing-x)", want: ""},
		{name: "cyclic custom property with fallback", value: "var(--loop-x, 11px)", want: "11px"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{"style": "x:" + tc.value}
			if tc.attrX != "" {
				attrs["x"] = tc.attrX
			}
			if tc.name == "cyclic custom property with fallback" {
				attrs["style"] += ";--loop-x:var(--loop-x)"
			}
			nested := &svgNode{
				name: "svg", namespaceURI: svgNamespaceURI,
				parent: parent, attrs: attrs,
			}
			if got := svgGeometryProperty(nested, "x"); got != tc.want {
				t.Fatalf("svgGeometryProperty(nested <svg>, x) = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNestedSVGInvalidComputedGeometryDoesNotFallBackToAttribute(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="60" height="20">
		<svg x="30" width="10" height="10" viewBox="0 0 10 10"
			style="x:var(--missing-nested-x)">
			<rect width="10" height="10" fill="#ff0000"/>
		</svg>
	</svg>`)
	expected := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="60" height="20">
		<svg width="10" height="10" viewBox="0 0 10 10">
			<rect width="10" height="10" fill="#ff0000"/>
		</svg>
	</svg>`)
	got, err := Render(source, Options{Width: 60, Height: 20})
	if err != nil {
		t.Fatalf("Render(invalid computed nested SVG geometry): %v", err)
	}
	want, err := Render(expected, Options{Width: 60, Height: 20})
	if err != nil {
		t.Fatalf("Render(initial nested SVG geometry): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("invalid-at-computed-value nested SVG x incorrectly fell back to its XML presentation attribute")
	}
	pixel := color.NRGBAModel.Convert(got.At(1, 1)).(color.NRGBA)
	if pixel.R < 240 || pixel.G > 10 || pixel.B > 10 || pixel.A < 240 {
		t.Fatalf("initial-value nested SVG pixel = %#v, want opaque red at the origin", pixel)
	}
}


// L1024: keep CSS geometry-property hosts distinct from SVG 2 XML
// presentation-attribute hosts, including the XML-only symbol sizing case.
func TestSVGGeometryCSSAndPresentationAttributeHostMatrices(t *testing.T) {
	cssHosts := map[string]map[string]bool{
		"svg":          {"x": true, "y": true, "width": true, "height": true},
		"rect":         {"x": true, "y": true, "width": true, "height": true, "rx": true, "ry": true},
		"circle":       {"cx": true, "cy": true, "r": true},
		"ellipse":      {"cx": true, "cy": true, "rx": true, "ry": true},
		"image":        {"x": true, "y": true, "width": true, "height": true},
		"foreignObject": {"x": true, "y": true, "width": true, "height": true},
		"use":          {"x": true, "y": true, "width": true, "height": true},
	}
	xmlHosts := map[string]map[string]bool{
		"svg":          {"x": true, "y": true, "width": true, "height": true},
		"rect":         {"x": true, "y": true, "width": true, "height": true, "rx": true, "ry": true},
		"circle":       {"cx": true, "cy": true, "r": true},
		"ellipse":      {"cx": true, "cy": true},
		"image":        {"x": true, "y": true, "width": true, "height": true},
		"foreignObject": {"x": true, "y": true, "width": true, "height": true},
		"use":          {"x": true, "y": true, "width": true, "height": true},
		"symbol":       {"x": true, "y": true, "width": true, "height": true},
	}
	properties := []string{"cx", "cy", "r", "rx", "ry", "x", "y", "width", "height"}
	hosts := []string{"svg", "rect", "circle", "ellipse", "image", "foreignObject", "use", "symbol", "g", "path", "text"}
	for _, host := range hosts {
		t.Run(host, func(t *testing.T) {
			node := &svgNode{name: host, namespaceURI: svgNamespaceURI}
			for _, property := range properties {
				wantCSS := cssHosts[host][property]
				if got := svgGeometryCSSPropertyApplies(node, property); got != wantCSS {
					t.Errorf("CSS geometry host %s property %s = %v, want %v", host, property, got, wantCSS)
				}
				wantXML := xmlHosts[host][property]
				if got := svgPresentationAttributeApplies(node, property); got != wantXML {
					t.Errorf("XML presentation host %s property %s = %v, want %v", host, property, got, wantXML)
				}
			}
		})
	}

	foreign := &svgNode{name: "svg", namespaceURI: "urn:example:extension"}
	for _, property := range properties {
		if svgGeometryCSSPropertyApplies(foreign, property) {
			t.Errorf("CSS geometry property %s unexpectedly applies to a foreign-namespace svg", property)
		}
		if svgPresentationAttributeApplies(foreign, property) {
			t.Errorf("XML geometry presentation attribute %s unexpectedly applies to a foreign-namespace svg", property)
		}
	}
}


// L1025: SVG 2 rx/ry CSS geometry properties resolve percentages on their
// respective viewport axes and preserve the auto-copy rule for rounded rects.
func TestSVGGeometryCSSCornerRadiiPercentagesAndAuto(t *testing.T) {
	cssDocument := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40">
		<style>
			.rounded-rect { rx:25%; ry:25%; }
			.rounded-ellipse { rx:25%; ry:25%; }
			.auto-rect { rx:auto; ry:10px; }
		</style>
		<rect class="rounded-rect" x="2" y="2" width="70" height="35" fill="#ff0000"/>
		<ellipse class="rounded-ellipse" cx="40" cy="20" fill="#0000ff"/>
		<rect class="auto-rect" x="5" y="2" width="70" height="35" fill="#00aa00"/>
	</svg>`)
	attributeDocument := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40">
		<rect x="2" y="2" width="70" height="35" rx="20" ry="10" fill="#ff0000"/>
		<ellipse cx="40" cy="20" rx="20" ry="10" fill="#0000ff"/>
		<rect x="5" y="2" width="70" height="35" rx="10" ry="10" fill="#00aa00"/>
	</svg>`)
	got, err := Render(cssDocument, Options{Width: 80, Height: 40})
	if err != nil {
		t.Fatalf("Render(CSS rx/ry geometry): %v", err)
	}
	want, err := Render(attributeDocument, Options{Width: 80, Height: 40})
	if err != nil {
		t.Fatalf("Render(attribute rx/ry geometry): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("CSS rx/ry geometry differs from equivalent SVG geometry attributes")
	}
	if got.RGBAAt(10, 10).A == 0 || got.RGBAAt(40, 20).A == 0 {
		t.Fatal("CSS corner-radius fixture did not paint expected rect and ellipse interiors")
	}
}


// L1026: SVG 2 treats negative rx/ry as the property's initial auto value.
// Verify the used-value mapping through the actual renderer, not only helpers.
func TestSVGNegativeCornerRadiiRenderAsInitialAuto(t *testing.T) {
	cases := []struct {
		name, css, equivalent string
	}{
		{
			name: "negative rx resolves from ry",
			css: `<rect x="5" y="5" width="50" height="30" style="rx:-4px;ry:9px" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" style="rx:auto;ry:9px" fill="#ff0000"/>`,
		},
		{
			name: "negative ry resolves from rx",
			css: `<rect x="5" y="5" width="50" height="30" style="rx:12px;ry:-4px" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" style="rx:12px;ry:auto" fill="#ff0000"/>`,
		},
		{
			name: "both negative radii resolve to square corners",
			css: `<rect x="5" y="5" width="50" height="30" style="rx:-4px;ry:-8px" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" style="rx:auto;ry:auto" fill="#ff0000"/>`,
		},
		{
			name: "negative ellipse rx resolves from ry",
			css: `<ellipse cx="35" cy="20" style="rx:-4px;ry:9px" fill="#0000ff"/>`,
			equivalent: `<ellipse cx="35" cy="20" style="rx:auto;ry:9px" fill="#0000ff"/>`,
		},
		{
			name: "negative ellipse ry resolves from rx",
			css: `<ellipse cx="35" cy="20" style="rx:12px;ry:-4px" fill="#0000ff"/>`,
			equivalent: `<ellipse cx="35" cy="20" style="rx:12px;ry:auto" fill="#0000ff"/>`,
		},
		{
			name: "both negative ellipse radii disable painting",
			css: `<ellipse cx="35" cy="20" style="rx:-4px;ry:-8px" fill="#0000ff"/>`,
			equivalent: `<ellipse cx="35" cy="20" style="rx:auto;ry:auto" fill="#0000ff"/>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrap := func(shape string) []byte {
				return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="70" height="40">` + shape + `</svg>`)
			}
			got, err := Render(wrap(tc.css), Options{Width: 70, Height: 40})
			if err != nil {
				t.Fatalf("Render(negative radii): %v", err)
			}
			want, err := Render(wrap(tc.equivalent), Options{Width: 70, Height: 40})
			if err != nil {
				t.Fatalf("Render(initial auto radii): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("negative SVG corner radius did not render like the initial auto value")
			}
		})
	}
}


// L1027: negative CSS radius declarations are invalid at declaration time.
// They must be discarded before cascade resolution, preserving a valid
// stylesheet declaration or XML presentation hint from a lower priority.
func TestSVGNegativeCSSCornerRadiiAreIgnoredByCascade(t *testing.T) {
	cases := []struct {
		name, source, equivalent string
	}{
		{
			name: "negative inline rx falls back to presentation attribute",
			source: `<rect x="5" y="5" width="50" height="30" rx="12" ry="6" style="rx:-4px" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" rx="12" ry="6" fill="#ff0000"/>`,
		},
		{
			name: "negative stylesheet ry falls back to presentation attribute",
			source: `<style>.shape { ry:-4px }</style><rect class="shape" x="5" y="5" width="50" height="30" rx="12" ry="6" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" rx="12" ry="6" fill="#ff0000"/>`,
		},
		{
			name: "invalid inline rx permits valid stylesheet declaration",
			source: `<style>.shape { rx:3px }</style><rect class="shape" x="5" y="5" width="50" height="30" rx="12" ry="6" style="rx:-4px" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" rx="3px" ry="6" fill="#ff0000"/>`,
		},
		{
			name: "invalid important inline rx permits important stylesheet declaration",
			source: `<style>.shape { rx:3px !important }</style><rect class="shape" x="5" y="5" width="50" height="30" rx="12" ry="6" style="rx:-4px !important" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" rx="3px" ry="6" fill="#ff0000"/>`,
		},
		{
			name: "negative important stylesheet rx does not mask presentation attribute",
			source: `<style>.shape { rx:-4px !important }</style><rect class="shape" x="5" y="5" width="50" height="30" rx="12" ry="6" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" rx="12" ry="6" fill="#ff0000"/>`,
		},
		{
			name: "negative ellipse rx falls back to presentation attribute",
			source: `<ellipse cx="35" cy="20" rx="12" ry="6" style="rx:-4px" fill="#0000ff"/>`,
			equivalent: `<ellipse cx="35" cy="20" rx="12" ry="6" fill="#0000ff"/>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrap := func(content string) []byte {
				return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="70" height="40">` + content + `</svg>`)
			}
			got, err := Render(wrap(tc.source), Options{Width: 70, Height: 40})
			if err != nil {
				t.Fatalf("Render(negative CSS radius): %v", err)
			}
			want, err := Render(wrap(tc.equivalent), Options{Width: 70, Height: 40})
			if err != nil {
				t.Fatalf("Render(cascade fallback reference): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("negative CSS radius was not discarded before resolving the cascade")
			}
		})
	}
}


// L1028: computed-value substitution and CSS math must be resolved before
// applying rx/ry's negative-value invalidation and auto used-value rules.
func TestSVGComputedNegativeAndMathCornerRadii(t *testing.T) {
	cases := []struct {
		name, source, equivalent string
	}{
		{
			name: "negative calc rx becomes initial auto",
			source: `<rect x="5" y="5" width="50" height="30" rx="12px" ry="6px" style="rx:calc(-4px);ry:6px" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" rx="6px" ry="6px" fill="#ff0000"/>`,
		},
		{
			name: "negative custom property rx becomes initial auto",
			source: `<rect x="5" y="5" width="50" height="30" rx="12px" ry="6px" style="--negative-radius:-4px;rx:var(--negative-radius);ry:6px" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" rx="6px" ry="6px" fill="#ff0000"/>`,
		},
		{
			name: "nested custom property fallback negative rx becomes auto",
			source: `<rect x="5" y="5" width="50" height="30" rx="12px" ry="6px" style="--outer-radius:var(--missing-radius, -4px);rx:var(--outer-radius);ry:6px" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" rx="6px" ry="6px" fill="#ff0000"/>`,
		},
		{
			name: "positive calc rx is resolved",
			source: `<rect x="5" y="5" width="50" height="30" style="rx:calc(2px + 3px);ry:7px" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" rx="5px" ry="7px" fill="#ff0000"/>`,
		},
		{
			name: "positive min rx is resolved",
			source: `<rect x="5" y="5" width="50" height="30" style="rx:min(8px, 3px);ry:7px" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" rx="3px" ry="7px" fill="#ff0000"/>`,
		},
		{
			name: "positive max rx is resolved",
			source: `<rect x="5" y="5" width="50" height="30" style="rx:max(2px, 4px);ry:7px" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" rx="4px" ry="7px" fill="#ff0000"/>`,
		},
		{
			name: "positive clamp rx is resolved",
			source: `<rect x="5" y="5" width="50" height="30" style="rx:clamp(1px, 3px, 5px);ry:7px" fill="#ff0000"/>`,
			equivalent: `<rect x="5" y="5" width="50" height="30" rx="3px" ry="7px" fill="#ff0000"/>`,
		},
		{
			name: "negative calc ellipse ry becomes initial auto",
			source: `<ellipse cx="35" cy="20" style="rx:9px;ry:calc(-4px)" fill="#0000ff"/>`,
			equivalent: `<ellipse cx="35" cy="20" rx="9px" ry="9px" fill="#0000ff"/>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrap := func(content string) []byte {
				return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="70" height="40">` + content + `</svg>`)
			}
			got, err := Render(wrap(tc.source), Options{Width: 70, Height: 40})
			if err != nil {
				t.Fatalf("Render(computed CSS radius): %v", err)
			}
			want, err := Render(wrap(tc.equivalent), Options{Width: 70, Height: 40})
			if err != nil {
				t.Fatalf("Render(computed CSS radius reference): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("computed CSS radius differs from its equivalent used-value geometry")
			}
		})
	}
}


// L1029: circle r has a zero initial used value, unlike rect/ellipse rx/ry
// where auto can copy the other radius. Exercise cascade and computed values
// through Render so zero-radius circles cannot paint strokes or markers.
func TestSVGCircleRadiusNegativeAndMathValues(t *testing.T) {
	cases := []struct {
		name, source, equivalent string
	}{
		{
			name: "negative inline literal falls back to presentation attribute",
			source: `<circle cx="35" cy="20" r="12" style="r:-4px" fill="#ff0000"/>`,
			equivalent: `<circle cx="35" cy="20" r="12" fill="#ff0000"/>`,
		},
		{
			name: "negative stylesheet literal falls back to presentation attribute",
			source: `<style>.shape { r:-4px }</style><circle class="shape" cx="35" cy="20" r="12" fill="#ff0000"/>`,
			equivalent: `<circle cx="35" cy="20" r="12" fill="#ff0000"/>`,
		},
		{
			name: "negative important stylesheet literal is discarded",
			source: `<style>.shape { r:-4px !important }</style><circle class="shape" cx="35" cy="20" r="12" fill="#ff0000"/>`,
			equivalent: `<circle cx="35" cy="20" r="12" fill="#ff0000"/>`,
		},
		{
			name: "negative calc computes to zero rather than attribute fallback",
			source: `<circle cx="35" cy="20" r="12" style="r:calc(-4px)" fill="#ff0000"/>`,
			equivalent: `<circle cx="35" cy="20" fill="#ff0000"/>`,
		},
		{
			name: "negative custom property computes to zero",
			source: `<circle cx="35" cy="20" r="12" style="--radius:-4px;r:var(--radius)" fill="#ff0000"/>`,
			equivalent: `<circle cx="35" cy="20" fill="#ff0000"/>`,
		},
		{
			name: "negative nested custom property fallback computes to zero",
			source: `<circle cx="35" cy="20" r="12" style="--outer:var(--missing, -4px);r:var(--outer)" fill="#ff0000"/>`,
			equivalent: `<circle cx="35" cy="20" fill="#ff0000"/>`,
		},
		{
			name: "positive calc radius is resolved",
			source: `<circle cx="35" cy="20" style="r:calc(2px + 3px)" fill="#ff0000"/>`,
			equivalent: `<circle cx="35" cy="20" r="5px" fill="#ff0000"/>`,
		},
		{
			name: "positive min radius is resolved",
			source: `<circle cx="35" cy="20" style="r:min(8px, 3px)" fill="#ff0000"/>`,
			equivalent: `<circle cx="35" cy="20" r="3px" fill="#ff0000"/>`,
		},
		{
			name: "positive max radius is resolved",
			source: `<circle cx="35" cy="20" style="r:max(2px, 4px)" fill="#ff0000"/>`,
			equivalent: `<circle cx="35" cy="20" r="4px" fill="#ff0000"/>`,
		},
		{
			name: "positive clamp radius is resolved",
			source: `<circle cx="35" cy="20" style="r:clamp(1px, 3px, 5px)" fill="#ff0000"/>`,
			equivalent: `<circle cx="35" cy="20" r="3px" fill="#ff0000"/>`,
		},
		{
			name: "negative computed radius disables stroke and markers",
			source: `<defs><marker id="dot" markerWidth="4" markerHeight="4" refX="2" refY="2"><circle cx="2" cy="2" r="2" fill="#0000ff"/></marker></defs><circle cx="35" cy="20" r="12" style="r:calc(-4px)" fill="none" stroke="#ff0000" stroke-width="4" marker-start="url(#dot)" marker-mid="url(#dot)" marker-end="url(#dot)"/>`,
			equivalent: `<circle cx="35" cy="20" fill="none" stroke="#ff0000" stroke-width="4"/>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrap := func(content string) []byte {
				return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="70" height="40">` + content + `</svg>`)
			}
			got, err := Render(wrap(tc.source), Options{Width: 70, Height: 40})
			if err != nil {
				t.Fatalf("Render(circle radius case): %v", err)
			}
			want, err := Render(wrap(tc.equivalent), Options{Width: 70, Height: 40})
			if err != nil {
				t.Fatalf("Render(circle radius reference): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("circle radius did not match its expected cascade or computed-value result")
			}
		})
	}
}


// L1030: circle percentages use the normalized diagonal of the current SVG
// viewport; CSS math percentages and font-relative lengths share that basis.
func TestSVGCircleRadiusPercentageAndRelativeUnitBases(t *testing.T) {
	cases := []struct {
		name, source, equivalent string
	}{
		{
			name: "root viewport percentage uses normalized diagonal",
			source: `<circle cx="40" cy="20" r="10%" fill="#ff0000"/>`,
			equivalent: `<circle cx="40" cy="20" r="6.324555320336759px" fill="#ff0000"/>`,
		},
		{
			name: "percentage terms in calc use normalized diagonal",
			source: `<circle cx="40" cy="20" style="r:calc(5% + 5%)" fill="#ff0000"/>`,
			equivalent: `<circle cx="40" cy="20" r="6.324555320336759px" fill="#ff0000"/>`,
		},
		{
			name: "nested viewport percentage uses nested normalized diagonal",
			source: `<svg x="10" y="10" width="40" height="20" viewBox="0 0 40 20"><circle cx="20" cy="10" r="10%" fill="#ff0000"/></svg>`,
			equivalent: `<svg x="10" y="10" width="40" height="20" viewBox="0 0 40 20"><circle cx="20" cy="10" r="3.162277660168379px" fill="#ff0000"/></svg>`,
		},
		{
			name: "em radius uses computed font size",
			source: `<circle cx="40" cy="20" style="font-size:10px;r:1em" fill="#ff0000"/>`,
			equivalent: `<circle cx="40" cy="20" r="10px" fill="#ff0000"/>`,
		},
		{
			name: "ex radius uses half computed font size",
			source: `<circle cx="40" cy="20" style="font-size:10px;r:2ex" fill="#ff0000"/>`,
			equivalent: `<circle cx="40" cy="20" r="10px" fill="#ff0000"/>`,
		},
		{
			name: "rem radius uses root font size",
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" style="font-size:12px"><circle cx="40" cy="20" style="font-size:8px;r:1rem" fill="#ff0000"/></svg>`,
			equivalent: `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40"><circle cx="40" cy="20" r="12px" fill="#ff0000"/></svg>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrap := func(content string) []byte {
				if strings.HasPrefix(content, "<svg xmlns=") {
					return []byte(content)
				}
				return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40">` + content + `</svg>`)
			}
			got, err := Render(wrap(tc.source), Options{Width: 80, Height: 40})
			if err != nil {
				t.Fatalf("Render(circle radius basis): %v", err)
			}
			want, err := Render(wrap(tc.equivalent), Options{Width: 80, Height: 40})
			if err != nil {
				t.Fatalf("Render(circle radius basis reference): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("circle radius did not use the expected viewport or font-relative basis")
			}
		})
	}
}


// L1031: circle and ellipse center coordinates use the active viewport's
// corresponding axis. CSS math and custom properties are resolved before
// the used coordinate is passed to the shape renderer.
func TestSVGCenterCoordinatesViewportPercentagesAndCSSMath(t *testing.T) {
	cases := []struct {
		name, source, equivalent string
	}{
		{
			name: "cx and cy percentages use independent viewport axes",
			source: `<circle cx="25%" cy="50%" r="5" fill="#ff0000"/>`,
			equivalent: `<circle cx="20px" cy="20px" r="5" fill="#ff0000"/>`,
		},
		{
			name: "cx calc and cy min resolve percentages on their axes",
			source: `<circle style="cx:calc(25% + 5px);cy:min(50%, 15px)" r="5" fill="#ff0000"/>`,
			equivalent: `<circle cx="25px" cy="15px" r="5" fill="#ff0000"/>`,
		},
		{
			name: "cx max and cy clamp resolve percentage terms",
			source: `<ellipse style="cx:max(10%, 12px);cy:clamp(5px, 25%, 15px)" rx="4" ry="3" fill="#0000ff"/>`,
			equivalent: `<ellipse cx="12px" cy="10px" rx="4" ry="3" fill="#0000ff"/>`,
		},
		{
			name: "custom properties are substituted before coordinate math",
			source: `<circle style="--center-x:calc(20% + 9px);--center-y:var(--center-y-inner, 50%) ;cx:var(--center-x);cy:var(--center-y)" r="5" fill="#00aa00"/>`,
			equivalent: `<circle cx="25px" cy="20px" r="5" fill="#00aa00"/>`,
		},
		{
			name: "invalid computed custom property uses initial zero coordinate",
			source: `<circle cx="30" cy="30" style="--bad-center:var(--missing);cx:var(--bad-center)" r="5" fill="#ff0000"/>`,
			equivalent: `<circle cx="0" cy="30" r="5" fill="#ff0000"/>`,
		},
		{
			name: "inline coordinate math overrides stylesheet and presentation hints",
			source: `<style>.shape { cx:10%; cy:25% }</style><circle class="shape" cx="5" cy="5" style="cx:calc(25% + 5px);cy:calc(25% + 5px)" r="5" fill="#ff0000"/>`,
			equivalent: `<circle cx="25px" cy="15px" r="5" fill="#ff0000"/>`,
		},
		{
			name: "nested viewport resolves center percentages against nested axes",
			source: `<svg x="10" y="5" width="40" height="20" viewBox="0 0 40 20"><ellipse cx="25%" cy="50%" rx="4" ry="3" fill="#0000ff"/></svg>`,
			equivalent: `<svg x="10" y="5" width="40" height="20" viewBox="0 0 40 20"><ellipse cx="10px" cy="10px" rx="4" ry="3" fill="#0000ff"/></svg>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrap := func(content string) []byte {
				if strings.HasPrefix(content, "<svg xmlns=") {
					return []byte(content)
				}
				return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40">` + content + `</svg>`)
			}
			got, err := Render(wrap(tc.source), Options{Width: 80, Height: 40})
			if err != nil {
				t.Fatalf("Render(center coordinate case): %v", err)
			}
			want, err := Render(wrap(tc.equivalent), Options{Width: 80, Height: 40})
			if err != nil {
				t.Fatalf("Render(center coordinate reference): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("circle/ellipse center coordinates differ from their expected used values")
			}
		})
	}
}


// L1032: line endpoint coordinates resolve percentages and CSS length math
// against their corresponding viewport axes, including nested SVG viewports.
func TestSVGLineEndpointViewportPercentagesAndMath(t *testing.T) {
	cases := []struct {
		name, source, equivalent string
	}{
		{
			name: "percentage endpoints use independent viewport axes",
			source: `<line x1="25%" y1="50%" x2="75%" y2="50%" stroke="#ff0000" stroke-width="2"/>`,
			equivalent: `<line x1="20px" y1="20px" x2="60px" y2="20px" stroke="#ff0000" stroke-width="2"/>`,
		},
		{
			name: "length math in endpoint attributes resolves against axis",
			source: `<line x1="calc(25% + 5px)" y1="calc(25% + 5px)" x2="calc(75% - 5px)" y2="calc(50% - 5px)" stroke="#0000ff" stroke-width="2"/>`,
			equivalent: `<line x1="25px" y1="15px" x2="55px" y2="15px" stroke="#0000ff" stroke-width="2"/>`,
		},
		{
			name: "nested viewport endpoint percentages use nested dimensions",
			source: `<svg x="10" y="5" width="40" height="20" viewBox="0 0 40 20"><line x1="25%" y1="50%" x2="75%" y2="50%" stroke="#00aa00" stroke-width="2"/></svg>`,
			equivalent: `<svg x="10" y="5" width="40" height="20" viewBox="0 0 40 20"><line x1="10px" y1="10px" x2="30px" y2="10px" stroke="#00aa00" stroke-width="2"/></svg>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrap := func(content string) []byte {
				return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40">` + content + `</svg>`)
			}
			got, err := Render(wrap(tc.source), Options{Width: 80, Height: 40})
			if err != nil {
				t.Fatalf("Render(line endpoint case): %v", err)
			}
			want, err := Render(wrap(tc.equivalent), Options{Width: 80, Height: 40})
			if err != nil {
				t.Fatalf("Render(line endpoint reference): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("line endpoints differ from their expected viewport-axis used values")
			}
		})
	}
}


// L1033: line endpoint edge cases keep stroke and marker placement aligned
// with the same resolved geometry under clipping and element transforms.
func TestSVGLineEndpointNegativeCoordinatesTransformsAndMarkers(t *testing.T) {
	cases := []struct {
		name, source, equivalent string
	}{
		{
			name: "negative endpoint is clipped without changing the visible segment",
			source: `<line x1="-5" y1="10" x2="15" y2="10" stroke="#ff0000" stroke-width="4"/>`,
			equivalent: `<line x1="-5px" y1="10px" x2="15px" y2="10px" stroke="#ff0000" stroke-width="4"/>`,
		},
		{
			name: "translated line endpoints match explicitly translated coordinates",
			source: `<line x1="2" y1="4" x2="12" y2="4" transform="translate(7 3)" stroke="#0000ff" stroke-width="3"/>`,
			equivalent: `<line x1="9" y1="7" x2="19" y2="7" stroke="#0000ff" stroke-width="3"/>`,
		},
		{
			name: "marker end follows transformed endpoint",
			source: `<defs><marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -2 L4 0 L0 2 Z" fill="#00aa00"/></marker></defs><line x1="2" y1="5" x2="12" y2="5" transform="translate(8 4)" stroke="#000000" stroke-width="1" marker-end="url(#tip)"/>`,
			equivalent: `<defs><marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -2 L4 0 L0 2 Z" fill="#00aa00"/></marker></defs><line x1="10" y1="9" x2="20" y2="9" stroke="#000000" stroke-width="1" marker-end="url(#tip)"/>`,
		},
		{
			name: "zero length line remains a degenerate segment",
			source: `<line x1="12" y1="12" x2="12" y2="12" stroke="#ff0000" stroke-width="3"/>`,
			equivalent: `<line x1="12px" y1="12px" x2="12px" y2="12px" stroke="#ff0000" stroke-width="3"/>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrap := func(content string) []byte {
				return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">` + content + `</svg>`)
			}
			got, err := Render(wrap(tc.source), Options{Width: 32, Height: 24})
			if err != nil {
				t.Fatalf("Render(line endpoint edge case): %v", err)
			}
			want, err := Render(wrap(tc.equivalent), Options{Width: 32, Height: 24})
			if err != nil {
				t.Fatalf("Render(line endpoint edge reference): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("line stroke or marker output differs from the equivalent resolved endpoint geometry")
			}
		})
	}
}


// L1034: line bounds and paint must use the same inherited font metrics for
// em/ex/rem endpoint lengths, including values supplied through var().
func TestSVGLineEndpointFontMetricsAndCustomProperties(t *testing.T) {
	cases := []struct {
		name, source, equivalent string
	}{
		{
			name: "em endpoints inherit group font size",
			source: `<g style="font-size:10px"><line x1="1em" y1="1ex" x2="5em" y2="1ex" stroke="#ff0000" stroke-width="2"/></g>`,
			equivalent: `<line x1="10px" y1="5px" x2="50px" y2="5px" stroke="#ff0000" stroke-width="2"/>`,
		},
		{
			name: "rem endpoints use root font size",
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" style="font-size:12px"><line x1="1rem" y1="1rem" x2="4rem" y2="1rem" stroke="#0000ff" stroke-width="2"/></svg>`,
			equivalent: `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40"><line x1="12px" y1="12px" x2="48px" y2="12px" stroke="#0000ff" stroke-width="2"/></svg>`,
		},
		{
			name: "custom properties resolve font-relative endpoint values",
			source: `<g style="font-size:8px;--line-start:2em;--line-end:6em"><line style="x1:var(--line-start);x2:var(--line-end);y1:1ex;y2:1ex" stroke="#00aa00" stroke-width="2"/></g>`,
			equivalent: `<line x1="16px" x2="48px" y1="4px" y2="4px" stroke="#00aa00" stroke-width="2"/>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrap := func(content string) []byte {
				if strings.HasPrefix(content, "<svg xmlns=") {
					return []byte(content)
				}
				return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40">` + content + `</svg>`)
			}
			got, err := Render(wrap(tc.source), Options{Width: 80, Height: 40})
			if err != nil {
				t.Fatalf("Render(line font metric case): %v", err)
			}
			want, err := Render(wrap(tc.equivalent), Options{Width: 80, Height: 40})
			if err != nil {
				t.Fatalf("Render(line font metric reference): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("line endpoint font-relative values differ from equivalent CSS pixel coordinates")
			}
		})
	}
}


// L1035: line endpoint CSS cascade and computed-value substitution must be
// identical for x1/y1/x2/y2 regardless of declaration origin.
func TestSVGLineEndpointCascadeAndComputedValues(t *testing.T) {
	cases := []struct {
		name, source, equivalent string
	}{
		{
			name: "stylesheet overrides presentation attributes",
			source: `<style>line { x1:10px; y1:8px; x2:50px; y2:8px }</style><line x1="2" y1="2" x2="20" y2="2" stroke="red" stroke-width="2"/>`,
			equivalent: `<line x1="10px" y1="8px" x2="50px" y2="8px" stroke="red" stroke-width="2"/>`,
		},
		{
			name: "inline normal declaration overrides stylesheet normal declaration",
			source: `<style>line { x1:10px; y1:8px; x2:50px; y2:8px }</style><line style="x1:15px;y1:12px;x2:55px;y2:12px" x1="2" y1="2" x2="20" y2="2" stroke="blue" stroke-width="2"/>`,
			equivalent: `<line x1="15px" y1="12px" x2="55px" y2="12px" stroke="blue" stroke-width="2"/>`,
		},
		{
			name: "stylesheet important declaration overrides inline normal declaration",
			source: `<style>line { x1:20px !important; y1:10px !important; x2:60px !important; y2:10px !important }</style><line style="x1:1px;y1:1px;x2:5px;y2:1px" stroke="green" stroke-width="2"/>`,
			equivalent: `<line x1="20px" y1="10px" x2="60px" y2="10px" stroke="green" stroke-width="2"/>`,
		},
		{
			name: "inline important declaration wins over normal stylesheet",
			source: `<style>line { x1:10px; y1:5px; x2:40px; y2:5px }</style><line style="x1:25px !important;y1:15px !important;x2:65px !important;y2:15px !important" stroke="black" stroke-width="2"/>`,
			equivalent: `<line x1="25px" y1="15px" x2="65px" y2="15px" stroke="black" stroke-width="2"/>`,
		},
		{
			name: "var fallback supplies missing endpoint values",
			source: `<line style="x1:var(--missing, 12px);y1:var(--missing-y, 8px);x2:var(--missing-x, 52px);y2:var(--missing-y2, 8px)" stroke="red" stroke-width="2"/>`,
			equivalent: `<line x1="12px" y1="8px" x2="52px" y2="8px" stroke="red" stroke-width="2"/>`,
		},
		{
			name: "cyclic custom property uses var fallback",
			source: `<line style="--a:var(--b);--b:var(--a);x1:var(--a, 18px);y1:10px;x2:58px;y2:10px" stroke="blue" stroke-width="2"/>`,
			equivalent: `<line x1="18px" y1="10px" x2="58px" y2="10px" stroke="blue" stroke-width="2"/>`,
		},
		{
			name: "unresolved var without fallback computes to initial zero",
			source: `<line style="x1:var(--missing);y1:10px;x2:50px;y2:10px" stroke="green" stroke-width="2"/>`,
			equivalent: `<line x1="0" y1="10px" x2="50px" y2="10px" stroke="green" stroke-width="2"/>`,
		},
		{
			name: "malformed stylesheet declaration is discarded before cascade",
			source: `<style>line { x1: 12furlong; y1:10px; x2:50px; y2:10px }</style><line x1="5" y1="5" x2="30" y2="5" stroke="black" stroke-width="2"/>`,
			equivalent: `<line x1="5" y1="10px" x2="50px" y2="10px" stroke="black" stroke-width="2"/>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrap := func(content string) []byte {
				return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40">` + content + `</svg>`)
			}
			got, err := Render(wrap(tc.source), Options{Width: 80, Height: 40})
			if err != nil {
				t.Fatalf("Render(line cascade case): %v", err)
			}
			want, err := Render(wrap(tc.equivalent), Options{Width: 80, Height: 40})
			if err != nil {
				t.Fatalf("Render(line cascade reference): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("line endpoint cascade/computed values differ from equivalent explicit coordinates")
			}
		})
	}
}


// L1036: CSS-wide keywords and non-finite line endpoint tokens must resolve
// to the initial coordinate or be discarded at declaration parsing.
func TestSVGLineEndpointCSSWideKeywordsAndInvalidNumbers(t *testing.T) {
	cases := []struct {
		name, source, equivalent string
	}{
		{
			name: "initial resets endpoint to zero",
			source: `<line x1="25" y1="10" x2="60" y2="10" style="x1:initial" stroke="red" stroke-width="2"/>`,
			equivalent: `<line x1="0" y1="10" x2="60" y2="10" stroke="red" stroke-width="2"/>`,
		},
		{
			name: "unset resets non-inherited endpoint to initial",
			source: `<line x1="25" y1="10" x2="60" y2="10" style="x1:unset" stroke="blue" stroke-width="2"/>`,
			equivalent: `<line x1="0" y1="10" x2="60" y2="10" stroke="blue" stroke-width="2"/>`,
		},
		{
			name: "revert with no modeled lower origin resolves initial",
			source: `<line x1="25" y1="10" x2="60" y2="10" style="x1:revert" stroke="green" stroke-width="2"/>`,
			equivalent: `<line x1="0" y1="10" x2="60" y2="10" stroke="green" stroke-width="2"/>`,
		},
		{
			name: "revert-layer rolls back unlayered inline declaration",
			source: `<line x1="25" y1="10" x2="60" y2="10" style="x1:revert-layer" stroke="black" stroke-width="2"/>`,
			equivalent: `<line x1="0" y1="10" x2="60" y2="10" stroke="black" stroke-width="2"/>`,
		},
		{
			name: "non-finite CSS numbers are discarded before cascade",
			source: `<style>line { x1:NaN; y1:Infinity; x2:1e999; y2:10px }</style><line x1="5" y1="5" x2="30" y2="5" stroke="red" stroke-width="2"/>`,
			equivalent: `<line x1="5" y1="5" x2="30" y2="10px" stroke="red" stroke-width="2"/>`,
		},
		{
			name: "non-finite presentation attribute uses initial coordinate",
			source: `<line x1="NaN" y1="10" x2="30" y2="10" stroke="blue" stroke-width="2"/>`,
			equivalent: `<line x1="0" y1="10" x2="30" y2="10" stroke="blue" stroke-width="2"/>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrap := func(content string) []byte {
				return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40">` + content + `</svg>`)
			}
			got, err := Render(wrap(tc.source), Options{Width: 80, Height: 40})
			if err != nil {
				t.Fatalf("Render(line CSS-wide/invalid number case): %v", err)
			}
			want, err := Render(wrap(tc.equivalent), Options{Width: 80, Height: 40})
			if err != nil {
				t.Fatalf("Render(line CSS-wide/invalid number reference): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("line endpoint CSS-wide or invalid numeric value differs from expected used coordinate")
			}
		})
	}
}


// L1037: line painting, marker placement, and viewport clipping all consume
// the same computed endpoint pair, including inherited font-relative lengths.
func TestSVGLineEndpointSharedUsedValuesAcrossStrokeMarkersAndClip(t *testing.T) {
	cases := []struct {
		name, source, equivalent string
	}{
		{
			name: "inherited em endpoints with start and end markers",
			source: `<g font-size="12"><line x1="1em" y1="1em" x2="5em" y2="1em" stroke="black" stroke-width="2" marker-start="url(#dot)" marker-end="url(#dot)"/></g>`,
			equivalent: `<g font-size="12"><line x1="12px" y1="12px" x2="60px" y2="12px" stroke="black" stroke-width="2" marker-start="url(#dot)" marker-end="url(#dot)"/></g>`,
		},
		{
			name: "viewport percentages with stroke and endpoint markers",
			source: `<line x1="10%" y1="50%" x2="90%" y2="50%" stroke="blue" stroke-width="3" marker-start="url(#dot)" marker-end="url(#dot)"/>`,
			equivalent: `<line x1="8px" y1="20px" x2="72px" y2="20px" stroke="blue" stroke-width="3" marker-start="url(#dot)" marker-end="url(#dot)"/>`,
		},
	}
	wrap := func(content string) []byte {
		return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="0 0 80 40"><defs><marker id="dot" markerWidth="6" markerHeight="6" refX="3" refY="3" orient="auto"><circle cx="3" cy="3" r="2" fill="red"/></marker></defs>` + content + `</svg>`)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Render(wrap(tc.source), Options{Width: 80, Height: 40})
			if err != nil {
				t.Fatalf("Render(line integration case): %v", err)
			}
			want, err := Render(wrap(tc.equivalent), Options{Width: 80, Height: 40})
			if err != nil {
				t.Fatalf("Render(line integration reference): %v", err)
			}
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("line stroke/marker output differs for equivalent resolved endpoints")
			}
		})
	}
}


// L1038: nested SVG x/y remain CSS geometry properties, but width/height
// remain XML-only attributes on nested SVG viewports.
func TestNestedSVGGeometryCSSPositionButXMLOnlySizing(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20">
		<svg x="4" y="3" width="6" height="4" viewBox="0 0 6 4" style="x:10px;y:10px;width:20px;height:20px">
			<rect width="6" height="4" fill="#ff0000"/>
		</svg>
	</svg>`)
	expected := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20">
		<svg x="10px" y="10px" width="6" height="4" viewBox="0 0 6 4">
			<rect width="6" height="4" fill="#ff0000"/>
		</svg>
	</svg>`)
	got, err := Render(source, Options{Width: 30, Height: 20})
	if err != nil { t.Fatalf("Render nested SVG geometry cascade: %v", err) }
	want, err := Render(expected, Options{Width: 30, Height: 20})
	if err != nil { t.Fatalf("Render nested SVG XML sizing reference: %v", err) }
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("nested SVG CSS x/y should apply while CSS width/height remain ignored")
	}
	pixel := color.NRGBAModel.Convert(got.At(11, 11)).(color.NRGBA)
	if pixel.R < 240 || pixel.G > 10 || pixel.B > 10 || pixel.A < 240 {
		t.Fatalf("nested SVG positioned pixel = %#v, want opaque red at (10,10)", pixel)
	}
}


// L1039: CSS math expressions participate in negative-dimension detection,
// so negative computed values use the property's auto sizing behavior.
func TestSVGDimensionNegativeCSSMathUsesAutoFallback(t *testing.T) {
	if !svgDimensionIsNegative("calc(5px - 10px)", 100, 16, 16) {
		t.Fatal("negative calc() dimension was not recognized as negative")
	}
	if svgDimensionIsNegative("calc(10px - 5px)", 100, 16, 16) {
		t.Fatal("positive calc() dimension was incorrectly recognized as negative")
	}
	width, height := nestedSVGViewportSizeInParent(
		&svgNode{name: "svg", namespaceURI: svgNamespaceURI, parent: &svgNode{name: "g", namespaceURI: svgNamespaceURI},
			attrs: map[string]string{"width": "calc(5px - 10px)", "height": "calc(10px - 5px)"}},
		100, 80, 16, 16)
	if width != 100 || height != 5 {
		t.Fatalf("nested SVG negative calculated dimension = (%g,%g), want auto fallback (100,5)", width, height)
	}
	positive, _ := nestedSVGViewportSizeInParent(
		&svgNode{name: "svg", namespaceURI: svgNamespaceURI, parent: &svgNode{name: "g", namespaceURI: svgNamespaceURI},
			attrs: map[string]string{"width": "calc(20px + 5px)", "height": "calc(10px + 5px)"}},
		100, 80, 16, 16)
	if positive != 25 {
		t.Fatalf("nested SVG positive calculated width = %g, want 25", positive)
	}
	x, y := nestedSVGViewportOrigin(
		&svgNode{name: "svg", namespaceURI: svgNamespaceURI, parent: &svgNode{name: "g", namespaceURI: svgNamespaceURI},
			attrs: map[string]string{"x": "calc(4px + 6px)", "y": "calc(2px + 3px)"}},
		100, 80, 16, 16)
	if x != 10 || y != 5 {
		t.Fatalf("nested SVG calculated origin = (%g,%g), want (10,5)", x, y)
	}
}

func TestSVGImageNegativeCalculatedDimensionUsesIntrinsicAspectRatio(t *testing.T) {
	width, height, err := svgImageConcreteSize(
		"calc(5px - 10px)", "10px", 100, 80, 16, 16,
		20, 10, true, true, true)
	if err != nil { t.Fatalf("svgImageConcreteSize(): %v", err) }
	if width != 20 || height != 10 {
		t.Fatalf("image negative calculated width resolved to (%g,%g), want intrinsic ratio size (20,10)", width, height)
	}
}


// L1503: analytical bounds use the same selected-font x-height as painting
// for basic SVG geometry. This prevents transform-box/objectBoundingBox users
// from measuring a different shape than the renderer actually paints.
func TestSVGGeometryBoundsUseSelectedFontXHeight(t *testing.T) {
	const fontSize = 20.0
	const xHeight = 12.4 // 0.62em from the selected face
	face := &fallbackMetricsTestFontFace{
		supported: map[rune]bool{'x': true},
		xHeightRatio: 0.62,
	}
	budget := &temporarySurfaceBudget{}
	budget.fontProvider = foreignFontProviderAdapter{
		provider: mappedForeignLayoutFontProvider{"ViewportFace": face},
		budget: budget,
	}
	defer func() {
		if err := budget.closeForeignFontFaces(); err != nil {
			t.Errorf("close selected font faces: %v", err)
		}
	}()
	parentStyle := svgStyle{
		fontSize: fontSize,
		fontFamily: "ViewportFace",
		fontWeight: "normal",
		fontStyle: "normal",
	}
	cases := []struct {
		name string
		node *svgNode
		want floatBounds
	}{
		{
			name: "rect position and dimensions",
			node: &svgNode{name: "rect", attrs: map[string]string{
				"x": "1ex", "y": "2ex", "width": "3ex", "height": "4ex",
			}},
			want: floatBounds{minX: xHeight, minY: 2*xHeight, maxX: 4*xHeight, maxY: 6*xHeight, valid: true},
		},
		{
			name: "circle center and radius",
			node: &svgNode{name: "circle", attrs: map[string]string{
				"cx": "3ex", "cy": "4ex", "r": "1ex",
			}},
			want: floatBounds{minX: 2*xHeight, minY: 3*xHeight, maxX: 4*xHeight, maxY: 5*xHeight, valid: true},
		},
		{
			name: "ellipse center and radii",
			node: &svgNode{name: "ellipse", attrs: map[string]string{
				"cx": "3ex", "cy": "4ex", "rx": "1ex", "ry": "2ex",
			}},
			want: floatBounds{minX: 2*xHeight, minY: 2*xHeight, maxX: 4*xHeight, maxY: 6*xHeight, valid: true},
		},
		{
			name: "line endpoints",
			node: &svgNode{name: "line", attrs: map[string]string{
				"x1": "1ex", "y1": "2ex", "x2": "3ex", "y2": "4ex",
			}},
			want: floatBounds{minX: xHeight, minY: 2*xHeight, maxX: 3*xHeight, maxY: 4*xHeight, valid: true},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := nodeGeometryBoundsWithViewport(
				tc.node, nil, nil, 200, 100, fontSize, fontSize, budget,
				svgBoundsOptions{parentStyle: parentStyle},
			)
			if err != nil {
				t.Fatalf("nodeGeometryBoundsWithViewport(): %v", err)
			}
			if !got.valid || math.Abs(got.minX-tc.want.minX) > 1e-9 ||
				math.Abs(got.minY-tc.want.minY) > 1e-9 ||
				math.Abs(got.maxX-tc.want.maxX) > 1e-9 ||
				math.Abs(got.maxY-tc.want.maxY) > 1e-9 {
				t.Fatalf("geometry bounds = %#v, want %#v", got, tc.want)
			}
		})
	}
}


// L1504: foreignObject clip geometry uses the selected font's x-height.
func TestForeignObjectClipUsesSelectedFontXHeight(t *testing.T) {
	node := &svgNode{name: "foreignObject", attrs: map[string]string{
		"width": "64", "height": "64",
	}}
	points, err := foreignObjectViewportDeviceClip(
		node, 64, 64, 20, 20, "rect(0, 4ex, 4ex, 0)",
		identity(), image.Rect(0, 0, 64, 64), 12.4,
	)
	if err != nil {
		t.Fatalf("foreignObjectViewportDeviceClip(): %v", err)
	}
	if len(points) != 4 {
		t.Fatalf("clip polygon has %d points, want 4: %#v", len(points), points)
	}
	maxX, maxY := 0.0, 0.0
	for _, point := range points {
		if point.x > maxX { maxX = point.x }
		if point.y > maxY { maxY = point.y }
	}
	if math.Abs(maxX-49.6) > 1e-9 || math.Abs(maxY-49.6) > 1e-9 {
		t.Fatalf("foreignObject selected-x-height clip max=(%g,%g), want (49.6,49.6)", maxX, maxY)
	}
}


// selectedXHeightRenderTestFontFace explicitly exposes the lowercase x glyph
// so svgComputedFontXHeight must use the provider's non-half-em metric.
type selectedXHeightRenderTestFontFace struct {
	testPublicFontFace
}

func (f *selectedXHeightRenderTestFontFace) GlyphAtSize(value rune, fontSize float64) (Glyph, bool, error) {
	if f.closed {
		return Glyph{}, false, errors.New("closed")
	}
	if value == 'x' {
		mask := image.NewAlpha(image.Rect(0, 0, 1, 1))
		mask.SetAlpha(0, 0, color.Alpha{A: 255})
		return Glyph{Mask: mask, Bounds: mask.Bounds(), Advance: fontSize}, true, nil
	}
	return f.testPublicFontFace.GlyphAtSize(value, fontSize)
}

type selectedXHeightRenderTestFontProvider struct {
	face *selectedXHeightRenderTestFontFace
}

func (p selectedXHeightRenderTestFontProvider) Resolve(family, weight, style string) (FontFace, bool, error) {
	if family != "Example Sans" {
		return nil, false, nil
	}
	return p.face, true, nil
}

// L1505: selected-font x-height is preserved through the public nested-SVG Render path.
func TestNestedSVGRenderClipUsesSelectedFontXHeight(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 64, 64
	opts.FontProvider = selectedXHeightRenderTestFontProvider{face: &selectedXHeightRenderTestFontFace{}}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64">
		<svg x="0" y="0" width="64" height="64"
			font-family="Example Sans" font-size="20"
			style="clip:rect(0,4ex,4ex,0)">
			<rect width="64" height="64" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested SVG selected-font clip): %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(45, 45)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("inside selected-font clip pixel = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(55, 55)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("outside selected-font clip pixel = %#v, want transparent", outside)
	}
}


// L1506: <use> geometry bounds resolve x/y with the instance's selected font metric.
func TestUseGeometryBoundsUseSelectedFontXHeight(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{
		"id": "shape", "width": "10", "height": "10",
	}}
	use := &svgNode{name: "use", attrs: map[string]string{
		"href": "#shape", "x": "4ex", "y": "2ex",
		"font-family": "Example Sans", "font-size": "20px",
	}}
	budget := &temporarySurfaceBudget{
		fontProvider: foreignFontProviderAdapter{
			provider: selectedXHeightRenderTestFontProvider{face: &selectedXHeightRenderTestFontFace{}},
		},
	}
	got, err := nodeGeometryBoundsWithViewport(
		use, map[string]*svgNode{"shape": target}, nil, 100, 80, 20, 16, budget,
		svgBoundsOptions{parentStyle: svgStyle{fontSize: 20}},
	)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport(use): %v", err)
	}
	want := floatBounds{minX: 49.6, minY: 24.8, maxX: 59.6, maxY: 34.8, valid: true}
	if !got.valid || math.Abs(got.minX-want.minX) > 1e-9 ||
		math.Abs(got.minY-want.minY) > 1e-9 ||
		math.Abs(got.maxX-want.maxX) > 1e-9 ||
		math.Abs(got.maxY-want.maxY) > 1e-9 {
		t.Fatalf("use geometry bounds = %#v, want %#v", got, want)
	}
}

// L1506: clip-path placement for <use> must match the selected-font x/y offset
// used by the actual referenced subtree, rather than the 0.5em fallback.
func TestUseClipPathOffsetUsesSelectedFontXHeight(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 100, 80
	opts.FontProvider = selectedXHeightRenderTestFontProvider{face: &selectedXHeightRenderTestFontFace{}}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<rect id="shape" width="10" height="10" fill="red"/>
			<clipPath id="c">
				<rect width="10" height="10"/>
			</clipPath>
		</defs>
		<use href="#shape" x="4ex" y="2ex"
			font-family="Example Sans" font-size="20px"
			clip-path="url(#c)"/>
	</svg>`)
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(use clip selected-font offset): %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(54, 29)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("inside <use> clip pixel = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(44, 29)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("outside <use> clip pixel = %#v, want transparent", outside)
	}
}


// L1507: the legacy geometry-bounds path must retain the selected x-height
// for foreignObject geometry, including values expressed entirely in ex.
func TestLegacyForeignObjectGeometryBoundsUseSelectedFontXHeight(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 100,
		viewportHeight: 80,
		fontProvider: foreignFontProviderAdapter{
			provider: selectedXHeightRenderTestFontProvider{face: &selectedXHeightRenderTestFontFace{}},
		},
	}
	node := &svgNode{name: "foreignObject", attrs: map[string]string{
		"x": "1ex", "y": "2ex", "width": "3ex", "height": "4ex",
		"font-family": "Example Sans", "font-size": "20px",
	}}
	got, err := nodeGeometryBounds(node, nil, nil, budget)
	if err != nil {
		t.Fatalf("nodeGeometryBounds(foreignObject): %v", err)
	}
	want := floatBounds{minX: 12.4, minY: 24.8, maxX: 49.6, maxY: 74.4, valid: true}
	if !got.valid || math.Abs(got.minX-want.minX) > 1e-9 ||
		math.Abs(got.minY-want.minY) > 1e-9 ||
		math.Abs(got.maxX-want.maxX) > 1e-9 ||
		math.Abs(got.maxY-want.maxY) > 1e-9 {
		t.Fatalf("foreignObject bounds = %#v, want %#v", got, want)
	}
}

// L1507: inherited font-family on a group must reach legacy geometry bounds.
func TestLegacyGeometryBoundsInheritSelectedFontXHeight(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 100,
		viewportHeight: 80,
		fontProvider: foreignFontProviderAdapter{
			provider: selectedXHeightRenderTestFontProvider{face: &selectedXHeightRenderTestFontFace{}},
		},
	}
	group := &svgNode{name: "g", attrs: map[string]string{
		"font-family": "Example Sans", "font-size": "20px",
	}, children: []*svgNode{
		{name: "foreignObject", attrs: map[string]string{
			"x": "1ex", "y": "2ex", "width": "3ex", "height": "4ex",
		}},
	}}
	got, err := nodeGeometryBounds(group, nil, nil, budget)
	if err != nil {
		t.Fatalf("nodeGeometryBounds(group): %v", err)
	}
	want := floatBounds{minX: 12.4, minY: 24.8, maxX: 49.6, maxY: 74.4, valid: true}
	if !got.valid || math.Abs(got.minX-want.minX) > 1e-9 ||
		math.Abs(got.minY-want.minY) > 1e-9 ||
		math.Abs(got.maxX-want.maxX) > 1e-9 ||
		math.Abs(got.maxY-want.maxY) > 1e-9 {
		t.Fatalf("inherited foreignObject bounds = %#v, want %#v", got, want)
	}
}


// L1508: stroke lengths and pathLength calibration must share the selected
// font x-height when calc() mixes ex units with viewport percentages.
func TestSVGStrokeLengthUsesSelectedFontXHeight(t *testing.T) {
	parent := svgStyle{
		fontSize: 20,
		rootFontSize: 16,
		xHeight: 12.4,
		viewportDiagonal: 100,
	}
	if got := svgStrokeLength("1ex", math.NaN(), parent); math.Abs(got-12.4) > 1e-9 {
		t.Fatalf("svgStrokeLength(1ex) = %g, want 12.4", got)
	}
	value, unscaled, valid := svgStrokeLengthPathLengthParts("calc(1ex + 2%)", parent)
	if !valid || math.Abs(value-14.4) > 1e-9 || math.Abs(unscaled-2) > 1e-9 {
		t.Fatalf("stroke pathLength parts = (%g, %g, %v), want (14.4, 2, true)", value, unscaled, valid)
	}
}


// L1509: foreignObject viewport origin and dimensions use the selected font
// x-height, not the 0.5em fallback used when no metric is available.
func TestForeignObjectRenderGeometryUsesSelectedFontXHeight(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 100, 80
	opts.FontProvider = selectedXHeightRenderTestFontProvider{face: &selectedXHeightRenderTestFontFace{}}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<foreignObject x="1ex" y="1ex" width="4ex" height="4ex"
			font-family="Example Sans" font-size="20px">
			<div xmlns="http://www.w3.org/1999/xhtml"
				style="display:block;background-color:#00ff00">A</div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(foreignObject selected-font geometry): %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(55, 20)).(color.NRGBA)
	if inside.G < 240 || inside.R > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("inside selected-font foreignObject pixel = %#v, want opaque green", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(70, 20)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("outside selected-font foreignObject viewport = %#v, want transparent", outside)
	}
}


// L1510: display:none geometry must be skipped before resolving font metrics.
// A closed provider face makes accidental metric lookup observable as an error.
func TestHiddenGeometryDoesNotResolveUnavailableFont(t *testing.T) {
	budget := &temporarySurfaceBudget{
		fontProvider: foreignFontProviderAdapter{
			provider: selectedXHeightRenderTestFontProvider{
				face: &selectedXHeightRenderTestFontFace{
					testPublicFontFace: testPublicFontFace{closed: true},
				},
			},
		},
	}
	cases := []struct {
		name string
		node *svgNode
	}{
		{
			name: "presentation attribute",
			node: &svgNode{name: "g", attrs: map[string]string{
				"display": "none", "font-family": "Example Sans", "font-size": "20px",
			}, children: []*svgNode{{
				name: "rect", attrs: map[string]string{"width": "10", "height": "10"},
			}}},
		},
		{
			name: "inline style",
			node: &svgNode{name: "g", attrs: map[string]string{
				"style": "display:none", "font-family": "Example Sans", "font-size": "20px",
			}, children: []*svgNode{{
				name: "rect", attrs: map[string]string{"width": "10", "height": "10"},
			}}},
		},
		{
			name: "custom property substitution",
			node: &svgNode{name: "g", attrs: map[string]string{
				"style": "--visibility: none; display:var(--visibility)",
				"font-family": "Example Sans", "font-size": "20px",
			}, children: []*svgNode{{
				name: "rect", attrs: map[string]string{"width": "10", "height": "10"},
			}}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := nodeGeometryBoundsWithStyle(
				tc.node, nil, nil, budget, svgStyle{fontSize: 16},
			)
			if err != nil {
				t.Fatalf("hidden geometry unexpectedly resolved font metrics: %v", err)
			}
			if got.valid {
				t.Fatalf("display:none geometry bounds = %#v, want empty bounds", got)
			}
		})
	}
}


// L1512: geometry exclusion must use the winning stylesheet declaration,
// including normal and important cascade-layer ordering.
func TestHiddenGeometryUsesStylesheetDisplayCascade(t *testing.T) {
	cases := []struct {
		name string
		style string
		inline string
		wantHidden bool
	}{
		{
			name: "stylesheet display none",
			style: "#target { display: none }",
			wantHidden: true,
		},
		{
			name: "var fallback computes to none",
			inline: "display:var(--missing, none)",
			wantHidden: true,
		},
		{
			name: "nested var fallback computes to none",
			inline: "--visibility:none; display:var(--missing, var(--visibility))",
			wantHidden: true,
		},
		{
			name: "missing var without fallback is invalid at computed value",
			inline: "display:var(--missing)",
			wantHidden: false,
		},
		{
			name: "initial display is not none",
			inline: "display:initial",
			wantHidden: false,
		},
		{
			name: "unset display is not none",
			inline: "display:unset",
			wantHidden: false,
		},
		{
			name: "unlayered normal declaration overrides named layer",
			style: "@layer base { #target { display: none } } #target { display: block }",
			wantHidden: false,
		},
		{
			name: "later normal layer overrides earlier layer",
			style: "@layer base { #target { display: block } } @layer top { #target { display: none } }",
			wantHidden: true,
		},
		{
			name: "earlier important layer overrides later important layer",
			style: "@layer base { #target { display: none !important } } @layer top { #target { display: block !important } }",
			wantHidden: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inline := ""
			if tc.inline != "" {
				inline = " style=\"" + tc.inline + "\""
			}
			markup := "<svg xmlns=\"http://www.w3.org/2000/svg\"><style>" + tc.style + "</style>" +
				"<g id=\"target\" font-family=\"Example Sans\" font-size=\"20px\"" + inline + ">" +
				"<rect width=\"10\" height=\"10\"/></g></svg>"
			root, err := parseSVG(strings.NewReader(markup))
			if err != nil {
				t.Fatalf("parseSVG() error = %v", err)
			}
			var target *svgNode
			var find func(*svgNode)
			find = func(n *svgNode) {
				if n == nil || target != nil {
					return
				}
				if n.attrs["id"] == "target" {
					target = n
					return
				}
				for _, child := range n.children {
					find(child)
				}
			}
			find(root)
			if target == nil {
				t.Fatal("target group not found")
			}
			gotHidden := svgNodeDisplayNone(target, svgStyle{fontSize: 16})
			if gotHidden != tc.wantHidden {
				t.Fatalf("svgNodeDisplayNone() = %v, want %v", gotHidden, tc.wantHidden)
			}
			if !tc.wantHidden {
				return
			}
			budget := &temporarySurfaceBudget{
				fontProvider: foreignFontProviderAdapter{
					provider: selectedXHeightRenderTestFontProvider{
						face: &selectedXHeightRenderTestFontFace{
							testPublicFontFace: testPublicFontFace{closed: true},
						},
					},
				},
			}
			bounds, err := nodeGeometryBoundsWithStyle(target, nil, nil, budget, svgStyle{fontSize: 16})
			if err != nil {
				t.Fatalf("hidden stylesheet geometry resolved font metrics: %v", err)
			}
			if bounds.valid {
				t.Fatalf("hidden stylesheet geometry bounds = %#v, want empty", bounds)
			}
		})
	}
}


// L1514: subtree paint-bound capability checks must share the computed
// display cascade used by analytical geometry bounds.
func TestHiddenSubtreePaintBoundsUseComputedDisplay(t *testing.T) {
	cases := []struct {
		name string
		style string
		inline string
	}{
		{
			name: "stylesheet selector",
			style: "#target { display: none }",
		},
		{
			name: "custom property fallback",
			inline: "display:var(--missing, none)",
		},
		{
			name: "nested custom property",
			inline: "--hidden:none; display:var(--missing, var(--hidden))",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inline := ""
			if tc.inline != "" {
				inline = " style=\"" + tc.inline + "\""
			}
			markup := "<svg xmlns=\"http://www.w3.org/2000/svg\"><style>" + tc.style + "</style>" +
				"<g id=\"target\"" + inline + "><foreignObject width=\"10\" height=\"10\"/></g></svg>"
			root, err := parseSVG(strings.NewReader(markup))
			if err != nil {
				t.Fatalf("parseSVG() error = %v", err)
			}
			var target *svgNode
			var find func(*svgNode)
			find = func(n *svgNode) {
				if n == nil || target != nil {
					return
				}
				if n.attrs["id"] == "target" {
					target = n
					return
				}
				for _, child := range n.children {
					find(child)
				}
			}
			find(root)
			if target == nil {
				t.Fatal("target group not found")
			}
			parent := svgStyle{fontSize: 16}
			if !svgNodeDisplayNone(target, parent) {
				t.Fatal("test setup: target should compute to display:none")
			}
			if !svgSubtreeHasGeometryOnlyPaintBounds(target, parent) {
				t.Fatal("hidden subtree should not require non-geometric paint bounds")
			}
			if !svgSubtreeHasSupportedPaintBounds(target, parent, nil, nil) {
				t.Fatal("hidden subtree should be accepted by supported paint-bounds check")
			}
		})
	}
}


// L1515: the raster traversal must use the same computed display predicate
// as analytical bounds and paint-bound eligibility.
func TestRenderNodeSkipsComputedHiddenSubtree(t *testing.T) {
	cases := []struct {
		name string
		style string
	}{
		{name: "inline display none", style: "display:none"},
		{name: "var fallback", style: "display:var(--missing, none)"},
		{name: "nested var fallback", style: "--hidden:none; display:var(--missing, var(--hidden))"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 20, 20))
			before := append([]byte(nil), dst.Pix...)
			child := &svgNode{name: "foreignObject", attrs: map[string]string{
				"width": "10", "height": "10",
			}}
			target := &svgNode{name: "g", attrs: map[string]string{
				"style": tc.style,
			}, children: []*svgNode{child}}
			child.parent = target
			budget := &temporarySurfaceBudget{viewportWidth: 20, viewportHeight: 20}
			err := renderNode(dst, target, svgStyle{
				fill: color.Black, currentColor: color.Black, visibility: "visible",
				strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
				lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
			}, identity(), nil, nil, nil, make(map[string]bool), make(map[string]bool), budget)
			if err != nil {
				t.Fatalf("renderNode() error = %v, want nil for hidden subtree", err)
			}
			if !bytes.Equal(dst.Pix, before) {
				t.Fatal("hidden subtree changed destination pixels")
			}
			if budget.usedPixels != 0 {
				t.Fatalf("hidden subtree allocated temporary pixels: %d", budget.usedPixels)
			}
		})
	}
}


// L1516: a display:none clipPath is not an empty clip; it is absent from
// the rendering tree, so the target must render without that clipping effect.
func TestDisplayNoneClipPathDoesNotSuppressTarget(t *testing.T) {
	cases := []struct {
		name string
		style string
	}{
		{name: "stylesheet display none", style: "#clip { display:none }"},
		{name: "custom property fallback", style: "#clip { display:var(--missing, none) }"},
		{name: "inherited custom property fallback", style: "svg { --clip-display:none } #clip { display:var(--clip-display) }"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
				<style>` + tc.style + `</style>
				<defs><clipPath id="clip"><rect width="2" height="2"/></clipPath></defs>
				<rect width="20" height="12" fill="red" clip-path="url(#clip)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 20, Height: 12})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			for _, point := range [][2]int{{1,1},{10,6},{18,10}} {
				got := color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA)
				if got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240 {
					t.Errorf("target pixel %v = %#v, want opaque red because clipPath is display:none", point, got)
				}
			}
		})
	}
}


// L1518: referenced roots use the same stylesheet/custom-property display
// computation as ordinary descendants, including through nested use instances.
func TestUseInstanceGeometrySkipsComputedHiddenReferencedRoots(t *testing.T) {
	cases := []struct {
		name string
		rootAttrs string
		style string
		groupAttrs string
	}{
		{name: "inline display none", groupAttrs: `style="display:none"`},
		{name: "stylesheet display none", style: `#hidden { display:none }`},
		{name: "stylesheet custom-property fallback", style: `#hidden { display:var(--missing, none) }`},
		{name: "inherited custom property", rootAttrs: `style="--hidden-display:none"`, style: `#hidden { display:var(--hidden-display) }`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rootAttrs := ""
			if tc.rootAttrs != "" { rootAttrs = " " + tc.rootAttrs }
			style := ""
			if tc.style != "" { style = "<style>" + tc.style + "</style>" }
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30"` + rootAttrs + `>` + style + `
				<defs>
					<g id="hidden" ` + tc.groupAttrs + `><rect width="20" height="10"/></g>
					<use id="nested" href="#hidden"/>
				</defs>
				<use id="direct-instance" href="#hidden" x="5" y="4"/>
				<use id="nested-instance" href="#nested" x="15" y="8"/>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			var defs *svgNode
			instances := make([]*svgNode, 0, 2)
			for _, child := range root.children {
				if child.name == "defs" { defs = child }
				if child.name == "use" { instances = append(instances, child) }
			}
			if defs == nil || len(defs.children) < 2 || len(instances) != 2 {
				t.Fatal("test setup: defs or use instances not found")
			}
			ids := map[string]*svgNode{"hidden": defs.children[0], "nested": defs.children[1]}
			for _, instance := range []struct{name string; node *svgNode}{
				{name:"direct use", node:instances[0]},
				{name:"nested use", node:instances[1]},
			} {
				t.Run(instance.name, func(t *testing.T) {
					bounds, boundsErr := nodeGeometryBoundsWithViewport(instance.node, ids, make(map[string]bool), 40, 30, 16, 16, nil)
					if boundsErr != nil { t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", boundsErr) }
					if bounds.valid { t.Fatalf("hidden referenced instance bounds = %#v, want empty", bounds) }
				})
			}
			img, err := Render([]byte(src), Options{Width:40, Height:30})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			for _, point := range [][2]int{{7,6},{17,10},{25,15}} {
				if got := color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA); got.A != 0 {
					t.Errorf("hidden use pixel %v = %#v, want transparent", point, got)
				}
			}
		})
	}
}


// L1519: objectBoundingBox clip geometry for a use instance must map to the
// referenced instance's local bounding box, including nested use x/y placement.
func TestObjectBoundingBoxClipPathMapsUseInstanceBounds(t *testing.T) {
	cases := []struct {
		name string
		defs string
		target string
		inside [2]int
		outside [2]int
	}{
		{
			name: "direct use instance",
			defs: `<rect id="shape" width="20" height="10"/>`,
			target: `<use href="#shape" x="10" y="5" clip-path="url(#half)"/>`,
			inside: [2]int{15,8}, outside: [2]int{25,8},
		},
		{
			name: "referenced group and use transforms",
			defs: `<g id="shape" transform="translate(3 2)"><rect width="20" height="10"/></g>`,
			target: `<use href="#shape" x="10" y="5" transform="translate(2 1)" clip-path="url(#half)"/>`,
			inside: [2]int{20,11}, outside: [2]int{30,11},
		},
		{
			name: "symbol viewBox instance",
			defs: `<symbol id="shape" viewBox="0 0 10 10" preserveAspectRatio="none"><rect width="10" height="10"/></symbol>`,
			target: `<use href="#shape" x="5" y="3" width="20" height="10" clip-path="url(#half)"/>`,
			inside: [2]int{10,8}, outside: [2]int{20,8},
		},
		{
			name: "referenced svg viewport instance",
			defs: `<svg id="shape" viewBox="0 0 10 10" preserveAspectRatio="none"><rect width="10" height="10"/></svg>`,
			target: `<use href="#shape" x="5" y="3" width="20" height="10" clip-path="url(#half)"/>`,
			inside: [2]int{10,8}, outside: [2]int{20,8},
		},
		{
			name: "referenced svg viewport meet aligned to minimum",
			defs: `<svg id="shape" viewBox="0 0 10 10" preserveAspectRatio="xMinYMin meet"><rect width="10" height="10"/></svg>`,
			target: `<use href="#shape" x="5" y="3" width="20" height="10" clip-path="url(#half)"/>`,
			inside: [2]int{7, 8}, outside: [2]int{12, 8},
		},
		{
			name: "referenced svg viewport meet aligned to maximum",
			defs: `<svg id="shape" viewBox="0 0 10 10" preserveAspectRatio="xMaxYMax meet"><rect width="10" height="10"/></svg>`,
			target: `<use href="#shape" x="5" y="3" width="20" height="10" clip-path="url(#half)"/>`,
			inside: [2]int{17, 8}, outside: [2]int{22, 8},
		},
		{
			name: "referenced svg viewport meet aligned vertically to minimum",
			defs: `<svg id="shape" viewBox="0 0 10 10" preserveAspectRatio="xMinYMin meet"><rect width="10" height="10"/></svg>`,
			target: `<use href="#shape" x="10" y="0" width="10" height="20" clip-path="url(#half)"/>`,
			inside: [2]int{12, 3}, outside: [2]int{12, 12},
		},
		{
			name: "referenced svg viewport meet aligned vertically to maximum",
			defs: `<svg id="shape" viewBox="0 0 10 10" preserveAspectRatio="xMaxYMax meet"><rect width="10" height="10"/></svg>`,
			target: `<use href="#shape" x="10" y="0" width="10" height="20" clip-path="url(#half)"/>`,
			inside: [2]int{12, 18}, outside: [2]int{12, 8},
		},
		{
			name: "referenced svg viewport slice aligned to minimum",
			defs: `<svg id="shape" viewBox="0 0 10 10" preserveAspectRatio="xMinYMin slice"><rect width="10" height="10"/></svg>`,
			target: `<use href="#shape" x="5" y="3" width="20" height="10" clip-path="url(#half)"/>`,
			inside: [2]int{10, 8}, outside: [2]int{20, 8},
		},
		{
			name: "referenced svg viewport slice aligned to maximum",
			defs: `<svg id="shape" viewBox="0 0 10 10" preserveAspectRatio="xMaxYMax slice"><rect width="10" height="10"/></svg>`,
			target: `<use href="#shape" x="5" y="3" width="20" height="10" clip-path="url(#half)"/>`,
			inside: [2]int{10, 8}, outside: [2]int{20, 8},
		},
		{
			name: "symbol viewBox meet instance",
			defs: `<symbol id="shape" viewBox="0 0 10 10" preserveAspectRatio="xMidYMid meet"><rect width="10" height="10"/></symbol>`,
			target: `<use href="#shape" x="5" y="3" width="20" height="10" clip-path="url(#half)"/>`,
			inside: [2]int{12,8}, outside: [2]int{18,8},
		},
		{
			name: "symbol viewBox meet aligned to minimum x",
			defs: `<symbol id="shape" viewBox="0 0 10 10" preserveAspectRatio="xMinYMin meet"><rect width="10" height="10"/></symbol>`,
			target: `<use href="#shape" x="5" y="3" width="20" height="10" clip-path="url(#half)"/>`,
			inside: [2]int{7,8}, outside: [2]int{12,8},
		},
		{
			name: "symbol viewBox meet aligned to maximum x",
			defs: `<symbol id="shape" viewBox="0 0 10 10" preserveAspectRatio="xMaxYMax meet"><rect width="10" height="10"/></symbol>`,
			target: `<use href="#shape" x="5" y="3" width="20" height="10" clip-path="url(#half)"/>`,
			inside: [2]int{17,8}, outside: [2]int{22,8},
		},
		{
			name: "symbol viewBox meet aligned to minimum y",
			defs: `<symbol id="shape" viewBox="0 0 10 10" preserveAspectRatio="xMinYMin meet"><rect width="10" height="10"/></symbol>`,
			target: `<use href="#shape" x="10" y="0" width="10" height="20" clip-path="url(#half)"/>`,
			inside: [2]int{12,3}, outside: [2]int{12,12},
		},
		{
			name: "symbol viewBox meet aligned to maximum y",
			defs: `<symbol id="shape" viewBox="0 0 10 10" preserveAspectRatio="xMaxYMax meet"><rect width="10" height="10"/></symbol>`,
			target: `<use href="#shape" x="10" y="0" width="10" height="20" clip-path="url(#half)"/>`,
			inside: [2]int{12,18}, outside: [2]int{12,8},
		},
		{
			name: "symbol viewBox slice instance",
			defs: `<symbol id="shape" viewBox="0 0 10 10" preserveAspectRatio="xMidYMid slice"><rect width="10" height="10"/></symbol>`,
			target: `<use href="#shape" x="5" y="3" width="20" height="10" clip-path="url(#half)"/>`,
			inside: [2]int{10,8}, outside: [2]int{20,8},
		},
		{
			name: "symbol viewBox slice aligned to minimum",
			defs: `<symbol id="shape" viewBox="0 0 10 10" preserveAspectRatio="xMinYMin slice"><rect width="10" height="10"/></symbol>`,
			target: `<use href="#shape" x="5" y="3" width="20" height="10" clip-path="url(#half)"/>`,
			inside: [2]int{10,8}, outside: [2]int{20,8},
		},
		{
			name: "symbol viewBox slice aligned to maximum",
			defs: `<symbol id="shape" viewBox="0 0 10 10" preserveAspectRatio="xMaxYMax slice"><rect width="10" height="10"/></symbol>`,
			target: `<use href="#shape" x="5" y="3" width="20" height="10" clip-path="url(#half)"/>`,
			inside: [2]int{10,8}, outside: [2]int{20,8},
		},
		{
			name: "nested referenced svg viewport use instance",
			defs: `<svg id="shape" viewBox="0 0 10 10" preserveAspectRatio="none"><rect width="10" height="10"/></svg><use id="inner" href="#shape" x="4" y="3" width="20" height="10"/>`,
			target: `<use href="#inner" x="10" y="5" clip-path="url(#half)"/>`,
			inside: [2]int{19, 9}, outside: [2]int{29, 9},
		},
		{
			name: "nested referenced svg viewport use with outer transform",
			defs: `<svg id="shape" viewBox="0 0 10 10" preserveAspectRatio="none"><rect width="10" height="10"/></svg><use id="inner" href="#shape" x="4" y="3" width="20" height="10"/>`,
			target: `<use href="#inner" x="10" y="5" transform="translate(2 1)" clip-path="url(#half)"/>`,
			inside: [2]int{21, 10}, outside: [2]int{31, 10},
		},
		{
			name: "nested symbol use viewport with percentage offsets",
			defs: `<symbol id="shape" viewBox="0 0 10 10" preserveAspectRatio="none"><rect width="10" height="10"/></symbol><use id="inner" href="#shape" x="10%" y="10%" width="20" height="10"/>`,
			target: `<use href="#inner" x="10" y="5" clip-path="url(#half)"/>`,
			inside: [2]int{20, 12}, outside: [2]int{30, 12},
		},
		{
			name: "nested symbol nonzero viewBox origin meet aligned minimum",
			defs: `<symbol id="shape" viewBox="5 7 10 10" preserveAspectRatio="xMinYMin meet"><rect x="5" y="7" width="10" height="10"/></symbol><use id="inner" href="#shape" x="10%" y="10%" width="20" height="10"/>`,
			target: `<use href="#inner" x="10" y="5" clip-path="url(#half)"/>`,
			inside: [2]int{16, 12}, outside: [2]int{21, 12},
		},
		{
			name: "nested symbol nonzero viewBox origin meet aligned maximum",
			defs: `<symbol id="shape" viewBox="5 7 10 10" preserveAspectRatio="xMaxYMax meet"><rect x="5" y="7" width="10" height="10"/></symbol><use id="inner" href="#shape" x="10%" y="10%" width="20" height="10"/>`,
			target: `<use href="#inner" x="10" y="5" clip-path="url(#half)"/>`,
			inside: [2]int{26, 12}, outside: [2]int{31, 12},
		},
		{
			name: "nested symbol nonzero viewBox origin slice aligned minimum",
			defs: `<symbol id="shape" viewBox="5 7 10 10" preserveAspectRatio="xMinYMin slice"><rect x="5" y="7" width="10" height="10"/></symbol><use id="inner" href="#shape" x="10%" y="10%" width="20" height="10"/>`,
			target: `<use href="#inner" x="10" y="5" clip-path="url(#half)"/>`,
			inside: [2]int{16, 12}, outside: [2]int{21, 12},
		},
		{
			name: "nested symbol nonzero viewBox origin slice aligned maximum",
			defs: `<symbol id="shape" viewBox="5 7 10 10" preserveAspectRatio="xMaxYMax slice"><rect x="5" y="7" width="10" height="10"/></symbol><use id="inner" href="#shape" x="10%" y="10%" width="20" height="10"/>`,
			target: `<use href="#inner" x="10" y="5" clip-path="url(#half)"/>`,
			inside: [2]int{16, 12}, outside: [2]int{21, 12},
		},
		{
			name: "nested symbol nonzero viewBox origin none with outer transform",
			defs: `<symbol id="shape" viewBox="5 7 10 10" preserveAspectRatio="none"><rect x="5" y="7" width="10" height="10"/></symbol><use id="inner" href="#shape" x="10%" y="10%" width="20" height="10"/>`,
			target: `<use href="#inner" x="10" y="5" transform="translate(2 1)" clip-path="url(#half)"/>`,
			inside: [2]int{20, 12}, outside: [2]int{28, 12},
		},
		{
			name: "nested symbol nonzero viewBox origin none with negative inner offsets",
			defs: `<symbol id="shape" viewBox="5 7 10 10" preserveAspectRatio="none"><rect x="5" y="7" width="10" height="10"/></symbol><use id="inner" href="#shape" x="-10%" y="-10%" width="20" height="10"/>`,
			target: `<use href="#inner" x="10" y="5" transform="translate(2 1)" clip-path="url(#half)"/>`,
			inside: [2]int{12, 8}, outside: [2]int{19, 8},
		},
		{
			name: "nested symbol nonzero viewBox origin none with outer scale",
			defs: `<symbol id="shape" viewBox="5 7 10 10" preserveAspectRatio="none"><rect x="5" y="7" width="10" height="10"/></symbol><use id="inner" href="#shape" x="10%" y="10%" width="20" height="10"/>`,
			target: `<use href="#inner" x="10" y="5" transform="translate(2 1) scale(1.2)" clip-path="url(#half)"/>`,
			inside: [2]int{25, 12}, outside: [2]int{34, 12},
		},
		{
			name: "nested symbol nonzero viewBox origin none with outer quarter turn",
			defs: `<symbol id="shape" viewBox="5 7 10 10" preserveAspectRatio="none"><rect x="5" y="7" width="10" height="10"/></symbol><use id="inner" href="#shape" x="10%" y="10%" width="20" height="10"/>`,
			target: `<use href="#inner" x="10" y="5" transform="translate(30 0) rotate(90)" clip-path="url(#half)"/>`,
			inside: [2]int{18, 18}, outside: [2]int{18, 29},
		},
		{
			name: "nested symbol nonzero viewBox origin none with quarter turn and scale",
			defs: `<symbol id="shape" viewBox="5 7 10 10" preserveAspectRatio="none"><rect x="5" y="7" width="10" height="10"/></symbol><use id="inner" href="#shape" x="10%" y="10%" width="20" height="10"/>`,
			target: `<use href="#inner" x="10" y="5" transform="translate(30 0) rotate(90) scale(0.5 1)" clip-path="url(#half)"/>`,
			inside: [2]int{18, 9}, outside: [2]int{18, 15},
		},
		{
			name: "nested symbol nonzero viewBox origin none with arbitrary rotation",
			defs: `<symbol id="shape" viewBox="5 7 10 10" preserveAspectRatio="none"><rect x="5" y="7" width="10" height="10"/></symbol><use id="inner" href="#shape" x="10%" y="10%" width="20" height="10"/>`,
			target: `<use href="#inner" x="10" y="5" transform="translate(5 0) rotate(30)" clip-path="url(#half)"/>`,
			inside: [2]int{14, 21}, outside: [2]int{23, 27},
		},
		{
			name: "nested use instance",
			defs: `<rect id="shape" width="20" height="10"/><use id="inner" href="#shape" x="4" y="3"/>`,
			target: `<use href="#inner" x="10" y="5" clip-path="url(#half)"/>`,
			inside: [2]int{19,11}, outside: [2]int{29,11},
		},
		{
			name: "nested use with outer transform",
			defs: `<rect id="shape" width="20" height="10"/><use id="inner" href="#shape" x="4" y="3"/>`,
			target: `<use href="#inner" x="10" y="5" transform="translate(2 1)" clip-path="url(#half)"/>`,
			inside: [2]int{20,11}, outside: [2]int{30,11},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40">
				<defs>` + tc.defs + `
					<clipPath id="half" clipPathUnits="objectBoundingBox"><rect x="0" y="0" width="0.5" height="1"/></clipPath>
				</defs>
				` + tc.target + `
			</svg>`
			img, err := Render([]byte(src), Options{Width:40, Height:40})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			for _, point := range [][2]int{tc.inside} {
				if got := color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA); got.A == 0 {
					t.Errorf("inside clip pixel %v is transparent, want painted", point)
				}
			}
			for _, point := range [][2]int{tc.outside} {
				if got := color.NRGBAModel.Convert(img.At(point[0],point[1])).(color.NRGBA); got.A != 0 {
					t.Errorf("outside clip pixel %v = %#v, want transparent", point, got)
				}
			}
		})
	}
	t.Run("degenerate referenced geometry", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			shape string
		}{
			{name: "zero width", shape: `<rect id="shape" width="0" height="10" fill="red"/>`},
			{name: "zero height", shape: `<rect id="shape" width="10" height="0" fill="red"/>`},
		} {
			t.Run(tc.name, func(t *testing.T) {
				src := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
					<defs>` + tc.shape + `
						<clipPath id="half" clipPathUnits="objectBoundingBox"><rect width="0.5" height="1"/></clipPath>
					</defs><use href="#shape" clip-path="url(#half)"/>
				</svg>`
				img, err := Render([]byte(src), Options{Width: 20, Height: 12})
				if err != nil {
					t.Fatalf("Render() error = %v", err)
				}
				for y := 0; y < 12; y++ {
					for x := 0; x < 20; x++ {
						if got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); got.A != 0 {
							t.Fatalf("pixel (%d,%d) = %#v, want transparent for %s object bbox", x, y, got, tc.name)
						}
					}
				}
			})
		}
	})

}

// L1539: non-commuting affine transform-list operations retain SVG matrix
// order while objectBoundingBox clipping is evaluated in the transformed
// instance. The rectangle center (10,10) maps to approximately (48.25,34).
func TestSVGTransformListSkewRotationScaleWithObjectBoundingBoxClip(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs><clipPath id="inner" clipPathUnits="objectBoundingBox">
			<rect x="0.1" y="0.1" width="0.8" height="0.8"/>
		</clipPath></defs>
		<rect x="0" y="0" width="20" height="20" fill="red"
			clip-path="url(#inner)"
			transform="translate(40 20) rotate(30) skewX(15) scale(1.2 0.8)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	center := color.NRGBAModel.Convert(img.At(48, 34)).(color.NRGBA)
	if center.R < 200 || center.G > 30 || center.B > 30 || center.A < 240 {
		t.Errorf("transformed clipped center = %#v, want opaque red", center)
	}
	if got := img.RGBAAt(10, 10); got != (color.RGBA{}) {
		t.Errorf("untransformed location = %#v, want transparent", got)
	}
}

// L1540: skewY participates in a non-commuting transform list before rotation
// and translation. The rectangle center (10,10) maps near (44.2,36.7).
func TestSVGTransformListSkewYRotationScaleWithObjectBoundingBoxClip(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs><clipPath id="inner" clipPathUnits="objectBoundingBox">
			<rect x="0.1" y="0.1" width="0.8" height="0.8"/>
		</clipPath></defs>
		<rect x="0" y="0" width="20" height="20" fill="blue"
			clip-path="url(#inner)"
			transform="translate(40 20) rotate(30) skewY(20) scale(1.2 0.8)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	center := color.NRGBAModel.Convert(img.At(44, 37)).(color.NRGBA)
	if center.B < 200 || center.R > 30 || center.G > 30 || center.A < 240 {
		t.Errorf("transformed clipped center = %#v, want opaque blue", center)
	}
	if got := img.RGBAAt(10, 10); got != (color.RGBA{}) {
		t.Errorf("untransformed location = %#v, want transparent", got)
	}
}

// L1541: both skew axes compose around the fill-box center before the outer
// translation. The center pivot remains at (50,30), including object-bbox clip.
func TestSVGTransformListBothSkewsAroundFillBoxOriginWithObjectBoundingBoxClip(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs><clipPath id="inner" clipPathUnits="objectBoundingBox">
			<rect x="0.1" y="0.1" width="0.8" height="0.8"/>
		</clipPath></defs>
		<rect x="0" y="0" width="20" height="20" fill="green"
			clip-path="url(#inner)"
			transform="translate(40 20) rotate(30) skewX(15) skewY(20) scale(1.2 0.8)"
			style="transform-origin: 50% 50%; transform-box: fill-box"/>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	pivot := color.NRGBAModel.Convert(img.At(50, 30)).(color.NRGBA)
	if pivot.G < 100 || pivot.R > 40 || pivot.B > 40 || pivot.A < 240 {
		t.Errorf("transformed fill-box pivot = %#v, want opaque green", pivot)
	}
	if got := img.RGBAAt(10, 10); got != (color.RGBA{}) {
		t.Errorf("untransformed location = %#v, want transparent", got)
	}
}

// L1542: nested use instances accumulate each instance's x/y placement and
// transform without leaking either transform into the referenced definition.
func TestNestedUseInstancesComposeUseXYAndTranslateTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
		<defs>
			<g id="leaf"><rect width="10" height="10" fill="red"/></g>
			<use id="inner" href="#leaf" x="5" y="5" transform="translate(10 0)"/>
		</defs>
		<use href="#inner" x="30" y="10" transform="translate(5 0)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 60})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(55, 20); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("nested use interior pixel = %#v, want opaque red", got)
	}
	for _, point := range [][2]int{{5, 5}, {35, 15}, {45, 20}, {65, 20}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("unexpected pixel at %v = %#v, want transparent", point, got)
		}
	}
}

// L1543: transformed userSpaceOnUse clip geometry includes pixels whose centers
// lie inside its edge and excludes the immediately adjacent outside pixels.
func TestTransformedClipPathIncludesAndExcludesBoundaryAdjacentPixels(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<clipPath id="window" clipPathUnits="userSpaceOnUse" transform="translate(2 1)">
				<rect x="2" y="2" width="4" height="4"/>
			</clipPath>
		</defs>
		<rect width="12" height="12" fill="red" clip-path="url(#window)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 12})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{4, 3}, {7, 3}, {4, 6}, {7, 6}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("inside clip pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{3, 4}, {8, 4}, {5, 2}, {5, 7}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("outside clip pixel %v = %#v, want transparent", point, got)
		}
	}
}

// L1544: a nested svg establishes its own viewBox viewport before the
// element-level translation is applied to that nested coordinate system.
func TestNestedSVGViewportWithViewBoxAndElementTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<svg x="10" y="10" width="40" height="40" viewBox="0 0 20 20"
			preserveAspectRatio="none" transform="translate(5 0)">
			<rect x="0" y="0" width="5" height="5" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{16, 11}, {24, 19}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("nested viewport interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{11, 11}, {14, 11}, {26, 19}, {16, 21}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("outside nested viewport geometry at %v = %#v, want transparent", point, got)
		}
	}
}

// L1545: nested use instances compose rotation and non-uniform scale at
// separate levels, while the referenced geometry retains its local clip.
func TestNestedUseInstancesComposeRotationScaleAndClip(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100">
		<defs>
			<clipPath id="local"><rect x="0" y="0" width="10" height="10"/></clipPath>
			<g id="shape"><rect x="0" y="0" width="16" height="16" fill="blue" clip-path="url(#local)"/></g>
			<use id="scaled" href="#shape" transform="scale(2 1)"/>
		</defs>
		<use href="#scaled" x="30" y="20" transform="rotate(90 30 20)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 100})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{29, 21}, {29, 29}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{B: 255, A: 255}) {
			t.Errorf("nested transformed clipped pixel %v = %#v, want opaque blue", point, got)
		}
	}
	for _, point := range [][2]int{{31, 21}, {29, 41}, {50, 20}, {19, 20}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("unexpected nested use pixel %v = %#v, want transparent", point, got)
		}
	}
}

// L1546: meet centers the viewBox content in a wider viewport, while slice
// scales to cover the viewport and crops the excess along the other axis.
func TestNestedSVGViewportMeetAndSliceAlignment(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="40">
		<svg x="0" y="0" width="40" height="20" viewBox="0 0 10 10" preserveAspectRatio="xMidYMid meet">
			<rect x="0" y="0" width="5" height="5" fill="red"/>
		</svg>
		<svg x="50" y="0" width="40" height="20" viewBox="0 0 10 10" preserveAspectRatio="xMidYMid slice">
			<rect x="0" y="0" width="5" height="5" fill="blue"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 40})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{15, 5}, {25, 5}, {55, 5}} {
		got := img.RGBAAt(point[0], point[1])
		want := color.RGBA{R: 255, A: 255}
		if point[0] >= 50 {
			want = color.RGBA{B: 255, A: 255}
		}
		if got != want {
			t.Errorf("aligned nested viewport pixel %v = %#v, want %#v", point, got, want)
		}
	}
	for _, point := range [][2]int{{5, 5}, {35, 5}, {55, 15}, {75, 5}, {45, 5}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("misaligned nested viewport pixel %v = %#v, want transparent", point, got)
		}
	}
}

// L1547: descendants extending beyond a nested svg viewport must be clipped
// at the viewport boundary even when their own geometry continues outside.
func TestNestedSVGViewportClipsOverflowingDescendants(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="60" height="40">
		<svg x="10" y="10" width="20" height="20" viewBox="0 0 20 20" overflow="hidden">
			<rect x="12" y="4" width="16" height="12" fill="green"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 60, Height: 40})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{22, 15}, {29, 15}, {22, 21}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{G: 128, A: 255}) && got != (color.RGBA{G: 255, A: 255}) {
			t.Errorf("inside nested viewport pixel %v = %#v, want opaque green", point, got)
		}
	}
	for _, point := range [][2]int{{30, 15}, {31, 15}, {22, 22}, {9, 15}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("overflow outside nested viewport at %v = %#v, want transparent", point, got)
		}
	}
}

// L1548: xMinYMin and xMaxYMax select opposite corners for meet letterboxing.
func TestNestedSVGViewportMinAndMaxMeetAlignment(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="30">
		<svg x="0" y="0" width="40" height="20" viewBox="0 0 10 10" preserveAspectRatio="xMinYMin meet">
			<rect x="0" y="0" width="5" height="5" fill="red"/>
		</svg>
		<svg x="50" y="0" width="40" height="20" viewBox="0 0 10 10" preserveAspectRatio="xMaxYMax meet">
			<rect x="0" y="0" width="5" height="5" fill="blue"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 30})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{5, 5}, {75, 5}} {
		want := color.RGBA{R: 255, A: 255}
		if point[0] > 50 {
			want = color.RGBA{B: 255, A: 255}
		}
		if got := img.RGBAAt(point[0], point[1]); got != want {
			t.Errorf("aligned nested viewport pixel %v = %#v, want %#v", point, got, want)
		}
	}
	for _, point := range [][2]int{{15, 5}, {5, 15}, {55, 5}, {75, 15}, {65, 5}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("letterbox or unaligned pixel %v = %#v, want transparent", point, got)
		}
	}
}

// L1549: a fractional nested viewport edge must partially cover the boundary
// pixel rather than making a binary pixel-center inclusion decision.
func TestNestedSVGViewportFractionalBoundaryUsesPartialCoverage(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30">
		<svg x="10.25" y="5" width="10" height="10" overflow="hidden">
			<rect x="-10" y="0" width="30" height="10" fill="red"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 30})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	boundary := color.NRGBAModel.Convert(img.At(10, 10)).(color.NRGBA)
	if boundary.R != 255 || boundary.G != 0 || boundary.B != 0 || boundary.A < 160 || boundary.A > 220 {
		t.Errorf("fractional viewport boundary pixel = %#v, want partially covered red", boundary)
	}
	if got := img.RGBAAt(11, 10); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("interior viewport pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(9, 10); got != (color.RGBA{}) {
		t.Errorf("outside viewport pixel = %#v, want transparent", got)
	}
}

// L1550: transformed nested viewport edges retain fractional coverage after
// inverse-mapping device samples through rotation and skew transforms.
func TestNestedSVGViewportRotatedAndSkewedEdgesUsePartialCoverage(t *testing.T) {
	for _, tc := range []struct {
		name      string
		transform string
	}{
		{name: "rotation", transform: "rotate(20 25 20)"},
		{name: "skew", transform: "skewX(20)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="70" height="55">
				<svg x="15" y="10" width="20" height="20" overflow="hidden" transform="` + tc.transform + `">
					<rect x="-10" y="0" width="30" height="20" fill="red"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 70, Height: 55})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			partial, opaque := 0, 0
			for y := 0; y < img.Bounds().Dy(); y++ {
				for x := 0; x < img.Bounds().Dx(); x++ {
					got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
					if got.A == 0 {
						continue
					}
					if got.R != 255 || got.G != 0 || got.B != 0 {
						t.Fatalf("unexpected transformed viewport color at (%d,%d): %#v", x, y, got)
					}
					if got.A > 0 && got.A < 255 {
						partial++
					}
					if got.A == 255 {
						opaque++
					}
				}
			}
			if partial == 0 {
				t.Errorf("transformed viewport has no partially covered edge pixels")
			}
			if opaque == 0 {
				t.Errorf("transformed viewport has no fully covered interior pixels")
			}
		})
	}
}

// L1551: nested SVG viewport overflow defaults to clipping, while explicit
// visible and auto values allow descendants to paint outside the viewport.
func TestNestedSVGViewportOverflowDefaultAndVisibleValues(t *testing.T) {
	for _, tc := range []struct {
		name       string
		overflow   string
		wantOutside bool
	}{
		{name: "default", overflow: "", wantOutside: false},
		{name: "visible", overflow: "visible", wantOutside: true},
		{name: "auto", overflow: "auto", wantOutside: true},
		{name: "hidden", overflow: "hidden", wantOutside: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			overflowAttr := ""
			if tc.overflow != "" {
				overflowAttr = ` overflow="` + tc.overflow + `"`
			}
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30">
				<svg x="10" y="5" width="10" height="10"` + overflowAttr + `>
					<rect x="0" y="0" width="20" height="10" fill="red"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 30})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if got := img.RGBAAt(15, 10); got != (color.RGBA{R: 255, A: 255}) {
				t.Errorf("inside viewport pixel = %#v, want opaque red", got)
			}
			outside := img.RGBAAt(22, 10)
			if tc.wantOutside {
				if outside != (color.RGBA{R: 255, A: 255}) {
					t.Errorf("outside viewport pixel = %#v, want opaque red for overflow=%q", outside, tc.overflow)
				}
			} else if outside != (color.RGBA{}) {
				t.Errorf("outside viewport pixel = %#v, want transparent for overflow=%q", outside, tc.overflow)
			}
		})
	}
}

// L1552: CSS declarations and CSS-wide overflow keywords resolve before
// nested viewport clipping is selected; inherit uses the parent computed value.
func TestNestedSVGViewportOverflowCSSDeclarationsAndWideKeywords(t *testing.T) {
	for _, tc := range []struct {
		name          string
		rootOverflow  string
		childOverflow string
		wantOutside   bool
	}{
		{name: "style-visible", childOverflow: `style="overflow: visible"`, wantOutside: true},
		{name: "style-hidden", childOverflow: `style="overflow: hidden"`, wantOutside: false},
		{name: "initial", childOverflow: `overflow="initial"`, wantOutside: true},
		{name: "unset", childOverflow: `overflow="unset"`, wantOutside: true},
		{name: "inherit-visible", rootOverflow: `overflow="visible"`, childOverflow: `overflow="inherit"`, wantOutside: true},
		{name: "inherit-hidden", rootOverflow: `overflow="hidden"`, childOverflow: `overflow="inherit"`, wantOutside: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rootAttr := ""
			if tc.rootOverflow != "" {
				rootAttr = " " + tc.rootOverflow
			}
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30"` + rootAttr + `>
				<svg x="10" y="5" width="10" height="10" ` + tc.childOverflow + `>
					<rect x="0" y="0" width="20" height="10" fill="blue"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 30})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			outside := img.RGBAAt(22, 10)
			if tc.wantOutside {
				if outside != (color.RGBA{B: 255, A: 255}) {
					t.Errorf("outside viewport pixel = %#v, want opaque blue", outside)
				}
			} else if outside != (color.RGBA{}) {
				t.Errorf("outside viewport pixel = %#v, want transparent", outside)
			}
		})
	}
}

// L1553: invalid overflow values use the property's initial visible value;
// var() fallback and custom-property substitution are resolved before clipping.
func TestNestedSVGViewportOverflowInvalidValuesAndVarFallback(t *testing.T) {
	for _, tc := range []struct {
		name        string
		attributes  string
		wantOutside bool
	}{
		{name: "invalid-presentation-value", attributes: `overflow="sideways"`, wantOutside: true},
		{name: "invalid-inline-value", attributes: `style="overflow: sideways"`, wantOutside: true},
		{name: "unresolved-var-without-fallback", attributes: `overflow="var(--missing)"`, wantOutside: true},
		{name: "unresolved-var-hidden-fallback", attributes: `overflow="var(--missing, hidden)"`, wantOutside: false},
		{name: "custom-property-visible", attributes: `style="--viewport-overflow: visible; overflow: var(--viewport-overflow)"`, wantOutside: true},
		{name: "custom-property-hidden", attributes: `style="--viewport-overflow: hidden; overflow: var(--viewport-overflow)"`, wantOutside: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30">
				<svg x="10" y="5" width="10" height="10" ` + tc.attributes + `>
					<rect x="0" y="0" width="20" height="10" fill="green"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 30})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			outside := img.RGBAAt(22, 10)
			if tc.wantOutside {
				if outside != (color.RGBA{G: 128, A: 255}) && outside != (color.RGBA{G: 255, A: 255}) {
					t.Errorf("outside viewport pixel = %#v, want opaque green", outside)
				}
			} else if outside != (color.RGBA{}) {
				t.Errorf("outside viewport pixel = %#v, want transparent", outside)
			}
		})
	}
}

// L1554: author stylesheet and inline overflow declarations participate in
// the cascade above presentation attributes on nested SVG viewport elements.
func TestNestedSVGViewportOverflowStylesheetCascadeAdditionalCases(t *testing.T) {
	for _, tc := range []struct {
		name        string
		css         string
		attributes  string
		wantOutside bool
	}{
		{name: "stylesheet-overrides-presentation-hidden", css: `svg.viewport { overflow: visible; }`, attributes: `class="viewport" overflow="hidden"`, wantOutside: true},
		{name: "stylesheet-overrides-presentation-visible", css: `svg.viewport { overflow: hidden; }`, attributes: `class="viewport" overflow="visible"`, wantOutside: false},
		{name: "inline-overrides-stylesheet", css: `svg.viewport { overflow: hidden; }`, attributes: `class="viewport" style="overflow: visible"`, wantOutside: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30">
				<style>` + tc.css + `</style>
				<svg class="viewport" x="10" y="5" width="10" height="10" ` + strings.TrimPrefix(tc.attributes, `class="viewport" `) + `>
					<rect x="0" y="0" width="20" height="10" fill="blue"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 30})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			outside := img.RGBAAt(22, 10)
			if tc.wantOutside {
				if outside != (color.RGBA{B: 255, A: 255}) {
					t.Errorf("outside viewport pixel = %#v, want opaque blue", outside)
				}
			} else if outside != (color.RGBA{}) {
				t.Errorf("outside viewport pixel = %#v, want transparent", outside)
			}
		})
	}
}

// L1555: important declarations outrank normal declarations and presentation
// hints; inline important declarations retain their higher author priority.
func TestNestedSVGViewportOverflowImportantCascade(t *testing.T) {
	for _, tc := range []struct {
		name        string
		css         string
		inline      string
		presentation string
		wantOutside bool
	}{
		{name: "stylesheet-important-over-presentation", css: `svg.viewport { overflow: visible !important; }`, presentation: `overflow="hidden"`, wantOutside: true},
		{name: "stylesheet-important-over-inline-normal", css: `svg.viewport { overflow: hidden !important; }`, inline: `style="overflow: visible"`, wantOutside: false},
		{name: "inline-important-over-stylesheet-important", css: `svg.viewport { overflow: hidden !important; }`, inline: `style="overflow: visible !important"`, wantOutside: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			presentation := ""
			if tc.presentation != "" { presentation = " " + tc.presentation }
			inline := ""
			if tc.inline != "" { inline = " " + tc.inline }
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30">
				<style>` + tc.css + `</style>
				<svg class="viewport" x="10" y="5" width="10" height="10"` + presentation + inline + `>
					<rect x="0" y="0" width="20" height="10" fill="purple"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 30})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			outside := img.RGBAAt(22, 10)
			if tc.wantOutside {
				if outside != (color.RGBA{R: 128, B: 128, A: 255}) {
					t.Errorf("outside viewport pixel = %#v, want opaque purple", outside)
				}
			} else if outside != (color.RGBA{}) {
				t.Errorf("outside viewport pixel = %#v, want transparent", outside)
			}
		})
	}
}

// L1556: viewBox meet/slice mapping and overflow clipping are independent:
// slice content outside the nested viewport is clipped only when overflow
// computes to a clipping value, while visible permits that content to paint.
func TestNestedSVGViewportOverflowWithPreserveAspectRatio(t *testing.T) {
	for _, tc := range []struct {
		name        string
		preserve    string
		overflow    string
		outsideX    int
		outsideY    int
		wantOutside bool
	}{
		{name: "slice-hidden", preserve: "xMidYMid slice", overflow: "hidden", outsideX: 22, outsideY: 10, wantOutside: false},
		{name: "slice-visible", preserve: "xMidYMid slice", overflow: "visible", outsideX: 22, outsideY: 10, wantOutside: true},
		{name: "meet-hidden", preserve: "xMidYMid meet", overflow: "hidden", outsideX: 22, outsideY: 10, wantOutside: false},
		{name: "meet-visible", preserve: "xMidYMid meet", overflow: "visible", outsideX: 22, outsideY: 10, wantOutside: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="30">
				<svg x="10" y="5" width="10" height="10" viewBox="0 0 20 10"
					preserveAspectRatio="` + tc.preserve + `" overflow="` + tc.overflow + `">
					<rect x="0" y="0" width="40" height="10" fill="orange"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 50, Height: 30})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			outside := img.RGBAAt(tc.outsideX, tc.outsideY)
			if tc.wantOutside {
				if outside.A == 0 || outside.R != 255 || outside.G != 165 {
					t.Errorf("outside viewport pixel (%d,%d) = %#v, want orange paint", tc.outsideX, tc.outsideY, outside)
				}
			} else if outside != (color.RGBA{}) {
				t.Errorf("outside viewport pixel (%d,%d) = %#v, want transparent", tc.outsideX, tc.outsideY, outside)
			}
		})
	}
}

// L1557: overflow clipping follows the transformed nested viewport rather
// than its pre-transform axis-aligned bounds for rotation and skew.
func TestNestedSVGViewportOverflowWithRotationAndSkew(t *testing.T) {
	for _, transform := range []string{"rotate(25 15 15)", "skewX(20)"} {
		t.Run(transform, func(t *testing.T) {
			transformPoint := func(x, y float64) (float64, float64) {
				if strings.HasPrefix(transform, "rotate") {
					a := 25 * math.Pi / 180
					dx, dy := x-15, y-15
					return 15 + dx*math.Cos(a) - dy*math.Sin(a), 15 + dx*math.Sin(a) + dy*math.Cos(a)
				}
				return x + math.Tan(20*math.Pi/180)*y, y
			}
			polygon := [][2]float64{}
			for _, p := range [][2]float64{{10, 10}, {20, 10}, {20, 20}, {10, 20}} {
				x, y := transformPoint(p[0], p[1])
				polygon = append(polygon, [2]float64{x, y})
			}
			insideViewport := func(x, y float64) bool {
				sign := 0
				for i, a := range polygon {
					b := polygon[(i+1)%len(polygon)]
					cross := (b[0]-a[0])*(y-a[1]) - (b[1]-a[1])*(x-a[0])
					if math.Abs(cross) < 1e-9 { continue }
					current := 1
					if cross < 0 { current = -1 }
					if sign != 0 && sign != current { return false }
					sign = current
				}
				return true
			}
			render := func(overflow string) image.Image {
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="45">
					<svg x="10" y="10" width="10" height="10" transform="` + transform + `" overflow="` + overflow + `">
						<rect x="-10" y="0" width="30" height="10" fill="red"/>
					</svg>
				</svg>`)
				img, err := Render(src, Options{Width: 50, Height: 45})
				if err != nil { t.Fatalf("Render(%s) error = %v", overflow, err) }
				return img
			}
			clipped, unclipped := render("hidden"), render("visible")
			extraPaint := 0
			for y := 0; y < unclipped.Bounds().Dy(); y++ {
				for x := 0; x < unclipped.Bounds().Dx(); x++ {
					if insideViewport(float64(x)+0.5, float64(y)+0.5) { continue }
					visiblePixel := color.NRGBAModel.Convert(unclipped.At(x, y)).(color.NRGBA)
					if visiblePixel.A == 0 { continue }
					clippedPixel := color.NRGBAModel.Convert(clipped.At(x, y)).(color.NRGBA)
					if clippedPixel.A != 0 {
						t.Errorf("overflow=hidden paints outside transformed viewport at (%d,%d): %#v", x, y, clippedPixel)
						return
					}
					extraPaint++
				}
			}
			if extraPaint == 0 {
				t.Errorf("overflow=visible produced no paint outside the transformed viewport")
			}
		})
	}
}

// L1558: child clipPath geometry intersects with nested SVG viewport overflow;
// visible overflow must not disable a descendant's independent clipPath.
func TestNestedSVGViewportOverflowIntersectsChildClipPath(t *testing.T) {
	for _, tc := range []struct {
		name        string
		overflow    string
		clipWidth   string
		sampleX     int
		wantPaint   bool
	}{
		{name: "hidden-viewport-clips-wide-clipPath", overflow: "hidden", clipWidth: "30", sampleX: 22, wantPaint: false},
		{name: "visible-viewport-allows-wide-clipPath", overflow: "visible", clipWidth: "30", sampleX: 22, wantPaint: true},
		{name: "visible-overflow-still-honors-narrow-clipPath", overflow: "visible", clipWidth: "5", sampleX: 17, wantPaint: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="25">
				<defs>
					<clipPath id="childClip">
						<rect x="0" y="0" width="` + tc.clipWidth + `" height="10"/>
					</clipPath>
				</defs>
				<svg x="10" y="5" width="10" height="10" overflow="` + tc.overflow + `">
					<rect x="0" y="0" width="30" height="10" fill="red" clip-path="url(#childClip)"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 25})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			got := img.RGBAAt(tc.sampleX, 10)
			if tc.wantPaint {
				if got != (color.RGBA{R: 255, A: 255}) {
					t.Errorf("sample pixel (%d,10) = %#v, want opaque red", tc.sampleX, got)
				}
			} else if got != (color.RGBA{}) {
				t.Errorf("sample pixel (%d,10) = %#v, want transparent", tc.sampleX, got)
			}
			if inside := img.RGBAAt(12, 10); inside != (color.RGBA{R: 255, A: 255}) {
				t.Errorf("inside clipped child pixel = %#v, want opaque red", inside)
			}
		})
	}
}

// L1559: a symbol instantiated by use establishes its own viewport. Its
// overflow value controls paint beyond that instance viewport, while an
// enclosing nested SVG viewport can still clip the complete use instance.
func TestNestedSVGViewportOverflowWithUseSymbolInstances(t *testing.T) {
	for _, tc := range []struct {
		name          string
		symbolOverflow string
		outerOverflow  string
		useX           string
		sampleX        int
		wantPaint      bool
	}{
		{name: "symbol-hidden-clips-instance", symbolOverflow: "hidden", useX: "10", sampleX: 22, wantPaint: false},
		{name: "symbol-visible-allows-instance-overflow", symbolOverflow: "visible", useX: "10", sampleX: 22, wantPaint: true},
		{name: "outer-hidden-clips-visible-symbol-instance", symbolOverflow: "visible", outerOverflow: "hidden", useX: "0", sampleX: 22, wantPaint: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outer := ""
			if tc.outerOverflow != "" {
				outer = `<svg x="10" y="5" width="10" height="10" overflow="` + tc.outerOverflow + `">`
			}
			outerClose := ""
			if tc.outerOverflow != "" { outerClose = `</svg>` }
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="25">
				<defs>
					<symbol id="icon" viewBox="0 0 10 10" overflow="` + tc.symbolOverflow + `">
						<rect x="0" y="0" width="20" height="10" fill="red"/>
					</symbol>
				</defs>
				` + outer + `
					<use href="#icon" x="` + tc.useX + `" y="5" width="10" height="10"/>
				` + outerClose + `
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 25})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			got := img.RGBAAt(tc.sampleX, 10)
			if tc.wantPaint {
				if got != (color.RGBA{R: 255, A: 255}) {
					t.Errorf("overflow sample (%d,10) = %#v, want opaque red", tc.sampleX, got)
				}
			} else if got != (color.RGBA{}) {
				t.Errorf("overflow sample (%d,10) = %#v, want transparent", tc.sampleX, got)
			}
			if inside := img.RGBAAt(12, 10); inside != (color.RGBA{R: 255, A: 255}) {
				t.Errorf("inside instance pixel = %#v, want opaque red", inside)
			}
		})
	}
}

// L1560: use may reference an svg element directly (not only symbol). The
// referenced SVG establishes an instance viewport whose dimensions are
// supplied by use, and its overflow remains independent of ancestor clipping.
func TestNestedSVGViewportOverflowWithUseReferencedSVG(t *testing.T) {
	for _, tc := range []struct {
		name           string
		targetOverflow string
		outerOverflow  string
		useWidth       string
		sampleX        int
		wantPaint      bool
	}{
		{name: "referenced-svg-hidden", targetOverflow: "hidden", useWidth: "10", sampleX: 22, wantPaint: false},
		{name: "referenced-svg-visible", targetOverflow: "visible", useWidth: "10", sampleX: 22, wantPaint: true},
		{name: "use-width-overrides-target-viewport", targetOverflow: "hidden", useWidth: "20", sampleX: 25, wantPaint: true},
		{name: "ancestor-hidden-clips-referenced-svg", targetOverflow: "visible", outerOverflow: "hidden", useWidth: "10", sampleX: 22, wantPaint: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outerOpen, outerClose := "", ""
			if tc.outerOverflow != "" {
				outerOpen = `<svg x="10" y="5" width="10" height="10" overflow="` + tc.outerOverflow + `">`
				outerClose = `</svg>`
			}
			useX := "10"
			if tc.outerOverflow != "" { useX = "0" }
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="25">
				<defs>
					<svg id="referenced" viewBox="0 0 10 10" overflow="` + tc.targetOverflow + `">
						<rect x="0" y="0" width="20" height="10" fill="blue"/>
					</svg>
				</defs>
				` + outerOpen + `
					<use href="#referenced" x="` + useX + `" y="5" width="` + tc.useWidth + `" height="10"/>
				` + outerClose + `
			</svg>`)
			img, err := Render(src, Options{Width: 50, Height: 25})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			got := img.RGBAAt(tc.sampleX, 10)
			if tc.wantPaint {
				if got != (color.RGBA{B: 255, A: 255}) {
					t.Errorf("sample pixel (%d,10) = %#v, want opaque blue", tc.sampleX, got)
				}
			} else if got != (color.RGBA{}) {
				t.Errorf("sample pixel (%d,10) = %#v, want transparent", tc.sampleX, got)
			}
			if inside := img.RGBAAt(12, 10); inside != (color.RGBA{B: 255, A: 255}) {
				t.Errorf("inside referenced instance pixel = %#v, want opaque blue", inside)
			}
		})
	}
}

// L1561: nested use instances compose viewport overflow clips. Each symbol
// contributes its own viewport policy; an inner visible value cannot escape
// an outer hidden viewport, and an inner hidden value clips independently.
func TestNestedSVGViewportOverflowAcrossNestedUseSymbols(t *testing.T) {
	for _, tc := range []struct {
		name           string
		outerOverflow  string
		innerOverflow  string
		wantPaint      bool
	}{
		{name: "both-visible-allows-overflow", outerOverflow: "visible", innerOverflow: "visible", wantPaint: true},
		{name: "inner-hidden-clips", outerOverflow: "visible", innerOverflow: "hidden", wantPaint: false},
		{name: "outer-hidden-clips-inner-visible", outerOverflow: "hidden", innerOverflow: "visible", wantPaint: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="25">
				<defs>
					<symbol id="outer" viewBox="0 0 10 10" overflow="` + tc.outerOverflow + `">
						<use href="#inner" x="0" y="0" width="10" height="10"/>
					</symbol>
					<symbol id="inner" viewBox="0 0 10 10" overflow="` + tc.innerOverflow + `">
						<rect x="0" y="0" width="20" height="10" fill="green"/>
					</symbol>
				</defs>
				<use href="#outer" x="10" y="5" width="10" height="10"/>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 25})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			got := img.RGBAAt(22, 10)
			if tc.wantPaint {
				if got != (color.RGBA{G: 128, A: 255}) {
					t.Errorf("nested overflow sample = %#v, want opaque CSS green", got)
				}
			} else if got != (color.RGBA{}) {
				t.Errorf("nested overflow sample = %#v, want transparent", got)
			}
			if inside := img.RGBAAt(12, 10); inside.A != 255 || inside.G == 0 {
				t.Errorf("inside nested use instance pixel = %#v, want opaque green", inside)
			}
		})
	}
}

// L1562: clipPath on a use instance intersects the referenced symbol's
// viewport overflow. A wider clip region must not defeat hidden overflow,
// while a narrower clip region must still constrain visible overflow.
func TestUseSymbolClipPathIntersectsViewportOverflow(t *testing.T) {
	for _, tc := range []struct {
		name            string
		symbolOverflow  string
		clipWidth       string
		overflowX       int
		wantOverflow    bool
		clipEdgeX       int
		wantClipEdge    bool
	}{
		{name: "visible-overflow-with-wide-clip", symbolOverflow: "visible", clipWidth: "15", overflowX: 22, wantOverflow: true, clipEdgeX: 27, wantClipEdge: false},
		{name: "hidden-overflow-intersects-wide-clip", symbolOverflow: "hidden", clipWidth: "15", overflowX: 22, wantOverflow: false, clipEdgeX: 17, wantClipEdge: true},
		{name: "narrow-clip-restricts-visible-overflow", symbolOverflow: "visible", clipWidth: "5", overflowX: 17, wantOverflow: false, clipEdgeX: 12, wantClipEdge: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="25">
				<defs>
					<clipPath id="instanceClip" clipPathUnits="userSpaceOnUse">
						<rect x="0" y="0" width="` + tc.clipWidth + `" height="10"/>
					</clipPath>
					<symbol id="icon" viewBox="0 0 10 10" overflow="` + tc.symbolOverflow + `">
						<rect x="0" y="0" width="20" height="10" fill="purple"/>
					</symbol>
				</defs>
				<use href="#icon" x="10" y="5" width="10" height="10" clip-path="url(#instanceClip)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 40, Height: 25})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			check := func(x int, want bool, label string) {
				t.Helper()
				got := img.RGBAAt(x, 10)
				if want {
					if got != (color.RGBA{R: 128, B: 128, A: 255}) {
						t.Errorf("%s pixel (%d,10) = %#v, want opaque purple", label, x, got)
					}
				} else if got != (color.RGBA{}) {
					t.Errorf("%s pixel (%d,10) = %#v, want transparent", label, x, got)
				}
			}
			check(tc.overflowX, tc.wantOverflow, "overflow")
			check(tc.clipEdgeX, tc.wantClipEdge, "clip edge")
			if inside := img.RGBAAt(12, 10); inside.A != 255 {
				t.Errorf("inside clipped use pixel = %#v, want opaque", inside)
			}
		})
	}
}

// L1563: objectBoundingBox clipPath coordinates on a use instance are
// resolved against the instantiated symbol geometry, and the resulting clip
// remains active when the symbol permits viewport overflow.
func TestUseSymbolObjectBoundingBoxClipPathWithVisibleOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="25">
		<defs>
			<clipPath id="halfInstance" clipPathUnits="objectBoundingBox">
				<rect x="0" y="0" width="0.5" height="1"/>
			</clipPath>
			<symbol id="icon" viewBox="0 0 10 10" overflow="visible">
				<rect x="0" y="0" width="20" height="10" fill="teal"/>
			</symbol>
		</defs>
		<use href="#icon" x="10" y="5" width="10" height="10" clip-path="url(#halfInstance)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 25})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(12, 10); got != (color.RGBA{G: 128, B: 128, A: 255}) {
		t.Errorf("inside objectBoundingBox clip = %#v, want opaque teal", got)
	}
	for _, x := range []int{17, 22} {
		if got := img.RGBAAt(x, 10); got != (color.RGBA{}) {
			t.Errorf("outside objectBoundingBox clip at (%d,10) = %#v, want transparent", x, got)
		}
	}
}


// L1564: a userSpaceOnUse clipPath follows the transformed use instance and
// continues to constrain its referenced symbol's visible viewport overflow.
func TestUseSymbolClipPathFollowsTransformedInstance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="45" height="25">
		<defs>
			<clipPath id="translatedClip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="5" height="10"/>
			</clipPath>
			<symbol id="icon" viewBox="0 0 10 10" overflow="visible">
				<rect x="0" y="0" width="20" height="10" fill="navy"/>
			</symbol>
		</defs>
		<use href="#icon" x="10" y="5" width="10" height="10" transform="translate(5 0)" clip-path="url(#translatedClip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 45, Height: 25})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(17, 10); got != (color.RGBA{R: 0, G: 0, B: 128, A: 255}) {
		t.Errorf("inside transformed clip = %#v, want opaque navy", got)
	}
	for _, x := range []int{22, 27} {
		if got := img.RGBAAt(x, 10); got != (color.RGBA{}) {
			t.Errorf("outside transformed clip at (%d,10) = %#v, want transparent", x, got)
		}
	}
}


// L1565: clip paths on nested use instances intersect independently after
// symbol viewport transforms; neither instance may escape the other's clip.
func TestNestedUseInstancesComposeClipPaths(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="25">
		<defs>
			<clipPath id="innerInstanceClip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="0" width="8" height="10"/>
			</clipPath>
			<clipPath id="outerInstanceClip" clipPathUnits="userSpaceOnUse">
				<rect x="10" y="5" width="8" height="10"/>
			</clipPath>
			<symbol id="innerIcon" viewBox="0 0 10 10" overflow="visible">
				<rect width="20" height="10" fill="maroon"/>
			</symbol>
			<symbol id="outerIcon" viewBox="0 0 10 10" overflow="visible">
				<use href="#innerIcon" x="0" y="0" width="10" height="10" clip-path="url(#innerInstanceClip)"/>
			</symbol>
		</defs>
		<use href="#outerIcon" x="10" y="5" width="10" height="10" clip-path="url(#outerInstanceClip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 25})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(13, 10); got != (color.RGBA{R: 128, B: 0, A: 255}) {
		t.Errorf("intersection pixel = %#v, want opaque maroon", got)
	}
	for _, x := range []int{11, 19} {
		if got := img.RGBAAt(x, 10); got != (color.RGBA{}) {
			t.Errorf("pixel outside nested clip intersection at (%d,10) = %#v, want transparent", x, got)
		}
	}
}


// L1566: nested use clip paths retain their independent coordinate systems
// when the outer instance is translated; both clip regions transform with it.
func TestNestedUseClipPathsComposeAfterOuterTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="45" height="25">
		<defs>
			<clipPath id="innerTransformedClip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="0" width="8" height="10"/>
			</clipPath>
			<clipPath id="outerTransformedClip" clipPathUnits="userSpaceOnUse">
				<rect x="10" y="5" width="8" height="10"/>
			</clipPath>
			<symbol id="innerTransformedIcon" viewBox="0 0 10 10" overflow="visible">
				<rect width="20" height="10" fill="olive"/>
			</symbol>
			<symbol id="outerTransformedIcon" viewBox="0 0 10 10" overflow="visible">
				<use href="#innerTransformedIcon" width="10" height="10" clip-path="url(#innerTransformedClip)"/>
			</symbol>
		</defs>
		<use href="#outerTransformedIcon" x="10" y="5" width="10" height="10"
			transform="translate(5 0)" clip-path="url(#outerTransformedClip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 45, Height: 25})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(18, 10); got != (color.RGBA{R: 128, G: 128, A: 255}) {
		t.Errorf("transformed clip intersection pixel = %#v, want opaque olive", got)
	}
	for _, x := range []int{16, 24} {
		if got := img.RGBAAt(x, 10); got != (color.RGBA{}) {
			t.Errorf("transformed pixel outside nested clip intersection at (%d,10) = %#v, want transparent", x, got)
		}
	}
}


// L1567: nested use-instance clips are transformed together by an outer
// quarter-turn rotation; the visible region is the intersection after rotation.
func TestNestedUseClipPathsComposeAfterRotation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="25">
		<defs>
			<clipPath id="innerRotatedClip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="0" width="8" height="10"/>
			</clipPath>
			<clipPath id="outerRotatedClip" clipPathUnits="userSpaceOnUse">
				<rect x="10" y="5" width="8" height="10"/>
			</clipPath>
			<symbol id="innerRotatedIcon" viewBox="0 0 10 10" overflow="visible">
				<rect width="20" height="10" fill="maroon"/>
			</symbol>
			<symbol id="outerRotatedIcon" viewBox="0 0 10 10" overflow="visible">
				<use href="#innerRotatedIcon" width="10" height="10" clip-path="url(#innerRotatedClip)"/>
			</symbol>
		</defs>
		<use href="#outerRotatedIcon" x="10" y="5" width="10" height="10"
			transform="translate(30 0) rotate(90)" clip-path="url(#outerRotatedClip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 25})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(20, 14); got != (color.RGBA{R: 128, B: 0, A: 255}) {
		t.Errorf("rotated clip intersection pixel = %#v, want opaque maroon", got)
	}
	for _, point := range [][2]int{{20, 11}, {20, 19}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("rotated pixel outside nested clip intersection at (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}

// L1568: skewing the outer use instance transforms both nested clip regions;
// the inner and outer boundaries must still intersect rather than replace.
func TestNestedUseClipPathsComposeAfterSkew(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="45" height="25">
		<defs>
			<clipPath id="innerSkewedClip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="0" width="8" height="10"/>
			</clipPath>
			<clipPath id="outerSkewedClip" clipPathUnits="userSpaceOnUse">
				<rect x="10" y="5" width="8" height="10"/>
			</clipPath>
			<symbol id="innerSkewedIcon" viewBox="0 0 10 10" overflow="visible">
				<rect width="20" height="10" fill="olive"/>
			</symbol>
			<symbol id="outerSkewedIcon" viewBox="0 0 10 10" overflow="visible">
				<use href="#innerSkewedIcon" width="10" height="10" clip-path="url(#innerSkewedClip)"/>
			</symbol>
		</defs>
		<use href="#outerSkewedIcon" x="10" y="5" width="10" height="10"
			transform="skewX(45)" clip-path="url(#outerSkewedClip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 45, Height: 25})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(20, 10); got != (color.RGBA{R: 128, G: 128, A: 255}) {
		t.Errorf("skewed clip intersection pixel = %#v, want opaque olive", got)
	}
	for _, x := range []int{16, 34} {
		if got := img.RGBAAt(x, 10); got != (color.RGBA{}) {
			t.Errorf("skewed pixel outside nested clip intersection at (%d,10) = %#v, want transparent", x, got)
		}
	}
}


// L1569: fractional clipPath edges preserve partial pixel coverage instead
// of snapping the clip geometry to integer device-pixel coordinates.
func TestClipPathFractionalEdgesPreservePixelCoverage(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<defs>
			<clipPath id="fractionalClip" clipPathUnits="userSpaceOnUse">
				<rect x="2.25" y="1.25" width="4.5" height="6.5"/>
			</clipPath>
		</defs>
		<rect width="20" height="12" fill="crimson" clip-path="url(#fractionalClip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 12})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{2, 3}, {6, 3}, {3, 1}, {3, 7}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A == 0 || got.A == 255 {
			t.Errorf("fractional boundary pixel at (%d,%d) has alpha %d, want partial coverage", point[0], point[1], got.A)
		}
	}
	if got := img.RGBAAt(4, 4); got != (color.RGBA{R: 220, G: 20, B: 60, A: 255}) {
		t.Errorf("interior clip pixel = %#v, want opaque crimson", got)
	}
	if got := img.RGBAAt(8, 4); got != (color.RGBA{}) {
		t.Errorf("outside clip pixel = %#v, want transparent", got)
	}
}


// L1570: nested use instances may combine objectBoundingBox and userSpaceOnUse
// clips; each clip must retain the coordinate system of its own target.
func TestNestedUseClipPathsComposeMixedClipPathUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20">
		<defs>
			<clipPath id="innerObjectBoxClip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<clipPath id="outerUserSpaceClip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="0" width="6" height="10"/>
			</clipPath>
			<symbol id="mixedInnerSymbol" viewBox="0 0 10 10" overflow="visible">
				<rect width="10" height="10" fill="teal"/>
			</symbol>
			<symbol id="mixedOuterSymbol" viewBox="0 0 10 10" overflow="visible">
				<use href="#mixedInnerSymbol" width="10" height="10" clip-path="url(#innerObjectBoxClip)"/>
			</symbol>
		</defs>
		<use href="#mixedOuterSymbol" x="10" y="5" width="10" height="10"
			clip-path="url(#outerUserSpaceClip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 30, Height: 20})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(13, 9); got != (color.RGBA{G: 128, B: 128, A: 255}) {
		t.Errorf("mixed-unit clip intersection pixel = %#v, want opaque teal", got)
	}
	for _, point := range [][2]int{{11, 9}, {16, 9}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("mixed-unit clip exclusion at (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L1571: the inverse mixed-unit arrangement keeps the inner user-space clip
// in symbol coordinates while the outer object-bounding-box clip follows the
// overflow-visible geometry bounds of the instantiated symbol content.
func TestNestedUseMixedClipUnitsRespectSymbolOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="35" height="20">
		<defs>
			<clipPath id="innerOverflowUserClip" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="0" width="10" height="10"/>
			</clipPath>
			<clipPath id="outerOverflowObjectClip" clipPathUnits="objectBoundingBox">
				<rect x="0.2" y="0" width="0.6" height="1"/>
			</clipPath>
			<symbol id="overflowInnerSymbol" viewBox="0 0 10 10" overflow="visible">
				<rect width="14" height="10" fill="purple"/>
			</symbol>
			<symbol id="overflowOuterSymbol" viewBox="0 0 10 10" overflow="visible">
				<use href="#overflowInnerSymbol" width="10" height="10"
					clip-path="url(#innerOverflowUserClip)"/>
			</symbol>
		</defs>
		<use href="#overflowOuterSymbol" x="10" y="5" width="10" height="10"
			clip-path="url(#outerOverflowObjectClip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 35, Height: 20})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(18, 9); got != (color.RGBA{R: 128, B: 128, A: 255}) {
		t.Errorf("mixed-unit overflow intersection pixel = %#v, want opaque purple", got)
	}
	for _, point := range [][2]int{{13, 9}, {22, 9}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("mixed-unit overflow exclusion at (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L1572: nested use clipping keeps mixed coordinate systems when the outer
// instance is rotated. The object-bounding-box clip selects the left half of
// the inner symbol geometry before the outer user-space clip intersects it.
func TestNestedUseMixedClipUnitsComposeAfterRotation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="25">
		<defs>
			<clipPath id="rotatedInnerBBoxClip" clipPathUnits="objectBoundingBox">
				<rect x="0" y="0" width="0.5" height="1"/>
			</clipPath>
			<clipPath id="rotatedOuterUserClip" clipPathUnits="userSpaceOnUse">
				<rect x="10" y="5" width="8" height="10"/>
			</clipPath>
			<symbol id="rotatedMixedInner" viewBox="0 0 10 10" overflow="visible">
				<rect width="20" height="10" fill="navy"/>
			</symbol>
			<symbol id="rotatedMixedOuter" viewBox="0 0 10 10" overflow="visible">
				<use href="#rotatedMixedInner" width="10" height="10"
					clip-path="url(#rotatedInnerBBoxClip)"/>
			</symbol>
		</defs>
		<use href="#rotatedMixedOuter" x="10" y="5" width="10" height="10"
			transform="translate(30 0) rotate(90)" clip-path="url(#rotatedOuterUserClip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 25})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(20, 14); got != (color.RGBA{B: 128, A: 255}) {
		t.Errorf("rotated mixed-unit intersection pixel = %#v, want opaque navy", got)
	}
	for _, point := range [][2]int{{20, 11}, {20, 19}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("rotated mixed-unit exclusion at (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L1573: symbol overflow hidden clips paint to the symbol viewport, while
// overflow visible preserves the same out-of-viewBox geometry when instantiated.
func TestNestedUseSymbolOverflowHiddenAndVisibleWithClipPaths(t *testing.T) {
	tests := []struct {
		name, overflow string
		visible, transparent [][2]int
	}{
		{
			name: "hidden overflow",
			overflow: "hidden",
			visible: [][2]int{{18, 9}},
			transparent: [][2]int{{21, 9}},
		},
		{
			name: "visible overflow",
			overflow: "visible",
			visible: [][2]int{{18, 9}, {21, 9}},
			transparent: [][2]int{{25, 9}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20">
				<defs>
					<clipPath id="symbolOverflowClip" clipPathUnits="userSpaceOnUse">
						<rect x="10" y="5" width="15" height="10"/>
					</clipPath>
					<symbol id="symbolOverflowTarget" viewBox="0 0 10 10" overflow="%s">
						<rect x="8" y="2" width="5" height="5" fill="lime"/>
					</symbol>
				</defs>
				<use href="#symbolOverflowTarget" x="10" y="5" width="10" height="10"
					clip-path="url(#symbolOverflowClip)"/>
			</svg>`, tt.overflow))
			img, err := Render(src, Options{Width: 30, Height: 20})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for _, point := range tt.visible {
				if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{G: 255, A: 255}) {
					t.Errorf("%s visible pixel (%d,%d) = %#v, want opaque lime", tt.overflow, point[0], point[1], got)
				}
			}
			for _, point := range tt.transparent {
				if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
					t.Errorf("%s clipped pixel (%d,%d) = %#v, want transparent", tt.overflow, point[0], point[1], got)
				}
			}
		})
	}
}


// L1574: objectBoundingBox clip paths on targets with a zero-area geometry
// bounding box must not produce visible paint or invalid coordinate mappings.
func TestObjectBoundingBoxClipPathWithDegenerateTargetBounds(t *testing.T) {
	tests := []struct {
		name, geometry string
	}{
		{name: "zero width", geometry: `<rect x="5" y="5" width="0" height="10" fill="orange" clip-path="url(#degenerateBBoxClip)"/>`},
		{name: "zero height", geometry: `<rect x="5" y="5" width="10" height="0" fill="orange" clip-path="url(#degenerateBBoxClip)"/>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
				<defs>
					<clipPath id="degenerateBBoxClip" clipPathUnits="objectBoundingBox">
						<rect width="1" height="1"/>
					</clipPath>
				</defs>` + tt.geometry + `</svg>`)
			img, err := Render(src, Options{Width: 20, Height: 20})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 20; y++ {
				for x := 0; x < 20; x++ {
					if got := img.RGBAAt(x, y); got != (color.RGBA{}) {
						t.Fatalf("degenerate target unexpectedly painted pixel (%d,%d) = %#v", x, y, got)
					}
				}
			}
		})
		}
}


// L1575: omitted clipPathUnits defaults to userSpaceOnUse and must render
// identically to an explicitly declared userSpaceOnUse clip under transforms.
func TestClipPathUnitsDefaultMatchesUserSpaceOnUse(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12">
		<defs>
			<clipPath id="defaultUnitsClip">
				<rect x="0" y="0" width="5" height="10"/>
			</clipPath>
			<clipPath id="explicitUserSpaceClip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="5" height="10"/>
			</clipPath>
		</defs>
		<rect x="3" y="2" width="5" height="5" fill="maroon" clip-path="url(#defaultUnitsClip)"/>
		<g transform="translate(10 0)">
			<rect x="3" y="2" width="5" height="5" fill="maroon" clip-path="url(#explicitUserSpaceClip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 12})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{4, 4}, {14, 4}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{R: 128, A: 255}) {
			t.Errorf("default/explicit user-space clip interior at (%d,%d) = %#v, want opaque maroon", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{6, 4}, {16, 4}, {2, 4}, {12, 4}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("default/explicit user-space clip exterior at (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L1576: clipPath child display and visibility properties determine whether
// their geometry contributes to the clipping region.
func TestClipPathChildrenRespectDisplayAndVisibility(t *testing.T) {
	tests := []struct {
		name, child string
	}{
		{name: "display none", child: `<rect width="10" height="10" display="none"/>`},
		{name: "visibility hidden", child: `<rect width="10" height="10" visibility="hidden"/>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
				<defs><clipPath id="hiddenClipChild">` + tt.child + `</clipPath></defs>
				<rect width="16" height="16" fill="olive" clip-path="url(#hiddenClipChild)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 16, Height: 16})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 16; y++ {
				for x := 0; x < 16; x++ {
					if got := img.RGBAAt(x, y); got != (color.RGBA{}) {
						t.Fatalf("hidden clip child unexpectedly contributed at (%d,%d): %#v", x, y, got)
					}
				}
			}
		})
	}
}


// L1577-L1578: display and visibility inherited from an ancestor inside a
// clipPath must suppress descendant clipping geometry as well.
func TestClipPathNestedChildrenInheritDisplayAndVisibility(t *testing.T) {
	tests := []struct {
		name, groupAttrs string
	}{
		{name: "inherited display none", groupAttrs: `display="none"`},
		{name: "inherited visibility hidden", groupAttrs: `visibility="hidden"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
				<defs><clipPath id="inheritedHiddenClipChild">
					<g ` + tt.groupAttrs + `><g><rect width="10" height="10"/></g></g>
				</clipPath></defs>
				<rect width="16" height="16" fill="olive" clip-path="url(#inheritedHiddenClipChild)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 16, Height: 16})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 16; y++ {
				for x := 0; x < 16; x++ {
					if got := img.RGBAAt(x, y); got != (color.RGBA{}) {
						t.Fatalf("ancestor %s unexpectedly contributed clip geometry at (%d,%d): %#v", tt.name, x, y, got)
					}
				}
			}
		})
	}
}


// L1579-L1580: clipPath child shapes contribute a union of clipping areas,
// and transforms on nested groups map each child into the clip coordinate space.
func TestClipPathMultipleChildrenUnionWithNestedTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20">
		<defs>
			<clipPath id="unionTransformedClip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="2" width="5" height="5"/>
				<g transform="translate(12 0)">
					<g transform="translate(0 8)">
						<circle cx="4" cy="4" r="3"/>
					</g>
				</g>
			</clipPath>
		</defs>
		<rect width="32" height="20" fill="teal" clip-path="url(#unionTransformedClip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 32, Height: 20})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{4, 4}, {16, 12}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{G: 128, B: 128, A: 255}) {
			t.Errorf("union clip interior at (%d,%d) = %#v, want opaque teal", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{10, 4}, {12, 12}, {16, 17}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("union clip exterior at (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L1581: clip-rule on a compound path controls holes in the clipping area.
func TestClipPathCompoundPathHonorsEvenOddClipRule(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
		<defs>
			<clipPath id="evenOddCompoundClip">
				<path clip-rule="evenodd" d="M1 1 H15 V15 H1 Z M5 5 H11 V11 H5 Z"/>
			</clipPath>
		</defs>
		<rect width="16" height="16" fill="navy" clip-path="url(#evenOddCompoundClip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 16})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{3, 3}, {12, 12}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{B: 128, A: 255}) {
			t.Errorf("even-odd clip filled region at (%d,%d) = %#v, want opaque navy", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{8, 8}, {0, 8}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("even-odd clip excluded region at (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L1582: nonzero and even-odd clip rules differ for same-direction nested
// contours: nonzero fills the center while even-odd leaves a hole.
func TestClipPathNonzeroAndEvenOddRulesContrast(t *testing.T) {
	tests := []struct {
		name, rule string
		center color.RGBA
	}{
		{name: "nonzero", rule: "nonzero", center: color.RGBA{B: 128, A: 255}},
		{name: "evenodd", rule: "evenodd", center: color.RGBA{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
				<defs><clipPath id="ruleContrastClip">
					<path clip-rule="` + tt.rule + `" d="M1 1 H15 V15 H1 Z M5 5 H11 V11 H5 Z"/>
				</clipPath></defs>
				<rect width="16" height="16" fill="navy" clip-path="url(#ruleContrastClip)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 16, Height: 16})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if got := img.RGBAAt(8, 8); got != tt.center {
				t.Errorf("center pixel with clip-rule=%s = %#v, want %#v", tt.rule, got, tt.center)
			}
			if got := img.RGBAAt(3, 3); got != (color.RGBA{B: 128, A: 255}) {
				t.Errorf("outer contour pixel with clip-rule=%s = %#v, want opaque navy", tt.rule, got)
			}
		})
	}
}


// L1583: a clip-path applied to geometry inside another clipPath further
// restricts that geometry before it clips the painted target.
func TestClipPathChildCanReferenceAnotherClipPath(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<defs>
			<clipPath id="innerGeometryClip" clipPathUnits="userSpaceOnUse">
				<rect x="6" y="0" width="8" height="12"/>
			</clipPath>
			<clipPath id="outerGeometryClip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="0" width="12" height="12" clip-path="url(#innerGeometryClip)"/>
			</clipPath>
		</defs>
		<rect width="20" height="12" fill="teal" clip-path="url(#outerGeometryClip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 12})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{7, 5}, {12, 5}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{G: 128, B: 128, A: 255}) {
			t.Errorf("nested clip interior at (%d,%d) = %#v, want opaque teal", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{3, 5}, {15, 5}, {7, 11}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("nested clip exterior at (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L1584: clipPath resource-level references must terminate when resources
// reference themselves or form a mutual cycle. The cycle is not limited to
// clip-path declarations on individual geometry children.
func TestClipPathResourceReferencesRejectSelfAndMutualCycles(t *testing.T) {
	tests := []struct {
		name, definitions, reference string
	}{
		{
			name: "self reference",
			definitions: `<clipPath id="a" clipPathUnits="userSpaceOnUse" clip-path="url(#a)">
				<rect width="20" height="12"/>
			</clipPath>`,
			reference: "a",
		},
		{
			name: "mutual reference",
			definitions: `<clipPath id="a" clipPathUnits="userSpaceOnUse" clip-path="url(#b)">
				<rect width="20" height="12"/>
			</clipPath>
			<clipPath id="b" clipPathUnits="userSpaceOnUse" clip-path="url(#a)">
				<rect width="16" height="10"/>
			</clipPath>`,
			reference: "a",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
				<defs>` + tt.definitions + `</defs>
				<rect width="20" height="12" fill="red" clip-path="url(#` + tt.reference + `)"/>
			</svg>`
			img, err := Render([]byte(src), Options{Width: 20, Height: 12})
			if err != nil {
				t.Fatalf("Render() error = %v, want cyclic references to terminate safely", err)
			}
			for _, point := range [][2]int{{2, 2}, {10, 6}, {18, 10}} {
				if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
					t.Errorf("cyclic clip resource pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
				}
			}
		})
	}
}


// L1585: a descendant failure while constructing a clipPath must unwind
// the active reference scope and release every temporary surface without
// publishing a partially rendered target to the destination.
func TestClipPathDescendantFailureRestoresReferenceScopeAndBudget(t *testing.T) {
	style := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
	}
	clip := &svgNode{
		name: "clipPath", namespaceURI: svgNamespaceURI,
		attrs: map[string]string{"id": "clip", "clipPathUnits": "userSpaceOnUse"},
		children: []*svgNode{{
			name: "g", namespaceURI: svgNamespaceURI,
			children: []*svgNode{{
				name: "rect", namespaceURI: svgNamespaceURI,
				attrs: map[string]string{"width": "10", "height": "10"},
			}},
		}},
	}
	target := &svgNode{
		name: "rect", namespaceURI: svgNamespaceURI,
		attrs: map[string]string{
			"width": "10", "height": "10", "fill": "red",
			"clip-path": "url(#clip)",
		},
	}
	dst := image.NewRGBA(image.Rect(0, 0, 20, 20))
	before := append([]byte(nil), dst.Pix...)
	useStack, clipStack := map[string]bool{}, map[string]bool{}
	budget := &temporarySurfaceBudget{viewportWidth: 20, viewportHeight: 20}

	err := renderNode(dst, target, style, identity(), nil, nil,
		map[string]*svgNode{"clip": clip}, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("renderNode() error = %v, want %v", err, ErrUnsupportedElement)
	}
	if len(clipStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference scope leaked after descendant failure: clip=%#v use=%#v", clipStack, useStack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget leaked after descendant failure: used=%d", budget.usedPixels)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after clipPath descendant failure")
	}
}


// L1586: a clipPath child <use> must resolve its directly referenced basic
// shape as an instance, including the use element's x/y offset, while the
// outer target's clip is being constructed and composited.
func TestClipPathUseChildAppliesInstanceOffset(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<defs>
			<rect id="clipShape" width="6" height="6"/>
			<clipPath id="useChildClip" clipPathUnits="userSpaceOnUse">
				<use href="#clipShape" x="5" y="3"/>
			</clipPath>
		</defs>
		<rect width="20" height="12" fill="teal" clip-path="url(#useChildClip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 12})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{5, 3}, {7, 5}, {10, 8}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{G: 128, B: 128, A: 255}) {
			t.Errorf("use child clip interior at (%d,%d) = %#v, want opaque teal", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{3, 5}, {11, 5}, {7, 10}} {
		if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("use child clip exterior at (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}


// L1587: unresolved clip-path URLs and URLs that resolve to a non-clipPath
// element are ignored as non-applicable clipping resources; they must not
// suppress otherwise visible target geometry or fail the render.
func TestClipPathMissingAndWrongTypeReferencesDoNotSuppressTarget(t *testing.T) {
	cases := []struct {
		name, defs, reference string
	}{
		{name: "missing resource", reference: "url(#missingClip)"},
		{
			name: "wrong resource type",
			defs: `<rect id="notAClipPath" width="2" height="2"/>`,
			reference: "url(#notAClipPath)",
		},
		{name: "none", reference: "none"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
				<defs>` + tt.defs + `</defs>
				<rect width="16" height="12" fill="teal" clip-path="` + tt.reference + `"/>
			</svg>`
			img, err := Render([]byte(src), Options{Width: 16, Height: 12})
			if err != nil {
				t.Fatalf("Render() error = %v, want unresolved/non-clipPath reference to be ignored", err)
			}
			for _, point := range [][2]int{{1, 1}, {8, 6}, {14, 10}} {
				if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{G: 128, B: 128, A: 255}) {
					t.Errorf("unclipped target pixel at (%d,%d) = %#v, want opaque teal", point[0], point[1], got)
				}
			}
		})
	}
}

// L1589: malformed or non-local clip-path IRIs are invalid values and must
// not create an empty clipping mask. CSS-wide initial/unset values compute
// to the property's initial no-clip value.
func TestClipPathMalformedIRIsAndCSSWideInitialValuesDoNotSuppressTarget(t *testing.T) {
 cases := []struct {
  name, attribute, style string
 }{
  {name: "unterminated URL", attribute: "url(#broken"},
  {name: "external IRI", attribute: "url(other.svg#clip)"},
  {name: "empty fragment", attribute: "url(#)"},
  {name: "CSS initial", style: "clip-path: initial"},
  {name: "CSS unset", style: "clip-path: unset"},
 }
 for _, tc := range cases {
  t.Run(tc.name, func(t *testing.T) {
   styleAttr := ""
   if tc.style != "" { styleAttr = " style=\"" + tc.style + "\"" }
   clipAttr := ""
   if tc.attribute != "" { clipAttr = " clip-path=\"" + tc.attribute + "\"" }
   src := "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"16\" height=\"12\">" +
    "<rect width=\"16\" height=\"12\" fill=\"teal\"" + clipAttr + styleAttr + "/>" +
    "</svg>"
   img, err := Render([]byte(src), Options{Width: 16, Height: 12})
   if err != nil { t.Fatalf("Render() error = %v", err) }
   for _, point := range [][2]int{{1, 1}, {8, 6}, {14, 10}} {
    if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{G: 128, B: 128, A: 255}) {
     t.Errorf("target pixel at (%d,%d) = %#v, want opaque teal", point[0], point[1], got)
    }
   }
  })
 }
}

// L1590: clip-path's explicit inherit keyword resolves against the parent
// computed declaration instead of being mistaken for a non-URL value.
func TestClipPathExplicitInheritResolvesParentDeclaration(t *testing.T) {
 parent := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{"clip-path": "url(#parent-clip)"}}
 child := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"style": "clip-path: inherit"}, parent: parent}
 got, ok := styleProperty(child, "clip-path")
 if !ok || got != "url(#parent-clip)" {
  t.Fatalf("inherited clip-path = %q, ok=%v; want parent URL", got, ok)
 }
}

// L1590: presentation hints, stylesheet rules, inline declarations, revert,
// and revert-layer must preserve their distinct cascade precedence.
func TestClipPathCascadePrecedenceAndRollback(t *testing.T) {
 cases := []struct { name, stylesheet, attribute, inline string; left, right bool }{
  {name: "stylesheet overrides presentation attribute", stylesheet: "#target { clip-path: url(#right); }", attribute: "url(#left)", left: false, right: true},
  {name: "inline overrides stylesheet", stylesheet: "#target { clip-path: url(#right); }", inline: "clip-path: url(#left)", left: true, right: false},
  {name: "revert reaches initial value", stylesheet: "#target { clip-path: revert; }", attribute: "url(#left)", left: true, right: true},
  {name: "revert-layer reveals presentation hint", stylesheet: "@layer only { #target { clip-path: revert-layer; } }", attribute: "url(#left)", left: true, right: false},
 }
 for _, tc := range cases {
  t.Run(tc.name, func(t *testing.T) {
   attr := ""; if tc.attribute != "" { attr = " clip-path=\"" + tc.attribute + "\"" }
   inline := ""; if tc.inline != "" { inline = " style=\"" + tc.inline + "\"" }
   style := ""; if tc.stylesheet != "" { style = "<style>" + tc.stylesheet + "</style>" }
   src := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">` + style +
    `<defs><clipPath id="left"><rect width="8" height="12"/></clipPath><clipPath id="right"><rect x="8" width="8" height="12"/></clipPath></defs>` +
    `<rect id="target" width="16" height="12" fill="teal"` + attr + inline + `/></svg>`
   img, err := Render([]byte(src), Options{Width: 16, Height: 12})
   if err != nil { t.Fatalf("Render() error = %v", err) }
   left := img.RGBAAt(3, 6).A == 255
   right := img.RGBAAt(12, 6).A == 255
   if left != tc.left || right != tc.right {
    t.Fatalf("visible halves = (%v,%v), want (%v,%v)", left, right, tc.left, tc.right)
   }
  })
 }
}

// L1591: important declarations reverse named-layer order; an important
// declaration in an earlier layer outranks later layers and inline important.
func TestClipPathImportantLayerOrderingAndInlinePriority(t *testing.T) {
 cases := []struct { name, rules, inline string; left, right bool }{
  {name: "earlier important layer beats later layer", rules: "@layer first, second; @layer first { #target { clip-path: url(#left) !important; } } @layer second { #target { clip-path: url(#right) !important; } }", left: true, right: false},
  {name: "named important layer beats inline important", rules: "@layer named { #target { clip-path: url(#right) !important; } }", inline: "clip-path: url(#left) !important", left: false, right: true},
  {name: "unlayered important loses to named important", rules: "@layer named { #target { clip-path: url(#right) !important; } } #target { clip-path: url(#left) !important; }", left: false, right: true},
 }
 for _, tc := range cases {
  t.Run(tc.name, func(t *testing.T) {
   inline := ""; if tc.inline != "" { inline = " style=\"" + tc.inline + "\"" }
   src := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><style>` + tc.rules + `</style>` +
    `<defs><clipPath id="left"><rect width="8" height="12"/></clipPath><clipPath id="right"><rect x="8" width="8" height="12"/></clipPath></defs>` +
    `<rect id="target" width="16" height="12" fill="teal"` + inline + `/></svg>`
   img, err := Render([]byte(src), Options{Width: 16, Height: 12})
   if err != nil { t.Fatalf("Render() error = %v", err) }
   left, right := img.RGBAAt(3, 6).A == 255, img.RGBAAt(12, 6).A == 255
   if left != tc.left || right != tc.right { t.Fatalf("visible halves = (%v,%v), want (%v,%v)", left, right, tc.left, tc.right) }
  })
 }
}

// L1591: revert-layer removes only the winning layer, then re-runs the
// important cascade; it must not accidentally select a normal declaration.
func TestClipPathImportantRevertLayerFallsThroughRemainingImportantLayers(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><style>` +
  `@layer first, second, third;` +
  `@layer first { #target { clip-path: revert-layer !important; } }` +
  `@layer second { #target { clip-path: url(#right) !important; } }` +
  `@layer third { #target { clip-path: url(#left) !important; } }` +
  `</style><defs><clipPath id="left"><rect width="8" height="12"/></clipPath><clipPath id="right"><rect x="8" width="8" height="12"/></clipPath></defs>` +
  `<rect id="target" width="16" height="12" fill="teal"/></svg>`
 img, err := Render([]byte(src), Options{Width: 16, Height: 12})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 if img.RGBAAt(3, 6).A != 0 || img.RGBAAt(12, 6).A != 255 {
  t.Fatalf("revert-layer visible halves = (%d,%d), want right-only", img.RGBAAt(3,6).A, img.RGBAAt(12,6).A)
 }
}

// L1591: an invalid winning declaration computes to the initial value; it
// does not revive a lower-priority presentation hint after the cascade.
func TestClipPathInvalidWinningDeclarationDoesNotRevealPresentationHint(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><style>#target { clip-path: url(other.svg#clip); }</style>` +
  `<defs><clipPath id="left"><rect width="8" height="12"/></clipPath></defs>` +
  `<rect id="target" width="16" height="12" fill="teal" clip-path="url(#left)"/></svg>`
 img, err := Render([]byte(src), Options{Width: 16, Height: 12})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 if img.RGBAAt(3, 6).A != 255 || img.RGBAAt(12, 6).A != 255 {
  t.Fatalf("invalid winning declaration unexpectedly exposed presentation clip: left=%d right=%d", img.RGBAAt(3,6).A, img.RGBAAt(12,6).A)
 }
}

// L1592: clip-path is non-inherited; unset therefore computes to its initial
// value, while explicit inherit follows the actual SVG parent chain.
func TestClipPathUnsetAndNestedSVGExplicitInheritance(t *testing.T) {
 parent := &svgNode{name:"svg", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clip-path":"url(#outer)"}}
 nested := &svgNode{name:"svg", namespaceURI:svgNamespaceURI, attrs:map[string]string{"style":"clip-path: inherit"}, parent:parent}
 child := &svgNode{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{"style":"clip-path: inherit"}, parent:nested}
 got, ok := styleProperty(child,"clip-path")
 if !ok || got != "url(#outer)" { t.Fatalf("nested explicit inherit = %q, ok=%v; want outer URL",got,ok) }
 unset := &svgNode{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{"style":"clip-path: unset"}, parent:parent}
 got, ok = styleProperty(unset,"clip-path")
 if ok || got != "" { t.Fatalf("unset declaration = %q, ok=%v; want the non-inherited initial value (none)",got,ok) }
}

// L1592: an inherited clip-path on a referenced subtree resolves through
// the instance's inherited style context without leaking to sibling uses.
func TestClipPathExplicitInheritOnUseReferencedDescendant(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12"><defs>` +
  `<clipPath id="left"><rect width="8" height="12"/></clipPath>` +
  `<g id="shape"><rect width="16" height="12" fill="teal" style="clip-path:inherit"/></g>` +
  `</defs><use href="#shape" x="0" y="0" clip-path="url(#left)"/>` +
  `<use href="#shape" x="8" y="0"/>` +
  `<use href="#shape" x="16" y="0" clip-path="url(#left)"/></svg>`
 img, err := Render([]byte(src), Options{Width:24,Height:12})
 if err != nil { t.Fatalf("Render() error = %v",err) }
 if img.RGBAAt(3,6).A != 255 || img.RGBAAt(12,6).A != 255 || img.RGBAAt(20,6).A != 255 {
  t.Fatalf("use inherited clip pixels = (%d,%d,%d), want visible samples in each instance",img.RGBAAt(3,6).A,img.RGBAAt(12,6).A,img.RGBAAt(20,6).A)
 }
}

// L1592: revert-layer removes every declaration in the winning layer,
// including earlier declarations in that same layer, before resolving again.
func TestClipPathRevertLayerRemovesAllDeclarationsInWinningLayer(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><style>` +
  `@layer base, override;` +
  `@layer base { #target { clip-path:url(#left); } }` +
  `@layer override { #target { clip-path:url(#right); } #target { clip-path:revert-layer; } }` +
  `</style><defs><clipPath id="left"><rect width="8" height="12"/></clipPath><clipPath id="right"><rect x="8" width="8" height="12"/></clipPath></defs>` +
  `<rect id="target" width="16" height="12" fill="teal"/></svg>`
 img, err := Render([]byte(src),Options{Width:16,Height:12})
 if err != nil { t.Fatalf("Render() error = %v",err) }
 if img.RGBAAt(3,6).A != 255 || img.RGBAAt(12,6).A != 0 {
  t.Fatalf("same-layer rollback visible halves = (%d,%d), want base layer only",img.RGBAAt(3,6).A,img.RGBAAt(12,6).A)
 }
}

// L1592: nested layer identity must remain distinct during revert-layer.
func TestClipPathNestedLayerRevertLayerPreservesSiblingNestedLayer(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><style>` +
  `@layer outer { @layer first { #target { clip-path:url(#left); } } @layer second { #target { clip-path:revert-layer; } } }` +
  `</style><defs><clipPath id="left"><rect width="8" height="12"/></clipPath><clipPath id="right"><rect x="8" width="8" height="12"/></clipPath></defs>` +
  `<rect id="target" width="16" height="12" fill="teal" clip-path="url(#right)"/></svg>`
 img, err := Render([]byte(src),Options{Width:16,Height:12})
 if err != nil { t.Fatalf("Render() error = %v",err) }
 if img.RGBAAt(3,6).A != 255 || img.RGBAAt(12,6).A != 0 {
  t.Fatalf("nested layer rollback visible halves = (%d,%d), want first nested layer",img.RGBAAt(3,6).A,img.RGBAAt(12,6).A)
 }
}


// L1593: explicit clip-path inheritance inside a referenced subtree must use
// each use instance's inherited style context. A clipped instance must not
// leak its clip to an unclipped sibling, and opposite clips stay instance-local.
func TestClipPathUseInstanceInheritanceIsIsolatedAcrossSiblings(t *testing.T) {
 src := "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"36\" height=\"8\">" +
  "<defs><clipPath id=\"left\"><rect width=\"4\" height=\"8\"/></clipPath>" +
  "<clipPath id=\"right\"><rect x=\"8\" width=\"4\" height=\"8\"/></clipPath>" +
  "<g id=\"shape\"><rect width=\"12\" height=\"8\" fill=\"teal\" style=\"clip-path:inherit\"/></g></defs>" +
  "<use href=\"#shape\" x=\"0\" clip-path=\"url(#left)\"/>" +
  "<use href=\"#shape\" x=\"12\"/>" +
  "<use href=\"#shape\" x=\"24\" clip-path=\"url(#right)\"/></svg>"
 img, err := Render([]byte(src), Options{Width:36,Height:8})
 if err != nil { t.Fatalf("Render() error = %v",err) }
 cases := []struct { x int; want bool }{
  {1,true},{3,true},{5,false},{10,false},
  {13,true},{18,true},{23,true},
  {25,false},{29,false},{31,false},{33,true},{35,true},
 }
 for _, tc := range cases {
  got := img.RGBAAt(tc.x,4).A != 0
  if got != tc.want { t.Errorf("pixel x=%d visible=%v, want %v",tc.x,got,tc.want) }
 }
}


// L1594: inherited clip-path must propagate through nested use shadow trees
// while remaining scoped to the outer instance that supplies the value.
func TestClipPathInheritancePropagatesThroughNestedUseInstances(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="8"><defs>` +
  `<clipPath id="left"><rect width="4" height="8"/></clipPath>` +
  `<g id="leaf"><rect width="12" height="8" fill="teal" style="clip-path:inherit"/></g>` +
  `<g id="middle"><use href="#leaf"/></g></defs>` +
  `<use href="#middle" x="0" clip-path="url(#left)"/>` +
  `<use href="#middle" x="16"/></svg>`
 img, err := Render([]byte(src), Options{Width:32,Height:8})
 if err != nil { t.Fatalf("Render() error = %v",err) }
 cases := []struct { x int; want bool }{
  {1,true},{3,true},{5,false},{10,false},
  {17,true},{21,true},{26,true},{29,false},
 }
 for _, tc := range cases {
  got := img.RGBAAt(tc.x,4).A != 0
  if got != tc.want { t.Errorf("pixel x=%d visible=%v, want %v",tc.x,got,tc.want) }
 }
}


// L1595: custom properties inherited through a nested use tree must be
// substituted before resolving the leaf's clip-path reference.
func TestClipPathCustomPropertyInheritanceThroughNestedUseInstances(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="8"><defs>` +
  `<clipPath id="left"><rect width="4" height="8"/></clipPath>` +
  `<g id="leaf"><rect width="12" height="8" fill="teal" style="clip-path:var(--instance-clip, none)"/></g>` +
  `<g id="middle"><use href="#leaf"/></g></defs>` +
  `<use href="#middle" x="0" style="--instance-clip:url(#left)"/>` +
  `<use href="#middle" x="16"/>` +
  `<use href="#middle" x="24" style="--instance-clip:url(#left)"/></svg>`
 img, err := Render([]byte(src), Options{Width:32,Height:8})
 if err != nil { t.Fatalf("Render() error = %v",err) }
 cases := []struct { x int; want bool }{
  {1,true},{3,true},{5,false},{10,false},
  {17,true},{21,true},{26,true},{29,false},
 }
 for _, tc := range cases {
  got := img.RGBAAt(tc.x,4).A != 0
  if got != tc.want { t.Errorf("pixel x=%d visible=%v, want %v",tc.x,got,tc.want) }
 }
}


// L1596: custom properties and nested var() fallbacks must remain available
// across three successive use shadow-tree boundaries.
func TestClipPathCustomPropertyInheritanceAcrossThreeNestedUseInstances(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="8"><defs>` +
  `<clipPath id="left"><rect width="4" height="8"/></clipPath>` +
  `<g id="leaf"><rect width="12" height="8" fill="teal" style="clip-path:var(--instance-clip, var(--fallback-clip, none))"/></g>` +
  `<g id="level-one"><use href="#leaf"/></g>` +
  `<g id="level-two"><use href="#level-one"/></g></defs>` +
  `<use href="#level-two" x="0" style="--instance-clip:url(#left)"/>` +
  `<use href="#level-two" x="16" style="--fallback-clip:url(#left)"/>` +
  `<use href="#level-two" x="28" style="--instance-clip:url(#left)"/></svg>`
 img, err := Render([]byte(src), Options{Width:40,Height:8})
 if err != nil { t.Fatalf("Render() error = %v",err) }
 cases := []struct { x int; want bool }{
  {1,true},{3,true},{5,false},{10,false},
  {17,true},{19,true},{21,false},{26,false},
  {29,true},{31,true},{33,false},{38,false},
 }
 for _, tc := range cases {
  got := img.RGBAAt(tc.x,4).A != 0
  if got != tc.want { t.Errorf("pixel x=%d visible=%v, want %v",tc.x,got,tc.want) }
 }
}


// L1597: objectBoundingBox clip geometry is mapped to each use instance's
// referenced geometry bounds, including the instance's x/y placement.
func TestUseObjectBoundingBoxClipPathUsesInstanceGeometryBounds(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="8"><defs>` +
  `<clipPath id="half" clipPathUnits="objectBoundingBox"><rect width=".5" height="1"/></clipPath>` +
  `<rect id="shape" width="12" height="8" fill="teal"/></defs>` +
  `<use href="#shape" x="0" clip-path="url(#half)"/>` +
  `<use href="#shape" x="16" clip-path="url(#half)"/></svg>`
 img, err := Render([]byte(src), Options{Width:32,Height:8})
 if err != nil { t.Fatalf("Render() error = %v",err) }
 cases := []struct { x int; want bool }{
  {1,true},{5,true},{6,false},{10,false},
  {17,true},{21,true},{22,false},{26,false},
 }
 for _, tc := range cases {
  got := img.RGBAAt(tc.x,4).A != 0
  if got != tc.want { t.Errorf("pixel x=%d visible=%v, want %v",tc.x,got,tc.want) }
 }
}


// L1598: objectBoundingBox clipping must compose the referenced group's
// transform after deriving bounds in the group's local coordinate system.
func TestUseObjectBoundingBoxClipPathComposesReferencedGroupTransform(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="8"><defs>` +
  `<clipPath id="half" clipPathUnits="objectBoundingBox"><rect width=".5" height="1"/></clipPath>` +
  `<g id="shape" transform="translate(3 0)"><rect x="2" width="8" height="8" fill="teal"/></g></defs>` +
  `<use href="#shape" x="0" clip-path="url(#half)"/>` +
  `<use href="#shape" x="16" clip-path="url(#half)"/></svg>`
 img, err := Render([]byte(src), Options{Width:32,Height:8})
 if err != nil { t.Fatalf("Render() error = %v",err) }
 cases := []struct { x int; want bool }{
  {4,false},{5,true},{7,true},{8,true},{9,false},{12,false},
  {20,false},{21,true},{23,true},{24,true},{25,false},{28,false},
 }
 for _, tc := range cases {
  got := img.RGBAAt(tc.x,4).A != 0
  if got != tc.want { t.Errorf("pixel x=%d visible=%v, want %v",tc.x,got,tc.want) }
 }
}


// L1599: objectBoundingBox bounds must include nested use geometry and each
// nested use's local placement before the outer use instance is positioned.
func TestUseObjectBoundingBoxClipPathUsesNestedUseGeometryBounds(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="36" height="8"><defs>` +
  `<clipPath id="half" clipPathUnits="objectBoundingBox"><rect width=".5" height="1"/></clipPath>` +
  `<rect id="leaf" x="2" width="8" height="8" fill="teal"/>` +
  `<g id="nested"><use href="#leaf" x="4"/></g></defs>` +
  `<use href="#nested" x="0" clip-path="url(#half)"/>` +
  `<use href="#nested" x="16" clip-path="url(#half)"/></svg>`
 img, err := Render([]byte(src), Options{Width:36,Height:8})
 if err != nil { t.Fatalf("Render() error = %v",err) }
 cases := []struct { x int; want bool }{
  {5,false},{6,true},{8,true},{9,true},{10,false},{12,false},
  {21,false},{22,true},{24,true},{25,true},{26,false},{28,false},
 }
 for _, tc := range cases {
  got := img.RGBAAt(tc.x,4).A != 0
  if got != tc.want { t.Errorf("pixel x=%d visible=%v, want %v",tc.x,got,tc.want) }
 }
}


// L1600: a symbol referenced by use establishes a viewBox viewport before
// its rendered geometry is used as the objectBoundingBox clipping frame.
func TestUseObjectBoundingBoxClipPathUsesSymbolViewportGeometryBounds(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="44" height="8"><defs>` +
  `<clipPath id="half" clipPathUnits="objectBoundingBox"><rect width=".5" height="1"/></clipPath>` +
  `<symbol id="shape" viewBox="0 0 10 8" preserveAspectRatio="none"><rect x="2" width="6" height="8" fill="teal"/></symbol>` +
  `</defs><use href="#shape" x="0" width="20" height="8" clip-path="url(#half)"/>` +
  `<use href="#shape" x="24" width="20" height="8" clip-path="url(#half)"/></svg>`
 img, err := Render([]byte(src), Options{Width:44,Height:8})
 if err != nil { t.Fatalf("Render() error = %v",err) }
 cases := []struct { x int; want bool }{
  {3,false},{4,true},{8,true},{9,true},{10,false},{15,false},
  {27,false},{28,true},{32,true},{33,true},{34,false},{39,false},
 }
 for _, tc := range cases {
  got := img.RGBAAt(tc.x,4).A != 0
  if got != tc.want { t.Errorf("pixel x=%d visible=%v, want %v",tc.x,got,tc.want) }
 }
}


// L1601: a referenced nested SVG establishes the same instance viewport
// mapping used by symbol references when deriving objectBoundingBox clips.
func TestUseObjectBoundingBoxClipPathUsesReferencedSVGViewportGeometryBounds(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="44" height="8"><defs>` +
  `<clipPath id="half" clipPathUnits="objectBoundingBox"><rect width=".5" height="1"/></clipPath>` +
  `<svg id="shape" viewBox="0 0 10 8" width="10" height="8" preserveAspectRatio="none"><rect x="2" width="6" height="8" fill="teal"/></svg>` +
  `</defs><use href="#shape" x="0" width="20" height="8" clip-path="url(#half)"/>` +
  `<use href="#shape" x="24" width="20" height="8" clip-path="url(#half)"/></svg>`
 img, err := Render([]byte(src), Options{Width:44,Height:8})
 if err != nil { t.Fatalf("Render() error = %v",err) }
 cases := []struct { x int; want bool }{
  {3,false},{4,true},{8,true},{9,true},{10,false},{15,false},
  {27,false},{28,true},{32,true},{33,true},{34,false},{39,false},
 }
 for _, tc := range cases {
  got := img.RGBAAt(tc.x,4).A != 0
  if got != tc.want { t.Errorf("pixel x=%d visible=%v, want %v",tc.x,got,tc.want) }
 }
}


// L1602: meet alignment offsets from a referenced SVG viewBox must be
// reflected in the geometry bounds used by objectBoundingBox clipping.
func TestUseObjectBoundingBoxClipPathRespectsReferencedSVGMeetAlignment(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="44" height="8"><defs>` +
  `<clipPath id="half" clipPathUnits="objectBoundingBox"><rect width=".5" height="1"/></clipPath>` +
  `<svg id="left" viewBox="0 0 10 8" width="10" height="8" preserveAspectRatio="xMinYMid meet"><rect x="2" width="6" height="8" fill="teal"/></svg>` +
  `<svg id="right" viewBox="0 0 10 8" width="10" height="8" preserveAspectRatio="xMaxYMid meet"><rect x="2" width="6" height="8" fill="teal"/></svg>` +
  `</defs><use href="#left" x="0" width="20" height="8" clip-path="url(#half)"/>` +
  `<use href="#right" x="24" width="20" height="8" clip-path="url(#half)"/></svg>`
 img, err := Render([]byte(src), Options{Width:44,Height:8})
 if err != nil { t.Fatalf("Render() error = %v",err) }
 cases := []struct { x int; want bool }{
  {1,false},{2,true},{4,true},{5,false},{8,false},
  {35,false},{36,true},{38,true},{39,false},{42,false},
 }
 for _, tc := range cases {
  got := img.RGBAAt(tc.x,4).A != 0
  if got != tc.want { t.Errorf("pixel x=%d visible=%v, want %v",tc.x,got,tc.want) }
 }
}


// L1603: xMid and vertical meet alignment offsets from referenced SVG viewports
// must be included in objectBoundingBox geometry used by use-instance clips.
func TestUseObjectBoundingBoxClipPathRespectsReferencedSVGXMidAndVerticalMeetAlignment(t *testing.T) {
 horizontal := `<svg xmlns="http://www.w3.org/2000/svg" width="44" height="8"><defs>` +
  `<clipPath id="half" clipPathUnits="objectBoundingBox"><rect width=".5" height="1"/></clipPath>` +
  `<svg id="center" viewBox="0 0 10 8" width="10" height="8" preserveAspectRatio="xMidYMid meet"><rect x="2" width="6" height="8" fill="teal"/></svg>` +
  `</defs><use href="#center" x="0" width="20" height="8" clip-path="url(#half)"/>` +
  `<use href="#center" x="24" width="20" height="8" clip-path="url(#half)"/></svg>`
 horizontalImage, err := Render([]byte(horizontal), Options{Width:44,Height:8})
 if err != nil { t.Fatalf("Render(horizontal meet alignment) error = %v",err) }
 for _, tc := range []struct{x int; want bool}{
  {6,false},{7,true},{9,true},{10,false},{12,false},
  {30,false},{31,true},{33,true},{34,false},{36,false},
 } {
  got := horizontalImage.RGBAAt(tc.x,4).A != 0
  if got != tc.want { t.Errorf("xMid pixel x=%d visible=%v, want %v",tc.x,got,tc.want) }
 }

 vertical := `<svg xmlns="http://www.w3.org/2000/svg" width="28" height="16"><defs>` +
  `<clipPath id="half" clipPathUnits="objectBoundingBox"><rect width=".5" height="1"/></clipPath>` +
  `<svg id="top" viewBox="0 0 10 8" width="10" height="8" preserveAspectRatio="xMidYMin meet"><rect x="2" width="6" height="8" fill="teal"/></svg>` +
  `<svg id="bottom" viewBox="0 0 10 8" width="10" height="8" preserveAspectRatio="xMidYMax meet"><rect x="2" width="6" height="8" fill="teal"/></svg>` +
  `</defs><use href="#top" x="0" width="10" height="16" clip-path="url(#half)"/>` +
  `<use href="#bottom" x="14" width="10" height="16" clip-path="url(#half)"/></svg>`
 verticalImage, err := Render([]byte(vertical), Options{Width:28,Height:16})
 if err != nil { t.Fatalf("Render(vertical meet alignment) error = %v",err) }
 for _, tc := range []struct{x,y int; want bool}{
  {3,1,true},{3,7,true},{3,9,false},{3,14,false},
  {17,1,false},{17,9,true},{17,14,true},
 } {
  got := verticalImage.RGBAAt(tc.x,tc.y).A != 0
  if got != tc.want { t.Errorf("vertical alignment pixel (%d,%d) visible=%v, want %v",tc.x,tc.y,got,tc.want) }
 }
}


// L1604: horizontal slice alignment on referenced SVG viewports must contribute
// the correct clipped geometry bounds to objectBoundingBox clips on each use.
func TestUseObjectBoundingBoxClipPathRespectsReferencedSVGSliceAlignment(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="36" height="20"><defs>` +
  `<clipPath id="half" clipPathUnits="objectBoundingBox"><rect width=".5" height="1"/></clipPath>` +
  `<svg id="left" viewBox="0 0 10 8" width="10" height="8" preserveAspectRatio="xMinYMid slice"><rect x="2" width="6" height="8" fill="teal"/></svg>` +
  `<svg id="right" viewBox="0 0 10 8" width="10" height="8" preserveAspectRatio="xMaxYMid slice"><rect x="2" width="6" height="8" fill="teal"/></svg>` +
  `</defs><use href="#left" x="0" y="0" width="8" height="16" clip-path="url(#half)"/>` +
  `<use href="#right" x="20" y="0" width="8" height="16" clip-path="url(#half)"/></svg>`
 img, err := Render([]byte(src), Options{Width:36,Height:20})
 if err != nil { t.Fatalf("Render(slice alignment) error = %v",err) }
 for _, tc := range []struct{x,y int; want bool}{
  {3,1,false},{4,1,true},{5,1,true},{6,1,false},{7,1,false},
  {23,1,false},{24,1,true},{25,1,true},{26,1,false},{27,1,false},
 } {
  got := img.RGBAAt(tc.x,tc.y).A != 0
  if got != tc.want { t.Errorf("slice alignment pixel (%d,%d) visible=%v, want %v",tc.x,tc.y,got,tc.want) }
 }
}


// L1605: a referenced SVG's slice-mapped paint must be intersected with both
// its own overflow viewport policy and the clipPath on the outer use instance.
func TestUseReferencedSVGSliceOverflowIntersectsInstanceClipPath(t *testing.T) {
 for _, tc := range []struct {
  name string
  overflow string
  insideViewport bool
 }{
  {name:"hidden-overflow",overflow:"hidden",insideViewport:false},
  {name:"visible-overflow",overflow:"visible",insideViewport:true},
 } {
  t.Run(tc.name,func(t *testing.T) {
   src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="32"><defs>` +
    `<clipPath id="instanceClip"><rect x="10" y="5" width="20" height="15"/></clipPath>` +
    `<svg id="referenced" viewBox="0 0 10 10" width="10" height="10" preserveAspectRatio="xMidYMin slice" overflow="`+tc.overflow+`">` +
    `<rect width="10" height="15" fill="teal"/></svg></defs>` +
    `<use href="#referenced" x="10" y="5" width="20" height="10" clip-path="url(#instanceClip)"/></svg>`
   img,err:=Render([]byte(src),Options{Width:40,Height:32})
   if err!=nil { t.Fatalf("Render() error = %v",err) }
   overflowPixel:=img.RGBAAt(15,18).A==255
   if overflowPixel!=tc.insideViewport {
    t.Errorf("slice overflow pixel (15,18) visible=%v, want %v",overflowPixel,tc.insideViewport)
   }
   if got:=img.RGBAAt(15,22).A; got!=0 {
    t.Errorf("instance clip must exclude pixel beyond clip region, alpha=%d",got)
   }
   if got:=img.RGBAAt(15,8).A; got!=255 {
    t.Errorf("pixel inside referenced viewport and instance clip alpha=%d, want 255",got)
   }
  })
 }
}


// L1606: yMax slice alignment must translate referenced SVG content before
// viewport overflow clipping, independently for repeated use instances.
func TestUseReferencedSVGSliceVerticalAlignmentBeforeOverflowClip(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="44" height="12"><defs>` +
  `<svg id="top" viewBox="0 0 10 10" width="10" height="10" preserveAspectRatio="xMidYMin slice" overflow="hidden"><rect width="10" height="2" fill="orange"/></svg>` +
  `<svg id="bottom" viewBox="0 0 10 10" width="10" height="10" preserveAspectRatio="xMidYMax slice" overflow="hidden"><rect width="10" height="2" fill="orange"/></svg>` +
  `</defs><use href="#top" x="0" y="0" width="20" height="10"/>` +
  `<use href="#bottom" x="24" y="0" width="20" height="10"/></svg>`
 img,err:=Render([]byte(src),Options{Width:44,Height:12})
 if err!=nil { t.Fatalf("Render(slice vertical alignment) error = %v",err) }
 for _,tc:=range []struct{x,y int; want bool}{
  {2,1,true},{2,3,true},{2,5,false},{2,9,false},
  {26,1,false},{26,3,false},{26,5,false},{26,9,false},
 } {
  got:=img.RGBAAt(tc.x,tc.y).A!=0
  if got!=tc.want { t.Errorf("slice alignment pixel (%d,%d) visible=%v, want %v",tc.x,tc.y,got,tc.want) }
 }
}


// L1607: visible overflow on a bottom-aligned slice may paint beyond the
// referenced viewport, but the outer use-instance ClipPath remains effective.
func TestUseReferencedSVGYMaxSliceVisibleOverflowIntersectsInstanceClip(t *testing.T) {
 src := `<svg xmlns="http://www.w3.org/2000/svg" width="48" height="24"><defs>` +
  `<clipPath id="overflowWindow"><rect x="24" y="0" width="20" height="4"/></clipPath>` +
  `<svg id="bottom" viewBox="0 0 10 10" width="10" height="10" preserveAspectRatio="xMidYMax slice" overflow="visible"><rect width="10" height="2" fill="purple"/></svg>` +
  `</defs><use href="#bottom" x="24" y="10" width="20" height="10" clip-path="url(#overflowWindow)"/></svg>`
 img,err:=Render([]byte(src),Options{Width:48,Height:24})
 if err!=nil { t.Fatalf("Render(yMax slice visible overflow) error = %v",err) }
 for _,tc:=range []struct{x,y int; want bool}{
  {26,1,true},  // paint outside the referenced viewport, admitted by outer clip
  {26,3,true},
  {26,5,false}, // outside the outer use-instance clip
  {26,11,false},// the source geometry is shifted above the viewport by yMax
 } {
  got:=img.RGBAAt(tc.x,tc.y).A!=0
  if got!=tc.want { t.Errorf("visible overflow/instance clip pixel (%d,%d) visible=%v, want %v",tc.x,tc.y,got,tc.want) }
 }
}


// L1608: slice mapping and referenced-viewport overflow must remain in the
// local coordinate system when the use instance is transformed by an ancestor.
func TestUseReferencedSVGYMaxSliceOverflowUnderTransformedAncestor(t *testing.T) {
 for _,tc:=range []struct{name,overflow string; outsideVisible bool}{
  {name:"hidden",overflow:"hidden",outsideVisible:false},
  {name:"visible",overflow:"visible",outsideVisible:true},
 } {
  t.Run(tc.name,func(t *testing.T) {
   src:=`<svg xmlns="http://www.w3.org/2000/svg" width="70" height="50"><g transform="translate(5 5) scale(1.5 1.25)"><defs>`+
    `<svg id="paint" viewBox="0 0 10 10" preserveAspectRatio="xMidYMax slice" overflow="`+tc.overflow+`"><rect width="10" height="10" fill="green"/></svg>`+
    `</defs><use href="#paint" x="10" y="10" width="20" height="10"/></g></svg>`
   img,err:=Render([]byte(src),Options{Width:70,Height:50})
   if err!=nil { t.Fatalf("Render(transformed yMax slice overflow) error = %v",err) }
   outside:=img.RGBAAt(25,10).A==255
   if outside!=tc.outsideVisible {
    t.Errorf("transformed overflow pixel (25,10) visible=%v, want %v",outside,tc.outsideVisible)
   }
   if got:=img.RGBAAt(25,22).A; got!=255 {
    t.Errorf("transformed viewport interior pixel alpha=%d, want 255",got)
   }
   if got:=img.RGBAAt(25,35).A; got!=0 {
    t.Errorf("pixel beyond transformed instance alpha=%d, want 0",got)
   }
  })
 }
}


// L1609: a slice-mapped referenced SVG nested inside a symbol contributes its
// own overflow clip; the enclosing symbol viewport independently clips the
// nested use's visible overflow after both coordinate mappings are composed.
func TestNestedUseReferencedSVGSliceOverflowComposesSymbolViewport(t *testing.T) {
 for _,tc:=range []struct{
  name,innerOverflow,outerOverflow string
  innerOutside,outerOutside bool
 }{
  {name:"both-visible",innerOverflow:"visible",outerOverflow:"visible",innerOutside:true,outerOutside:true},
  {name:"inner-hidden-outer-visible",innerOverflow:"hidden",outerOverflow:"visible",innerOutside:false,outerOutside:false},
  {name:"inner-visible-outer-hidden",innerOverflow:"visible",outerOverflow:"hidden",innerOutside:true,outerOutside:false},
 } {
  t.Run(tc.name,func(t *testing.T) {
   src:=`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30"><defs>`+
    `<svg id="sliceTarget" viewBox="0 0 10 10" preserveAspectRatio="xMidYMax slice" overflow="`+tc.innerOverflow+`"><rect x="-2" y="0" width="14" height="5" fill="teal"/></svg>`+
    `<symbol id="outerSymbol" viewBox="0 0 20 10" overflow="`+tc.outerOverflow+`"><use href="#sliceTarget" x="0" y="5" width="20" height="10"/></symbol>`+
    `</defs><use href="#outerSymbol" x="10" y="10" width="20" height="10"/></svg>`
   img,err:=Render([]byte(src),Options{Width:40,Height:30})
   if err!=nil { t.Fatalf("Render(nested slice use) error = %v",err) }
   for _,p:=range []struct{x,y int; want bool; label string}{
    {12,12,tc.innerOutside,"outside inner viewport but inside outer viewport"},
    {31,12,tc.outerOutside,"outside outer symbol viewport"},
    {12,17,true,"inside both viewports"},
   } {
    got:=img.RGBAAt(p.x,p.y).A==255
    if got!=p.want { t.Errorf("%s pixel (%d,%d) visible=%v, want %v",p.label,p.x,p.y,got,p.want) }
   }
  })
 }
}


// L1610: an instance clipPath and a referenced SVG's viewport overflow clip
// must both remain effective beneath a transformed, non-uniformly scaled
// ancestor. Visible SVG overflow may pass its viewport, but never its
// independent use-instance clipPath.
func TestTransformedReferencedSVGSliceOverflowIntersectsUseClipPath(t *testing.T) {
 for _,tc:=range []struct{name,overflow string; viewportOverflow bool}{
  {name:"visible-overflow",overflow:"visible",viewportOverflow:true},
  {name:"hidden-overflow",overflow:"hidden",viewportOverflow:false},
 } {
  t.Run(tc.name,func(t *testing.T) {
   src:=`<svg xmlns="http://www.w3.org/2000/svg" width="70" height="50"><defs>`+
    `<clipPath id="instanceClip" clipPathUnits="userSpaceOnUse"><rect x="10" y="0" width="5" height="40"/></clipPath>`+
    `<svg id="slicePaint" viewBox="0 0 10 10" preserveAspectRatio="xMidYMax slice" overflow="`+tc.overflow+`"><rect width="10" height="10" fill="green"/></svg>`+
    `</defs><g transform="translate(5 5) scale(1.5 1.25)"><use href="#slicePaint" x="10" y="10" width="20" height="10" clip-path="url(#instanceClip)"/></g></svg>`
   img,err:=Render([]byte(src),Options{Width:70,Height:50})
   if err!=nil { t.Fatalf("Render(transformed slice overflow with clipPath) error = %v",err) }
   if got:=img.RGBAAt(25,10).A==255; got!=tc.viewportOverflow {
    t.Errorf("viewport-overflow sample visible=%v, want %v",got,tc.viewportOverflow)
   }
   if got:=img.RGBAAt(30,10).A; got!=0 {
    t.Errorf("outside instance clip pixel alpha=%d, want 0",got)
   }
   if got:=img.RGBAAt(25,22).A; got!=255 {
    t.Errorf("transformed interior sample alpha=%d, want 255",got)
   }
  })
 }
}


// L1611: nested instance ClipPaths intersect with a slice-mapped referenced
// SVG viewport. The inner and outer clips remain independent constraints;
// visible overflow on the referenced SVG cannot escape either clip or the
// enclosing symbol's hidden viewport.
func TestNestedUseSliceOverflowIntersectsInnerAndOuterClipPaths(t *testing.T) {
 src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="25">
  <defs>
   <clipPath id="innerSliceClip" clipPathUnits="userSpaceOnUse"><rect x="2" y="0" width="8" height="10"/></clipPath>
   <clipPath id="outerSliceClip" clipPathUnits="userSpaceOnUse"><rect x="10" y="5" width="8" height="10"/></clipPath>
   <svg id="sliceTarget" viewBox="0 0 10 10" preserveAspectRatio="xMinYMid slice" overflow="visible">
    <rect x="0" y="0" width="20" height="10" fill="olive"/>
   </svg>
   <symbol id="sliceOuter" viewBox="0 0 20 10" overflow="hidden">
    <use href="#sliceTarget" x="0" y="0" width="20" height="10" clip-path="url(#innerSliceClip)"/>
   </symbol>
  </defs>
  <use href="#sliceOuter" x="10" y="5" width="20" height="10" clip-path="url(#outerSliceClip)"/>
 </svg>`)
 img,err:=Render(src,Options{Width:40,Height:25})
 if err!=nil { t.Fatalf("Render(nested slice with intersecting clips) error = %v",err) }
 if got:=img.RGBAAt(13,10); got!=(color.RGBA{R:128,G:128,A:255}) {
  t.Errorf("nested clip intersection pixel = %#v, want opaque olive",got)
 }
 for _,x:=range []int{11,19,22} {
  if got:=img.RGBAAt(x,10); got!=(color.RGBA{}) {
   t.Errorf("pixel outside nested slice/clip intersection at (%d,10) = %#v, want transparent",x,got)
  }
 }
}


// L1612: rotated and non-uniformly scaled ancestors must preserve the
// intersection semantics of nested use-instance ClipPaths around slice-mapped
// referenced SVG viewports. The combined result may never paint outside either
// independently rendered clip, and each clip must remove some paint.
func TestRotatedScaledNestedUseSliceClipPathsRemainIntersected(t *testing.T) {
 render := func(innerClip, outerClip bool) image.Image {
  inner := ""
  outer := ""
  if innerClip { inner = ` clip-path="url(#innerClip)"` }
  if outerClip { outer = ` clip-path="url(#outerClip)"` }
  src := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="70"><defs>` +
   `<clipPath id="innerClip" clipPathUnits="userSpaceOnUse"><rect x="1" y="1" width="10" height="8"/></clipPath>` +
   `<clipPath id="outerClip" clipPathUnits="userSpaceOnUse"><rect x="5" y="0" width="10" height="10"/></clipPath>` +
   `<svg id="sliceTarget" viewBox="0 0 10 10" preserveAspectRatio="xMaxYMid slice" overflow="visible"><rect x="-2" y="-2" width="24" height="14" fill="olive"/></svg>` +
   `<symbol id="outerSymbol" viewBox="0 0 20 10" overflow="visible"><use href="#sliceTarget" x="0" y="0" width="20" height="10"` + inner + `/></symbol>` +
   `</defs><g transform="translate(30 12) rotate(17) scale(1.3 0.85)"><use href="#outerSymbol" x="0" y="0" width="20" height="10"` + outer + `/></g></svg>`
  img, err := Render([]byte(src), Options{Width:80, Height:70})
  if err != nil { t.Fatalf("Render(innerClip=%v, outerClip=%v): %v", innerClip, outerClip, err) }
  return img
 }

 unrestricted := render(false, false)
 innerOnly := render(true, false)
 outerOnly := render(false, true)
 combined := render(true, true)
 alphaAt := func(img image.Image, x, y int) uint8 { _, _, _, a := img.At(x,y).RGBA(); return uint8(a >> 8) }
 var retained, innerExcluded, outerExcluded int
 for y := combined.Bounds().Min.Y; y < combined.Bounds().Max.Y; y++ {
  for x := combined.Bounds().Min.X; x < combined.Bounds().Max.X; x++ {
   base := alphaAt(unrestricted,x,y)
   in := alphaAt(innerOnly,x,y)
   out := alphaAt(outerOnly,x,y)
   both := alphaAt(combined,x,y)
   if both > in || both > out {
    t.Fatalf("combined nested clips escaped an individual clip at (%d,%d): both=%d inner=%d outer=%d", x,y,both,in,out)
   }
   if both > 0 { retained++ }
   if base > 0 && in == 0 { innerExcluded++ }
   if base > 0 && out == 0 { outerExcluded++ }
  }
 }
 if retained == 0 || innerExcluded == 0 || outerExcluded == 0 {
  t.Fatalf("clip interaction did not exercise all regions: retained=%d innerExcluded=%d outerExcluded=%d", retained,innerExcluded,outerExcluded)
 }
}


// L1613: xMin/xMid horizontal slice alignment must preserve the same
// independent inner/outer instance ClipPath intersection beneath rotation
// and non-uniform scaling as xMax alignment.
func TestRotatedScaledNestedUseSliceClipPathsAcrossHorizontalAlignments(t *testing.T) {
 for _, align := range []string{"xMinYMid", "xMidYMid"} {
  t.Run(align, func(t *testing.T) {
   render := func(innerClip, outerClip bool) image.Image {
    inner, outer := "", ""
    if innerClip { inner = ` clip-path="url(#innerClip)"` }
    if outerClip { outer = ` clip-path="url(#outerClip)"` }
    src := `<svg xmlns="http://www.w3.org/2000/svg" width="84" height="72"><defs>` +
     `<clipPath id="innerClip" clipPathUnits="userSpaceOnUse"><rect x="2" y="1" width="9" height="8"/></clipPath>` +
     `<clipPath id="outerClip" clipPathUnits="userSpaceOnUse"><rect x="6" y="0" width="11" height="10"/></clipPath>` +
     `<svg id="sliceTarget" viewBox="0 0 10 10" preserveAspectRatio="` + align + ` slice" overflow="visible"><rect x="-4" y="-2" width="28" height="14" fill="teal"/></svg>` +
     `<symbol id="outerSymbol" viewBox="0 0 20 10" overflow="visible"><use href="#sliceTarget" x="0" y="0" width="20" height="10"` + inner + `/></symbol>` +
     `</defs><g transform="translate(32 14) rotate(13) scale(1.2 0.9)"><use href="#outerSymbol" x="0" y="0" width="20" height="10"` + outer + `/></g></svg>`
    img, err := Render([]byte(src), Options{Width:84, Height:72})
    if err != nil { t.Fatalf("Render(innerClip=%v, outerClip=%v): %v", innerClip, outerClip, err) }
    return img
   }
   unrestricted := render(false, false)
   innerOnly := render(true, false)
   outerOnly := render(false, true)
   combined := render(true, true)
   alphaAt := func(img image.Image, x, y int) uint8 {
    _, _, _, a := img.At(x,y).RGBA()
    return uint8(a >> 8)
   }
   var retained, innerExcluded, outerExcluded int
   for y:=combined.Bounds().Min.Y; y<combined.Bounds().Max.Y; y++ {
    for x:=combined.Bounds().Min.X; x<combined.Bounds().Max.X; x++ {
     base:=alphaAt(unrestricted,x,y)
     in:=alphaAt(innerOnly,x,y)
     out:=alphaAt(outerOnly,x,y)
     both:=alphaAt(combined,x,y)
     if both>in || both>out {
      t.Fatalf("combined %s clips escaped an individual clip at (%d,%d): both=%d inner=%d outer=%d",align,x,y,both,in,out)
     }
     if both>0 { retained++ }
     if base>0 && in==0 { innerExcluded++ }
     if base>0 && out==0 { outerExcluded++ }
    }
   }
   if retained==0 || innerExcluded==0 || outerExcluded==0 {
    t.Fatalf("%s alignment did not exercise all regions: retained=%d innerExcluded=%d outerExcluded=%d",align,retained,innerExcluded,outerExcluded)
   }
  })
 }
}


// L1614: vertical slice alignment must retain independent nested instance
// ClipPaths when the referenced SVG is placed below rotation and
// non-uniform scaling. These cases complement the horizontal alignment matrix.
func TestRotatedScaledNestedUseSliceClipPathsAcrossVerticalAlignments(t *testing.T) {
 for _, align := range []string{"xMidYMin", "xMidYMax"} {
  t.Run(align, func(t *testing.T) {
   render := func(innerClip, outerClip bool) image.Image {
    inner, outer := "", ""
    if innerClip { inner = ` clip-path="url(#innerClip)"` }
    if outerClip { outer = ` clip-path="url(#outerClip)"` }
    src := `<svg xmlns="http://www.w3.org/2000/svg" width="86" height="74"><defs>` +
     `<clipPath id="innerClip" clipPathUnits="userSpaceOnUse"><rect x="1" y="2" width="11" height="7"/></clipPath>` +
     `<clipPath id="outerClip" clipPathUnits="userSpaceOnUse"><rect x="4" y="1" width="13" height="9"/></clipPath>` +
     `<svg id="sliceTarget" viewBox="0 0 10 10" preserveAspectRatio="` + align + ` slice" overflow="visible"><rect x="-3" y="-4" width="26" height="20" fill="purple"/></svg>` +
     `<symbol id="outerSymbol" viewBox="0 0 20 10" overflow="visible"><use href="#sliceTarget" x="0" y="0" width="20" height="10"` + inner + `/></symbol>` +
     `</defs><g transform="translate(31 15) rotate(-11) scale(1.15 0.88)"><use href="#outerSymbol" x="0" y="0" width="20" height="10"` + outer + `/></g></svg>`
    img, err := Render([]byte(src), Options{Width:86, Height:74})
    if err != nil { t.Fatalf("Render(innerClip=%v, outerClip=%v): %v", innerClip, outerClip, err) }
    return img
   }
   unrestricted := render(false, false)
   innerOnly := render(true, false)
   outerOnly := render(false, true)
   combined := render(true, true)
   alphaAt := func(img image.Image, x, y int) uint8 {
    _, _, _, a := img.At(x,y).RGBA()
    return uint8(a >> 8)
   }
   var retained, innerExcluded, outerExcluded int
   for y:=combined.Bounds().Min.Y; y<combined.Bounds().Max.Y; y++ {
    for x:=combined.Bounds().Min.X; x<combined.Bounds().Max.X; x++ {
     base:=alphaAt(unrestricted,x,y)
     in:=alphaAt(innerOnly,x,y)
     out:=alphaAt(outerOnly,x,y)
     both:=alphaAt(combined,x,y)
     if both>in || both>out {
      t.Fatalf("combined %s clips escaped an individual clip at (%d,%d): both=%d inner=%d outer=%d",align,x,y,both,in,out)
     }
     if both>0 { retained++ }
     if base>0 && in==0 { innerExcluded++ }
     if base>0 && out==0 { outerExcluded++ }
    }
   }
   if retained==0 || innerExcluded==0 || outerExcluded==0 {
    t.Fatalf("%s alignment did not exercise all regions: retained=%d innerExcluded=%d outerExcluded=%d",align,retained,innerExcluded,outerExcluded)
   }
  })
 }
}


// L1615: transforms attached at multiple levels of a nested use chain must
// compose without detaching either instance ClipPath from its own user space.
func TestNestedUseSliceClipPathsComposePerInstanceTransforms(t *testing.T) {
 render := func(innerClip, outerClip bool) image.Image {
  inner, outer := "", ""
  if innerClip { inner = ` clip-path="url(#innerClip)"` }
  if outerClip { outer = ` clip-path="url(#outerClip)"` }
  src := `<svg xmlns="http://www.w3.org/2000/svg" width="96" height="82"><defs>` +
   `<clipPath id="innerClip" clipPathUnits="userSpaceOnUse"><rect x="1" y="1" width="12" height="8"/></clipPath>` +
   `<clipPath id="outerClip" clipPathUnits="userSpaceOnUse"><rect x="3" y="0" width="15" height="11"/></clipPath>` +
   `<svg id="sliceTarget" viewBox="0 0 10 10" preserveAspectRatio="xMidYMax slice" overflow="visible"><g transform="translate(1 2) scale(0.9 1.1)"><rect x="-3" y="-2" width="24" height="16" fill="orange"/></g></svg>` +
   `<symbol id="innerSymbol" viewBox="0 0 20 10" overflow="visible"><use href="#sliceTarget" x="0" y="0" width="20" height="10" transform="translate(1 0) rotate(5)"` + inner + `/></symbol>` +
   `<symbol id="outerSymbol" viewBox="0 0 22 12" overflow="visible"><use href="#innerSymbol" x="1" y="1" width="20" height="10" transform="scale(0.95 1.05)"/></symbol>` +
   `</defs><g transform="translate(34 17) rotate(9)"><use href="#outerSymbol" x="0" y="0" width="22" height="12" transform="translate(2 1) scale(1.1 0.9)"` + outer + `/></g></svg>`
  img, err := Render([]byte(src), Options{Width:96, Height:82})
  if err != nil { t.Fatalf("Render(innerClip=%v, outerClip=%v): %v",innerClip,outerClip,err) }
  return img
 }
 unrestricted:=render(false,false)
 innerOnly:=render(true,false)
 outerOnly:=render(false,true)
 combined:=render(true,true)
 alphaAt:=func(img image.Image,x,y int) uint8 { _,_,_,a:=img.At(x,y).RGBA(); return uint8(a>>8) }
 var retained,innerExcluded,outerExcluded int
 for y:=combined.Bounds().Min.Y;y<combined.Bounds().Max.Y;y++ {
  for x:=combined.Bounds().Min.X;x<combined.Bounds().Max.X;x++ {
   base:=alphaAt(unrestricted,x,y)
   in:=alphaAt(innerOnly,x,y)
   out:=alphaAt(outerOnly,x,y)
   both:=alphaAt(combined,x,y)
   if both>in || both>out {
    t.Fatalf("composed transforms let combined clip escape at (%d,%d): both=%d inner=%d outer=%d",x,y,both,in,out)
   }
   if both>0 { retained++ }
   if base>0 && in==0 { innerExcluded++ }
   if base>0 && out==0 { outerExcluded++ }
  }
 }
 if retained==0 || innerExcluded==0 || outerExcluded==0 {
  t.Fatalf("transform composition did not exercise all clip regions: retained=%d innerExcluded=%d outerExcluded=%d",retained,innerExcluded,outerExcluded)
 }
}


// L1616: nested referenced-SVG viewport overflow, instantiated symbol viewport
// overflow, and an outer use-instance ClipPath are independent clipping
// constraints. Their combined result must equal an intersection, not a
// replacement or ordering-dependent widening of any individual boundary.
func TestNestedUseViewportOverflowAndInstanceClipPathsIntersect(t *testing.T) {
 render := func(innerOverflow, symbolOverflow string, outerClip bool) image.Image {
  clip := ""
  if outerClip { clip = ` clip-path="url(#outerClip)"` }
  src := `<svg xmlns="http://www.w3.org/2000/svg" width="90" height="72"><defs>` +
   `<clipPath id="outerClip" clipPathUnits="userSpaceOnUse"><rect x="5" y="1" width="12" height="8"/></clipPath>` +
   `<svg id="sliceTarget" viewBox="0 0 10 10" preserveAspectRatio="xMidYMid slice" overflow="` + innerOverflow + `"><rect x="-5" y="-4" width="30" height="18" fill="navy"/></svg>` +
   `<symbol id="outerSymbol" viewBox="0 0 20 10" overflow="` + symbolOverflow + `"><use href="#sliceTarget" x="0" y="0" width="20" height="10"/></symbol>` +
   `</defs><g transform="translate(31 16) rotate(12) scale(1.2 0.9)"><use href="#outerSymbol" x="0" y="0" width="20" height="10"` + clip + `/></g></svg>`
  img, err := Render([]byte(src), Options{Width:90, Height:72})
  if err != nil { t.Fatalf("Render(innerOverflow=%q, symbolOverflow=%q, outerClip=%v): %v",innerOverflow,symbolOverflow,outerClip,err) }
  return img
 }
 unrestricted := render("visible","visible",false)
 innerViewportOnly := render("hidden","visible",false)
 symbolViewportOnly := render("visible","hidden",false)
 outerClipOnly := render("visible","visible",true)
 combined := render("hidden","hidden",true)
 alphaAt := func(img image.Image,x,y int) uint8 { _,_,_,a:=img.At(x,y).RGBA(); return uint8(a>>8) }
 var retained, innerExcluded, symbolExcluded, clipExcluded int
 for y:=combined.Bounds().Min.Y;y<combined.Bounds().Max.Y;y++ {
  for x:=combined.Bounds().Min.X;x<combined.Bounds().Max.X;x++ {
   base:=alphaAt(unrestricted,x,y)
   inner:=alphaAt(innerViewportOnly,x,y)
   symbol:=alphaAt(symbolViewportOnly,x,y)
   clip:=alphaAt(outerClipOnly,x,y)
   both:=alphaAt(combined,x,y)
   if both>inner || both>symbol || both>clip {
    t.Fatalf("combined viewport/ClipPath result escaped an individual constraint at (%d,%d): combined=%d inner=%d symbol=%d clip=%d",x,y,both,inner,symbol,clip)
   }
   if both>0 { retained++ }
   if base>0 && inner==0 { innerExcluded++ }
   if base>0 && symbol==0 { symbolExcluded++ }
   if base>0 && clip==0 { clipExcluded++ }
  }
 }
 if retained==0 || innerExcluded==0 || symbolExcluded==0 || clipExcluded==0 {
  t.Fatalf("viewport/ClipPath intersection did not exercise all boundaries: retained=%d innerExcluded=%d symbolExcluded=%d clipExcluded=%d",retained,innerExcluded,symbolExcluded,clipExcluded)
 }
}


// L1617: objectBoundingBox is mapped from the complete nested-use instance
// geometry before the clipPath resource's own transform is applied. Moving
// the clip by one quarter of the normalized bbox must move its raster mask by
// the corresponding quarter of the instantiated width.
func TestNestedUseObjectBoundingBoxClipTransformUsesInstanceFrame(t *testing.T) {
 render := func(clipTransform string) image.Image {
  transform := ""
  if clipTransform != "" { transform = ` transform="` + clipTransform + `"` }
  src := `<svg xmlns="http://www.w3.org/2000/svg" width="90" height="60"><defs>` +
   `<clipPath id="instanceClip" clipPathUnits="objectBoundingBox"` + transform + `><rect x="0" y="0" width="0.5" height="1"/></clipPath>` +
   `<symbol id="innerFrame" viewBox="0 0 20 10"><g transform="translate(0 0)"><rect width="20" height="10" fill="orange"/></g></symbol>` +
   `<symbol id="outerFrame" viewBox="0 0 20 10"><use href="#innerFrame" width="20" height="10"/></symbol>` +
   `</defs><g transform="translate(5 4)"><use href="#outerFrame" x="20" y="20" width="40" height="20" clip-path="url(#instanceClip)"/></g></svg>`
  img, err := Render([]byte(src), Options{Width:90, Height:60})
  if err != nil { t.Fatalf("Render(clipPath transform=%q): %v",clipTransform,err) }
  return img
 }
 base:=render("")
 shifted:=render("translate(0.25 0)")
 alphaAt:=func(img image.Image,x,y int) uint8 { _,_,_,a:=img.At(x,y).RGBA(); return uint8(a>>8) }
 var compared,painted int
 // The target's instantiated bbox is 40 user units wide; a normalized
 // translation of 0.25 therefore shifts the clip by 10 device pixels.
 for y:=0;y<60;y++ {
  for x:=15;x<70;x++ {
   a:=alphaAt(base,x,y)
   b:=alphaAt(shifted,x+10,y)
   if a!=b {
    t.Fatalf("objectBoundingBox clip transform did not follow nested instance frame: base(%d,%d)=%d shifted(%d,%d)=%d",x,y,a,x+10,y,b)
   }
   if a>0 { painted++ }
   compared++
  }
 }
 if compared==0 || painted==0 {
  t.Fatalf("nested objectBoundingBox transform comparison was empty: compared=%d painted=%d",compared,painted)
 }
}


// L1618: exercise every x/y alignment combination for meet and slice. Two
// complementary viewport aspect ratios make horizontal and vertical spare
// space independently observable, so no alignment axis is accidentally
// untested merely because the viewport happens to have zero slack on it.
func TestNestedSVGViewportPreserveAspectRatioAllNineAlignments(t *testing.T) {
 alignments:=[]string{"xMinYMin","xMidYMin","xMaxYMin","xMinYMid","xMidYMid","xMaxYMid","xMinYMax","xMidYMax","xMaxYMax"}
 modes:=[]string{"meet","slice"}
 scenarios:=[]struct{name,viewBox,rect string; width,height int; axis string}{
  {name:"horizontal spare space",viewBox:"0 0 10 8",rect:`<rect x="0" y="0" width="2" height="2" fill="red"/>`,width:24,height:20,axis:"x"},
  {name:"vertical spare space",viewBox:"0 0 8 10",rect:`<rect x="0" y="0" width="2" height="2" fill="red"/>`,width:20,height:24,axis:"y"},
 }
 for _,scenario:=range scenarios {
  for _,mode:=range modes {
   for _,align:=range alignments {
    t.Run(scenario.name+"/"+align+" "+mode,func(t *testing.T){
     src:=fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d"><svg x="0" y="0" width="%d" height="%d" viewBox="%s" preserveAspectRatio="%s %s" overflow="visible">%s</svg></svg>`,
      scenario.width,scenario.height,scenario.width,scenario.height,scenario.viewBox,align,mode,scenario.rect)
     img,err:=Render([]byte(src),Options{Width:scenario.width,Height:scenario.height})
     if err!=nil {t.Fatalf("Render(%s %s): %v",align,mode,err)}
     var minX,minY,maxX,maxY int
     minX,minY=scenario.width,scenario.height
     maxX,maxY=-1,-1
     for y:=0;y<scenario.height;y++ {for x:=0;x<scenario.width;x++ {
      _,_,_,a:=img.At(x,y).RGBA();if a==0 {continue}
      if x<minX {minX=x};if y<minY {minY=y};if x>maxX {maxX=x};if y>maxY {maxY=y}
     }}
     if maxX<minX||maxY<minY {t.Fatalf("alignment %s %s produced no painted pixels",align,mode)}
     // For meet, the aligned axis has 0/half/full spare-space offset.
     // For slice, the same alignment controls which side is cropped; the
     // resulting painted extent must remain non-empty and within viewport.
     if minX<0||minY<0||maxX>=scenario.width||maxY>=scenario.height {
      t.Fatalf("alignment %s %s painted outside viewport: bounds=(%d,%d)-(%d,%d)",align,mode,minX,minY,maxX,maxY)
     }
     if scenario.axis=="x" {
      if mode=="meet" {
       want:=0
       if strings.Contains(align,"xMid") {want=2} else if strings.Contains(align,"xMax") {want=4}
       if minX!=want {t.Errorf("horizontal meet alignment %s minX=%d, want %d",align,minX,want)}
      }
     } else if mode=="meet" {
      want:=0
      if strings.Contains(align,"YMid") {want=2} else if strings.Contains(align,"YMax") {want=4}
      if minY!=want {t.Errorf("vertical meet alignment %s minY=%d, want %d",align,minY,want)}
     }
    })
   }
  }
 }
}


// L1619: mixed objectBoundingBox/userSpaceOnUse ClipPaths must remain
// independent constraints when a nested use chain crosses a slice-mapped
// referenced SVG viewport under a rotated, non-uniformly-scaled host.
func TestNestedUseMixedClipUnitsSliceViewportAndTransformedHostIntersect(t *testing.T) {
 render:=func(innerClip,outerClip bool) image.Image {
  inner,outer:="",""
  if innerClip {inner=` clip-path="url(#innerBBox)"`}
  if outerClip {outer=` clip-path="url(#outerUserSpace)"`}
  src:=`<svg xmlns="http://www.w3.org/2000/svg" width="110" height="90"><defs>`+
   `<clipPath id="innerBBox" clipPathUnits="objectBoundingBox"><rect x="0.1" y="0.1" width="0.7" height="0.8"/></clipPath>`+
   `<clipPath id="outerUserSpace" clipPathUnits="userSpaceOnUse"><path d="M4 1 H18 V12 H4 Z"/></clipPath>`+
   `<svg id="sliceViewport" viewBox="-5 3 30 12" preserveAspectRatio="xMaxYMin slice" overflow="visible"><rect x="-8" y="0" width="40" height="20" fill="teal"/></svg>`+
   `<symbol id="innerSymbol" viewBox="0 0 24 12" overflow="visible"><use href="#sliceViewport" x="1" y="0" width="22" height="12" transform="translate(0.5 0)" `+inner+`/></symbol>`+
   `<symbol id="outerSymbol" viewBox="0 0 24 12" overflow="visible"><use href="#innerSymbol" x="0" y="0" width="24" height="12"/></symbol>`+
   `</defs><g transform="translate(38 18) rotate(14) scale(1.25 0.8)"><use href="#outerSymbol" x="0" y="0" width="24" height="12" `+outer+`/></g></svg>`
  img,err:=Render([]byte(src),Options{Width:110,Height:90})
  if err!=nil {t.Fatalf("Render(innerClip=%v, outerClip=%v): %v",innerClip,outerClip,err)}
  return img
 }
 unrestricted:=render(false,false)
 innerOnly:=render(true,false)
 outerOnly:=render(false,true)
 combined:=render(true,true)
 alphaAt:=func(img image.Image,x,y int)uint8{_,_,_,a:=img.At(x,y).RGBA();return uint8(a>>8)}
 var retained,innerExcluded,outerExcluded int
 for y:=combined.Bounds().Min.Y;y<combined.Bounds().Max.Y;y++ {
  for x:=combined.Bounds().Min.X;x<combined.Bounds().Max.X;x++ {
   base:=alphaAt(unrestricted,x,y)
   in:=alphaAt(innerOnly,x,y)
   out:=alphaAt(outerOnly,x,y)
   both:=alphaAt(combined,x,y)
   if both>in||both>out {
    t.Fatalf("mixed-unit nested clips escaped an individual constraint at (%d,%d): combined=%d inner=%d outer=%d",x,y,both,in,out)
   }
   if both>0 {retained++}
   if base>0&&in==0 {innerExcluded++}
   if base>0&&out==0 {outerExcluded++}
  }
 }
 if retained==0||innerExcluded==0||outerExcluded==0 {
  t.Fatalf("mixed-unit slice intersection did not exercise all regions: retained=%d innerExcluded=%d outerExcluded=%d",retained,innerExcluded,outerExcluded)
 }
}


// L1621: verify the exact crop edge produced by preserveAspectRatio="... slice".
// The 10x8 / 24x20 and 8x10 / 20x24 viewport pairs create exactly one
// device-pixel of overflow on the tested axis. A narrow edge rectangle makes
// xMin/xMid/xMax and YMin/YMid/YMax offsets observable as absent, partial,
// or fully covered boundary pixels.
func TestNestedSVGViewportSliceAlignmentCropsExactEdges(t *testing.T) {
	xAlignments := []struct { name string; want int }{
		{"xMinYMid", 0}, {"xMidYMid", 1}, {"xMaxYMid", 2},
	}
	xLeftAlignments := []struct { name string; want int }{
		{"xMinYMid", 2}, {"xMidYMid", 1}, {"xMaxYMid", 0},
	}
	yAlignments := []struct { name string; want int }{
		{"xMidYMin", 2}, {"xMidYMid", 1}, {"xMidYMax", 0},
	}
	yBottomAlignments := []struct { name string; want int }{
		{"xMidYMin", 0}, {"xMidYMid", 1}, {"xMidYMax", 2},
	}
	render := func(t *testing.T, width, height int, viewBox, alignment, rect string) image.Image {
		src := fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d"><svg x="0" y="0" width="%d" height="%d" viewBox="%s" preserveAspectRatio="%s slice">%s</svg></svg>`,
			width, height, width, height, viewBox, alignment, rect,
		)
		img, err := Render([]byte(src), Options{Width: width, Height: height})
		if err != nil {
			t.Fatalf("Render(%s slice, viewBox=%q): %v", alignment, viewBox, err)
		}
		return img
	}
	assertCoverage := func(t *testing.T, img image.Image, x, y, want int) {
		t.Helper()
		_, _, _, a := img.At(x, y).RGBA()
		alpha := uint8(a >> 8)
		switch want {
		case 0:
			if alpha != 0 { t.Fatalf("boundary pixel (%d,%d) alpha=%d, want transparent", x, y, alpha) }
		case 1:
			if alpha == 0 || alpha == 255 { t.Fatalf("boundary pixel (%d,%d) alpha=%d, want partial coverage", x, y, alpha) }
		case 2:
			if alpha != 255 { t.Fatalf("boundary pixel (%d,%d) alpha=%d, want fully covered", x, y, alpha) }
		}
	}
	run := func(t *testing.T, width, height int, viewBox, rect string, sampleX, sampleY int, alignments []struct {
		name string
		want int
	}) {
		t.Helper()
		for _, alignment := range alignments {
			t.Run(alignment.name, func(t *testing.T) {
				img := render(t, width, height, viewBox, alignment.name, rect)
				assertCoverage(t, img, sampleX, sampleY, alignment.want)
			})
		}
	}
	t.Run("horizontal crop at right edge", func(t *testing.T) {
		run(t, 24, 20, "0 0 10 8", `<rect x="9.6" y="2" width="0.4" height="4" fill="red"/>`, 23, 10, xAlignments)
	})
	t.Run("horizontal crop at left edge", func(t *testing.T) {
		run(t, 24, 20, "0 0 10 8", `<rect x="0" y="2" width="0.4" height="4" fill="red"/>`, 0, 10, xLeftAlignments)
	})
	t.Run("vertical crop at top edge", func(t *testing.T) {
		run(t, 20, 24, "0 0 8 10", `<rect x="2" y="0" width="4" height="0.4" fill="red"/>`, 10, 0, yAlignments)
	})
	t.Run("vertical crop at bottom edge", func(t *testing.T) {
		run(t, 20, 24, "0 0 8 10", `<rect x="2" y="9.6" width="4" height="0.4" fill="red"/>`, 10, 23, yBottomAlignments)
	})
}


// L1622: preserveAspectRatio="none" must retain independent x/y scales and
// translate a non-zero viewBox origin on both root and nested SVG viewports.
// The optional meetOrSlice token is accepted but ignored when align is none.
func TestPreserveAspectRatioNoneUsesNonUniformScaleAndViewBoxOrigin(t *testing.T) {
	tests := []struct {
		name, source string
		width, height int
		want image.Rectangle
	}{
		{
			name: "root none",
			width: 20, height: 24,
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="24" viewBox="10 20 10 8" preserveAspectRatio="none"><rect x="10" y="20" width="2" height="2" fill="red"/></svg>`,
			want: image.Rect(0, 0, 4, 6),
		},
		{
			name: "root none meet token ignored",
			width: 20, height: 24,
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="24" viewBox="10 20 10 8" preserveAspectRatio="none meet"><rect x="10" y="20" width="2" height="2" fill="red"/></svg>`,
			want: image.Rect(0, 0, 4, 6),
		},
		{
			name: "root none slice token ignored",
			width: 20, height: 24,
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="24" viewBox="10 20 10 8" preserveAspectRatio="none slice"><rect x="10" y="20" width="2" height="2" fill="red"/></svg>`,
			want: image.Rect(0, 0, 4, 6),
		},
		{
			name: "nested none",
			width: 50, height: 50,
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50"><svg x="7" y="9" width="20" height="24" viewBox="10 20 10 8" preserveAspectRatio="none"><rect x="10" y="20" width="2" height="2" fill="red"/></svg></svg>`,
			want: image.Rect(7, 9, 11, 15),
		},
		{
			name: "nested none slice token ignored",
			width: 50, height: 50,
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50"><svg x="7" y="9" width="20" height="24" viewBox="10 20 10 8" preserveAspectRatio="none slice"><rect x="10" y="20" width="2" height="2" fill="red"/></svg></svg>`,
			want: image.Rect(7, 9, 11, 15),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render([]byte(tt.source), Options{Width: tt.width, Height: tt.height})
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			bounds := image.Rectangle{}
			found := false
			for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
				for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
					_, _, _, alpha := img.At(x, y).RGBA()
					if alpha == 0 {
						continue
					}
					if !found {
						bounds = image.Rect(x, y, x+1, y+1)
						found = true
					} else {
						bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
					}
				}
			}
			if !found {
				t.Fatal("expected painted rectangle, got transparent image")
			}
			if bounds != tt.want {
				t.Fatalf("painted bounds = %v, want %v", bounds, tt.want)
			}
		})
	}
}


// L1623: nested SVG viewBox mapping must compose with both ancestor and
// descendant transform lists without losing the viewport's x/y translation.
func TestNestedSVGViewBoxComposesWithAncestorAndDescendantTransforms(t *testing.T) {
	tests := []struct {
		name, source string
		want image.Rectangle
	}{
		{
			name: "ancestor translate and non-uniform scale",
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="120"><g transform="translate(5 6) scale(2 3)"><svg x="7" y="9" width="20" height="24" viewBox="10 20 10 8" preserveAspectRatio="none"><rect x="10" y="20" width="2" height="2" fill="red"/></svg></g></svg>`,
			want: image.Rect(19, 33, 27, 51),
		},
		{
			name: "descendant translate inside nested viewBox",
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="120"><g transform="translate(5 6) scale(2 3)"><svg x="7" y="9" width="20" height="24" viewBox="10 20 10 8" preserveAspectRatio="none"><g transform="translate(3 4)"><rect x="10" y="20" width="2" height="2" fill="red"/></g></svg></g></svg>`,
			want: image.Rect(31, 69, 39, 87),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render([]byte(tt.source), Options{Width: 120, Height: 120})
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			bounds := image.Rectangle{}
			found := false
			for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
				for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
					_, _, _, alpha := img.At(x, y).RGBA()
					if alpha == 0 {
						continue
					}
					pixel := image.Rect(x, y, x+1, y+1)
					if !found {
						bounds, found = pixel, true
					} else {
						bounds = bounds.Union(pixel)
					}
				}
			}
			if !found {
				t.Fatal("expected transformed rectangle, got transparent image")
			}
			if bounds != tt.want {
				t.Fatalf("painted bounds = %v, want %v", bounds, tt.want)
			}
		})
	}
}


// L1624: nested SVG viewport overflow defaults to clipping, while explicit
// visible/auto/initial values allow paint beyond that viewport. Hidden, clip,
// and scroll retain clipping; the outer SVG canvas remains the final boundary.
func TestNestedSVGViewportOverflowDefaultsAndOverrides(t *testing.T) {
	tests := []struct {
		name, overflowAttr, style string
		wantOutside bool
	}{
		{name: "unspecified defaults to clip", wantOutside: false},
		{name: "visible attribute", overflowAttr: "visible", wantOutside: true},
		{name: "visible CSS declaration", style: "overflow: visible", wantOutside: true},
		{name: "auto behaves as visible", overflowAttr: "auto", wantOutside: true},
		{name: "initial resets to visible", overflowAttr: "initial", wantOutside: true},
		{name: "unset resets to initial", overflowAttr: "unset", wantOutside: true},
		{name: "hidden clips", overflowAttr: "hidden", wantOutside: false},
		{name: "clip clips", overflowAttr: "clip", wantOutside: false},
		{name: "scroll clips without scrolling surface", overflowAttr: "scroll", wantOutside: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			styleAttr := ""
			if tt.style != "" {
				styleAttr = fmt.Sprintf(" style=%q", tt.style)
			}
			overflowAttr := ""
			if tt.overflowAttr != "" {
				overflowAttr = fmt.Sprintf(" overflow=%q", tt.overflowAttr)
			}
			src := fmt.Sprintf(
				`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20"><svg x="5" y="5" width="10" height="10"%s%s><rect x="8" y="2" width="4" height="4" fill="red"/></svg></svg>`,
				overflowAttr, styleAttr,
			)
			img, err := Render([]byte(src), Options{Width: 30, Height: 20})
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			inside := img.RGBAAt(14, 8).A == 255
			outside := img.RGBAAt(16, 8).A == 255
			if !inside {
				t.Fatal("paint inside nested viewport is missing")
			}
			if outside != tt.wantOutside {
				t.Fatalf("paint outside nested viewport visible=%v, want %v", outside, tt.wantOutside)
			}
		})
	}
}


// L1625: percentages in nested SVG descendants use that SVG's current user
// viewport (the viewBox when present), while nested x/y/width/height use the
// containing viewport. Returning from a nested SVG must restore the parent
// percentage basis for following siblings.
func TestNestedSVGPercentageGeometryUsesCurrentViewportAndRestoresParent(t *testing.T) {
	tests := []struct {
		name, source string
		want image.Rectangle
	}{
		{
			name: "viewBox establishes descendant percentage basis",
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80"><svg x="10%" y="25%" width="50%" height="50%" viewBox="10 20 40 20" preserveAspectRatio="none"><rect x="10%" y="25%" width="50%" height="50%" fill="red"/></svg></svg>`,
			want: image.Rect(15, 30, 40, 50),
		},
		{
			name: "nested viewport without viewBox uses viewport dimensions",
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80"><svg x="10%" y="12.5%" width="50%" height="50%"><rect x="10%" y="25%" width="50%" height="50%" fill="red"/></svg></svg>`,
			want: image.Rect(15, 20, 40, 40),
		},
		{
			name: "child viewport percentages use parent viewBox dimensions",
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80"><svg x="0" y="0" width="80" height="60" viewBox="10 20 40 30" preserveAspectRatio="none"><svg x="25%" y="50%" width="50%" height="50%" viewBox="100 200 20 10" preserveAspectRatio="none"><rect x="10%" y="20%" width="50%" height="50%" fill="red"/></svg></svg></svg>`,
			want: image.Rect(4, 0, 24, 11),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render([]byte(tt.source), Options{Width: 100, Height: 80})
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			bounds := image.Rectangle{}
			found := false
			for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
				for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
					if img.RGBAAt(x, y).A == 0 {
						continue
					}
					pixel := image.Rect(x, y, x+1, y+1)
					if !found {
						bounds, found = pixel, true
					} else {
						bounds = bounds.Union(pixel)
					}
				}
			}
			if !found {
				t.Fatal("expected percentage-positioned rectangle, got transparent image")
			}
			if bounds != tt.want {
				t.Fatalf("painted bounds = %v, want %v", bounds, tt.want)
			}
		})
	}
}


// L1626: nested viewport dimensions and descendant geometry share the
// computed font context of the declaring element, while rem remains rooted
// at the document root. Custom-property substitution must preserve those
// units and percentage references until used-value resolution.
func TestNestedSVGFontRelativeAndVariableLengthsUseScopedContext(t *testing.T) {
	tests := []struct {
		name, source string
		want image.Rectangle
	}{
		{
			name: "em ex rem and percentages",
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80" font-size="10px"><svg x="10" y="10" width="50" height="40" font-size="20px"><rect x="1em" y="1ex" width="50%" height="50%" fill="red"/></svg></svg>`,
			want: image.Rect(30, 20, 55, 40),
		},
		{
			name: "custom properties preserve font units and percentage basis",
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80" font-size="10px" style="--nested-width: 50%"><svg x="10" y="10" width="var(--nested-width)" height="40" font-size="20px" style="--rect-x: 1em; --rect-y: 1rem"><rect x="var(--rect-x)" y="var(--rect-y)" width="50%" height="50%" fill="red"/></svg></svg>`,
			want: image.Rect(30, 20, 55, 40),
		},
		{
			name: "nested font size changes do not leak to following siblings",
			source: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80" font-size="10px"><svg x="10" y="10" width="50" height="40" font-size="20px"><rect x="1em" y="1rem" width="10" height="10" fill="red"/></svg><rect x="1em" y="1rem" width="10" height="10" fill="blue"/></svg>`,
			want: image.Rect(10, 10, 40, 30),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render([]byte(tt.source), Options{Width: 100, Height: 80})
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			bounds := image.Rectangle{}
			found := false
			for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
				for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
					if img.RGBAAt(x, y).A == 0 {
						continue
					}
					pixel := image.Rect(x, y, x+1, y+1)
					if !found {
						bounds, found = pixel, true
					} else {
						bounds = bounds.Union(pixel)
					}
				}
			}
			if !found {
				t.Fatal("expected font-relative geometry, got transparent image")
			}
			if bounds != tt.want {
				t.Fatalf("painted bounds = %v, want %v", bounds, tt.want)
			}
		})
	}
}


// L1627: circle r percentages use the normalized viewport diagonal, while
// ellipse rx/ry percentages use the corresponding horizontal/vertical axis.
// Nested viewBox dimensions establish a new diagonal for descendant circles.
func TestSVGNormalizedDiagonalAndEllipsePercentageLengthBases(t *testing.T) {
	width, height := 120.0, 60.0
	diagonal := math.Hypot(width, height) / math.Sqrt2
	if got := normalizedSVGViewportDiagonal(width, height); math.Abs(got-diagonal) > 1e-9 {
		t.Fatalf("normalized viewport diagonal = %v, want %v", got, diagonal)
	}
	if got := svgCircleRadius("10%", width, height, 16, 16); math.Abs(got-diagonal*0.1) > 1e-9 {
		t.Fatalf("circle r percentage = %v, want %v", got, diagonal*0.1)
	}
	if got := svgCircleRadius("calc(10% + 2px)", width, height, 16, 16); math.Abs(got-(diagonal*0.1+2)) > 1e-9 {
		t.Fatalf("circle r calc percentage = %v, want %v", got, diagonal*0.1+2)
	}
	rx, ry := svgEllipseRadii("10%", "20%", width, height, 16, 16)
	if math.Abs(rx-width*0.1) > 1e-9 || math.Abs(ry-height*0.2) > 1e-9 {
		t.Fatalf("ellipse percentage radii = (%v, %v), want (%v, %v)", rx, ry, width*0.1, height*0.2)
	}
	rx, ry = svgEllipseRadii("calc(10% + 1px)", "max(10%, 4px)", width, height, 16, 16)
	if math.Abs(rx-(width*0.1+1)) > 1e-9 || math.Abs(ry-math.Max(height*0.1, 4)) > 1e-9 {
		t.Fatalf("ellipse math radii = (%v, %v), want (%v, %v)", rx, ry, width*0.1+1, math.Max(height*0.1, 4))
	}
	nestedWidth, nestedHeight := 40.0, 20.0
	nestedDiagonal := math.Hypot(nestedWidth, nestedHeight) / math.Sqrt2
	if got := svgCircleRadius("10%", nestedWidth, nestedHeight, 16, 16); math.Abs(got-nestedDiagonal*0.1) > 1e-9 {
		t.Fatalf("nested viewBox circle radius = %v, want %v", got, nestedDiagonal*0.1)
	}
	if math.Abs(nestedDiagonal-diagonal) < 1e-9 {
		t.Fatal("test viewports must establish distinct normalized diagonals")
	}
}


// L1628: stroke length percentages share the active viewport's normalized
// diagonal; nested viewBox contexts must use their own diagonal.
func TestSVGStrokeLengthPercentagesUseScopedNormalizedDiagonal(t *testing.T) {
	width, height := 120.0, 60.0
	diagonal := normalizedSVGViewportDiagonal(width, height)
	parent := svgStyle{viewportDiagonal: diagonal, fontSize: 16, rootFontSize: 16}
	assertClose := func(name string, got, want float64) {
		t.Helper()
		if !finiteMatrixValue(got) || math.Abs(got-want) > 1e-9 {
			t.Fatalf("%s = %v, want %v", name, got, want)
		}
	}
	assertClose("stroke-width percentage", svgStrokeLength("10%", math.NaN(), parent), diagonal*0.1)
	assertClose("stroke-dashoffset percentage", svgStrokeLength("-5%", math.NaN(), parent), -diagonal*0.05)
	assertClose("stroke calc percentage", svgStrokeLength("calc(10% + 2px)", math.NaN(), parent), diagonal*0.1+2)

	dashes := parseDashArrayWithViewport("10% 5% calc(2% + 3px)", parent)
	if len(dashes) != 3 {
		t.Fatalf("dash array length = %d, want 3 (values %v)", len(dashes), dashes)
	}
	assertClose("first dash percentage", dashes[0], diagonal*0.1)
	assertClose("second dash percentage", dashes[1], diagonal*0.05)
	assertClose("third dash calc percentage", dashes[2], diagonal*0.02+3)

	nested := parent
	nested.viewportDiagonal = normalizedSVGViewportDiagonal(40, 20)
	assertClose("nested stroke-width percentage", svgStrokeLength("10%", math.NaN(), nested), nested.viewportDiagonal*0.1)
	assertClose("parent stroke-width after nested scope", svgStrokeLength("10%", math.NaN(), parent), diagonal*0.1)
	if math.Abs(nested.viewportDiagonal-diagonal) < 1e-9 {
		t.Fatal("nested and parent viewports must have distinct normalized diagonals")
	}
}


// L1629: vector-effect changes how the resolved stroke is painted, but does
// not change the viewport basis used to compute percentage stroke lengths.
func TestSVGNonScalingStrokeUsesScopedViewportLengthAndTransform(t *testing.T) {
	diagonal := normalizedSVGViewportDiagonal(120, 60)
	parent := svgStyle{
		fill: color.Black, visibility: "visible", strokeWidth: 1,
		viewportDiagonal: diagonal, fontSize: 16, rootFontSize: 16,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	node := &svgNode{name: "path", attrs: map[string]string{
		"d": "M0 0L20 0", "stroke": "black",
		"style": "--sw: 10%; stroke-width: var(--sw); stroke-dasharray: 5% 2px; vector-effect: non-scaling-stroke",
	}}
	style := styleFor(node, parent)
	wantWidth := diagonal * 0.1
	if !style.nonScalingStroke {
		t.Fatal("vector-effect custom style did not enable non-scaling stroke")
	}
	if math.Abs(style.strokeWidth-wantWidth) > 1e-9 {
		t.Fatalf("computed stroke width = %v, want %v", style.strokeWidth, wantWidth)
	}
	if len(style.dashArray) != 2 || math.Abs(style.dashArray[0]-diagonal*0.05) > 1e-9 || math.Abs(style.dashArray[1]-2) > 1e-9 {
		t.Fatalf("computed dash array = %v, want [%v 2]", style.dashArray, diagonal*0.05)
	}

	// vector-effect is non-inherited: a child returns to ordinary stroke
	// unless it explicitly opts in (or requests inherit).
	child := &svgNode{name: "path", attrs: map[string]string{"d": "M0 0L1 0"}}
	childStyle := styleFor(child, style)
	if childStyle.nonScalingStroke {
		t.Fatal("non-scaling-stroke leaked to a child without an explicit value")
	}
	inheritedChild := &svgNode{name: "path", attrs: map[string]string{"d": "M0 0L1 0", "vector-effect": "inherit"}}
	if !styleFor(inheritedChild, style).nonScalingStroke {
		t.Fatal("explicit vector-effect: inherit did not preserve parent value")
	}

	nested := parent
	nested.viewportDiagonal = normalizedSVGViewportDiagonal(40, 20)
	nestedStyle := styleFor(node, nested)
	if math.Abs(nestedStyle.strokeWidth-nested.viewportDiagonal*0.1) > 1e-9 {
		t.Fatalf("nested computed stroke width = %v, want %v", nestedStyle.strokeWidth, nested.viewportDiagonal*0.1)
	}
	if math.Abs(style.strokeWidth-wantWidth) > 1e-9 {
		t.Fatalf("parent computed stroke width changed after nested style: %v, want %v", style.strokeWidth, wantWidth)
	}

	// Ordinary strokes scale with the affine area scale; non-scaling strokes
	// retain their CSS-pixel width after the geometry is transformed.
	transform := matrix{a: 3, d: 2}
	ordinary := style
	ordinary.nonScalingStroke = false
	scaledWidth := strokePixels(ordinary, transform)
	hostWidth := style.strokeWidth
	if math.Abs(scaledWidth-hostWidth*math.Sqrt6) > 1e-9 {
		t.Fatalf("ordinary stroke width under transform = %v, want %v", scaledWidth, hostWidth*math.Sqrt6)
	}
	if math.Abs(hostWidth-style.strokeWidth) > 1e-9 {
		t.Fatalf("non-scaling stroke width changed under transform: %v", hostWidth)
	}
}


// L1630: non-scaling stroke geometry is transformed into host coordinates,
// while its stroke width remains a host-space value. Paint-bound estimation
// deliberately declines unsupported marker and non-scaling-stroke cases.
func TestSVGNonScalingStrokeTransformAndPaintBoundsScope(t *testing.T) {
	m := matrix{a: 2, b: 1, c: 3, d: 4, e: 5, f: 6}
	points := []pathPoint{{x: 1, y: 2}, {x: 3, y: 4}}
	mapped := transformFloatPoints(points, m)
	if len(mapped) != 2 {
		t.Fatalf("transformed point count = %d, want 2", len(mapped))
	}
	for i, point := range points {
		x, y := m.point(point.x, point.y)
		if math.Abs(mapped[i].x-x) > 1e-9 || math.Abs(mapped[i].y-y) > 1e-9 {
			t.Fatalf("transformed point %d = (%v,%v), want (%v,%v)", i, mapped[i].x, mapped[i].y, x, y)
		}
	}

	style := svgStyle{strokeWidth: 6, nonScalingStroke: true, fill: color.Black, visibility: "visible", lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16}
	if got := strokePixels(style, m); math.Abs(got-6*math.Sqrt(math.Abs(m.a*m.d-m.b*m.c))) > 1e-9 {
		t.Fatalf("ordinary affine stroke metric = %v", got)
	}
	// non-scaling-stroke painting passes the transformed points to the
	// identity-space stroke rasterizer, so the width argument is unchanged.
	hostWidth := style.strokeWidth
	if hostWidth != 6 {
		t.Fatalf("host-space non-scaling stroke width = %v, want 6", hostWidth)
	}

	shape := &svgNode{name: "path", attrs: map[string]string{
		"d": "M0 0L10 0", "stroke": "black", "vector-effect": "non-scaling-stroke",
	}}
	parent := svgStyle{fill: color.Black, visibility: "visible", strokeWidth: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16}
	if _, ok := svgStrokeBoundsExpansion(shape, parent); ok {
		t.Fatal("non-scaling stroke must not be classified as local-space stroke bounds")
	}
	use := &svgNode{name: "use", attrs: map[string]string{"href": "#shape"}}
	if svgSubtreeHasSupportedPaintBounds(use, parent, map[string]*svgNode{"shape": shape}, nil) {
		t.Fatal("use instance with non-scaling stroke must remain outside supported paint-bound subset")
	}
	marked := &svgNode{name: "path", attrs: map[string]string{"d": "M0 0L10 0", "stroke": "black", "marker-end": "url(#arrow)"}}
	if _, ok := svgStrokeBoundsExpansion(marked, parent); ok {
		t.Fatal("marker-bearing stroke must not be classified as ordinary local-space bounds")
	}
}

// L1634: resource-aware Marker extents are not yet part of the local geometry
// bounds model. Every marker position, inherited marker values, and <use>
// instances must therefore fail closed rather than return clipped bounds.
func TestSVGMarkerPaintBoundsFailClosedAcrossPositionsAndUse(t *testing.T) {
	parent := svgStyle{fill: color.Black, visibility: "visible", strokeWidth: 1, lineCap: "butt", lineJoin: "round", miterLimit: 4, fontSize: 16}
	for _, property := range []string{"marker-start", "marker-mid", "marker-end"} {
		t.Run(property, func(t *testing.T) {
			marked := &svgNode{name: "path", attrs: map[string]string{
				"d": "M0 0L10 0", "stroke": "black", property: "url(#arrow)",
			}}
			if _, ok := svgStrokeBoundsExpansion(marked, parent); ok {
				t.Fatalf("%s must reject ordinary local-space bounds", property)
			}
			if svgSubtreeHasSupportedPaintBounds(marked, parent, nil, nil) {
				t.Fatalf("%s must reject supported subtree paint bounds", property)
			}
			use := &svgNode{name: "use", attrs: map[string]string{"href": "#marked"}}
			if svgSubtreeHasSupportedPaintBounds(use, parent, map[string]*svgNode{"marked": marked}, nil) {
				t.Fatalf("<use> of %s geometry must reject supported subtree paint bounds", property)
			}
		})
	}

	for _, property := range []string{"marker-start", "marker-mid", "marker-end"} {
		t.Run("inherited-"+property, func(t *testing.T) {
			inherited := svgStyle{fill: color.Black, visibility: "visible", strokeWidth: 1,
				lineCap: "butt", lineJoin: "round", miterLimit: 4, fontSize: 16}
			switch property {
			case "marker-start":
				inherited.markerStart = "url(#inherited)"
			case "marker-mid":
				inherited.markerMid = "url(#inherited)"
			case "marker-end":
				inherited.markerEnd = "url(#inherited)"
			}
			child := &svgNode{name: "path", attrs: map[string]string{"d": "M0 0L10 0", "stroke": "black"}}
			if _, ok := svgStrokeBoundsExpansion(child, inherited); ok {
				t.Fatalf("inherited %s must reject ordinary local-space bounds", property)
			}
			child.attrs["style"] = property + ":none"
			if _, ok := svgStrokeBoundsExpansion(child, inherited); !ok {
				t.Fatalf("explicit %s:none should restore ordinary stroke bounds eligibility", property)
			}
		})
	}

	for _, property := range []string{"marker-start", "marker-mid", "marker-end"} {
		t.Run("group-inherited-"+property, func(t *testing.T) {
			group := &svgNode{name: "g", attrs: map[string]string{property: "url(#group-marker)"}, children: []*svgNode{{name: "path", attrs: map[string]string{
				"d": "M0 0L10 0", "stroke": "black",
			}}}}
			if svgSubtreeHasSupportedPaintBounds(group, parent, nil, nil) {
				t.Fatalf("group-inherited %s must reject subtree paint bounds", property)
			}
		})
	}

	for _, property := range []string{"marker-start", "marker-mid", "marker-end"} {
		t.Run("use-own-"+property, func(t *testing.T) {
			use := &svgNode{name: "use", attrs: map[string]string{
				"href": "#plain", property: "url(#use-marker)",
			}}
			plain := &svgNode{name: "path", attrs: map[string]string{"d": "M0 0L10 0"}}
			if svgSubtreeHasSupportedPaintBounds(use, parent, map[string]*svgNode{"plain": plain}, nil) {
				t.Fatalf("<use> with %s must reject supported subtree paint bounds", property)
			}
		})
	}
}


// L1631: marker properties participate in the inherited SVG style cascade.
// Marker resource painting is implemented in marker.go; this test locks down
// the computed values consumed by that renderer.
func TestSVGMarkerPropertiesResolveThroughPresentationAndCSSCascade(t *testing.T) {
	root := &svgNode{name: "path", attrs: map[string]string{
		"marker-start": "url(#root-start)",
		"style": "--marker-mid: url(#css-mid); marker-mid: var(--marker-mid); marker-end: url(#root-end)",
	}}
	rootStyle := styleFor(root, svgStyle{
		fill: color.Black, visibility: "visible", strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
	})
	if rootStyle.markerStart != "url(#root-start)" {
		t.Fatalf("presentation marker-start = %q, want url(#root-start)", rootStyle.markerStart)
	}
	if rootStyle.markerMid != "url(#css-mid)" {
		t.Fatalf("CSS marker-mid with custom property = %q, want url(#css-mid)", rootStyle.markerMid)
	}
	if rootStyle.markerEnd != "url(#root-end)" {
		t.Fatalf("CSS marker-end = %q, want url(#root-end)", rootStyle.markerEnd)
	}

	child := &svgNode{name: "path", attrs: map[string]string{
		"style": "marker-start: inherit; marker-mid: none",
	}}
	childStyle := styleFor(child, rootStyle)
	if childStyle.markerStart != rootStyle.markerStart {
		t.Fatalf("inherited marker-start = %q, want %q", childStyle.markerStart, rootStyle.markerStart)
	}
	if childStyle.markerMid != "none" {
		t.Fatalf("explicit marker-mid none = %q, want none", childStyle.markerMid)
	}
	if childStyle.markerEnd != rootStyle.markerEnd {
		t.Fatalf("inherited marker-end = %q, want %q", childStyle.markerEnd, rootStyle.markerEnd)
	}
}


// L1696: nested SVG overflow and clip:rect() are independent clipping
// constraints. With overflow:visible, clip:rect() may extend beyond the
// nested viewport; with overflow:hidden, the two regions are intersected.
// preserveAspectRatio changes the user-to-viewport mapping used by the clip.
func TestNestedSVGClipRectIntersectsOverflowViewport(t *testing.T) {
	for _, tc := range []struct {
		name, preserve, overflow string
		outsideViewport bool
	}{
		{name: "none visible", preserve: "none", overflow: "visible", outsideViewport: true},
		{name: "none hidden", preserve: "none", overflow: "hidden"},
		{name: "meet visible", preserve: "xMidYMid meet", overflow: "visible"},
		{name: "meet hidden", preserve: "xMidYMid meet", overflow: "hidden"},
		{name: "slice visible", preserve: "xMidYMid slice", overflow: "visible", outsideViewport: true},
		{name: "slice hidden", preserve: "xMidYMid slice", overflow: "hidden"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12">
				<svg x="2" y="1" width="20" height="10" viewBox="0 0 10 10"
					preserveAspectRatio="` + tc.preserve + `" overflow="` + tc.overflow + `"
					style="clip: rect(0px, 30px, 10px, -1px)">
					<rect x="-1" y="0" width="12" height="10" fill="red"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 24, Height: 12})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if got := img.RGBAAt(10, 5); got != (color.RGBA{R: 255, A: 255}) {
				t.Errorf("interior pixel = %#v, want opaque red", got)
			}
			gotOutside := img.RGBAAt(23, 5)
			if tc.outsideViewport {
				if gotOutside != (color.RGBA{R: 255, A: 255}) {
					t.Errorf("overflow-visible outside pixel = %#v, want opaque red", gotOutside)
				}
			} else if gotOutside != (color.RGBA{}) {
				t.Errorf("overflow-hidden outside pixel = %#v, want transparent", gotOutside)
			}
		})
	}
}


// L1697: overflow values on nested SVG elements control whether descendants
// may paint outside that element's viewport. The sample point is deliberately
// outside the 10x10 nested viewport but remains inside the root SVG canvas.
func TestNestedSVGOverflowViewportClippingValues(t *testing.T) {
	for _, tc := range []struct {
		name, parentOverflow, overflow string
		wantOutside bool
	}{
		{name: "visible", overflow: "visible", wantOutside: true},
		{name: "hidden", overflow: "hidden"},
		{name: "auto", overflow: "auto", wantOutside: true},
		{name: "scroll", overflow: "scroll"},
		{name: "clip", overflow: "clip"},
		{name: "default", wantOutside: false},
		{name: "invalid computes visible", overflow: "not-a-value", wantOutside: true},
		{name: "inherit hidden", parentOverflow: "hidden", overflow: "inherit"},
		{name: "inherit visible", parentOverflow: "visible", overflow: "inherit", wantOutside: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := ""
			if tc.parentOverflow != "" {
				parent = ` overflow="` + tc.parentOverflow + `"`
			}
			overflow := ""
			if tc.overflow != "" {
				overflow = ` overflow="` + tc.overflow + `"`
			}
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12">
				<g` + parent + `>
					<svg x="2" y="1" width="10" height="10"` + overflow + `>
						<rect x="0" y="0" width="20" height="10" fill="red"/>
					</svg>
				</g>
			</svg>`)
			img, err := Render(src, Options{Width: 24, Height: 12})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := img.RGBAAt(15, 5)
			if tc.wantOutside {
				if got != (color.RGBA{R: 255, A: 255}) {
					t.Errorf("outside-viewport pixel = %#v, want opaque red", got)
				}
			} else if got != (color.RGBA{}) {
				t.Errorf("outside-viewport pixel = %#v, want transparent", got)
			}
			if inside := img.RGBAAt(5, 5); inside != (color.RGBA{R: 255, A: 255}) {
				t.Errorf("inside-viewport pixel = %#v, want opaque red", inside)
			}
		})
	}
}


// L1698: fractional nested viewport edges use subpixel coverage. A pure
// translation moves the same fractional viewport boundary without changing
// its dimensions; both cases must preserve partial edge coverage.
func TestNestedSVGViewportFractionalEdgesAndTranslation(t *testing.T) {
	for _, tc := range []struct {
		name, transform string
		leftX, rightX int
		wantLeft, wantRight uint8
	}{
		{name: "fractional origin and extent", leftX: 2, rightX: 12, wantLeft: 191, wantRight: 191},
		{name: "translated fractional viewport", transform: "translate(0.5 0)", leftX: 2, rightX: 13, wantLeft: 64, wantRight: 64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transform := ""
			if tc.transform != "" {
				transform = ` transform="` + tc.transform + `"`
			}
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
				<svg x="2.25" y="1" width="10.5" height="9"` + transform + ` overflow="hidden">
					<rect x="-2" y="0" width="30" height="9" fill="red"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 20, Height: 12})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for _, edge := range []struct {
				name string
				x int
				want uint8
			}{
				{name: "left", x: tc.leftX, want: tc.wantLeft},
				{name: "right", x: tc.rightX, want: tc.wantRight},
			} {
				got := img.RGBAAt(edge.x, 5)
				if got.A != edge.want || got.R != edge.want {
					t.Errorf("%s edge pixel = %#v, want premultiplied red alpha %d", edge.name, got, edge.want)
				}
			}
			if outside := img.RGBAAt(18, 5); outside != (color.RGBA{}) {
				t.Errorf("far outside pixel = %#v, want transparent", outside)
			}
		})
	}
}


// L1699: viewport clipping is evaluated in device space through the inverse
// affine transform. Scale creates fractional horizontal/vertical boundaries;
// rotation maps the local rectangle to a different device-space orientation.
func TestNestedSVGViewportClippingUnderScaleAndRotation(t *testing.T) {
	newOpaqueLayer := func() *image.RGBA {
		layer := image.NewRGBA(image.Rect(0, 0, 20, 12))
		for y := 0; y < 12; y++ {
			for x := 0; x < 20; x++ {
				layer.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
			}
		}
		return layer
	}
	t.Run("non-uniform scale fractional edge", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 20, 12))
		transform := matrix{a: 2, d: 1.5, e: 2, f: 0}
		if err := compositeNestedSVGViewport(dst, newOpaqueLayer(), transform, 0, 0, 4, 3, 1); err != nil {
			t.Fatalf("compositeNestedSVGViewport() error = %v", err)
		}
		for _, tc := range []struct {
			x, y int
			want uint8
		}{
			{x: 2, y: 0, want: 255},
			{x: 9, y: 4, want: 128},
			{x: 10, y: 2, want: 0},
			{x: 5, y: 5, want: 0},
		} {
			got := dst.RGBAAt(tc.x, tc.y)
			if got.A != tc.want || got.R != tc.want {
				t.Errorf("pixel (%d,%d) = %#v, want premultiplied red alpha %d", tc.x, tc.y, got, tc.want)
			}
		}
	})
	t.Run("quarter turn rotation", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 20, 12))
		// Maps local [0,4]x[0,2] to device [8,10]x[2,6].
		transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 10, f: 2}
		if err := compositeNestedSVGViewport(dst, newOpaqueLayer(), transform, 0, 0, 4, 2, 1); err != nil {
			t.Fatalf("compositeNestedSVGViewport() error = %v", err)
		}
		for y := 2; y < 6; y++ {
			for x := 8; x < 10; x++ {
				if got := dst.RGBAAt(x, y); got != (color.RGBA{R: 255, A: 255}) {
					t.Errorf("interior pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			}
		}
		for _, point := range []image.Point{{X: 7, Y: 3}, {X: 10, Y: 3}, {X: 9, Y: 6}} {
			if got := dst.RGBAAt(point.X, point.Y); got != (color.RGBA{}) {
				t.Errorf("outside pixel %v = %#v, want transparent", point, got)
			}
		}
	})
}


// L1700: the root SVG viewport and the output raster have the same finite
// device-space extent. Root overflow may affect overflow semantics in an
// embedding host, but Render cannot expose pixels outside its output surface.
func TestRootSVGOverflowNeverEscapesOutputSurface(t *testing.T) {
	for _, tc := range []struct {
		name, overflow, style string
	}{
		{name: "omitted default"},
		{name: "visible attribute", overflow: "visible"},
		{name: "hidden attribute", overflow: "hidden"},
		{name: "auto attribute", overflow: "auto"},
		{name: "scroll attribute", overflow: "scroll"},
		{name: "visible CSS", style: "overflow: visible"},
		{name: "hidden CSS", style: "overflow: hidden"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			overflowAttr := ""
			if tc.overflow != "" {
				overflowAttr = ` overflow="` + tc.overflow + `"`
			}
			styleAttr := ""
			if tc.style != "" {
				styleAttr = ` style="` + tc.style + `"`
			}
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8"` + overflowAttr + styleAttr + `>
				<rect x="-4" y="1" width="20" height="6" fill="red"/>
			</svg>`)
			img, err := Render(src, Options{Width: 10, Height: 8})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if got := img.Bounds(); got != image.Rect(0, 0, 10, 8) {
				t.Fatalf("output bounds = %v, want (0,0)-(10,8)", got)
			}
			for _, point := range []image.Point{{X: 0, Y: 4}, {X: 9, Y: 4}} {
				if got := img.RGBAAt(point.X, point.Y); got != (color.RGBA{R: 255, A: 255}) {
					t.Errorf("in-canvas overflow sample %v = %#v, want opaque red", point, got)
				}
			}
			for _, point := range []image.Point{{X: 0, Y: 0}, {X: 9, Y: 7}} {
				if got := img.RGBAAt(point.X, point.Y); got != (color.RGBA{}) {
					t.Errorf("outside-shape sample %v = %#v, want transparent", point, got)
				}
			}
		})
	}
}


// L1701: oblique affine transforms exercise viewport edges that are not
// aligned to device axes. Check transformed interiors, exterior samples,
// and fractional edge coverage for both rotation and skew.
func TestNestedSVGViewportClippingUnderObliqueAffineTransforms(t *testing.T) {
	newOpaqueLayer := func() *image.RGBA {
		layer := image.NewRGBA(image.Rect(0, 0, 20, 12))
		for y := 0; y < 12; y++ { for x := 0; x < 20; x++ { layer.SetRGBA(x, y, color.RGBA{R: 255, A: 255}) } }
		return layer
	}
	for _, tc := range []struct { name string; transform matrix; inside image.Point; outside []image.Point }{
		{name: "thirty degree rotation", transform: matrix{a: 0.8660254037844386, b: 0.5, c: -0.5, d: 0.8660254037844386, e: 8, f: 3}, inside: image.Pt(8, 5), outside: []image.Point{image.Pt(5, 5), image.Pt(13, 8)}},
		{name: "two axis skew", transform: matrix{a: 1, b: 0.35, c: 0.6, d: 1, e: 4, f: 2}, inside: image.Pt(7, 4), outside: []image.Point{image.Pt(3, 4), image.Pt(12, 8)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 20, 12))
			if err := compositeNestedSVGViewport(dst, newOpaqueLayer(), tc.transform, 0, 0, 4, 3, 1); err != nil { t.Fatalf("compositeNestedSVGViewport() error = %v", err) }
			if got := dst.RGBAAt(tc.inside.X, tc.inside.Y); got != (color.RGBA{R: 255, A: 255}) { t.Errorf("interior pixel %v = %#v, want opaque red", tc.inside, got) }
			for _, point := range tc.outside { if got := dst.RGBAAt(point.X, point.Y); got != (color.RGBA{}) { t.Errorf("outside pixel %v = %#v, want transparent", point, got) } }
			partialEdges := 0
			for y := 0; y < dst.Bounds().Dy(); y++ { for x := 0; x < dst.Bounds().Dx(); x++ { alpha := dst.RGBAAt(x, y).A; if alpha > 0 && alpha < 255 { partialEdges++ } } }
			if partialEdges == 0 { t.Error("transformed viewport produced no fractional edge coverage") }
		})
	}
}

// L1707: the bounded foreignObject layout must honor display:none rather than
// accepting the declaration and painting/layouting the hidden XHTML subtree.
func TestForeignObjectDisplayNoneSuppressesSubtree(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<foreignObject width="12" height="10">
			<div xmlns="http://www.w3.org/1999/xhtml" style="display:none;background-color:#ff0000;width:8px;height:8px">
				<span>hidden</span>
			</div>
			<div xmlns="http://www.w3.org/1999/xhtml" style="background-color:#00ff00;width:8px;height:8px"></div>
		</foreignObject>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render(display:none): %v", err)
	}
	if got := img.RGBAAt(1, 1); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("visible sibling at origin = %#v, want opaque green (hidden block must consume no flow space)", got)
	}
	if got := img.RGBAAt(7, 7); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("visible sibling lower pixel = %#v, want opaque green", got)
	}
	if got := img.RGBAAt(9, 1); got != (color.RGBA{}) {
		t.Fatalf("outside visible sibling = %#v, want transparent", got)
	}
}


// L1708: unitless line-height remains a multiplier through font-size inheritance.
func TestForeignLayoutLineHeightUnitlessAndPercentageSemantics(t *testing.T) {
	cases := []struct{name string; parentStyle,childStyle map[string]string; wantParent,wantChild,wantScale float64}{
		{"unitless multiplier",map[string]string{"font-size":"20px","line-height":"1.5"},map[string]string{"font-size":"10px"},30,15,1.5},
		{"percentage computed length",map[string]string{"font-size":"20px","line-height":"150%"},map[string]string{"font-size":"10px"},30,30,0},
		{"absolute length inherited",map[string]string{"font-size":"20px","line-height":"30px"},map[string]string{"font-size":"10px"},30,30,0},
		{"normal fallback",map[string]string{"font-size":"20px","line-height":"normal"},map[string]string{"font-size":"10px"},24,12,1.2},
	}
	for _,tc:=range cases { t.Run(tc.name,func(t *testing.T) {
		base:=foreignLayoutMetrics{fontSize:16,rootFontSize:16,xHeight:8,lineHeight:19.2,lineHeightScale:1.2,whiteSpace:"normal"}
		parent,err:=foreignNodeMetrics(&foreignLayoutNode{style:tc.parentStyle},base,nil);if err!=nil{t.Fatal(err)}
		child,err:=foreignNodeMetrics(&foreignLayoutNode{style:tc.childStyle},parent,nil);if err!=nil{t.Fatal(err)}
		if parent.lineHeight!=tc.wantParent||child.lineHeight!=tc.wantChild { t.Fatalf("line heights %v/%v, want %v/%v",parent.lineHeight,child.lineHeight,tc.wantParent,tc.wantChild) }
		if tc.wantScale>0&&(parent.lineHeightScale!=tc.wantScale||child.lineHeightScale!=tc.wantScale){t.Fatalf("line-height multiplier not inherited: %v/%v",parent.lineHeightScale,child.lineHeightScale)}
	}) }
}

func TestForeignLayoutRejectsInvalidLineHeightNumbers(t *testing.T) {
	base:=foreignLayoutMetrics{fontSize:16,rootFontSize:16,xHeight:8,lineHeight:19.2,lineHeightScale:1.2,whiteSpace:"normal"}
	for _,raw:=range []string{"0","-1","NaN","Inf","150000000px","-10%"} { t.Run(raw,func(t *testing.T) {
		if _,err:=foreignNodeMetrics(&foreignLayoutNode{style:map[string]string{"line-height":raw}},base,nil);err==nil{t.Fatalf("invalid line-height %q accepted",raw)}
	}) }
}


// L1709: pre-line collapses horizontal whitespace but preserves segment breaks.
func TestForeignObjectPreLineCollapsesSpacesAndPreservesNewlines(t *testing.T) {
	root := &foreignLayoutNode{kind:foreignLayoutBlock,tag:"root",children:[]*foreignLayoutNode{
		{kind:foreignLayoutInline,tag:"span",style:map[string]string{"white-space":"pre-line"},children:[]*foreignLayoutNode{
			{kind:foreignLayoutText,text:"  alpha   beta  \n   gamma\n\n"},
		}},
	}}
	box,err:=layoutForeignObject(root,200,100)
	if err!=nil { t.Fatalf("layoutForeignObject: %v",err) }
	if got,want:=len(box.lines),4;got!=want { t.Fatalf("line count=%d, want %d: %#v",got,want,box.lines) }
	for i,want:=range []string{"alpha beta","gamma","",""} {
		if got:=box.lines[i].text;got!=want { t.Errorf("line %d=%q, want %q",i,got,want) }
	}
}

// L1709: pre-line inherits from ancestors and can be overridden by a descendant.
func TestForeignObjectPreLineInheritanceAndOverride(t *testing.T) {
	root:=&foreignLayoutNode{kind:foreignLayoutBlock,tag:"root",style:map[string]string{"white-space":"pre-line"},children:[]*foreignLayoutNode{
		{kind:foreignLayoutInline,tag:"span",children:[]*foreignLayoutNode{{kind:foreignLayoutText,text:"a  b\nc"}}},
		{kind:foreignLayoutInline,tag:"span",style:map[string]string{"white-space":"pre"},children:[]*foreignLayoutNode{{kind:foreignLayoutText,text:"d  e\nf"}}},
	}}
	box,err:=layoutForeignObject(root,200,100)
	if err!=nil { t.Fatalf("layoutForeignObject: %v",err) }
	if got,want:=len(box.lines),3;got!=want { t.Fatalf("line count=%d, want %d: %#v",got,want,box.lines) }
	if got,want:=box.lines[0].text,"a b";got!=want { t.Fatalf("inherited pre-line text=%q, want %q",got,want) }
	if got,want:=box.lines[1].text,"c";got!=want { t.Fatalf("second line=%q, want %q",got,want) }
	if got,want:=box.lines[2].text,"d  e";got!=want { t.Fatalf("pre override text=%q, want %q",got,want) }
}


// L1710: CRLF, CR, and form-feed are normalized as segment breaks before
// white-space processing; normal collapses them while preserving modes keep them.
func TestForeignObjectWhitespaceNormalizesSegmentBreaks(t *testing.T) {
	for _,tc:=range []struct{name,mode string; want []string}{
		{name:"normal",mode:"normal",want:[]string{"a b c d"}},
		{name:"pre",mode:"pre",want:[]string{"a","b","c","d"}},
		{name:"pre-wrap",mode:"pre-wrap",want:[]string{"a","b","c","d"}},
		{name:"pre-line",mode:"pre-line",want:[]string{"a","b","c","d"}},
	} {
		t.Run(tc.name,func(t *testing.T) {
			root:=&foreignLayoutNode{kind:foreignLayoutBlock,tag:"root",children:[]*foreignLayoutNode{
				{kind:foreignLayoutInline,tag:"span",style:map[string]string{"white-space":tc.mode},children:[]*foreignLayoutNode{
					{kind:foreignLayoutText,text:"a\r\nb\rc\fd"},
				}},
			}}
			box,err:=layoutForeignObject(root,200,200)
			if err!=nil { t.Fatalf("layoutForeignObject: %v",err) }
			if len(box.lines)!=len(tc.want) { t.Fatalf("line count=%d, want %d: %#v",len(box.lines),len(tc.want),box.lines) }
			for i,want:=range tc.want {
				if got:=box.lines[i].text;got!=want { t.Errorf("line %d=%q, want %q",i,got,want) }
			}
		})
	}
}

 
// L1711: a collapsed inter-inline space retains the style of the text node
// that supplied it, rather than inheriting the following inline run's style.
func TestForeignObjectCollapsedSpaceRetainsPrecedingInlineStyle(t *testing.T) {
	root:=&foreignLayoutNode{kind:foreignLayoutBlock,tag:"root",style:map[string]string{"font-size":"10px"},children:[]*foreignLayoutNode{
		{kind:foreignLayoutInline,tag:"span",style:map[string]string{"font-size":"20px"},children:[]*foreignLayoutNode{{kind:foreignLayoutText,text:"A "}}},
		{kind:foreignLayoutInline,tag:"span",style:map[string]string{"font-size":"10px"},children:[]*foreignLayoutNode{{kind:foreignLayoutText,text:"B"}}},
	}}
	box,err:=layoutForeignObject(root,200,100)
	if err!=nil { t.Fatalf("layoutForeignObject: %v",err) }
	if len(box.lines)!=1 { t.Fatalf("line count=%d, want 1",len(box.lines)) }
	line:=box.lines[0]
	if got,want:=line.text,"A B";got!=want { t.Fatalf("line text=%q, want %q",got,want) }
	if len(line.runs)!=2 { t.Fatalf("run count=%d, want 2: %#v",len(line.runs),line.runs) }
	if line.runs[0].text!="A "||line.runs[0].fontSize!=20 { t.Errorf("preceding run=%#v, want 20px 'A '",line.runs[0]) }
	if line.runs[1].text!="B"||line.runs[1].fontSize!=10 { t.Errorf("following run=%#v, want 10px 'B'",line.runs[1]) }

	wrapped,err:=layoutForeignObject(root,22,100)
	if err!=nil { t.Fatalf("wrapped layoutForeignObject: %v",err) }
	if len(wrapped.lines)!=2 { t.Fatalf("wrapped line count=%d, want 2: %#v",len(wrapped.lines),wrapped.lines) }
	if got:=wrapped.lines[0].text;got!="A" { t.Errorf("first wrapped line=%q, want %q",got,"A") }
	if got,want:=wrapped.lines[0].width,10.0;got!=want { t.Errorf("first wrapped line width=%v, want %v (20px trailing space must be removed)",got,want) }
	if got:=wrapped.lines[1].text;got!="B" { t.Errorf("second wrapped line=%q, want %q",got,"B") }
}


// L1712: XHTML <br> inside foreignObject creates a forced line break,
// including when nested inside inline wrappers. A trailing break preserves
// the final empty line; display:none suppresses the break with its subtree.
func TestForeignObjectBreakElementCreatesForcedLineBreaks(t *testing.T) {
	makeRoot := func(brStyle map[string]string) *svgNode {
		return &svgNode{
			name: "foreignObject", namespaceURI: svgNamespaceURI,
			content: []svgContentPart{{child: &svgNode{
				name: "div", namespaceURI: xhtmlNamespaceURI,
				content: []svgContentPart{
					{text: "A"},
					{child: &svgNode{
						name: "span", namespaceURI: xhtmlNamespaceURI,
						content: []svgContentPart{
							{child: &svgNode{name: "br", namespaceURI: xhtmlNamespaceURI, attrs: map[string]string{"style": "line-height: 2"}}},
							{text: "B"},
						},
					}},
					{child: &svgNode{name: "br", namespaceURI: xhtmlNamespaceURI, attrs: brStyle}},
				},
			}}},
		}
	}

	t.Run("nested and trailing breaks", func(t *testing.T) {
		root, err := buildForeignLayoutTree(makeRoot(nil))
		if err != nil { t.Fatalf("buildForeignLayoutTree: %v", err) }
		box, err := layoutForeignObject(root, 100, 100)
		if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
		if len(box.lines) != 3 { t.Fatalf("line count=%d, want 3: %#v", len(box.lines), box.lines) }
		for i, want := range []string{"A", "B", ""} {
			if got := box.lines[i].text; got != want { t.Errorf("line %d=%q, want %q", i, got, want) }
		}
		if got := box.lines[0].height; got != 32 { t.Errorf("first line height=%v, want 32 from nested br line-height", got) }
	})

	t.Run("display none suppresses break", func(t *testing.T) {
		node := makeRoot(nil)
		div := node.content[0].child
		span := div.content[1].child
		span.content[0].child.attrs["style"] = "display: none"
		root, err := buildForeignLayoutTree(node)
		if err != nil { t.Fatalf("buildForeignLayoutTree: %v", err) }
		box, err := layoutForeignObject(root, 100, 100)
		if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
		if len(box.lines) != 1 || box.lines[0].text != "AB" {
			t.Fatalf("display:none br layout = %#v, want one joined line AB", box.lines)
		}
	})

	t.Run("non-empty br rejected", func(t *testing.T) {
		node := makeRoot(nil)
		div := node.content[0].child
		div.content[1].child.content[0].child.content = []svgContentPart{{text: "not empty"}}
		if _, err := buildForeignLayoutTree(node); err == nil {
			t.Fatal("non-empty br was accepted")
		}
	})
}


// L1712 follow-up: leading and consecutive XHTML <br> elements each create
// their own empty line box, rather than being collapsed as whitespace.
func TestForeignObjectBreakElementPreservesLeadingAndConsecutiveEmptyLines(t *testing.T) {
	root := &svgNode{
		name: "foreignObject", namespaceURI: svgNamespaceURI,
		content: []svgContentPart{{child: &svgNode{
			name: "div", namespaceURI: xhtmlNamespaceURI,
			content: []svgContentPart{
				{child: &svgNode{name: "br", namespaceURI: xhtmlNamespaceURI}},
				{child: &svgNode{name: "br", namespaceURI: xhtmlNamespaceURI}},
				{text: "A"},
			},
		}}},
	}
	layoutRoot, err := buildForeignLayoutTree(root)
	if err != nil { t.Fatalf("buildForeignLayoutTree: %v", err) }
	box, err := layoutForeignObject(layoutRoot, 100, 100)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	if len(box.lines) != 3 { t.Fatalf("line count=%d, want 3: %#v", len(box.lines), box.lines) }
	for i, want := range []string{"", "", "A"} {
		if got := box.lines[i].text; got != want { t.Errorf("line %d=%q, want %q", i, got, want) }
	}
}

// A br element's own computed line-height participates in the line box.
func TestForeignObjectBreakElementUsesOwnLineHeight(t *testing.T) {
	root := &svgNode{
		name: "foreignObject", namespaceURI: svgNamespaceURI,
		content: []svgContentPart{{child: &svgNode{
			name: "div", namespaceURI: xhtmlNamespaceURI,
			content: []svgContentPart{
				{text: "A"},
				{child: &svgNode{name: "br", namespaceURI: xhtmlNamespaceURI, attrs: map[string]string{"style": "font-size: 24px; line-height: 1.5"}}},
				{text: "B"},
			},
		}}},
	}
	layoutRoot, err := buildForeignLayoutTree(root)
	if err != nil { t.Fatalf("buildForeignLayoutTree: %v", err) }
	box, err := layoutForeignObject(layoutRoot, 100, 100)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	if len(box.lines) != 2 { t.Fatalf("line count=%d, want 2: %#v", len(box.lines), box.lines) }
	if got, want := box.lines[0].height, 36.0; got != want {
		t.Errorf("first line height=%v, want %v from br computed metrics", got, want)
	}
}


// L1713: CSS keyword values are ASCII case-insensitive and surrounding
// whitespace is insignificant. Normalize white-space before layout dispatch.
func TestForeignObjectWhiteSpaceKeywordNormalization(t *testing.T) {
	for _, tc := range []struct {
		name, authored, want string
	}{
		{name: "uppercase pre", authored: " PRE ", want: "pre"},
		{name: "mixed case pre-wrap", authored: " Pre-Wrap ", want: "pre-wrap"},
		{name: "uppercase nowrap", authored: "NOWRAP", want: "nowrap"},
		{name: "mixed case pre-line", authored: "Pre-Line", want: "pre-line"},
		{name: "normal", authored: " NORMAL ", want: "normal"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "div", style: map[string]string{"white-space": tc.authored}}
			parent := foreignLayoutMetrics{fontSize: 16, rootFontSize: 16, xHeight: 8, lineHeight: 19.2, lineHeightScale: 1.2, whiteSpace: "normal", style: map[string]string{}}
			got, err := foreignNodeMetrics(root, parent, nil)
			if err != nil { t.Fatalf("foreignNodeMetrics: %v", err) }
			if got.whiteSpace != tc.want { t.Errorf("whiteSpace=%q, want %q", got.whiteSpace, tc.want) }
			if got.style["white-space"] != tc.want { t.Errorf("computed style white-space=%q, want %q", got.style["white-space"], tc.want) }
		})
	}
}


// L1714: white-space is inherited; CSS-wide inherit/unset use the parent
// computed value, while initial resets it to the property's initial value.
func TestForeignObjectWhiteSpaceCSSWideKeywords(t *testing.T) {
	for _, tc := range []struct {
		name, authored, parent, want string
	}{
		{name: "inherit", authored: " inherit ", parent: "pre-wrap", want: "pre-wrap"},
		{name: "uppercase inherit", authored: " INHERIT ", parent: "pre-line", want: "pre-line"},
		{name: "unset", authored: " UnSeT ", parent: "nowrap", want: "nowrap"},
		{name: "initial", authored: " INITIAL ", parent: "pre", want: "normal"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := foreignLayoutMetrics{
				fontSize: 16, rootFontSize: 16, xHeight: 8,
				lineHeight: 19.2, lineHeightScale: 1.2,
				whiteSpace: tc.parent, style: map[string]string{"white-space": tc.parent},
			}
			child := &foreignLayoutNode{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": tc.authored}}
			got, err := foreignNodeMetrics(child, parent, nil)
			if err != nil { t.Fatalf("foreignNodeMetrics: %v", err) }
			if got.whiteSpace != tc.want { t.Errorf("whiteSpace=%q, want %q", got.whiteSpace, tc.want) }
			if got.style["white-space"] != tc.want { t.Errorf("computed style white-space=%q, want %q", got.style["white-space"], tc.want) }
		})
	}
}


// L1714 follow-up: CSS-wide keywords are resolved against the accumulated
// SVG host inheritance chain, including intermediate ancestors.
func TestForeignObjectInheritedWhiteSpaceCSSWideKeywordsAcrossHostChain(t *testing.T) {
	for _, tc := range []struct {
		name, middle, leaf, want string
	}{
		{name: "inherit through intermediate ancestor", middle: " INHERIT ", leaf: "unset", want: "pre-wrap"},
		{name: "initial resets inherited value", middle: "initial", leaf: "inherit", want: "normal"},
		{name: "unset retains ancestor value", middle: "pre-line", leaf: " UnSeT ", want: "pre-line"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{"white-space": "pre-wrap"}}
			group := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{"white-space": tc.middle}, parent: root}
			foreign := &svgNode{name: "foreignObject", namespaceURI: svgNamespaceURI, attrs: map[string]string{"white-space": tc.leaf}, parent: group}
			host := styleFor(foreign, styleFor(group, styleFor(root, svgStyle{fontSize: 16, currentColor: color.Black})))
			got, err := foreignObjectInheritedTextMetrics(foreign, host)
			if err != nil { t.Fatalf("foreignObjectInheritedTextMetrics: %v", err) }
			if got.whiteSpace != tc.want { t.Errorf("whiteSpace=%q, want %q", got.whiteSpace, tc.want) }
			if got.style["white-space"] != tc.want { t.Errorf("computed style white-space=%q, want %q", got.style["white-space"], tc.want) }
		})
	}
}


// L1715: nowrap still collapses horizontal whitespace but suppresses soft
// wrapping; normal uses the same collapsed text with available wrap points.
func TestForeignObjectNoWrapSuppressesSoftWrapping(t *testing.T) {
	makeRoot := func(mode string) *foreignLayoutNode {
		return &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
			{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": mode}, children: []*foreignLayoutNode{
				{kind: foreignLayoutText, text: "ab   cd"},
			}},
		}}
	}
	for _, tc := range []struct {
		name, mode string
		wantLines int
	}{
		{name: "normal wraps", mode: "normal", wantLines: 2},
		{name: "nowrap stays on one line", mode: "nowrap", wantLines: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			box, err := layoutForeignObject(makeRoot(tc.mode), 24, 100)
			if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
			if len(box.lines) != tc.wantLines { t.Fatalf("line count=%d, want %d: %#v", len(box.lines), tc.wantLines, box.lines) }
			joined := ""
			for i, line := range box.lines {
				if i > 0 { joined += " " }
				joined += line.text
			}
			if joined != "ab cd" { t.Errorf("collapsed content=%q, want %q", joined, "ab cd") }
		})
	}
}


// L1716: pre-wrap preserves whitespace and wraps at whitespace opportunities,
// but does not split an unbreakable word merely to fit the available width.
func TestForeignObjectPreWrapUsesWhitespaceBreakOpportunities(t *testing.T) {
	makeRoot := func(content string) *foreignLayoutNode {
		return &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
			{kind: foreignLayoutInline, tag: "pre", style: map[string]string{"white-space": "pre-wrap"}, children: []*foreignLayoutNode{
				{kind: foreignLayoutText, text: content},
			}},
		}}
	}
	t.Run("unbreakable word may overflow", func(t *testing.T) {
		box, err := layoutForeignObject(makeRoot("abcd"), 24, 100)
		if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
		if len(box.lines) != 1 { t.Fatalf("line count=%d, want one unbroken word: %#v", len(box.lines), box.lines) }
		if box.lines[0].text != "abcd" || box.lines[0].width != 32 {
			t.Fatalf("line=%#v, want unbroken 32px word", box.lines[0])
		}
	})
	t.Run("wrap after preserved space", func(t *testing.T) {
		box, err := layoutForeignObject(makeRoot("ab cd"), 24, 100)
		if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
		if len(box.lines) != 2 { t.Fatalf("line count=%d, want two: %#v", len(box.lines), box.lines) }
		if box.lines[0].text != "ab " || box.lines[1].text != "cd" {
			t.Fatalf("lines=%#v, want preserved trailing space then cd", box.lines)
		}
	})
}


// L1717: a following collapsing inline run must not retroactively trim
// preserved trailing whitespace produced by a preceding pre-wrap run.
func TestForeignObjectPreWrapSpaceSurvivesFollowingNormalInline(t *testing.T) {
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
		{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "pre-wrap"}, children: []*foreignLayoutNode{
			{kind: foreignLayoutText, text: "ab "},
		}},
		{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "normal"}, children: []*foreignLayoutNode{
			{kind: foreignLayoutText, text: "cd"},
		}},
	}}
	box, err := layoutForeignObject(root, 24, 100)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	if len(box.lines) != 2 { t.Fatalf("line count=%d, want two: %#v", len(box.lines), box.lines) }
	if box.lines[0].text != "ab " || box.lines[0].width != 24 {
		t.Errorf("first line=%#v, want preserved 'ab ' at 24px", box.lines[0])
	}
	if box.lines[1].text != "cd" { t.Errorf("second line=%q, want %q", box.lines[1].text, "cd") }
	if len(box.lines[0].runs)==0 || box.lines[0].runs[len(box.lines[0].runs)-1].whiteSpace!="pre-wrap" {
		t.Errorf("preserved separator lost pre-wrap run ownership: %#v", box.lines[0].runs)
	}
}


// L1718: pre-wrap break opportunities remain effective when the preserved
// separator is emitted by a different adjacent inline element.
func TestForeignObjectPreWrapBreakOpportunityAcrossInlineNodes(t *testing.T) {
	makeRoot := func(parts ...*foreignLayoutNode) *foreignLayoutNode {
		return &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: parts}
	}
	inline := func(value string) *foreignLayoutNode {
		return &foreignLayoutNode{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "pre-wrap"}, children: []*foreignLayoutNode{
			{kind: foreignLayoutText, text: value},
		}}
	}
	t.Run("space in adjacent inline", func(t *testing.T) {
		box, err := layoutForeignObject(makeRoot(inline("ab"), inline(" "), inline("cd")), 24, 100)
		if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
		if len(box.lines)!=2 || box.lines[0].text!="ab " || box.lines[1].text!="cd" {
			t.Fatalf("lines=%#v, want preserved separator across inline nodes", box.lines)
		}
	})
	t.Run("tab in adjacent inline", func(t *testing.T) {
		box, err := layoutForeignObject(makeRoot(inline("a"), inline("\t"), inline("b")), 40, 100)
		if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
		if len(box.lines)!=2 || box.lines[0].text!="a\t" || box.lines[1].text!="b" {
			t.Fatalf("lines=%#v, want preserved tab break across inline nodes", box.lines)
		}
		if box.lines[0].width!=40 { t.Errorf("first line width=%v, want 40", box.lines[0].width) }
	})
}


// L1719: preserved consecutive spaces and tabs remain observable when
// pre-wrap creates a soft-wrap opportunity between adjacent characters.
func TestForeignObjectPreWrapConsecutiveWhitespaceWrapping(t *testing.T) {
	makeRoot := func(value string) *foreignLayoutNode {
		return &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
			{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "pre-wrap"}, children: []*foreignLayoutNode{
				{kind: foreignLayoutText, text: value},
			}},
		}}
	}
	t.Run("consecutive spaces", func(t *testing.T) {
		box, err := layoutForeignObject(makeRoot("a  b"), 16, 100)
		if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
		if len(box.lines)!=2 || box.lines[0].text!="a " || box.lines[1].text!=" b" {
			t.Fatalf("lines=%#v, want preserved spaces split at the soft-wrap opportunity", box.lines)
		}
		if box.lines[0].width!=16 || box.lines[1].width!=16 {
			t.Errorf("line widths=(%v,%v), want (16,16)", box.lines[0].width, box.lines[1].width)
		}
	})
	t.Run("consecutive tabs", func(t *testing.T) {
		box, err := layoutForeignObject(makeRoot("a\t\tb"), 40, 100)
		if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
		if len(box.lines)!=2 || box.lines[0].text!="a\t" || box.lines[1].text!="\tb" {
			t.Fatalf("lines=%#v, want preserved tabs split at the soft-wrap opportunity", box.lines)
		}
		if box.lines[0].width!=40 || box.lines[1].width!=40 {
			t.Errorf("line widths=(%v,%v), want (40,40)", box.lines[0].width, box.lines[1].width)
		}
	})
}

// L1720: a collapsed separator from normal remains the boundary opportunity
// when the following inline switches to pre-wrap.
func TestForeignObjectNormalToPreWrapInlineTransition(t *testing.T) {
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
		{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "normal"}, children: []*foreignLayoutNode{
			{kind: foreignLayoutText, text: "ab "},
		}},
		{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "pre-wrap"}, children: []*foreignLayoutNode{
			{kind: foreignLayoutText, text: "cd"},
		}},
	}}
	box, err := layoutForeignObject(root, 24, 100)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	if len(box.lines)!=2 || box.lines[0].text!="ab " || box.lines[1].text!="cd" {
		t.Fatalf("lines=%#v, want collapsed normal separator retained as transition break opportunity", box.lines)
	}
}


// L1721: a preserved separator uses the font metrics of the inline run
// that produced it, even when the following run changes font size.
func TestForeignObjectPreWrapWhitespaceAcrossFontSizeBoundary(t *testing.T) {
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", children: []*foreignLayoutNode{
		{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "pre-wrap", "font-size": "16px"}, children: []*foreignLayoutNode{
			{kind: foreignLayoutText, text: "a "},
		}},
		{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "pre-wrap", "font-size": "24px"}, children: []*foreignLayoutNode{
			{kind: foreignLayoutText, text: "b"},
		}},
	}}
	box, err := layoutForeignObject(root, 24, 100)
	if err != nil { t.Fatalf("layoutForeignObject: %v", err) }
	if len(box.lines)!=2 || box.lines[0].text!="a " || box.lines[1].text!="b" {
		t.Fatalf("lines=%#v, want separator-owned wrap across font-size boundary", box.lines)
	}
	if box.lines[0].width!=16 || box.lines[1].width!=12 {
		t.Errorf("line widths=(%v,%v), want (16,12)", box.lines[0].width, box.lines[1].width)
	}
	if len(box.lines[0].runs)!=1 || box.lines[0].runs[0].fontSize!=16 {
		t.Errorf("first line runs=%#v, want one 16px run", box.lines[0].runs)
	}
	if len(box.lines[1].runs)!=1 || box.lines[1].runs[0].fontSize!=24 {
		t.Errorf("second line runs=%#v, want one 24px run", box.lines[1].runs)
	}
}


// L1722: layout wrapping uses the selected face's actual glyph advances,
// including the space glyph, rather than a fixed half-em estimate.
func TestForeignObjectLayoutUsesSelectedFontGlyphAdvances(t *testing.T) {
	face := &fallbackMetricsTestFontFace{
		supported: map[rune]bool{'a': true, 'b': true, ' ': true},
		advanceRatios: map[rune]float64{'a': 0.75, 'b': 1.0, ' ': 0.25},
	}
	budget := &temporarySurfaceBudget{}
	budget.fontProvider = foreignFontProviderAdapter{
		provider: mappedForeignLayoutFontProvider{"Measured Sans": face},
		budget: budget,
	}
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", style: map[string]string{"font-family": "Measured Sans"}, children: []*foreignLayoutNode{
		{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "pre-wrap"}, children: []*foreignLayoutNode{
			{kind: foreignLayoutText, text: "a b"},
		}},
	}}
	box, err := layoutForeignObjectWithMetricsAndBudget(root, 30, 100, foreignLayoutMetrics{
		fontSize: 16, rootFontSize: 16, xHeight: 8, lineHeight: 19.2, lineHeightScale: 1.2, whiteSpace: "normal",
		style: map[string]string{"font-family": "Measured Sans"},
	}, budget)
	if err != nil { t.Fatalf("layoutForeignObjectWithMetricsAndBudget: %v", err) }
	if len(box.lines) != 2 { t.Fatalf("line count=%d, want 2 using selected glyph advances: %#v", len(box.lines), box.lines) }
	if box.lines[0].text != "a " || box.lines[1].text != "b" {
		t.Fatalf("lines=%#v, want first line 'a ' then 'b'", box.lines)
	}
	if box.lines[0].width != 16 || box.lines[1].width != 16 {
		t.Errorf("line widths=(%v,%v), want selected glyph advances (12+4,16)", box.lines[0].width, box.lines[1].width)
	}
	if err := budget.closeForeignFontFaces(); err != nil { t.Fatal(err) }
}


// L1723: same-face kerning is included in the line-break width calculation.
func TestForeignObjectLayoutAppliesSelectedFontKerning(t *testing.T) {
	face := &fallbackMetricsTestFontFace{
		supported: map[rune]bool{'A': true, 'V': true},
		advanceRatios: map[rune]float64{'A': 0.625, 'V': 0.625},
		kernAdjustments: map[[2]rune]float64{{'A','V'}: -4},
	}
	budget := &temporarySurfaceBudget{}
	budget.fontProvider = foreignFontProviderAdapter{
		provider: mappedForeignLayoutFontProvider{"Kerned Sans": face},
		budget: budget,
	}
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", style: map[string]string{"font-family": "Kerned Sans"}, children: []*foreignLayoutNode{
		{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "pre-wrap"}, children: []*foreignLayoutNode{
			{kind: foreignLayoutText, text: "AV"},
		}},
	}}
	box, err := layoutForeignObjectWithMetricsAndBudget(root, 16, 100, foreignLayoutMetrics{
		fontSize: 16, rootFontSize: 16, xHeight: 8, lineHeight: 19.2, lineHeightScale: 1.2, whiteSpace: "pre-wrap",
		style: map[string]string{"font-family": "Kerned Sans"},
	}, budget)
	if err != nil { t.Fatalf("layoutForeignObjectWithMetricsAndBudget: %v", err) }
	if len(box.lines)!=1 { t.Fatalf("line count=%d, want one line after -4px kerning: %#v", len(box.lines), box.lines) }
	if box.lines[0].width!=16 { t.Errorf("line width=%v, want 16 (10 + 10 - 4)", box.lines[0].width) }
	if box.lines[0].text!="AV" { t.Errorf("line text=%q, want AV", box.lines[0].text) }
	if err := budget.closeForeignFontFaces(); err != nil { t.Fatal(err) }
}


// L1723 boundary: kerning pairs must not bridge collapsed whitespace.
func TestForeignObjectKerningDoesNotCrossWhitespace(t *testing.T) {
	face := &fallbackMetricsTestFontFace{
		supported: map[rune]bool{'A': true, 'V': true, ' ': true},
		advanceRatios: map[rune]float64{'A': 0.5, 'V': 0.5, ' ': 0.25},
		kernAdjustments: map[[2]rune]float64{{'A',' '}: -3, {' ','V'}: -3},
	}
	budget := &temporarySurfaceBudget{}
	budget.fontProvider = foreignFontProviderAdapter{
		provider: mappedForeignLayoutFontProvider{"Kerned Sans": face},
		budget: budget,
	}
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", style: map[string]string{"font-family": "Kerned Sans"}, children: []*foreignLayoutNode{
		{kind: foreignLayoutInline, tag: "span", children: []*foreignLayoutNode{
			{kind: foreignLayoutText, text: "A V"},
		}},
	}}
	box, err := layoutForeignObjectWithMetricsAndBudget(root, 40, 100, foreignLayoutMetrics{
		fontSize: 16, rootFontSize: 16, xHeight: 8, lineHeight: 19.2, lineHeightScale: 1.2, whiteSpace: "normal",
		style: map[string]string{"font-family": "Kerned Sans"},
	}, budget)
	if err != nil { t.Fatalf("layoutForeignObjectWithMetricsAndBudget: %v", err) }
	if len(box.lines)!=1 || box.lines[0].width!=20 {
		t.Fatalf("lines=%#v, want 8px + 4px space + 8px = 20px without cross-space kerning", box.lines)
	}
	if err := budget.closeForeignFontFaces(); err != nil { t.Fatal(err) }
}


// L1724: a kerning pair must not cross a selected-font fallback boundary.
func TestForeignObjectKerningStopsAtFallbackFaceBoundary(t *testing.T) {
	primary := &fallbackMetricsTestFontFace{
		supported: map[rune]bool{'A': true},
		advanceRatios: map[rune]float64{'A': 0.5},
		kernAdjustments: map[[2]rune]float64{{'A','V'}: -6},
	}
	fallback := &fallbackMetricsTestFontFace{
		supported: map[rune]bool{'V': true},
		advanceRatios: map[rune]float64{'V': 0.5},
		kernAdjustments: map[[2]rune]float64{{'A','V'}: -6},
	}
	budget := &temporarySurfaceBudget{}
	budget.fontProvider = foreignFontProviderAdapter{
		provider: mappedForeignLayoutFontProvider{"Primary": primary, "Fallback": fallback},
		budget: budget,
	}
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", style: map[string]string{"font-family": "Primary, Fallback"}, children: []*foreignLayoutNode{
		{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "pre-wrap"}, children: []*foreignLayoutNode{
			{kind: foreignLayoutText, text: "AV"},
		}},
	}}
	box, err := layoutForeignObjectWithMetricsAndBudget(root, 16, 100, foreignLayoutMetrics{
		fontSize: 16, rootFontSize: 16, xHeight: 8, lineHeight: 19.2, lineHeightScale: 1.2, whiteSpace: "pre-wrap",
		style: map[string]string{"font-family": "Primary, Fallback"},
	}, budget)
	if err != nil { t.Fatalf("layoutForeignObjectWithMetricsAndBudget: %v", err) }
	if len(box.lines) != 1 || box.lines[0].width != 16 {
		t.Fatalf("lines=%#v, want 16px without cross-face kerning", box.lines)
	}
	if err := budget.closeForeignFontFaces(); err != nil { t.Fatal(err) }
}


// L1726: pair kerning may continue across adjacent inline fragments only when font descriptors and sizes match.
func TestForeignObjectKerningAcrossAdjacentInlineTextRuns(t *testing.T) {
	face := &fallbackMetricsTestFontFace{supported: map[rune]bool{'A': true, 'V': true}, advanceRatios: map[rune]float64{'A': 0.625, 'V': 0.625}, kernAdjustments: map[[2]rune]float64{{'A','V'}: -4}}
	for _, tc := range []struct{name string; secondStyle map[string]string; want float64}{{name:"same font", want:16}, {name:"font-size change", secondStyle:map[string]string{"font-size":"20px"}, want:22.5}} {
		t.Run(tc.name, func(t *testing.T) {
			budget:=&temporarySurfaceBudget{}
			budget.fontProvider=foreignFontProviderAdapter{provider:mappedForeignLayoutFontProvider{"Kerned Sans":face},budget:budget}
			root:=&foreignLayoutNode{kind:foreignLayoutBlock,tag:"root",style:map[string]string{"font-family":"Kerned Sans"},children:[]*foreignLayoutNode{
				{kind:foreignLayoutInline,tag:"span",style:map[string]string{"white-space":"pre-wrap"},children:[]*foreignLayoutNode{{kind:foreignLayoutText,text:"A"}}},
				{kind:foreignLayoutInline,tag:"span",style:tc.secondStyle,children:[]*foreignLayoutNode{{kind:foreignLayoutText,text:"V"}}},
			}}
			box,err:=layoutForeignObjectWithMetricsAndBudget(root,100,100,foreignLayoutMetrics{fontSize:16,rootFontSize:16,xHeight:8,lineHeight:19.2,lineHeightScale:1.2,whiteSpace:"pre-wrap",style:map[string]string{"font-family":"Kerned Sans"}},budget)
			if err!=nil {t.Fatalf("layout: %v",err)}
			if len(box.lines)!=1||box.lines[0].width!=tc.want||box.lines[0].text!="AV" {t.Fatalf("lines=%#v, want AV width %v",box.lines,tc.want)}
			if err:=budget.closeForeignFontFaces();err!=nil {t.Fatal(err)}
		})
	}
}

// L1727: letter-spacing participates in foreignObject line measurement.
func TestForeignObjectLetterSpacingAffectsLineWidth(t *testing.T) {
	face := &fallbackMetricsTestFontFace{supported: map[rune]bool{'A': true, 'V': true}, advanceRatios: map[rune]float64{'A': 0.625, 'V': 0.625}, kernAdjustments: map[[2]rune]float64{{'A', 'V'}: -4}}
	for _, tc := range []struct{name, spacing string; want float64}{{name: "normal", spacing: "normal", want: 16}, {name: "positive", spacing: "2px", want: 18}, {name: "negative", spacing: "-1px", want: 15}} {
		t.Run(tc.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			budget.fontProvider = foreignFontProviderAdapter{provider: mappedForeignLayoutFontProvider{"Kerned Sans": face}, budget: budget}
			style := map[string]string{"font-family": "Kerned Sans", "letter-spacing": tc.spacing}
			root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", style: style, children: []*foreignLayoutNode{{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "pre-wrap"}, children: []*foreignLayoutNode{{kind: foreignLayoutText, text: "AV"}}}}}
			box, err := layoutForeignObjectWithMetricsAndBudget(root, 100, 100, foreignLayoutMetrics{fontSize: 16, rootFontSize: 16, xHeight: 8, lineHeight: 19.2, lineHeightScale: 1.2, whiteSpace: "pre-wrap", style: style}, budget)
			if err != nil { t.Fatalf("layoutForeignObjectWithMetricsAndBudget: %v", err) }
			if len(box.lines) != 1 || box.lines[0].width != tc.want || box.lines[0].text != "AV" { t.Fatalf("lines=%#v, want AV width %v", box.lines, tc.want) }
			if err := budget.closeForeignFontFaces(); err != nil { t.Fatal(err) }
		})
	}
}
// L1728: letter-spacing also applies around preserved whitespace, without bridging kerning.
func TestForeignObjectLetterSpacingIncludesWhitespaceBoundaries(t *testing.T) {
	face := &fallbackMetricsTestFontFace{supported: map[rune]bool{'A': true, 'V': true, ' ': true}, advanceRatios: map[rune]float64{'A': 0.625, 'V': 0.625, ' ': 0.25}, kernAdjustments: map[[2]rune]float64{{'A', 'V'}: -4}}
	budget := &temporarySurfaceBudget{}
	budget.fontProvider = foreignFontProviderAdapter{provider: mappedForeignLayoutFontProvider{"Kerned Sans": face}, budget: budget}
	style := map[string]string{"font-family": "Kerned Sans", "letter-spacing": "2px"}
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", style: style, children: []*foreignLayoutNode{{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "pre-wrap"}, children: []*foreignLayoutNode{{kind: foreignLayoutText, text: "A V"}}}}}
	box, err := layoutForeignObjectWithMetricsAndBudget(root, 100, 100, foreignLayoutMetrics{fontSize: 16, rootFontSize: 16, xHeight: 8, lineHeight: 19.2, lineHeightScale: 1.2, whiteSpace: "pre-wrap", style: style}, budget)
	if err != nil { t.Fatalf("layoutForeignObjectWithMetricsAndBudget: %v", err) }
	if len(box.lines) != 1 || box.lines[0].width != 28 || box.lines[0].text != "A V" { t.Fatalf("lines=%#v, want A V width 28", box.lines) }
	if err := budget.closeForeignFontFaces(); err != nil { t.Fatal(err) }
}
// L1729: word-spacing is included for preserved and collapsed spaces.
func TestForeignObjectWordSpacingAffectsLineWidth(t *testing.T) {
	face := &fallbackMetricsTestFontFace{supported: map[rune]bool{'A': true, 'V': true, ' ': true}, advanceRatios: map[rune]float64{'A': 0.625, 'V': 0.625, ' ': 0.25}}
	for _, tc := range []struct{name, spacing, whiteSpace string; want float64}{
		{name: "normal preserved", spacing: "normal", whiteSpace: "pre-wrap", want: 24},
		{name: "positive length preserved", spacing: "2px", whiteSpace: "pre-wrap", want: 26},
		{name: "negative length preserved", spacing: "-1px", whiteSpace: "pre-wrap", want: 23},
		{name: "percentage preserved", spacing: "50%", whiteSpace: "pre-wrap", want: 26},
		{name: "positive length collapsed", spacing: "2px", whiteSpace: "normal", want: 26},
	} {
		t.Run(tc.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			budget.fontProvider = foreignFontProviderAdapter{provider: mappedForeignLayoutFontProvider{"Word Space": face}, budget: budget}
			style := map[string]string{"font-family": "Word Space", "word-spacing": tc.spacing}
			root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", style: style, children: []*foreignLayoutNode{{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": tc.whiteSpace}, children: []*foreignLayoutNode{{kind: foreignLayoutText, text: "A V"}}}}}
			box, err := layoutForeignObjectWithMetricsAndBudget(root, 100, 100, foreignLayoutMetrics{fontSize: 16, rootFontSize: 16, xHeight: 8, lineHeight: 19.2, lineHeightScale: 1.2, whiteSpace: tc.whiteSpace, style: style}, budget)
			if err != nil { t.Fatalf("layoutForeignObjectWithMetricsAndBudget: %v", err) }
			if len(box.lines) != 1 || box.lines[0].width != tc.want || box.lines[0].text != "A V" { t.Fatalf("lines=%#v, want A V width %v", box.lines, tc.want) }
			if err := budget.closeForeignFontFaces(); err != nil { t.Fatal(err) }
		})
	}
}
// L1731: SVG 2 font-kerning controls font-table pair adjustments in foreignObject text.
func TestForeignObjectFontKerningNoneDisablesFontPairAdjustment(t *testing.T) {
	face := &fallbackMetricsTestFontFace{supported: map[rune]bool{'A': true, 'V': true}, advanceRatios: map[rune]float64{'A': 0.625, 'V': 0.625}, kernAdjustments: map[[2]rune]float64{{'A', 'V'}: -4}}
	for _, tc := range []struct{name, value string; want float64}{{name: "auto", value: "auto", want: 16}, {name: "normal", value: "normal", want: 16}, {name: "none", value: "none", want: 20}} {
		t.Run(tc.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			budget.fontProvider = foreignFontProviderAdapter{provider: mappedForeignLayoutFontProvider{"Kerned Sans": face}, budget: budget}
			style := map[string]string{"font-family": "Kerned Sans", "font-kerning": tc.value}
			root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", style: style, children: []*foreignLayoutNode{{kind: foreignLayoutInline, tag: "span", style: map[string]string{"white-space": "pre-wrap"}, children: []*foreignLayoutNode{{kind: foreignLayoutText, text: "AV"}}}}}
			box, err := layoutForeignObjectWithMetricsAndBudget(root, 100, 100, foreignLayoutMetrics{fontSize: 16, rootFontSize: 16, xHeight: 8, lineHeight: 19.2, lineHeightScale: 1.2, whiteSpace: "pre-wrap", style: style}, budget)
			if err != nil { t.Fatalf("layoutForeignObjectWithMetricsAndBudget: %v", err) }
			if len(box.lines) != 1 || box.lines[0].width != tc.want { t.Fatalf("lines=%#v, want AV width %v", box.lines, tc.want) }
			if err := budget.closeForeignFontFaces(); err != nil { t.Fatal(err) }
		})
	}
}
 
// L1732: a kerning pair must not cross an inline boundary that changes font-kerning.
func TestForeignObjectKerningDoesNotCrossFontKerningStyleBoundary(t *testing.T) {
	face := &fallbackMetricsTestFontFace{
		supported: map[rune]bool{'A': true, 'V': true},
		advanceRatios: map[rune]float64{'A': 0.625, 'V': 0.625},
		kernAdjustments: map[[2]rune]float64{{'A', 'V'}: -4},
	}
	budget := &temporarySurfaceBudget{}
	budget.fontProvider = foreignFontProviderAdapter{
		provider: mappedForeignLayoutFontProvider{"Kerned Sans": face},
		budget: budget,
	}
	rootStyle := map[string]string{"font-family": "Kerned Sans", "font-kerning": "none"}
	root := &foreignLayoutNode{kind: foreignLayoutBlock, tag: "root", style: rootStyle, children: []*foreignLayoutNode{
		{kind: foreignLayoutText, text: "A"},
		{kind: foreignLayoutInline, tag: "span", style: map[string]string{"font-kerning": "auto"}, children: []*foreignLayoutNode{
			{kind: foreignLayoutText, text: "V"},
		}},
	}}
	box, err := layoutForeignObjectWithMetricsAndBudget(root, 100, 100, foreignLayoutMetrics{
		fontSize: 16, rootFontSize: 16, xHeight: 8, lineHeight: 19.2, lineHeightScale: 1.2,
		whiteSpace: "pre-wrap", style: rootStyle,
	}, budget)
	if err != nil { t.Fatalf("layoutForeignObjectWithMetricsAndBudget: %v", err) }
	if len(box.lines) != 1 || box.lines[0].width != 20 {
		t.Fatalf("lines=%#v, want unkerned cross-style width 20", box.lines)
	}
	if err := budget.closeForeignFontFaces(); err != nil { t.Fatal(err) }
}

 
// L1733: CSS-wide keywords resolve inherited foreignObject spacing and kerning values.
func TestForeignObjectInheritedSpacingAndKerningCSSWideKeywords(t *testing.T) {
	parent := foreignLayoutMetrics{
		fontSize: 16, rootFontSize: 16, xHeight: 8, lineHeight: 19.2, lineHeightScale: 1.2,
		style: map[string]string{"font-kerning": "none", "letter-spacing": "2px", "word-spacing": "3px"},
	}
	for _, tc := range []struct {
		name string
		value string
		want map[string]string
	}{
		{name: "inherit", value: "inherit", want: map[string]string{"font-kerning": "none", "letter-spacing": "2px", "word-spacing": "3px"}},
		{name: "unset", value: "unset", want: map[string]string{"font-kerning": "none", "letter-spacing": "2px", "word-spacing": "3px"}},
		{name: "initial", value: "initial", want: map[string]string{"font-kerning": "auto", "letter-spacing": "normal", "word-spacing": "normal"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := &foreignLayoutNode{kind: foreignLayoutInline, tag: "span", style: map[string]string{
				"font-kerning": tc.value, "letter-spacing": tc.value, "word-spacing": tc.value,
			}}
			got, err := foreignNodeMetrics(node, parent, nil)
			if err != nil { t.Fatalf("foreignNodeMetrics: %v", err) }
			for property, want := range tc.want {
				if got.style[property] != want { t.Errorf("%s=%q, want %q", property, got.style[property], want) }
			}
		})
	}
}


func TestSVG11PresentationAttributeProtocolApplicability(t *testing.T) {
	const svgNS = "http://www.w3.org/2000/svg"
	const xhtmlNS = "http://www.w3.org/1999/xhtml"

	for _, tt := range []struct {
		name string
		node *svgNode
		want bool
	}{
		{name: "svg graphics", node: &svgNode{name: "path", namespaceURI: svgNS}, want: true},
		{name: "svg filter primitive", node: &svgNode{name: "feGaussianBlur", namespaceURI: svgNS}, want: true},
		{name: "svg foreignObject", node: &svgNode{name: "foreignObject", namespaceURI: svgNS}, want: true},
		{name: "svg metadata element excluded", node: &svgNode{name: "metadata", namespaceURI: svgNS}, want: false},
		{name: "svg animation transform excluded", node: &svgNode{name: "animateTransform", namespaceURI: svgNS}, want: false},
		{name: "xhtml element excluded", node: &svgNode{name: "div", namespaceURI: xhtmlNS}, want: false},
		{name: "missing node excluded", node: nil, want: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := svg11PresentationAttributeElementApplies(tt.node); got != tt.want {
				t.Fatalf("svg11PresentationAttributeElementApplies() = %v, want %v", got, tt.want)
			}
		})
	}

	if !svg11PresentationAttributeProperty("kerning") {
		t.Fatal("SVG 1.1 legacy kerning property must remain in Appendix M.2 property set")
	}
	if svg11PresentationAttributeProperty("font-kerning") {
		t.Fatal("SVG 2 font-kerning must not be mislabeled as an SVG 1.1 Appendix M.2 property")
	}
}

func TestSVG11PropertySpecificApplicabilityProtocolMatrix(t *testing.T) {
	const svgNS = "http://www.w3.org/2000/svg"
	clipPath := &svgNode{name: "clipPath", namespaceURI: svgNS}
	clippedPath := &svgNode{name: "path", namespaceURI: svgNS, parent: clipPath}
	plainPath := &svgNode{name: "path", namespaceURI: svgNS}
	clippedGroup := &svgNode{name: "g", namespaceURI: svgNS, parent: clipPath}

	for _, tt := range []struct {
		name string
		node *svgNode
		property string
		want bool
	}{
		{name: "clip-rule on path inside clipPath", node: clippedPath, property: "clip-rule", want: true},
		{name: "clip-rule on path outside clipPath", node: plainPath, property: "clip-rule", want: false},
		{name: "clip-rule on non-graphics group", node: clippedGroup, property: "clip-rule", want: false},
		{name: "lighting-color on diffuse lighting", node: &svgNode{name: "feDiffuseLighting", namespaceURI: svgNS}, property: "lighting-color", want: true},
		{name: "lighting-color on specular lighting", node: &svgNode{name: "feSpecularLighting", namespaceURI: svgNS}, property: "lighting-color", want: true},
		{name: "lighting-color on flood", node: &svgNode{name: "feFlood", namespaceURI: svgNS}, property: "lighting-color", want: false},
		{name: "stop-color on stop", node: &svgNode{name: "stop", namespaceURI: svgNS}, property: "stop-color", want: true},
		{name: "stop-color on gradient", node: &svgNode{name: "linearGradient", namespaceURI: svgNS}, property: "stop-color", want: false},
		{name: "flood-color on feFlood", node: &svgNode{name: "feFlood", namespaceURI: svgNS}, property: "flood-color", want: true},
		{name: "flood-color on blur", node: &svgNode{name: "feGaussianBlur", namespaceURI: svgNS}, property: "flood-color", want: false},
		{name: "filter color interpolation on blur", node: &svgNode{name: "feGaussianBlur", namespaceURI: svgNS}, property: "color-interpolation-filters", want: true},
		{name: "filter color interpolation on group", node: &svgNode{name: "g", namespaceURI: svgNS}, property: "color-interpolation-filters", want: false},
		{name: "marker-end on path", node: plainPath, property: "marker-end", want: true},
		{name: "marker-end on group", node: &svgNode{name: "g", namespaceURI: svgNS}, property: "marker-end", want: false},
		{name: "clip on svg viewport", node: &svgNode{name: "svg", namespaceURI: svgNS}, property: "clip", want: true},
		{name: "clip on group", node: &svgNode{name: "g", namespaceURI: svgNS}, property: "clip", want: false},
		{name: "property on foreign namespace", node: &svgNode{name: "stop", namespaceURI: "http://www.w3.org/1999/xhtml"}, property: "stop-color", want: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := svg11PropertyAppliesTo(tt.node, tt.property); got != tt.want {
				t.Fatalf("svg11PropertyAppliesTo(%q) = %v, want %v", tt.property, got, tt.want)
			}
		})
	}
}

// L1830: CSS url() tokenization boundaries shared by Marker references.
func TestMarkerURLCSSStringAndEscapeBoundaries(t *testing.T) {
	tests := []struct {
		name, raw, want string
	}{
		{"case-insensitive function name", "URL(#tip)", "tip"},
		{"outer whitespace", " \turl( #tip )\n", "tip"},
		{"six-digit hexadecimal escape", `url(#\000074ip)`, "tip"},
		{"hex escape consumes one whitespace", `url(#\74 ip)`, "tip"},
		{"quoted LF continuation", "url(\"#ti\\\np\")", "tip"},
		{"quoted CRLF continuation", "url(\"#ti\\\r\np\")", "tip"},
		{"quoted escaped quote", `url("#ti\"p")`, `ti"p`},
		{"quoted escaped closing parenthesis", `url("#tip\)name")`, "tip)name"},
		{"unquoted escaped closing parenthesis", `url(#tip\)name)`, "tip)name"},
		{"simple escaped identifier character", `url(#ti\p)`, "tip"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseGradientReference(tc.raw); got != tc.want {
				t.Fatalf("parseGradientReference(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestMarkerURLCSSRejectsInvalidStringAndURLTokenBoundaries(t *testing.T) {
	for _, raw := range []string{
		"url(#tip\\\nname)", // unquoted escaped newline is invalid
		`url("#tip)`,       // unterminated quoted string
		`url(#tip`,         // unterminated URL function
		`url(#tip))`,       // extra closing token
		`url(#tip "name")`, // quote in an unquoted URL token
		`url(#tip(name))`,  // unescaped parenthesis in an unquoted URL token
		`url("#tip" extra)`,
		`url(#tip) none`,
	} {
		t.Run(raw, func(t *testing.T) {
			if got := parseGradientReference(raw); got != "" {
				t.Fatalf("parseGradientReference(%q) = %q, want rejection", raw, got)
			}
		})
	}
}

// L1831: percent-encoded Unicode Marker IDs resolve for every marker position.
func TestMarkerPercentEncodedUnicodeIDResolvesForAllPositions(t *testing.T) {
	const prefix = `<svg xmlns="http://www.w3.org/2000/svg" width="18" height="8"><defs><marker id="tipé" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="red"/></marker></defs>`
	for _, property := range []string{"marker-start", "marker-mid", "marker-end"} {
		t.Run(property, func(t *testing.T) {
			render := func(reference string) image.Image {
				src := []byte(prefix + `<path d="M2 4 L8 4 L14 4" fill="none" stroke="black" ` + property + `="` + reference + `"/></svg>`)
				opts := DefaultOptions()
				opts.Width, opts.Height = 18, 8
				img, err := Render(src, opts)
				if err != nil { t.Fatalf("Render(%s): %v", reference, err) }
				return img
			}
			literal := render("url(#tipé)")
			encoded := render("url(#tip%C3%A9)")
			if literal.Bounds() != encoded.Bounds() { t.Fatalf("bounds differ: literal=%v encoded=%v", literal.Bounds(), encoded.Bounds()) }
			for y := literal.Bounds().Min.Y; y < literal.Bounds().Max.Y; y++ {
				for x := literal.Bounds().Min.X; x < literal.Bounds().Max.X; x++ {
					want := color.NRGBAModel.Convert(literal.At(x, y)).(color.NRGBA)
					got := color.NRGBAModel.Convert(encoded.At(x, y)).(color.NRGBA)
					if got != want { t.Fatalf("pixel (%d,%d): encoded=%#v literal=%#v", x, y, got, want) }
				}
			}
		})
	}
}

// L1832: Marker content inherits Marker-tree style while context paint crosses
// from the referencing graphics element as a separate inherited channel.
func TestSVGMarkerContextPaintAndResourceInheritanceStaySeparate(t *testing.T) {
	marker := &svgNode{name: "marker", attrs: map[string]string{"fill": "green", "stroke": "none"}}
	contextFill := color.NRGBA{R: 20, G: 80, B: 220, A: 255}
	contextStroke := color.NRGBA{R: 220, G: 30, B: 20, A: 255}
	markerContext := inheritedSVGStyleForNode(nil)
	markerContext.fill = color.NRGBA{R: 0, G: 180, B: 0, A: 255}
	markerContext.stroke = color.Black
	markerContext.contextFill = contextFill
	markerContext.contextStroke = contextStroke
	markerStyle := styleFor(marker, markerContext)
	if got := color.NRGBAModel.Convert(markerStyle.fill).(color.NRGBA); got != (color.NRGBA{R: 0, G: 128, B: 0, A: 255}) {
		t.Fatalf("Marker own fill = %#v, want CSS green (0,128,0)", got)
	}
	child := &svgNode{name: "path", attrs: map[string]string{"fill": "context-fill", "stroke": "context-stroke"}}
	childStyle := styleFor(child, markerStyle)
	if got := color.NRGBAModel.Convert(childStyle.fill).(color.NRGBA); got != contextFill {
		t.Fatalf("Marker child context-fill = %#v, want referencing element fill %#v", got, contextFill)
	}
	if got := color.NRGBAModel.Convert(childStyle.stroke).(color.NRGBA); got != contextStroke {
		t.Fatalf("Marker child context-stroke = %#v, want referencing element stroke %#v", got, contextStroke)
	}
	if !childStyle.fillPaintContext || !childStyle.strokePaintContext {
		t.Fatalf("Marker child context paint flags = fill:%v stroke:%v, want both true", childStyle.fillPaintContext, childStyle.strokePaintContext)
	}
}

// L1833: a referenced graphics element retains its computed Marker values
// when instantiated through <use>.
func TestSVGMarkerRenderingThroughUseMatchesDirectInstance(t *testing.T) {
	marker := `<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="5" markerHeight="5" refX="0" refY="0"><path d="M0 -2 L4 0 L0 2 Z" fill="red"/></marker>`
	shape := `<path id="shape" d="M2 4 L8 4" fill="none" stroke="black" marker-end="url(#tip)"/>`
	useSource := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="8"><defs>` + marker + shape + `</defs><use href="#shape"/></svg>`)
	directSource := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="8"><defs>` + marker + `</defs>` + shape + `</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 18, 8
	used, err := Render(useSource, options)
	if err != nil { t.Fatalf("Render(<use>): %v", err) }
	direct, err := Render(directSource, options)
	if err != nil { t.Fatalf("Render(direct path): %v", err) }
	for y := 0; y < 8; y++ {
		for x := 0; x < 18; x++ {
			got := color.NRGBAModel.Convert(used.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(direct.At(x, y)).(color.NRGBA)
			if got != want { t.Fatalf("pixel (%d,%d): <use>=%#v direct=%#v", x, y, got, want) }
		}
	}
}

// L1834: recursive Marker references terminate at the active resource scope.
func TestSVGMarkerSelfAndMutualReferencesTerminate(t *testing.T) {
	cases := []struct { name, definitions string }{
		{name: "self reference", definitions: `<marker id="a" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"><path d="M0 0 L5 0" fill="none" stroke="red" marker-end="url(#a)"/></marker>`},
		{name: "mutual reference", definitions: `<marker id="a" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"><path d="M0 0 L5 0" fill="none" stroke="red" marker-end="url(#b)"/></marker><marker id="b" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"><path d="M0 0 L5 0" fill="none" stroke="blue" marker-end="url(#a)"/></marker>`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12"><defs>` + tc.definitions + `</defs><path d="M2 6 L12 6" fill="none" stroke="black" marker-end="url(#a)"/></svg>`)
			options := DefaultOptions()
			options.Width, options.Height = 24, 12
			img, err := Render(src, options)
			if err != nil { t.Fatalf("Render() with recursive Marker reference: %v", err) }
			painted := false
			for y := 0; y < 12 && !painted; y++ {
				for x := 0; x < 24; x++ {
					if color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA).A != 0 { painted = true; break }
				}
			}
			if !painted { t.Fatal("recursive Marker reference suppressed all independent path and Marker painting") }
		})
	}
}

// L1835: unresolved and non-Marker URL targets are ignored without losing
// the referencing graphics element's ordinary stroke.
func TestSVGInvalidMarkerReferencesLeaveBaseStrokeIntact(t *testing.T) {
	cases := []struct { name, definitions, reference string }{
		{name: "missing target", reference: "url(#missing)"},
		{name: "wrong target element", definitions: `<rect id="target" width="3" height="3" fill="red"/>`, reference: "url(#target)"},
		{name: "malformed URL token", reference: `url(#tip`},
		{name: "external URL", reference: `url(other.svg#tip)`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prefix := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><defs>` + tc.definitions + `</defs>`
			render := func(markerAttribute string) image.Image {
				src := []byte(prefix + `<path d="M2 5 L16 5" fill="none" stroke="black" stroke-width="2" ` + markerAttribute + `/></svg>`)
				options := DefaultOptions()
				options.Width, options.Height = 20, 10
				img, err := Render(src, options)
				if err != nil { t.Fatalf("Render(): %v", err) }
				return img
			}
			got := render(`marker-end="` + tc.reference + `"`)
			want := render("")
			for y := 0; y < 10; y++ {
				for x := 0; x < 20; x++ {
					a := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
					b := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
					if a != b { t.Fatalf("pixel (%d,%d): invalid Marker ref=%#v plain stroke=%#v", x, y, a, b) }
				}
			}
		})
	}
}

// L1836: Marker overflow controls whether descendant paint may escape the
// Marker viewport; CSS-wide values and inherited parent values share the
// same computed overflow behavior.
func TestSVGMarkerOverflowCascadeControlsViewportClipping(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12"><defs %s><marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="2" %s><rect x="-4" y="-2" width="12" height="4" fill="blue"/></marker></defs><path d="M2 5 L10 5" fill="none" stroke="black" marker-end="url(#tip)"/></svg>`
	render := func(parent, markerAttrs string) *image.RGBA {
		t.Helper()
		markup := fmt.Sprintf(document, parent, markerAttrs)
		img, err := Render([]byte(markup), Options{Width: 24, Height: 12})
		if err != nil { t.Fatalf("Render(parent=%q marker=%q): %v", parent, markerAttrs, err) }
		return img
	}
	cases := []struct { name, parent, markerAttrs string; wantOutside bool }{
		{name: "UA default clips"},
		{name: "explicit hidden clips", markerAttrs: `style="overflow:hidden"`},
		{name: "explicit visible escapes", markerAttrs: `style="overflow:visible"`, wantOutside: true},
		{name: "initial uses visible initial value", markerAttrs: `style="overflow:initial"`, wantOutside: true},
		{name: "unset uses visible initial value", markerAttrs: `style="overflow:unset"`, wantOutside: true},
		{name: "inherit visible from parent", parent: `style="overflow:visible"`, markerAttrs: `style="overflow:inherit"`, wantOutside: true},
		{name: "inherit hidden from parent", parent: `style="overflow:hidden"`, markerAttrs: `style="overflow:inherit"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			img := render(tc.parent, tc.markerAttrs)
			outside := img.RGBAAt(7, 3).B > 200 && img.RGBAAt(7, 3).A > 0
			if outside != tc.wantOutside { t.Fatalf("Marker paint outside viewport=%v, want %v; pixel=%#v", outside, tc.wantOutside, img.RGBAAt(7, 3)) }
			if img.RGBAAt(12, 5).A == 0 { t.Fatal("Marker content inside its viewport was unexpectedly clipped") }
		})
	}
}

// L1837: Marker viewBox and preserveAspectRatio determine the coordinate
// mapping used by Marker descendants, independently of the outer SVG size.
func TestSVGMarkerViewBoxPreserveAspectRatioControlsContentMapping(t *testing.T) {
	const base = `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24"><defs><marker id="tip" markerUnits="userSpaceOnUse" markerWidth="16" markerHeight="8" refX="0" refY="0" viewBox="0 0 8 8" preserveAspectRatio="%s"><rect x="0" y="0" width="8" height="8" fill="red"/></marker></defs><path d="M4 12 L12 12" fill="none" stroke="black" marker-end="url(#tip)"/></svg>`
	render := func(aspect string) *image.RGBA {
		t.Helper()
		img, err := Render([]byte(fmt.Sprintf(base, aspect)), Options{Width: 40, Height: 24})
		if err != nil { t.Fatalf("Render(preserveAspectRatio=%q): %v", aspect, err) }
		return img
	}
	meet := render("xMidYMid meet")
	none := render("none")
	slice := render("xMidYMid slice")
	if bytes.Equal(meet.Pix, none.Pix) { t.Fatal("meet and none produced identical Marker content mapping") }
	if bytes.Equal(meet.Pix, slice.Pix) { t.Fatal("meet and slice produced identical Marker content mapping") }
	if bytes.Equal(none.Pix, slice.Pix) { t.Fatal("none and slice produced identical Marker content mapping") }
	for name, img := range map[string]*image.RGBA{"meet": meet, "none": none, "slice": slice} {
		redPixels := 0
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				pixel := img.RGBAAt(x, y)
				if pixel.R > 200 && pixel.G < 40 && pixel.B < 40 && pixel.A > 0 { redPixels++ }
			}
		}
		if redPixels == 0 { t.Errorf("%s Marker viewBox mapping produced no red content", name) }
	}
}

// L1838: Marker descendants retain the normal SVG resource effects pipeline.
// Clip paths, masks, and filters must each affect Marker paint without
// suppressing the underlying referenced path.
func TestSVGMarkerDescendantClipMaskAndFilterEffects(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="36" height="20"><defs>
		<clipPath id="half" clipPathUnits="userSpaceOnUse"><rect x="0" y="0" width="2" height="4"/></clipPath>
		<mask id="fade" maskUnits="userSpaceOnUse" x="-2" y="-2" width="8" height="8"><rect x="-2" y="-2" width="8" height="8" fill="white"/><rect x="1" y="-2" width="5" height="8" fill="black"/></mask>
		<filter id="blur" x="-4" y="-4" width="12" height="12"><feGaussianBlur stdDeviation="1"/></filter>
		<marker id="plain" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="2" overflow="visible"><rect x="-2" y="-2" width="8" height="4" fill="red"/></marker>
		<marker id="clipped" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="2" overflow="visible"><rect x="-2" y="-2" width="8" height="4" fill="red" clip-path="url(#half)"/></marker>
		<marker id="masked" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="2" overflow="visible"><rect x="-2" y="-2" width="8" height="4" fill="red" mask="url(#fade)"/></marker>
		<marker id="filtered" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="2" overflow="visible"><rect x="-2" y="-2" width="8" height="4" fill="red" filter="url(#blur)"/></marker>
		</defs><path d="M4 10 L12 10" fill="none" stroke="black" marker-end="url(#%s)"/></svg>`
	render := func(marker string) *image.RGBA {
		t.Helper()
		img, err := Render([]byte(fmt.Sprintf(document, marker)), Options{Width: 36, Height: 20})
		if err != nil { t.Fatalf("Render(Marker %s): %v", marker, err) }
		return img
	}
	plain := render("plain")
	for _, name := range []string{"clipped", "masked", "filtered"} {
		got := render(name)
		if bytes.Equal(got.Pix, plain.Pix) { t.Errorf("Marker %s effect produced the same pixels as unmodified Marker paint", name) }
		painted := false
		for y := 0; y < got.Bounds().Dy() && !painted; y++ {
			for x := 0; x < got.Bounds().Dx(); x++ { if got.RGBAAt(x, y).A != 0 { painted = true; break } }
		}
		if !painted { t.Errorf("Marker %s effect suppressed all Marker and path paint", name) }
	}
}


// L2004: nested SVG overflow is resolved on the nested viewport itself.
// Explicit visible permits descendant paint outside the viewport; hidden
// clips it. CSS declarations override the presentation attribute.
func TestNestedSVGViewportOverflowClipsDescendantPaint(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="14" height="10">
		<svg x="4" y="2" width="4" height="4" %s>
			<rect x="-2" y="0" width="8" height="4" fill="red"/>
		</svg>
	</svg>`
	cases := []struct {
		name, attrs string
		wantOutside bool
	}{
		{name: "overflow visible attribute", attrs: `overflow="visible"`, wantOutside: true},
		{name: "overflow hidden attribute", attrs: `overflow="hidden"`},
		{name: "overflow visible CSS", attrs: `style="overflow:visible"`, wantOutside: true},
		{name: "overflow hidden CSS", attrs: `style="overflow:hidden"`},
		{name: "CSS visible overrides hidden presentation attribute", attrs: `overflow="hidden" style="overflow:visible"`, wantOutside: true},
		{name: "CSS hidden overrides visible presentation attribute", attrs: `overflow="visible" style="overflow:hidden"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			markup := fmt.Sprintf(document, tc.attrs)
			img, err := Render([]byte(markup), Options{Width: 14, Height: 10})
			if err != nil {
				t.Fatalf("Render(nested SVG %s): %v", tc.attrs, err)
			}
			outside := img.RGBAAt(3, 4).R > 200 && img.RGBAAt(3, 4).A > 0
			if outside != tc.wantOutside {
				t.Fatalf("paint outside nested viewport at (3,4) = %v, want %v; pixel=%#v", outside, tc.wantOutside, img.RGBAAt(3, 4))
			}
			if got := img.RGBAAt(5, 4); got.R < 200 || got.A == 0 {
				t.Fatalf("paint inside nested viewport at (5,4) = %#v, want opaque red", got)
			}
			if got := img.RGBAAt(8, 4); got.R > 200 && got.A > 0 && !tc.wantOutside {
				t.Fatalf("hidden nested viewport leaked paint beyond its right edge at (8,4): %#v", got)
			}
		})
	}
}


// L2005: nested SVG overflow clipping is evaluated in the transformed
// viewport's geometry. A quarter-turn ancestor must not move the clip into
// the wrong coordinate space or let hidden descendants escape.
func TestNestedSVGViewportOverflowClipsAfterAncestorRotation(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14">
		<g transform="rotate(90 7 7)">
			<svg x="4" y="2" width="4" height="4" overflow="%s">
				<rect x="-2" y="0" width="8" height="4" fill="red"/>
			</svg>
		</g>
	</svg>`
	render := func(overflow string) *image.RGBA {
		t.Helper()
		img, err := Render([]byte(fmt.Sprintf(document, overflow)), Options{Width: 14, Height: 14})
		if err != nil {
			t.Fatalf("Render(overflow=%q): %v", overflow, err)
		}
		return img
	}
	visible := render("visible")
	hidden := render("hidden")

	// The output pixel center (8.5,3.5) inverse-maps to (3.5,5.5):
	// inside the descendant but left of the nested viewport.
	if got := visible.RGBAAt(8, 3); got.R < 200 || got.A == 0 {
		t.Fatalf("visible overflow did not preserve transformed exterior paint at (8,3): %#v", got)
	}
	if got := hidden.RGBAAt(8, 3); got.A != 0 {
		t.Fatalf("hidden overflow leaked transformed exterior paint at (8,3): %#v", got)
	}

	// The output pixel center (8.5,5.5) inverse-maps to (5.5,5.5),
	// inside both the viewport and descendant.
	for name, img := range map[string]*image.RGBA{"visible": visible, "hidden": hidden} {
		if got := img.RGBAAt(8, 5); got.R < 200 || got.A == 0 {
			t.Errorf("%s overflow lost transformed interior paint at (8,5): %#v", name, got)
		}
	}
}


// L2006: non-uniform scale and skew must transform the nested viewport clip
// together with descendant geometry, rather than clipping in device space.
func TestNestedSVGViewportOverflowClipsAfterScaleAndSkew(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12">
		<g transform="%s">
			<svg x="4" y="2" width="4" height="4" overflow="%s">
				<rect x="-2" y="0" width="8" height="4" fill="red"/>
			</svg>
		</g>
	</svg>`
	cases := []struct {
		name, transform string
		outsideX, insideX int
	}{
		{name: "non-uniform scale", transform: "scale(2 1)", outsideX: 7, insideX: 11},
		{name: "skew X", transform: "skewX(30)", outsideX: 6, insideX: 8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			render := func(overflow string) *image.RGBA {
				t.Helper()
				markup := fmt.Sprintf(document, tc.transform, overflow)
				img, err := Render([]byte(markup), Options{Width: 24, Height: 12})
				if err != nil {
					t.Fatalf("Render(transform=%q overflow=%q): %v", tc.transform, overflow, err)
				}
				return img
			}
			visible, hidden := render("visible"), render("hidden")
			// Both samples are at y=5.5. Their inverse-mapped x coordinates
			// are outside (left of x=4) and inside (between x=4 and x=8).
			if got := visible.RGBAAt(tc.outsideX, 5); got.R < 200 || got.A == 0 {
				t.Errorf("visible overflow lost transformed exterior paint at (%d,5): %#v", tc.outsideX, got)
			}
			if got := hidden.RGBAAt(tc.outsideX, 5); got.A != 0 {
				t.Errorf("hidden overflow leaked transformed exterior paint at (%d,5): %#v", tc.outsideX, got)
			}
			for name, img := range map[string]*image.RGBA{"visible": visible, "hidden": hidden} {
				if got := img.RGBAAt(tc.insideX, 5); got.R < 200 || got.A == 0 {
					t.Errorf("%s overflow lost transformed interior paint at (%d,5): %#v", name, tc.insideX, got)
				}
			}
		})
	}
}


// L2007: nested SVG viewport overflow and a child clipPath are independent
// clipping constraints. The clipPath admits a strip that crosses the viewport
// edge; visible overflow keeps its exterior part, hidden overflow intersects
// it with the viewport, and both modes still honor the clipPath boundary.
func TestNestedSVGViewportOverflowIntersectsChildClipPath(t *testing.T) {
	for _, tc := range []struct {
		name, units, clipRect string
	}{
		{
			name: "userSpaceOnUse",
			units: "userSpaceOnUse",
			clipRect: `<rect x="1" y="0" width="4" height="4"/>`,
		},
		{
			name: "objectBoundingBox",
			units: "objectBoundingBox",
			clipRect: `<rect x="0.375" y="0" width="0.5" height="1"/>`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			render := func(overflow string) *image.RGBA {
				t.Helper()
				markup := `<svg xmlns="http://www.w3.org/2000/svg" width="14" height="10">
					<defs>
						<clipPath id="strip" clipPathUnits="` + tc.units + `">` + tc.clipRect + `</clipPath>
					</defs>
					<svg x="4" y="2" width="4" height="4" overflow="` + overflow + `">
						<rect x="-2" y="0" width="8" height="4" fill="red" clip-path="url(#strip)"/>
					</svg>
				</svg>`
				img, err := Render([]byte(markup), Options{Width: 14, Height: 10})
				if err != nil {
					t.Fatalf("Render(overflow=%q units=%q): %v", overflow, tc.units, err)
				}
				return img
			}
			visible, hidden := render("visible"), render("hidden")
			// At y=3.5 the clipPath admits x in [1,5], while the nested
			// viewport admits x in [4,8]. Pixel centers 3.5 and 4.5
			// distinguish the exterior strip from the shared intersection.
			if got := visible.RGBAAt(3, 3); got != (color.RGBA{R: 255, A: 255}) {
				t.Errorf("visible overflow lost clipPath paint outside viewport: %#v", got)
			}
			if got := hidden.RGBAAt(3, 3); got != (color.RGBA{}) {
				t.Errorf("hidden overflow leaked clipPath paint outside viewport: %#v", got)
			}
			for name, img := range map[string]*image.RGBA{"visible": visible, "hidden": hidden} {
				if got := img.RGBAAt(4, 3); got != (color.RGBA{R: 255, A: 255}) {
					t.Errorf("%s overflow lost paint in viewport/clipPath intersection: %#v", name, got)
				}
				if got := img.RGBAAt(5, 3); got != (color.RGBA{}) {
					t.Errorf("%s overflow painted beyond clipPath boundary: %#v", name, got)
				}
			}
		})
	}
}


// L2008: clip-path references on both a clipPath resource and its geometry
// children compose as intersections. A recursive resource reference must not
// accidentally restore the target paint.
func TestClipPathResourceAndChildClipPathsIntersect(t *testing.T) {
	t.Run("resource and child clip paths intersect", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="5">
			<defs>
				<clipPath id="child" clipPathUnits="userSpaceOnUse">
					<rect x="0" y="0" width="3" height="4"/>
				</clipPath>
				<clipPath id="resource" clipPathUnits="userSpaceOnUse">
					<rect x="2" y="0" width="3" height="4"/>
				</clipPath>
				<clipPath id="combined" clipPathUnits="userSpaceOnUse" clip-path="url(#resource)">
					<rect x="0" y="0" width="6" height="4" clip-path="url(#child)"/>
				</clipPath>
			</defs>
			<rect x="0" y="0" width="8" height="4" fill="red" clip-path="url(#combined)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 10, Height: 5})
		if err != nil {
			t.Fatalf("Render(nested clipPath resource intersections): %v", err)
		}
		for _, tc := range []struct {
			x int
			want color.RGBA
			reason string
		}{
			{x: 1, want: color.RGBA{}, reason: "outside resource-level clip"},
			{x: 2, want: color.RGBA{R: 255, A: 255}, reason: "inside resource and child clips"},
			{x: 3, want: color.RGBA{}, reason: "outside child-geometry clip"},
			{x: 6, want: color.RGBA{}, reason: "outside aggregate child silhouette"},
		} {
			if got := img.RGBAAt(tc.x, 2); got != tc.want {
				t.Errorf("pixel (%d,2) %s = %#v, want %#v", tc.x, tc.reason, got, tc.want)
			}
		}
	})

	t.Run("recursive resource clip fails closed", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs>
				<clipPath id="recursive" clipPathUnits="userSpaceOnUse" clip-path="url(#recursive)">
					<rect x="0" y="0" width="8" height="4"/>
				</clipPath>
			</defs>
			<rect x="0" y="0" width="8" height="4" fill="red" clip-path="url(#recursive)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 8, Height: 4})
		if err != nil {
			t.Fatalf("Render(recursive clipPath resource): %v", err)
		}
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				if got := img.RGBAAt(x, y); got.A != 0 {
					t.Fatalf("recursive clipPath painted at (%d,%d): %#v; want fail-closed transparent output", x, y, got)
				}
			}
		}
	})
}


// L2009: SVG 1.1 clipPath child use elements must directly reference a
// basic shape/path/text element. Missing and indirect references are rejected;
// a valid direct reference that recursively clips itself must fail closed.
func TestClipPathUseDirectReferenceValidationAndRecursion(t *testing.T) {
	t.Run("rejects missing and indirect references", func(t *testing.T) {
		cases := []struct {
			name, defs, href string
		}{
			{name: "missing target", href: "#missing"},
			{name: "group target", defs: `<g id="group"><rect width="4" height="4"/></g>`, href: "#group"},
			{name: "nested use target", defs: `<rect id="shape" width="4" height="4"/><use id="alias" href="#shape"/>`, href: "#alias"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
					<defs>` + tc.defs + `
						<clipPath id="clip" clipPathUnits="userSpaceOnUse">
							<use href="` + tc.href + `"/>
						</clipPath>
					</defs>
					<rect width="8" height="6" fill="red" clip-path="url(#clip)"/>
				</svg>`)
				_, err := Render(src, Options{Width: 8, Height: 6})
				if !errors.Is(err, ErrUnsupportedElement) {
					t.Fatalf("Render(invalid clipPath use href=%q) error = %v, want ErrUnsupportedElement", tc.href, err)
				}
			})
		}
	})

	t.Run("direct reference recursion fails closed", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
			<defs>
				<rect id="shape" width="8" height="6" clip-path="url(#clip)"/>
				<clipPath id="clip" clipPathUnits="userSpaceOnUse">
					<use href="#shape"/>
				</clipPath>
			</defs>
			<rect width="8" height="6" fill="red" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 8, Height: 6})
		if err != nil {
			t.Fatalf("Render(recursive direct clipPath use): %v", err)
		}
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				if got := img.RGBAAt(x, y); got.A != 0 {
					t.Fatalf("recursive clipPath use painted at (%d,%d): %#v; want transparent output", x, y, got)
				}
			}
		}
	})
}


// L2010: every SVG 1.1 directly referenceable clipPath child geometry kind
// is accepted through both href and legacy xlink:href spellings.
func TestClipPathUseDirectGeometryKindsAndHrefSpellings(t *testing.T) {
	cases := []struct {
		name, definition string
	}{
		{name: "path", definition: `<path id="shape" d="M1 1 H7 V7 H1 Z"/>`},
		{name: "text", definition: `<text id="shape" x="1" y="7" font-size="6">X</text>`},
		{name: "rect", definition: `<rect id="shape" x="1" y="1" width="6" height="6"/>`},
		{name: "circle", definition: `<circle id="shape" cx="4" cy="4" r="3"/>`},
		{name: "ellipse", definition: `<ellipse id="shape" cx="4" cy="4" rx="3" ry="2"/>`},
		{name: "line", definition: `<line id="shape" x1="1" y1="1" x2="7" y2="7"/>`},
		{name: "polygon", definition: `<polygon id="shape" points="1,1 7,1 4,7"/>`},
		{name: "polyline", definition: `<polyline id="shape" points="1,1 7,1 4,7"/>`},
	}
	for _, tc := range cases {
		for _, attr := range []string{"href", "xlink:href"} {
			t.Run(tc.name+"/"+attr, func(t *testing.T) {
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="10" height="10">
					<defs>` + tc.definition + `
						<clipPath id="clip" clipPathUnits="userSpaceOnUse">
							<use ` + attr + `="#shape"/>
						</clipPath>
					</defs>
					<rect width="10" height="10" fill="red" clip-path="url(#clip)"/>
				</svg>`)
				if _, err := Render(src, Options{Width: 10, Height: 10}); err != nil {
					t.Fatalf("Render(direct %s reference via %s): %v", tc.name, attr, err)
				}
			})
		}
	}
}


// L2011: a use child in a ClipPath composes its own transform and x/y
// placement with the referenced geometry's transform. Compare its silhouette
// with the equivalent flattened geometry to verify the complete mapping.
func TestClipPathUsePlacementAndTransformCompositionMatchesFlattenedGeometry(t *testing.T) {
	render := func(definitions, clipChild string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
			<defs>` + definitions + `
				<clipPath id="clip" clipPathUnits="userSpaceOnUse">` + clipChild + `</clipPath>
			</defs>
			<rect width="20" height="12" fill="green" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 20, Height: 12})
		if err != nil {
			t.Fatalf("Render(ClipPath use transform composition): %v", err)
		}
		return img
	}

	got := render(
		`<rect id="shape" x="1" y="1" width="2" height="3" transform="translate(2 1)"/>`,
		`<use href="#shape" x="3" y="2" transform="scale(2 1)"/>`,
	)
	want := render("", `<rect x="12" y="4" width="4" height="3"/>`)
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("ClipPath use x/y, use transform, and referenced geometry transform did not compose to the flattened silhouette")
	}

	inside := color.NRGBAModel.Convert(got.At(13, 5)).(color.NRGBA)
	if inside.G < 180 || inside.A < 240 {
		t.Fatalf("composed ClipPath use interior pixel = %#v, want opaque green", inside)
	}
	for _, point := range [][2]int{{8, 5}, {17, 5}, {13, 8}} {
		outside := color.NRGBAModel.Convert(got.At(point[0], point[1])).(color.NRGBA)
		if outside.A != 0 {
			t.Errorf("composed ClipPath use exterior pixel %v = %#v, want transparent", point, outside)
		}
	}
}


// L2012: display does not apply to a clipPath resource. It remains available
// for reference even when the clipPath or an ancestor has display:none.
func TestClipPathDisplayNoneDoesNotDisableReferencedClip(t *testing.T) {
	cases := []struct {
		name, defsOpen string
	}{
		{name: "clipPath display none", defsOpen: `<defs><clipPath id="clip" style="display:none" clipPathUnits="userSpaceOnUse">`},
		{name: "ancestor display none", defsOpen: `<defs style="display:none"><clipPath id="clip" clipPathUnits="userSpaceOnUse">`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
				` + tc.defsOpen + `<rect x="2" y="2" width="4" height="4"/></clipPath></defs>
				<rect width="10" height="10" fill="blue" clip-path="url(#clip)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 10, Height: 10})
			if err != nil {
				t.Fatalf("Render(display:none clipPath reference): %v", err)
			}
			inside := color.NRGBAModel.Convert(img.At(3, 3)).(color.NRGBA)
			if inside.B < 180 || inside.A < 240 {
				t.Fatalf("clip interior = %#v, want opaque blue", inside)
			}
			for _, point := range [][2]int{{0, 0}, {7, 7}, {2, 7}} {
				outside := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
				if outside.A != 0 {
					t.Errorf("clip exterior pixel %v = %#v, want transparent", point, outside)
				}
			}
		})
	}
}

// L2012: a use instance inherits clip-rule from its clipPath context, not from
// the referenced element's original parent in the source tree.
func TestClipPathUseInheritsClipRuleFromInstanceContext(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs>
			<g clip-rule="nonzero">
				<path id="shape" d="M1 1 H9 V9 H1 Z M3 3 H7 V7 H3 Z"/>
			</g>
			<clipPath id="clip" clipPathUnits="userSpaceOnUse" clip-rule="evenodd">
				<use href="#shape"/>
			</clipPath>
		</defs>
		<rect width="10" height="10" fill="blue" clip-path="url(#clip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render(clipPath use inherited clip-rule): %v", err)
	}
	outer := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if outer.B < 180 || outer.A < 240 {
		t.Fatalf("outer clip pixel = %#v, want opaque blue", outer)
	}
	hole := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if hole.A != 0 {
		t.Fatalf("inner even-odd hole pixel = %#v, want transparent", hole)
	}
}


// L2013: clipPath child geometry made invisible by display or visibility must
// not contribute to the aggregate clipping silhouette.
func TestClipPathInvisibleChildrenDoNotContribute(t *testing.T) {
	cases := []struct {
		name, childAttrs string
	}{
		{name: "display none", childAttrs: `display="none"`},
		{name: "visibility hidden", childAttrs: `visibility="hidden"`},
		{name: "visibility collapse", childAttrs: `visibility="collapse"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
				<defs><clipPath id="clip" clipPathUnits="userSpaceOnUse">
					<rect x="1" y="1" width="3" height="4" ` + tc.childAttrs + `/>
					<rect x="7" y="1" width="3" height="4"/>
				</clipPath></defs>
				<rect width="12" height="6" fill="red" clip-path="url(#clip)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 6})
			if err != nil {
				t.Fatalf("Render(invisible clipPath child): %v", err)
			}
			visible := color.NRGBAModel.Convert(img.At(8, 2)).(color.NRGBA)
			if visible.R < 180 || visible.A < 240 {
				t.Fatalf("visible child pixel = %#v, want opaque red", visible)
			}
			hidden := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
			if hidden.A != 0 {
				t.Fatalf("invisible child contributed to clip: pixel = %#v, want transparent", hidden)
			}
		})
	}
}

// L2013: visibility on the use instance controls its referenced geometry's
// contribution to a clipPath, independently of the referenced source node.
func TestClipPathUseVisibilityAppliesToInstance(t *testing.T) {
	cases := []struct {
		name, useAttrs string
		wantVisible bool
	}{
		{name: "hidden instance", useAttrs: `visibility="hidden"`, wantVisible: false},
		{name: "collapse instance", useAttrs: `visibility="collapse"`, wantVisible: false},
		{name: "visible instance overrides hidden clipPath", useAttrs: `visibility="visible"`, wantVisible: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
				<defs>
					<rect id="shape" x="1" y="1" width="5" height="4"/>
					<clipPath id="clip" clipPathUnits="userSpaceOnUse" visibility="hidden">
						<use href="#shape" ` + tc.useAttrs + `/>
					</clipPath>
				</defs>
				<rect width="8" height="6" fill="red" clip-path="url(#clip)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 6})
			if err != nil {
				t.Fatalf("Render(clipPath use visibility instance): %v", err)
			}
			pixel := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
			if tc.wantVisible {
				if pixel.R < 180 || pixel.A < 240 {
					t.Fatalf("visible use instance pixel = %#v, want opaque red", pixel)
				}
			} else if pixel.A != 0 {
				t.Fatalf("hidden use instance pixel = %#v, want transparent", pixel)
			}
		})
	}
}


// L2014: clipPath presentation properties and custom properties are inherited
// from the clipPath's resource ancestors, not from the referencing target.
func TestClipPathInheritsFromResourceAncestorsNotReferencingElement(t *testing.T) {
	t.Run("clip-rule from resource ancestor", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
			<defs><g clip-rule="evenodd">
				<clipPath id="clip" clipPathUnits="userSpaceOnUse">
					<path d="M1 1 H9 V9 H1 Z M3 3 H7 V7 H3 Z"/>
				</clipPath>
			</g></defs>
			<g clip-rule="nonzero">
				<rect width="10" height="10" fill="blue" clip-path="url(#clip)"/>
			</g>
		</svg>`)
		img, err := Render(src, Options{Width: 10, Height: 10})
		if err != nil {
			t.Fatalf("Render(clip-rule resource ancestor): %v", err)
		}
		outer := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
		if outer.B < 180 || outer.A < 240 {
			t.Fatalf("outer clip pixel = %#v, want opaque blue", outer)
		}
		hole := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
		if hole.A != 0 {
			t.Fatalf("clip-rule leaked from referencing target: hole pixel = %#v, want transparent", hole)
		}
	})

	t.Run("custom property from resource ancestor", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
			<defs><g style="--clip-rule:evenodd;clip-rule:var(--clip-rule)">
				<clipPath id="clip" clipPathUnits="userSpaceOnUse">
					<path d="M1 1 H9 V9 H1 Z M3 3 H7 V7 H3 Z"/>
				</clipPath>
			</g></defs>
			<g style="--clip-rule:nonzero;clip-rule:var(--clip-rule)">
				<rect width="10" height="10" fill="blue" clip-path="url(#clip)"/>
			</g>
		</svg>`)
		img, err := Render(src, Options{Width: 10, Height: 10})
		if err != nil {
			t.Fatalf("Render(clipPath custom property resource scope): %v", err)
		}
		hole := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
		if hole.A != 0 {
			t.Fatalf("custom property leaked from referencing target: hole pixel = %#v, want transparent", hole)
		}
	})

	t.Run("visibility from resource ancestor", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
			<defs><g visibility="hidden">
				<clipPath id="clip" clipPathUnits="userSpaceOnUse">
					<rect x="1" y="1" width="5" height="4"/>
				</clipPath>
			</g></defs>
			<g visibility="visible">
				<rect width="8" height="6" fill="blue" clip-path="url(#clip)"/>
			</g>
		</svg>`)
		img, err := Render(src, Options{Width: 8, Height: 6})
		if err != nil {
			t.Fatalf("Render(clipPath visibility resource ancestor): %v", err)
		}
		pixel := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
		if pixel.A != 0 {
			t.Fatalf("visibility leaked from referencing target: pixel = %#v, want transparent", pixel)
		}
	})
}


// L2015: clip-path on a clipPath intersects its aggregate silhouette, while
// clip-path on an individual child is applied before the child silhouettes
// are OR-combined. Ancestor clipping paths of the clipPath resource are not
// inherited into the resource subtree.
func TestClipPathResourceAndChildClipPathComposition(t *testing.T) {
	t.Run("clip-path on clipPath intersects aggregate silhouette", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
			<defs>
				<clipPath id="restrict" clipPathUnits="userSpaceOnUse">
					<rect x="1" y="1" width="3" height="4"/>
				</clipPath>
				<clipPath id="clip" clipPathUnits="userSpaceOnUse" clip-path="url(#restrict)">
					<rect x="1" y="1" width="9" height="4"/>
				</clipPath>
			</defs>
			<rect width="12" height="6" fill="blue" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 12, Height: 6})
		if err != nil {
			t.Fatalf("Render(clipPath-level clip-path): %v", err)
		}
		inside := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
		if inside.B < 180 || inside.A < 240 {
			t.Fatalf("intersection interior = %#v, want opaque blue", inside)
		}
		outside := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
		if outside.A != 0 {
			t.Fatalf("clipPath-level clip-path did not intersect: pixel = %#v, want transparent", outside)
		}
	})

	t.Run("child clip-path is applied before sibling OR", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
			<defs>
				<clipPath id="childLimit" clipPathUnits="userSpaceOnUse">
					<rect x="2" y="1" width="2" height="4"/>
				</clipPath>
				<clipPath id="clip" clipPathUnits="userSpaceOnUse">
					<rect x="1" y="1" width="5" height="4" clip-path="url(#childLimit)"/>
					<rect x="7" y="1" width="3" height="4"/>
				</clipPath>
			</defs>
			<rect width="12" height="6" fill="blue" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 12, Height: 6})
		if err != nil {
			t.Fatalf("Render(child clip-path before OR): %v", err)
		}
		for _, x := range []int{2, 3, 8} {
			pixel := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
			if pixel.B < 180 || pixel.A < 240 {
				t.Fatalf("expected child/sibling clip contribution at x=%d, got %#v", x, pixel)
			}
		}
		for _, x := range []int{1, 4, 6, 10} {
			pixel := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
			if pixel.A != 0 {
				t.Fatalf("unexpected clip contribution at x=%d: %#v", x, pixel)
			}
		}
	})

	t.Run("clipPath does not inherit ancestor clip-path", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
			<defs>
				<clipPath id="ancestorLimit" clipPathUnits="userSpaceOnUse">
					<rect x="7" y="1" width="3" height="4"/>
				</clipPath>
				<g clip-path="url(#ancestorLimit)">
					<clipPath id="clip" clipPathUnits="userSpaceOnUse">
						<rect x="1" y="1" width="4" height="4"/>
					</clipPath>
				</g>
			</defs>
			<rect width="12" height="6" fill="blue" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 12, Height: 6})
		if err != nil {
			t.Fatalf("Render(clipPath ancestor clip-path isolation): %v", err)
		}
		inside := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
		if inside.B < 180 || inside.A < 240 {
			t.Fatalf("clipPath incorrectly inherited ancestor clipping: %#v", inside)
		}
		outside := color.NRGBAModel.Convert(img.At(8, 2)).(color.NRGBA)
		if outside.A != 0 {
			t.Fatalf("unexpected ancestor clip contribution: %#v", outside)
		}
	})
}


// L2016: clipPath resource clipping intersects the union of child silhouettes,
// after each child's own clip-path has been applied. A sibling contribution
// outside the resource clip must be removed without widening the intersection.
func TestClipPathResourceAndChildClipPathsComposeAcrossSiblingUnion(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<clipPath id="childLimit" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="1" width="1" height="4"/>
			</clipPath>
			<clipPath id="resourceLimit" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="1" width="4" height="4"/>
			</clipPath>
			<clipPath id="clip" clipPathUnits="userSpaceOnUse" clip-path="url(#resourceLimit)">
				<rect x="1" y="1" width="4" height="4" clip-path="url(#childLimit)"/>
				<rect x="8" y="1" width="2" height="4"/>
			</clipPath>
		</defs>
		<rect width="12" height="6" fill="red" clip-path="url(#clip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 6})
	if err != nil {
		t.Fatalf("Render(composed clipPath resource/child clipping): %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
	if inside.R < 180 || inside.A < 240 {
		t.Fatalf("intersection pixel = %#v, want opaque red", inside)
	}
	for _, point := range [][2]int{{1, 2}, {2, 2}, {4, 2}, {8, 2}, {9, 2}} {
		outside := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if outside.A != 0 {
			t.Errorf("unexpected composed clip contribution at %v: %#v, want transparent", point, outside)
		}
	}
}


// L2017: recursive clipPath resource references must terminate without
// allowing cyclic resource geometry to leak into the final clipping mask.
func TestClipPathSelfAndMutualResourceCyclesTerminate(t *testing.T) {
	cases := []struct {
		name string
		defs string
		clip string
	}{
		{
			name: "self reference",
			defs: `<clipPath id="a" clipPathUnits="userSpaceOnUse" clip-path="url(#a)">
				<rect x="1" y="1" width="4" height="4"/>
			</clipPath>`,
			clip: "a",
		},
		{
			name: "mutual reference",
			defs: `<clipPath id="a" clipPathUnits="userSpaceOnUse" clip-path="url(#b)">
				<rect x="1" y="1" width="4" height="4"/>
			</clipPath>
			<clipPath id="b" clipPathUnits="userSpaceOnUse" clip-path="url(#a)">
				<rect x="1" y="1" width="4" height="4"/>
			</clipPath>`,
			clip: "a",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs>` + tc.defs + `</defs>
				<rect width="8" height="8" fill="red" clip-path="url(#` + tc.clip + `)"/>
				<rect x="6" y="6" width="1" height="1" fill="blue"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 8})
			if err != nil {
				t.Fatalf("Render(cyclic clipPath): %v", err)
			}
			for _, point := range [][2]int{{2, 2}, {3, 3}} {
				got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
				if got.A != 0 {
					t.Errorf("cyclic clipPath painted at %v: %#v, want transparent", point, got)
				}
			}
			unrelated := color.NRGBAModel.Convert(img.At(6, 6)).(color.NRGBA)
			if unrelated.B < 180 || unrelated.A < 240 {
				t.Errorf("unrelated sibling paint = %#v, want opaque blue", unrelated)
			}
		})
	}
}


// L2018: objectBoundingBox clipPath geometry is mapped through the target's
// geometric bounding box, rather than interpreted as document user units.
func TestClipPathObjectBoundingBoxMapsGeometryToTargetBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0" width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="2" y="2" width="8" height="4" fill="red" clip-path="url(#half)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render(objectBoundingBox clipPath): %v", err)
	}
	for _, point := range [][2]int{{4, 3}, {5, 3}, {6, 3}, {7, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 180 || got.A < 240 {
			t.Errorf("objectBoundingBox clip should include %v: %#v", point, got)
		}
	}
	for _, point := range [][2]int{{2, 3}, {3, 3}, {8, 3}, {9, 3}, {5, 1}, {5, 6}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("objectBoundingBox clip should exclude %v: %#v", point, got)
		}
	}
}


// L2019: objectBoundingBox clip coordinates are mapped in the target's local
// geometry space, then carried through the target's transform.
func TestClipPathObjectBoundingBoxMapsThroughTargetTranslation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10">
		<defs>
			<clipPath id="middle" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0" width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="2" y="2" width="8" height="4" transform="translate(2 1)"
			fill="red" clip-path="url(#middle)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 10})
	if err != nil {
		t.Fatalf("Render(transformed objectBoundingBox clipPath): %v", err)
	}
	for _, point := range [][2]int{{6, 3}, {7, 3}, {8, 4}, {9, 5}, {9, 6}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 180 || got.A < 240 {
			t.Errorf("translated objectBoundingBox clip should include %v: %#v", point, got)
		}
	}
	for _, point := range [][2]int{{4, 3}, {5, 3}, {10, 6}, {11, 6}, {12, 3}, {13, 3}, {8, 2}, {8, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("translated objectBoundingBox clip should exclude %v: %#v", point, got)
		}
	}
}


// L2020: objectBoundingBox clip coordinates are resolved against the
// untransformed target geometry and follow the target's scale transform.
func TestClipPathObjectBoundingBoxMapsThroughTargetScale(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="10">
		<defs>
			<clipPath id="middle" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0" width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="2" y="2" width="8" height="4" transform="scale(2 1)"
			fill="red" clip-path="url(#middle)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 10})
	if err != nil {
		t.Fatalf("Render(scaled objectBoundingBox clipPath): %v", err)
	}
	for _, point := range [][2]int{{8, 3}, {9, 3}, {12, 4}, {15, 5}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 180 || got.A < 240 {
			t.Errorf("scaled objectBoundingBox clip should include %v: %#v", point, got)
		}
	}
	for _, point := range [][2]int{{5, 3}, {6, 3}, {7, 3}, {16, 3}, {17, 3}, {12, 1}, {12, 6}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("scaled objectBoundingBox clip should exclude %v: %#v", point, got)
		}
	}
}


// L2021: objectBoundingBox clip coordinates follow a target rotated around
// the origin and translated back into the viewport.
func TestClipPathObjectBoundingBoxMapsThroughTargetRotation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs>
			<clipPath id="middle" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0" width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="2" y="2" width="8" height="4" transform="translate(12 0) rotate(90)"
			fill="red" clip-path="url(#middle)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(rotated objectBoundingBox clipPath): %v", err)
	}
	for _, point := range [][2]int{{8, 4}, {8, 5}, {8, 6}, {8, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 180 || got.A < 240 {
			t.Errorf("rotated objectBoundingBox clip should include %v: %#v", point, got)
		}
	}
	for _, point := range [][2]int{{8, 2}, {8, 3}, {8, 8}, {8, 9}, {5, 5}, {11, 5}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("rotated objectBoundingBox clip should exclude %v: %#v", point, got)
		}
	}
}


// L2022: omitted clipPathUnits is equivalent to userSpaceOnUse, while
// unsupported explicit unit values are rejected when the resource is used.
func TestClipPathDefaultUnitsMatchUserSpaceOnUse(t *testing.T) {
	base := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><clipPath id="clip" %s><rect x="3" y="2" width="6" height="7"/></clipPath></defs>
		<rect x="1" y="1" width="12" height="9" fill="red" clip-path="url(#clip)"/>
	</svg>`
	implicit, err := Render([]byte(fmt.Sprintf(base, "")), Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(default clipPathUnits): %v", err)
	}
	explicit, err := Render([]byte(fmt.Sprintf(base, `clipPathUnits="userSpaceOnUse"`)), Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(explicit userSpaceOnUse): %v", err)
	}
	for y := 0; y < 12; y++ {
		for x := 0; x < 16; x++ {
			got := color.NRGBAModel.Convert(implicit.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(explicit.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("default clipPathUnits differs from userSpaceOnUse at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
}

func TestClipPathRejectsUnsupportedUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><clipPath id="clip" clipPathUnits="objectBoundingBoxx"><rect width="1" height="1"/></clipPath></defs>
		<rect width="8" height="8" fill="red" clip-path="url(#clip)"/>
	</svg>`)
	if _, err := Render(src, Options{Width: 8, Height: 8}); err == nil {
		t.Fatal("Render() error = nil, want unsupported clipPathUnits error")
	}
}


// L2023: objectBoundingBox effects are ignored for zero-width or
// zero-height target geometry; visible target strokes must still render.
func TestClipPathObjectBoundingBoxDegenerateTargetIgnoresEffect(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="14">
		<defs>
			<clipPath id="box" clipPathUnits="objectBoundingBox">
				<rect x="0" y="0" width="0.1" height="0.1"/>
			</clipPath>
		</defs>
		<line x1="2" y1="4" x2="12" y2="4" stroke="red" stroke-width="2"
			clip-path="url(#box)"/>
		<line x1="16" y1="2" x2="16" y2="12" stroke="blue" stroke-width="2"
			clip-path="url(#box)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 14})
	if err != nil {
		t.Fatalf("Render(degenerate objectBoundingBox targets): %v", err)
	}
	for _, point := range [][2]int{{6, 4}, {16, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A < 240 {
			t.Errorf("stroke on degenerate objectBoundingBox target should remain visible at %v: %#v", point, got)
		}
	}
}


// L2024: clipPath transforms in objectBoundingBox space must compose in
// normalized coordinates before the target geometry mapping is rasterized.
func TestClipPathObjectBoundingBoxTransformMatchesEquivalentChildGeometry(t *testing.T) {
	render := func(clipPathTransform, child string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40">
			<defs>
				<clipPath id="clip" clipPathUnits="objectBoundingBox" ` + clipPathTransform + `>` + child + `</clipPath>
			</defs>
			<rect x="10" y="8" width="40" height="20" fill="red" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 80, Height: 40})
		if err != nil {
			t.Fatalf("Render(objectBoundingBox clip transform %q): %v", clipPathTransform, err)
		}
		return img
	}

	transformed := render(`transform="translate(0.25 0) scale(0.5 1)"`,
		`<rect x="0" y="0" width="1" height="1"/>`)
	equivalent := render("", `<rect x="0.25" y="0" width="0.5" height="1"/>`)
	if !bytes.Equal(transformed.Pix, equivalent.Pix) {
		t.Fatal("clipPath translate+scale in objectBoundingBox units differs from equivalent normalized child geometry")
	}
}


// L2025: transform-origin and transform-box on a clipPath must resolve
// against the clipPath's own fill geometry before composing with its
// objectBoundingBox mapping.
func TestClipPathTransformOriginFillBoxMatchesExplicitMatrix(t *testing.T) {
	render := func(style string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40">
			<defs>
				<clipPath id="clip" clipPathUnits="objectBoundingBox" style="` + style + `">
					<rect x="0" y="0" width="0.5" height="0.25"/>
				</clipPath>
			</defs>
			<rect x="10" y="8" width="40" height="20" fill="red" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 80, Height: 40})
		if err != nil {
			t.Fatalf("Render(clipPath transform style %q): %v", style, err)
		}
		return img
	}

	originBased := render("transform: rotate(90deg); transform-origin: 50% 50%; transform-box: fill-box")
	explicitMatrix := render("transform: translate(0.375px, -0.125px) rotate(90deg); transform-origin: 0 0; transform-box: fill-box")
	if !bytes.Equal(originBased.Pix, explicitMatrix.Pix) {
		t.Fatal("clipPath fill-box transform-origin differs from equivalent explicit transform matrix")
	}
}


// L2026: the default SVG transform reference box is the active viewBox.
// Rotating a clipPath around 50% 50% must therefore use the viewport center,
// not the clipPath child geometry's fill bounds.
func TestClipPathDefaultTransformBoxUsesViewportViewBox(t *testing.T) {
	render := func(style string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40">
			<defs>
				<clipPath id="clip" style="` + style + `">
					<rect x="10" y="8" width="20" height="10"/>
				</clipPath>
			</defs>
			<rect width="80" height="40" fill="red" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 80, Height: 40})
		if err != nil {
			t.Fatalf("Render(clipPath transform style %q): %v", style, err)
		}
		return img
	}

	viewBoxOrigin := render("transform: rotate(90deg); transform-origin: 50% 50%")
	explicitMatrix := render("transform: translate(60px, -20px) rotate(90deg); transform-origin: 0 0; transform-box: view-box")
	if !bytes.Equal(viewBoxOrigin.Pix, explicitMatrix.Pix) {
		t.Fatal("default view-box transform reference differs from explicit rotation around the 80x40 viewport center")
	}
}


// L2027: transform-origin percentages in the default viewBox reference box
// use the viewBox dimensions and retain its non-zero origin exactly once.
func TestClipPathDefaultTransformBoxUsesNonzeroViewBoxOrigin(t *testing.T) {
	render := func(style string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="-10 5 80 40">
			<defs>
				<clipPath id="clip" style="` + style + `">
					<rect x="0" y="10" width="20" height="10"/>
				</clipPath>
			</defs>
			<rect x="-10" y="5" width="80" height="40" fill="red" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 80, Height: 40})
		if err != nil {
			t.Fatalf("Render(nonzero viewBox clipPath transform style %q): %v", style, err)
		}
		return img
	}

	viewBoxOrigin := render("transform: rotate(90deg); transform-origin: 50% 50%")
	explicitMatrix := render("transform: translate(55px, -5px) rotate(90deg); transform-origin: 0 0; transform-box: view-box")
	if !bytes.Equal(viewBoxOrigin.Pix, explicitMatrix.Pix) {
		t.Fatal("nonzero viewBox origin was not included exactly once in the default transform reference box")
	}
}


// L2028: transform-origin keyword and length coordinates resolve against the
// same default viewBox reference box as percentage coordinates.
func TestClipPathDefaultViewBoxTransformOriginKeywordAndLengthEquivalence(t *testing.T) {
	render := func(origin string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="-10 5 80 40">
			<defs>
				<clipPath id="clip" style="transform: rotate(90deg); transform-origin: ` + origin + `">
					<rect x="0" y="10" width="20" height="10"/>
				</clipPath>
			</defs>
			<rect x="-10" y="5" width="80" height="40" fill="red" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 80, Height: 40})
		if err != nil {
			t.Fatalf("Render(transform-origin %q): %v", origin, err)
		}
		return img
	}

	percentage := render("50% 50%")
	for _, equivalent := range []string{"center center", "40px 20px"} {
		got := render(equivalent)
		if !bytes.Equal(percentage.Pix, got.Pix) {
			t.Errorf("transform-origin %q differs from equivalent 50%% 50%% on the nonzero viewBox", equivalent)
		}
	}
}


// L2029: nested Group transforms inside a clipPath must compose in the same
// order as the equivalent transform list on one Group.
func TestClipPathNestedGroupTransformsMatchCombinedTransform(t *testing.T) {
	render := func(groups string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
			<defs>
				<clipPath id="clip">
					` + groups + `
				</clipPath>
			</defs>
			<rect width="100" height="60" fill="red" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 100, Height: 60})
		if err != nil {
			t.Fatalf("Render(clipPath group transforms %q): %v", groups, err)
		}
		return img
	}

	nested := render(`<g transform="translate(12 8)"><g transform="scale(2 1.5)"><rect x="3" y="4" width="12" height="10"/></g></g>`)
	combined := render(`<g transform="translate(12 8) scale(2 1.5)"><rect x="3" y="4" width="12" height="10"/></g>`)
	if !bytes.Equal(nested.Pix, combined.Pix) {
		t.Fatal("nested Group translation and non-uniform scaling differ from the equivalent combined transform list")
	}
}


// L2030: a nested SVG viewport inside a clipPath must map its viewBox into
// the viewport exactly like the equivalent translated/scaled Group.
func TestClipPathNestedSVGViewBoxMatchesEquivalentGroupTransform(t *testing.T) {
	render := func(content string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
			<defs><clipPath id="clip">` + content + `</clipPath></defs>
			<rect width="100" height="60" fill="red" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 100, Height: 60})
		if err != nil {
			t.Fatalf("Render(nested SVG clipPath content %q): %v", content, err)
		}
		return img
	}

	nestedViewport := render(`<svg x="10" y="5" width="40" height="30" viewBox="-5 2 20 15"><rect x="-5" y="2" width="20" height="15"/></svg>`)
	equivalentGroup := render(`<g transform="translate(20 1) scale(2)"><rect x="-5" y="2" width="20" height="15"/></g>`)
	if !bytes.Equal(nestedViewport.Pix, equivalentGroup.Pix) {
		t.Fatal("nested SVG viewBox mapping differs from the equivalent translated/scaled Group inside clipPath")
	}
}


// L2031: nested SVG viewport overflow clipping is independent of the
// ClipPath resource boundary; the default and explicit hidden modes agree,
// while visible overflow exposes geometry beyond the nested viewport.
func TestClipPathNestedSVGViewportOverflowClipping(t *testing.T) {
	render := func(overflow string) *image.RGBA {
		t.Helper()
		overflowAttr := ""
		if overflow != "" {
			overflowAttr = ` overflow="` + overflow + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
			<defs>
				<clipPath id="clip">
					<svg x="20" y="10" width="30" height="20" viewBox="0 0 30 20"` + overflowAttr + `>
						<rect x="-10" y="0" width="50" height="20"/>
					</svg>
				</clipPath>
			</defs>
			<rect width="100" height="60" fill="red" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 100, Height: 60})
		if err != nil {
			t.Fatalf("Render(nested SVG overflow %q): %v", overflow, err)
		}
		return img
	}

	defaultOverflow := render("")
	hiddenOverflow := render("hidden")
	if !bytes.Equal(defaultOverflow.Pix, hiddenOverflow.Pix) {
		t.Fatal("nested SVG default overflow does not match explicit overflow hidden inside clipPath")
	}
	visibleOverflow := render("visible")
	if bytes.Equal(defaultOverflow.Pix, visibleOverflow.Pix) {
		t.Fatal("nested SVG overflow visible did not expose geometry outside its viewport inside clipPath")
	}
}


// L2032: the nested SVG viewport clip and a child clip-path are intersected;
// neither clipping boundary may replace the other.
func TestClipPathNestedSVGViewportIntersectsChildClipPath(t *testing.T) {
	render := func(content string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
			<defs>
				<clipPath id="outer">
					` + content + `
				</clipPath>
				<clipPath id="bounds">
					<rect x="25" y="15" width="20" height="10"/>
				</clipPath>
			</defs>
			<rect width="100" height="60" fill="red" clip-path="url(#outer)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 100, Height: 60})
		if err != nil {
			t.Fatalf("Render(nested SVG and child clip-path %q): %v", content, err)
		}
		return img
	}

	nested := render(`<svg x="20" y="10" width="30" height="20" viewBox="-5 2 30 20" clip-path="url(#bounds)"><rect x="-15" y="2" width="40" height="20"/></svg>`)
	expectedIntersection := render(`<rect x="25" y="15" width="20" height="10"/>`)
	if !bytes.Equal(nested.Pix, expectedIntersection.Pix) {
		t.Fatal("nested SVG viewport and child clip-path did not produce their expected intersection")
	}

	disjoint := render(`<svg x="20" y="10" width="30" height="20" viewBox="-5 2 30 20"><rect x="-15" y="2" width="40" height="20" clip-path="url(#bounds)"/></svg>`)
	empty := render(`<rect x="55" y="15" width="10" height="10"/>`)
	if !bytes.Equal(disjoint.Pix, empty.Pix) {
		t.Fatal("non-overlapping nested SVG viewport and child clip-path unexpectedly produced visible pixels")
	}
}


// L2033: preserveAspectRatio changes the mapping of nested SVG content into
// its viewport, and that mapping remains observable when the SVG is used by
// a ClipPath resource.
func TestClipPathNestedSVGPreserveAspectRatioModes(t *testing.T) {
	render := func(preserve string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="50" viewBox="0 0 80 50">
			<defs>
				<clipPath id="clip">
					<svg x="10" y="5" width="40" height="30" viewBox="0 0 20 10" preserveAspectRatio="` + preserve + `">
						<rect x="-5" y="-5" width="30" height="20"/>
					</svg>
				</clipPath>
			</defs>
			<rect width="80" height="50" fill="red" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 80, Height: 50})
		if err != nil {
			t.Fatalf("Render(nested SVG preserveAspectRatio %q): %v", preserve, err)
		}
		return img
	}

	meet := render("xMidYMid meet")
	slice := render("xMidYMid slice")
	none := render("none")
	if bytes.Equal(meet.Pix, slice.Pix) {
		t.Fatal("nested SVG preserveAspectRatio meet and slice produced identical ClipPath rasters for overflowing content")
	}
	if bytes.Equal(meet.Pix, none.Pix) {
		t.Fatal("nested SVG preserveAspectRatio meet and none produced identical ClipPath rasters for a non-matching aspect ratio")
	}
	if bytes.Equal(slice.Pix, none.Pix) {
		t.Fatal("nested SVG preserveAspectRatio slice and none produced identical ClipPath rasters for a non-matching aspect ratio")
	}
}


// L2034: meet alignment controls where letterboxed nested SVG content lands.
func TestClipPathNestedSVGPreserveAspectRatioMeetAlignment(t *testing.T) {
	render := func(viewBox, preserve string, rectWidth, rectHeight string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="70" height="50" viewBox="0 0 70 50">
			<defs><clipPath id="clip">
				<svg x="10" y="5" width="40" height="30" viewBox="` + viewBox + `" preserveAspectRatio="` + preserve + `">
					<rect x="-5" y="7" width="` + rectWidth + `" height="` + rectHeight + `"/>
				</svg>
			</clipPath></defs>
			<rect width="70" height="50" fill="red" clip-path="url(#clip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 70, Height: 50})
		if err != nil {
			t.Fatalf("Render(viewBox=%q preserveAspectRatio=%q): %v", viewBox, preserve, err)
		}
		return img
	}

	t.Run("horizontal letterboxing", func(t *testing.T) {
		// A 10x20 viewBox in a 40x30 viewport scales to 15x30.
		// The three X alignments place that 15px-wide region at x=10, 22.5, and 35.
		cases := []struct {
			name string
			preserve string
			insideX int
			outsideX int
		}{
			{name: "xMin", preserve: "xMinYMid meet", insideX: 12, outsideX: 30},
			{name: "xMid", preserve: "xMidYMid meet", insideX: 30, outsideX: 12},
			{name: "xMax", preserve: "xMaxYMid meet", insideX: 47, outsideX: 30},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				img := render("-5 7 10 20", tc.preserve, "10", "20")
				if got := img.RGBAAt(tc.insideX, 20).A; got == 0 {
					t.Fatalf("expected painted pixel at (%d,20), got alpha 0", tc.insideX)
				}
				if got := img.RGBAAt(tc.outsideX, 20).A; got != 0 {
					t.Fatalf("expected letterbox pixel at (%d,20) to be transparent, got alpha %d", tc.outsideX, got)
				}
			})
		}
	})

	t.Run("vertical letterboxing", func(t *testing.T) {
		// A 20x10 viewBox in a 40x30 viewport scales to 40x20.
		// The three Y alignments place that 20px-high region at y=5, 10, and 15.
		cases := []struct {
			name string
			preserve string
			insideY int
			outsideY int
		}{
			{name: "yMin", preserve: "xMidYMin meet", insideY: 7, outsideY: 33},
			{name: "yMid", preserve: "xMidYMid meet", insideY: 20, outsideY: 7},
			{name: "yMax", preserve: "xMidYMax meet", insideY: 33, outsideY: 7},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				img := render("-5 7 20 10", tc.preserve, "20", "10")
				if got := img.RGBAAt(30, tc.insideY).A; got == 0 {
					t.Fatalf("expected painted pixel at (30,%d), got alpha 0", tc.insideY)
				}
				if got := img.RGBAAt(30, tc.outsideY).A; got != 0 {
					t.Fatalf("expected letterbox pixel at (30,%d) to be transparent, got alpha %d", tc.outsideY, got)
				}
			})
		}
	})
}
