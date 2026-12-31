package svg2image

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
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
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="16"><feOffset dx="2"/><feOffset dy="3"/></filter></defs>
		<rect x="1" y="1" width="2" height="2" fill="green" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=16,16
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	if got:=img.RGBAAt(3,4);got.G<100||got.A<240{t.Fatalf("chained filter output = %#v",got)}
	if got:=img.RGBAAt(3,1);got.A!=0{t.Fatalf("intermediate location should be transparent, got %#v",got)}
}

func TestSVGFilterRejectsUnsupportedPrimitives(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feUnsupported/></filter></defs>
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

func TestSVGFilterAllowsEmptyMergeForEmptyRegion(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "0", "height": "4"}}
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: []*svgNode{
		{name: "feMerge", attrs: map[string]string{}},
	}}
	err := applySVGFilter(dst, target, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), &temporarySurfaceBudget{}, "f")
	if err != nil {
		t.Fatalf("valid empty feMerge rejected for empty target geometry: %v", err)
	}
}

func TestSVGFilterValidatesNestedPrimitiveStructureForEmptyRegion(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "0", "height": "4"}}
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	cases := []struct {
		name string
		primitive *svgNode
	}{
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

func TestSVGFilterMergeNodeInputUnknownOrForwardReferenceFallsBackForEmptyRegion(t *testing.T) {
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
			if err != nil {
				t.Fatalf("merge input fallback for %q returned error: %v", tc.name, err)
			}
		})
	}
}

func TestSVGFilterPrimitiveUnknownOrForwardInputFallsBackForEmptyRegion(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "0", "height": "4"}}
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	cases := []struct {
		name string
		primitives []*svgNode
	}{
		{name: "unknown primary input", primitives: []*svgNode{{name: "feOffset", attrs: map[string]string{"in": "missing"}}}},
		{name: "unknown secondary input", primitives: []*svgNode{{name: "feBlend", attrs: map[string]string{"in2": "missing"}}}},
		{name: "forward secondary input", primitives: []*svgNode{{name: "feBlend", attrs: map[string]string{"in2": "later"}}, {name: "feFlood", attrs: map[string]string{"result": "later"}}}},
		{name: "earlier result input", primitives: []*svgNode{{name: "feFlood", attrs: map[string]string{"result": "earlier"}}, {name: "feOffset", attrs: map[string]string{"in": "earlier"}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
			filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: tc.primitives}
			err := applySVGFilter(dst, target, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), &temporarySurfaceBudget{}, "f")
			if err != nil { t.Fatalf("filter input fallback for %q returned error: %v", tc.name, err) }
		})
	}
}

func TestSVGFilterAcceptsZeroTurbulenceOctaves(t *testing.T) {
	cfg, err := parseTurbulence(&svgNode{
		name: "feTurbulence",
		attrs: map[string]string{"numOctaves": "0", "type": "fractalNoise"},
	}, image.Rect(0, 0, 8, 8))
	if err != nil {
		t.Fatalf("parse zero-octave turbulence: %v", err)
	}
	if cfg.octaves != 0 {
		t.Fatalf("parsed octave count = %d, want 0", cfg.octaves)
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
		{name: "missing convolution kernel", primitive: &svgNode{name: "feConvolveMatrix", attrs: map[string]string{}}},
		{name: "non-finite offset", primitive: &svgNode{name: "feOffset", attrs: map[string]string{"dx": "NaN"}}},
		{name: "offset exceeds viewport limit", primitive: &svgNode{name: "feOffset", attrs: map[string]string{"dy": "100"}}},
		{name: "unsupported blend mode", primitive: &svgNode{name: "feBlend", attrs: map[string]string{"in2": "SourceGraphic", "mode": "not-a-blend-mode"}}},
		{name: "missing blend input", primitive: &svgNode{name: "feBlend", attrs: map[string]string{"mode": "multiply"}}},
		{name: "empty blend secondary input", primitive: &svgNode{name: "feBlend", attrs: map[string]string{"in2": ""}}},
		{name: "whitespace composite secondary input", primitive: &svgNode{name: "feComposite", attrs: map[string]string{"in2": " \t "}}},
		{name: "empty displacement secondary input", primitive: &svgNode{name: "feDisplacementMap", attrs: map[string]string{"in2": "", "scale": "0"}}},
		{name: "missing composite input", primitive: &svgNode{name: "feComposite", attrs: map[string]string{"operator": "over"}}},
		{name: "unsupported composite operator", primitive: &svgNode{name: "feComposite", attrs: map[string]string{"in2": "SourceGraphic", "operator": "plus"}}},
		{name: "unsupported morphology operator", primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"operator": "open"}}},
		{name: "drop shadow offset exceeds limit", primitive: &svgNode{name: "feDropShadow", attrs: map[string]string{"dx": "100"}}},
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


func TestSVGFilterFloodPropertiesUseCSSInvalidValueFallbackAndClamping(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw string
		want float64
	}{
		{name: "invalid non-finite value uses initial", raw: "Inf", want: 1},
		{name: "negative value clamps to zero", raw: "-0.25", want: 0},
		{name: "value above one clamps to one", raw: "2", want: 1},
		{name: "percentage above one hundred clamps", raw: "150%", want: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feFlood", attrs: map[string]string{"flood-opacity": tc.raw}}
			got, err := computedSVGFilterFloodOpacity(node)
			if err != nil {
				t.Fatalf("computed flood-opacity: %v", err)
			}
			if got != tc.want {
				t.Fatalf("computed flood-opacity = %v, want %v", got, tc.want)
			}
		})
	}

	// Filter Effects Level 1 also applies flood properties to feDropShadow.
	shadow := &svgNode{name: "feDropShadow", attrs: map[string]string{
		"flood-color": "red", "flood-opacity": "25%",
	}}
	if got := computedSVGFilterFloodColor(shadow); color.NRGBAModel.Convert(got) != (color.NRGBA{R: 255, A: 255}) {
		t.Fatalf("feDropShadow flood-color = %#v, want opaque red", got)
	}
	if got, err := computedSVGFilterFloodOpacity(shadow); err != nil || got != 0.25 {
		t.Fatalf("feDropShadow flood-opacity = %v, %v; want 0.25, nil", got, err)
	}

	// Invalid CSS declarations are ignored by the cascade and resolve to the
	// property's initial value rather than making the filter invalid.
	flood := &svgNode{name: "feFlood", attrs: map[string]string{
		"style": "flood-color:not-a-color; flood-opacity:Inf",
	}}
	if got := computedSVGFilterFloodColor(flood); got != color.Black {
		t.Fatalf("invalid flood-color fallback = %#v, want initial black", got)
	}
	if got, err := computedSVGFilterFloodOpacity(flood); err != nil || got != 1 {
		t.Fatalf("invalid flood-opacity fallback = %v, %v; want 1, nil", got, err)
	}

	// A syntactically invalid author declaration is discarded before cascade,
	// allowing the lower-priority presentation attribute to remain effective.
	presentationFallback := &svgNode{name: "feFlood", attrs: map[string]string{
		"flood-color": "red", "flood-opacity": "40%",
		"style": "flood-color:not-a-color; flood-opacity:Inf",
	}}
	if got := computedSVGFilterFloodColor(presentationFallback); color.NRGBAModel.Convert(got) != (color.NRGBA{R: 255, A: 255}) {
		t.Fatalf("invalid style flood-color did not fall back to presentation attribute: %#v", got)
	}
	if got, err := computedSVGFilterFloodOpacity(presentationFallback); err != nil || got != 0.4 {
		t.Fatalf("invalid style flood-opacity fallback = %v, %v; want presentation value 0.4, nil", got, err)
	}

	// An invalid value only discovered after var() substitution is different:
	// the winning declaration becomes unset, so the non-inherited property
	// computes to its initial value rather than exposing a presentation hint.
	computedInvalid := &svgNode{name: "feFlood", attrs: map[string]string{
		"flood-opacity": "40%", "style": "flood-opacity:var(--missing-flood-opacity)",
	}}
	if got, err := computedSVGFilterFloodOpacity(computedInvalid); err != nil || got != 1 {
		t.Fatalf("invalid-at-computed-value flood-opacity = %v, %v; want initial 1, nil", got, err)
	}
}

func TestSVGFilterFloodPropertyFallbackDoesNotInvalidateEmptyTarget(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "0", "height": "4"}}
	parent := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	for _, primitive := range []*svgNode{
		{name: "feFlood", attrs: map[string]string{"flood-color": "not-a-color", "flood-opacity": "Inf"}},
		{name: "feDropShadow", attrs: map[string]string{"flood-color": "not-a-color", "flood-opacity": "2"}},
		{name: "feOffset", attrs: map[string]string{"color-interpolation-filters": "display-p3"}},
	} {
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: []*svgNode{primitive}}
		if err := applySVGFilter(dst, target, parent, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), &temporarySurfaceBudget{}, "f"); err != nil {
			t.Errorf("%s invalid CSS declaration must fall back instead of invalidating empty filter target: %v", primitive.name, err)
		}
	}
}

func TestSVGFilterSecondaryInputPreservesNonXMLWhitespaceIdentifier(t *testing.T) {
	// XML whitespace is only #x20, #x9, #xD and #xA. A non-breaking
	// space is part of the result identifier and must not be trimmed away
	// when validating the required in2 attribute.
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="2">
			<feFlood x="0" y="0" width="2" height="2" flood-color="blue" result=" "/>
			<feComposite in="SourceGraphic" in2=" " operator="in"/>
		</filter></defs>
		<rect width="4" height="2" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 4, Height: 2})
	if err != nil {
		t.Fatalf("Render() rejected a non-XML-whitespace in2 identifier: %v", err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := img.RGBAAt(x, y)
			if x < 2 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("pixel (%d,%d) = %#v, want opaque red from NBSP-named secondary input", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel (%d,%d) = %#v, want transparent outside NBSP-named secondary input region", x, y, got)
			}
		}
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


func TestSVGFilterReferenceCycleScanUsesComputedAncestorDisplay(t *testing.T) {
	for _, tc := range []struct {
		name, rootStyle, targetDisplay string
	}{
		{name: "ancestor custom property", rootStyle: "--target-display:none", targetDisplay: "var(--target-display)"},
		{name: "var fallback", targetDisplay: "var(--missing-target-display, none)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{"style": tc.rootStyle}}
			filter := &svgNode{name: "filter", parent: root}
			root.children = []*svgNode{filter}
			filter.children = []*svgNode{{name: "feImage", parent: filter, attrs: map[string]string{"href": "#hidden"}}}
			target := &svgNode{
				name: "g",
				parent: root,
				attrs: map[string]string{"style": "display:" + tc.targetDisplay},
				children: []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#hidden"}}},
			}
			target.children[0].parent = target
			ids := map[string]*svgNode{"hidden": target}
			if err := validateFilterImageReferenceCycles(filter, ids); err != nil {
				t.Fatalf("hidden referenced subtree should not be scanned: %v", err)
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
	got:=color.NRGBAModel.Convert(img.RGBAAt(4,4)).(color.NRGBA)
	if got.G<240||got.R>5||got.B>5||got.A<120||got.A>136{t.Fatalf("flood result = %#v, want straight-alpha green with about 50%% alpha",got)}
}

func TestSVGFilterHrefInheritanceAppliesPrimitiveUnitsToSubregion(t *testing.T) {
	base := &svgNode{
		name: "filter",
		attrs: map[string]string{"primitiveUnits": "objectBoundingBox"},
		children: []*svgNode{{name: "feImage", attrs: map[string]string{
			"x": "25%", "y": "20%", "width": "50%", "height": "40%",
		}}},
	}
	derived := &svgNode{name: "filter", attrs: map[string]string{"href": "#base"}}
	effective, err := resolveSVGFilterInheritance(derived, map[string]*svgNode{"base": base})
	if err != nil { t.Fatalf("resolve inherited primitiveUnits: %v", err) }
	if effective.attrs["primitiveUnits"] != "objectBoundingBox" {
		t.Fatalf("inherited primitiveUnits = %q, want objectBoundingBox", effective.attrs["primitiveUnits"])
	}
	if len(effective.children) != 1 { t.Fatalf("inherited primitive count = %d, want 1", len(effective.children)) }

	target := &svgNode{name: "rect", attrs: map[string]string{"x":"10","y":"20","width":"30","height":"15"}}
	viewport := image.Rect(0,0,200,200)
	got, err := svgFilterPrimitiveRegion(viewport, viewport, viewport, target, effective,
		effective.children[0], identity(), nil, 200, 200)
	if err != nil { t.Fatalf("calculate inherited objectBoundingBox primitive subregion: %v", err) }
	want := image.Rect(17,23,33,29)
	if got != want { t.Fatalf("inherited objectBoundingBox primitive subregion = %v, want %v", got, want) }
}

func TestSVGFilterHrefInheritanceLocalPrimitiveUnitsOverrideBase(t *testing.T) {
	base := &svgNode{name:"filter", attrs:map[string]string{"primitiveUnits":"objectBoundingBox"}}
	derived := &svgNode{name:"filter", attrs:map[string]string{"href":"#base","primitiveUnits":"userSpaceOnUse"}}
	effective, err := resolveSVGFilterInheritance(derived,map[string]*svgNode{"base":base})
	if err != nil { t.Fatalf("resolve Filter primitiveUnits override: %v",err) }
	if got:=effective.attrs["primitiveUnits"]; got!="userSpaceOnUse" {
		t.Fatalf("effective primitiveUnits = %q, want userSpaceOnUse",got)
	}
}

func TestSVGFilterHrefInheritanceTransformsOffsetWithObjectBoundingBoxUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<filter id="base" primitiveUnits="objectBoundingBox">
				<feOffset dx="0.5" in="SourceGraphic"/>
			</filter>
			<filter id="derived" href="#base"/>
		</defs>
		<rect width="8" height="8" fill="red" filter="url(#derived)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render inherited objectBoundingBox offset: %v", err) }
	left := img.RGBAAt(1, 4)
	shifted := img.RGBAAt(5, 4)
	if left.A > 5 { t.Fatalf("pixel before objectBoundingBox offset = %#v, want transparent", left) }
	if shifted.R < 240 || shifted.G > 5 || shifted.B > 5 || shifted.A < 240 {
		t.Fatalf("pixel after objectBoundingBox offset = %#v, want opaque red", shifted)
	}
}

func TestFilterPrimitiveDeviceRadiiCoordinateTransforms(t *testing.T) {
	tests := []struct {
		name string
		transform matrix
		x, y float64
		allowRotation bool
		wantX, wantY float64
		wantErr bool
	}{
		{name:"diagonal object bounding box", transform:matrix{a:8,d:4}, x:.1,y:.2,wantX:.8,wantY:.8},
		{name:"axis swap", transform:matrix{b:3,c:5}, x:.1,y:.2,wantX:1,wantY:.3},
		{name:"isotropic rotated blur", transform:matrix{b:2,c:-2}, x:.5,y:.5,allowRotation:true,wantX:1,wantY:1},
		{name:"isotropic quarter-turn morphology uses axis swap", transform:matrix{b:2,c:-2}, x:.5,y:.5,allowRotation:false,wantX:1,wantY:1},
		{name:"anisotropic quarter-turn morphology uses axis swap", transform:matrix{a:0,b:2,c:-1,d:0}, x:.5,y:1,allowRotation:false,wantX:1,wantY:1},
		{name:"anisotropic quarter-turn axis swap", transform:matrix{b:2,c:-1}, x:.5,y:1,allowRotation:true,wantX:1,wantY:1},
		{name:"shear rejected", transform:matrix{a:1,c:.5,d:1}, x:1,y:1,wantErr:true},
		{name:"zero radius remains a no-op under shear", transform:matrix{a:1,c:.5,d:1}, x:0,y:0,wantX:0,wantY:0},
	}
	for _, tt := range tests {
		t.Run(tt.name,func(t *testing.T) {
			gotX,gotY,err:=filterPrimitiveDeviceRadii(tt.transform,tt.x,tt.y,tt.allowRotation)
			if tt.wantErr {
				if !errors.Is(err,ErrUnsupportedTransform) { t.Fatalf("error = %v, want ErrUnsupportedTransform",err) }
				return
			}
			if err!=nil { t.Fatalf("filterPrimitiveDeviceRadii: %v",err) }
			if math.Abs(gotX-tt.wantX)>1e-9 || math.Abs(gotY-tt.wantY)>1e-9 {
				t.Fatalf("device radii = (%v,%v), want (%v,%v)",gotX,gotY,tt.wantX,tt.wantY)
			}
		})
	}
}

func TestInheritedObjectBoundingBoxUnitsScaleBlurAndMorphology(t *testing.T) {
	tests:=[]struct{name,primitive string; edgeX int}{
		{name:"Gaussian blur",primitive:`<feGaussianBlur stdDeviation="0.125"/>`},
		{name:"morphology dilation",primitive:`<feMorphology radius="0.25" operator="dilate"/>`,edgeX:1},
		{name:"drop shadow",primitive:`<feDropShadow dx="0.25" dy="0" stdDeviation="0.125" flood-color="black"/>`,edgeX:12},
	}
	for _,tt:=range tests {
		t.Run(tt.name,func(t *testing.T) {
			src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
				<defs>
					<filter id="base" primitiveUnits="objectBoundingBox" x="-100%" y="-100%" width="300%" height="300%">`+tt.primitive+`</filter>
					<filter id="derived" href="#base"/>
				</defs>
				<rect x="3" y="3" width="8" height="4" fill="red" filter="url(#derived)"/>
			</svg>`)
			opts:=DefaultOptions()
			opts.Width,opts.Height=16,12
			img,err:=Render(src,opts)
			if err!=nil { t.Fatalf("Render inherited primitive units for %s: %v",tt.name,err) }
			if img.RGBAAt(7,5).A==0 { t.Fatal("center pixel unexpectedly transparent") }
			if tt.edgeX>0 && img.RGBAAt(tt.edgeX,5).A==0 {
				t.Fatalf("morphology dilation did not reach x=%d; inherited objectBoundingBox radius was not applied",tt.edgeX)
			}
		})
	}
}

func TestSVGFilterHrefInheritanceRendersBasePrimitiveNodes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<filter id="base"><feFlood flood-color="#00ff00" flood-opacity="1"/></filter>
			<filter id="derived" href="#base"/>
		</defs>
		<rect width="8" height="8" fill="red" filter="url(#derived)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render inherited Filter primitive: %v", err) }
	got := img.RGBAAt(4, 4)
	if got.G < 240 || got.R > 5 || got.B > 5 || got.A < 240 {
		t.Fatalf("inherited feFlood result = %#v, want opaque green", got)
	}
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
	filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f", "filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2"}, children: []*svgNode{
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
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-4); got != want {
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

func TestSVGFilterUnresolvedPrimitiveInputFallsBackWithoutLeakingSource(t *testing.T) {
	dst:=image.NewRGBA(image.Rect(0,0,2,2))
	filter:=&svgNode{name:"filter",attrs:map[string]string{"id":"f"},children:[]*svgNode{{name:"feOffset",attrs:map[string]string{"in":"missing","dx":"1"}}}}
	node:=&svgNode{name:"rect",attrs:map[string]string{"width":"2","height":"2","fill":"red"}}
	budget:=&temporarySurfaceBudget{}
	parent:=svgStyle{fill:color.Black,currentColor:color.Black,visibility:"visible",strokeWidth:1,opacity:1,fillOpacity:1,strokeOpacity:1,lineCap:"butt",lineJoin:"miter",miterLimit:4}
	err:=applySVGFilter(dst,node,parent,identity(),nil,nil,map[string]*svgNode{"f":filter},make(map[string]bool),make(map[string]bool),budget,"f")
	if err!=nil{t.Fatalf("unresolved result input must fall back to the primitive default input: %v",err)}
	if budget.usedPixels!=0{t.Fatalf("temporary budget leaked %d pixels after filter completion",budget.usedPixels)}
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

func TestSVGFilterUnitEnumsRejectNonSVGWhitespace(t *testing.T) {
	tests := []struct {
		name string
		filterAttrs string
	}{
		{name: "filterUnits trailing NBSP", filterAttrs: `filterUnits="userSpaceOnUse "`},
		{name: "filterUnits leading EM SPACE", filterAttrs: `filterUnits=" userSpaceOnUse"`},
		{name: "primitiveUnits trailing NBSP", filterAttrs: `primitiveUnits="userSpaceOnUse "`},
		{name: "primitiveUnits leading EM SPACE", filterAttrs: `primitiveUnits=" objectBoundingBox"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><filter id="f" ` + tc.filterAttrs + ` x="0" y="0" width="8" height="8">
					<feOffset dx="0" dy="0"/>
				</filter></defs>
				<rect width="8" height="8" fill="red" filter="url(#f)"/>
			</svg>`)
			if _, err := Render(source, Options{Width: 8, Height: 8}); err == nil {
				t.Fatalf("Render() accepted non-SVG whitespace in %s", tc.name)
			}
		})
	}
}

func TestSVGFilterRegionNumbersRejectNonSVGWhitespace(t *testing.T) {
	tests := []struct {
		name string
		filterAttrs string
		primitiveAttrs string
	}{
		{name: "filter x leading NBSP", filterAttrs: `filterUnits="userSpaceOnUse" x=" 0" y="0" width="8" height="8"`},
		{name: "filter width trailing EM SPACE", filterAttrs: `filterUnits="userSpaceOnUse" x="0" y="0" width="8 " height="8"`},
		{name: "filter percentage with NBSP before percent", filterAttrs: `filterUnits="userSpaceOnUse" x="0" y="0" width="100 %" height="8"`},
		{name: "primitive x leading NBSP", primitiveAttrs: `x=" 0"`},
		{name: "primitive height trailing EM SPACE", primitiveAttrs: `height="8 "`},
		{name: "primitive percentage with NBSP before percent", primitiveAttrs: `width="100 %"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			filterAttrs := tc.filterAttrs
			if filterAttrs == "" {
				filterAttrs = `filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8"`
			}
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><filter id="f" ` + filterAttrs + `>
					<feOffset dx="0" dy="0" ` + tc.primitiveAttrs + `/>
				</filter></defs>
				<rect width="8" height="8" fill="red" filter="url(#f)"/>
			</svg>`)
			if _, err := Render(source, Options{Width: 8, Height: 8}); err == nil {
				t.Fatalf("Render() accepted non-SVG whitespace in %s", tc.name)
			}
		})
	}
}

func TestSVGFilterNumericAttributesRejectNonSVGWhitespace(t *testing.T) {
	tests := []struct {
		name string
		primitive string
	}{
		{name: "offset dx leading NBSP", primitive: `<feOffset dx=" 1" dy="0"/>`},
		{name: "composite coefficient trailing EM SPACE", primitive: `<feComposite in="SourceGraphic" in2="SourceGraphic" operator="arithmetic" k1="1 "/>`},
		{name: "component transfer slope leading NBSP", primitive: `<feComponentTransfer><feFuncR type="linear" slope=" 1"/></feComponentTransfer>`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8">` + tc.primitive + `</filter></defs>
				<rect width="8" height="8" fill="red" filter="url(#f)"/>
			</svg>`)
			if _, err := Render(source, Options{Width: 8, Height: 8}); err == nil {
				t.Fatalf("Render() accepted non-SVG whitespace in %s", tc.name)
			}
		})
	}
}

func TestSVGFilterNumberListsRejectNonSVGWhitespace(t *testing.T) {
	tests := []struct {
		name string
		primitive string
	}{
		{name: "gaussian blur stdDeviation", primitive: `<feGaussianBlur stdDeviation=" 1"/>`},
		{name: "color matrix values", primitive: `<feColorMatrix type="matrix" values="1,0,0,0,0, 0,1,0,0,0, 0,0,1,0,0, 0,0,0,1,0 "/>`},
		{name: "transfer tableValues", primitive: `<feComponentTransfer><feFuncR type="table" tableValues="0,0.5,1 "/></feComponentTransfer>`},
		{name: "turbulence baseFrequency", primitive: `<feTurbulence baseFrequency="0.1 0.2"/>`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8">` + tc.primitive + `</filter></defs>
				<rect width="8" height="8" fill="red" filter="url(#f)"/>
			</svg>`)
			if _, err := Render(source, Options{Width: 8, Height: 8}); err == nil {
				t.Fatalf("Render() accepted non-SVG whitespace in %s", tc.name)
			}
		})
	}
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
			_, err := svgFilterRegion(image.Rect(0, 0, 8, 8), target, filter, identity(), nil, 8, 8)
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
			_, err := svgFilterPrimitiveRegion(image.Rect(0, 0, 8, 8), image.Rectangle{}, image.Rect(0, 0, 8, 8), target, filter, primitive, identity(), nil, 8, 8)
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
	_, err := svgFilterPrimitiveRegion(image.Rect(0, 0, 8, 8), image.Rectangle{}, image.Rect(0, 0, 8, 8), target, filter, primitive, identity(), nil, 8, 8)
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

// TestApplyColorMatrixPreservesTransparentArithmeticRGB verifies that a
// component-wise arithmetic result with zero alpha still supplies its stored
// RGB values to a later color matrix. The alpha row deliberately makes the
// result opaque so the transformed RGB remains observable.
func TestApplyColorMatrixPreservesTransparentArithmeticRGB(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(src.Pix, []byte{128, 64, 32, 0})
	values := []float64{
		1, 0, 0, 0, 0,
		0, 1, 0, 0, 0,
		0, 0, 1, 0, 0,
		0, 0, 0, 0, 1,
	}
	for _, tc := range []struct {
		name      string
		linearRGB bool
	}{
		{name: "sRGB", linearRGB: false},
		{name: "linearRGB", linearRGB: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(src.Bounds())
			applyColorMatrixInColorSpace(dst, src, "matrix", values, tc.linearRGB)
			got := dst.RGBAAt(0, 0)
			want := color.RGBA{R: 128, G: 64, B: 32, A: 255}
			if got != want {
				t.Fatalf("matrix result from transparent arithmetic RGB = %#v, want %#v", got, want)
			}
		})
	}
}

func TestApplyColorMatrixLinearRGBPreservesExtendedArithmeticInput(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(src.Pix, []byte{128, 0, 0, 64})
	dst := image.NewRGBA(src.Bounds())
	matrix := []float64{
		0.2, 0, 0, 0, 0,
		0, 1, 0, 0, 0,
		0, 0, 1, 0, 0,
		0, 0, 0, 1, 0,
	}
	applyColorMatrixInColorSpace(dst, src, "matrix", matrix, true)
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{R: 64, A: 64}); got != want {
		t.Fatalf("linearRGB color-matrix extended input = %#v, want %#v", got, want)
	}
}

func TestApplyColorMatrixDoesNotClampArithmeticInputBeforeMatrix(t *testing.T) {
	// feComposite arithmetic may legally produce an RGB component greater
	// than alpha. The color matrix must receive the unassociated value (>1)
	// and apply its offset before clamping the matrix output.
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(src.Pix, []byte{128, 0, 0, 64})
	dst := image.NewRGBA(src.Bounds())
	matrix := []float64{
		1, 0, 0, 0, -1,
		0, 1, 0, 0, 0,
		0, 0, 1, 0, 0,
		0, 0, 0, 1, 0,
	}

	applyColorMatrix(dst, src, "matrix", matrix)
	got := dst.RGBAAt(0, 0)
	want := color.RGBA{R: 64, A: 64}
	if got != want {
		t.Fatalf("matrix result for arithmetic RGB>alpha input = %#v, want %#v", got, want)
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
	// Filter Effects defaults color-interpolation-filters to linearRGB.
	// Saturating pure red to luminance gives 0.2125 in linear light, which
	// converts back to approximately 127 in sRGB (not 54, the sRGB-space value).
	if got.A < 240 || got.R < 120 || got.R > 135 || got.G < 120 || got.G > 135 || got.B < 120 || got.B > 135 {
		t.Fatalf("saturate(0) result = %#v, want opaque neutral gray near 127 after linearRGB conversion", got)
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
		{"matrix", ""},
		{"saturate", ""},
		{"hueRotate", ""},
		{"luminanceToAlpha", ""},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feColorMatrix type="` + tc.kind + `" values="` + tc.values + `"/></filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`)
			opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
			if _, err := Render(src, opts); err == nil { t.Fatal("invalid color matrix parameters should be rejected") }
		})
	}
}




// L566: feFuncR/G/B/A select independent channels, and each function type
// applies its SVG default parameters when the corresponding attributes omit them.
func TestParseComponentTransferChannelAndTypeDefaults(t *testing.T) {
	primitive := &svgNode{name: "feComponentTransfer", children: []*svgNode{
		{name: "feFuncR", attrs: map[string]string{"type": "linear"}},
		{name: "feFuncG", attrs: map[string]string{"type": "gamma"}},
		{name: "feFuncB", attrs: map[string]string{"type": "identity"}},
		{name: "feFuncA", attrs: map[string]string{"type": "table", "tableValues": "0 1"}},
	}}
	got, err := parseComponentTransfer(primitive)
	if err != nil {
		t.Fatalf("parseComponentTransfer: %v", err)
	}
	if got[0].kind != "linear" || got[0].slope != 1 || got[0].intercept != 0 {
		t.Fatalf("feFuncR defaults = %#v, want linear slope=1 intercept=0", got[0])
	}
	if got[1].kind != "gamma" || got[1].amplitude != 1 || got[1].exponent != 1 || got[1].offset != 0 {
		t.Fatalf("feFuncG defaults = %#v, want gamma amplitude=1 exponent=1 offset=0", got[1])
	}
	if got[2].kind != "identity" {
		t.Fatalf("feFuncB = %#v, want identity", got[2])
	}
	if got[3].kind != "table" || !reflect.DeepEqual(got[3].values, []float64{0, 1}) {
		t.Fatalf("feFuncA = %#v, want table values [0 1]", got[3])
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

func TestParseComponentTransferAcceptsUnrestrictedFiniteNumbers(t *testing.T) {
	for _, tc := range []struct {
		name string
		node *svgNode
		want float64
	}{
		{name: "negative gamma exponent", node: &svgNode{name: "feFuncR", attrs: map[string]string{"type": "gamma", "exponent": "-1"}}, want: -1},
		{name: "large linear slope", node: &svgNode{name: "feFuncG", attrs: map[string]string{"type": "linear", "slope": "100"}}, want: 100},
		{name: "large table value", node: &svgNode{name: "feFuncB", attrs: map[string]string{"type": "table", "tableValues": "0 100 200"}}, want: 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fn, err := parseComponentTransferFunction(tc.node)
			if err != nil { t.Fatalf("parseComponentTransferFunction: %v", err) }
			var got float64
			switch fn.kind {
			case "gamma": got = fn.exponent
			case "linear": got = fn.slope
			case "table": got = fn.values[len(fn.values)-1]
			}
			if got != tc.want { t.Fatalf("parsed value = %v, want %v", got, tc.want) }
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
		`<feFuncG type="discrete" tableValues=""/>`,
		`<feFuncG type="discrete"/>`,
		`<feFuncA type="unknown"/>`,
		`<feFuncR type=""/>`,
		`<feFuncR type="linear" slope=""/>`,
		`<feFuncG type="linear" intercept=" "/>`,
		`<feFuncB type="gamma" amplitude=""/>`,
		`<feFuncA type="gamma" exponent=" "/>`,
		`<feColorMatrix type=""/>`,
		`<feComposite in2="SourceGraphic" operator=""/>`,
		`<feComposite in2="SourceGraphic" operator="arithmetic" k1=""/>`,
		`<feFuncR type="gamma" offset=""/>`,
		`<feFuncR type="linear" slope="NaN"/>`,
		`<feUnknown/>`,
	} {
		t.Run(primitive, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feComponentTransfer>`+primitive+`</feComponentTransfer></filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`)
			opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
			if _, err := Render(src, opts); err == nil { t.Fatal("invalid component transfer function should fail") }
		})
	}
}




// L567: feMorphology radius uses one or two non-negative SVG numbers;
// a single value applies to both axes and comma/whitespace separators are
// equivalent. Fractional values are preserved by parsing (raster support
// rounding is applied later by the primitive implementation).
func TestParseFilterMorphologyRadiusGrammar(t *testing.T) {
	for _, tc := range []struct {
		raw string
		wantX, wantY float64
	}{
		{raw: "2", wantX: 2, wantY: 2},
		{raw: "1 2", wantX: 1, wantY: 2},
		{raw: "1,2", wantX: 1, wantY: 2},
		{raw: "0", wantX: 0, wantY: 0},
		{raw: "0.25 1.5", wantX: 0.25, wantY: 1.5},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			x, y, err := parseFilterDeviation(tc.raw)
			if err != nil {
				t.Fatalf("parseFilterDeviation(%q): %v", tc.raw, err)
			}
			if x != tc.wantX || y != tc.wantY {
				t.Fatalf("parseFilterDeviation(%q) = (%v,%v), want (%v,%v)", tc.raw, x, y, tc.wantX, tc.wantY)
			}
		})
	}
	for _, raw := range []string{"1,", "1,,2", "1 2 3", "-1", "1 -2", "NaN", "Inf", "1x"} {
		t.Run("reject_"+raw, func(t *testing.T) {
			if _, _, err := parseFilterDeviation(raw); err == nil {
				t.Fatalf("parseFilterDeviation(%q) unexpectedly succeeded", raw)
			}
		})
	}
}

func TestSVGFilterMorphologyDisabledRadiusIsEditionSpecific(t *testing.T) {
	for _, version := range []struct {
		name string
		value SVGVersion
		wantInput bool
	}{
		{name: "SVG2", value: SVGVersion2, wantInput: true},
		{name: "SVG11", value: SVGVersion11},
	} {
		for _, operator := range []string{"erode", "dilate"} {
			for _, radius := range []string{`radius="0"`, `radius="1 0"`, `radius="0 1"`, ""} {
				name := "omitted-default"
				switch radius {
				case `radius="0"`: name = "both-zero"
				case `radius="1 0"`: name = "zero-y"
				case `radius="0 1"`: name = "zero-x"
				}
				t.Run(version.name+"/"+operator+"/"+name, func(t *testing.T) {
					src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="5">
						<defs><filter id="m"><feMorphology operator="` + operator + `" ` + radius + `/></filter></defs>
						<rect x="2" y="2" width="1" height="1" fill="#804020" filter="url(#m)"/>
					</svg>`)
					img, err := Render(src, Options{Width: 5, Height: 5, SVGVersion: version.value})
					if err != nil { t.Fatalf("Render(): %v", err) }
					for y := 0; y < 5; y++ {
						for x := 0; x < 5; x++ {
							want := color.RGBA{}
							if version.wantInput && x == 2 && y == 2 { want = color.RGBA{R:128, G:64, B:32, A:255} }
							if got := img.RGBAAt(x, y); got != want {
								t.Errorf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
							}
						}
					}
				})
			}
		}
	}
}

func TestSVGFilterMorphologyFractionalRadiusRoundsToNearestDevicePixel(t *testing.T) {
	render := func(operator, radius string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9">
			<defs><filter id="m" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="9">
				<feMorphology operator="` + operator + `" radius="` + radius + `"/>
			</filter></defs>
			<rect x="3" y="3" width="3" height="3" fill="#804020" filter="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 9, Height: 9, SVGVersion: SVGVersion2})
		if err != nil { t.Fatalf("Render(operator=%q, radius=%q): %v", operator, radius, err) }
		return append([]byte(nil), img.Pix...)
	}
	for _, operator := range []string{"erode", "dilate"} {
		t.Run(operator, func(t *testing.T) {
			for _, pair := range [][2]string{
				{"0.49", "0"},
				{"0.5", "1"},
				{"1.49", "1"},
				{"1.5", "2"},
			} {
				got, want := render(operator, pair[0]), render(operator, pair[1])
				if !bytes.Equal(got, want) {
					t.Errorf("radius %s should quantize to the same device-pixel kernel as radius %s", pair[0], pair[1])
				}
			}
		})
	}
}

func TestSVGFilterMorphologyNegativeRadiusIsEditionSpecific(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="5">
		<defs><filter id="m"><feMorphology radius="-1"/></filter></defs>
		<rect x="2" y="2" width="1" height="1" fill="#804020" filter="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 5, Height: 5, SVGVersion: SVGVersion2})
	if err != nil { t.Fatalf("SVG 2 negative radius should disable the primitive: %v", err) }
	if got, want := img.RGBAAt(2, 2), (color.RGBA{R:128, G:64, B:32, A:255}); got != want {
		t.Fatalf("SVG 2 pass-through pixel = %#v, want %#v", got, want)
	}
	if _, err := Render(src, Options{Width: 5, Height: 5, SVGVersion: SVGVersion11}); err == nil {
		t.Fatal("SVG 1.1 negative radius must be rejected")
	}
	invalidOperator := []byte(strings.Replace(string(src), `<feMorphology radius="-1"/>`, `<feMorphology radius="-1" operator="open"/>`, 1))
	if _, err := Render(invalidOperator, Options{Width: 5, Height: 5, SVGVersion: SVGVersion2}); err == nil {
		t.Fatal("a disabled SVG 2 morphology primitive must still reject an invalid operator")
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

func TestSVGFilterBlendRejectsExplicitEmptyMode(t *testing.T) {
 for _,mode:=range []string{`mode=""`,`mode=" "`} {
  t.Run(mode,func(t *testing.T){
   src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feBlend in2="SourceGraphic" `+mode+`/></filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`)
   opts:=DefaultOptions();opts.Width,opts.Height=8,8
   if _,err:=Render(src,opts);err==nil{t.Fatal("explicit empty blend mode should be rejected")}
  })
 }
}


func TestSVGFilterMorphologyRejectsInvalidParameters(t *testing.T) {
	for _, primitive := range []string{
		`<feMorphology operator="unknown" radius="1"/>`,
		`<feMorphology operator="" radius="1"/>`,
		`<feMorphology operator=" " radius="1"/>`,
		`<feMorphology operator="dilate" radius=""/>`,
		`<feMorphology operator="dilate" radius=" "/>`,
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
		mode      string
		want      uint8
		wantAlpha uint8
	}{
		{mode: "duplicate", want: 30, wantAlpha: 255},
		{mode: "wrap", want: 20, wantAlpha: 255},
		// edgeMode="none" supplies transparent black for an out-of-bounds
		// tap. When the only non-zero kernel coefficient samples outside
		// the source, all four convolved channels (including alpha) are zero.
		{mode: "none", want: 0, wantAlpha: 0},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			dst := image.NewRGBA(bounds)
			// The first kernel coefficient maps to the final source tap, two
			// pixels right of the output and beyond the right image edge.
			convolveMatrixRGBA(dst, src, []float64{1, 0, 0}, 3, 1, 1, 0, 0, 0, tc.mode, false)
			got := dst.RGBAAt(bounds.Max.X-1, bounds.Min.Y)
			if got.R != tc.want || got.G != tc.want || got.B != tc.want || got.A != tc.wantAlpha {
				t.Fatalf("edgeMode %q result = %#v, want RGB channels %d and alpha %d", tc.mode, got, tc.want, tc.wantAlpha)
			}
		})
	}
}

// TestConvolveMatrixPreserveAlphaUnpremultipliesBeforeConvolution verifies
// that transparent and partially transparent neighbors contribute their
// unassociated color values, then the result is premultiplied by center alpha.
func TestConvolveMatrixPreserveAlphaUnpremultipliesBeforeConvolution(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{R: 64, A: 128})
	src.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})
	for _, tc := range []struct {
		name string
		render func(*image.RGBA, *image.RGBA)
	}{
		{name: "pixel-grid", render: func(dst, src *image.RGBA) {
			convolveMatrixRGBA(dst, src, []float64{0.5, 0.5}, 2, 1, 1, 0, 0, 0, "duplicate", true)
		}},
		{name: "kernel-unit-length", render: func(dst, src *image.RGBA) {
			convolveMatrixRGBAWithUnitLength(dst, src, []float64{0.5, 0.5}, 2, 1, 1, 0, 0, 0, "duplicate", true,
				matrix{a: 1, d: 1}, matrix{a: 0, d: 0})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(bounds)
			tc.render(dst, src)
			if got := dst.RGBAAt(0, 0); got.R != 96 || got.A != 128 {
				t.Fatalf("preserveAlpha convolution pixel = %#v, want premultiplied red=96 alpha=128", got)
			}
		})
	}
}

// TestConvolveMatrixBiasScalesWithSourceAlpha verifies the SVG 1.1
// bias*ALPHA term is added to each color component. preserveAlpha then
// re-premultiplies those components using the original center alpha.
func TestConvolveMatrixBiasScalesWithSourceAlpha(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 64, A: 128})
	for _, tc := range []struct {
		name string
		preserveAlpha bool
		want color.RGBA
	}{
		{name: "preserved", preserveAlpha: true, want: color.RGBA{R: 16, G: 16, B: 16, A: 128}},
		{name: "convolved", preserveAlpha: false, want: color.RGBA{R: 32, G: 32, B: 32, A: 64}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(src.Bounds())
			convolveMatrixRGBA(dst, src, []float64{0}, 1, 1, 1, 0.25, 0, 0, "duplicate", tc.preserveAlpha)
			if got := dst.RGBAAt(0, 0); got != tc.want {
				t.Fatalf("bias result = %#v, want %#v", got, tc.want)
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

// TestConvolveMatrixNumberListsUseSVGWhitespace verifies that numeric
// attributes accept SVG whitespace but do not inherit Go's broader Unicode
// whitespace trimming behavior.
func TestConvolveMatrixNumberListsUseSVGWhitespace(t *testing.T) {
	for _, tc := range []struct {
		name string
		attrs map[string]string
	}{
		{name: "order-nbsp", attrs: map[string]string{"order": "\u00a01", "kernelMatrix": "1"}},
		{name: "kernel-leading-nbsp", attrs: map[string]string{"order": "1", "kernelMatrix": "\u00a01"}},
		{name: "kernel-trailing-nbsp", attrs: map[string]string{"order": "1", "kernelMatrix": "1\u00a0"}},
		{name: "divisor-nbsp", attrs: map[string]string{"order": "1", "kernelMatrix": "1", "divisor": "\u00a01"}},
		{name: "target-nbsp", attrs: map[string]string{"order": "1", "kernelMatrix": "1", "targetX": "\u00a00"}},
		{name: "edge-mode-nbsp", attrs: map[string]string{"order": "1", "kernelMatrix": "1", "edgeMode": "\u00a0wrap"}},
		{name: "preserve-alpha-nbsp", attrs: map[string]string{"order": "1", "kernelMatrix": "1", "preserveAlpha": "true\u00a0"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(&svgNode{attrs: tc.attrs}); err == nil {
				t.Fatal("non-SVG Unicode whitespace must be rejected")
			}
		})
	}
	for _, tc := range []struct {
		name string
		attrs map[string]string
	}{
		{name: "order-xml-whitespace", attrs: map[string]string{"order": "\t1\r", "kernelMatrix": "1"}},
		{name: "kernel-xml-whitespace", attrs: map[string]string{"order": "1", "kernelMatrix": "\n1\t"}},
		{name: "edge-mode-xml-whitespace", attrs: map[string]string{"order": "1", "kernelMatrix": "1", "edgeMode": "\twrap\r"}},
		{name: "preserve-alpha-xml-whitespace", attrs: map[string]string{"order": "1", "kernelMatrix": "1", "preserveAlpha": "\ntrue\t"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(&svgNode{attrs: tc.attrs}); err != nil {
				t.Fatalf("SVG whitespace should be accepted: %v", err)
			}
		})
	}
}

// TestConvolveMatrixNumberListsRequireCommaWsp enforces the SVG number-optional-number
// and list-of-numbers separators instead of treating a sign as an implicit separator.
func TestConvolveMatrixNumberListsRequireCommaWsp(t *testing.T) {
	for _, tc := range []struct {
		name string
		attrs map[string]string
	}{
		{name: "kernel-sign-without-comma-wsp", attrs: map[string]string{"order": "2", "kernelMatrix": "1-1 1 1"}},
		{name: "order-sign-without-comma-wsp", attrs: map[string]string{"order": "3+2", "kernelMatrix": "1 1 1 1 1 1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(&svgNode{attrs: tc.attrs}); err == nil {
				t.Fatal("number-list values separated only by a sign must be rejected")
			}
		})
	}
	for _, tc := range []struct {
		name string
		attrs map[string]string
	}{
		{name: "order-comma", attrs: map[string]string{"order": "3,2", "kernelMatrix": "1 1 1 1 1 1"}},
		{name: "order-whitespace", attrs: map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1"}},
		{name: "kernel-comma-before-negative", attrs: map[string]string{"order": "2", "kernelMatrix": "1,-1 1 1"}},
		{name: "kernel-whitespace-before-negative", attrs: map[string]string{"order": "2", "kernelMatrix": "1 -1 1 1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(&svgNode{attrs: tc.attrs}); err != nil {
				t.Fatalf("valid number list rejected: %v", err)
			}
		})
	}
}

func TestConvolveMatrixOrderSVG2TruncatesAndSVG11RequiresIntegers(t *testing.T) {
	for _, tc := range []struct {
		name string
		order string
		columns, rows int
	}{
		{name: "single fractional value", order: "2.9", columns: 2, rows: 2},
		{name: "two fractional values", order: "2.9 1.8", columns: 2, rows: 1},
		{name: "scientific notation", order: "2e0", columns: 2, rows: 2},
		{name: "integer-valued decimal notation", order: "3.0 2", columns: 3, rows: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			kernel := strings.TrimSpace(strings.Repeat("1 ", tc.columns*tc.rows))
			_, columns, rows, _, _, _, _, _, _, err := parseConvolveMatrix(&svgNode{attrs: map[string]string{
				"order": tc.order, "kernelMatrix": kernel,
			}}, SVGVersion2)
			if err != nil {
				t.Fatalf("SVG 2 order %q rejected: %v", tc.order, err)
			}
			if columns != tc.columns || rows != tc.rows {
				t.Fatalf("order %q parsed as %dx%d, want %dx%d", tc.order, columns, rows, tc.columns, tc.rows)
			}
		})
	}
	if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(&svgNode{attrs: map[string]string{
		"order": "2.9", "kernelMatrix": "1 1 1 1",
	}}, SVGVersion11); err == nil {
		t.Fatal("SVG 1.1 must reject non-integer order values")
	}
}

func TestConvolveMatrixOrderSVG2TruncationBoundary(t *testing.T) {
	tests := []struct {
		name        string
		order       string
		columns, rows int
		wantErr     bool
	}{
		{name: "positive fraction truncates toward zero", order: "1.9", columns: 1, rows: 1},
		{name: "fractional exponent truncates toward zero", order: "1.9e0 2.9", columns: 1, rows: 2},
		{name: "positive fraction below one truncates to zero", order: "0.9", wantErr: true},
		{name: "negative fraction truncates to zero", order: "-0.9", wantErr: true},
		{name: "negative fraction truncates to negative one", order: "-1.9", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			count := tc.columns * tc.rows
			if tc.wantErr {
				count = 1
			}
			kernel := strings.TrimSpace(strings.Repeat("1 ", count))
			_, columns, rows, _, _, _, _, _, _, err := parseConvolveMatrix(
				&svgNode{name: "feConvolveMatrix", attrs: map[string]string{
					"order": tc.order, "kernelMatrix": kernel,
				}}, SVGVersion2,
			)
			if tc.wantErr {
				if err == nil {
					t.Fatal("parseConvolveMatrix() error = nil, want error after truncation")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			if columns != tc.columns || rows != tc.rows {
				t.Fatalf("order %q parsed as %dx%d, want %dx%d", tc.order, columns, rows, tc.columns, tc.rows)
			}
		})
	}
}

func TestConvolveMatrixOrderAllowsNonSquareKernelBeyondNine(t *testing.T) {
	for _, tc := range []struct {
		name string
		order string
		columns, rows int
	}{
		{name: "10 by 1", order: "10 1", columns: 10, rows: 1},
		{name: "10 by 10", order: "10", columns: 10, rows: 10},
		{name: "12 by 9", order: "12 9", columns: 12, rows: 9},
	} {
		t.Run(tc.name, func(t *testing.T) {
			kernel := strings.TrimSpace(strings.Repeat("1 ", tc.columns*tc.rows))
			_, columns, rows, _, _, _, _, _, _, err := parseConvolveMatrix(&svgNode{attrs: map[string]string{
				"order": tc.order, "kernelMatrix": kernel,
			}}, SVGVersion2)
			if err != nil {
				t.Fatalf("%dx%d kernel should not be rejected by a fixed protocol cap: %v", tc.columns, tc.rows, err)
			}
			if columns != tc.columns || rows != tc.rows {
				t.Fatalf("parsed order = %dx%d, want %dx%d", columns, rows, tc.columns, tc.rows)
			}
		})
	}
}

// TestConvolveMatrixZeroSumKernelDefaultsDivisorToOne distinguishes an
// omitted divisor from an explicitly invalid zero divisor under SVG 1.1.
func TestConvolveMatrixZeroSumKernelDefaultsDivisorToOne(t *testing.T) {
	node := &svgNode{attrs: map[string]string{"order": "2", "kernelMatrix": "1 -1"}}
	_, _, _, divisor, _, _, _, _, _, err := parseConvolveMatrix(node)
	if err != nil {
		t.Fatalf("omitted divisor with zero-sum kernel: %v", err)
	}
	if divisor != 1 {
		t.Fatalf("default divisor = %v, want 1", divisor)
	}
	node.attrs["divisor"] = "0"
	if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node, SVGVersion11); err == nil {
		t.Fatal("explicit divisor=0 must be rejected by SVG 1.1")
	}
	_, _, _, divisor, _, _, _, _, _, err = parseConvolveMatrix(node, SVGVersion2)
	if err != nil || divisor != 1 {
		t.Fatalf("SVG 2 explicit zero divisor = %v, err %v; want fallback 1 for zero-sum kernel", divisor, err)
	}
}

func TestSVGFilterConvolveMatrixRejectsInvalidParameters(t *testing.T) {
	for _,primitive:=range []string{
		`<feConvolveMatrix/>`,
		`<feConvolveMatrix order="3 3" kernelMatrix="1 2"/>`,
		`<feConvolveMatrix order="10" kernelMatrix="1"/>`,
		`<feConvolveMatrix order="1" kernelMatrix="1" targetX="-1"/>`,
		`<feConvolveMatrix order="1" kernelMatrix="1" edgeMode="invalid"/>`,
		`<feConvolveMatrix order="1" kernelMatrix="1" preserveAlpha="yes"/>`,
		`<feConvolveMatrix order="" kernelMatrix="1"/>`,
		`<feConvolveMatrix order="1" kernelMatrix="1" divisor=""/>`,
		`<feConvolveMatrix order="1" kernelMatrix="1" divisor="0"/>`,
		`<feConvolveMatrix order="1" kernelMatrix="1" bias=" "/>`,
		`<feConvolveMatrix order="1" kernelMatrix="1" targetX=""/>`,
		`<feConvolveMatrix order="1" kernelMatrix="1" targetY=" "/>`,
		`<feConvolveMatrix order="1" kernelMatrix="1" edgeMode=""/>`,
		`<feConvolveMatrix order="1" kernelMatrix="1" preserveAlpha=""/>`,
	} {
		t.Run(primitive,func(t *testing.T){
			src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f">`+primitive+`</filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`)
			opts:=DefaultOptions();opts.Width,opts.Height,opts.SVGVersion=8,8,SVGVersion11
			if _,err:=Render(src,opts);err==nil{t.Fatal("invalid SVG 1.1 convolve matrix parameters should fail")}
		})
	}
}



func TestSVGFilterTurbulencePrimitiveFloatTileBoundsPreservesFractionalEdges(t *testing.T) {
	cases := []struct {
		name      string
		transform matrix
		want      turbulenceTileBounds
	}{
		{
			name:      "scale and translation",
			transform: matrix{a: 2, d: 3, e: -4, f: 5},
			want:      turbulenceTileBounds{minX: -1.5, minY: -2.5, maxX: 15.5, maxY: 23.375},
		},
		{
			name:      "quarter turn",
			transform: matrix{b: 1, c: -1, e: 3, f: 4},
			want:      turbulenceTileBounds{minX: -3.125, minY: 5.25, maxX: 5.5, maxY: 13.75},
		},
		{
			name:      "shear",
			transform: matrix{a: 1, b: 0.5, c: 0.25, d: 1},
			want:      turbulenceTileBounds{minX: 0.625, minY: -1.875, maxX: 11.28125, maxY: 11},
		},
	}
	raster := floatBounds{minX: 1.25, minY: -2.5, maxX: 9.75, maxY: 6.125, valid: true}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := svgFilterTurbulencePrimitiveFloatTileBounds(tc.transform, raster)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("float tile = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestSVGFilterTurbulencePrimitiveFloatTileBoundsRejectsInvalidInput(t *testing.T) {
	cases:=[]struct{name string;bounds floatBounds;transform matrix}{
		{name:"empty",bounds:floatBounds{},transform:identity()},
		{name:"degenerate",bounds:floatBounds{minX:1,minY:2,maxX:1,maxY:4,valid:true},transform:identity()},
		{name:"invalid transform",bounds:floatBounds{minX:0,minY:0,maxX:2,maxY:2,valid:true},transform:matrix{a:math.NaN(),d:1}},
	}
	for _,tc:=range cases { t.Run(tc.name,func(t *testing.T){
		if _,err:=svgFilterTurbulencePrimitiveFloatTileBounds(tc.transform,tc.bounds);err==nil { t.Fatal("expected invalid float stitch tile to fail") }
	}) }
}

func TestSVGFilterTurbulenceIsDeterministic(t *testing.T) {
	render:=func() *image.RGBA {
		src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24"><defs><filter id="f"><feTurbulence type="fractalNoise" baseFrequency="0.08 0.12" numOctaves="3" seed="17"/></filter></defs><rect width="24" height="24" fill="white" filter="url(#f)"/></svg>`)
		opts:=DefaultOptions();opts.Width,opts.Height=24,24
		img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
		return img
	}
	a,b:=render(),render()
	if !bytes.Equal(a.Pix,b.Pix){t.Fatal("same turbulence seed must produce identical pixels")}
	if a.RGBAAt(5,5)==a.RGBAAt(15,15){t.Fatal("turbulence should produce spatial variation")}
}

func TestRenderTurbulenceZeroOctavesUsesZeroSumMapping(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fractal bool
		want    color.RGBA
	}{
		{name: "turbulence", want: color.RGBA{}},
		{name: "fractalNoise", fractal: true, want: color.RGBA{R: 64, G: 64, B: 64, A: 128}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img := image.NewRGBA(image.Rect(0, 0, 3, 2))
			renderTurbulence(img, turbulenceConfig{
				tile: img.Bounds(), octaves: 0, fractal: tc.fractal,
			})
			for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
				for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
					if got := img.RGBAAt(x, y); got != tc.want {
						t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, got, tc.want)
					}
				}
			}
		})
	}
}

func TestSVGFilterTurbulenceModesAndDefaults(t *testing.T) {
	for _,primitive:=range []string{
		`<feTurbulence/>`,
		`<feTurbulence type="turbulence" baseFrequency="0.1" numOctaves="2"/>`,
		`<feTurbulence type="fractalNoise" baseFrequency="0.1 0.2" numOctaves="4" seed="9"/>`,
		`<feTurbulence numOctaves="0"/>`,
		`<feTurbulence numOctaves="-0"/>`,
		`<feTurbulence numOctaves="+2"/>`,
		`<feTurbulence numOctaves="9"/>`,
		`<feTurbulence numOctaves="999999999999999999999999999999"/>`,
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
		`<feTurbulence numOctaves="-1"/>`,
		`<feTurbulence numOctaves="1.5"/>`,
		`<feTurbulence seed="NaN"/>`,
		`<feTurbulence seed="0x1p2"/>`,
		`<feTurbulence stitchTiles="invalid"/>`,
		`<feTurbulence baseFrequency=""/>`,
		`<feTurbulence numOctaves=""/>`,
		`<feTurbulence seed=" "/>`,
		`<feTurbulence type=""/>`,
		`<feTurbulence stitchTiles=""/>`,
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
		`<feDisplacementMap in2="SourceGraphic" scale=""/>`,
		`<feDisplacementMap in2="SourceGraphic" xChannelSelector=""/>`,
		`<feDisplacementMap in2="SourceGraphic" yChannelSelector=" "/>`,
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
	table := newTurbulenceNoiseTable(23)
	stitch := &turbulenceStitchInfo{width: 4, height: 3, wrapX: turbulencePerlinN + 4, wrapY: turbulencePerlinN + 3}
	for _, point := range []struct{x,y float64}{{0.25,0.75},{1.5,2.25},{3.9,1.1}} {
		for channel := 0; channel < 4; channel++ {
			got := turbulenceNoise(point.x, point.y, &table, channel, stitch)
			want := turbulenceNoise(point.x+4, point.y+3, &table, channel, stitch)
			if math.Abs(got-want) > 1e-12 { t.Fatalf("stitched noise channel %d does not repeat at tile period: got %v, want %v", channel, got, want) }
		}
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
func FuzzMorphologyLineMatchesNaiveWindowByteRadius(f *testing.F) {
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
	tileFilterSurface(got, src, src.Bounds())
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
	tileFilterSurface(dst, src, src.Bounds())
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

func TestSVGFilterCompositeArithmeticClampsChannelsIndependentlyOfAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{R: 64, A: 128})
	empty := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)

	// SVG 1.1 arithmetic is component-wise. k2=-1 and k4=1 produce
	// RGB values above alpha; only the per-channel [0,1] clamp applies.
	compositeFilterSurfaces(dst, src, empty, "arithmetic", [4]float64{0, -1, 0, 1})
	got := dst.RGBAAt(0, 0)
	want := color.RGBA{R: 191, G: 255, B: 255, A: 127}
	if got != want {
		t.Fatalf("arithmetic result = %#v, want independently clamped %#v", got, want)
	}
	if got.R <= got.A || got.G <= got.A || got.B <= got.A {
		t.Fatalf("fixture must preserve RGB components greater than alpha: %#v", got)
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


func TestSVGCompositeArithmeticFiveStepPremultipliedIntermediateExample(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
		<defs><filter id="arithmetic" color-interpolation-filters="sRGB">
			<feComposite operator="arithmetic" in="SourceGraphic" in2="SourceGraphic" k1="0" k2="0.2" k3="0" k4="0" result="rgba02"/>
			<feComposite operator="arithmetic" in="SourceAlpha" in2="SourceAlpha" k1="0" k2="0.3" k3="0" k4="0" result="alpha05"/>
			<feComposite operator="arithmetic" in="rgba02" in2="alpha05" k1="0" k2="1" k3="1" k4="0" result="tmp"/>
			<feComposite operator="arithmetic" in="SourceGraphic" in2="tmp" k1="0" k2="1" k3="-1" k4="0" result="difference"/>
			<feComposite operator="arithmetic" in="tmp" in2="SourceGraphic" k1="0" k2="1" k3="1" k4="0"/>
		</filter></defs>
		<rect width="1" height="1" fill="#00ff00" filter="url(#arithmetic)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 1, Height: 1})
	if err != nil {
		t.Fatalf("Render(five-step arithmetic intermediate example): %v", err)
	}
	if got, want := img.RGBAAt(0, 0), (color.RGBA{G: 255, A: 255}); got != want {
		t.Fatalf("five-step arithmetic result = %#v, want %#v; invalid intermediate RGB must survive until the final arithmetic step", got, want)
	}
}

func TestSVGFilterArithmeticFinalDeviceCompositeNormalizesExtendedChannels(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	current := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)
	// The primitive result is valid component-wise arithmetic output but is
	// not a valid premultiplied pixel: red exceeds alpha.
	copy(current.Pix, []byte{255, 0, 0, 128})
	compositeSVGFilterDeviceSurface(dst, current, bounds, 1, nil)
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{R: 128, A: 128}); got != want {
		t.Fatalf("final device composite = %#v, want normalized premultiplied %#v", got, want)
	}

	// A zero-alpha arithmetic intermediate may carry RGB for later filter
	// primitives, but contributes no color to the final device surface.
	clear(current.Pix)
	copy(current.Pix, []byte{128, 64, 32, 0})
	clear(dst.Pix)
	compositeSVGFilterDeviceSurface(dst, current, bounds, 1, nil)
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("zero-alpha final arithmetic composite = %#v, want transparent black", got)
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

func TestSVGFilterDropShadowDefaultDeviationIsTwo(t *testing.T) {
	render := func(deviation string) []byte {
		t.Helper()
		attribute := ""
		if deviation != "" {
			attribute = ` stdDeviation="` + deviation + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
			<defs><filter id="shadow" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="16">
				<feDropShadow dx="3" dy="2" flood-color="blue" flood-opacity="0.75"` + attribute + `/>
			</filter></defs>
			<rect x="5" y="5" width="3" height="3" fill="red" filter="url(#shadow)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 16, Height: 16})
		if err != nil { t.Fatalf("Render(stdDeviation=%q): %v", deviation, err) }
		return append([]byte(nil), img.Pix...)
	}
	omitted := render("")
	explicitTwo := render("2")
	if !bytes.Equal(omitted, explicitTwo) {
		t.Fatal("omitted feDropShadow stdDeviation must match the specified initial value 2")
	}
	zero := render("0")
	if bytes.Equal(omitted, zero) {
		t.Fatal("omitted feDropShadow stdDeviation must blur by the default radius, unlike explicit zero")
	}
}

func TestSVGFilterDropShadowDefaultOffsetsAreTwo(t *testing.T) {
	render := func(offsets string) []byte {
		t.Helper()
		attribute := ""
		if offsets != "" {
			attribute = " " + offsets
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
			<defs><filter id="shadow" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="16">
				<feDropShadow stdDeviation="0" flood-color="black"` + attribute + `/>
			</filter></defs>
			<rect x="3" y="3" width="2" height="2" fill="red" filter="url(#shadow)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 16, Height: 16})
		if err != nil { t.Fatalf("Render(offsets=%q): %v", offsets, err) }
		return append([]byte(nil), img.Pix...)
	}
	omitted := render("")
	explicitDefaults := render(`dx="2" dy="2"`)
	if !bytes.Equal(omitted, explicitDefaults) {
		t.Fatal("omitted feDropShadow dx/dy must match their initial values 2")
	}
	explicitZero := render(`dx="0" dy="0"`)
	if bytes.Equal(omitted, explicitZero) {
		t.Fatal("omitted feDropShadow dx/dy must offset the shadow by the default vector (2,2)")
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
		`<feDropShadow dx=""/>`,
		`<feDropShadow dy=" "/>`,
		`<feOffset dx=""/>`,
		`<feOffset dy=" "/>`,
	}
	for _, primitive := range cases {
		t.Run(primitive, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f">` + primitive + `</filter></defs><rect width="4" height="4" fill="red" filter="url(#f)"/></svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			if _, err := Render(src, opts); err == nil {
				t.Fatal("invalid feDropShadow geometry parameters should fail")
			}
		})
	}
}

func TestSVGFilterDropShadowFloodPropertiesUseCSSFallback(t *testing.T) {
	primitives := []string{
		`<feDropShadow flood-opacity="1.5"/>`,
		`<feDropShadow flood-color="not-a-color"/>`,
		`<feDropShadow style="flood-color:not-a-color; flood-opacity:Inf"/>`,
	}
	for _, primitive := range primitives {
		t.Run(primitive, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f">` + primitive + `</filter></defs><rect width="4" height="4" fill="red" filter="url(#f)"/></svg>`)
			if _, err := Render(src, Options{Width: 8, Height: 8}); err != nil {
				t.Fatalf("invalid CSS flood property must fall back instead of invalidating feDropShadow: %v", err)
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

func TestOffsetRGBAFloatPreservesZeroAlphaArithmeticRGB(t *testing.T) {
	bounds := image.Rect(-1, 2, 3, 4)
	src, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
	copy(src.Pix[src.PixOffset(0, 2):], []byte{200, 100, 50, 0})
	offsetRGBAFloat(dst, src, 0.5, 0)

	want := color.RGBA{R: 100, G: 50, B: 25, A: 0}
	for _, x := range []int{0, 1} {
		if got := dst.RGBAAt(x, 2); got != want {
			t.Errorf("fractionally offset zero-alpha pixel at x=%d = %#v, want %#v", x, got, want)
		}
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


func TestGaussianBlurPreservesArithmeticRGBAboveAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	src := image.NewRGBA(bounds)
	copy(src.Pix, []byte{255, 180, 90, 64})

	for _, deviation := range [][2]float64{{1, 0}, {0, 1}, {1, 1}} {
		tmp, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
		gaussianBlurRGBAWithEdgeMode(dst, tmp, src, deviation[0], deviation[1], "duplicate")
		if got, want := dst.RGBAAt(0, 0), (color.RGBA{R: 255, G: 180, B: 90, A: 64}); got != want {
			t.Errorf("blur (%v,%v) pixel = %#v, want component-preserved %#v", deviation[0], deviation[1], got, want)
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
	// The linear intermediate is an 8-bit RGBA surface. Quantizing linear
	// light before applying the nonlinear sRGB transfer function can amplify
	// a one-level intermediate error, especially in darker blue components.
	// Keep alpha exact while allowing the bounded RGB quantization error.
	const roundTripRGBTolerance = 3
	withinTolerance := func(got, want uint8) bool {
		delta := int(got) - int(want)
		if delta < 0 {
			delta = -delta
		}
		return delta <= roundTripRGBTolerance
	}
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		got, want := roundTrip.RGBAAt(x, 2), src.RGBAAt(x, 2)
		if !withinTolerance(got.R, want.R) || !withinTolerance(got.G, want.G) ||
			!withinTolerance(got.B, want.B) || got.A != want.A {
			t.Fatalf("sRGB round trip at x=%d = %#v, want approximately %#v (RGB tolerance ±%d)", x, got, want, roundTripRGBTolerance)
		}
	}
}

func TestFilterColorInterpolationResolutionLegacyInheritance(t *testing.T) {
	filter := &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "sRGB"}}
	primitive := &svgNode{name: "feGaussianBlur", attrs: map[string]string{}}
	if got, err := filterColorInterpolation(primitive, filter); err != nil || got != "sRGB" {
		t.Fatalf("inherited filter color space = %q, %v; want sRGB", got, err)
	}
	primitive.attrs["style"] = "color-interpolation-filters: linearRGB"
	if got, err := filterColorInterpolation(primitive, filter); err != nil || got != "linearRGB" {
		t.Fatalf("primitive inline color space = %q, %v; want linearRGB", got, err)
	}
	// Remove the earlier inline declaration: inline style outranks a
	// presentation attribute in the SVG cascade, so retaining it would make
	// this assertion test precedence rather than invalid-value rejection.
	delete(primitive.attrs, "style")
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
	// Keep alpha opaque across the entire sample domain. Blurring an isolated
	// opaque white pixel over transparent black cannot distinguish the color
	// spaces in premultiplied RGBA: RGB and alpha are attenuated identically.
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		src.SetRGBA(x, 0, color.RGBA{A: 255})
	}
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
	if linear != srgb {
		t.Fatalf("feOffset changed under color-interpolation-filters: linearRGB=%#v sRGB=%#v; Filter Effects L182 excludes feOffset", linear, srgb)
	}
}


func TestDisplacementMapUsesUnpremultipliedColorChannels(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	source := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		source.SetRGBA(0, y, color.RGBA{R: 10, A: 255})
		source.SetRGBA(1, y, color.RGBA{R: 80, A: 255})
		source.SetRGBA(2, y, color.RGBA{R: 160, A: 255})
	}

	mapImage := image.NewRGBA(bounds)
	// A half-transparent saturated red is stored premultiplied as R=128.
	// The SVG R channel selector must nevertheless observe the unassociated
	// value 255 and shift the sample by +1 pixel at scale 2. G=64/A=128 is
	// neutral, keeping the Y sample inside the source rather than clipping
	// the tiny quantization difference at a one-pixel-high image edge.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			mapImage.SetRGBA(x, y, color.RGBA{R: 128, G: 64, A: 128})
		}
	}

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 0, 1)
	for x, want := range []color.RGBA{
		{R: 80, A: 255},
		{R: 160, A: 255},
		{},
	} {
		if got := dst.RGBAAt(x, 1); got != want {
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


// L847 follow-up: filters attached directly to a nested SVG must use the
// same viewport-existence and computed overflow rules as ordinary rendering.
func TestSVGFilterOnNestedSVGUsesComputedOverflowAndPartialViewportDimensions(t *testing.T) {
	tests := []struct {
		name, viewportAttrs string
		wantOutsidePaint bool
	}{
		{name: "one explicit dimension still establishes hidden viewport", viewportAttrs: `x="8" y="0" width="16"`, wantOutsidePaint: false},
		{name: "overflow initial computes to visible", viewportAttrs: `x="8" y="0" width="16" height="16" viewBox="0 0 16 16" overflow="initial"`, wantOutsidePaint: true},
		{name: "overflow auto computes to visible", viewportAttrs: `x="8" y="0" width="16" height="16" viewBox="0 0 16 16" style="overflow:auto"`, wantOutsidePaint: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16" viewBox="0 0 32 16">
				<defs><filter id="f" filterUnits="userSpaceOnUse" x="-8" y="0" width="32" height="16">
					<feFlood flood-color="red"/>
				</filter></defs>
				<svg ` + tt.viewportAttrs + ` filter="url(#f)">
					<rect x="0" y="0" width="16" height="16" fill="blue"/>
				</svg>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 32, 16
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render(nested SVG filter): %v", err)
			}
			outside := img.RGBAAt(4, 8)
			if tt.wantOutsidePaint {
				if outside.R < 240 || outside.A < 240 {
					t.Fatalf("outside nested viewport = %#v, want opaque filter output", outside)
				}
			} else if outside.A != 0 {
				t.Fatalf("outside nested viewport = %#v, want transparent", outside)
			}
		})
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
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-3); got != want {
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
			initialUsed := int64(maxTemporarySurfacePixels) - 7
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

func TestParseConvolveMatrixAttributesUseXMLWhitespaceOnly(t *testing.T) {
	t.Run("XML whitespace is accepted across scalar list and enum attributes", func(t *testing.T) {
		node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
			"order": "\t2\r", "kernelMatrix": "\n1,\t0 0,1 ",
			"divisor": "\t2\r", "bias": "\n0.25 ",
			"targetX": "\t0 ", "targetY": " 1\r",
			"edgeMode": "\nwrap\t", "preserveAlpha": " true ",
		}}
		kernel, columns, rows, divisor, bias, targetX, targetY, edge, preserve, err :=
			parseConvolveMatrix(node, SVGVersion11)
		if err != nil {
			t.Fatalf("parseConvolveMatrix() error = %v", err)
		}
		if !reflect.DeepEqual(kernel, []float64{1, 0, 0, 1}) ||
			columns != 2 || rows != 2 || divisor != 2 || bias != 0.25 ||
			targetX != 0 || targetY != 1 || edge != "wrap" || !preserve {
			t.Fatalf("parsed values = kernel %v, order %dx%d, divisor %v, bias %v, target (%d,%d), edge %q, preserve %v",
				kernel, columns, rows, divisor, bias, targetX, targetY, edge, preserve)
		}
		x, y, specified, err := parseConvolveKernelUnitLength(&svgNode{attrs: map[string]string{
			"kernelUnitLength": "\t1.5, 2\r",
		}})
		if err != nil || !specified || x != 1.5 || y != 2 {
			t.Fatalf("parseConvolveKernelUnitLength() = (%v,%v,%v,%v), want (1.5,2,true,nil)", x, y, specified, err)
		}
	})

	for _, tc := range []struct {
		name string
		attrs map[string]string
		unitLength string
	}{
		{name: "order NBSP", attrs: map[string]string{"order": "\u00a02\u00a0"}},
		{name: "kernelMatrix NBSP", attrs: map[string]string{"kernelMatrix": "\u00a01\u00a0"}},
		{name: "divisor NBSP", attrs: map[string]string{"divisor": "\u00a01\u00a0"}},
		{name: "bias NBSP", attrs: map[string]string{"bias": "\u00a00\u00a0"}},
		{name: "targetX NBSP", attrs: map[string]string{"targetX": "\u00a00\u00a0"}},
		{name: "targetY NBSP", attrs: map[string]string{"targetY": "\u00a00\u00a0"}},
		{name: "edgeMode NBSP", attrs: map[string]string{"edgeMode": "\u00a0duplicate\u00a0"}},
		{name: "preserveAlpha NBSP", attrs: map[string]string{"preserveAlpha": "\u00a0true\u00a0"}},
		{name: "kernelUnitLength NBSP", unitLength: "\u00a01\u00a0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{"order": "1", "kernelMatrix": "1"}
			for key, value := range tc.attrs {
				attrs[key] = value
			}
			if tc.unitLength != "" {
				_, _, _, err := parseConvolveKernelUnitLength(&svgNode{attrs: map[string]string{
					"kernelUnitLength": tc.unitLength,
				}})
				if err == nil {
					t.Fatal("parseConvolveKernelUnitLength accepted NBSP padding")
				}
				return
			}
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(&svgNode{name: "feConvolveMatrix", attrs: attrs}, SVGVersion11); err == nil {
				t.Fatalf("parseConvolveMatrix accepted NBSP in %v", tc.attrs)
			}
		})
	}
}

func TestParseConvolveKernelUnitLengthNumberGrammar(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw string
		wantX, wantY float64
		wantErr bool
	}{
		{name: "single positive number", raw: "1.25", wantX: 1.25, wantY: 1.25},
		{name: "comma separated anisotropic values", raw: "0.5, 2.25", wantX: 0.5, wantY: 2.25},
		{name: "whitespace separated anisotropic values", raw: "0.5 2.25", wantX: 0.5, wantY: 2.25},
		{name: "signed exponent values", raw: "+2e-1 -3e+0", wantX: 0.2, wantY: -3, wantErr: true},
		{name: "zero", raw: "0", wantErr: true},
		{name: "negative", raw: "-1", wantErr: true},
		{name: "zero second axis", raw: "1 0", wantErr: true},
		{name: "negative second axis", raw: "1 -2", wantErr: true},
		{name: "repeated comma", raw: "1,,2", wantErr: true},
		{name: "trailing comma", raw: "1,2,", wantErr: true},
		{name: "third component", raw: "1 2 3", wantErr: true},
		{name: "unit suffix", raw: "1px", wantErr: true},
		{name: "NaN", raw: "NaN", wantErr: true},
		{name: "infinity", raw: "Infinity", wantErr: true},
		{name: "overflow", raw: "1e9999", wantErr: true},
		{name: "underflow", raw: "1e-9999", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, y, specified, err := parseConvolveKernelUnitLength(&svgNode{attrs: map[string]string{
				"kernelUnitLength": tc.raw,
			}})
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseConvolveKernelUnitLength(%q) = (%v,%v,%v,nil), want error", tc.raw, x, y, specified)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseConvolveKernelUnitLength(%q): %v", tc.raw, err)
			}
			if !specified || x != tc.wantX || y != tc.wantY {
				t.Fatalf("parseConvolveKernelUnitLength(%q) = (%v,%v,%v), want (%v,%v,true)",
					tc.raw, x, y, specified, tc.wantX, tc.wantY)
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


func TestSVGFilterFeImagePresentEmptyHrefRejectsFallbackAtPrimitiveLevel(t *testing.T) {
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
			<feComposite in2="SourceGraphic" operator="arithmetic"/>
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
// TestSVGConvolveMatrixRotatesKernel180Degrees follows the normative
// feConvolveMatrix sampling formula for an asymmetric horizontal kernel.
func TestSVGConvolveMatrixRotatesKernel180Degrees(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs><filter id="f" x="0" y="0" width="3" height="1" filterUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feConvolveMatrix order="2 1" kernelMatrix="1 0" targetX="0" targetY="0" edgeMode="none"/>
		</filter></defs>
		<g filter="url(#f)">
			<rect width="1" height="1" fill="red"/>
			<rect x="1" width="1" height="1" fill="lime"/>
			<rect x="2" width="1" height="1" fill="blue"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 1})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	want := []color.RGBA{
		{G: 255, A: 255},
		{B: 255, A: 255},
		{},
	}
	for x, expected := range want {
		if got := img.RGBAAt(x, 0); got != expected {
			t.Errorf("pixel x=%d = %#v, want %#v after 180-degree kernel rotation", x, got, expected)
		}
	}
}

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

	for x, want := range []uint8{20, 30, 0} {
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
				<feConvolveMatrix order="2 1" kernelMatrix="1 0"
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
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
		<defs>
			<filter id="alpha-morph" x="0" y="0" width="5" height="3" filterUnits="userSpaceOnUse">
				<feMorphology in="SourceAlpha" operator="dilate" radius="1"/>
			</filter>
		</defs>
		<rect x="2" y="1" width="1" height="1" fill="red" filter="url(#alpha-morph)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 5, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	for x := 0; x < 5; x++ {
		got := img.RGBAAt(x, 1)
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
	// The bottom-right kernel coefficient samples (x-1,y-1). With edgeMode=none,
	// samples outside either axis contribute transparent black.
	convolveMatrixRGBA(dst, src, []float64{0, 0, 0, 1}, 2, 2, 1, 0, 1, 1, "none", false)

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
	// The bottom-right kernel coefficient with target (1,1) samples the
	// upper-left diagonal neighbor. Wrap applies independently to X and Y.
	convolveMatrixRGBA(dst, src, []float64{0, 0, 0, 1}, 2, 2, 1, 0, 1, 1, "wrap", false)

	want := [][]uint8{
		{60, 40, 50},
		{30, 10, 20},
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
	want := [4]uint8{0, 128, 128, 255}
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
	// The top-left kernel coefficient samples (x+1,y+1); duplicate clamps each
	// coordinate independently at the right and bottom image edges.
	convolveMatrixRGBA(dst, src, []float64{1, 0, 0, 0}, 2, 2, 1, 0, 0, 0, "duplicate", false)

	want := [][]uint8{
		{50, 60, 60},
		{50, 60, 60},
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

	kernel := []float64{0, 0.5, 0.5}
	preserved := image.NewRGBA(bounds)
	convolveMatrixRGBA(preserved, src, kernel, 3, 1, 1, 0, 1, 0, "duplicate", true)

	got := preserved.RGBAAt(1, 0)
	if got != (color.RGBA{R: 64, G: 32, B: 16, A: 128}) {
		t.Fatalf("preserveAlpha center pixel = %#v, want straight-color convolution re-premultiplied by original alpha", got)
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
				dst, src, []float64{1, 0}, 2, 1, 1, 0, 0, 0, tc.mode, false,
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
		output image.Rectangle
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
			name: "fractional rotated duplicate sampling remains local",
			attrs: map[string]string{"kernelMatrix": "0 0 0 0 1 0 0 0 0", "kernelUnitLength": "1.5 2", "edgeMode": "duplicate"},
			transform: matrix{a: 0, b: 1, c: -1, d: 0}, want: image.Rect(17, 11, 24, 18), supported: true,
		},
		{
			name: "fractional rotated mirror sampling remains local",
			attrs: map[string]string{"kernelMatrix": "0 0 0 0 1 0 0 0 0", "kernelUnitLength": "1.5 2", "edgeMode": "mirror"},
			transform: matrix{a: 0, b: 1, c: -1, d: 0}, want: image.Rect(17, 11, 24, 18), supported: true,
		},
		{
			name: "skewed fractional wide kernel at negative one-pixel output",
			attrs: map[string]string{"kernelMatrix": "0 0 0 0 0 0 0 1 0 0 0 0 0 0 0", "order": "5 3", "kernelUnitLength": "1.25 0.75", "edgeMode": "mirror"},
			transform: matrix{a: 1, b: 0.5, c: 0.25, d: 1}, output: image.Rect(-7, -5, -6, -4),
			want: image.Rect(-11, -8, -2, -1), supported: true,
		},
		{
			name: "duplicate edge mode stays within local kernel support",
			attrs: map[string]string{"kernelMatrix": "1", "order": "1", "edgeMode": "duplicate"},
			transform: identity(), want: image.Rect(19, 13, 22, 16), supported: true,
		},
		{
			name: "mirror edge mode stays within local kernel support",
			attrs: map[string]string{"kernelMatrix": "1", "order": "1", "edgeMode": "mirror"},
			transform: identity(), want: image.Rect(19, 13, 22, 16), supported: true,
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
			requested := output
			if !tt.output.Empty() { requested = tt.output }
			got, ok, err := filterPrimitiveRequiredInputBounds(primitive, requested, tt.transform)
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



// L565: built-in filter inputs are terminal graph sources, while a reused
// result name resolves to the most recently preceding primitive that defined it.
func TestSVGFilterDependencyPlanBuiltInInputsAndResultRedefinition(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feFlood", attrs: map[string]string{"result": "shared"}},
		{name: "feOffset", attrs: map[string]string{"in": "shared", "result": "shared"}},
		{name: "feBlend", attrs: map[string]string{
			"in": "SourceGraphic", "in2": "SourceAlpha", "result": "blend",
		}},
		{name: "feComposite", attrs: map[string]string{
			"in": "BackgroundImage", "in2": "BackgroundAlpha", "result": "composite",
		}},
		{name: "feOffset", attrs: map[string]string{"in": "FillPaint", "result": "fill"}},
		{name: "feGaussianBlur", attrs: map[string]string{"in": "StrokePaint"}},
	}}
	got, err := svgFilterDependencyPlan(filter)
	if err != nil {
		t.Fatalf("svgFilterDependencyPlan: %v", err)
	}
	want := []svgFilterDependency{
		{PrimitiveIndex: 1, SourceIndex: 0, InputName: "shared", InputSlot: "in"},
		{PrimitiveIndex: 2, SourceIndex: -1, InputName: "SourceGraphic", InputSlot: "in"},
		{PrimitiveIndex: 2, SourceIndex: -1, InputName: "SourceAlpha", InputSlot: "in2"},
		{PrimitiveIndex: 3, SourceIndex: -1, InputName: "BackgroundImage", InputSlot: "in"},
		{PrimitiveIndex: 3, SourceIndex: -1, InputName: "BackgroundAlpha", InputSlot: "in2"},
		{PrimitiveIndex: 4, SourceIndex: -1, InputName: "FillPaint", InputSlot: "in"},
		{PrimitiveIndex: 5, SourceIndex: -1, InputName: "StrokePaint", InputSlot: "in"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("dependency plan = %#v; want %#v", got, want)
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
		name  string
		attrs map[string]string
		want  image.Rectangle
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

func TestFilterPrimitiveInputRegionEmptyFeMergeUsesFilterRegion(t *testing.T) {
	filterRegion := image.Rect(3, 4, 93, 74)
	current := image.Rect(20, 20, 30, 30)
	primitive := &svgNode{name: "feMerge"}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, nil)
	if got != filterRegion {
		t.Fatalf("empty feMerge default subregion = %v, want complete filter region %v", got, filterRegion)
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
    <feFlood flood-color="red" x="1" y="1" width="2" height="2" result="source"/>
    <feFlood flood-color="white" x="5" y="1" width="2" height="2" result="map"/>
    <feDisplacementMap in="source" in2="map" scale="0"/>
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
				<feFlood flood-color="#ff8080" x="2" y="1" width="2" height="2" result="map"/>
				<feDisplacementMap in="source" in2="map" scale="2" xChannelSelector="R" yChannelSelector="G" x="2" width="1"/>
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
	// A zero-valued transparent map pixel displaces both selected channels
	// by -scale/2. Keep the source sample at (1,-1), not merely one pixel
	// left, so the test verifies the actual two-dimensional SVG equation.
	source := image.NewRGBA(image.Rect(0, -1, 4, 1))
	source.SetRGBA(1, -1, color.RGBA{R: 255, A: 255})

	insideBoundsMap := image.NewRGBA(image.Rect(0, 0, 4, 1))
	// Hidden RGB in a fully transparent map pixel must still resolve to zero.
	insideBoundsMap.SetRGBA(2, 0, color.RGBA{R: 255, G: 255, B: 255, A: 0})
	tests := []struct {
		name     string
		mapImage *image.RGBA
	}{
		{name: "transparent pixel inside map bounds", mapImage: insideBoundsMap},
		{name: "pixel outside map bounds", mapImage: image.NewRGBA(image.Rect(0, 0, 2, 1))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 4, 1))
			displacementMapRGBA(dst, source, tt.mapImage, 2, 0, 1)
			got := dst.RGBAAt(2, 0)
			if got.R != 255 || got.G != 0 || got.B != 0 || got.A != 255 {
				t.Fatalf("displaced pixel = %#v, want opaque red sampled at the zero-channel displacement coordinate", got)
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


func TestSVGFilterColorInterpolationVarFallbackRollbackAtRenderLevel(t *testing.T) {
	render := func(style, filterAttrs, primitiveAttrs string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<style>` + style + `</style>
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
			t.Fatalf("Render: %v", err)
		}
		return append([]byte(nil), img.Pix...)
	}
	explicitSRGB := render("", `color-interpolation-filters="sRGB"`, "")
	tests := []struct {
		name, style, filterAttrs, primitiveAttrs string
	}{
		{
			name: "filter declaration rolls back after var substitution",
			style: `@layer base, theme;
				@layer base { #f { color-interpolation-filters: sRGB; } }
				@layer theme { #f { color-interpolation-filters: var(--missing, revert-layer); } }`,
		},
		{
			name: "primitive declaration rolls back after var substitution",
			style: `@layer base, theme;
				@layer base { feBlend { color-interpolation-filters: sRGB; } }
				@layer theme { feBlend { color-interpolation-filters: var(--missing, revert-layer); } }`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := render(test.style, test.filterAttrs, test.primitiveAttrs)
			if !bytes.Equal(got, explicitSRGB) {
				t.Fatal("var() fallback revert-layer must match the lower-layer sRGB computed value")
			}
		})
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
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("pixel inside feBlend subregion at (%d,%d) = %#v, want opaque red (in is the source)", x, y, got)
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
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("pixel inside filter/primitive intersection at (%d,%d) = %#v, want opaque red (in is the source)", x, y, got)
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
					// no-composite deliberately retains the source alpha while
					// preserving the blended, unassociated RGB intermediate. At
					// zero source alpha those channels are not premultiplied and
					// must not be rejected by the ordinary RGBA invariant.
					if noComposite.Pix[3] > 0 && noComposite.Pix[channel] > noComposite.Pix[3] {
						t.Errorf("sample %d no-composite channel %d=%d exceeds nonzero alpha %d", sampleIndex, channel, noComposite.Pix[channel], noComposite.Pix[3])
					}
				}
				if sampleIndex == 0 && (mode == "difference" || mode == "exclusion") {
					wantHidden := [3]uint8{32, 64, 96}
					for channel, want := range wantHidden {
						if got := noComposite.Pix[channel]; got != want {
							t.Errorf("sample %d no-composite %s hidden RGB channel %d=%d, want %d at zero alpha", sampleIndex, mode, channel, got, want)
						}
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


func TestBlendFilterSurfacesNoCompositeBlendsZeroAlphaArithmeticRGB(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backdrop := image.NewRGBA(image.Rect(0, 0, 1, 1))
	got := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// Arithmetic intermediates may carry unassociated RGB at zero alpha.
	copy(source.Pix, []byte{128, 64, 32, 0})
	copy(backdrop.Pix, []byte{0, 0, 255, 255})

	blendFilterSurfacesNoComposite(got, source, backdrop, "multiply")
	want := [4]uint8{0, 0, 32, 0}
	for channel, expected := range want {
		if got.Pix[channel] != expected {
			t.Errorf("zero-alpha multiply channel %d = %d, want %d (pixel %v)", channel, got.Pix[channel], expected, got.Pix)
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
		{
			name: "zero-alpha arithmetic RGB survives transparent backdrop",
			source: [4]uint8{192, 64, 16, 0},
			backdrop: [4]uint8{0, 0, 0, 0},
			want: [4]uint8{192, 64, 16, 0},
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

func TestSVGFeBlendRejectsNonSVGWhitespaceAroundMode(t *testing.T) {
	tests := []struct {
		name string
		mode string
	}{
		{name: "trailing NBSP", mode: "normal "},
		{name: "leading NBSP", mode: " normal"},
		{name: "trailing em space", mode: "normal "},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
				<defs><filter id="f"><feFlood flood-color="red" result="source"/>
				<feFlood flood-color="blue" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="` + tc.mode + `"/></filter></defs>
				<rect width="4" height="4" fill="white" filter="url(#f)"/></svg>`)
			if _, err := Render(source, Options{Width: 4, Height: 4}); err == nil {
				t.Fatalf("Render() accepted feBlend mode with non-SVG whitespace %q", tc.mode)
			}
		})
	}
}

func TestSVGFilterPrimitiveEnumsRejectNonSVGWhitespace(t *testing.T) {
	tests := []struct {
		name string
		primitive string
	}{
		{name: "gaussian blur edgeMode", primitive: `<feGaussianBlur stdDeviation="1" edgeMode="duplicate "/>`},
		{name: "color matrix type", primitive: `<feColorMatrix type="matrix "/>`},
		{name: "composite operator", primitive: `<feComposite in="SourceGraphic" in2="SourceGraphic" operator="over "/>`},
		{name: "component transfer function type", primitive: `<feComponentTransfer><feFuncR type="identity "/></feComponentTransfer>`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
				<defs><filter id="f">` + tc.primitive + `</filter></defs>
				<rect width="4" height="4" fill="white" filter="url(#f)"/></svg>`)
			if _, err := Render(source, Options{Width: 4, Height: 4}); err == nil {
				t.Fatalf("Render() accepted non-SVG whitespace in %s", tc.name)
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
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-8); got != want {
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
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-8); got != want {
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
	baseline := int64(maxTemporarySurfacePixels) - 8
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
	baseline := int64(maxTemporarySurfacePixels) - 12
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
	render := func(t *testing.T, first, second string) [4]uint8 {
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
		return [4]uint8{got.R, got.G, got.B, got.A}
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
	baseline := int64(maxTemporarySurfacePixels) - 12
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
	baseline := int64(maxTemporarySurfacePixels) - 12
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
	baseline := int64(maxTemporarySurfacePixels) - 8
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
				err := applySVGFilter(dst, target, svgStyle{fillOpacity: 1, strokeOpacity: 1}, identity(), nil, nil,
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
			inside := x >= 3 && x < 5 && y >= 5 && y < 7
			if inside {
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
func TestFilterColorInterpolationResolutionPropertyCascade(t *testing.T) {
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
	render := func(colorInterpolation string) color.NRGBA {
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
		// Render returns premultiplied image.RGBA pixels; the channel
		// expectations below describe unassociated (straight) color values.
		return color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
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

func TestParseColorMatrixValuesUsesSVG11NumericDomains(t *testing.T) {
	matrix := "100 0 0 0 0  0 -100 0 0 0  0 0 1 0 0  0 0 0 1 0"
	if got, err := parseColorMatrixValues("matrix", matrix); err != nil {
		t.Fatalf("matrix coefficients outside [-16,16] must be accepted: %v", err)
	} else if got[0] != 100 || got[6] != -100 {
		t.Fatalf("matrix coefficients = %v, %v; want 100 and -100", got[0], got[6])
	}
	if got, err := parseColorMatrixValues("hueRotate", "100000"); err != nil || len(got) != 1 || got[0] != 100000 {
		t.Fatalf("large hueRotate angle = %v, err %v; want 100000", got, err)
	}
	for _, raw := range []string{"-0.001", "1.001"} {
		if _, err := parseColorMatrixValues("saturate", raw); err == nil {
			t.Errorf("SVG 1.1 saturate value %q should be rejected outside [0,1]", raw)
		}
	}
	for _, raw := range []string{"0", "0.5", "1"} {
		if _, err := parseColorMatrixValues("saturate", raw); err != nil {
			t.Errorf("SVG 1.1 saturate value %q should be accepted: %v", raw, err)
		}
	}
}

func TestParseColorMatrixValuesRejectsExplicitEmptyValuesAttribute(t *testing.T) {
	for _, mode := range []string{"matrix", "saturate", "hueRotate", "luminanceToAlpha"} {
		t.Run(mode, func(t *testing.T) {
			if _, err := parseColorMatrixValuesWithPresence(mode, "", true); err == nil {
				t.Fatalf("explicitly empty values attribute for %s must be rejected", mode)
			}
		})
	}
	for _, mode := range []string{"matrix", "saturate", "hueRotate"} {
		t.Run(mode+" omitted", func(t *testing.T) {
			if _, err := parseColorMatrixValuesWithPresence(mode, "", false); err != nil {
				t.Fatalf("omitted values attribute for %s should use its SVG 1.1 default: %v", mode, err)
			}
		})
	}
}

func TestParseColorMatrixValuesRetainsOmittedValueDefaults(t *testing.T) {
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

func TestApplyColorMatrixClampsNegativeAndOversizedChannels(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(src.Bounds())
	copy(src.Pix, []byte{204, 77, 26, 255})
	matrix := []float64{
		2, 0, 0, 0, 0,
		0, -1, 0, 0, 0,
		0, 0, 100, 0, 0,
		0, 0, 0, 1, 0,
	}
	applyColorMatrix(dst, src, "matrix", matrix)
	got := dst.RGBAAt(0, 0)
	want := color.RGBA{R: 255, G: 0, B: 255, A: 255}
	if got != want {
		t.Fatalf("clamped matrix pixel = %#v, want %#v", got, want)
	}
}

func TestSVGFeColorMatrixHonorsColorInterpolationFilters(t *testing.T) {
	render := func(colorSpace string) color.RGBA {
		attribute := ""
		if colorSpace != "" { attribute = ` color-interpolation-filters="` + colorSpace + `"` }
		svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"><defs><filter id="f"` + attribute + `><feColorMatrix type="matrix" values="0.5 0 0 0 0 0 0.5 0 0 0 0 0 0.5 0 0 0 0 0 1 0"/></filter></defs><rect width="1" height="1" fill="#808080" filter="url(#f)"/></svg>`)
		img, err := Render(svg, Options{Width: 1, Height: 1})
		if err != nil { t.Fatalf("Render color-interpolation-filters=%q: %v", colorSpace, err) }
		return img.RGBAAt(0, 0)
	}
	linear, srgb := render(""), render("sRGB")
	if linear.A != 255 || srgb.A != 255 { t.Fatalf("unexpected alpha: default linearRGB=%#v, explicit sRGB=%#v", linear, srgb) }
	if linear.R < 90 || linear.R > 96 || srgb.R < 62 || srgb.R > 66 { t.Fatalf("unexpected red channel: default linearRGB=%d (want 90..96), explicit sRGB=%d (want 62..66)", linear.R, srgb.R) }
	if linear.R <= srgb.R+20 { t.Fatalf("default linearRGB result %d should be clearly brighter than explicit sRGB result %d", linear.R, srgb.R) }
	for _, pixel := range []color.RGBA{linear, srgb} { if pixel.R != pixel.G || pixel.G != pixel.B { t.Fatalf("gray matrix output lost channel equality: %#v", pixel) } }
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
func TestApplyComponentTransferLinearRGBPreservesExtendedArithmeticInput(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(src.Pix, []byte{128, 0, 0, 64})
	dst := image.NewRGBA(src.Bounds())
	var functions [4]componentTransferFunction
	functions[0] = componentTransferFunction{kind: "linear", slope: 1, intercept: 0}
	applyComponentTransferInColorSpace(dst, src, functions, true)
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{R: 64, A: 64}); got != want {
		t.Fatalf("linearRGB component-transfer result for extended arithmetic input = %#v, want %#v", got, want)
	}
}

func TestApplyComponentTransferPreservesArithmeticRGBAboveAlpha(t *testing.T) {
	// Arithmetic feComposite results are clamped per channel, not to alpha.
	// Component-transfer must therefore see the unassociated red value 2.
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(src.Pix, []byte{128, 0, 0, 64})
	dst := image.NewRGBA(src.Bounds())
	var functions [4]componentTransferFunction
	functions[0] = componentTransferFunction{kind: "linear", slope: 1, intercept: -1}

	applyComponentTransfer(dst, src, functions)
	got := dst.RGBAAt(0, 0)
	want := color.RGBA{R: 64, A: 64}
	if got != want {
		t.Fatalf("component-transfer result for arithmetic RGB>alpha input = %#v, want %#v", got, want)
	}
}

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

// TestApplyComponentTransferRevealsTransparentArithmeticRGBWhenAlphaChanges
// verifies that a later alpha transfer can make a zero-alpha arithmetic
// intermediate visible without losing its independently stored RGB channels.
func TestApplyComponentTransferRevealsTransparentArithmeticRGBWhenAlphaChanges(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	copy(src.Pix, []byte{128, 64, 32, 0})
	functions := [4]componentTransferFunction{
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
		{kind: "linear", slope: 1, intercept: 1},
	}
	for _, tc := range []struct {
		name      string
		linearRGB bool
	}{
		{name: "sRGB", linearRGB: false},
		{name: "linearRGB", linearRGB: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(src.Bounds())
			applyComponentTransferInColorSpace(dst, src, functions, tc.linearRGB)
			got := dst.RGBAAt(0, 0)
			want := color.RGBA{R: 128, G: 64, B: 32, A: 255}
			if got != want {
				t.Fatalf("component transfer result from transparent arithmetic RGB = %#v, want %#v", got, want)
			}
		})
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

// The initial color-interpolation-filters value is linearRGB. Component
// transfer must run on linear-light, unassociated channels by default, while
// an explicit sRGB value must preserve gamma-encoded channel arithmetic.
func TestRenderComponentTransferHonorsColorInterpolationFilters(t *testing.T) {
	render := func(filterAttrs string) color.RGBA {
		t.Helper()
		svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
			<defs><filter id="f" ` + filterAttrs + `><feComponentTransfer>
				<feFuncR type="linear" slope="0.5" intercept="0"/>
				<feFuncG type="linear" slope="0.5" intercept="0"/>
				<feFuncB type="linear" slope="0.5" intercept="0"/>
			</feComponentTransfer></filter></defs>
			<rect width="4" height="4" fill="#808080" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 4, 4
		img, err := Render(svg, opts)
		if err != nil { t.Fatalf("Render(%q): %v", filterAttrs, err) }
		return img.RGBAAt(2, 2)
	}

	linear := render("")
	srgb := render(`color-interpolation-filters="sRGB"`)
	if linear.R < 88 || linear.R > 100 || linear.G != linear.R || linear.B != linear.R || linear.A != 255 {
		t.Fatalf("default linearRGB component transfer = %#v, want opaque gray near 94", linear)
	}
	if srgb.R < 60 || srgb.R > 68 || srgb.G != srgb.R || srgb.B != srgb.R || srgb.A != 255 {
		t.Fatalf("explicit sRGB component transfer = %#v, want opaque gray near 64", srgb)
	}
	if linear.R <= srgb.R+20 {
		t.Fatalf("linearRGB result %d should be brighter than sRGB result %d", linear.R, srgb.R)
	}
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
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncR",
		attrs: map[string]string{"type": "table"},
	})
	if err != nil {
		t.Fatalf("parse empty table tableValues: %v", err)
	}
	if len(fn.values) != 0 {
		t.Fatalf("values = %#v, want empty identity table", fn.values)
	}
	for _, input := range []float64{0, 0.1, 0.5, 0.999, 1} {
		if got := fn.apply(input); got != input {
			t.Errorf("table identity(%v) = %v, want %v", input, got, input)
		}
	}
}

func TestParseComponentTransferWhitespaceTableValuesMeansIdentity(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncA",
		attrs: map[string]string{"type": "table", "tableValues": " \t\n "},
	})
	if err != nil {
		t.Fatalf("table whitespace-only tableValues: %v", err)
	}
	if !reflect.DeepEqual(fn.values, []float64{}) {
		t.Fatalf("table values = %#v, want empty slice", fn.values)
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
	if !bytes.Equal(emptyTable, identity) {
		t.Fatal("empty table transfer differs from explicit identity transfer")
	}
}

// Source: filter_component_transfer_gamma_test.go
func TestComponentTransferEmptyTableAndDiscreteSemantics(t *testing.T) {
	table, err := parseComponentTransferFunction(&svgNode{name: "feFuncR", attrs: map[string]string{"type": "table"}})
	if err != nil {
		t.Fatalf("omitted tableValues for table function: %v", err)
	}
	if got := table.apply(0.37); got != 0.37 {
		t.Fatalf("empty table function = %v, want identity 0.37", got)
	}
	for _, attrs := range []map[string]string{
		{"type": "discrete"},
		{"type": "discrete", "tableValues": ""},
		{"type": "discrete", "tableValues": "   "},
	} {
		if _, err := parseComponentTransferFunction(&svgNode{name: "feFuncG", attrs: attrs}); err == nil {
			t.Errorf("empty discrete table should be rejected: %#v", attrs)
		}
	}
}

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
		{name: "finite coefficient above arbitrary small bounds", raw: "17", want: 17},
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
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-12); got != want {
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
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-12); got != want {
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
func TestSVGFeCompositeHonorsColorInterpolationFilters(t *testing.T) {
	tests := []struct { operator, coefficients string; wantLinear, wantSRGB [4]uint8 }{
		{operator: "over", wantLinear: [4]uint8{160, 0, 117, 192}, wantSRGB: [4]uint8{128, 0, 64, 192}},
		{operator: "lighter", wantLinear: [4]uint8{188, 0, 188, 255}, wantSRGB: [4]uint8{128, 0, 128, 255}},
	}
	for _, tc := range tests { t.Run(tc.operator, func(t *testing.T) {
		render := func(colorSpace string) [4]uint8 {
			svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"><defs><filter id="f"` + colorSpace + `><feFlood flood-color="#ff0000" flood-opacity="0.5" result="source"/><feFlood flood-color="#0000ff" flood-opacity="0.5" result="backdrop"/><feComposite in="source" in2="backdrop" operator="` + tc.operator + `"/></filter></defs><rect width="1" height="1" fill="white" filter="url(#f)"/></svg>`)
			img, err := Render(svg, Options{Width: 1, Height: 1}); if err != nil { t.Fatalf("Render %s: %v", colorSpace, err) }
			p := img.RGBAAt(0, 0); return [4]uint8{p.R,p.G,p.B,p.A}
		}
		linear, srgb := render(""), render(` color-interpolation-filters="sRGB"`)
		for ch := range tc.wantLinear { if d:=int(linear[ch])-int(tc.wantLinear[ch]); d < -2 || d > 2 { t.Errorf("default linearRGB channel %d = %d, want %d (+/-2); pixel=%v",ch,linear[ch],tc.wantLinear[ch],linear) }; if d:=int(srgb[ch])-int(tc.wantSRGB[ch]); d < -2 || d > 2 { t.Errorf("explicit sRGB channel %d = %d, want %d (+/-2); pixel=%v",ch,srgb[ch],tc.wantSRGB[ch],srgb) } }
	}) }
}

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
	baseline := int64(maxTemporarySurfacePixels) - 8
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
	baseline := int64(maxTemporarySurfacePixels) - 12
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
					<feConvolveMatrix order="2 2" kernelMatrix="0 0 0 1"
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
	// preserveAlpha convolves unassociated color values. The divisor applies
	// to the kernel sum, bias contributes bias*centerAlpha, and the result is
	// premultiplied again using the unchanged center alpha.
	want := []uint8{26, 21, 19, 128}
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

	kernel := []float64{0.5, 0.5, 0}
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

	tests := []struct {
		mode string
		want [2]color.RGBA
	}{
		{mode: "duplicate", want: [2]color.RGBA{{R: 60, G: 30, B: 15, A: 64}, {R: 120, G: 60, B: 30, A: 128}}},
		{mode: "wrap", want: [2]color.RGBA{{R: 60, G: 30, B: 15, A: 64}, {R: 120, G: 60, B: 30, A: 128}}},
		{mode: "none", want: [2]color.RGBA{{A: 64}, {R: 40, G: 20, B: 10, A: 128}}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			preserved := image.NewRGBA(bounds)
			convolveMatrixRGBA(preserved, src, []float64{1, 1, 1}, 3, 1, 1, 0, 3, 0, tc.mode, true)
			for i, want := range tc.want {
				x := bounds.Min.X + i
				if got := preserved.RGBAAt(x, 3); got != want {
					t.Errorf("preserveAlpha edgeMode %q pixel x=%d = %#v, want %#v", tc.mode, x, got, want)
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
			convolveMatrixRGBA(dst, src, []float64{0, 0, 1}, 3, 1, 1, 0, 1, 0, tc.name, false)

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

func TestSVGConvolveKernelUnitLengthUsesNonUniformTargetScale(t *testing.T) {
	render := func(filtered bool) *image.RGBA {
		var body strings.Builder
		for y := 0; y < 6; y++ {
			for x := 0; x < 5; x++ {
				value := uint8(16 + y*24 + x*3)
				fmt.Fprintf(&body, `<rect x="%d" y="%d" width="1" height="1" fill="#%02x%02x%02x"/>`, x, y, value, value, value)
			}
		}
		filter := ""
		if filtered {
			filter = `<defs><filter id="f" primitiveUnits="userSpaceOnUse">
				<feConvolveMatrix order="2 2" kernelMatrix="1 0 0 0" targetX="0" targetY="0"
					edgeMode="none" kernelUnitLength="1 2"/>
			</filter></defs>`
		}
		filterAttr := ""
		if filtered { filterAttr = ` filter="url(#f)"` }
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="18" viewBox="0 0 5 6">` +
			filter + `<g transform="scale(2 3)"` + filterAttr + `>` + body.String() + `</g></svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 10, 18
		img, err := Render(src, opts)
		if err != nil { t.Fatalf("Render(filtered=%t): %v", filtered, err) }
		return img
	}

	plain := render(false)
	filtered := render(true)
	// The target transform maps one user unit to 2x3 device pixels.
	// kernelUnitLength=(1,2) therefore samples at (+2,+6), not (+2,+2)
	// and not (+4,+6). Compare a pixel well inside the source bounds.
	if got, want := filtered.RGBAAt(2, 3), plain.RGBAAt(4, 9); got != want {
		t.Fatalf("non-uniform transformed convolution sample = %#v, want source pixel at (4,9): %#v", got, want)
	}
}

func TestConvolveMatrixKernelUnitLengthInterpolatesShearedSample(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			value := uint8(20 * (x + y))
			src.SetRGBA(x, y, color.RGBA{R: value, G: value, B: value, A: 255})
		}
	}
	dst := image.NewRGBA(src.Bounds())
	// The top-left kernel coefficient maps to the lower-right lattice tap.
	// The two primitive-space axes sum to (1.5, 1.5), so bilinear sampling averages the
	// four surrounding source pixels at (1,1), (2,1), (1,2), and (2,2).
	convolveMatrixRGBAWithUnitLength(
		dst, src, []float64{1, 0, 0, 0}, 2, 2, 1, 0, 0, 0, "none", false,
		matrix{a: 1, b: 0.5}, matrix{a: 0.5, d: 1},
	)
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{R: 60, G: 60, B: 60, A: 255}); got != want {
		t.Fatalf("sheared fractional kernel sample = %#v, want bilinear average %#v", got, want)
	}
}

func TestSVGConvolveKernelUnitLengthUsesTargetTransformOnce(t *testing.T) {
	render := func(filtered bool) *image.RGBA {
		filter := ""
		groupOpen, groupClose := "", ""
		if filtered {
			filter = `<defs><filter id="f" primitiveUnits="userSpaceOnUse">
				<feConvolveMatrix order="2 1" kernelMatrix="1 0" targetX="0" targetY="0" edgeMode="none" kernelUnitLength="1"/>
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
		name                 string
		raw                  string
		present              bool
		wantX, wantY         float64
		wantPresent, wantErr bool
	}{
		{name: "omitted", wantX: 1, wantY: 1},
		{name: "single value", raw: "2", wantX: 2, wantY: 2, wantPresent: true},
		{name: "two values", raw: "2 3", wantX: 2, wantY: 3, wantPresent: true},
		{name: "comma separated", raw: "2,3", wantX: 2, wantY: 3, wantPresent: true},
		{name: "whitespace before comma", raw: "2 ,3", wantX: 2, wantY: 3, wantPresent: true},
		{name: "whitespace after comma", raw: "2, 3", wantX: 2, wantY: 3, wantPresent: true},
		{name: "XML tab separator", raw: "2\t3", wantX: 2, wantY: 3, wantPresent: true},
		{name: "XML line break separator", raw: "2\r\n3", wantX: 2, wantY: 3, wantPresent: true},
		{name: "sign without comma-wsp", raw: "2-3", wantErr: true},
		{name: "negative second value with whitespace separator", raw: "2 -3", wantErr: true},
		{name: "leading comma", raw: ",2", wantErr: true},
		{name: "trailing comma", raw: "2,", wantErr: true},
		{name: "duplicate comma", raw: "2,,3", wantErr: true},
		{name: "non-XML unicode whitespace", raw: "2\u00a03", wantErr: true},
		{name: "zero", raw: "0", wantErr: true},
		{name: "negative", raw: "-1", wantErr: true},
		{name: "negative x", raw: "-2 3", wantErr: true},
		{name: "zero y", raw: "2 0", wantErr: true},
		{name: "nan", raw: "NaN", wantErr: true},
		{name: "infinity", raw: "Infinity", wantErr: true},
		{name: "overflow", raw: "1e9999", wantErr: true},
		{name: "unit suffix", raw: "2px", wantErr: true},
		{name: "too many values", raw: "1 2 3", wantErr: true},
		{name: "large finite spacing", raw: "4097", wantX: 4097, wantY: 4097, wantPresent: true},
		{name: "explicit empty", present: true, wantErr: true},
		{name: "XML whitespace only", raw: " \t\r\n", present: true, wantErr: true},
		{name: "Unicode whitespace only", raw: "\u00a0", present: true, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{}}
			if tc.present || tc.raw != "" {
				node.attrs["kernelUnitLength"] = tc.raw
			}
			x, y, present, err := parseConvolveKernelUnitLength(node)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected invalid kernelUnitLength to be rejected")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseConvolveKernelUnitLength: %v", err)
			}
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
		dst, src, []float64{1, 0}, 2, 1, 1, 0, 0, 0, "none", false,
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
			got := convolveSampleRGBA(src, -0.5, 0, tc.mode, false)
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

func TestParseConvolveMatrixSignedKernelValuesRequireCommaWSP(t *testing.T) {
	tests := []struct {
		name    string
		kernel  string
		wantErr bool
		want    []float64
	}{
		{name: "adjacent negative", kernel: "1-1", wantErr: true},
		{name: "adjacent positive", kernel: "1+1", wantErr: true},
		{name: "exponent sign then adjacent negative", kernel: "1e-2-3", wantErr: true},
		{name: "comma and signed value", kernel: "1,-1", want: []float64{1, -1}},
		{name: "whitespace and signed value", kernel: "1 -1", want: []float64{1, -1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": "2 1", "kernelMatrix": tc.kernel,
			}}
			got, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node)
			if tc.wantErr {
				if err == nil {
					t.Fatal("parseConvolveMatrix() error = nil, want separator error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("kernel = %v, want %v", got, tc.want)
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

func TestConvolveMatrixNonCentralTargetUsesRotatedKernelCell(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	src.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	src.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})

	dst := image.NewRGBA(src.Bounds())
	convolveMatrixRGBA(dst, src, []float64{1, 0}, 2, 1, 1, 0, 0, 0, "none", false)
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("targetX=0 output at origin = %#v, want green from the right-hand source cell", got)
	}
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("targetX=0 output at x=1 = %#v, want blue from the right-hand source cell", got)
	}
	if got := dst.RGBAAt(2, 0); got.A != 0 {
		t.Fatalf("targetX=0 output at right edge = %#v, want transparent outside input", got)
	}
}

// SVG's convolution formula reverses both kernel axes. Keep a 2D asymmetric
// kernel fixture so horizontal-only tests cannot hide a missing row reversal.
func TestConvolveMatrixRotatesTwoDimensionalKernelForDirectAndUnitLengthPaths(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	src := image.NewRGBA(bounds)
	src.SetRGBA(1, 1, color.RGBA{R: 70, G: 40, B: 20, A: 255})
	kernel := []float64{1, 0, 0, 0}
	direct := image.NewRGBA(bounds)
	convolveMatrixRGBA(direct, src, kernel, 2, 2, 1, 0, 0, 0, "none", false)
	kul := image.NewRGBA(bounds)
	convolveMatrixRGBAWithUnitLength(kul, src, kernel, 2, 2, 1, 0, 0, 0, "none", false,
		matrix{a: 1}, matrix{d: 1})
	want := color.RGBA{R: 70, G: 40, B: 20, A: 255}
	if got := direct.RGBAAt(0, 0); got != want {
		t.Fatalf("direct 2D convolution at origin = %#v, want lower-right source cell %#v", got, want)
	}
	if got := kul.RGBAAt(0, 0); got != want {
		t.Fatalf("unit-length 2D convolution at origin = %#v, want lower-right source cell %#v", got, want)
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
	convolveMatrixRGBA(dst, src, []float64{0, 1, 0, 0, 0, 0}, 3, 2, 1.5, 0, 1, 0, "duplicate", false)
	if got, want := dst.RGBAAt(0, 4), (color.RGBA{R: 40, G: 40, B: 40, A: 170}); got != want {
		t.Fatalf("non-square convolution output = %#v, want %#v", got, want)
	}
}

func TestSVGConvolveMatrixNonSquareKernelTargetAndDivisor(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs><filter id="f">
			<feConvolveMatrix order="3 2" kernelMatrix="0 1 0 0 0 0"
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
		{name: "adjacent positive second dimension", order: "3+2", wantErr: true},
		{name: "adjacent negative second dimension", order: "3-2", wantErr: true},
		{name: "whitespace and signed second dimension", order: "3 -2", wantErr: true},
		{name: "zero second dimension", order: "3 0", wantErr: true},
		{name: "fractional decimal truncates to zero", order: "0.9 2", wantErr: true},
		{name: "fractional exponent truncates to zero", order: "9e-1 2", wantErr: true},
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
		wantPassThrough bool
	}{
		{name: "square kernel beyond former cap", order: "10", kernel: strings.Repeat("1 ", 99) + "1"},
		{name: "non-square kernel beyond former cap", order: "12 9", kernel: strings.Repeat("0 ", 107) + "1"},
		{name: "dimension cannot convert to int", order: "1e300", kernel: "1", wantErr: true},
		{name: "dimension product overflows int", order: "4000000000 4000000000", kernel: "1", wantErr: true},
		{name: "finite kernel coefficient above former cap", order: "1", kernel: "16.0001"},
		{name: "negative finite kernel coefficient above former cap", order: "1", kernel: "-16.0001"},
		{name: "finite kernel coefficient far beyond former cap", order: "1", kernel: "1e300"},
		{name: "too few coefficients passes through", order: "2 2", kernel: "1 2 3", wantPassThrough: true},
		{name: "too many coefficients passes through", order: "1", kernel: "1 2", wantPassThrough: true},
		{name: "tiny positive divisor remains finite", order: "1", kernel: "1", divisor: "1e-300"},
		{name: "large finite bias remains finite", order: "1", kernel: "1", bias: "1e300"},
		{name: "divisor underflow to zero is rejected by numeric parser", order: "1", kernel: "1", divisor: "1e-9999", wantErr: true},
		{name: "kernel coefficient underflow is rejected", order: "1", kernel: "1e-9999", wantErr: true},
		{name: "bias underflow is rejected", order: "1", kernel: "1", bias: "1e-9999", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{"order": tc.order, "kernelMatrix": tc.kernel}
			if tc.divisor != "" { attrs["divisor"] = tc.divisor }
			if tc.bias != "" { attrs["bias"] = tc.bias }
			kernel, columns, rows, divisor, bias, _, _, _, _, err := parseConvolveMatrix(&svgNode{name: "feConvolveMatrix", attrs: attrs})
			if tc.wantErr {
				if err == nil { t.Fatal("expected parse error") }
				return
			}
			if err != nil { t.Fatalf("parseConvolveMatrix(): %v", err) }
			if tc.wantPassThrough {
				if columns != 0 || rows != 0 || len(kernel) != 0 {
					t.Fatalf("mismatched kernel should return pass-through marker, got %dx%d with %d coefficients", columns, rows, len(kernel))
				}
				return
			}
			if len(kernel) != columns*rows { t.Fatalf("kernel coefficient count = %d, want %d for %dx%d", len(kernel), columns*rows, columns, rows) }
			if divisor == 0 || math.IsNaN(divisor) || math.IsInf(divisor, 0) { t.Fatalf("invalid parsed divisor: %v", divisor) }
			if math.IsNaN(bias) || math.IsInf(bias, 0) { t.Fatalf("invalid parsed bias: %v", bias) }
		})
	}
}


func TestParseConvolveMatrixKernelCountMismatchIsProfileSpecific(t *testing.T) {
	for _, tc := range []struct {
		name, order, kernel string
	}{
		{name: "too few", order: "2 2", kernel: "1 2 3"},
		{name: "too many", order: "1", kernel: "1 2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": tc.order, "kernelMatrix": tc.kernel,
			}}
			_, columns, rows, _, _, _, _, _, _, err := parseConvolveMatrix(node, SVGVersion2)
			if err != nil || columns != 0 || rows != 0 {
				t.Fatalf("SVG 2 mismatch should be pass-through, got dimensions %dx%d and error %v", columns, rows, err)
			}
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node, SVGVersion11); err == nil {
				t.Fatal("SVG 1.1 strict profile should reject mismatched kernel coefficient count")
			}
		})
	}
	for _, attrs := range []map[string]string{
		{"divisor": "not-a-number"},
		{"bias": "not-a-number"},
		{"targetX": "2"},
		{"edgeMode": "invalid"},
		{"preserveAlpha": "yes"},
	} {
		nodeAttrs := map[string]string{"order": "2 2", "kernelMatrix": "1 2 3"}
		for key, value := range attrs { nodeAttrs[key] = value }
		node := &svgNode{name: "feConvolveMatrix", attrs: nodeAttrs}
		if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node, SVGVersion2); err == nil {
			t.Fatalf("SVG 2 pass-through mismatch skipped validation for attributes %v", attrs)
		}
	}
}


func TestSVGFilterConvolutionWorkBudgetIsCumulativeAndOverflowSafe(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	if err := budget.reserveFilterConvolutionOperations(image.Rect(0, 0, 8, 8), 9); err != nil {
		t.Fatalf("reserve ordinary 8x8 3x3 convolution: %v", err)
	}
	if got, want := budget.usedFilterConvolutionOperations, int64(8*8*9); got != want {
		t.Fatalf("reserved work = %d, want %d", got, want)
	}

	budget = &temporarySurfaceBudget{}
	if err := budget.reserveFilterConvolutionOperations(image.Rect(0, 0, 1, 1), int(maxFilterConvolutionOperations-1)); err != nil {
		t.Fatalf("reserve work up to one operation below budget: %v", err)
	}
	if err := budget.reserveFilterConvolutionOperations(image.Rect(0, 0, 1, 1), 1); err != nil {
		t.Fatalf("reserve exact remaining operation: %v", err)
	}
	if got := budget.usedFilterConvolutionOperations; got != maxFilterConvolutionOperations {
		t.Fatalf("cumulative work = %d, want budget ceiling %d", got, maxFilterConvolutionOperations)
	}
	if err := budget.reserveFilterConvolutionOperations(image.Rect(0, 0, 1, 1), 1); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("work beyond cumulative budget error = %v, want ErrDocumentTooComplex", err)
	}

	budget = &temporarySurfaceBudget{}
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	if err := budget.reserveFilterConvolutionOperations(image.Rect(0, 0, maxInt, maxInt), 1); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("overflowing pixel product error = %v, want ErrDocumentTooComplex", err)
	}
	extremeSpan := image.Rectangle{Min: image.Pt(minInt, 0), Max: image.Pt(maxInt, 1)}
	if err := budget.reserveFilterConvolutionOperations(extremeSpan, 1); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("extreme rectangle span error = %v, want ErrDocumentTooComplex", err)
	}
	if err := budget.reserveFilterConvolutionOperations(image.Rect(0, 0, 1, 1), int(maxFilterConvolutionOperations+1)); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("single request beyond budget error = %v, want ErrDocumentTooComplex", err)
	}
	if err := budget.reserveFilterConvolutionOperations(image.Rect(0, 0, 1, 1), 0); err == nil {
		t.Fatal("zero coefficient count should be rejected")
	}
}


func TestSVGConvolveMatrixRenderRejectsExcessiveCumulativeWork(t *testing.T) {
	kernel := strings.TrimSpace(strings.Repeat("0 ", 10000))
	for _, tc := range []struct {
		name string
		kernelUnitLength string
	}{
		{name: "implicit raster"},
		{name: "explicit kernel lattice", kernelUnitLength: ` kernelUnitLength="1 1"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="128" height="128">
				<defs><filter id="f"><feConvolveMatrix order="100"` + tc.kernelUnitLength + ` kernelMatrix="` + kernel + `"/></filter></defs>
				<rect width="128" height="128" fill="red" filter="url(#f)"/>
			</svg>`
			opts := DefaultOptions()
			opts.Width, opts.Height = 128, 128
			if _, err := Render([]byte(source), opts); !errors.Is(err, ErrDocumentTooComplex) {
				t.Fatalf("Render excessive convolution work error = %v, want ErrDocumentTooComplex", err)
			}
		})
	}
}

func TestSVGConvolveMatrixKernelCountMismatchRendersAsPassThrough(t *testing.T) {
	const document = `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs><filter id="mismatch"><feConvolveMatrix order="2 2" kernelMatrix="1 2 3"/></filter>
		<filter id="mismatch-extra"><feConvolveMatrix order="1" kernelMatrix="1 2"/></filter>
		<filter id="chain">
			<feConvolveMatrix order="2 2" kernelMatrix="1 2 3" result="identity"/>
			<feOffset in="identity" dx="1" dy="0"/>
		</filter>
		<filter id="offset"><feOffset dx="1" dy="0"/></filter></defs>
		<rect width="12" height="8" fill="white"/>
	</svg>`
	// The actual filter is applied to painted geometry so both the direct
	// pass-through and the following primitive consume the same SourceGraphic.
	render := func(filterID string, version SVGVersion) *image.RGBA {
		t.Helper()
		source := strings.Replace(document,
			`<rect width="12" height="8" fill="white"/>`,
				`<rect width="12" height="8" fill="white" filter="url(#`+filterID+`)"/>`, 1)
		opts := DefaultOptions()
		opts.Width, opts.Height, opts.SVGVersion = 12, 8, version
		img, err := Render([]byte(source), opts)
		if err != nil { t.Fatalf("Render(filter=%q, version=%v): %v", filterID, version, err) }
		return img
	}
	identity := render("mismatch", SVGVersion2)
	plain, err := Render([]byte(strings.Replace(document,
		`<rect width="12" height="8" fill="white"/>`,
		`<rect width="12" height="8" fill="white"/>`, 1)), Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render(plain): %v", err) }
	if !bytes.Equal(identity.Pix, plain.Pix) {
		t.Fatal("mismatched feConvolveMatrix output differs from unfiltered SourceGraphic")
	}
	extra := render("mismatch-extra", SVGVersion2)
	if !bytes.Equal(extra.Pix, plain.Pix) {
		t.Fatal("excess-coefficient feConvolveMatrix output differs from unfiltered SourceGraphic")
	}
	chained := render("chain", SVGVersion2)
	expected := render("offset", SVGVersion2)
	if !bytes.Equal(chained.Pix, expected.Pix) {
		t.Fatal("mismatched feConvolveMatrix did not pass its input to the following primitive")
	}
	opts := DefaultOptions()
	opts.Width, opts.Height, opts.SVGVersion = 12, 8, SVGVersion11
	if _, err := Render([]byte(strings.Replace(document,
		`<rect width="12" height="8" fill="white"/>`,
		`<rect width="12" height="8" fill="white" filter="url(#mismatch)"/>`, 1)), opts); err == nil {
		t.Fatal("SVG 1.1 strict profile should reject mismatched kernelMatrix")
	}
}

func TestParseConvolveMatrixScalesFiniteKernelWhenImplicitDivisorSumOverflows(t *testing.T) {
	node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
			"order": "2 1", "kernelMatrix": "1e308 1e308",
	}}
	kernel, columns, rows, divisor, _, _, _, _, _, err := parseConvolveMatrix(node, SVGVersion2)
	if err != nil {
		t.Fatalf("parseConvolveMatrix() rejected finite coefficients with overflowing sum: %v", err)
	}
	if columns != 2 || rows != 1 {
		t.Fatalf("kernel dimensions = %dx%d, want 2x1", columns, rows)
	}
	if len(kernel) != 2 || kernel[0] != 1 || kernel[1] != 1 {
		t.Fatalf("scaled kernel = %v, want [1 1]", kernel)
	}
	if divisor != 2 {
		t.Fatalf("scaled implicit divisor = %v, want 2", divisor)
	}
}

func TestConvolveMatrixPreservesCancellationAndAlphaWithExtremeWeights(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 100, G: 80, B: 60, A: 255})
	src.SetRGBA(1, 0, color.RGBA{R: 40, G: 30, B: 20, A: 255})
	dst := image.NewRGBA(src.Bounds())

	convolveMatrixRGBA(dst, src, []float64{-1e308, 1e308}, 2, 1, 1e308, 0, 0, 0, "duplicate", true)

	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 60, G: 50, B: 40, A: 255}) {
		t.Fatalf("cancellation output = %#v, want {60 50 40 255}", got)
	}
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("duplicate-edge cancellation output = %#v, want opaque black", got)
	}
}

func TestConvolveMatrixScalesWeightsBeforePixelAccumulation(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 80, G: 40, B: 20, A: 160})
	for _, tc := range []struct {
		name string
		run  func(*image.RGBA, *image.RGBA)
	}{
		{
			name: "implicit unit lattice",
			run: func(dst, input *image.RGBA) {
				convolveMatrixRGBA(dst, input, []float64{1e308}, 1, 1, 1e308, 0, 0, 0, "duplicate", false)
			},
		},
		{
			name: "explicit kernel unit lattice",
			run: func(dst, input *image.RGBA) {
				convolveMatrixRGBAWithUnitLength(dst, input, []float64{1e308}, 1, 1, 1e308, 0, 0, 0, "duplicate", false, matrix{a: 1, d: 1}, matrix{a: 1, d: 1})
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(src.Bounds())
			tc.run(dst, src)
			if got, want := dst.RGBAAt(0, 0), src.RGBAAt(0, 0); got != want {
				t.Fatalf("scaled convolution pixel = %#v, want unchanged %#v", got, want)
			}
		})
	}
}

func TestParseConvolveMatrixScalesExplicitZeroDivisorWhenKernelSumOverflows(t *testing.T) {
	node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
		"order": "2 1", "kernelMatrix": "1e308 1e308", "divisor": "0",
	}}
	kernel, _, _, divisor, _, _, _, _, _, err := parseConvolveMatrix(node, SVGVersion2)
	if err != nil {
		t.Fatalf("SVG 2 explicit zero divisor should use the computed default: %v", err)
	}
	if !reflect.DeepEqual(kernel, []float64{1, 1}) || divisor != 2 {
		t.Fatalf("normalized kernel/divisor = %v/%g, want [1 1]/2", kernel, divisor)
	}
}

func TestParseConvolveMatrixKeepsUnitDivisorForOverflowingZeroSumKernel(t *testing.T) {
	node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
		"order": "4 1", "kernelMatrix": "1e308 1e308 -1e308 -1e308",
	}}
	kernel, _, _, divisor, _, _, _, _, _, err := parseConvolveMatrix(node, SVGVersion2)
	if err != nil {
		t.Fatalf("parseConvolveMatrix() rejected finite zero-sum coefficients: %v", err)
	}
	if !reflect.DeepEqual(kernel, []float64{1, 1, -1, -1}) {
		t.Fatalf("scaled zero-sum kernel = %v, want [1 1 -1 -1]", kernel)
	}
	if math.Abs(divisor-1e-308) > 1e-320 {
		t.Fatalf("scaled unit divisor = %g, want approximately 1e-308", divisor)
	}
}

func TestConvolveMatrixPreserveAlphaWithNonSquareKernelTargetAndDivisor(t *testing.T) {
	bounds := image.Rect(-2, 3, 1, 5)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-2, 3, color.RGBA{R: 20, G: 10, B: 5, A: 64})
	src.SetRGBA(-2, 4, color.RGBA{R: 80, G: 40, B: 20, A: 128})
	dst := image.NewRGBA(bounds)
	convolveMatrixRGBA(dst, src, []float64{0, 1, 0, 0, 0, 0}, 3, 2, 2, 0, 1, 0, "duplicate", true)
	// preserveAlpha keeps the destination alpha, but the divisor still
	// applies to the convolved straight-color channels before re-premultiplication.
	if got, want := dst.RGBAAt(-2, 3), (color.RGBA{R: 20, G: 10, B: 5, A: 64}); got != want {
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

// Consolidated from filter_displacement_test.go
// Source: filter_displacement_test.go
// Source: filter_displacement_test.go
// Source: filter_displacement_test.go
// Source: filter_displacement_test.go
// Source: filter_displacement_test.go
// Source: filter_displacement_map_axis_test.go
func TestDisplacementMapUsesIndependentSelectedChannelsForAxes(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	source := image.NewRGBA(bounds)
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			source.SetRGBA(x, y, color.RGBA{R: uint8(x + 10*y), A: 255})
		}
	}

	mapImage := image.NewRGBA(bounds)
	// R=0 selects a -1 horizontal displacement; G=255 selects +1 vertically.
	mapImage.SetRGBA(1, 1, color.RGBA{R: 0, G: 255, B: 128, A: 255})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

	if got := dst.RGBAAt(1, 1); got != (color.RGBA{R: 20, A: 255}) {
		t.Fatalf("center pixel = %#v, want source pixel at (0,2)", got)
	}
}

func TestDisplacementMapNegativeScaleReversesDisplacement(t *testing.T) {
	// Keep the y channel close to its neutral midpoint while placing the
	// sample away from the source edge. This isolates the negative x scale:
	// a fully opaque alpha channel is not a neutral displacement channel.
	bounds := image.Rect(0, 0, 3, 3)
	source := image.NewRGBA(bounds)
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			source.SetRGBA(x, y, color.RGBA{R: uint8(x * 80), A: 255})
		}
	}

	mapImage := image.NewRGBA(bounds)
	mapImage.SetRGBA(1, 1, color.RGBA{R: 255, G: 128, A: 255})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, -2, 0, 1)

	if got := dst.RGBAAt(1, 1); got != (color.RGBA{R: 0, A: 255}) {
		t.Fatalf("center pixel with negative scale = %#v, want source pixel at (0,1)", got)
	}
}

// Source: filter_displacement_map_boundary_test.go
func TestDisplacementMapOutsideSourceSurfaceProducesTransparentSamples(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 1))
	source.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	source.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	source.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})

	displacement := image.NewRGBA(source.Bounds())
	for x := 0; x < 3; x++ {
		displacement.SetRGBA(x, 0, color.RGBA{R: 255, G: 128, A: 255})
	}
	dst := image.NewRGBA(source.Bounds())
	displacementMapRGBA(dst, source, displacement, 2, 0, 1)

	if got := dst.RGBAAt(0, 0); got.G < 240 || got.A < 240 {
		t.Fatalf("left output = %#v, want source green displaced into the first pixel", got)
	}
	if got := dst.RGBAAt(1, 0); got.B < 240 || got.A < 240 {
		t.Fatalf("middle output = %#v, want source blue displaced into the middle pixel", got)
	}
	if got := dst.RGBAAt(2, 0); got.A != 0 {
		t.Fatalf("right output = %#v, want transparent when displaced source coordinate is outside", got)
	}
}

func TestDisplacementMapMissingMapPixelsUseTransparentBlackChannels(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 1))
	source.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	source.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	source.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})

	// Only the first destination pixel has a displacement-map sample.
	displacement := image.NewRGBA(image.Rect(0, 0, 1, 1))
	displacement.SetRGBA(0, 0, color.RGBA{R: 128, G: 128, A: 255})
	dst := image.NewRGBA(source.Bounds())
	displacementMapRGBA(dst, source, displacement, 2, 0, 1)

	if got := dst.RGBAAt(1, 0); got.A != 0 {
		t.Fatalf("pixel without map input = %#v, want transparent source sample after transparent-black map displacement", got)
	}
}

// Source: filter_displacement_map_channel_matrix_test.go
func TestDisplacementMapSupportsEveryChannelSelector(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for y := 0; y < 2; y++ {
		source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
		source.SetRGBA(1, y, color.RGBA{G: 255, A: 255})
		source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
	}

	tests := []struct {
		name    string
		channel int
		mapping color.RGBA
		yChannel int
		want    color.RGBA
	}{
		{name: "red", channel: 0, yChannel: 1, mapping: color.RGBA{R: 255, G: 128, B: 128, A: 255}, want: color.RGBA{G: 255, A: 255}},
		{name: "green", channel: 1, yChannel: 2, mapping: color.RGBA{R: 128, G: 255, B: 128, A: 255}, want: color.RGBA{G: 255, A: 255}},
		{name: "blue", channel: 2, yChannel: 1, mapping: color.RGBA{R: 128, G: 128, B: 255, A: 255}, want: color.RGBA{G: 255, A: 255}},
		{name: "alpha", channel: 3, yChannel: 1, mapping: color.RGBA{R: 128, G: 128, B: 128, A: 255}, want: color.RGBA{G: 255, A: 255}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapImage := image.NewRGBA(image.Rect(0, 0, 3, 1))
			for x := 0; x < 3; x++ {
				mapImage.SetRGBA(x, 0, tt.mapping)
			}
			got := image.NewRGBA(image.Rect(0, 0, 3, 1))
			displacementMapRGBA(got, source, mapImage, 2, tt.channel, tt.yChannel)
			if pixel := got.RGBAAt(0, 0); pixel != tt.want {
				t.Fatalf("selected channel %d produced %#v, want %#v", tt.channel, pixel, tt.want)
			}
		})
	}
}

func TestDisplacementMapUnpremultipliesPartiallyTransparentMapChannels(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for y := 0; y < 2; y++ {
		source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
		source.SetRGBA(1, y, color.RGBA{G: 255, A: 255})
		source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
	}

	mapImage := image.NewRGBA(image.Rect(0, 0, 3, 1))
	for x := 0; x < 3; x++ {
		// Store a straight-red value of 255 at alpha 128. image.RGBA
		// premultiplies it internally; the selector must recover 255.
		mapImage.Set(x, 0, color.NRGBA{R: 255, G: 128, A: 128})
	}

	got := image.NewRGBA(image.Rect(0, 0, 3, 1))
	displacementMapRGBA(got, source, mapImage, 2, 0, 1)
	if pixel := got.RGBAAt(0, 0); pixel != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("partially transparent map sample = %#v, want +1px green source sample", pixel)
	}
}

// Source: filter_displacement_map_channel_precision_test.go
func TestDisplacementMapUnpremultipliesLowAlphaChannelsBeforeSelection(t *testing.T) {
	tests := []struct {
		name       string
		premulR    uint8
		alpha      uint8
		wantSource int
	}{
		{name: "low alpha half-step remains fractional", premulR: 1, alpha: 2, wantSource: 1},
		{name: "fully saturated at low alpha", premulR: 2, alpha: 2, wantSource: 2},
		{name: "zero premultiplied channel remains zero", premulR: 0, alpha: 2, wantSource: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 3, 2))
			for y := 0; y < 2; y++ {
				source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
				source.SetRGBA(1, y, color.RGBA{G: 255, A: 255})
				source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
			}

			mapImage := image.NewRGBA(image.Rect(0, 0, 3, 2))
			for y := 0; y < 2; y++ {
				for x := 0; x < 3; x++ {
					i := mapImage.PixOffset(x, y)
					// Write a valid premultiplied RGBA tuple directly so the
					// low-alpha quantization boundary is explicit and repeatable.
					mapImage.Pix[i] = tt.premulR
					mapImage.Pix[i+1] = 1
					mapImage.Pix[i+2] = 0
					mapImage.Pix[i+3] = tt.alpha
				}
			}

			dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
			displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

			var want color.RGBA
			switch tt.wantSource {
			case 2:
				want = color.RGBA{B: 255, A: 255}
			case 0:
				want = color.RGBA{R: 255, A: 255}
			default:
				want = color.RGBA{G: 255, A: 255}
			}
			if got := dst.RGBAAt(1, 0); got != want {
				t.Errorf("center pixel = %#v, want %#v", got, want)
			}
		})
	}
}

func TestDisplacementMapAlphaSelectorKeepsPremultipliedAlphaValue(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, -1, 3, 1))
	for y := -1; y < 1; y++ {
		source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
		source.SetRGBA(1, y, color.RGBA{G: 255, A: 255})
		source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
	}

	mapImage := image.NewRGBA(image.Rect(0, 0, 3, 1))
	for x := 0; x < 3; x++ {
		i := mapImage.PixOffset(x, 0)
		mapImage.Pix[i] = 1
		mapImage.Pix[i+1] = 1
		mapImage.Pix[i+3] = 128
	}

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	displacementMapRGBA(dst, source, mapImage, 2, 3, 1)
	// The A selector reads 128 directly; it is not unpremultiplied.
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{G: 254, B: 1, A: 255}) {
		t.Fatalf("alpha channel selection = %#v, want green sample from near-neutral G and A selector", got)
	}
}


func TestDisplacementMapLinearRGBConvertsMapChannelsBeforeSelection(t *testing.T) {
	newSource := func() *image.RGBA {
		source := image.NewRGBA(image.Rect(0, 0, 3, 2))
		for y := 0; y < 2; y++ {
			source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
			source.SetRGBA(1, y, color.RGBA{G: 255, A: 255})
			source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
		}
		return source
	}

	t.Run("sRGB map channel", func(t *testing.T) {
		mapImage := image.NewRGBA(image.Rect(0, 0, 3, 2))
		for y := 0; y < 2; y++ {
			for x := 0; x < 3; x++ {
				mapImage.SetRGBA(x, y, color.RGBA{R: 128, G: 128, B: 128, A: 255})
			}
		}
		dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
		displacementMapRGBA(dst, newSource(), mapImage, 2, 0, 3)
		got := dst.RGBAAt(1, 0)
		if got.G < 250 || got.R > 2 || got.B > 2 || got.A < 250 {
			t.Fatalf("sRGB map sample = %#v, want the near-neutral green source pixel", got)
		}
	})

	for _, alpha := range []uint8{255, 128} {
		t.Run(fmt.Sprintf("linearRGB map channel alpha=%d", alpha), func(t *testing.T) {
			mapImage := image.NewRGBA(image.Rect(0, 0, 3, 2))
			for y := 0; y < 2; y++ {
				for x := 0; x < 3; x++ {
					mapImage.Set(x, y, color.NRGBA{R: 128, G: 128, B: 128, A: alpha})
				}
			}
			linearMap := image.NewRGBA(mapImage.Bounds())
			convertFilterSurfaceColorSpace(linearMap, mapImage, true)

			dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
			displacementMapRGBA(dst, newSource(), linearMap, 2, 0, 3)
			got := dst.RGBAAt(1, 0)
			// 128/255 sRGB converts to about 0.216 linear light. With
			// scale=2 this samples about 0.568px to the left of x=1,
			// blending the red and green source pixels in premultiplied space.
			if got.R < 140 || got.R > 150 || got.G < 105 || got.G > 115 ||
				got.B > 2 || got.A < 250 {
				t.Fatalf("linearRGB map sample = %#v, want an opaque red/green blend near (145,110)", got)
			}
		})
	}
}

// Source: filter_displacement_map_color_space_test.go
func TestSVGDisplacementMapColorInterpolationAppliesToIn2(t *testing.T) {
	render := func(colorSpace string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4"
				color-interpolation-filters="` + colorSpace + `">
				<feFlood flood-color="#808080" x="0" y="0" width="8" height="4" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="4"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g filter="url(#f)">
				<rect x="0" y="0" width="2" height="4" fill="#ff0000"/>
				<rect x="2" y="0" width="2" height="4" fill="#00ff00"/>
				<rect x="4" y="0" width="2" height="4" fill="#0000ff"/>
				<rect x="6" y="0" width="2" height="4" fill="#ffffff"/>
			</g>
		</svg>`)
		img, err := Render(source, Options{Width: 8, Height: 4})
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
	different := false
	for i := range sRGB {
		if sRGB[i] != linearRGB[i] {
			different = true
			break
		}
	}
	if !different {
		t.Fatal("mid-gray displacement map should produce different sampling under sRGB and linearRGB because only in2 is converted")
	}
}

// Source: filter_displacement_map_diagonal_sampling_test.go
func TestDisplacementMapFractionalDiagonalBlendsFourNeighbors(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 3))
	source.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})
	source.SetRGBA(2, 1, color.RGBA{G: 255, A: 255})
	source.SetRGBA(1, 2, color.RGBA{B: 255, A: 255})
	source.SetRGBA(2, 2, color.RGBA{R: 255, G: 255, B: 255, A: 255})

	mapImage := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			mapImage.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 128, A: 255})
		}
	}

	dst := image.NewRGBA(image.Rect(0, 0, 3, 3))
	displacementMapRGBA(dst, source, mapImage, 1, 0, 1)

	got := dst.RGBAAt(1, 1)
	want := color.RGBA{R: 128, G: 128, B: 128, A: 255}
	if got != want {
		t.Fatalf("diagonal half-pixel sample = %#v, want %#v (equal four-neighbor blend)", got, want)
	}
}

func TestDisplacementMapFractionalDiagonalBlendsTransparentCorner(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 2, 2))
	source.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})

	mapImage := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			mapImage.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 128, A: 255})
		}
	}

	dst := image.NewRGBA(image.Rect(1, 1, 2, 2))
	displacementMapRGBA(dst, source, mapImage, 1, 0, 1)

	got := dst.RGBAAt(1, 1)
	want := color.RGBA{R: 64, A: 64}
	if got != want {
		t.Fatalf("diagonal transparent-corner sample = %#v, want %#v (one quarter opaque red)", got, want)
	}
}

// Source: filter_displacement_map_first_primitive_omitted_in2_render_test.go
func TestSVGDisplacementMapHalfPixelUsesBilinearInterpolation(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="half-pixel" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="1" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="#bf8080" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter>
		</defs>
		<g filter="url(#half-pixel)">
			<rect width="1" height="1" fill="red"/>
			<rect x="1" width="1" height="1" fill="lime"/>
			<rect x="2" width="1" height="1" fill="blue"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 1})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(1, 0)
	if got.R > 10 || got.G < 115 || got.G > 140 || got.B < 115 || got.B > 140 || got.A < 245 {
		t.Fatalf("half-pixel sample = %#v, want opaque ~50%% green + ~50%% blue", got)
	}
}

func TestSVGDisplacementMapFractionalSampleBlendsTransparentEdge(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="fractional-edge" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="1" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="#bf8080" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter>
		</defs>
		<g filter="url(#fractional-edge)">
			<rect width="1" height="1" fill="red"/>
			<rect x="1" width="1" height="1" fill="lime"/>
			<rect x="2" width="1" height="1" fill="blue"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 1})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(2, 0)
	// Sampling at x=2.5 combines the last opaque blue pixel with transparent
	// space outside the source bounds; premultiplied blue and alpha are halved.
	if got.R > 10 || got.G > 10 || got.B < 115 || got.B > 140 || got.A < 115 || got.A > 140 {
		t.Fatalf("fractional edge sample = %#v, want half-alpha blue", got)
	}
}

// Source: filter_displacement_map_input_region_render_test.go
func TestSVGDisplacementMapOmittedInputWithDisjointMapRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
		<defs>
			<filter id="displacement-map-input-union" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="6" y="1" width="2" height="2" result="map"/>
				<feFlood flood-color="blue" x="1" y="1" width="2" height="2"/>
				<feDisplacementMap in2="map" scale="0"/>
			</filter>
		</defs>
		<rect width="9" height="4" fill="white" filter="url(#displacement-map-input-union)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 9, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			if x >= 1 && x < 3 && y >= 1 && y < 3 {
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("displacement source at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside displacement source at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_displacement_map_input_union_subregion_test.go
func TestSVGFilterDisplacementMapDefaultSubregionUnionsBothInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 6)
	current := image.Rect(1, 1, 3, 3)
	named := map[string]image.Rectangle{
		"source": image.Rect(1, 1, 3, 3),
		"map":    image.Rect(8, 2, 11, 5),
	}
	primitive := &svgNode{
		name: "feDisplacementMap",
		attrs: map[string]string{
			"in":  "source",
			"in2": "map",
		},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(1, 1, 11, 5)
	if got != want {
		t.Fatalf("filterPrimitiveInputRegion() = %v, want union %v", got, want)
	}
}

func TestSVGFilterDisplacementMapEmptyNamedInputKeepsOtherInputRegion(t *testing.T) {
	filterRegion := image.Rect(0, 0, 12, 6)
	current := image.Rect(4, 1, 6, 3)
	named := map[string]image.Rectangle{
		"empty": image.Rectangle{},
		"map":   image.Rect(8, 2, 11, 5),
	}
	primitive := &svgNode{
		name: "feDisplacementMap",
		attrs: map[string]string{
			"in":  "empty",
			"in2": "map",
		},
	}

	got := filterPrimitiveInputRegion(primitive, current, filterRegion, named)
	want := image.Rect(8, 2, 11, 5)
	if got != want {
		t.Fatalf("filterPrimitiveInputRegion() = %v, want non-empty input region %v", got, want)
	}
}

// Source: filter_displacement_map_interpolation_test.go
func TestDisplacementMapFractionalOffsetUsesBilinearSampling(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	source := image.NewRGBA(bounds)
	displacement := image.NewRGBA(bounds)
	for y := 0; y < 2; y++ {
		source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
		source.SetRGBA(1, y, color.RGBA{B: 255, A: 255})
		for x := 0; x < 2; x++ {
			displacement.SetRGBA(x, y, color.RGBA{R: 191, G: 128, A: 255})
		}
	}
	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, displacement, 2, 0, 1)

	got := dst.RGBAAt(0, 0)
	if got.R < 110 || got.R > 145 || got.B < 110 || got.B > 145 || got.A < 245 {
		t.Fatalf("fractional displacement output = %#v, want opaque bilinear red/blue blend", got)
	}
}

func TestDisplacementMapUnpremultipliesLowAlphaMapChannels(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	source := image.NewRGBA(bounds)
	displacement := image.NewRGBA(bounds)
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			source.SetRGBA(x, y, color.RGBA{R: 32, G: 64, B: 96, A: 128})
			// Stored premultiplied channel values 64/128 represent an
			// unpremultiplied channel value of 127.5, i.e. neutral 0.5.
			displacement.SetRGBA(x, y, color.RGBA{R: 64, G: 64, A: 128})
		}
	}
	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, displacement, 4, 0, 1)

	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			got := dst.RGBAAt(x, y)
			want := source.RGBAAt(x, y)
			if displacementTestAbsInt(int(got.R)-int(want.R)) > 1 ||
				displacementTestAbsInt(int(got.G)-int(want.G)) > 1 ||
				displacementTestAbsInt(int(got.B)-int(want.B)) > 1 ||
				displacementTestAbsInt(int(got.A)-int(want.A)) > 1 {
				t.Fatalf("low-alpha neutral map output (%d,%d) = %#v, want approximately %#v", x, y, got, want)
			}
		}
	}
}

func displacementTestAbsInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// Source: filter_displacement_map_linear_rgb_allocation_failure_test.go
func TestSVGFilterDisplacementMapReleasesLinearMapWhenMapAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feDisplacementMap",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic",
				"scale": "0", "xChannelSelector": "R", "yChannelSelector": "G",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 71, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic fits, but the sole linearRGB conversion surface for
	// in2 must fail. SVG 1.1 does not convert the displaced in input.
	baseline := int64(maxTemporarySurfacePixels) - 7
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"displacement-second-input": filter}

	err := applySVGFilter(dst, target, svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "displacement-second-input")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feDisplacementMap map conversion allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed displacement map conversion = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed displacement map = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB displacement map conversion allocation failure")
	}

	// The map-allocation failure leaves the original budget untouched. Use
	// a fresh budget with room for SourceGraphic plus the primitive output to
	// independently verify that the sRGB path needs no conversion scratch.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	retryBaseline := int64(maxTemporarySurfacePixels) - 8
	retryBudget := &temporarySurfaceBudget{
		usedPixels: retryBaseline,
		filterStack: make(map[string]bool),
	}
	if err := applySVGFilter(dst, target, svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), retryBudget, "displacement-second-input"); err != nil {
		t.Fatalf("sRGB feDisplacementMap retry after map allocation failure = %v", err)
	}
	if got := retryBudget.usedPixels; got != retryBaseline {
		t.Fatalf("temporary pixels after sRGB displacement retry = %d, want baseline %d", got, retryBaseline)
	}
	if len(retryBudget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after displacement retry = %v, want empty", retryBudget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("sRGB displacement retry output pixel = %#v, want opaque red", got)
	}
}

func TestSVGFilterDisplacementMapReleasesLinearMapWhenOutputAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feDisplacementMap",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic",
				"scale": "0", "xChannelSelector": "R", "yChannelSelector": "G",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 67, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic and the sole in2 linearRGB conversion fit; the primitive
	// output allocation must fail and release the conversion surface.
	baseline := int64(maxTemporarySurfacePixels) - 11
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"displacement-output": filter}

	err := applySVGFilter(dst, target, svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "displacement-output")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feDisplacementMap output allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed displacement output allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed displacement output = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB displacement output allocation failure")
	}

	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "displacement-output"); err != nil {
		t.Fatalf("sRGB displacement retry after output allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB displacement output retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after displacement output retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("sRGB displacement output retry pixel = %#v, want opaque red", got)
	}
}

// Source: filter_displacement_map_map_subregion_render_test.go
func TestSVGDisplacementMapUsesTransparentSamplesOutsideMapSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="map-subregion" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="#ff8080" x="1" y="0" width="1" height="3" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="G"
					x="0" y="0" width="3" height="3"/>
			</filter>
		</defs>
		<g filter="url(#map-subregion)">
			<rect x="0" y="0" width="1" height="3" fill="red"/>
			<rect x="1" y="0" width="1" height="3" fill="lime"/>
			<rect x="2" y="0" width="1" height="3" fill="blue"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// Outside the map subregion the map is transparent black: R=0 gives
	// -1px X displacement. Inside it, R=255 gives +1px X displacement.
	// The in-region G=128 keeps Y neutral; outside, transparent black also
	// shifts Y by -1px, but each source column is constant across all rows.
	cases := []struct {
		x    int
		want [3]uint8
	}{
		{x: 1, want: [3]uint8{0, 0, 255}},
		{x: 2, want: [3]uint8{0, 255, 0}},
	}
	for _, tc := range cases {
		got := img.RGBAAt(tc.x, 1)
		if got.R != tc.want[0] || got.G != tc.want[1] || got.B != tc.want[2] || got.A < 245 {
			t.Errorf("pixel at (%d,1) = %#v, want opaque RGB(%d,%d,%d)", tc.x, got, tc.want[0], tc.want[1], tc.want[2])
		}
	}
	if got := img.RGBAAt(0, 1); got.A != 0 {
		t.Errorf("pixel at (0,1) = %#v, want transparent after sampling outside SourceGraphic", got)
	}
}

// Source: filter_displacement_map_named_inputs_render_test.go
func TestSVGDisplacementMapSignedOffsetsWithNamedInputs(t *testing.T) {
	tests := []struct {
		name      string
		mapColor  string
		want      [3]uint8
	}{
		{name: "positive offset samples right", mapColor: "red", want: [3]uint8{0, 0, 255}},
		{name: "negative offset samples left", mapColor: "black", want: [3]uint8{255, 0, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
				<defs>
					<filter id="named-displacement" filterUnits="userSpaceOnUse"
						x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
						<feOffset in="SourceGraphic" dx="0" dy="0" result="source"/>
						<feFlood flood-color="` + tt.mapColor + `" result="map"/>
						<feDisplacementMap in="source" in2="map" scale="2"
							xChannelSelector="R" yChannelSelector="A"/>
					</filter>
				</defs>
				<g filter="url(#named-displacement)">
					<rect x="0" y="0" width="1" height="3" fill="red"/>
					<rect x="1" y="0" width="1" height="3" fill="lime"/>
					<rect x="2" y="0" width="1" height="3" fill="blue"/>
				</g>
			</svg>`)
			img, err := Render(source, Options{Width: 3, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := img.RGBAAt(1, 1)
			if got.R != tt.want[0] || got.G != tt.want[1] || got.B != tt.want[2] || got.A < 250 {
				t.Fatalf("center pixel = %#v, want opaque RGB(%d,%d,%d)", got, tt.want[0], tt.want[1], tt.want[2])
			}
		})
	}
}

// Source: filter_displacement_map_nonzero_sampling_test.go
func TestDisplacementMapRGBChannelProducesPositiveAndNegativeOffsets(t *testing.T) {
	tests := []struct {
		name       string
		mapColor   color.RGBA
		wantSource int
	}{
		{name: "positive red channel offset", mapColor: color.RGBA{R: 255, G: 128, B: 128, A: 255}, wantSource: 2},
		{name: "negative red channel offset", mapColor: color.RGBA{R: 0, G: 128, B: 128, A: 255}, wantSource: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 3, 2))
			for y := 0; y < 2; y++ {
				source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
				source.SetRGBA(1, y, color.RGBA{G: 255, A: 255})
				source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
			}

			mapImage := image.NewRGBA(image.Rect(0, 0, 3, 1))
			for y := 0; y < 1; y++ {
				for x := 0; x < 3; x++ {
					mapImage.SetRGBA(x, y, tt.mapColor)
				}
			}

			got := image.NewRGBA(image.Rect(0, 0, 3, 1))
			displacementMapRGBA(got, source, mapImage, 2, 0, 1)

			want := [3]color.RGBA{
				{},
				{},
				{},
			}
			wantColor := []color.RGBA{
				{R: 255, A: 255},
				{G: 255, A: 255},
				{B: 255, A: 255},
			}
			for y := 0; y < 1; y++ {
				for x := 0; x < 3; x++ {
					sourceX := x + 1
					if tt.wantSource == 0 {
						sourceX = x - 1
					}
					if sourceX >= 0 && sourceX < 3 {
						want[x] = wantColor[sourceX]
					} else {
						want[x] = color.RGBA{}
					}
					if pixel := got.RGBAAt(x, y); pixel != want[x] {
						t.Errorf("pixel (%d,%d) = %#v, want source sample at x=%d: %#v", x, y, pixel, sourceX, want[x])
					}
				}
			}
		})
	}
}

func TestDisplacementMapAlphaSelectorUsesMapAlpha(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 2))
	source.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	source.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	source.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})
	for y := 1; y < 2; y++ { for x := 0; x < 3; x++ { source.SetRGBA(x, y, source.RGBAAt(x, 0)) } }

	mapImage := image.NewRGBA(image.Rect(0, 0, 3, 1))
	for x := 0; x < 3; x++ {
		mapImage.SetRGBA(x, 0, color.RGBA{R: 128, G: 128, B: 128, A: 255})
	}
	got := image.NewRGBA(image.Rect(0, 0, 3, 1))
	// A=255 yields +1px with scale=2; G=128 is effectively zero.
	displacementMapRGBA(got, source, mapImage, 2, 3, 1)

	if pixel := got.RGBAAt(0, 0); pixel != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("alpha-selected displacement pixel = %#v, want green source pixel", pixel)
	}
	if pixel := got.RGBAAt(2, 0); pixel != (color.RGBA{}) {
		t.Fatalf("alpha-selected edge pixel = %#v, want transparent", pixel)
	}
}

// Source: filter_displacement_map_omitted_in2_previous_result_render_test.go
func TestSVGDisplacementMapUnpremultipliesPartialAlphaMapInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs>
			<filter id="partial-alpha-displacement" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="2" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" flood-opacity="0.5" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="A"/>
			</filter>
		</defs>
		<g filter="url(#partial-alpha-displacement)">
			<rect x="0" y="0" width="1" height="2" fill="red"/>
			<rect x="1" y="0" width="1" height="2" fill="lime"/>
			<rect x="2" y="0" width="1" height="2" fill="blue"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// The map's stored premultiplied red is about 128 at alpha 128.
	// SVG channel selection uses the unpremultiplied red value (255),
	// yielding +1px; alpha remains 128 and therefore gives zero Y offset.
	got := img.RGBAAt(0, 0)
	if got.G < 245 || got.R > 10 || got.B > 10 || got.A < 245 {
		t.Fatalf("displaced pixel = %#v, want opaque green source pixel at x=1", got)
	}
}

// Source: filter_displacement_map_primitive_region_render_test.go
func TestSVGDisplacementMapClipsOutputToPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="displacement-output-region" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="white" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="G"
					x="1" y="1" width="1" height="1"/>
			</filter>
		</defs>
		<g filter="url(#displacement-output-region)">
			<rect width="1" height="1" fill="red"/>
			<rect x="1" width="1" height="1" fill="lime"/>
			<rect x="2" width="1" height="1" fill="blue"/>
			<rect y="1" width="1" height="1" fill="yellow"/>
			<rect x="1" y="1" width="1" height="1" fill="cyan"/>
			<rect x="2" y="1" width="1" height="1" fill="magenta"/>
			<rect y="2" width="1" height="1" fill="black"/>
			<rect x="1" y="2" width="1" height="1" fill="white"/>
			<rect x="2" y="2" width="1" height="1" fill="orange"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			got := img.RGBAAt(x, y)
			if x == 1 && y == 1 {
				if got.R < 245 || got.G < 155 || got.G > 175 || got.B > 10 || got.A < 245 {
					t.Errorf("primitive-region pixel = %#v, want opaque orange sampled from (2,2)", got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside primitive subregion at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGDisplacementMapTransparentMapPixelUsesZeroChannels(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="transparent-map-pixel" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="white" result="opaque-map"/>
				<feFlood flood-color="red" flood-opacity="0" x="1" y="1" width="1" height="1" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="A"/>
			</filter>
		</defs>
		<g filter="url(#transparent-map-pixel)">
			<rect width="1" height="1" fill="red"/>
			<rect x="1" width="1" height="1" fill="lime"/>
			<rect x="2" width="1" height="1" fill="blue"/>
			<rect y="1" width="1" height="1" fill="yellow"/>
			<rect x="1" y="1" width="1" height="1" fill="cyan"/>
			<rect x="2" y="1" width="1" height="1" fill="magenta"/>
			<rect y="2" width="1" height="1" fill="black"/>
			<rect x="1" y="2" width="1" height="1" fill="white"/>
			<rect x="2" y="2" width="1" height="1" fill="orange"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// At (1,1), alpha is zero, so both selected channels are zero.
	// scale=2 therefore samples one pixel up and left: the red source pixel.
	got := img.RGBAAt(1, 1)
	if got.R < 245 || got.G > 10 || got.B > 10 || got.A < 245 {
		t.Fatalf("center pixel = %#v, want opaque red sampled from (0,0)", got)
	}
}

// Source: filter_displacement_map_primitive_subregion_render_test.go
func TestSVGDisplacementMapOutputIsClippedByPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feDisplacementMap in="SourceGraphic" in2="SourceGraphic" scale="2"
				xChannelSelector="R" yChannelSelector="G" x="3" y="1" width="2" height="3"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="3" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	inside := false
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x >= 3 && x < 5 && y >= 1 && y < 4 {
				if got.A > 0 {
					inside = true
				}
				continue
			}
			if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside primitive subregion", x, y, got)
			}
		}
	}
	if !inside {
		t.Fatal("displacement map produced no output inside primitive subregion")
	}
}

// Source: filter_displacement_map_render_test.go
func TestSVGDisplacementMapUsesSelectedChannelsForIndependentAxes(t *testing.T) {
	const artwork = `<g>
		<rect x="0" y="0" width="1" height="1" fill="#ff0000"/>
		<rect x="1" y="0" width="1" height="1" fill="#00ff00"/>
		<rect x="2" y="0" width="1" height="1" fill="#0000ff"/>
		<rect x="0" y="1" width="1" height="1" fill="#ffff00"/>
		<rect x="1" y="1" width="1" height="1" fill="#00ffff"/>
		<rect x="2" y="1" width="1" height="1" fill="#ff00ff"/>
		<rect x="0" y="2" width="1" height="1" fill="#808080"/>
		<rect x="1" y="2" width="1" height="1" fill="#c0c0c0"/>
		<rect x="2" y="2" width="1" height="1" fill="#404040"/>
	</g>`

	render := func(withFilter bool) *image.RGBA {
		filter := ""
		if withFilter {
			filter = `<defs><filter id="shift" x="0" y="0" width="3" height="3" filterUnits="userSpaceOnUse">
				<feFlood x="-100%" y="-100%" width="300%" height="300%" flood-color="#ff0000" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2" xChannelSelector="R" yChannelSelector="A"/>
			</filter></defs>`
		}
		target := artwork
		if withFilter {
			target = `<g filter="url(#shift)">` + artwork + `</g>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">` + filter + target + `</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 3, 3
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(withFilter=%t): %v", withFilter, err)
		}
		return img
	}

	plain := render(false)
	displaced := render(true)
	if got, want := displaced.RGBAAt(1, 1), plain.RGBAAt(2, 2); got != want {
		t.Fatalf("displaced center pixel = %#v, want source pixel at (2,2): %#v", got, want)
	}
}


func TestSVGDisplacementMapTurbulenceUsesInheritedFilterColorSpace(t *testing.T) {
	render := func(rootStyle, filterStyle, targetStyle string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" style="` + rootStyle + `">
			<defs><filter id="combined" style="` + filterStyle + `">
				<feTurbulence type="fractalNoise" baseFrequency="0.19 0.13" numOctaves="2" seed="41" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="5" xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g style="` + targetStyle + `">
				<g filter="url(#combined)"><rect x="0" width="4" height="16" fill="#d02020"/><rect x="4" width="4" height="16" fill="#20d040"/><rect x="8" width="4" height="16" fill="#2040d0"/><rect x="12" width="4" height="16" fill="#e0c020"/></g>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 16
		img, err := Render(source, opts)
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), img.Pix...)
	}

	inheritedSRGB := render("color-interpolation-filters: sRGB", "", "color-interpolation-filters: linearRGB")
	explicitFilterSRGB := render("color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB")
	inheritedLinear := render("color-interpolation-filters: linearRGB", "", "color-interpolation-filters: sRGB")
	explicitFilterLinear := render("color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB")
	if !bytes.Equal(inheritedSRGB, explicitFilterSRGB) {
		t.Fatal("turbulence and displacement primitives should use inherited filter-definition sRGB despite conflicting target style")
	}
	if !bytes.Equal(inheritedLinear, explicitFilterLinear) {
		t.Fatal("turbulence and displacement primitives should use inherited filter-definition linearRGB despite conflicting target style")
	}
	if bytes.Equal(inheritedSRGB, inheritedLinear) {
		t.Fatal("sRGB and linearRGB displacement chains should produce different pixels for non-uniform source content")
	}
}


func TestSVGColorMatrixDisplacementChainUsesInheritedFilterColorSpace(t *testing.T) {
	render := func(rootStyle, filterStyle, targetStyle string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" style="` + rootStyle + `">
			<defs><filter id="matrix-map" style="` + filterStyle + `">
				<feFlood flood-color="#808080" result="raw-map"/>
				<feColorMatrix in="raw-map" type="matrix" values="1 0 0 0 0.2  0 1 0 0 0  0 0 1 0 0  0 0 0 1 0" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="5" xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g style="` + targetStyle + `">
				<g filter="url(#matrix-map)">
					<rect width="4" height="8" fill="#d02020"/>
					<rect x="4" width="4" height="8" fill="#20d040"/>
					<rect x="8" width="4" height="8" fill="#2040d0"/>
					<rect x="12" width="4" height="8" fill="#e0c020"/>
				</g>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render(source, opts)
		if err != nil { t.Fatal(err) }
		return append([]byte(nil), img.Pix...)
	}

	inheritedSRGB := render("color-interpolation-filters: sRGB", "", "color-interpolation-filters: linearRGB")
	explicitFilterSRGB := render("color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB")
	inheritedLinear := render("color-interpolation-filters: linearRGB", "", "color-interpolation-filters: sRGB")
	explicitFilterLinear := render("color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB")
	if !bytes.Equal(inheritedSRGB, explicitFilterSRGB) {
		t.Fatal("feColorMatrix → feDisplacementMap should preserve inherited filter-definition sRGB")
	}
	if !bytes.Equal(inheritedLinear, explicitFilterLinear) {
		t.Fatal("feColorMatrix → feDisplacementMap should preserve inherited filter-definition linearRGB")
	}
	if bytes.Equal(inheritedSRGB, inheritedLinear) {
		t.Fatal("matrix-generated displacement map should produce different pixels in sRGB and linearRGB")
	}
}


func TestSVGComponentTransferDisplacementChainUsesInheritedFilterColorSpace(t *testing.T) {
	render := func(rootStyle, filterStyle, targetStyle string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" style="` + rootStyle + `">
			<defs><filter id="transfer-map" style="` + filterStyle + `">
				<feFlood flood-color="#808080" result="raw-map"/>
				<feColorMatrix in="raw-map" type="matrix" values="1 0 0 0 0.15  0 1 0 0 0  0 0 1 0 0  0 0 0 1 0" result="matrix-map"/>
				<feComponentTransfer in="matrix-map" result="map">
					<feFuncR type="gamma" amplitude="1" exponent="2" offset="0"/>
					<feFuncG type="identity"/>
					<feFuncB type="identity"/>
					<feFuncA type="identity"/>
				</feComponentTransfer>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="6" xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g style="` + targetStyle + `">
				<g filter="url(#transfer-map)">
					<rect width="4" height="8" fill="#d02020"/>
					<rect x="4" width="4" height="8" fill="#20d040"/>
					<rect x="8" width="4" height="8" fill="#2040d0"/>
					<rect x="12" width="4" height="8" fill="#e0c020"/>
				</g>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render(source, opts)
		if err != nil { t.Fatal(err) }
		return append([]byte(nil), img.Pix...)
	}

	inheritedSRGB := render("color-interpolation-filters: sRGB", "", "color-interpolation-filters: linearRGB")
	explicitFilterSRGB := render("color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB")
	inheritedLinear := render("color-interpolation-filters: linearRGB", "", "color-interpolation-filters: sRGB")
	explicitFilterLinear := render("color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB")
	if !bytes.Equal(inheritedSRGB, explicitFilterSRGB) {
		t.Fatal("feColorMatrix → feComponentTransfer → feDisplacementMap should preserve inherited sRGB")
	}
	if !bytes.Equal(inheritedLinear, explicitFilterLinear) {
		t.Fatal("feColorMatrix → feComponentTransfer → feDisplacementMap should preserve inherited linearRGB")
	}
	if bytes.Equal(inheritedSRGB, inheritedLinear) {
		t.Fatal("component-transfer-generated displacement map should differ between sRGB and linearRGB")
	}
}

// Source: filter_displacement_map_scale_render_test.go
func TestDisplacementMapNegativeScaleReversesSelectedOffset(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 5, 3))
	for x, c := range []color.RGBA{
		{R: 255, A: 255},
		{G: 255, A: 255},
		{B: 255, A: 255},
		{R: 255, G: 255, A: 255},
		{R: 255, B: 255, A: 255},
	} {
		for y := 0; y < 3; y++ { source.SetRGBA(x, y, c) }
	}
	mapImage := image.NewRGBA(source.Bounds())
	for x := 0; x < 5; x++ {
		for y := 0; y < 3; y++ { mapImage.SetRGBA(x, y, color.RGBA{R: 255, G: 128, A: 255}) }
	}

	positive := image.NewRGBA(source.Bounds())
	negative := image.NewRGBA(source.Bounds())
	displacementMapRGBA(positive, source, mapImage, 2, 0, 1)
	displacementMapRGBA(negative, source, mapImage, -2, 0, 1)

	if got := positive.RGBAAt(2, 1); got != source.RGBAAt(3, 1) {
		t.Fatalf("positive scale sample = %#v, want source x=3 %#v", got, source.RGBAAt(3, 0))
	}
	if got := negative.RGBAAt(2, 1); got != source.RGBAAt(1, 1) {
		t.Fatalf("negative scale sample = %#v, want source x=1 %#v", got, source.RGBAAt(1, 0))
	}
}

func TestDisplacementMapMaximumScaleClipsSamplesOutsideSource(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	source := image.NewRGBA(bounds)
	mapImage := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			source.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
			mapImage.SetRGBA(x, y, color.RGBA{R: 255, G: 255, A: 255})
		}
	}

	// The parser's viewport-derived maximum is 4 * max(width,height) = 12.
	// At this scale the selected positive displacement sends every sample
	// outside the small source surface, which must resolve to transparent.
	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 12, 0, 1)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("maximum-scale sample at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_displacement_map_scale_validation_test.go
func TestParseDisplacementMapScaleViewportBoundary(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	for _, scale := range []string{"12", "-12"} {
		t.Run("accepted "+scale, func(t *testing.T) {
			node := &svgNode{attrs: map[string]string{"scale": scale}}
			if got, _, _, err := parseDisplacementMap(node, bounds); err != nil || got == 0 {
				t.Fatalf("parseDisplacementMap(scale=%q) = %v, error %v; want accepted nonzero scale", scale, got, err)
			}
		})
	}

	for _, scale := range []string{"12.0001", "-12.0001", "NaN", "+Inf", "-Inf"} {
		t.Run("rejected "+scale, func(t *testing.T) {
			node := &svgNode{attrs: map[string]string{"scale": scale}}
			if _, _, _, err := parseDisplacementMap(node, bounds); err == nil {
				t.Fatalf("parseDisplacementMap(scale=%q) unexpectedly succeeded", scale)
			}
		})
	}
}

func TestParseDisplacementMapUsesXMLWhitespaceOnly(t *testing.T) {
	bounds := image.Rect(0, 0, 10, 10)
	tests := []struct {
		name string
		attrs map[string]string
		wantScale float64
		wantX, wantY int
		wantErr bool
	}{
		{name: "scale and selectors accept XML whitespace", attrs: map[string]string{
			"scale": "\t2.5\r", "xChannelSelector": "\nR ", "yChannelSelector": " G\t",
		}, wantScale: 2.5, wantX: 0, wantY: 1},
		{name: "scale rejects NBSP", attrs: map[string]string{"scale": "\u00a02.5\u00a0"}, wantErr: true},
		{name: "x selector rejects NBSP", attrs: map[string]string{"xChannelSelector": "\u00a0R\u00a0"}, wantErr: true},
		{name: "y selector rejects NBSP", attrs: map[string]string{"yChannelSelector": "\u00a0A\u00a0"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotScale, gotX, gotY, err := parseDisplacementMap(&svgNode{name: "feDisplacementMap", attrs: tt.attrs}, bounds)
			if tt.wantErr {
				if err == nil { t.Fatalf("parseDisplacementMap accepted attributes %q", tt.attrs) }
				return
			}
			if err != nil { t.Fatalf("parseDisplacementMap error = %v", err) }
			if gotScale != tt.wantScale || gotX != tt.wantX || gotY != tt.wantY {
				t.Fatalf("parsed = (%v,%d,%d), want (%v,%d,%d)", gotScale, gotX, gotY, tt.wantScale, tt.wantX, tt.wantY)
			}
		})
	}
}

func TestParseDisplacementMapDefaultsAndSelectorValidation(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 3)
	node := &svgNode{attrs: map[string]string{}}
	scale, x, y, err := parseDisplacementMap(node, bounds)
	if err != nil || scale != 0 || x != 3 || y != 3 {
		t.Fatalf("default displacement map = scale %v, selectors %d/%d, error %v; want 0/A/A", scale, x, y, err)
	}

	for _, key := range []string{"xChannelSelector", "yChannelSelector"} {
		node := &svgNode{attrs: map[string]string{key: "Q"}}
		if _, _, _, err := parseDisplacementMap(node, bounds); err == nil {
			t.Fatalf("invalid %s unexpectedly succeeded", key)
		}
	}
}

// Source: filter_displacement_map_source_color_space_render_test.go
func TestSVGFilterDisplacementMapLinearRGBOnlyConvertsMapInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs>
			<filter id="displacement-source-space" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="2" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="linearRGB">
				<feFlood flood-color="white" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="1"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter>
		</defs>
		<g filter="url(#displacement-source-space)">
			<rect x="0" y="0" width="1" height="2" fill="black"/>
			<rect x="1" y="0" width="1" height="2" fill="white"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// scale=1 and a white R channel sample the source halfway between
	// the black and white pixels. Source colors stay in their original
	// sRGB space, so the interpolated result is approximately 128, not 188.
	got := img.RGBAAt(0, 0)
	if got.R < 126 || got.R > 130 || got.G < 126 || got.G > 130 ||
		got.B < 126 || got.B > 130 || got.A < 250 {
		t.Fatalf("halfway displaced source pixel = %#v, want opaque sRGB gray near 128", got)
	}
}

// Source: filter_displacement_map_source_color_space_test.go
// feDisplacementMap's color-interpolation-filters applies to in2 only.
// The displaced in image remains premultiplied and in its existing color
// space while the source interpolant samples between neighboring pixels.
func TestDisplacementMapKeepsSourceSamplingInOriginalColorSpace(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for y := 0; y < 2; y++ {
		source.SetRGBA(1, y, color.RGBA{R: 255, A: 255})
		source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
	}

	tests := []struct {
		name       string
		mapRed     uint8
		mapGreen   uint8
		linearMap  bool
	}{
		{name: "sRGB map", mapRed: 191, mapGreen: 128},
		// These encoded values become approximately 0.75 and 0.50
		// in linearRGB, yielding the same half-pixel X offset and
		// effectively neutral Y offset as the sRGB case.
		{name: "linearRGB map", mapRed: 225, mapGreen: 188, linearMap: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapImage := image.NewRGBA(image.Rect(0, 0, 3, 2))
			for y := 0; y < 2; y++ {
				for x := 0; x < 3; x++ {
					mapImage.Set(x, y, color.NRGBA{
						R: tt.mapRed, G: tt.mapGreen, A: 255,
					})
				}
			}
			if tt.linearMap {
				linearMap := image.NewRGBA(mapImage.Bounds())
				convertFilterSurfaceColorSpace(linearMap, mapImage, true)
				mapImage = linearMap
			}

			dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
			displacementMapRGBA(dst, source, mapImage, 2, 0, 1)
			got := dst.RGBAAt(1, 0)
			// The source contains opaque sRGB red at x=1 and blue at x=2.
			// Its half-pixel interpolant must remain an sRGB-space blend;
			// converting in1 to linearRGB would produce much darker values.
			if got.R < 125 || got.R > 130 || got.G != 0 ||
				got.B < 125 || got.B > 130 || got.A != 255 {
				t.Fatalf("source sample = %#v, want an opaque sRGB red/blue midpoint", got)
			}
		})
	}
}

// Source: filter_displacement_map_test.go
func TestDisplacementMapUnpremultipliesSelectedColorChannels(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	source := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			value := uint8(x*40 + y*30)
			source.SetRGBA(x, y, color.RGBA{R: value, A: 255})
		}
	}

	mapImage := image.NewRGBA(bounds)
	// These premultiplied channels represent unpremultiplied R=G=128.
	// Both selected channels should therefore produce zero displacement.
	mapImage.SetRGBA(1, 1, color.RGBA{R: 64, G: 64, A: 128})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

	if got := dst.RGBAAt(1, 1); got != (color.RGBA{R: 70, A: 255}) {
		t.Fatalf("center pixel = %#v, want unchanged source pixel after neutral unpremultiplied channel selection", got)
	}
}

func TestDisplacementMapAlphaSelectorUsesAlphaWithoutUnpremultiplying(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	source := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			value := uint8(x*40 + y*30)
			source.SetRGBA(x, y, color.RGBA{R: value, A: 255})
		}
	}

	mapImage := image.NewRGBA(bounds)
	mapImage.SetRGBA(1, 1, color.RGBA{R: 64, G: 64, A: 255})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 3, 3)

	if got := dst.RGBAAt(1, 1); got != (color.RGBA{R: 140, A: 255}) {
		t.Fatalf("center pixel = %#v, want source sample displaced by the selected alpha channel", got)
	}
}

func TestDisplacementMapLinearRGBConversionChangesColorSelectorsButPreservesAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 1)
	source := image.NewRGBA(bounds)
	source.SetRGBA(0, 0, color.RGBA{R: 0, A: 255})
	source.SetRGBA(1, 0, color.RGBA{R: 100, A: 255})
	source.SetRGBA(2, 0, color.RGBA{R: 200, A: 255})

	mapImage := image.NewRGBA(bounds)
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		mapImage.SetRGBA(x, 0, color.RGBA{R: 64, A: 128})
	}
	linearMap := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linearMap, mapImage, true)

	// The selected red value is interpreted in the primitive's interpolation
	// space: encoded sRGB 128 becomes a substantially lower linear-light value.
	srgbOutput, linearOutput := image.NewRGBA(bounds), image.NewRGBA(bounds)
	displacementMapRGBA(srgbOutput, source, mapImage, 2, 0, 3)
	displacementMapRGBA(linearOutput, source, linearMap, 2, 0, 3)
	if got, want := srgbOutput.RGBAAt(1, 0).R, uint8(100); got != want {
		t.Fatalf("sRGB-selected center red = %d, want neutral sample %d", got, want)
	}
	if got := linearOutput.RGBAAt(1, 0).R; got == srgbOutput.RGBAAt(1, 0).R {
		t.Fatalf("linearRGB red-channel selection produced %d, want a different displaced sample", got)
	}

	// Alpha is not gamma-corrected, so selecting A must yield identical
	// displacement regardless of whether the map surface is converted.
	srgbAlpha, linearAlpha := image.NewRGBA(bounds), image.NewRGBA(bounds)
	displacementMapRGBA(srgbAlpha, source, mapImage, 2, 3, 3)
	displacementMapRGBA(linearAlpha, source, linearMap, 2, 3, 3)
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		if got, want := linearAlpha.RGBAAt(x, 0), srgbAlpha.RGBAAt(x, 0); got != want {
			t.Fatalf("alpha-selected pixel at x=%d = %#v, want unchanged %#v", x, got, want)
		}
	}
}

func TestParseDisplacementMapDefaultsChannelSelectorsToAlpha(t *testing.T) {
	node := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "4"}}
	scale, xChannel, yChannel, err := parseDisplacementMap(node, image.Rect(0, 0, 10, 10))
	if err != nil {
		t.Fatalf("parseDisplacementMap() error = %v", err)
	}
	if scale != 4 || xChannel != 3 || yChannel != 3 {
		t.Fatalf("parsed displacement map = scale %v, channels (%d,%d); want scale 4 and alpha selectors", scale, xChannel, yChannel)
	}
}

func TestDisplacementMapTreatsMissingMapPixelsAsTransparentBlack(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	source := image.NewRGBA(bounds)
	source.SetRGBA(0, 0, color.RGBA{G: 180, A: 255})
	source.SetRGBA(1, 1, color.RGBA{R: 220, A: 255})

	// The map only covers the top-left pixel. Outside these bounds its input
	// is transparent black, so the default alpha selectors are both zero.
	mapImage := image.NewRGBA(image.Rect(0, 0, 1, 1))
	mapImage.SetRGBA(0, 0, color.RGBA{A: 255})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 3, 3)

	// At (1,1), transparent-black map input displaces by (-1,-1), sampling
	// the green source pixel at (0,0), rather than skipping the operation.
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{G: 180, A: 255}) {
		t.Fatalf("pixel outside map bounds = %#v, want displaced source pixel from (0,0)", got)
	}
}

// Source: filter_displacement_map_validation_test.go
func TestParseDisplacementMapRejectsInvalidScaleAndSelectors(t *testing.T) {
	tests := []struct {
		name  string
		attrs map[string]string
	}{
		{name: "scale nan", attrs: map[string]string{"scale": "NaN"}},
		{name: "scale infinity", attrs: map[string]string{"scale": "Infinity"}},
		{name: "scale overflow", attrs: map[string]string{"scale": "1e9999"}},
		{name: "scale with unit", attrs: map[string]string{"scale": "2px"}},
		{name: "invalid x selector", attrs: map[string]string{"xChannelSelector": "L"}},
		{name: "invalid y selector", attrs: map[string]string{"yChannelSelector": "luminance"}},
		{name: "lowercase x selector", attrs: map[string]string{"xChannelSelector": "r"}},
		{name: "lowercase y selector", attrs: map[string]string{"yChannelSelector": "a"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feDisplacementMap", attrs: tc.attrs}
			if _, _, _, err := parseDisplacementMap(node, image.Rect(0, 0, 10, 10)); err == nil {
				t.Fatalf("parseDisplacementMap(attrs=%v) accepted invalid values", tc.attrs)
			}
		})
	}
}

func TestParseDisplacementMapAcceptsAllChannelSelectors(t *testing.T) {
	for selector, want := range map[string]int{"R": 0, "G": 1, "B": 2, "A": 3} {
		t.Run(selector, func(t *testing.T) {
			node := &svgNode{name: "feDisplacementMap", attrs: map[string]string{
				"scale": "2.5", "xChannelSelector": selector, "yChannelSelector": selector,
			}}
			scale, x, y, err := parseDisplacementMap(node, image.Rect(0, 0, 10, 10))
			if err != nil {
				t.Fatalf("parseDisplacementMap() error = %v", err)
			}
			if scale != 2.5 || x != want || y != want {
				t.Fatalf("parsed values = (%v, %d, %d), want (2.5, %d, %d)", scale, x, y, want, want)
			}
		})
	}
}

func TestParseDisplacementMapRejectsScaleBeyondViewportLimit(t *testing.T) {
	node := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "41"}}
	if _, _, _, err := parseDisplacementMap(node, image.Rect(0, 0, 10, 10)); err == nil {
		t.Fatal("parseDisplacementMap() accepted scale beyond viewport limit")
	}
}

// Source: filter_displacement_map_vertical_alpha_render_test.go
func TestSVGDisplacementMapUsesAlphaForPositiveVerticalOffset(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs>
			<filter id="vertical-alpha-displacement" filterUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="#8080ff" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="2"
					xChannelSelector="R" yChannelSelector="A"/>
			</filter>
		</defs>
		<g filter="url(#vertical-alpha-displacement)">
			<rect x="0" y="0" width="3" height="1" fill="blue"/>
			<rect x="0" y="1" width="3" height="1" fill="red"/>
			<rect x="0" y="2" width="3" height="1" fill="lime"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// R=128 is neutral on X; A=255 produces a +1px Y offset.
	got := img.RGBAAt(1, 1)
	if got.G < 245 || got.R > 10 || got.B > 10 || got.A < 245 {
		t.Fatalf("center pixel = %#v, want opaque green pixel sampled from (1,2)", got)
	}
}

// Source: filter_displacement_map_zero_scale_render_test.go
// A zero displacement must preserve the source pixels while the implicit
// primitive region still accounts for both named inputs.
func TestSVGFilterDisplacementMapZeroScaleRendersNamedSource(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<filter id="displacement-zero-scale" filterUnits="userSpaceOnUse"
				x="0" y="0" width="10" height="4" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="white" x="6" y="1" width="2" height="1" result="map"/>
				<feDisplacementMap in="source" in2="map" scale="0"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter>
		</defs>
		<rect width="10" height="4" fill="white" filter="url(#displacement-zero-scale)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 10, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 4; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 1 && x < 3 {
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Errorf("source pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("pixel outside source result (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_displacement_partial_allocation_cleanup_test.go
func TestSVGFilterDisplacementMapReleasesBothLinearInputsWhenOutputAllocationFailsFromfilterdisplacementpartialallocationcleanuptestgo(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{
			{name: "feDisplacementMap", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic",
				"scale": "0", "xChannelSelector": "R", "yChannelSelector": "G",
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
	ids := map[string]*svgNode{"displacement": filter}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "displacement")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feDisplacementMap error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-12); got != want {
		t.Fatalf("temporary pixel budget after failed displacement output allocation = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed displacement map = %v, want empty", budget.filterStack)
	}

	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "displacement"); err != nil {
		t.Fatalf("sRGB feDisplacementMap retry = %v", err)
	}
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-12); got != want {
		t.Fatalf("temporary pixel budget after displacement retry = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after displacement retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("displacement retry output pixel = %#v, want opaque red", got)
	}
}

// Consolidated from filter_display_none_css_and_effect_reference_render_test.go
// SVG 2 rendering model: display:none on a referenced graphical-effect
// element does not disable the effect; display:none on a filter primitive
// child excludes that primitive from the filter primitive list.
func TestSVGFilterDisplayNoneOnReferencedFilterDoesNotDisableEffect(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" display="none" color-interpolation-filters="sRGB">
			<feFlood flood-color="red"/>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.R < 250 || got.G > 5 || got.B > 5 || got.A < 250 {
		t.Fatalf("center pixel = %#v, want opaque red from referenced filter; display:none on filter element must not disable the effect", got)
	}
}

func TestSVGFilterPrimitiveInlineStyleDisplayNoneDoesNotPublishResult(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" result="current"/>
			<feFlood flood-color="blue" style="display: none" result="hidden"/>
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

func TestSVGFilterPrimitiveDisplayResolvesInheritedCustomProperties(t *testing.T) {
	tests := []struct {
		name, rootStyle, filterStyle, primitiveDisplay string
		wantRed bool
	}{
		{name: "filter custom property hides primitive", filterStyle: "--primitive-display: none", primitiveDisplay: "var(--primitive-display)", wantRed: true},
		{name: "ancestor custom property reaches filter primitive", rootStyle: "--primitive-display: none", primitiveDisplay: "var(--primitive-display)", wantRed: true},
		{name: "var fallback hides primitive", primitiveDisplay: "var(--missing-display, none)", wantRed: true},
		{name: "invalid var behaves as unset for non-inherited display", primitiveDisplay: "var(--missing-display)", wantRed: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filterStyle := ""
			if tt.filterStyle != "" {
				filterStyle = ` style="` + tt.filterStyle + `"`
			}
			rootStyle := ""
			if tt.rootStyle != "" {
				rootStyle = ` style="` + tt.rootStyle + `"`
			}
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3"` + rootStyle + `>
				<defs><filter id="f"` + filterStyle + `>
					<feFlood flood-color="red" result="visible"/>
					<feFlood flood-color="blue" style="display: ` + tt.primitiveDisplay + `" result="hidden"/>
					<feMerge><feMergeNode in="hidden"/></feMerge>
				</filter></defs>
				<rect width="3" height="3" fill="lime" filter="url(#f)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 3, Height: 3})
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			got := img.RGBAAt(1, 1)
			if tt.wantRed {
				if got.R < 250 || got.G > 5 || got.B > 5 || got.A < 250 {
					t.Fatalf("center pixel = %#v, want preceding red result because display computed to none", got)
				}
			} else if got.B < 250 || got.R > 5 || got.G > 5 || got.A < 250 {
				t.Fatalf("center pixel = %#v, want blue result because invalid display var computes as unset", got)
			}
		})
	}
}

// Consolidated from filter_drop_shadow_test.go
func TestSVGFilterDropShadowOffsetsAndCompositesSource(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs>
			<filter id="shadow" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="8">
				<feDropShadow dx="4" dy="0" stdDeviation="0" flood-color="blue" flood-opacity="0.5"/>
			</filter>
		</defs>
		<rect x="2" y="2" width="3" height="3" fill="red" filter="url(#shadow)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8

	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	source := img.RGBAAt(3, 3)
	if source.R < 240 || source.G > 10 || source.B > 10 || source.A < 240 {
		t.Fatalf("source graphic pixel = %#v, want opaque red over the shadow", source)
	}

	shadow := img.RGBAAt(7, 3)
	if shadow.B < 110 || shadow.R > 10 || shadow.G > 10 || shadow.A < 120 || shadow.A > 136 {
		t.Fatalf("drop shadow pixel = %#v, want half-alpha blue at the offset location", shadow)
	}

	if original := img.RGBAAt(7, 6); original.A != 0 {
		t.Fatalf("pixel outside source and shadow = %#v, want transparent", original)
	}
}

func TestSVGFilterDropShadowBlurProducesSoftAlphaEdge(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<filter id="shadow" filterUnits="userSpaceOnUse" x="0" y="0" width="20" height="16">
				<feDropShadow dx="3" dy="0" stdDeviation="1" flood-color="lime"/>
			</filter>
		</defs>
		<rect x="5" y="5" width="4" height="4" fill="red" filter="url(#shadow)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 20, 16

	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	center := img.RGBAAt(10, 6)
	edge := img.RGBAAt(12, 6)
	if center.G < 200 || center.A < 200 {
		t.Fatalf("drop shadow center = %#v, want visible lime shadow", center)
	}
	if edge.A == 0 || edge.A >= center.A {
		t.Fatalf("drop shadow edge alpha = %d, center alpha = %d; want a partially transparent soft edge", edge.A, center.A)
	}
}

func TestSVGFilterDropShadowHonorsColorInterpolation(t *testing.T) {
	render := func(colorInterpolation string) (uint8, uint8, uint8, uint8) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="shadow" ` + colorInterpolation + `>
				<feDropShadow dx="0" dy="0" stdDeviation="0" flood-color="blue" flood-opacity="0.5"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" fill-opacity="0.5" filter="url(#shadow)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(src, opts)
		if err != nil {
			t.Fatal(err)
		}
		got := img.RGBAAt(4, 4)
		return got.R, got.G, got.B, got.A
	}

	linearR, linearG, linearB, linearA := render("")
	srgbR, srgbG, srgbB, srgbA := render(`color-interpolation-filters="sRGB"`)
	if linearA != srgbA {
		t.Fatalf("drop-shadow alpha differs by color space: linearRGB=%d sRGB=%d", linearA, srgbA)
	}
	if linearR <= srgbR || linearB <= srgbB {
		t.Fatalf("default linearRGB drop-shadow composite = (%d,%d,%d,%d), sRGB = (%d,%d,%d,%d); want brighter linear-light channels", linearR, linearG, linearB, linearA, srgbR, srgbG, srgbB, srgbA)
	}
	if linearG != 0 || srgbG != 0 {
		t.Fatalf("unexpected green channel: linearRGB=%d sRGB=%d", linearG, srgbG)
	}
}

// Consolidated related test coverage.
func TestSVGDropShadowCompositesSourceAndShadowInSelectedColorSpace(t *testing.T) {
	render := func(colorSpace string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="8"
				color-interpolation-filters="` + colorSpace + `">
				<feDropShadow dx="2" dy="1" stdDeviation="0"
					flood-color="#00ff00" flood-opacity=".5"/>
			</filter></defs>
			<rect x="2" y="2" width="3" height="3" fill="#ff0000" filter="url(#f)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 10, Height: 8})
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
	different := false
	for i := range sRGB {
		if sRGB[i] != linearRGB[i] {
			different = true
			break
		}
	}
	if !different {
		t.Fatal("feDropShadow source/shadow compositing should differ between sRGB and linearRGB")
	}
}

// Source: filter_dropshadow_blur_scratch_budget_test.go
func TestSVGFilterDropShadowBlurScratchReleasesBeforeNextPrimitive(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feDropShadow", attrs: map[string]string{
				"dx": "0.25", "dy": "-0.25", "stdDeviation": "1",
				"color-interpolation-filters": "sRGB",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "SourceGraphic",
				"mode": "normal", "color-interpolation-filters": "linearRGB",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	// The first primitive peaks at 16 pixels: SourceGraphic, its initial
	// output, the alpha surface promoted to the final DropShadow output, and a
	// blur scratch surface. The next linearRGB blend needs two converted inputs
	// and an output in addition to SourceGraphic and the retained DropShadow
	// output (20 pixels total). Leave exactly 16 pixels available.
	baseline := int64(maxTemporarySurfacePixels) - 16
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	ids := map[string]*svgNode{"shadow": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB blend error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after rejected chain = %d, want baseline %d",
			budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after rejected chain = %v, want empty", budget.filterStack)
	}

	// Switching the blend to sRGB avoids its two converted input surfaces.
	// The same budget must permit a retry after every transient and promoted
	// surface from the failed invocation has been released.
	filter.children[1].attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow"); err != nil {
		t.Fatalf("sRGB blend retry after budget rejection = %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after successful retry = %d, want baseline %d",
			budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after retry = %v, want empty", budget.filterStack)
	}
}

// Source: filter_dropshadow_default_input_render_test.go
func TestSVGFilterDropShadowFirstPrimitiveOmittedInputMatchesSourceGraphic(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		attr := ""
		if input != "" {
			attr = ` in="` + input + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
			<defs><filter id="shadow" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="8">
				<feDropShadow` + attr + ` dx="4" dy="0" stdDeviation="0" flood-color="blue" flood-opacity="0.5"/>
			</filter></defs>
			<rect x="2" y="2" width="3" height="3" fill="red" filter="url(#shadow)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(feDropShadow in=%q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	omitted := render("")
	explicit := render("SourceGraphic")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("first feDropShadow with omitted in differs from explicit SourceGraphic")
	}
}

func TestSVGFilterDropShadowAfterPrimitiveOmittedInputMatchesCurrent(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		attr := ""
		if input != "" {
			attr = ` in="` + input + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
			<defs><filter id="shadow" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="8">
				<feFlood flood-color="red" x="2" y="2" width="3" height="3" result="paint"/>
				<feDropShadow` + attr + ` dx="4" dy="0" stdDeviation="0" flood-color="blue" flood-opacity="0.5"/>
			</filter></defs>
			<rect width="16" height="8" fill="white" filter="url(#shadow)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(feDropShadow in=%q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	omitted := render("")
	explicit := render("paint")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("feDropShadow after a prior primitive with omitted in differs from explicit previous result")
	}
}

// Source: filter_dropshadow_linear_rgb_input_allocation_failure_test.go
func TestSVGFilterDropShadowReleasesPromotedOutputWhenLinearInputAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feDropShadow",
			attrs: map[string]string{
				"dx": "0", "dy": "0", "stdDeviation": "0",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 59, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic, the initial primitive output, and the promoted alpha
	// output fit; the final linearRGB source conversion must fail.
	baseline := int64(maxTemporarySurfacePixels) - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"drop-shadow-linear-input": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "drop-shadow-linear-input")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB feDropShadow source conversion error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed drop-shadow conversion = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed drop-shadow conversion = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB drop-shadow conversion allocation failure")
	}

	// The sRGB retry uses no conversion scratch and must succeed with the
	// same remaining budget after the promoted output has been released.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "drop-shadow-linear-input"); err != nil {
		t.Fatalf("sRGB feDropShadow retry after conversion allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB drop-shadow retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after drop-shadow retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("sRGB drop-shadow retry output pixel = %#v, want opaque red", got)
	}
}

// Source: filter_dropshadow_one_axis_budget_test.go
func TestSVGFilterDropShadowOneAxisBlurFitsWithoutScratchSurface(t *testing.T) {
	for _, tc := range []struct {
		name, deviation string
	}{
		{name: "horizontal", deviation: "1 0"},
		{name: "vertical", deviation: "0 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			filter := &svgNode{
				name: "filter",
				attrs: map[string]string{
					"filterUnits": "userSpaceOnUse",
					"x": "0", "y": "0", "width": "2", "height": "2",
				},
				children: []*svgNode{
					{name: "feDropShadow", attrs: map[string]string{
						"dx": "0.25", "dy": "-0.25", "stdDeviation": tc.deviation,
						"color-interpolation-filters": "sRGB",
					}},
				},
			}
			target := &svgNode{name: "rect", attrs: map[string]string{
				"width": "2", "height": "2", "fill": "red",
			}}

			// A one-axis blur writes directly into the primitive output. Only
			// SourceGraphic, the initial output, and the alpha surface are live
			// at peak; unlike a two-axis blur, it must not allocate scratch.
			baseline := int64(maxTemporarySurfacePixels) - 12
			budget := &temporarySurfaceBudget{
				usedPixels: baseline,
				filterStack: make(map[string]bool),
			}
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			ref := "one-axis-shadow-" + tc.name
			if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
				map[string]*svgNode{ref: filter}, make(map[string]bool),
				make(map[string]bool), budget, ref); err != nil {
				t.Fatalf("one-axis feDropShadow at exact surface budget: %v", err)
			}
			if got := budget.usedPixels; got != baseline {
				t.Fatalf("temporary pixels after one-axis blur = %d, want baseline %d", got, baseline)
			}
			if len(budget.filterStack) != 0 {
				t.Fatalf("filter recursion stack after one-axis blur = %v, want empty", budget.filterStack)
			}
			if got := dst.RGBAAt(0, 0); got.A == 0 {
				t.Fatal("one-axis DropShadow produced a transparent output for an opaque source")
			}
		})
	}
}

// Source: filter_dropshadow_partial_allocation_cleanup_test.go
func TestSVGFilterDropShadowReleasesSurfacesWhenBlurAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "sRGB",
		},
		children: []*svgNode{
			{name: "feDropShadow", attrs: map[string]string{
				"dx": "0", "dy": "0", "stdDeviation": "1",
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
	ids := map[string]*svgNode{"shadow": filter}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("blurred feDropShadow error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-12); got != want {
		t.Fatalf("temporary pixel budget after failed drop-shadow blur = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed drop shadow = %v, want empty", budget.filterStack)
	}

	// A zero-radius sRGB shadow does not need the extra blur or conversion
	// surfaces, so it can reuse the exact budget after the failed attempt.
	filter.children[0].attrs["stdDeviation"] = "0"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow"); err != nil {
		t.Fatalf("zero-radius feDropShadow retry = %v", err)
	}
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-12); got != want {
		t.Fatalf("temporary pixel budget after drop-shadow retry = %d, want %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after drop-shadow retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("drop-shadow retry output pixel = %#v, want opaque red", got)
	}
}

// Source: filter_dropshadow_promoted_surface_budget_test.go
func TestSVGFilterDropShadowPromotedAlphaSurfaceRemainsBudgeted(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feDropShadow", attrs: map[string]string{
				"dx": "0", "dy": "0", "stdDeviation": "0",
			}},
			{name: "feOffset", attrs: map[string]string{
				"dx": "0.5", "dy": "0",
				"color-interpolation-filters": "linearRGB",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	// SourceGraphic + the promoted DropShadow alpha output + the fractional
	// linearRGB Offset input and output require 16 pixels at peak. Leave only
	// 15 available: the second primitive must fail rather than undercount the
	// still-live promoted output surface.
	baseline := int64(maxTemporarySurfacePixels) - 15
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	ids := map[string]*svgNode{"shadow": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("fractional linearRGB Offset error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after rejected chain = %d, want baseline %d",
			budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after rejected chain = %v, want empty", budget.filterStack)
	}

	// Integer offsets do not need the extra linearRGB input surface. The same
	// budget must therefore permit a retry once the failed chain is unwound.
	filter.children[1].attrs["dx"] = "0"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "shadow"); err != nil {
		t.Fatalf("integer Offset retry after budget rejection = %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after successful retry = %d, want baseline %d",
			budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after retry = %v, want empty", budget.filterStack)
	}
}

// Consolidated from filter_empty_named_result_no_current_fallback_render_test.go
// An explicitly defined empty named result must remain empty when consumed;
// it must not be treated like an unresolved name that falls back to CURRENT.
func TestSVGFilterEmptyNamedResultDoesNotFallbackToCurrentRegion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="3">
		<defs>
			<filter id="empty-named-result" filterUnits="userSpaceOnUse"
				x="0" y="0" width="9" height="3" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="0" height="1" result="empty"/>
				<feFlood flood-color="red" x="1" y="1" width="2" height="1"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="1" result="blue"/>
				<feFlood flood-color="lime" x="3" y="1" width="2" height="1"/>
				<feComposite in="empty" in2="blue" operator="over"/>
			</filter>
		</defs>
		<rect width="9" height="3" fill="white" filter="url(#empty-named-result)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 6 && x < 8 {
				if got.B < 240 || got.R > 8 || got.G > 8 || got.A < 240 {
					t.Errorf("blue named input pixel (%d,%d) = %#v, want opaque blue", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("pixel outside non-empty named input (%d,%d) = %#v, want transparent; empty result must not fall back to CURRENT", x, y, got)
			}
		}
	}
}

// Consolidated from filter_failure_retry_cleanup_test.go
func TestSVGFilterFailureReleasesSurfacesAndReferenceStackForRetry(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feFlood", attrs: map[string]string{"flood-color": "red", "result": "first"}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	budget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels - 4,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"f": filter}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("first applySVGFilter() error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != maxTemporarySurfacePixels-4 {
		t.Fatalf("temporary pixel budget after failed filter = %d, want restored baseline %d", got, maxTemporarySurfacePixels-4)
	}
	if budget.filterStack["f"] {
		t.Fatal("filter reference remained on recursion stack after failed render")
	}

	// Retry the same reference with a single primitive. This must not be
	// rejected as recursive, and the released surface reservation must be
	// available again.
	filter.children = filter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("retry applySVGFilter() after allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != maxTemporarySurfacePixels-4 {
		t.Fatalf("temporary pixel budget after successful retry = %d, want restored baseline %d", got, maxTemporarySurfacePixels-4)
	}
	if budget.filterStack["f"] {
		t.Fatal("filter reference remained on recursion stack after successful render")
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("retry output pixel = %#v, want opaque red", got)
	}
}

// Nested filter retry cleanup regression coverage.
func TestSVGFilterNestedFailureReleasesAllSurfacesAndStacksForRetry(t *testing.T) {
	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feFlood", attrs: map[string]string{"flood-color": "red", "result": "first"}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feImage", attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
			}},
		},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}
	budget := &temporarySurfaceBudget{
		usedPixels: maxTemporarySurfacePixels - 8,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested applySVGFilter() error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-8); got != want {
		t.Fatalf("temporary pixel budget after nested failure = %d, want baseline %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after nested failure = %v, want empty", budget.filterStack)
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after nested failure = %v, want empty", useStack)
	}

	// Make the nested filter fit the remaining budget and retry the same
	// outer reference. Both nested and outer reference stacks must be clean.
	innerFilter.children = innerFilter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested retry after allocation failure = %v", err)
	}
	if got, want := budget.usedPixels, int64(maxTemporarySurfacePixels-8); got != want {
		t.Fatalf("temporary pixel budget after nested retry = %d, want baseline %d", got, want)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after nested retry = %v, want empty", budget.filterStack)
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after nested retry = %v, want empty", useStack)
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("nested retry output pixel = %#v, want opaque red", got)
	}
}

// Consolidated from filter_feimage_render_test.go
// --- Consolidated from filter_feimage_context_paint_render_test.go ---
// A feImage fragment rendered from inside a use instance must retain the
// instance's context paint. The referenced fragment's context-fill is not
// resolved against its original defs ancestry.
func TestFeImageFragmentPreservesNestedUseContextFill(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<rect id="context-source" x="0" y="0" width="4" height="4" fill="context-fill"/>
			<filter id="fragment-filter" x="0" y="0" width="8" height="6" filterUnits="userSpaceOnUse">
				<feImage href="#context-source" x="0" y="0" width="4" height="4" preserveAspectRatio="none"/>
			</filter>
			<g id="filtered-instance">
				<rect x="0" y="0" width="8" height="6" fill="none" filter="url(#fragment-filter)"/>
			</g>
		</defs>
		<use href="#filtered-instance" x="2" y="1" fill="red"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range []image.Point{image.Pt(3, 2), image.Pt(5, 3)} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("feImage context-fill pixel at %v = %#v, want opaque red", point, got)
		}
	}
}

// context-stroke must cross both the filter/feImage fragment boundary and a
// nested use instance, just as context-fill does.
func TestFeImageFragmentPreservesNestedUseContextStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<rect id="context-source" x="1" y="1" width="3" height="3" fill="none"
				stroke="context-stroke" stroke-width="2"/>
			<filter id="fragment-filter" x="0" y="0" width="8" height="6" filterUnits="userSpaceOnUse">
				<feImage href="#context-source" x="0" y="0" width="6" height="5" preserveAspectRatio="none"/>
			</filter>
			<g id="filtered-instance">
				<rect x="0" y="0" width="8" height="6" fill="none" filter="url(#fragment-filter)"/>
			</g>
		</defs>
		<use href="#filtered-instance" x="2" y="1" stroke="blue"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range []image.Point{image.Pt(3, 3), image.Pt(5, 3)} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.B < 200 || got.R > 40 || got.G > 40 || got.A < 240 {
			t.Errorf("feImage context-stroke pixel at %v = %#v, want opaque blue", point, got)
		}
	}
}

// --- Consolidated from filter_feimage_object_bbox_nonuniform_scale_render_test.go ---
// Non-uniform scaling must transform the object box and its expanded
// feImage primitive region independently on each axis.
func TestRenderFeImageObjectBoundingBoxOutOfRangeOnNonUniformlyScaledTarget(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1">
		<rect width="1" height="1" fill="red"/>
		<rect x="1" width="1" height="1" fill="blue"/>
	</svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs><filter id="f" x="0" y="0" width="12" height="4"
			filterUnits="userSpaceOnUse" primitiveUnits="objectBoundingBox">
			<feImage href="` + uri + `" x="-25%" y="-50%" width="150%" height="200%" preserveAspectRatio="none"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="2" transform="matrix(2 0 0 0.5 0 0)" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render() non-uniformly scaled out-of-range feImage: %v", err)
	}
	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
		}
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	// Before the target transform the primitive box is [1,7]x[0,5].
	// Scaling by (2, 0.5) maps it to [2,14]x[0,2.5], clipped by
	// the filter region to the output viewport [0,12]x[0,4].
	assert(3, 1, red)
	assert(6, 1, red)
	assert(9, 1, blue)
	assert(11, 1, blue)
	assert(1, 1, color.NRGBA{})
	assert(6, 3, color.NRGBA{})
	assert(11, 3, color.NRGBA{})
}

// --- Consolidated from filter_feimage_object_bbox_out_of_range_test.go ---
// Object-bounding-box coordinates are fractions, not clamped unit-interval
// values. Negative offsets and extents greater than 100% remain meaningful;
// the resulting primitive region is clipped only by the filter region.
func TestRenderFeImageObjectBoundingBoxPercentagesOutsideUnitInterval(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1">
		<rect x="0" y="0" width="1" height="1" fill="red"/>
		<rect x="1" y="0" width="1" height="1" fill="blue"/>
	</svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs><filter id="f" x="0" y="0" width="10" height="6"
			filterUnits="userSpaceOnUse" primitiveUnits="objectBoundingBox">
			<feImage href="` + uri + `" x="-25%" y="-50%" width="150%" height="200%" preserveAspectRatio="none"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 10, Height: 6})
	if err != nil {
		t.Fatalf("Render() with out-of-range objectBoundingBox feImage percentages: %v", err)
	}

	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
		}
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	// Target bbox [2,6]x[1,3] maps the primitive to [1,7]x[0,5].
	// The two source halves therefore occupy [1,4) and [4,7).
	assert(1, 0, red)
	assert(3, 2, red)
	assert(4, 2, blue)
	assert(6, 4, blue)
	assert(0, 2, color.NRGBA{})
	assert(7, 2, color.NRGBA{})
	assert(3, 5, color.NRGBA{})
}

// --- Consolidated from filter_feimage_object_bbox_rotated_render_test.go ---
// Exercise the public renderer with an out-of-range objectBoundingBox
// feImage region on a rotated target. This complements the geometry-only
// affine tests by checking the final source pixels and transparent bounds.
func TestRenderFeImageObjectBoundingBoxOutOfRangeOnRotatedTarget(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1">
		<rect width="1" height="1" fill="red"/>
		<rect x="1" width="1" height="1" fill="blue"/>
	</svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10">
		<defs><filter id="f" x="0" y="0" width="12" height="10"
			filterUnits="userSpaceOnUse" primitiveUnits="objectBoundingBox">
			<feImage href="` + uri + `" x="-25%" y="-50%" width="150%" height="200%" preserveAspectRatio="none"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="2" transform="matrix(0 1 -1 0 10 0)" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render() rotated out-of-range feImage: %v", err)
	}
	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
		}
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	// Rotated target bounds are [7,9]x[2,6]. The expanded primitive
	// region is [6.5,9.5]x[0,8], with the source split at x=8.
	assert(7, 1, red)
	assert(7, 7, red)
	assert(8, 4, blue)
	assert(9, 7, blue)
	assert(5, 4, color.NRGBA{})
	assert(10, 4, color.NRGBA{})
	assert(8, 8, color.NRGBA{})
}

// --- Consolidated from filter_feimage_object_bbox_skew_render_test.go ---
// A skewed target must carry the out-of-range objectBoundingBox primitive
// region through the same affine transform as the target's object box.
func TestRenderFeImageObjectBoundingBoxOutOfRangeOnSkewedTarget(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1">
		<rect width="1" height="1" fill="red"/>
		<rect x="1" width="1" height="1" fill="blue"/>
	</svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs><filter id="f" x="0" y="0" width="12" height="8"
			filterUnits="userSpaceOnUse" primitiveUnits="objectBoundingBox">
			<feImage href="` + uri + `" x="-25%" y="-50%" width="150%" height="200%" preserveAspectRatio="none"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="2" transform="matrix(1 0 0.5 1 0 0)" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render() skewed out-of-range feImage: %v", err)
	}
	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
		}
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	// In user space the expanded primitive box is [1,7]x[0,5].
	// The skew maps (x,y) to (x+0.5*y,y); sample well inside each
	// transformed source half and outside the transformed region.
	assert(2, 1, red)
	assert(4, 1, red)
	assert(6, 1, blue)
	assert(7, 2, blue)
	assert(3, 3, red)
	assert(7, 3, blue)
	assert(0, 2, color.NRGBA{})
	assert(10, 2, color.NRGBA{})
	assert(5, 6, color.NRGBA{})
}

// Consolidated feImage embedded SVG, nested SVG, and fragment reference coverage.
func TestDecodeFilterImageDataURIRendersEmbeddedSVGAndReleasesBudget(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1"><rect width="2" height="1" fill="#00cc00"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeFilterImageDataURI(uri, budget)
	if err != nil {
		t.Fatalf("decodeFilterImageDataURI() error = %v", err)
	}
	if img == nil || release == nil {
		t.Fatalf("decoded image=%T release=%v, want image and release callback", img, release != nil)
	}
	if max(img.Bounds().Dx(), img.Bounds().Dy()) > 2 {
		t.Fatalf("1x1 feImage decode raster bounds = %v, want 2x oversampling only", img.Bounds())
	}
	got := color.NRGBAModel.Convert(img.At(img.Bounds().Dx()/2, img.Bounds().Dy()/2)).(color.NRGBA)
	if got.G < 190 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("embedded SVG pixel = %#v, want opaque green", got)
	}
	if budget.usedEmbeddedSVGBytes != 0 || budget.embeddedSVGDepth != 0 {
		t.Fatalf("source accounting after decode: bytes=%d depth=%d", budget.usedEmbeddedSVGBytes, budget.embeddedSVGDepth)
	}
	if budget.usedPixels == 0 {
		t.Fatal("embedded SVG raster did not reserve temporary pixels")
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestDecodeFilterImageDataURIReleasesEmbeddedSVGRasterBudgetAfterRenderFailure(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1"><foreignObject x="0" y="0" width="2" height="1"><div xmlns="http://www.w3.org/1999/xhtml">unsupported</div></foreignObject></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	budget := &temporarySurfaceBudget{}

	img, release, err := decodeFilterImageDataURI(uri, budget)
	if err == nil || !strings.Contains(err.Error(), "foreignObject") {
		if release != nil {
			release()
		}
		t.Fatalf("decodeFilterImageDataURI() = (%T, %v, %v), want foreignObject render failure", img, release != nil, err)
	}
	if img != nil || release != nil {
		t.Fatalf("failed embedded SVG decode returned image=%T release=%v", img, release != nil)
	}
	if budget.usedPixels != 0 {
		t.Errorf("temporary pixels after embedded SVG render failure = %d, want 0", budget.usedPixels)
	}
	if budget.usedEmbeddedSVGBytes != 0 {
		t.Errorf("embedded SVG bytes after render failure = %d, want 0", budget.usedEmbeddedSVGBytes)
	}
	if budget.embeddedSVGDepth != 0 {
		t.Errorf("embedded SVG depth after render failure = %d, want 0", budget.embeddedSVGDepth)
	}
}

func TestValidateFilterImageDataURIAcceptsEmbeddedSVGDocument(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1" fill="red"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	if err := validateFilterImageDataURI(uri); err != nil {
		t.Fatalf("validateFilterImageDataURI() rejected embedded SVG: %v", err)
	}
}

func TestValidateFilterImageDataURIAcceptsCaseInsensitiveSVGHeader(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"><rect width="1" height="1" fill="red"/></svg>`
	payload := base64.StdEncoding.EncodeToString([]byte(markup))
	for _, uri := range []string{
		"data:image/svg+xml;base64," + payload,
		"DATA:IMAGE/SVG+XML;BASE64," + payload,
		"DaTa:ImAgE/SvG+XmL;CHARSET=UTF-8;BaSe64," + payload,
	} {
		t.Run(uri[:min(len(uri), 32)], func(t *testing.T) {
			if err := validateFilterImageDataURI(uri); err != nil {
				t.Fatalf("validateFilterImageDataURI(%q): %v", uri[:min(len(uri), 48)], err)
			}
		})
	}
}

func TestValidateFilterImageDataURIRejectsNestedImageInEmbeddedSVG(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg"><image href="data:image/png;base64,AA==" width="1" height="1"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	err := validateFilterImageDataURI(uri)
	if err == nil || !strings.Contains(err.Error(), "nested image references are disabled") {
		t.Fatalf("validateFilterImageDataURI() error = %v, want nested image rejection", err)
	}
}

func TestRenderFeImageWithEmbeddedSVGDataURI(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1"><rect width="2" height="1" fill="#0066ff"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs><filter id="f" x="0" y="0" width="4" height="4" filterUnits="userSpaceOnUse">
			<feImage href="` + uri + `" x="0" y="0" width="4" height="4" preserveAspectRatio="none"/>
		</filter></defs>
		<rect width="4" height="4" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render() with embedded SVG feImage: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 240 || got.R > 20 || got.G > 120 || got.A < 240 {
		t.Fatalf("rendered feImage pixel = %#v, want opaque blue", got)
	}
}

func TestDecodeFilterImageDataURIUsesPrimitiveRegionForSVGWithoutIntrinsicRatio(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg"><rect width="100%" height="100%" fill="purple"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeFilterImageDataURIForRegion(uri, budget, 8, 4)
	if err != nil {
		t.Fatalf("decodeFilterImageDataURIForRegion() error = %v", err)
	}
	defer release()
	bounds := img.Bounds()
	if bounds.Dx() != 1024 || bounds.Dy() != 512 {
		t.Fatalf("embedded SVG raster bounds = %v, want 1024x512 from 8x4 primitive region", bounds)
	}
}

func TestDecodeFilterImageDataURIKeepsIntrinsicSVGAspectRatio(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 3 2"><rect width="100%" height="100%" fill="orange"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	img, release, err := decodeFilterImageDataURIForRegion(uri, &temporarySurfaceBudget{}, 8, 4)
	if err != nil {
		t.Fatalf("decodeFilterImageDataURIForRegion() error = %v", err)
	}
	defer release()
	if got := img.Bounds(); got.Empty() || math.Abs(float64(got.Dx())/float64(got.Dy())-1.5) > 0.02 {
		t.Fatalf("intrinsic SVG raster bounds = %v, want a non-empty raster with approximately 3:2 aspect ratio", got)
	}
}

func TestRenderFeImageWithoutIntrinsicRatioUsesPrimitiveRegion(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg"><rect width="100%" height="100%" fill="#0066ff"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs><filter id="f" x="0" y="0" width="8" height="4" filterUnits="userSpaceOnUse">
			<feImage href="` + uri + `" x="0" y="0" width="8" height="4" preserveAspectRatio="none"/>
		</filter></defs>
		<rect width="8" height="4" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() with intrinsic-ratio-free feImage SVG: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
	if got.B < 240 || got.R > 20 || got.G > 120 || got.A < 240 {
		t.Fatalf("rendered feImage pixel = %#v, want opaque blue", got)
	}
}

func TestDrawFilterRasterPreserveAspectRatioModesOriginZero(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 2, 1))
	source.Set(0, 0, color.NRGBA{R: 255, A: 255})
	source.Set(1, 0, color.NRGBA{G: 255, A: 255})

	tests := []struct {
		name       string
		preserve   string
		check      func(*testing.T, *image.RGBA)
	}{
		{
			name: "default meet centers and leaves transparent letterbox",
			preserve: "",
			check: func(t *testing.T, got *image.RGBA) {
				assertPixel := func(x, y int, want color.NRGBA) {
					t.Helper()
					pixel := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
					if pixel != want { t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, pixel, want) }
				}
				assertPixel(0, 0, color.NRGBA{})
				assertPixel(0, 1, color.NRGBA{R: 255, A: 255})
				assertPixel(3, 1, color.NRGBA{G: 255, A: 255})
				assertPixel(0, 3, color.NRGBA{})
			},
		},
		{
			name: "slice fills and crops horizontally",
			preserve: "xMidYMid slice",
			check: func(t *testing.T, got *image.RGBA) {
				left := color.NRGBAModel.Convert(got.At(0, 1)).(color.NRGBA)
				right := color.NRGBAModel.Convert(got.At(3, 1)).(color.NRGBA)
				if left.R != 255 || left.A != 255 || right.G != 255 || right.A != 255 {
					t.Fatalf("slice edge pixels = %#v and %#v, want red and green", left, right)
				}
			},
		},
		{
			name: "none stretches independently",
			preserve: "none",
			check: func(t *testing.T, got *image.RGBA) {
				for y := 0; y < 4; y++ {
					left := color.NRGBAModel.Convert(got.At(0, y)).(color.NRGBA)
					right := color.NRGBAModel.Convert(got.At(3, y)).(color.NRGBA)
					if left.R != 255 || right.G != 255 || left.A != 255 || right.A != 255 {
						t.Fatalf("none mode row %d edge pixels = %#v and %#v", y, left, right)
					}
				}
			},
		},
		{
			name: "xMinYMin meet anchors content at region origin",
			preserve: "xMinYMin meet",
			check: func(t *testing.T, got *image.RGBA) {
				top := color.NRGBAModel.Convert(got.At(0, 0)).(color.NRGBA)
				bottom := color.NRGBAModel.Convert(got.At(0, 3)).(color.NRGBA)
				if top.R != 255 || top.A != 255 || bottom.A != 0 {
					t.Fatalf("aligned meet pixels = %#v and %#v, want content at top and transparent bottom", top, bottom)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
			if err := drawFilterRaster(dst, source, dst.Bounds(), tt.preserve); err != nil {
				t.Fatalf("drawFilterRaster() error = %v", err)
			}
			tt.check(t, dst)
		})
	}
}

func TestDrawFilterRasterRejectsInvalidPreserveAspectRatio(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	for _, value := range []string{"", "xMidYMid unknown", "xBogusYMid meet", "none meet extra", "defer"} {
		if value == "" { continue } // Empty means the SVG default.
		t.Run(value, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			if err := drawFilterRaster(dst, source, dst.Bounds(), value); err == nil {
				t.Fatalf("drawFilterRaster(..., %q) unexpectedly succeeded", value)
			}
		})
	}
}

func TestDrawFilterRasterOffsetsAndClipsPrimitiveSubregion(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 6, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 6; x++ {
			dst.Set(x, y, color.NRGBA{G: 180, A: 255})
		}
	}
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.Set(0, 0, color.NRGBA{R: 255, A: 255})
	src.Set(1, 0, color.NRGBA{B: 255, A: 255})

	// The requested subregion extends past the right and bottom of dst.
	// Rendering must be clipped to dst and must not clear pixels outside it.
	region := image.Rect(2, 1, 8, 7)
	if err := drawFilterRaster(dst, src, region, "none"); err != nil {
		t.Fatalf("drawFilterRaster() error = %v", err)
	}
	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(dst.At(x, y)).(color.NRGBA)
		if got != want { t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, got, want) }
	}
	assert(0, 0, color.NRGBA{G: 180, A: 255})
	assert(1, 2, color.NRGBA{G: 180, A: 255})
	assert(2, 1, color.NRGBA{R: 255, A: 255})
	assert(4, 1, color.NRGBA{B: 255, A: 255})
	assert(5, 4, color.NRGBA{B: 255, A: 255})
}

func TestDrawFilterRasterClearsOnlyOffsetPrimitiveSubregion(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 7, 6))
	for y := 0; y < 6; y++ {
		for x := 0; x < 7; x++ {
			dst.Set(x, y, color.NRGBA{R: 220, G: 30, A: 255})
		}
	}
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.Set(0, 0, color.NRGBA{B: 255, A: 255})
	src.Set(1, 0, color.NRGBA{B: 255, A: 255})
	region := image.Rect(3, 2, 5, 4)
	if err := drawFilterRaster(dst, src, region, "xMidYMid meet"); err != nil {
		t.Fatalf("drawFilterRaster() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(dst.At(3, 2)).(color.NRGBA)
	if inside.B != 255 || inside.A != 255 {
		t.Fatalf("inside pixel = %#v, want opaque blue", inside)
	}
	for _, point := range []image.Point{{0, 0}, {2, 2}, {5, 2}, {3, 4}, {6, 5}} {
		got := color.NRGBAModel.Convert(dst.At(point.X, point.Y)).(color.NRGBA)
		if got != (color.NRGBA{R: 220, G: 30, A: 255}) {
			t.Fatalf("outside pixel %v = %#v, want original destination color", point, got)
		}
	}
}

func TestDrawFilterRasterEmptyAndZeroAreaRegionsAreNoOps(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Set(0, 0, color.NRGBA{B: 255, A: 255})
	for _, region := range []image.Rectangle{
		image.Rect(2, 2, 2, 4),
		image.Rect(8, 8, 10, 10),
	} {
		dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
		dst.Set(1, 1, color.NRGBA{R: 200, A: 255})
		if err := drawFilterRaster(dst, src, region, "xMidYMid meet"); err != nil {
			t.Fatalf("drawFilterRaster(%v) error = %v", region, err)
		}
		got := color.NRGBAModel.Convert(dst.At(1, 1)).(color.NRGBA)
		if got != (color.NRGBA{R: 200, A: 255}) {
			t.Fatalf("destination changed for empty region %v: %#v", region, got)
		}
	}
}

func TestRenderFeImagePrimitiveRegionUsesObjectBoundingBoxPercentages(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1">
		<rect x="0" y="0" width="1" height="1" fill="red"/>
		<rect x="1" y="0" width="1" height="1" fill="blue"/>
	</svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs><filter id="f" x="0" y="0" width="10" height="6"
			filterUnits="userSpaceOnUse" primitiveUnits="objectBoundingBox">
			<feImage href="` + uri + `" x="25%" y="0%" width="50%" height="100%" preserveAspectRatio="none"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 10, Height: 6})
	if err != nil {
		t.Fatalf("Render() with objectBoundingBox feImage subregion: %v", err)
	}
	assert := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Fatalf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
		}
	}
	assert(3, 1, color.NRGBA{R: 255, A: 255})
	assert(4, 1, color.NRGBA{B: 255, A: 255})
	assert(3, 2, color.NRGBA{R: 255, A: 255})
	assert(4, 2, color.NRGBA{B: 255, A: 255})
	assert(2, 1, color.NRGBA{})
	assert(5, 1, color.NRGBA{})
	assert(3, 0, color.NRGBA{})
	assert(3, 3, color.NRGBA{})
}

// --- Consolidated from filter_feimage_nested_svg_omitted_dimensions_render_test.go ---
// When a referenced nested SVG omits width and height, its viewport defaults
// to the containing viewport rather than collapsing to an empty surface.
func TestFeImageReferencedNestedSVGOmittedDimensionsUseContainingViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" viewBox="0 0 12 10" preserveAspectRatio="none">
				<rect x="0" y="0" width="12" height="10" fill="teal"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="0" y="0" width="12" height="10" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	teal := color.NRGBA{G: 128, B: 128, A: 255}
	for _, point := range [][2]int{{0, 0}, {6, 5}, {11, 9}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != teal {
			t.Errorf("omitted-dimension nested SVG pixel at %v = %#v, want %#v", point, got, teal)
		}
	}
}

// --- Consolidated from filter_feimage_nested_svg_overflow_render_test.go ---
// The referenced SVG fragment's viewport overflow policy must be preserved
// when feImage renders the fragment into its primitive surface.
func TestFeImageReferencedNestedSVGClipsOverflowByDefault(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="4" height="4">
				<rect x="-2" y="-2" width="8" height="8" fill="red"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="6" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	red := color.NRGBA{R: 255, A: 255}
	for _, point := range [][2]int{{3, 3}, {8, 6}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != red {
			t.Errorf("inside nested SVG viewport at %v = %#v, want %#v", point, got, red)
		}
	}
	for _, point := range [][2]int{{1, 4}, {10, 4}, {5, 1}, {5, 8}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got.A != 0 {
			t.Errorf("outside nested SVG viewport at %v = %#v, want transparent", point, got)
		}
	}
}

// overflow=visible on the referenced nested SVG must allow its child to paint
// beyond the nested viewport, while remaining inside the feImage surface.
func TestFeImageReferencedNestedSVGOverflowVisible(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="4" height="4" overflow="visible">
				<rect x="-2" y="-2" width="8" height="8" fill="blue"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="6" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	blue := color.NRGBA{B: 255, A: 255}
	if got := color.NRGBAModel.Convert(img.At(5, 4)).(color.NRGBA); got != blue {
		t.Errorf("overflow-visible content inside feImage region = %#v, want %#v", got, blue)
	}
	for _, point := range [][2]int{{1, 4}, {10, 4}, {5, 1}, {5, 8}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got.A != 0 {
			t.Errorf("overflow-visible content escaped feImage primitive region at %v: %#v", point, got)
		}
	}
}


 
// L2130: fractional feImage primitive bounds must clip referenced SVG overflow
// to the outward-rounded raster subregion, not to the nested SVG viewport.
func TestFeImageReferencedNestedSVGOverflowVisibleRespectsFractionalPrimitiveRegion(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="12" height="10" overflow="visible">
				<rect x="-4" y="-4" width="20" height="20" fill="#0000ff"/>
			</svg>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="10">
				<feImage href="#fragment" x="2.25" y="2.25" width="4.5" height="3.5" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="12" height="10" fill="none" filter="url(#f)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	blue := color.NRGBA{B: 255, A: 255}
	for _, point := range [][2]int{{2, 2}, {6, 2}, {2, 5}, {6, 5}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != blue {
			t.Errorf("inside fractional feImage primitive region at %v = %#v, want %#v", point, got, blue)
		}
	}
	for _, point := range [][2]int{{1, 2}, {7, 2}, {2, 1}, {2, 6}, {7, 5}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got.A != 0 {
			t.Errorf("overflow-visible content escaped fractional feImage primitive region at %v: %#v", point, got)
		}
	}
}

// --- Consolidated from filter_feimage_nested_svg_percentage_viewport_render_test.go ---
// Percentage dimensions on a referenced nested SVG resolve against the
// containing SVG viewport, independently of the feImage primitive's size.
func TestFeImageReferencedNestedSVGPercentageViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="50%" height="50%"
				viewBox="0 0 6 5" preserveAspectRatio="none">
				<rect x="0" y="0" width="6" height="5" fill="orange"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="6" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	orange := color.NRGBA{R: 255, G: 165, A: 255}
	// The nested SVG's 50% dimensions resolve to 6x5 user units. Its
	// viewBox therefore maps the full child rectangle without letterboxing.
	for _, point := range [][2]int{{3, 3}, {6, 5}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != orange {
			t.Errorf("percentage nested viewport pixel at %v = %#v, want %#v", point, got, orange)
		}
	}
}

// --- Consolidated from filter_feimage_nested_svg_transform_render_test.go ---
// The referenced nested SVG's transform must compose with the feImage
// placement transform rather than being discarded at the fragment boundary.
func TestFeImageReferencedNestedSVGTransformComposesWithPlacement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="4" height="4"
				transform="translate(1 0)">
				<rect x="0" y="0" width="4" height="4" fill="purple"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="6" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	purple := color.NRGBA{R: 128, B: 128, A: 255}
	for _, point := range [][2]int{{4, 4}, {5, 4}, {9, 7}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != purple {
			t.Errorf("transformed nested SVG pixel at %v = %#v, want %#v", point, got, purple)
		}
	}
	// Without the nested translate(1 0), this left-edge pixel would be
	// painted. Its transparency makes the transform observable.
	if got := color.NRGBAModel.Convert(img.At(3, 4)).(color.NRGBA); got.A != 0 {
		t.Fatalf("pixel before translated fragment = %#v, want transparent", got)
	}
}

// --- Consolidated from filter_feimage_nested_svg_viewport_render_test.go ---
// A referenced nested svg keeps its own viewBox and preserveAspectRatio
// mapping when feImage places it into the primitive's viewport.
func TestFeImageReferencedNestedSVGViewBoxMeet(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<svg id="fragment" x="0" y="0" width="8" height="8"
				viewBox="0 0 16 8" preserveAspectRatio="xMidYMid meet">
				<rect x="0" y="0" width="16" height="8" fill="lime"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="12" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="8"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="12" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if inside.G < 200 || inside.R > 40 || inside.B > 40 || inside.A < 240 {
		t.Fatalf("nested SVG viewBox content pixel = %#v, want opaque lime", inside)
	}
	// A 2:1 viewBox fitted with meet into an 8x8 viewport leaves
	// two transparent rows above and below the 8x4 painted content.
	for _, point := range []image.Point{image.Pt(5, 2), image.Pt(5, 9)} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested SVG letterbox pixel at %v = %#v, want transparent", point, got)
		}
	}
}

// --- Consolidated from filter_feimage_fragment_uri_test.go ---
func TestSVGSameDocumentFragmentIDPercentDecodesUTF8(t *testing.T) {
	got := svgNodeLocalFragmentReference(&svgNode{}, "#caf%C3%A9")
	if got == "" {
		t.Fatal("expected percent-encoded fragment to be accepted")
	}
	if got != "café" {
		t.Fatalf("decoded fragment = %q, want %q", got, "café")
	}
}

func TestSVGSameDocumentFragmentIDPreservesPlus(t *testing.T) {
	got := svgNodeLocalFragmentReference(&svgNode{}, "#icon+name")
	if got == "" {
		t.Fatal("expected literal plus in fragment to be accepted")
	}
	if got != "icon+name" {
		t.Fatalf("decoded fragment = %q, want literal plus", got)
	}
}

func TestSVGSameDocumentFragmentIDRejectsInvalidReferences(t *testing.T) {
	for _, href := range []string{"", "#", "image.svg#icon", "#bad%2", "#bad%GG", "#bad%C3%28"} {
		t.Run(href, func(t *testing.T) {
			if got := svgNodeLocalFragmentReference(&svgNode{}, href); got != "" {
				t.Fatalf("accepted invalid fragment %q as %q", href, got)
			}
		})
	}
}

func TestValidateFilterImageReferenceCyclesPercentDecodesFragment(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{{
		name: "feImage", attrs: map[string]string{"href": "#caf%C3%A9"},
	}}}
	target := &svgNode{name: "g", children: []*svgNode{{
		name: "feImage", attrs: map[string]string{"href": "#caf%C3%A9"},
	}}}
	ids := map[string]*svgNode{"café": target}
	if err := validateFilterImageReferenceCycles(filter, ids); err == nil {
		t.Fatal("expected percent-decoded self-reference to be detected as cyclic")
	}
}

func TestSVGDataURISchemeIsCaseInsensitive(t *testing.T) {
	for _, href := range []string{"data:image/png;base64,AA==", "DATA:image/png;base64,AA==", "Data:image/png;base64,AA=="} {
		if !isSVGDataURI(href) {
			t.Errorf("did not recognize data URI scheme in %q", href)
		}
	}
	if isSVGDataURI("datax:image/png;base64,AA==") {
		t.Fatal("recognized non-data URI scheme")
	}
}

// --- Consolidated from filter_feimage_reference_cleanup_test.go ---
func TestRenderFeImageFragmentReleasesSurfaceAndStackOnError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := image.Rect(0, 0, 3, 2)
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate feImage surface: %v", err)
	}
	stack := make(map[string]bool)
	wantErr := errors.New("injected nested feImage render failure")
	gotErr := renderFeImageFragment(surface, bounds, stack, "feImage:nested", release, func() error {
		return wantErr
	})
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("render error = %v, want injected error", gotErr)
	}
	if len(stack) != 0 {
		t.Fatalf("reference stack after failed nested render = %v, want empty", stack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after failed nested render = %d, want 0", budget.usedPixels)
	}
}

func TestRenderFeImageFragmentReleasesSurfaceAndStackOnPanic(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := image.Rect(0, 0, 3, 2)
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate feImage surface: %v", err)
	}
	stack := make(map[string]bool)
	func() {
		defer func() {
			if got := recover(); got != "injected nested feImage panic" {
				t.Fatalf("panic = %v, want injected nested feImage panic", got)
			}
		}()
		_ = renderFeImageFragment(surface, bounds, stack, "feImage:panic", release, func() error {
			panic("injected nested feImage panic")
		})
	}()
	if len(stack) != 0 {
		t.Fatalf("reference stack after panicking nested render = %v, want empty", stack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after panicking nested render = %d, want 0", budget.usedPixels)
	}
}

// The render-wide reference counter must unwind together with the local
// feImage key for every exit path, including panic recovery by an outer caller.
func TestRenderFeImageFragmentBalancesRenderWideReferenceScope(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode string
	}{
		{name: "success", mode: "success"},
		{name: "error", mode: "error"},
		{name: "panic", mode: "panic"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{activeReferenceScopes: 3}
			bounds := image.Rect(0, 0, 2, 2)
			surface, release, err := budget.allocate(bounds)
			if err != nil {
				t.Fatalf("allocate feImage surface: %v", err)
			}
			stack := make(map[string]bool)
			wantErr := errors.New("injected feImage nested render failure")
			render := func() error {
				switch tc.mode {
				case "error":
					return wantErr
				case "panic":
					panic("injected feImage nested render panic")
				default:
					return nil
				}
			}
			invoke := func() error {
				return renderFeImageFragment(surface, bounds, stack, "feImage:counter", release, render, budget)
			}
			if tc.mode == "panic" {
				func() {
					defer func() {
						if got := recover(); got != "injected feImage nested render panic" {
							t.Fatalf("panic = %v, want injected feImage nested render panic", got)
						}
					}()
					_ = invoke()
				}()
			} else {
				gotErr := invoke()
				if tc.mode == "error" && !errors.Is(gotErr, wantErr) {
					t.Fatalf("render error = %v, want %v", gotErr, wantErr)
				}
				if tc.mode == "success" && gotErr != nil {
					t.Fatalf("successful nested render returned error: %v", gotErr)
				}
			}
			if budget.activeReferenceScopes != 3 {
				t.Fatalf("active reference scopes after %s = %d, want preserved caller count 3", tc.mode, budget.activeReferenceScopes)
			}
			if stack["feImage:counter"] {
				t.Fatal("local feImage reference key remained active after nested render")
			}
			if tc.mode == "success" {
				if budget.usedPixels != 4 {
					t.Fatalf("successful feImage surface reservation = %d, want 4 until pipeline release", budget.usedPixels)
				}
				release()
			}
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixels after %s = %d, want 0", tc.mode, budget.usedPixels)
			}
		})
	}
}

func TestRenderFeImageFragmentKeepsSuccessfulSurfaceForFilterPipeline(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := image.Rect(0, 0, 3, 2)
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate feImage surface: %v", err)
	}
	stack := make(map[string]bool)
	if err := renderFeImageFragment(surface, bounds, stack, "feImage:success", release, func() error {
		return nil
	}); err != nil {
		t.Fatalf("successful nested render: %v", err)
	}
	if len(stack) != 0 {
		t.Fatalf("reference stack after successful nested render = %v, want empty", stack)
	}
	if budget.usedPixels != 6 {
		t.Fatalf("temporary pixels after successful nested render = %d, want 6 until pipeline release", budget.usedPixels)
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after pipeline release = %d, want 0", budget.usedPixels)
	}
}

// A same-document feImage is an isolated image read: nested rendering may
// publish into its temporary backdrop frame, but must not mutate the caller's
// active BackgroundImage/BackgroundAlpha snapshot. The temporary snapshot
// must unwind on success, error, and panic.
func TestRenderFeImageFragmentIsolatesCallerBackgroundPublication(t *testing.T) {
	for _, mode := range []string{"success", "error", "panic"} {
		t.Run(mode, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			bounds := image.Rect(0, 0, 2, 2)
			backdrop, releaseBackdrop, err := budget.allocate(bounds)
			if err != nil {
				t.Fatalf("allocate caller backdrop: %v", err)
			}
			backdrop.SetRGBA(0, 0, color.RGBA{R: 128, A: 128})
			owner := &backgroundContext{
				mode: enableBackgroundNew, available: true,
				surface: backdrop, release: releaseBackdrop,
			}
			budget.background = owner
			before := append([]byte(nil), backdrop.Pix...)
			generation := owner.generation

			out, releaseOut, err := budget.allocate(bounds)
			if err != nil {
				releaseBackdrop()
				t.Fatalf("allocate feImage output: %v", err)
			}
			stack := make(map[string]bool)
			wantErr := errors.New("injected nested fragment failure")
			render := func() error {
				if budget.background == owner {
					t.Fatal("nested feImage rendered directly into caller background frame")
				}
				layer := image.NewRGBA(bounds)
				layer.SetRGBA(0, 0, color.RGBA{B: 255, A: 255})
				budget.accumulateBackgroundSurface(layer, 1)
				if budget.background.surface.RGBAAt(0, 0) == owner.surface.RGBAAt(0, 0) {
					t.Fatal("nested fragment did not publish into its isolated snapshot")
				}
				switch mode {
				case "error":
					return wantErr
				case "panic":
					panic("injected nested fragment panic")
				default:
					return nil
				}
			}
			invoke := func() error {
				return renderFeImageFragment(out, bounds, stack, "feImage:isolation", releaseOut, render, budget)
			}
			if mode == "panic" {
				func() {
					defer func() {
						if got := recover(); got != "injected nested fragment panic" {
							t.Fatalf("panic = %v, want injected nested fragment panic", got)
						}
					}()
					_ = invoke()
				}()
			} else {
				gotErr := invoke()
				if mode == "error" && !errors.Is(gotErr, wantErr) {
					t.Fatalf("render error = %v, want %v", gotErr, wantErr)
				}
				if mode == "success" && gotErr != nil {
					t.Fatalf("successful nested render returned error: %v", gotErr)
				}
			}
			if budget.background != owner {
				t.Fatal("nested feImage did not restore caller background frame")
			}
			if !bytes.Equal(backdrop.Pix, before) || owner.generation != generation {
				t.Fatal("nested feImage mutated caller backdrop pixels or generation")
			}
			if stack["feImage:isolation"] {
				t.Fatal("nested feImage left its reference key active")
			}
			wantPixels := int64(4)
			if mode == "success" {
				wantPixels += 4 // successful feImage output remains owned by caller
			}
			if budget.usedPixels != wantPixels {
				t.Fatalf("temporary pixels after %s = %d, want %d", mode, budget.usedPixels, wantPixels)
			}
			if mode == "success" {
				releaseOut()
			}
			releaseBackdrop()
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixels after caller cleanup = %d, want 0", budget.usedPixels)
			}
		})
	}
}

// An unavailable new Background scope still owns a child-paint canvas.
// feImage must isolate that canvas even though BackgroundImage/Alpha inputs
// are unavailable to the nested fragment.
func TestRenderFeImageFragmentRoundsFractionalViewportSnapshotBoundsOutward(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 2.25, viewportHeight: 1.25,
	}
	owner := &backgroundContext{
		mode: enableBackgroundNew, available: false,
	}
	budget.background = owner
	initialGeneration := owner.generation
	bounds := image.Rect(0, 0, 1, 1)
	out, releaseOut, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate feImage output: %v", err)
	}

	err = renderFeImageFragment(out, bounds, make(map[string]bool),
		"feImage:fractional-viewport", releaseOut, func() error {
			snapshot := budget.background
			if snapshot == nil || snapshot == owner || snapshot.surface == nil {
				return errors.New("fractional viewport did not create an isolated Background snapshot")
			}
			if got, want := snapshot.surface.Bounds(), image.Rect(0, 0, 3, 2); got != want {
				return fmt.Errorf("snapshot bounds = %v, want outward-rounded viewport bounds %v", got, want)
			}
			if snapshot.available {
				return errors.New("unavailable Background input became available in fractional viewport snapshot")
			}
			return nil
		}, budget)
	if err != nil {
		t.Fatalf("render fractional-viewport feImage: %v", err)
	}
	if budget.background != owner || owner.surface != nil || owner.release != nil ||
		owner.generation != initialGeneration {
		t.Fatal("fractional viewport snapshot did not restore the original lazy owner state")
	}
	if budget.usedPixels != 1 {
		t.Fatalf("temporary pixels after render = %d, want retained feImage output (1)", budget.usedPixels)
	}
	releaseOut()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after cleanup = %d, want 0", budget.usedPixels)
	}
}


func TestRenderFeImageFragmentIsolatesUnavailableBackgroundCanvas(t *testing.T) {
	for _, mode := range []string{"success", "error", "panic"} {
		t.Run(mode, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			bounds := image.Rect(0, 0, 2, 2)
			backdrop, releaseBackdrop, err := budget.allocate(bounds)
			if err != nil {
				t.Fatalf("allocate caller canvas: %v", err)
			}
			backdrop.SetRGBA(0, 0, color.RGBA{R: 96, A: 96})
			owner := &backgroundContext{
				mode: enableBackgroundNew, available: false,
				surface: backdrop, release: releaseBackdrop,
			}
			budget.background = owner
			before := append([]byte(nil), backdrop.Pix...)
			generation := owner.generation

			out, releaseOut, err := budget.allocate(bounds)
			if err != nil {
				releaseBackdrop()
				t.Fatalf("allocate feImage output: %v", err)
			}
			stack := make(map[string]bool)
			wantErr := errors.New("injected unavailable-scope fragment failure")
			render := func() error {
				snapshot := budget.background
				if snapshot == owner || snapshot == nil {
					return errors.New("unavailable child canvas was not isolated")
				}
				if snapshot.available {
					return errors.New("unavailable Background input became available in feImage snapshot")
				}
				if snapshot.surface == nil || snapshot.surface == owner.surface {
					return errors.New("feImage snapshot did not own an independent child-paint canvas")
				}
				layer := image.NewRGBA(bounds)
				layer.SetRGBA(0, 0, color.RGBA{B: 255, A: 255})
				budget.accumulateBackgroundSurface(layer, 1)
				if snapshot.surface.RGBAAt(0, 0) != (color.RGBA{B: 255, A: 255}) {
					return errors.New("nested drawing was not published into isolated unavailable canvas")
				}
				switch mode {
				case "error":
					return wantErr
				case "panic":
					panic("injected unavailable-scope fragment panic")
				default:
					return nil
				}
			}
			invoke := func() error {
				return renderFeImageFragment(out, bounds, stack, "feImage:unavailable", releaseOut, render, budget)
			}
			if mode == "panic" {
				func() {
					defer func() {
						if got := recover(); got != "injected unavailable-scope fragment panic" {
							t.Fatalf("panic = %v, want injected unavailable-scope fragment panic", got)
						}
					}()
					_ = invoke()
				}()
			} else {
				gotErr := invoke()
				if mode == "error" && !errors.Is(gotErr, wantErr) {
					t.Fatalf("render error = %v, want %v", gotErr, wantErr)
				}
				if mode == "success" && gotErr != nil {
					t.Fatalf("successful nested render returned error: %v", gotErr)
				}
			}
			if budget.background != owner || owner.available {
				t.Fatal("feImage did not restore the caller's unavailable Background frame")
			}
			if !bytes.Equal(backdrop.Pix, before) || owner.generation != generation {
				t.Fatal("nested feImage mutated caller canvas pixels or generation")
			}
			if stack["feImage:unavailable"] {
				t.Fatal("nested feImage left its reference key active")
			}
			wantPixels := int64(4)
			if mode == "success" {
				wantPixels += 4 // successful feImage output remains owned by caller
			}
			if budget.usedPixels != wantPixels {
				t.Fatalf("temporary pixels after %s = %d, want %d", mode, budget.usedPixels, wantPixels)
			}
			if mode == "success" {
				releaseOut()
			}
			releaseBackdrop()
			if budget.usedPixels != 0 {
				t.Fatalf("temporary pixels after caller cleanup = %d, want 0", budget.usedPixels)
			}
		})
	}
}


// --- Consolidated from filter_feimage_reference_depth_test.go ---
// The preflight walk must apply one combined depth budget to a same-document
// feImage chain, rejecting the first reference beyond the configured limit.
func TestFeImageReferenceChainRejectsDepthBeyondLimit(t *testing.T) {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><defs>`)
	for i := 0; i <= maxSVGReferenceDepth; i++ {
		source.WriteString(`<g id="fragment-`)
		source.WriteString(strconv.Itoa(i))
		source.WriteString(`">`)
		if i < maxSVGReferenceDepth {
			source.WriteString(`<feImage href="#fragment-`)
			source.WriteString(strconv.Itoa(i + 1))
			source.WriteString(`" x="0" y="0" width="4" height="4"/>`)
		} else {
			source.WriteString(`<rect width="4" height="4" fill="red"/>`)
		}
		source.WriteString(`</g>`)
	}
	source.WriteString(`<filter id="depth-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"><feImage href="#fragment-0" x="0" y="0" width="4" height="4"/></filter></defs><rect width="4" height="4" fill="none" filter="url(#depth-filter)"/></svg>`)

	_, err := Render([]byte(source.String()), Options{Width: 4, Height: 4})
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render() error = %v, want ErrDocumentTooComplex after %d nested fragment references", err, maxSVGReferenceDepth)
	}
}

 
// feImage and use references share one depth budget during the filter
// preflight walk. Alternating the mechanisms must not reset that budget.
func TestMixedFeImageUseReferenceChainRejectsDepthBeyondLimit(t *testing.T) {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><defs>`)
	for i := 0; i <= maxSVGReferenceDepth; i++ {
		source.WriteString(`<g id="mixed-fragment-`)
		source.WriteString(strconv.Itoa(i))
		source.WriteString(`">`)
		if i < maxSVGReferenceDepth {
			if i%2 == 0 {
				source.WriteString(`<use href="#mixed-fragment-`)
			} else {
				source.WriteString(`<feImage href="#mixed-fragment-`)
			}
			source.WriteString(strconv.Itoa(i + 1))
			if i%2 == 0 {
				source.WriteString(`"/>`)
			} else {
				source.WriteString(`" x="0" y="0" width="4" height="4"/>`)
			}
		} else {
			source.WriteString(`<rect width="4" height="4" fill="red"/>`)
		}
		source.WriteString(`</g>`)
	}
	source.WriteString(`<filter id="mixed-depth-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"><feImage href="#mixed-fragment-0" x="0" y="0" width="4" height="4"/></filter></defs><rect width="4" height="4" fill="none" filter="url(#mixed-depth-filter)"/></svg>`)

	_, err := Render([]byte(source.String()), Options{Width: 4, Height: 4})
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render() error = %v, want ErrDocumentTooComplex after mixed reference chain exceeds depth %d", err, maxSVGReferenceDepth)
	}
}


// A chain containing exactly the configured number of active references is
// valid. Exercise the preflight walker directly to isolate its boundary from
// subsequent rendering of the referenced content.
func TestMixedFeImageUseReferenceChainAcceptsExactDepthLimit(t *testing.T) {
	ids := make(map[string]*svgNode, maxSVGReferenceDepth)
	for i := 0; i < maxSVGReferenceDepth; i++ {
		id := "mixed-boundary-" + strconv.Itoa(i)
		fragment := &svgNode{name: "g", attrs: map[string]string{"id": id}}
		if i+1 < maxSVGReferenceDepth {
			nextID := "mixed-boundary-" + strconv.Itoa(i+1)
			if i%2 == 0 {
				fragment.children = []*svgNode{{name: "use", attrs: map[string]string{"href": "#" + nextID}}}
			} else {
				fragment.children = []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#" + nextID}}}
			}
		} else {
			fragment.children = []*svgNode{{name: "rect", attrs: map[string]string{}}}
		}
		ids[id] = fragment
	}

	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "mixed-boundary-filter"},
		children: []*svgNode{{
			name: "feImage",
			attrs: map[string]string{"href": "#mixed-boundary-0"},
		}},
	}
	if err := validateFilterImageReferenceCycles(filter, ids); err != nil {
		t.Fatalf("validateFilterImageReferenceCycles() error = %v, want success at exact depth %d", err, maxSVGReferenceDepth)
	}
}


// buildMixedFeImageUseReferenceChainWithFilterScopesSVG builds a real-render reference chain
// with explicit Filter scopes around every feImage primitive. The outer
// Filter+feImage pair is included in the total; a nested Filter+feImage edge
// therefore contributes two scopes, while a <use> edge contributes one.
func buildMixedFeImageUseReferenceChainWithFilterScopesSVG(useEdges, filterEdges int) []byte {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><defs>`)

	totalEdges := useEdges + filterEdges
	filterEdge := make([]bool, totalEdges)
	remainingUses, remainingFilters := useEdges, filterEdges
	for i := 0; i < totalEdges; i++ {
		// Alternate Filter/feImage and <use> edges, starting with Filter.
		// If one kind is exhausted, consume the remaining kind consecutively.
		if remainingFilters > 0 && (i%2 == 0 || remainingUses == 0) {
			filterEdge[i] = true
			remainingFilters--
		} else {
			remainingUses--
		}
	}
	if remainingUses != 0 || remainingFilters != 0 {
		panic("mixed feImage reference-chain builder did not consume all edges")
	}

	for i, isFilter := range filterEdge {
		if !isFilter {
			continue
		}
		source.WriteString(`<filter id="mixed-render-filter-`)
		source.WriteString(strconv.Itoa(i))
		source.WriteString(`" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"><feImage href="#mixed-render-boundary-`)
		source.WriteString(strconv.Itoa(i + 1))
		source.WriteString(`" x="0" y="0" width="4" height="4"/></filter>`)
	}
	for i := 0; i <= totalEdges; i++ {
		source.WriteString(`<g id="mixed-render-boundary-`)
		source.WriteString(strconv.Itoa(i))
		source.WriteString(`">`)
		if i == totalEdges {
			source.WriteString(`<rect width="4" height="4" fill="red"/>`)
		} else if filterEdge[i] {
			source.WriteString(`<rect width="4" height="4" filter="url(#mixed-render-filter-`)
			source.WriteString(strconv.Itoa(i))
			source.WriteString(`)"/>`)
		} else {
			source.WriteString(`<use href="#mixed-render-boundary-`)
			source.WriteString(strconv.Itoa(i + 1))
			source.WriteString(`"/>`)
		}
		source.WriteString(`</g>`)
	}
	source.WriteString(`<filter id="mixed-render-boundary-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"><feImage href="#mixed-render-boundary-0" x="0" y="0" width="4" height="4"/></filter></defs><rect width="4" height="4" fill="none" filter="url(#mixed-render-boundary-filter)"/></svg>`)
	return []byte(source.String())
}

// The exact-boundary chain must survive the complete public rendering path.
// Its live scopes are 2 (outer Filter+feImage), 84 <use> entries, and 85
// nested Filter+feImage pairs: 2 + 84 + 2*85 = 256.
func TestMixedFeImageUseReferenceChainRendersAtExactDepthLimit(t *testing.T) {
	const useEdges, filterEdges = 84, 85
	if got := 2 + useEdges + 2*filterEdges; got != maxSVGReferenceDepth {
		t.Fatalf("test fixture scope arithmetic = %d, want %d", got, maxSVGReferenceDepth)
	}
	if _, err := Render(buildMixedFeImageUseReferenceChainWithFilterScopesSVG(useEdges, filterEdges), Options{Width: 4, Height: 4}); err != nil {
		t.Fatalf("Render() error = %v, want success at exact mixed reference depth %d", err, maxSVGReferenceDepth)
	}
}

// One additional <use> edge takes the same valid real-render graph to 257
// active scopes and must be rejected by the public Render entry point.
func TestMixedFeImageUseReferenceChainRenderRejectsOneOverDepthLimit(t *testing.T) {
	const useEdges, filterEdges = 85, 85
	if got := 2 + useEdges + 2*filterEdges; got != maxSVGReferenceDepth+1 {
		t.Fatalf("test fixture scope arithmetic = %d, want %d", got, maxSVGReferenceDepth+1)
	}
	if _, err := Render(buildMixedFeImageUseReferenceChainWithFilterScopesSVG(useEdges, filterEdges), Options{Width: 4, Height: 4}); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render() error = %v, want ErrDocumentTooComplex at mixed reference depth %d", err, maxSVGReferenceDepth+1)
	}
}

// --- Consolidated from filter_feimage_reference_stack_test.go ---
func TestRenderWithSVGReferenceStackCleansUpAfterError(t *testing.T) {
	stack := make(map[string]bool)
	wantErr := errors.New("nested fragment render failed")

	err := renderWithSVGReferenceStack(stack, "fragment", func() error {
		if !stack["fragment"] {
			t.Fatal("reference key is not active during nested render")
		}
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("renderWithSVGReferenceStack() error = %v, want %v", err, wantErr)
	}
	if stack["fragment"] {
		t.Fatal("reference key remained active after render error")
	}
}

func TestRenderWithSVGReferenceStackCleansUpAfterPanic(t *testing.T) {
	stack := make(map[string]bool)
	func() {
		defer func() {
			if got := recover(); got != "nested fragment panic" {
				t.Fatalf("panic = %v, want nested fragment panic", got)
			}
		}()
		_ = renderWithSVGReferenceStack(stack, "fragment", func() error {
			panic("nested fragment panic")
		})
	}()
	if stack["fragment"] {
		t.Fatal("reference key remained active after panic")
	}
}

func TestRenderFeImageFragmentReleasesSurfaceAfterRenderError(t *testing.T) {
	stack := make(map[string]bool)
	out := image.NewRGBA(image.Rect(0, 0, 2, 2))
	wantErr := errors.New("nested fragment render failed")
	released := false

	err := renderFeImageFragment(out, out.Bounds(), stack, "fragment", func() {
		released = true
	}, func() error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("renderFeImageFragment() error = %v, want %v", err, wantErr)
	}
	if !released {
		t.Fatal("temporary surface was not released after render error")
	}
	if stack["fragment"] {
		t.Fatal("reference key remained active after render error")
	}
}


func TestRenderRecoversAfterNestedFeImageRenderError(t *testing.T) {
	broken := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<g id="broken-fragment"><svg width="4" height="4" transform="translate(invalid)"><rect width="4" height="4" fill="red"/></svg></g>
			<filter id="broken-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<feImage href="#broken-fragment" x="0" y="0" width="4" height="4"/>
			</filter>
		</defs>
		<rect width="4" height="4" filter="url(#broken-filter)"/>
	</svg>`)
	if _, err := Render(broken, Options{Width: 4, Height: 4}); err == nil {
		t.Fatal("Render() error = nil, want nested feImage transform error")
	}

	valid := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><rect width="4" height="4" fill="red"/></svg>`)
	img, err := Render(valid, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render() after nested feImage error failed: %v", err)
	}
	if got, want := img.RGBAAt(2, 2), (color.RGBA{R: 255, A: 255}); got != want {
		t.Fatalf("pixel after recovery = %#v, want %#v", got, want)
	}
}

// --- Consolidated from filter_feimage_repeated_fragment_render_test.go ---
// Reusing the same same-document fragment in sibling feImage primitives is
// acyclic. The first fragment render must release its active-reference entry
// before the second primitive resolves the same target.
func TestFeImageAllowsRepeatedAcyclicFragmentReferences(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<rect id="shared-fragment" x="0" y="0" width="4" height="4" fill="lime"/>
			<filter id="repeat-filter" x="0" y="0" width="8" height="4" filterUnits="userSpaceOnUse">
				<feImage href="#shared-fragment" x="0" y="0" width="4" height="4" result="left"/>
				<feImage href="#shared-fragment" x="4" y="0" width="4" height="4" result="right"/>
				<feMerge>
					<feMergeNode in="left"/>
					<feMergeNode in="right"/>
				</feMerge>
			</filter>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="none" filter="url(#repeat-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	lime := color.NRGBA{G: 255, A: 255}
	for _, point := range [][2]int{{1, 1}, {6, 1}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != lime {
			t.Errorf("repeated feImage fragment pixel at %v = %#v, want %#v", point, got, lime)
		}
	}
}

// Consolidated from filter_fill_stroke_paint_input_test.go
func TestSVGFilterFillPaintInputRendersOnlyTargetFill(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint"><feOffset in="FillPaint" dx="2"/></filter></defs>
		<rect x="1" y="3" width="4" height="4" fill="red" stroke="blue" stroke-width="2" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(4, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("FillPaint output pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(4, 2); got.A != 0 {
		t.Fatalf("FillPaint must not include target stroke, got %#v", got)
	}
	if got := img.RGBAAt(1, 4); got.A != 0 {
		t.Fatalf("unfiltered source position should remain transparent, got %#v", got)
	}
}

func TestSVGFilterStrokePaintInputRendersOnlyTargetStroke(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint"><feOffset in="StrokePaint" dx="2"/></filter></defs>
		<rect x="3" y="3" width="4" height="4" fill="blue" stroke="red" stroke-width="2" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(6, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("StrokePaint output pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(7, 5); got.A != 0 {
		t.Fatalf("StrokePaint must not include target fill, got %#v", got)
	}
}

func TestSVGFilterPaintOnlyInputsAvoidSourceGraphicAllocation(t *testing.T) {
	cases := []struct {
		name string
		filter *svgNode
		want bool
	}{
		{name: "FillPaint", filter: &svgNode{name: "filter", children: []*svgNode{{name: "feOffset", attrs: map[string]string{"in": "FillPaint"}}}}, want: false},
		{name: "StrokePaint", filter: &svgNode{name: "filter", children: []*svgNode{{name: "feOffset", attrs: map[string]string{"in": "StrokePaint"}}}}, want: false},
		{name: "later SourceGraphic", filter: &svgNode{name: "filter", children: []*svgNode{{name: "feOffset", attrs: map[string]string{"in": "FillPaint"}}, {name: "feOffset", attrs: map[string]string{"in": "SourceGraphic"}}}}, want: true},
		{name: "default first input", filter: &svgNode{name: "filter", children: []*svgNode{{name: "feOffset", attrs: map[string]string{}}}}, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := filterNeedsSourceGraphic(tc.filter); got != tc.want {
				t.Fatalf("filterNeedsSourceGraphic() = %v, want %v", got, tc.want)
			}
		})
	}
}


func TestSVGFilterFillPaintResolvesInheritedCurrentColor(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint"><feOffset in="FillPaint" dx="2"/></filter></defs>
		<g color="#8040c0"><rect x="1" y="3" width="4" height="4" fill="currentColor" filter="url(#paint)"/></g>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(4, 4)
	if got.R < 110 || got.R > 150 || got.G < 45 || got.G > 75 || got.B < 175 || got.B > 205 || got.A < 240 {
		t.Fatalf("inherited currentColor FillPaint pixel = %#v, want opaque #8040c0", got)
	}
}

func TestSVGFilterFillPaintSamplesGradientPaintServer(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<defs>
			<linearGradient id="paintGradient"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient>
			<filter id="paint"><feOffset in="FillPaint" dx="2"/></filter>
		</defs>
		<rect x="1" y="3" width="8" height="4" fill="url(#paintGradient)" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 20, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	left, right := img.RGBAAt(3, 4), img.RGBAAt(10, 4)
	if left.A < 240 || right.A < 240 {
		t.Fatalf("gradient FillPaint alpha = (%d, %d), want opaque samples", left.A, right.A)
	}
	if left.R <= left.B || right.B <= right.R {
		t.Fatalf("gradient FillPaint samples = (%#v, %#v), want red-to-blue progression", left, right)
	}
}

func TestSVGFilterStrokePaintResolvesInheritedCurrentColor(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint"><feOffset in="StrokePaint" dx="2"/></filter></defs>
		<g color="#20a060" fill="none" stroke="currentColor" stroke-width="2">
			<rect x="2" y="3" width="4" height="4" filter="url(#paint)"/>
		</g>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(5, 2)
	if got.G < 140 || got.G > 180 || got.R > 50 || got.B < 70 || got.B > 110 || got.A < 240 {
		t.Fatalf("inherited currentColor StrokePaint pixel = %#v, want opaque #20a060", got)
	}
}


func TestSVGFilterFillPaintSamplesPatternPaintServer(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<defs>
			<pattern id="paintPattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<filter id="paint"><feOffset in="FillPaint" dx="2"/></filter>
		</defs>
		<rect x="1" y="3" width="8" height="4" fill="url(#paintPattern)" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 20, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	red := img.RGBAAt(3, 4)
	gap := img.RGBAAt(5, 4)
	next := img.RGBAAt(7, 4)
	if red.R < 240 || red.A < 240 { t.Fatalf("pattern FillPaint first tile sample = %#v, want opaque red", red) }
	if gap.A != 0 { t.Fatalf("pattern FillPaint transparent tile sample = %#v, want transparent", gap) }
	if next.R < 240 || next.A < 240 { t.Fatalf("pattern FillPaint repeated tile sample = %#v, want opaque red", next) }
}


func TestSVGFilterFillPaintPreservesTargetTransform(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs><filter id="paint"><feOffset in="FillPaint" dx="2"/></filter></defs>
		<rect x="1" y="3" width="4" height="4" transform="translate(2 1)" fill="green" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 20, 16
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(5, 5); got.G < 100 || got.A < 240 {
		t.Fatalf("transformed FillPaint output pixel = %#v, want opaque green", got)
	}
	if got := img.RGBAAt(3, 4); got.A != 0 {
		t.Fatalf("transformed FillPaint appeared at unfiltered source position: %#v", got)
	}
}

func TestSVGFilterBlendCanConsumeFillPaintAsSecondInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint"><feBlend in="SourceGraphic" in2="FillPaint" mode="normal"/></filter></defs>
		<rect x="3" y="3" width="5" height="4" fill="red" stroke="blue" stroke-width="2" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	fill := img.RGBAAt(5, 5)
	stroke := img.RGBAAt(5, 2)
	if fill.R < 240 || fill.A < 240 { t.Fatalf("feBlend FillPaint fill sample = %#v, want opaque red", fill) }
	if stroke.B < 180 || stroke.A < 240 { t.Fatalf("feBlend SourceGraphic stroke sample = %#v, want opaque blue", stroke) }
}


func TestSVGFilterPaintInputAllocationFailureReleasesSurfaceForRetry(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2"},
		children: []*svgNode{{name: "feOffset", attrs: map[string]string{"in": "FillPaint"}}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red"}}
	ids := map[string]*svgNode{"paint": filter}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	baseline := int64(maxTemporarySurfacePixels) - 4
	budget := &temporarySurfaceBudget{usedPixels: baseline, filterStack: make(map[string]bool)}
	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil, ids, make(map[string]bool), make(map[string]bool), budget, "paint")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("first applySVGFilter() error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failed paint-input allocation = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.filterStack["paint"] {
		t.Fatal("filter reference remained on recursion stack after failed paint-input allocation")
	}

	budget.usedPixels = maxTemporarySurfacePixels - 8
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil, ids, make(map[string]bool), make(map[string]bool), budget, "paint"); err != nil {
		t.Fatalf("retry after paint-input allocation failure = %v", err)
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("temporary pixels after successful retry = %d, want restored baseline %d", budget.usedPixels, maxTemporarySurfacePixels-8)
	}
	if budget.filterStack["paint"] {
		t.Fatal("filter reference remained on recursion stack after successful paint-input retry")
	}
	if got := dst.RGBAAt(0, 0); got.R < 240 || got.A < 240 {
		t.Fatalf("retry output pixel = %#v, want opaque red", got)
	}
}


func TestSVGFilterStrokePaintSamplesGradientPaintServer(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<defs>
			<linearGradient id="strokeGradient" gradientUnits="userSpaceOnUse" x1="1" y1="0" x2="13" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<filter id="paint"><feOffset in="StrokePaint" dx="2"/></filter>
		</defs>
		<path d="M1 6H13" fill="none" stroke="url(#strokeGradient)" stroke-width="4" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 20, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	left, right := img.RGBAAt(3, 5), img.RGBAAt(13, 5)
	if left.A < 240 || left.R <= left.B {
		t.Fatalf("gradient StrokePaint left sample = %#v, want opaque red-dominant paint", left)
	}
	if right.A < 240 || right.B <= right.R {
		t.Fatalf("gradient StrokePaint right sample = %#v, want opaque blue-dominant paint", right)
	}
}

func TestSVGFilterStrokePaintSamplesPatternPaintServer(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<defs>
			<pattern id="strokePattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="green"/>
			</pattern>
			<filter id="paint"><feOffset in="StrokePaint" dx="2"/></filter>
		</defs>
		<path d="M1 6H13" fill="none" stroke="url(#strokePattern)" stroke-width="4" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 20, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	painted, gap, repeated := img.RGBAAt(3, 5), img.RGBAAt(5, 5), img.RGBAAt(7, 5)
	if painted.G < 100 || painted.A < 200 { t.Fatalf("pattern StrokePaint first tile = %#v, want opaque green", painted) }
	if gap.A != 0 { t.Fatalf("pattern StrokePaint transparent tile = %#v, want transparent", gap) }
	if repeated.G < 100 || repeated.A < 200 { t.Fatalf("pattern StrokePaint repeated tile = %#v, want opaque green", repeated) }
}

func TestSVGFilterCompositeConsumesFillPaintAsSecondInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint"><feComposite in="SourceGraphic" in2="FillPaint" operator="in"/></filter></defs>
		<rect x="3" y="3" width="5" height="4" fill="red" stroke="blue" stroke-width="2" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	fill := img.RGBAAt(5, 5)
	stroke := img.RGBAAt(5, 2)
	if fill.R < 240 || fill.A < 240 { t.Fatalf("feComposite FillPaint interior = %#v, want opaque red", fill) }
	if stroke.A != 0 { t.Fatalf("feComposite with FillPaint should remove stroke-only pixels, got %#v", stroke) }
}

func TestSVGFilterTileConsumesStrokePaintInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="12">
			<feTile in="StrokePaint"/>
		</filter></defs>
		<path d="M3 6H8" fill="none" stroke="red" stroke-width="2" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(5, 5); got.R < 240 || got.A < 240 {
		t.Fatalf("feTile StrokePaint source sample = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(5, 3); got.A != 0 {
		t.Fatalf("feTile StrokePaint unexpectedly included pixels outside the stroke: %#v", got)
	}
}


func TestSVGFilterCompositeConsumesStrokePaintAsSecondInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint"><feComposite in="SourceGraphic" in2="StrokePaint" operator="in"/></filter></defs>
		<rect x="3" y="3" width="5" height="4" fill="blue" stroke="red" stroke-width="2" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	stroke := img.RGBAAt(5, 2)
	fill := img.RGBAAt(5, 5)
	if stroke.R < 240 || stroke.A < 240 { t.Fatalf("feComposite StrokePaint edge = %#v, want opaque red", stroke) }
	if fill.A != 0 { t.Fatalf("feComposite with StrokePaint should remove fill-only pixels, got %#v", fill) }
}

func TestSVGFilterTileConsumesFillPaintInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="12">
			<feTile in="FillPaint"/>
		</filter></defs>
		<rect x="3" y="3" width="5" height="4" fill="green" stroke="blue" stroke-width="2" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(5, 5); got.G < 100 || got.A < 240 {
		t.Fatalf("feTile FillPaint interior = %#v, want opaque green", got)
	}
	if got := img.RGBAAt(5, 2); got.A != 0 {
		t.Fatalf("feTile FillPaint unexpectedly included stroke pixels: %#v", got)
	}
}

func TestSVGFilterFillPaintPreservesTargetClipAndMask(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs>
			<clipPath id="clip"><rect x="3" y="3" width="3" height="4"/></clipPath>
			<mask id="mask" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="16" height="12">
				<rect x="3" y="3" width="3" height="4" fill="white"/>
			</mask>
			<filter id="paint"><feOffset in="FillPaint" dx="1"/></filter>
		</defs>
		<rect x="2" y="3" width="8" height="4" fill="red" filter="url(#paint)"
			clip-path="url(#clip)" mask="url(#mask)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	inside := img.RGBAAt(4, 4)
	outside := img.RGBAAt(8, 4)
	if inside.R < 200 || inside.A < 200 { t.Fatalf("clipped and masked FillPaint sample = %#v, want visible red", inside) }
	if outside.A != 0 { t.Fatalf("FillPaint escaped target clip/mask boundary: %#v", outside) }
}


func TestSVGFilterPaintInputRepeatedReferencesReuseCachedSurface(t *testing.T) {
	cases := []struct {
		name string
		paint string
		target *svgNode
		want func(color.RGBA) bool
	}{
		{
			name: "FillPaint",
			paint: "FillPaint",
			target: &svgNode{name: "rect", attrs: map[string]string{"x":"0", "y":"0", "width":"2", "height":"2", "fill":"red", "stroke":"none"}},
			want: func(got color.RGBA) bool { return got.R > 240 && got.A > 240 },
		},
		{
			name: "StrokePaint",
			paint: "StrokePaint",
			target: &svgNode{name: "rect", attrs: map[string]string{"x":"0", "y":"0", "width":"2", "height":"2", "fill":"none", "stroke":"blue", "stroke-width":"2"}},
			want: func(got color.RGBA) bool { return got.B > 240 && got.A > 240 },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			filter := &svgNode{
				name: "filter",
				attrs: map[string]string{"filterUnits":"userSpaceOnUse", "x":"0", "y":"0", "width":"2", "height":"2"},
				children: []*svgNode{{name:"feBlend", attrs:map[string]string{"in":tc.paint, "in2":tc.paint, "mode":"normal"}}},
			}
			ids := map[string]*svgNode{"paint":filter}
			dst := image.NewRGBA(image.Rect(0,0,2,2))
			baseline := int64(maxTemporarySurfacePixels) - 8
			budget := &temporarySurfaceBudget{usedPixels:baseline, filterStack:make(map[string]bool)}
			err := applySVGFilter(dst, tc.target, svgStyle{}, identity(), nil, nil, ids, make(map[string]bool), make(map[string]bool), budget, "paint")
			if err != nil {
				t.Fatalf("repeated %s references should share one paint surface: %v", tc.paint, err)
			}
			if budget.usedPixels != baseline {
				t.Fatalf("temporary pixel budget after repeated %s references = %d, want restored baseline %d", tc.paint, budget.usedPixels, baseline)
			}
			if got := dst.RGBAAt(0,0); !tc.want(got) {
				t.Fatalf("repeated %s output pixel = %#v, unexpected paint result", tc.paint, got)
			}
		})
	}
}

// Consolidated from filter_flood_test.go
// --- Consolidated from filter_flood_css_wide_keywords_render_test.go ---
func renderFloodWideKeywordFixture(t *testing.T, primitive, value, parentColor, style string) []byte {
	t.Helper()
	var effect string
	switch primitive {
	case "feFlood":
		effect = `<feFlood flood-color="` + value + `" flood-opacity="1" style="` + style + `"/>`
	case "feDropShadow":
		effect = `<feDropShadow dx="0" dy="0" stdDeviation="0" flood-color="` + value + `" flood-opacity="1" style="` + style + `"/>`
	default:
		t.Fatalf("unsupported primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
		<defs><filter id="f" flood-color="` + parentColor + `" color-interpolation-filters="sRGB">` + effect + `</filter></defs>
		<rect x="2" y="2" width="3" height="3" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 7, Height: 7})
	if err != nil {
		t.Fatalf("Render(%s flood-color=%q parent=%q style=%q): %v", primitive, value, parentColor, style, err)
	}
	p := img.RGBAAt(3, 3)
	return []byte{p.R, p.G, p.B, p.A}
}

func TestSVGFilterFloodColorCSSWideKeywords(t *testing.T) {
	for _, primitive := range []string{"feFlood", "feDropShadow"} {
		t.Run(primitive, func(t *testing.T) {
			inherited := renderFloodWideKeywordFixture(t, primitive, "inherit", "#12a0e0", "")
			literal := renderFloodWideKeywordFixture(t, primitive, "#12a0e0", "", "")
			if !bytes.Equal(inherited, literal) {
				t.Errorf("inherit = %v, parent computed flood-color = %v", inherited, literal)
			}

			for _, keyword := range []string{"initial", "unset"} {
				got := renderFloodWideKeywordFixture(t, primitive, keyword, "#12a0e0", "")
				want := renderFloodWideKeywordFixture(t, primitive, "black", "", "")
				if !bytes.Equal(got, want) {
					t.Errorf("%s = %v, initial black = %v", keyword, got, want)
				}
			}
		})
	}
}

func TestSVGFilterFloodColorInlineStyleOverridesPresentationAttribute(t *testing.T) {
	got := renderFloodWideKeywordFixture(t, "feFlood", "#ff0000", "", "flood-color:#12a0e0")
	want := renderFloodWideKeywordFixture(t, "feFlood", "#12a0e0", "", "")
	if !bytes.Equal(got, want) {
		t.Fatalf("inline flood-color override = %v, want %v", got, want)
	}
}

func TestSVGFilterFloodColorAcceptsCSSColorFunction(t *testing.T) {
	got := renderFloodWideKeywordFixture(t, "feFlood", "color(srgb 1 0 0)", "", "")
	want := renderFloodWideKeywordFixture(t, "feFlood", "#ff0000", "", "")
	if !bytes.Equal(got, want) {
		t.Fatalf("color(srgb 1 0 0) = %v, literal red = %v", got, want)
	}
}

func TestSVGFilterFloodAcceptsLabColorFunctions(t *testing.T) {
	for _, input := range []string{"lab(100% 0 0)", "lch(100% 0 120)", "oklab(1 0 0)", "oklch(100% 0 240)"} {
		got := renderFloodWideKeywordFixture(t, "feFlood", input, "", "")
		want := renderFloodWideKeywordFixture(t, "feFlood", "#ffffff", "", "")
		if !bytes.Equal(got, want) { t.Errorf("%s = %v, white = %v", input, got, want) }
	}
}

// --- Consolidated from filter_flood_current_color_render_test.go ---
func renderFloodCurrentColorFixture(t *testing.T, primitive, floodColor string) []byte {
	t.Helper()
	var filterPrimitive string
	switch primitive {
	case "feFlood":
		filterPrimitive = `<feFlood flood-color="` + floodColor + `" flood-opacity="1"/>`
	case "feDropShadow":
		filterPrimitive = `<feDropShadow dx="0" dy="0" stdDeviation="0" flood-color="` + floodColor + `" flood-opacity="1"/>`
	default:
		t.Fatalf("unsupported primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
		<g color="#12a0e0"><defs><filter id="f" color-interpolation-filters="sRGB">` + filterPrimitive + `</filter></defs>
		<rect x="2" y="2" width="3" height="3" fill="white" filter="url(#f)"/></g>
	</svg>`)
	img, err := Render(source, Options{Width: 7, Height: 7})
	if err != nil {
		t.Fatalf("Render(%s flood-color=%q): %v", primitive, floodColor, err)
	}
	p := img.RGBAAt(3, 3)
	return []byte{p.R, p.G, p.B, p.A}
}

func TestSVGFeFloodResolvesCurrentColor(t *testing.T) {
	got := renderFloodCurrentColorFixture(t, "feFlood", "currentColor")
	want := renderFloodCurrentColorFixture(t, "feFlood", "#12a0e0")
	if !bytes.Equal(got, want) {
		t.Fatalf("feFlood currentColor = %v, inherited color = %v", got, want)
	}
}

func TestSVGFeDropShadowResolvesCurrentColor(t *testing.T) {
	got := renderFloodCurrentColorFixture(t, "feDropShadow", "currentColor")
	want := renderFloodCurrentColorFixture(t, "feDropShadow", "#12a0e0")
	if !bytes.Equal(got, want) {
		t.Fatalf("feDropShadow currentColor = %v, inherited color = %v", got, want)
	}
}
func TestSVGFeFloodCurrentColorUsesFilterDefinitionTreeNotReferencingElement(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
		<g color="#12a0e0">
			<defs><filter id="f" color-interpolation-filters="sRGB"><feFlood flood-color="currentColor"/></filter></defs>
		</g>
		<g color="#e04020">
			<rect width="7" height="7" fill="white" filter="url(#f)"/>
		</g>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 7, Height: 7})
	if err != nil { t.Fatalf("Render filter currentColor scope: %v", err) }
	got := img.RGBAAt(3, 3)
	if got.B < 250 || got.R > 5 || got.G > 5 || got.A < 250 {
		t.Fatalf("center pixel = %#v, want opaque blue from filter definition ancestor, not red referencing ancestor", got)
	}
}

// --- Consolidated from filter_flood_opacity_percentage_render_test.go ---
func TestSVGFeFloodOpacityAcceptsPercentage(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" flood-opacity="50%"/>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render percentage flood-opacity: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.R < 250 || got.G > 5 || got.B > 5 || got.A < 126 || got.A > 129 {
		t.Fatalf("center pixel = %#v, want red with 50%% alpha", got)
	}
}

func TestSVGFeFloodInlineStyleOverridesPercentagePresentationAttribute(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" flood-opacity="100%" style="flood-color: blue; flood-opacity: 25%"/>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render inline flood style: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.B < 250 || got.R > 5 || got.G > 5 || got.A < 63 || got.A > 65 {
		t.Fatalf("center pixel = %#v, want blue with 25%% alpha from inline style", got)
	}
}

// Consolidated from filter_fuzz_test.go
// FuzzMorphologyLineMatchesNaiveWindow checks the optimized monotonic-deque
// implementation against a straightforward sliding-window reference.
func FuzzMorphologyLineMatchesNaiveWindow(f *testing.F) {
	f.Add([]byte{0, 10, 255, 40, 80}, 1, false)
	f.Add([]byte{255, 0, 20, 200, 30}, 2, true)
	f.Add([]byte{7}, 8, false)
	f.Add([]byte{}, 0, true)

	f.Fuzz(func(t *testing.T, src []byte, radius int, dilate bool) {
		if len(src) > 256 {
			return
		}
		radius = int(uint(radius) % uint(len(src)+1))

		got := make([]uint8, len(src))
		morphologyLine(got, src, radius, dilate)

		want := make([]uint8, len(src))
		for i := range src {
			left, right := i-radius, i+radius
			if !dilate && (left < 0 || right >= len(src)) {
				// Erosion treats samples outside the source surface as zero.
				want[i] = 0
				continue
			}
			if left < 0 {
				left = 0
			}
			if right >= len(src) {
				right = len(src) - 1
			}
			value := src[left]
			for j := left + 1; j <= right; j++ {
				if (dilate && src[j] > value) || (!dilate && src[j] < value) {
					value = src[j]
				}
			}
			want[i] = value
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("morphology mismatch at %d: src=%v radius=%d dilate=%t got=%d want=%d", i, src, radius, dilate, got[i], want[i])
			}
		}
	})
}

// FuzzRenderFilterPrimitives exercises filter parsing, primitive dispatch,
// intermediate-result handling, and bounded rendering with small inputs.
func FuzzRenderFilterPrimitives(f *testing.F) {
	seeds := []string{
		`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feGaussianBlur stdDeviation="1"/></filter></defs><rect width="8" height="8" fill="red" filter="url(#f)"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feMorphology operator="dilate" radius="1 2"/></filter></defs><circle cx="4" cy="4" r="2" filter="url(#f)"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feFlood flood-color="red" result="a"/><feComposite in="a" in2="SourceGraphic" operator="in"/></filter></defs><rect width="8" height="8" fill="blue" filter="url(#f)"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feTurbulence baseFrequency=".2" numOctaves="2" stitchTiles="stitch"/></filter></defs><rect width="8" height="8" filter="url(#f)"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f"><feTile in="SourceGraphic"/></filter></defs><rect x="2" y="2" width="2" height="2" filter="url(#f)"/></svg>`,
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 1<<16 {
			return
		}
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 16
		_, _ = Render([]byte(source), opts)
	})
}


// FuzzRenderTurbulenceBounded checks that accepted turbulence configurations
// render safely on non-zero image bounds and preserve premultiplied RGBA.
func FuzzRenderTurbulenceBounded(f *testing.F) {
	for _, seed := range []struct {
		frequency, octaves, noiseSeed, kind, stitch string
	}{
		{".1 .2", "2", "7", "turbulence", "noStitch"},
		{".17", "4", "-12", "fractalNoise", "stitch"},
		{"0", "1", "0", "fractalNoise", "noStitch"},
		{"4 4", "8", "100", "turbulence", "stitch"},
	} {
		f.Add(seed.frequency, seed.octaves, seed.noiseSeed, seed.kind, seed.stitch)
	}
	f.Fuzz(func(t *testing.T, frequency, octaves, noiseSeed, kind, stitch string) {
		if len(frequency) > 64 || len(octaves) > 16 || len(noiseSeed) > 32 || len(kind) > 32 || len(stitch) > 32 {
			return
		}
		bounds := image.Rect(-3, 2, 13, 18)
		node := &svgNode{name: "feTurbulence", attrs: map[string]string{
			"baseFrequency": frequency,
			"numOctaves":   octaves,
			"seed":         noiseSeed,
			"type":         kind,
			"stitchTiles":  stitch,
		}}
		cfg, err := parseTurbulence(node, bounds)
		if err != nil {
			return
		}
		cfg.stitch = stitch == "stitch"
		cfg.tile = bounds
		dst := image.NewRGBA(bounds)
		renderTurbulence(dst, cfg)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				pixel := dst.RGBAAt(x, y)
				if pixel.R > pixel.A || pixel.G > pixel.A || pixel.B > pixel.A {
					t.Fatalf("non-premultiplied turbulence pixel at (%d,%d): %#v", x, y, pixel)
				}
			}
		}
	})
}


// FuzzDisplacementMapSamplingPreservesPremultipliedAlpha exercises bilinear
// sampling at fractional and out-of-bounds coordinates on offset surfaces.
func FuzzDisplacementMapSamplingPreservesPremultipliedAlpha(f *testing.F) {
	f.Add([]byte{255, 0, 0, 255, 0, 255, 0, 128}, []byte{128, 128, 128, 255}, 17.0, uint8(3), uint8(0))
	f.Add([]byte{0, 0, 0, 0, 20, 30, 40, 64}, []byte{0, 255, 0, 255}, -8.5, uint8(1), uint8(3))
	f.Fuzz(func(t *testing.T, sourceData, mapData []byte, scale float64, xChannel, yChannel uint8) {
		if len(sourceData) > 4096 || len(mapData) > 4096 || math.IsNaN(scale) || math.IsInf(scale, 0) {
			return
		}
		bounds := image.Rect(-2, 3, 6, 11)
		source, displacement, dst := image.NewRGBA(bounds), image.NewRGBA(bounds), image.NewRGBA(bounds)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				i := source.PixOffset(x, y)
				if len(sourceData) > 0 {
					alpha := sourceData[(i/4)%len(sourceData)]
					for ch := 0; ch < 3; ch++ {
						source.Pix[i+ch] = uint8(uint16(sourceData[(i+ch)%len(sourceData)]) * uint16(alpha) / 255)
					}
					source.Pix[i+3] = alpha
				}
				j := displacement.PixOffset(x, y)
				if len(mapData) > 0 {
					for ch := 0; ch < 4; ch++ {
						displacement.Pix[j+ch] = mapData[(j+ch)%len(mapData)]
					}
				}
			}
		}
		scale = math.Mod(scale, 64)
		displacementMapRGBA(dst, source, displacement, scale, int(xChannel%4), int(yChannel%4))
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				pixel := dst.RGBAAt(x, y)
				if pixel.R > pixel.A || pixel.G > pixel.A || pixel.B > pixel.A {
					t.Fatalf("displacement output is not premultiplied at (%d,%d): %#v", x, y, pixel)
				}
			}
		}
	})
}


// FuzzGaussianBlurPreservesPremultipliedAlpha checks separable blur output
// on offset image bounds and verifies the premultiplied RGBA invariant.
func FuzzGaussianBlurPreservesPremultipliedAlpha(f *testing.F) {
	f.Add([]byte{255, 0, 0, 255, 0, 255, 0, 128}, 1.5, 2.25)
	f.Add([]byte{0, 0, 0, 0, 20, 30, 40, 64}, 0.0, 4.0)
	f.Fuzz(func(t *testing.T, data []byte, sigmaX, sigmaY float64) {
		if len(data) == 0 || len(data) > 4096 || math.IsNaN(sigmaX) || math.IsNaN(sigmaY) || math.IsInf(sigmaX, 0) || math.IsInf(sigmaY, 0) {
			return
		}
		sigmaX = math.Mod(math.Abs(sigmaX), 8)
		sigmaY = math.Mod(math.Abs(sigmaY), 8)
		bounds := image.Rect(-3, 2, 9, 14)
		src, tmp, dst := image.NewRGBA(bounds), image.NewRGBA(bounds), image.NewRGBA(bounds)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				i := src.PixOffset(x, y)
				alpha := data[(i/4)%len(data)]
				for ch := 0; ch < 3; ch++ {
					src.Pix[i+ch] = uint8(uint16(data[(i+ch)%len(data)]) * uint16(alpha) / 255)
				}
				src.Pix[i+3] = alpha
			}
		}
		gaussianBlurRGBA(dst, tmp, src, sigmaX, sigmaY)
		// The production path avoids an intermediate surface for one-axis
		// blur. Keep it bit-for-bit equivalent to the general separable path.
		if sigmaX == 0 || sigmaY == 0 {
			fast := image.NewRGBA(bounds)
			gaussianBlurRGBAOneAxis(fast, src, sigmaX, sigmaY)
			for i, got := range fast.Pix {
				if got != dst.Pix[i] {
					t.Fatalf("one-axis fast path differs at byte %d: got %d, want %d (sigma %g,%g)", i, got, dst.Pix[i], sigmaX, sigmaY)
				}
			}
		}
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				pixel := dst.RGBAAt(x, y)
				if pixel.R > pixel.A || pixel.G > pixel.A || pixel.B > pixel.A {
					t.Fatalf("blur output is not premultiplied at (%d,%d): %#v", x, y, pixel)
				}
			}
		}
	})
}


// FuzzGaussianKernelIsNormalizedAndSymmetric checks the numerical properties
// required by the separable Gaussian blur implementation.
func FuzzGaussianKernelIsNormalizedAndSymmetric(f *testing.F) {
	f.Add(0.0)
	f.Add(0.125)
	f.Add(1.5)
	f.Add(63.999)
	f.Fuzz(func(t *testing.T, sigma float64) {
		if math.IsNaN(sigma) || math.IsInf(sigma, 0) {
			return
		}
		sigma = math.Mod(math.Abs(sigma), 64)
		kernel := gaussianKernel(sigma)
		if len(kernel) == 0 || len(kernel)%2 == 0 {
			t.Fatalf("kernel length must be positive and odd, got %d", len(kernel))
		}
		sum := 0.0
		for i, weight := range kernel {
			if math.IsNaN(weight) || math.IsInf(weight, 0) || weight < 0 {
				t.Fatalf("invalid kernel weight at %d: %v", i, weight)
			}
			sum += weight
			if math.Abs(weight-kernel[len(kernel)-1-i]) > 1e-12 {
				t.Fatalf("kernel is not symmetric at %d: %g != %g", i, weight, kernel[len(kernel)-1-i])
			}
		}
		if math.Abs(sum-1) > 1e-12 {
			t.Fatalf("kernel weights sum to %.17g, want 1", sum)
		}
	})
}


// FuzzMorphologyRGBAAgainstReference checks the two-pass image implementation
// against a simple per-channel reference on non-zero-origin surfaces.
func FuzzMorphologyRGBAAgainstReference(f *testing.F) {
	f.Add([]byte{10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110, 120, 130, 140, 150, 160}, uint8(1), uint8(1), false)
	f.Add([]byte{255, 0, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100}, uint8(3), uint8(2), true)
	f.Fuzz(func(t *testing.T, data []byte, rxByte, ryByte uint8, dilate bool) {
		if len(data) < 4 || len(data) > 4*8*8 { return }
		pixels := len(data) / 4
		width := 1 + pixels%8
		height := pixels / width
		if height < 1 { height = 1 }
		if width*height*4 > len(data) { return }
		bounds := image.Rect(-3, 5, -3+width, 5+height)
		src, tmp, got := image.NewRGBA(bounds), image.NewRGBA(bounds), image.NewRGBA(bounds)
		copy(src.Pix, data[:width*height*4])
		rx, ry := int(rxByte%uint8(width+1)), int(ryByte%uint8(height+1))
		morphologyRGBA(got, tmp, src, rx, ry, dilate)

		first := make([]uint8, width*height*4)
		want := make([]uint8, width*height*4)
		apply := func(input, output []uint8, length, radius, lineCount int, vertical bool) {
			for line := 0; line < lineCount; line++ {
				for ch := 0; ch < 4; ch++ {
					for pos := 0; pos < length; pos++ {
						left, right := pos-radius, pos+radius
						if !dilate && (left < 0 || right >= length) {
							output[(line*length+pos)*4+ch] = 0
							continue
						}
					if left < 0 { left = 0 }; if right >= length { right = length-1 }
					index := func(p int) int { if vertical { return (p*width+line)*4+ch }; return (line*width+p)*4+ch }
					v := input[index(left)]
					for p := left+1; p <= right; p++ {
						n := input[index(p)]
						if (dilate && n > v) || (!dilate && n < v) { v = n }
					}
					if vertical { output[(pos*width+line)*4+ch] = v } else { output[(line*width+pos)*4+ch] = v }
					}
				}
			}
		}
		apply(src.Pix, first, width, rx, height, false)
		apply(first, want, height, ry, width, true)
		for i := range want { if got.Pix[i] != want[i] { t.Fatalf("morphology mismatch at byte %d: got %d want %d", i, got.Pix[i], want[i]) } }
	})
}

// Consolidated from filter_gaussian_test.go
// Source: filter_gaussian_blur_2d_precision_test.go
func TestGaussianBlurRGBAAnisotropicTwoAxisImpulseMatchesSeparableKernel(t *testing.T) {
	bounds := image.Rect(-4, 7, 5, 16)
	src := image.NewRGBA(bounds)
	centerX, centerY := 0, 11
	src.SetRGBA(centerX, centerY, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	tmp := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)

	const sigmaX, sigmaY = 1.25, 0.75
	gaussianBlurRGBA(dst, tmp, src, sigmaX, sigmaY)
	kx, ky := gaussianKernel(sigmaX), gaussianKernel(sigmaY)
	rx, ry := len(kx)/2, len(ky)/2
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			ix, iy := x-centerX+rx, y-centerY+ry
			want := 0.0
			if ix >= 0 && ix < len(kx) && iy >= 0 && iy < len(ky) {
				want = 255 * kx[ix] * ky[iy]
			}
			got := dst.RGBAAt(x, y)
			wantByte := uint8(math.Round(want))
			difference := int(got.R) - int(wantByte)
			if difference < 0 {
				difference = -difference
			}
			if difference > 1 || got.R != got.G || got.G != got.B || got.R != got.A {
				t.Fatalf("pixel (%d,%d) = %#v, expected near separable impulse value %d", x, y, got, wantByte)
			}
		}
	}
}

// Source: filter_gaussian_blur_color_space_test.go
func TestGaussianBlurColorInterpolationChangesMidpointAsExpected(t *testing.T) {
	bounds := image.Rect(0, 0, 9, 3)
	source := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if x >= 4 {
				source.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
			} else {
				source.SetRGBA(x, y, color.RGBA{A: 255})
			}
		}
	}

	sRGB := image.NewRGBA(bounds)
	sRGBTmp := image.NewRGBA(bounds)
	gaussianBlurRGBA(sRGB, sRGBTmp, source, 1, 0)

	linearInput := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linearInput, source, true)
	linearOutput := image.NewRGBA(bounds)
	linearTmp := image.NewRGBA(bounds)
	gaussianBlurRGBA(linearOutput, linearTmp, linearInput, 1, 0)
	convertFilterSurfaceColorSpace(linearOutput, linearOutput, false)

	sRGBMidpoint := sRGB.RGBAAt(4, 1)
	linearMidpoint := linearOutput.RGBAAt(4, 1)
	if linearMidpoint.R <= sRGBMidpoint.R+20 {
		t.Fatalf("linearRGB midpoint red = %d, sRGB = %d; want visibly brighter linear-light blur", linearMidpoint.R, sRGBMidpoint.R)
	}
	if linearMidpoint.R != linearMidpoint.G || linearMidpoint.G != linearMidpoint.B {
		t.Fatalf("linearRGB midpoint is not neutral gray: %#v", linearMidpoint)
	}
	if linearMidpoint.A != 255 || sRGBMidpoint.A != 255 {
		t.Fatalf("opaque input blur alpha changed: linear=%d sRGB=%d", linearMidpoint.A, sRGBMidpoint.A)
	}
}

// Source: filter_gaussian_blur_conformance_test.go
func TestParseFilterDeviationAttributeDistinguishesOmittedAndEmpty(t *testing.T) {
	for _, tc := range []struct {
		name string
		attrs map[string]string
		wantX, wantY float64
		wantErr bool
	}{
		{name: "omitted defaults to zero"},
		{name: "explicit empty rejected", attrs: map[string]string{"stdDeviation": ""}, wantErr: true},
		{name: "explicit whitespace rejected", attrs: map[string]string{"stdDeviation": " \t"}, wantErr: true},
		{name: "explicit zero retained", attrs: map[string]string{"stdDeviation": "0"}},
		{name: "explicit pair parsed", attrs: map[string]string{"stdDeviation": "1.25 2.5"}, wantX: 1.25, wantY: 2.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, y, err := parseFilterDeviationAttribute(&svgNode{name: "feGaussianBlur", attrs: tc.attrs}, "stdDeviation")
			if (err != nil) != tc.wantErr { t.Fatalf("error = %v, wantErr %v", err, tc.wantErr) }
			if err == nil && (x != tc.wantX || y != tc.wantY) { t.Fatalf("deviation = (%v,%v), want (%v,%v)", x, y, tc.wantX, tc.wantY) }
		})
	}
}

func TestParseFilterDeviationSVGNumberPairs(t *testing.T) {
	tests := []struct {
		name string
		input string
		wantX, wantY float64
		wantErr bool
	}{
		{name: "empty defaults to zero"},
		{name: "single value", input: "2.5", wantX: 2.5, wantY: 2.5},
		{name: "whitespace pair", input: "2 3", wantX: 2, wantY: 3},
		{name: "comma pair", input: "2, 3", wantX: 2, wantY: 3},
		{name: "signed exponent", input: "+2e-1 -0", wantX: 0.2, wantY: 0},
		{name: "negative X", input: "-1 2", wantErr: true},
		{name: "negative Y", input: "1 -2", wantErr: true},
		{name: "missing second value", input: "1,", wantErr: true},
		{name: "extra value", input: "1 2 3", wantErr: true},
		{name: "missing separator", input: "1.2.3", wantErr: true},
		{name: "trailing comma", input: "1 2,", wantErr: true},
		{name: "non-finite", input: "NaN", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y, err := parseFilterDeviation(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseFilterDeviation(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if err == nil && (math.Abs(x-tt.wantX) > 1e-12 || math.Abs(y-tt.wantY) > 1e-12) {
				t.Fatalf("parseFilterDeviation(%q) = (%v,%v), want (%v,%v)", tt.input, x, y, tt.wantX, tt.wantY)
			}
		})
	}
}

func TestGaussianKernelIsNormalizedSymmetricAndFinite(t *testing.T) {
	for _, sigma := range []float64{0, 0.1, 0.5, 1, 2.25, 8} {
		t.Run(fmtFloat(sigma), func(t *testing.T) {
			kernel := gaussianKernel(sigma)
			if len(kernel) == 0 || len(kernel)%2 != 1 {
				t.Fatalf("kernel length = %d, want positive odd length", len(kernel))
			}
			sum := 0.0
			for i, weight := range kernel {
				if math.IsNaN(weight) || math.IsInf(weight, 0) || weight < 0 {
					t.Fatalf("kernel[%d] = %v, want finite nonnegative weight", i, weight)
				}
				sum += weight
				if math.Abs(weight-kernel[len(kernel)-1-i]) > 1e-15 {
					t.Fatalf("kernel is not symmetric at index %d", i)
				}
			}

// TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage isolates
// the SourceGraphic filterRes resampling stage from SVG shape rasterization,
// backdrop capture, and filter primitive compositing. The source surface is
// opaque green except for one known partially covered edge pixel. The
// anisotropic affine map matches the 13x11 DEV-1075 trace at raster (2,2).
// This test documents bilinear propagation only; it does not decide whether
// that reconstruction filter is the normative SVG filterRes sampling rule.
func TestFilterResampleFilterSurfaceToRasterCarriesDeviceEdgeCoverage(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := src.Bounds().Min.Y; y < src.Bounds().Max.Y; y++ {
		for x := src.Bounds().Min.X; x < src.Bounds().Max.X; x++ {
			src.SetRGBA(x, y, color.RGBA{G: 0xff, A: 0xff})
		}
	}
	src.SetRGBA(3, 0, color.RGBA{G: 0x8f, A: 0x8f})

	dst := image.NewRGBA(image.Rect(0, 0, 13, 11))
	space := svgFilterRasterSpace{
		userBounds:   image.Rect(0, 0, 7, 8),
		rasterBounds: image.Rect(0, 0, 13, 11),
		rasterToUser: matrix{
			a: 0,
			b: 12.0 / 13.0,
			c: -12.0 / 11.0,
			d: 12.0 / 11.0,
			e: 7,
			f: -4,
		},
	}
	if err := resampleFilterSurfaceToRaster(dst, src, space); err != nil {
		t.Fatalf("resample SourceGraphic to filterRes raster: %v", err)
	}

	// Raster (2,2) maps to device (4.272727...,1.034965...),
	// or source sample (3.772727...,0.534965...). Its four bilinear
	// weights are approximately 0.105690, 0.359345, 0.121583,
	// and 0.413382. Only the first tap has alpha 143/255, so the
	// resulting premultiplied green and alpha are both 243/255.
	if got, want := dst.RGBAAt(2, 2), (color.RGBA{G: 243, A: 243}); got != want {
		t.Fatalf("filterRes edge sample = %#v, want %#v", got, want)
	}
}
