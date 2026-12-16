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

// Consolidated from filter_bilinear_sampling_test.go
func TestSampleFilterBilinearInterpolatesAgainstTransparentOutsideBounds(t *testing.T) {
	src := image.NewRGBA(image.Rect(10, 20, 12, 22))
	src.SetRGBA(10, 20, color.RGBA{R: 200, A: 255})

	tests := []struct {
		name string
		x, y float64
		want color.RGBA
	}{
		{
			name: "top-left fractional fringe",
			x:    9.5,
			y:    19.5,
			want: color.RGBA{R: 50, A: 64},
		},
		{
			name: "right edge fractional fringe",
			x:    10.5,
			y:    20.5,
			want: color.RGBA{R: 50, A: 64},
		},
		{
			name: "fully outside interpolation fringe",
			x:    8.9,
			y:    19.5,
			want: color.RGBA{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
			sampleFilterBilinear(dst, 0, 0, src, tt.x, tt.y)
			if got := dst.RGBAAt(0, 0); got != tt.want {
				t.Fatalf("sampleFilterBilinear() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestSampleFilterBilinearUsesSourceBoundsOrigin(t *testing.T) {
	src := image.NewRGBA(image.Rect(-4, 7, -2, 9))
	src.SetRGBA(-3, 8, color.RGBA{G: 180, A: 255})

	dst := image.NewRGBA(image.Rect(5, 6, 6, 7))
	sampleFilterBilinear(dst, 5, 6, src, -3, 8)

	if got := dst.RGBAAt(5, 6); got != (color.RGBA{G: 180, A: 255}) {
		t.Fatalf("sample at source's non-zero origin = %#v, want opaque green pixel", got)
	}
}

func TestSampleFilterBilinearInterpolatesPremultipliedChannels(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	// A fully transparent source pixel must contribute no hidden RGB.
	src.SetRGBA(1, 0, color.RGBA{R: 255, G: 80, B: 40, A: 0})

	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	sampleFilterBilinear(dst, 0, 0, src, 0.5, 0)

	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 128, A: 128}) {
		t.Fatalf("midpoint sample = %#v, want premultiplied red with half alpha", got)
	}
}

// Consolidated related test coverage.
func TestSampleFilterBilinearPreservesPixelCentersAroundNegativeOrigin(t *testing.T) {
	source := image.NewRGBA(image.Rect(-2, 4, 1, 5))
	source.SetRGBA(-2, 4, color.RGBA{R: 255, A: 255})
	source.SetRGBA(-1, 4, color.RGBA{G: 255, A: 255})
	source.SetRGBA(0, 4, color.RGBA{B: 255, A: 255})

	coordinates := []struct {
		name string
		x    float64
	}{
		{name: "exact pixel center", x: -1},
		{name: "one ULP below center", x: math.Nextafter(-1, math.Inf(-1))},
		{name: "one ULP above center", x: math.Nextafter(-1, math.Inf(1))},
	}

	for _, tt := range coordinates {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			sampleFilterBilinear(dst, 0, 0, source, tt.x, 4)
			if got := dst.RGBAAt(0, 0); got != (color.RGBA{G: 255, A: 255}) {
				t.Fatalf("sample at x=%.17g = %#v, want exact green pixel", tt.x, got)
			}
		})
	}
}

func TestSampleFilterBilinearBlendsTransparentOutsideNonZeroOrigin(t *testing.T) {
	source := image.NewRGBA(image.Rect(7, -3, 8, -2))
	source.SetRGBA(7, -3, color.RGBA{R: 255, A: 255})

	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	sampleFilterBilinear(dst, 0, 0, source, 6.5, -3)
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 128, A: 128}) {
		t.Fatalf("half-outside sample = %#v, want half-alpha red", got)
	}
}

// Consolidated from filter_blend_test.go
// Source: filter_blend_test.go
// Source: filter_blend_test.go
// Source: filter_blend_test.go
// Source: filter_blend_test.go
// Source: filter_blend_test.go
// Source: filter_blend_color_interpolation_test.go
func TestSVGFilterBlendHonorsColorInterpolation(t *testing.T) {
	render := func(filterAttrs, primitiveAttrs string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f" ` + filterAttrs + `>
				<feFlood flood-color="blue" flood-opacity="0.5" result="blue"/>
				<feBlend in="SourceGraphic" in2="blue" mode="normal" ` + primitiveAttrs + `/>
			</filter></defs>
			<rect width="8" height="8" fill="red" fill-opacity="0.5" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(filterAttrs=%q, primitiveAttrs=%q): %v", filterAttrs, primitiveAttrs, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	defaultResult := render("", "")
	explicitLinear := render(`color-interpolation-filters="linearRGB"`, "")
	explicitSRGB := render(`color-interpolation-filters="sRGB"`, "")
	primitiveOverride := render(`color-interpolation-filters="sRGB"`, `color-interpolation-filters="linearRGB"`)

	if !bytes.Equal(defaultResult, explicitLinear) {
		t.Fatal("feBlend default color-interpolation-filters must be equivalent to explicit linearRGB")
	}
	if !bytes.Equal(defaultResult, primitiveOverride) {
		t.Fatal("feBlend primitive-level linearRGB must override filter-level sRGB")
	}
	if bytes.Equal(defaultResult, explicitSRGB) {
		t.Fatal("feBlend sRGB output must differ from the default linearRGB output for translucent red/blue inputs")
	}
}

// Source: filter_blend_contract_test.go
func TestSVGFilterBlendDefaultInputMatchesSourceGraphic(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inputAttribute := ""
		if input != "" {
			inputAttribute = ` in="` + input + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feBlend` + inputAttribute + ` in2="SourceGraphic" mode="normal"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(input=%q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	if omitted, explicit := render(""), render("SourceGraphic"); !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted first-primitive feBlend in must default to SourceGraphic")
	}
}

func TestSVGFilterBlendDefaultInputUsesPreviousPrimitiveResult(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inputAttribute := ""
		if input != "" {
			inputAttribute = ` in="` + input + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
				<feBlend` + inputAttribute + ` in2="SourceGraphic" mode="normal"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(input=%q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	if omitted, explicit := render(""), render("backdrop"); !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted feBlend in after a primitive must default to its previous result")
	}
}

func TestSVGFilterBlendRequiresSecondInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feBlend mode="normal"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	if _, err := Render(source, opts); err == nil {
		t.Fatal("feBlend without required in2 must be rejected")
	}
}

func TestSVGFilterBlendDefaultSubregionUnionsBothInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 10, 10)
	named := map[string]image.Rectangle{
		"left":  image.Rect(1, 1, 3, 3),
		"right": image.Rect(6, 6, 9, 9),
	}
	primitive := &svgNode{
		name:  "feBlend",
		attrs: map[string]string{"in": "left", "in2": "right"},
	}

	got := filterPrimitiveInputRegion(primitive, image.Rect(2, 2, 4, 4), filterRegion, named)
	want := image.Rect(1, 1, 9, 9)
	if got != want {
		t.Fatalf("feBlend default subregion = %v, want union %v", got, want)
	}
}

func TestSVGFilterBlendDefaultSubregionIncludesCurrentWhenInIsOmitted(t *testing.T) {
	filterRegion := image.Rect(0, 0, 10, 10)
	current := image.Rect(2, 2, 4, 4)
	named := map[string]image.Rectangle{
		"right": image.Rect(6, 6, 12, 12),
	}
	primitive := &svgNode{
		name:  "feBlend",
		attrs: map[string]string{"in2": "right"},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(2, 2, 10, 10)
	if got != want {
		t.Fatalf("feBlend default subregion = %v, want clipped union %v", got, want)
	}
}

// Source: filter_blend_default_input_region_render_test.go
func TestSVGBlendOmittedInputUsesCurrentAndUnionsNamedInputRegions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
		<defs>
			<filter id="blend-default-input-union" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="2" result="right"/>
				<feBlend in2="left"/>
			</filter>
		</defs>
		<rect width="9" height="4" fill="white" filter="url(#blend-default-input-union)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 9, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case x >= 1 && x < 3 && y >= 1 && y < 3:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("left blend input at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case x >= 6 && x < 8 && y >= 1 && y < 3:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("current blend input at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside blend input union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_blend_disjoint_translucent_inputs_render_test.go
func TestSVGBlendDisjointTranslucentInputsPreserveEachAlpha(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="blend-disjoint-translucent-inputs" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.25" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.75" x="5" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#blend-disjoint-translucent-inputs)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertPixel := func(x, y int, want [4]uint8, tolerance uint8) {
		t.Helper()
		got := img.RGBAAt(x, y)
		values := [4]uint8{got.R, got.G, got.B, got.A}
		for channel := range values {
			delta := int(values[channel]) - int(want[channel])
			if delta < 0 {
				delta = -delta
			}
			if delta > int(tolerance) {
				t.Errorf("pixel at (%d,%d) channel %d = %d, want %d ± %d (pixel %#v)", x, y, channel, values[channel], want[channel], tolerance, got)
			}
		}
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			switch {
			case y == 1 && x >= 1 && x < 3:
				// With no backdrop sample, the source retains its own alpha.
				assertPixel(x, y, [4]uint8{64, 0, 0, 64}, 3)
			case y == 1 && x >= 5 && x < 7:
				// With no source sample, the backdrop remains unchanged.
				assertPixel(x, y, [4]uint8{0, 0, 191, 191}, 3)
			default:
				if got := img.RGBAAt(x, y); got.A != 0 {
					t.Errorf("pixel outside disjoint input regions at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_blend_explicit_subregion_render_test.go
func TestSVGBlendExplicitPrimitiveSubregionClipsResult(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="blend-explicit-subregion" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" result="source"/>
				<feFlood flood-color="blue" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal" x="2" y="1" width="4" height="2"/>
			</filter>
		</defs>
		<rect width="8" height="4" fill="white" filter="url(#blend-explicit-subregion)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x >= 2 && x < 6 && y >= 1 && y < 3 {
				if got.R > 15 || got.G > 15 || got.B < 240 || got.A < 240 {
					t.Errorf("pixel inside feBlend subregion at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside feBlend subregion at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_blend_filter_region_intersection_test.go
func TestSVGBlendPrimitiveSubregionIsClippedToFilterRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="blend-filter-intersection" filterUnits="userSpaceOnUse" x="2" y="1" width="4" height="2" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" result="source"/>
				<feFlood flood-color="blue" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal" x="0" y="0" width="8" height="4"/>
			</filter>
		</defs>
		<rect width="8" height="4" fill="white" filter="url(#blend-filter-intersection)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x >= 2 && x < 6 && y >= 1 && y < 3 {
				if got.R > 15 || got.G > 15 || got.B < 240 || got.A < 240 {
					t.Errorf("pixel inside filter/primitive intersection at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside filter/primitive intersection at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_blend_merge_named_input_region_render_test.go
func TestSVGFilterBlendUsesUnionOfNamedInputSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
			<feFlood flood-color="blue" x="4" y="0" width="1" height="1" result="right"/>
			<feBlend in="left" in2="right" mode="normal"/>
		</filter></defs>
		<rect width="5" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	left, middle, right := img.RGBAAt(0, 0), img.RGBAAt(2, 0), img.RGBAAt(4, 0)
	if left.R < 240 || left.B > 8 || left.A < 240 { t.Errorf("left blend input = %#v, want opaque red", left) }
	if middle.A != 0 { t.Errorf("outside blend input union = %#v, want transparent", middle) }
	if right.B < 240 || right.R > 8 || right.A < 240 { t.Errorf("right blend input = %#v, want opaque blue", right) }
}

func TestSVGFilterMergeUsesUnionOfNamedMergeNodeSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
			<feFlood flood-color="blue" x="4" y="0" width="1" height="1" result="right"/>
			<feMerge><feMergeNode in="left"/><feMergeNode in="right"/></feMerge>
		</filter></defs>
		<rect width="5" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	left, middle, right := img.RGBAAt(0, 0), img.RGBAAt(2, 0), img.RGBAAt(4, 0)
	if left.R < 240 || left.B > 8 || left.A < 240 { t.Errorf("left merge node = %#v, want opaque red", left) }
	if middle.A != 0 { t.Errorf("outside merge-node union = %#v, want transparent", middle) }
	if right.B < 240 || right.R > 8 || right.A < 240 { t.Errorf("right merge node = %#v, want opaque blue", right) }
}

// Source: filter_blend_modes_matrix_test.go
func TestBlendFilterSurfacesAllModesAlphaMatrix(t *testing.T) {
	modes := []string{
		"normal", "multiply", "screen", "overlay", "darken", "lighten",
		"color-dodge", "color-burn", "hard-light", "soft-light",
		"difference", "exclusion", "hue", "saturation", "color", "luminosity",
	}
	samples := [][2][4]uint8{
		{{0, 0, 0, 0}, {32, 64, 96, 128}},
		{{128, 32, 16, 128}, {0, 0, 0, 0}},
		{{64, 32, 16, 128}, {32, 64, 96, 128}},
		{{255, 0, 0, 255}, {0, 255, 0, 255}},
		{{0, 0, 0, 255}, {255, 255, 255, 255}},
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			for sampleIndex, sample := range samples {
				source := image.NewRGBA(image.Rect(0, 0, 1, 1))
				backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
				regular := image.NewRGBA(image.Rect(0, 0, 1, 1))
				noComposite := image.NewRGBA(image.Rect(0, 0, 1, 1))
				copy(source.Pix, sample[0][:])
				copy(backdrop.Pix, sample[1][:])

				blendFilterSurfaces(regular, source, backdrop, mode)
				blendFilterSurfacesNoComposite(noComposite, source, backdrop, mode)

				wantRegularAlpha := filterByte((float64(sample[0][3])/255+
					float64(sample[1][3])/255-
					float64(sample[0][3])/255*float64(sample[1][3])/255)*255)
				if regular.Pix[3] != wantRegularAlpha {
					t.Errorf("sample %d regular alpha=%d, want %d", sampleIndex, regular.Pix[3], wantRegularAlpha)
				}
				if noComposite.Pix[3] != sample[0][3] {
					t.Errorf("sample %d no-composite alpha=%d, want source alpha %d", sampleIndex, noComposite.Pix[3], sample[0][3])
				}
				for channel := 0; channel < 3; channel++ {
					if regular.Pix[channel] > regular.Pix[3] {
						t.Errorf("sample %d regular channel %d=%d exceeds alpha %d", sampleIndex, channel, regular.Pix[channel], regular.Pix[3])
					}
					if noComposite.Pix[channel] > noComposite.Pix[3] {
						t.Errorf("sample %d no-composite channel %d=%d exceeds alpha %d", sampleIndex, channel, noComposite.Pix[channel], noComposite.Pix[3])
					}
				}
			}
		})
	}
}

func TestSVGFeBlendAllModesColorSpacesAndAlphaCombinations(t *testing.T) {
	modes := []string{
		"normal", "multiply", "screen", "overlay", "darken", "lighten",
		"color-dodge", "color-burn", "hard-light", "soft-light",
		"difference", "exclusion", "hue", "saturation", "color", "luminosity",
	}
	alphaPairs := [][2]string{{"0.25", "0.75"}, {"0.5", "0.5"}, {"1", "1"}}
	for _, mode := range modes {
		for _, colorSpace := range []string{"sRGB", "linearRGB"} {
			for _, alphaPair := range alphaPairs {
				for _, noComposite := range []bool{false, true} {
					name := fmt.Sprintf("%s/%s/source-alpha-%s/backdrop-alpha-%s/no-composite-%t",
						mode, colorSpace, alphaPair[0], alphaPair[1], noComposite)
					t.Run(name, func(t *testing.T) {
						attribute := ""
						if noComposite {
							attribute = ` no-composite="no-composite"`
						}
						svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
						<defs><filter id="f" color-interpolation-filters="%s">
						<feFlood flood-color="#cc4d1a" flood-opacity="%s" result="source"/>
						<feFlood flood-color="#336699" flood-opacity="%s" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="%s"%s/>
						</filter></defs><rect width="2" height="2" fill="white" filter="url(#f)"/>
						</svg>`, colorSpace, alphaPair[0], alphaPair[1], mode, attribute)
						if _, err := Render([]byte(svg), Options{Width: 2, Height: 2}); err != nil {
							t.Fatalf("Render rejected valid feBlend case: %v", err)
						}
					})
				}
			}
		}
	}
}


func TestBlendFilterSurfacesNoCompositeMixingFormula(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
	got := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// Premultiplied source: straight RGB ~= (0.8, 0.4, 0.2), alpha ~= 0.5.
	copy(source.Pix, []byte{102, 51, 26, 128})
	// Premultiplied backdrop: straight RGB ~= (0.2, 0.6, 0.8), alpha ~= 0.25.
	copy(backdrop.Pix, []byte{13, 38, 51, 64})

	blendFilterSurfacesNoComposite(got, source, backdrop, "normal")
	for channel := 0; channel < 4; channel++ {
		if got.Pix[channel] != source.Pix[channel] {
			t.Errorf("normal no-composite channel %d = %d, want source value %d", channel, got.Pix[channel], source.Pix[channel])
		}
	}

	blendFilterSurfacesNoComposite(got, source, backdrop, "multiply")
	sourceAlpha := float64(source.Pix[3]) / 255
	backdropAlpha := float64(backdrop.Pix[3]) / 255
	for channel := 0; channel < 3; channel++ {
		sourcePremultiplied := float64(source.Pix[channel]) / 255
		backdropStraight := float64(backdrop.Pix[channel]) / 255 / backdropAlpha
		sourceStraight := sourcePremultiplied / sourceAlpha
		blend := sourceStraight * backdropStraight
		mixed := (1-backdropAlpha)*sourceStraight + backdropAlpha*blend
		want := filterByte(mixed * sourceAlpha * 255)
		if got.Pix[channel] != want {
			t.Errorf("multiply no-composite channel %d = %d, want %d", channel, got.Pix[channel], want)
		}
	}
	if got.Pix[3] != source.Pix[3] {
		t.Errorf("multiply no-composite alpha = %d, want source alpha %d", got.Pix[3], source.Pix[3])
	}
}

func TestBlendFilterSurfacesNonOverlappingInputBounds(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backdrop := image.NewRGBA(image.Rect(1, 0, 2, 1))
	regular := image.NewRGBA(image.Rect(0, 0, 2, 1))
	noComposite := image.NewRGBA(image.Rect(0, 0, 2, 1))
	copy(source.Pix, []byte{80, 40, 20, 128})
	copy(backdrop.Pix, []byte{10, 20, 30, 64})

	blendFilterSurfaces(regular, source, backdrop, "multiply")
	blendFilterSurfacesNoComposite(noComposite, source, backdrop, "multiply")

	sourcePixel := regular.PixOffset(0, 0)
	backdropPixel := regular.PixOffset(1, 0)
	if got := regular.Pix[sourcePixel : sourcePixel+4]; got[0] != 80 || got[1] != 40 || got[2] != 20 || got[3] != 128 {
		t.Errorf("regular source-only pixel = %v, want source pixel", got)
	}
	if got := regular.Pix[backdropPixel : backdropPixel+4]; got[0] != 10 || got[1] != 20 || got[2] != 30 || got[3] != 64 {
		t.Errorf("regular backdrop-only pixel = %v, want backdrop pixel", got)
	}
	if got := noComposite.Pix[noComposite.PixOffset(0, 0) : noComposite.PixOffset(0, 0)+4]; got[0] != 80 || got[1] != 40 || got[2] != 20 || got[3] != 128 {
		t.Errorf("no-composite source-only pixel = %v, want source pixel", got)
	}
	if got := noComposite.Pix[noComposite.PixOffset(1, 0) : noComposite.PixOffset(1, 0)+4]; got[0] != 0 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Errorf("no-composite backdrop-only pixel = %v, want transparent pixel", got)
	}
}

func TestFilterColorInterpolationDefaultsToLinearRGB(t *testing.T) {
	for _, tc := range []struct {
		name string
		attrs map[string]string
		want string
	}{
		{name: "omitted", attrs: map[string]string{}, want: "linearRGB"},
		{name: "initial", attrs: map[string]string{"color-interpolation-filters": "initial"}, want: "linearRGB"},
		{name: "auto", attrs: map[string]string{"color-interpolation-filters": "auto"}, want: "linearRGB"},
		{name: "explicit sRGB", attrs: map[string]string{"color-interpolation-filters": "sRGB"}, want: "sRGB"},
		{name: "explicit linearRGB", attrs: map[string]string{"color-interpolation-filters": "linearRGB"}, want: "linearRGB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := filterColorInterpolation(&svgNode{attrs: tc.attrs}, nil)
			if err != nil {
				t.Fatalf("filterColorInterpolation() error = %v", err)
			}
			if got != tc.want {
				t.Errorf("filterColorInterpolation() = %q, want %q", got, tc.want)
			}
		})
	}
}

// Source: filter_blend_named_input_union_subregion_render_test.go
// feBlend's implicit primitive region must cover both named input subregions.
func TestSVGFilterBlendDefaultSubregionUnionsNamedInputs(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="3">
		<defs>
			<filter id="blend-two-input-union" filterUnits="userSpaceOnUse"
				x="0" y="0" width="9" height="3" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="1" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="1" result="right"/>
				<feBlend in="left" in2="right" mode="normal"/>
			</filter>
		</defs>
		<rect width="9" height="3" fill="white" filter="url(#blend-two-input-union)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x >= 1 && x < 3:
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Errorf("left input pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case y == 1 && x >= 6 && x < 8:
				if got.B < 240 || got.R > 8 || got.G > 8 || got.A < 240 {
					t.Errorf("right input pixel (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside union of blend input subregions (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_blend_no_composite_alpha_edge_test.go
func TestBlendFilterSurfacesNoCompositeTransparentInputs(t *testing.T) {
	tests := []struct {
		name string
		source [4]uint8
		backdrop [4]uint8
		want [4]uint8
	}{
		{
			name: "transparent source stays transparent",
			source: [4]uint8{0, 0, 0, 0},
			backdrop: [4]uint8{0, 0, 255, 255},
			want: [4]uint8{0, 0, 0, 0},
		},
		{
			name: "transparent backdrop leaves source unchanged",
			source: [4]uint8{128, 32, 0, 128},
			backdrop: [4]uint8{0, 0, 0, 0},
			want: [4]uint8{128, 32, 0, 128},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(a.Pix, tc.source[:])
			copy(b.Pix, tc.backdrop[:])

			blendFilterSurfacesNoComposite(dst, a, b, "screen")
			for channel, want := range tc.want {
				if got := dst.Pix[channel]; got != want {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got, want, dst.Pix)
				}
			}
		})
	}
}

func TestSVGBlendInvalidNoCompositeValueUsesSourceOver(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
		<defs>
			<filter id="blend-invalid-no-composite" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="1" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="multiply" no-composite="invalid"/>
			</filter>
		</defs>
		<rect width="5" height="3" fill="white" filter="url(#blend-invalid-no-composite)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 5, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(1, 1)
	want := [4]uint8{64, 0, 64, 191}
	values := [4]uint8{got.R, got.G, got.B, got.A}
	for channel := range values {
		delta := int(values[channel]) - int(want[channel])
		if delta < 0 {
			delta = -delta
		}
		if delta > 4 {
			t.Errorf("channel %d = %d, want %d ± 4 (pixel %#v)", channel, values[channel], want[channel], got)
		}
	}
}

// Source: filter_blend_no_composite_alpha_matrix_test.go
func TestBlendFilterSurfacesNoCompositeAlphaMatrix(t *testing.T) {
	modes := []string{"normal", "multiply", "screen", "darken", "lighten"}
	sourceAlphas := []uint8{64, 128, 255}
	backdropAlphas := []uint8{0, 64, 128, 255}

	for _, mode := range modes {
		for _, sourceAlpha := range sourceAlphas {
			for _, backdropAlpha := range backdropAlphas {
				name := mode + "/source-" + string(rune('0'+sourceAlpha/64)) + "/backdrop-" + string(rune('0'+backdropAlpha/64))
				t.Run(name, func(t *testing.T) {
					a := image.NewRGBA(image.Rect(0, 0, 1, 1))
					b := image.NewRGBA(image.Rect(0, 0, 1, 1))
					dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
					a.Pix = []uint8{filterByte(0.8 * float64(sourceAlpha)), filterByte(0.4 * float64(sourceAlpha)), filterByte(0.2 * float64(sourceAlpha)), sourceAlpha}
					b.Pix = []uint8{filterByte(0.2 * float64(backdropAlpha)), filterByte(0.6 * float64(backdropAlpha)), filterByte(0.9 * float64(backdropAlpha)), backdropAlpha}

					blendFilterSurfacesNoComposite(dst, a, b, mode)

					if got := dst.Pix[3]; got != sourceAlpha {
						t.Fatalf("output alpha = %d, want source alpha %d", got, sourceAlpha)
					}
					for channel := 0; channel < 3; channel++ {
						if got := dst.Pix[channel]; got > sourceAlpha {
							t.Errorf("premultiplied channel %d = %d exceeds retained alpha %d (pixel %v)", channel, got, sourceAlpha, dst.Pix)
						}
					}
					if backdropAlpha == 0 {
						for channel := 0; channel < 4; channel++ {
							if got, want := dst.Pix[channel], a.Pix[channel]; got != want {
								t.Errorf("transparent-backdrop channel %d = %d, want unchanged source %d", channel, got, want)
							}
						}
					}
				})
			}
		}
	}
}

// Source: filter_blend_no_composite_chain_render_test.go
func TestSVGBlendNoCompositeNamedResultChainingAndRegions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="3">
		<defs>
			<filter id="chain" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="2" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="multiply" no-composite="no-composite" result="first-pass"/>
				<feBlend in="first-pass" in2="backdrop" mode="screen" no-composite="no-composite"/>
			</filter>
		</defs>
		<rect width="6" height="3" fill="white" filter="url(#chain)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 6, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// The first no-composite blend is named and consumed by the next
	// primitive. The final primitive must retain the first input's alpha
	// and must not expand into the backdrop-only part of the region.
	for y := 0; y < 3; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x == 1:
				if got.A < 124 || got.A > 132 || got.R < 124 || got.R > 132 || got.G > 3 || got.B > 3 {
					t.Errorf("source-only pixel (%d,%d) = %#v, want half-alpha red", x, y, got)
				}
			case y == 1 && x == 2:
				if got.A < 124 || got.A > 132 {
					t.Errorf("overlap pixel (%d,%d) alpha = %d, want retained half source alpha", x, y, got.A)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside chained source region (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_blend_no_composite_default_test.go
func TestSVGBlendNoCompositeOmittedAndEmptyUseSourceOver(t *testing.T) {
	render := func(attribute string) [4]uint8 {
		t.Helper()
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
			<defs>
				<filter id="blend" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="source"/>
					<feFlood flood-color="blue" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="backdrop"/>
					<feBlend in="source" in2="backdrop" mode="multiply" ` + attribute + `/>
				</filter>
			</defs>
			<rect width="3" height="3" fill="white" filter="url(#blend)"/>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 3, Height: 3})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		got := img.RGBAAt(1, 1)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	want := [4]uint8{64, 0, 64, 191}
	for _, tc := range []struct {
		name      string
		attribute string
	}{
		{name: "omitted"},
		{name: "empty", attribute: `no-composite=""`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.attribute)
			for channel := range want {
				delta := int(got[channel]) - int(want[channel])
				if delta < 0 {
					delta = -delta
				}
				if delta > 4 {
					t.Errorf("channel %d = %d, want %d ± 4 (pixel %v)", channel, got[channel], want[channel], got)
				}
			}
		})
	}
}

// Source: filter_blend_no_composite_keyword_test.go
func TestSVGBlendNoCompositeRequiresExactKeyword(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{name: "leading whitespace", value: " no-composite"},
		{name: "trailing whitespace", value: "no-composite "},
		{name: "different casing", value: "No-Composite"},
		{name: "different casing mixed", value: "NO-COMPOSITE"},
		{name: "unknown keyword", value: "composite"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
				<defs>
					<filter id="exact-keyword" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="source"/>
						<feFlood flood-color="blue" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="multiply" no-composite="%s"/>
					</filter>
				</defs>
				<rect width="3" height="3" fill="white" filter="url(#exact-keyword)"/>
			</svg>`, tc.value)

			img, err := Render([]byte(source), Options{Width: 3, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			got := img.RGBAAt(1, 1)
			want := [4]uint8{64, 0, 64, 191}
			values := [4]uint8{got.R, got.G, got.B, got.A}
			for channel := range values {
				delta := int(values[channel]) - int(want[channel])
				if delta < 0 {
					delta = -delta
				}
				if delta > 4 {
					t.Errorf("channel %d = %d, want %d ± 4 (pixel %#v)", channel, values[channel], want[channel], got)
				}
			}
		})
	}
}

// Source: filter_blend_no_composite_modes_render_test.go
func TestSVGBlendNoCompositeRenderModes(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"normal", [4]uint8{128, 0, 0, 128}},
		{"multiply", [4]uint8{64, 0, 0, 128}},
		{"screen", [4]uint8{128, 0, 64, 128}},
		{"darken", [4]uint8{64, 0, 0, 128}},
		{"lighten", [4]uint8{128, 0, 64, 128}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			source := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"5\" height=\"3\"><defs><filter id=\"f\" filterUnits=\"userSpaceOnUse\" x=\"0\" y=\"0\" width=\"5\" height=\"3\" primitiveUnits=\"userSpaceOnUse\" color-interpolation-filters=\"sRGB\"><feFlood flood-color=\"red\" flood-opacity=\"0.5\" x=\"1\" y=\"1\" width=\"3\" height=\"1\" result=\"source\"/><feFlood flood-color=\"blue\" flood-opacity=\"0.5\" x=\"2\" y=\"1\" width=\"3\" height=\"1\" result=\"backdrop\"/><feBlend in=\"source\" in2=\"backdrop\" mode=\"%s\" no-composite=\"no-composite\"/></filter></defs><rect width=\"5\" height=\"3\" fill=\"white\" filter=\"url(#f)\"/></svg>", tc.mode)
			img, err := Render([]byte(source), Options{Width: 5, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 3; y++ {
				for x := 0; x < 5; x++ {
					got := img.RGBAAt(x, y)
					if y == 1 && x >= 1 && x < 4 {
						want := [4]uint8{128, 0, 0, 128}
						if x >= 2 {
							want = tc.want
						}
						values := [4]uint8{got.R, got.G, got.B, got.A}
						for channel := range values {
							delta := int(values[channel]) - int(want[channel])
							if delta < 0 {
								delta = -delta
							}
							if delta > 4 {
								t.Errorf("pixel at (%d,%d) channel %d = %d, want %d ± 4 (pixel %#v)", x, y, channel, values[channel], want[channel], got)
							}
						}
						continue
					}
					if got.A != 0 {
						t.Errorf("pixel outside source region at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}

// Source: filter_blend_no_composite_region_edge_render_test.go
func TestSVGBlendNoCompositeDisjointAndTransparentSourceRegions(t *testing.T) {
	tests := []struct {
		name         string
		sourceX      string
		sourceWidth  string
		sourceAlpha  string
		backdropX    string
		backdropWidth string
		check        func(t *testing.T, got [4]uint8)
	}{
		{
			name: "disjoint inputs retain source-only pixels",
			sourceX: "1", sourceWidth: "1", sourceAlpha: "0.5",
			backdropX: "3", backdropWidth: "1",
			check: func(t *testing.T, got [4]uint8) {
				if got[0] < 124 || got[0] > 132 || got[1] > 3 || got[2] > 3 || got[3] < 124 || got[3] > 132 {
					t.Errorf("source-only pixel = %v, want half-alpha red", got)
				}
			},
		},
		{
			name: "transparent source suppresses opaque backdrop",
			sourceX: "2", sourceWidth: "1", sourceAlpha: "0",
			backdropX: "2", backdropWidth: "1",
			check: func(t *testing.T, got [4]uint8) {
				if got != [4]uint8{} {
					t.Errorf("transparent-source overlap = %v, want transparent", got)
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
				<defs>
					<filter id="regions" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="` + tc.sourceAlpha + `" x="` + tc.sourceX + `" y="1" width="` + tc.sourceWidth + `" height="1" result="source"/>
						<feFlood flood-color="blue" flood-opacity="1" x="` + tc.backdropX + `" y="1" width="` + tc.backdropWidth + `" height="1" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="normal" no-composite="no-composite"/>
					</filter>
				</defs>
				<rect width="5" height="3" fill="white" filter="url(#regions)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 5, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			for y := 0; y < 3; y++ {
				for x := 0; x < 5; x++ {
					got := img.RGBAAt(x, y)
					values := [4]uint8{got.R, got.G, got.B, got.A}
					if y == 1 && x == 1 && tc.name == "disjoint inputs retain source-only pixels" {
						tc.check(t, values)
						continue
					}
					if y == 1 && x == 2 && tc.name == "transparent source suppresses opaque backdrop" {
						tc.check(t, values)
						continue
					}
					if got.A != 0 {
						t.Errorf("unexpected non-transparent pixel (%d,%d) = %#v", x, y, got)
					}
				}
			}
		})
	}
}

// Source: filter_blend_no_composite_test.go
func TestBlendFilterSurfacesNoCompositeModes(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"normal", [4]uint8{64, 32, 16, 128}},
		{"multiply", [4]uint8{40, 24, 14, 128}},
		{"screen", [4]uint8{72, 56, 58, 128}},
		{"darken", [4]uint8{48, 32, 16, 128}},
		{"lighten", [4]uint8{64, 48, 56, 128}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			a.Pix = []uint8{64, 32, 16, 128}
			b.Pix = []uint8{32, 64, 96, 128}

			blendFilterSurfacesNoComposite(dst, a, b, tc.mode)
			for channel, want := range tc.want {
				if got := dst.Pix[channel]; got != want {
					t.Errorf("%s channel %d = %d, want %d (pixel %v)", tc.mode, channel, got, want, dst.Pix)
				}
			}
		})
	}
}

func TestSVGBlendNoCompositePreservesSourceAlphaAndRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="blend-no-composite" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="4" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="3" y="1" width="4" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal" no-composite="no-composite"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#blend-no-composite)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 1 && x < 5 {
				if got.R < 124 || got.R > 132 || got.G > 3 || got.B > 3 || got.A < 124 || got.A > 132 {
					t.Errorf("source region at (%d,%d) = %#v, want premultiplied half-alpha red", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("pixel outside no-composite source region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_blend_no_composite_transparent_opaque_boundary_test.go
func TestSVGBlendNoCompositeTransparentAndOpaqueBoundaries(t *testing.T) {
	tests := []struct {
		name          string
		sourceOpacity string
		backOpacity   string
		wantOverlapA  uint8
		wantSourceA   uint8
	}{
		{name: "transparent source over opaque backdrop", sourceOpacity: "0", backOpacity: "1", wantOverlapA: 0, wantSourceA: 0},
		{name: "opaque source over transparent backdrop", sourceOpacity: "1", backOpacity: "0", wantOverlapA: 255, wantSourceA: 255},
	}
	for _, tc := range tests {
		for _, colorSpace := range []string{"sRGB", "linearRGB"} {
			t.Run(tc.name+"/"+colorSpace, func(t *testing.T) {
				source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="3">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="%s">
						<feFlood flood-color="#40A0E0" flood-opacity="%s" x="1" y="1" width="3" height="1" result="source"/>
						<feFlood flood-color="#E08020" flood-opacity="%s" x="2" y="1" width="3" height="1" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="screen" no-composite="no-composite"/>
					</filter>
				</defs>
				<rect width="6" height="3" fill="white" filter="url(#f)"/>
			</svg>`, colorSpace, tc.sourceOpacity, tc.backOpacity)
				img, err := Render([]byte(source), Options{Width: 6, Height: 3})
				if err != nil {
					t.Fatalf("Render() error = %v", err)
				}
				sourceOnly := img.RGBAAt(1, 1)
				overlap := img.RGBAAt(2, 1)
				backdropOnly := img.RGBAAt(4, 1)
				if sourceOnly.A != tc.wantSourceA {
					t.Errorf("source-only alpha = %d, want %d (pixel %#v)", sourceOnly.A, tc.wantSourceA, sourceOnly)
				}
				if overlap.A != tc.wantOverlapA {
					t.Errorf("overlap alpha = %d, want %d (pixel %#v)", overlap.A, tc.wantOverlapA, overlap)
				}
				if backdropOnly.A != 0 {
					t.Errorf("backdrop-only alpha = %d, want 0 (pixel %#v)", backdropOnly.A, backdropOnly)
				}
				if tc.wantOverlapA == 255 && (overlap.R > overlap.A || overlap.G > overlap.A || overlap.B > overlap.A) {
					t.Errorf("opaque overlap is not a valid premultiplied pixel: %#v", overlap)
				}
			})
		}
	}
}

// Source: filter_blend_no_composite_unequal_alpha_colorspace_test.go
func TestSVGBlendNoCompositeUnequalAlphaAcrossFilterColorSpaces(t *testing.T) {
	render := func(colorSpace string) [3][4]uint8 {
		t.Helper()
		source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="%s">
				<feFlood flood-color="#80C040" flood-opacity="0.25" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="#C080E0" flood-opacity="0.75" x="2" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="multiply" no-composite="no-composite"/>
			</filter>
		</defs>
		<rect width="5" height="3" fill="white" filter="url(#f)"/>
	</svg>`, colorSpace)
		img, err := Render([]byte(source), Options{Width: 5, Height: 3})
		if err != nil {
			t.Fatalf("Render(%s) error = %v", colorSpace, err)
		}
		pixels := [3][4]uint8{}
		for i, x := range []int{1, 2, 3} {
			got := img.RGBAAt(x, 1)
			pixels[i] = [4]uint8{got.R, got.G, got.B, got.A}
		}
		return pixels
	}

	srgb := render("sRGB")
	linear := render("linearRGB")
	for name, pixels := range map[string][3][4]uint8{"sRGB": srgb, "linearRGB": linear} {
		if got := pixels[0][3]; got < 63 || got > 65 {
			t.Errorf("%s source-only alpha = %d, want approximately 64", name, got)
		}
		if got := pixels[1][3]; got < 63 || got > 65 {
			t.Errorf("%s overlap alpha = %d, want source alpha approximately 64 (no-composite)", name, got)
		}
		if pixels[2][3] != 0 {
			t.Errorf("%s backdrop-only pixel = %v, want transparent output", name, pixels[2])
		}
		for _, index := range []int{0, 1} {
			pixel := pixels[index]
			if pixel[0] > pixel[3] || pixel[1] > pixel[3] || pixel[2] > pixel[3] {
				t.Errorf("%s pixel %d is not premultiplied: %v", name, index, pixel)
			}
		}
	}
	if srgb[1] == linear[1] {
		t.Errorf("overlap pixel is identical in sRGB and linearRGB: %v", srgb[1])
	}
}

// Source: filter_blend_nonpositive_subregion_test.go
func TestSVGBlendNonPositivePrimitiveSubregionDisablesEffect(t *testing.T) {
	tests := []struct {
		name, width, height string
	}{
		{name: "zero-width", width: "0", height: "4"},
		{name: "zero-height", width: "4", height: "0"},
		{name: "negative-width", width: "-1", height: "4"},
		{name: "negative-height", width: "4", height: "-1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs>
					<filter id="disabled-blend" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" result="source"/>
						<feFlood flood-color="blue" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="normal" x="1" y="0" width="` + tc.width + `" height="` + tc.height + `"/>
					</filter>
				</defs>
				<rect width="8" height="4" fill="white" filter="url(#disabled-blend)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 8; x++ {
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Errorf("pixel at (%d,%d) = %#v, want transparent because feBlend subregion is disabled", x, y, got)
					}
				}
			}
		})
	}
}

// Source: filter_blend_nonseparable_modes_test.go
func TestBlendNonSeparableColorW3CFormulas(t *testing.T) {
	backdrop := [3]float64{0.2, 0.4, 0.6}
	source := [3]float64{0.8, 0.3, 0.1}
	tests := []struct {
		mode string
		want [3]float64
	}{
		{"hue", [3]float64{0.5745714285714286, 0.2888571428571429, 0.1745714285714286}},
		{"saturation", [3]float64{0.0785, 0.4285, 0.7785}},
		{"color", [3]float64{0.734, 0.234, 0.034}},
		{"luminosity", [3]float64{0.266, 0.466, 0.666}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			got := blendNonSeparableColor(backdrop, source, tc.mode)
			for channel := range got {
				if math.Abs(got[channel]-tc.want[channel]) > 1e-9 {
					t.Errorf("channel %d = %.12f, want %.12f (color %v)", channel, got[channel], tc.want[channel], got)
				}
			}
		})
	}
}

func TestBlendNonSeparableColorPreservesSelectedComponents(t *testing.T) {
	backdrop := [3]float64{0.2, 0.4, 0.6}
	source := [3]float64{0.8, 0.3, 0.1}
	for _, mode := range []string{"hue", "saturation", "color", "luminosity"} {
		got := blendNonSeparableColor(backdrop, source, mode)
		if math.Abs(lumBlendColor(got)-lumBlendColor(backdrop)) > 1e-9 && mode != "luminosity" {
			t.Errorf("%s luminosity = %.12f, want backdrop luminosity %.12f", mode, lumBlendColor(got), lumBlendColor(backdrop))
		}
		if mode == "luminosity" && math.Abs(lumBlendColor(got)-lumBlendColor(source)) > 1e-9 {
			t.Errorf("luminosity mode luminosity = %.12f, want source luminosity %.12f", lumBlendColor(got), lumBlendColor(source))
		}
	}
	gray := [3]float64{0.4, 0.4, 0.4}
	if got := blendNonSeparableColor(gray, source, "saturation"); got != gray {
		t.Errorf("saturation blend over gray backdrop = %v, want unchanged %v", got, gray)
	}
}

func TestBlendNonSeparableColorHandlesAchromaticAndBoundaryInputs(t *testing.T) {
	samples := [][2][3]float64{
		{{0, 0, 0}, {1, 1, 1}},
		{{1, 1, 1}, {0, 0, 0}},
		{{0.5, 0.5, 0.5}, {0.2, 0.8, 0.4}},
		{{0.1, 0.1, 0.1}, {0.9, 0.2, 0.7}},
	}
	for _, mode := range []string{"hue", "saturation", "color", "luminosity"} {
		t.Run(mode, func(t *testing.T) {
			for i, sample := range samples {
				got := blendNonSeparableColor(sample[0], sample[1], mode)
				for channel, value := range got {
					if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 1 {
						t.Errorf("sample %d channel %d = %v outside [0,1] (color %v)", i, channel, value, got)
					}
				}
			}
		})
	}
}

func TestBlendNonSeparableModesPixelAndNoCompositePaths(t *testing.T) {
	modes := []string{"hue", "saturation", "color", "luminosity"}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 1, 1))
			backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
			regular := image.NewRGBA(image.Rect(0, 0, 1, 1))
			noComposite := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(source.Pix, []byte{204, 77, 26, 255})
			copy(backdrop.Pix, []byte{51, 102, 153, 255})
			blendFilterSurfaces(regular, source, backdrop, mode)
			blendFilterSurfacesNoComposite(noComposite, source, backdrop, mode)
			for channel := 0; channel < 4; channel++ {
				delta := int(regular.Pix[channel]) - int(noComposite.Pix[channel])
				if delta < -1 || delta > 1 {
					t.Errorf("channel %d regular=%d no-composite=%d", channel, regular.Pix[channel], noComposite.Pix[channel])
				}
			}
			if regular.Pix[0] > regular.Pix[3] || regular.Pix[1] > regular.Pix[3] || regular.Pix[2] > regular.Pix[3] {
				t.Errorf("regular blend produced invalid premultiplied pixel %v", regular.Pix)
			}
		})
	}
}

func TestSVGFeBlendAcceptsNonSeparableModes(t *testing.T) {
	for _, mode := range []string{"hue", "saturation", "color", "luminosity"} {
		t.Run(mode, func(t *testing.T) {
			source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
			<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="#cc4d1a" result="source"/>
			<feFlood flood-color="#336699" result="backdrop"/>
			<feBlend in="source" in2="backdrop" mode="%s"/>
			</filter></defs><rect width="4" height="4" fill="white" filter="url(#f)"/>
			</svg>`, mode)
			if _, err := Render([]byte(source), Options{Width: 4, Height: 4}); err != nil {
				t.Fatalf("Render() rejected feBlend mode %q: %v", mode, err)
			}
		})
	}
}

func TestSVGFeBlendAcceptsOverlayMode(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><filter id="f"><feFlood flood-color="#cc4d1a" result="source"/>
		<feFlood flood-color="#336699" result="backdrop"/>
		<feBlend in="source" in2="backdrop" mode="overlay"/></filter></defs>
		<rect width="4" height="4" fill="white" filter="url(#f)"/></svg>`)
	if _, err := Render(source, Options{Width: 4, Height: 4}); err != nil {
		t.Fatalf("Render() rejected overlay feBlend mode: %v", err)
	}
}

// Source: filter_blend_omitted_in2_previous_result_render_test.go
func TestSVGBlendOmittedIn2UsesPreviousPrimitiveResult(t *testing.T) {
	render := func(in2 string) []byte {
		secondInput := ""
		if in2 != "" { secondInput = ` in2="` + in2 + `"` }
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
			<defs><filter id="blend-default" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" color-interpolation-filters="sRGB">
				<feFlood flood-color="blue" x="1" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="SourceGraphic"` + secondInput + ` mode="multiply"/>
			</filter></defs>
			<rect width="4" height="3" fill="red" filter="url(#blend-default)"/>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 4, Height: 3})
		if err != nil { t.Fatalf("Render() error = %v", err) }
		return append([]byte(nil), img.Pix...)
	}
	implicit := render("")
	explicit := render("backdrop")
	if !bytes.Equal(implicit, explicit) {
		t.Fatal("feBlend with omitted in2 must match explicit reference to previous feFlood result")
	}
}

func TestSVGBlendFirstPrimitiveOmittedIn2DefaultsToSourceGraphic(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs><filter id="blend-first" filterUnits="userSpaceOnUse" x="0" y="0" width="2" height="2" color-interpolation-filters="sRGB">
			<feBlend in="BackgroundImage" mode="normal"/>
		</filter></defs>
		<rect width="2" height="2" fill="red" filter="url(#blend-first)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 2, Height: 2})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want opaque red SourceGraphic from default in2", x, y, got)
			}
		}
	}
}

// Source: filter_blend_partial_allocation_cleanup_test.go
func TestSVGFilterBlendReleasesFirstLinearInputWhenSecondAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{"in": "SourceGraphic", "in2": "SourceGraphic"}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red",
	}}
	budget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels - 8,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"blend": filter}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "blend")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feBlend error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-8; got != want {
		t.Fatalf("temporary pixel budget after partial feBlend allocation = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed feBlend = %v, want empty", budget.filterStack)
	}

	// sRGB needs no pair of converted input surfaces, so the same budget can
	// render the same primitive after the failed linearRGB allocation path.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "blend"); err != nil {
		t.Fatalf("sRGB feBlend retry after partial allocation failure = %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-8; got != want {
		t.Fatalf("temporary pixel budget after feBlend retry = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after feBlend retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("feBlend retry output pixel = %#v, want opaque red", got)
	}
}

// Source: filter_blend_partial_input_overlap_render_test.go
func TestSVGBlendPartiallyOverlappingInputRegions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="blend-partial-input-overlap" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="4" height="1" result="left"/>
				<feFlood flood-color="blue" x="3" y="1" width="4" height="1" result="right"/>
				<feBlend in="left" in2="right" mode="normal"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#blend-partial-input-overlap)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x >= 1 && x < 5:
				// feBlend's normal mode composites the first input over
				// the second input; the opaque first input wins in overlap.
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("first-input region at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case y == 1 && x >= 5 && x < 7:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("second-only region at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside input-region union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_blend_pixel_test.go
func TestBlendFilterSurfacesPixelModes(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"normal", [4]uint8{80, 64, 64, 192}},
		{"multiply", [4]uint8{56, 56, 62, 192}},
		{"screen", [4]uint8{88, 88, 106, 192}},
		{"darken", [4]uint8{64, 64, 64, 192}},
		{"lighten", [4]uint8{80, 80, 104, 192}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			// Both inputs are valid premultiplied RGBA samples.
			a.Pix = []uint8{64, 32, 16, 128}
			b.Pix = []uint8{32, 64, 96, 128}

			blendFilterSurfaces(dst, a, b, tc.mode)
			for channel, want := range tc.want {
				if got := dst.Pix[channel]; got != want {
					t.Fatalf("%s channel %d = %d, want %d (pixel %v)", tc.mode, channel, got, want, dst.Pix)
				}
			}
		})
	}
}

func TestBlendFilterSurfacesNormalMatchesCompositeOver(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 2, 1))
	b := image.NewRGBA(image.Rect(0, 0, 2, 1))
	blend := image.NewRGBA(image.Rect(0, 0, 2, 1))
	over := image.NewRGBA(image.Rect(0, 0, 2, 1))
	a.Pix = []uint8{
		64, 32, 16, 128,
		0, 0, 0, 0,
	}
	b.Pix = []uint8{
		32, 64, 96, 128,
		20, 40, 60, 96,
	}

	blendFilterSurfaces(blend, a, b, "normal")
	compositeFilterSurfaces(over, a, b, "over", [4]float64{})
	for i, want := range over.Pix {
		if got := blend.Pix[i]; got != want {
			t.Fatalf("normal feBlend differs from feComposite over at byte %d: got %d, want %d (blend %v, over %v)", i, got, want, blend.Pix, over.Pix)
		}
	}
}

func TestBlendFilterSurfacesPreservesPremultipliedOutputBounds(t *testing.T) {
	modes := []string{"normal", "multiply", "screen", "darken", "lighten"}
	samples := []struct {
		a, b [4]uint8
	}{
		{[4]uint8{0, 0, 0, 0}, [4]uint8{0, 0, 0, 0}},
		{[4]uint8{255, 0, 0, 255}, [4]uint8{0, 0, 0, 0}},
		{[4]uint8{0, 128, 0, 128}, [4]uint8{32, 16, 64, 128}},
		{[4]uint8{64, 32, 16, 128}, [4]uint8{32, 64, 96, 128}},
		{[4]uint8{0, 0, 0, 0}, [4]uint8{20, 40, 60, 96}},
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			for i, sample := range samples {
				a := image.NewRGBA(image.Rect(0, 0, 1, 1))
				b := image.NewRGBA(image.Rect(0, 0, 1, 1))
				dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
				a.Pix = append([]uint8(nil), sample.a[:]...)
				b.Pix = append([]uint8(nil), sample.b[:]...)

				blendFilterSurfaces(dst, a, b, mode)
				alpha := dst.Pix[3]
				for channel := 0; channel < 3; channel++ {
					if got := dst.Pix[channel]; got > alpha {
						t.Errorf("sample %d channel %d = %d exceeds alpha %d (pixel %v)", i, channel, got, alpha, dst.Pix)
					}
				}
			}
		})
	}
}

// Source: filter_blend_public_render_pixel_matrix_test.go
// These expected pixels are computed from the W3C blend-mode equations for
// opaque source #cc4d1a and backdrop #336699 in sRGB. Keeping this as a
// public-Render test exercises SVG input resolution, primitive dispatch,
// compositing, and final surface encoding together.
func TestSVGFeBlendAllModesPublicRenderPixelMatrix(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"normal", [4]uint8{204, 77, 26, 255}},
		{"multiply", [4]uint8{41, 31, 16, 255}},
		{"screen", [4]uint8{214, 148, 163, 255}},
		{"overlay", [4]uint8{82, 62, 72, 255}},
		{"darken", [4]uint8{51, 77, 26, 255}},
		{"lighten", [4]uint8{204, 102, 153, 255}},
		{"color-dodge", [4]uint8{255, 146, 170, 255}},
		{"color-burn", [4]uint8{0, 0, 0, 255}},
		{"hard-light", [4]uint8{173, 62, 31, 255}},
		{"soft-light", [4]uint8{89, 78, 104, 255}},
		{"difference", [4]uint8{153, 25, 127, 255}},
		{"exclusion", [4]uint8{173, 117, 148, 255}},
		{"hue", [4]uint8{146, 74, 44, 255}},
		{"saturation", [4]uint8{20, 109, 198, 255}},
		{"color", [4]uint8{187, 60, 9, 255}},
		{"luminosity", [4]uint8{68, 119, 170, 255}},
	}

	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
				<defs><filter id="f" color-interpolation-filters="sRGB">
					<feFlood flood-color="#cc4d1a" result="source"/>
					<feFlood flood-color="#336699" result="backdrop"/>
					<feBlend in="source" in2="backdrop" mode="%s"/>
				</filter></defs>
				<rect width="1" height="1" fill="white" filter="url(#f)"/>
			</svg>`, tc.mode)
			img, err := Render([]byte(svg), Options{Width: 1, Height: 1})
			if err != nil {
				t.Fatalf("Render rejected valid mode %q: %v", tc.mode, err)
			}
			got := img.RGBAAt(0, 0)
			pixel := [4]uint8{got.R, got.G, got.B, got.A}
			for channel, want := range tc.want {
				if pixel[channel] != want {
					t.Errorf("%s channel %d = %d, want %d; pixel=%v", tc.mode, channel, pixel[channel], want, pixel)
				}
			}
		})
	}
}

// Source: filter_blend_second_input_allocation_failure_test.go
func TestSVGFilterBlendReleasesFirstLinearInputWhenSecondAllocationFailsFromfilterblendsecondinputallocationfailuretestgo(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feBlend",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic", "mode": "multiply",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 89, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and the first linearRGB input conversion fit; the
	// second converted input must fail without leaking the first allocation.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"blend-second-input": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "blend-second-input")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feBlend second input allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed second blend input allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed blend = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after second linearRGB blend input allocation failure")
	}

	// sRGB requires no input conversion surfaces and must succeed with the
	// same remaining budget, proving that failed scratch was fully released.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "blend-second-input"); err != nil {
		t.Fatalf("sRGB feBlend retry after second input allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB blend retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after blend retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatal("sRGB blend retry produced a transparent output pixel")
	}
}

func TestSVGFilterBlendReleasesBothLinearInputsWhenOutputAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feBlend",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic", "mode": "screen",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "blue",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{R: 67, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and both linearRGB input conversions fit. The blend
	// output allocation must fail, releasing both converted inputs.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"blend-output": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "blend-output")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feBlend output allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed blend output allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed blend output = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB blend output allocation failure")
	}

	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "blend-output"); err != nil {
		t.Fatalf("sRGB feBlend retry after output allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB blend output retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after blend output retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatal("sRGB blend output retry produced a transparent output pixel")
	}
}

// Source: filter_blend_separable_modes_test.go
func TestBlendSeparableChannelW3CFormulas(t *testing.T) {
	tests := []struct {
		mode          string
		backdrop      float64
		source        float64
		want          float64
	}{
		{"color-dodge", 0.25, 0.75, 1},
		{"color-dodge", 0, 0.4, 0},
		{"color-dodge", 0.4, 1, 1},
		{"color-burn", 0.75, 0.25, 0},
		{"color-burn", 1, 0.4, 1},
		{"color-burn", 0.4, 0, 0},
		{"hard-light", 0.4, 0.25, 0.2},
		{"overlay", 0.4, 0.25, 0.2},
		{"overlay", 0.75, 0.25, 0.625},
		{"hard-light", 0.4, 0.75, 0.7},
		{"overlay", 0.4, 0.75, 0.6},
		{"soft-light", 0.25, 0.75, 0.375},
		{"soft-light", 0.5, 0.25, 0.375},
		{"difference", 0.7, 0.2, 0.5},
		{"exclusion", 0.2, 0.3, 0.38},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%s/backdrop=%g/source=%g", tc.mode, tc.backdrop, tc.source), func(t *testing.T) {
			if got := blendSeparableChannel(tc.backdrop, tc.source, tc.mode); got < tc.want-1e-12 || got > tc.want+1e-12 {
				t.Fatalf("blendSeparableChannel(%g, %g, %q) = %.12f, want %.12f", tc.backdrop, tc.source, tc.mode, got, tc.want)
			}
		})
	}
}

func TestBlendSeparableChannelReturnsNormalizedResults(t *testing.T) {
	for _, tc := range []struct {
		mode string
		cb   float64
		cs   float64
		want float64
	}{
		{"color-dodge", 0.5, 0.75, 1},
		{"color-burn", 0.5, 0.25, 0},
		{"difference", 0.25, 0.75, 0.5},
		{"exclusion", 1, 1, 0},
	} {
		if got := blendSeparableChannel(tc.cb, tc.cs, tc.mode); got != tc.want {
			t.Errorf("%s(%g,%g) = %g, want %g", tc.mode, tc.cb, tc.cs, got, tc.want)
		}
	}
}

func TestBlendFilterSurfacesNewModesPreservePremultipliedBounds(t *testing.T) {
	modes := []string{"color-dodge", "color-burn", "hard-light", "soft-light", "difference", "exclusion", "overlay"}
	samples := [][2][4]uint8{
		{{64, 32, 16, 128}, {32, 64, 96, 128}},
		{{0, 0, 0, 0}, {20, 40, 60, 96}},
		{{255, 0, 0, 255}, {0, 0, 0, 0}},
		{{0, 128, 0, 128}, {32, 16, 64, 128}},
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			for i, sample := range samples {
				a := image.NewRGBA(image.Rect(0, 0, 1, 1))
				b := image.NewRGBA(image.Rect(0, 0, 1, 1))
				dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
				copy(a.Pix, sample[0][:])
				copy(b.Pix, sample[1][:])
				blendFilterSurfaces(dst, a, b, mode)
				if dst.Pix[0] > dst.Pix[3] || dst.Pix[1] > dst.Pix[3] || dst.Pix[2] > dst.Pix[3] {
					t.Errorf("sample %d produced invalid premultiplied pixel %v", i, dst.Pix)
				}
			}
		})
	}
}

// Source: filter_blend_translucent_partial_overlap_render_test.go
func TestSVGBlendTranslucentPartiallyOverlappingInputs(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="blend-translucent-partial-overlap" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="4" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="3" y="1" width="4" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#blend-translucent-partial-overlap)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertPixel := func(x, y int, want [4]uint8, tolerance uint8) {
		t.Helper()
		got := img.RGBAAt(x, y)
		values := [4]uint8{got.R, got.G, got.B, got.A}
		for channel := range values {
			delta := int(values[channel]) - int(want[channel])
			if delta < 0 {
				delta = -delta
			}
			if delta > int(tolerance) {
				t.Errorf("pixel at (%d,%d) channel %d = %d, want %d ± %d (pixel %#v)", x, y, channel, values[channel], want[channel], tolerance, got)
			}
		}
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			switch {
			case y == 1 && x >= 1 && x < 3:
				assertPixel(x, y, [4]uint8{128, 0, 0, 128}, 3)
			case y == 1 && x >= 3 && x < 5:
				// Half-alpha red over half-alpha blue: premultiplied
				// output is red=.5, blue=.25, alpha=.75.
				assertPixel(x, y, [4]uint8{128, 0, 64, 191}, 4)
			case y == 1 && x >= 5 && x < 7:
				assertPixel(x, y, [4]uint8{0, 0, 128, 128}, 3)
			default:
				if got := img.RGBAAt(x, y); got.A != 0 {
					t.Errorf("pixel outside translucent input union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_blend_unequal_alpha_overlap_render_test.go
func TestSVGBlendPartiallyOverlappingInputsWithUnequalAlpha(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="blend-unequal-alpha-overlap" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.25" x="1" y="1" width="4" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.75" x="3" y="1" width="4" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#blend-unequal-alpha-overlap)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertPixel := func(x, y int, want [4]uint8, tolerance uint8) {
		t.Helper()
		got := img.RGBAAt(x, y)
		values := [4]uint8{got.R, got.G, got.B, got.A}
		for channel := range values {
			delta := int(values[channel]) - int(want[channel])
			if delta < 0 {
				delta = -delta
			}
			if delta > int(tolerance) {
				t.Errorf("pixel at (%d,%d) channel %d = %d, want %d ± %d (pixel %#v)", x, y, channel, values[channel], want[channel], tolerance, got)
			}
		}
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			switch {
			case y == 1 && x >= 1 && x < 3:
				assertPixel(x, y, [4]uint8{64, 0, 0, 64}, 3)
			case y == 1 && x >= 3 && x < 5:
				// 25%-alpha red over 75%-alpha blue:
				// R=.25, B=.75*(1-.25)=.5625, A=.25+.75*.75=.8125.
				assertPixel(x, y, [4]uint8{64, 0, 143, 207}, 4)
			case y == 1 && x >= 5 && x < 7:
				assertPixel(x, y, [4]uint8{0, 0, 191, 191}, 3)
			default:
				if got := img.RGBAAt(x, y); got.A != 0 {
					t.Errorf("pixel outside unequal-alpha input union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Consolidated background-input coverage for the same SVG filter primitive.
// --- Consolidated from background_blend_default_linear_rgb_modes_test.go ---
func TestFeBlendBackdropInputsDefaultToLinearRGBForEveryMode(t *testing.T) {
	modes := []string{"normal", "multiply", "screen", "darken", "lighten"}
	render := func(t *testing.T, mode, filterAttrs string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="backdrop-mode" ` + filterAttrs + `>
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="` + mode + `"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#backdrop-mode)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render backdrop feBlend mode %q with filter attributes %q: %v", mode, filterAttrs, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			defaultOutput := render(t, mode, "")
			explicitLinear := render(t, mode, `color-interpolation-filters="linearRGB"`)
			explicitSRGB := render(t, mode, `color-interpolation-filters="sRGB"`)
			if defaultOutput != explicitLinear {
				t.Fatalf("default %s backdrop feBlend output = %v, explicit linearRGB = %v; default must be linearRGB", mode, defaultOutput, explicitLinear)
			}
			if defaultOutput == explicitSRGB {
				t.Fatalf("default %s backdrop feBlend output unexpectedly matches sRGB: %v; fixture must distinguish interpolation spaces", mode, defaultOutput)
			}
		})
	}
}

// --- Consolidated from background_blend_default_linear_rgb_test.go ---
func TestFeBlendBackgroundInputsDefaultToLinearRGB(t *testing.T) {
	render := func(t *testing.T, filterAttrs string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="default-backdrop" ` + filterAttrs + `>
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="multiply"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#default-backdrop)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render backdrop feBlend with filter attributes %q: %v", filterAttrs, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	defaultOutput := render(t, "")
	explicitLinear := render(t, `color-interpolation-filters="linearRGB"`)
	explicitSRGB := render(t, `color-interpolation-filters="sRGB"`)
	if defaultOutput != explicitLinear {
		t.Fatalf("default backdrop feBlend output = %v, explicit linearRGB = %v; default must be linearRGB", defaultOutput, explicitLinear)
	}
	if defaultOutput == explicitSRGB {
		t.Fatalf("default backdrop feBlend output unexpectedly matches sRGB: %v", defaultOutput)
	}
}

// --- Consolidated from background_blend_dual_input_order_test.go ---
func TestFeBlendPreservesBackgroundImageAndAlphaInputOrder(t *testing.T) {
	render := func(t *testing.T, first, second string) (uint8, uint8, uint8, uint8) {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="blend-backdrop">
					<feBlend in="` + first + `" in2="` + second + `" mode="normal"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="blue" filter="url(#blend-backdrop)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feBlend inputs %s then %s: %v", first, second, err)
		}
		got := dst.RGBAAt(0, 0)
		return got.R, got.G, got.B, got.A
	}

	imageOverAlpha := render(t, "BackgroundImage", "BackgroundAlpha")
	alphaOverImage := render(t, "BackgroundAlpha", "BackgroundImage")

	if imageOverAlpha == alphaOverImage {
		t.Fatalf("reversing BackgroundImage/BackgroundAlpha feBlend inputs produced identical pixels: %#v", imageOverAlpha)
	}
	if imageOverAlpha[0] <= alphaOverImage[0] {
		t.Fatalf("input order did not preserve BackgroundImage contribution: image-first=%#v alpha-first=%#v",
			imageOverAlpha, alphaOverImage)
	}
	if imageOverAlpha[3] == 0 || alphaOverImage[3] == 0 {
		t.Fatalf("feBlend produced transparent output for backdrop inputs: image-first=%#v alpha-first=%#v",
			imageOverAlpha, alphaOverImage)
	}
}

// --- Consolidated from background_blend_linear_rgb_named_result_chain_test.go ---
func TestFeBlendLinearRGBNamedBackdropResultCanFeedAnotherBlend(t *testing.T) {
	render := func(t *testing.T, colorSpace string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="linear-backdrop-chain" color-interpolation-filters="` + colorSpace + `">
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="screen" result="first-backdrop"/>
					<feBlend in="first-backdrop" in2="BackgroundAlpha" mode="multiply"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#linear-backdrop-chain)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render chained backdrop feBlend with %s: %v", colorSpace, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	srgb := render(t, "sRGB")
	linear := render(t, "linearRGB")
	if srgb[3] == 0 || linear[3] == 0 {
		t.Fatalf("chained backdrop output unexpectedly transparent: sRGB=%v linearRGB=%v", srgb, linear)
	}
	if srgb == linear {
		t.Fatalf("linearRGB was not applied across named-result feBlend chain: both outputs=%v", srgb)
	}
	if linear[0] == 0 && linear[1] == 0 && linear[2] == 0 {
		t.Fatalf("linearRGB named-result chain produced black output: %v", linear)
	}
}

// --- Consolidated from background_blend_linear_rgb_output_allocation_failure_test.go ---
func TestFeBlendBackgroundLinearRGBOutputAllocationFailureReleasesAllSurfaces(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 180, G: 90, B: 30, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha", "mode": "multiply",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 7, G: 11, B: 13, A: 17})
	dstBefore := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-backdrop": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-backdrop")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB BackgroundImage/BackgroundAlpha feBlend error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after final feBlend allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if !bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("destination changed after final linearRGB feBlend allocation failure")
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) || budget.background != background {
		t.Fatal("failed linearRGB feBlend mutated or replaced caller backdrop")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after failed linearRGB feBlend = %v, want empty", budget.filterStack)
	}

	// Retry with sufficient capacity and verify that the same backdrop remains usable.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-backdrop": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-backdrop"); err != nil {
		t.Fatalf("linearRGB BackgroundImage/BackgroundAlpha feBlend retry = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful linearRGB feBlend retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful linearRGB feBlend retry changed caller backdrop state")
	}
	if bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("successful linearRGB feBlend retry did not publish output")
	}
}

// --- Consolidated from background_blend_linear_rgb_refresh_after_failure_test.go ---
func TestFeBlendLinearRGBRefreshesChangedBackdropAfterOutputAllocationFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha", "mode": "multiply",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	// BackgroundAlpha plus both linearRGB conversion surfaces consume twelve
	// pixels. The final feBlend output allocation must fail at this baseline.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-refresh": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-refresh")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("initial linearRGB feBlend error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failed blend = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after failed blend = %v, want empty", budget.filterStack)
	}

	// Change both backdrop color and alpha before retrying in the same scope.
	// The retry must derive both BackgroundImage and BackgroundAlpha afresh.
	backdrop.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-refresh": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-refresh"); err != nil {
		t.Fatalf("linearRGB feBlend retry after backdrop mutation: %v", err)
	}
	got := dst.RGBAAt(0, 0)
	if got.A == 0 || got.G <= got.R || got.G <= got.B {
		t.Fatalf("linearRGB feBlend retry output = %#v, want visible green from refreshed backdrop", got)
	}
	if budget.usedPixels != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("state after successful retry: pixels=%d filter=%v, want zero/empty",
			budget.usedPixels, budget.filterStack)
	}
	if budget.background != background {
		t.Fatal("linearRGB feBlend retry replaced caller Background context")
	}
}

// --- Consolidated from background_blend_linear_rgb_second_input_allocation_failure_test.go ---
func TestFeBlendBackgroundLinearRGBSecondInputAllocationFailureReleasesFirst(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 150, G: 80, B: 25, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 90, G: 120, B: 170, A: 255})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 35, G: 65, B: 95, A: 64})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 210, G: 40, B: 75, A: 192})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha", "mode": "multiply",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2",
	}}
	// BackgroundAlpha materialization and the first linearRGB conversion each
	// need four pixels. Leave room for exactly those two allocations.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 5, G: 9, B: 13, A: 17})
	dstBefore := append([]byte(nil), dst.Pix...)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-backdrop": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-backdrop")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feBlend second input allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after second input allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if !bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("destination changed after second linearRGB input allocation failure")
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) || budget.background != background {
		t.Fatal("second-input allocation failure mutated or replaced caller backdrop")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after second input allocation failure = %v, want empty", budget.filterStack)
	}

	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"linear-backdrop": filter}, make(map[string]bool),
		make(map[string]bool), budget, "linear-backdrop"); err != nil {
		t.Fatalf("linearRGB feBlend retry after second input allocation failure = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful retry changed caller backdrop state")
	}
	if bytes.Equal(dst.Pix, dstBefore) {
		t.Fatal("successful retry did not publish feBlend output")
	}
}

// --- Consolidated from background_blend_named_result_backdrop_chain_test.go ---
func TestFeBlendNamedResultCanFeedAnotherBackdropBlend(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="blend-backdrop-chain">
				<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="normal" result="first-backdrop"/>
				<feBlend in="first-backdrop" in2="BackgroundAlpha" mode="normal"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#blend-backdrop-chain)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render chained feBlend backdrop graph: %v", err)
	}

	got := dst.RGBAAt(0, 0)
	if got.A == 0 || got.R == 0 || got.B != 0 {
		t.Fatalf("chained feBlend output = %#v, want non-transparent red backdrop-derived output without SourceGraphic blue", got)
	}
}

func TestFilterNeedsSourceGraphicForNamedResultBackdropBlendChain(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feBlend", attrs: map[string]string{
			"in": "BackgroundImage", "in2": "BackgroundAlpha", "result": "first-backdrop",
		}},
		{name: "feBlend", attrs: map[string]string{
			"in": "first-backdrop", "in2": "BackgroundAlpha",
		}},
	}}
	if filterNeedsSourceGraphic(filter) {
		t.Fatal("named-result/backdrop-only feBlend chain should not require SourceGraphic")
	}
}

// --- Consolidated from background_blend_primitive_color_interpolation_override_test.go ---
func TestFeBlendPrimitiveColorInterpolationOverridesFilter(t *testing.T) {
	render := func(t *testing.T, filterSpace, primitiveSpace string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="blend" color-interpolation-filters="` + filterSpace + `">
					<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="multiply" color-interpolation-filters="` + primitiveSpace + `"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="blue" filter="url(#blend)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render filter space %q with primitive space %q: %v", filterSpace, primitiveSpace, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	primitiveSRGB := render(t, "linearRGB", "sRGB")
	filterSRGB := render(t, "sRGB", "sRGB")
	if primitiveSRGB != filterSRGB {
		t.Fatalf("primitive sRGB override = %v, filter sRGB baseline = %v", primitiveSRGB, filterSRGB)
	}

	primitiveLinear := render(t, "sRGB", "linearRGB")
	filterLinear := render(t, "linearRGB", "linearRGB")
	if primitiveLinear != filterLinear {
		t.Fatalf("primitive linearRGB override = %v, filter linearRGB baseline = %v", primitiveLinear, filterLinear)
	}

	if primitiveSRGB == primitiveLinear {
		t.Fatalf("fixture does not distinguish primitive sRGB %v from linearRGB %v", primitiveSRGB, primitiveLinear)
	}
}

// --- Consolidated from background_blend_two_input_regression_test.go ---
func TestFeBlendCanConsumeBackgroundImageAndBackgroundAlphaWithoutSourceGraphic(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="blend-backdrop-inputs">
				<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="normal"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#blend-backdrop-inputs)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feBlend with two backdrop inputs: %v", err)
	}

	got := dst.RGBAAt(0, 0)
	if got.A == 0 {
		t.Fatalf("feBlend output = %#v, want non-transparent backdrop-derived output", got)
	}
	if got.R <= got.B {
		t.Fatalf("feBlend output = %#v, want red-dominant result from BackgroundImage", got)
	}
}

func TestFilterNeedsSourceGraphicForBlendOnlyWhenOneInputRequestsIt(t *testing.T) {
	backdropOnly := &svgNode{name: "filter", children: []*svgNode{
		{name: "feBlend", attrs: map[string]string{"in": "BackgroundImage", "in2": "BackgroundAlpha"}},
	}}
	if filterNeedsSourceGraphic(backdropOnly) {
		t.Fatal("backdrop-only feBlend should not require SourceGraphic")
	}

	sourceInput := &svgNode{name: "filter", children: []*svgNode{
		{name: "feBlend", attrs: map[string]string{"in": "BackgroundImage", "in2": "SourceGraphic"}},
	}}
	if !filterNeedsSourceGraphic(sourceInput) {
		t.Fatal("feBlend with SourceGraphic as its second input must require SourceGraphic")
	}
}

// --- Consolidated from background_alpha_repeated_feBlend_named_result_chain_test.go ---
func TestBackgroundAlphaRepeatedFeBlendNamedResultChainUsesStableSnapshot(t *testing.T) {
	tests := []struct {
		name       string
		alpha      uint8
		modes      []string
		wantOpaque bool
	}{
		{
			name:       "semi-transparent backdrop",
			alpha:      128,
			modes:      []string{"screen", "multiply", "lighten"},
			wantOpaque: true,
		},
		{
			name:       "fully transparent backdrop",
			alpha:      0,
			modes:      []string{"normal", "darken", "screen"},
			wantOpaque: true,
		},
	}

	buildFilter := func(modes []string, useNamedAlpha bool) *svgNode {
		filter := &svgNode{name: "filter", attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "1", "height": "1",
		}}
		alphaInput := "BackgroundAlpha"
		if useNamedAlpha {
			filter.children = append(filter.children, &svgNode{name: "feOffset", attrs: map[string]string{
				"in": "BackgroundAlpha", "dx": "0", "dy": "0", "result": "alpha-snapshot",
			}})
			alphaInput = "alpha-snapshot"
		}
		previous := "SourceGraphic"
		for i, mode := range modes {
			result := ""
			if i != len(modes)-1 {
				result = []string{"blend-one", "blend-two"}[i]
			}
			attrs := map[string]string{"in": previous, "in2": alphaInput, "mode": mode}
			if result != "" {
				attrs["result"] = result
			}
			filter.children = append(filter.children, &svgNode{name: "feBlend", attrs: attrs})
			if result != "" {
				previous = result
			}
		}
		return filter
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bounds := image.Rect(0, 0, 1, 1)
			backdrop := image.NewRGBA(bounds)
			backdrop.SetRGBA(0, 0, color.RGBA{R: 220, G: 40, B: 10, A: tt.alpha})
			target := &svgNode{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "blue",
			}}

			render := func(filter *svgNode) *image.RGBA {
				t.Helper()
				budget := &temporarySurfaceBudget{
					background: &backgroundContext{
						mode: enableBackgroundNew, available: true, surface: backdrop,
					},
					usedPixels: maxTemporarySurfacePixels - 16,
					filterStack: make(map[string]bool),
				}
				dst := image.NewRGBA(bounds)
				err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
					map[string]*svgNode{"f": filter}, make(map[string]bool),
					make(map[string]bool), budget, "f")
				if err != nil {
					t.Fatalf("apply filter: %v", err)
				}
				if got := budget.usedPixels; got != maxTemporarySurfacePixels-16 {
					t.Fatalf("temporary pixel budget after filter = %d, want restored baseline %d",
						got, maxTemporarySurfacePixels-16)
				}
				if len(budget.filterStack) != 0 {
					t.Fatalf("filter recursion stack after filter = %v, want empty", budget.filterStack)
				}
				return dst
			}

			repeated := render(buildFilter(tt.modes, false))
			snapshotted := render(buildFilter(tt.modes, true))
			if !bytes.Equal(repeated.Pix, snapshotted.Pix) {
				t.Fatalf("repeated BackgroundAlpha chain = %v, named snapshot chain = %v",
					repeated.Pix, snapshotted.Pix)
			}
			if tt.wantOpaque && repeated.RGBAAt(0, 0).A == 0 {
				t.Fatal("feBlend named-result chain produced no visible output")
			}
		})
	}
}

// Consolidated from filter_clip_composition_test.go
func TestFilterBlurIsClippedAfterFiltering(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<filter id="blur"><feGaussianBlur stdDeviation="1"/></filter>
			<clipPath id="clip"><rect x="2" y="2" width="3" height="4"/></clipPath>
		</defs>
		<rect x="2" y="2" width="6" height="4" fill="red"
			filter="url(#blur)" clip-path="url(#clip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	inside := img.RGBAAt(3, 3)
	outside := img.RGBAAt(5, 3)
	if inside.R < 100 || inside.A < 100 {
		t.Fatalf("filtered content inside clip should remain visible: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("blurred pixels must not escape the clip path: %#v", outside)
	}
}

func TestFilterIsAppliedBeforeAlphaMask(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<filter id="blur"><feGaussianBlur stdDeviation="1"/></filter>
			<mask id="left" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="12" height="8">
				<rect x="0" y="0" width="5" height="8" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="6" height="4" fill="blue"
			filter="url(#blur)" mask="url(#left)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	inside := img.RGBAAt(3, 3)
	outside := img.RGBAAt(6, 3)
	if inside.B < 80 || inside.A < 80 {
		t.Fatalf("filtered content inside mask should remain visible: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("filtered pixels outside mask must remain transparent: %#v", outside)
	}
}

// Consolidated from filter_clip_surface_test.go
func TestClipFilterSurfaceClearsOutsideRegion(t *testing.T) {
	surface := image.NewRGBA(image.Rect(3, 4, 8, 7))
	for y := 4; y < 7; y++ {
		for x := 3; x < 8; x++ {
			surface.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}

	clipFilterSurface(surface, image.Rect(5, 5, 7, 6))

	for y := 4; y < 7; y++ {
		for x := 3; x < 8; x++ {
			got := surface.RGBAAt(x, y)
			inside := x >= 5 && x < 7 && y == 5
			if inside && got != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("pixel (%d,%d) = %#v, want preserved", x, y, got)
			}
			if !inside && got != (color.RGBA{}) {
				t.Fatalf("pixel (%d,%d) = %#v, want cleared", x, y, got)
			}
		}
	}
}

func TestClipFilterSurfaceClearsWhenRegionDoesNotIntersect(t *testing.T) {
	surface := image.NewRGBA(image.Rect(3, 4, 8, 7))
	for i := 3; i < len(surface.Pix); i += 4 {
		surface.Pix[i] = 255
		surface.Pix[i-3] = 255
	}

	clipFilterSurface(surface, image.Rect(20, 20, 24, 24))
	for i, value := range surface.Pix {
		if value != 0 {
			t.Fatalf("surface byte %d = %d, want zero for empty clip", i, value)
		}
	}
}

func TestClipFilterSurfaceIntersectsPartiallyOutsideBounds(t *testing.T) {
	surface := image.NewRGBA(image.Rect(3, 4, 8, 7))
	for y := 4; y < 7; y++ {
		for x := 3; x < 8; x++ {
			surface.SetRGBA(x, y, color.RGBA{G: 255, A: 255})
		}
	}

	clipFilterSurface(surface, image.Rect(1, 5, 5, 9))

	for y := 4; y < 7; y++ {
		for x := 3; x < 8; x++ {
			got := surface.RGBAAt(x, y)
			inside := x == 3 || x == 4
			if inside && y == 5 {
				if got != (color.RGBA{G: 255, A: 255}) {
					t.Fatalf("pixel (%d,%d) = %#v, want preserved", x, y, got)
				}
				continue
			}
			if got != (color.RGBA{}) {
				t.Fatalf("pixel (%d,%d) = %#v, want cleared", x, y, got)
			}
		}
	}
}

func TestClipFilterSurfaceEmptyRegionPreservesSubImageBackingPixels(t *testing.T) {
	parent := image.NewRGBA(image.Rect(0, 0, 6, 6))
	for y := 0; y < 6; y++ {
		for x := 0; x < 6; x++ {
			parent.SetRGBA(x, y, color.RGBA{B: 255, A: 255})
		}
	}

	sub := parent.SubImage(image.Rect(2, 2, 4, 4)).(*image.RGBA)
	clipFilterSurface(sub, image.Rect(10, 10, 12, 12))

	for y := 0; y < 6; y++ {
		for x := 0; x < 6; x++ {
			got := parent.RGBAAt(x, y)
			insideSubImage := x >= 2 && x < 4 && y >= 2 && y < 4
			if insideSubImage && got != (color.RGBA{}) {
				t.Fatalf("subimage pixel (%d,%d) = %#v, want cleared", x, y, got)
			}
			if !insideSubImage && got != (color.RGBA{B: 255, A: 255}) {
				t.Fatalf("backing pixel (%d,%d) = %#v, want preserved", x, y, got)
			}
		}
	}
}

func TestClipFilterSurfaceSubImagePreservesPixelsOutsideView(t *testing.T) {
	parent := image.NewRGBA(image.Rect(0, 0, 7, 6))
	for y := 0; y < 6; y++ {
		for x := 0; x < 7; x++ {
			parent.SetRGBA(x, y, color.RGBA{G: 255, A: 255})
		}
	}

	sub := parent.SubImage(image.Rect(2, 1, 5, 5)).(*image.RGBA)
	clipFilterSurface(sub, image.Rect(3, 2, 4, 4))

	for y := 0; y < 6; y++ {
		for x := 0; x < 7; x++ {
			got := parent.RGBAAt(x, y)
			insideClip := x == 3 && y >= 2 && y < 4
			insideSubImage := x >= 2 && x < 5 && y >= 1 && y < 5
			if insideClip {
				if got != (color.RGBA{G: 255, A: 255}) {
					t.Fatalf("clipped-in pixel (%d,%d) = %#v, want preserved", x, y, got)
				}
				continue
			}
			if insideSubImage && got != (color.RGBA{}) {
				t.Fatalf("subimage pixel (%d,%d) = %#v, want cleared", x, y, got)
			}
			if !insideSubImage && got != (color.RGBA{G: 255, A: 255}) {
				t.Fatalf("backing pixel (%d,%d) = %#v, want preserved", x, y, got)
			}
		}
	}
}

func TestClipFilterSurfaceSubImageWithNonZeroParentBounds(t *testing.T) {
	parent := image.NewRGBA(image.Rect(-3, 5, 4, 11))
	for y := 5; y < 11; y++ {
		for x := -3; x < 4; x++ {
			parent.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}

	sub := parent.SubImage(image.Rect(-1, 6, 2, 10)).(*image.RGBA)
	clipFilterSurface(sub, image.Rect(0, 7, 2, 9))

	for y := 5; y < 11; y++ {
		for x := -3; x < 4; x++ {
			got := parent.RGBAAt(x, y)
			insideClip := x >= 0 && x < 2 && y >= 7 && y < 9
			insideSubImage := x >= -1 && x < 2 && y >= 6 && y < 10
			if insideClip {
				if got != (color.RGBA{R: 255, A: 255}) {
					t.Fatalf("clipped-in pixel (%d,%d) = %#v, want preserved", x, y, got)
				}
				continue
			}
			if insideSubImage && got != (color.RGBA{}) {
				t.Fatalf("subimage pixel (%d,%d) = %#v, want cleared", x, y, got)
			}
			if !insideSubImage && got != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("backing pixel (%d,%d) = %#v, want preserved", x, y, got)
			}
		}
	}
}

// Consolidated from filter_color_interpolation_test.go
func TestFilterColorInterpolationResolution(t *testing.T) {
	tests := []struct {
		name      string
		primitive *svgNode
		filter    *svgNode
		want      string
		wantErr   bool
	}{
		{
			name:      "default is linearRGB",
			primitive: &svgNode{name: "feMorphology"},
			filter:    &svgNode{name: "filter"},
			want:      "linearRGB",
		},
		{
			name:      "filter presentation attribute",
			primitive: &svgNode{name: "feMorphology"},
			filter:    &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "sRGB"}},
			want:      "sRGB",
		},
		{
			name:      "auto chooses deterministic linearRGB",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"color-interpolation-filters": "auto"}},
			filter:    &svgNode{name: "filter"},
			want:      "linearRGB",
		},
		{
			name:      "filter auto chooses deterministic linearRGB",
			primitive: &svgNode{name: "feMorphology"},
			filter:    &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "auto"}},
			want:      "linearRGB",
		},
		{
			name:      "initial uses property initial value",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"color-interpolation-filters": "initial"}},
			filter:    &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "sRGB"}},
			want:      "linearRGB",
		},
		{
			name:      "unset inherits filter value",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"color-interpolation-filters": "unset"}},
			filter:    &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "sRGB"}},
			want:      "sRGB",
		},
		{
			name:      "filter unset uses initial inherited value",
			primitive: &svgNode{name: "feMorphology"},
			filter:    &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "unset"}},
			want:      "linearRGB",
		},
		{
			name:      "primitive overrides filter",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"color-interpolation-filters": "linearRGB"}},
			filter:    &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "sRGB"}},
			want:      "linearRGB",
		},
		{
			name:      "style declaration",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"style": "color-interpolation-filters: sRGB"}},
			filter:    &svgNode{name: "filter"},
			want:      "sRGB",
		},
		{
			name:      "invalid value",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"color-interpolation-filters": "display-p3"}},
			filter:    &svgNode{name: "filter"},
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := filterColorInterpolation(tt.primitive, tt.filter)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected invalid color-interpolation-filters value to fail")
				}
				return
			}
			if err != nil {
				t.Fatalf("filterColorInterpolation() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("filterColorInterpolation() = %q, want %q", got, tt.want)
			}
		})
	}
}


func TestSVGFilterCompositePorterDuffHonorsColorInterpolation(t *testing.T) {
	render := func(colorInterpolation string) color.RGBA {
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f" ` + colorInterpolation + `>
				<feFlood flood-color="blue" flood-opacity="0.5" result="blue"/>
				<feComposite in="SourceGraphic" in2="blue" operator="over"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" fill-opacity="0.5" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render([]byte(src), opts)
		if err != nil {
			t.Fatal(err)
		}
		return img.RGBAAt(4, 4)
	}

	linear := render("")
	srgb := render(`color-interpolation-filters="sRGB"`)
	if linear.A < 185 || linear.A > 198 || srgb.A < 185 || srgb.A > 198 {
		t.Fatalf("composite alpha differs unexpectedly: linearRGB=%#v sRGB=%#v", linear, srgb)
	}
	if linear.R < 205 || linear.B < 145 {
		t.Fatalf("default linearRGB composite = %#v, want gamma-correct red/blue channels", linear)
	}
	if srgb.R < 160 || srgb.R > 180 || srgb.B < 75 || srgb.B > 95 {
		t.Fatalf("explicit sRGB composite = %#v, want encoded-channel Porter-Duff result", srgb)
	}
	if linear.R <= srgb.R || linear.B <= srgb.B {
		t.Fatalf("linearRGB composite should be brighter than sRGB: linearRGB=%#v sRGB=%#v", linear, srgb)
	}
}


func TestSVGFilterDropShadowValidatesColorInterpolationForEmptyRegion(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "0", "height": "0",
		},
		children: []*svgNode{{
			name: "feDropShadow",
			attrs: map[string]string{
				"color-interpolation-filters": "display-p3",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool),
		&temporarySurfaceBudget{}, "filter",
	)
	if err == nil {
		t.Fatal("applySVGFilter() with invalid feDropShadow color interpolation and empty region succeeded")
	}
}


func TestSVGFilterColorInterpolationValidatedForEmptyRegion(t *testing.T) {
	primitives := []struct {
		name string
		node *svgNode
	}{
		{"feGaussianBlur", &svgNode{name: "feGaussianBlur", attrs: map[string]string{"stdDeviation": "0", "color-interpolation-filters": "display-p3"}}},
		{"feColorMatrix", &svgNode{name: "feColorMatrix", attrs: map[string]string{"color-interpolation-filters": "display-p3"}}},
		{"feComponentTransfer", &svgNode{name: "feComponentTransfer", attrs: map[string]string{"color-interpolation-filters": "display-p3"}}},
		{"feDisplacementMap", &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "0", "color-interpolation-filters": "display-p3"}}},
		{"feConvolveMatrix", &svgNode{name: "feConvolveMatrix", attrs: map[string]string{"order": "1", "kernelMatrix": "1", "color-interpolation-filters": "display-p3"}}},
		{"feTurbulence", &svgNode{name: "feTurbulence", attrs: map[string]string{"color-interpolation-filters": "display-p3"}}},
	}
	for _, tc := range primitives {
		t.Run(tc.name, func(t *testing.T) {
			filter := &svgNode{
				name: "filter",
				attrs: map[string]string{
					"filterUnits": "userSpaceOnUse",
					"x": "0", "y": "0", "width": "0", "height": "0",
				},
				children: []*svgNode{tc.node},
			}
			target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			err := applySVGFilter(
				dst, target, svgStyle{}, identity(), nil, nil,
				map[string]*svgNode{"filter": filter},
				make(map[string]bool), make(map[string]bool),
				&temporarySurfaceBudget{}, "filter",
			)
			if err == nil {
				t.Fatal("applySVGFilter() accepted invalid color interpolation in an empty region")
			}
		})
	}
}

func TestFilterColorSpaceConversionPreservesArithmeticRGBAboveAlpha(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// This is a valid [0,1]-clamped arithmetic result, although its red
	// component is greater than alpha and therefore not premultiplied-valid.
	src.Pix = []uint8{128, 0, 0, 64}

	convertFilterSurfaceColorSpace(dst, src, false)
	if dst.Pix[0] <= dst.Pix[3] {
		t.Fatalf("linearRGB-to-sRGB conversion clamped arithmetic red to alpha: got %v", dst.Pix)
	}
	if dst.Pix[3] != src.Pix[3] {
		t.Fatalf("color conversion changed alpha: got %d, want %d", dst.Pix[3], src.Pix[3])
	}

	roundTrip := image.NewRGBA(image.Rect(0, 0, 1, 1))
	convertFilterSurfaceColorSpace(roundTrip, dst, true)
	if roundTrip.Pix[0] < 124 || roundTrip.Pix[0] > 132 {
		t.Fatalf("color-space round trip lost arithmetic red component: got %d, want approximately 128", roundTrip.Pix[0])
	}
}

func TestFilterColorSpaceConversionPreservesZeroAlphaArithmeticRGB(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	linear := image.NewRGBA(image.Rect(0, 0, 1, 1))
	roundTrip := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// Component-wise feComposite arithmetic can yield nonzero RGB with
	// zero alpha. The RGB value must survive conversion for later primitives.
	src.Pix = []uint8{128, 32, 0, 0}

	convertFilterSurfaceColorSpace(linear, src, true)
	if linear.Pix[0] < 54 || linear.Pix[0] > 56 {
		t.Fatalf("zero-alpha sRGB-to-linear red = %d, want approximately 55", linear.Pix[0])
	}
	if linear.Pix[1] < 3 || linear.Pix[1] > 4 {
		t.Fatalf("zero-alpha sRGB-to-linear green = %d, want approximately 4", linear.Pix[1])
	}
	if linear.Pix[3] != 0 {
		t.Fatalf("color conversion changed zero alpha: got %d", linear.Pix[3])
	}

	convertFilterSurfaceColorSpace(roundTrip, linear, false)
	for channel, want := range []uint8{128, 32, 0, 0} {
		if got := roundTrip.Pix[channel]; got+1 < want || got > want+1 {
			t.Fatalf("zero-alpha round-trip channel %d = %d, want approximately %d (pixel %v)", channel, got, want, roundTrip.Pix)
		}
	}
}

func TestSVGFilterCompositeArithmeticPreservesZeroAlphaRGBForNextPrimitive(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f">
			<feFlood flood-color="blue" flood-opacity="0.5" result="blue"/>
			<feComposite in="SourceGraphic" in2="blue" operator="arithmetic"
				k1="0" k2="2" k3="-2" k4="0" result="zero-alpha-red"/>
			<feComposite in="zero-alpha-red" in2="SourceGraphic" operator="arithmetic"
				k1="0" k2="1" k3="0" k4="0.25"/>
		</filter></defs>
		<rect width="8" height="8" fill="red" fill-opacity="0.5" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(chained arithmetic filter): %v", err)
	}
	got := img.RGBAAt(4, 4)
	// The first primitive creates nonzero red with zero alpha. The second
	// adds 0.25 to each component; red must therefore remain brighter than
	// green. Clearing the intermediate zero-alpha RGB would make them equal.
	if got.A < 60 || got.A > 68 {
		t.Fatalf("chained arithmetic alpha = %d, want approximately 64 (pixel %#v)", got.A, got)
	}
	if got.R < 55 || int(got.R) <= int(got.G)+15 {
		t.Fatalf("zero-alpha red did not survive into the next primitive: got %#v", got)
	}
}

func TestSVGFilterCompositeArithmeticPreservesZeroAlphaRGBThroughMerge(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f">
			<feFlood flood-color="blue" flood-opacity="0.5" result="blue"/>
			<feComposite in="SourceGraphic" in2="blue" operator="arithmetic"
				k1="0" k2="2" k3="-2" k4="0" result="zero-alpha-red"/>
			<feMerge result="merged">
				<feMergeNode in="zero-alpha-red"/>
			</feMerge>
			<feComposite in="merged" in2="SourceGraphic" operator="arithmetic"
				k1="0" k2="1" k3="0" k4="0.25"/>
		</filter></defs>
		<rect width="8" height="8" fill="red" fill-opacity="0.5" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(arithmetic through feMerge): %v", err)
	}
	got := img.RGBAAt(4, 4)
	if got.A < 60 || got.A > 68 {
		t.Fatalf("merged arithmetic alpha = %d, want approximately 64 (pixel %#v)", got.A, got)
	}
	if got.R < 55 || int(got.R) <= int(got.G)+15 {
		t.Fatalf("feMerge did not preserve zero-alpha arithmetic RGB for the next primitive: got %#v", got)
	}
}


// --- Consolidated from filter_color_interpolation_no_effect_exceptions_test.go ---
func renderSVGFilterNoEffectColorInterpolation(t *testing.T, primitive, colorSpace string) []byte {
	t.Helper()
	var body string
	switch primitive {
	case "feFlood":
		body = `<feFlood flood-color="#806040" flood-opacity=".75"/>`
	case "feTile":
		body = `<feTile in="SourceGraphic"/>`
	case "feImage":
		body = `<feImage href="#imageSource" x="0" y="0" width="6" height="6" preserveAspectRatio="none"/>`
	default:
		t.Fatalf("unknown no-effect primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="6">
		<defs><rect id="imageSource" x="0" y="0" width="6" height="6" fill="#806040"/>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="6"
				color-interpolation-filters="` + colorSpace + `">` + body + `</filter></defs>
		<rect x="0" y="0" width="6" height="6" fill="#204060" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 6, Height: 6})
	if err != nil {
		t.Fatalf("Render(%s, %s): %v", primitive, colorSpace, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGFilterNoEffectColorInterpolationExceptions(t *testing.T) {
	for _, primitive := range []string{"feFlood", "feTile", "feImage"} {
		t.Run(primitive, func(t *testing.T) {
			srgb := renderSVGFilterNoEffectColorInterpolation(t, primitive, "sRGB")
			linear := renderSVGFilterNoEffectColorInterpolation(t, primitive, "linearRGB")
			if len(srgb) != len(linear) {
				t.Fatalf("pixel buffers differ in length: sRGB=%d linearRGB=%d", len(srgb), len(linear))
			}
			for i := range srgb {
				if srgb[i] != linear[i] {
					t.Fatalf("%s unexpectedly responds to color-interpolation-filters at byte %d: sRGB=%d linearRGB=%d", primitive, i, srgb[i], linear[i])
				}
			}
		})
	}
}

// Consolidated from filter_color_matrix_test.go
// --- Consolidated from filter_color_matrix_alpha_test.go ---
func TestApplyColorMatrixRePremultipliesAfterAlphaMatrix(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// 50%-opaque straight RGB (200, 100, 50), stored premultiplied.
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 100, 50, 25, 128
	values := []float64{
		1, 0, 0, 0, 0,
		0, 1, 0, 0, 0,
		0, 0, 1, 0, 0,
		0, 0, 0, 0.5, 0,
	}
	dst := image.NewRGBA(src.Bounds())
	applyColorMatrix(dst, src, "matrix", values)

	want := [4]uint8{50, 25, 13, 64}
	for i, value := range want {
		if got := dst.Pix[i]; got != value {
			t.Fatalf("output channel %d = %d, want %d (pixel %v)", i, got, value, dst.Pix[:4])
		}
	}
}

func TestApplyColorMatrixDoesNotExposeTransparentRGBOffsets(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	values := []float64{
		1, 0, 0, 0, 0.5,
		0, 1, 0, 0, 0.25,
		0, 0, 1, 0, 0.75,
		0, 0, 0, 1, 0,
	}
	dst := image.NewRGBA(src.Bounds())
	applyColorMatrix(dst, src, "matrix", values)

	if got := dst.Pix[:4]; got[0] != 0 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Fatalf("transparent input produced non-transparent output: %v", got)
	}
}

// --- Consolidated from filter_color_matrix_component_transfer_subregion_render_test.go ---
// This fixture deliberately overlaps the two primitive subregions by one
// pixel. It exercises primitive output clipping, named-result lookup, and
// color-space conversion between feColorMatrix and feComponentTransfer.
func TestSVGFilterColorMatrixComponentTransferNamedChainIntersectsPrimitiveSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="8"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="linearRGB">
			<feColorMatrix type="saturate" values="0" x="4" y="0" width="2" height="8"
				result="linearGray"/>
			<feComponentTransfer in="linearGray" x="5" y="0" width="2" height="8">
				<feFuncG type="linear" slope="0.5" intercept="0"/>
			</feComponentTransfer>
		</filter></defs>
		<rect width="10" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render color-matrix/component-transfer subregion chain: %v", err)
	}

	for y := 0; y < 8; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if x == 5 {
				// Saturation zero maps linear red to Rec.709 gray. The second
				// primitive halves only linear-light green before sRGB encoding.
				if got.R < 121 || got.R > 133 || got.G < 85 || got.G > 98 ||
					got.B < 121 || got.B > 133 || got.A < 240 {
					t.Fatalf("overlap pixel (%d,%d) = %#v, want approximately (127,91,127,255)", x, y, got)
				}
			} else if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside the intersection of primitive subregions", x, y, got)
			}
		}
	}
}

// --- Consolidated from filter_color_matrix_number_list_test.go ---
func TestParseColorMatrixValuesUsesSVGNumberListGrammar(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []float64
	}{
		{
			name: "comma whitespace and adjacent signed values",
			raw:  "1, 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1-0",
			want: []float64{1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0},
		},
		{
			name: "exponent and leading decimal values",
			raw:  "1e0 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 .0",
			want: []float64{1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseColorMatrixValues("matrix", tt.raw)
			if err != nil {
				t.Fatalf("parseColorMatrixValues: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("values = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseColorMatrixValuesRejectsMalformedSVGNumberLists(t *testing.T) {
	for _, raw := range []string{
		",1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0",
		"1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0,",
		"1,,0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0",
		"1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1x0",
		"1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0 0",
		"1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0\u00a0",
	} {
		t.Run(raw, func(t *testing.T) {
			if _, err := parseColorMatrixValues("matrix", raw); err == nil {
				t.Fatalf("expected malformed number list to be rejected: %q", raw)
			}
		})
	}
}

func TestParseColorMatrixValuesRetainsEmptyValueDefaults(t *testing.T) {
	matrix, err := parseColorMatrixValues("matrix", "")
	if err != nil {
		t.Fatalf("empty matrix should use identity default: %v", err)
	}
	if len(matrix) != 20 || matrix[0] != 1 || matrix[6] != 1 || matrix[12] != 1 || matrix[18] != 1 {
		t.Fatalf("unexpected default matrix: %#v", matrix)
	}
	saturate, err := parseColorMatrixValues("saturate", "  ")
	if err != nil || !reflect.DeepEqual(saturate, []float64{1}) {
		t.Fatalf("empty saturate default = %#v, err %v", saturate, err)
	}
	if _, err := parseColorMatrixValues("matrix", strings.Repeat("0 ", 21)); err == nil {
		t.Fatal("expected matrix with more than 20 values to be rejected")
	}
}

// --- Consolidated from filter_color_matrix_public_render_pixel_matrix_test.go ---
// Fixed sRGB pixels exercise the four normative feColorMatrix types through
// the public API. The matrix case also uses comma/whitespace-separated values
// to cover the SVG number-list grammar at the rendering boundary.
func TestSVGFeColorMatrixTypesPublicRenderPixelMatrix(t *testing.T) {
	tests := []struct {
		name   string
		attrs  string
		want   [4]uint8
	}{
		{
			name:  "matrix channel permutation",
			attrs: `type="matrix" values="0,1,0,0,0 0,0,1,0,0 1,0,0,0,0 0,0,0,1,0"`,
			want:  [4]uint8{77, 26, 204, 255},
		},
		{
			name:  "saturate zero",
			attrs: `type="saturate" values="0"`,
			want:  [4]uint8{100, 100, 100, 255},
		},
		{
			name:  "hue rotate ninety degrees",
			attrs: `type="hueRotate" values="90"`,
			want:  [4]uint8{26, 133, 0, 255},
		},
		{
			name:  "luminance to alpha",
			attrs: `type="luminanceToAlpha"`,
			want:  [4]uint8{0, 0, 0, 100},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
				<defs><filter id="f" color-interpolation-filters="sRGB">
					<feColorMatrix %s/>
				</filter></defs>
				<rect width="1" height="1" fill="#cc4d1a" filter="url(#f)"/>
			</svg>`, tc.attrs)
			img, err := Render([]byte(svg), Options{Width: 1, Height: 1})
			if err != nil {
				t.Fatalf("Render rejected valid feColorMatrix %s: %v", tc.name, err)
			}
			got := img.RGBAAt(0, 0)
			pixel := [4]uint8{got.R, got.G, got.B, got.A}
			for channel, want := range tc.want {
				if pixel[channel] != want {
					t.Errorf("%s channel %d = %d, want %d; pixel=%v", tc.name, channel, pixel[channel], want, pixel)
				}
			}
		})
	}
}

func TestSVGFeColorMatrixPublicRenderAlphaPremultiplication(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feColorMatrix type="matrix" values="
				1 0 0 0 0
				0 1 0 0 0
				0 0 1 0 0
				0 0 0 0.5 0"/>
		</filter></defs>
		<rect width="1" height="1" fill="#cc4d1a" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 1, Height: 1})
	if err != nil {
		t.Fatalf("Render rejected alpha matrix: %v", err)
	}
	got := img.RGBAAt(0, 0)
	want := [4]uint8{102, 39, 13, 128}
	pixel := [4]uint8{got.R, got.G, got.B, got.A}
	for channel, value := range want {
		if pixel[channel] != value {
			t.Errorf("alpha matrix channel %d = %d, want %d; pixel=%v", channel, pixel[channel], value, pixel)
		}
	}
}

// --- Consolidated from filter_color_space_arithmetic_edge_test.go ---
func TestConvertFilterSurfaceColorSpacePreservesTransparentRGB(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	destination := image.NewRGBA(source.Bounds())
	copy(source.Pix, []byte{128, 64, 32, 0})

	convertFilterSurfaceColorSpace(destination, source, true)
	want := []uint8{55, 13, 4, 0}
	for channel := range want {
		if got := destination.Pix[channel]; got != want[channel] {
			t.Errorf("linear channel %d = %d, want %d", channel, got, want[channel])
		}
	}
	if destination.Pix[3] != 0 {
		t.Fatalf("alpha = %d, want zero", destination.Pix[3])
	}

	convertFilterSurfaceColorSpace(destination, destination, false)
	for channel, expected := range []uint8{128, 64, 32} {
		got := destination.Pix[channel]
		delta := int(got) - int(expected)
		if delta < -2 || delta > 2 {
			t.Errorf("round-trip sRGB channel %d = %d, want %d (+/-2)", channel, got, expected)
		}
	}
	if destination.Pix[3] != 0 {
		t.Errorf("round-trip alpha = %d, want zero", destination.Pix[3])
	}
}

func TestConvertFilterSurfaceColorSpacePreservesArithmeticRGBAboveAlpha(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	destination := image.NewRGBA(source.Bounds())
	// Arithmetic feComposite is component-wise: RGB is intentionally greater
	// than alpha and must not be premultiplied/clamped before color conversion.
	copy(source.Pix, []byte{160, 144, 136, 128})

	convertFilterSurfaceColorSpace(destination, source, true)
	if destination.Pix[0] <= destination.Pix[3] {
		t.Errorf("linear red %d was clamped to alpha %d", destination.Pix[0], destination.Pix[3])
	}
	if destination.Pix[3] != 128 {
		t.Errorf("linear alpha = %d, want unchanged 128", destination.Pix[3])
	}

	convertFilterSurfaceColorSpace(destination, destination, false)
	for channel, expected := range []uint8{160, 144, 136} {
		if got := destination.Pix[channel]; got != expected {
			delta := int(got) - int(expected)
			if delta < -1 || delta > 1 {
				t.Errorf("round-trip sRGB channel %d = %d, want %d (+/-1)", channel, got, expected)
			}
		}
	}
	if destination.Pix[0] <= destination.Pix[3] {
		t.Errorf("round-trip red %d was clamped to alpha %d", destination.Pix[0], destination.Pix[3])
	}
}

// Consolidated from filter_component_test.go
// Source: filter_component_transfer_alpha_test.go
func TestApplyComponentTransferRePremultipliesAfterAlphaTransfer(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// Store a 50%-opaque color in Go's premultiplied RGBA representation.
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 100, 50, 25, 128

	functions := [4]componentTransferFunction{
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
		{kind: "linear", slope: 0.5, intercept: 0},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	// RGB is unpremultiplied before the transfer functions and multiplied by
	// the independently transformed alpha afterwards. Halving alpha therefore
	// halves the stored premultiplied RGB bytes without changing straight RGB.
	want := [4]uint8{50, 25, 13, 64}
	for i, value := range want {
		if got := dst.Pix[i]; got != value {
			t.Fatalf("output channel %d = %d, want %d (pixel %v)", i, got, value, dst.Pix[:4])
		}
	}
}

func TestApplyComponentTransferKeepsZeroAlphaRGBTransparent(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// RGB bytes must be zero for a transparent premultiplied input.
	functions := [4]componentTransferFunction{
		{kind: "linear", slope: 1, intercept: 0.5},
		{kind: "linear", slope: 1, intercept: 0.25},
		{kind: "linear", slope: 1, intercept: 0.75},
		{kind: "identity"},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	if got := dst.Pix[:4]; got[0] != 0 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Fatalf("transparent input produced non-transparent output: %v", got)
	}
}

package svg2image



func TestApplyComponentTransferTableAlphaRePremultipliesRGB(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 100, 50, 25, 128
	functions := [4]componentTransferFunction{
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
		{kind: "table", values: []float64{0, 0.25, 1}},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	// Alpha ~= 0.502 maps to ~= 0.253 in the middle table segment.
	// Straight RGB is preserved and premultiplied by the mapped alpha.
	want := [4]uint8{50, 25, 13, 65}
	for i, value := range want {
		if got := dst.Pix[i]; got != value {
			t.Fatalf("table alpha output channel %d = %d, want %d (pixel %v)", i, got, value, dst.Pix[:4])
		}
	}
}

func TestApplyComponentTransferDiscreteAlphaRePremultipliesRGB(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 100, 50, 25, 128
	functions := [4]componentTransferFunction{
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
		{kind: "discrete", values: []float64{0.2, 0.8}},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	// The input alpha is in the upper half of [0,1], selecting the second
	// discrete entry. RGB must be re-premultiplied by 0.8.
	want := [4]uint8{159, 80, 40, 204}
	for i, value := range want {
		if got := dst.Pix[i]; got != value {
			t.Fatalf("discrete alpha output channel %d = %d, want %d (pixel %v)", i, got, value, dst.Pix[:4])
		}
	}
}

// Source: filter_component_transfer_clamping_test.go
func TestApplyComponentTransferClampsEveryTransferFunctionOutput(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.Pix = []byte{
		64, 128, 192, 255,
		64, 128, 192, 255,
	}
	functions := [4]componentTransferFunction{
		{kind: "linear", slope: 16, intercept: 16},
		{kind: "linear", slope: -16, intercept: -16},
		{kind: "table", values: []float64{-4, 5}},
		{kind: "gamma", amplitude: 16, exponent: 16, offset: 16},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	for pixel := 0; pixel < 2; pixel++ {
		got := dst.Pix[pixel*4 : pixel*4+4]
		want := []uint8{255, 0, 255, 255}
		for channel := range want {
			if got[channel] != want[channel] {
				t.Fatalf("pixel %d channel %d = %d, want %d (pixel %v)", pixel, channel, got[channel], want[channel], got)
			}
		}
	}
}

func TestApplyComponentTransferHandlesNonFiniteIntermediateResults(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 64, 128, 192, 255
	functions := [4]componentTransferFunction{
		{kind: "linear", slope: 0, intercept: 0},
		{kind: "linear", slope: 0, intercept: 0},
		{kind: "linear", slope: 0, intercept: 0},
		{kind: "linear", slope: 0, intercept: 0},
	}
	// Malformed internal state must still be contained by the final byte
	// conversion rather than producing architecture-dependent results.
	functions[0].slope = math.NaN()
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)
	if got := dst.Pix[:4]; got[0] != 0 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Fatalf("non-finite transfer output = %v, want transparent black", got)
	}
}

// Source: filter_component_transfer_conformance_test.go
func TestComponentTransferTableInterpolationEndpoints(t *testing.T) {
	fn := componentTransferFunction{kind: "table", values: []float64{0, 0.25, 1}}
	tests := []struct {
		input, want float64
	}{
		{0, 0},
		{0.25, 0.125},
		{0.5, 0.25},
		{0.75, 0.625},
		{1, 1},
	}
	for _, test := range tests {
		if got := fn.apply(test.input); got != test.want {
			t.Errorf("table(%v) = %v, want %v", test.input, got, test.want)
		}
	}
}

func TestComponentTransferDiscreteBinsAndEndpoints(t *testing.T) {
	fn := componentTransferFunction{kind: "discrete", values: []float64{0, 0.25, 0.75, 1}}
	tests := []struct {
		name string
		input, want float64
	}{
		{"lower endpoint", 0, 0},
		{"just below first boundary", math.Nextafter(0.25, 0), 0},
		{"first boundary", 0.25, 0.25},
		{"middle of second bin", 0.375, 0.25},
		{"second boundary", 0.5, 0.75},
		{"third boundary", 0.75, 1},
		{"upper endpoint", 1, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := fn.apply(test.input); got != test.want {
				t.Fatalf("discrete(%v) = %v, want %v", test.input, got, test.want)
			}
		})
	}
}

func TestComponentTransferEmptyAndSingleEntryTables(t *testing.T) {
	empty := componentTransferFunction{kind: "table"}
	if got := empty.apply(0.375); got != 0.375 {
		t.Fatalf("empty table(0.375) = %v, want identity 0.375", got)
	}
	single := componentTransferFunction{kind: "table", values: []float64{0.625}}
	for _, input := range []float64{0, 0.375, 1} {
		if got := single.apply(input); got != 0.625 {
			t.Errorf("single-entry table(%v) = %v, want 0.625", input, got)
		}
	}
}

func TestFilterByteRoundsAtHalfByteBoundaries(t *testing.T) {
	tests := []struct {
		input float64
		want uint8
	}{
		{-1, 0},
		{0, 0},
		{0.499999, 0},
		{0.5, 1},
		{1.499999, 1},
		{1.5, 2},
		{127.5, 128},
		{254.499999, 254},
		{254.5, 255},
		{255, 255},
		{256, 255},
		{math.Inf(1), 255},
		{math.Inf(-1), 0},
		{math.NaN(), 0},
	}
	for _, test := range tests {
		if got := filterByte(test.input); got != test.want {
			t.Errorf("filterByte(%v) = %d, want %d", test.input, got, test.want)
		}
	}
}

func TestApplyComponentTransferNearTransparentPremultipliedPixels(t *testing.T) {
	src := image.NewRGBA(image.Rect(7, 11, 9, 12))
	first := src.PixOffset(7, 11)
	src.Pix[first], src.Pix[first+3] = 1, 1
	second := src.PixOffset(8, 11)
	src.Pix[second], src.Pix[second+3] = 1, 2

	functions := [4]componentTransferFunction{
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	for _, point := range []image.Point{{7, 11}, {8, 11}} {
		got := dst.Pix[dst.PixOffset(point.X, point.Y):]
		want := src.Pix[src.PixOffset(point.X, point.Y):]
		for channel := 0; channel < 4; channel++ {
			if got[channel] != want[channel] {
				t.Errorf("identity transfer at %v channel %d = %d, want %d", point, channel, got[channel], want[channel])
			}
		}
	}

	// A half-alpha transfer must operate on straight RGB, then premultiply
	// once using the transferred alpha. At byte precision 0.5 rounds to 128.
	functions[3] = componentTransferFunction{kind: "linear", slope: 0, intercept: 0.5}
	applyComponentTransfer(dst, src, functions)
	got := dst.Pix[dst.PixOffset(7, 11):]
	if got[0] != 128 || got[3] != 128 {
		t.Fatalf("near-transparent half-alpha pixel = %v, want red=128 alpha=128", got[:4])
	}
	if got[0] > got[3] {
		t.Fatalf("premultiplied invariant violated: %v", got[:4])
	}
}


func renderComponentTransferFixture(t *testing.T, filterBody, fill string) color.RGBA {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f" color-interpolation-filters="sRGB">` + filterBody + `</filter></defs><rect width="8" height="8" fill="` + fill + `" filter="url(#f)"/></svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(source, opts)
	if err != nil {
		t.Fatal(err)
	}
	return img.RGBAAt(4, 4)
}

func TestRenderComponentTransferTableAndDiscreteExactSamples(t *testing.T) {
	tests := []struct {
		name, function string
		want uint8
	}{
		{"table interpolation", `<feFuncR type="table" tableValues="0 0.25 1"/>`, 65},
		{"discrete upper half", `<feFuncR type="discrete" tableValues="0 0.25 0.75 1"/>`, 191},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := renderComponentTransferFixture(t, `<feComponentTransfer>`+test.function+`</feComponentTransfer>`, "#800000")
			if got.R != test.want || got.G != 0 || got.B != 0 || got.A != 255 {
				t.Fatalf("rendered component transfer = %#v, want RGBA(%d,0,0,255)", got, test.want)
			}
		})
	}
}

func TestRenderComponentTransferDefaultsAndLastDuplicateWin(t *testing.T) {
	t.Run("omitted type and channels are identity", func(t *testing.T) {
		got := renderComponentTransferFixture(t, `<feComponentTransfer><feFuncR/></feComponentTransfer>`, "#804020")
		if got.R != 128 || got.G != 64 || got.B != 32 || got.A != 255 {
			t.Fatalf("identity defaults = %#v, want RGBA(128,64,32,255)", got)
		}
	})
	t.Run("last duplicate channel function wins", func(t *testing.T) {
		got := renderComponentTransferFixture(t, `<feComponentTransfer><feFuncR type="linear" slope="0" intercept="0"/><feFuncR type="linear" slope="0" intercept="0.75"/></feComponentTransfer>`, "#800000")
		if got.R != 191 || got.G != 0 || got.B != 0 || got.A != 255 {
			t.Fatalf("duplicate transfer functions = %#v, want RGBA(191,0,0,255)", got)
		}
	})
}

func TestRenderComponentTransferAlphaPremultipliesAfterTransfer(t *testing.T) {
	got := renderComponentTransferFixture(t, `<feComponentTransfer><feFuncA type="linear" slope="0" intercept="0.5"/></feComponentTransfer>`, "#ff0000")
	if got.R != 128 || got.G != 0 || got.B != 0 || got.A != 128 {
		t.Fatalf("alpha transfer output = %#v, want premultiplied RGBA(128,0,0,128)", got)
	}
}

// Source: filter_component_transfer_duplicate_last_wins_test.go
func TestParseComponentTransferDuplicateChannelUsesLastFunction(t *testing.T) {
	primitive := &svgNode{name: "feComponentTransfer", children: []*svgNode{
		{name: "feFuncR", attrs: map[string]string{"type": "linear", "slope": "0", "intercept": "0"}},
		{name: "feFuncG", attrs: map[string]string{"type": "linear", "slope": "0", "intercept": "0.25"}},
		{name: "feFuncR", attrs: map[string]string{"type": "linear", "slope": "0", "intercept": "1"}},
	}}
	functions, err := parseComponentTransfer(primitive)
	if err != nil {
		t.Fatalf("parse duplicate channel functions: %v", err)
	}
	if got := functions[0].apply(0.4); got != 1 {
		t.Fatalf("red function result = %v, want last definition result 1", got)
	}
	if got := functions[1].apply(0.4); got != 0.25 {
		t.Fatalf("green function result = %v, want 0.25", got)
	}
}

func TestSVGFilterDuplicateComponentTransferUsesLastFunctionPixels(t *testing.T) {
	render := func(functions string) []byte {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f"><feComponentTransfer>` + functions + `</feComponentTransfer></filter></defs>
			<rect width="8" height="8" fill="#804080" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", functions, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	duplicate := render(`<feFuncR type="linear" slope="0" intercept="0"/><feFuncG type="linear" slope="0" intercept="0.25"/><feFuncR type="linear" slope="0" intercept="1"/>`)
	lastOnly := render(`<feFuncG type="linear" slope="0" intercept="0.25"/><feFuncR type="linear" slope="0" intercept="1"/>`)
	if !bytes.Equal(duplicate, lastOnly) {
		t.Fatal("duplicate component transfer does not match rendering with only the last channel function")
	}
}

func TestSVGFilterDuplicateComponentTransferOrderChangesWinningFunction(t *testing.T) {
	render := func(functions string) []byte {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
			<defs><filter id="f"><feComponentTransfer>` + functions + `</feComponentTransfer></filter></defs>
			<rect width="4" height="4" fill="#804080" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 4, 4
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", functions, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	zeroThenOne := render(`<feFuncR type="linear" slope="0" intercept="0"/><feFuncR type="linear" slope="0" intercept="1"/>`)
	oneThenZero := render(`<feFuncR type="linear" slope="0" intercept="1"/><feFuncR type="linear" slope="0" intercept="0"/>`)
	if bytes.Equal(zeroThenOne, oneThenZero) {
		t.Fatal("reversing duplicate component transfer order did not change the winning function")
	}
}

// Source: filter_component_transfer_empty_table_identity_test.go
func TestParseComponentTransferEmptyTableValuesMeansIdentity(t *testing.T) {
	for _, kind := range []string{"table", "discrete"} {
		t.Run(kind, func(t *testing.T) {
			fn, err := parseComponentTransferFunction(&svgNode{
				name: "feFuncR",
				attrs: map[string]string{"type": kind},
			})
			if err != nil {
				t.Fatalf("parse empty %s tableValues: %v", kind, err)
			}
			if len(fn.values) != 0 {
				t.Fatalf("values = %#v, want empty identity table", fn.values)
			}
			for _, input := range []float64{0, 0.1, 0.5, 0.999, 1} {
				if got := fn.apply(input); got != input {
					t.Errorf("%s identity(%v) = %v, want %v", kind, input, got, input)
				}
			}
		})
	}
}

func TestParseComponentTransferWhitespaceTableValuesMeansIdentity(t *testing.T) {
	for _, kind := range []string{"table", "discrete"} {
		fn, err := parseComponentTransferFunction(&svgNode{
			name: "feFuncA",
			attrs: map[string]string{"type": kind, "tableValues": " \t\n "},
		})
		if err != nil {
			t.Fatalf("%s whitespace-only tableValues: %v", kind, err)
		}
		if !reflect.DeepEqual(fn.values, []float64{}) {
			t.Fatalf("%s values = %#v, want empty slice", kind, fn.values)
		}
	}
}

func TestSVGFilterComponentTransferEmptyTableValuesMatchesIdentityPixels(t *testing.T) {
	render := func(function string) []byte {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f"><feComponentTransfer>` + function + `</feComponentTransfer></filter></defs>
			<rect width="8" height="8" fill="#8c4ab2" fill-opacity="0.75" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", function, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	identity := render(`<feFuncR type="identity"/><feFuncA type="identity"/>`)
	emptyTable := render(`<feFuncR type="table"/><feFuncA type="table"/>`)
	emptyDiscrete := render(`<feFuncR type="discrete"/><feFuncA type="discrete"/>`)
	if !bytes.Equal(emptyTable, identity) {
		t.Fatal("empty table transfer differs from explicit identity transfer")
	}
	if !bytes.Equal(emptyDiscrete, identity) {
		t.Fatal("empty discrete transfer differs from explicit identity transfer")
	}
}

// Source: filter_component_transfer_gamma_test.go
func TestComponentTransferGammaFunction(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncR",
		attrs: map[string]string{
			"type": "gamma", "amplitude": "0.8", "exponent": "2", "offset": "0.1",
		},
	})
	if err != nil {
		t.Fatalf("parse gamma function: %v", err)
	}
	for _, tt := range []struct {
		input, want float64
	}{
		{input: 0, want: 0.1},
		{input: 0.5, want: 0.3},
		{input: 1, want: 0.9},
	} {
		if got := fn.apply(tt.input); math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("gamma(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestComponentTransferGammaDefaultsAndZeroExponent(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncG", attrs: map[string]string{"type": "gamma"},
	})
	if err != nil {
		t.Fatalf("parse default gamma function: %v", err)
	}
	if got := fn.apply(0.4); got != 0.4 {
		t.Fatalf("default gamma(0.4) = %v, want identity 0.4", got)
	}

	zeroExponent, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncG",
		attrs: map[string]string{"type": "gamma", "amplitude": "0.8", "exponent": "0", "offset": "0.1"},
	})
	if err != nil {
		t.Fatalf("zero exponent should be valid: %v", err)
	}
	if got := zeroExponent.apply(0); got != 0.9 {
		t.Fatalf("gamma with zero exponent at zero = %v, want 0.9", got)
	}
}

func TestComponentTransferGammaRejectsInvalidParameters(t *testing.T) {
	for _, attrs := range []map[string]string{
		{"type": "gamma", "exponent": "-0.1"},
		{"type": "gamma", "amplitude": "NaN"},
		{"type": "gamma", "offset": "Inf"},
		{"type": "gamma", "exponent": "17"},
	} {
		if _, err := parseComponentTransferFunction(&svgNode{name: "feFuncB", attrs: attrs}); err == nil {
			t.Errorf("expected invalid gamma parameters to be rejected: %#v", attrs)
		}
	}
}

func TestApplyComponentTransferGammaIsAppliedPerChannel(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 64, 128, 192, 255
	functions := [4]componentTransferFunction{
		{kind: "gamma", amplitude: 1, exponent: 2, offset: 0},
		{kind: "gamma", amplitude: 1, exponent: 1, offset: 0},
		{kind: "gamma", amplitude: 1, exponent: 0.5, offset: 0},
		{kind: "identity"},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	want := [4]uint8{16, 128, 221, 255}
	for channel, expected := range want {
		if got := dst.Pix[channel]; got != expected {
			t.Errorf("channel %d = %d, want %d; pixel %v", channel, got, expected, dst.Pix[:4])
		}
	}
}

// Source: filter_component_transfer_integration_test.go
func TestSVGFilterComponentTransferCombinesFunctionTypesAndAlpha(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<filter id="f" color-interpolation-filters="sRGB">
				<feComponentTransfer>
					<feFuncR type="gamma" amplitude="1" exponent="2" offset="0"/>
					<feFuncG type="linear" slope="0.5" intercept="0.1"/>
					<feFuncB type="table" tableValues="0 0.5 1"/>
					<feFuncA type="discrete" tableValues="0.25 0.75"/>
				</feComponentTransfer>
			</filter>
		</defs>
		<rect width="8" height="8" fill="#804020" fill-opacity="0.5" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render component-transfer chain: %v", err)
	}

	got := img.RGBAAt(4, 4)
	// Source straight RGB is (128,64,32), with alpha about 0.5.
	// The four independently configured functions produce straight RGB
	// approximately (64,58,32) and alpha 0.75. RGBA storage is premultiplied.
	for _, tc := range []struct {
		name string
		got, want uint8
	}{
		{name: "red", got: got.R, want: 48},
		{name: "green", got: got.G, want: 43},
		{name: "blue", got: got.B, want: 24},
		{name: "alpha", got: got.A, want: 191},
	} {
		if delta := int(tc.got) - int(tc.want); delta < -2 || delta > 2 {
			t.Errorf("%s channel = %d, want approximately %d (pixel %#v)", tc.name, tc.got, tc.want, got)
		}
	}
}

// Source: filter_component_transfer_number_list_test.go
func TestParseComponentTransferTableValuesSVGNumberList(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []float64
	}{
		{name: "whitespace separators", raw: "0.1 0.2 0.3", want: []float64{0.1, 0.2, 0.3}},
		{name: "comma separators", raw: "0.1,0.2,0.3", want: []float64{0.1, 0.2, 0.3}},
		{name: "comma whitespace separators", raw: "0.1, 0.2 ,\t0.3", want: []float64{0.1, 0.2, 0.3}},
		{name: "adjacent signed numbers", raw: "0.1-0.2+0.3", want: []float64{0.1, -0.2, 0.3}},
		{name: "adjacent exponent numbers", raw: "1e-1-2E-1", want: []float64{0.1, -0.2}},
		{name: "leading decimal and explicit plus", raw: ".25 +.5", want: []float64{0.25, 0.5}},
		{name: "signed number after comma", raw: "0.1,-0.2", want: []float64{0.1, -0.2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseComponentTransferFunction(&svgNode{
				name: "feFuncA",
				attrs: map[string]string{"type": "table", "tableValues": tt.raw},
			})
			if err != nil {
				t.Fatalf("parseComponentTransferFunction(%q): %v", tt.raw, err)
			}
			if !reflect.DeepEqual(got.values, tt.want) {
				t.Fatalf("tableValues = %#v, want %#v", got.values, tt.want)
			}
		})
	}
}

func TestParseComponentTransferTableValuesRejectsMalformedNumberLists(t *testing.T) {
	for _, raw := range []string{
		",0.1",
		"0.1,",
		"0.1,,0.2",
		"0.1, ,0.2",
		"0.1.2",
		"0.1x0.2",
		"0.1e",
		"0.1e+",
		"0.1\u00a00.2",
	} {
		t.Run(raw, func(t *testing.T) {
			_, err := parseComponentTransferFunction(&svgNode{
				name: "feFuncA",
				attrs: map[string]string{"type": "discrete", "tableValues": raw},
			})
			if err == nil {
				t.Fatalf("expected malformed tableValues %q to be rejected", raw)
			}
		})
	}
}

func TestParseComponentTransferTableValuesEnforcesCountLimit(t *testing.T) {
	raw := strings.Repeat("0 ", 257)
	_, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncA",
		attrs: map[string]string{"type": "table", "tableValues": raw},
	})
	if err == nil {
		t.Fatal("expected more than 256 table values to be rejected")
	}
}

func TestParseComponentTransferTableValuesAcceptsCountLimit(t *testing.T) {
	raw := strings.Repeat("0 ", 256)
	got, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncA",
		attrs: map[string]string{"type": "table", "tableValues": raw},
	})
	if err != nil {
		t.Fatalf("expected exactly 256 table values to be accepted: %v", err)
	}
	if len(got.values) != 256 {
		t.Fatalf("table value count = %d, want 256", len(got.values))
	}
}

// Source: filter_component_transfer_public_render_pixel_matrix_test.go
// Fixed sRGB output bytes cover every supported feComponentTransfer function
// through Render, rather than relying only on the function-level evaluator.
func TestSVGFeComponentTransferFunctionTypesPublicRenderPixelMatrix(t *testing.T) {
	tests := []struct {
		name     string
		function string
		want     uint8
	}{
		{"identity", `<feFuncR type="identity"/>`, 128},
		{"table interpolation", `<feFuncR type="table" tableValues="0 0.25 1"/>`, 65},
		{"discrete threshold", `<feFuncR type="discrete" tableValues="0 1"/>`, 255},
		{"linear", `<feFuncR type="linear" slope="0.5" intercept="0.25"/>`, 128},
		{"gamma", `<feFuncR type="gamma" amplitude="1" exponent="2" offset="0"/>`, 64},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := renderComponentTransferFixture(t, `<feComponentTransfer>`+tc.function+`</feComponentTransfer>`, "#800000")
			if got.R != tc.want || got.G != 0 || got.B != 0 || got.A != 255 {
				t.Fatalf("rendered %s transfer = %#v, want RGBA(%d,0,0,255)", tc.name, got, tc.want)
			}
		})
	}
}

func TestSVGFeComponentTransferPublicRenderAlphaPremultiplication(t *testing.T) {
	got := renderComponentTransferFixture(t,
		`<feComponentTransfer><feFuncA type="linear" slope="0" intercept="0.5"/></feComponentTransfer>`,
		"#804020")
	if got.R != 64 || got.G != 32 || got.B != 16 || got.A != 128 {
		t.Fatalf("alpha transfer output = %#v, want premultiplied RGBA(64,32,16,128)", got)
	}
}

// Source: filter_component_transfer_table_linear_test.go
func TestComponentTransferTableInterpolatesAcrossEndpoints(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncR",
		attrs: map[string]string{"type": "table", "tableValues": "0 0.25 1"},
	})
	if err != nil {
		t.Fatalf("parse table function: %v", err)
	}
	for _, tt := range []struct {
		input, want float64
	}{
		{input: 0, want: 0},
		{input: 0.25, want: 0.125},
		{input: 0.5, want: 0.25},
		{input: 0.75, want: 0.625},
		{input: 1, want: 1},
	} {
		if got := fn.apply(tt.input); math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("table(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestComponentTransferSingleEntryTableIsConstant(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncR",
		attrs: map[string]string{"type": "table", "tableValues": "0.35"},
	})
	if err != nil {
		t.Fatalf("parse single-entry table: %v", err)
	}
	for _, input := range []float64{0, 0.25, 0.5, 1} {
		if got := fn.apply(input); got != 0.35 {
			t.Errorf("single-entry table(%v) = %v, want 0.35", input, got)
		}
	}
}

func TestComponentTransferDiscreteSelectsHalfOpenIntervals(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncB",
		attrs: map[string]string{"type": "discrete", "tableValues": "0.1 0.4 0.9"},
	})
	if err != nil {
		t.Fatalf("parse discrete function: %v", err)
	}
	for _, tt := range []struct {
		input, want float64
	}{
		{input: 0, want: 0.1},
		{input: 0.333333333333, want: 0.1},
		{input: 1.0 / 3, want: 0.4},
		{input: 0.5, want: 0.4},
		{input: 2.0 / 3, want: 0.9},
		{input: 1, want: 0.9},
	} {
		if got := fn.apply(tt.input); got != tt.want {
			t.Errorf("discrete(%0.12g) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestComponentTransferLinearUsesSlopeAndIntercept(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncG",
		attrs: map[string]string{"type": "linear", "slope": "0.5", "intercept": "0.2"},
	})
	if err != nil {
		t.Fatalf("parse linear function: %v", err)
	}
	for _, tt := range []struct {
		input, want float64
	}{
		{input: 0, want: 0.2},
		{input: 0.4, want: 0.4},
		{input: 1, want: 0.7},
	} {
		if got := fn.apply(tt.input); math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("linear(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestComponentTransferLinearDefaultsToIdentity(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncG", attrs: map[string]string{"type": "linear"},
	})
	if err != nil {
		t.Fatalf("parse default linear function: %v", err)
	}
	if got := fn.apply(0.37); got != 0.37 {
		t.Fatalf("default linear(0.37) = %v, want 0.37", got)
	}
}

// Consolidated from filter_composite_test.go
// Source: filter_composite_test.go
// Source: filter_composite_test.go
// Source: filter_composite_test.go
// Source: filter_composite_test.go
// Source: filter_composite_test.go
// Source: filter_composite_test.go
// Source: filter_composite_arithmetic_color_space_matrix_chain_test.go
func TestSVGCompositeArithmeticNamedResultChainAcrossFilterColorSpaces(t *testing.T) {
	render := func(interpolation string, omit bool) []byte {
		colorSpace := interpolation
		if omit {
			colorSpace = ""
		}
		filterAttr := ""
		if colorSpace != "" {
			filterAttr = ` color-interpolation-filters="` + colorSpace + `"`
		}
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="5">
			<defs>
				<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="5" primitiveUnits="userSpaceOnUse"` + filterAttr + `>
					<feFlood flood-color="red" flood-opacity="0.5" x="2" y="2" width="1" height="1" result="red"/>
					<feFlood flood-color="blue" flood-opacity="0.5" x="2" y="2" width="1" height="1" result="blue"/>
					<feComposite in="red" in2="blue" operator="arithmetic" k2="1" k3="-1" result="transparent-red"/>
					<feColorMatrix in="transparent-red" type="matrix" values="
						1 0 0 0 0
						0 1 0 0 0
						0 0 1 0 0
						0 0 0 1 0" result="matrix-pass"/>
					<feComposite in="matrix-pass" in2="SourceGraphic" operator="arithmetic" k2="1" k4="0.25"/>
				</filter>
			</defs>
			<rect width="5" height="5" fill="white" filter="url(#f)"/>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 5, Height: 5})
		if err != nil {
			t.Fatalf("Render(%q, omit=%t): %v", interpolation, omit, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	srgb := render("sRGB", false)
	linear := render("linearRGB", false)
	defaultSpace := render("", true)
	if !bytes.Equal(linear, defaultSpace) {
		t.Fatal("omitted color-interpolation-filters must match the SVG default linearRGB")
	}

	pixel := func(pix []byte, x, y int) [4]byte {
		i := (y*5 + x) * 4
		return [4]byte{pix[i], pix[i+1], pix[i+2], pix[i+3]}
	}
	for _, tc := range []struct {
		name string
		pix  []byte
	}{
		{name: "sRGB", pix: srgb},
		{name: "linearRGB", pix: linear},
	} {
		got := pixel(tc.pix, 2, 2)
		if got[3] == 0 || got[0] <= got[1] || got[0] <= got[2] {
			t.Errorf("%s arithmetic -> named result -> identity matrix -> arithmetic pixel = %v, want visible red-dominant output", tc.name, got)
		}
		for y := 0; y < 5; y++ {
			for x := 0; x < 5; x++ {
				if x == 2 && y == 2 {
					continue
				}
				if outside := pixel(tc.pix, x, y); outside[3] != 0 {
					t.Errorf("%s pixel outside the explicit primitive region at (%d,%d) = %v, want transparent", tc.name, x, y, outside)
				}
			}
		}
	}
	if bytes.Equal(srgb, linear) {
		t.Fatal("sRGB and linearRGB arithmetic chains unexpectedly produced identical rasters")
	}
}

// Source: filter_composite_arithmetic_disjoint_input_bounds_render_test.go
func TestSVGCompositeArithmeticNamedInputsWithDisjointBounds(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="2">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="2" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="0" y="0" width="1" height="2" result="left"/>
				<feFlood flood-color="blue" x="4" y="0" width="1" height="2" result="right"/>
				<feComposite in="left" in2="right" operator="arithmetic" k2="1" k3="1" x="0" y="0" width="5" height="2"/>
			</filter>
		</defs>
		<rect width="5" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			got := img.RGBAAt(x, y)
			switch x {
			case 0:
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Errorf("left-only arithmetic input at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case 4:
				if got.B < 240 || got.R > 8 || got.G > 8 || got.A < 240 {
					t.Errorf("right-only arithmetic input at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel between disjoint arithmetic inputs at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_composite_arithmetic_fractional_subregion_render_test.go
func TestSVGCompositeArithmeticConstantHonorsFractionalPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
		<defs>
			<filter id="arithmetic-fractional" filterUnits="userSpaceOnUse"
				x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
				<feFlood flood-color="blue" x="4" y="2" width="1" height="1" result="right"/>
				<feComposite in="left" in2="right" operator="arithmetic"
					k4="0.25" x="1.25" y="0.25" width="2.5" height="1.5"/>
			</filter>
		</defs>
		<rect width="5" height="3" fill="white" filter="url(#arithmetic-fractional)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 3; y++ {
		for x := 0; x < 5; x++ {
			got := img.RGBAAt(x, y)
			// The constant k4 term is independent of either input's
			// disjoint bounds, but remains clipped by the primitive subregion.
			inside := x >= 1 && x < 4 && y >= 0 && y < 2
			if inside {
				for channel, value := range []uint8{got.R, got.G, got.B, got.A} {
					if value < 62 || value > 66 {
						t.Errorf("fractional arithmetic constant channel %d at (%d,%d) = %d, want approximately 64", channel, x, y, value)
					}
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside fractional arithmetic subregion at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_composite_arithmetic_linear_matrix_chain_render_test.go
func TestSVGCompositeArithmeticTransparentRGBSurvivesLinearColorMatrixChain(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="linearRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="red"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="blue"/>
				<feComposite in="red" in2="blue" operator="arithmetic" k2="1" k3="-1" result="zero-alpha"/>
				<feColorMatrix in="zero-alpha" type="matrix" values="
					1 0 0 0 0
					0 1 0 0 0
					0 0 1 0 0
					0 0 0 1 0" result="identity-linear"/>
				<feComposite in="identity-linear" in2="SourceGraphic" operator="arithmetic" k2="1" k4="0.25"/>
			</filter>
		</defs>
		<rect width="3" height="3" fill="white" filter="url(#f)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.A == 0 {
		t.Fatalf("pixel after transparent arithmetic -> linearRGB identity matrix -> arithmetic chain = %#v, want visible output", got)
	}
	if got.R <= got.G || got.R <= got.B {
		t.Errorf("pixel after linearRGB identity matrix chain = %#v, want red contribution to remain dominant", got)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			if x == 1 && y == 1 { continue }
			if outside := img.RGBAAt(x, y); outside.A != 0 {
				t.Errorf("pixel outside primitive region at (%d,%d) = %#v, want transparent", x, y, outside)
			}
		}
	}
}

// Source: filter_composite_arithmetic_matrix_test.go
func TestCompositeFilterSurfacesArithmeticCoefficientMatrix(t *testing.T) {
	tests := []struct {
		name string
		k    [4]float64
		want [4]uint8
	}{
		{name: "k1 product", k: [4]float64{1, 0, 0, 0}, want: [4]uint8{0, 0, 0, 64}},
		{name: "k2 source", k: [4]float64{0, 1, 0, 0}, want: [4]uint8{128, 0, 0, 128}},
		{name: "k3 backdrop", k: [4]float64{0, 0, 1, 0}, want: [4]uint8{0, 0, 128, 128}},
		{name: "k4 constant", k: [4]float64{0, 0, 0, 0.25}, want: [4]uint8{64, 64, 64, 64}},
		{name: "negative result clamps to zero", k: [4]float64{0, 0, 0, -0.5}, want: [4]uint8{}},
		{name: "result above one clamps to one", k: [4]float64{0, 0, 0, 1.5}, want: [4]uint8{255, 255, 255, 255}},
		{name: "all coefficients combined", k: [4]float64{1, -0.5, 0.25, 0.1}, want: [4]uint8{0, 26, 58, 58}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 1, 1))
			backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(source.Pix, []byte{128, 0, 0, 128})
			copy(backdrop.Pix, []byte{0, 0, 128, 128})

			compositeFilterSurfaces(dst, source, backdrop, "arithmetic", tc.k)
			got := [4]uint8{dst.Pix[0], dst.Pix[1], dst.Pix[2], dst.Pix[3]}
			for channel := range tc.want {
				if got[channel] != tc.want[channel] {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got[channel], tc.want[channel], got)
				}
			}
		})
	}
}

// Source: filter_composite_arithmetic_overlap_and_constant_render_test.go
func TestSVGCompositeArithmeticPartiallyOverlappingInputs(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="1">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="1" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="0" y="0" width="3" height="1" result="left"/>
				<feFlood flood-color="blue" x="2" y="0" width="2" height="1" result="right"/>
				<feComposite in="left" in2="right" operator="arithmetic" k2="1" k3="1"/>
			</filter>
		</defs>
		<rect width="4" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 4, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }

	assertNear := func(x int, want [4]uint8) {
		t.Helper()
		got := img.RGBAAt(x, 0)
		values := [4]uint8{got.R, got.G, got.B, got.A}
		for c := range want {
			delta := int(values[c]) - int(want[c])
			if delta < -2 || delta > 2 {
				t.Errorf("pixel x=%d = %v, want approximately %v", x, values, want)
				break
			}
		}
	}
	assertNear(0, [4]uint8{255, 0, 0, 255})
	assertNear(1, [4]uint8{255, 0, 0, 255})
	assertNear(2, [4]uint8{255, 0, 255, 255})
	assertNear(3, [4]uint8{0, 0, 255, 255})
}

func TestSVGCompositeArithmeticK4ConstantAcrossPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="2">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="2" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="0" y="0" width="1" height="2" result="left"/>
				<feFlood flood-color="blue" x="4" y="0" width="1" height="2" result="right"/>
				<feComposite in="left" in2="right" operator="arithmetic" k4="0.25" x="1" y="0" width="3" height="2"/>
			</filter>
		</defs>
		<rect width="5" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 2})
	if err != nil { t.Fatalf("Render() error = %v", err) }

	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			got := img.RGBAAt(x, y)
			if x >= 1 && x <= 3 {
				if got.R < 62 || got.R > 66 || got.G < 62 || got.G > 66 || got.B < 62 || got.B > 66 || got.A < 62 || got.A > 66 {
					t.Errorf("k4 constant pixel (%d,%d) = %#v, want approximately rgba(64,64,64,64)", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside primitive subregion (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_composite_arithmetic_zero_alpha_chain_render_test.go
func TestSVGCompositeArithmeticZeroAlphaNamedResultChain(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="arithmetic-zero-alpha-chain" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="red"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="blue"/>
				<feComposite in="red" in2="blue" operator="arithmetic" k2="1" k3="-1" result="zero-alpha-difference"/>
				<feComposite in="zero-alpha-difference" in2="SourceGraphic" operator="arithmetic" k2="1" k4="0.25"/>
			</filter>
		</defs>
		<rect width="3" height="3" fill="white" filter="url(#arithmetic-zero-alpha-chain)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	got := img.RGBAAt(1, 1)
	if got.A == 0 {
		t.Fatalf("chained arithmetic result = %#v, want visible nonzero-alpha output", got)
	}
	if got.R <= got.G || got.R <= got.B {
		t.Errorf("chained arithmetic result = %#v, want preserved red contribution to exceed green and blue", got)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			if x == 1 && y == 1 {
				continue
			}
			if outside := img.RGBAAt(x, y); outside.A != 0 {
				t.Errorf("pixel outside named-result region at (%d,%d) = %#v, want transparent", x, y, outside)
			}
		}
	}
}

// Source: filter_composite_blend_chained_named_subregions_render_test.go
func TestSVGFilterCompositeThenBlendPreservesChainedNamedInputSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="1">
		<defs>
			<filter id="composite-blend-chain" filterUnits="userSpaceOnUse"
				x="0" y="0" width="7" height="1" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="0" y="0" width="2" height="1" result="left"/>
				<feFlood flood-color="blue" x="5" y="0" width="2" height="1" result="right"/>
				<feComposite in="left" in2="right" operator="over" result="combined"/>
				<feBlend in="combined" in2="right" mode="screen"/>
			</filter>
		</defs>
		<rect width="7" height="1" fill="white" filter="url(#composite-blend-chain)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 7, Height: 1})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for x := 0; x < 7; x++ {
		got := img.RGBAAt(x, 0)
		switch {
		case x < 2:
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("left chained input at x=%d = %#v, want opaque red", x, got)
			}
		case x >= 5:
			if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
				t.Errorf("right chained input at x=%d = %#v, want opaque blue", x, got)
			}
		default:
			if got.A != 0 {
				t.Errorf("gap between named input subregions at x=%d = %#v, want transparent", x, got)
			}
		}
	}
}

// Source: filter_composite_coefficient_parser_test.go
func TestParseCompositeCoefficientSVGNumberGrammar(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want float64
	}{
		{name: "omitted defaults to zero", raw: "", want: 0},
		{name: "integer", raw: "2", want: 2},
		{name: "signed decimal with exponent", raw: " -1.25e+2 ", want: -125},
		{name: "leading decimal point", raw: ".5", want: 0.5},
		{name: "trailing decimal point", raw: "1.", want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseCompositeCoefficient(tc.raw)
			if err != nil {
				t.Fatalf("parseCompositeCoefficient(%q): %v", tc.raw, err)
			}
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestParseCompositeCoefficientRejectsNonSVGNumbers(t *testing.T) {
	for _, raw := range []string{
		"0x1p2", "NaN", "Inf", "-Inf", "1e", "1px", "1 2", "１２",
	} {
		t.Run(raw, func(t *testing.T) {
			if got, err := parseCompositeCoefficient(raw); err == nil {
				t.Errorf("parseCompositeCoefficient(%q) = %v, want error", raw, got)
			}
		})
	}
}

// Source: filter_composite_color_interpolation_render_test.go
func TestSVGCompositeArithmeticHonorsFilterColorInterpolation(t *testing.T) {
	tests := []struct {
		name string
		colorSpace string
		want uint8
	}{
		{name: "explicit-sRGB", colorSpace: "sRGB", want: 64},
		{name: "explicit-linearRGB", colorSpace: "linearRGB", want: 92},
		{name: "default-linearRGB", colorSpace: "", want: 92},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			colorInterpolation := ""
			if tc.colorSpace != "" {
				colorInterpolation = ` color-interpolation-filters="` + tc.colorSpace + `"`
			}
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="2" height="2" primitiveUnits="userSpaceOnUse"` + colorInterpolation + `>
						<feFlood flood-color="#808080" result="gray"/>
						<feFlood flood-color="black" result="black"/>
						<feComposite in="gray" in2="black" operator="arithmetic" k2="0.5" k3="0.5"/>
					</filter>
				</defs>
				<rect width="2" height="2" fill="white" filter="url(#f)"/>
			</svg>`

			img, err := Render([]byte(source), Options{Width: 2, Height: 2})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := img.RGBAAt(0, 0)
			if got.A < 250 {
				t.Fatalf("pixel alpha = %d, want opaque arithmetic output", got.A)
			}
			for channel, value := range []uint8{got.R, got.G, got.B} {
				delta := int(value) - int(tc.want)
				if delta < -2 || delta > 2 {
					t.Errorf("channel %d = %d, want approximately %d for %s", channel, value, tc.want, tc.name)
				}
			}
		})
	}
}

// Source: filter_composite_default_input_region_render_test.go
func TestSVGCompositeDefaultSubregionUnionsNamedInputRegions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
		<defs>
			<filter id="composite-default-input-union" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="2" result="right"/>
				<feComposite in="left" in2="right" operator="over"/>
			</filter>
		</defs>
		<rect width="9" height="4" fill="white" filter="url(#composite-default-input-union)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 9, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case x >= 1 && x < 3 && y >= 1 && y < 3:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("first composite input at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case x >= 6 && x < 8 && y >= 1 && y < 3:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("second composite input at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside composite input union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_composite_default_inputs_render_test.go
func TestSVGCompositeDefaultInputsUseSourceGraphicAndPreviousResult(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
		<defs>
			<filter id="composite-default-inputs" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="blue" x="1" y="1" width="2" height="1" result="previous"/>
				<feComposite operator="in"/>
			</filter>
		</defs>
		<rect width="4" height="3" fill="red" filter="url(#composite-default-inputs)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 4, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 1 && x < 3 {
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("default-input intersection at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("pixel outside default-input intersection at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_composite_default_test.go
func TestSVGFilterCompositeDefaultOperatorMatchesOver(t *testing.T) {
	render := func(operator string) []byte {
		t.Helper()
		operatorAttribute := ""
		if operator != "" {
			operatorAttribute = ` operator="` + operator + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
				<feComposite in="SourceGraphic" in2="backdrop"` + operatorAttribute + `/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(operator=%q): %v", operator, err)
		}
		return img.Pix
	}

	omitted := render("")
	explicit := render("over")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted feComposite operator must render identically to operator=\"over\"")
	}
}

func TestSVGFilterCompositeArithmeticDefaultsCoefficientsToZero(t *testing.T) {
	render := func(coefficients string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
				<feComposite in="SourceGraphic" in2="backdrop" operator="arithmetic" ` + coefficients + `/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(coefficients=%q): %v", coefficients, err)
		}
		return img.Pix
	}

	omitted := render("")
	explicit := render(`k1="0" k2="0" k3="0" k4="0"`)
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted arithmetic coefficients must default to zero")
	}
}

func TestSVGFilterCompositeDefaultInputMatchesSourceGraphic(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inputAttribute := ""
		if input != "" {
			inputAttribute = ` in="` + input + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feComposite` + inputAttribute + ` in2="SourceGraphic"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(input=%q): %v", input, err)
		}
		return img.Pix
	}

	omitted := render("")
	explicit := render("SourceGraphic")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted first-primitive feComposite in must default to SourceGraphic")
	}
}

func TestSVGFilterCompositeRequiresSecondInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feComposite operator="over"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	if _, err := Render(source, opts); err == nil {
		t.Fatal("feComposite without required in2 must be rejected")
	}
}

func TestSVGFilterCompositeDefaultInputUsesPreviousPrimitiveResult(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inputAttribute := ""
		if input != "" {
			inputAttribute = ` in="` + input + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
				<feComposite` + inputAttribute + ` in2="SourceGraphic"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(input=%q): %v", input, err)
		}
		return img.Pix
	}

	omitted := render("")
	explicit := render("backdrop")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted feComposite in after a primitive must default to its previous result")
	}
}

func TestSVGFilterCompositeArithmeticAcceptsLargeFiniteCoefficients(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f">
			<feComposite in="SourceGraphic" in2="SourceGraphic" operator="arithmetic" k4="20"/>
		</filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	if _, err := Render(source, opts); err != nil {
		t.Fatalf("finite arithmetic coefficient outside an arbitrary implementation range must be accepted: %v", err)
	}
}

func TestSVGFilterCompositeArithmeticRejectsNonFiniteCoefficients(t *testing.T) {
	for _, coefficient := range []string{"NaN", "Inf", "-Inf"} {
		t.Run(coefficient, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><filter id="f">
					<feComposite in="SourceGraphic" in2="SourceGraphic" operator="arithmetic" k1="` + coefficient + `"/>
				</filter></defs>
				<rect width="8" height="8" fill="red" filter="url(#f)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			if _, err := Render(source, opts); err == nil {
				t.Fatalf("non-finite arithmetic coefficient %q must be rejected", coefficient)
			}
		})
	}
}

func TestSVGFilterCompositeLighterOperatorIsAccepted(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f">
			<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
			<feComposite in="SourceGraphic" in2="backdrop" operator="lighter"/>
		</filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	if _, err := Render(source, opts); err != nil {
		t.Fatalf("SVG2 feComposite operator=lighter must be accepted: %v", err)
	}
}

// Source: filter_composite_disjoint_alpha_render_test.go
func TestSVGCompositePorterDuffPartiallyTransparentDisjointInputs(t *testing.T) {
	tests := []struct {
		operator       string
		sourceVisible  bool
		backdropVisible bool
	}{
		{operator: "over", sourceVisible: true, backdropVisible: true},
		{operator: "in"},
		{operator: "out", sourceVisible: true},
		{operator: "atop", backdropVisible: true},
		{operator: "xor", sourceVisible: true, backdropVisible: true},
		{operator: "lighter", sourceVisible: true, backdropVisible: true},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="2" height="2" result="source"/>
						<feFlood flood-color="blue" flood-opacity="0.25" x="6" y="1" width="2" height="2" result="backdrop"/>
						<feComposite in="source" in2="backdrop" operator="` + tc.operator + `"/>
					</filter>
				</defs>
				<rect width="9" height="4" fill="white" filter="url(#f)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 9, Height: 4})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			for y := 0; y < 4; y++ {
				for x := 0; x < 9; x++ {
					got := img.RGBAAt(x, y)
					switch {
					case y >= 1 && y < 3 && x >= 1 && x < 3:
						if tc.sourceVisible {
							if got.R < 124 || got.R > 132 || got.G > 3 || got.B > 3 || got.A < 124 || got.A > 132 {
								t.Errorf("source-only pixel at (%d,%d) = %#v, want half-alpha red", x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("source-only pixel at (%d,%d) = %#v, want transparent", x, y, got)
						}
					case y >= 1 && y < 3 && x >= 6 && x < 8:
						if tc.backdropVisible {
							if got.B < 60 || got.B > 68 || got.R > 3 || got.G > 3 || got.A < 60 || got.A > 68 {
								t.Errorf("backdrop-only pixel at (%d,%d) = %#v, want quarter-alpha blue", x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("backdrop-only pixel at (%d,%d) = %#v, want transparent", x, y, got)
						}
					default:
						if got.A != 0 {
							t.Errorf("pixel outside disjoint input regions at (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			}
		})
	}
}

// Source: filter_composite_disjoint_porter_duff_render_test.go
func TestSVGCompositePorterDuffOperatorsOnDisjointInputRegions(t *testing.T) {
	tests := []struct {
		operator string
		left     bool
		right    bool
	}{
		{operator: "over", left: true, right: true},
		{operator: "in"},
		{operator: "out", left: true},
		{operator: "atop", right: true},
		{operator: "xor", left: true, right: true},
		{operator: "lighter", left: true, right: true},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
						<feFlood flood-color="blue" x="6" y="1" width="2" height="2" result="right"/>
						<feComposite in="left" in2="right" operator="` + tc.operator + `"/>
					</filter>
				</defs>
				<rect width="9" height="4" fill="white" filter="url(#f)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 9, Height: 4})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 9; x++ {
					got := img.RGBAAt(x, y)
					switch {
					case y == 1 || y == 2:
						if x >= 1 && x < 3 {
							if tc.left {
								if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
									t.Errorf("left output at (%d,%d) = %#v, want opaque red", x, y, got)
								}
							} else if got.A != 0 {
								t.Errorf("left output at (%d,%d) = %#v, want transparent", x, y, got)
							}
						} else if x >= 6 && x < 8 {
							if tc.right {
								if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
									t.Errorf("right output at (%d,%d) = %#v, want opaque blue", x, y, got)
								}
							} else if got.A != 0 {
								t.Errorf("right output at (%d,%d) = %#v, want transparent", x, y, got)
							}
						} else if got.A != 0 {
							t.Errorf("outside output at (%d,%d) = %#v, want transparent", x, y, got)
						}
					default:
						if got.A != 0 {
							t.Errorf("outside output at (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
				}
			}
		})
	}
}

// Source: filter_composite_filter_region_clip_render_test.go
func TestSVGCompositeInputUnionIsClippedToFilterRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
		<defs>
			<filter id="composite-filter-clip" filterUnits="userSpaceOnUse" x="1" y="0" width="2" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="0" y="1" width="2" height="1" result="left"/>
				<feFlood flood-color="blue" x="2" y="1" width="2" height="1" result="right"/>
				<feComposite in="left" in2="right" operator="over"/>
			</filter>
		</defs>
		<rect width="5" height="3" fill="white" filter="url(#composite-filter-clip)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 5, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 3; y++ {
		for x := 0; x < 5; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x == 1:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("left clipped pixel = %#v, want opaque red", got)
				}
			case y == 1 && x == 2:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("right clipped pixel = %#v, want opaque blue", got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside filter region at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_composite_first_primitive_defaults_render_test.go
func TestSVGCompositeFirstPrimitiveDefaultsBothInputsToSourceGraphic(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
		<defs>
			<filter id="first-composite-defaults" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feComposite operator="in"/>
			</filter>
		</defs>
		<rect x="1" y="1" width="2" height="1" fill="red" filter="url(#first-composite-defaults)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 4, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 1 && x < 3 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("first primitive default intersection at (%d,%d) = %#v, want opaque red SourceGraphic", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("pixel outside SourceGraphic at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_composite_input_region_render_test.go
func TestSVGCompositeArithmeticUnionsDisjointInputRegions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
		<defs>
			<filter id="composite-input-union" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="2" result="right"/>
				<feComposite in2="left" operator="arithmetic" k2="1" k3="1"/>
			</filter>
		</defs>
		<rect width="9" height="4" fill="white" filter="url(#composite-input-union)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 9, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case x >= 1 && x < 3 && y >= 1 && y < 3:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("left composite input at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case x >= 6 && x < 8 && y >= 1 && y < 3:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("current composite input at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside composite input union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_composite_input_region_test.go
func TestFilterPrimitiveInputRegionCompositeUnionsBothInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 100)
	sourceRegion := image.Rect(5, 10, 20, 30)
	backdropRegion := image.Rect(60, 65, 80, 90)
	named := map[string]image.Rectangle{
		"sourceResult":   sourceRegion,
		"backdropResult": backdropRegion,
	}
	primitive := &svgNode{
		name: "feComposite",
		attrs: map[string]string{
			"in":   "sourceResult",
			"in2":  "backdropResult",
		},
	}

	got := filterPrimitiveInputRegion(primitive, image.Rect(0, 0, 1, 1), filterRegion, named)
	want := sourceRegion.Union(backdropRegion)
	if got != want {
		t.Fatalf("composite input region = %v, want union %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionCompositeDefaultInputUnionsCurrentAndIn2(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 100)
	currentRegion := image.Rect(10, 15, 25, 35)
	backdropRegion := image.Rect(65, 70, 85, 95)
	primitive := &svgNode{
		name: "feComposite",
		attrs: map[string]string{"in2": "backdropResult"},
	}

	got := filterPrimitiveInputRegion(primitive, currentRegion, filterRegion, map[string]image.Rectangle{
		"backdropResult": backdropRegion,
	})
	want := currentRegion.Union(backdropRegion)
	if got != want {
		t.Fatalf("composite input region = %v, want union %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionCompositeClipsUnionToFilterRegion(t *testing.T) {
	filterRegion := image.Rect(0, 0, 50, 50)
	sourceRegion := image.Rect(10, 10, 70, 70)
	backdropRegion := image.Rect(40, 40, 80, 80)
	primitive := &svgNode{
		name: "feComposite",
		attrs: map[string]string{"in": "sourceResult", "in2": "backdropResult"},
	}

	got := filterPrimitiveInputRegion(primitive, image.Rectangle{}, filterRegion, map[string]image.Rectangle{
		"sourceResult":   sourceRegion,
		"backdropResult": backdropRegion,
	})
	want := sourceRegion.Union(backdropRegion).Intersect(filterRegion)
	if got != want {
		t.Fatalf("composite input region = %v, want clipped union %v", got, want)
	}
}

func TestFilterPrimitiveInputRegionCompositePreservesEmptyNamedInput(t *testing.T) {
	filterRegion := image.Rect(0, 0, 100, 100)
	currentRegion := image.Rect(10, 10, 30, 30)
	primitive := &svgNode{
		name: "feComposite",
		attrs: map[string]string{"in": "emptyResult"},
	}

	got := filterPrimitiveInputRegion(primitive, currentRegion, filterRegion, map[string]image.Rectangle{
		"emptyResult": {},
	})
	if !got.Empty() {
		t.Fatalf("composite input region = %v, want empty named-result region", got)
	}
}

// Source: filter_composite_named_input_union_subregion_render_test.go
// A two-input primitive with no explicit subregion inherits the union of
// both named input subregions, not merely the current (second) input region.
func TestSVGFilterCompositeDefaultSubregionUnionsNamedInputs(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="3">
		<defs>
			<filter id="two-input-union" filterUnits="userSpaceOnUse"
				x="0" y="0" width="9" height="3" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="1" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="1" result="right"/>
				<feComposite in="left" in2="right" operator="over"/>
			</filter>
		</defs>
		<rect width="9" height="3" fill="white" filter="url(#two-input-union)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x >= 1 && x < 3:
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Errorf("left input pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case y == 1 && x >= 6 && x < 8:
				if got.B < 240 || got.R > 8 || got.G > 8 || got.A < 240 {
					t.Errorf("right input pixel (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside union of input subregions (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_composite_omitted_in2_previous_result_render_test.go
func TestSVGCompositeOmittedIn2UsesPreviousPrimitiveResult(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
		<defs><filter id="omitted-in2" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="blue" x="1" y="1" width="2" height="1" result="backdrop"/>
			<feComposite in="SourceGraphic" operator="in"/>
		</filter></defs>
		<rect width="4" height="3" fill="red" filter="url(#omitted-in2)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 4, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 1 && x < 3 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("pixel (%d,%d) = %#v, want opaque red SourceGraphic clipped by previous blue result", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside previous-result region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_composite_omitted_inputs_arithmetic_lighter_render_test.go
func TestSVGCompositeOmittedInputsArithmeticAndLighter(t *testing.T) {
	tests := []struct {
		name      string
		operator  string
		coeffs    string
		inside    [4]uint8
		outside   [4]uint8
	}{
		{
			name: "arithmetic-uses-default-source-and-previous-result",
			operator: "arithmetic",
			coeffs: ` k3="1"`,
			inside: [4]uint8{0, 0, 255, 255},
			outside: [4]uint8{},
		},
		{
			name: "lighter-adds-default-source-and-previous-result",
			operator: "lighter",
			inside: [4]uint8{255, 0, 255, 255},
			outside: [4]uint8{255, 0, 0, 255},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
				<defs><filter id="default-inputs" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feFlood flood-color="blue" x="1" y="1" width="2" height="1" result="backdrop"/>
					<feComposite operator="` + tc.operator + `"` + tc.coeffs + `/>
				</filter></defs>
				<rect width="4" height="3" fill="red" filter="url(#default-inputs)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 4, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			for y := 0; y < 3; y++ {
				for x := 0; x < 4; x++ {
					got := img.RGBAAt(x, y)
					want := tc.outside
					if y == 1 && x >= 1 && x < 3 {
						want = tc.inside
					}
					actual := [4]uint8{got.R, got.G, got.B, got.A}
					for channel, expected := range want {
						delta := int(actual[channel]) - int(expected)
						if delta < -2 || delta > 2 {
							t.Errorf("pixel (%d,%d) = %v, want %v", x, y, actual, want)
							break
						}
					}
				}
			}
		})
	}
}

// Source: filter_composite_omitted_inputs_porter_duff_render_test.go
func TestSVGCompositeOmittedInputsAcrossPorterDuffOperators(t *testing.T) {
	tests := []struct {
		operator string
		inside   bool
		outside  bool
	}{
		{operator: "over", inside: true, outside: true},
		{operator: "in", inside: true, outside: false},
		{operator: "out", inside: false, outside: true},
		{operator: "atop", inside: true, outside: false},
		{operator: "xor", inside: false, outside: true},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
				<defs><filter id="omitted-inputs" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feFlood flood-color="blue" x="1" y="1" width="2" height="1" result="backdrop"/>
					<feComposite operator="` + tc.operator + `"/>
				</filter></defs>
				<rect width="4" height="3" fill="red" filter="url(#omitted-inputs)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 4, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 3; y++ {
				for x := 0; x < 4; x++ {
					got := img.RGBAAt(x, y)
					inside := y == 1 && x >= 1 && x < 3
					wantVisible := (inside && tc.inside) || (!inside && tc.outside)
					if wantVisible {
						if got.A < 240 {
							t.Errorf("pixel (%d,%d) = %#v, want visible output", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("pixel (%d,%d) = %#v, want transparent output", x, y, got)
					}
				}
			}
		})
	}
}

// Source: filter_composite_operator_contract_test.go
func TestSVGCompositeAcceptsFilterEffectsOperators(t *testing.T) {
	for _, operator := range []string{"over", "in", "out", "atop", "xor", "arithmetic"} {
		t.Run(operator, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<defs><filter id="f">
					<feFlood flood-color="red" result="a"/>
					<feFlood flood-color="blue" result="b"/>
					<feComposite in="a" in2="b" operator="` + operator + `"/>
				</filter></defs>
				<rect width="2" height="2" fill="white" filter="url(#f)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 2, 2
			if _, err := Render(source, opts); err != nil {
				t.Fatalf("SVG 1.1 feComposite operator %q was rejected: %v", operator, err)
			}
		})
	}
}

func TestSVG2CompositeLighterOperatorIsAccepted(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs><filter id="f">
			<feFlood flood-color="red" result="a"/>
			<feFlood flood-color="blue" result="b"/>
			<feComposite in="a" in2="b" operator="lighter"/>
		</filter></defs>
		<rect width="2" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render(source, opts); err != nil {
		t.Fatalf("SVG 2 feComposite operator lighter was rejected: %v", err)
	}
}

func TestSVGCompositeRejectsUnknownOperator(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs><filter id="f"><feComposite in="SourceGraphic" in2="SourceGraphic" operator="plus"/></filter></defs>
		<rect width="2" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render(source, opts); err == nil {
		t.Fatal("unknown feComposite operator must be rejected")
	}
}

func TestSVGCompositeIgnoresArithmeticCoefficientsForOtherOperators(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs><filter id="f">
			<feComposite in="SourceGraphic" in2="SourceGraphic" operator="over" k1="not-a-number"/>
		</filter></defs>
		<rect width="2" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render(source, opts); err != nil {
		t.Fatalf("k1 is not applicable when operator is not arithmetic: %v", err)
	}
}

// Source: filter_composite_operator_matrix_test.go
func TestCompositeFilterSurfacesPorterDuffOperators(t *testing.T) {
	tests := []struct {
		operator string
		want     [4]uint8
	}{
		{operator: "over", want: [4]uint8{128, 0, 64, 192}},
		{operator: "in", want: [4]uint8{64, 0, 0, 64}},
		{operator: "out", want: [4]uint8{64, 0, 0, 64}},
		{operator: "atop", want: [4]uint8{64, 0, 64, 128}},
		{operator: "xor", want: [4]uint8{64, 0, 64, 128}},
		{operator: "lighter", want: [4]uint8{128, 0, 128, 255}},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 1, 1))
			backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(source.Pix, []byte{128, 0, 0, 128})
			copy(backdrop.Pix, []byte{0, 0, 128, 128})

			compositeFilterSurfaces(dst, source, backdrop, tc.operator, [4]float64{})
			got := [4]uint8{dst.Pix[0], dst.Pix[1], dst.Pix[2], dst.Pix[3]}
			for channel := range tc.want {
				if got[channel] != tc.want[channel] {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got[channel], tc.want[channel], got)
				}
			}
		})
	}
}

func TestCompositeFilterSurfacesArithmeticComponentFormula(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(source.Pix, []byte{128, 0, 0, 128})
	copy(backdrop.Pix, []byte{0, 0, 128, 128})

	// k2=1 and k3=1 produce the component-wise sum A+B; alpha is
	// independently clamped to the valid channel range.
	compositeFilterSurfaces(dst, source, backdrop, "arithmetic", [4]float64{0, 1, 1, 0})
	want := [4]uint8{128, 0, 128, 255}
	got := [4]uint8{dst.Pix[0], dst.Pix[1], dst.Pix[2], dst.Pix[3]}
	for channel := range want {
		if got[channel] != want[channel] {
			t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got[channel], want[channel], got)
		}
	}
}


func TestCompositeFilterSurfacesPorterDuffUnequalAlphaMatrix(t *testing.T) {
	operators := []struct {
		name string
		fa float64
		fb float64
	}{
		{name: "over", fa: 1, fb: 1 - 64.0/255},
		{name: "in", fa: 128.0/255, fb: 0},
		{name: "out", fa: 1 - 128.0/255, fb: 0},
		{name: "atop", fa: 128.0/255, fb: 1 - 64.0/255},
		{name: "xor", fa: 1 - 128.0/255, fb: 1 - 64.0/255},
		{name: "lighter", fa: 1, fb: 1},
	}
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(source.Pix, []byte{51, 26, 13, 64}) // premultiplied source, alpha ~= 0.25
	copy(backdrop.Pix, []byte{26, 51, 77, 128}) // premultiplied backdrop, alpha ~= 0.5

	for _, operator := range operators {
		t.Run(operator.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			compositeFilterSurfaces(dst, source, backdrop, operator.name, [4]float64{})
			for channel := 0; channel < 4; channel++ {
				want := filterByte(operator.fa*float64(source.Pix[channel]) + operator.fb*float64(backdrop.Pix[channel]))
				if got := dst.Pix[channel]; got != want {
					t.Errorf("channel %d = %d, want %d", channel, got, want)
				}
			}
		})
	}
}

func TestCompositeFilterSurfacesArithmeticClampsEachChannel(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(source.Pix, []byte{64, 32, 16, 128})
	copy(backdrop.Pix, []byte{16, 48, 64, 128})

	cases := []struct {
		name string
		k [4]float64
	}{
		{name: "product", k: [4]float64{1, 0, 0, 0}},
		{name: "weighted", k: [4]float64{0, 0.5, 0.25, 0.1}},
		{name: "negative-clamp", k: [4]float64{0, -2, 0, 0}},
		{name: "upper-clamp", k: [4]float64{0, 0, 0, 2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			compositeFilterSurfaces(dst, source, backdrop, "arithmetic", tc.k)
			for channel := 0; channel < 4; channel++ {
				i1 := float64(source.Pix[channel]) / 255
				i2 := float64(backdrop.Pix[channel]) / 255
				value := tc.k[0]*i1*i2 + tc.k[1]*i1 + tc.k[2]*i2 + tc.k[3]
				want := filterByte(value * 255)
				if got := dst.Pix[channel]; got != want {
					t.Errorf("channel %d = %d, want %d (formula result %g)", channel, got, want, value)
				}
			}
		})
	}
}

func TestParseCompositeCoefficientSVGNumberGrammarFromfiltercompositeoperatormatrixtestgo(t *testing.T) {
	valid := []struct { raw string; want float64 }{
		{"", 0}, {"  +1.25  ", 1.25}, {"-.5", -0.5}, {"2e-2", 0.02}, {"+3E1", 30},
	}
	for _, tc := range valid {
		t.Run("valid/"+tc.raw, func(t *testing.T) {
			got, err := parseCompositeCoefficient(tc.raw)
			if err != nil { t.Fatalf("parseCompositeCoefficient(%q) error = %v", tc.raw, err) }
			if got != tc.want { t.Errorf("got %g, want %g", got, tc.want) }
		})
	}
	for _, raw := range []string{"NaN", "Inf", "0x1p2", "1e", "1,2", "1px", "1 2"} {
		t.Run("invalid/"+raw, func(t *testing.T) {
			if _, err := parseCompositeCoefficient(raw); err == nil {
				t.Errorf("parseCompositeCoefficient(%q) unexpectedly succeeded", raw)
			}
		})
	}
}

// Source: filter_composite_overlap_alpha_render_test.go
func TestSVGCompositePorterDuffPartiallyTransparentOverlap(t *testing.T) {
	tests := []struct {
		operator string
		sourceOnly [4]uint8
		overlap [4]uint8
		backdropOnly [4]uint8
	}{
		{operator: "over", sourceOnly: [4]uint8{128, 0, 0, 128}, overlap: [4]uint8{128, 0, 32, 160}, backdropOnly: [4]uint8{0, 0, 64, 64}},
		{operator: "in", overlap: [4]uint8{32, 0, 0, 32}},
		{operator: "out", sourceOnly: [4]uint8{128, 0, 0, 128}, overlap: [4]uint8{96, 0, 0, 96}},
		{operator: "atop", overlap: [4]uint8{32, 0, 32, 64}, backdropOnly: [4]uint8{0, 0, 64, 64}},
		{operator: "xor", sourceOnly: [4]uint8{128, 0, 0, 128}, overlap: [4]uint8{96, 0, 32, 128}, backdropOnly: [4]uint8{0, 0, 64, 64}},
		{operator: "lighter", sourceOnly: [4]uint8{128, 0, 0, 128}, overlap: [4]uint8{128, 0, 64, 192}, backdropOnly: [4]uint8{0, 0, 64, 64}},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="2" height="1" result="source"/>
						<feFlood flood-color="blue" flood-opacity="0.25" x="2" y="1" width="2" height="1" result="backdrop"/>
						<feComposite in="source" in2="backdrop" operator="` + tc.operator + `"/>
					</filter>
				</defs>
				<rect width="5" height="3" fill="white" filter="url(#f)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 5, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			assertPixel := func(x int, want [4]uint8, region string) {
				t.Helper()
				got := img.RGBAAt(x, 1)
				actual := [4]uint8{got.R, got.G, got.B, got.A}
				for channel := range want {
					delta := int(actual[channel]) - int(want[channel])
					if delta < -2 || delta > 2 {
						t.Errorf("%s pixel at x=%d = %v, want %v (channel %d)", region, x, actual, want, channel)
						return
					}
				}
			}
			assertPixel(1, tc.sourceOnly, "source-only")
			assertPixel(2, tc.overlap, "overlap")
			assertPixel(3, tc.backdropOnly, "backdrop-only")
			for y := 0; y < 3; y++ {
				for x := 0; x < 5; x++ {
					if y == 1 && x >= 1 && x <= 3 {
						continue
					}
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Errorf("pixel outside input regions at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}

// Source: filter_composite_partial_allocation_cleanup_test.go
func TestSVGFilterCompositeReleasesBothLinearInputsWhenOutputAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic", "operator": "over",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red",
	}}
	budget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels - 12,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"composite": filter}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feComposite error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after failed composite output allocation = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed composite = %v, want empty", budget.filterStack)
	}

	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite"); err != nil {
		t.Fatalf("sRGB feComposite retry = %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after composite retry = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after composite retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("composite retry output pixel = %#v, want opaque red", got)
	}
}

// Source: filter_composite_pixel_test.go
func TestSVGFilterCompositePorterDuffOperators(t *testing.T) {
	tests := []struct {
		name string
		op   string
		want [4]uint8
	}{
		{name: "over", op: "over", want: [4]uint8{64, 32, 0, 192}},
		{name: "in", op: "in", want: [4]uint8{32, 0, 0, 64}},
		{name: "out", op: "out", want: [4]uint8{32, 0, 0, 64}},
		{name: "atop", op: "atop", want: [4]uint8{32, 32, 0, 128}},
		{name: "xor", op: "xor", want: [4]uint8{32, 32, 0, 64}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			// Both inputs use valid premultiplied-alpha pixel values.
			a.Pix = []uint8{64, 0, 0, 128}
			b.Pix = []uint8{0, 64, 0, 128}

			compositeFilterSurfaces(dst, a, b, tt.op, [4]float64{})
			for channel, want := range tt.want {
				if got := dst.Pix[channel]; got != want {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got, want, dst.Pix)
				}
			}
		})
	}
}

func TestSVGFilterCompositeArithmeticClampsComponents(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	a.Pix = []uint8{64, 0, 0, 128}
	b.Pix = []uint8{0, 64, 0, 128}

	compositeFilterSurfaces(dst, a, b, "arithmetic", [4]float64{0, 0, 0, 2})
	want := [4]uint8{255, 255, 255, 255}
	for channel, expected := range want {
		if got := dst.Pix[channel]; got != expected {
			t.Errorf("channel %d = %d, want clamped value %d (pixel %v)", channel, got, expected, dst.Pix)
		}
	}
}

func TestSVGFilterCompositeOverPreservesNonOverlappingInputPixels(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(1, 0, 2, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	a.Pix = []uint8{255, 0, 0, 255}
	b.Pix = []uint8{0, 0, 255, 255}

	compositeFilterSurfaces(dst, a, b, "over", [4]float64{})
	want := [8]uint8{255, 0, 0, 255, 0, 0, 255, 255}
	for i, expected := range want {
		if got := dst.Pix[i]; got != expected {
			t.Errorf("pixel byte %d = %d, want %d (pixels %v)", i, got, expected, dst.Pix)
		}
	}
}

func TestSVGFilterCompositeArithmeticClampsNegativeComponents(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	a.Pix = []uint8{64, 0, 0, 128}
	b.Pix = []uint8{0, 64, 0, 128}

	compositeFilterSurfaces(dst, a, b, "arithmetic", [4]float64{0, 0, 0, -1})
	want := [4]uint8{0, 0, 0, 0}
	for channel, expected := range want {
		if got := dst.Pix[channel]; got != expected {
			t.Errorf("channel %d = %d, want lower-clamped value %d (pixel %v)", channel, got, expected, dst.Pix)
		}
	}
}

func TestSVGFilterCompositeArithmeticClampsChannelsIndependently(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	a.Pix = []uint8{64, 0, 0, 128}
	b.Pix = []uint8{0, 64, 0, 128}

	// The arithmetic result is component-wise: RGB may exceed alpha.
	compositeFilterSurfaces(dst, a, b, "arithmetic", [4]float64{0, -1, 0, 0.5})
	want := [4]uint8{64, 128, 128, 0}
	for channel, expected := range want {
		if got := dst.Pix[channel]; got != expected {
			t.Errorf("channel %d = %d, want independently clamped value %d (pixel %v)", channel, got, expected, dst.Pix)
		}
	}
}

func TestSVGFilterCompositePorterDuffTransparentOpaqueBoundaries(t *testing.T) {
	tests := []struct {
		name string
		op   string
		src  [4]uint8
		dst  [4]uint8
		want [4]uint8
	}{
		{name: "transparent-source-over-opaque-destination", op: "over", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{0, 0, 255, 255}},
		{name: "transparent-source-in-opaque-destination", op: "in", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{}},
		{name: "transparent-source-out-opaque-destination", op: "out", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{}},
		{name: "transparent-source-atop-opaque-destination", op: "atop", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{0, 0, 255, 255}},
		{name: "transparent-source-xor-opaque-destination", op: "xor", src: [4]uint8{}, dst: [4]uint8{0, 0, 255, 255}, want: [4]uint8{0, 0, 255, 255}},
		{name: "opaque-source-over-transparent-destination", op: "over", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{255, 0, 0, 255}},
		{name: "opaque-source-in-transparent-destination", op: "in", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{}},
		{name: "opaque-source-out-transparent-destination", op: "out", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{255, 0, 0, 255}},
		{name: "opaque-source-atop-transparent-destination", op: "atop", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{}},
		{name: "opaque-source-xor-transparent-destination", op: "xor", src: [4]uint8{255, 0, 0, 255}, dst: [4]uint8{}, want: [4]uint8{255, 0, 0, 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			out := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(a.Pix, tt.src[:])
			copy(b.Pix, tt.dst[:])
			compositeFilterSurfaces(out, a, b, tt.op, [4]float64{})
			for channel, expected := range tt.want {
				if got := out.Pix[channel]; got != expected {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got, expected, out.Pix)
				}
			}
		})
	}
}

func TestSVGFilterCompositeLighterAddsPremultipliedChannels(t *testing.T) {
	tests := []struct {
		name string
		src  [4]uint8
		dst  [4]uint8
		want [4]uint8
	}{
		{name: "unsaturated", src: [4]uint8{64, 0, 0, 64}, dst: [4]uint8{0, 64, 0, 64}, want: [4]uint8{64, 64, 0, 128}},
		{name: "saturated", src: [4]uint8{200, 0, 0, 200}, dst: [4]uint8{100, 50, 0, 100}, want: [4]uint8{255, 50, 0, 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			out := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(a.Pix, tt.src[:])
			copy(b.Pix, tt.dst[:])
			compositeFilterSurfaces(out, a, b, "lighter", [4]float64{})
			for channel, expected := range tt.want {
				if got := out.Pix[channel]; got != expected {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got, expected, out.Pix)
				}
			}
		})
	}
}

// Source: filter_composite_porter_duff_named_chain_render_test.go
func TestSVGCompositeDefaultOverAndPorterDuffNamedResultChain(t *testing.T) {
	tests := []struct {
		name     string
		operator string
		want     [4]uint8
	}{
		{name: "default-over", operator: "", want: [4]uint8{128, 0, 32, 160}},
		{name: "explicit-over-chain", operator: "over", want: [4]uint8{128, 0, 32, 160}},
		{name: "xor-chain", operator: "xor", want: [4]uint8{96, 0, 32, 128}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			operatorAttribute := ""
			if tc.operator != "" {
				operatorAttribute = ` operator="` + tc.operator + `"`
			}
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
				<defs>
					<filter id="porter-duff-chain" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="source"/>
						<feFlood flood-color="blue" flood-opacity="0.25" x="1" y="1" width="1" height="1" result="backdrop"/>
						<feFlood flood-color="white" flood-opacity="0" x="1" y="1" width="1" height="1" result="transparent"/>
						<feComposite in="source" in2="backdrop"` + operatorAttribute + ` result="first"/>
						<feComposite in="first" in2="transparent" operator="over"/>
					</filter>
				</defs>
				<rect width="3" height="3" fill="white" filter="url(#porter-duff-chain)"/>
			</svg>`

			img, err := Render([]byte(source), Options{Width: 3, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := img.RGBAAt(1, 1)
			actual := [4]uint8{got.R, got.G, got.B, got.A}
			for channel, want := range tc.want {
				delta := int(actual[channel]) - int(want)
				if delta < -2 || delta > 2 {
					t.Errorf("chained pixel = %v, want %v (channel %d)", actual, tc.want, channel)
					break
				}
			}
			for y := 0; y < 3; y++ {
				for x := 0; x < 3; x++ {
					if x == 1 && y == 1 {
						continue
					}
					if outside := img.RGBAAt(x, y); outside.A != 0 {
						t.Errorf("pixel outside named-result region at (%d,%d) = %#v, want transparent", x, y, outside)
					}
				}
			}
		})
	}
}

// Source: filter_composite_public_render_pixel_matrix_test.go
// Each case uses two half-transparent named flood inputs. Expected values
// follow the Porter-Duff factors or the component-wise arithmetic equation.
func TestSVGFeCompositeAllOperatorsPublicRenderPixelMatrix(t *testing.T) {
	tests := []struct {
		operator string
		attrs    string
		want     [4]uint8
	}{
		{"over", "", [4]uint8{128, 0, 64, 192}},
		{"in", "", [4]uint8{64, 0, 0, 64}},
		{"out", "", [4]uint8{64, 0, 0, 64}},
		{"atop", "", [4]uint8{64, 0, 64, 128}},
		{"xor", "", [4]uint8{64, 0, 64, 128}},
		{"lighter", "", [4]uint8{128, 0, 128, 255}},
		{"arithmetic", `k1="1" k2="0.5" k3="0.25" k4="0.1"`, [4]uint8{90, 26, 58, 186}},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
				<defs><filter id="f" color-interpolation-filters="sRGB">
					<feFlood flood-color="#ff0000" flood-opacity="0.5" result="source"/>
					<feFlood flood-color="#0000ff" flood-opacity="0.5" result="backdrop"/>
					<feComposite in="source" in2="backdrop" operator="%s" %s/>
				</filter></defs>
				<rect width="1" height="1" fill="white" filter="url(#f)"/>
			</svg>`, tc.operator, tc.attrs)
			img, err := Render([]byte(svg), Options{Width: 1, Height: 1})
			if err != nil {
				t.Fatalf("Render rejected valid operator %q: %v", tc.operator, err)
			}
			got := img.RGBAAt(0, 0)
			pixel := [4]uint8{got.R, got.G, got.B, got.A}
			for channel, want := range tc.want {
				if pixel[channel] != want {
					t.Errorf("%s channel %d = %d, want %d; pixel=%v", tc.operator, channel, pixel[channel], want, pixel)
				}
			}
		})
	}
}

// Source: filter_composite_region_test.go
func TestSVGFilterCompositeDefaultSubregionUnionsBothInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 10, 10)
	current := image.Rect(2, 2, 4, 4)
	named := map[string]image.Rectangle{
		"left":  image.Rect(1, 1, 3, 3),
		"right": image.Rect(6, 6, 9, 9),
	}
	primitive := &svgNode{
		name:  "feComposite",
		attrs: map[string]string{"in": "left", "in2": "right"},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(1, 1, 9, 9)
	if got != want {
		t.Fatalf("feComposite default subregion = %v, want union %v", got, want)
	}
}

func TestSVGFilterCompositeDefaultSubregionIncludesCurrentWhenInIsOmitted(t *testing.T) {
	filterRegion := image.Rect(0, 0, 10, 10)
	current := image.Rect(2, 2, 4, 4)
	named := map[string]image.Rectangle{
		"right": image.Rect(6, 6, 12, 12),
	}
	primitive := &svgNode{
		name:  "feComposite",
		attrs: map[string]string{"in2": "right"},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(2, 2, 10, 10)
	if got != want {
		t.Fatalf("feComposite default subregion = %v, want clipped union %v", got, want)
	}
}

// Source: filter_composite_regression_test.go
func TestCompositeFilterSurfacesPorterDuffOperatorsFromfiltercompositeregressiontestgo(t *testing.T) {
	// Both inputs use premultiplied RGBA storage.
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(a.Pix, []byte{100, 0, 0, 128})
	copy(b.Pix, []byte{0, 80, 0, 160})

	tests := []struct {
		name string
		op   string
		want [4]uint8
	}{
		{name: "over", op: "over", want: [4]uint8{100, 40, 0, 208}},
		{name: "in", op: "in", want: [4]uint8{63, 0, 0, 80}},
		{name: "out", op: "out", want: [4]uint8{37, 0, 0, 48}},
		{name: "atop", op: "atop", want: [4]uint8{63, 40, 0, 160}},
		{name: "xor", op: "xor", want: [4]uint8{37, 40, 0, 127}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := image.NewRGBA(a.Bounds())
			compositeFilterSurfaces(got, a, b, tc.op, [4]float64{})
			for i, want := range tc.want {
				if delta := int(got.Pix[i]) - int(want); delta < -1 || delta > 1 {
					t.Fatalf("pixel channel %d = %d, want %d (pixel %v)", i, got.Pix[i], want, got.Pix)
				}
			}
		})
	}
}

func TestCompositeFilterSurfacesArithmeticIdentityAndClamping(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 1, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(a.Pix, []byte{90, 20, 10, 120})
	copy(b.Pix, []byte{30, 60, 80, 100})

	t.Run("k2 copies first input", func(t *testing.T) {
		got := image.NewRGBA(a.Bounds())
		compositeFilterSurfaces(got, a, b, "arithmetic", [4]float64{0, 1, 0, 0})
		for i := range a.Pix {
			if got.Pix[i] != a.Pix[i] {
				t.Fatalf("channel %d = %d, want %d", i, got.Pix[i], a.Pix[i])
			}
		}
	})

	t.Run("clamps RGB to output alpha", func(t *testing.T) {
		got := image.NewRGBA(a.Bounds())
		compositeFilterSurfaces(got, a, b, "arithmetic", [4]float64{0, 0, 0, 0.5})
		if got.Pix[3] != 128 {
			t.Fatalf("alpha = %d, want 128", got.Pix[3])
		}
		for channel := 0; channel < 3; channel++ {
			if got.Pix[channel] > got.Pix[3] {
				t.Fatalf("premultiplied channel %d = %d exceeds alpha %d", channel, got.Pix[channel], got.Pix[3])
			}
		}
	})
}


func TestFilterCompositorsTreatMissingInputPixelsAsTransparent(t *testing.T) {
	a := image.NewRGBA(image.Rect(1, 0, 2, 1))
	b := image.NewRGBA(image.Rect(0, 0, 1, 1))
	a.SetRGBA(1, 0, color.RGBA{R: 100, A: 100})
	b.SetRGBA(0, 0, color.RGBA{G: 80, A: 80})

	t.Run("blend", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
		blendFilterSurfaces(dst, a, b, "normal")
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{G: 80, A: 80}) {
			t.Fatalf("pixel supplied only by second input = %#v", got)
		}
		if got := dst.RGBAAt(1, 0); got != (color.RGBA{R: 100, A: 100}) {
			t.Fatalf("pixel supplied only by first input = %#v", got)
		}
	})

	t.Run("composite", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
		compositeFilterSurfaces(dst, a, b, "over", [4]float64{})
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{G: 80, A: 80}) {
			t.Fatalf("pixel supplied only by second input = %#v", got)
		}
		if got := dst.RGBAAt(1, 0); got != (color.RGBA{R: 100, A: 100}) {
			t.Fatalf("pixel supplied only by first input = %#v", got)
		}
	})

	t.Run("merge", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
		dst.SetRGBA(0, 0, color.RGBA{B: 40, A: 255})
		dst.SetRGBA(1, 0, color.RGBA{B: 60, A: 255})
		src := image.NewRGBA(image.Rect(1, 0, 2, 1))
		src.SetRGBA(1, 0, color.RGBA{R: 100, A: 128})
		mergeFilterSurface(dst, src)
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{B: 40, A: 255}) {
			t.Fatalf("destination outside source bounds changed: %#v", got)
		}
		if got := dst.RGBAAt(1, 0); got == (color.RGBA{B: 60, A: 255}) {
			t.Fatalf("overlapping destination pixel was not merged: %#v", got)
		}
	})
}

// Source: filter_composite_second_input_allocation_failure_test.go
func TestSVGFilterCompositeReleasesFirstLinearInputWhenSecondAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feComposite",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic", "operator": "over",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 83, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and the first linearRGB conversion fit; the second
	// converted input allocation must fail.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"composite-second-input": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite-second-input")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feComposite second input allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed second input allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed composite = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after second linearRGB composite input allocation failure")
	}

	// Without linearRGB conversion surfaces, the same remaining budget is
	// sufficient for an sRGB retry and confirms the first scratch was released.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite-second-input"); err != nil {
		t.Fatalf("sRGB feComposite retry after second input allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB composite retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after composite retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("sRGB composite retry output pixel = %#v, want opaque red", got)
	}
}

func TestSVGFilterCompositeReleasesBothLinearInputsWhenOutputAllocationFailsFromfiltercompositesecondinputallocationfailuretestgo(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feComposite",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic", "operator": "over",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 79, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and both linearRGB input conversions fit; the
	// feComposite output allocation must fail and release both conversions.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"composite-output": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite-output")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feComposite output allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed composite output allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed composite output = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB composite output allocation failure")
	}

	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "composite-output"); err != nil {
		t.Fatalf("sRGB feComposite retry after output allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB composite output retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after composite output retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("sRGB composite output retry pixel = %#v, want opaque red", got)
	}
}

// Consolidated background-input coverage for the same SVG filter primitive.
// --- Consolidated from background_composite_arithmetic_regression_test.go ---
func TestFeCompositeArithmeticCanCopyBackgroundImageWithBackgroundAlphaInput(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="arithmetic-backdrop-inputs">
				<feComposite in="BackgroundImage" in2="BackgroundAlpha"
					operator="arithmetic" k1="0" k2="1" k3="0" k4="0"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#arithmetic-backdrop-inputs)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render arithmetic feComposite with backdrop inputs: %v", err)
	}

	got := dst.RGBAAt(0, 0)
	if got.A == 0 || got.R == 0 || got.B != 0 {
		t.Fatalf("arithmetic composite output = %#v, want non-transparent red BackgroundImage copy", got)
	}
}

func TestFilterNeedsSourceGraphicForArithmeticCompositeOnlyWhenAnInputRequestsIt(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{
			"in": "BackgroundImage", "in2": "BackgroundAlpha",
			"operator": "arithmetic", "k1": "0", "k2": "1", "k3": "0", "k4": "0",
		}},
	}}
	if filterNeedsSourceGraphic(filter) {
		t.Fatal("arithmetic composite with backdrop-only inputs should not require SourceGraphic")
	}
}

// --- Consolidated from background_composite_two_input_regression_test.go ---
func TestFeCompositeCanConsumeBothBackdropInputsWithoutSourceGraphic(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="composite-backdrop-inputs">
				<feComposite in="BackgroundImage" in2="BackgroundAlpha" operator="over"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#composite-backdrop-inputs)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feComposite with two backdrop inputs: %v", err)
	}

	got := dst.RGBAAt(0, 0)
	if got.A == 0 || got.R == 0 || got.B != 0 {
		t.Fatalf("composite output = %#v, want non-transparent red backdrop-derived output without blue SourceGraphic", got)
	}
}

func TestFilterNeedsSourceGraphicForCompositeOnlyWhenEitherInputRequestsIt(t *testing.T) {
	backdropOnly := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{"in": "BackgroundImage", "in2": "BackgroundAlpha"}},
	}}
	if filterNeedsSourceGraphic(backdropOnly) {
		t.Fatal("backdrop-only feComposite should not require SourceGraphic")
	}

	for _, attrs := range []map[string]string{
		{"in": "SourceGraphic", "in2": "BackgroundAlpha"},
		{"in": "BackgroundImage", "in2": "SourceGraphic"},
	} {
		filter := &svgNode{name: "filter", children: []*svgNode{
			{name: "feComposite", attrs: attrs},
		}}
		if !filterNeedsSourceGraphic(filter) {
			t.Fatalf("feComposite inputs %#v must require SourceGraphic", attrs)
		}
	}
}

// --- Consolidated from background_feComposite_named_empty_input_region_test.go ---
func TestFeCompositeNamedEmptyInputDoesNotWidenOtherNamedSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs>
		<filter id="f" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
			x="0" y="0" width="2" height="1">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="narrow"/>
			<feFlood flood-color="blue" x="1" y="0" width="0" height="1" result="empty"/>
			<feComposite in="narrow" in2="empty" operator="over"/>
		</filter>
	</defs>
	<rect x="0" y="0" width="2" height="1" fill="none" filter="url(#f)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feComposite with an empty named input: %v", err)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("pixel in non-empty input region = %#v, want opaque red", got)
	}
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel outside non-empty input region = %#v, want transparent", got)
	}
}

func TestFeCompositeInputRegionIsOperatorIndependent(t *testing.T) {
	operators := []string{"over", "in", "out", "atop", "xor", "arithmetic"}
	narrow := image.Rect(0, 0, 1, 1)
	for _, operator := range operators {
		t.Run(operator, func(t *testing.T) {
			primitive := &svgNode{
				name: "feComposite",
				attrs: map[string]string{
					"in": "narrow",
					"in2": "empty",
					"operator": operator,
				},
			}
			got := filterPrimitiveInputRegion(
				primitive,
				image.Rect(0, 0, 2, 1),
				image.Rect(0, 0, 2, 1),
				map[string]image.Rectangle{"narrow": narrow, "empty": {}},
			)
			if got != narrow {
				t.Fatalf("operator %q input region = %v, want %v", operator, got, narrow)
			}
		})
	}
}

func TestTwoInputPrimitiveRegionsPreserveEmptyAndUnknownReferences(t *testing.T) {
	current := image.Rect(0, 0, 2, 1)
	filterRegion := current
	narrow := image.Rect(0, 0, 1, 1)
	tests := []struct {
		name string
		primitive string
		in string
		in2 string
		named map[string]image.Rectangle
		want image.Rectangle
	}{
		{
			name: "blend empty second input",
			primitive: "feBlend",
			in: "narrow",
			in2: "empty",
			named: map[string]image.Rectangle{"narrow": narrow, "empty": {}},
			want: narrow,
		},
		{
			name: "displacement map empty second input",
			primitive: "feDisplacementMap",
			in: "narrow",
			in2: "empty",
			named: map[string]image.Rectangle{"narrow": narrow, "empty": {}},
			want: narrow,
		},
		{
			name: "empty named input is not treated as missing",
			primitive: "feBlend",
			in: "empty",
			in2: "missing",
			named: map[string]image.Rectangle{"empty": {}},
			want: image.Rectangle{},
		},
		{
			name: "unresolved names retain current fallback",
			primitive: "feDisplacementMap",
			in: "missing-a",
			in2: "missing-b",
			named: map[string]image.Rectangle{},
			want: current,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive := &svgNode{
				name: tt.primitive,
				attrs: map[string]string{"in": tt.in, "in2": tt.in2},
			}
			got := filterPrimitiveInputRegion(primitive, current, filterRegion, tt.named)
			if got != tt.want {
				t.Fatalf("%s input region = %v, want %v", tt.primitive, got, tt.want)
			}
		})
	}
}

func TestTwoInputPrimitiveRegionsIncludeBackgroundInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 3, 2)
	narrow := image.Rect(0, 0, 1, 1)
	tests := []struct {
		name string
		primitive string
		backgroundInput string
	}{
		{name: "blend BackgroundImage", primitive: "feBlend", backgroundInput: "BackgroundImage"},
		{name: "blend BackgroundAlpha", primitive: "feBlend", backgroundInput: "BackgroundAlpha"},
		{name: "displacement BackgroundImage", primitive: "feDisplacementMap", backgroundInput: "BackgroundImage"},
		{name: "displacement BackgroundAlpha", primitive: "feDisplacementMap", backgroundInput: "BackgroundAlpha"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive := &svgNode{
				name: tt.primitive,
				attrs: map[string]string{"in": "narrow", "in2": tt.backgroundInput},
			}
			got := filterPrimitiveInputRegion(
				primitive,
				image.Rect(0, 0, 1, 1),
				filterRegion,
				map[string]image.Rectangle{"narrow": narrow},
			)
			if got != filterRegion {
				t.Fatalf("%s input region = %v, want filter region %v", tt.primitive, got, filterRegion)
			}
		})
	}
}

// Consolidated from filter_convolve_test.go
// Consolidated from filter_convolve_2d_edge_modes_public_render_test.go
// The first kernel tap samples the upper-left diagonal neighbor when target
// is the lower-right cell. At the top-left output pixel this crosses both
// input boundaries, exercising the two-dimensional edge rule end to end.
func TestSVGConvolveMatrixTwoDimensionalEdgeModesPublicRender(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"duplicate", [4]uint8{255, 0, 0, 255}},
		{"wrap", [4]uint8{255, 255, 0, 255}},
		{"none", [4]uint8{0, 0, 0, 0}},
	}

	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<defs><filter id="f" color-interpolation-filters="sRGB">
					<feConvolveMatrix order="2 2" kernelMatrix="1 0 0 0"
						targetX="1" targetY="1" edgeMode="` + tc.mode + `"/>
				</filter></defs>
				<g filter="url(#f)">
					<rect width="1" height="1" fill="red"/>
					<rect x="1" width="1" height="1" fill="lime"/>
					<rect y="1" width="1" height="1" fill="blue"/>
					<rect x="1" y="1" width="1" height="1" fill="yellow"/>
				</g>
			</svg>`)
			img, err := Render(source, Options{Width: 2, Height: 2})
			if err != nil {
				t.Fatalf("Render(edgeMode=%s): %v", tc.mode, err)
			}
			got := img.RGBAAt(0, 0)
			pixel := [4]uint8{got.R, got.G, got.B, got.A}
			if pixel != tc.want {
				t.Fatalf("top-left 2D edge sample = %v, want %v", pixel, tc.want)
			}
		})
	}
}

// Consolidated from filter_convolve_bias_test.go
func TestConvolveMatrixAppliesBiasAfterDividingKernelResult(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{R: 40, G: 20, B: 10, A: 128})

	dst := image.NewRGBA(bounds)
	// The source channels are divided by two, then bias adds 0.25 * 255
	// to each channel. The resulting premultiplied RGB remains below alpha.
	convolveMatrixRGBA(dst, src, []float64{1}, 1, 1, 2, 0.25, 0, 0, "none", false)

	got := dst.Pix[:4]
	want := []uint8{84, 74, 69, 128}
	for channel := range want {
		if got[channel] != want[channel] {
			t.Fatalf("biased convolution premultiplied channel %d = %d, want %d (all channels: %v)", channel, got[channel], want[channel], got)
		}
	}
}

func TestParseConvolveMatrixReadsBias(t *testing.T) {
	node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
		"order": "1",
		"kernelMatrix": "1",
		"divisor": "2",
		"bias": "0.25",
	}}
	_, _, _, _, bias, _, _, _, _, err := parseConvolveMatrix(node)
	if err != nil {
		t.Fatalf("parseConvolveMatrix() error = %v", err)
	}
	if bias != 0.25 {
		t.Fatalf("parsed bias = %v, want 0.25", bias)
	}
}

func TestConvolveMatrixPreserveAlphaKeepsCenterAlphaWithBias(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{R: 40, G: 20, B: 10, A: 128})

	dst := image.NewRGBA(bounds)
	// Bias affects the convolved color channels, but preserveAlpha keeps
	// the destination alpha equal to the unfiltered center pixel.
	convolveMatrixRGBA(dst, src, []float64{1}, 1, 1, 4, 0.25, 0, 0, "none", true)

	got := dst.Pix[:4]
	want := []uint8{74, 69, 66, 128}
	for channel := range want {
		if got[channel] != want[channel] {
			t.Fatalf("preserveAlpha convolution channel %d = %d, want %d (all channels: %v)", channel, got[channel], want[channel], got)
		}
	}
}

// Consolidated from filter_convolve_color_space_test.go
func TestConvolveMatrixHonorsLinearRGB(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{A: 255})
	src.SetRGBA(1, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	src.SetRGBA(2, 0, color.RGBA{A: 255})

	kernel := []float64{0, 0.5, 0.5}
	srgb := image.NewRGBA(bounds)
	convolveMatrixRGBA(srgb, src, kernel, 3, 1, 1, 0, 1, 0, "duplicate", false)

	linearInput := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linearInput, src, true)
	linearConvolved := image.NewRGBA(bounds)
	convolveMatrixRGBA(linearConvolved, linearInput, kernel, 3, 1, 1, 0, 1, 0, "duplicate", false)
	linear := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linear, linearConvolved, false)

	gotSRGB := srgb.RGBAAt(1, 0)
	gotLinear := linear.RGBAAt(1, 0)
	if gotSRGB.R < 126 || gotSRGB.R > 129 {
		t.Fatalf("sRGB convolution red = %d, want approximately 128", gotSRGB.R)
	}
	if gotLinear.R < 186 || gotLinear.R > 190 {
		t.Fatalf("linearRGB convolution red = %d, want approximately 188", gotLinear.R)
	}
	if gotLinear.A != 255 || gotSRGB.A != 255 {
		t.Fatalf("convolution changed opaque alpha: linearRGB=%d sRGB=%d", gotLinear.A, gotSRGB.A)
	}
}

// Consolidated from filter_convolve_default_edge_mode_test.go
func TestSVGConvolveMatrixDefaultsToDuplicateEdgeMode(t *testing.T) {
	render := func(edgeMode string) []byte {
		edgeAttribute := ""
		if edgeMode != "" {
			edgeAttribute = ` edgeMode="` + edgeMode + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="1">
			<defs>
				<filter id="convolve" color-interpolation-filters="sRGB">
					<feConvolveMatrix order="3 1" kernelMatrix="1 0 0"
						targetX="1" targetY="0"` + edgeAttribute + `/>
				</filter>
			</defs>
			<g filter="url(#convolve)">
				<rect width="1" height="1" fill="#202020"/>
				<rect x="1" width="1" height="1" fill="#404040"/>
				<rect x="2" width="1" height="1" fill="#606060"/>
				<rect x="3" width="1" height="1" fill="#808080"/>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 4, 1
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(edgeMode=%q): %v", edgeMode, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	implicit := render("")
	explicit := render("duplicate")
	if !bytes.Equal(implicit, explicit) {
		t.Fatal("feConvolveMatrix without edgeMode must behave like edgeMode=\"duplicate\"")
	}
}

// Consolidated from filter_convolve_defaults_test.go
func TestParseConvolveMatrixDefaults(t *testing.T) {
	tests := []struct {
		name       string
		attrs      map[string]string
		columns    int
		rows       int
		divisor    float64
		targetX    int
		targetY    int
	}{
		{
			name:    "default order uses centered 3x3 kernel",
			attrs:   map[string]string{"kernelMatrix": "1 2 1 2 4 2 1 2 1"},
			columns: 3,
			rows:    3,
			divisor: 16,
			targetX: 1,
			targetY: 1,
		},
		{
			name:    "zero kernel sum defaults divisor to one",
			attrs:   map[string]string{"order": "2 1", "kernelMatrix": "1 -1"},
			columns: 2,
			rows:    1,
			divisor: 1,
			targetX: 1,
			targetY: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: tc.attrs}
			_, columns, rows, divisor, _, targetX, targetY, edgeMode, preserveAlpha, err := parseConvolveMatrix(node)
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			if columns != tc.columns || rows != tc.rows {
				t.Errorf("kernel dimensions = %dx%d, want %dx%d", columns, rows, tc.columns, tc.rows)
			}
			if divisor != tc.divisor {
				t.Errorf("default divisor = %v, want %v", divisor, tc.divisor)
			}
			if targetX != tc.targetX || targetY != tc.targetY {
				t.Errorf("default target = (%d,%d), want (%d,%d)", targetX, targetY, tc.targetX, tc.targetY)
			}
			if edgeMode != "duplicate" {
				t.Errorf("default edgeMode = %q, want duplicate", edgeMode)
			}
			if preserveAlpha {
				t.Error("default preserveAlpha = true, want false")
			}
		})
	}
}

// Consolidated from filter_convolve_edge_mode_preserve_alpha_matrix_test.go
func TestConvolveMatrixEdgeModesCombinedWithPreserveAlpha(t *testing.T) {
	bounds := image.Rect(-2, 3, 0, 4)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-2, 3, color.RGBA{R: 20, G: 10, B: 5, A: 64})
	src.SetRGBA(-1, 3, color.RGBA{R: 40, G: 20, B: 10, A: 128})

	for _, mode := range []string{"duplicate", "wrap", "none"} {
		t.Run(mode, func(t *testing.T) {
			ordinary := image.NewRGBA(bounds)
			preserved := image.NewRGBA(bounds)
			kernel := []float64{1, 1, 1}
			convolveMatrixRGBA(ordinary, src, kernel, 3, 1, 1, 0, 3, 0, mode, false)
			convolveMatrixRGBA(preserved, src, kernel, 3, 1, 1, 0, 3, 0, mode, true)

			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				got := preserved.RGBAAt(x, 3)
				baseline := ordinary.RGBAAt(x, 3)
				if got.R != baseline.R || got.G != baseline.G || got.B != baseline.B {
					t.Errorf("preserveAlpha changed convolved RGB at x=%d: got %#v, ordinary %#v", x, got, baseline)
				}
				if want := src.RGBAAt(x, 3).A; got.A != want {
					t.Errorf("preserveAlpha output alpha at x=%d = %d, want source alpha %d", x, got.A, want)
				}
			}
		})
	}
}

// Consolidated from filter_convolve_edge_mode_test.go
func TestConvolveMatrixEdgeModesWithNonZeroBounds(t *testing.T) {
	bounds := image.Rect(-1, 4, 2, 5)
	src := image.NewRGBA(bounds)
	for x, red := range []uint8{10, 20, 30} {
		src.SetRGBA(bounds.Min.X+x, bounds.Min.Y, color.RGBA{R: red, A: 255})
	}

	tests := []struct {
		name string
		want [3]color.RGBA
	}{
		{
			name: "duplicate",
			want: [3]color.RGBA{
				{R: 10, A: 255},
				{R: 10, A: 255},
				{R: 20, A: 255},
			},
		},
		{
			name: "wrap",
			want: [3]color.RGBA{
				{R: 30, A: 255},
				{R: 10, A: 255},
				{R: 20, A: 255},
			},
		},
		{
			name: "none",
			want: [3]color.RGBA{
				{},
				{R: 10, A: 255},
				{R: 20, A: 255},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(bounds)
			convolveMatrixRGBA(dst, src, []float64{1, 0, 0}, 3, 1, 1, 0, 1, 0, tc.name, false)

			for x, want := range tc.want {
				point := image.Pt(bounds.Min.X+x, bounds.Min.Y)
				if got := dst.RGBAAt(point.X, point.Y); got != want {
					t.Errorf("pixel at (%d,%d) = %#v, want %#v", point.X, point.Y, got, want)
				}
			}
		})
	}
}

// Consolidated from filter_convolve_filter_region_intersection_render_test.go
func TestSVGConvolvePrimitiveRegionIntersectsFilterRegion(t *testing.T) {
	tests := []struct {
		name string
		primitiveX, primitiveY, primitiveWidth, primitiveHeight string
		insideX, insideY int
		wantInside bool
	}{
		{name: "partial overlap", primitiveX: "-1", primitiveY: "2", primitiveWidth: "3", primitiveHeight: "3", insideX: 1, insideY: 3, wantInside: true},
		{name: "disjoint", primitiveX: "8", primitiveY: "2", primitiveWidth: "2", primitiveHeight: "3", insideX: 1, insideY: 3, wantInside: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
				<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="7" height="7" primitiveUnits="userSpaceOnUse">
					<feConvolveMatrix order="1" kernelMatrix="1" edgeMode="none"
						x="` + tc.primitiveX + `" y="` + tc.primitiveY + `" width="` + tc.primitiveWidth + `" height="` + tc.primitiveHeight + `"/>
				</filter></defs>
				<rect width="7" height="7" fill="red" filter="url(#f)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 7, 7
			img, err := Render(source, opts)
			if err != nil { t.Fatalf("Render(): %v", err) }
			for y := 0; y < 7; y++ {
				for x := 0; x < 7; x++ {
					got := img.RGBAAt(x, y)
					// The primitive's expected intersection is checked at a known
					// interior sample; all other pixels outside that intersection
					// must remain transparent.
					inIntersection := false
					if tc.wantInside { inIntersection = x >= 0 && x < 2 && y >= 2 && y < 5 }
					if inIntersection {
						if got.A == 0 { t.Errorf("intersection pixel (%d,%d) is transparent", x, y) }
					} else if got.A != 0 {
						t.Errorf("pixel outside primitive/filter intersection (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
			got := img.RGBAAt(tc.insideX, tc.insideY)
			if tc.wantInside && got.A == 0 { t.Errorf("expected non-transparent sample at (%d,%d)", tc.insideX, tc.insideY) }
			if !tc.wantInside && got.A != 0 { t.Errorf("disjoint primitive produced pixel at (%d,%d): %#v", tc.insideX, tc.insideY, got) }
		})
	}
}

// Consolidated from filter_convolve_kernel_unit_length_render_test.go
func TestSVGConvolveMatrixKernelUnitLengthChangesRenderedSampling(t *testing.T) {
	render := func(kernelUnitLength string) *image.RGBA {
		unit := ""
		if kernelUnitLength != "" {
			unit = ` kernelUnitLength="` + kernelUnitLength + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
			<defs><filter id="f">
				<feConvolveMatrix order="2 1" kernelMatrix="0 1" targetX="0" targetY="0" edgeMode="none"` + unit + `/>
			</filter></defs>
			<g filter="url(#f)">
				<rect x="0" width="1" height="1" fill="#101010"/>
				<rect x="1" width="1" height="1" fill="#202020"/>
				<rect x="2" width="1" height="1" fill="#303030"/>
				<rect x="3" width="1" height="1" fill="#404040"/>
				<rect x="4" width="1" height="1" fill="#505050"/>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 5, 1
		img, err := Render(src, opts)
		if err != nil { t.Fatalf("Render(kernelUnitLength=%q): %v", kernelUnitLength, err) }
		return img
	}

	ordinary := render("")
	spaced := render("2")
	if got, want := spaced.RGBAAt(1, 0), ordinary.RGBAAt(2, 0); got != want {
		t.Fatalf("kernelUnitLength=2 output at x=1 = %#v, want source pixel x=3 %#v", got, want)
	}
}

func TestSVGConvolveKernelUnitLengthUsesTargetTransformOnce(t *testing.T) {
	render := func(filtered bool) *image.RGBA {
		filter := ""
		groupOpen, groupClose := "", ""
		if filtered {
			filter = `<defs><filter id="f" primitiveUnits="userSpaceOnUse">
				<feConvolveMatrix order="2 1" kernelMatrix="0 1" targetX="0" targetY="0" edgeMode="none" kernelUnitLength="1"/>
			</filter></defs>`
			groupOpen, groupClose = `<g transform="scale(2)" filter="url(#f)">`, `</g>`
		} else {
			groupOpen, groupClose = `<g transform="scale(2)">`, `</g>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="2" viewBox="0 0 10 2">` + filter + groupOpen + `
			<rect x="0" width="1" height="1" fill="#101010"/>
			<rect x="1" width="1" height="1" fill="#202020"/>
			<rect x="2" width="1" height="1" fill="#303030"/>
			<rect x="3" width="1" height="1" fill="#404040"/>
			<rect x="4" width="1" height="1" fill="#505050"/>
		` + groupClose + `</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 10, 2
		img, err := Render(src, opts)
		if err != nil { t.Fatalf("Render(filtered=%t): %v", filtered, err) }
		return img
	}

	plain := render(false)
	filtered := render(true)
	// The group transform doubles one user unit to two device pixels. The
	// kernel offset must therefore move two pixels, not four.
	if got, want := filtered.RGBAAt(2, 0), plain.RGBAAt(4, 0); got != want {
		t.Fatalf("transformed convolution sample = %#v, want source pixel at x=4: %#v", got, want)
	}
}

// Consolidated from filter_convolve_kernel_unit_length_test.go
func TestParseConvolveKernelUnitLength(t *testing.T) {
	tests := []struct {
		name string
		raw string
		wantX, wantY float64
		wantPresent, wantErr bool
	}{
		{name: "omitted", wantX: 1, wantY: 1},
		{name: "single value", raw: "2", wantX: 2, wantY: 2, wantPresent: true},
		{name: "two values", raw: "2 3", wantX: 2, wantY: 3, wantPresent: true},
		{name: "comma separated", raw: "2,3", wantX: 2, wantY: 3, wantPresent: true},
		{name: "zero", raw: "0", wantErr: true},
		{name: "negative", raw: "-1", wantErr: true},
		{name: "nan", raw: "NaN", wantErr: true},
		{name: "infinity", raw: "Infinity", wantErr: true},
		{name: "overflow", raw: "1e9999", wantErr: true},
		{name: "unit suffix", raw: "2px", wantErr: true},
		{name: "too many values", raw: "1 2 3", wantErr: true},
		{name: "large finite spacing", raw: "4097", wantX: 4097, wantY: 4097, wantPresent: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{}}
			if tc.raw != "" { node.attrs["kernelUnitLength"] = tc.raw }
			x, y, present, err := parseConvolveKernelUnitLength(node)
			if tc.wantErr {
				if err == nil { t.Fatal("expected invalid kernelUnitLength to be rejected") }
				return
			}
			if err != nil { t.Fatalf("parseConvolveKernelUnitLength: %v", err) }
			if x != tc.wantX || y != tc.wantY || present != tc.wantPresent {
				t.Fatalf("got (%v,%v,present=%t), want (%v,%v,present=%t)", x, y, present, tc.wantX, tc.wantY, tc.wantPresent)
			}
		})
	}
}

func TestConvolveMatrixKernelUnitLengthChangesSampleSpacing(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 5, 1))
	for x, value := range []uint8{10, 20, 30, 40, 50} {
		src.SetRGBA(x, 0, color.RGBA{R: value, G: value, B: value, A: 255})
	}
	dst := image.NewRGBA(src.Bounds())
	convolveMatrixRGBAWithUnitLength(
		dst, src, []float64{0, 1}, 2, 1, 1, 0, 0, 0, "none", false,
		matrix{a: 2, d: 1}, matrix{c: 0, b: 0},
	)
	for x, want := range []uint8{30, 40, 50, 0, 0} {
		got := dst.RGBAAt(x, 0)
		wantAlpha := uint8(255)
		if want == 0 { wantAlpha = 0 }
		if got.R != want || got.A != wantAlpha {
			t.Errorf("pixel x=%d = %#v, want red=%d alpha=%d", x, got, want, wantAlpha)
		}
	}
}

func TestConvolvePrimitiveUnitMatrixUsesTargetAndPrimitiveUnits(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "10", "y": "20", "width": "4", "height": "6"}}
	ids := map[string]*svgNode{}
	userSpace, err := convolvePrimitiveUnitMatrix(target, &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}, identity(), ids)
	if err != nil { t.Fatal(err) }
	if userSpace != identity() { t.Fatalf("userSpaceOnUse matrix = %#v, want identity", userSpace) }

	objectBox, err := convolvePrimitiveUnitMatrix(target, &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "objectBoundingBox"}}, identity(), ids)
	if err != nil { t.Fatal(err) }
	if objectBox != (matrix{a: 4, d: 6, e: 10, f: 20}) {
		t.Fatalf("objectBoundingBox matrix = %#v, want scale 4x6 translated by (10,20)", objectBox)
	}

	// m already contains the target's transform. It must be composed once,
	// not multiplied by nodeTransform(target) a second time.
	parent := matrix{a: 2, d: 3, e: 5, f: 7}
	transformedUserSpace, err := convolvePrimitiveUnitMatrix(target, &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}, parent, ids)
	if err != nil { t.Fatal(err) }
	if transformedUserSpace != parent {
		t.Fatalf("transformed userSpaceOnUse matrix = %#v, want %#v", transformedUserSpace, parent)
	}
	transformedObjectBox, err := convolvePrimitiveUnitMatrix(target, &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "objectBoundingBox"}}, parent, ids)
	if err != nil { t.Fatal(err) }
	want := matrix{a: 8, d: 18, e: 25, f: 67}
	if transformedObjectBox != want {
		t.Fatalf("transformed objectBoundingBox matrix = %#v, want %#v", transformedObjectBox, want)
	}
}

func TestConvolveSampleRGBAInterpolatesWithEdgeModes(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 20, G: 20, B: 20, A: 255})
	src.SetRGBA(1, 0, color.RGBA{R: 100, G: 100, B: 100, A: 255})

	tests := []struct {
		mode string
		want uint8
	}{
		{mode: "duplicate", want: 20},
		{mode: "wrap", want: 60},
		{mode: "none", want: 10},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			got := convolveSampleRGBA(src, -0.5, 0, tc.mode)
			if got[0] != float64(tc.want) {
				t.Fatalf("sample red = %v, want %d", got[0], tc.want)
			}
		})
	}
}

// Consolidated from filter_convolve_list_syntax_test.go
func TestParseConvolveMatrixAcceptsCommaWhitespaceLists(t *testing.T) {
	tests := []struct {
		name  string
		order string
		kernel string
	}{
		{name: "comma followed by whitespace", order: "3, 1", kernel: "1, 0, 0"},
		{name: "whitespace before comma", order: "3 ,1", kernel: "1 , 0 , 0"},
		{name: "whitespace separated order", order: "3 1", kernel: "1 0 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": tc.order, "kernelMatrix": tc.kernel,
			}}
			kernel, columns, rows, _, _, _, _, _, _, err := parseConvolveMatrix(node)
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			if columns != 3 || rows != 1 {
				t.Fatalf("parsed order = %dx%d, want 3x1", columns, rows)
			}
			if len(kernel) != 3 || kernel[0] != 1 || kernel[1] != 0 || kernel[2] != 0 {
				t.Fatalf("parsed kernel = %v, want [1 0 0]", kernel)
			}
		})
	}
}

func TestParseConvolveMatrixRejectsMalformedCommaLists(t *testing.T) {
	tests := []struct {
		name   string
		order  string
		kernel string
	}{
		{name: "leading kernel comma", order: "2 1", kernel: ",1 0"},
		{name: "trailing kernel comma", order: "2 1", kernel: "1 0,"},
		{name: "repeated kernel comma", order: "2 1", kernel: "1,,0"},
		{name: "empty order component", order: "3,,1", kernel: "1 0 0"},
		{name: "leading order comma", order: ",3 1", kernel: "1 0 0"},
		{name: "trailing order comma", order: "3 1,", kernel: "1 0 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": tc.order, "kernelMatrix": tc.kernel,
			}}
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node); err == nil {
				t.Fatal("parseConvolveMatrix() accepted malformed comma-separated list")
			}
		})
	}
}

func TestParseConvolveMatrixAcceptsAdjacentSignedKernelNumbers(t *testing.T) {
	tests := []struct {
		name   string
		kernel string
		want   []float64
	}{
		{name: "adjacent negative", kernel: "1-1", want: []float64{1, -1}},
		{name: "adjacent positive", kernel: "1+1", want: []float64{1, 1}},
		{name: "exponent sign then adjacent negative", kernel: "1e-2-3", want: []float64{0.01, -3}},
		{name: "comma and adjacent sign", kernel: "1,-1", want: []float64{1, -1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": "2 1", "kernelMatrix": tc.kernel,
			}}
			got, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node)
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			for i, want := range tc.want {
				if got[i] != want {
					t.Errorf("kernel[%d] = %v, want %v", i, got[i], want)
				}
			}
		})
	}
}

func TestParseConvolveMatrixRejectsKernelWithoutValidSeparators(t *testing.T) {
	for _, kernel := range []string{"1.2.3", "1x2", "1,,2", "1, ,2", "1,2,"} {
		t.Run(kernel, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": "2 1", "kernelMatrix": kernel,
			}}
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node); err == nil {
				t.Fatalf("parseConvolveMatrix(kernelMatrix=%q) accepted malformed list", kernel)
			}
		})
	}
}

// Consolidated from filter_convolve_matrix_edge_mode_test.go
func TestConvolveMatrixEdgeModesAtInputBoundary(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	src.SetRGBA(1, 0, color.RGBA{B: 255, A: 255})

	tests := []struct {
		name string
		mode string
		want color.RGBA
	}{
		{name: "none", mode: "none", want: color.RGBA{R: 128, A: 128}},
		{name: "duplicate", mode: "duplicate", want: color.RGBA{R: 255, A: 255}},
		{name: "wrap", mode: "wrap", want: color.RGBA{R: 128, B: 128, A: 255}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(src.Bounds())
			convolveMatrixRGBA(dst, src, []float64{1, 1}, 2, 1, 2, 0, 1, 0, tc.mode, false)
			got := dst.RGBAAt(0, 0)
			if got != tc.want {
				t.Fatalf("left-edge convolution pixel = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestConvolveMatrixNonCentralTargetUsesSpecifiedKernelCell(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	src.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	src.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})

	dst := image.NewRGBA(src.Bounds())
	convolveMatrixRGBA(dst, src, []float64{1, 0}, 2, 1, 1, 0, 0, 0, "none", false)
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("targetX=0 output at origin = %#v, want red from current cell", got)
	}
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("targetX=0 output at x=1 = %#v, want green from current cell", got)
	}
}

// Consolidated from filter_convolve_matrix_primitive_subregion_render_test.go
func TestSVGConvolveMatrixOutputIsClippedByPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feConvolveMatrix in="SourceGraphic" order="2 1" kernelMatrix="1 1"
				divisor="2" targetX="0" edgeMode="none" x="3" y="1" width="1" height="4"/>
		</filter></defs>
		<rect x="3" y="1" width="3" height="4" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 && y >= 1 && y < 5 {
				if got.R < 240 || got.A < 240 {
					t.Fatalf("pixel (%d,%d) = %#v, want opaque red convolution result inside primitive subregion", x, y, got)
				}
			} else if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside primitive subregion", x, y, got)
			}
		}
	}
}

// Consolidated from filter_convolve_non_square_target_divisor_test.go
func TestConvolveMatrixNonSquareKernelExplicitTargetAndDivisor(t *testing.T) {
	bounds := image.Rect(-1, 4, 2, 6)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-1, 4, color.RGBA{R: 10, G: 10, B: 10, A: 255})
	src.SetRGBA(0, 4, color.RGBA{R: 20, G: 20, B: 20, A: 255})
	src.SetRGBA(1, 4, color.RGBA{R: 30, G: 30, B: 30, A: 255})
	src.SetRGBA(-1, 5, color.RGBA{R: 40, G: 40, B: 40, A: 255})
	src.SetRGBA(0, 5, color.RGBA{R: 60, G: 60, B: 60, A: 255})
	src.SetRGBA(1, 5, color.RGBA{R: 80, G: 80, B: 80, A: 255})

	dst := image.NewRGBA(bounds)
	convolveMatrixRGBA(dst, src, []float64{0, 0, 0, 0, 1, 0}, 3, 2, 1.5, 0, 1, 0, "duplicate", false)
	if got, want := dst.RGBAAt(0, 4), (color.RGBA{R: 40, G: 40, B: 40, A: 170}); got != want {
		t.Fatalf("non-square convolution output = %#v, want %#v", got, want)
	}
}

func TestSVGConvolveMatrixNonSquareKernelTargetAndDivisor(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs><filter id="f">
			<feConvolveMatrix order="3 2" kernelMatrix="0 0 0 0 1 0"
				targetX="1" targetY="0" divisor="1.5" edgeMode="duplicate"/>
		</filter></defs>
		<g filter="url(#f)">
			<rect width="1" height="1" fill="#0a0a0a"/>
			<rect x="1" width="1" height="1" fill="#141414"/>
			<rect x="2" width="1" height="1" fill="#1e1e1e"/>
			<rect y="1" width="1" height="1" fill="#282828"/>
			<rect x="1" y="1" width="1" height="1" fill="#3c3c3c"/>
			<rect x="2" y="1" width="1" height="1" fill="#505050"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 3, 2
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	if got, want := img.RGBAAt(1, 0), (color.RGBA{R: 20, G: 20, B: 20, A: 170}); got != want {
		t.Fatalf("rendered non-square convolution pixel = %#v, want %#v", got, want)
	}
}

// Consolidated from filter_convolve_order_syntax_test.go
func TestParseConvolveMatrixOrderNumberOptionalNumberSyntax(t *testing.T) {
	tests := []struct {
		name    string
		order   string
		columns int
		rows    int
		wantErr bool
	}{
		{name: "single dimension", order: "3", columns: 3, rows: 3},
		{name: "explicit positive single dimension", order: "+3", columns: 3, rows: 3},
		{name: "whitespace separator", order: "3 2", columns: 3, rows: 2},
		{name: "comma separator", order: "3,2", columns: 3, rows: 2},
		{name: "comma whitespace separator", order: "3 , 2", columns: 3, rows: 2},
		{name: "adjacent positive second dimension", order: "3+2", columns: 3, rows: 2},
		{name: "adjacent negative second dimension", order: "3-2", wantErr: true},
		{name: "whitespace and signed second dimension", order: "3 -2", wantErr: true},
		{name: "zero second dimension", order: "3 0", wantErr: true},
		{name: "decimal dimension", order: "3.0 2", wantErr: true},
		{name: "exponent dimension", order: "3e0 2", wantErr: true},
		{name: "trailing comma", order: "3,2,", wantErr: true},
		{name: "repeated comma", order: "3,,2", wantErr: true},
		{name: "three dimensions", order: "3 2 1", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			kernel := "1 1 1 1 1 1"
			if tc.order == "3" || tc.order == "+3" {
				kernel = "1 1 1 1 1 1 1 1 1"
			}
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": tc.order,
				"kernelMatrix": kernel,
			}}
			_, columns, rows, _, _, _, _, _, _, err := parseConvolveMatrix(node)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseConvolveMatrix(order=%q) error = nil, want error", tc.order)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseConvolveMatrix(order=%q) error = %v", tc.order, err)
			}
			if columns != tc.columns || rows != tc.rows {
				t.Errorf("kernel dimensions = %dx%d, want %dx%d", columns, rows, tc.columns, tc.rows)
			}
		})
	}
}

// Consolidated from filter_convolve_resource_preserve_alpha_matrix_test.go
func TestParseConvolveMatrixKernelResourceAndNumericBoundaries(t *testing.T) {
	tests := []struct {
		name string
		order string
		kernel string
		divisor string
		bias string
		wantErr bool
	}{
		{name: "maximum square kernel", order: "9", kernel: strings.Repeat("1 ", 80) + "1"},
		{name: "maximum non-square kernel", order: "9 8", kernel: strings.Repeat("0 ", 71) + "1"},
		{name: "order exceeds per-axis cap", order: "10 1", kernel: strings.Repeat("1 ", 9) + "1", wantErr: true},
		{name: "kernel coefficient above cap", order: "1", kernel: "16.0001", wantErr: true},
		{name: "negative kernel coefficient above cap", order: "1", kernel: "-16.0001", wantErr: true},
		{name: "kernel coefficient exactly at cap", order: "1", kernel: "-16"},
		{name: "too few coefficients", order: "2 2", kernel: "1 2 3", wantErr: true},
		{name: "too many coefficients", order: "1", kernel: "1 2", wantErr: true},
		{name: "tiny positive divisor remains finite", order: "1", kernel: "1", divisor: "1e-300"},
		{name: "large finite bias remains finite", order: "1", kernel: "1", bias: "1e300"},
		{name: "divisor underflow to zero is rejected by numeric parser", order: "1", kernel: "1", divisor: "1e-9999", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{"order": tc.order, "kernelMatrix": tc.kernel}
			if tc.divisor != "" { attrs["divisor"] = tc.divisor }
			if tc.bias != "" { attrs["bias"] = tc.bias }
			_, columns, rows, divisor, bias, _, _, _, _, err := parseConvolveMatrix(&svgNode{name: "feConvolveMatrix", attrs: attrs})
			if tc.wantErr {
				if err == nil { t.Fatal("expected parse error") }
				return
			}
			if err != nil { t.Fatalf("parseConvolveMatrix(): %v", err) }
			if columns*rows > 81 { t.Fatalf("unbounded kernel accepted: %dx%d", columns, rows) }
			if divisor == 0 || math.IsNaN(divisor) || math.IsInf(divisor, 0) { t.Fatalf("invalid parsed divisor: %v", divisor) }
			if math.IsNaN(bias) || math.IsInf(bias, 0) { t.Fatalf("invalid parsed bias: %v", bias) }
		})
	}
}

func TestConvolveMatrixPreserveAlphaWithNonSquareKernelTargetAndDivisor(t *testing.T) {
	bounds := image.Rect(-2, 3, 1, 5)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-2, 3, color.RGBA{R: 20, G: 10, B: 5, A: 64})
	src.SetRGBA(-2, 4, color.RGBA{R: 80, G: 40, B: 20, A: 128})
	dst := image.NewRGBA(bounds)
	convolveMatrixRGBA(dst, src, []float64{0, 0, 0, 0, 1, 0}, 3, 2, 2, 0, 1, 0, "duplicate", true)
	if got, want := dst.RGBAAt(-2, 3), (color.RGBA{R: 40, G: 20, B: 10, A: 64}); got != want {
		t.Fatalf("preserveAlpha non-square convolution = %#v, want %#v", got, want)
	}
}

// Consolidated from filter_convolve_scalar_validation_test.go
func TestParseConvolveMatrixRejectsNonFiniteAndMalformedScalars(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "divisor nan", key: "divisor", value: "NaN"},
		{name: "divisor positive infinity", key: "divisor", value: "Infinity"},
		{name: "divisor negative infinity", key: "divisor", value: "-Infinity"},
		{name: "divisor overflow", key: "divisor", value: "1e9999"},
		{name: "divisor trailing unit", key: "divisor", value: "2px"},
		{name: "bias nan", key: "bias", value: "NaN"},
		{name: "bias positive infinity", key: "bias", value: "Infinity"},
		{name: "bias negative infinity", key: "bias", value: "-Infinity"},
		{name: "bias overflow", key: "bias", value: "1e9999"},
		{name: "bias trailing unit", key: "bias", value: "0.25px"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": "1",
				"kernelMatrix": "1",
				tc.key: tc.value,
			}}
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node); err == nil {
				t.Fatalf("parseConvolveMatrix() accepted %s=%q, want error", tc.key, tc.value)
			}
		})
	}
}

func TestParseConvolveMatrixAcceptsSignedExponentScalars(t *testing.T) {
	node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
		"order": "1",
		"kernelMatrix": "1",
		"divisor": "+2.5e+1",
		"bias": "-2.5e-1",
	}}
	_, _, _, divisor, bias, _, _, _, _, err := parseConvolveMatrix(node)
	if err != nil {
		t.Fatalf("parseConvolveMatrix() error = %v", err)
	}
	if divisor != 25 {
		t.Errorf("divisor = %v, want 25", divisor)
	}
	if bias != -0.25 {
		t.Errorf("bias = %v, want -0.25", bias)
	}
}

// Consolidated from filter_convolve_target_bounds_test.go
func TestParseConvolveMatrixTargetBounds(t *testing.T) {
	tests := []struct {
		name    string
		attrs   map[string]string
		wantX   int
		wantY   int
		wantErr bool
	}{
		{
			name:  "top left corner",
			attrs: map[string]string{"order": "4 2", "kernelMatrix": "1 1 1 1 1 1 1 1", "targetX": "0", "targetY": "0"},
			wantX: 0, wantY: 0,
		},
		{
			name:  "bottom right corner",
			attrs: map[string]string{"order": "4 2", "kernelMatrix": "1 1 1 1 1 1 1 1", "targetX": "3", "targetY": "1"},
			wantX: 3, wantY: 1,
		},
		{
			name:  "asymmetric default target uses integer center",
			attrs: map[string]string{"order": "4 3", "kernelMatrix": "1 1 1 1 1 1 1 1 1 1 1 1"},
			wantX: 2, wantY: 1,
		},
		{
			name:    "negative target x",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetX": "-1"},
			wantErr: true,
		},
		{
			name:    "target x equals column count",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetX": "3"},
			wantErr: true,
		},
		{
			name:    "negative target y",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetY": "-1"},
			wantErr: true,
		},
		{
			name:    "target y equals row count",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetY": "2"},
			wantErr: true,
		},
		{
			name:    "fractional target",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetX": "1.5"},
			wantErr: true,
		},
		{
			name:    "target with trailing text",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetY": "1px"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: tc.attrs}
			_, _, _, _, _, targetX, targetY, _, _, err := parseConvolveMatrix(node)
			if tc.wantErr {
				if err == nil {
					t.Fatal("parseConvolveMatrix() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			if targetX != tc.wantX || targetY != tc.wantY {
				t.Errorf("target = (%d,%d), want (%d,%d)", targetX, targetY, tc.wantX, tc.wantY)
			}
		})
	}
}

// Consolidated from filter_default_current_input_region_render_test.go
func TestSVGFilterMergeNodeOmittedInputUsesCurrentResultRegion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
			<feFlood flood-color="blue" x="4" y="0" width="1" height="1"/>
			<feMerge><feMergeNode in="left"/><feMergeNode/></feMerge>
		</filter></defs>
		<rect width="5" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	left, middle, right := img.RGBAAt(0, 0), img.RGBAAt(2, 0), img.RGBAAt(4, 0)
	if left.R < 240 || left.B > 8 || left.A < 240 { t.Errorf("named merge input = %#v, want opaque red", left) }
	if middle.A != 0 { t.Errorf("outside merge input union = %#v, want transparent", middle) }
	if right.B < 240 || right.R > 8 || right.A < 240 { t.Errorf("default CURRENT merge input = %#v, want opaque blue", right) }
}

func TestSVGFilterBlendOmittedPrimaryInputUsesCurrentResultRegion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="1" primitiveUnits="userSpaceOnUse">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="left"/>
			<feFlood flood-color="blue" x="4" y="0" width="1" height="1"/>
			<feBlend in2="left" mode="normal"/>
		</filter></defs>
		<rect width="5" height="1" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 1})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	left, middle, right := img.RGBAAt(0, 0), img.RGBAAt(2, 0), img.RGBAAt(4, 0)
	if left.R < 240 || left.B > 8 || left.A < 240 { t.Errorf("explicit second blend input = %#v, want opaque red", left) }
	if middle.A != 0 { t.Errorf("outside blend input union = %#v, want transparent", middle) }
	if right.B < 240 || right.R > 8 || right.A < 240 { t.Errorf("default CURRENT blend input = %#v, want opaque blue", right) }
}

// Consolidated related SVG filter tests.
func TestFilterPrimitiveInputRegionBothBlendInputsDefaultToCurrent(t *testing.T) {
	current := image.Rect(1, 2, 4, 6)
	filterRegion := image.Rect(0, 0, 10, 10)
	primitive := &svgNode{name: "feBlend", attrs: map[string]string{}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, nil)
	if got != current { t.Fatalf("default feBlend input region = %v, want current region %v", got, current) }
}

func TestFilterPrimitiveInputRegionMultipleMergeNodesDefaultToCurrent(t *testing.T) {
	current := image.Rect(2, 1, 5, 4)
	filterRegion := image.Rect(0, 0, 10, 10)
	primitive := &svgNode{name: "feMerge", children: []*svgNode{
		{name: "feMergeNode", attrs: map[string]string{}},
		{name: "feMergeNode", attrs: map[string]string{}},
		{name: "feMergeNode", attrs: map[string]string{}},
	}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, nil)
	if got != current { t.Fatalf("multiple default feMergeNode input region = %v, want current region %v", got, current) }
}

func TestFilterPrimitiveInputRegionCurrentAndNamedMergeInputsUnion(t *testing.T) {
	current := image.Rect(1, 1, 3, 3)
	filterRegion := image.Rect(0, 0, 10, 10)
	primitive := &svgNode{name: "feMerge", children: []*svgNode{
		{name: "feMergeNode", attrs: map[string]string{}},
		{name: "feMergeNode", attrs: map[string]string{"in": "far"}},
	}}
	named := map[string]image.Rectangle{"far": image.Rect(7, 6, 9, 8)}
	want := image.Rect(1, 1, 9, 8)
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	if got != want { t.Fatalf("mixed feMergeNode input region = %v, want union %v", got, want) }
}
