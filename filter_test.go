package svg2image

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// Consolidated from filter_test.go
// Consolidated from filter_test.go
// Consolidated from filter_test.go
// Consolidated from filter_test.go
func TestSVGFilterOffsetMovesSourceGraphic(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs><filter id="f"><feOffset dx="3" dy="2"/></filter></defs>
		<rect x="1" y="1" width="3" height="3" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=12,12
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	if got:=img.RGBAAt(4,3);got.R<240||got.A<240{t.Fatalf("offset output pixel = %#v",got)}
	if got:=img.RGBAAt(1,1);got.A!=0{t.Fatalf("original source position should be transparent, got %#v",got)}
}

func TestSVGFilterGaussianBlurSoftensEdges(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
		<defs><filter id="f"><feGaussianBlur stdDeviation="1"/></filter></defs>
		<rect x="6" y="6" width="4" height="4" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=16,16
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	center:=img.RGBAAt(8,8);edge:=img.RGBAAt(5,8)
	if center.B<100||center.A==0{t.Fatalf("blur center = %#v",center)}
	if edge.A==0||edge.A>=center.A{t.Fatalf("blur edge alpha = %d, center alpha = %d; want a soft partial edge",edge.A,center.A)}
}

func TestSVGFilterPrimitivesChainInDocumentOrder(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
		<defs><filter id="f"><feOffset dx="2"/><feOffset dy="3"/></filter></defs>
		<rect x="1" y="1" width="2" height="2" fill="green" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=16,16
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	if got:=img.RGBAAt(3,4);got.G<100||got.A<240{t.Fatalf("chained filter output = %#v",got)}
	if got:=img.RGBAAt(3,1);got.A!=0{t.Fatalf("intermediate location should be transparent, got %#v",got)}
}

func TestSVGFilterRejectsUnsupportedPrimitives(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feTurbulence/></filter></defs>
		<rect width="8" height="8" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	if _,err:=Render(src,opts);!errors.Is(err,ErrUnsupportedElement){t.Fatalf("Render error = %v, want ErrUnsupportedElement",err)}
}

func TestSVGFilterRejectsUnsupportedPrimitiveForEmptyRegion(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: []*svgNode{{name: "feUnsupported", attrs: map[string]string{}}}}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "0", "height": "4"}}
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	err := applySVGFilter(dst, target, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), &temporarySurfaceBudget{}, "f")
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("filter error = %v, want ErrUnsupportedElement for empty target geometry", err)
	}
}

func TestSVGFilterValidatesNestedPrimitiveStructureForEmptyRegion(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "0", "height": "4"}}
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	cases := []struct {
		name string
		primitive *svgNode
	}{
		{name: "merge without nodes", primitive: &svgNode{name: "feMerge", attrs: map[string]string{}}},
		{name: "merge with unsupported child", primitive: &svgNode{name: "feMerge", attrs: map[string]string{}, children: []*svgNode{{name: "feMergeSomething", attrs: map[string]string{}}}}},
		{name: "merge node contains child element", primitive: &svgNode{name: "feMerge", attrs: map[string]string{}, children: []*svgNode{{name: "feMergeNode", attrs: map[string]string{"in": "SourceGraphic"}, children: []*svgNode{{name: "rect", attrs: map[string]string{}}}}}}},
		{name: "component transfer with unsupported child", primitive: &svgNode{name: "feComponentTransfer", attrs: map[string]string{}, children: []*svgNode{{name: "feFuncX", attrs: map[string]string{}}}}},
		{name: "offset primitive contains child element", primitive: &svgNode{name: "feOffset", attrs: map[string]string{}, children: []*svgNode{{name: "rect", attrs: map[string]string{}}}}},
		{name: "flood primitive contains child element", primitive: &svgNode{name: "feFlood", attrs: map[string]string{}, children: []*svgNode{{name: "g", attrs: map[string]string{}}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
			filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: []*svgNode{tc.primitive}}
			err := applySVGFilter(dst, target, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), &temporarySurfaceBudget{}, "f")
			if err == nil {
				t.Fatal("invalid nested primitive structure should be rejected for empty target geometry")
			}
		})
	}
}

func TestSVGFilterMergeNodeInputMustReferenceEarlierResultForEmptyRegion(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "0", "height": "4"}}
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	cases := []struct {
		name string
		primitives []*svgNode
	}{
		{name: "unknown input", primitives: []*svgNode{{name: "feMerge", attrs: map[string]string{}, children: []*svgNode{{name: "feMergeNode", attrs: map[string]string{"in": "missing"}}}}}},
		{name: "forward result reference", primitives: []*svgNode{{name: "feMerge", attrs: map[string]string{}, children: []*svgNode{{name: "feMergeNode", attrs: map[string]string{"in": "later"}}}}, {name: "feFlood", attrs: map[string]string{"result": "later"}}}},
		{name: "earlier result reference", primitives: []*svgNode{{name: "feFlood", attrs: map[string]string{"result": "earlier"}}, {name: "feMerge", attrs: map[string]string{}, children: []*svgNode{{name: "feMergeNode", attrs: map[string]string{"in": "earlier"}}}}}},
		{name: "source alpha reference", primitives: []*svgNode{{name: "feMerge", attrs: map[string]string{}, children: []*svgNode{{name: "feMergeNode", attrs: map[string]string{"in": "SourceAlpha"}}}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
			filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: tc.primitives}
			err := applySVGFilter(dst, target, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), &temporarySurfaceBudget{}, "f")
			if tc.name == "earlier result reference" || tc.name == "source alpha reference" {
				if err != nil { t.Fatalf("valid merge input rejected: %v", err) }
			} else if err == nil {
				t.Fatal("invalid merge input should be rejected for empty target geometry")
			}
		})
	}
}

func TestSVGFilterPrimitiveInputsMustReferenceEarlierResultsForEmptyRegion(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "0", "height": "4"}}
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	cases := []struct {
		name string
		primitives []*svgNode
		wantErr bool
	}{
		{name: "unknown primary input", primitives: []*svgNode{{name: "feOffset", attrs: map[string]string{"in": "missing"}}}, wantErr: true},
		{name: "unknown secondary input", primitives: []*svgNode{{name: "feBlend", attrs: map[string]string{"in2": "missing"}}}, wantErr: true},
		{name: "forward secondary input", primitives: []*svgNode{{name: "feBlend", attrs: map[string]string{"in2": "later"}}, {name: "feFlood", attrs: map[string]string{"result": "later"}}}, wantErr: true},
		{name: "earlier result input", primitives: []*svgNode{{name: "feFlood", attrs: map[string]string{"result": "earlier"}}, {name: "feOffset", attrs: map[string]string{"in": "earlier"}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
			filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: tc.primitives}
			err := applySVGFilter(dst, target, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), &temporarySurfaceBudget{}, "f")
			if tc.wantErr && err == nil { t.Fatal("invalid filter input should be rejected for empty target geometry") }
			if !tc.wantErr && err != nil { t.Fatalf("valid earlier result reference rejected: %v", err) }
		})
	}
}

func TestSVGFilterValidatesPrimitiveParametersForEmptyRegion(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "0", "height": "4"}}
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	cases := []struct {
		name string
		primitive *svgNode
	}{
		{name: "color matrix wrong value count", primitive: &svgNode{name: "feColorMatrix", attrs: map[string]string{"type": "matrix", "values": "1 0"}}},
		{name: "negative blur deviation", primitive: &svgNode{name: "feGaussianBlur", attrs: map[string]string{"stdDeviation": "-1"}}},
		{name: "displacement map missing second input", primitive: &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "0"}}},
		{name: "component transfer function contains child element", primitive: &svgNode{name: "feComponentTransfer", children: []*svgNode{{name: "feFuncR", attrs: map[string]string{"type": "identity"}, children: []*svgNode{{name: "rect"}}}}}},
		{name: "invalid turbulence type", primitive: &svgNode{name: "feTurbulence", attrs: map[string]string{"type": "noise"}}},
		{name: "invalid turbulence stitch mode", primitive: &svgNode{name: "feTurbulence", attrs: map[string]string{"stitchTiles": "repeat"}}},
		{name: "zero turbulence octaves", primitive: &svgNode{name: "feTurbulence", attrs: map[string]string{"numOctaves": "0"}}},
		{name: "missing convolution kernel", primitive: &svgNode{name: "feConvolveMatrix", attrs: map[string]string{}}},
		{name: "non-finite offset", primitive: &svgNode{name: "feOffset", attrs: map[string]string{"dx": "NaN"}}},
		{name: "offset exceeds viewport limit", primitive: &svgNode{name: "feOffset", attrs: map[string]string{"dy": "100"}}},
		{name: "invalid offset color interpolation", primitive: &svgNode{name: "feOffset", attrs: map[string]string{"color-interpolation-filters": "display-p3"}}},
		{name: "invalid flood color", primitive: &svgNode{name: "feFlood", attrs: map[string]string{"flood-color": "not-a-color"}}},
		{name: "non-finite flood opacity", primitive: &svgNode{name: "feFlood", attrs: map[string]string{"flood-opacity": "Inf"}}},
		{name: "unsupported blend mode", primitive: &svgNode{name: "feBlend", attrs: map[string]string{"in2": "SourceGraphic", "mode": "overlay"}}},
		{name: "missing blend input", primitive: &svgNode{name: "feBlend", attrs: map[string]string{"mode": "multiply"}}},
		{name: "unsupported composite operator", primitive: &svgNode{name: "feComposite", attrs: map[string]string{"in2": "SourceGraphic", "operator": "plus"}}},
		{name: "composite coefficient exceeds limit", primitive: &svgNode{name: "feComposite", attrs: map[string]string{"in2": "SourceGraphic", "operator": "arithmetic", "k1": "17"}}},
		{name: "unsupported morphology operator", primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"operator": "open"}}},
		{name: "morphology radius exceeds limit", primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"operator": "dilate", "radius": "33"}}},
		{name: "drop shadow offset exceeds limit", primitive: &svgNode{name: "feDropShadow", attrs: map[string]string{"dx": "100"}}},
		{name: "drop shadow flood opacity out of range", primitive: &svgNode{name: "feDropShadow", attrs: map[string]string{"flood-opacity": "2"}}},
		{name: "feImage missing source", primitive: &svgNode{name: "feImage", attrs: map[string]string{}}},
		{name: "feImage unresolved fragment", primitive: &svgNode{name: "feImage", attrs: map[string]string{"href": "#missing"}}},
		{name: "feImage external URL", primitive: &svgNode{name: "feImage", attrs: map[string]string{"href": "https://example.com/image.png"}}},
		{name: "feImage malformed data URI", primitive: &svgNode{name: "feImage", attrs: map[string]string{"href": "data:image/png;base64,not-base64!"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
			filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: []*svgNode{tc.primitive}}
			err := applySVGFilter(dst, target, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), &temporarySurfaceBudget{}, "f")
			if err == nil {
				t.Fatal("invalid primitive parameters should be rejected for empty target geometry")
			}
		})
	}
}


func TestSVGFilterRejectsCyclicFeImageReferencesForEmptyRegion(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "0", "height": "4"}}
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	cases := []struct {
		name string
		ids map[string]*svgNode
	}{
		{
			name: "self reference",
			ids: map[string]*svgNode{
				"f": {name: "filter", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#a"}}}},
				"a": {name: "g", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#a"}}}},
			},
		},
		{
			name: "indirect reference",
			ids: map[string]*svgNode{
				"f": {name: "filter", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#a"}}}},
				"a": {name: "g", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#b"}}}},
				"b": {name: "g", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#a"}}}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
			err := applySVGFilter(dst, target, parent, identity(), nil, nil, tc.ids, make(map[string]bool), make(map[string]bool), &temporarySurfaceBudget{}, "f")
			if err == nil || !strings.Contains(err.Error(), "cyclic SVG feImage reference") {
				t.Fatalf("filter error = %v, want cyclic feImage reference error", err)
			}
		})
	}
}


func TestSVGFilterIgnoresFeImageCyclesInDisplayNoneTargets(t *testing.T) {
	ids := map[string]*svgNode{
		"hidden": {
			name: "g",
			attrs: map[string]string{"display": "none"},
			children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#hidden"}}},
		},
	}
	filter := &svgNode{name: "filter", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#hidden"}}}}
	if err := validateFilterImageReferenceCycles(filter, ids); err != nil {
		t.Fatalf("hidden feImage cycle should not be traversed: %v", err)
	}
}

func TestSVGFilterIgnoresNonRenderedDefinitionSubtrees(t *testing.T) {
	ids := map[string]*svgNode{
		"target": {
			name: "g",
			children: []*svgNode{
				{name: "defs", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#missing"}}}},
				{name: "rect", attrs: map[string]string{"width": "1", "height": "1"}},
			},
		},
	}
	filter := &svgNode{name: "filter", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#target"}}}}
	if err := validateFilterImageReferenceCycles(filter, ids); err != nil {
		t.Fatalf("non-rendered definition subtree should be ignored: %v", err)
	}
}

func TestSVGFilterDetectsFeImageCyclesThroughUseReferences(t *testing.T) {
	ids := map[string]*svgNode{
		"a": {name: "g", children: []*svgNode{{name: "use", attrs: map[string]string{"href": "#b"}}}},
		"b": {name: "g", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#a"}}}},
	}
	filter := &svgNode{name: "filter", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#a"}}}}
	if err := validateFilterImageReferenceCycles(filter, ids); err == nil || !strings.Contains(err.Error(), "cyclic SVG feImage reference") {
		t.Fatalf("reference validation error = %v, want cyclic feImage reference", err)
	}
}

func TestSVGFilterRejectsFeImageCycleClosedByUseReference(t *testing.T) {
	ids := map[string]*svgNode{
		"a": {name: "g", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#b"}}}},
		"b": {name: "g", children: []*svgNode{{name: "use", attrs: map[string]string{"href": "#a"}}}},
	}
	filter := &svgNode{name: "filter", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#a"}}}}
	if err := validateFilterImageReferenceCycles(filter, ids); err == nil || !strings.Contains(err.Error(), "cyclic SVG feImage reference") {
		t.Fatalf("reference validation error = %v, want cyclic feImage reference", err)
	}
}

func TestSVGFilterAllowsUseOnlyReferenceCycles(t *testing.T) {
	ids := map[string]*svgNode{
		"a": {name: "g", children: []*svgNode{{name: "use", attrs: map[string]string{"href": "#b"}}}},
		"b": {name: "g", children: []*svgNode{{name: "use", attrs: map[string]string{"href": "#a"}}}},
	}
	filter := &svgNode{name: "filter", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#a"}}}}
	if err := validateFilterImageReferenceCycles(filter, ids); err != nil {
		t.Fatalf("use-only cycle should terminate without a feImage cycle error: %v", err)
	}
}

func TestSVGFilterReferenceValidationSupportsXLinkHref(t *testing.T) {
	ids := map[string]*svgNode{
		"source": {
			name: "g",
			children: []*svgNode{{name: "use", attrs: map[string]string{"xlink:href": "#shape"}}},
		},
		"shape": {name: "rect", attrs: map[string]string{"width": "1", "height": "1"}},
	}
	filter := &svgNode{name: "filter", children: []*svgNode{{name: "feImage", attrs: map[string]string{"xlink:href": "#source"}}}}
	if err := validateFilterImageReferenceCycles(filter, ids); err != nil {
		t.Fatalf("xlink:href reference validation error = %v, want success", err)
	}
}

func TestSVGFilterUseReferenceDepthAtLimitIsAllowed(t *testing.T) {
	ids := make(map[string]*svgNode, maxSVGReferenceDepth)
	for i := 0; i < maxSVGReferenceDepth; i++ {
		id := fmt.Sprintf("u%d", i)
		if i == maxSVGReferenceDepth-1 {
			ids[id] = &svgNode{name: "rect", attrs: map[string]string{"width": "1", "height": "1"}}
			continue
		}
		ids[id] = &svgNode{name: "g", children: []*svgNode{{name: "use", attrs: map[string]string{"href": fmt.Sprintf("#u%d", i+1)}}}}
	}
	filter := &svgNode{name: "filter", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#u0"}}}}
	if err := validateFilterImageReferenceCycles(filter, ids); err != nil {
		t.Fatalf("reference validation error = %v, want success at the configured depth limit", err)
	}
}

func TestSVGFilterUseReferenceDepthIsBounded(t *testing.T) {
	ids := make(map[string]*svgNode, maxSVGReferenceDepth+1)
	for i := 0; i <= maxSVGReferenceDepth; i++ {
		id := fmt.Sprintf("u%d", i)
		if i == maxSVGReferenceDepth {
			ids[id] = &svgNode{name: "rect", attrs: map[string]string{"width": "1", "height": "1"}}
			continue
		}
		ids[id] = &svgNode{name: "g", children: []*svgNode{{name: "use", attrs: map[string]string{"href": fmt.Sprintf("#u%d", i+1)}}}}
	}
	filter := &svgNode{name: "filter", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#u0"}}}}
	if err := validateFilterImageReferenceCycles(filter, ids); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("reference validation error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestSVGFilterCombinedUseAndFeImageReferenceDepthAtLimitIsAllowed(t *testing.T) {
	useDepth := maxSVGReferenceDepth / 2
	feDepth := maxSVGReferenceDepth - useDepth - 2
	ids := make(map[string]*svgNode, maxSVGReferenceDepth+1)

	for i := 0; i < useDepth; i++ {
		ids[fmt.Sprintf("u%d", i)] = &svgNode{
			name: "g",
			children: []*svgNode{{name: "use", attrs: map[string]string{"href": fmt.Sprintf("#u%d", i+1)}}},
		}
	}
	ids[fmt.Sprintf("u%d", useDepth)] = &svgNode{
		name: "g",
		children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#f0"}}},
	}
	for i := 0; i < feDepth; i++ {
		ids[fmt.Sprintf("f%d", i)] = &svgNode{
			name: "g",
			children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": fmt.Sprintf("#f%d", i+1)}}},
		}
	}
	ids[fmt.Sprintf("f%d", feDepth)] = &svgNode{
		name: "rect",
		attrs: map[string]string{"width": "1", "height": "1"},
	}

	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feImage", attrs: map[string]string{"href": "#u0"}},
	}}
	if err := validateFilterImageReferenceCycles(filter, ids); err != nil {
		t.Fatalf("reference validation at combined depth limit returned error: %v", err)
	}
}

func TestSVGFilterCombinedUseAndFeImageReferenceDepthIsBounded(t *testing.T) {
	ids := make(map[string]*svgNode, maxSVGReferenceDepth+2)
	useDepth := maxSVGReferenceDepth / 2
	for i := 0; i < useDepth; i++ {
		ids[fmt.Sprintf("u%d", i)] = &svgNode{name: "g", children: []*svgNode{{name: "use", attrs: map[string]string{"href": fmt.Sprintf("#u%d", i+1)}}}}
	}
	ids[fmt.Sprintf("u%d", useDepth)] = &svgNode{name: "g", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#f0"}}}}
	feDepth := maxSVGReferenceDepth - useDepth
	for i := 0; i < feDepth; i++ {
		ids[fmt.Sprintf("f%d", i)] = &svgNode{name: "g", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": fmt.Sprintf("#f%d", i+1)}}}}
	}
	ids[fmt.Sprintf("f%d", feDepth)] = &svgNode{name: "rect", attrs: map[string]string{"width": "1", "height": "1"}}
	filter := &svgNode{name: "filter", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#u0"}}}}
	if err := validateFilterImageReferenceCycles(filter, ids); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("reference validation error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestSVGFilterImageReferenceDepthIsBounded(t *testing.T) {
	ids := make(map[string]*svgNode, maxSVGReferenceDepth+1)
	for i := 0; i <= maxSVGReferenceDepth; i++ {
		id := strconv.Itoa(i)
		if i == maxSVGReferenceDepth {
			ids[id] = &svgNode{name: "rect", attrs: map[string]string{"width": "1", "height": "1"}}
			continue
		}
		next := strconv.Itoa(i + 1)
		ids[id] = &svgNode{name: "g", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#" + next}}}}
	}
	filter := &svgNode{name: "filter", children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#0"}}}}
	if err := validateFilterImageReferenceCycles(filter, ids); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("reference validation error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestSVGFilterRejectsInvalidBlurDeviation(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feGaussianBlur stdDeviation="-1"/></filter></defs>
		<rect width="8" height="8" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	if _,err:=Render(src,opts);err==nil{t.Fatal("negative blur deviation should be rejected")}
}

func TestSVGFilterRejectsUnboundedBlurDeviation(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feGaussianBlur stdDeviation="65"/></filter></defs>
		<rect width="8" height="8" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	if _,err:=Render(src,opts);err==nil{t.Fatal("blur deviation above the configured bound should be rejected")}
}

func TestSVGFilterFloodCreatesConfiguredColorAndOpacity(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feFlood flood-color="#00ff00" flood-opacity="0.5"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4)
	if got.G<240||got.A<120||got.A>136{t.Fatalf("flood result = %#v, want green with about 50%% alpha",got)}
}

func TestSVGFilterFloodDefaultsToBlack(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feFlood/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4)
	if got.R>5||got.G>5||got.B>5||got.A<240{t.Fatalf("default flood result = %#v, want opaque black",got)}
}

func TestFilterPrimitiveInputValuesFollowConsumedSlots(t *testing.T) {
	cases := []struct {
		name string
		primitive *svgNode
		want []string
	}{
		{name: "flood ignores input attributes", primitive: &svgNode{name: "feFlood", attrs: map[string]string{"in": "BackgroundAlpha", "in2": "SourceGraphic"}}},
		{name: "image ignores input attributes", primitive: &svgNode{name: "feImage", attrs: map[string]string{"in": "BackgroundImage"}}},
		{name: "turbulence ignores input attributes", primitive: &svgNode{name: "feTurbulence", attrs: map[string]string{"in": "SourceGraphic"}}},
		{name: "single input primitive", primitive: &svgNode{name: "feGaussianBlur", attrs: map[string]string{"in": "BackgroundImage", "in2": "BackgroundAlpha"}}, want: []string{"BackgroundImage"}},
		{name: "two input primitive", primitive: &svgNode{name: "feComposite", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundAlpha"}}, want: []string{"SourceGraphic", "BackgroundAlpha"}},
		{name: "displacement map consumes both inputs", primitive: &svgNode{name: "feDisplacementMap", attrs: map[string]string{"in": "BackgroundImage", "in2": "BackgroundAlpha"}}, want: []string{"BackgroundImage", "BackgroundAlpha"}},
		{name: "merge node inputs only", primitive: &svgNode{name: "feMerge", attrs: map[string]string{"in": "BackgroundImage"}, children: []*svgNode{{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}}, {name: "feMergeNode", attrs: map[string]string{"in": "SourceGraphic"}}}}, want: []string{"BackgroundAlpha", "SourceGraphic"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := filterPrimitiveInputValues(tc.primitive); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("filterPrimitiveInputValues() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestFilterNeedsSourceGraphicUsesOnlyConsumedInputSlots(t *testing.T) {
	cases := []struct {
		name string
		filter *svgNode
		want bool
	}{
		{name: "flood ignores stray source graphic", filter: &svgNode{name: "filter", children: []*svgNode{{name: "feFlood", attrs: map[string]string{"in": "SourceGraphic"}}}}},
		{name: "merge later omitted node defaults to source graphic", filter: &svgNode{name: "filter", children: []*svgNode{{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			{name: "feMergeNode"},
		}}}}, want: true},
		{name: "merge explicit backdrop nodes do not need source graphic", filter: &svgNode{name: "filter", children: []*svgNode{{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
		}}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := filterNeedsSourceGraphic(tc.filter); got != tc.want {
				t.Fatalf("filterNeedsSourceGraphic() = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestSVGFilterInputIndependentPrimitiveDoesNotMaterializeBackgroundAlpha(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"in": "BackgroundAlpha", "flood-color": "lime"}},
	}}
	node := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
	backdrop := image.NewRGBA(dst.Bounds())
	budget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels - 4,
		background: &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop},
	}
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	if err := applySVGFilter(dst, node, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("input-independent feFlood should not allocate BackgroundAlpha: %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-4; got != want {
		t.Fatalf("temporary pixel budget after filter = %d, want %d", got, want)
	}
	if got := dst.RGBAAt(0, 0); got.G < 240 || got.A < 240 {
		t.Fatalf("feFlood output = %#v, want opaque lime", got)
	}
}

func TestSVGFilterGaussianScratchSurfaceUsesTemporaryBudget(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,2,2))
	filter:=&svgNode{name:"filter",attrs:map[string]string{"id":"f"},children:[]*svgNode{{name:"feGaussianBlur",attrs:map[string]string{"stdDeviation":"1"}}}}
	node:=&svgNode{name:"rect",attrs:map[string]string{"width":"2","height":"2","fill":"red"}}
	ids:=map[string]*svgNode{"f":filter}
	budget:=&temporarySurfaceBudget{usedPixels:maxTemporarySurfacePixels-8}
	parent:=svgStyle{fill:color.Black,currentColor:color.Black,visibility:"visible",strokeWidth:1,opacity:1,fillOpacity:1,strokeOpacity:1,lineCap:"butt",lineJoin:"miter",miterLimit:4}
	err:=applySVGFilter(dst,node,parent,identity(),nil,nil,ids,make(map[string]bool),make(map[string]bool),budget,"f")
	if !errors.Is(err,ErrTemporaryPixelLimit){t.Fatalf("filter error = %v, want ErrTemporaryPixelLimit",err)}
	if budget.usedPixels!=maxTemporarySurfacePixels-8{t.Fatalf("temporary budget after failed filter = %d, want restored reservation",budget.usedPixels)}
}

func TestSVGFilterBlendUsesNamedIntermediateResult(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feFlood flood-color="lime" result="paint"/><feBlend in="SourceGraphic" in2="paint" mode="multiply"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4)
	if got.R>8||got.G>8||got.B>8||got.A<240{t.Fatalf("multiply blend = %#v, want opaque black",got)}
}

func TestSVGFilterCompositeInUsesNamedIntermediateResult(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feFlood flood-color="white" flood-opacity="0.5" result="mask"/><feComposite in="SourceGraphic" in2="mask" operator="in"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4)
	if got.R<120||got.R>136||got.G!=0||got.B!=0||got.A<120||got.A>136{t.Fatalf("composite in result = %#v, want premultiplied half-alpha red",got)}
}

func TestSVGFilterRejectsUnknownNamedInput(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feOffset in="missing" dx="1"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	if _,err:=Render(src,opts);err==nil{t.Fatal("unresolved filter input should be rejected")}
}

func TestSVGFilterReferenceCycleTerminates(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><rect width="2" height="2" fill="red" filter="url(#f)"/></filter></defs>
		<rect width="8" height="8" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	if _,err:=Render(src,opts);err==nil{t.Fatal("cyclic filter reference should be rejected")}
}

func TestSVGFilterRejectsMixedUseAndFeImageCycleDuringRender(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<g id="a"><use href="#b"/></g>
			<g id="b"><feImage href="#a"/></g>
			<filter id="f"><feImage href="#a"/></filter>
		</defs>
		<rect width="8" height="8" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	if _, err := Render(src, opts); err == nil {
		t.Fatal("mixed use and feImage reference cycle should be rejected")
	}
}

func TestSVGFilterRejectsOverDepthMixedReferencesDuringRender(t *testing.T) {
	useDepth := maxSVGReferenceDepth / 2
	feDepth := maxSVGReferenceDepth - useDepth + 1

	var src strings.Builder
	src.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><defs>`)
	for i := 0; i < useDepth; i++ {
		fmt.Fprintf(&src, `<g id="u%d"><use href="#u%d"/></g>`, i, i+1)
	}
	fmt.Fprintf(&src, `<g id="u%d"><feImage href="#f0"/></g>`, useDepth)
	for i := 0; i < feDepth; i++ {
		fmt.Fprintf(&src, `<g id="f%d"><feImage href="#f%d"/></g>`, i, i+1)
	}
	fmt.Fprintf(&src, `<g id="f%d"><rect width="1" height="1"/></g>`, feDepth)
	src.WriteString(`<filter id="f"><feImage href="#u0"/></filter></defs>`)
	src.WriteString(`<rect width="4" height="4" fill="blue" filter="url(#f)"/></svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	if _, err := Render([]byte(src.String()), opts); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestSVGFilterNamedResultsSurviveLaterPrimitivesAndImplicitInput(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs><filter id="f">
			<feFlood flood-color="red" result="redLayer"/>
			<feFlood flood-color="blue" result="blueLayer"/>
			<feBlend in="redLayer" in2="blueLayer" mode="screen"/>
			<feOffset dx="2"/>
		</filter></defs>
		<rect x="2" y="2" width="4" height="3" fill="white" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	got := img.RGBAAt(5, 3)
	if got.R < 240 || got.G > 8 || got.B < 240 || got.A < 240 {
		t.Fatalf("named-result blend followed by implicit-input offset = %#v, want opaque magenta", got)
	}
	if got := img.RGBAAt(3, 3); got.A != 0 {
		t.Fatalf("pre-offset location = %#v, want transparent", got)
	}
}

func TestSVGFilterMergeComposesNamedResultsInOrder(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f">
			<feFlood flood-color="red" result="redLayer"/>
			<feFlood flood-color="blue" flood-opacity="0.5" result="blueLayer"/>
			<feMerge><feMergeNode in="redLayer"/><feMergeNode in="blueLayer"/></feMerge>
		</filter></defs>
		<rect width="8" height="8" fill="white" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4)
	if got.R<115||got.R>140||got.B<115||got.B>140||got.A<240{t.Fatalf("merge result = %#v, want opaque red/blue mix",got)}
}

func TestSVGFilterSourceAlphaCanBeUsedAsPrimitiveInput(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feComposite in="SourceGraphic" in2="SourceAlpha" operator="in"/></filter></defs>
		<rect width="8" height="8" fill="red" opacity="0.5" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4)
	if got.R<55||got.R>75||got.G!=0||got.B!=0||got.A<55||got.A>75{t.Fatalf("SourceAlpha composite = %#v, want premultiplied quarter-alpha red",got)}
}

func TestSVGFilterReleasesSourceWhenPrimitiveInputFails(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,2,2))
	filter:=&svgNode{name:"filter",attrs:map[string]string{"id":"f"},children:[]*svgNode{{name:"feOffset",attrs:map[string]string{"in":"missing","dx":"1"}}}}
	node:=&svgNode{name:"rect",attrs:map[string]string{"width":"2","height":"2","fill":"red"}}
	budget:=&temporarySurfaceBudget{}
	parent:=svgStyle{fill:color.Black,currentColor:color.Black,visibility:"visible",strokeWidth:1,opacity:1,fillOpacity:1,strokeOpacity:1,lineCap:"butt",lineJoin:"miter",miterLimit:4}
	err:=applySVGFilter(dst,node,parent,identity(),nil,nil,map[string]*svgNode{"f":filter},make(map[string]bool),make(map[string]bool),budget,"f")
	if err==nil{t.Fatal("unresolved input should fail")}
	if budget.usedPixels!=0{t.Fatalf("temporary budget leaked %d pixels after filter error",budget.usedPixels)}
}

func TestSVGFilterRegionClipsObjectBoundingBoxOutput(t *testing.T) {
 src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs><filter id="f" x="0" y="0" width="0.5" height="1"><feOffset dx="0"/></filter></defs><rect x="2" y="1" width="6" height="4" fill="red" filter="url(#f)"/></svg>`)
 opts:=DefaultOptions();opts.Width,opts.Height=12,8;img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
 if got:=img.RGBAAt(4,2);got.A<240{t.Fatalf("inside objectBoundingBox filter region = %#v",got)}
 if got:=img.RGBAAt(6,2);got.A!=0{t.Fatalf("outside objectBoundingBox filter region should be transparent, got %#v",got)}
}

func TestSVGFilterRegionClipsUserSpaceOutput(t *testing.T) {
 src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8"><defs><filter id="f" filterUnits="userSpaceOnUse" x="2" y="1" width="4" height="4"><feOffset dx="0"/></filter></defs><rect x="2" y="1" width="8" height="4" fill="blue" filter="url(#f)"/></svg>`)
 opts:=DefaultOptions();opts.Width,opts.Height=12,8;img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
 if got:=img.RGBAAt(4,2);got.B<240||got.A<240{t.Fatalf("inside userSpaceOnUse filter region = %#v",got)}
 if got:=img.RGBAAt(7,2);got.A!=0{t.Fatalf("outside userSpaceOnUse filter region should be transparent, got %#v",got)}
}


func TestSVGFilterPrimitiveRegionClipsObjectBoundingBoxOutput(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs><filter id="f" primitiveUnits="objectBoundingBox"><feFlood flood-color="red" x="0" y="0" width="50%" height="100%"/></filter></defs>
		<rect x="2" y="1" width="6" height="4" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions(); opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts); if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(3, 2); got.R < 240 || got.A < 240 { t.Fatalf("inside objectBoundingBox primitive region = %#v", got) }
	if got := img.RGBAAt(6, 2); got.A != 0 { t.Fatalf("outside objectBoundingBox primitive region should be transparent, got %#v", got) }
}

func TestSVGFilterPrimitiveRegionClipsUserSpaceOutput(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs><filter id="f" primitiveUnits="userSpaceOnUse"><feFlood flood-color="lime" x="2" y="1" width="4" height="4"/></filter></defs>
		<rect x="2" y="1" width="8" height="4" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions(); opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts); if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(4, 2); got.G < 240 || got.A < 240 { t.Fatalf("inside user-space primitive region = %#v", got) }
	if got := img.RGBAAt(7, 2); got.A != 0 { t.Fatalf("outside user-space primitive region should be transparent, got %#v", got) }
}

func TestSVGFilterRegionValidatesAttributesForEmptyGeometry(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{}}
	for _, tc := range []struct {
		name string
		attrs map[string]string
	}{
		{name: "unsupported filter units", attrs: map[string]string{"filterUnits": "screenPixels"}},
		{name: "invalid width", attrs: map[string]string{"width": "invalid"}},
		{name: "empty percentage", attrs: map[string]string{"height": "%"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			filter := &svgNode{name: "filter", attrs: tc.attrs}
			_, err := svgFilterRegion(image.Rect(0, 0, 8, 8), target, filter, identity(), nil, 8, 8, 0, 0)
			if err == nil {
				t.Fatal("invalid filter region attributes should be rejected for empty target geometry")
			}
		})
	}
}

func TestSVGFilterPrimitiveRegionRejectsInvalidNumbersForEmptyRegion(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{}}
	filter := &svgNode{name: "filter", attrs: map[string]string{}}
	for _, value := range []string{"invalid", "%", "NaN"} {
		t.Run(value, func(t *testing.T) {
			primitive := &svgNode{name: "feFlood", attrs: map[string]string{"width": value}}
			_, err := svgFilterPrimitiveRegion(image.Rect(0, 0, 8, 8), image.Rectangle{}, target, filter, primitive, identity(), nil)
			if err == nil {
				t.Fatalf("invalid primitive width %q should be rejected for an empty filter region", value)
			}
		})
	}
}

func TestSVGFilterPrimitiveRegionRejectsUnsupportedUnitsForEmptyRegion(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{}}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "screenPixels"}}
	primitive := &svgNode{name: "feFlood", attrs: map[string]string{}}
	_, err := svgFilterPrimitiveRegion(image.Rect(0, 0, 8, 8), image.Rectangle{}, target, filter, primitive, identity(), nil)
	if err == nil {
		t.Fatal("unsupported primitiveUnits should be rejected for an empty filter region")
	}
}

func TestSVGFilterPrimitiveRegionRejectsUnsupportedUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" primitiveUnits="screenPixels"><feFlood x="0" width="1"/></filter></defs>
		<rect width="8" height="8" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
	if _, err := Render(src, opts); err == nil { t.Fatal("unsupported primitiveUnits should be rejected") }
}


func TestApplyColorMatrixFullHueRotationIsIdentity(t *testing.T) {
	bounds := image.Rect(-2, 4, 3, 5)
	src := image.NewRGBA(bounds)
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		i := src.PixOffset(x, bounds.Min.Y)
		alpha := uint8(80 + (x-bounds.Min.X)*40)
		src.Pix[i] = alpha / 2
		src.Pix[i+1] = alpha / 3
		src.Pix[i+2] = alpha / 4
		src.Pix[i+3] = alpha
	}
	for _, degrees := range []float64{360, -360, 720} {
		dst := image.NewRGBA(bounds)
		applyColorMatrix(dst, src, "hueRotate", []float64{degrees})
		if !bytes.Equal(dst.Pix, src.Pix) {
			t.Fatalf("hue rotation %v degrees changed pixels: got %v, want %v", degrees, dst.Pix, src.Pix)
		}
	}
}

func TestApplyColorMatrixPreservesPremultipliedAlpha(t *testing.T) {
	bounds := image.Rect(2, -3, 7, -2)
	src := image.NewRGBA(bounds)
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		i := src.PixOffset(x, bounds.Min.Y)
		alpha := uint8((x - bounds.Min.X) * 53)
		src.Pix[i] = alpha * 3 / 4
		src.Pix[i+1] = alpha / 2
		src.Pix[i+2] = alpha / 4
		src.Pix[i+3] = alpha
	}
	tests := []struct {
		name string
		mode string
		values []float64
	}{
		{name: "matrix", mode: "matrix", values: []float64{
			2, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 1, 0,
		}},
		{name: "saturate", mode: "saturate", values: []float64{0}},
		{name: "hueRotate", mode: "hueRotate", values: []float64{137}},
		{name: "luminanceToAlpha", mode: "luminanceToAlpha"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(bounds)
			applyColorMatrix(dst, src, tt.mode, tt.values)
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				pixel := dst.RGBAAt(x, bounds.Min.Y)
				if pixel.R > pixel.A || pixel.G > pixel.A || pixel.B > pixel.A {
					t.Fatalf("%s produced non-premultiplied pixel at x=%d: %#v", tt.mode, x, pixel)
				}
			}
		})
	}
}

func TestSVGFilterColorMatrixSaturateRemovesColor(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feColorMatrix type="saturate" values="0"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts); if err != nil { t.Fatal(err) }
	got := img.RGBAAt(4, 4)
	if got.A < 240 || got.R < 45 || got.R > 65 || got.G < 45 || got.G > 65 || got.B < 45 || got.B > 65 {
		t.Fatalf("saturate(0) result = %#v, want opaque neutral gray", got)
	}
}

func TestSVGFilterColorMatrixLuminanceToAlpha(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feColorMatrix type="luminanceToAlpha"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts); if err != nil { t.Fatal(err) }
	got := img.RGBAAt(4, 4)
	if got.A < 48 || got.A > 62 || got.R != 0 || got.G != 0 || got.B != 0 {
		t.Fatalf("luminanceToAlpha result = %#v, want transparent black with red luminance alpha", got)
	}
}

func TestSVGFilterColorMatrixCustomMatrix(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feColorMatrix values="0 0 0 0 0  0 0 0 0 1  0 0 0 0 0  0 0 0 1 0"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts); if err != nil { t.Fatal(err) }
	got := img.RGBAAt(4, 4)
	if got.G < 240 || got.R > 5 || got.B > 5 || got.A < 240 {
		t.Fatalf("custom matrix result = %#v, want opaque green", got)
	}
}

func TestSVGFilterColorMatrixRejectsInvalidParameters(t *testing.T) {
	for _, tc := range []struct{ kind, values string }{
		{"matrix", "1 0 0"},
		{"saturate", "0.5 0.5"},
		{"unknown", "1"},
		{"luminanceToAlpha", "1"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feColorMatrix type="` + tc.kind + `" values="` + tc.values + `"/></filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`)
			opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
			if _, err := Render(src, opts); err == nil { t.Fatal("invalid color matrix parameters should be rejected") }
		})
	}
}


func TestComponentTransferTableAndDiscreteBoundaries(t *testing.T) {
	tests := []struct {
		name string
		fn componentTransferFunction
		input float64
		want float64
	}{
		{name: "table start", fn: componentTransferFunction{kind: "table", values: []float64{0.2, 0.6, 1}}, input: 0, want: 0.2},
		{name: "table midpoint interpolation", fn: componentTransferFunction{kind: "table", values: []float64{0, 0.5, 1}}, input: 0.25, want: 0.25},
		{name: "table end", fn: componentTransferFunction{kind: "table", values: []float64{0, 0.5, 1}}, input: 1, want: 1},
		{name: "single table value", fn: componentTransferFunction{kind: "table", values: []float64{0.75}}, input: 0.4, want: 0.75},
		{name: "discrete first bin", fn: componentTransferFunction{kind: "discrete", values: []float64{0.1, 0.5, 0.9}}, input: 0, want: 0.1},
		{name: "discrete bin boundary", fn: componentTransferFunction{kind: "discrete", values: []float64{0.1, 0.5, 0.9}}, input: 1.0 / 3, want: 0.5},
		{name: "discrete final endpoint", fn: componentTransferFunction{kind: "discrete", values: []float64{0.1, 0.5, 0.9}}, input: 1, want: 0.9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.fn.apply(tt.input); math.Abs(got-tt.want) > 1e-12 {
				t.Fatalf("apply(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestSVGFilterComponentTransferLinearAndGamma(t *testing.T) {
	for _, tc := range []struct{name, primitive, want string}{
		{"linear", `<feFuncR type="linear" slope="0" intercept="0.25"/>`, "64"},
		{"gamma", `<feFuncR type="gamma" amplitude="0.5" exponent="1" offset="0"/>`, "128"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feComponentTransfer>`+tc.primitive+`</feComponentTransfer></filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`)
			opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
			img, err := Render(src, opts); if err != nil { t.Fatal(err) }
			got := img.RGBAAt(4,4)
			if got.R < 60 || got.R > 132 || got.A < 240 { t.Fatalf("component transfer result = %#v", got) }
		})
	}
}

func TestSVGFilterComponentTransferTableAndDiscrete(t *testing.T) {
	for _, tc := range []struct{name, kind, values string; min, max uint8}{
		{"table", "table", "0 0.5 1", 120, 136},
		{"discrete", "discrete", "0 0.5 1", 120, 136},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feComponentTransfer><feFuncR type="`+tc.kind+`" tableValues="`+tc.values+`"/></feComponentTransfer></filter></defs><rect width="8" height="8" fill="#808080" filter="url(#f)"/></svg>`)
			opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
			img, err := Render(src, opts); if err != nil { t.Fatal(err) }
			got := img.RGBAAt(4,4)
			if got.R < tc.min || got.R > tc.max || got.A < 240 { t.Fatalf("component transfer result = %#v", got) }
		})
	}
}

func TestSVGFilterComponentTransferAlphaChannel(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feComponentTransfer><feFuncA type="linear" slope="0.5" intercept="0"/></feComponentTransfer></filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`)
	opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts); if err != nil { t.Fatal(err) }
	got := img.RGBAAt(4,4)
	if got.R < 240 || got.A < 120 || got.A > 136 { t.Fatalf("alpha component transfer = %#v", got) }
}

func TestSVGFilterComponentTransferRejectsInvalidFunctions(t *testing.T) {
	for _, primitive := range []string{
		`<feFuncR type="table"/>`,
		`<feFuncG type="discrete" tableValues=""/>`,
		`<feFuncB type="gamma" exponent="-1"/>`,
		`<feFuncA type="unknown"/>`,
		`<feFuncR type="linear" slope="NaN"/>`,
		`<feFuncR type="linear"/><feFuncR type="linear"/>`,
		`<feUnknown/>`,
	} {
		t.Run(primitive, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feComponentTransfer>`+primitive+`</feComponentTransfer></filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`)
			opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
			if _, err := Render(src, opts); err == nil { t.Fatal("invalid component transfer function should fail") }
		})
	}
}


func TestSVGFilterMorphologyDilatesAlphaAndColor(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><defs><filter id="f"><feMorphology operator="dilate" radius="1"/></filter></defs><rect x="4" y="4" width="2" height="2" fill="red" filter="url(#f)"/></svg>`)
	opts := DefaultOptions(); opts.Width, opts.Height = 10, 10
	img, err := Render(src, opts); if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(3,4); got.A < 200 || got.R < 200 { t.Fatalf("dilated neighbor = %#v, want expanded red", got) }
}

func TestSVGFilterMorphologyErodesEdges(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><defs><filter id="f"><feMorphology operator="erode" radius="1"/></filter></defs><rect x="2" y="2" width="6" height="6" fill="blue" filter="url(#f)"/></svg>`)
	opts := DefaultOptions(); opts.Width, opts.Height = 10, 10
	img, err := Render(src, opts); if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2,4); got.A != 0 { t.Fatalf("eroded boundary = %#v, want transparent", got) }
	if got := img.RGBAAt(4,4); got.A < 240 || got.B < 240 { t.Fatalf("eroded interior = %#v, want opaque blue", got) }
}

func TestSVGFilterMorphologyRejectsInvalidParameters(t *testing.T) {
	for _, primitive := range []string{
		`<feMorphology operator="unknown" radius="1"/>`,
		`<feMorphology operator="erode" radius="-1"/>`,
		`<feMorphology operator="dilate" radius="33"/>`,
		`<feMorphology operator="erode" radius="1 2 3"/>`,
	} {
		t.Run(primitive, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f">`+primitive+`</filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`)
			opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
			if _, err := Render(src, opts); err == nil { t.Fatal("invalid morphology parameters should fail") }
		})
	}
}


func TestSVGFilterConvolveMatrixIdentityAndAverage(t *testing.T) {
	for _,tc:=range []struct{name,kernel,order string;want uint8}{
		{"identity","0 0 0 0 1 0 0 0 0","3 3",255},
		{"average","1 1 1 1 1 1 1 1 1","3 3",255},
	} {
		t.Run(tc.name,func(t *testing.T){
			src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><defs><filter id="f"><feConvolveMatrix order="`+tc.order+`" kernelMatrix="`+tc.kernel+`"/></filter></defs><rect width="10" height="10" fill="red" filter="url(#f)"/></svg>`)
			opts:=DefaultOptions();opts.Width,opts.Height=10,10
			img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
			got:=img.RGBAAt(5,5);if got.R<tc.want-3||got.A<250{t.Fatalf("convolution result = %#v",got)}
		})
	}
}

func TestSVGFilterConvolveMatrixEdgeModeNone(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><defs><filter id="f"><feConvolveMatrix order="3" kernelMatrix="1 1 1 1 1 1 1 1 1" divisor="9" edgeMode="none"/></filter></defs><rect width="10" height="10" fill="blue" filter="url(#f)"/></svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=10,10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	if got:=img.RGBAAt(0,5);got.A>=200{t.Fatalf("edgeMode none boundary = %#v, want reduced alpha",got)}
	if got:=img.RGBAAt(5,5);got.A<250||got.B<250{t.Fatalf("edgeMode none interior = %#v",got)}
}

func TestConvolveMatrixEdgeModesAtNonZeroBounds(t *testing.T) {
	bounds := image.Rect(-3, 4, 0, 5)
	src := image.NewRGBA(bounds)
	for x, value := range []uint8{10, 20, 30} {
		src.SetRGBA(bounds.Min.X+x, bounds.Min.Y, color.RGBA{R: value, G: value, B: value, A: 255})
	}
	tests := []struct {
		mode string
		want uint8
	}{
		{mode: "duplicate", want: 30},
		{mode: "wrap", want: 20},
		{mode: "none", want: 0},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			dst := image.NewRGBA(bounds)
			// The final kernel tap samples two pixels to the right of the
			// output pixel, crossing the right edge at x == bounds.Max.X-1.
			convolveMatrixRGBA(dst, src, []float64{0, 0, 1}, 3, 1, 1, 0, 0, 0, tc.mode, false)
			got := dst.RGBAAt(bounds.Max.X-1, bounds.Min.Y)
			if got.R != tc.want || got.A != tc.want {
				t.Fatalf("edgeMode %q result = %#v, want channel %d", tc.mode, got, tc.want)
			}
		})
	}
}

func TestSVGFilterConvolveMatrixPreserveAlpha(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><defs><filter id="f"><feConvolveMatrix order="1" kernelMatrix="0" bias="0.25" preserveAlpha="true"/></filter></defs><rect x="2" y="2" width="6" height="6" fill="red" filter="url(#f)"/></svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=10,10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4);if got.A<250{t.Fatalf("preserveAlpha result = %#v, want opaque alpha",got)}
}

func TestSVGFilterConvolveMatrixRejectsInvalidParameters(t *testing.T) {
	for _,primitive:=range []string{
		`<feConvolveMatrix/>`,
		`<feConvolveMatrix order="3 3" kernelMatrix="1 2"/>`,
		`<feConvolveMatrix order="10" kernelMatrix="1"/>`,
		`<feConvolveMatrix order="1" kernelMatrix="1" targetX="-1"/>`,
		`<feConvolveMatrix order="1" kernelMatrix="1" edgeMode="invalid"/>`,
		`<feConvolveMatrix order="1" kernelMatrix="1" preserveAlpha="yes"/>`,
	} {
		t.Run(primitive,func(t *testing.T){
			src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f">`+primitive+`</filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`)
			opts:=DefaultOptions();opts.Width,opts.Height=8,8
			if _,err:=Render(src,opts);err==nil{t.Fatal("invalid convolve matrix parameters should fail")}
		})
	}
}


func TestSVGFilterTurbulenceIsDeterministic(t *testing.T) {
	render:=func() *image.RGBA {
		src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24"><defs><filter id="f"><feTurbulence type="fractalNoise" baseFrequency="0.08 0.12" numOctaves="3" seed="17"/></filter></defs><rect width="24" height="24" fill="white" filter="url(#f)"/></svg>`)
		opts:=DefaultOptions();opts.Width,opts.Height=24,24
		img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
		rgba,ok:=img.(*image.RGBA);if !ok{t.Fatalf("unexpected image type %T",img)}
		return rgba
	}
	a,b:=render(),render()
	if !bytes.Equal(a.Pix,b.Pix){t.Fatal("same turbulence seed must produce identical pixels")}
	if a.RGBAAt(5,5)==a.RGBAAt(15,15){t.Fatal("turbulence should produce spatial variation")}
}

func TestSVGFilterTurbulenceModesAndDefaults(t *testing.T) {
	for _,primitive:=range []string{
		`<feTurbulence/>`,
		`<feTurbulence type="turbulence" baseFrequency="0.1" numOctaves="2"/>`,
		`<feTurbulence type="fractalNoise" baseFrequency="0.1 0.2" numOctaves="4" seed="9"/>`,
	} {
		src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12"><defs><filter id="f">`+primitive+`</filter></defs><rect width="12" height="12" fill="white" filter="url(#f)"/></svg>`)
		opts:=DefaultOptions();opts.Width,opts.Height=12,12
		if _,err:=Render(src,opts);err!=nil{t.Fatalf("%s: %v",primitive,err)}
	}
}

func TestSVGFilterTurbulenceRejectsInvalidParameters(t *testing.T) {
	for _,primitive:=range []string{
		`<feTurbulence type="unknown"/>`,
		`<feTurbulence baseFrequency="-1"/>`,
		`<feTurbulence baseFrequency="0.1 0.2 0.3"/>`,
		`<feTurbulence numOctaves="0"/>`,
		`<feTurbulence numOctaves="9"/>`,
		`<feTurbulence seed="NaN"/>`,
		`<feTurbulence stitchTiles="invalid"/>`,
	} {
		t.Run(primitive,func(t *testing.T){
			src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f">`+primitive+`</filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`)
			opts:=DefaultOptions();opts.Width,opts.Height=8,8
			if _,err:=Render(src,opts);err==nil{t.Fatal("invalid turbulence parameters should fail")}
		})
	}
}


func TestSVGFilterDisplacementMapUsesSelectedChannels(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10"><defs><filter id="f"><feFlood flood-color="#ff8080" result="map"/><feDisplacementMap in="SourceGraphic" in2="map" scale="2" xChannelSelector="R" yChannelSelector="G"/></filter></defs><rect x="4" y="3" width="3" height="4" fill="red" filter="url(#f)"/></svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=12,10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	if got:=img.RGBAAt(3,4);got.A<200||got.R<200{t.Fatalf("displaced pixel = %#v, want red shifted left",got)}
	if got:=img.RGBAAt(7,4);got.A>20{t.Fatalf("original right edge = %#v, want transparent",got)}
}

func TestSVGFilterDisplacementMapDefaultsAndValidation(t *testing.T) {
	for _,primitive:=range []string{
		`<feDisplacementMap in2="SourceGraphic"/>`,
		`<feDisplacementMap in2="SourceGraphic" scale="1" xChannelSelector="Q"/>`,
		`<feDisplacementMap in2="SourceGraphic" scale="1" yChannelSelector="Q"/>`,
		`<feDisplacementMap in2="SourceGraphic" scale="NaN"/>`,
		`<feDisplacementMap in2="SourceGraphic" scale="100000"/>`,
	} {
		t.Run(primitive,func(t *testing.T){
			src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f">`+primitive+`</filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`)
			opts:=DefaultOptions();opts.Width,opts.Height=8,8
			if _,err:=Render(src,opts);err==nil{t.Fatal("invalid displacement map parameters should fail")}
		})
	}
}


func TestFilterPrimitiveInputRegionUsesConsumedSlots(t *testing.T) {
	current := image.Rect(1, 1, 3, 3)
	filterRegion := image.Rect(0, 0, 10, 10)
	first := image.Rect(2, 2, 4, 4)
	second := image.Rect(6, 6, 8, 8)
	named := map[string]image.Rectangle{"first": first, "second": second}
	cases := []struct {
		name string
		primitive *svgNode
		want image.Rectangle
	}{
		{
			name: "single input ignores in2",
			primitive: &svgNode{name: "feGaussianBlur", attrs: map[string]string{"in": "first", "in2": "second"}},
			want: first,
		},
		{
			name: "two inputs union their subregions",
			primitive: &svgNode{name: "feDisplacementMap", attrs: map[string]string{"in": "first", "in2": "second"}},
			want: first.Union(second),
		},
		{
			name: "two input primitive includes current default",
			primitive: &svgNode{name: "feDisplacementMap", attrs: map[string]string{"in2": "second"}},
			want: current.Union(second),
		},
		{
			name: "merge unions each node input and current default",
			primitive: &svgNode{name: "feMerge", children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "first"}},
				{name: "feMergeNode"},
			}},
			want: first.Union(current),
		},
		{
			name: "tile output covers filter region",
			primitive: &svgNode{name: "feTile", attrs: map[string]string{"in": "first", "in2": "second"}},
			want: filterRegion,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := filterPrimitiveInputRegion(tc.primitive, current, filterRegion, named); got != tc.want {
				t.Fatalf("filterPrimitiveInputRegion() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSVGFilterTileRepeatsInputSubregion(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs><filter id="f" x="-100%" y="-100%" width="300%" height="300%"><feTile in="SourceGraphic"/></filter></defs><rect x="6" y="4" width="2" height="2" fill="red" filter="url(#f)"/></svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=16,12
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	for _,point:=range []image.Point{{5,4},{6,3},{7,5},{8,4}} {
		if got:=img.At(point.X,point.Y);color.RGBAModel.Convert(got).(color.RGBA).A==0{t.Fatalf("expected tiled pixel at %v to be non-transparent, got %#v",point,got)}
	}
}

func TestSVGFilterTilePreservesTransparentHoles(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs><filter id="f" x="-100%" y="-100%" width="300%" height="300%"><feTile in="SourceGraphic"/></filter></defs><path d="M6 4h3v3H6z M7 5h1v1h-1z" fill="red" fill-rule="evenodd" filter="url(#f)"/></svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=16,12
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	if got:=img.RGBAAt(7,5);got.A!=0{t.Fatalf("tile should preserve transparent source hole, got %#v",got)}
}

func TestSVGFilterTileEmptyInputIsTransparent(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12"><defs><filter id="f"><feTile in="SourceGraphic"/></filter></defs><rect width="4" height="4" fill="none" filter="url(#f)"/></svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=12,12
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	if got:=img.RGBAAt(2,2);got.A!=0{t.Fatalf("empty tile input should remain transparent, got %#v",got)}
}


func TestSVGFilterImageRendersInternalSVGReference(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12"><defs><rect id="imageSource" x="2" y="3" width="5" height="4" fill="blue"/><filter id="f"><feImage href="#imageSource"/></filter></defs><rect width="16" height="12" fill="none" filter="url(#f)"/></svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=16,12
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	if got:=img.RGBAAt(4,4);got.B<240||got.A<240{t.Fatalf("expected referenced blue SVG element, got %#v",got)}
	if got:=img.RGBAAt(10,8);got.A!=0{t.Fatalf("expected transparent pixel outside referenced element, got %#v",got)}
}

func TestSVGFilterImageRendersInternalXLinkReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="16" height="12">
		<defs>
			<rect id="imageSource" x="2" y="3" width="5" height="4" fill="lime"/>
			<filter id="f"><feImage xlink:href="#imageSource"/></filter>
		</defs>
		<rect width="16" height="12" fill="none" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(4, 4); got.G < 240 || got.A < 240 {
		t.Fatalf("expected referenced lime SVG element, got %#v", got)
	}
	if got := img.RGBAAt(10, 8); got.A != 0 {
		t.Fatalf("expected transparent pixel outside referenced element, got %#v", got)
	}
}

func TestSVGFilterImageRendersNestedXLinkUseReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="16" height="12">
		<defs>
			<rect id="shape" x="2" y="3" width="5" height="4" fill="cyan"/>
			<g id="imageSource"><use xlink:href="#shape"/></g>
			<filter id="f"><feImage xlink:href="#imageSource"/></filter>
		</defs>
		<rect width="16" height="12" fill="none" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(4, 4); got.G < 240 || got.B < 240 || got.A < 240 {
		t.Fatalf("expected nested xlink:href use content to render cyan, got %#v", got)
	}
	if got := img.RGBAAt(10, 8); got.A != 0 {
		t.Fatalf("expected transparent pixel outside nested referenced element, got %#v", got)
	}
}

func TestSVGFilterImageRejectsExternalAndMissingReferences(t *testing.T) {
	for _,href:=range []string{"https://example.com/image.png","#missing"} {
		src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feImage href="`+href+`"/></filter></defs><rect width="8" height="8" filter="url(#f)"/></svg>`)
		opts:=DefaultOptions();opts.Width,opts.Height=8,8
		if _,err:=Render(src,opts);err==nil{t.Fatalf("expected feImage href %q to be rejected",href)}
	}
}


func TestSVGFilterImageDecodesPNGDataURI(t *testing.T) {
	var encoded bytes.Buffer
	fixture:=image.NewRGBA(image.Rect(0,0,2,2))
	fixture.Set(0,0,color.RGBA{R:255,A:255})
	fixture.Set(1,0,color.RGBA{G:255,A:255})
	fixture.Set(0,1,color.RGBA{B:255,A:255})
	fixture.Set(1,1,color.RGBA{R:255,G:255,B:255,A:255})
	if err:=png.Encode(&encoded,fixture);err!=nil{t.Fatal(err)}
	href:="data:image/png;base64,"+base64.StdEncoding.EncodeToString(encoded.Bytes())
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feImage href="`+href+`"/></filter></defs><rect width="8" height="8" filter="url(#f)"/></svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	if got:=img.RGBAAt(1,1);got.R<240||got.A<240{t.Fatalf("expected red decoded pixel, got %#v",got)}
	if got:=img.RGBAAt(6,1);got.G<240||got.A<240{t.Fatalf("expected green scaled pixel, got %#v",got)}
}

func TestSVGFilterImageRejectsUnsupportedDataURIs(t *testing.T) {
	for _,href:=range []string{"data:image/svg+xml;base64,PHN2Zy8+","data:image/png,not-base64","data:image/png;base64,%%%"} {
		src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feImage href="`+href+`"/></filter></defs><rect width="8" height="8" filter="url(#f)"/></svg>`)
		opts:=DefaultOptions();opts.Width,opts.Height=8,8
		if _,err:=Render(src,opts);err==nil{t.Fatalf("expected data URI %q to be rejected",href)}
	}
}


// Raster feImage content is fitted into its primitive subregion, rather than
// being stretched across the entire output surface.
func TestSVGFilterImageRasterUsesPrimitiveRegionAndPreserveAspectRatio(t *testing.T) {
	var encoded bytes.Buffer
	fixture := image.NewRGBA(image.Rect(0, 0, 2, 1))
	fixture.Set(0, 0, color.RGBA{R: 255, A: 255})
	fixture.Set(1, 0, color.RGBA{G: 255, A: 255})
	if err := png.Encode(&encoded, fixture); err != nil { t.Fatal(err) }
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
			<feImage href="`+href+`" x="2" y="2" width="4" height="4"/>
		</filter></defs><rect width="8" height="8" fill="none" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts); if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(3, 2); got.A != 0 { t.Fatalf("meet should leave top letterbox transparent, got %#v", got) }
	if got := img.RGBAAt(2, 3); got.R < 240 || got.A < 240 { t.Fatalf("left fitted image pixel = %#v, want red", got) }
	if got := img.RGBAAt(5, 3); got.G < 240 || got.A < 240 { t.Fatalf("right fitted image pixel = %#v, want green", got) }
	if got := img.RGBAAt(1, 3); got.A != 0 { t.Fatalf("pixel outside primitive region should be transparent, got %#v", got) }
}


func TestSVGFilterTurbulenceStitchTilesRepeatsNoisePeriod(t *testing.T) {
	permutation := turbulencePermutation(23)
	for _, point := range []struct{x,y float64}{{0.25,0.75},{1.5,2.25},{3.9,1.1}} {
		got := turbulenceNoise(point.x, point.y, &permutation, 4, 3)
		want := turbulenceNoise(point.x+4, point.y+3, &permutation, 4, 3)
		if math.Abs(got-want) > 1e-12 { t.Fatalf("stitched noise does not repeat at tile period: got %v, want %v", got, want) }
	}
}

func TestSVGFilterTurbulenceStitchTilesRenders(t *testing.T) {
	for _, stitch := range []string{"stitch", "noStitch"} {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16"><defs><filter id="f" x="2" y="2" width="12" height="10" filterUnits="userSpaceOnUse"><feTurbulence type="fractalNoise" baseFrequency="0.13 0.17" numOctaves="3" seed="7" stitchTiles="`+stitch+`"/></filter></defs><rect x="2" y="2" width="12" height="10" fill="white" filter="url(#f)"/></svg>`)
		opts := DefaultOptions(); opts.Width, opts.Height = 20, 16
		if _, err := Render(src, opts); err != nil { t.Fatalf("stitchTiles=%s: %v", stitch, err) }
	}
}


// FuzzMorphologyLineMatchesNaiveWindow checks the monotonic-deque
// implementation against a straightforward window scan for arbitrary pixels.
func FuzzMorphologyLineMatchesNaiveWindow(f *testing.F) {
	f.Add([]byte{0, 255, 32, 128}, uint8(1))
	f.Add([]byte{}, uint8(0))
	f.Add([]byte{17, 17, 17, 17, 17}, uint8(4))
	f.Fuzz(func(t *testing.T, src []byte, radiusByte uint8) {
		if len(src) > 128 {
			t.Skip()
		}
		radius := int(radiusByte % 24)
		for _, dilate := range []bool{false, true} {
			got := make([]uint8, len(src))
			morphologyLine(got, src, radius, dilate)
			for i := range src {
				want := uint8(255)
				if dilate {
					want = 0
				}
				for j := i-radius; j <= i+radius; j++ {
					if j < 0 || j >= len(src) {
						if !dilate {
							want = 0
						}
						continue
					}
					if dilate && src[j] > want {
						want = src[j]
					}
					if !dilate && src[j] < want {
						want = src[j]
					}
				}
				if got[i] != want {
					t.Fatalf("dilate=%v radius=%d index=%d: got %d, want %d", dilate, radius, i, got[i], want)
				}
			}
		}
	})
}

// FuzzApplyComponentTransferMaintainsPremultipliedAlpha verifies that
// arbitrary valid premultiplied pixels remain valid after channel transfer.
func FuzzApplyComponentTransferMaintainsPremultipliedAlpha(f *testing.F) {
	f.Add([]byte{0, 0, 0, 0, 12, 24, 36, 48, 64, 32, 16, 128})
	f.Add([]byte{255, 255, 255, 255})
	f.Fuzz(func(t *testing.T, pixels []byte) {
		if len(pixels) > 512 {
			t.Skip()
		}
		if len(pixels) < 4 {
			return
		}
		pixelCount := len(pixels) / 4
		bounds := image.Rect(-2, 3, -2+pixelCount, 4)
		src, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
		for i := 0; i < pixelCount; i++ {
			offset := i * 4
			alpha := pixels[offset+3]
			for channel := 0; channel < 3; channel++ {
				value := pixels[offset+channel]
				if value > alpha {
					value = alpha
				}
				src.Pix[offset+channel] = value
			}
			src.Pix[offset+3] = alpha
		}
		functions := [4]componentTransferFunction{
			{kind: "gamma", amplitude: 1, exponent: 0.8},
			{kind: "linear", slope: 1.25, intercept: -0.1},
			{kind: "table", values: []float64{0, 0.4, 1}},
			{kind: "identity"},
		}
		applyComponentTransfer(dst, src, functions)
		for i := 0; i < pixelCount; i++ {
			offset := dst.PixOffset(bounds.Min.X+i, bounds.Min.Y)
			alpha := dst.Pix[offset+3]
			for channel := 0; channel < 3; channel++ {
				if dst.Pix[offset+channel] > alpha {
					t.Fatalf("pixel %d channel %d = %d exceeds alpha %d", i, channel, dst.Pix[offset+channel], alpha)
				}
			}
		}
	})
}

func TestMorphologyLineMatchesNaiveWindow(t *testing.T) {
	for _, dilate := range []bool{false, true} {
		for radius := 0; radius <= 9; radius++ {
			for length := 1; length <= 17; length++ {
				src := make([]uint8, length)
				for i := range src { src[i] = uint8((i*73 + length*19 + radius*11) % 256) }
				got := make([]uint8, length)
				morphologyLine(got, src, radius, dilate)
				for i := range src {
					want := uint8(255)
					if dilate { want = 0 }
					for j := i-radius; j <= i+radius; j++ {
						if j < 0 || j >= length { if !dilate { want = 0 }; continue }
						if dilate && src[j] > want { want = src[j] }
						if !dilate && src[j] < want { want = src[j] }
					}
					if got[i] != want { t.Fatalf("dilate=%v radius=%d length=%d index=%d: got %d, want %d", dilate, radius, length, i, got[i], want) }
				}
			}
		}
	}
}

func TestMorphologyRGBAHandlesNonZeroBounds(t *testing.T) {
	bounds := image.Rect(3, 5, 8, 9)
	src, tmp, got := image.NewRGBA(bounds), image.NewRGBA(bounds), image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			src.SetRGBA(x, y, color.RGBA{R:uint8(x*20), G:uint8(y*30), B:uint8((x+y)*10), A:uint8(100+x+y)})
		}
	}
	morphologyRGBA(got, tmp, src, 2, 1, true)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			for ch := 0; ch < 4; ch++ {
				want := uint8(0)
				for yy := y-1; yy <= y+1; yy++ { for xx := x-2; xx <= x+2; xx++ {
					if !image.Pt(xx, yy).In(bounds) { continue }
					v := src.Pix[src.PixOffset(xx, yy)+ch]; if v > want { want = v }
				} }
				if value := got.Pix[got.PixOffset(x,y)+ch]; value != want { t.Fatalf("pixel (%d,%d) channel %d: got %d, want %d", x,y,ch,value,want) }
			}
		}
	}
}


func TestTileFilterSurfaceCopiesRowsAcrossNegativeDestinationBounds(t *testing.T) {
	sourceBounds := image.Rect(2, 3, 8, 7)
	src := image.NewRGBA(sourceBounds)
	src.SetRGBA(3, 4, color.RGBA{R:255, A:255})
	src.SetRGBA(4, 4, color.RGBA{G:255, A:255})
	src.SetRGBA(5, 4, color.RGBA{B:255, A:255})
	src.SetRGBA(3, 5, color.RGBA{R:255, G:255, A:255})
	src.SetRGBA(5, 5, color.RGBA{R:255, B:255, A:255})
	destBounds := image.Rect(-4, -3, 9, 8)
	got := image.NewRGBA(destBounds)
	tileFilterSurface(got, src)
	for y := destBounds.Min.Y; y < destBounds.Max.Y; y++ {
		for x := destBounds.Min.X; x < destBounds.Max.X; x++ {
			sx := 3 + ((x-3)%3+3)%3
			sy := 4 + ((y-4)%2+2)%2
			want := src.RGBAAt(sx, sy)
			if pixel := got.RGBAAt(x, y); pixel != want {
				t.Fatalf("tiled pixel (%d,%d) = %#v, want %#v", x, y, pixel, want)
			}
		}
	}
}

func TestTileFilterSurfaceEmptyInputClearsDestination(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	src, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
	for i := range dst.Pix { dst.Pix[i] = 0xff }
	tileFilterSurface(dst, src)
	for i, value := range dst.Pix {
		if value != 0 { t.Fatalf("destination byte %d = %d, want transparent zero", i, value) }
	}
}


func TestGaussianKernelIsNormalizedAndSymmetric(t *testing.T) {
	for _, sigma := range []float64{0, 0.1, 0.5, 1, 2.5, 8} {
		kernel := gaussianKernel(sigma)
		if len(kernel) == 0 || len(kernel)%2 == 0 {
			t.Fatalf("gaussianKernel(%v) has invalid length %d", sigma, len(kernel))
		}
		sum := 0.0
		for i, weight := range kernel {
			if weight < 0 || math.IsNaN(weight) || math.IsInf(weight, 0) {
				t.Fatalf("gaussianKernel(%v)[%d] = %v, want finite non-negative weight", sigma, i, weight)
			}
			sum += weight
			if math.Abs(weight-kernel[len(kernel)-1-i]) > 1e-15 {
				t.Fatalf("gaussianKernel(%v) is asymmetric at index %d: %v vs %v", sigma, i, weight, kernel[len(kernel)-1-i])
			}
		}
		if math.Abs(sum-1) > 1e-12 {
			t.Fatalf("gaussianKernel(%v) sums to %.16f, want 1", sigma, sum)
		}
	}
}

func TestGaussianBlurPreservesPremultipliedAlpha(t *testing.T) {
	bounds := image.Rect(-4, 2, 9, 11)
	src := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			alpha := uint8((x-bounds.Min.X)*17 + (y-bounds.Min.Y)*9)
			i := src.PixOffset(x, y)
			src.Pix[i] = alpha * 3 / 4
			src.Pix[i+1] = alpha / 2
			src.Pix[i+2] = alpha / 4
			src.Pix[i+3] = alpha
		}
	}
	for _, deviation := range [][2]float64{{0.8, 0}, {0, 1.4}, {1.2, 0.7}} {
		tmp, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
		gaussianBlurRGBA(dst, tmp, src, deviation[0], deviation[1])
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				pixel := dst.RGBAAt(x, y)
				if pixel.R > pixel.A || pixel.G > pixel.A || pixel.B > pixel.A {
					t.Fatalf("blur (%v,%v) produced non-premultiplied pixel at (%d,%d): %#v", deviation[0], deviation[1], x, y, pixel)
				}
			}
		}
	}
}

func TestGaussianBlurRGBAHandlesNonZeroBounds(t *testing.T) {
	bounds := image.Rect(5, -3, 12, 2)
	offsetSource := image.NewRGBA(bounds)
	offsetTmp := image.NewRGBA(bounds)
	offsetDst := image.NewRGBA(bounds)
	normalSource := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	normalTmp := image.NewRGBA(normalSource.Bounds())
	normalDst := image.NewRGBA(normalSource.Bounds())

	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			pixel := color.RGBA{R: uint8(x * 31), G: uint8(y * 47), B: uint8((x+y)*19), A: uint8(80 + x*20)}
			offsetSource.SetRGBA(bounds.Min.X+x, bounds.Min.Y+y, pixel)
			normalSource.SetRGBA(x, y, pixel)
		}
	}

	gaussianBlurRGBA(offsetDst, offsetTmp, offsetSource, 1.2, 0.8)
	gaussianBlurRGBA(normalDst, normalTmp, normalSource, 1.2, 0.8)
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			got := offsetDst.RGBAAt(bounds.Min.X+x, bounds.Min.Y+y)
			want := normalDst.RGBAAt(x, y)
			if got != want {
				t.Fatalf("blur pixel (%d,%d) = %#v, want %#v", x, y, got, want)
			}
		}
	}
}


func TestSVGFilterGaussianBlurZeroDeviationIsIdentity(t *testing.T) {
	plain := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<rect x="2" y="1" width="6" height="7" fill="#4a80c0" opacity="0.7"/>
	</svg>`)
	filtered := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs><filter id="zero"><feGaussianBlur stdDeviation="0"/></filter></defs>
		<rect x="2" y="1" width="6" height="7" fill="#4a80c0" opacity="0.7" filter="url(#zero)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	want, err := Render(plain, opts)
	if err != nil { t.Fatal(err) }
	got, err := Render(filtered, opts)
	if err != nil { t.Fatal(err) }
	for y := 0; y < 10; y++ {
		for x := 0; x < 12; x++ {
			if a, b := got.RGBAAt(x, y), want.RGBAAt(x, y); a != b {
				t.Fatalf("zero-deviation blur pixel (%d,%d) = %#v, want %#v", x, y, a, b)
			}
		}
	}
}


func TestGaussianBlurRGBAOneAxisMatchesSeparableBlur(t *testing.T) {
	bounds := image.Rect(-3, 5, 6, 12)
	src := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			i := src.PixOffset(x, y)
			for c := 0; c < 4; c++ { src.Pix[i+c] = uint8((x*17+y*29+c*43+512)%256) }
		}
	}
	for _, deviation := range [][2]float64{{0, 1.7}, {1.3, 0}} {
		want, tmp := image.NewRGBA(bounds), image.NewRGBA(bounds)
		gaussianBlurRGBA(want, tmp, src, deviation[0], deviation[1])
		got := image.NewRGBA(bounds)
		gaussianBlurRGBAOneAxis(got, src, deviation[0], deviation[1])
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("single-axis blur (%v, %v) differs from separable blur", deviation[0], deviation[1])
		}
	}
}


// TestConvolveMatrixPreservesPremultipliedAlpha ensures kernels and bias
// cannot create invalid image.RGBA pixels, including preserveAlpha mode.
func TestConvolveMatrixPreservesPremultipliedAlpha(t *testing.T) {
	bounds := image.Rect(-1, 2, 1, 4)
	src := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			src.SetRGBA(x, y, color.RGBA{R: 64, G: 32, B: 16, A: 64})
		}
	}
	for _, preserveAlpha := range []bool{false, true} {
		dst := image.NewRGBA(bounds)
		convolveMatrixRGBA(dst, src, []float64{1}, 1, 1, 1, 0.5, 0, 0, "duplicate", preserveAlpha)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				pixel := dst.RGBAAt(x, y)
				if pixel.R > pixel.A || pixel.G > pixel.A || pixel.B > pixel.A {
					t.Fatalf("preserveAlpha=%t produced non-premultiplied pixel at (%d,%d): %#v", preserveAlpha, x, y, pixel)
				}
			}
		}
	}
}

func TestSVGFilterCompositeArithmeticPreservesPremultipliedAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{R: 64, A: 128})
	empty := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)

	// k2=-1 and k4=1 intentionally make the red channel exceed alpha
	// before premultiplied-channel normalization.
	compositeFilterSurfaces(dst, src, empty, "arithmetic", [4]float64{0, -1, 0, 1})
	got := dst.RGBAAt(0, 0)
	if got.A == 0 {
		t.Fatalf("arithmetic result unexpectedly became transparent: %#v", got)
	}
	if got.R > got.A || got.G > got.A || got.B > got.A {
		t.Fatalf("arithmetic result is not premultiplied: %#v", got)
	}
	if got.R != got.A {
		t.Fatalf("red channel = %d, want clamped to alpha %d", got.R, got.A)
	}
}

func TestSVGFilterCompositeArithmeticKeepsTransparentOutputTransparent(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	a, b, dst := image.NewRGBA(bounds), image.NewRGBA(bounds), image.NewRGBA(bounds)
	compositeFilterSurfaces(dst, a, b, "arithmetic", [4]float64{0, 0, 0, 0})
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("zero arithmetic result = %#v, want transparent black", got)
	}
}

func TestSVGFilterBlendModesPreservePremultipliedAlpha(t *testing.T) {
	bounds := image.Rect(-2, 3, 5, 4)
	for _, mode := range []string{"normal", "multiply", "screen", "darken", "lighten"} {
		t.Run(mode, func(t *testing.T) {
			a, b, dst := image.NewRGBA(bounds), image.NewRGBA(bounds), image.NewRGBA(bounds)
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				ai, bi := a.PixOffset(x, bounds.Min.Y), b.PixOffset(x, bounds.Min.Y)
				// Deliberately include low-alpha and fully transparent pixels.
				av := uint8((x-bounds.Min.X)*47)
				bv := uint8(255-av)
				a.Pix[ai], a.Pix[ai+1], a.Pix[ai+2], a.Pix[ai+3] = av/3, av/4, av/5, av
				b.Pix[bi], b.Pix[bi+1], b.Pix[bi+2], b.Pix[bi+3] = bv/3, bv/4, bv/5, bv
			}
			blendFilterSurfaces(dst, a, b, mode)
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				got := dst.RGBAAt(x, bounds.Min.Y)
				if got.R > got.A || got.G > got.A || got.B > got.A {
					t.Fatalf("mode %s produced non-premultiplied pixel at x=%d: %#v", mode, x, got)
				}
			}
		})
	}
}

func TestSVGFilterBlendModesMatchOpaquePrimaryColorResults(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	tests := []struct {
		mode string
		want color.RGBA
	}{
		{mode: "normal", want: color.RGBA{R: 255, A: 255}},
		{mode: "multiply", want: color.RGBA{A: 255}},
		{mode: "screen", want: color.RGBA{R: 255, B: 255, A: 255}},
		{mode: "darken", want: color.RGBA{A: 255}},
		{mode: "lighten", want: color.RGBA{R: 255, B: 255, A: 255}},
	}
	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			a, b, dst := image.NewRGBA(bounds), image.NewRGBA(bounds), image.NewRGBA(bounds)
			a.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
			b.SetRGBA(0, 0, color.RGBA{B: 255, A: 255})
			blendFilterSurfaces(dst, a, b, tt.mode)
			if got := dst.RGBAAt(0, 0); got != tt.want {
				t.Fatalf("blend result = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestSVGFilterSymmetricBlendModesAreOrderIndependent(t *testing.T) {
	bounds := image.Rect(-1, 2, 2, 3)
	for _, mode := range []string{"multiply", "screen", "darken", "lighten"} {
		t.Run(mode, func(t *testing.T) {
			a, b := image.NewRGBA(bounds), image.NewRGBA(bounds)
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				i := a.PixOffset(x, bounds.Min.Y)
				j := b.PixOffset(x, bounds.Min.Y)
				// Premultiplied samples with different, non-opaque alphas.
				aa := uint8(61 + (x-bounds.Min.X)*67)
				ba := uint8(219 - (x-bounds.Min.X)*53)
				a.Pix[i], a.Pix[i+1], a.Pix[i+2], a.Pix[i+3] = aa/2, aa/3, aa/4, aa
				b.Pix[j], b.Pix[j+1], b.Pix[j+2], b.Pix[j+3] = ba/5, ba/3, ba/2, ba
			}
			ab, ba := image.NewRGBA(bounds), image.NewRGBA(bounds)
			blendFilterSurfaces(ab, a, b, mode)
			blendFilterSurfaces(ba, b, a, mode)
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				got, want := ab.RGBAAt(x, bounds.Min.Y), ba.RGBAAt(x, bounds.Min.Y)
				if got != want {
					t.Fatalf("mode %s is order-dependent at x=%d: a over b=%#v, b over a=%#v", mode, x, got, want)
				}
			}
		})
	}
}

func TestSVGFilterCompositeOperatorsUsePremultipliedPorterDuffMath(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	tests := []struct {
		op   string
		want color.RGBA
	}{
		{op: "over", want: color.RGBA{R: 128, B: 32, A: 160}},
		{op: "in", want: color.RGBA{R: 32, A: 32}},
		{op: "out", want: color.RGBA{R: 96, A: 96}},
		{op: "atop", want: color.RGBA{R: 32, B: 32, A: 64}},
		{op: "xor", want: color.RGBA{R: 96, B: 32, A: 128}},
	}
	for _, tt := range tests {
		t.Run(tt.op, func(t *testing.T) {
			src, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
			src.SetRGBA(0, 0, color.RGBA{R: 128, A: 128})
			dst.SetRGBA(0, 0, color.RGBA{B: 64, A: 64})
			out := image.NewRGBA(bounds)
			compositeFilterSurfaces(out, src, dst, tt.op, [4]float64{})
			if got := out.RGBAAt(0, 0); got != tt.want {
				t.Fatalf("%s result = %#v, want %#v", tt.op, got, tt.want)
			}
		})
	}
}

func TestSVGFilterCompositeArithmeticAppliesAllCoefficients(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	src, dst, out := image.NewRGBA(bounds), image.NewRGBA(bounds), image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{R: 128, A: 128})
	dst.SetRGBA(0, 0, color.RGBA{R: 64, A: 64})

	// Exercise k1 through k4 together: product, source, destination,
	// and constant terms must all contribute to every channel.
	compositeFilterSurfaces(out, src, dst, "arithmetic", [4]float64{0.5, 0.25, -0.25, 0.1})
	want := color.RGBA{R: 38, G: 26, B: 26, A: 58}
	if got := out.RGBAAt(0, 0); got != want {
		t.Fatalf("arithmetic result = %#v, want %#v", got, want)
	}
}

func TestSVGFilterCompositeArithmeticClampsConstantTerm(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	src, dst, out := image.NewRGBA(bounds), image.NewRGBA(bounds), image.NewRGBA(bounds)

	compositeFilterSurfaces(out, src, dst, "arithmetic", [4]float64{0, 0, 0, 2})
	if got, want := out.RGBAAt(0, 0), (color.RGBA{R: 255, G: 255, B: 255, A: 255}); got != want {
		t.Fatalf("positive constant result = %#v, want %#v", got, want)
	}

	compositeFilterSurfaces(out, src, dst, "arithmetic", [4]float64{0, 0, 0, -1})
	if got, want := out.RGBAAt(0, 0), (color.RGBA{}); got != want {
		t.Fatalf("negative constant result = %#v, want %#v", got, want)
	}
}


// FuzzParseFilterNumberRejectsNonFiniteValues protects the filter parser from
// accepting NaN or infinity through unusual numeric spellings.
func FuzzParseFilterNumberRejectsNonFiniteValues(f *testing.F) {
	for _, seed := range []string{"0", "1.25", "-16", "NaN", "+Inf", "-Inf", "1e9999", "", " 2.5 "} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		value, err := parseFilterNumber(raw, 0)
		if err == nil && (math.IsNaN(value) || math.IsInf(value, 0)) {
			t.Fatalf("parseFilterNumber(%q) accepted non-finite value %v", raw, value)
		}
	})
}


func TestSVGFilterBlendAndCompositeTrimEnumAttributes(t *testing.T) {
	cases := []struct {
		name string
		primitive string
		want color.RGBA
	}{
		{
			name: "blend mode",
			primitive: `<feFlood flood-color="blue" result="paint"/><feBlend in="SourceGraphic" in2="paint" mode=" multiply "/>`,
			want: color.RGBA{A: 255},
		},
		{
			name: "composite operator",
			primitive: `<feFlood flood-color="white" flood-opacity="0.5" result="mask"/><feComposite in="SourceGraphic" in2="mask" operator=" in "/>`,
			want: color.RGBA{R: 128, A: 128},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f">` + tt.primitive + `</filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			img, err := Render(src, opts)
			if err != nil {
				t.Fatal(err)
			}
			got := img.RGBAAt(4, 4)
			if got != tt.want {
				t.Fatalf("trimmed %s result = %#v, want %#v", tt.name, got, tt.want)
			}
		})
	}
}


func TestDisplacementMapTreatsPixelsOutsideMapAsTransparent(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 1))
	source := image.NewRGBA(image.Rect(0, -1, 4, 2))
	source.SetRGBA(2, -1, color.RGBA{G: 77, A: 255})
	source.SetRGBA(2, 0, color.RGBA{R: 20, A: 255})
	source.SetRGBA(3, 0, color.RGBA{R: 30, A: 255})
	source.SetRGBA(2, 1, color.RGBA{R: 20, A: 255})
	source.SetRGBA(3, 1, color.RGBA{R: 30, A: 255})
	mapImage := image.NewRGBA(image.Rect(1, 0, 3, 1))
	for x := 1; x < 3; x++ {
		mapImage.SetRGBA(x, 0, color.RGBA{R: 128, A: 255})
	}

	displacementMapRGBA(dst, source, mapImage, 2, 3, 0)
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("transparent map sample at x=0 = %#v, want transparent source sample", got)
	}
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{R: 20, A: 255}) {
		t.Fatalf("mapped pixel at x=1 = %#v, want source pixel at x=2", got)
	}
	if got := dst.RGBAAt(2, 0); got != (color.RGBA{R: 30, A: 255}) {
		t.Fatalf("mapped pixel at x=2 = %#v, want source pixel at x=3", got)
	}
	if got := dst.RGBAAt(3, 0); got != (color.RGBA{G: 77, A: 255}) {
		t.Fatalf("transparent map sample at x=3 = %#v, want source pixel at (2,-1)", got)
	}
}

func TestSampleFilterBilinearRejectsNonFiniteAndHugeCoordinates(t *testing.T) {
	bounds := image.Rect(2, 3, 3, 4)
	src := image.NewRGBA(bounds)
	src.SetRGBA(2, 3, color.RGBA{R: 255, G: 128, A: 255})
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	cases := []struct {
		name string
		x, y float64
	}{
		{name: "nan", x: math.NaN(), y: 3.5},
		{name: "positive infinity", x: math.Inf(1), y: 3.5},
		{name: "negative infinity", x: 2.5, y: math.Inf(-1)},
		{name: "huge positive", x: math.MaxFloat64, y: 3.5},
		{name: "huge negative", x: -math.MaxFloat64, y: 3.5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
			sampleFilterBilinear(dst, 0, 0, src, tc.x, tc.y)
			if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
				t.Fatalf("sample at (%v,%v) = %#v, want transparent", tc.x, tc.y, got)
			}
		})
	}
}

func TestSampleFilterBilinearKeepsPartialEdgeCoverage(t *testing.T) {
	src := image.NewRGBA(image.Rect(2, 3, 3, 4))
	src.SetRGBA(2, 3, color.RGBA{R: 200, A: 200})
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))

	sampleFilterBilinear(dst, 0, 0, src, 1.5, 3.5)
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{R: 50, A: 50}); got != want {
		t.Fatalf("half-pixel edge sample = %#v, want %#v", got, want)
	}
}


func TestSVGFilterDropShadowRendersOffsetShadowAndSource(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><defs><filter id="f"><feDropShadow dx="2" dy="0" stdDeviation="0" flood-color="black"/></filter></defs><rect x="2" y="3" width="2" height="2" fill="red" filter="url(#f)"/></svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 10
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }

	if got, want := img.RGBAAt(2, 3), (color.RGBA{R:255, A:255}); got != want {
		t.Fatalf("source pixel = %#v, want %#v", got, want)
	}
	if got, want := img.RGBAAt(4, 3), (color.RGBA{A:255}); got != want {
		t.Fatalf("drop shadow pixel = %#v, want %#v", got, want)
	}
}

func TestSVGFilterDropShadowSupportsBlurAndFloodOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12"><defs><filter id="f"><feDropShadow dx="1" dy="1" stdDeviation="1" flood-color="blue" flood-opacity="0.5"/></filter></defs><rect x="4" y="4" width="2" height="2" fill="white" filter="url(#f)"/></svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 12
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }

	found := false
	for y := 5; y < 9; y++ {
		for x := 5; x < 9; x++ {
			pixel := img.RGBAAt(x, y)
			if pixel.B > 0 && pixel.A > 0 && pixel.R == 0 && pixel.G == 0 && pixel.A <= 128 {
				found = true
			}
		}
	}
	if !found { t.Fatal("expected a partially transparent blue blurred shadow") }
}

func TestSVGFilterDropShadowRejectsInvalidParameters(t *testing.T) {
	cases := []string{
		`<feDropShadow dx="NaN"/>`,
		`<feDropShadow stdDeviation="-1"/>`,
		`<feDropShadow flood-opacity="1.5"/>`,
		`<feDropShadow flood-color="not-a-color"/>`,
	}
	for _, primitive := range cases {
		t.Run(primitive, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f">` + primitive + `</filter></defs><rect width="4" height="4" fill="red" filter="url(#f)"/></svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			if _, err := Render(src, opts); err == nil {
				t.Fatal("invalid feDropShadow parameters should fail")
			}
		})
	}
}


func TestOffsetRGBAFloatInterpolatesFractionalPixels(t *testing.T) {
	bounds := image.Rect(-1, 2, 3, 4)
	src, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
	src.SetRGBA(0, 2, color.RGBA{R: 200, A: 200})
	offsetRGBAFloat(dst, src, 0.5, 0)

	// A half-pixel translation splits the source sample evenly between
	// its original pixel and the adjacent pixel, using transparent bounds.
	if got, want := dst.RGBAAt(0, 2), (color.RGBA{R: 100, A: 100}); got != want {
		t.Fatalf("left interpolated pixel = %#v, want %#v", got, want)
	}
	if got, want := dst.RGBAAt(1, 2), (color.RGBA{R: 100, A: 100}); got != want {
		t.Fatalf("right interpolated pixel = %#v, want %#v", got, want)
	}
	if got := dst.RGBAAt(-1, 2); got != (color.RGBA{}) {
		t.Fatalf("outside pixel = %#v, want transparent", got)
	}
}

func TestSVGFilterOffsetPreservesFractionalTranslation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4"><defs><filter id="f"><feOffset dx="0.5" dy="0"/></filter></defs><rect x="2" y="1" width="1" height="1" fill="white" filter="url(#f)"/></svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(2, 1).A; got == 0 || got == 255 {
		t.Fatalf("source edge alpha = %d, want a fractional alpha", got)
	}
	if got := img.RGBAAt(3, 1).A; got == 0 || got == 255 {
		t.Fatalf("translated edge alpha = %d, want a fractional alpha", got)
	}
}


func TestGaussianBlurClampsMalformedPremultipliedInput(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 1)
	src := image.NewRGBA(bounds)
	// Deliberately write malformed raw bytes to guard the filter boundary
	// against externally constructed RGBA surfaces with RGB greater than A.
	src.Pix = []byte{
		255, 180, 90, 64,
		240, 120, 60, 80,
		200, 100, 50, 100,
	}
	for _, deviation := range [][2]float64{{1, 0}, {0, 1}, {1, 1}} {
		tmp, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
		if deviation[0] == 0 || deviation[1] == 0 {
			gaussianBlurRGBAOneAxis(dst, src, deviation[0], deviation[1])
		} else {
			gaussianBlurRGBA(dst, tmp, src, deviation[0], deviation[1])
		}
		for x := 0; x < bounds.Dx(); x++ {
			pixel := dst.RGBAAt(x, 0)
			if pixel.R > pixel.A || pixel.G > pixel.A || pixel.B > pixel.A {
				t.Fatalf("blur (%v,%v) produced invalid premultiplied pixel at x=%d: %#v", deviation[0], deviation[1], x, pixel)
			}
		}
	}
}


func TestGaussianBlurUsesTransparentZeroExtensionAtEdges(t *testing.T) {
	bounds := image.Rect(0, 0, 7, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{R: 255, G: 128, B: 64, A: 255})
	dst := image.NewRGBA(bounds)

	gaussianBlurRGBAOneAxis(dst, src, 1, 0)
	kernel := gaussianKernel(1)
	radius := len(kernel) / 2
	for x := 0; x < bounds.Dx(); x++ {
		weightIndex := radius - x
		want := color.RGBA{}
		if weightIndex >= 0 && weightIndex < len(kernel) {
			weight := kernel[weightIndex]
			want = color.RGBA{
				R: filterByte(255 * weight),
				G: filterByte(128 * weight),
				B: filterByte(64 * weight),
				A: filterByte(255 * weight),
			}
		}
		if got := dst.RGBAAt(x, 0); got != want {
			t.Fatalf("blurred edge pixel x=%d = %#v, want %#v (transparent zero extension)", x, got, want)
		}
	}
}


func TestFilterSurfaceColorSpaceRoundTrip(t *testing.T) {
	bounds := image.Rect(-1, 2, 2, 3)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-1, 2, color.RGBA{R: 128, G: 64, B: 32, A: 255})
	src.SetRGBA(0, 2, color.RGBA{R: 64, G: 32, B: 16, A: 128})
	linear := image.NewRGBA(bounds)
	roundTrip := image.NewRGBA(bounds)

	convertFilterSurfaceColorSpace(linear, src, true)
	if got, want := linear.RGBAAt(-1, 2), (color.RGBA{R: 55, G: 13, B: 4, A: 255}); got != want {
		t.Fatalf("linearized opaque pixel = %#v, want %#v", got, want)
	}
	convertFilterSurfaceColorSpace(roundTrip, linear, false)
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		got, want := roundTrip.RGBAAt(x, 2), src.RGBAAt(x, 2)
		if got.R+1 < want.R || got.R > want.R+1 ||
			got.G+1 < want.G || got.G > want.G+1 ||
			got.B+1 < want.B || got.B > want.B+1 || got.A != want.A {
			t.Fatalf("sRGB round trip at x=%d = %#v, want approximately %#v", x, got, want)
		}
	}
}

func TestFilterColorInterpolationResolution(t *testing.T) {
	filter := &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "sRGB"}}
	primitive := &svgNode{name: "feGaussianBlur", attrs: map[string]string{}}
	if got, err := filterColorInterpolation(primitive, filter); err != nil || got != "sRGB" {
		t.Fatalf("inherited filter color space = %q, %v; want sRGB", got, err)
	}
	primitive.attrs["style"] = "color-interpolation-filters: linearRGB"
	if got, err := filterColorInterpolation(primitive, filter); err != nil || got != "linearRGB" {
		t.Fatalf("primitive inline color space = %q, %v; want linearRGB", got, err)
	}
	primitive.attrs["color-interpolation-filters"] = "unsupported"
	if _, err := filterColorInterpolation(primitive, filter); err == nil {
		t.Fatal("unsupported color-interpolation-filters value should fail")
	}
}

func TestSVGFilterGaussianBlurRejectsUnsupportedColorInterpolation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feGaussianBlur stdDeviation="1" color-interpolation-filters="display-p3"/></filter></defs><rect width="4" height="4" fill="red" filter="url(#f)"/></svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	if _, err := Render(src, opts); err == nil {
		t.Fatal("unsupported color-interpolation-filters value should fail")
	}
}


func TestGaussianBlurLinearRGBDiffersFromSRGB(t *testing.T) {
	bounds := image.Rect(0, 0, 5, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(2, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255})

	srgb := image.NewRGBA(bounds)
	gaussianBlurRGBAOneAxis(srgb, src, 1, 0)

	linearInput := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linearInput, src, true)
	linearBlur := image.NewRGBA(bounds)
	gaussianBlurRGBAOneAxis(linearBlur, linearInput, 1, 0)
	linearOutput := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linearOutput, linearBlur, false)

	if got, plain := linearOutput.RGBAAt(2, 0).R, srgb.RGBAAt(2, 0).R; got <= plain {
		t.Fatalf("linearRGB blur center red = %d, sRGB blur = %d; linear-light result should be brighter", got, plain)
	}
	if got := linearOutput.RGBAAt(2, 0).A; got != srgb.RGBAAt(2, 0).A {
		t.Fatalf("linearRGB blur changed alpha: got %d, want %d", got, srgb.RGBAAt(2, 0).A)
	}
}


func TestSVGFilterBlendUsesConfiguredColorInterpolation(t *testing.T) {
	render := func(interpolation string) color.RGBA {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f" color-interpolation-filters="`+interpolation+`">
				<feFlood flood-color="#808080" result="gray"/>
				<feBlend in="SourceGraphic" in2="gray" mode="multiply"/>
			</filter></defs>
			<rect width="8" height="8" fill="#808080" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(src, opts)
		if err != nil { t.Fatalf("Render(%s): %v", interpolation, err) }
		return img.RGBAAt(4, 4)
	}
	srgb := render("sRGB")
	linear := render("linearRGB")
	if linear.R >= srgb.R {
		t.Fatalf("linearRGB multiply red = %d, sRGB = %d; expected linear-light result to be darker", linear.R, srgb.R)
	}
	if linear.A != 255 || srgb.A != 255 {
		t.Fatalf("blend alpha: linearRGB=%d sRGB=%d; want both opaque", linear.A, srgb.A)
	}
}


func TestSVGFilterColorMatrixUsesConfiguredColorInterpolation(t *testing.T) {
	render := func(interpolation string) color.RGBA {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f" color-interpolation-filters="`+interpolation+`">
				<feColorMatrix type="saturate" values="0"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(src, opts)
		if err != nil { t.Fatalf("Render(%s): %v", interpolation, err) }
		return img.RGBAAt(4, 4)
	}
	srgb := render("sRGB")
	linear := render("linearRGB")
	if linear.R <= srgb.R+20 {
		t.Fatalf("linearRGB grayscale red = %d, sRGB = %d; expected linear-light luminance conversion to be brighter", linear.R, srgb.R)
	}
	if linear.R != linear.G || linear.G != linear.B || srgb.R != srgb.G || srgb.G != srgb.B {
		t.Fatalf("saturation-zero output is not grayscale: linear=%#v sRGB=%#v", linear, srgb)
	}
}

func TestSVGFilterComponentTransferUsesConfiguredColorInterpolation(t *testing.T) {
	render := func(interpolation string) color.RGBA {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f" color-interpolation-filters="`+interpolation+`">
				<feComponentTransfer><feFuncR type="gamma" exponent="4"/></feComponentTransfer>
			</filter></defs>
			<rect width="8" height="8" fill="#808080" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(src, opts)
		if err != nil { t.Fatalf("Render(%s): %v", interpolation, err) }
		return img.RGBAAt(4, 4)
	}
	srgb := render("sRGB")
	linear := render("linearRGB")
	if linear.R+5 >= srgb.R {
		t.Fatalf("linearRGB gamma red = %d, sRGB = %d; expected linear-light gamma output to be darker", linear.R, srgb.R)
	}
	if linear.A != 255 || srgb.A != 255 {
		t.Fatalf("component transfer alpha: linearRGB=%d sRGB=%d; want both opaque", linear.A, srgb.A)
	}
}


// TestSVGFilterCompositeArithmeticHonorsLinearRGB verifies that arithmetic
// feComposite evaluates color channels in the inherited filter color space.
// Averaging opaque white and black is about 188 in linearRGB after conversion
// back to sRGB, versus 128 when the primitive explicitly requests sRGB.
func TestSVGFilterCompositeArithmeticHonorsLinearRGB(t *testing.T) {
	for _, tc := range []struct {
		name string
		filterAttrs string
		wantMin uint8
		wantMax uint8
	}{
		{name: "default linearRGB", wantMin: 180, wantMax: 195},
		{name: "explicit sRGB", filterAttrs: `color-interpolation-filters="sRGB"`, wantMin: 120, wantMax: 136},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
				<defs><filter id="f" ` + tc.filterAttrs + `>
					<feFlood flood-color="black" result="black"/>
					<feComposite in="SourceGraphic" in2="black" operator="arithmetic" k2="0.5" k3="0.5"/>
				</filter></defs>
				<rect width="4" height="4" fill="white" filter="url(#f)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 4, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatal(err)
			}
			got := img.RGBAAt(2, 2)
			if got.R < tc.wantMin || got.R > tc.wantMax ||
				got.G < tc.wantMin || got.G > tc.wantMax ||
				got.B < tc.wantMin || got.B > tc.wantMax || got.A < 240 {
				t.Fatalf("arithmetic composite = %#v, want opaque gray in [%d,%d]", got, tc.wantMin, tc.wantMax)
			}
		})
	}
}


func TestSVGFilterFractionalOffsetUsesConfiguredColorInterpolation(t *testing.T) {
	render := func(interpolation string) color.RGBA {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs><filter id="f" x="-2" y="-2" width="5" height="5" color-interpolation-filters="` + interpolation + `">
				<feOffset dx="0.5" dy="0"/>
			</filter></defs>
			<rect x="2" y="1" width="2" height="2" fill="white" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 4
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", interpolation, err)
		}
		return img.RGBAAt(2, 1)
	}

	srgb := render("sRGB")
	linear := render("linearRGB")
	if srgb.A == 0 || linear.A != srgb.A {
		t.Fatalf("fractional offset alpha: linearRGB=%d sRGB=%d; want matching non-zero alpha", linear.A, srgb.A)
	}
	if linear.R <= srgb.R+20 {
		t.Fatalf("linearRGB fractional offset red = %d, sRGB = %d; expected linear-light interpolation to be brighter", linear.R, srgb.R)
	}
}


func TestDisplacementMapUsesUnpremultipliedColorChannels(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 1)
	source := image.NewRGBA(bounds)
	source.SetRGBA(0, 0, color.RGBA{R: 10, A: 255})
	source.SetRGBA(1, 0, color.RGBA{R: 80, A: 255})
	source.SetRGBA(2, 0, color.RGBA{R: 160, A: 255})

	mapImage := image.NewRGBA(bounds)
	// A half-transparent saturated red is stored premultiplied as R=128.
	// The SVG R channel selector must nevertheless observe the unassociated
	// value 255 and shift the sample by +1 pixel at scale 2.
	for x := 0; x < 3; x++ {
		mapImage.SetRGBA(x, 0, color.RGBA{R: 255, A: 128})
	}

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 0, 3)
	for x, want := range []color.RGBA{
		{R: 80, A: 255},
		{R: 160, A: 255},
		{},
	} {
		if got := dst.RGBAAt(x, 0); got != want {
			t.Fatalf("displaced pixel at x=%d = %#v, want %#v", x, got, want)
		}
	}
}


func TestMorphologyLineWithDequeHandlesLongMonotonicWindows(t *testing.T) {
	const length, radius = 4096, 257
	for _, dilate := range []bool{false, true} {
		for _, increasing := range []bool{false, true} {
			src := make([]uint8, length)
			for i := range src {
				value := uint8(i % 256)
				if !increasing {
					value = 255 - value
				}
				src[i] = value
			}
			got := make([]uint8, length)
			deque := make([]int, length)
			morphologyLineWithDeque(got, src, radius, dilate, deque)
			for i := range src {
				want := uint8(0)
				if !dilate {
					want = 255
				}
				for j := i - radius; j <= i + radius; j++ {
					if j < 0 || j >= length {
						if !dilate {
							want = 0
						}
						continue
					}
					if dilate && src[j] > want {
						want = src[j]
					}
					if !dilate && src[j] < want {
						want = src[j]
					}
				}
				if got[i] != want {
					t.Fatalf("dilate=%v increasing=%v index=%d: got %d, want %d", dilate, increasing, i, got[i], want)
				}
			}
		}
	}
}


func TestOffsetRGBAFloatOverwritesTransparentDestinationPixels(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(1, 0, color.RGBA{R: 100, A: 100})
	dst := image.NewRGBA(bounds)
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		dst.SetRGBA(x, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	}

	offsetRGBAFloat(dst, src, 0, 0)
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		want := src.RGBAAt(x, 0)
		if got := dst.RGBAAt(x, 0); got != want {
			t.Fatalf("offset destination at x=%d = %#v, want %#v", x, got, want)
		}
	}
}


func TestSVGFilterDisplacementMapUsesConfiguredColorInterpolation(t *testing.T) {
	render := func(interpolation string) color.RGBA {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
			<defs><filter id="f" x="-2" y="-2" width="5" height="5" color-interpolation-filters="` + interpolation + `">
				<feFlood flood-color="#808080" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="4" xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<rect x="4" y="4" width="2" height="2" fill="white" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 10, 10
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", interpolation, err)
		}
		return img.RGBAAt(6, 6)
	}

	srgb := render("sRGB")
	linear := render("linearRGB")
	if srgb.A > 20 {
		t.Fatalf("sRGB displacement pixel = %#v, want transparent", srgb)
	}
	if linear.A < 200 || linear.R < 200 {
		t.Fatalf("linearRGB displacement pixel = %#v, want displaced opaque white", linear)
	}
}


func TestSVGFilterUserSpacePercentagesUseViewportDimensions(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="50%" y="0%" width="25%" height="100%">
			<feOffset dx="0"/>
		</filter></defs>
		<rect x="2" y="1" width="8" height="4" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(8, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("pixel inside viewport-relative filter region = %#v, want opaque blue", got)
	}
	if got := img.RGBAAt(9, 2); got.A != 0 {
		t.Fatalf("pixel outside viewport-relative filter region = %#v, want transparent", got)
	}
}


func TestSVGFilterUserSpacePercentagesRespectViewBoxOrigin(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="10 20 12 8">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="50%" y="0%" width="25%" height="100%">
			<feOffset dx="0"/>
		</filter></defs>
		<rect x="12" y="21" width="8" height="4" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(8, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("pixel inside viewBox-relative filter region = %#v, want opaque blue", got)
	}
	if got := img.RGBAAt(9, 2); got.A != 0 {
		t.Fatalf("pixel outside viewBox-relative filter region = %#v, want transparent", got)
	}
}


func TestSVGFilterUserSpacePercentagesUseViewBoxUnitsWhenScaled(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16" viewBox="0 0 12 8">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="50%" y="0%" width="25%" height="100%">
			<feOffset dx="0"/>
		</filter></defs>
		<rect x="4" y="1" width="6" height="4" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(13, 4); got.B < 240 || got.A < 240 {
		t.Fatalf("pixel inside scaled user-space filter region = %#v, want opaque blue", got)
	}
	if got := img.RGBAAt(19, 4); got.A != 0 {
		t.Fatalf("pixel outside scaled user-space filter region = %#v, want transparent", got)
	}
}


func TestSVGFilterUserSpacePercentagesUseNestedViewBoxUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16" viewBox="0 0 24 16">
		<svg x="0" y="0" width="24" height="16" viewBox="10 20 12 8">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="50%" y="0%" width="25%" height="100%">
				<feOffset dx="0"/>
			</filter></defs>
			<rect x="12" y="21" width="8" height="4" fill="blue" filter="url(#f)"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(13, 4); got.B < 240 || got.A < 240 {
		t.Fatalf("pixel inside nested viewBox filter region = %#v, want opaque blue", got)
	}
	if got := img.RGBAAt(19, 4); got.A != 0 {
		t.Fatalf("pixel outside nested viewBox filter region = %#v, want transparent", got)
	}
}


func TestSVGFilterOnNestedSVGUsesItsOwnViewBoxTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16" viewBox="0 0 24 16">
		<svg x="0" y="0" width="24" height="16" viewBox="10 20 12 8"
			filter="url(#f)">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="50%" y="0%" width="25%" height="100%">
				<feOffset dx="0"/>
			</filter></defs>
			<rect x="12" y="21" width="8" height="4" fill="blue"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(13, 4); got.B < 240 || got.A < 240 {
		t.Fatalf("pixel inside nested SVG filter region = %#v, want opaque blue", got)
	}
	if got := img.RGBAAt(19, 4); got.A != 0 {
		t.Fatalf("pixel outside nested SVG filter region = %#v, want transparent", got)
	}
}


func TestSVGFilterOnNestedSVGIsClippedToItsViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16" viewBox="0 0 32 16">
		<svg x="8" y="0" width="16" height="16" viewBox="0 0 16 16" filter="url(#f)">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="-50%" y="0%" width="200%" height="100%">
				<feFlood flood-color="red"/>
			</filter></defs>
			<rect x="0" y="0" width="16" height="16" fill="blue"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 32, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(4, 8); got.A != 0 {
		t.Fatalf("pixel outside nested SVG viewport = %#v, want transparent", got)
	}
	if got := img.RGBAAt(12, 8); got.R < 240 || got.A < 240 {
		t.Fatalf("pixel inside nested SVG viewport = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(26, 8); got.A != 0 {
		t.Fatalf("pixel beyond nested SVG viewport = %#v, want transparent", got)
	}
}


func TestSVGFilterOnNestedSVGHonorsOverflowVisible(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16" viewBox="0 0 32 16">
		<svg x="8" y="0" width="16" height="16" viewBox="0 0 16 16"
			overflow="visible" filter="url(#f)">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="-50%" y="0%" width="200%" height="100%">
				<feFlood flood-color="red"/>
			</filter></defs>
			<rect x="0" y="0" width="16" height="16" fill="blue"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 32, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(4, 8); got.R < 240 || got.A < 240 {
		t.Fatalf("pixel outside nested SVG viewport with overflow visible = %#v, want opaque red", got)
	}
}


func TestSVGFilterOnTransformedNestedSVGIsClippedInParentCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16" viewBox="0 0 40 16">
		<svg x="8" y="0" width="16" height="16" viewBox="0 0 16 16"
			transform="translate(4 0)" filter="url(#f)">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="-50%" y="0%" width="200%" height="100%">
				<feFlood flood-color="red"/>
			</filter></defs>
			<rect x="0" y="0" width="16" height="16" fill="blue"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(10, 8); got.A != 0 {
		t.Fatalf("pixel before transformed nested SVG viewport = %#v, want transparent", got)
	}
	if got := img.RGBAAt(14, 8); got.R < 240 || got.A < 240 {
		t.Fatalf("pixel inside transformed nested SVG viewport = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(29, 8); got.A != 0 {
		t.Fatalf("pixel after transformed nested SVG viewport = %#v, want transparent", got)
	}
}


func TestSVGFilterOnNestedSVGPreserveAspectRatioViewportClip(t *testing.T) {
	for _, tc := range []struct {
		name string
		preserve string
	}{
		{name: "meet", preserve: "xMidYMid meet"},
		{name: "slice", preserve: "xMidYMid slice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
				<svg x="8" y="4" width="16" height="8" viewBox="0 0 16 16"
					preserveAspectRatio="` + tc.preserve + `" filter="url(#f)">
					<defs><filter id="f" filterUnits="userSpaceOnUse" x="-50%" y="-50%" width="200%" height="200%">
						<feFlood flood-color="red"/>
					</filter></defs>
					<rect x="0" y="0" width="16" height="16" fill="blue"/>
				</svg>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 40, 24
			img, err := Render(src, opts)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range []struct{x, y int}{{6, 8}, {26, 8}, {16, 2}, {16, 14}} {
				if got := img.RGBAAt(p.x, p.y); got.A != 0 {
					t.Errorf("pixel outside %s nested viewport at (%d,%d) = %#v, want transparent", tc.name, p.x, p.y, got)
				}
			}
			if got := img.RGBAAt(16, 8); got.R < 240 || got.A < 240 {
				t.Fatalf("pixel inside %s nested viewport = %#v, want opaque red", tc.name, got)
			}
		})
	}
}


func TestSVGFilterOnRotatedNestedSVGIsClippedToTransformedViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24" viewBox="0 0 32 24">
		<svg x="8" y="4" width="16" height="8" viewBox="0 0 16 8"
			transform="rotate(90 16 8)" filter="url(#f)">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="-50%" y="-100%" width="200%" height="300%">
				<feFlood flood-color="red"/>
			</filter></defs>
			<rect x="0" y="0" width="16" height="8" fill="blue"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 32, 24
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []struct{x, y int}{{10, 8}, {22, 8}, {16, 17}} {
		if got := img.RGBAAt(p.x, p.y); got.A != 0 {
			t.Errorf("pixel outside rotated nested SVG viewport at (%d,%d) = %#v, want transparent", p.x, p.y, got)
		}
	}
	for _, p := range []struct{x, y int}{{16, 2}, {16, 8}, {16, 14}} {
		if got := img.RGBAAt(p.x, p.y); got.R < 240 || got.A < 240 {
			t.Errorf("pixel inside rotated nested SVG viewport at (%d,%d) = %#v, want opaque red", p.x, p.y, got)
		}
	}
}


func TestSVGFilterOnNonUniformlyScaledNestedSVGIsClippedToViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="24" viewBox="0 0 48 24">
		<svg x="8" y="4" width="16" height="8" viewBox="0 0 16 8"
			transform="scale(1.5 0.5)" filter="url(#f)">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="-50%" y="-100%" width="200%" height="300%">
				<feFlood flood-color="red"/>
			</filter></defs>
			<rect x="0" y="0" width="16" height="8" fill="blue"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 48, 24
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []struct{x, y int}{{10, 4}, {37, 4}, {16, 8}} {
		if got := img.RGBAAt(p.x, p.y); got.A != 0 {
			t.Errorf("pixel outside non-uniformly scaled nested SVG viewport at (%d,%d) = %#v, want transparent", p.x, p.y, got)
		}
	}
	if got := img.RGBAAt(20, 3); got.R < 240 || got.A < 240 {
		t.Fatalf("pixel inside non-uniformly scaled nested SVG viewport = %#v, want opaque red", got)
	}
}


// TestSVGFilterOnSkewedNestedSVGIsClippedToTransformedViewport verifies
// that nested viewport clipping follows the full affine transform rather
// than an axis-aligned approximation when the viewport is skewed.
func TestSVGFilterOnSkewedNestedSVGIsClippedToTransformedViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="24" viewBox="0 0 48 24">
		<svg x="8" y="4" width="16" height="8" viewBox="0 0 16 8"
			transform="skewX(45)" filter="url(#f)">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="-100%" y="-100%" width="300%" height="300%">
				<feFlood flood-color="red"/>
			</filter></defs>
			<rect x="0" y="0" width="16" height="8" fill="blue"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 48, 24
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []struct{x, y int}{{10, 8}, {38, 8}, {30, 4}} {
		if got := img.RGBAAt(p.x, p.y); got.A != 0 {
			t.Errorf("pixel outside skewed nested SVG viewport at (%d,%d) = %#v, want transparent", p.x, p.y, got)
		}
	}
	if got := img.RGBAAt(20, 8); got.R < 240 || got.A < 240 {
		t.Fatalf("pixel inside skewed nested SVG viewport = %#v, want opaque red", got)
	}
}


func TestSVGFilterImageDecodeReservesAndReleasesTemporaryPixels(t *testing.T) {
	var encoded bytes.Buffer
	fixture := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if err := png.Encode(&encoded, fixture); err != nil {
		t.Fatal(err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeFilterImageDataURI(href, budget)
	if err != nil {
		t.Fatal(err)
	}
	if img == nil {
		t.Fatal("decoded image is nil")
	}
	if got, want := budget.usedPixels, int64(4); got != want {
		t.Fatalf("reserved pixels = %d, want %d", got, want)
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestSVGFilterImageDecodeHonorsRemainingTemporaryPixelBudget(t *testing.T) {
	var encoded bytes.Buffer
	fixture := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if err := png.Encode(&encoded, fixture); err != nil {
		t.Fatal(err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels - 3}
	img, release, err := decodeFilterImageDataURI(href, budget)
	if err == nil {
		release()
		t.Fatalf("decoded image %v despite insufficient temporary pixel budget", img)
	}
	if img != nil || release != nil {
		t.Fatalf("failed decode returned image %v or release callback %v", img, release != nil)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-3; got != want {
		t.Fatalf("reserved pixels after rejected decode = %d, want %d", got, want)
	}
}

func TestSVGFilterImageDecodeRejectsNilTemporaryPixelBudget(t *testing.T) {
	_, release, err := decodeFilterImageDataURI("data:image/png;base64,AAAA", nil)
	if err == nil || err.Error() != "nil temporary surface budget for SVG feImage" {
		t.Fatalf("decode error = %v, want nil budget error", err)
	}
	if release != nil {
		t.Fatal("decode returned release callback for nil budget")
	}
}


func TestSVGFilterImageDecodeReleasesTemporaryPixelsAfterDecodeFailure(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	// Keep the PNG signature and IHDR so DecodeConfig succeeds, but omit
	// image data so the full decoder fails after the budget has been reserved.
	truncated := encoded.Bytes()[:33]
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(truncated)
	budget := &temporarySurfaceBudget{}

	img, release, err := decodeFilterImageDataURI(href, budget)
	if err == nil {
		if release != nil {
			release()
		}
		t.Fatalf("decoded truncated image %v without an error", img)
	}
	if img != nil || release != nil {
		t.Fatalf("failed decode returned image %v or release callback %v", img, release != nil)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("reserved pixels after failed decode = %d, want 0", budget.usedPixels)
	}
}

func TestSVGFilterPrimitiveLimitReleasesAllTemporarySurfaces(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	children := make([]*svgNode, 33)
	for i := range children {
		children[i] = &svgNode{name: "feFlood", attrs: map[string]string{"flood-color": "red"}}
	}
	filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: children}
	node := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	budget := &temporarySurfaceBudget{}

	err := applySVGFilter(dst, node, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("filter error = %v, want ErrDocumentTooComplex", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after primitive limit = %d, want 0", budget.usedPixels)
	}
}

func TestSVGFilterDropShadowRestoresBudgetWhenIntermediateAllocationFails(t *testing.T) {
	for _, tc := range []struct {
		name string
		initialUsed int64
	}{
		{name: "alpha surface", initialUsed: maxTemporarySurfacePixels - 8},
		{name: "blur scratch surface", initialUsed: maxTemporarySurfacePixels - 15},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: []*svgNode{
				{name: "feDropShadow", attrs: map[string]string{"stdDeviation": "1"}},
			}}
			node := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
			parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
			budget := &temporarySurfaceBudget{usedPixels: tc.initialUsed}

			err := applySVGFilter(dst, node, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f")
			if !errors.Is(err, ErrTemporaryPixelLimit) {
				t.Fatalf("filter error = %v, want ErrTemporaryPixelLimit", err)
			}
			if budget.usedPixels != tc.initialUsed {
				t.Fatalf("temporary pixel budget after failed allocation = %d, want restored value %d", budget.usedPixels, tc.initialUsed)
			}
		})
	}
}

func TestSVGFilterLinearRGBInputAllocationFailureRestoresBudget(t *testing.T) {
	for _, primitive := range []string{"feGaussianBlur", "feColorMatrix"} {
		t.Run(primitive, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			attrs := map[string]string{}
			if primitive == "feGaussianBlur" {
				attrs["stdDeviation"] = "1"
			} else {
				attrs["type"] = "saturate"
				attrs["values"] = "0.5"
			}
			filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f", "color-interpolation-filters": "linearRGB"}, children: []*svgNode{
				{name: primitive, attrs: attrs},
			}}
			node := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
			parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
			initialUsed := maxTemporarySurfacePixels - 7
			budget := &temporarySurfaceBudget{usedPixels: initialUsed}

			err := applySVGFilter(dst, node, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f")
			if !errors.Is(err, ErrTemporaryPixelLimit) {
				t.Fatalf("filter error = %v, want ErrTemporaryPixelLimit", err)
			}
			if budget.usedPixels != initialUsed {
				t.Fatalf("temporary pixel budget after failed LinearRGB input allocation = %d, want %d", budget.usedPixels, initialUsed)
			}
		})
	}
}

func TestSVGFilterDisplacementMapLinearRGBAllocationFailuresRestoreBudget(t *testing.T) {
	for _, tc := range []struct {
		name string
		initialUsed int64
	}{
		{name: "second converted input", initialUsed: maxTemporarySurfacePixels - 15},
		{name: "output surface", initialUsed: maxTemporarySurfacePixels - 19},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f", "color-interpolation-filters": "linearRGB"}, children: []*svgNode{
				{name: "feFlood", attrs: map[string]string{"flood-color": "#808080", "result": "map"}},
				{name: "feDisplacementMap", attrs: map[string]string{"in": "SourceGraphic", "in2": "map", "scale": "1"}},
			}}
			node := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
			parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
			budget := &temporarySurfaceBudget{usedPixels: tc.initialUsed}

			err := applySVGFilter(dst, node, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f")
			if !errors.Is(err, ErrTemporaryPixelLimit) {
				t.Fatalf("filter error = %v, want ErrTemporaryPixelLimit", err)
			}
			if budget.usedPixels != tc.initialUsed {
				t.Fatalf("temporary pixel budget after failed displacement allocation = %d, want %d", budget.usedPixels, tc.initialUsed)
			}
		})
	}
}

func TestSVGFilterLinearRGBBlendAndCompositeAllocationFailuresRestoreBudget(t *testing.T) {
	for _, primitive := range []string{"feBlend", "feComposite"} {
		for _, tc := range []struct {
			name string
			initialUsed int64
		}{
			{name: "first converted input", initialUsed: maxTemporarySurfacePixels - 11},
			{name: "second converted input", initialUsed: maxTemporarySurfacePixels - 15},
			{name: "output surface", initialUsed: maxTemporarySurfacePixels - 19},
		} {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
				attrs := map[string]string{"in": "SourceGraphic", "in2": "map"}
				if primitive == "feBlend" {
					attrs["mode"] = "multiply"
				} else {
					attrs["operator"] = "over"
				}
				filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f", "color-interpolation-filters": "linearRGB"}, children: []*svgNode{
					{name: "feFlood", attrs: map[string]string{"flood-color": "#808080", "result": "map"}},
					{name: primitive, attrs: attrs},
				}}
				node := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
				parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
				budget := &temporarySurfaceBudget{usedPixels: tc.initialUsed}

				err := applySVGFilter(dst, node, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f")
				if !errors.Is(err, ErrTemporaryPixelLimit) {
					t.Fatalf("filter error = %v, want ErrTemporaryPixelLimit", err)
				}
				if budget.usedPixels != tc.initialUsed {
					t.Fatalf("temporary pixel budget after failed %s allocation = %d, want %d", tc.name, budget.usedPixels, tc.initialUsed)
				}
			})
		}
	}
}

func TestSVGFilterLinearRGBConvolveAndMorphologyAllocationFailuresRestoreBudget(t *testing.T) {
	for _, primitive := range []string{"feConvolveMatrix", "feMorphology"} {
		cases := []struct {
			name string
			initialUsed int64
		}{
			{name: "converted input", initialUsed: maxTemporarySurfacePixels - 11},
			{name: "output surface", initialUsed: maxTemporarySurfacePixels - 15},
		}
		if primitive == "feMorphology" {
			cases = append(cases, struct {
				name string
				initialUsed int64
			}{name: "scratch surface", initialUsed: maxTemporarySurfacePixels - 19})
		}
		for _, tc := range cases {
			t.Run(primitive+"/"+tc.name, func(t *testing.T) {
				dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
				attrs := map[string]string{}
				if primitive == "feConvolveMatrix" {
					attrs["order"] = "1"
					attrs["kernelMatrix"] = "1"
				} else {
					attrs["operator"] = "dilate"
					attrs["radius"] = "1"
				}
				filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f", "color-interpolation-filters": "linearRGB"}, children: []*svgNode{
					{name: "feFlood", attrs: map[string]string{"flood-color": "#808080"}},
					{name: primitive, attrs: attrs},
				}}
				node := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
				parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
				budget := &temporarySurfaceBudget{usedPixels: tc.initialUsed}

				err := applySVGFilter(dst, node, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f")
				if !errors.Is(err, ErrTemporaryPixelLimit) {
					t.Fatalf("filter error = %v, want ErrTemporaryPixelLimit", err)
				}
				if budget.usedPixels != tc.initialUsed {
					t.Fatalf("temporary pixel budget after failed %s allocation = %d, want %d", tc.name, budget.usedPixels, tc.initialUsed)
				}
			})
		}
	}
}

func TestSVGFilterFailureReleasesNamedResultsAndSourceAlpha(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"flood-color": "red", "result": "first"}},
		{name: "feOffset", attrs: map[string]string{"in": "SourceAlpha", "dx": "1", "result": "second"}},
		{name: "feOffset", attrs: map[string]string{"in": "missing", "dx": "1"}},
	}}
	node := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	budget := &temporarySurfaceBudget{}

	err := applySVGFilter(dst, node, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f")
	if err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("filter error = %v, want unresolved named input error", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after failed filter = %d, want 0; named results and SourceAlpha must be released", budget.usedPixels)
	}
}

func TestSVGFilterImageDataURIAllocationAndDrawFailuresRestoreBudget(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	for _, tc := range []struct {
		name string
		initialUsed int64
		preserveAspectRatio string
		wantErr error
	}{
		{name: "output allocation", initialUsed: maxTemporarySurfacePixels - 11, wantErr: ErrTemporaryPixelLimit},
		{name: "raster draw", preserveAspectRatio: "invalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: []*svgNode{
				{name: "feImage", attrs: map[string]string{"href": href, "preserveAspectRatio": tc.preserveAspectRatio}},
			}}
			node := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
			parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
			budget := &temporarySurfaceBudget{usedPixels: tc.initialUsed}

			err := applySVGFilter(dst, node, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f")
			if err == nil {
				t.Fatal("expected feImage failure")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("filter error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr == nil && !strings.Contains(err.Error(), "preserveAspectRatio") {
				t.Fatalf("filter error = %v, want preserveAspectRatio error", err)
			}
			if budget.usedPixels != tc.initialUsed {
				t.Fatalf("temporary pixel budget after failure = %d, want %d", budget.usedPixels, tc.initialUsed)
			}
		})
	}
}

func TestSVGFilterImageDecodeRejectsMalformedDataURIsWithoutReservingPixels(t *testing.T) {
	for _, tc := range []struct {
		name string
		uri  string
	}{
		{name: "missing comma", uri: "data:image/png;base64"},
		{name: "missing base64 marker", uri: "data:image/png,AAAA"},
		{name: "unsupported MIME", uri: "data:image/webp;base64,AAAA"},
		{name: "invalid base64", uri: "data:image/png;base64,%%%"},
		{name: "MIME format mismatch", uri: "data:image/jpeg;base64,iVBORw0KGgo="},
		{name: "truncated image header", uri: "data:image/png;base64,AAAA"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			img, release, err := decodeFilterImageDataURI(tc.uri, budget)
			if err == nil {
				if release != nil {
					release()
				}
				t.Fatalf("decoded malformed URI to %T without error", img)
			}
			if img != nil || release != nil {
				t.Fatalf("failed decode returned image %T or release callback %v", img, release != nil)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixel budget after rejected URI = %d, want 0", budget.usedPixels)
			}
		})
	}
}

func FuzzDecodeFilterImageDataURI(f *testing.F) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		f.Fatal(err)
	}
	validURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	for _, seed := range []string{
		validURI,
		"",
		"data:image/png;base64,",
		"data:image/png;base64,%%%%",
		"data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes()),
		"data:image/svg+xml;base64,PHN2Zy8+",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, uri string) {
		budget := &temporarySurfaceBudget{}
		img, release, err := decodeFilterImageDataURI(uri, budget)
		if err != nil {
			if img != nil || release != nil {
				t.Fatalf("failed decode returned image %T or release callback %v", img, release != nil)
			}
			if budget.usedPixels != 0 {
				t.Fatalf("failed decode retained %d temporary pixels", budget.usedPixels)
			}
			return
		}
		if img == nil || release == nil {
			t.Fatalf("successful decode returned image %T and release callback %v", img, release != nil)
		}
		if budget.usedPixels <= 0 {
			t.Fatalf("successful decode reserved %d temporary pixels", budget.usedPixels)
		}
		release()
		if budget.usedPixels != 0 {
			t.Fatalf("temporary pixel budget after release = %d, want 0", budget.usedPixels)
		}
	})
}


// Internal SVG feImage fragment references must be clipped to the
// primitive subregion just like raster-backed feImage inputs.
func TestSVGFilterImageFragmentUsesPrimitiveRegion(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<rect id="source" x="2" y="2" width="7" height="6" fill="blue"/>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="10" primitiveUnits="userSpaceOnUse">
				<feImage href="#source" x="4" y="3" width="3" height="4"/>
			</filter>
		</defs>
		<rect width="12" height="10" fill="none" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(5, 4); got.B < 240 || got.A < 240 {
		t.Fatalf("pixel inside feImage primitive region = %#v, want opaque blue", got)
	}
	for _, point := range []struct{x, y int}{
		{3, 4}, // source content left of the primitive region
		{7, 4}, // source content right of the primitive region
		{5, 2}, // source content above the primitive region
		{5, 7}, // source content below the primitive region
	} {
		if got := img.RGBAAt(point.x, point.y); got.A != 0 {
			t.Errorf("pixel outside feImage primitive region at (%d,%d) = %#v, want transparent", point.x, point.y, got)
		}
	}
}

func TestSVGFilterImageRasterPreserveAspectRatioSliceAndNone(t *testing.T) {
	var encoded bytes.Buffer
	fixture := image.NewRGBA(image.Rect(0, 0, 2, 1))
	fixture.Set(0, 0, color.RGBA{R: 255, A: 255})
	fixture.Set(1, 0, color.RGBA{G: 255, A: 255})
	if err := png.Encode(&encoded, fixture); err != nil {
		t.Fatal(err)
	}
	href := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())

	for _, tc := range []struct {
		name, preserve string
	}{
		{name: "slice", preserve: "xMidYMid slice"},
		{name: "none", preserve: "none"},
		{name: "top-left meet", preserve: "xMinYMin meet"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
					<feImage href="` + href + `" x="2" y="2" width="4" height="4" preserveAspectRatio="` + tc.preserve + `"/>
				</filter></defs><rect width="8" height="8" fill="none" filter="url(#f)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			img, err := Render(src, opts)
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(2, 2); got.A < 240 {
				t.Fatalf("top-left pixel for preserveAspectRatio=%q = %#v, want opaque", tc.preserve, got)
			}
			if got := img.RGBAAt(1, 2); got.A != 0 {
				t.Fatalf("pixel outside feImage region = %#v, want transparent", got)
			}
		})
	}
}

func TestParseComponentTransferRejectsEmptyTableValueEntries(t *testing.T) {
	for _, raw := range []string{",0 1", "0 1,", "0,,1", "0, ,1"} {
		t.Run(raw, func(t *testing.T) {
			node := &svgNode{name: "feFuncR", attrs: map[string]string{"type": "table", "tableValues": raw}}
			if _, err := parseComponentTransferFunction(node); err == nil {
				t.Fatalf("tableValues %q should be rejected", raw)
			}
		})
	}
}

func TestParseComponentTransferAcceptsCommaWhitespaceTableValues(t *testing.T) {
	for _, raw := range []string{"0,1", "0, 1", "0 ,1", "0 , 1", "0  1"} {
		t.Run(raw, func(t *testing.T) {
			node := &svgNode{name: "feFuncR", attrs: map[string]string{"type": "table", "tableValues": raw}}
			fn, err := parseComponentTransferFunction(node)
			if err != nil { t.Fatalf("parseComponentTransferFunction() error = %v", err) }
			if len(fn.values) != 2 || fn.values[0] != 0 || fn.values[1] != 1 {
				t.Fatalf("parsed values = %v, want [0 1]", fn.values)
			}
		})
	}
}

func TestParseConvolveMatrixRejectsMalformedCommaSeparatedKernelValues(t *testing.T) {
	for _, raw := range []string{
		",1 0 0 1",
		"1 0 0 1,",
		"1,,0 0 1",
		"1, ,0 1",
	} {
		t.Run(raw, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": "2", "kernelMatrix": raw,
			}}
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node); err == nil {
				t.Fatalf("kernelMatrix %q should be rejected", raw)
			}
		})
	}
}

func TestParseConvolveMatrixAcceptsCommaWhitespaceKernelValues(t *testing.T) {
	for _, raw := range []string{"1,0,0,1", "1, 0, 0, 1", "1 ,0 , 0,1", "1  0, 0 1"} {
		t.Run(raw, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": "2", "kernelMatrix": raw,
			}}
			kernel, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node)
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			if !reflect.DeepEqual(kernel, []float64{1, 0, 0, 1}) {
				t.Fatalf("kernel = %v, want [1 0 0 1]", kernel)
			}
		})
	}
}


func FuzzParseConvolveMatrix(f *testing.F) {
	for _, seed := range [][8]string{
		{"", "0 0 0 0 1 0 0 0 0", "", "", "", "", "", ""},
		{"2", "1,0,0,1", "1", "0", "0", "0", "duplicate", "false"},
		{"3 2", "1 0 0 1 1 0", "0", "0.5", "1", "0", "wrap", "true"},
		{"9 9", strings.Repeat("1 ", 81), "1", "0", "4", "4", "none", "false"},
		{"2", ",1 0 0 1,", "", "", "", "", "", ""},
	} {
		f.Add(seed[0], seed[1], seed[2], seed[3], seed[4], seed[5], seed[6], seed[7])
	}

	f.Fuzz(func(t *testing.T, order, kernelMatrix, divisor, bias, targetX, targetY, edgeMode, preserveAlpha string) {
		node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
			"order": order,
			"kernelMatrix": kernelMatrix,
			"divisor": divisor,
			"bias": bias,
			"targetX": targetX,
			"targetY": targetY,
			"edgeMode": edgeMode,
			"preserveAlpha": preserveAlpha,
		}}
		values, columns, rows, parsedDivisor, parsedBias, parsedTargetX, parsedTargetY, _, _, err := parseConvolveMatrix(node)
		if err != nil {
			return
		}
		if columns < 1 || columns > 9 || rows < 1 || rows > 9 {
			t.Fatalf("successful parse returned invalid dimensions %dx%d", columns, rows)
		}
		if len(values) != columns*rows {
			t.Fatalf("successful parse returned %d kernel values for %dx%d matrix", len(values), columns, rows)
		}
		if parsedDivisor == 0 || math.IsNaN(parsedDivisor) || math.IsInf(parsedDivisor, 0) {
			t.Fatalf("successful parse returned invalid divisor %v", parsedDivisor)
		}
		if math.IsNaN(parsedBias) || math.IsInf(parsedBias, 0) {
			t.Fatalf("successful parse returned invalid bias %v", parsedBias)
		}
		if parsedTargetX < 0 || parsedTargetX >= columns || parsedTargetY < 0 || parsedTargetY >= rows {
			t.Fatalf("successful parse returned out-of-range target (%d,%d) for %dx%d matrix", parsedTargetX, parsedTargetY, columns, rows)
		}
		for i, value := range values {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				t.Fatalf("successful parse returned non-finite kernel value at %d: %v", i, value)
			}
		}
	})
}


func TestParseConvolveMatrixOrderAcceptsCommaWhitespace(t *testing.T) {
	for _, raw := range []string{"2,3", "2, 3", "2 ,3", "2 , 3"} {
		t.Run(raw, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": raw, "kernelMatrix": "1 0 0 0 1 0",
			}}
			_, columns, rows, _, _, _, _, _, _, err := parseConvolveMatrix(node)
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			if columns != 2 || rows != 3 {
				t.Fatalf("parsed order = %dx%d, want 2x3", columns, rows)
			}
		})
	}
}

func TestParseConvolveMatrixOrderRejectsMalformedCommaSeparators(t *testing.T) {
	for _, raw := range []string{",2 3", "2 3,", "2,,3", "2, ,3"} {
		t.Run(raw, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": raw, "kernelMatrix": "1 0 0 0 1 0",
			}}
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node); err == nil {
				t.Fatalf("order %q should be rejected", raw)
			}
		})
	}
}


func TestParseConvolveMatrixRejectsNonSVGNumericForms(t *testing.T) {
	for _, tc := range []struct {
		name, attribute, value string
	}{
		{name: "hex kernel", attribute: "kernelMatrix", value: "0x1p0 0 0 1"},
		{name: "underscore kernel", attribute: "kernelMatrix", value: "1_0 0 0 1"},
		{name: "hex divisor", attribute: "divisor", value: "0x1p1"},
		{name: "underscore divisor", attribute: "divisor", value: "1_0"},
		{name: "hex bias", attribute: "bias", value: "0x1p-1"},
		{name: "underscore bias", attribute: "bias", value: "1_0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{"order": "2", "kernelMatrix": "1 0 0 1"}
			attrs[tc.attribute] = tc.value
			if tc.attribute == "kernelMatrix" {
				attrs["kernelMatrix"] = tc.value
			}
			node := &svgNode{name: "feConvolveMatrix", attrs: attrs}
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node); err == nil {
				t.Fatalf("%s value %q should be rejected", tc.attribute, tc.value)
			}
		})
	}
}

func TestParseConvolveMatrixAcceptsSVGDecimalNumberForms(t *testing.T) {
	node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
		"order": "2", "kernelMatrix": "+1. .5 1e-1 -0.25",
		"divisor": "1e+0", "bias": ".5",
	}}
	kernel, _, _, divisor, bias, _, _, _, _, err := parseConvolveMatrix(node)
	if err != nil {
		t.Fatalf("parseConvolveMatrix() error = %v", err)
	}
	want := []float64{1, .5, .1, -.25}
	if !reflect.DeepEqual(kernel, want) {
		t.Fatalf("kernel = %v, want %v", kernel, want)
	}
	if divisor != 1 || bias != .5 {
		t.Fatalf("divisor/bias = %v/%v, want 1/0.5", divisor, bias)
	}
}


func TestConvolveMatrixPreserveAlphaKeepsEachSourceAlpha(t *testing.T) {
	bounds := image.Rect(-2, 5, 1, 6)
	src := image.NewRGBA(bounds)
	alphas := []uint8{32, 96, 192}
	for x, alpha := range alphas {
		src.SetRGBA(bounds.Min.X+x, bounds.Min.Y, color.RGBA{
			R: alpha / 2, G: alpha / 3, B: alpha / 4, A: alpha,
		})
	}

	preserved := image.NewRGBA(bounds)
	convolveMatrixRGBA(preserved, src, []float64{0}, 1, 1, 1, 0.25, 0, 0, "duplicate", true)
	convolved := image.NewRGBA(bounds)
	convolveMatrixRGBA(convolved, src, []float64{0}, 1, 1, 1, 0.25, 0, 0, "duplicate", false)

	for x, wantAlpha := range alphas {
		point := image.Pt(bounds.Min.X+x, bounds.Min.Y)
		gotPreserved := preserved.RGBAAt(point.X, point.Y)
		if gotPreserved.A != wantAlpha {
			t.Errorf("preserveAlpha pixel %d alpha = %d, want original alpha %d", x, gotPreserved.A, wantAlpha)
		}
		if gotPreserved.R > gotPreserved.A || gotPreserved.G > gotPreserved.A || gotPreserved.B > gotPreserved.A {
			t.Errorf("preserveAlpha pixel %d is not premultiplied: %#v", x, gotPreserved)
		}

		gotConvolved := convolved.RGBAAt(point.X, point.Y)
		if gotConvolved.A != 64 {
			t.Errorf("convolved pixel %d alpha = %d, want 64 after bias", x, gotConvolved.A)
		}
		if gotConvolved.R > gotConvolved.A || gotConvolved.G > gotConvolved.A || gotConvolved.B > gotConvolved.A {
			t.Errorf("convolved pixel %d is not premultiplied: %#v", x, gotConvolved)
		}
	}
}

func TestSharedFilterKeepsSourceGraphicIsolatedPerElement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs><filter id="shared"><feOffset dx="2" dy="1"/></filter></defs>
		<rect x="1" y="1" width="2" height="2" fill="red" filter="url(#shared)"/>
		<rect x="8" y="1" width="2" height="2" fill="blue" filter="url(#shared)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8

	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	red := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
	if red.R < 200 || red.G > 30 || red.B > 30 || red.A < 240 {
		t.Fatalf("first filtered element = %#v, want opaque red", red)
	}
	blue := color.NRGBAModel.Convert(img.At(11, 2)).(color.NRGBA)
	if blue.B < 200 || blue.R > 30 || blue.G > 30 || blue.A < 240 {
		t.Fatalf("second filtered element = %#v, want opaque blue", blue)
	}
	for _, point := range [][2]int{{2, 2}, {9, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("source graphic leaked at %v: %#v", point, got)
		}
	}
}


func TestSVGFilterFeImagePresentEmptyHrefDoesNotUseXLinkFallback(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "4", "height": "4"}}
	filter := &svgNode{name: "filter", children: []*svgNode{{
		name: "feImage",
		attrs: map[string]string{"href": "", "xlink:href": "#legacy"},
	}}}
	ids := map[string]*svgNode{
		"legacy": {name: "rect", attrs: map[string]string{"width": "4", "height": "4", "fill": "red"}},
		"f": filter,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	budget := &temporarySurfaceBudget{}
	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil, ids, nil, nil, budget, "f")
	if err == nil {
		t.Fatal("feImage with an explicitly empty SVG2 href must not fall back to xlink:href")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixel budget after rejected empty href = %d, want 0", budget.usedPixels)
	}
}

// Consolidated from filter_primitive_empty_in2_region_test.go
func TestFilterPrimitiveMultiInputEmptyNamedIn2KeepsCurrentRegion(t *testing.T) {
	current := image.Rect(2, 3, 5, 7)
	filterRegion := image.Rect(0, 0, 10, 10)
	named := map[string]image.Rectangle{"empty": image.Rectangle{}}
	for _, name := range []string{"feBlend", "feComposite", "feDisplacementMap"} {
		t.Run(name, func(t *testing.T) {
			primitive := &svgNode{name: name, attrs: map[string]string{"in2": "empty"}}
			if got := filterPrimitiveInputRegion(primitive, current, filterRegion, named); got != current {
				t.Fatalf("region with empty named in2 = %v, want current region %v", got, current)
			}
		})
	}
}

// Consolidated from filter_convolve_named_result_chain_render_test.go
func TestSVGConvolveMatrixNamedResultSurvivesInterveningPrimitive(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="5">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feConvolveMatrix order="1" kernelMatrix="1" result="convolved"/>
			<feFlood flood-color="blue" result="intervening"/>
			<feConvolveMatrix in="convolved" order="1" kernelMatrix="1"/>
		</filter></defs>
		<rect width="5" height="5" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 5})
	if err != nil { t.Fatalf("Render(): %v", err) }
	got := img.RGBAAt(2, 2)
	if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
		t.Fatalf("named convolve result chain pixel = %#v, want opaque red from earlier named result", got)
	}
}

// Consolidated from filter_composite_arithmetic_default_coefficients_render_test.go
func TestSVGCompositeArithmeticOmittedCoefficientsDefaultToZero(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs><filter id="arithmetic-zero-defaults" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="2" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="blue" result="backdrop"/>
			<feComposite operator="arithmetic"/>
		</filter></defs>
		<rect width="3" height="2" fill="red" filter="url(#arithmetic-zero-defaults)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 3, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("pixel (%d,%d) = %#v, want transparent output when k1-k4 are omitted", x, y, got)
			}
		}
	}
}

// Consolidated from filter_composite_first_primitive_omitted_in2_render_test.go
func TestSVGCompositeFirstPrimitiveOmittedIn2DefaultsToSourceGraphic(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs><filter id="composite-first-default" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="2" color-interpolation-filters="sRGB">
			<feComposite in="SourceGraphic" operator="in"/>
		</filter></defs>
		<rect width="3" height="2" fill="red" filter="url(#composite-first-default)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 2})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want opaque red from SourceGraphic used as default in2", x, y, got)
			}
		}
	}
}

// Consolidated from filter_morphology_2d_render_test.go
func TestSVGFilterMorphologyDilateUsesIndependentHorizontalAndVerticalRadii(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
		<defs>
			<filter id="morph" x="0" y="0" width="7" height="7" filterUnits="userSpaceOnUse">
				<feMorphology operator="dilate" radius="1 2"/>
			</filter>
		</defs>
		<rect x="3" y="3" width="1" height="1" fill="red" filter="url(#morph)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 7, 7
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }

	for y := 0; y < 7; y++ {
		for x := 0; x < 7; x++ {
			wantAlpha := uint8(0)
			if x >= 2 && x <= 4 && y >= 1 && y <= 5 { wantAlpha = 255 }
			if got := img.RGBAAt(x, y); got.A != wantAlpha {
				t.Errorf("dilate pixel at (%d,%d) = %#v, want alpha %d for radius 1 2", x, y, got, wantAlpha)
			}
		}
	}
}

// Consolidated from filter_convolve_target_render_test.go
func TestSVGConvolveMatrixUsesTargetAndNoneEdgeMode(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="shift">
				<feConvolveMatrix order="3 1" kernelMatrix="1 0 0"
					targetX="1" targetY="0" edgeMode="none"/>
			</filter>
		</defs>
		<g filter="url(#shift)">
			<rect x="0" y="0" width="1" height="1" fill="#0a0a0a"/>
			<rect x="1" y="0" width="1" height="1" fill="#141414"/>
			<rect x="2" y="0" width="1" height="1" fill="#1e1e1e"/>
		</g>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 3, 1
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	for x, want := range []uint8{0, 10, 20} {
		got := img.RGBAAt(x, 0)
		if got.R != want || got.G != want || got.B != want {
			t.Errorf("pixel at x=%d = %#v, want grayscale %d", x, got, want)
		}
	}
}

// Consolidated from filter_feimage_percent_encoded_fragment_render_test.go
func TestSVGFilterFeImagePercentEncodedFragmentRenders(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<symbol id="source-shape" viewBox="0 0 4 4">
				<rect width="4" height="4" fill="#ff0000"/>
			</symbol>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<feImage href="#source%2Dshape" x="0" y="0" width="4" height="4"/>
			</filter>
		</defs>
		<rect width="4" height="4" fill="#0000ff" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 4, Height: 4})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A == 0 {
		t.Fatalf("encoded feImage fragment pixel = %#v, want opaque red", got)
	}
}

// Consolidated from filter_convolve_kernel_unit_length_viewport_render_test.go
func TestSVGConvolveKernelUnitLengthFractionalSpacingAtViewportEdge(t *testing.T) {
	render := func(edgeMode string) byte {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
			<defs><filter id="f">
				<feConvolveMatrix order="2 1" kernelMatrix="0 1"
					targetX="0" targetY="0" kernelUnitLength="1.5"
					edgeMode="` + edgeMode + `"/>
			</filter></defs>
			<rect width="5" height="1" fill="#646464" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 5, 1
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(edgeMode=%q): %v", edgeMode, err)
		}
		return img.RGBAAt(4, 0).A
	}
	if got := render("duplicate"); got != 255 {
		t.Errorf("duplicate edge alpha = %d, want 255", got)
	}
	if got := render("none"); got != 0 {
		t.Errorf("none edge alpha = %d, want 0", got)
	}
}

// Consolidated from filter_offset_default_displacement_test.go
func TestSVGOffsetDefaultsToZeroDisplacement(t *testing.T) {
	render := func(offset string) []byte {
		offsetAttributes := ""
		if offset != "" {
			offsetAttributes = " " + offset
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
			<defs>
				<filter id="offset-default" x="0" y="0" width="6" height="4" filterUnits="userSpaceOnUse">
					<feOffset` + offsetAttributes + `/>
				</filter>
			</defs>
			<rect x="1" y="1" width="3" height="2" fill="#4080c0" filter="url(#offset-default)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 6, Height: 4})
		if err != nil {
			t.Fatalf("Render(offset=%q): %v", offset, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	implicit := render("")
	explicit := render(`dx="0" dy="0"`)
	if !bytes.Equal(implicit, explicit) {
		t.Fatal("feOffset without dx/dy must behave exactly like dx=0 and dy=0")
	}
}

// Consolidated from filter_tile_primitive_region_render_test.go
func TestSVGTilePrimitiveIsClippedToItsSubregion(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="6">
		<defs>
			<filter id="tile" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="6">
				<feTile x="2" y="1" width="2" height="3"/>
			</filter>
		</defs>
		<rect width="6" height="6" fill="red" filter="url(#tile)"/>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 6, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	for y := 0; y < 6; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 2 && x < 4 && y >= 1 && y < 4
			if inside {
				if got.R < 240 || got.A < 240 {
					t.Errorf("pixel inside feTile subregion at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside feTile subregion at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Consolidated from filter_convolve_kernel_unit_length_viewport_render_test.go

// Consolidated from filter_offset_default_displacement_test.go

// Consolidated from filter_tile_primitive_region_render_test.go

// Consolidated from filter_tile_subregion_test.go
func TestTileFilterSurfaceUsesInputSubregionIncludingTransparentPixels(t *testing.T) {
 src := image.NewRGBA(image.Rect(0, 0, 6, 4))
 sourceRegion := image.Rect(1, 1, 4, 3)
 src.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})
 src.SetRGBA(3, 1, color.RGBA{B: 255, A: 255})
 src.SetRGBA(2, 2, color.RGBA{G: 255, A: 255})

 dst := image.NewRGBA(image.Rect(0, 0, 8, 5))
 tileFilterSurface(dst, src, sourceRegion)

 for y := 0; y < dst.Bounds().Dy(); y++ {
  for x := 0; x < dst.Bounds().Dx(); x++ {
   sx := sourceRegion.Min.X + ((x-sourceRegion.Min.X)%sourceRegion.Dx()+sourceRegion.Dx())%sourceRegion.Dx()
   sy := sourceRegion.Min.Y + ((y-sourceRegion.Min.Y)%sourceRegion.Dy()+sourceRegion.Dy())%sourceRegion.Dy()
   want := src.RGBAAt(sx, sy)
   if got := dst.RGBAAt(x, y); got != want {
    t.Errorf("tiled pixel (%d,%d) = %#v, want source (%d,%d) %#v", x, y, got, sx, sy, want)
   }
  }
 }
}

// Consolidated from filter_tile_empty_named_input_render_test.go
func TestSVGFilterTileWithEmptyNamedInputRemainsTransparent(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<filter id="tile-empty" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="2" y="1" width="0" height="2" result="empty"/>
				<feFlood flood-color="blue" x="1" y="1" width="6" height="3"/>
				<feTile in="empty"/>
			</filter>
		</defs>
		<rect width="8" height="5" fill="white" filter="url(#tile-empty)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("pixel tiled from empty named input at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Consolidated from filter_morphology_source_alpha_test.go
func TestSVGFilterMorphologyDilatesSourceAlphaWithoutSourceColor(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs>
			<filter id="alpha-morph" x="0" y="0" width="5" height="1" filterUnits="userSpaceOnUse">
				<feMorphology in="SourceAlpha" operator="dilate" radius="1 0"/>
			</filter>
		</defs>
		<rect x="2" y="0" width="1" height="1" fill="red" filter="url(#alpha-morph)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 5, 1
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	for x := 0; x < 5; x++ {
		got := img.RGBAAt(x, 0)
		wantAlpha := uint8(0)
		if x >= 1 && x <= 3 {
			wantAlpha = 255
		}
		if got.A != wantAlpha {
			t.Errorf("SourceAlpha dilation at x=%d has alpha %d, want %d", x, got.A, wantAlpha)
		}
		if got.R != 0 || got.G != 0 || got.B != 0 {
			t.Errorf("SourceAlpha dilation at x=%d leaked source color: %#v", x, got)
		}
	}
}

// Consolidated from filter_result_reserved_keyword_precedence_render_test.go
// Standard filter inputs take precedence over a result attribute with the
// same spelling. Whitespace around the result value is normalized before
// publication, so " SourceGraphic " must not shadow the reserved input.
func TestSVGFilterResultCannotShadowReservedSourceGraphic(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" result=" SourceGraphic "/>
			<feMerge><feMergeNode in=" SourceGraphic "/></feMerge>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.R < 5 || got.G < 250 || got.B > 5 || got.A < 250 {
		t.Fatalf("center pixel = %#v, want opaque lime SourceGraphic; a result must not shadow the reserved keyword", got)
	}
}

// Consolidated from filter_convolve_none_2d_test.go
func TestConvolveMatrixNoneLeavesOutOfBoundsTapsTransparentIn2D(t *testing.T) {
	bounds := image.Rect(-4, 3, -1, 5)
	src := image.NewRGBA(bounds)
	values := [][]uint8{
		{10, 20, 30},
		{40, 50, 60},
	}
	for y, row := range values {
		for x, red := range row {
			src.SetRGBA(bounds.Min.X+x, bounds.Min.Y+y, color.RGBA{R: red, A: 255})
		}
	}

	dst := image.NewRGBA(bounds)
	// The upper-left tap samples (x-1,y-1). With edgeMode=none,
	// samples outside either axis contribute transparent black.
	convolveMatrixRGBA(dst, src, []float64{1, 0, 0, 0}, 2, 2, 1, 0, 1, 1, "none", false)

	want := [][]color.RGBA{
		{{}, {}, {}},
		{{}, {R: 10, A: 255}, {R: 20, A: 255}},
	}
	for y, row := range want {
		for x, expected := range row {
			point := image.Pt(bounds.Min.X+x, bounds.Min.Y+y)
			if got := dst.RGBAAt(point.X, point.Y); got != expected {
				t.Errorf("pixel at %v = %#v, want %#v", point, got, expected)
			}
		}
	}
}

// Consolidated from filter_feimage_empty_href_precedence_render_test.go
func TestSVGFilterFeImageEmptyHrefDoesNotRenderXLinkFallback(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="10" height="10" viewBox="0 0 10 10">
		<defs>
			<rect id="legacy-source" x="1" y="1" width="8" height="8" fill="#ff0000"/>
			<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
				<feImage href="" xlink:href="#legacy-source" x="0" y="0" width="10" height="10" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#imageFilter)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	if got.A != 0 {
		t.Fatalf("feImage with present empty href rendered its XLink fallback: %#v, want transparent output", got)
	}
}

// Consolidated from filter_morphology_default_operator_test.go
func TestSVGFilterMorphologyDefaultsToErode(t *testing.T) {
	render := func(operator string) []byte {
		operatorAttribute := ""
		if operator != "" {
			operatorAttribute = ` operator="` + operator + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
			<defs>
				<filter id="morph" x="0" y="0" width="5" height="3" filterUnits="userSpaceOnUse">
					<feMorphology` + operatorAttribute + ` radius="1 1"/>
				</filter>
			</defs>
			<rect x="1" y="0" width="3" height="3" fill="#4080c0" filter="url(#morph)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 5, 3
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(operator=%q): %v", operator, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	implicit := render("")
	explicit := render("erode")
	if !bytes.Equal(implicit, explicit) {
		t.Fatal("feMorphology without operator must behave like operator=\"erode\"")
	}
}

// Consolidated from filter_display_none_result_propagation_render_test.go
// A display:none primitive is absent from the filter primitive list: it must
// neither replace the current result nor publish its result name. A later
// unresolved reference consequently uses the preceding primitive result.
func TestSVGFilterDisplayNoneDoesNotPublishNamedResult(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" result="current"/>
			<feFlood flood-color="blue" display="none" result="hidden"/>
			<feMerge><feMergeNode in="hidden"/></feMerge>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.R < 250 || got.G > 5 || got.B > 5 || got.A < 250 {
		t.Fatalf("center pixel = %#v, want opaque red from preceding result", got)
	}
}

// Consolidated from filter_convolve_wrap_2d_test.go
func TestConvolveMatrixWrapsBothAxesWithNonZeroBounds(t *testing.T) {
	bounds := image.Rect(-2, 5, 1, 7)
	src := image.NewRGBA(bounds)
	values := [][]uint8{
		{10, 20, 30},
		{40, 50, 60},
	}
	for y, row := range values {
		for x, red := range row {
			src.SetRGBA(bounds.Min.X+x, bounds.Min.Y+y, color.RGBA{R: red, A: 255})
		}
	}

	dst := image.NewRGBA(bounds)
	// target (1,1) makes the only non-zero kernel tap sample the
	// upper-left diagonal neighbor. Wrap must apply independently to X and Y.
	convolveMatrixRGBA(dst, src, []float64{1, 0, 0, 0}, 2, 2, 1, 0, 1, 1, "wrap", false)

	want := [][]uint8{
		{60, 40, 50},
		{20, 30, 10},
	}
	for y, row := range want {
		for x, red := range row {
			point := image.Pt(bounds.Min.X+x, bounds.Min.Y+y)
			got := dst.RGBAAt(point.X, point.Y)
			expected := color.RGBA{R: red, A: 255}
			if got != expected {
				t.Errorf("pixel at %v = %#v, want %#v", point, got, expected)
			}
		}
	}
}

// Consolidated from filter_convolve_preserve_alpha_render_test.go
func TestSVGConvolveMatrixPreserveAlphaThroughFilterPipeline(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="convolve" color-interpolation-filters="sRGB">
				<feConvolveMatrix order="3 1" kernelMatrix="0.5 0.5 0"
					targetX="1" targetY="0" preserveAlpha="true"
					edgeMode="duplicate"/>
			</filter>
		</defs>
		<g filter="url(#convolve)">
			<rect x="0" y="0" width="1" height="1" fill="#ff0000"/>
			<rect x="1" y="0" width="1" height="1" fill="#00ff00"/>
			<rect x="2" y="0" width="1" height="1" fill="#0000ff"/>
		</g>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 3, 1
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	got := img.RGBAAt(1, 0)
	want := [4]uint8{128, 128, 0, 255}
	if got.R != want[0] || got.G != want[1] || got.B != want[2] || got.A != want[3] {
		t.Fatalf("preserveAlpha filter pipeline center pixel = %#v, want RGBA%v", got, want)
	}
}

// Consolidated from filter_convolve_duplicate_2d_test.go
func TestConvolveMatrixDuplicateClampsBothAxesWithNonZeroBounds(t *testing.T) {
	bounds := image.Rect(-3, 7, 0, 9)
	src := image.NewRGBA(bounds)
	values := [][]uint8{
		{10, 20, 30},
		{40, 50, 60},
	}
	for y, row := range values {
		for x, red := range row {
			src.SetRGBA(bounds.Min.X+x, bounds.Min.Y+y, color.RGBA{R: red, A: 255})
		}
	}

	dst := image.NewRGBA(bounds)
	// The bottom-right tap samples (x+1,y+1); duplicate clamps each
	// coordinate independently at the right and bottom image edges.
	convolveMatrixRGBA(dst, src, []float64{0, 0, 0, 1}, 2, 2, 1, 0, 0, 0, "duplicate", false)

	want := [][]uint8{
		{50, 60, 60},
		{60, 60, 60},
	}
	for y, row := range want {
		for x, red := range row {
			point := image.Pt(bounds.Min.X+x, bounds.Min.Y+y)
			got := dst.RGBAAt(point.X, point.Y)
			expected := color.RGBA{R: red, A: 255}
			if got != expected {
				t.Errorf("pixel at %v = %#v, want %#v", point, got, expected)
			}
		}
	}
}

// Consolidated from filter_gaussian_blur_primitive_region_render_test.go
func TestSVGGaussianBlurClipsOutputToPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
		<defs>
			<filter id="blur-subregion" filterUnits="userSpaceOnUse"
				x="0" y="0" width="7" height="7" primitiveUnits="userSpaceOnUse">
				<feGaussianBlur in="SourceGraphic" stdDeviation="1"
					x="3" y="3" width="1" height="1"/>
			</filter>
		</defs>
		<rect width="7" height="7" fill="red" filter="url(#blur-subregion)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 7, Height: 7})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 7; y++ {
		for x := 0; x < 7; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 && y == 3 {
				if got.R == 0 || got.A == 0 {
					t.Errorf("primitive-region pixel = %#v, want nontransparent blurred red", got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside blur primitive region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Consolidated from filter_morphology_primitive_subregion_render_test.go
func TestSVGFilterMorphologyDilationIsClippedByExplicitPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="9"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feMorphology operator="dilate" radius="2" x="4" y="4" width="1" height="1"/>
		</filter></defs>
		<rect x="4" y="4" width="1" height="1" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 9})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}

	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			if x == 4 && y == 4 {
				if got.R < 240 || got.A < 240 {
					t.Fatalf("primitive-subregion pixel = %#v, want opaque red", got)
				}
			} else if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside the 1x1 primitive subregion", x, y, got)
			}
		}
	}
}

// Consolidated from filter_convolve_adjacent_kernel_render_test.go
func TestSVGConvolveMatrixRendersAdjacentSignedKernelNumbers(t *testing.T) {
	render := func(kernel string) []byte {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
			<defs><filter id="f"><feConvolveMatrix order="2 1" kernelMatrix="` + kernel + `" targetX="0" targetY="0" edgeMode="duplicate"/></filter></defs>
			<g filter="url(#f)">
				<rect width="1" height="1" fill="#808080"/>
				<rect x="1" width="1" height="1" fill="#404040"/>
				<rect x="2" width="1" height="1" fill="#202020"/>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 3, 1
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(kernelMatrix=%q): %v", kernel, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	adjacent := render("1-1")
	separated := render("1 -1")
	if !bytes.Equal(adjacent, separated) {
		t.Fatalf("adjacent signed kernel values render differently: adjacent=%v separated=%v", adjacent, separated)
	}
}

// Consolidated from filter_convolve_preserve_alpha_test.go
func TestConvolveMatrixPreserveAlphaStillConvolvesColorChannels(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{R: 32, G: 16, B: 8, A: 64})
	src.SetRGBA(1, 0, color.RGBA{R: 64, G: 32, B: 16, A: 128})
	src.SetRGBA(2, 0, color.RGBA{R: 96, G: 48, B: 24, A: 192})

	kernel := []float64{0.5, 0.5, 0}
	preserved := image.NewRGBA(bounds)
	convolveMatrixRGBA(preserved, src, kernel, 3, 1, 1, 0, 1, 0, "duplicate", true)

	got := preserved.RGBAAt(1, 0)
	if got != (color.RGBA{R: 48, G: 24, B: 12, A: 128}) {
		t.Fatalf("preserveAlpha center pixel = %#v, want RGB convolution with original alpha", got)
	}

	convolved := image.NewRGBA(bounds)
	convolveMatrixRGBA(convolved, src, kernel, 3, 1, 1, 0, 1, 0, "duplicate", false)
	got = convolved.RGBAAt(1, 0)
	if got != (color.RGBA{R: 48, G: 24, B: 12, A: 96}) {
		t.Fatalf("ordinary convolution center pixel = %#v, want all four channels convolved", got)
	}
}

// Consolidated from filter_blend_unequal_alpha_pixel_test.go
func TestBlendFilterSurfacesModesWithUnequalAlpha(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"normal", [4]uint8{100, 104, 124, 207}},
		{"multiply", [4]uint8{64, 92, 121, 207}},
		{"screen", [4]uint8{100, 116, 151, 207}},
		{"darken", [4]uint8{64, 104, 124, 207}},
		{"lighten", [4]uint8{100, 104, 148, 207}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			// Both samples are premultiplied. Their alpha values are
			// approximately 25% and 75%, respectively.
			a.Pix = []uint8{64, 32, 16, 64}
			b.Pix = []uint8{48, 96, 144, 191}

			blendFilterSurfaces(dst, a, b, tc.mode)
			for channel, want := range tc.want {
				if got := dst.Pix[channel]; got != want {
					t.Errorf("%s channel %d = %d, want %d (pixel %v)", tc.mode, channel, got, want, dst.Pix)
				}
			}
		})
	}
}

// Consolidated from filter_convolve_kernel_unit_length_edge_modes_test.go
func TestConvolveKernelUnitLengthFractionalSpacingAcrossEdgeModes(t *testing.T) {
	bounds := image.Rect(-3, 2, -1, 3)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-3, 2, color.RGBA{R: 20, G: 20, B: 20, A: 255})
	src.SetRGBA(-2, 2, color.RGBA{R: 100, G: 100, B: 100, A: 255})

	tests := []struct {
		mode string
		want uint8
		wantAlpha uint8
	}{
		{mode: "duplicate", want: 100, wantAlpha: 255},
		{mode: "wrap", want: 60, wantAlpha: 255},
		{mode: "none", want: 0, wantAlpha: 0},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			dst := image.NewRGBA(bounds)
			convolveMatrixRGBAWithUnitLength(
				dst, src, []float64{0, 1}, 2, 1, 1, 0, 0, 0, tc.mode, false,
				matrix{a: 1.5, d: 1}, matrix{},
			)
			got := dst.RGBAAt(-2, 2)
			if got.R != tc.want || got.G != tc.want || got.B != tc.want || got.A != tc.wantAlpha {
				t.Fatalf("fractional sample at right edge = %#v, want grayscale %d alpha %d", got, tc.want, tc.wantAlpha)
			}
		})
	}
}

// Consolidated from filter_gaussian_blur_deviation_limit_test.go
func TestSVGGaussianBlurDeviationLimitAtPublicRenderBoundary(t *testing.T) {
	render := func(deviation string) error {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs><filter id="bounded-blur" filterUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<feGaussianBlur stdDeviation="` + deviation + `"/>
			</filter></defs>
			<rect width="2" height="2" fill="red" filter="url(#bounded-blur)"/>
		</svg>`)
		_, err := Render(source, Options{Width: 2, Height: 2})
		return err
	}

	if err := render("64"); err != nil {
		t.Fatalf("Render(stdDeviation=64) error = %v, want accepted boundary", err)
	}
	for _, deviation := range []string{"64.0001", "65", "1e300"} {
		t.Run(deviation, func(t *testing.T) {
			err := render(deviation)
			if err == nil || !strings.Contains(err.Error(), "blur deviation exceeds limit") {
				t.Fatalf("Render(stdDeviation=%s) error = %v, want blur deviation limit error", deviation, err)
			}
		})
	}
}

// Consolidated from filter_single_input_empty_region_in2_render_test.go
func TestSVGSingleInputPrimitiveDoesNotWidenEmptyNamedRegionWithIn2(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="lime" x="0" y="0" width="0" height="8" result="empty"/>
			<feFlood flood-color="blue" x="4" y="0" width="4" height="8" result="current"/>
			<feOffset in="empty" in2="SourceGraphic" dx="0" dy="0"/>
		</filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent output from the empty named input; irrelevant in2 must not widen the primitive region", x, y, got)
			}
		}
	}
}

// Consolidated from filter_href_attribute_precedence_test.go
func TestFilterImageHrefUsesAttributePresencePrecedence(t *testing.T) {
	tests := []struct {
		name  string
		attrs map[string]string
		want  string
	}{
		{
			name:  "SVG2 href wins over XLink",
			attrs: map[string]string{"href": "#svg2", "xlink:href": "#legacy"},
			want:  "#svg2",
		},
		{
			name:  "empty SVG2 href does not fall back",
			attrs: map[string]string{"href": "", "xlink:href": "#legacy"},
			want:  "",
		},
		{
			name:  "whitespace SVG2 href does not fall back",
			attrs: map[string]string{"href": "  ", "xlink:href": "#legacy"},
			want:  "",
		},
		{
			name:  "XLink is used when SVG2 href is absent",
			attrs: map[string]string{"xlink:href": "#legacy"},
			want:  "#legacy",
		},
		{
			name:  "missing both references",
			attrs: map[string]string{},
			want:  "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterImageHref(tt.attrs); got != tt.want {
				t.Fatalf("filterImageHref(%#v) = %q, want %q", tt.attrs, got, tt.want)
			}
		})
	}
}

// Consolidated from filter_bilinear_sampling_bounds_test.go
func TestSampleFilterBilinearRejectsNonFiniteAndExtremeCoordinates(t *testing.T) {
	source := image.NewRGBA(image.Rect(-1, 2, 2, 4))
	for y := 2; y < 4; y++ {
		for x := -1; x < 2; x++ {
			source.SetRGBA(x, y, color.RGBA{R: 255, G: 64, B: 32, A: 255})
		}
	}

	coordinates := []struct {
		name string
		x    float64
		y    float64
	}{
		{name: "NaN x", x: math.NaN(), y: 2},
		{name: "positive infinity x", x: math.Inf(1), y: 2},
		{name: "negative infinity y", x: 0, y: math.Inf(-1)},
		{name: "maximum finite x", x: math.MaxFloat64, y: 2},
		{name: "minimum finite y", x: 0, y: -math.MaxFloat64},
	}

	for _, tt := range coordinates {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst.SetRGBA(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
			sampleFilterBilinear(dst, 0, 0, source, tt.x, tt.y)
			if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
				t.Fatalf("out-of-range sample = %#v, want transparent black", got)
			}
		})
	}
}

// Consolidated from filter_composite_non_arithmetic_coefficients_render_test.go
func TestSVGCompositeNonArithmeticIgnoresMalformedArithmeticCoefficients(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs><filter id="ignored-arithmetic-coefficients" filterUnits="userSpaceOnUse" x="0" y="0" width="2" height="2" primitiveUnits="userSpaceOnUse">
			<feComposite in="SourceGraphic" in2="SourceGraphic" operator="over" k1="not-a-number" k2="NaN" k3="Infinity" k4="-Infinity"/>
		</filter></defs>
		<rect width="2" height="2" fill="red" filter="url(#ignored-arithmetic-coefficients)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v; arithmetic coefficients must not affect non-arithmetic operators", err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want opaque red; malformed arithmetic coefficients must be ignored", x, y, got)
			}
		}
	}
}

// Consolidated from filter_blend_default_mode_test.go
func TestSVGBlendDefaultsToNormalMode(t *testing.T) {
	render := func(mode string) []byte {
		modeAttribute := ""
		if mode != "" {
			modeAttribute = ` mode="` + mode + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="blend-default" x="0" y="0" width="4" height="2" filterUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feFlood flood-color="#e04020" result="bottom"/>
					<feFlood flood-color="#2040e0" result="top"/>
					<feBlend in="bottom" in2="top"` + modeAttribute + `/>
				</filter>
			</defs>
			<rect width="4" height="2" fill="white" filter="url(#blend-default)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 4, Height: 2})
		if err != nil {
			t.Fatalf("Render(mode=%q): %v", mode, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	implicit := render("")
	explicit := render("normal")
	if !bytes.Equal(implicit, explicit) {
		t.Fatal("feBlend without mode must behave exactly like mode=\"normal\"")
	}
}

// Consolidated from filter_offset_ignores_color_interpolation_test.go
func TestSVGFilterOffsetIgnoresColorInterpolationFilters(t *testing.T) {
	render := func(colorSpace string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="2"
				color-interpolation-filters="` + colorSpace + `">
				<feOffset dx="0.5" dy="0"/>
			</filter></defs>
			<rect x="0" y="0" width="2" height="2" fill="#808080" filter="url(#f)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 4, Height: 2})
		if err != nil {
			t.Fatalf("Render(%s): %v", colorSpace, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	sRGB := render("sRGB")
	linearRGB := render("linearRGB")
	if len(sRGB) != len(linearRGB) {
		t.Fatalf("rendered buffers differ in length: sRGB=%d linearRGB=%d", len(sRGB), len(linearRGB))
	}
	for i := range sRGB {
		if sRGB[i] != linearRGB[i] {
			t.Fatalf("feOffset changed under color-interpolation-filters at byte %d: sRGB=%d linearRGB=%d", i, sRGB[i], linearRGB[i])
		}
	}
}

// Consolidated from filter_gaussian_blur_primitive_subregion_render_test.go
func TestSVGGaussianBlurSpreadIsClippedByPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="8"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feGaussianBlur in="SourceGraphic" stdDeviation="1" x="4" y="0" width="2" height="8"/>
		</filter></defs>
		<rect x="3" y="2" width="1" height="4" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	insideHasBlur := false
	for y := 0; y < 8; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if x >= 4 && x < 6 {
				if got.A > 0 {
					insideHasBlur = true
				}
				continue
			}
			if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside primitive subregion [4,6)", x, y, got)
			}
		}
	}
	if !insideHasBlur {
		t.Fatal("Gaussian blur produced no pixels inside its primitive subregion")
	}
}

// Consolidated from filter_primitive_required_input_bounds_convolve_displacement_test.go
func TestSVGFilterPrimitiveRequiredInputBoundsConvolveMatrix(t *testing.T) {
	output := image.Rect(20, 14, 21, 15)
	tests := []struct {
		name string
		attrs map[string]string
		transform matrix
		want image.Rectangle
		supported bool
	}{
		{
			name: "3 by 3 kernel with no edge extension",
			attrs: map[string]string{"kernelMatrix": "0 0 0 0 1 0 0 0 0", "edgeMode": "none"},
			transform: identity(), want: image.Rect(18, 12, 23, 17), supported: true,
		},
		{
			name: "fractional kernel unit length and rotation",
			attrs: map[string]string{"kernelMatrix": "0 0 0 0 1 0 0 0 0", "kernelUnitLength": "1.5 2", "edgeMode": "none"},
			transform: matrix{a: 0, b: 1, c: -1, d: 0}, want: image.Rect(17, 11, 24, 18), supported: true,
		},
		{
			name: "duplicate edge mode requires global input",
			attrs: map[string]string{"kernelMatrix": "1", "order": "1", "edgeMode": "duplicate"},
			transform: identity(), supported: false,
		},
		{
			name: "wrap edge mode requires global input",
			attrs: map[string]string{"kernelMatrix": "1", "order": "1", "edgeMode": "wrap"},
			transform: identity(), supported: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive := &svgNode{name: "feConvolveMatrix", attrs: tt.attrs}
			got, ok, err := filterPrimitiveRequiredInputBounds(primitive, output, tt.transform)
			if err != nil || ok != tt.supported || (ok && got != tt.want) {
				t.Fatalf("required bounds = %v, supported=%v, err=%v; want %v supported=%v", got, ok, err, tt.want, tt.supported)
			}
		})
	}
}

func TestSVGFilterPrimitiveRequiredInputBoundsDisplacementMap(t *testing.T) {
	output := image.Rect(20, 14, 21, 15)
	for _, scale := range []string{"4", "-4", "0.5"} {
		t.Run("scale_"+scale, func(t *testing.T) {
			primitive := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": scale}}
			got, ok, err := filterPrimitiveRequiredInputBounds(primitive, output, identity())
			if err != nil || !ok {
				t.Fatalf("displacement bounds unsupported: bounds=%v err=%v", got, err)
			}
			value, err := parseFilterNumber(scale, 0)
			if err != nil { t.Fatal(err) }
			radius := int(math.Ceil(math.Abs(value)/2)) + 1
			want := image.Rect(20-radius, 14-radius, 21+radius, 15+radius)
			if got != want {
				t.Fatalf("required bounds = %v; want %v", got, want)
			}
		})
	}
}

func TestSVGFilterPrimitiveRequiredInputBoundsDisplacementRejectsInvalidScale(t *testing.T) {
	primitive := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "NaN"}}
	_, ok, err := filterPrimitiveRequiredInputBounds(primitive, image.Rect(0, 0, 2, 2), identity())
	if err == nil || ok {
		t.Fatalf("invalid displacement scale should fail analysis, supported=%v err=%v", ok, err)
	}
}

func TestSVGFilterPrimitiveSecondaryInputBoundsDisplacementMap(t *testing.T) {
	output := image.Rect(20, 14, 28, 19)
	primitive := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "8"}}
	got, ok, err := filterPrimitiveSecondaryInputBounds(primitive, output)
	if err != nil || !ok || got != output {
		t.Fatalf("secondary displacement input bounds = %v, supported=%v, err=%v; want %v", got, ok, err, output)
	}
}

func TestSVGFilterPrimitiveRequiredInputBoundsDisplacementUsesScaleNotOutputSize(t *testing.T) {
	primitive := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "20"}}
	output := image.Rect(4, 4, 5, 5)
	got, ok, err := filterPrimitiveRequiredInputBounds(primitive, output, identity())
	want := image.Rect(-7, -7, 16, 16)
	if err != nil || !ok || got != want {
		t.Fatalf("required bounds = %v, supported=%v, err=%v; want %v", got, ok, err, want)
	}
}

// Consolidated from filter_primitive_required_input_bounds_drop_shadow_test.go
func TestSVGFilterPrimitiveRequiredInputBoundsDropShadow(t *testing.T) {
	output := image.Rect(10, 10, 11, 11)
	tests := []struct {
		name string
		attrs map[string]string
		transform matrix
		want image.Rectangle
	}{
		{
			name: "default offset and isotropic blur",
			attrs: map[string]string{"stdDeviation": "1"},
			transform: identity(),
			want: image.Rect(5, 5, 12, 12),
		},
		{
			name: "negative offset without blur",
			attrs: map[string]string{"dx": "-4", "dy": "1", "stdDeviation": "0"},
			transform: identity(),
			want: image.Rect(10, 9, 15, 11),
		},
		{
			name: "rotated offset and anisotropic blur",
			attrs: map[string]string{"dx": "2", "dy": "0", "stdDeviation": "1 0"},
			transform: matrix{a: 0, b: 1, c: -1, d: 0},
			want: image.Rect(10, 5, 11, 12),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive := &svgNode{name: "feDropShadow", attrs: tt.attrs}
			got, ok, err := filterPrimitiveRequiredInputBounds(primitive, output, tt.transform)
			if err != nil || !ok || got != tt.want {
				t.Fatalf("required bounds = %v, supported=%v, err=%v; want %v", got, ok, err, tt.want)
			}
		})
	}
}

func TestSVGFilterPrimitiveRequiredInputBoundsDropShadowRejectsInvalidGeometry(t *testing.T) {
	for _, attrs := range []map[string]string{
		{"dx": "NaN"},
		{"dy": "Inf"},
		{"stdDeviation": "-1"},
		{"stdDeviation": "65"},
	} {
		primitive := &svgNode{name: "feDropShadow", attrs: attrs}
		_, ok, err := filterPrimitiveRequiredInputBounds(primitive, image.Rect(0, 0, 2, 2), identity())
		if err == nil || ok {
			t.Fatalf("invalid drop shadow geometry should fail analysis: attrs=%v supported=%v err=%v", attrs, ok, err)
		}
	}
}

// Consolidated from filter_primitive_required_input_bounds_test.go
func TestSVGFilterPrimitiveRequiredInputBoundsOffset(t *testing.T) {
	output := image.Rect(20, 14, 21, 15)
	tests := []struct {
		name string
		transform matrix
		want image.Rectangle
	}{
		{name: "positive offset", transform: identity(), want: image.Rect(19, 14, 20, 15)},
		{name: "negative offset", transform: identity(), want: image.Rect(21, 14, 22, 15)},
		{name: "fractional offset rounds outward", transform: identity(), want: image.Rect(19, 14, 21, 15)},
		{name: "rotated vector", transform: matrix{a: 0, b: 1, c: -1, d: 0}, want: image.Rect(20, 13, 21, 14)},
	}
	values := []string{"1", "-1", "0.5", "1"}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive := &svgNode{name: "feOffset", attrs: map[string]string{"dx": values[i], "dy": "0"}}
			got, ok, err := filterPrimitiveRequiredInputBounds(primitive, output, tt.transform)
			if err != nil || !ok || got != tt.want {
				t.Fatalf("required bounds = %v, supported=%v, err=%v; want %v", got, ok, err, tt.want)
			}
		})
	}
}

func TestSVGFilterPrimitiveRequiredInputBoundsBlurAndMorphology(t *testing.T) {
	output := image.Rect(20, 14, 21, 15)
	tests := []struct {
		name string
		primitive *svgNode
		want image.Rectangle
	}{
		{
			name: "gaussian blur uses three sigma kernel support",
			primitive: &svgNode{name: "feGaussianBlur", attrs: map[string]string{"stdDeviation": "1 2"}},
			want: image.Rect(17, 8, 24, 21),
		},
		{
			name: "fractional morphology radius rounds upward",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"radius": "1.1 2.1", "operator": "dilate"}},
			want: image.Rect(18, 11, 23, 18),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok, err := filterPrimitiveRequiredInputBounds(tt.primitive, output, identity())
			if err != nil || !ok || got != tt.want {
				t.Fatalf("required bounds = %v, supported=%v, err=%v; want %v", got, ok, err, tt.want)
			}
		})
	}
}

func TestSVGFilterPrimitiveRequiredInputBoundsRejectsUnanalyzedDependencies(t *testing.T) {
	// Convolution and displacement now have explicit finite-input analysis;
	// these sampling/global-input primitives still require full-region fallback.
	for _, name := range []string{"feMerge", "feTile", "feImage", "feTurbulence"} {
		t.Run(name, func(t *testing.T) {
			got, ok, err := filterPrimitiveRequiredInputBounds(&svgNode{name: name, attrs: map[string]string{}}, image.Rect(0, 0, 4, 4), identity())
			if err != nil || ok || !got.Empty() {
				t.Fatalf("unsupported primitive bounds = %v, supported=%v, err=%v; want unsupported without error", got, ok, err)
			}
		})
	}
}

func TestSVGFilterPrimitiveRequiredInputBoundsRejectsInvalidGeometry(t *testing.T) {
	_, ok, err := filterPrimitiveRequiredInputBounds(&svgNode{name: "feOffset", attrs: map[string]string{"dx": "NaN"}}, image.Rect(0, 0, 1, 1), identity())
	if err == nil || ok {
		t.Fatalf("invalid offset should fail analysis, supported=%v err=%v", ok, err)
	}
}

// Consolidated from filter_dependency_plan_test.go
func TestSVGFilterDependencyPlanNamedAndDefaultInputs(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feGaussianBlur", attrs: map[string]string{"stdDeviation": "2", "result": "blurred"}},
		{name: "feOffset", attrs: map[string]string{"in": "blurred", "dx": "3", "result": "shifted"}},
		{name: "feBlend", attrs: map[string]string{"in": "shifted", "in2": "SourceGraphic", "result": "combined"}},
		{name: "feColorMatrix", attrs: map[string]string{"result": "final"}},
	}}
	got, err := svgFilterDependencyPlan(filter)
	if err != nil { t.Fatal(err) }
	want := []svgFilterDependency{
		{PrimitiveIndex: 0, SourceIndex: -1, InputName: "CURRENT", InputSlot: "in"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "blurred", InputSlot: "in"},
		{PrimitiveIndex: 2, SourceIndex: 1, InputName: "shifted", InputSlot: "in"},
		{PrimitiveIndex: 2, SourceIndex: -1, InputName: "SourceGraphic", InputSlot: "in2"},
		{PrimitiveIndex: 3, SourceIndex: 2, InputName: "CURRENT", InputSlot: "in"},
	}
	if !reflect.DeepEqual(got, want) { t.Fatalf("dependency plan = %#v; want %#v", got, want) }
}

func TestSVGFilterDependencyPlanForwardAndUnresolvedReferencesFallback(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feGaussianBlur", attrs: map[string]string{"in": "future", "result": "first"}},
		{name: "feOffset", attrs: map[string]string{"in": "missing", "result": "second"}},
		{name: "feBlend", attrs: map[string]string{"in": "first", "in2": "future"}},
		{name: "feColorMatrix", attrs: map[string]string{"result": "future"}},
	}}
	got, err := svgFilterDependencyPlan(filter)
	if err != nil { t.Fatal(err) }
	want := []svgFilterDependency{
		{PrimitiveIndex: 0, SourceIndex: -1, InputName: "CURRENT", InputSlot: "in"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "CURRENT", InputSlot: "in"},
		{PrimitiveIndex: 2, SourceIndex: 0, InputName: "first", InputSlot: "in"},
		{PrimitiveIndex: 2, SourceIndex: 1, InputName: "CURRENT", InputSlot: "in2"},
	}
	if !reflect.DeepEqual(got, want) { t.Fatalf("dependency plan = %#v; want %#v", got, want) }
}

func TestSVGFilterDependencyPlanMergeInputsAndDisplayNone(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"result": "paint"}},
		{name: "feOffset", attrs: map[string]string{"result": "hidden", "display": "none"}},
		{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "paint"}},
			{name: "feMergeNode", attrs: map[string]string{"in": ""}},
			{name: "feMergeNode", attrs: map[string]string{"in": "later"}},
		}, attrs: map[string]string{"result": "merged"}},
		{name: "feOffset", attrs: map[string]string{"result": "later"}},
	}}
	got, err := svgFilterDependencyPlan(filter)
	if err != nil { t.Fatal(err) }
	want := []svgFilterDependency{
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "paint", InputSlot: "merge"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "CURRENT", InputSlot: "merge"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "CURRENT", InputSlot: "merge"},
		{PrimitiveIndex: 2, SourceIndex: 1, InputName: "CURRENT", InputSlot: "in"},
	}
	if !reflect.DeepEqual(got, want) { t.Fatalf("dependency plan = %#v; want %#v", got, want) }
}

func TestSVGFilterDependencyPlanRejectsInvalidFilter(t *testing.T) {
	if _, err := svgFilterDependencyPlan(&svgNode{name: "svg"}); err == nil {
		t.Fatal("expected non-filter node to be rejected")
	}
}

func TestSVGFilterRequiredPrimitiveDependenciesWalksBackwards(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feGaussianBlur", attrs: map[string]string{"result": "blurred"}},
		{name: "feOffset", attrs: map[string]string{"in": "blurred", "result": "shifted"}},
		{name: "feFlood", attrs: map[string]string{"result": "independent"}},
		{name: "feBlend", attrs: map[string]string{"in": "shifted", "in2": "independent"}},
	}}
	got, err := svgFilterRequiredPrimitiveDependencies(filter, 3)
	if err != nil { t.Fatal(err) }
	want := []svgFilterDependency{
		{PrimitiveIndex: 3, SourceIndex: 1, InputName: "shifted", InputSlot: "in"},
		{PrimitiveIndex: 3, SourceIndex: 2, InputName: "independent", InputSlot: "in2"},
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "blurred", InputSlot: "in"},
		{PrimitiveIndex: 0, SourceIndex: -1, InputName: "CURRENT", InputSlot: "in"},
	}
	if !reflect.DeepEqual(got, want) { t.Fatalf("reverse dependencies = %#v; want %#v", got, want) }
}

func TestSVGFilterRequiredPrimitiveDependenciesRejectsInvalidIndex(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{{name: "feFlood"}}}
	for _, index := range []int{-1, 1} {
		if _, err := svgFilterRequiredPrimitiveDependencies(filter, index); err == nil {
			t.Fatalf("expected output primitive index %d to fail", index)
		}
	}
}

func TestSVGFilterDependencyPlanOmittedSecondaryInputUsesSourceGraphic(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feFlood"},
		{name: "feBlend"},
	}}
	got, err := svgFilterDependencyPlan(filter)
	if err != nil { t.Fatal(err) }
	want := []svgFilterDependency{
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "CURRENT", InputSlot: "in"},
		{PrimitiveIndex: 1, SourceIndex: -1, InputName: "SourceGraphic", InputSlot: "in2"},
	}
	if !reflect.DeepEqual(got, want) { t.Fatalf("dependency plan = %#v; want %#v", got, want) }
}

func TestSVGFilterRequiredPrimitiveInputRegionsPropagatesOffsetAndBlur(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feGaussianBlur", attrs: map[string]string{"stdDeviation": "1", "result": "soft"}},
		{name: "feOffset", attrs: map[string]string{"in": "soft", "dx": "3", "dy": "-2", "result": "shifted"}},
		{name: "feBlend", attrs: map[string]string{"in": "shifted", "in2": "SourceGraphic"}},
	}}
	output := image.Rect(10, 10, 20, 20)
	got, ok, err := svgFilterRequiredPrimitiveInputRegions(filter, 2, output, identity())
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("expected all input dependencies to have finite local bounds") }
	if got[2] != output { t.Fatalf("output primitive region = %v; want %v", got[2], output) }
	if got[1] != output { t.Fatalf("blend input region = %v; want %v", got[1], output) }
	wantOffsetInput := image.Rect(7, 12, 17, 22)
	if got[0] != wantOffsetInput { t.Fatalf("offset input region = %v; want %v", got[0], wantOffsetInput) }
	wantSource := image.Rect(4, 9, 20, 25)
	if got[-1] != wantSource { t.Fatalf("SourceGraphic required region = %v; want %v", got[-1], wantSource) }
}

func TestSVGFilterRequiredPrimitiveInputRegionsFallsBackForUnknownPrimitive(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feTile"},
	}}
	_, ok, err := svgFilterRequiredPrimitiveInputRegions(filter, 0, image.Rect(0, 0, 8, 8), identity())
	if err != nil { t.Fatal(err) }
	if ok { t.Fatal("unsupported primitive must request conservative full-region fallback") }
}

func TestSVGFilterRequiredPrimitiveInputRegionsHandlesIndependentPrimitive(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feFlood"},
	}}
	output := image.Rect(3, 4, 9, 12)
	got, ok, err := svgFilterRequiredPrimitiveInputRegions(filter, 0, output, identity())
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("independent primitive should not require upstream input bounds") }
	if len(got) != 1 || got[0] != output { t.Fatalf("required regions = %#v; want only output region", got) }
}

func TestSVGFilterRequiredPrimitiveInputRegionsClipsFilterAndPrimitiveRegions(t *testing.T) {
	viewport := image.Rect(0, 0, 20, 20)
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "8", "height": "8",
		"primitiveUnits": "userSpaceOnUse",
	}, children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"x": "2", "y": "2", "width": "10", "height": "10"}},
	}}
	requested := image.Rect(0, 0, 20, 20)
	got, ok, err := svgFilterRequiredPrimitiveInputRegionsClipped(
		viewport, requested, target, filter, 0, identity(), nil, 20, 20,
	)
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("independent flood should have a finite clipped region") }
	want := image.Rect(2, 2, 8, 8)
	if got[0] != want { t.Fatalf("clipped primitive output = %v; want %v", got[0], want) }
}

func TestSVGFilterRequiredPrimitiveInputRegionsClippedEmptyOutput(t *testing.T) {
	viewport := image.Rect(0, 0, 20, 20)
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "8", "height": "8",
		"primitiveUnits": "userSpaceOnUse",
	}, children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"x": "12", "y": "12", "width": "2", "height": "2"}},
	}}
	got, ok, err := svgFilterRequiredPrimitiveInputRegionsClipped(
		viewport, viewport, target, filter, 0, identity(), nil, 20, 20,
	)
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("empty clipped output should be a valid no-work result") }
	if !got[0].Empty() { t.Fatalf("clipped output = %v; want empty", got[0]) }
}

func TestSVGFilterRequiredPrimitiveInputRegionsClipsNamedProducerSubregion(t *testing.T) {
	viewport := image.Rect(0, 0, 20, 20)
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "20", "height": "20",
		"primitiveUnits": "userSpaceOnUse",
	}, children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"x": "2", "y": "3", "width": "4", "height": "5", "result": "small"}},
		{name: "feOffset", attrs: map[string]string{"in": "small", "dx": "1", "x": "0", "y": "0", "width": "12", "height": "12"}},
	}}
	got, ok, err := svgFilterRequiredPrimitiveInputRegionsClipped(
		viewport, image.Rect(0, 0, 20, 20), target, filter, 1, identity(), nil, 20, 20,
	)
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("named producer chain should have finite region dependencies") }
	want := image.Rect(2, 3, 6, 8)
	if got[0] != want { t.Fatalf("named producer input region = %v; want %v", got[0], want) }
}

func TestSVGFilterRequiredPrimitiveInputRegionsUnionsMergeProducerSubregions(t *testing.T) {
	viewport := image.Rect(0, 0, 30, 20)
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "20", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "30", "height": "20",
		"primitiveUnits": "userSpaceOnUse",
	}, children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"x": "1", "y": "2", "width": "3", "height": "4", "result": "left"}},
		{name: "feFlood", attrs: map[string]string{"x": "10", "y": "5", "width": "4", "height": "3", "result": "right"}},
		{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "left"}},
			{name: "feMergeNode", attrs: map[string]string{"in": "right"}},
		}},
	}}
	got, ok, err := svgFilterRequiredPrimitiveInputRegionsClipped(
		viewport, image.Rect(0, 0, 30, 20), target, filter, 2, identity(), nil, 30, 20,
	)
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("merge producer graph should have finite region dependencies") }
	if got[0] != image.Rect(1, 2, 4, 6) { t.Fatalf("left merge input = %v", got[0]) }
	if got[1] != image.Rect(10, 5, 14, 8) { t.Fatalf("right merge input = %v", got[1]) }
}

func TestSVGFilterRequiredPrimitiveInputRegionsUnionsBlendInputs(t *testing.T) {
	viewport := image.Rect(0, 0, 30, 20)
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "20", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "30", "height": "20",
		"primitiveUnits": "userSpaceOnUse",
	}, children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"x": "1", "y": "2", "width": "3", "height": "4", "result": "left"}},
		{name: "feFlood", attrs: map[string]string{"x": "10", "y": "5", "width": "4", "height": "3", "result": "right"}},
		{name: "feBlend", attrs: map[string]string{"in": "left", "in2": "right"}},
	}}
	got, ok, err := svgFilterRequiredPrimitiveInputRegionsClipped(
		viewport, image.Rect(0, 0, 30, 20), target, filter, 2, identity(), nil, 30, 20,
	)
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("blend producer graph should have finite region dependencies") }
	if got[0] != image.Rect(1, 2, 4, 6) { t.Fatalf("blend first input = %v", got[0]) }
	if got[1] != image.Rect(10, 5, 14, 8) { t.Fatalf("blend second input = %v", got[1]) }
}

func TestFilterPrimitiveInputRegionBlendOmittedIn2UsesSourceGraphic(t *testing.T) {
	filterRegion := image.Rect(0, 0, 30, 20)
	current := image.Rect(1, 2, 4, 6)
	named := map[string]image.Rectangle{"left": current}
	primitive := &svgNode{name: "feBlend", attrs: map[string]string{"in": "left"}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	if got != filterRegion {
		t.Fatalf("blend default region with omitted in2 = %v; want SourceGraphic region %v", got, filterRegion)
	}
}

func TestFilterPrimitiveInputRegionBlendOmittedInUsesCurrent(t *testing.T) {
	filterRegion := image.Rect(0, 0, 30, 20)
	current := image.Rect(1, 2, 4, 6)
	right := image.Rect(10, 5, 14, 8)
	named := map[string]image.Rectangle{"right": right}
	primitive := &svgNode{name: "feBlend", attrs: map[string]string{"in2": "right"}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := current.Union(right)
	if got != want {
		t.Fatalf("blend default region with omitted in = %v; want CURRENT union named in2 %v", got, want)
	}
}


func TestSVGFilterRequiredPrimitiveInputRegionsClippedComposesNestedTargetAndViewportTransforms(t *testing.T) {
	viewport := image.Rect(0, 0, 30, 30)
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "10", "height": "10", "transform": "translate(1 2)",
	}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "10", "height": "10",
		"primitiveUnits": "userSpaceOnUse",
	}, children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10"}},
	}}
	// m represents an enclosing viewport/group/use transform. The target's
	// own translate is composed after it by the region resolvers.
	enclosing := matrix{a: 2, d: 2, e: 5, f: 4}
	got, ok, err := svgFilterRequiredPrimitiveInputRegionsClipped(
		viewport, viewport, target, filter, 0, enclosing, nil, 30, 30,
	)
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("finite nested transform should retain a bounded region") }
	want := image.Rect(7, 8, 27, 28)
	if got[0] != want {
		t.Fatalf("nested transformed primitive region = %v; want %v", got[0], want)
	}
}

func TestSVGFilterRequiredPrimitiveInputRegionsClippedFallsBackForUnsupportedUpstreamSecondaryGraph(t *testing.T) {
	viewport := image.Rect(0, 0, 20, 20)
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "10", "height": "10"}}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "20", "height": "20",
		"primitiveUnits": "userSpaceOnUse",
	}, children: []*svgNode{
		{name: "feTile", attrs: map[string]string{"in": "SourceGraphic", "result": "tiled"}},
		{name: "feBlend", attrs: map[string]string{"in": "tiled", "in2": "SourceGraphic"}},
	}}
	_, ok, err := svgFilterRequiredPrimitiveInputRegionsClipped(
		viewport, viewport, target, filter, 1, identity(), nil, 20, 20,
	)
	if err != nil { t.Fatal(err) }
	if ok {
		t.Fatal("feTile's global repetition dependency must force conservative full-region fallback")
	}
}

// Consolidated from filter_primitive_input_region_in2_test.go
func TestFilterPrimitiveInputRegionIgnoresIrrelevantIn2(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 12)
	currentRegion := filterRegion
	narrow := image.Rect(4, 5, 7, 8)
	primitive := &svgNode{
		name: "feOffset",
		attrs: map[string]string{
			"in":  "narrow",
			"in2": "SourceGraphic",
		},
	}

	got := filterPrimitiveInputRegion(
		primitive,
		currentRegion,
		filterRegion,
		map[string]image.Rectangle{"narrow": narrow},
	)
	if got != narrow {
		t.Fatalf("single-input primitive region = %v, want %v; irrelevant in2 must not widen the input region", got, narrow)
	}
}

func TestFilterPrimitiveInputRegionStillUnionsBothBlendInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 12)
	first := image.Rect(1, 2, 3, 4)
	second := image.Rect(8, 7, 10, 9)
	primitive := &svgNode{
		name: "feBlend",
		attrs: map[string]string{
			"in":  "first",
			"in2": "second",
		},
	}

	got := filterPrimitiveInputRegion(
		primitive,
		image.Rectangle{},
		filterRegion,
		map[string]image.Rectangle{"first": first, "second": second},
	)
	want := first.Union(second)
	if got != want {
		t.Fatalf("two-input blend region = %v, want union %v", got, want)
	}
}

// Consolidated from filter_displacement_map_bounds_test.go
func TestDisplacementMapUsesAbsoluteCoordinatesAcrossDifferentBounds(t *testing.T) {
	tests := []struct {
		name       string
		sourceRect image.Rectangle
		mapRect    image.Rectangle
		mapColor   color.RGBA
		want       []color.RGBA
	}{
		{
			name:       "map starts one pixel to the right",
			sourceRect: image.Rect(10, 20, 13, 22),
			mapRect:    image.Rect(11, 20, 13, 22),
			mapColor:   color.RGBA{R: 255, G: 128, A: 255},
			want: []color.RGBA{
				{},
				{B: 255, A: 255},
				{},
			},
		},
		{
			name:       "source starts one pixel to the right",
			sourceRect: image.Rect(11, 20, 14, 22),
			mapRect:    image.Rect(10, 20, 13, 22),
			mapColor:   color.RGBA{R: 255, G: 128, A: 255},
			want: []color.RGBA{
				{R: 255, A: 255},
				{G: 255, A: 255},
				{B: 255, A: 255},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := image.NewRGBA(tt.sourceRect)
			colors := []color.RGBA{
				{R: 255, A: 255},
				{G: 255, A: 255},
				{B: 255, A: 255},
			}
			for x := tt.sourceRect.Min.X; x < tt.sourceRect.Max.X; x++ {
				source.SetRGBA(x, 20, colors[x-tt.sourceRect.Min.X])
				source.SetRGBA(x, 21, colors[x-tt.sourceRect.Min.X])
			}

			mapImage := image.NewRGBA(tt.mapRect)
			for x := tt.mapRect.Min.X; x < tt.mapRect.Max.X; x++ {
				mapImage.SetRGBA(x, 20, tt.mapColor)
				mapImage.SetRGBA(x, 21, tt.mapColor)
			}

			dst := image.NewRGBA(image.Rect(10, 20, 13, 21))
			displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

			for x, want := range tt.want {
				got := dst.RGBAAt(10+x, 20)
				if got != want {
					t.Errorf("pixel (%d,20) = %#v, want %#v", 10+x, got, want)
				}
			}
		})
	}
}

func TestDisplacementMapTreatsNonzeroOriginOutsideSourceAsTransparent(t *testing.T) {
	source := image.NewRGBA(image.Rect(5, 7, 7, 9))
	source.SetRGBA(5, 7, color.RGBA{R: 255, A: 255})
	source.SetRGBA(6, 7, color.RGBA{G: 255, A: 255})
	source.SetRGBA(5, 8, color.RGBA{R: 255, A: 255})
	source.SetRGBA(6, 8, color.RGBA{G: 255, A: 255})

	mapImage := image.NewRGBA(image.Rect(5, 7, 7, 8))
	for x := 5; x < 7; x++ {
		mapImage.SetRGBA(x, 7, color.RGBA{R: 255, G: 128, A: 255})
	}

	dst := image.NewRGBA(image.Rect(4, 7, 7, 8))
	displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

	if got := dst.RGBAAt(4, 7); got != (color.RGBA{}) {
		t.Fatalf("pixel before source origin = %#v, want transparent", got)
	}
	if got := dst.RGBAAt(5, 7); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel at source origin = %#v, want green sample", got)
	}
	if got := dst.RGBAAt(6, 7); got != (color.RGBA{}) {
		t.Fatalf("pixel beyond source end = %#v, want transparent", got)
	}
}


func TestDisplacementMapZeroScalePreservesSource(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 2)
	source := image.NewRGBA(bounds)
	mapImage := image.NewRGBA(bounds)
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			source.SetRGBA(x, y, color.RGBA{R: uint8(20 + x*40), G: uint8(30 + y*50), A: 255})
			mapImage.SetRGBA(x, y, color.RGBA{R: 255, G: 0, B: 127, A: 255})
		}
	}
	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 0, 0, 1)
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if got, want := dst.RGBAAt(x, y), source.RGBAAt(x, y); got != want {
				t.Fatalf("zero-scale pixel (%d,%d) = %#v, want source %#v", x, y, got, want)
			}
		}
	}
}

func TestDisplacementMapSmallerMapUsesTransparentInputOutsideItsBounds(t *testing.T) {
	sourceBounds := image.Rect(0, 0, 4, 3)
	source := image.NewRGBA(sourceBounds)
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			source.SetRGBA(x, y, color.RGBA{R: uint8(40 + x*50), A: 255})
		}
	}
	mapImage := image.NewRGBA(image.Rect(0, 0, 2, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 2; x++ {
			mapImage.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	dst := image.NewRGBA(sourceBounds)
	displacementMapRGBA(dst, source, mapImage, 2, 0, 3)

	if got, want := dst.RGBAAt(1, 1), source.RGBAAt(2, 1); got != want {
		t.Fatalf("inside-map sample = %#v, want %#v", got, want)
	}
	if got, want := dst.RGBAAt(3, 1), source.RGBAAt(2, 1); got != want {
		t.Fatalf("outside-map sample = %#v, want %#v", got, want)
	}
}

func TestDisplacementMapTransparentMapUsesZeroColorChannels(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 3)
	source := image.NewRGBA(bounds)
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			source.SetRGBA(x, y, color.RGBA{B: uint8(40 + x*50), A: 255})
		}
	}
	mapImage := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 0, 3)

	if got, want := dst.RGBAAt(2, 1), source.RGBAAt(1, 1); got != want {
		t.Fatalf("transparent-map sample = %#v, want %#v", got, want)
	}
}

// Consolidated from filter_primitive_region_family_matrix_test.go
func TestFilterPrimitiveInputRegionInputIndependentFamiliesUseFilterRegion(t *testing.T) {
	filterRegion := image.Rect(0, 0, 30, 24)
	currentRegion := image.Rect(4, 5, 8, 9)
	namedRegion := image.Rect(18, 12, 22, 16)
	named := map[string]image.Rectangle{
		"named": namedRegion,
		"SourceGraphic": filterRegion,
	}
	for _, name := range []string{"feFlood", "feImage", "feTurbulence", "feTile"} {
		t.Run(name, func(t *testing.T) {
			primitive := &svgNode{
				name: name,
				attrs: map[string]string{
					"in":  "named",
					"in2": "SourceGraphic",
				},
			}
			got := filterPrimitiveInputRegion(primitive, currentRegion, filterRegion, named)
			if got != filterRegion {
				t.Fatalf("%s default region = %v, want complete filter region %v", name, got, filterRegion)
			}
		})
	}
}

func TestFilterPrimitiveInputRegionDualInputFamilies(t *testing.T) {
	filterRegion := image.Rect(0, 0, 30, 24)
	currentRegion := image.Rect(2, 3, 6, 7)
	first := image.Rect(10, 4, 13, 8)
	second := image.Rect(20, 14, 25, 18)
	named := map[string]image.Rectangle{
		"first": first,
		"second": second,
	}
	tests := []struct {
		name string
		attrs map[string]string
		want image.Rectangle
	}{
		{name: "both explicit", attrs: map[string]string{"in": "first", "in2": "second"}, want: first.Union(second)},
		{name: "first omitted", attrs: map[string]string{"in2": "second"}, want: currentRegion.Union(second)},
		{name: "second omitted", attrs: map[string]string{"in": "first"}, want: first.Union(currentRegion)},
		{name: "both omitted", attrs: map[string]string{}, want: currentRegion},
	}
	for _, primitiveName := range []string{"feBlend", "feComposite", "feDisplacementMap"} {
		for _, tc := range tests {
			t.Run(primitiveName+"/"+tc.name, func(t *testing.T) {
				primitive := &svgNode{name: primitiveName, attrs: tc.attrs}
				got := filterPrimitiveInputRegion(primitive, currentRegion, filterRegion, named)
				if got != tc.want {
					t.Fatalf("%s region = %v, want %v", primitiveName, got, tc.want)
				}
			})
		}
	}
}

// Consolidated from filter_single_input_primitive_region_matrix_test.go
func TestFilterPrimitiveInputRegionIgnoresIn2AcrossSingleInputPrimitives(t *testing.T) {
	filterRegion := image.Rect(0, 0, 20, 20)
	currentRegion := image.Rect(2, 3, 18, 17)
	narrow := image.Rect(6, 7, 9, 11)
	named := map[string]image.Rectangle{
		"narrow": narrow,
		"SourceGraphic": filterRegion,
	}
	singleInputPrimitives := []string{
		"feGaussianBlur",
		"feColorMatrix",
		"feComponentTransfer",
		"feConvolveMatrix",
		"feMorphology",
		"feOffset",
		"feDropShadow",
		"feDiffuseLighting",
		"feSpecularLighting",
	}
	for _, name := range singleInputPrimitives {
		t.Run(name, func(t *testing.T) {
			primitive := &svgNode{
				name: name,
				attrs: map[string]string{
					"in":  "narrow",
					"in2": "SourceGraphic",
				},
			}
			got := filterPrimitiveInputRegion(primitive, currentRegion, filterRegion, named)
			if got != narrow {
				t.Fatalf("%s input region = %v, want %v; in2 is not part of this primitive's input model", name, got, narrow)
			}
		})
	}
}

func TestFilterPrimitiveInputRegionOmittedSingleInputUsesCurrent(t *testing.T) {
	filterRegion := image.Rect(0, 0, 20, 20)
	currentRegion := image.Rect(2, 3, 18, 17)
	for _, name := range []string{"feGaussianBlur", "feColorMatrix", "feComponentTransfer", "feConvolveMatrix", "feMorphology", "feOffset", "feDropShadow", "feDiffuseLighting", "feSpecularLighting"} {
		t.Run(name, func(t *testing.T) {
			got := filterPrimitiveInputRegion(&svgNode{name: name}, currentRegion, filterRegion, nil)
			if got != currentRegion {
				t.Fatalf("%s omitted-input region = %v, want CURRENT %v", name, got, currentRegion)
			}
		})
	}
}

// Consolidated from filter_primitive_input_subregion_test.go
func TestFilterPrimitiveInputRegionUsesNamedResultSubregion(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 80)
	named := map[string]image.Rectangle{
		"small": image.Rect(12, 14, 32, 34),
	}
	primitive := &svgNode{name: "feGaussianBlur", attrs: map[string]string{"in": "small"}}
	got := filterPrimitiveInputRegion(primitive, image.Rect(1, 2, 3, 4), filterRegion, named)
	want := image.Rect(12, 14, 32, 34)
	if got != want {
		t.Fatalf("input subregion = %v, want %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionUnionsTwoNamedInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 80)
	named := map[string]image.Rectangle{
		"left":  image.Rect(10, 12, 30, 32),
		"right": image.Rect(40, 20, 60, 45),
	}
	primitive := &svgNode{
		name: "feBlend",
		attrs: map[string]string{"in": "left", "in2": "right"},
	}
	got := filterPrimitiveInputRegion(primitive, image.Rect(1, 2, 3, 4), filterRegion, named)
	want := image.Rect(10, 12, 60, 45)
	if got != want {
		t.Fatalf("union input subregion = %v, want %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionStandardInputUsesFilterRegion(t *testing.T) {
	filterRegion := image.Rect(3, 4, 93, 74)
	primitive := &svgNode{name: "feGaussianBlur", attrs: map[string]string{"in": "SourceAlpha"}}
	got := filterPrimitiveInputRegion(primitive, image.Rect(20, 20, 30, 30), filterRegion, nil)
	if got != filterRegion {
		t.Fatalf("standard input subregion = %v, want %v", got, filterRegion)
	}
}

func TestFilterPrimitiveInputRegionFeTileUsesFilterRegion(t *testing.T) {
	filterRegion := image.Rect(3, 4, 93, 74)
	primitive := &svgNode{name: "feTile", attrs: map[string]string{"in": "small"}}
	got := filterPrimitiveInputRegion(primitive, image.Rect(20, 20, 30, 30), filterRegion, map[string]image.Rectangle{
		"small": image.Rect(20, 20, 30, 30),
	})
	if got != filterRegion {
		t.Fatalf("feTile default subregion = %v, want %v", got, filterRegion)
	}
}

func TestFilterPrimitiveInputRegionInputIndependentUsesFilterRegion(t *testing.T) {
	filterRegion := image.Rect(3, 4, 93, 74)
	primitive := &svgNode{name: "feFlood"}
	got := filterPrimitiveInputRegion(primitive, image.Rect(20, 20, 30, 30), filterRegion, nil)
	if got != filterRegion {
		t.Fatalf("input-independent subregion = %v, want %v", got, filterRegion)
	}
}

func TestFilterPrimitiveInputRegionFeMergeIncludesImplicitCurrentInput(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 80)
	current := image.Rect(10, 10, 25, 25)
	named := map[string]image.Rectangle{"other": image.Rect(40, 30, 60, 50)}
	primitive := &svgNode{
		name: "feMerge",
		children: []*svgNode{
			{name: "feMergeNode"},
			{name: "feMergeNode", attrs: map[string]string{"in": "other"}},
		},
	}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(10, 10, 60, 50)
	if got != want {
		t.Fatalf("feMerge input union = %v, want %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionUnionsImplicitCurrentAndNamedSecondInput(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 80)
	current := image.Rect(8, 12, 28, 32)
	named := map[string]image.Rectangle{
		"second": image.Rect(42, 18, 62, 48),
	}
	for _, name := range []string{"feBlend", "feComposite", "feDisplacementMap"} {
		t.Run(name, func(t *testing.T) {
			primitive := &svgNode{name: name, attrs: map[string]string{"in2": "second"}}
			got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
			want := image.Rect(8, 12, 62, 48)
			if got != want {
				t.Fatalf("input subregion = %v, want union %v", got, want)
			}
		})
	}
}

func TestFilterPrimitiveInputRegionClipsImplicitAndNamedUnionToFilter(t *testing.T) {
	filterRegion := image.Rect(20, 10, 70, 60)
	current := image.Rect(5, 15, 35, 40)
	named := map[string]image.Rectangle{"second": image.Rect(60, 45, 90, 75)}
	primitive := &svgNode{name: "feBlend", attrs: map[string]string{"in2": "second"}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(20, 15, 70, 60)
	if got != want {
		t.Fatalf("clipped input subregion = %v, want %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionIgnoresIn2ForSingleInputPrimitive(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 80)
	current := image.Rect(10, 12, 30, 32)
	named := map[string]image.Rectangle{"unrelated": image.Rect(60, 40, 90, 70)}
	primitive := &svgNode{name: "feGaussianBlur", attrs: map[string]string{"in2": "unrelated"}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	if got != current {
		t.Fatalf("single-input primitive subregion = %v, want current input %v", got, current)
	}
}

func TestFilterPrimitiveInputRegionStandardInputsForceFullFilterRegion(t *testing.T) {
 filterRegion := image.Rect(7, 9, 107, 89)
 current := image.Rect(12, 14, 22, 24)
 named := map[string]image.Rectangle{"small": image.Rect(40, 30, 50, 40)}
 for _, standard := range []string{"SourceGraphic", "SourceAlpha", "BackgroundImage", "BackgroundAlpha", "FillPaint", "StrokePaint"} {
  t.Run(standard, func(t *testing.T) {
   primitive := &svgNode{name: "feBlend", attrs: map[string]string{"in": standard, "in2": "small"}}
   got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
   if got != filterRegion {
    t.Fatalf("standard input union = %v, want full filter region %v", got, filterRegion)
   }
  })
 }
}

// Consolidated from filter_primitive_input_subregion_render_test.go
func TestSVGFilterMergePreservesMultipleNamedInputSubregions(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
  <defs>
   <filter id="merge" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse">
    <feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
    <feFlood flood-color="blue" x="5" y="1" width="2" height="2" result="right"/>
    <feMerge>
     <feMergeNode in="left"/>
     <feMergeNode in="right"/>
    </feMerge>
   </filter>
  </defs>
  <rect width="8" height="5" fill="green" filter="url(#merge)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 5})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 5; y++ {
  for x := 0; x < 8; x++ {
   got := img.RGBAAt(x, y)
   left := x >= 1 && x < 3 && y >= 1 && y < 3
   right := x >= 5 && x < 7 && y >= 1 && y < 3
   if left {
    if got.R < 240 || got.B > 15 || got.A < 240 { t.Errorf("left pixel (%d,%d) = %#v, want opaque red", x,y,got) }
   } else if right {
    if got.B < 240 || got.R > 15 || got.A < 240 { t.Errorf("right pixel (%d,%d) = %#v, want opaque blue", x,y,got) }
   } else if got.A != 0 { t.Errorf("outside merge union (%d,%d) = %#v, want transparent",x,y,got) }
  }
 }
}

func TestSVGFilterMergePreservesImplicitCurrentAndNamedInputSubregions(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
  <defs>
   <filter id="merge" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse">
    <feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
    <feFlood flood-color="blue" x="5" y="1" width="2" height="2"/>
    <feMerge>
     <feMergeNode/>
     <feMergeNode in="left"/>
    </feMerge>
   </filter>
  </defs>
  <rect width="8" height="5" fill="green" filter="url(#merge)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 5})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 5; y++ {
  for x := 0; x < 8; x++ {
   got := img.RGBAAt(x, y)
   left := x >= 1 && x < 3 && y >= 1 && y < 3
   current := x >= 5 && x < 7 && y >= 1 && y < 3
   if left {
    if got.R < 240 || got.B > 15 || got.A < 240 { t.Errorf("named input pixel (%d,%d) = %#v, want opaque red", x,y,got) }
   } else if current {
    if got.B < 240 || got.R > 15 || got.A < 240 { t.Errorf("implicit current pixel (%d,%d) = %#v, want opaque blue", x,y,got) }
   } else if got.A != 0 { t.Errorf("outside merge union (%d,%d) = %#v, want transparent",x,y,got) }
  }
 }
}

func TestSVGFilterDisplacementMapKeepsBothInputSubregions(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
  <defs>
   <filter id="displace" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
    <feFlood flood-color="red" x="1" y="1" width="2" height="2"/>
    <feFlood flood-color="white" x="5" y="1" width="2" height="2" result="map"/>
    <feDisplacementMap in2="map" scale="0"/>
   </filter>
  </defs>
  <rect width="8" height="5" fill="green" filter="url(#displace)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 5})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 5; y++ {
  for x := 0; x < 8; x++ {
   got := img.RGBAAt(x, y)
   inside := x >= 1 && x < 3 && y >= 1 && y < 3
   if inside {
    if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 { t.Errorf("source pixel (%d,%d) = %#v, want opaque red",x,y,got) }
   } else if got.A != 0 { t.Errorf("pixel outside source output at (%d,%d) = %#v, want transparent",x,y,got) }
  }
 }
}

func TestSVGFilterTileRepeatsExplicitInputPrimitiveSubregion(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
  <defs>
   <filter id="tile" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse">
    <feFlood flood-color="red" x="1" y="1" width="2" height="2"/>
    <feTile/>
   </filter>
  </defs>
  <rect width="8" height="6" fill="green" filter="url(#tile)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 6})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 6; y++ {
  for x := 0; x < 8; x++ {
   got := img.RGBAAt(x, y)
   if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
    t.Errorf("tiled pixel (%d,%d) = %#v, want opaque red", x, y, got)
   }
  }
 }
}

func TestSVGFilterSourceGraphicIsClippedToFilterRegionBeforeFiltering(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
  <defs>
   <filter id="clip" filterUnits="userSpaceOnUse" x="2" y="0" width="4" height="4" primitiveUnits="userSpaceOnUse">
    <feGaussianBlur stdDeviation="1"/>
   </filter>
  </defs>
  <rect x="0" y="1" width="2" height="2" fill="red" filter="url(#clip)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 4})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 4; y++ {
  for x := 2; x < 6; x++ {
   if got := img.RGBAAt(x, y); got.A != 0 {
    t.Errorf("pixel inside filter region (%d,%d) = %#v, want transparent because source is outside filter region", x, y, got)
   }
  }
 }
}

func TestSVGFilterSourceAlphaIsDerivedFromClippedSourceGraphic(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
  <defs>
   <filter id="alpha-clip" filterUnits="userSpaceOnUse" x="2" y="0" width="4" height="4" primitiveUnits="userSpaceOnUse">
    <feColorMatrix in="SourceAlpha" type="saturate" values="0"/>
   </filter>
  </defs>
  <rect x="0" y="1" width="2" height="2" fill="red" filter="url(#alpha-clip)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 4})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 4; y++ {
  for x := 2; x < 6; x++ {
   if got := img.RGBAAt(x, y); got.A != 0 {
    t.Errorf("pixel inside filter region (%d,%d) = %#v, want transparent SourceAlpha", x, y, got)
   }
  }
 }
}

func TestSVGFilterTileUsesExplicitNamedInputSubregion(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
  <defs>
   <filter id="named-tile" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse">
    <feFlood flood-color="red" x="0" y="0" width="2" height="2" result="first"/>
    <feFlood flood-color="blue" x="4" y="0" width="2" height="2" result="second"/>
    <feTile in="first"/>
   </filter>
  </defs>
  <rect width="8" height="4" fill="green" filter="url(#named-tile)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 4})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 4; y++ {
  for x := 0; x < 8; x++ {
   got := img.RGBAAt(x, y)
   if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
    t.Errorf("tiled pixel (%d,%d) = %#v, want opaque red from named first result", x, y, got)
   }
  }
 }
}

func TestSVGFilterTileUsesLatestDuplicateResultAndSubregion(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
  <defs>
   <filter id="duplicate-result" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse">
    <feFlood flood-color="red" x="0" y="0" width="2" height="2" result="shared"/>
    <feFlood flood-color="blue" x="4" y="0" width="2" height="2" result="shared"/>
    <feTile in="shared"/>
   </filter>
  </defs>
  <rect width="8" height="4" fill="green" filter="url(#duplicate-result)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 4})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 4; y++ {
  for x := 0; x < 8; x++ {
   got := img.RGBAAt(x, y)
   if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
    t.Errorf("tiled pixel (%d,%d) = %#v, want opaque blue from latest shared result", x, y, got)
   }
  }
 }
}

func TestSVGFilterDisplacementMapPartialRegionInheritsBothNamedInputs(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<filter id="partial-displace" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="source"/>
				<feFlood flood-color="white" x="5" y="3" width="2" height="2" result="map"/>
				<feDisplacementMap in="source" in2="map" scale="0" x="0"/>
			</filter>
		</defs>
		<rect width="8" height="5" fill="green" filter="url(#partial-displace)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			insideSource := x >= 1 && x < 3 && y >= 1 && y < 3
			if insideSource {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("displacement source pixel at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside named source output at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGFilterDisplacementMapNonZeroScaleRespectsPartialPrimitiveRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs>
			<filter id="displace-clip" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="2" y="1" width="2" height="2" result="source"/>
				<feFlood flood-color="white" x="2" y="1" width="2" height="2" result="map"/>
				<feDisplacementMap in="source" in2="map" scale="2" x="2" width="1"/>
			</filter>
		</defs>
		<rect width="6" height="4" fill="green" filter="url(#displace-clip)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 6, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			if x == 2 && y >= 1 && y < 3 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("displaced pixel at (%d,%d) = %#v, want opaque red sampled one pixel to the right", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside narrow displacement primitive region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestDisplacementMapTreatsTransparentMapPixelsAsZeroChannels(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 4, 1))
	source.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})

	tests := []struct {
		name     string
		mapImage *image.RGBA
	}{
		{name: "transparent pixel inside map bounds", mapImage: image.NewRGBA(image.Rect(0, 0, 4, 1))},
		{name: "pixel outside map bounds", mapImage: image.NewRGBA(image.Rect(0, 0, 2, 1))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 4, 1))
			displacementMapRGBA(dst, source, tt.mapImage, 2, 0, 1)
			got := dst.RGBAAt(2, 0)
			if got.R != 255 || got.G != 0 || got.B != 0 || got.A != 255 {
				t.Fatalf("displaced pixel = %#v, want opaque red sampled one pixel to the left", got)
			}
			for x := 0; x < 4; x++ {
				if x == 2 {
					continue
				}
				if got := dst.RGBAAt(x, 0); got.A != 0 {
					t.Errorf("unexpected output at x=%d: %#v, want transparent", x, got)
				}
			}
		})
	}
}

func TestDisplacementMapSupportsEachChannelSelector(t *testing.T) {
	tests := []struct {
		name    string
		channel int
		mapped  color.RGBA
	}{
		{name: "red", channel: 0, mapped: color.RGBA{R: 0, G: 255, B: 255, A: 255}},
		{name: "green", channel: 1, mapped: color.RGBA{R: 255, G: 0, B: 255, A: 255}},
		{name: "blue", channel: 2, mapped: color.RGBA{R: 255, G: 255, B: 0, A: 255}},
		{name: "alpha", channel: 3, mapped: color.RGBA{R: 0, G: 0, B: 0, A: 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 4, 3))
			source.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})
			mapImage := image.NewRGBA(image.Rect(0, 0, 4, 3))
			mapImage.SetRGBA(2, 1, tt.mapped)
			dst := image.NewRGBA(image.Rect(0, 0, 4, 3))

			displacementMapRGBA(dst, source, mapImage, 2, tt.channel, tt.channel)

			got := dst.RGBAAt(2, 1)
			if got.R != 255 || got.G != 0 || got.B != 0 || got.A != 255 {
				t.Fatalf("selected %s channel output = %#v, want opaque red sampled at (1,0)", tt.name, got)
			}
		})
	}
}

func TestDisplacementMapUnpremultipliesSemiTransparentRGBChannels(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 4, 3))
	source.SetRGBA(3, 2, color.RGBA{R: 255, A: 255})

	// image.RGBA stores premultiplied values: this pixel represents opaque
	// white at 50% alpha. SVG RGB channel selectors must recover 255, not 128.
	mapImage := image.NewRGBA(image.Rect(0, 0, 4, 3))
	mapImage.SetRGBA(2, 1, color.RGBA{R: 128, G: 128, B: 128, A: 128})
	dst := image.NewRGBA(image.Rect(0, 0, 4, 3))

	displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

	got := dst.RGBAAt(2, 1)
	if got.R != 255 || got.G != 0 || got.B != 0 || got.A != 255 {
		t.Fatalf("semi-transparent RGB displacement output = %#v, want opaque red sampled at (3,2)", got)
	}
}

func TestSampleFilterBilinearUsesTransparentPixelsOutsideNonZeroSourceBounds(t *testing.T) {
	source := image.NewRGBA(image.Rect(5, 7, 7, 9))
	source.SetRGBA(5, 7, color.RGBA{R: 255, A: 255})

	tests := []struct {
		name string
		x, y float64
		want uint8
	}{
		{name: "half pixel beyond left edge", x: 4.5, y: 7, want: 128},
		{name: "quarter pixel at top left corner", x: 4.5, y: 6.5, want: 64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			sampleFilterBilinear(dst, 0, 0, source, tt.x, tt.y)
			got := dst.RGBAAt(0, 0)
			if got.R != tt.want || got.G != 0 || got.B != 0 || got.A != tt.want {
				t.Fatalf("sample at (%v,%v) = %#v, want premultiplied red with alpha %d", tt.x, tt.y, got, tt.want)
			}
		})
	}
}

func TestSampleFilterBilinearHandlesFarAndNonFiniteCoordinates(t *testing.T) {
	source := image.NewRGBA(image.Rect(5, 7, 7, 9))
	source.SetRGBA(6, 8, color.RGBA{R: 255, A: 255})

	tests := []struct {
		name string
		x, y float64
		want uint8
	}{
		{name: "half pixel beyond right edge", x: 6.5, y: 8, want: 128},
		{name: "half pixel beyond bottom edge", x: 6, y: 8.5, want: 128},
		{name: "quarter contribution beyond bottom right corner", x: 6.5, y: 8.5, want: 64},
		{name: "fully beyond right edge", x: 7, y: 8, want: 0},
		{name: "fully beyond bottom edge", x: 6, y: 9, want: 0},
		{name: "not a number", x: math.NaN(), y: 8, want: 0},
		{name: "positive infinity", x: math.Inf(1), y: 8, want: 0},
		{name: "negative infinity", x: 6, y: math.Inf(-1), want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			sampleFilterBilinear(dst, 0, 0, source, tt.x, tt.y)
			got := dst.RGBAAt(0, 0)
			if got.R != tt.want || got.G != 0 || got.B != 0 || got.A != tt.want {
				t.Fatalf("sample at (%v,%v) = %#v, want premultiplied red with alpha %d", tt.x, tt.y, got, tt.want)
			}
		})
	}
}
