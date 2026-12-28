package svg2image

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
)

// Consolidated from marker_closed_path_test.go
func TestClosedPathMarkerVerticesIncludeClosingPoint(t *testing.T) {
	paths,err:=parsePath("M1 1 L5 1 L5 5 Z")
	if err!=nil {t.Fatalf("parsePath() error = %v",err)}
	if len(paths)!=1 || !paths[0].closed {t.Fatalf("paths = %#v, want one closed subpath",paths)}
	want:=[]pathPoint{{1,1},{5,1},{5,5},{1,1}}
	if len(paths[0].vertices)!=len(want) {t.Fatalf("vertices = %#v, want %#v",paths[0].vertices,want)}
	for i,p:=range want {if paths[0].vertices[i]!=p {t.Errorf("vertex %d = %#v, want %#v",i,paths[0].vertices[i],p)}}
}

// Consolidated from marker_context_render_test.go
func TestMarkerContextStrokePaintsMarkerGeometry(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="8" orient="auto" refX="0" refY="0">
				<path d="M0 -3 L6 0 L0 3 Z" fill="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="red" marker-end="url(#tip)"/>
	</svg>`)
	opts:=DefaultOptions()
	opts.Width,opts.Height=8,4
	img,err:=Render(src,opts)
	if err!=nil {t.Fatalf("Render() error = %v",err)}
	// (5,2) lies on the triangle diagonal and is intentionally antialiased;
	// sample (4,2), which is strictly inside the marker geometry, instead.
	got:=color.NRGBAModel.Convert(img.At(4,2)).(color.NRGBA)
	if got.R<200 || got.G>30 || got.B>30 || got.A<240 {t.Fatalf("marker context-stroke interior pixel = %#v, want opaque red",got)}
}

// Consolidated from marker_reference_coordinate_test.go
func TestMarkerReferenceCoordinateSupportsSVG2Keywords(t *testing.T) {
	tests := []struct {
		name string
		raw string
		extent float64
		want float64
	}{
		{name:"left",raw:"left",extent:12,want:0},
		{name:"center x",raw:"center",extent:12,want:6},
		{name:"right",raw:"right",extent:12,want:12},
		{name:"top",raw:"top",extent:8,want:0},
		{name:"center y",raw:"center",extent:8,want:4},
		{name:"bottom",raw:"bottom",extent:8,want:8},
		{name:"percentage",raw:"25%",extent:12,want:3},
		{name:"numeric",raw:"2.5",extent:12,want:2.5},
		{name:"px length",raw:"12px",extent:12,want:12},
		{name:"inch length",raw:"1in",extent:12,want:96},
		{name:"centimeter length",raw:"2.54cm",extent:12,want:96},
		{name:"millimeter length",raw:"25.4mm",extent:12,want:96},
		{name:"point length",raw:"72pt",extent:12,want:96},
		{name:"pica length",raw:"6pc",extent:12,want:96},
		{name:"calc mixed length-percentage",raw:"calc(25% + 1px)",extent:12,want:4},
		{name:"min length-percentage",raw:"min(50%, 8px)",extent:12,want:6},
		{name:"calc font-relative length",raw:"calc(1em + 2px)",extent:12,want:18},
		{name:"invalid math fallback",raw:"calc(1px + 2deg)",extent:12,want:7},
		{name:"invalid unit fallback",raw:"1qu",extent:12,want:7},
		{name:"invalid fallback",raw:"invalid",extent:12,want:7},
	}
	for _,tt:=range tests {
		t.Run(tt.name,func(t *testing.T) {
			if got:=markerReferenceCoordinate(tt.raw,tt.extent,7); math.Abs(got-tt.want)>1e-9 {
				t.Fatalf("markerReferenceCoordinate(%q,%v)=%v, want %v",tt.raw,tt.extent,got,tt.want)
			}
		})
	}
}

// Consolidated from marker_reference_viewbox_test.go
func TestMarkerReferenceCoordinatesUseViewBoxCoordinateSystem(t *testing.T) {
    src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
        <defs>
            <marker id="box" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10" viewBox="0 0 100 50" preserveAspectRatio="none" refX="center" refY="50%" orient="0">
                <rect x="0" y="0" width="100" height="50" fill="red"/>
            </marker>
        </defs>
        <path d="M20 10 L30 10" fill="none" stroke="black" marker-end="url(#box)"/>
    </svg>`)
    opts:=DefaultOptions()
    opts.Width,opts.Height=40,20
    img,err:=Render(src,opts)
    if err!=nil { t.Fatalf("Render() error = %v",err) }
    // The mapped 10x10 marker viewport is centered on the endpoint at x=30;
    // x=27 is safely inside the red marker content (x=25..35).
    got:=color.NRGBAModel.Convert(img.At(27,10)).(color.NRGBA)
    if got.R<200 || got.G>30 || got.B>30 || got.A<240 { t.Fatalf("marker pixel = %#v, want opaque red using viewBox-space ref coordinates",got) }
}

// Consolidated from marker_viewbox_test.go
func TestMarkerViewBoxMapsAndClipsViewport(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs>
			<marker id="box" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				viewBox="0 0 2 2" preserveAspectRatio="none" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" fill="none" stroke="black" marker-end="url(#box)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=10,6
	img,err:=Render(src,opts);if err!=nil{t.Fatalf("Render() error = %v",err)}
	inside:=color.NRGBAModel.Convert(img.At(6,3)).(color.NRGBA)
	if inside.R<200 || inside.G>30 || inside.B>30 || inside.A<240 {t.Fatalf("inside marker pixel = %#v, want opaque red",inside)}
	outside:=color.NRGBAModel.Convert(img.At(7,3)).(color.NRGBA)
	if outside.A!=0 {t.Fatalf("outside marker viewport pixel = %#v, want transparent",outside)}
}

// Consolidated from marker_context_paint_test.go
func TestStyleForResolvesMarkerContextPaint(t *testing.T) {
	red:=color.RGBA{R:255,A:255}
	blue:=color.RGBA{B:255,A:255}
	parent:=svgStyle{
		fill:red,
		stroke:blue,
		contextFill:red,
		contextStroke:blue,
	}
	node:=&svgNode{name:"path",namespaceURI:svgNamespaceURI,attrs:map[string]string{"fill":"context-stroke","stroke":"context-fill"}}
	got:=styleFor(node,parent)
	if got.fill!=blue {t.Fatalf("fill=context-stroke resolved to %#v, want %#v",got.fill,blue)}
	if got.stroke!=red {t.Fatalf("stroke=context-fill resolved to %#v, want %#v",got.stroke,red)}
}

func TestStyleForResolvesMarkerContextPaintReferences(t *testing.T) {
	parent:=svgStyle{fillRef:"paint-server-fill",strokeRef:"paint-server-stroke",contextFillRef:"paint-server-fill",contextStrokeRef:"paint-server-stroke"}
	node:=&svgNode{name:"path",attrs:map[string]string{"fill":"context-fill","stroke":"context-stroke"}}
	got:=styleFor(node,parent)
	if got.fillRef!="paint-server-fill" {t.Fatalf("fill reference = %q",got.fillRef)}
	if got.strokeRef!="paint-server-stroke" {t.Fatalf("stroke reference = %q",got.strokeRef)}
}

// Consolidated from marker_invalid_reference_test.go
func TestInvalidMarkerReferencesAreIgnored(t *testing.T) {
	tests := []struct {
		name string
		defs string
		ref  string
	}{
		{
			name: "missing marker",
			ref:  "url(#missing)",
		},
		{
			name: "reference to non-marker element",
			defs: `<linearGradient id="not-a-marker"><stop offset="0" stop-color="red"/></linearGradient>`,
			ref:  "url(#not-a-marker)",
		},
		{
			name: "external document reference is not resolved",
			ref:  "url(other.svg#external-marker)",
		},
		{
			name: "empty fragment reference",
			ref:  "url(#)",
		},
		{
			name: "unterminated URL function",
			ref:  "url(#missing",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs>` + tt.defs + `</defs>
				<path d="M1 2 L6 2" fill="none" stroke="black" marker-end="` + tt.ref + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			if _, err := Render(src, opts); err != nil {
				t.Fatalf("Render() error = %v, want invalid marker reference to be ignored", err)
			}
		})
	}
}

// Consolidated from marker_viewport_percentage_test.go
func TestMarkerViewportDimensionsResolvePercentages(t *testing.T) {
    src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
        <defs>
            <marker id="box" markerUnits="userSpaceOnUse" markerWidth="50%" markerHeight="50%" viewBox="0 0 100 50" preserveAspectRatio="none" orient="0">
                <rect x="0" y="0" width="100" height="50" fill="red"/>
            </marker>
        </defs>
        <path d="M2 10 L10 10" fill="none" stroke="black" marker-end="url(#box)"/>
    </svg>`)
    opts:=DefaultOptions()
    opts.Width,opts.Height=40,20
    img,err:=Render(src,opts)
    if err!=nil { t.Fatalf("Render() error = %v",err) }
    // 50% of the root viewport produces a 20 by 10 marker viewport.
    inside:=color.NRGBAModel.Convert(img.At(15,12)).(color.NRGBA)
    if inside.R<200 || inside.G>30 || inside.B>30 || inside.A<240 { t.Fatalf("inside marker = %#v, want opaque red",inside) }
    outside:=color.NRGBAModel.Convert(img.At(31,12)).(color.NRGBA)
    if outside.A!=0 { t.Fatalf("outside marker viewport = %#v, want transparent",outside) }
}

// Consolidated from marker_auto_start_reverse_render_test.go
func renderMarkerStartOrientationFixture(t *testing.T, orient string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				refX="0" refY="2" orient="` + orient + `">
				<path d="M0 0 L4 2 L0 4 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M3 6 L7 6" fill="none" stroke="none" marker-start="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 12})
	if err != nil {
		t.Fatalf("Render(orient=%q) error = %v", orient, err)
	}
	return append([]byte(nil), img.Pix...)
}

// For a start vertex whose outgoing tangent points along +x, SVG
// auto-start-reverse is equivalent to an explicit 180-degree marker angle.
func TestMarkerAutoStartReverseMatchesExplicitStartAngle(t *testing.T) {
	got := renderMarkerStartOrientationFixture(t, "auto-start-reverse")
	want := renderMarkerStartOrientationFixture(t, "180deg")
	if !bytes.Equal(got, want) {
		t.Fatal("auto-start-reverse start-marker raster differs from explicit 180-degree orientation")
	}
}

// Consolidated from marker_opacity_test.go
func TestMarkerOpacityCompositesOverlappingChildrenOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<marker id="layered" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				refX="0" refY="0" orient="0" opacity="0.5">
				<rect x="0" y="0" width="4" height="4" fill="red"/>
				<rect x="1" y="0" width="3" height="4" fill="blue"/>
			</marker>
		</defs>
		<path d="M2 4 L3 4" fill="none" stroke="black" marker-end="url(#layered)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	overlap := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	single := color.NRGBAModel.Convert(img.At(6, 4)).(color.NRGBA)
	for name, got := range map[string]color.NRGBA{"overlap": overlap, "single child": single} {
		if got.A < 120 || got.A > 136 {
			t.Errorf("%s alpha = %d, want about 128 (marker opacity applied once)", name, got.A)
		}
	}
	if overlap.B < 200 || overlap.R > 30 {
		t.Errorf("overlapping marker child should remain blue: %#v", overlap)
	}
}

// Consolidated marker orientation, geometry, rendering, and context-paint coverage.
func TestMarkerContextFillSurvivesNestedUseInstances(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<path id="context-shape" d="M0 -3 L6 0 L0 3 Z" fill="context-fill"/>
			<g id="nested-instance"><use href="#context-shape"/></g>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="8" orient="auto" refX="0" refY="0">
				<use href="#nested-instance"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="red" stroke="none" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("nested-use marker context-fill pixel = %#v, want opaque red", got)
	}
}

func TestMarkerContextStrokeSurvivesNestedUseInstances(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<path id="context-shape" d="M0 -4 L6 0 L0 4 Z" fill="context-stroke"/>
			<g id="nested-instance"><use href="#context-shape"/></g>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0" markerWidth="8" markerHeight="8" viewBox="-4 -4 8 8">
				<use href="#nested-instance"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="blue" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("nested-use marker context-stroke pixel = %#v, want opaque blue", got)
	}
}


func TestPatternMarkerContextFillSurvivesNestedUseInstances(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" width="2" height="2"><rect width="2" height="2" fill="red"/></pattern>
			<path id="context-shape" d="M0 -1 L3 0 L0 1 Z" fill="context-fill"/>
			<g id="nested-instance"><use href="#context-shape"/></g>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><use href="#nested-instance"/></marker>
		</defs>
		<path d="M1 2 L4 2" fill="url(#paint)" stroke="none" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("nested-use Pattern context-fill pixel = %#v, want opaque red", got)
	}
}

func TestPatternMarkerContextStrokeSurvivesNestedUseInstances(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" width="2" height="2"><rect width="2" height="2" fill="blue"/></pattern>
			<path id="context-shape" d="M0 -1 L3 0 L0 1 Z" fill="context-stroke"/>
			<g id="nested-instance"><use href="#context-shape"/></g>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><use href="#nested-instance"/></marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="url(#paint)" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("nested-use Pattern context-stroke pixel = %#v, want opaque blue", got)
	}
}


func TestUseContextFillUsesComputedUsePaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><rect id="shape" width="2" height="2" fill="context-fill"/></defs>
		<use href="#shape" x="1" y="1" fill="red"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240 {
		t.Fatalf("use context-fill pixel = %#v, want opaque red", got)
	}
}

func TestUseContextStrokeUsesComputedUsePaintThroughNestedUse(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs>
			<path id="shape" d="M0 1 L4 1" fill="none" stroke="context-stroke" stroke-width="2"/>
			<g id="nested"><use href="#shape"/></g>
		</defs>
		<use href="#nested" x="1" y="1" stroke="blue" fill="none"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 6, 4
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 240 || got.R > 10 || got.G > 10 || got.A < 240 {
		t.Fatalf("nested use context-stroke pixel = %#v, want opaque blue", got)
	}
}


func TestUseContextPaintIsIsolatedAcrossSiblingInstances(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><rect id="shape" width="3" height="2" fill="context-fill"/></defs>
		<g>
			<use href="#shape" x="0" y="1" fill="red"/>
			<use href="#shape" x="4" y="1" fill="blue"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	red := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if red.R < 240 || red.G > 10 || red.B > 10 || red.A < 240 {
		t.Fatalf("first use context-fill pixel = %#v, want opaque red", red)
	}
	blue := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if blue.B < 240 || blue.R > 10 || blue.G > 10 || blue.A < 240 {
		t.Fatalf("second use context-fill pixel = %#v, want opaque blue", blue)
	}
}


func TestUseContextFillPreservesGradientPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="context-gradient" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="4" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<rect id="shape" width="4" height="2" fill="context-fill"/>
		</defs>
		<use href="#shape" x="1" y="1" fill="url(#context-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(4, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 {
		t.Fatalf("left context-gradient pixel = %#v, want opaque red-dominant", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Fatalf("right context-gradient pixel = %#v, want opaque blue-dominant", right)
	}
}

func TestUseContextStrokePreservesGradientPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="context-gradient" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="4" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<path id="shape" d="M0 1 L4 1" fill="none" stroke="context-stroke" stroke-width="2"/>
		</defs>
		<use href="#shape" x="1" y="1" stroke="url(#context-gradient)" />
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 {
		t.Fatalf("left context-stroke gradient pixel = %#v, want opaque red-dominant", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Fatalf("right context-stroke gradient pixel = %#v, want opaque blue-dominant", right)
	}
}


func TestUseContextFillObjectBoundingBoxGradientUsesWholeInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="2">
		<defs>
			<linearGradient id="instance-gradient" x1="0%" y1="0%" x2="100%" y2="0%">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="multi-shape">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
		</defs>
		<use href="#multi-shape" fill="url(#instance-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 2
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 {
		t.Fatalf("left instance-context gradient pixel = %#v, want opaque red-dominant", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Fatalf("right instance-context gradient pixel = %#v, want opaque blue-dominant", right)
	}
}


func TestUseContextFillObjectBoundingBoxGradientIncludesReferencedRootTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="2">
		<defs>
			<linearGradient id="transformed-instance-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="transformed-shapes" transform="translate(1 0)">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
		</defs>
		<use href="#transformed-shapes" fill="url(#transformed-instance-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 2
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(2, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(8, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 {
		t.Fatalf("left transformed context pixel = %#v, want opaque red-dominant", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Fatalf("right transformed context pixel = %#v, want opaque blue-dominant", right)
	}
}

func TestUseContextStrokeObjectBoundingBoxGradientUsesWholeInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<linearGradient id="stroke-instance-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="outlined-shapes">
				<rect x="0" y="0" width="2" height="2" fill="none" stroke="context-stroke" stroke-width="1"/>
				<rect x="6" y="0" width="2" height="2" fill="none" stroke="context-stroke" stroke-width="1"/>
			</g>
		</defs>
		<use href="#outlined-shapes" stroke="url(#stroke-instance-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(0, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 200 {
		t.Fatalf("left context-stroke pixel = %#v, want red-dominant stroke", left)
	}
	if right.B <= right.R || right.A < 200 {
		t.Fatalf("right context-stroke pixel = %#v, want blue-dominant stroke", right)
	}
}


func TestNestedUseContextFillEstablishesItsOwnInstanceFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="3">
		<defs>
			<linearGradient id="nested-instance-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="nested-shapes">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="nested-wrapper">
				<use href="#nested-shapes" fill="url(#nested-instance-gradient)"/>
			</g>
		</defs>
		<use href="#nested-wrapper" x="1" y="0" fill="green"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(2, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(8, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 {
		t.Fatalf("left nested context pixel = %#v, want opaque red-dominant", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Fatalf("right nested context pixel = %#v, want opaque blue-dominant", right)
	}
}


func TestNestedUseInheritedContextFillRetainsOuterGradientFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="3">
		<defs>
			<linearGradient id="outer-frame-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="0.25" stop-color="blue"/>
			</linearGradient>
			<g id="nested-pieces">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="outer-instance">
				<rect x="0" y="0" width="2" height="2" fill="none"/>
				<use href="#nested-pieces" x="4" fill="context-fill"/>
			</g>
		</defs>
		<use href="#outer-instance" fill="url(#outer-frame-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	near := color.NRGBAModel.Convert(img.At(4, 1)).(color.NRGBA)
	far := color.NRGBAModel.Convert(img.At(10, 1)).(color.NRGBA)
	if near.R <= near.B || near.A < 240 {
		t.Fatalf("near inherited context pixel = %#v, want red-dominant", near)
	}
	if far.B <= far.R || far.A < 240 {
		t.Fatalf("far inherited context pixel = %#v, want blue-dominant", far)
	}
}


func TestUseContextFillPreservesObjectBoundingBoxPatternPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="3">
		<defs>
			<pattern id="context-pattern" patternUnits="objectBoundingBox"
				patternContentUnits="objectBoundingBox" x="0" y="0"
				width="0.5" height="1">
				<rect x="0" y="0" width="0.25" height="1" fill="red"/>
			</pattern>
			<g id="pattern-context-shapes">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
		</defs>
		<use href="#pattern-context-shapes" fill="url(#context-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R < 200 || left.G > 30 || left.B > 30 || left.A < 240 {
		t.Fatalf("left context Pattern pixel = %#v, want opaque red", left)
	}
	if right.A > 20 {
		t.Fatalf("right context Pattern pixel = %#v, want transparent area outside the shared-frame tile content", right)
	}
}


func TestUseContextStrokePreservesObjectBoundingBoxPatternPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<pattern id="context-stroke-pattern" patternUnits="objectBoundingBox"
				patternContentUnits="objectBoundingBox" x="0" y="0"
				width="0.5" height="1">
				<rect x="0" y="0" width="0.25" height="1" fill="red"/>
			</pattern>
			<g id="pattern-context-strokes">
				<rect x="0" y="1" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
				<rect x="6" y="1" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
			</g>
		</defs>
		<use href="#pattern-context-strokes" stroke="url(#context-stroke-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 0)).(color.NRGBA)
	if left.R < 200 || left.G > 30 || left.B > 30 || left.A < 200 {
		t.Fatalf("left context-stroke Pattern pixel = %#v, want red-dominant stroke", left)
	}
	if right.A > 20 {
		t.Fatalf("right context-stroke Pattern pixel = %#v, want transparent area outside shared-frame tile content", right)
	}
}


func TestUseContextFillUserSpaceGradientUsesUseCoordinateSystem(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="3">
		<defs>
			<linearGradient id="use-user-space-gradient" gradientUnits="userSpaceOnUse"
				x1="1" y1="0" x2="3" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="translated-context-target" transform="translate(4 0)">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
			</g>
		</defs>
		<use href="#translated-context-target" fill="url(#use-user-space-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// The referenced root's translate moves the geometry, but it must not
	// rebase a userSpaceOnUse context paint away from the <use> context.
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("translated context userSpace gradient pixel = %#v, want padded blue", got)
	}
}


func TestUseContextStrokeUserSpaceGradientUsesUseCoordinateSystem(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4">
		<defs>
			<linearGradient id="use-user-space-stroke-gradient" gradientUnits="userSpaceOnUse"
				x1="1" y1="0" x2="3" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="translated-context-stroke-target" transform="translate(4 0)">
				<rect x="0" y="0" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
			</g>
		</defs>
		<use href="#translated-context-stroke-target" stroke="url(#use-user-space-stroke-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 0)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 200 {
		t.Fatalf("translated context userSpace stroke pixel = %#v, want padded blue", got)
	}
}

func TestUseContextFillUserSpacePatternUsesUseCoordinateSystem(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4">
		<defs>
			<pattern id="use-user-space-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="1" y="0" width="2" height="2">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<g id="translated-pattern-target" transform="translate(4 0)">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
			</g>
		</defs>
		<use href="#translated-pattern-target" fill="url(#use-user-space-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("translated context userSpace Pattern pixel = %#v, want red", got)
	}
}

func TestMarkerUnitsStrokeWidthHonorsNonScalingStroke(t *testing.T) {
    src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
        <defs><marker id="tip" orient="0"><path d="M0 -2 L3 0 L0 2 Z" fill="red"/></marker></defs>
        <path d="M2 2.5 L10 2.5" transform="scale(2)" fill="none" stroke="black" stroke-width="2" vector-effect="non-scaling-stroke" marker-end="url(#tip)"/>
        <path d="M2 5 L10 5" transform="scale(2)" fill="none" stroke="black" stroke-width="2" marker-end="url(#tip)"/>
    </svg>`)
    opts:=DefaultOptions();opts.Width,opts.Height=40,20
    img,err:=Render(src,opts)
    if err!=nil { t.Fatalf("Render() error = %v",err) }
    pixel:=func(x,y int) color.NRGBA { return color.NRGBAModel.Convert(img.At(x,y)).(color.NRGBA) }
    if got:=pixel(28,5);got.A!=0 { t.Fatalf("non-scaling marker extended with the element transform: pixel(28,5)=%#v, want transparent",got) }
    if got:=pixel(24,5);got.R<180 || got.G>50 || got.B>50 || got.A<100 { t.Fatalf("non-scaling marker body pixel = %#v, want visible red",got) }
    if got:=pixel(28,10);got.R<180 || got.G>50 || got.B>50 || got.A<100 { t.Fatalf("ordinary marker pixel = %#v, want marker to scale with its referencing element",got) }
}

func TestNonScalingStrokeMarkerIgnoresNonUniformElementScale(t *testing.T) {
    src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30" viewBox="0 0 40 30">
        <defs><marker id="tip" orient="0"><path d="M0 -1 L3 0 L0 1 Z" fill="red"/></marker></defs>
        <path d="M2 3 L10 3" transform="scale(2,3)" fill="none" stroke="black" stroke-width="2" vector-effect="non-scaling-stroke" marker-end="url(#tip)"/>
        <path d="M2 7 L10 7" transform="scale(2,3)" fill="none" stroke="black" stroke-width="2" marker-end="url(#tip)"/>
    </svg>`)
    opts:=DefaultOptions();opts.Width,opts.Height=40,30
    img,err:=Render(src,opts)
    if err!=nil { t.Fatalf("Render() error = %v",err) }
    pixel:=func(x,y int) color.NRGBA { return color.NRGBAModel.Convert(img.At(x,y)).(color.NRGBA) }
    if got:=pixel(22,6);got.A!=0 { t.Fatalf("non-scaling marker was stretched vertically: pixel(22,6)=%#v, want transparent",got) }
    if got:=pixel(22,22);got.R<180 || got.G>50 || got.B>50 || got.A<100 { t.Fatalf("ordinary marker did not inherit non-uniform scale: pixel(22,22)=%#v, want visible red",got) }
}

// SVG marker orient accepts an angle value, including deg, grad, rad and turn.
// Compare full raster output so this exercises parsing, matrix construction,
// marker viewport placement and rasterization together (not just the parser).
func renderMarkerAngleUnitFixture(t *testing.T, orient string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				refX="0" refY="2" orient="` + orient + `">
				<path d="M0 0 L4 2 L0 4 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M3 6 L7 6" fill="none" stroke="none" marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 12})
	if err != nil {
		t.Fatalf("Render(orient=%q) error = %v", orient, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestMarkerOrientEquivalentAngleUnitsRenderIdentically(t *testing.T) {
	reference := renderMarkerAngleUnitFixture(t, "90")
	for _, orient := range []string{"90deg", "100grad", "1.5707963267948966rad", "0.25turn", "0.25TURN"} {
		t.Run(orient, func(t *testing.T) {
			got := renderMarkerAngleUnitFixture(t, orient)
			if !bytes.Equal(got, reference) {
				t.Fatalf("orient=%q produced a different marker raster from 90 degrees", orient)
			}
		})
	}
}

func renderMarkerReferenceCoordinateFixture(t *testing.T, refX, refY string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" refX="` + refX + `" refY="` + refY + `" orient="0">
				<path d="M0 0 L4 2 L0 4 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M6 6 L10 6" fill="none" stroke="none" marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(refX=%q, refY=%q) error = %v", refX, refY, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestMarkerReferenceCoordinateKeywordsAndPercentagesRenderLikeLengths(t *testing.T) {
	tests := []struct {
		name, refX, refY, equivalentX, equivalentY string
	}{
		{name: "center keywords", refX: "center", refY: "center", equivalentX: "2", equivalentY: "2"},
		{name: "left top keywords", refX: "left", refY: "top", equivalentX: "0", equivalentY: "0"},
		{name: "right bottom keywords", refX: "right", refY: "bottom", equivalentX: "4", equivalentY: "4"},
		{name: "percentages", refX: "50%", refY: "50%", equivalentX: "2", equivalentY: "2"},
		{name: "mixed percentage", refX: "25%", refY: "75%", equivalentX: "1", equivalentY: "3"},
		{name: "CSS math length-percentage", refX: "calc(25% + 1px)", refY: "calc(75% + 1px)", equivalentX: "2", equivalentY: "4"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderMarkerReferenceCoordinateFixture(t, tt.refX, tt.refY)
			want := renderMarkerReferenceCoordinateFixture(t, tt.equivalentX, tt.equivalentY)
			if !bytes.Equal(got, want) {
				t.Fatalf("refX/refY %q/%q raster differs from equivalent lengths %q/%q",
					tt.refX, tt.refY, tt.equivalentX, tt.equivalentY)
			}
		})
	}
}

func renderMarkerReferenceNonZeroOriginFixture(t *testing.T, refX, refY string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="10 20 8 4" refX="` + refX + `" refY="` + refY + `" orient="0">
				<path d="M10 20 L18 22 L10 24 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M6 6 L10 6" fill="none" stroke="none" marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(non-zero-origin refX=%q, refY=%q) error = %v", refX, refY, err)
	}
	return append([]byte(nil), img.Pix...)
}

// CSS math percentages are relative to the viewBox extent, then translated
// by its non-zero origin. Compare the raster to the equivalent absolute refs.
func TestMarkerReferenceCSSMathWithNonZeroViewBoxOrigin(t *testing.T) {
	got := renderMarkerReferenceNonZeroOriginFixture(t, "calc(25% + 1px)", "calc(75% + 1px)")
	want := renderMarkerReferenceNonZeroOriginFixture(t, "13", "24")
	if !bytes.Equal(got, want) {
		t.Fatal("CSS math refX/refY with non-zero viewBox origin differs from equivalent absolute user-space coordinates")
	}
}

func renderMarkerReferenceViewBoxFixture(t *testing.T, refX, refY string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 8 4" refX="` + refX + `" refY="` + refY + `" orient="0">
				<path d="M0 0 L8 2 L0 4 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M6 6 L10 6" fill="none" stroke="none" marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(refX=%q, refY=%q) error = %v", refX, refY, err)
	}
	return append([]byte(nil), img.Pix...)
}

// The non-square viewBox is mapped into a square marker viewport using the
// default xMidYMid meet behavior. refX/refY remain in viewBox user units.
func TestMarkerReferenceCoordinatesUseViewBoxUserSpace(t *testing.T) {
	tests := []struct {
		name, refX, refY, equivalentX, equivalentY string
	}{
		{name: "center", refX: "center", refY: "center", equivalentX: "4", equivalentY: "2"},
		{name: "start edges", refX: "left", refY: "top", equivalentX: "0", equivalentY: "0"},
		{name: "end edges", refX: "right", refY: "bottom", equivalentX: "8", equivalentY: "4"},
		{name: "percentages", refX: "25%", refY: "75%", equivalentX: "2", equivalentY: "3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderMarkerReferenceViewBoxFixture(t, tt.refX, tt.refY)
			want := renderMarkerReferenceViewBoxFixture(t, tt.equivalentX, tt.equivalentY)
			if !bytes.Equal(got, want) {
				t.Fatalf("viewBox reference %q/%q differs from numeric user-space coordinates %q/%q",
					tt.refX, tt.refY, tt.equivalentX, tt.equivalentY)
			}
		})
	}
}

func TestMarkerEndAutoOrientationRendersReferencedGeometry(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,4
	img,err:=Render(src,opts);if err!=nil{t.Fatalf("Render() error = %v",err)}
	got:=color.NRGBAModel.Convert(img.At(5,2)).(color.NRGBA)
	if got.R<180 || got.G>50 || got.B>50 || got.A<100 {t.Fatalf("marker tip pixel = %#v, want visible red marker geometry",got)}
}

func TestMarkerStartAutoStartReversePointsAgainstPathDirection(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto-start-reverse" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="black" marker-start="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// auto-start-reverse rotates the Marker viewport together with its
	// content. Row y=2 lies outside that rotated viewport; sample y=1 instead.
	got := color.NRGBAModel.Convert(img.At(0, 1)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("auto-start-reverse marker pixel = %#v, want visible red marker extending before the path start", got)
	}
}

func TestMarkerMidRendersAtIntermediatePathVertex(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4" viewBox="0 0 9 4">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 0 L3 1.5 L0 3 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2 L7 2" fill="none" stroke="black" marker-mid="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 9, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// Sample the broad interior of the marker, away from its clipped tip
	// and from the host path's horizontal stroke.
	got := color.NRGBAModel.Convert(img.At(5, 3)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("marker-mid interior pixel = %#v, want visible red marker at the intermediate vertex", got)
	}
}

func TestMarkerEndOnClosedPathRendersAlongClosingSegment(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 14 14">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M5 5 L9 5 L9 9 Z" fill="none" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 14
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// The closing segment points northwest; sample inside the rotated marker body.
	got := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("closed-path marker-end pixel = %#v, want visible red marker along closing segment", got)
	}
}

func TestMarkerStartOnClosedPathRendersBeforeFirstVertex(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 14 14">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto-start-reverse" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M5 5 L9 5 L9 9 Z" fill="none" stroke="black" marker-start="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 14
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// auto-start-reverse rotates the Marker viewport as well as its content.
	// Sample inside the rotated viewport; the lower row is correctly clipped.
	got := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("closed-path marker-start pixel = %#v, want visible red marker before first vertex", got)
	}
}

func TestMarkerMidOnClosedPathSkipsFirstAndLastVertices(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 14 14">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M5 5 L9 5 L9 9 Z" fill="none" stroke="black" marker-mid="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 14
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(7, 4)).(color.NRGBA)
	if got.R > 50 && got.G < 50 && got.B < 50 && got.A > 100 {
		t.Fatalf("closed-path marker-mid unexpectedly painted at the coincident first/last vertex: %#v", got)
	}
}

func TestMarkersStartAndEndOnlyAtPathDataExtremes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="8" viewBox="0 0 24 8">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto-start-reverse" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M2 3 L6 3 M14 3 L18 3" fill="none" stroke="black"
			marker-start="url(#tip)" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	isRed := func(x, y int) bool {
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return got.R > 180 && got.G < 50 && got.B < 50 && got.A > 100
	}
	// Sample inside each marker body rather than at its narrowing tip; the
	// original edge samples were only partially covered by antialiasing.
	if !isRed(1, 2) {
		t.Fatal("marker-start missing at the first subpath's first vertex")
	}
	if isRed(12, 3) {
		t.Fatal("marker-start incorrectly rendered at the second subpath's first vertex")
	}
	if isRed(8, 3) {
		t.Fatal("marker-end incorrectly rendered at the first subpath's last vertex")
	}
	if !isRed(18, 2) {
		t.Fatal("marker-end missing at the final subpath's last vertex")
	}
}

func TestPolygonMarkerEndUsesClosingVertex(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 14 14">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<polygon points="5,5 9,5 9,9" fill="none" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 14
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("polygon marker-end pixel = %#v, want visible red marker at the closing first vertex", got)
	}
}

func TestPathSubpathPreservesCommandVertices(t *testing.T) {
	paths,err:=parsePathWithTolerance("M0 0 C0 10 10 10 10 0 L20 0",0.05)
	if err!=nil {t.Fatalf("parsePathWithTolerance() error = %v",err)}
	if len(paths)!=1 {t.Fatalf("got %d subpaths, want 1",len(paths))}
	if got,want:=len(paths[0].points),len(paths[0].vertices);got<=want {t.Fatalf("flattened points = %d, command vertices = %d; want curve subdivision",got,want)}
	want:=[]pathPoint{{0,0},{10,0},{20,0}}
	if len(paths[0].vertices)!=len(want) {t.Fatalf("vertices = %#v, want %#v",paths[0].vertices,want)}
	for i,p:=range want {if paths[0].vertices[i]!=p {t.Errorf("vertex %d = %#v, want %#v",i,paths[0].vertices[i],p)}}
}

func TestMarkerAutoOrientationUsesJoinBisector(t *testing.T) {
	points:=[]pathPoint{{0,0},{10,0},{10,10}}
	got:=markerOrientation("auto",points,nil,nil,1,false,1)
	if math.Abs(got-45)>1e-9 {t.Fatalf("join orientation = %v degrees, want 45",got)}
	start:=markerOrientation("auto",points,nil,nil,0,false,0)
	end:=markerOrientation("auto",points,nil,nil,2,false,2)
	if math.Abs(start)>1e-9 || math.Abs(end-90)>1e-9 {t.Fatalf("endpoint orientations = (%v,%v), want (0,90)",start,end)}
	reversed:=markerOrientation("auto-start-reverse",points,nil,nil,0,false,0)
	if math.Abs(reversed-180)>1e-9 {t.Fatalf("auto-start-reverse = %v degrees, want 180",reversed)}
}

func TestMarkerAutoOrientationUsesCurveEndpointTangents(t *testing.T) {
	paths,err:=parsePath("M0 0 C0 10 10 10 10 0")
	if err!=nil {t.Fatal(err)}
	sub:=paths[0]
	start:=markerOrientation("auto",sub.vertices,sub.incoming,sub.outgoing,0,false,0)
	end:=markerOrientation("auto",sub.vertices,sub.incoming,sub.outgoing,1,false,2)
	if math.Abs(start-90)>1e-9 {t.Fatalf("curve start angle = %v, want 90",start)}
	if math.Abs(end+90)>1e-9 {t.Fatalf("curve end angle = %v, want -90",end)}
}

func TestMarkerMidUsesCurveAndLineTangents(t *testing.T) {
	paths,err:=parsePath("M0 0 C0 10 10 10 10 0 L20 0")
	if err!=nil {t.Fatal(err)}
	sub:=paths[0]
	got:=markerOrientation("auto",sub.vertices,sub.incoming,sub.outgoing,1,false,1)
	if math.Abs(got+45)>1e-9 {t.Fatalf("curve/line join angle = %v, want -45",got)}
}

func TestMarkerMidClosedPathStartUsesClosingAndOutgoingTangents(t *testing.T) {
	paths, err := parsePath("M1 1 L5 1 L5 5 Z")
	if err != nil {
		t.Fatalf("parsePath() error = %v", err)
	}
	if len(paths) != 1 || !paths[0].closed {
		t.Fatalf("parsed subpaths = %#v, want one closed subpath", paths)
	}
	sub := paths[0]
	got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, 0, true, 1)
	want := -67.5
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("closed-path start marker angle = %v degrees, want %v", got, want)
	}
}

func TestMarkerEndClosedPathUsesClosingSegmentTangent(t *testing.T) {
	paths, err := parsePath("M1 1 L5 1 L5 5 Z")
	if err != nil {
		t.Fatalf("parsePath() error = %v", err)
	}
	if len(paths) != 1 || !paths[0].closed {
		t.Fatalf("parsed subpaths = %#v, want one closed subpath", paths)
	}
	sub := paths[0]
	last := len(sub.vertices) - 1
	got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, last, true, 2)
	want := -67.5
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("closed-path end marker angle = %v degrees, want %v", got, want)
	}
}

func TestMarkerStartClosedPathUsesFirstSegmentTangent(t *testing.T) {
	paths, err := parsePath("M1 1 L5 1 L5 5 Z")
	if err != nil {
		t.Fatalf("parsePath() error = %v", err)
	}
	if len(paths) != 1 || !paths[0].closed {
		t.Fatalf("parsed subpaths = %#v, want one closed subpath", paths)
	}
	sub := paths[0]
	got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, 0, true, 0)
	if math.Abs(got+67.5) > 1e-9 {
		t.Fatalf("closed-path start marker angle = %v degrees, want -67.5 from closing/first-segment bisector", got)
	}
	reversed := markerOrientation("auto-start-reverse", sub.vertices, sub.incoming, sub.outgoing, 0, true, 0)
	if math.Abs(reversed-112.5) > 1e-9 {
		t.Fatalf("closed-path auto-start-reverse angle = %v degrees, want 112.5", reversed)
	}
}


func TestParseMarkerAngleSupportsSVGAngleUnits(t *testing.T) {
	tests := []struct {
		name string
		raw string
		want float64
	}{
		{name: "unitless degrees", raw: "45", want: 45},
		{name: "degrees", raw: "90deg", want: 90},
		{name: "gradians", raw: "100grad", want: 90},
		{name: "radians", raw: "1.5707963267948966rad", want: 90},
		{name: "turns", raw: "0.25turn", want: 90},
		{name: "case insensitive unit", raw: "0.5TURN", want: 180},
		{name: "negative radians", raw: "-3.141592653589793rad", want: -180},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseMarkerAngle(tt.raw); math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("parseMarkerAngle(%q) = %v, want %v", tt.raw, got, tt.want)
			}
		})
	}
}

func TestParseMarkerAngleRejectsInvalidAndNonFiniteValues(t *testing.T) {
	for _, raw := range []string{"", "auto", "12foo", "NaN", "Inf", "1e999deg", "90 deg", "1 rad", "0.5 turn", "100 grad"} {
		if got := parseMarkerAngle(raw); got != 0 {
			t.Errorf("parseMarkerAngle(%q) = %v, want 0 for invalid angle", raw, got)
		}
	}
}


func TestPathSubpathPreservesZeroLengthSegmentVertices(t *testing.T) {
	paths, err := parsePath("M0 0 L10 0 L10 0 L20 0")
	if err != nil { t.Fatalf("parsePath() error = %v", err) }
	if len(paths) != 1 { t.Fatalf("got %d subpaths, want 1", len(paths)) }
	sub := paths[0]
	want := []pathPoint{{0,0},{10,0},{10,0},{20,0}}
	if len(sub.vertices) != len(want) { t.Fatalf("vertices = %#v, want %#v", sub.vertices, want) }
	for i, point := range want {
		if sub.vertices[i] != point { t.Errorf("vertex %d = %#v, want %#v", i, sub.vertices[i], point) }
	}
	got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, 2, false, 1)
	if math.Abs(got) > 1e-9 { t.Fatalf("zero-length segment marker angle = %v, want 0 degrees", got) }
}

func TestPathSubpathPreservesZeroLengthClosingVertex(t *testing.T) {
	paths, err := parsePath("M0 0 L10 0 L0 0 Z")
	if err != nil { t.Fatalf("parsePath() error = %v", err) }
	sub := paths[0]
	if len(sub.vertices) != 4 || sub.vertices[2] != (pathPoint{0,0}) || sub.vertices[3] != (pathPoint{0,0}) {
		t.Fatalf("vertices = %#v, want explicit return vertex and zero-length close vertex", sub.vertices)
	}
}


// L419 — SVG 2 zero-length segment marker orientation inherits the nearest
// non-zero segment tangents, including runs of consecutive zero-length segments.
func TestMarkerAutoOrientationAcrossZeroLengthSegmentRuns(t *testing.T) {
	tests := []struct {
		name, d string
		index int
		want float64
	}{
		{name: "leading zero inherits following tangent", d: "M0 0 L0 0 L10 0", index: 1, want: 0},
		{name: "trailing zero inherits preceding tangent", d: "M0 0 L10 0 L10 0", index: 2, want: 0},
		{name: "single zero between perpendicular segments", d: "M0 0 L10 0 L10 0 L10 10", index: 2, want: 45},
		{name: "consecutive zeros share nearest tangents", d: "M0 0 L10 0 L10 0 L10 0 L10 10", index: 2, want: 45},
		{name: "second consecutive zero shares nearest tangents", d: "M0 0 L10 0 L10 0 L10 0 L10 10", index: 3, want: 45},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := parsePath(tt.d)
			if err != nil { t.Fatalf("parsePath(%q): %v", tt.d, err) }
			if len(paths) != 1 { t.Fatalf("got %d subpaths, want 1", len(paths)) }
			sub := paths[0]
			got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, tt.index, sub.closed, 1)
			if math.Abs(got-tt.want) > 1e-9 { t.Fatalf("marker angle = %v, want %v", got, tt.want) }
		})
	}
}

func TestMarkerAutoOrientationUsesPositiveXAxisForAllZeroPath(t *testing.T) {
	paths, err := parsePath("M4 4 L4 4 L4 4")
	if err != nil { t.Fatal(err) }
	sub := paths[0]
	for _, index := range []int{0, 1, 2} {
		if got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, index, sub.closed, 1); math.Abs(got) > 1e-9 {
			t.Errorf("all-zero path marker at vertex %d angle = %v, want positive X (0 degrees)", index, got)
		}
	}
}


// L420 — SVG 2 requires marker-mid at vertices created by zero-length
// segments and at intermediate moveto-only subpaths.
func TestMarkerMidRendersAtZeroLengthSegmentVertex(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="5" viewBox="0 0 10 5">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 0 L3 1.5 L0 3 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2 L4 2 L7 2" fill="none" stroke="black" marker-mid="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 5
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// The repeated vertex is at (4,2). Sample inside the marker body,
	// rather than on the narrow forward tip at the clipped viewport edge.
	got := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("zero-length marker-mid interior pixel = %#v, want visible red marker at repeated vertex", got)
	}
}

func TestMarkerMidRendersAtIntermediateMovetoOnlySubpath(t *testing.T) {
	// Keep the marker geometry inside its default clipped viewport so this
	// assertion measures marker-mid placement, not viewport-edge coverage.
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="5" viewBox="0 0 10 5">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 0 L3 1.5 L0 3 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M1 2 M4 2 M7 2" fill="none" stroke="black" marker-mid="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 5
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("moveto-only marker-mid pixel = %#v, want visible red marker at intermediate moveto vertex", got)
	}
}


// L421 — marker-start and marker-end attach to the first and last vertices
// of the complete path data, even when those vertices are moveto-only
// single-point subpaths.
func TestMarkerStartAndEndRenderOnSinglePointBoundarySubpaths(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="5" viewBox="0 0 14 5">
		<defs>
			<marker id="startTip" markerUnits="userSpaceOnUse" orient="auto-start-reverse" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
			<marker id="endTip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="blue"/>
			</marker>
		</defs>
		<path d="M5 2 M9 2" fill="none" stroke="black"
			marker-start="url(#startTip)" marker-end="url(#endTip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 5
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	isColor := func(x, y int, wantRed bool) bool {
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if wantRed { return got.R > 180 && got.G < 50 && got.B < 50 && got.A > 100 }
		return got.B > 180 && got.R < 50 && got.G < 50 && got.A > 100
	}
	// Both original samples landed on the triangle's sloped edge at the
	// pixel center and could report partial or zero antialias coverage.
	// These samples are safely inside the left- and right-facing markers.
	if !isColor(4, 2, true) {
		t.Fatalf("marker-start missing from first single-point subpath; pixel = %#v", color.NRGBAModel.Convert(img.At(4, 2)))
	}
	if !isColor(9, 2, false) {
		t.Fatalf("marker-end missing from last single-point subpath; pixel = %#v", color.NRGBAModel.Convert(img.At(9, 2)))
	}
}


// L422 — a zero-length closepath segment still contributes the closing
// vertex to marker placement; the coincident vertex before it remains a
// marker-mid position, while the explicit closing vertex is marker-end.
func TestMarkersRenderAtVerticesAroundZeroLengthClosingSegment(t *testing.T) {
	for _, tt := range []struct {
		name, attribute string
	}{
		{name: "mid at repeated pre-close vertex", attribute: "marker-mid"},
		{name: "end at explicit close vertex", attribute: "marker-end"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5" viewBox="0 0 8 5">
				<defs>
					<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="0">
						<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
					</marker>
				</defs>
				<path d="M1 2 L6 2 L1 2 Z" fill="none" stroke="black" ` + tt.attribute + `="url(#tip)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 5
			img, err := Render(src, opts)
			if err != nil { t.Fatalf("Render() error = %v", err) }
			// The sample is near the marker reference point, safely inside the triangle body; the old x=3 sample was close to its narrowing tip and only partially covered.
			got := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
			if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
				t.Fatalf("%s pixel = %#v, want visible red marker at coincident closing vertex", tt.attribute, got)
			}
		})
	}
}


// L423 — coincident marker positions are painted in marker-start,
// marker-mid, marker-end order, leaving marker-end visually on top.
func TestCoincidentStartMidEndMarkersUseSVGPaintOrder(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5" viewBox="0 0 8 5">
		<defs>
			<marker id="start" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="red"/></marker>
			<marker id="mid" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="green"/></marker>
			<marker id="end" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="blue"/></marker>
		</defs>
		<path d="M2 2 L2 2 L2 2" fill="none" stroke="black"
			marker-start="url(#start)" marker-mid="url(#mid)" marker-end="url(#end)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 5
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	// Sample well inside the shared marker body, not at the triangle tip:
	// the tip is an antialiased edge whose low alpha says nothing about which
	// coincident marker role was painted last.
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 180 || got.R > 50 || got.G > 50 || got.A < 240 {
		t.Fatalf("coincident marker interior pixel = %#v, want opaque blue marker-end painted over start and mid", got)
	}
}


// L424 — closed-path endpoint markers use the wrapped closing and opening
// tangents, including when the closepath segment has zero length.
func TestClosedPathMarkerOrientationWrapsAcrossZeroLengthClose(t *testing.T) {
	tests := []struct {
		name, d, orient string
		index, position int
		want float64
	}{
		{name: "start uses incoming close and outgoing first segment", d: "M0 0 L10 0 L0 0 Z", orient: "auto", index: 0, position: 0, want: 180},
		{name: "end uses incoming close and outgoing first segment", d: "M0 0 L10 0 L0 0 Z", orient: "auto", index: 3, position: 2, want: 180},
		{name: "auto-start-reverse reverses start tangent", d: "M0 0 L10 0 L0 0 Z", orient: "auto-start-reverse", index: 0, position: 0, want: 360},
		{name: "non-degenerate closed corner bisects wrapped tangents", d: "M0 0 L10 0 L10 10 Z", orient: "auto", index: 0, position: 0, want: -67.5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := parsePath(tt.d)
			if err != nil { t.Fatalf("parsePath(%q): %v", tt.d, err) }
			if len(paths) != 1 { t.Fatalf("got %d subpaths, want 1", len(paths)) }
			sub := paths[0]
			got := markerOrientation(tt.orient, sub.vertices, sub.incoming, sub.outgoing, tt.index, sub.closed, tt.position)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("markerOrientation(%q, vertex %d) = %v, want %v; vertices=%#v incoming=%#v outgoing=%#v", tt.orient, tt.index, got, tt.want, sub.vertices, sub.incoming, sub.outgoing)
			}
		})
	}
}


// L427 — a closed endpoint may have analytic points but no tangent arrays
// (for example, basic shapes that use the geometric fallback).
func TestClosedMarkerOrientationWithMissingOutgoingTangentsDoesNotPanic(t *testing.T) {
	points := []pathPoint{{x: 0, y: 0}, {x: 10, y: 0}, {x: 10, y: 0}}
	if got := markerOrientation("auto", points, nil, nil, 2, true, 2); math.Abs(got) > 1e-9 {
		t.Fatalf("closed marker-end angle with missing tangents = %v, want 0 degrees", got)
	}
}


// L425 — closed paths made entirely of zero-length line or curve segments
// have no defined tangent and use the positive X-axis fallback.
func TestClosedAllZeroLengthPathMarkerOrientationFallback(t *testing.T) {
	for _, d := range []string{
		"M4 4 L4 4 Z",
		"M4 4 C4 4 4 4 4 4 Z",
		"M4 4 Q4 4 4 4 Z",
		"M4 4 A0 0 0 0 1 4 4 Z",
	} {
		t.Run(d, func(t *testing.T) {
			paths, err := parsePath(d)
			if err != nil { t.Fatalf("parsePath(%q): %v", d, err) }
			if len(paths) != 1 || !paths[0].closed { t.Fatalf("paths = %#v, want one closed subpath", paths) }
			sub := paths[0]
			for index := range sub.vertices {
				if got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, index, sub.closed, 1); math.Abs(got) > 1e-9 {
					t.Errorf("auto marker angle at vertex %d = %v, want positive X fallback", index, got)
				}
			}
			if got := markerOrientation("auto-start-reverse", sub.vertices, sub.incoming, sub.outgoing, 0, sub.closed, 0); math.Abs(got-180) > 1e-9 {
				t.Errorf("auto-start-reverse angle = %v, want 180 degrees", got)
			}
		})
	}
}


// L426 — closed paths with a zero-length segment at the beginning inherit
// the closing tangent across the subpath boundary when computing auto angles.
func TestClosedPathMarkerOrientationWrapsAcrossLeadingZeroLengthSegment(t *testing.T) {
	paths, err := parsePath("M0 0 L0 0 L10 0 L10 10 Z")
	if err != nil {
		t.Fatalf("parsePath() error = %v", err)
	}
	if len(paths) != 1 || !paths[0].closed {
		t.Fatalf("paths = %#v, want one closed subpath", paths)
	}
	sub := paths[0]
	tests := []struct {
		name     string
		index    int
		position int
		orient   string
		want     float64
	}{
		{name: "first vertex wraps incoming closing tangent", index: 0, position: 0, orient: "auto", want: -67.5},
		{name: "leading zero vertex inherits closing tangent", index: 1, position: 1, orient: "auto", want: -67.5},
		{name: "auto-start-reverse reverses wrapped start angle", index: 0, position: 0, orient: "auto-start-reverse", want: 112.5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := markerOrientation(tt.orient, sub.vertices, sub.incoming, sub.outgoing, tt.index, sub.closed, tt.position)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("markerOrientation(%q, vertex %d) = %v, want %v; vertices=%#v incoming=%#v outgoing=%#v",
					tt.orient, tt.index, got, tt.want, sub.vertices, sub.incoming, sub.outgoing)
			}
		})
	}
}


// L427 — consecutive leading zero-length segments on a closed path all
// inherit the same wrapped closing tangent without changing vertex identity.
func TestClosedPathMarkerOrientationAcrossConsecutiveLeadingZeroLengthSegments(t *testing.T) {
	paths, err := parsePath("M0 0 L0 0 L0 0 L10 0 L10 10 Z")
	if err != nil {
		t.Fatalf("parsePath() error = %v", err)
	}
	if len(paths) != 1 || !paths[0].closed {
		t.Fatalf("paths = %#v, want one closed subpath", paths)
	}
	sub := paths[0]
	for _, index := range []int{0, 1, 2} {
		got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, index, sub.closed, index)
		if math.Abs(got+67.5) > 1e-9 {
			t.Errorf("auto marker angle at leading vertex %d = %v, want -67.5 degrees from wrapped closing tangent", index, got)
		}
	}
}


// L428 — trailing and interior zero-length runs in closed paths inherit
// the nearest non-zero incoming/outgoing directions without crossing paths.
func TestClosedPathMarkerOrientationAcrossTrailingAndInteriorZeroLengthRuns(t *testing.T) {
	tests := []struct {
		name  string
		d     string
		index int
		want  float64
	}{
		{name: "trailing zero vertex wraps to closing segment", d: "M0 0 L10 0 L10 10 L10 10 Z", index: 3, want: 157.5},
		{name: "first vertex in interior zero run", d: "M0 0 L10 0 L10 0 L10 0 L10 10 Z", index: 2, want: 45},
		{name: "second vertex in interior zero run", d: "M0 0 L10 0 L10 0 L10 0 L10 10 Z", index: 3, want: 45},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := parsePath(tt.d)
			if err != nil {
				t.Fatalf("parsePath(%q) error = %v", tt.d, err)
			}
			if len(paths) != 1 || !paths[0].closed {
				t.Fatalf("paths = %#v, want one closed subpath", paths)
			}
			sub := paths[0]
			got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, tt.index, sub.closed, 1)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("marker angle at vertex %d = %v, want %v; vertices=%#v incoming=%#v outgoing=%#v",
					tt.index, got, tt.want, sub.vertices, sub.incoming, sub.outgoing)
			}
		})
	}
}

// L430 — a closed subpath without a following moveto takes its outgoing
// marker tangent from the first non-zero segment of the continuation.
func TestClosedPathMarkerOrientationUsesImplicitFollowingSubpathDirection(t *testing.T) {
	tests := []struct {
		name  string
		d     string
		index int
		want  float64
	}{
		{name: "closed start vertex", d: "M0 0 L10 0 Z L10 10", index: 0, want: 112.5},
		{name: "closed endpoint vertex", d: "M0 0 L10 0 Z L10 10", index: 2, want: 112.5},
		{name: "skip zero-length continuation segment", d: "M0 0 L10 0 Z L0 0 L10 10", index: 0, want: 112.5},
		{name: "explicit moveto prevents tangent carry", d: "M0 0 L10 0 Z M0 0 L10 10", index: 0, want: 180},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := parsePath(tt.d)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tt.d, err)
			}
			if len(paths) != 2 || !paths[0].closed {
				t.Fatalf("paths = %#v, want closed subpath followed by continuation", paths)
			}
			got := markerOrientation("auto", paths[0].vertices, paths[0].incoming, paths[0].outgoing, tt.index, paths[0].closed, 1)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("closed-subpath marker angle at vertex %d = %v, want %v; outgoing=%#v next=%#v",
					tt.index, got, tt.want, paths[0].outgoing, paths[1].outgoing)
			}
		})
	}
}

func renderClosedContinuationMarkerStartFixture(t *testing.T, pathData, orient string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" refX="0" refY="2" orient="` + orient + `">
				<path d="M0 0 L4 2 L0 4 Z" fill="red"/>
			</marker>
		</defs>
		<path d="` + pathData + `" fill="none" stroke="none" marker-start="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 12})
	if err != nil {
		t.Fatalf("Render(path=%q orient=%q): %v", pathData, orient, err)
	}
	return append([]byte(nil), img.Pix...)
}


func TestClosedContinuationMarkerStartReverseMatchesExplicitOrientation(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		autoAngle   string
		reverseAngle string
	}{
		{name: "implicit continuation", path: "M3 6 L7 6 Z L7 10", autoAngle: "112.5deg", reverseAngle: "292.5deg"},
		{name: "skip zero-length continuation", path: "M3 6 L7 6 Z L3 6 L7 10", autoAngle: "112.5deg", reverseAngle: "292.5deg"},
		{name: "explicit moveto isolates closed subpath", path: "M3 6 L7 6 Z M3 6 L7 10", autoAngle: "180deg", reverseAngle: "0deg"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderClosedContinuationMarkerStartFixture(t, tt.path, "auto-start-reverse")
			want := renderClosedContinuationMarkerStartFixture(t, tt.path, tt.reverseAngle)
			if !bytes.Equal(got, want) {
				t.Fatalf("auto-start-reverse marker raster differs from explicit %s orientation (auto=%s)", tt.reverseAngle, tt.autoAngle)
			}
		})
	}
}

func TestClosedContinuationMarkerStartMatchesExplicitOrientation(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		autoAngle  string
	}{
		{name: "implicit continuation", path: "M3 6 L7 6 Z L7 10", autoAngle: "112.5deg"},
		{name: "skip zero-length continuation", path: "M3 6 L7 6 Z L3 6 L7 10", autoAngle: "112.5deg"},
		{name: "explicit moveto isolates closed subpath", path: "M3 6 L7 6 Z M3 6 L7 10", autoAngle: "180deg"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderClosedContinuationMarkerStartFixture(t, tt.path, "auto")
			want := renderClosedContinuationMarkerStartFixture(t, tt.path, tt.autoAngle)
			if !bytes.Equal(got, want) {
				t.Fatalf("auto marker raster differs from explicit %s orientation", tt.autoAngle)
			}
		})
	}
}

// L431 — the first segment of an implicit continuation may be a curve;
// zero-length curve segments must not hide the first usable outgoing tangent.
func TestClosedPathMarkerOrientationUsesFollowingCurveTangent(t *testing.T) {
	tests := []struct {
		name  string
		d     string
		index int
		want  float64
	}{
		{name: "cubic continuation", d: "M0 0 L10 0 Z C0 10 10 10 10 0", index: 0, want: 135},
		{name: "quadratic continuation", d: "M0 0 L10 0 Z Q0 10 10 0", index: 2, want: 135},
		{name: "zero-length quadratic before cubic", d: "M0 0 L10 0 Z Q0 0 0 0 C0 10 10 10 10 0", index: 0, want: 135},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := parsePath(tt.d)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tt.d, err)
			}
			if len(paths) != 2 || !paths[0].closed {
				t.Fatalf("paths = %#v, want a closed subpath and its implicit continuation", paths)
			}
			sub := paths[0]
			got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, tt.index, sub.closed, 1)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("closed-path marker angle at vertex %d = %v, want %v; closed outgoing=%#v continuation outgoing=%#v",
					tt.index, got, tt.want, sub.outgoing, paths[1].outgoing)
			}
			if len(sub.outgoing) == 0 || sub.outgoing[0] == (pathPoint{}) {
				t.Errorf("closed subpath outgoing start tangent = %#v, want continuation tangent", sub.outgoing)
			}
		})
	}
}

func TestClosedPathMarkerOrientationChainsImplicitContinuations(t *testing.T) {
	paths, err := parsePath("M0 0 L10 0 Z L10 10 Z L20 10")
	if err != nil {
		t.Fatalf("parsePath(): %v", err)
	}
	if len(paths) != 3 || !paths[0].closed || !paths[1].closed {
		t.Fatalf("paths = %#v, want two closed subpaths followed by an open continuation", paths)
	}
	if got, want := paths[0].outgoing[0], (pathPoint{10, 10}); got != want {
		t.Errorf("first closed subpath outgoing tangent = %#v, want first continuation segment %#v", got, want)
	}
	if got, want := paths[1].outgoing[0], (pathPoint{20, 10}); got != want {
		t.Errorf("second closed subpath outgoing tangent = %#v, want second continuation segment %#v", got, want)
	}
}


func TestMarkerOrientationUsesIncomingFallbackOnlyForExactReversal(t *testing.T) {
	tests := []struct {
		name     string
		outgoing pathPoint
		want     float64
	}{
		{name: "exact reversal uses incoming direction", outgoing: pathPoint{-1, 0}, want: 0},
		{name: "near reversal above axis keeps bisector", outgoing: pathPoint{-1, 1e-13}, want: 90},
		{name: "near reversal below axis keeps bisector", outgoing: pathPoint{-1, -1e-13}, want: -90},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			points := []pathPoint{{0, 0}, {1, 0}, {0, 1e-13}}
			incoming := []pathPoint{{}, {1, 0}, {}}
			outgoing := []pathPoint{{}, tt.outgoing, {}}
			got := markerOrientation("auto", points, incoming, outgoing, 1, false, 1)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("marker angle = %.15g, want %.15g", got, tt.want)
			}
		})
	}
	paths, err := parsePath("M0 0 L1 0 L0 0.0000000000001")
	if err != nil {
		t.Fatalf("parsePath near-reversal geometry: %v", err)
	}
	sub := paths[0]
	got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, 1, false, 1)
	if math.Abs(got-90) > 1e-9 {
		t.Errorf("parsed near-reversal marker angle = %.15g, want 90", got)
	}
}

// L433 — marker-mid applies to every interior vertex in the complete path
// data, including subpath boundaries and both ends of an intermediate
// closed subpath, but not to the first or final vertex.
func TestMarkerMidTargetsInteriorVerticesAcrossMixedSubpaths(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="5" viewBox="0 0 16 5">
		<defs>
			<marker id="mid" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M1 2 L3 2 M6 2 L8 2 Z M11 2 L13 2"
			fill="none" stroke="none" marker-mid="url(#mid)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 5
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	isRed := func(x, y int) bool {
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return got.R > 180 && got.G < 50 && got.B < 50 && got.A > 100
	}
	for _, x := range []int{4, 7, 12} {
		if !isRed(x, 2) {
			t.Errorf("marker-mid expected at interior vertex with forward marker pixel x=%d; got %#v",
				x, color.NRGBAModel.Convert(img.At(x, 2)))
		}
	}
	for _, x := range []int{1, 14} {
		if isRed(x, 2) {
			t.Errorf("marker-mid unexpectedly rendered at excluded first/final vertex neighborhood x=%d",
				x)
		}
	}
}

// L434 — auto-start-reverse adds 180 degrees after resolving the closed
// subpath's outgoing tangent from an implicit continuation.
func TestClosedContinuationAutoStartReverseMatchesResolvedAngle(t *testing.T) {
	tests := []struct {
		name, path, resolved string
	}{
		{name: "implicit line continuation", path: "M3 6 L7 6 Z L7 10", resolved: "292.5deg"},
		{name: "skip zero-length continuation", path: "M3 6 L7 6 Z L3 6 L7 10", resolved: "292.5deg"},
		{name: "implicit curve continuation", path: "M3 6 L7 6 Z Q7 10 3 10", resolved: "292.5deg"},
		{name: "explicit moveto remains isolated", path: "M3 6 L7 6 Z M3 6 L7 10", resolved: "360deg"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderClosedContinuationMarkerStartFixture(t, tt.path, "auto-start-reverse")
			want := renderClosedContinuationMarkerStartFixture(t, tt.path, tt.resolved)
			if !bytes.Equal(got, want) {
				t.Fatalf("auto-start-reverse raster differs from explicit %s orientation", tt.resolved)
			}
		})
	}
}

// L435 — marker tangents for elliptical arcs come from the analytic ellipse,
// not the first/last flattened chord used to approximate the rendered curve.
func TestArcMarkerTangentsUseAnalyticEndpointDerivatives(t *testing.T) {
	tests := []struct {
		name string
		d string
		wantOut, wantIn pathPoint
	}{
		{name: "quarter circle", d: "M0 0 A10 10 0 0 1 10 10", wantOut: pathPoint{10, 0}, wantIn: pathPoint{0, 10}},
		{name: "negative radii normalize", d: "M0 0 A-10 -10 0 0 1 10 10", wantOut: pathPoint{10, 0}, wantIn: pathPoint{0, 10}},
		{name: "reverse sweep", d: "M0 0 A10 10 0 0 0 10 10", wantOut: pathPoint{0, 10}, wantIn: pathPoint{10, 0}},
		{name: "zero radius becomes line", d: "M0 0 A0 10 0 0 1 10 10", wantOut: pathPoint{10, 10}, wantIn: pathPoint{10, 10}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := parsePath(tt.d)
			if err != nil { t.Fatalf("parsePath(%q): %v", tt.d, err) }
			if len(paths) != 1 || len(paths[0].outgoing) < 2 || len(paths[0].incoming) < 2 {
				t.Fatalf("parsed path lacks arc endpoint tangents: %#v", paths)
			}
			assertDirection := func(label string, got, want pathPoint) {
				t.Helper()
				cross := got.x*want.y - got.y*want.x
				dot := got.x*want.x + got.y*want.y
				if math.Abs(cross) > 1e-9 || dot <= 0 {
					t.Errorf("%s tangent = %#v, want same direction as %#v", label, got, want)
				}
			}
			assertDirection("arc start", paths[0].outgoing[0], tt.wantOut)
			assertDirection("arc end", paths[0].incoming[len(paths[0].incoming)-1], tt.wantIn)
		})
	}

	out, in := arcEndpointTangents(pathPoint{2, 3}, pathPoint{2, 3}, 8, 5, 25, false, true)
	if out != (pathPoint{}) || in != (pathPoint{}) {
		t.Errorf("same-endpoint arc tangents = %#v, %#v; want zero vectors", out, in)
	}
}

// L435 also checks that a closed subpath inherits the exact initial tangent
// of an arc continuation rather than the first tessellation chord.
func TestClosedPathMarkerOrientationUsesFollowingArcTangent(t *testing.T) {
	paths, err := parsePath("M0 0 L10 0 Z A10 10 0 0 1 20 10")
	if err != nil { t.Fatalf("parsePath(): %v", err) }
	if len(paths) != 2 || !paths[0].closed {
		t.Fatalf("paths = %#v, want closed path plus implicit arc continuation", paths)
	}
	got := paths[0].outgoing[0]
	want := pathPoint{10, 0}
	cross := got.x*want.y - got.y*want.x
	dot := got.x*want.x + got.y*want.y
	if math.Abs(cross) > 1e-9 || dot <= 0 {
		t.Errorf("inherited closed-path outgoing tangent = %#v, want direction %#v", got, want)
	}
}

// L436 — rotated elliptical arcs and the large-arc flag must affect the
// analytic endpoint derivatives, independently of curve tessellation.
func TestRotatedEllipticalArcMarkerTangentsRespectArcParameters(t *testing.T) {
	start, end := pathPoint{1, 2}, pathPoint{19, 13}
	type result struct { out, in pathPoint }
	cases := []struct {
		name string
		rotation float64
		largeArc, sweep bool
	}{
		{name: "rotated small sweep", rotation: 37, largeArc: false, sweep: true},
		{name: "rotated large sweep", rotation: 37, largeArc: true, sweep: true},
		{name: "rotated reverse sweep", rotation: 37, largeArc: false, sweep: false},
		{name: "unrotated small sweep", rotation: 0, largeArc: false, sweep: true},
	}
	results := make([]result, len(cases))
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, in := arcEndpointTangents(start, end, 16, 7, tc.rotation, tc.largeArc, tc.sweep)
			for label, tangent := range map[string]pathPoint{"start": out, "end": in} {
				if math.IsNaN(tangent.x) || math.IsNaN(tangent.y) ||
					math.IsInf(tangent.x, 0) || math.IsInf(tangent.y, 0) ||
					(tangent.x == 0 && tangent.y == 0) {
					t.Fatalf("%s tangent is invalid: %#v", label, tangent)
				}
			}
			results[i] = result{out: out, in: in}
		})
	}
	cross := func(a, b pathPoint) float64 { return a.x*b.y - a.y*b.x }
	if math.Abs(cross(results[0].out, results[1].out)) < 1e-8 {
		t.Errorf("small-arc and large-arc start tangents unexpectedly parallel: %#v / %#v",
			results[0].out, results[1].out)
	}
	if math.Abs(cross(results[0].out, results[2].out)) < 1e-8 {
		t.Errorf("opposite-sweep start tangents unexpectedly parallel: %#v / %#v",
			results[0].out, results[2].out)
	}
	if math.Abs(cross(results[0].out, results[3].out)) < 1e-8 {
		t.Errorf("rotated and unrotated start tangents unexpectedly parallel: %#v / %#v",
			results[0].out, results[3].out)
	}
}

// L437 — compare analytic arc tangents with derivatives from independently
// parameterized ellipse points, and cover SVG's automatic radii correction.
func TestArcMarkerTangentsMatchParameterizedEllipseDerivatives(t *testing.T) {
	ellipsePoint := func(cx, cy, rx, ry, rotation, theta float64) pathPoint {
		phi, theta := rotation*math.Pi/180, theta*math.Pi/180
		x, y := rx*math.Cos(theta), ry*math.Sin(theta)
		return pathPoint{
			x: cx + math.Cos(phi)*x - math.Sin(phi)*y,
			y: cy + math.Sin(phi)*x + math.Cos(phi)*y,
		}
	}
	ellipseTangent := func(rx, ry, rotation, theta float64, sweep bool) pathPoint {
		phi, theta := rotation*math.Pi/180, theta*math.Pi/180
		x, y := -rx*math.Sin(theta), ry*math.Cos(theta)
		sign := 1.0
		if !sweep { sign = -1 }
		return pathPoint{
			x: sign*(math.Cos(phi)*x-math.Sin(phi)*y),
			y: sign*(math.Sin(phi)*x+math.Cos(phi)*y),
		}
	}
	assertSameDirection := func(t *testing.T, label string, got, want pathPoint) {
		t.Helper()
		cross := got.x*want.y-got.y*want.x
		dot := got.x*want.x+got.y*want.y
		if math.Abs(cross) > 1e-8*math.Hypot(got.x,got.y)*math.Hypot(want.x,want.y) || dot <= 0 {
			t.Errorf("%s tangent %#v does not match independent derivative %#v",label,got,want)
		}
	}
	tests := []struct {
		name string
		startAngle, endAngle float64
		largeArc, sweep bool
	}{
		{name:"rotated small arc",startAngle:20,endAngle:100,sweep:true},
		{name:"rotated large arc",startAngle:20,endAngle:250,largeArc:true,sweep:true},
		{name:"rotated reverse small arc",startAngle:100,endAngle:20,sweep:false},
		{name:"rotated reverse large arc from alternate endpoint",startAngle:20,endAngle:100,largeArc:true,sweep:false},
	}
	for _, tc := range tests {
		t.Run(tc.name,func(t *testing.T) {
			const cx,cy,rx,ry,rotation = 3.0,-4.0,12.0,5.0,30.0
			start:=ellipsePoint(cx,cy,rx,ry,rotation,tc.startAngle)
			end:=ellipsePoint(cx,cy,rx,ry,rotation,tc.endAngle)
			out,in:=arcEndpointTangents(start,end,rx,ry,rotation,tc.largeArc,tc.sweep)
			assertSameDirection(t,"start",out,ellipseTangent(rx,ry,rotation,tc.startAngle,tc.sweep))
			assertSameDirection(t,"end",in,ellipseTangent(rx,ry,rotation,tc.endAngle,tc.sweep))
		})
	}
}

func TestArcMarkerTangentsAfterAutomaticRadiiCorrection(t *testing.T) {
	// The endpoint chord is twice rx, so SVG must scale both radii by two.
	// The corrected ellipse is centered at the chord midpoint.
	out,in:=arcEndpointTangents(pathPoint{-10,0},pathPoint{10,0},5,3,0,false,true)
	assertDirection:=func(label string,got,want pathPoint) {
		t.Helper()
		cross:=got.x*want.y-got.y*want.x
		dot:=got.x*want.x+got.y*want.y
		if math.Abs(cross)>1e-8 || dot<=0 {
			t.Errorf("%s corrected-radius tangent = %#v, want direction %#v",label,got,want)
		}
	}
	assertDirection("start",out,pathPoint{0,-1})
	assertDirection("end",in,pathPoint{0,1})
}



// L437 — marker viewport overflow and group opacity are applied in the
// correct order: hidden overflow clips marker content before the marker's
// opacity is composited, while overflow="visible" preserves the extension.
func TestMarkerOverflowClippingPrecedesMarkerOpacity(t *testing.T) {
	tests := []struct {
		name string
		overflow string
		wantOutsideAlpha uint8
	}{
		{name: "hidden clips before opacity", overflow: "hidden", wantOutsideAlpha: 0},
		{name: "auto retains overflow", overflow: "auto", wantOutsideAlpha: 128},
		{name: "scroll clips like hidden", overflow: "scroll", wantOutsideAlpha: 0},
		{name: "visible retains overflow", overflow: "visible", wantOutsideAlpha: 128},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
				<defs>
					<marker id="box" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
						refX="0" refY="0" orient="0" opacity="0.5" overflow="` + tt.overflow + `">
						<rect x="0" y="0" width="8" height="2" fill="red"/>
					</marker>
				</defs>
				<path d="M3 3 L3 3" fill="none" stroke="none" marker-end="url(#box)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 12, 6
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
			if inside.R < 200 || inside.G > 30 || inside.B > 30 || inside.A < 120 || inside.A > 136 {
				t.Fatalf("inside marker pixel = %#v, want half-opacity red", inside)
			}
			outside := color.NRGBAModel.Convert(img.At(7, 3)).(color.NRGBA)
			if outside.A != tt.wantOutsideAlpha {
				t.Fatalf("outside marker viewport pixel = %#v, want alpha %d", outside, tt.wantOutsideAlpha)
			}
		})
	}
}


// L438 — marker descendants retain their own clipPath coordinate system.
// The marker viewport is wider than the clip region so the two clipping
// boundaries can be distinguished in the final raster.
func TestMarkerDescendantClipPathRestrictsMarkerContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<clipPath id="marker-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="2" height="2"/>
			</clipPath>
			<marker id="clipped" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="2" fill="red" clip-path="url(#marker-clip)"/>
			</marker>
		</defs>
		<path d="M3 3 L3 3" fill="none" stroke="none" marker-end="url(#clipped)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.R < 200 || inside.G > 30 || inside.B > 30 || inside.A < 240 {
		t.Fatalf("marker content inside clipPath = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("marker content outside descendant clipPath = %#v, want transparent", outside)
	}
}


// L439 — marker descendants apply SVG masks in marker content coordinates.
func TestMarkerDescendantMaskRestrictsMarkerContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<mask id="marker-mask" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2" mask-type="alpha">
				<rect x="0" y="0" width="2" height="2" fill="white"/>
			</mask>
			<marker id="masked" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="2" fill="red" mask="url(#marker-mask)"/>
			</marker>
		</defs>
		<path d="M3 3 L3 3" fill="none" stroke="none" marker-end="url(#masked)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.R < 200 || inside.G > 30 || inside.B > 30 || inside.A < 240 {
		t.Fatalf("marker content inside mask = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("marker content outside mask = %#v, want transparent", outside)
	}
}


// L440 — marker descendants run SVG filter primitives in marker coordinates.
func TestMarkerDescendantFilterOffsetsMarkerContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<filter id="marker-filter" x="-100%" y="-100%" width="300%" height="300%">
				<feOffset dx="1" dy="0"/>
			</filter>
			<marker id="filtered" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="2" height="2" fill="red" filter="url(#marker-filter)"/>
			</marker>
		</defs>
		<path d="M3 3 L3 3" fill="none" stroke="none" marker-end="url(#filtered)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	shifted := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if shifted.R < 200 || shifted.G > 30 || shifted.B > 30 || shifted.A < 240 {
		t.Fatalf("filtered marker pixel = %#v, want opaque red at offset position", shifted)
	}
	original := color.NRGBAModel.Convert(img.At(3, 3)).(color.NRGBA)
	if original.A != 0 {
		t.Fatalf("unfiltered marker source position = %#v, want transparent", original)
	}
}


// L441 — marker viewBox mapping composes with preserveAspectRatio and refX/refY.
func TestMarkerViewBoxMeetMappingAppliesReferenceCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10" viewBox="0 0 16 10">
		<defs>
			<marker id="mapped" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="xMidYMid meet"
				refX="2" refY="2" orient="0">
				<rect x="0" y="0" width="4" height="4" fill="red"/>
			</marker>
		</defs>
		<path d="M8 5 L8 5" fill="none" stroke="none" marker-end="url(#mapped)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// The 4x4 viewBox meets an 8x4 viewport with 2x scale and
	// 2 units of horizontal letterboxing. refX=2 maps to viewport x=4,
	// so the viewport spans host x=4..12 and the content spans x=6..10.
	anchor := color.NRGBAModel.Convert(img.At(8, 5)).(color.NRGBA)
	if anchor.R < 200 || anchor.G > 30 || anchor.B > 30 || anchor.A < 240 {
		t.Fatalf("marker reference anchor pixel = %#v, want opaque red", anchor)
	}
	leftLetterbox := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if leftLetterbox.A != 0 {
		t.Fatalf("marker viewBox letterbox pixel = %#v, want transparent", leftLetterbox)
	}
}


// L442 — marker descendants compose Filter, Mask, and ClipPath on one paint.
func TestMarkerDescendantFilterMaskAndClipPathCompose(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="7">
		<defs>
			<filter id="shift" x="-100%" y="-100%" width="300%" height="300%">
				<feOffset dx="1" dy="0"/>
			</filter>
			<mask id="limit" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="2" mask-type="alpha">
				<rect x="0" y="0" width="3" height="2" fill="white"/>
			</mask>
			<clipPath id="clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="3" height="2"/>
			</clipPath>
			<marker id="combined" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="2"
				refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="2" fill="red"
					filter="url(#shift)" mask="url(#limit)" clip-path="url(#clip)"/>
			</marker>
		</defs>
		<path d="M3 3 L3 3" fill="none" stroke="none" marker-end="url(#combined)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 7
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	visible := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if visible.R < 200 || visible.G > 30 || visible.B > 30 || visible.A < 240 {
		t.Fatalf("combined-effect marker pixel = %#v, want opaque red", visible)
	}
	restricted := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if restricted.A != 0 {
		t.Fatalf("pixel beyond mask/clip region = %#v, want transparent", restricted)
	}
}


// L443 — non-scaling markers use the transformed path tangent and anchor.
func TestNonScalingStrokeMarkerMatchesEquivalentTransformedPath(t *testing.T) {
	render := func(path string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="22" viewBox="0 0 24 22">
			<defs>
				<marker id="tip" orient="auto" markerUnits="strokeWidth">
					<path d="M0 -2 L4 0 L0 2 Z" fill="red"/>
				</marker>
			</defs>
			` + path + `
		</svg>`)
		img, err := Render(src, Options{Width: 24, Height: 22})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		return append([]byte(nil), img.Pix...)
	}
	transformed := render(`<path d="M2 2 L8 6" transform="scale(2,3)" fill="none"
		stroke="black" stroke-width="2" vector-effect="non-scaling-stroke" marker-end="url(#tip)"/>`)
	equivalent := render(`<path d="M4 6 L16 18" fill="none" stroke="black" stroke-width="2"
		vector-effect="non-scaling-stroke" marker-end="url(#tip)"/>`)
	if !bytes.Equal(transformed, equivalent) {
		t.Fatal("non-scaling marker output differs from the equivalent path expressed directly in transformed coordinates")
	}
}


// L444 — recursive marker references terminate without suppressing the outer marker.
func TestMarkerReferenceCyclesTerminate(t *testing.T) {
	tests := []struct {
		name string
		defs string
		root string
	}{
		{
			name: "self reference",
			defs: `<marker id="a" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="3" height="3" fill="red"/>
				<path d="M0 0 L1 0" fill="none" stroke="none" marker-end="url(#a)"/>
			</marker>`,
			root: `<path d="M4 4 L4 4" fill="none" stroke="none" marker-end="url(#a)"/>`,
		},
		{
			name: "mutual reference",
			defs: `<marker id="a" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="3" height="3" fill="red"/>
				<path d="M0 0 L1 0" fill="none" stroke="none" marker-end="url(#b)"/>
			</marker>
			<marker id="b" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
				<path d="M0 0 L1 0" fill="none" stroke="none" marker-end="url(#a)"/>
			</marker>`,
			root: `<path d="M4 4 L4 4" fill="none" stroke="none" marker-end="url(#a)"/>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<defs>` + tt.defs + `</defs>` + tt.root + `
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render() error = %v, want cyclic marker references to terminate safely", err)
			}
			painted := false
			for y := 0; y < img.Bounds().Dy() && !painted; y++ {
				for x := 0; x < img.Bounds().Dx(); x++ {
					if color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA).A != 0 {
						painted = true
						break
					}
				}
			}
			if !painted {
				t.Fatal("outer marker content was suppressed while resolving a recursive marker reference")
			}
		})
	}
}


// L445 — acyclic nested marker references render every marker level.
func TestNestedMarkerReferencesRenderAcyclicChain(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<defs>
			<marker id="level2" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="3" height="3" fill="blue"/>
			</marker>
			<marker id="level1" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="2" height="2" fill="red"/>
				<path d="M2 2 L3 2" fill="none" stroke="none" marker-end="url(#level2)"/>
			</marker>
			<marker id="level0" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="2" height="2" fill="green"/>
				<path d="M3 3 L4 3" fill="none" stroke="none" marker-end="url(#level1)"/>
			</marker>
		</defs>
		<path d="M5 5 L5 5" fill="none" stroke="none" marker-end="url(#level0)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 12})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	found := map[string]bool{"red": false, "green": false, "blue": false}
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.A < 240 {
				continue
			}
			if c.R > 200 && c.G < 40 && c.B < 40 { found["red"] = true }
			if c.G > 100 && c.R < 40 && c.B < 40 { found["green"] = true }
			if c.B > 200 && c.R < 40 && c.G < 40 { found["blue"] = true }
		}
	}
	for name, ok := range found {
		if !ok {
			t.Errorf("nested marker chain did not paint its %s level", name)
		}
	}
}


// L446 — nested marker references stop at the shared SVG reference-depth limit.
func TestNestedMarkerReferencesRespectReferenceDepthLimit(t *testing.T) {
	var src strings.Builder
	src.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs>`)
	for i := 0; i <= maxSVGReferenceDepth; i++ {
		fmt.Fprintf(&src, `<marker id="depth%d" markerUnits="userSpaceOnUse" markerWidth="2" markerHeight="2" orient="0">`, i)
		if i < maxSVGReferenceDepth {
			fmt.Fprintf(&src, `<path d="M0 0 L1 0" fill="none" stroke="none" marker-end="url(#depth%d)"/>`, i+1)
		} else {
			src.WriteString(`<rect x="0" y="0" width="1" height="1" fill="red"/>`)
		}
		src.WriteString(`</marker>`)
	}
	src.WriteString(`</defs><path d="M2 2 L2 2" fill="none" stroke="none" marker-end="url(#depth0)"/></svg>`)

	root, err := parseSVG(bytes.NewReader([]byte(src.String())))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	budget := &temporarySurfaceBudget{}
	_, _, err = renderTreeWithBudget(root, image.NewRGBA(image.Rect(0, 0, 8, 8)), budget)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("renderTreeWithBudget() error = %v, want ErrDocumentTooComplex at reference depth %d", err, maxSVGReferenceDepth)
	}
	if budget.usedPixels != 0 {
		t.Errorf("temporary surface budget after failed nested markers = %d pixels, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 {
		t.Errorf("reference stacks were not unwound: mask=%d filter=%d", len(budget.maskStack), len(budget.filterStack))
	}
	if budget.patternContexts != nil {
		t.Errorf("pattern context cache was not closed after failed render")
	}
}

// L448 — rendered marker orientation for every SVG elliptical-arc flag pair.
// The marker is the only painted content, so raster differences isolate the
// endpoint tangent selected by large-arc and sweep semantics.
func TestArcMarkerRenderingCoversAllLargeArcAndSweepFlagPairs(t *testing.T) {
	render := func(largeArc, sweep bool) []byte {
		t.Helper()
		largeFlag, sweepFlag := "0", "0"
		if largeArc { largeFlag = "1" }
		if sweep { sweepFlag = "1" }
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="52" viewBox="0 0 64 52">
			<defs>
				<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
					viewBox="0 0 10 10" refX="0" refY="5" orient="auto">
					<path d="M0 0 L10 5 L0 10 Z" fill="red"/>
				</marker>
			</defs>
			<path d="M12 18 A22 13 35 %s %s 48 32" fill="none" stroke="none" marker-end="url(#tip)"/>
		</svg>`, largeFlag, sweepFlag))
		img, err := Render(src, Options{Width: 64, Height: 52})
		if err != nil {
			t.Fatalf("Render(large-arc=%s, sweep=%s): %v", largeFlag, sweepFlag, err)
		}
		visible := 0
		for y := 20; y < 45; y++ {
			for x := 35; x < 61; x++ {
				if color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA).A != 0 {
					visible++
				}
			}
		}
		if visible < 5 {
			t.Fatalf("large-arc=%s sweep=%s produced only %d visible marker pixels near its endpoint",
				largeFlag, sweepFlag, visible)
		}
		return append([]byte(nil), img.Pix...)
	}

	type flagCase struct {
		name string
		largeArc, sweep bool
	}
	cases := []flagCase{
		{name: "small-arc sweep", largeArc: false, sweep: true},
		{name: "small-arc reverse-sweep", largeArc: false, sweep: false},
		{name: "large-arc sweep", largeArc: true, sweep: true},
		{name: "large-arc reverse-sweep", largeArc: true, sweep: false},
	}
	rasters := make([][]byte, len(cases))
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rasters[i] = render(tc.largeArc, tc.sweep)
		})
	}
	for i := range rasters {
		for j := i + 1; j < len(rasters); j++ {
			if bytes.Equal(rasters[i], rasters[j]) {
				t.Errorf("%q and %q produced identical marker rasters; expected distinct arc endpoint tangents",
					cases[i].name, cases[j].name)
			}
		}
	}
}

// L449 — compact and separated SVG arc flags must render identical Markers.
func TestArcMarkerCompactFlagsRenderLikeSeparatedFlags(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="52" viewBox="0 0 64 52">
			<defs>
				<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
					viewBox="0 0 10 10" refX="0" refY="5" orient="auto">
					<path d="M0 0 L10 5 L0 10 Z" fill="red"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-end="url(#tip)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 64, Height: 52})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	tests := []struct {
		name, compact, separated string
	}{
		{name: "small sweep", compact: "M12 18 A22 13 35 0148 32", separated: "M12 18 A22 13 35 0 1 48 32"},
		{name: "small reverse sweep", compact: "M12 18 A22 13 35 0048 32", separated: "M12 18 A22 13 35 0 0 48 32"},
		{name: "large sweep", compact: "M12 18 A22 13 35 1148 32", separated: "M12 18 A22 13 35 1 1 48 32"},
		{name: "large reverse sweep", compact: "M12 18 A22 13 35 1048 32", separated: "M12 18 A22 13 35 1 0 48 32"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.compact)
			want := render(tc.separated)
			if !bytes.Equal(got, want) {
				t.Fatalf("compact arc flags changed rendered marker output\ncompact: %q\nseparated: %q",
					tc.compact, tc.separated)
			}
		})
	}
}

// L450 — zero-radius arcs use line tangents for Marker placement.
func TestZeroRadiusArcMarkersRenderLikeEquivalentLine(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="42" viewBox="0 0 48 42">
			<defs>
				<marker id="start" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="0" refY="4" orient="auto-start-reverse">
					<path d="M0 0 L8 4 L0 8 Z" fill="red"/>
				</marker>
				<marker id="end" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="0" refY="4" orient="auto">
					<path d="M0 0 L8 4 L0 8 Z" fill="blue"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-start="url(#start)" marker-end="url(#end)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 48, Height: 42})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	arc := render("M12 10 A0 7 35 1 0 30 28")
	line := render("M12 10 L30 28")
	if !bytes.Equal(arc, line) {
		t.Fatal("zero-radius arc Marker placement differs from the equivalent straight-line segment")
	}
}

// L450 — coincident-endpoint arcs contribute no marker direction or geometry.
func TestCoincidentEndpointArcMarkersRenderLikeMoveOnlyPath(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="28" viewBox="0 0 32 28">
			<defs>
				<marker id="start" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="0" refY="4" orient="auto-start-reverse">
					<path d="M0 0 L8 4 L0 8 Z" fill="red"/>
				</marker>
				<marker id="end" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="0" refY="4" orient="auto">
					<path d="M0 0 L8 4 L0 8 Z" fill="blue"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-start="url(#start)" marker-end="url(#end)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 32, Height: 28})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	arc := render("M12 10 A14 9 35 1 0 12 10")
	moveOnly := render("M12 10")
	if !bytes.Equal(arc, moveOnly) {
		t.Fatal("coincident-endpoint arc changed the start/end Marker output from a move-only path")
	}
}

// L451 — zero-radius arcs embedded between segments retain the line vertex Marker.
func TestZeroRadiusArcMidMarkerMatchesEquivalentLineVertices(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="36" viewBox="0 0 48 36">
			<defs>
				<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="4" refY="4" orient="auto">
					<path d="M0 0 L8 4 L0 8 Z" fill="red"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-mid="url(#mid)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 48, Height: 36})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	withArc := render("M8 18 L16 18 A0 0 35 1 0 24 18 L32 18")
	asLines := render("M8 18 L16 18 L24 18 L32 18")
	if !bytes.Equal(withArc, asLines) {
		t.Fatal("zero-radius arc embedded in a path changed Marker-mid placement from equivalent line vertices")
	}
}

// L451 — a coincident-endpoint arc adds no intermediate Marker vertex.
func TestCoincidentEndpointArcDoesNotAddMidMarkerVertex(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="36" viewBox="0 0 48 36">
			<defs>
				<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="4" refY="4" orient="auto">
					<path d="M0 0 L8 4 L0 8 Z" fill="red"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-mid="url(#mid)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 48, Height: 36})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	withDegenerateArc := render("M8 18 L16 18 A14 9 35 1 0 16 18 L32 18")
	withoutArc := render("M8 18 L16 18 L32 18")
	if !bytes.Equal(withDegenerateArc, withoutArc) {
		t.Fatal("coincident-endpoint arc added or changed a Marker-mid vertex")
	}
}

// L452 — coincident-endpoint arcs adjacent to closepath do not alter closed markers.
func TestCoincidentEndpointArcBeforeClosePathPreservesMarkers(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="40" viewBox="0 0 48 40">
			<defs>
				<marker id="start" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="0" refY="4" orient="auto-start-reverse">
					<path d="M0 0 L8 4 L0 8 Z" fill="red"/>
				</marker>
				<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="4" refY="4" orient="auto">
					<path d="M0 0 L8 4 L0 8 Z" fill="green"/>
				</marker>
				<marker id="end" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="0" refY="4" orient="auto">
					<path d="M0 0 L8 4 L0 8 Z" fill="blue"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-start="url(#start)"
				marker-mid="url(#mid)" marker-end="url(#end)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 48, Height: 40})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	withArc := render("M8 8 L32 8 L32 28 A14 9 35 1 0 32 28 Z")
	withoutArc := render("M8 8 L32 8 L32 28 Z")
	if !bytes.Equal(withArc, withoutArc) {
		t.Fatal("coincident-endpoint arc before closepath changed start, mid, or end Marker output")
	}
}

// L452 — zero-radius arcs before closepath behave as explicit closing-side lines.
func TestZeroRadiusArcBeforeClosePathMatchesExplicitLine(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="40" viewBox="0 0 48 40">
			<defs>
				<marker id="start" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="0" refY="4" orient="auto-start-reverse">
					<path d="M0 0 L8 4 L0 8 Z" fill="red"/>
				</marker>
				<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="4" refY="4" orient="auto">
					<path d="M0 0 L8 4 L0 8 Z" fill="green"/>
				</marker>
				<marker id="end" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="0" refY="4" orient="auto">
					<path d="M0 0 L8 4 L0 8 Z" fill="blue"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-start="url(#start)"
				marker-mid="url(#mid)" marker-end="url(#end)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 48, Height: 40})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	withArc := render("M8 8 L32 8 A0 0 35 1 0 8 8 Z")
	explicitLine := render("M8 8 L32 8 L8 8 Z")
	if !bytes.Equal(withArc, explicitLine) {
		t.Fatal("zero-radius arc before closepath differs from its equivalent explicit line")
	}
}

// L453 — degenerate arcs in a post-closepath subpath do not inherit prior tangents.
func TestDegenerateArcAfterClosePathDoesNotLeakMarkerTangents(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="44" viewBox="0 0 56 44">
			<defs>
				<marker id="start" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="0" refY="4" orient="auto-start-reverse">
					<path d="M0 0 L8 4 L0 8 Z" fill="red"/>
				</marker>
				<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="4" refY="4" orient="auto">
					<path d="M0 0 L8 4 L0 8 Z" fill="green"/>
				</marker>
				<marker id="end" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="0" refY="4" orient="auto">
					<path d="M0 0 L8 4 L0 8 Z" fill="blue"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-start="url(#start)"
				marker-mid="url(#mid)" marker-end="url(#end)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 56, Height: 44})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	tests := []struct {
		name, withDegenerate, withoutDegenerate string
	}{
		{
			name: "zero-radius arc",
			withDegenerate: "M8 8 L24 8 Z M32 24 A0 0 35 1 0 40 24 L40 32",
			withoutDegenerate: "M8 8 L24 8 Z M32 24 L40 24 L40 32",
		},
		{
			name: "coincident-endpoint arc",
			withDegenerate: "M8 8 L24 8 Z M32 24 A14 9 35 1 0 32 24 L40 32",
			withoutDegenerate: "M8 8 L24 8 Z M32 24 L40 32",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.withDegenerate)
			want := render(tc.withoutDegenerate)
			if !bytes.Equal(got, want) {
				t.Fatalf("%s in the post-closepath subpath changed Marker output", tc.name)
			}
		})
	}
}

// L454 — zero-radius arcs between quadratic/cubic segments preserve curve joins.
func TestZeroRadiusArcBetweenBezierSegmentsPreservesMidMarkers(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="72" height="56" viewBox="0 0 72 56">
			<defs>
				<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
					viewBox="0 0 10 10" refX="5" refY="5" orient="auto">
					<path d="M0 0 L10 5 L0 10 Z" fill="red"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-mid="url(#mid)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 72, Height: 56})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	tests := []struct {
		name, withArc, withLine string
	}{
		{
			name: "quadratic then cubic",
			withArc: "M8 40 Q16 8 24 24 A0 0 25 1 0 36 24 C44 24 52 8 64 16",
			withLine: "M8 40 Q16 8 24 24 L36 24 C44 24 52 8 64 16",
		},
		{
			name: "cubic then quadratic",
			withArc: "M8 12 C16 40 28 40 32 24 A0 0 25 0 1 44 24 Q56 8 64 36",
			withLine: "M8 12 C16 40 28 40 32 24 L44 24 Q56 8 64 36",
		},
		{
			name: "quadratic on both sides",
			withArc: "M8 40 Q16 8 24 24 A0 0 25 1 0 40 24 Q52 8 64 40",
			withLine: "M8 40 Q16 8 24 24 L40 24 Q52 8 64 40",
		},
		{
			name: "cubic on both sides",
			withArc: "M8 12 C16 40 24 40 32 24 A0 0 25 0 1 44 24 C52 8 56 8 64 36",
			withLine: "M8 12 C16 40 24 40 32 24 L44 24 C52 8 56 8 64 36",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.withArc)
			want := render(tc.withLine)
			if !bytes.Equal(got, want) {
				t.Fatalf("zero-radius arc changed Marker-mid output between Bezier segments")
			}
		})
	}
}

// L454 — non-degenerate arc adjacent to Bezier curves retains distinct join tangents.
func TestArcBetweenBezierSegmentsProducesVisibleMidMarker(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="72" height="56" viewBox="0 0 72 56">
		<defs>
			<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
				viewBox="0 0 10 10" refX="5" refY="5" orient="auto">
				<path d="M0 0 L10 5 L0 10 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M8 40 Q16 8 24 24 A16 10 25 0 1 44 24 C52 24 56 8 64 16"
			fill="none" stroke="none" marker-mid="url(#mid)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 72, Height: 56})
	if err != nil {
		t.Fatalf("Render(Bezier-arc-Bezier path): %v", err)
	}
	visible := 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA).A != 0 {
				visible++
			}
		}
	}
	if visible < 8 {
		t.Fatalf("Bezier/arc/Bezier path produced only %d visible Marker-mid pixels", visible)
	}
}

// L455 — smooth T/S commands retain reflected control-point tangents for Markers.
func TestSmoothBezierMarkerRenderingMatchesExplicitControlPoints(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="72" height="56" viewBox="0 0 72 56">
			<defs>
				<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
					viewBox="0 0 10 10" refX="5" refY="5" orient="auto">
					<path d="M0 0 L10 5 L0 10 Z" fill="red"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-mid="url(#mid)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 72, Height: 56})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	tests := []struct {
		name, shorthand, explicit string
	}{
		{
			name: "T after quadratic",
			shorthand: "M8 40 Q16 8 24 24 T40 24",
			explicit: "M8 40 Q16 8 24 24 Q32 40 40 24",
		},
		{
			name: "S after cubic",
			shorthand: "M8 12 C16 40 24 40 32 24 S48 8 56 24",
			explicit: "M8 12 C16 40 24 40 32 24 C40 8 48 8 56 24",
		},
		{
			name: "T after arc",
			shorthand: "M8 40 A16 10 25 0 1 32 24 T56 40",
			explicit: "M8 40 A16 10 25 0 1 32 24 Q32 24 56 40",
		},
		{
			name: "S after arc",
			shorthand: "M8 12 A16 10 25 0 1 32 24 S48 8 56 24",
			explicit: "M8 12 A16 10 25 0 1 32 24 C32 24 48 8 56 24",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.shorthand)
			want := render(tc.explicit)
			if !bytes.Equal(got, want) {
				t.Fatalf("smooth Bezier shorthand changed Marker output compared with explicit control points")
			}
		})
	}
}

// L456 — relative and repeated smooth Bezier commands preserve Marker geometry.
func TestRelativeAndRepeatedSmoothBezierMarkersMatchExplicitCurves(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60" viewBox="0 0 80 60">
			<defs>
				<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
					viewBox="0 0 10 10" refX="5" refY="5" orient="auto">
					<path d="M0 0 L10 5 L0 10 Z" fill="red"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-mid="url(#mid)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 80, Height: 60})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	tests := []struct {
		name, shorthand, explicit string
	}{
		{
			name: "relative t",
			shorthand: "M8 40 q8 -32 16 -16 t16 0",
			explicit: "M8 40 Q16 8 24 24 Q32 40 40 24",
		},
		{
			name: "relative s",
			shorthand: "M8 12 c8 28 16 28 24 12 s16 -16 24 0",
			explicit: "M8 12 C16 40 24 40 32 24 C40 8 48 8 56 24",
		},
		{
			name: "repeated T",
			shorthand: "M8 40 Q16 8 24 24 T40 24 56 40",
			explicit: "M8 40 Q16 8 24 24 Q32 40 40 24 Q48 8 56 40",
		},
		{
			name: "repeated S",
			shorthand: "M8 12 C16 40 24 40 32 24 S48 8 56 24 72 40 80 24",
			explicit: "M8 12 C16 40 24 40 32 24 C40 8 48 8 56 24 C64 40 72 40 80 24",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.shorthand)
			want := render(tc.explicit)
			if !bytes.Equal(got, want) {
				t.Fatalf("smooth shorthand %q differs from explicit curve path %q", tc.shorthand, tc.explicit)
			}
		})
	}
}

// L456 — a new moveto resets smooth-curve reflection state for Marker geometry.
func TestSmoothBezierMarkersResetControlPointAcrossSubpaths(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60" viewBox="0 0 80 60">
			<defs>
				<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
					viewBox="0 0 10 10" refX="5" refY="5" orient="auto">
					<path d="M0 0 L10 5 L0 10 Z" fill="red"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-mid="url(#mid)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 80, Height: 60})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	tests := []struct {
		name, shorthand, explicit string
	}{
		{
			name: "T after new subpath",
			shorthand: "M8 40 Q16 8 24 24 M40 40 T56 24",
			explicit: "M8 40 Q16 8 24 24 M40 40 Q40 40 56 24",
		},
		{
			name: "S after new subpath",
			shorthand: "M8 12 C16 40 24 40 32 24 M40 12 S56 8 64 24",
			explicit: "M8 12 C16 40 24 40 32 24 M40 12 C40 12 56 8 64 24",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.shorthand)
			want := render(tc.explicit)
			if !bytes.Equal(got, want) {
				t.Fatalf("smooth command inherited a control point across subpaths: %q", tc.name)
			}
		})
	}
}

// L457 — arc-to-smooth-Bezier joins preserve start/mid/end Marker directions.
func TestArcToSmoothBezierMarkerDirectionsMatchExplicitCurves(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60" viewBox="0 0 80 60">
			<defs>
				<marker id="start" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
					viewBox="0 0 10 10" refX="0" refY="5" orient="auto-start-reverse">
					<path d="M0 0 L10 5 L0 10 Z" fill="red"/>
				</marker>
				<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
					viewBox="0 0 10 10" refX="5" refY="5" orient="auto">
					<path d="M0 0 L10 5 L0 10 Z" fill="green"/>
				</marker>
				<marker id="end" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
					viewBox="0 0 10 10" refX="0" refY="5" orient="auto">
					<path d="M0 0 L10 5 L0 10 Z" fill="blue"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-start="url(#start)"
				marker-mid="url(#mid)" marker-end="url(#end)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 80, Height: 60})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	tests := []struct {
		name, smooth, explicit string
	}{
		{
			name: "T after elliptical arc",
			smooth: "M8 40 A16 10 25 0 1 32 24 T56 40",
			explicit: "M8 40 A16 10 25 0 1 32 24 Q32 24 56 40",
		},
		{
			name: "S after elliptical arc",
			smooth: "M8 12 A16 10 25 0 1 32 24 S56 8 64 24",
			explicit: "M8 12 A16 10 25 0 1 32 24 C32 24 56 8 64 24",
		},
		{
			name: "relative t after elliptical arc",
			smooth: "M8 40 A16 10 25 0 1 32 24 t24 16",
			explicit: "M8 40 A16 10 25 0 1 32 24 q0 0 24 16",
		},
		{
			name: "relative s after elliptical arc",
			smooth: "M8 12 A16 10 25 0 1 32 24 s24 -16 32 0",
			explicit: "M8 12 A16 10 25 0 1 32 24 c0 0 24 -16 32 0",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.smooth)
			want := render(tc.explicit)
			if !bytes.Equal(got, want) {
				t.Fatalf("arc-to-smooth-Bezier Marker directions differ from explicit endpoint derivatives")
			}
		})
	}
}

// L459 — compact repeated relative smooth commands preserve Marker rendering.
func TestCompactRepeatedRelativeSmoothMarkersMatchExplicitCurves(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60" viewBox="0 0 80 60">
			<defs>
				<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
					viewBox="0 0 10 10" refX="5" refY="5" orient="auto">
					<path d="M0 0 L10 5 L0 10 Z" fill="red"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-mid="url(#mid)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 80, Height: 60})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	tests := []struct {
		name, compact, explicit string
	}{
		{
			name: "relative t comma-separated",
			compact: "M8 40 Q16 8 24 24 t16,0 16,16",
			explicit: "M8 40 Q16 8 24 24 Q32 40 40 24 Q48 8 56 40",
		},
		{
			name: "relative s comma-separated",
			compact: "M8 12 C16 40 24 40 32 24 s16,-16 24,0 16,16 24,0",
			explicit: "M8 12 C16 40 24 40 32 24 C40 8 48 8 56 24 C64 40 72 40 80 24",
		},
		{
			name: "relative t compact signed numbers",
			compact: "M8 40 Q16 8 24 24 t+16-0",
			explicit: "M8 40 Q16 8 24 24 Q32 40 40 24",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.compact)
			want := render(tc.explicit)
			if !bytes.Equal(got, want) {
				t.Fatalf("compact relative smooth path changed Marker rendering")
			}
		})
	}
}

// L460 — relative moveto after closepath resets smooth Marker tangents.
func TestRelativeMovetoAfterClosePathResetsSmoothMarkerTangents(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60" viewBox="0 0 80 60">
			<defs>
				<marker id="start" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
					viewBox="0 0 10 10" refX="0" refY="5" orient="auto-start-reverse">
					<path d="M0 0 L10 5 L0 10 Z" fill="red"/>
				</marker>
				<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
					viewBox="0 0 10 10" refX="5" refY="5" orient="auto">
					<path d="M0 0 L10 5 L0 10 Z" fill="green"/>
				</marker>
				<marker id="end" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
					viewBox="0 0 10 10" refX="0" refY="5" orient="auto">
					<path d="M0 0 L10 5 L0 10 Z" fill="blue"/>
				</marker>
			</defs>
			<path d="%s" fill="none" stroke="none" marker-start="url(#start)"
				marker-mid="url(#mid)" marker-end="url(#end)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 80, Height: 60})
		if err != nil {
			t.Fatalf("Render(path=%q): %v", pathData, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	tests := []struct {
		name, shorthand, explicit string
	}{
		{
			name: "relative T after closed subpath",
			shorthand: "M8 12 Q16 40 24 24 Z m32 28 t16-16",
			explicit: "M8 12 Q16 40 24 24 Z M40 40 Q40 40 56 24",
		},
		{
			name: "relative S after closed subpath",
			shorthand: "M8 12 C16 40 24 40 32 24 Z m32 28 s16-16 24 0",
			explicit: "M8 12 C16 40 24 40 32 24 Z M40 40 C40 40 56 24 64 40",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.shorthand)
			want := render(tc.explicit)
			if !bytes.Equal(got, want) {
				t.Fatalf("relative moveto inherited smooth Marker tangent across closed subpaths")
			}
		})
	}
}

// L462 — compact SVG numbers produce the same automatic Marker orientation.
func TestCompactNumericPathSyntaxMatchesSpacedMarkerRendering(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48" viewBox="0 0 64 48">
			<defs><marker id="arrow" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 8 8" refX="4" refY="4" orient="auto">
				<path d="M0 0 L8 4 L0 8 Z" fill="red"/>
			</marker></defs>
			<path d="%s" fill="none" stroke="none" marker-start="url(#arrow)"
				marker-mid="url(#arrow)" marker-end="url(#arrow)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 64, Height: 48})
		if err != nil { t.Fatalf("Render(%q): %v", pathData, err) }
		return append([]byte(nil), img.Pix...)
	}
	tests := []struct { name, compact, spaced string }{
		{name:"signed coordinates", compact:"M8-4L24-12L40-4", spaced:"M8 -4 L24 -12 L40 -4"},
		{name:"fraction and exponent", compact:"M.5 2.5L1.5e1 2.5e1", spaced:"M0.5 2.5 L15 25"},
		{name:"relative smooth exponent arguments", compact:"M8 32Q16 8 24 24t+16-8", spaced:"M8 32 Q16 8 24 24 t16 -8"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got,want:=render(tc.compact),render(tc.spaced); !bytes.Equal(got,want) {
				t.Fatalf("compact numeric path syntax changed Marker rendering")
			}
		})
	}
}

// L463 — curve-family transitions preserve the correct smooth Marker tangents.
func TestCurveFamilyTransitionsMatchExplicitSmoothMarkerTangents(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="48" viewBox="0 0 80 48">
			<defs><marker id="arrow" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 8 8" refX="4" refY="4" orient="auto">
				<path d="M0 0 L8 4 L0 8 Z" fill="red"/>
			</marker></defs>
			<path d="%s" fill="none" stroke="none" marker-start="url(#arrow)"
				marker-mid="url(#arrow)" marker-end="url(#arrow)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 80, Height: 48})
		if err != nil { t.Fatalf("Render(%q): %v", pathData, err) }
		return append([]byte(nil), img.Pix...)
	}
	tests := []struct { name, shorthand, explicit string }{
		{name:"cubic to quadratic to T", shorthand:"M4 8 C12 32 20 32 28 16 Q36 0 44 16 T60 16", explicit:"M4 8 C12 32 20 32 28 16 Q36 0 44 16 Q52 32 60 16"},
		{name:"quadratic to cubic to S", shorthand:"M4 40 Q12 8 20 24 C28 40 36 40 44 24 S60 8 68 24", explicit:"M4 40 Q12 8 20 24 C28 40 36 40 44 24 C52 8 60 8 68 24"},
		{name:"arc to quadratic to T", shorthand:"M4 8 A12 8 0 0 1 28 16 Q36 32 44 16 T60 16", explicit:"M4 8 A12 8 0 0 1 28 16 Q36 32 44 16 Q52 0 60 16"},
		{name:"line to cubic to S", shorthand:"M4 8 L20 16 C28 32 36 32 44 16 S60 0 68 16", explicit:"M4 8 L20 16 C28 32 36 32 44 16 C52 0 60 0 68 16"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got,want:=render(tc.shorthand),render(tc.explicit); !bytes.Equal(got,want) {
				t.Fatalf("curve-family transition changed smooth Marker tangent")
			}
		})
	}
}

// L464 — non-curve commands reset smooth tangents for automatic Markers.
func TestNonCurveCommandsResetSmoothMarkerTangents(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="48" viewBox="0 0 80 48">
			<defs><marker id="arrow" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 8 8" refX="4" refY="4" orient="auto">
				<path d="M0 0 L8 4 L0 8 Z" fill="red"/>
			</marker></defs>
			<path d="%s" fill="none" stroke="none" marker-start="url(#arrow)"
				marker-mid="url(#arrow)" marker-end="url(#arrow)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width: 80, Height: 48})
		if err != nil { t.Fatalf("Render(%q): %v", pathData, err) }
		return append([]byte(nil), img.Pix...)
	}
	tests := []struct { name, shorthand, explicit string }{
		{name:"H before T", shorthand:"M4 8 Q12 32 20 16 H36 T52 16", explicit:"M4 8 Q12 32 20 16 H36 Q36 16 52 16"},
		{name:"V before S", shorthand:"M4 8 C12 32 20 32 28 16 V36 S44 20 52 36", explicit:"M4 8 C12 32 20 32 28 16 V36 C28 36 44 20 52 36"},
		{name:"closepath before T", shorthand:"M4 8 Q12 32 20 16 Z T36 8", explicit:"M4 8 Q12 32 20 16 Z Q4 8 36 8"},
		{name:"moveto before S", shorthand:"M4 8 C12 32 20 32 28 16 M44 36 S60 20 68 36", explicit:"M4 8 C12 32 20 32 28 16 M44 36 C44 36 60 20 68 36"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got,want:=render(tc.shorthand),render(tc.explicit); !bytes.Equal(got,want) {
				t.Fatalf("non-curve command leaked stale smooth Marker tangent")
			}
		})
	}
}

// L465 — mixed absolute/relative smooth sequences preserve Marker tangent directions.
func TestMixedAbsoluteRelativeSmoothSequencesMatchExplicitMarkerTangents(t *testing.T) {
	render := func(pathData string) []byte {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="112" height="56" viewBox="0 0 112 56">
			<defs><marker id="arrow" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 8 8" refX="4" refY="4" orient="auto">
				<path d="M0 0 L8 4 L0 8 Z" fill="red"/>
			</marker></defs>
			<path d="%s" fill="none" stroke="none" marker-start="url(#arrow)"
				marker-mid="url(#arrow)" marker-end="url(#arrow)"/>
		</svg>`, pathData))
		img, err := Render(src, Options{Width:112,Height:56})
		if err != nil { t.Fatalf("Render(%q): %v",pathData,err) }
		return append([]byte(nil),img.Pix...)
	}
	tests := []struct { name, shorthand, explicit string }{
		{name:"T t T", shorthand:"M4 40 Q12 8 20 24 T36 24 t16 0 T68 24", explicit:"M4 40 Q12 8 20 24 Q28 40 36 24 Q44 8 52 24 Q60 40 68 24"},
		{name:"S s S", shorthand:"M4 12 C12 40 20 40 28 24 S44 8 52 24 s16 16 24 0 S92 8 100 24", explicit:"M4 12 C12 40 20 40 28 24 C36 8 44 8 52 24 C60 40 68 40 76 24 C84 8 92 8 100 24"},
	}
	for _, tc := range tests {
		t.Run(tc.name,func(t *testing.T){
			if got,want:=render(tc.shorthand),render(tc.explicit); !bytes.Equal(got,want) {
				t.Fatalf("mixed absolute/relative smooth commands changed Marker output")
			}
		})
	}
}

// L468 — closed-subpath Start and End Markers use the wrapped join tangents.
func TestClosedSubpathStartEndMarkerOrientationsUseWrappedTangents(t *testing.T) {
	points := []pathPoint{
		{x:0, y:0},
		{x:10, y:0},
		{x:10, y:10},
		{x:0, y:0},
	}
	incoming := []pathPoint{
		{x:0, y:-10}, // closing segment tangent at the initial vertex
		{x:10, y:0},
		{x:0, y:10},
		{x:0, y:-10},
	}
	outgoing := []pathPoint{
		{x:10, y:0},
		{x:0, y:10},
		{x:-10, y:0},
		{},
	}

	start := markerOrientation("auto", points, incoming, outgoing, 0, true, 0)
	end := markerOrientation("auto", points, incoming, outgoing, 3, true, 2)
	startReverse := markerOrientation("auto-start-reverse", points, incoming, outgoing, 0, true, 0)
	const want = -45.0
	if math.Abs(start-want) > 1e-9 {
		t.Fatalf("closed marker-start angle = %v, want %v", start, want)
	}
	if math.Abs(end-want) > 1e-9 {
		t.Fatalf("closed marker-end angle = %v, want %v", end, want)
	}
	if math.Abs(startReverse-(want+180)) > 1e-9 {
		t.Fatalf("closed auto-start-reverse angle = %v, want %v", startReverse, want+180)
	}
}

// L469 — zero-length vertices at a closed seam inherit the nearest real tangents.
func TestClosedSubpathZeroLengthSeamInheritsMarkerTangents(t *testing.T) {
	points := []pathPoint{
		{x:0, y:0},
		{x:0, y:0}, // zero-length segment at the seam
		{x:10, y:0},
		{x:10, y:10},
		{x:0, y:0},
	}
	incoming := []pathPoint{
		{x:0, y:-10},
		{},
		{x:10, y:0},
		{x:0, y:10},
		{x:0, y:-10},
	}
	outgoing := []pathPoint{
		{},
		{x:10, y:0},
		{x:0, y:10},
		{x:-10, y:0},
		{},
	}
	for _, tc := range []struct {
		name string
		index, position int
	}{
		{name:"start", index:0, position:0},
		{name:"mid at duplicate seam vertex", index:1, position:1},
		{name:"end", index:4, position:2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := markerOrientation("auto", points, incoming, outgoing, tc.index, true, tc.position)
			if math.Abs(got-(-45)) > 1e-9 {
				t.Fatalf("closed zero-length seam Marker angle = %v, want -45", got)
			}
		})
	}
}


// L475 — fallback Marker tangents must remain stable for extreme finite vertices.
func TestMarkerOrientationFallbackTangentWithExtremeFiniteCoordinates(t *testing.T) {
	points := []pathPoint{
		{x: -math.MaxFloat64, y: -math.MaxFloat64},
		{x: math.MaxFloat64, y: math.MaxFloat64 / 2},
	}
	got := markerOrientation("auto", points, nil, nil, 0, false, 0)
	want := math.Atan2(1.5, 2) * 180 / math.Pi
	if !finiteMatrixValue(got) || math.Abs(got-want) > 1e-9 {
		t.Fatalf("extreme-coordinate fallback angle = %v, want %v", got, want)
	}
}

// L475 — finite angle inputs that overflow during unit conversion are rejected.
func TestParseMarkerAngleRejectsNonFiniteConvertedDegrees(t *testing.T) {
	for _, raw := range []string{"1e308rad", "1e308turn", "-1e308turn"} {
		t.Run(raw, func(t *testing.T) {
			if got := parseMarkerAngle(raw); got != 0 {
				t.Fatalf("parseMarkerAngle(%q) = %v, want safe zero fallback", raw, got)
			}
		})
	}
}


// L476 — percentage Marker references fall back rather than leaking overflow.
func TestMarkerReferenceCoordinatePercentageOverflowUsesFallback(t *testing.T) {
	if got := markerReferenceCoordinate("1e308%", 1e308, 17); got != 17 {
		t.Fatalf("overflowing percentage reference = %v, want fallback 17", got)
	}
	if got := markerReferenceCoordinate("50%", 1e308, 17); got != 5e307 {
		t.Fatalf("large finite percentage reference = %v, want 5e307", got)
	}
	if got := markerReferenceCoordinate("1e309", 1e308, 17); got != 17 {
		t.Fatalf("non-finite numeric reference = %v, want fallback 17", got)
	}
}

// L476 — transformed tangent directions remain finite for extreme finite inputs.
func TestTransformMarkerVectorsScalesExtremeFiniteInputs(t *testing.T) {
	vectors := []pathPoint{{x: math.MaxFloat64, y: math.MaxFloat64}}
	transform := matrix{a: math.MaxFloat64, d: math.MaxFloat64}
	got := transformMarkerVectors(vectors, transform)
	if len(got) != 1 || !finitePathPoint(got[0]) {
		t.Fatalf("transformed tangent = %#v, want one finite vector", got)
	}
	if math.Abs(got[0].x-1) > 1e-12 || math.Abs(got[0].y-1) > 1e-12 {
		t.Fatalf("transformed tangent = %#v, want direction (1,1)", got[0])
	}
}


// L477 — Render-level fixture for Marker unit scaling.
func renderMarkerIntegrationFixture(t *testing.T, markerUnits, strokeWidth, overflow string) *image.RGBA {
	t.Helper()
	if markerUnits == "" { markerUnits = "strokeWidth" }
	if overflow == "" { overflow = "hidden" }
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
		<defs><marker id="m" markerUnits="` + markerUnits + `" markerWidth="8" markerHeight="8" refX="0" refY="0" orient="auto" overflow="` + overflow + `">
			<path d="M0 -3 L6 0 L0 3 Z" fill="red"/>
		</marker></defs>
		<path d="M4 10 L20 10" fill="none" stroke="black" stroke-width="` + strokeWidth + `" marker-end="url(#m)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 40, Height: 20})
	if err != nil { t.Fatalf("Render() Marker fixture error = %v", err) }
	return img
}

func countMarkerRedPixels(img image.Image) int {
	count := 0
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.R > 200 && c.G < 40 && c.B < 40 && c.A > 200 { count++ }
		}
	}
	return count
}

func TestRenderMarkerUnitsStrokeWidthScalesMarkerFootprint(t *testing.T) {
	thin := renderMarkerIntegrationFixture(t, "strokeWidth", "1", "hidden")
	thick := renderMarkerIntegrationFixture(t, "strokeWidth", "4", "hidden")
	thinCount, thickCount := countMarkerRedPixels(thin), countMarkerRedPixels(thick)
	if thinCount == 0 || thickCount <= thinCount {
		t.Fatalf("strokeWidth Marker red pixels thin=%d thick=%d, want thick footprint larger", thinCount, thickCount)
	}
}

func TestRenderMarkerUnitsUserSpaceOnUseIgnoresStrokeWidth(t *testing.T) {
	thin := renderMarkerIntegrationFixture(t, "userSpaceOnUse", "1", "hidden")
	thick := renderMarkerIntegrationFixture(t, "userSpaceOnUse", "4", "hidden")
	thinCount, thickCount := countMarkerRedPixels(thin), countMarkerRedPixels(thick)
	if thinCount == 0 || thickCount != thinCount {
		t.Fatalf("userSpaceOnUse Marker red pixels thin=%d thick=%d, want equal non-zero footprints", thinCount, thickCount)
	}
}

func TestRenderMarkerNonScalingStrokeUnderNonUniformTransform(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
		<defs><marker id="m" markerUnits="strokeWidth" markerWidth="8" markerHeight="8" refX="0" refY="0" orient="auto"><path d="M0 -3 L6 0 L0 3 Z" fill="red"/></marker></defs>
		<g transform="scale(2 1)"><path d="M2 10 L10 10" fill="none" stroke="black" stroke-width="3" vector-effect="non-scaling-stroke" marker-end="url(#m)"/></g>
	</svg>`)
	img, err := Render(source, Options{Width: 40, Height: 20})
	if err != nil { t.Fatalf("Render() non-scaling Marker error = %v", err) }
	if got := countMarkerRedPixels(img); got == 0 { t.Fatal("non-scaling-stroke Marker produced no visible red pixels") }
}

func TestRenderMarkerViewportOverflowVisibleExpandsPaintedFootprint(t *testing.T) {
	clipped := renderMarkerOverflowFixture(t, "hidden")
	visible := renderMarkerOverflowFixture(t, "visible")
	clippedCount, visibleCount := countMarkerRedPixels(clipped), countMarkerRedPixels(visible)
	if clippedCount == 0 || visibleCount <= clippedCount {
		t.Fatalf("Marker overflow red pixels clipped=%d visible=%d, want visible overflow to paint more", clippedCount, visibleCount)
	}
}

func renderMarkerOverflowFixture(t *testing.T, overflow string) *image.RGBA {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
		<defs><marker id="m" class="overflow" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="0" orient="auto" overflow="` + overflow + `">
			<rect x="0" y="-4" width="16" height="8" fill="red"/>
		</marker></defs>
		<path d="M4 10 L20 10" fill="none" stroke="black" stroke-width="1" marker-end="url(#m)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 40, Height: 20})
	if err != nil { t.Fatalf("Render() Marker overflow fixture error = %v", err) }
	return img
}


// L478 — viewBox-space reference coordinates remain anchored through nested transforms.
func TestRenderMarkerViewBoxReferenceCoordinatesUnderNestedTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20" viewBox="0 0 32 20">
		<defs><marker id="mapped" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="4"
			viewBox="10 20 4 4" preserveAspectRatio="xMidYMid meet" refX="12" refY="22" orient="0">
			<rect x="10" y="20" width="4" height="4" fill="red"/>
		</marker></defs>
		<g transform="translate(3 2)"><g transform="scale(2 1)">
			<path d="M2 4 L2 4" fill="none" stroke="none" marker-end="url(#mapped)"/>
		</g></g>
	</svg>`)
	img, err := Render(src, Options{Width: 32, Height: 20})
	if err != nil { t.Fatalf("Render() nested Marker transform error = %v", err) }
	anchor := color.NRGBAModel.Convert(img.At(7, 6)).(color.NRGBA)
	if anchor.R < 200 || anchor.G > 30 || anchor.B > 30 || anchor.A < 240 {
		t.Fatalf("nested transformed Marker anchor = %#v, want opaque red at (7,6)", anchor)
	}
	unshifted := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	if unshifted.A != 0 {
		t.Fatalf("untransformed Marker anchor pixel = %#v, want transparent", unshifted)
	}
}

// L478 — the marker viewport clip is applied in world space after nested transforms.
func TestRenderMarkerViewBoxViewportClipUnderNestedTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20" viewBox="0 0 32 20">
		<defs><marker id="clip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
			viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0">
			<rect x="0" y="0" width="12" height="4" fill="red"/>
		</marker></defs>
		<g transform="translate(3 2)"><g transform="scale(2 1)">
			<path d="M2 6 L2 6" fill="none" stroke="none" marker-end="url(#clip)"/>
		</g></g>
	</svg>`)
	img, err := Render(src, Options{Width: 32, Height: 20})
	if err != nil { t.Fatalf("Render() nested Marker viewport error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(8, 8)).(color.NRGBA)
	if inside.R < 200 || inside.G > 30 || inside.B > 30 || inside.A < 240 {
		t.Fatalf("inside transformed Marker viewport = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(14, 8)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("outside transformed Marker viewport = %#v, want transparent", outside)
	}
}


// L479 — slice and none produce distinct Marker viewBox scaling for asymmetric content.
func TestRenderMarkerViewBoxSliceAndNoneHaveDistinctFootprints(t *testing.T) {
	render := func(preserve string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="` + preserve + `" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="1" fill="red"/>
			</marker></defs>
			<path d="M6 6 L6 6" fill="none" stroke="none" marker-end="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 20, Height: 12})
		if err != nil { t.Fatalf("Render() preserveAspectRatio=%q error = %v", preserve, err) }
		return img
	}
	slicePixels := countMarkerRedPixels(render("xMidYMid slice"))
	nonePixels := countMarkerRedPixels(render("none"))
	if slicePixels == 0 || nonePixels == 0 || slicePixels <= nonePixels {
		t.Fatalf("Marker red pixels slice=%d none=%d, want slice footprint larger than none", slicePixels, nonePixels)
	}
}

// L479 — transformed Marker viewport clipping remains active under rotate and skew.
func TestRenderMarkerViewportClippingUnderRotatedSkewedAncestor(t *testing.T) {
	render := func(overflow string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0"
				overflow="` + overflow + `">
				<rect x="0" y="0" width="14" height="4" fill="red"/>
			</marker></defs>
			<g transform="translate(12 8) rotate(27) skewX(18)">
				<path d="M4 8 L4 8" fill="none" stroke="none" marker-end="url(#m)"/>
			</g>
		</svg>`)
		img, err := Render(src, Options{Width: 48, Height: 32})
		if err != nil { t.Fatalf("Render() overflow=%q error = %v", overflow, err) }
		return img
	}
	clipped := countMarkerRedPixels(render("hidden"))
	visible := countMarkerRedPixels(render("visible"))
	if clipped == 0 || visible <= clipped {
		t.Fatalf("rotated/skewed Marker red pixels hidden=%d visible=%d, want visible overflow to extend paint", clipped, visible)
	}
}


// L480 — nested marker viewport clipping and rotated non-scaling placement.
func TestRenderNestedMarkerViewportClipsNestedMarkerPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">
		<defs>
			<marker id="inner" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="4"
				viewBox="0 0 8 4" preserveAspectRatio="none" refX="0" refY="2" orient="auto">
				<rect x="0" y="1" width="8" height="2" fill="red"/>
			</marker>
			<marker id="outer" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="2" orient="0">
				<path d="M0 2 L2 2" fill="none" stroke="none" marker-end="url(#inner)"/>
			</marker>
		</defs>
		<path d="M6 10 L6 10" fill="none" stroke="none" marker-end="url(#outer)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 20})
	if err != nil {
		t.Fatalf("Render() nested Marker viewport error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(9, 10)).(color.NRGBA)
	if inside.R < 200 || inside.G > 30 || inside.B > 30 || inside.A < 240 {
		t.Fatalf("nested Marker paint inside outer viewport = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(12, 10)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("nested Marker paint outside outer viewport = %#v, want transparent", outside)
	}
}

func TestRenderNonScalingMarkerUnderRotatedNonUniformTransformMatchesWorldGeometry(t *testing.T) {
	render := func(path, transform, vectorEffect string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="40">
			<defs><marker id="m" markerUnits="strokeWidth" markerWidth="5" markerHeight="5"
				viewBox="0 0 5 5" refX="0" refY="0" orient="auto">
				<path d="M0 -2 L4 0 L0 2 Z" fill="red"/>
			</marker></defs>
			<g transform="` + transform + `">
				<path d="` + path + `" fill="none" stroke="black" stroke-width="3"
					vector-effect="` + vectorEffect + `" marker-end="url(#m)"/>
			</g>
		</svg>`)
		img, err := Render(src, Options{Width: 32, Height: 40})
		if err != nil {
			t.Fatalf("Render() transformed Marker fixture error = %v", err)
		}
		return img
	}
	transformed := render("M2 4 L10 4", "translate(16 8) rotate(90) scale(2 1)", "non-scaling-stroke")
	worldSpace := render("M12 12 L12 28", "translate(0 0)", "none")
	for y := 0; y < 40; y++ {
		for x := 0; x < 32; x++ {
			got := color.NRGBAModel.Convert(transformed.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(worldSpace.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("transformed Marker pixel (%d,%d) = %#v, world-space equivalent = %#v", x, y, got, want)
			}
		}
	}
}


// L481 — percentage Marker reference coordinates match equivalent viewBox user units.
func TestRenderMarkerPercentageReferenceCoordinatesMatchViewBoxUnits(t *testing.T) {
	render := func(refX, refY string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="10 20 8 4" preserveAspectRatio="xMidYMid meet"
				refX="` + refX + `" refY="` + refY + `" orient="0">
				<rect x="10" y="20" width="8" height="4" fill="red"/>
			</marker></defs>
			<path d="M8 8 L8 8" fill="none" stroke="none" marker-end="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 24, Height: 16})
		if err != nil {
			t.Fatalf("Render() Marker refX=%q refY=%q error = %v", refX, refY, err)
		}
		return img
	}

	percentage := render("50%", "25%")
	numeric := render("14", "21")
	for y := 0; y < 16; y++ {
		for x := 0; x < 24; x++ {
			got := color.NRGBAModel.Convert(percentage.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(numeric.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("percentage reference pixel (%d,%d) = %#v, numeric viewBox-unit equivalent = %#v", x, y, got, want)
			}
		}
	}
}


// L482 — all marker positions on compound subpaths survive an affine transform.
func TestRenderCompoundSubpathMarkersUnderAffineTransformMatchWorldGeometry(t *testing.T) {
	render := func(path, transform string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="32">
			<defs><marker id="m" markerUnits="strokeWidth" markerWidth="3" markerHeight="3"
				viewBox="0 0 3 3" refX="0" refY="1.5" orient="auto-start-reverse">
				<path d="M0 0 L3 1.5 L0 3 Z" fill="red"/>
			</marker></defs>
			<g transform="` + transform + `">
				<path d="` + path + `" fill="none" stroke="black" stroke-width="1.5"
					vector-effect="non-scaling-stroke" marker-start="url(#m)"
					marker-mid="url(#m)" marker-end="url(#m)"/>
			</g>
		</svg>`)
		img, err := Render(src, Options{Width: 40, Height: 32})
		if err != nil {
			t.Fatalf("Render() compound-subpath Marker fixture error = %v", err)
		}
		return img
	}

	// matrix(1.2 0.4 0.7 1.5 8 6) maps:
	// (1,1)->(9.9,7.9), (5,1)->(14.7,9.5), (5,4)->(16.8,14),
	// (8,2)->(18.2,12.2), (11,2)->(21.8,13.4), (11,6)->(24.6,19.4).
	transformed := render("M1 1 L5 1 L5 4 M8 2 L11 2 L11 6",
		"matrix(1.2 0.4 0.7 1.5 8 6)")
	worldSpace := render("M9.9 7.9 L14.7 9.5 L16.8 14 M18.2 12.2 L21.8 13.4 L24.6 19.4",
		"matrix(1 0 0 1 0 0)")

	for y := 0; y < 32; y++ {
		for x := 0; x < 40; x++ {
			got := color.NRGBAModel.Convert(transformed.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(worldSpace.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("compound-subpath affine Marker pixel (%d,%d) = %#v, world-space equivalent = %#v", x, y, got, want)
			}
		}
	}
}


// L483 — marker properties address vertices across the complete path data.
func renderMarkerVertexPropertyFixture(t *testing.T, path, property string) image.Image {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20">
		<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
			viewBox="0 0 4 4" refX="2" refY="2" orient="0">
			<rect x="1" y="1" width="2" height="2" fill="red"/>
		</marker></defs>
		<path d="` + path + `" fill="none" stroke="none" ` + property + `="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 32, Height: 20})
	if err != nil {
		t.Fatalf("Render() property=%q path=%q error = %v", property, path, err)
	}
	return img
}

func markerRedPixelsNear(img image.Image, cx, cy int) int {
	count := 0
	for y := cy - 3; y <= cy+3; y++ {
		for x := cx - 3; x <= cx+3; x++ {
			if !image.Pt(x, y).In(img.Bounds()) {
				continue
			}
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.R > 200 && c.G < 40 && c.B < 40 && c.A > 200 {
				count++
			}
		}
	}
	return count
}

func TestRenderMarkerStartAndEndUseWholeCompoundPathEndpoints(t *testing.T) {
	path := "M4 5 L8 5 M14 5 L18 5"
	start := renderMarkerVertexPropertyFixture(t, path, "marker-start")
	if markerRedPixelsNear(start, 4, 5) == 0 {
		t.Fatal("marker-start missing at first vertex of complete path")
	}
	for _, point := range []image.Point{{8, 5}, {14, 5}, {18, 5}} {
		if got := markerRedPixelsNear(start, point.X, point.Y); got != 0 {
			t.Fatalf("marker-start unexpectedly painted near non-start vertex %v (%d red pixels)", point, got)
		}
	}

	end := renderMarkerVertexPropertyFixture(t, path, "marker-end")
	if markerRedPixelsNear(end, 18, 5) == 0 {
		t.Fatal("marker-end missing at final vertex of complete path")
	}
	for _, point := range []image.Point{{4, 5}, {8, 5}, {14, 5}} {
		if got := markerRedPixelsNear(end, point.X, point.Y); got != 0 {
			t.Fatalf("marker-end unexpectedly painted near non-end vertex %v (%d red pixels)", point, got)
		}
	}
}

func TestRenderMarkerMidCoversInteriorVerticesAcrossSubpathBoundary(t *testing.T) {
	img := renderMarkerVertexPropertyFixture(t, "M4 5 L8 5 M14 5 L18 5", "marker-mid")
	for _, point := range []image.Point{{8, 5}, {14, 5}} {
		if got := markerRedPixelsNear(img, point.X, point.Y); got == 0 {
			t.Fatalf("marker-mid missing at interior path vertex %v", point)
		}
	}
	for _, point := range []image.Point{{4, 5}, {18, 5}} {
		if got := markerRedPixelsNear(img, point.X, point.Y); got != 0 {
			t.Fatalf("marker-mid unexpectedly painted at complete-path endpoint %v (%d red pixels)", point, got)
		}
	}
}

func TestRenderClosedCompoundPathMarkersKeepGlobalEndpoints(t *testing.T) {
	path := "M4 5 L8 5 Z M14 5 L18 5 Z"
	start := renderMarkerVertexPropertyFixture(t, path, "marker-start")
	end := renderMarkerVertexPropertyFixture(t, path, "marker-end")
	if got := markerRedPixelsNear(start, 4, 5); got == 0 {
		t.Fatal("closed compound path marker-start missing at first path-data vertex")
	}
	if got := markerRedPixelsNear(start, 14, 5); got != 0 {
		t.Fatalf("closed compound path marker-start unexpectedly repeated at later subpath start (%d red pixels)", got)
	}
	if got := markerRedPixelsNear(end, 14, 5); got == 0 {
		t.Fatal("closed compound path marker-end missing at final path-data vertex")
	}
	if got := markerRedPixelsNear(end, 4, 5); got != 0 {
		t.Fatalf("closed compound path marker-end unexpectedly painted at first subpath start (%d red pixels)", got)
	}
}


// L484 — closed-subpath endpoint overlap follows marker painting order.
func TestRenderClosedSubpathStartAndEndMarkersPaintInDefinedOrder(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="24">
		<defs>
			<marker id="start" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" refX="2" refY="2" orient="0">
				<rect width="4" height="4" fill="red"/>
			</marker>
			<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" refX="2" refY="2" orient="0">
				<rect width="4" height="4" fill="lime"/>
			</marker>
			<marker id="end" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" refX="2" refY="2" orient="0">
				<rect width="4" height="4" fill="blue"/>
			</marker>
		</defs>
		<path d="M10 10 L18 10 L18 18 Z" fill="none" stroke="none"
			marker-start="url(#start)" marker-mid="url(#mid)" marker-end="url(#end)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 28, Height: 24})
	if err != nil {
		t.Fatalf("Render() closed-subpath marker-order fixture error = %v", err)
	}

	overlap := color.NRGBAModel.Convert(img.At(10, 10)).(color.NRGBA)
	if overlap.B < 200 || overlap.R > 40 || overlap.G > 40 || overlap.A < 240 {
		t.Fatalf("coincident closed-subpath start/end pixel = %#v, want end marker blue painted over start red", overlap)
	}
	for _, point := range []image.Point{{18, 10}, {18, 18}} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.G < 200 || got.R > 40 || got.B > 40 || got.A < 240 {
			t.Fatalf("mid marker pixel at %v = %#v, want lime", point, got)
		}
	}
}

func TestRenderMarkerMidPaintsAtClosedSubpathInteriorVerticesOnly(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="24">
		<defs><marker id="mid" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
			viewBox="0 0 4 4" refX="2" refY="2" orient="0">
			<rect width="4" height="4" fill="lime"/>
		</marker></defs>
		<path d="M10 10 L18 10 L18 18 Z" fill="none" stroke="none"
			marker-mid="url(#mid)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 28, Height: 24})
	if err != nil {
		t.Fatalf("Render() closed-subpath marker-mid fixture error = %v", err)
	}
	for _, point := range []image.Point{{18, 10}, {18, 18}} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.G < 200 || got.R > 40 || got.B > 40 || got.A < 240 {
			t.Fatalf("closed-subpath mid marker at %v = %#v, want lime", point, got)
		}
	}
	for _, point := range []image.Point{{10, 10}} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.A != 0 {
			t.Fatalf("closed-subpath mid unexpectedly painted at global endpoint %v: %#v", point, got)
		}
	}
}


// L485 — asymmetric marker artwork makes orientation differences measurable.
func renderAsymmetricMarkerOrientationFixture(t *testing.T, path, property, orient string) image.Image {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="24">
		<defs><marker id="arrow" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="4"
			viewBox="0 0 8 4" refX="1" refY="2" orient="` + orient + `">
			<path d="M1 2 L7 0 L7 4 Z" fill="red"/>
		</marker></defs>
		<path d="` + path + `" fill="none" stroke="none" ` + property + `="url(#arrow)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 28, Height: 24})
	if err != nil {
		t.Fatalf("Render() orientation=%q property=%q path=%q error = %v", orient, property, path, err)
	}
	return img
}

func assertMarkerImagesEqual(t *testing.T, got, want image.Image, description string) {
	t.Helper()
	if got.Bounds() != want.Bounds() {
		t.Fatalf("%s: bounds %v != %v", description, got.Bounds(), want.Bounds())
	}
	for y := got.Bounds().Min.Y; y < got.Bounds().Max.Y; y++ {
		for x := got.Bounds().Min.X; x < got.Bounds().Max.X; x++ {
			gc := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
			wc := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
			if gc != wc {
				t.Fatalf("%s: pixel (%d,%d) = %#v, expected %#v", description, x, y, gc, wc)
			}
		}
	}
}

func TestRenderMarkerAutoStartReverseMatchesExplicitHalfTurn(t *testing.T) {
	path := "M8 12 L20 12"
	autoReverse := renderAsymmetricMarkerOrientationFixture(t, path, "marker-start", "auto-start-reverse")
	explicitReverse := renderAsymmetricMarkerOrientationFixture(t, path, "marker-start", "180deg")
	assertMarkerImagesEqual(t, autoReverse, explicitReverse, "auto-start-reverse at horizontal marker-start")
}

func TestRenderMarkerAutoSharpJoinMatchesExplicitBisectorAngle(t *testing.T) {
	path := "M8 16 L16 16 L16 8"
	autoMid := renderAsymmetricMarkerOrientationFixture(t, path, "marker-mid", "auto")
	explicitBisector := renderAsymmetricMarkerOrientationFixture(t, path, "marker-mid", "-45deg")
	assertMarkerImagesEqual(t, autoMid, explicitBisector, "auto at east-to-north sharp join")
}


// L486 — explicit marker angle units and closed-subpath seam orientation.
func TestRenderMarkerExplicitAngleUnitsAreEquivalent(t *testing.T) {
	path := "M8 12 L20 12"
	reference := renderAsymmetricMarkerOrientationFixture(t, path, "marker-start", "90deg")
	for _, orient := range []string{"100grad", "1.5707963267948966rad", "0.25turn"} {
		t.Run(orient, func(t *testing.T) {
			got := renderAsymmetricMarkerOrientationFixture(t, path, "marker-start", orient)
			assertMarkerImagesEqual(t, got, reference, "equivalent explicit marker angle "+orient)
		})
	}
}

func TestRenderMarkerAutoAtClosedSubpathSeamMatchesBisector(t *testing.T) {
	path := "M8 12 L16 12 L16 8 Z"
	auto := renderAsymmetricMarkerOrientationFixture(t, path, "marker-start", "auto")
	// The incoming closing segment points (-8,4); the outgoing segment points (8,0).
	// Their normalized-vector bisector is approximately 76.71747441146101 degrees.
	explicit := renderAsymmetricMarkerOrientationFixture(t, path, "marker-start", "76.71747441146101deg")
	assertMarkerImagesEqual(t, auto, explicit, "auto orientation at closed-subpath seam")
}


// L487 — degenerate path vertices retain a deterministic marker orientation.
func TestRenderMarkerAutoRepeatedVertexInheritsNonZeroTangent(t *testing.T) {
	path := "M8 12 L8 12 L20 12"
	auto := renderAsymmetricMarkerOrientationFixture(t, path, "marker-mid", "auto")
	explicit := renderAsymmetricMarkerOrientationFixture(t, path, "marker-mid", "0deg")
	assertMarkerImagesEqual(t, auto, explicit, "auto at repeated vertex inherits eastward non-zero tangent")
}

func TestRenderMarkerAutoAllZeroLengthPathMatchesZeroAngle(t *testing.T) {
	path := "M12 12 L12 12 L12 12"
	auto := renderAsymmetricMarkerOrientationFixture(t, path, "marker-start", "auto")
	explicit := renderAsymmetricMarkerOrientationFixture(t, path, "marker-start", "0deg")
	assertMarkerImagesEqual(t, auto, explicit, "auto orientation on an all-zero-length path")
}


// L488 — SVG 2 defines the exact reversal fallback as the incoming direction.
func TestRenderMarkerAutoReversalUsesIncomingDirection(t *testing.T) {
	path := "M8 12 L16 12 L8 12"
	auto := renderAsymmetricMarkerOrientationFixture(t, path, "marker-mid", "auto")
	incoming := renderAsymmetricMarkerOrientationFixture(t, path, "marker-mid", "0deg")
	assertMarkerImagesEqual(t, auto, incoming, "auto at exact 180-degree reversal uses incoming direction")
}

func TestRenderMarkerAutoMultipleRepeatedVerticesKeepDirection(t *testing.T) {
	withRepeatedVertices := renderAsymmetricMarkerOrientationFixture(t, "M8 12 L8 12 L8 12 L20 12", "marker-mid", "auto")
	singleRepeatedVertex := renderAsymmetricMarkerOrientationFixture(t, "M8 12 L8 12 L20 12", "marker-mid", "auto")
	assertMarkerImagesEqual(t, withRepeatedVertices, singleRepeatedVertex, "multiple zero-length vertices inherit the same eastward direction")
}

 
// L489 — open-subpath endpoint directionality skips zero-length segments.
func TestRenderMarkerAutoStartSkipsLeadingZeroLengthSegments(t *testing.T) {
	path := "M8 12 L8 12 L8 12 L20 12"
	auto := renderAsymmetricMarkerOrientationFixture(t, path, "marker-start", "auto")
	explicit := renderAsymmetricMarkerOrientationFixture(t, path, "marker-start", "0deg")
	assertMarkerImagesEqual(t, auto, explicit, "open-subpath start inherits direction from first following non-zero segment")
}

func TestRenderMarkerAutoEndSkipsTrailingZeroLengthSegments(t *testing.T) {
	path := "M8 12 L20 12 L20 12 L20 12"
	auto := renderAsymmetricMarkerOrientationFixture(t, path, "marker-end", "auto")
	explicit := renderAsymmetricMarkerOrientationFixture(t, path, "marker-end", "0deg")
	assertMarkerImagesEqual(t, auto, explicit, "open-subpath end inherits direction from last preceding non-zero segment")
}

func TestRenderMarkerAutoAllZeroLengthEndUsesPositiveXAxis(t *testing.T) {
	path := "M12 12 L12 12 L12 12"
	auto := renderAsymmetricMarkerOrientationFixture(t, path, "marker-end", "auto")
	explicit := renderAsymmetricMarkerOrientationFixture(t, path, "marker-end", "0deg")
	assertMarkerImagesEqual(t, auto, explicit, "all-zero-length open-subpath end uses positive X direction")
}


// L490 — marker-start and marker-end apply to SVG basic shapes via their equivalent paths.
func TestRenderMarkerStartAndEndApplyToSVGBasicShapes(t *testing.T) {
	tests := []struct {
		name       string
		element    string
		first      image.Point
		last       image.Point
	}{
		{name: "line", element: `<line x1="4" y1="10" x2="20" y2="10"/>`, first: image.Pt(4, 10), last: image.Pt(20, 10)},
		{name: "polyline", element: `<polyline points="4,10 12,6 20,10"/>`, first: image.Pt(4, 10), last: image.Pt(20, 10)},
		{name: "polygon", element: `<polygon points="4,6 20,6 12,18"/>`, first: image.Pt(4, 6), last: image.Pt(4, 6)},
		{name: "rect", element: `<rect x="4" y="6" width="16" height="12"/>`, first: image.Pt(4, 6), last: image.Pt(4, 6)},
		{name: "circle", element: `<circle cx="12" cy="12" r="6"/>`, first: image.Pt(18, 12), last: image.Pt(18, 12)},
		{name: "ellipse", element: `<ellipse cx="12" cy="12" rx="8" ry="4"/>`, first: image.Pt(20, 12), last: image.Pt(20, 12)},
	}

	render := func(t *testing.T, element, property string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="24">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" refX="2" refY="2" orient="0">
				<rect width="4" height="4" fill="red"/>
			</marker></defs>
			` + element + ` fill="none" stroke="none" ` + property + `="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 28, Height: 24})
		if err != nil {
			t.Fatalf("Render() %s %s fixture error = %v", property, element, err)
		}
		return img
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := render(t, tt.element, "marker-start")
			if got := markerRedPixelsNear(start, tt.first.X, tt.first.Y); got == 0 {
				t.Fatalf("marker-start missing at equivalent-path first vertex %v", tt.first)
			}
			end := render(t, tt.element, "marker-end")
			if got := markerRedPixelsNear(end, tt.last.X, tt.last.Y); got == 0 {
				t.Fatalf("marker-end missing at equivalent-path final vertex %v", tt.last)
			}
		})
	}
}


// L491 — SVG basic-shape marker orientation matches equivalent path geometry.
func TestRenderSVGBasicShapeMarkerOrientationMatchesEquivalentPath(t *testing.T) {
	tests := []struct {
		name, element, path string
	}{
		{name: "line", element: `<line x1="4" y1="10" x2="20" y2="10"/>`, path: `M4 10 L20 10`},
		{name: "polyline", element: `<polyline points="4,10 12,6 20,10"/>`, path: `M4 10 L12 6 L20 10`},
		{name: "polygon", element: `<polygon points="4,6 20,6 12,18"/>`, path: `M4 6 L20 6 L12 18 Z`},
		{name: "rect", element: `<rect x="4" y="6" width="16" height="12"/>`, path: `M4 6 H20 V18 H4 Z`},
		{name: "circle", element: `<circle cx="12" cy="12" r="6"/>`, path: `M18 12 A6 6 0 0 1 12 18 A6 6 0 0 1 6 12 A6 6 0 0 1 12 6 A6 6 0 0 1 18 12 Z`},
		{name: "ellipse", element: `<ellipse cx="12" cy="12" rx="8" ry="4"/>`, path: `M20 12 A8 4 0 0 1 12 16 A8 4 0 0 1 4 12 A8 4 0 0 1 12 8 A8 4 0 0 1 20 12 Z`},
	}
	render := func(t *testing.T, geometry, markerProperty string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="24">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
				viewBox="0 0 6 6" refX="1" refY="3" orient="auto">
				<path d="M0 0 L6 3 L0 6 Z" fill="red"/>
			</marker></defs>
			` + geometry + ` fill="none" stroke="none" ` + markerProperty + `="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 28, Height: 24})
		if err != nil {
			t.Fatalf("Render() geometry %q property %s: %v", geometry, markerProperty, err)
		}
		return img
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, property := range []string{"marker-start", "marker-mid", "marker-end"} {
				got := render(t, tt.element, property)
				want := render(t, `<path d="`+tt.path+`"/>`, property)
				assertMarkerImagesEqual(t, got, want, tt.name+" "+property+" versus equivalent path")
			}
		})
	}
}


// L492 — basic-shape auto-start-reverse and fixed-angle marker parity.
func TestRenderSVGBasicShapeMarkerOrientationsMatchEquivalentPath(t *testing.T) {
	tests := []struct {
		name, element, path string
	}{
		{name: "line", element: `<line x1="4" y1="10" x2="20" y2="10"/>`, path: `M4 10 L20 10`},
		{name: "polyline", element: `<polyline points="4,10 12,6 20,10"/>`, path: `M4 10 L12 6 L20 10`},
		{name: "polygon", element: `<polygon points="4,6 20,6 12,18"/>`, path: `M4 6 L20 6 L12 18 Z`},
		{name: "rect", element: `<rect x="4" y="6" width="16" height="12"/>`, path: `M4 6 H20 V18 H4 Z`},
		{name: "circle", element: `<circle cx="12" cy="12" r="6"/>`, path: `M18 12 A6 6 0 0 1 12 18 A6 6 0 0 1 6 12 A6 6 0 0 1 12 6 A6 6 0 0 1 18 12 Z`},
		{name: "ellipse", element: `<ellipse cx="12" cy="12" rx="8" ry="4"/>`, path: `M20 12 A8 4 0 0 1 12 16 A8 4 0 0 1 4 12 A8 4 0 0 1 12 8 A8 4 0 0 1 20 12 Z`},
	}
	render := func(t *testing.T, geometry, property, orient string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="24">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
				viewBox="0 0 6 6" refX="1" refY="3" orient="` + orient + `">
				<path d="M0 0 L6 3 L0 6 Z" fill="red"/>
			</marker></defs>
			` + geometry + ` fill="none" stroke="none" ` + property + `="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 28, Height: 24})
		if err != nil {
			t.Fatalf("Render() geometry %q property %s orient %s: %v", geometry, property, orient, err)
		}
		return img
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, orient := range []string{"auto-start-reverse", "90deg", "0.25turn"} {
				for _, property := range []string{"marker-start", "marker-mid", "marker-end"} {
					got := render(t, tt.element, property, orient)
					want := render(t, `<path d="`+tt.path+`"/>`, property, orient)
					assertMarkerImagesEqual(t, got, want, tt.name+" "+property+" orient="+orient+" versus equivalent path")
				}
			}
		})
	}
}


// L493 — degenerate SVG basic-shape markers match their equivalent path forms.
func TestRenderDegenerateSVGBasicShapeMarkersMatchEquivalentPath(t *testing.T) {
	tests := []struct {
		name, element, path string
	}{
		{name: "zero-length line", element: `<line x1="12" y1="12" x2="12" y2="12"/>`, path: `M12 12 L12 12`},
		{name: "repeated polyline vertices", element: `<polyline points="8,12 12,12 12,12 20,12"/>`, path: `M8 12 L12 12 L12 12 L20 12`},
		{name: "collapsed polygon", element: `<polygon points="8,12 12,12 20,12"/>`, path: `M8 12 L12 12 L20 12 Z`},
		{name: "zero-width rectangle", element: `<rect x="12" y="6" width="0" height="12"/>`, path: `M12 6 V18 H12 Z`},
		{name: "zero-height rectangle", element: `<rect x="6" y="12" width="12" height="0"/>`, path: `M6 12 H18 V12 H6 Z`},
		{name: "zero-radius circle", element: `<circle cx="12" cy="12" r="0"/>`, path: `M12 12 A0 0 0 0 1 12 12 Z`},
		{name: "zero-x-radius ellipse", element: `<ellipse cx="12" cy="12" rx="0" ry="5"/>`, path: `M12 12 A0 5 0 0 1 12 17 A0 5 0 0 1 12 12 A0 5 0 0 1 12 7 A0 5 0 0 1 12 12 Z`},
		{name: "zero-y-radius ellipse", element: `<ellipse cx="12" cy="12" rx="7" ry="0"/>`, path: `M19 12 A7 0 0 0 1 12 12 A7 0 0 0 1 5 12 A7 0 0 0 1 12 12 A7 0 0 1 19 12 Z`},
	}
	render := func(t *testing.T, geometry, property string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="24">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
				viewBox="0 0 6 6" refX="1" refY="3" orient="auto-start-reverse">
				<path d="M0 0 L6 3 L0 6 Z" fill="red"/>
			</marker></defs>
			` + geometry + ` fill="none" stroke="none" ` + property + `="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 28, Height: 24})
		if err != nil {
			t.Fatalf("Render() geometry %q property %s: %v", geometry, property, err)
		}
		return img
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, property := range []string{"marker-start", "marker-mid", "marker-end"} {
				got := render(t, tt.element, property)
				want := render(t, `<path d="`+tt.path+`"/>`, property)
				assertMarkerImagesEqual(t, got, want, tt.name+" "+property+" versus equivalent path")
			}
		})
	}
}


// L494 — rounded rectangle marker endpoints match its equivalent cubic path.
func TestRenderRoundedRectMarkerEndpointsMatchEquivalentPath(t *testing.T) {
	tests := []struct {
		name, rect, path string
	}{
		{
			name: "independent radii",
			rect: `<rect x="4" y="4" width="20" height="16" rx="4" ry="3"/>`,
			path: `M8 4 H20 C22.209139 4 24 5.343146 24 7 V17 C24 18.656854 22.209139 20 20 20 H8 C5.790861 20 4 18.656854 4 17 V7 C4 5.343146 5.790861 4 8 4 Z`,
		},
		{
			name: "rx inherited by ry",
			rect: `<rect x="4" y="4" width="20" height="16" rx="4"/>`,
			path: `M8 4 H20 C22.209139 4 24 5.790861 24 8 V16 C24 18.209139 22.209139 20 20 20 H8 C5.790861 20 4 18.209139 4 16 V8 C4 5.790861 5.790861 4 8 4 Z`,
		},
		{
			name: "radii clamped to half dimensions",
			rect: `<rect x="4" y="4" width="20" height="16" rx="40" ry="40"/>`,
			path: `M14 4 H14 C19.522847 4 24 7.581722 24 12 V12 C24 16.418278 19.522847 20 14 20 H14 C8.477153 20 4 16.418278 4 12 V12 C4 7.581722 8.477153 4 14 4 Z`,
		},
	}
	render := func(t *testing.T, geometry, property string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="24">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
				viewBox="0 0 6 6" refX="1" refY="3" orient="auto">
				<path d="M0 0 L6 3 L0 6 Z" fill="red"/>
			</marker></defs>
			` + geometry + ` fill="none" stroke="none" ` + property + `="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 28, Height: 24})
		if err != nil {
			t.Fatalf("Render() geometry %q property %s: %v", geometry, property, err)
		}
		return img
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, property := range []string{"marker-start", "marker-end"} {
				got := render(t, tt.rect, property)
				want := render(t, `<path d="`+tt.path+`"/>`, property)
				assertMarkerImagesEqual(t, got, want, tt.name+" "+property+" versus equivalent cubic path")
			}
		})
	}
}


// L495 — rounded rectangle marker-mid vertices match equivalent cubic paths.
func TestRenderRoundedRectMarkerMidMatchesEquivalentCubicPath(t *testing.T) {
	tests := []struct {
		name, rect, path string
	}{
		{
			name: "independent radii",
			rect: `<rect x="4" y="4" width="20" height="16" rx="4" ry="3"/>`,
			path: `M8 4 H20 C22.209139 4 24 5.343146 24 7 V17 C24 18.656854 22.209139 20 20 20 H8 C5.790861 20 4 18.656854 4 17 V7 C4 5.343146 5.790861 4 8 4 Z`,
		},
		{
			name: "rx inherited",
			rect: `<rect x="4" y="4" width="20" height="16" rx="4"/>`,
			path: `M8 4 H20 C22.209139 4 24 5.790861 24 8 V16 C24 18.209139 22.209139 20 20 20 H8 C5.790861 20 4 18.209139 4 16 V8 C4 5.790861 5.790861 4 8 4 Z`,
		},
		{
			name: "clamped radii",
			rect: `<rect x="4" y="4" width="20" height="16" rx="40" ry="40"/>`,
			path: `M14 4 H14 C19.522847 4 24 7.581722 24 12 V12 C24 16.418278 19.522847 20 14 20 H14 C8.477153 20 4 16.418278 4 12 V12 C4 7.581722 8.477153 4 14 4 Z`,
		},
	}
	render := func(t *testing.T, geometry, orient string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="24">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
				viewBox="0 0 6 6" refX="1" refY="3" orient="` + orient + `">
				<path d="M0 0 L6 3 L0 6 Z" fill="red"/>
			</marker></defs>
			` + geometry + ` fill="none" stroke="none" marker-mid="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 28, Height: 24})
		if err != nil {
			t.Fatalf("Render() geometry %q orient %s: %v", geometry, orient, err)
		}
		return img
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, orient := range []string{"auto", "auto-start-reverse", "90deg"} {
				got := render(t, tt.rect, orient)
				want := render(t, `<path d="`+tt.path+`"/>`, orient)
				assertMarkerImagesEqual(t, got, want, tt.name+" marker-mid orient="+orient+" versus equivalent cubic path")
			}
		})
	}
}


// L496 — invalid negative basic-shape dimensions are rejected before markers render.
func TestRenderMarkersOnInvalidNegativeBasicShapesReturnsGeometryError(t *testing.T) {
	tests := []struct {
		name, element, wantError string
	}{
		{
			name: "negative rectangle width",
			element: `<rect x="8" y="8" width="-4" height="6" marker-end="url(#m)"/>`,
			wantError: "negative rectangle dimensions",
		},
		{
			name: "negative rectangle height",
			element: `<rect x="8" y="8" width="6" height="-4" marker-start="url(#m)"/>`,
			wantError: "negative rectangle dimensions",
		},
		{
			name: "negative circle radius",
			element: `<circle cx="12" cy="12" r="-2" marker-mid="url(#m)"/>`,
			wantError: "negative ellipse radius",
		},
		{
			name: "negative ellipse x radius",
			element: `<ellipse cx="12" cy="12" rx="-2" ry="4" marker-end="url(#m)"/>`,
			wantError: "negative ellipse radius",
		},
		{
			name: "negative ellipse y radius",
			element: `<ellipse cx="12" cy="12" rx="4" ry="-2" marker-start="url(#m)"/>`,
			wantError: "negative ellipse radius",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="24">
				<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6">
					<path d="M0 0 L6 3 L0 6 Z" fill="red"/>
				</marker></defs>
				` + tt.element + `
			</svg>`)
			_, err := Render(src, Options{Width: 28, Height: 24})
			if err == nil || !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("Render() error = %v, want error containing %q", err, tt.wantError)
			}
		})
	}
}


// L497 — basic-shape markers under element and ancestor transforms match equivalent Path geometry.
func TestRenderBasicShapeMarkersUnderNestedTransformsMatchEquivalentPath(t *testing.T) {
	render := func(geometry string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="40">
			<defs><marker id="m" markerUnits="strokeWidth" markerWidth="5" markerHeight="5"
				viewBox="0 0 5 5" refX="1" refY="2.5" orient="auto-start-reverse">
				<path d="M0 0 L5 2.5 L0 5 Z" fill="red"/>
			</marker></defs>
			<g transform="translate(8 5) rotate(17 14 12)">
				<g transform="matrix(1.1 0.25 0.15 0.9 2 1)">
					` + geometry + ` fill="none" stroke="black" stroke-width="1.5"
						marker-start="url(#m)" marker-mid="url(#m)" marker-end="url(#m)"/>
				</g>
			</g>
		</svg>`)
		img, err := Render(src, Options{Width: 48, Height: 40})
		if err != nil {
			t.Fatalf("Render() geometry %q: %v", geometry, err)
		}
		return img
	}
	rect := `<rect x="7" y="6" width="14" height="12" transform="skewX(9)"/>`
	path := `<path d="M7 6 H21 V18 H7 Z" transform="skewX(9)"/>`
	assertMarkerImagesEqual(t, render(rect), render(path), "nested affine transforms: rect versus equivalent Path with start/mid/end markers")
}

// L498 — verify that each SVG basic-shape branch actually paints marker artwork.
func TestRenderMarkersAreVisibleAtExpectedVerticesOnAllBasicShapes(t *testing.T) {
	tests := []struct {
		name, element string
		start, end image.Point
		mid *image.Point
	}{
		{name: "line", element: `<line x1="4" y1="10" x2="24" y2="10"/>`, start: image.Pt(4, 10), end: image.Pt(24, 10)},
		{name: "polyline", element: `<polyline points="4,10 14,6 24,10"/>`, start: image.Pt(4, 10), end: image.Pt(24, 10), mid: pointPtr(image.Pt(14, 6))},
		{name: "polygon", element: `<polygon points="4,6 24,6 14,20"/>`, start: image.Pt(4, 6), end: image.Pt(4, 6), mid: pointPtr(image.Pt(24, 6))},
		{name: "rect", element: `<rect x="4" y="6" width="20" height="14"/>`, start: image.Pt(4, 6), end: image.Pt(4, 6), mid: pointPtr(image.Pt(24, 6))},
		{name: "circle", element: `<circle cx="14" cy="13" r="8"/>`, start: image.Pt(22, 13), end: image.Pt(22, 13)},
		{name: "ellipse", element: `<ellipse cx="14" cy="13" rx="9" ry="5"/>`, start: image.Pt(23, 13), end: image.Pt(23, 13)},
	}
	render := func(t *testing.T, element, property string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="28">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
				viewBox="0 0 6 6" refX="3" refY="3" orient="0">
				<rect width="6" height="6" fill="red"/>
			</marker></defs>
			` + strings.TrimSuffix(element, "/>") + ` fill="none" stroke="none" ` + property + `="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 32, Height: 28})
		if err != nil {
			t.Fatalf("Render() %s: %v", property, err)
		}
		return img
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, endpoint := range []struct {
				property string
				point image.Point
			}{{"marker-start", tt.start}, {"marker-end", tt.end}} {
				img := render(t, tt.element, endpoint.property)
				if got := markerRedPixelsNear(img, endpoint.point.X, endpoint.point.Y); got == 0 {
					t.Errorf("%s artwork not visible near spec endpoint %v", endpoint.property, endpoint.point)
				}
			}
			if tt.mid != nil {
				img := render(t, tt.element, "marker-mid")
				if got := markerRedPixelsNear(img, tt.mid.X, tt.mid.Y); got == 0 {
					t.Errorf("marker-mid artwork not visible near intermediate vertex %v", *tt.mid)
				}
			}
		})
	}
}

func pointPtr(point image.Point) *image.Point { return &point }


// L499 — omitted marker overflow has the same clipped viewport behavior as hidden.
func TestRenderMarkerOverflowDefaultsToHiddenUnderAffineTransforms(t *testing.T) {
	render := func(t *testing.T, overflow, inlineStyle, stylesheet string) image.Image {
		t.Helper()
		overflowAttribute := ""
		if overflow != "" {
			overflowAttribute = ` overflow="` + overflow + `"`
		}
		styleAttribute := ""
		if inlineStyle != "" {
			styleAttribute = ` style="overflow:` + inlineStyle + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="40">
			<style>` + stylesheet + `</style>
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				refX="0" refY="2" orient="auto"` + overflowAttribute + styleAttribute + `>
				<rect x="0" y="0" width="10" height="4" fill="red"/>
			</marker></defs>
			<g transform="translate(7 4) rotate(23 12 12)">
				<g transform="matrix(1.3 0.2 0.35 0.8 1 2)">
					<path d="M10 14 L28 14" fill="none" stroke="none" marker-start="url(#m)"/>
				</g>
			</g>
		</svg>`)
		img, err := Render(src, Options{Width: 48, Height: 40})
		if err != nil {
			t.Fatalf("Render() overflow=%q style=%q: %v", overflow, inlineStyle, err)
		}
		return img
	}
	defaultOverflow := render(t, "", "", "")
	hiddenOverflow := render(t, "hidden", "", "")
	visibleOverflow := render(t, "visible", "", "")
	autoOverflow := render(t, "auto", "", "")
	scrollOverflow := render(t, "scroll", "", "")
	styleVisible := render(t, "hidden", "visible", "")
	styleHidden := render(t, "visible", "hidden", "")
	sheetVisible := render(t, "hidden", "", "marker { overflow: visible }")
	sheetHidden := render(t, "visible", "", "marker { overflow: hidden }")
	assertMarkerImagesEqual(t, defaultOverflow, hiddenOverflow, "omitted marker overflow versus explicit hidden")
	assertMarkerImagesEqual(t, autoOverflow, visibleOverflow, "explicit auto overflow versus visible")
	assertMarkerImagesEqual(t, scrollOverflow, hiddenOverflow, "explicit scroll overflow versus hidden")
	assertMarkerImagesEqual(t, styleVisible, visibleOverflow, "inline CSS overflow:visible overrides presentation overflow:hidden")
	assertMarkerImagesEqual(t, styleHidden, hiddenOverflow, "inline CSS overflow:hidden overrides presentation overflow:visible")
	assertMarkerImagesEqual(t, sheetVisible, visibleOverflow, "stylesheet overflow:visible overrides presentation overflow:hidden")
	assertMarkerImagesEqual(t, sheetHidden, hiddenOverflow, "stylesheet overflow:hidden overrides presentation overflow:visible")

	countRed := func(img image.Image) int {
		count := 0
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
				if c.R > 200 && c.G < 40 && c.B < 40 && c.A > 200 {
					count++
				}
			}
		}
		return count
	}
	if visible, clipped := countRed(visibleOverflow), countRed(hiddenOverflow); visible <= clipped {
		t.Fatalf("overflow=visible red pixels = %d, want more than clipped default/hidden count %d", visible, clipped)
	}
}


// L503 — closed basic shapes place marker-end on the exact marker-start seam vertex.
func TestRenderClosedBasicShapeMarkerEndUsesStartSeam(t *testing.T) {
	shapes := []struct {
		name, element string
	}{
		{"rect", `<rect x="5" y="5" width="20" height="16"/>`},
		{"polygon", `<polygon points="5,5 25,5 15,21"/>`},
		{"circle", `<circle cx="15" cy="13" r="8"/>`},
		{"ellipse", `<ellipse cx="15" cy="13" rx="10" ry="6"/>`},
	}
	render := func(t *testing.T, element, property, orient string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="28">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="7" markerHeight="7"
				viewBox="0 0 7 7" refX="1" refY="3.5" orient="` + orient + `">
				<path d="M0 0 L7 3.5 L0 7 Z" fill="red"/>
			</marker></defs>
			` + strings.TrimSuffix(element, "/>") + ` fill="none" stroke="none" ` + property + `="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 32, Height: 28})
		if err != nil {
			t.Fatalf("Render() %s %s orient=%s: %v", element, property, orient, err)
		}
		return img
	}
	for _, shape := range shapes {
		t.Run(shape.name, func(t *testing.T) {
			for _, pair := range []struct{ startOrient, endOrient, label string }{
				{"0", "0", "fixed"},
				{"auto", "auto", "auto"},
				{"auto-start-reverse", "auto", "auto-start-reverse"},
			} {
				start := render(t, shape.element, "marker-start", pair.startOrient)
				end := render(t, shape.element, "marker-end", pair.endOrient)
				assertMarkerImagesEqual(t, start, end, shape.name+" marker-start/end seam ("+pair.label+")")
			}
		})
	}
}


// L506 — CSS selector specificity and !important precedence for marker overflow.
func TestRenderMarkerOverflowCascadeSpecificityAndImportant(t *testing.T) {
	render := func(t *testing.T, stylesheet string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="40">
			<style>` + stylesheet + `</style>
			<defs><marker id="m" class="overflow" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				refX="0" refY="2" orient="auto">
				<rect x="0" y="0" width="10" height="4" fill="red"/>
			</marker></defs>
			<path d="M10 14 L28 14" fill="none" stroke="none" marker-start="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 48, Height: 40})
		if err != nil {
			t.Fatalf("Render() stylesheet %q: %v", stylesheet, err)
		}
		return img
	}
	visible := render(t, `marker { overflow: visible }`)
	hidden := render(t, `marker { overflow: hidden }`)

	tests := []struct {
		name, css string
		want image.Image
	}{
		{
			name: "class beats type regardless of source order",
			css: `.overflow { overflow: visible } marker { overflow: hidden }`,
			want: visible,
		},
		{
			name: "id beats class regardless of source order",
			css: `.overflow { overflow: hidden } #m { overflow: visible }`,
			want: visible,
		},
		{
			name: "later equal-specificity rule wins",
			css: `.overflow { overflow: visible } .overflow { overflow: hidden }`,
			want: hidden,
		},
		{
			name: "important lower specificity beats normal id",
			css: `#m { overflow: hidden } marker { overflow: visible !important }`,
			want: visible,
		},
		{
			name: "important id beats important class",
			css: `.overflow { overflow: hidden !important } #m { overflow: visible !important }`,
			want: visible,
		},
		{
			name: "later equal-specificity important rule wins",
			css: `.overflow { overflow: visible !important } .overflow { overflow: hidden !important }`,
			want: hidden,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertMarkerImagesEqual(t, render(t, tt.css), tt.want, tt.name)
		})
	}
}

// L506 — marker-mid applies to authored path vertices, not curve-flattening samples.
func TestRenderMarkerMidIgnoresCurveSubdivisionSamples(t *testing.T) {
	render := func(t *testing.T, markerAttribute string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="32">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
				viewBox="0 0 6 6" refX="3" refY="3" orient="0">
				<rect width="6" height="6" fill="red"/>
			</marker></defs>
			<path d="M4 26 C8 2 30 2 36 26" fill="none" stroke="none" ` + markerAttribute + `/>
		</svg>`)
		img, err := Render(src, Options{Width: 40, Height: 32})
		if err != nil {
			t.Fatalf("Render() marker attribute %q: %v", markerAttribute, err)
		}
		return img
	}
	withoutMarker := render(t, "")
	withMid := render(t, `marker-mid="url(#m)"`)
	assertMarkerImagesEqual(t, withMid, withoutMarker, "a single cubic segment has no interior SVG path vertex for marker-mid")
}


// L507 — circle and ellipse markers follow their four-quarter-arc equivalent paths.
func TestRenderCircleEllipseMarkersMatchEquivalentArcPaths(t *testing.T) {
	tests := []struct {
		name, shape, path string
	}{
		{
			name: "circle",
			shape: `<circle cx="15" cy="13" r="8"/>`,
			path: `M23 13 A8 8 0 0 1 15 21 A8 8 0 0 1 7 13 A8 8 0 0 1 15 5 A8 8 0 0 1 23 13 Z`,
		},
		{
			name: "ellipse",
			shape: `<ellipse cx="15" cy="13" rx="10" ry="6"/>`,
			path: `M25 13 A10 6 0 0 1 15 19 A10 6 0 0 1 5 13 A10 6 0 0 1 15 7 A10 6 0 0 1 25 13 Z`,
		},
	}
	render := func(t *testing.T, geometry, orient string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="30">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
				viewBox="0 0 6 6" refX="1" refY="3" orient="` + orient + `">
				<path d="M0 0 L6 3 L0 6 Z" fill="red"/>
			</marker></defs>
			` + geometry + ` fill="none" stroke="none"
				marker-start="url(#m)" marker-mid="url(#m)" marker-end="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 36, Height: 30})
		if err != nil {
			t.Fatalf("Render() geometry %q orient=%s: %v", geometry, orient, err)
		}
		return img
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, orient := range []string{"auto", "auto-start-reverse", "90deg"} {
				got := render(t, tt.shape, orient)
				want := render(t, `<path d="`+tt.path+`"/>`, orient)
				assertMarkerImagesEqual(t, got, want, tt.name+" marker start/mid/end orient="+orient+" versus equivalent four-arc path")
			}
		})
	}
}


// L508 — marker shorthand expands to all three inherited vertex-marker properties.
func TestRenderMarkerShorthandAndInheritance(t *testing.T) {
	render := func(t *testing.T, groupAttrs, pathAttrs, stylesheet string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="42" height="30">
			<style>` + stylesheet + `</style>
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="5" markerHeight="5"
				viewBox="0 0 5 5" refX="2.5" refY="2.5" orient="0">
				<rect width="5" height="5" fill="red"/>
			</marker></defs>
			<g ` + groupAttrs + `>
				<path d="M6 8 L20 8 L34 8" fill="none" stroke="none" ` + pathAttrs + `/>
			</g>
		</svg>`)
		img, err := Render(src, Options{Width: 42, Height: 30})
		if err != nil {
			t.Fatalf("Render() group attrs=%q path attrs=%q stylesheet=%q: %v", groupAttrs, pathAttrs, stylesheet, err)
		}
		return img
	}
	allLonghands := `marker-start="url(#m)" marker-mid="url(#m)" marker-end="url(#m)"`
	tests := []struct {
		name, groupAttrs, pathAttrs, css, wantAttrs string
	}{
		{
			name: "presentation shorthand inherited by child",
			groupAttrs: `marker="url(#m)"`,
			wantAttrs: allLonghands,
		},
		{
			name: "stylesheet shorthand inherited by child",
			groupAttrs: `class="marked"`,
			css: `.marked { marker: url(#m) }`,
			wantAttrs: allLonghands,
		},
		{
			name: "child longhand overrides inherited shorthand",
			groupAttrs: `marker="url(#m)"`,
			pathAttrs: `marker-mid="none"`,
			wantAttrs: `marker-start="url(#m)" marker-end="url(#m)"`,
		},
		{
			name: "child shorthand overrides inherited longhands",
			groupAttrs: allLonghands,
			pathAttrs: `marker="none"`,
			wantAttrs: `marker-start="none" marker-mid="none" marker-end="none"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.groupAttrs, tt.pathAttrs, tt.css)
			want := render(t, "", tt.wantAttrs, "")
			assertMarkerImagesEqual(t, got, want, tt.name)
		})
	}
}


// L509 — marker-start, marker-mid, and marker-end paint in SVG-defined stacking order.
func TestRenderMarkerPaintingOrderAtCoincidentVertices(t *testing.T) {
	render := func(t *testing.T, geometry string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">
			<defs>
				<marker id="start" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
					viewBox="0 0 6 6" refX="3" refY="3" orient="0"><rect width="6" height="6" fill="red"/></marker>
				<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
					viewBox="0 0 6 6" refX="3" refY="3" orient="0"><rect width="6" height="6" fill="lime"/></marker>
				<marker id="end" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
					viewBox="0 0 6 6" refX="3" refY="3" orient="0"><rect width="6" height="6" fill="blue"/></marker>
			</defs>
			` + geometry + `
		</svg>`)
		img, err := Render(src, Options{Width: 32, Height: 32})
		if err != nil {
			t.Fatalf("Render() geometry %q: %v", geometry, err)
		}
		return img
	}
	tests := []struct {
		name, geometry string
	}{
		{
			name: "open path with repeated coincident vertices",
			geometry: `<path d="M15 15 L15 15 L15 15" fill="none" stroke="none"
				marker-start="url(#start)" marker-mid="url(#mid)" marker-end="url(#end)"/>`,
		},
		{
			name: "closed rectangle seam",
			geometry: `<rect x="15" y="15" width="10" height="10" fill="none" stroke="none"
				marker-start="url(#start)" marker-mid="url(#mid)" marker-end="url(#end)"/>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := render(t, tt.geometry)
			got := color.NRGBAModel.Convert(img.At(13, 13)).(color.NRGBA)
			if got.B < 200 || got.R > 40 || got.G > 40 || got.A < 200 {
				t.Fatalf("coincident marker pixel = %#v, want opaque blue marker-end painted above start/mid", got)
			}
		})
	}
}


// L509 — marker properties inherited from a use instance reach referenced descendants.
func TestRenderMarkerInheritanceThroughUseInstance(t *testing.T) {
	render := func(t *testing.T, content string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="42" height="30">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="5" markerHeight="5"
				viewBox="0 0 5 5" refX="2.5" refY="2.5" orient="0">
				<rect width="5" height="5" fill="red"/>
			</marker></defs>
			` + content + `
		</svg>`)
		img, err := Render(src, Options{Width: 42, Height: 30})
		if err != nil {
			t.Fatalf("Render() content %q: %v", content, err)
		}
		return img
	}
	instanced := render(t, `<defs><g id="shape"><path d="M6 8 L20 8 L34 8" fill="none" stroke="none"/></g></defs>
		<use href="#shape" marker="url(#m)"/>`)
	direct := render(t, `<path d="M6 8 L20 8 L34 8" fill="none" stroke="none"
		marker-start="url(#m)" marker-mid="url(#m)" marker-end="url(#m)"/>`)
	assertMarkerImagesEqual(t, instanced, direct, "marker shorthand inherited from use into referenced path")
}


// L510 — zero-size basic shapes are disabled and cannot emit vertex markers.
func TestRenderZeroSizeBasicShapesDoNotRenderMarkers(t *testing.T) {
	tests := []struct {
		name, element string
	}{
		{"zero-width rectangle", `<rect x="12" y="12" width="0" height="8"/>`},
		{"zero-height rectangle", `<rect x="12" y="12" width="8" height="0"/>`},
		{"zero-radius circle", `<circle cx="16" cy="16" r="0"/>`},
		{"zero-x-radius ellipse", `<ellipse cx="16" cy="16" rx="0" ry="5"/>`},
		{"zero-y-radius ellipse", `<ellipse cx="16" cy="16" rx="5" ry="0"/>`},
	}
	render := func(t *testing.T, content string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
				viewBox="0 0 6 6" refX="3" refY="3" orient="auto">
				<rect width="6" height="6" fill="red"/>
			</marker></defs>
			` + content + `
		</svg>`)
		img, err := Render(src, Options{Width: 32, Height: 32})
		if err != nil {
			t.Fatalf("Render() content %q: %v", content, err)
		}
		return img
	}
	blank := render(t, "")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, strings.TrimSuffix(tt.element, "/>")+` fill="none" stroke="none"
				marker-start="url(#m)" marker-mid="url(#m)" marker-end="url(#m)"/>`)
			assertMarkerImagesEqual(t, got, blank, tt.name+" must not paint marker artwork")
		})
	}
}


// L511 — marker shorthand and longhands participate in one declaration-order-aware cascade.
func TestRenderMarkerShorthandLonghandCascadeOrder(t *testing.T) {
	render := func(t *testing.T, css, inlineStyle string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24">
			<style>` + css + `</style>
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="5" markerHeight="5"
				viewBox="0 0 5 5" refX="2.5" refY="2.5" orient="0">
				<rect width="5" height="5" fill="red"/>
			</marker></defs>
			<path id="target" d="M6 12 L20 12 L34 12" fill="none" stroke="none" style="` + inlineStyle + `"
				marker-start="none" marker-mid="none" marker-end="none"/>
		</svg>`)
		img, err := Render(src, Options{Width: 40, Height: 24})
		if err != nil { t.Fatalf("Render() css=%q inline=%q: %v", css, inlineStyle, err) }
		return img
	}
	wantStart := `marker-start="url(#m)" marker-mid="none" marker-end="none"`
	wantNone := `marker-start="none" marker-mid="none" marker-end="none"`
	renderExpected := func(t *testing.T, attrs string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="5" markerHeight="5"
				viewBox="0 0 5 5" refX="2.5" refY="2.5" orient="0"><rect width="5" height="5" fill="red"/></marker></defs>
			<path d="M6 12 L20 12 L34 12" fill="none" stroke="none" ` + attrs + `/>
		</svg>`)
		img, err := Render(src, Options{Width: 40, Height: 24})
		if err != nil { t.Fatalf("Render() expected attrs=%q: %v", attrs, err) }
		return img
	}
	tests := []struct { name, css, inline, want string }{
		{"inline shorthand after longhand resets all", "", `marker-start:url(#m); marker:none`, wantNone},
		{"inline longhand after shorthand overrides one", "", `marker:none; marker-start:url(#m)`, wantStart},
		{"stylesheet shorthand after longhand resets all", `path { marker-start:url(#m); marker:none }`, "", wantNone},
		{"stylesheet longhand after shorthand overrides one", `path { marker:none; marker-start:url(#m) }`, "", wantStart},
		{"important longhand beats later normal shorthand", `path { marker-start:url(#m) !important; marker:none }`, "", wantStart},
		{"important shorthand beats normal longhand", `path { marker-start:url(#m); marker:none !important }`, "", wantNone},
		{"higher specificity shorthand beats lower specificity longhand", `#target { marker:none } path { marker-start:url(#m) }`, "", wantNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.css, tt.inline)
			want := renderExpected(t, tt.want)
			assertMarkerImagesEqual(t, got, want, tt.name)
		})
	}
}


// L511 — unresolved marker references and recursive marker references are safely ignored.
func TestRenderInvalidAndRecursiveMarkerReferences(t *testing.T) {
	render := func(t *testing.T, defs, attrs string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
			` + defs + `
			<path d="M6 12 L26 12" fill="none" stroke="none" ` + attrs + `/>
		</svg>`)
		img, err := Render(src, Options{Width: 32, Height: 24})
		if err != nil { t.Fatalf("Render() defs=%q attrs=%q: %v", defs, attrs, err) }
		return img
	}
	blank := render(t, "", "")
	for _, value := range []string{`url(#missing)`, `none`, `url("#missing")`} {
		t.Run("unresolved-or-none-"+value, func(t *testing.T) {
			got := render(t, "", `marker-start="`+value+`" marker-mid="`+value+`" marker-end="`+value+`"`)
			assertMarkerImagesEqual(t, got, blank, "unresolved and none marker values do not paint")
		})
	}
	cyclic := render(t, `<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8" viewBox="0 0 8 8">
		<path d="M1 4 L7 4" fill="none" stroke="none" marker-mid="url(#m)"/>
	</marker></defs>`, `marker-start="url(#m)" marker-mid="url(#m)" marker-end="url(#m)"`)
	if cyclic == nil { t.Fatal("recursive marker reference returned a nil image") }
}


func TestMarkerReferenceCoordinateFontRelativeUnits(t *testing.T) {
	tests := []struct {
		name, raw string
		fontSize, want float64
	}{
		{name:"em",raw:"1.5em",fontSize:12,want:18},
		{name:"ex",raw:"2ex",fontSize:12,want:12},
		{name:"rem",raw:"1.25rem",fontSize:16,want:20},
		{name:"zero font fallback",raw:"1em",fontSize:0,want:0},
		{name:"invalid font fallback",raw:"1ex",fontSize:math.NaN(),want:0},
	}
	for _,tt:=range tests {
		t.Run(tt.name,func(t *testing.T) {
			got:=markerReferenceCoordinateWithFontSize(tt.raw,100,0,tt.fontSize)
			if math.Abs(got-tt.want)>1e-9 { t.Fatalf("coordinate(%q, font-size=%v)=%v, want %v",tt.raw,tt.fontSize,got,tt.want) }
		})
	}
}

func TestComputedFontSizeResolvesRelativeAndAbsoluteUnits(t *testing.T) {
	tests:=[]struct{name,raw string; parent,want float64}{
		{name:"default em",raw:"1.5em",parent:16,want:24},
		{name:"ex",raw:"2ex",parent:16,want:16},
		{name:"percentage",raw:"125%",parent:16,want:20},
		{name:"px",raw:"18px",parent:16,want:18},
		{name:"inch",raw:"0.25in",parent:16,want:24},
		{name:"larger",raw:"larger",parent:10,want:12},
		{name:"smaller",raw:"smaller",parent:12,want:10},
	}
	for _,tt:=range tests {
		t.Run(tt.name,func(t *testing.T) {
			if got:=computedFontSize(tt.raw,tt.parent); math.Abs(got-tt.want)>1e-9 {
				t.Fatalf("computedFontSize(%q,%v)=%v, want %v",tt.raw,tt.parent,got,tt.want)
			}
		})
	}
}


func TestRenderMarkerFontRelativeReferenceMatchesAbsoluteCoordinate(t *testing.T) {
	render:=func(t *testing.T, refX string) image.Image {
		t.Helper()
		src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="24">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="20" markerHeight="10"
				viewBox="0 0 20 10" font-size="10px" refX="`+refX+`" refY="5" orient="0">
				<rect x="0" y="0" width="5" height="10" fill="red"/>
			</marker></defs>
			<path d="M8 12 L32 12" fill="none" stroke="none" marker-end="url(#m)"/>
		</svg>`)
		img,err:=Render(src,Options{Width:48,Height:24})
		if err!=nil { t.Fatalf("Render(refX=%q): %v",refX,err) }
		return img
	}
	assertMarkerImagesEqual(t,render(t,"1em"),render(t,"10"),"1em reference coordinate equals 10 user units at 10px font size")
}


func TestMarkerReferenceCoordinateRemUsesComputedRootFontSize(t *testing.T) {
	if got:=markerReferenceCoordinateWithFontMetrics("1rem",100,0,12,24); got!=24 {
		t.Fatalf("1rem with 24px root font size = %v, want 24",got)
	}
	root:=&svgNode{name:"svg",attrs:map[string]string{"font-size":"24px"}}
	if got:=rootComputedFontSize(root); got!=24 {
		t.Fatalf("rootComputedFontSize = %v, want 24",got)
	}
	if got:=computedFontSizeWithRoot("1.5rem",12,24); got!=36 {
		t.Fatalf("computed 1.5rem font size = %v, want 36",got)
	}
}

func TestRenderMarkerRemReferenceMatchesRootFontSize(t *testing.T) {
	render:=func(t *testing.T, refX string) image.Image {
		t.Helper()
		src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="24" font-size="24px">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="32" markerHeight="10"
				viewBox="0 0 32 10" refX="`+refX+`" refY="5" orient="0">
				<rect x="0" y="0" width="5" height="10" fill="red"/>
			</marker></defs>
			<path d="M8 12 L48 12" fill="none" stroke="none" marker-end="url(#m)"/>
		</svg>`)
		img,err:=Render(src,Options{Width:64,Height:24})
		if err!=nil { t.Fatalf("Render(refX=%q): %v",refX,err) }
		return img
	}
	assertMarkerImagesEqual(t,render(t,"1rem"),render(t,"24"),"1rem resolves against the 24px root font size")
}


func TestRenderInvalidMarkerUnitsDefaultsToStrokeWidth(t *testing.T) {
	invalid:=renderMarkerIntegrationFixture(t,"unknown-units","3","hidden")
	defaulted:=renderMarkerIntegrationFixture(t,"strokeWidth","3","hidden")
	assertMarkerImagesEqual(t,invalid,defaulted,"invalid markerUnits defaults to strokeWidth")
}


func TestComputedMarkerReferenceCoordinateHonorsCSSWideKeywords(t *testing.T) {
	root:=&svgNode{name:"svg",attrs:map[string]string{"font-size":"20px"}}
	parent:=&svgNode{name:"marker",parent:root,attrs:map[string]string{"font-size":"10px","refX":"2em"}}
	child:=&svgNode{name:"marker",parent:parent,attrs:map[string]string{"refX":"inherit"}}
	if got:=computedMarkerReferenceCoordinate(child,"refX",100,0,10,10,20); got!=20 {
		t.Fatalf("inherited refX = %v, want parent-computed 20px",got)
	}
	initial:=&svgNode{name:"marker",parent:parent,attrs:map[string]string{"refX":"initial"}}
	if got:=computedMarkerReferenceCoordinate(initial,"refX",100,0,7,10,20); got!=7 {
		t.Fatalf("initial refX = %v, want initial fallback 7",got)
	}
	unset:=&svgNode{name:"marker",parent:parent,attrs:map[string]string{"refX":"unset"}}
	if got:=computedMarkerReferenceCoordinate(unset,"refX",100,0,7,10,20); got!=7 {
		t.Fatalf("unset refX = %v, want non-inherited initial fallback 7",got)
	}
}


// L515 — marker viewport dimensions follow SVG 2 length-percentage and error rules.
func TestMarkerViewportLengthDefaultsUnitsPercentagesAndErrors(t *testing.T) {
	tests := []struct { name, raw string; reference, want float64; wantErr bool }{
		{"omitted defaults to three", "", 20, 3, false},
		{"number", "4.5", 20, 4.5, false},
		{"percentage", "25%", 20, 5, false},
		{"zero percentage", "0%", 20, 0, false},
		{"px", "12px", 20, 12, false},
		{"inch", "1in", 20, 96, false},
		{"centimeter", "2.54cm", 20, 96, false},
		{"millimeter", "25.4mm", 20, 96, false},
		{"point", "72pt", 20, 96, false},
		{"pica", "6pc", 20, 96, false},
		{"malformed initial value", "not-a-length", 20, 3, false},
		{"negative number", "-1", 20, 0, true},
		{"negative absolute", "-2px", 20, 0, true},
		{"negative percentage", "-10%", 20, 0, true},
	}
	for _, tt := range tests { t.Run(tt.name, func(t *testing.T) {
		got, err := markerViewportLength(tt.raw, tt.reference)
		if (err != nil) != tt.wantErr { t.Fatalf("error = %v, wantErr %v", err, tt.wantErr) }
		if !tt.wantErr && math.Abs(got-tt.want) > 1e-9 { t.Fatalf("got %v, want %v", got, tt.want) }
	}) }
}

func TestRenderMarkerViewportDimensionsZeroDisableAndNegativeReject(t *testing.T) {
	render := func(t *testing.T, width, height string) (image.Image, error) {
		t.Helper()
		src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"24\" height=\"20\"><defs><marker id=\"m\" markerUnits=\"userSpaceOnUse\" markerWidth=\"" + width + "\" markerHeight=\"" + height + "\"><rect width=\"8\" height=\"8\" fill=\"red\"/></marker></defs><path d=\"M4 10 L16 10\" fill=\"none\" stroke=\"none\" marker-end=\"url(#m)\"/></svg>")
		return Render(src, Options{Width: 24, Height: 20})
	}
	blank, err := render(t, "0", "3"); if err != nil { t.Fatalf("zero width: %v", err) }
	zeroHeight, err := render(t, "3", "0"); if err != nil { t.Fatalf("zero height: %v", err) }
	assertMarkerImagesEqual(t, zeroHeight, blank, "zero markerHeight disables marker painting")
	for _, tt := range []struct{name, width, height string}{{"negative width", "-1", "3"}, {"negative height", "3", "-1px"}} {
		t.Run(tt.name, func(t *testing.T) { _, err := render(t, tt.width, tt.height); if err == nil { t.Fatal("want negative marker dimension error") } })
	}
}

func TestRenderMarkerViewportAbsoluteUnitsMatchCSSPixels(t *testing.T) {
	render := func(t *testing.T, width, height string) image.Image {
		t.Helper()
		src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"120\" height=\"100\"><defs><marker id=\"m\" markerUnits=\"userSpaceOnUse\" markerWidth=\"" + width + "\" markerHeight=\"" + height + "\"><rect width=\"96\" height=\"96\" fill=\"red\"/></marker></defs><path d=\"M8 50 L16 50\" fill=\"none\" stroke=\"none\" marker-end=\"url(#m)\"/></svg>")
		img, err := Render(src, Options{Width: 120, Height: 100}); if err != nil { t.Fatalf("Render: %v", err) }; return img
	}
	assertMarkerImagesEqual(t, render(t, "1in", "2.54cm"), render(t, "96px", "96px"), "absolute marker units resolve to CSS pixels")
}


// L516 — marker content inherits its own computed style ancestry, not host style.
func TestRenderMarkerContentStyleDoesNotLeakFromReferencingElement(t *testing.T) {
	render := func(t *testing.T, hostColor, markerColor string) image.Image {
		t.Helper()
		src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"36\" height=\"24\">" +
			"<defs><marker id=\"m\" markerUnits=\"userSpaceOnUse\" markerWidth=\"8\" markerHeight=\"8\" color=\"" + markerColor + "\">" +
			"<rect width=\"8\" height=\"8\" fill=\"currentColor\"/></marker></defs>" +
			"<path d=\"M8 12 L24 12\" fill=\"none\" stroke=\"none\" color=\"" + hostColor + "\" fill=\"red\" marker-end=\"url(#m)\"/>" +
			"</svg>")
		img, err := Render(src, Options{Width: 36, Height: 24})
		if err != nil { t.Fatalf("Render(host color=%q, marker color=%q): %v", hostColor, markerColor, err) }
		return img
	}
	hostRed := render(t, "red", "green")
	hostBlue := render(t, "blue", "green")
	assertMarkerImagesEqual(t, hostRed, hostBlue, "host color does not leak into marker currentColor")
	markerBlue := render(t, "red", "blue")
	equal := true
	for y := hostRed.Bounds().Min.Y; y < hostRed.Bounds().Max.Y && equal; y++ {
		for x := hostRed.Bounds().Min.X; x < hostRed.Bounds().Max.X; x++ {
			a := color.NRGBAModel.Convert(hostRed.At(x, y)).(color.NRGBA)
			b := color.NRGBAModel.Convert(markerBlue.At(x, y)).(color.NRGBA)
			if a != b { equal = false; break }
		}
	}
	if equal { t.Fatal("changing marker's own color did not change currentColor marker content") }
}


func TestRenderMarkerRootContextFillUsesReferencingPaint(t *testing.T) {
	render := func(t *testing.T, hostFill string) image.Image {
		t.Helper()
		src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"32\" height=\"20\">" +
			"<defs><marker id=\"m\" markerUnits=\"userSpaceOnUse\" markerWidth=\"8\" markerHeight=\"8\" fill=\"context-fill\">" +
			"<rect width=\"8\" height=\"8\"/></marker></defs>" +
			"<path d=\"M6 10 L20 10\" fill=\"" + hostFill + "\" stroke=\"none\" marker-end=\"url(#m)\"/>" +
			"</svg>")
		img, err := Render(src, Options{Width: 32, Height: 20})
		if err != nil { t.Fatalf("Render(fill=%q): %v", hostFill, err) }
		return img
	}
	red := render(t, "red")
	blue := render(t, "blue")
	if color.NRGBAModel.Convert(red.At(22, 12)).(color.NRGBA).R < 200 {
		t.Fatal("marker root context-fill did not inherit the host red paint")
	}
	if color.NRGBAModel.Convert(blue.At(22, 12)).(color.NRGBA).B < 200 {
		t.Fatal("marker root context-fill did not inherit the host blue paint")
	}
}


// L517 — context paint crosses the marker boundary through nested <use> content.
func TestRenderMarkerContextPaintThroughNestedUse(t *testing.T) {
	render := func(t *testing.T, hostFill, hostStroke string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24">
			<defs>
				<g id="marker-content">
					<rect width="8" height="8" stroke-width="1"/>
				</g>
				<marker id="m" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="0" refY="4" orient="0"
					fill="context-fill" stroke="context-stroke">
					<use href="#marker-content" fill="context-fill" stroke="context-stroke"/>
				</marker>
			</defs>
			<path d="M6 12 L20 12" fill="` + hostFill + `" stroke="` + hostStroke + `"
				stroke-width="2" marker-end="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 36, Height: 24})
		if err != nil {
			t.Fatalf("Render(host fill=%q stroke=%q): %v", hostFill, hostStroke, err)
		}
		return img
	}

	assertPixel := func(t *testing.T, img image.Image, x, y int, want color.NRGBA, label string) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Fatalf("%s pixel (%d,%d) = %#v, want %#v", label, x, y, got, want)
		}
	}

	redBlue := render(t, "red", "blue")
	assertPixel(t, redBlue, 24, 10, color.NRGBA{R: 255, A: 255}, "nested-use context-fill")
	assertPixel(t, redBlue, 20, 10, color.NRGBA{B: 255, A: 255}, "nested-use context-stroke")

	blueRed := render(t, "blue", "red")
	assertPixel(t, blueRed, 24, 10, color.NRGBA{B: 255, A: 255}, "updated nested-use context-fill")
	assertPixel(t, blueRed, 20, 10, color.NRGBA{R: 255, A: 255}, "updated nested-use context-stroke")

	noFill := render(t, "none", "blue")
	assertPixel(t, noFill, 24, 10, color.NRGBA{}, "none context-fill")
	assertPixel(t, noFill, 20, 10, color.NRGBA{B: 255, A: 255}, "independent context-stroke")
}


// L518 — marker context-fill retains host Gradient and Pattern paint servers.
func TestRenderMarkerContextFillUsesHostGradientAndPattern(t *testing.T) {
	render := func(t *testing.T, defs, paint string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24">
			<defs>` + defs + `
				<marker id="m" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="0" refY="4" orient="0" fill="context-fill">
					<rect width="8" height="8"/>
				</marker>
			</defs>
			<path d="M6 12 L20 12" fill="` + paint + `" stroke="none" marker-end="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 36, Height: 24})
		if err != nil {
			t.Fatalf("Render(paint=%q): %v", paint, err)
		}
		return img
	}
	assertDifferentOpaqueSamples := func(t *testing.T, first, second image.Image, label string) {
		t.Helper()
		a := color.NRGBAModel.Convert(first.At(24, 10)).(color.NRGBA)
		b := color.NRGBAModel.Convert(second.At(24, 10)).(color.NRGBA)
		if a.A < 240 || b.A < 240 {
			t.Fatalf("%s marker samples are not opaque: first=%#v second=%#v", label, a, b)
		}
		if a == b {
			t.Fatalf("%s marker sample did not respond to host paint-server change: %#v", label, a)
		}
	}

	gradient := func(first, second string) string {
		return `<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="36" y2="0">
			<stop offset="0" stop-color="` + first + `"/><stop offset="1" stop-color="` + second + `"/>
		</linearGradient>`
	}
	assertDifferentOpaqueSamples(t,
		render(t, gradient("red", "blue"), "url(#g)"),
		render(t, gradient("green", "yellow"), "url(#g)"),
		"Gradient context-fill")

	pattern := func(fill string) string {
		return `<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" width="2" height="2">
			<rect width="2" height="2" fill="` + fill + `"/>
		</pattern>`
	}
	assertDifferentOpaqueSamples(t,
		render(t, pattern("red"), "url(#p)"),
		render(t, pattern("blue"), "url(#p)"),
		"Pattern context-fill")
}


// L518 — context-stroke retains host Gradient and Pattern paint servers.
func TestRenderMarkerContextStrokeUsesHostGradientAndPattern(t *testing.T) {
	render := func(t *testing.T, defs, paint string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24">
			<defs>` + defs + `
				<marker id="m" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
					viewBox="0 0 8 8" refX="0" refY="4" orient="0"
					fill="none" stroke="context-stroke" stroke-width="2">
					<rect width="8" height="8"/>
				</marker>
			</defs>
			<path d="M6 12 L20 12" fill="none" stroke="` + paint + `"
				stroke-width="2" marker-end="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 36, Height: 24})
		if err != nil {
			t.Fatalf("Render(stroke=%q): %v", paint, err)
		}
		return img
	}
	assertSamplesChange := func(t *testing.T, first, second image.Image, label string) {
		t.Helper()
		a := color.NRGBAModel.Convert(first.At(20, 10)).(color.NRGBA)
		b := color.NRGBAModel.Convert(second.At(20, 10)).(color.NRGBA)
		if a.A == 0 || b.A == 0 {
			t.Fatalf("%s marker stroke samples are transparent: first=%#v second=%#v", label, a, b)
		}
		if a == b {
			t.Fatalf("%s marker stroke did not respond to host paint-server change: %#v", label, a)
		}
	}

	gradient := func(first, second string) string {
		return `<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="36" y2="0">
			<stop offset="0" stop-color="` + first + `"/><stop offset="1" stop-color="` + second + `"/>
		</linearGradient>`
	}
	assertSamplesChange(t,
		render(t, gradient("red", "blue"), "url(#g)"),
		render(t, gradient("green", "yellow"), "url(#g)"),
		"Gradient context-stroke")

	pattern := func(stroke string) string {
		return `<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" width="2" height="2">
			<rect width="2" height="2" fill="` + stroke + `"/>
		</pattern>`
	}
	assertSamplesChange(t,
		render(t, pattern("red"), "url(#p)"),
		render(t, pattern("blue"), "url(#p)"),
		"Pattern context-stroke")
}


// L519 — cyclic Marker references terminate without leaking state to sibling hosts.
func TestMarkerReferenceCyclesTerminateAndRemainIsolated(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16">
		<defs>
			<marker id="a" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" refX="0" refY="2" orient="0">
				<path d="M0 2 L4 2" fill="none" stroke="context-stroke" stroke-width="2"
					marker-end="url(#a)"/>
			</marker>
		</defs>
		<path d="M2 8 L10 8" fill="none" stroke="red" stroke-width="2" marker-end="url(#a)"/>
		<path d="M14 8 L22 8" fill="none" stroke="blue" stroke-width="2" marker-end="url(#a)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 32, Height: 16})
	if err != nil {
		t.Fatalf("Render(self-referential Marker): %v", err)
	}
	for _, sample := range []struct {
		x, y int
		want color.NRGBA
		name string
	}{
		{12, 8, color.NRGBA{R: 255, A: 255}, "first host context-stroke"},
		{24, 8, color.NRGBA{B: 255, A: 255}, "second host context-stroke"},
	} {
		got := color.NRGBAModel.Convert(img.At(sample.x, sample.y)).(color.NRGBA)
		if got != sample.want {
			t.Errorf("%s pixel (%d,%d) = %#v, want %#v", sample.name, sample.x, sample.y, got, sample.want)
		}
	}
}

// L519 — a mutual Marker cycle must terminate without poisoning a later use.
func TestMutualMarkerReferenceCycleDoesNotLeakToLaterHost(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="16">
		<defs>
			<marker id="a" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" refX="0" refY="2" orient="0">
				<path d="M0 2 L4 2" fill="none" stroke="context-stroke" stroke-width="2"
					marker-end="url(#b)"/>
			</marker>
			<marker id="b" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" refX="0" refY="2" orient="0">
				<path d="M0 2 L4 2" fill="none" stroke="context-stroke" stroke-width="2"
					marker-end="url(#a)"/>
			</marker>
		</defs>
		<path d="M2 8 L10 8" fill="none" stroke="red" stroke-width="2" marker-end="url(#a)"/>
		<path d="M18 8 L26 8" fill="none" stroke="blue" stroke-width="2" marker-end="url(#b)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 16})
	if err != nil {
		t.Fatalf("Render(mutually-referential Markers): %v", err)
	}
	for _, sample := range []struct {
		x, y int
		want color.NRGBA
		name string
	}{
		{12, 8, color.NRGBA{R: 255, A: 255}, "first host after A-to-B-to-A cycle"},
		{28, 8, color.NRGBA{B: 255, A: 255}, "second host after B-to-A-to-B cycle"},
	} {
		got := color.NRGBAModel.Convert(img.At(sample.x, sample.y)).(color.NRGBA)
		if got != sample.want {
			t.Errorf("%s pixel (%d,%d) = %#v, want %#v", sample.name, sample.x, sample.y, got, sample.want)
		}
	}
}

 
// L519 — Marker nesting shares the aggregate reference-depth budget with clipPath.
func TestMarkerReferencesRespectCombinedClipPathDepthLimit(t *testing.T) {
	var src strings.Builder
	src.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<clipPath id="clip"><rect x="0" y="0" width="8" height="8"/></clipPath>`)
	for i := 0; i < maxSVGReferenceDepth; i++ {
		fmt.Fprintf(&src, `<marker id="mixed%d" markerUnits="userSpaceOnUse" markerWidth="2" markerHeight="2" orient="0">`, i)
		if i+1 < maxSVGReferenceDepth {
			fmt.Fprintf(&src, `<path d="M0 0 L1 0" fill="none" stroke="none" marker-end="url(#mixed%d)"/>`, i+1)
		} else {
			src.WriteString(`<rect x="0" y="0" width="1" height="1" fill="red"/>`)
		}
		src.WriteString(`</marker>`)
	}
	src.WriteString(`</defs>
		<g clip-path="url(#clip)">
			<path d="M1 1 L6 1" fill="none" stroke="none" marker-end="url(#mixed0)"/>
		</g>
	</svg>`)

	root, err := parseSVG(bytes.NewReader([]byte(src.String())))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	budget := &temporarySurfaceBudget{}
	_, _, err = renderTreeWithBudget(root, image.NewRGBA(image.Rect(0, 0, 8, 8)), budget)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("renderTreeWithBudget() error = %v, want ErrDocumentTooComplex when clipPath plus Marker references exceed %d", err, maxSVGReferenceDepth)
	}
	if budget.usedPixels != 0 {
		t.Errorf("temporary surface budget after combined reference-depth failure = %d pixels, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 {
		t.Errorf("temporary reference stacks were not unwound: mask=%d filter=%d", len(budget.maskStack), len(budget.filterStack))
	}
	if budget.patternContexts != nil {
		t.Errorf("pattern context cache was not closed after combined reference-depth failure")
	}
}

 
// L519 — Marker references and nested use instances share one depth budget.
func TestMarkerNestedUseReferencesRespectCombinedDepthLimit(t *testing.T) {
	var src strings.Builder
	src.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<marker id="entry" markerUnits="userSpaceOnUse" markerWidth="2" markerHeight="2" orient="0">
				<use href="#u0"/>
			</marker>`)
	for i := 0; i < maxSVGReferenceDepth; i++ {
		fmt.Fprintf(&src, `<g id="u%d">`, i)
		if i+1 < maxSVGReferenceDepth {
			fmt.Fprintf(&src, `<use href="#u%d"/>`, i+1)
		} else {
			src.WriteString(`<rect x="0" y="0" width="1" height="1" fill="red"/>`)
		}
		src.WriteString(`</g>`)
	}
	src.WriteString(`</defs>
		<path d="M1 1 L6 1" fill="none" stroke="none" marker-end="url(#entry)"/>
	</svg>`)

	root, err := parseSVG(bytes.NewReader([]byte(src.String())))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	budget := &temporarySurfaceBudget{}
	_, _, err = renderTreeWithBudget(root, image.NewRGBA(image.Rect(0, 0, 8, 8)), budget)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("renderTreeWithBudget() error = %v, want ErrDocumentTooComplex when Marker plus nested use references exceed %d", err, maxSVGReferenceDepth)
	}
	if budget.usedPixels != 0 {
		t.Errorf("temporary surface budget after nested use depth failure = %d pixels, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 {
		t.Errorf("temporary reference stacks were not unwound: mask=%d filter=%d", len(budget.maskStack), len(budget.filterStack))
	}
}

 
// L519 — Marker admission also counts active Mask and Filter references.
func TestMarkerReferenceDepthIncludesMaskAndFilterStacks(t *testing.T) {
	for _, stackName := range []string{"mask", "filter"} {
		t.Run(stackName, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			stack := make(map[string]bool, maxSVGReferenceDepth)
			for i := 0; i < maxSVGReferenceDepth; i++ {
				stack[fmt.Sprintf("%s-%d", stackName, i)] = true
			}
			if stackName == "mask" {
				budget.maskStack = stack
			} else {
				budget.filterStack = stack
			}
			marker := &svgNode{name: "marker", attrs: map[string]string{
				"markerUnits": "userSpaceOnUse", "markerWidth": "2", "markerHeight": "2",
			}}
			style := svgStyle{markerEnd: "url(#marker)", strokeWidth: 1}
			err := renderMarkers(
				image.NewRGBA(image.Rect(0, 0, 4, 4)),
				&svgNode{name: "path"},
				[][]pathPoint{{{x: 1, y: 1}, {x: 2, y: 1}}},
				[]bool{false}, [][]pathPoint{{}}, [][]pathPoint{{}},
				style, identity(), nil, nil, map[string]*svgNode{"marker": marker},
				make(map[string]bool), make(map[string]bool), budget,
			)
			if !errors.Is(err, ErrDocumentTooComplex) {
				t.Fatalf("renderMarkers() error = %v, want ErrDocumentTooComplex with %d active %s references", err, maxSVGReferenceDepth, stackName)
			}
			if len(stack) != maxSVGReferenceDepth {
				t.Errorf("%s reference stack size = %d, want unchanged %d", stackName, len(stack), maxSVGReferenceDepth)
			}
			if budget.usedPixels != 0 {
				t.Errorf("temporary surface budget = %d pixels, want 0", budget.usedPixels)
			}
		})
	}
}

 
// L519 — every Marker error path must remove its active reference-stack entry.
func TestMarkerReferenceStackIsRestoredAfterEarlyErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		attrs map[string]string
		usedPixels int64
		want error
	}{
		{
			name: "invalid viewBox",
			attrs: map[string]string{
				"markerUnits": "userSpaceOnUse", "markerWidth": "2", "markerHeight": "2",
				"viewBox": "0 0 invalid 2",
			},
		},
		{
			name: "temporary surface allocation failure",
			attrs: map[string]string{
				"markerUnits": "userSpaceOnUse", "markerWidth": "2", "markerHeight": "2",
			},
			usedPixels: maxTemporarySurfacePixels,
			want: ErrTemporaryPixelLimit,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{usedPixels: tc.usedPixels}
			stack := make(map[string]bool)
			marker := &svgNode{name: "marker", attrs: tc.attrs}
			err := renderMarkers(
				image.NewRGBA(image.Rect(0, 0, 4, 4)),
				&svgNode{name: "path"},
				[][]pathPoint{{{x: 1, y: 1}, {x: 2, y: 1}}},
				[]bool{false}, [][]pathPoint{{}}, [][]pathPoint{{}},
				svgStyle{markerEnd: "url(#marker)", strokeWidth: 1},
				identity(), nil, nil, map[string]*svgNode{"marker": marker},
				stack, make(map[string]bool), budget,
			)
			if err == nil {
				t.Fatal("renderMarkers() error = nil, want an error")
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("renderMarkers() error = %v, want %v", err, tc.want)
			}
			if stack["marker"] {
				t.Errorf("Marker reference stack leaked active entry after error: %#v", stack)
			}
			if len(stack) != 0 {
				t.Errorf("Marker reference stack after error = %#v, want empty", stack)
			}
			if budget.usedPixels != tc.usedPixels {
				t.Errorf("temporary pixel budget after error = %d, want original %d", budget.usedPixels, tc.usedPixels)
			}
		})
	}
}

 
// L519 — failures while painting Marker descendants release both the
// temporary viewport and the active Marker reference.
func TestMarkerReferenceStackAndSurfaceAreRestoredAfterChildRenderError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	stack := make(map[string]bool)
	marker := &svgNode{
		name: "marker",
		attrs: map[string]string{
			"markerUnits": "userSpaceOnUse",
			"markerWidth": "2",
			"markerHeight": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"x": "0", "y": "0", "width": "1", "height": "1",
				"transform": "not-a-transform",
			},
		}},
	}
	err := renderMarkers(
		image.NewRGBA(image.Rect(0, 0, 4, 4)),
		&svgNode{name: "path"},
		[][]pathPoint{{{x: 1, y: 1}, {x: 2, y: 1}}},
		[]bool{false}, [][]pathPoint{{}}, [][]pathPoint{{}},
		svgStyle{markerEnd: "url(#marker)", strokeWidth: 1},
		identity(), nil, nil, map[string]*svgNode{"marker": marker},
		stack, make(map[string]bool), budget,
	)
	if !errors.Is(err, ErrUnsupportedTransform) {
		t.Fatalf("renderMarkers() error = %v, want ErrUnsupportedTransform", err)
	}
	if len(stack) != 0 {
		t.Errorf("Marker reference stack after child render error = %#v, want empty", stack)
	}
	if budget.usedPixels != 0 {
		t.Errorf("temporary pixel budget after child render error = %d, want 0", budget.usedPixels)
	}
}

 
// L520 — context paints remain bound to each host across multiple nested
// use instances inside one Marker, without leaking between sibling hosts.
func TestMarkerContextPaintIsolatedAcrossMultipleNestedUses(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="28">
		<defs>
			<g id="inner-instance"><rect width="8" height="8" stroke-width="1"/></g>
			<g id="outer-instance"><use href="#inner-instance" fill="context-fill" stroke="context-stroke"/></g>
			<marker id="nested" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 8 8" refX="0" refY="4" orient="0">
				<use href="#outer-instance" fill="context-fill" stroke="context-stroke"
					stroke-width="1"/>
			</marker>
		</defs>
		<path d="M4 7 L20 7" fill="red" stroke="blue" stroke-width="2" marker-end="url(#nested)"/>
		<path d="M4 21 L20 21" fill="lime" stroke="purple" stroke-width="2" marker-end="url(#nested)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 28})
	if err != nil {
		t.Fatalf("Render(nested Marker use context): %v", err)
	}
	for _, sample := range []struct {
		x, y int
		want color.NRGBA
		name string
	}{
		{24, 5, color.NRGBA{R: 255, A: 255}, "first host context-fill"},
		{24, 19, color.NRGBA{G: 255, A: 255}, "second host context-fill"},
		{24, 3, color.NRGBA{B: 255, A: 255}, "first host context-stroke"},
		{24, 17, color.NRGBA{R: 128, B: 128, A: 255}, "second host context-stroke"},
	} {
		got := color.NRGBAModel.Convert(img.At(sample.x, sample.y)).(color.NRGBA)
		if got != sample.want {
			t.Errorf("%s pixel (%d,%d) = %#v, want %#v", sample.name, sample.x, sample.y, got, sample.want)
		}
	}
}

 
// L520 — paint-server context survives nested use instancing and remains
// independently resolved for sibling Marker hosts.
func TestMarkerNestedUseContextFillPreservesHostGradient(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="28">
		<defs>
			<linearGradient id="warm" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="36" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<linearGradient id="cool" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="36" y2="0">
				<stop offset="0" stop-color="lime"/><stop offset="1" stop-color="purple"/>
			</linearGradient>
			<g id="painted"><rect width="8" height="8"/></g>
			<g id="nested"><use href="#painted" fill="context-fill"/></g>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 8 8" refX="0" refY="4" orient="0">
				<use href="#nested" fill="context-fill"/>
			</marker>
		</defs>
		<path d="M4 7 L20 7" fill="url(#warm)" stroke="none" marker-end="url(#m)"/>
		<path d="M4 21 L20 21" fill="url(#cool)" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 28})
	if err != nil {
		t.Fatalf("Render(nested-use gradient context-fill): %v", err)
	}
	first := color.NRGBAModel.Convert(img.At(24, 5)).(color.NRGBA)
	second := color.NRGBAModel.Convert(img.At(24, 19)).(color.NRGBA)
	if first.A < 240 || second.A < 240 {
		t.Fatalf("nested-use gradient marker samples must be opaque: first=%#v second=%#v", first, second)
	}
	if first == second {
		t.Fatalf("nested-use context-fill did not preserve each host Gradient: first=%#v second=%#v", first, second)
	}
}

 
// L520 — nested use transforms must not detach context-fill from its Marker host.
func TestMarkerNestedUseTransformsPreserveHostContextFill(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30">
		<defs>
			<g id="shape"><rect width="8" height="8"/></g>
			<g id="inner"><use href="#shape" transform="translate(1 0)" fill="context-fill"/></g>
			<g id="outer"><use href="#inner" transform="scale(0.75)" fill="context-fill"/></g>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
				viewBox="0 0 10 10" refX="0" refY="5" orient="0">
				<use href="#outer" transform="translate(0 0)" fill="context-fill"/>
			</marker>
		</defs>
		<path d="M4 7 L20 7" fill="red" stroke="none" marker-end="url(#m)"/>
		<path d="M4 23 L20 23" fill="blue" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 30})
	if err != nil {
		t.Fatalf("Render(transformed nested-use context-fill): %v", err)
	}
	countColor := func(bounds image.Rectangle, want color.NRGBA) int {
		count := 0
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				if got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); got == want {
					count++
				}
			}
		}
		return count
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	if n := countColor(image.Rect(20, 0, 34, 15), red); n == 0 {
		t.Fatal("transformed nested-use Marker lost the first host's red context-fill")
	}
	if n := countColor(image.Rect(20, 15, 34, 30), blue); n == 0 {
		t.Fatal("transformed nested-use Marker lost the second host's blue context-fill")
	}
}

 
// L520 — context-stroke remains host-bound through transformed nested use instances.
func TestMarkerNestedUseTransformsPreserveHostContextStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30">
		<defs>
			<g id="shape"><rect width="8" height="8" fill="none" stroke-width="2"/></g>
			<g id="inner"><use href="#shape" transform="translate(1 0)" stroke="context-stroke"/></g>
			<g id="outer"><use href="#inner" transform="scale(0.75)" stroke="context-stroke"/></g>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
				viewBox="0 0 10 10" refX="0" refY="5" orient="0" fill="none" stroke="context-stroke" stroke-width="2">
				<use href="#outer" transform="translate(0 0)" stroke="context-stroke"/>
			</marker>
		</defs>
		<path d="M4 7 L20 7" fill="none" stroke="red" stroke-width="2" marker-end="url(#m)"/>
		<path d="M4 23 L20 23" fill="none" stroke="blue" stroke-width="2" marker-end="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 30})
	if err != nil {
		t.Fatalf("Render(transformed nested-use context-stroke): %v", err)
	}
	countColor := func(bounds image.Rectangle, want color.NRGBA) int {
		count := 0
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				if got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); got == want {
					count++
				}
			}
		}
		return count
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	if n := countColor(image.Rect(20, 0, 34, 15), red); n == 0 {
		t.Fatal("transformed nested-use Marker lost the first host's red context-stroke")
	}
	if n := countColor(image.Rect(20, 15, 34, 30), blue); n == 0 {
		t.Fatal("transformed nested-use Marker lost the second host's blue context-stroke")
	}
}

// L520 — a failed nested use inside a Marker must unwind both reference stacks
// and release the Marker surface allocation.
func TestMarkerNestedUseErrorRestoresReferenceStacksAndSurface(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)
	marker := &svgNode{
		name: "marker",
		attrs: map[string]string{
			"markerUnits": "userSpaceOnUse",
			"markerWidth": "2",
			"markerHeight": "2",
		},
		children: []*svgNode{{
			name: "use",
			attrs: map[string]string{"href": "#bad-target"},
		}},
	}
	badTarget := &svgNode{
		name: "g",
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"x": "0", "y": "0", "width": "1", "height": "1",
				"transform": "not-a-transform",
			},
		}},
	}
	err := renderMarkers(
		image.NewRGBA(image.Rect(0, 0, 4, 4)),
		&svgNode{name: "path"},
		[][]pathPoint{{{x: 1, y: 1}, {x: 2, y: 1}}},
		[]bool{false}, [][]pathPoint{{}}, [][]pathPoint{{}},
		svgStyle{markerEnd: "url(#marker)", strokeWidth: 1},
		identity(), nil, nil,
		map[string]*svgNode{"marker": marker, "bad-target": badTarget},
		useStack, clipStack, budget,
	)
	if !errors.Is(err, ErrUnsupportedTransform) {
		t.Fatalf("renderMarkers() nested use error = %v, want ErrUnsupportedTransform", err)
	}
	if len(useStack) != 0 {
		t.Errorf("combined Marker/use reference stack after nested use error = %#v, want empty", useStack)
	}
	if len(clipStack) != 0 {
		t.Errorf("clip reference stack after nested use error = %#v, want empty", clipStack)
	}
	if budget.usedPixels != 0 {
		t.Errorf("temporary pixel budget after nested use error = %d, want 0", budget.usedPixels)
	}
}

 
// L520 — host Pattern context-fill survives a two-level use chain in Marker content.
func TestMarkerNestedUseContextFillPreservesHostPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="28">
		<defs>
			<pattern id="warm" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<pattern id="cool" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="blue"/>
			</pattern>
			<g id="shape"><rect width="8" height="8"/></g>
			<g id="inner"><use href="#shape" fill="context-fill"/></g>
			<g id="outer"><use href="#inner" fill="context-fill"/></g>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 8 8" refX="0" refY="4" orient="0">
				<use href="#outer" fill="context-fill"/>
			</marker>
		</defs>
		<path d="M4 7 L20 7" fill="url(#warm)" stroke="none" marker-end="url(#m)"/>
		<path d="M4 21 L20 21" fill="url(#cool)" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 28})
	if err != nil {
		t.Fatalf("Render(nested-use Pattern context-fill): %v", err)
	}
	countColor := func(bounds image.Rectangle, want color.NRGBA) int {
		count := 0
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				if got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); got == want {
					count++
				}
			}
		}
		return count
	}
	if n := countColor(image.Rect(20, 0, 34, 14), color.NRGBA{R: 255, A: 255}); n == 0 {
		t.Fatal("nested-use Marker lost the first host's red Pattern context-fill")
	}
	if n := countColor(image.Rect(20, 14, 34, 28), color.NRGBA{B: 255, A: 255}); n == 0 {
		t.Fatal("nested-use Marker lost the second host's blue Pattern context-fill")
	}
}


// L521 — host Pattern context-stroke survives a two-level use chain in Marker content.
func TestMarkerNestedUseContextStrokePreservesHostPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="28">
		<defs>
			<pattern id="warm-stroke" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<pattern id="cool-stroke" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="blue"/>
			</pattern>
			<g id="stroke-shape"><rect x="1" y="1" width="6" height="6" fill="none" stroke="context-stroke" stroke-width="2"/></g>
			<g id="stroke-inner"><use href="#stroke-shape" stroke="context-stroke"/></g>
			<g id="stroke-outer"><use href="#stroke-inner" stroke="context-stroke"/></g>
			<marker id="stroke-marker" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 8 8" refX="0" refY="4" orient="0">
				<use href="#stroke-outer" stroke="context-stroke"/>
			</marker>
		</defs>
		<path d="M4 7 L20 7" fill="none" stroke="url(#warm-stroke)" stroke-width="2" marker-end="url(#stroke-marker)"/>
		<path d="M4 21 L20 21" fill="none" stroke="url(#cool-stroke)" stroke-width="2" marker-end="url(#stroke-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 28})
	if err != nil {
		t.Fatalf("Render(nested-use Pattern context-stroke): %v", err)
	}
	countColor := func(bounds image.Rectangle, want color.NRGBA) int {
		count := 0
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				if got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); got == want {
					count++
				}
			}
		}
		return count
	}
	if n := countColor(image.Rect(20, 0, 34, 14), color.NRGBA{R: 255, A: 255}); n == 0 {
		t.Fatal("nested-use Marker lost the first host's red Pattern context-stroke")
	}
	if n := countColor(image.Rect(20, 14, 34, 28), color.NRGBA{B: 255, A: 255}); n == 0 {
		t.Fatal("nested-use Marker lost the second host's blue Pattern context-stroke")
	}
}

 
// L522 — transformed Marker hosts must preserve the coordinate context of
// host Pattern paints when context-fill is consumed through nested use nodes.
func TestMarkerTransformedHostPreservesPatternContextFill(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48">
		<defs>
			<pattern id="warm" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				width="4" height="4" patternTransform="rotate(15)">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="cool" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				width="4" height="4" patternTransform="rotate(15)">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
			<g id="pattern-shape"><rect width="8" height="8"/></g>
			<g id="pattern-inner"><use href="#pattern-shape" fill="context-fill"/></g>
			<g id="pattern-outer"><use href="#pattern-inner" fill="context-fill"/></g>
			<marker id="pattern-marker" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
				viewBox="0 0 10 10" refX="0" refY="5" orient="0">
				<use href="#pattern-outer" fill="context-fill"/>
			</marker>
		</defs>
		<g transform="translate(2 1) scale(1.25)">
			<path d="M4 7 L20 7" fill="url(#warm)" stroke="none" marker-end="url(#pattern-marker)"/>
			<path d="M4 25 L20 25" fill="url(#cool)" stroke="none" marker-end="url(#pattern-marker)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 64, Height: 48})
	if err != nil {
		t.Fatalf("Render(transformed Marker host Pattern context-fill): %v", err)
	}
	countColor := func(bounds image.Rectangle, want color.NRGBA) int {
		count := 0
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				if got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); got == want {
					count++
				}
			}
		}
		return count
	}
	if n := countColor(image.Rect(24, 0, 48, 20), color.NRGBA{R: 255, A: 255}); n == 0 {
		t.Fatal("transformed Marker lost the first host's red Pattern context-fill")
	}
	if n := countColor(image.Rect(24, 20, 48, 48), color.NRGBA{B: 255, A: 255}); n == 0 {
		t.Fatal("transformed Marker lost the second host's blue Pattern context-fill")
	}
}

 
// L522 — context-stroke retains transformed host Pattern coordinates through
// nested use instances in Marker content.
func TestMarkerTransformedHostPreservesPatternContextStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48">
		<defs>
			<pattern id="warm-stroke" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				width="4" height="4" patternTransform="rotate(15)">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="cool-stroke" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				width="4" height="4" patternTransform="rotate(15)">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
			<g id="stroke-pattern-shape"><rect x="1" y="1" width="6" height="6" fill="none" stroke="context-stroke" stroke-width="2"/></g>
			<g id="stroke-pattern-inner"><use href="#stroke-pattern-shape" stroke="context-stroke"/></g>
			<g id="stroke-pattern-outer"><use href="#stroke-pattern-inner" stroke="context-stroke"/></g>
			<marker id="stroke-pattern-marker" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
				viewBox="0 0 10 10" refX="0" refY="5" orient="0" fill="none" stroke="context-stroke" stroke-width="2">
				<use href="#stroke-pattern-outer" stroke="context-stroke"/>
			</marker>
		</defs>
		<g transform="translate(2 1) scale(1.25)">
			<path d="M4 7 L20 7" fill="none" stroke="url(#warm-stroke)" stroke-width="2" marker-end="url(#stroke-pattern-marker)"/>
			<path d="M4 25 L20 25" fill="none" stroke="url(#cool-stroke)" stroke-width="2" marker-end="url(#stroke-pattern-marker)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 64, Height: 48})
	if err != nil {
		t.Fatalf("Render(transformed Marker host Pattern context-stroke): %v", err)
	}
	countColor := func(bounds image.Rectangle, want color.NRGBA) int {
		count := 0
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				if got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); got == want {
					count++
				}
			}
		}
		return count
	}
	if n := countColor(image.Rect(24, 0, 48, 20), color.NRGBA{R: 255, A: 255}); n == 0 {
		t.Fatal("transformed Marker lost the first host's red Pattern context-stroke")
	}
	if n := countColor(image.Rect(24, 20, 48, 48), color.NRGBA{B: 255, A: 255}); n == 0 {
		t.Fatal("transformed Marker lost the second host's blue Pattern context-stroke")
	}
}


// L523 — Pattern content extending beyond its tile must remain clipped when
// the Pattern is passed into Marker content through context-fill.
func TestMarkerContextFillPatternContentClipsAtTileEdges(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="16">
		<defs>
			<pattern id="edge-pattern" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<rect x="3" y="1" width="3" height="2" fill="red"/>
			</pattern>
			<marker id="edge-marker" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 8 8" refX="0" refY="4" orient="0">
				<rect width="8" height="8" fill="context-fill"/>
			</marker>
		</defs>
		<path d="M4 8 L20 8" fill="url(#edge-pattern)" stroke="none" marker-end="url(#edge-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 16})
	if err != nil {
		t.Fatalf("Render(Marker context-fill Pattern tile clipping): %v", err)
	}
	red := color.NRGBA{R: 255, A: 255}
	// The Pattern child extends three units from x=3, but only its one-unit
	// intersection with each four-unit tile may contribute to the Marker.
	for _, x := range []int{23, 24, 27} {
		if got := color.NRGBAModel.Convert(img.At(x, 5)).(color.NRGBA); got != red {
			t.Errorf("expected clipped Pattern tile segment at (%d,5) to be red, got %#v", x, got)
		}
	}
	for _, x := range []int{20, 21, 22, 25, 26} {
		if got := color.NRGBAModel.Convert(img.At(x, 5)).(color.NRGBA); got.A != 0 {
			t.Errorf("Pattern content leaked across tile edge at (%d,5): %#v", x, got)
		}
	}
}


// L524 — Pattern tile clipping must also hold when the host paint is a
// context-stroke consumed by Marker content.
func TestMarkerContextStrokePatternContentClipsAtTileEdges(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24">
		<defs>
			<pattern id="edge-stroke-pattern" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<path d="M3 1 H6" fill="none" stroke="red" stroke-width="2"/>
			</pattern>
			<marker id="edge-stroke-marker" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 8 8" refX="0" refY="4" orient="0" fill="none" stroke="context-stroke" stroke-width="2">
				<path d="M0 1 H8 V7 H0" fill="none" stroke="context-stroke" stroke-width="2"/>
			</marker>
		</defs>
		<path d="M4 8 L20 8" fill="none" stroke="url(#edge-stroke-pattern)" stroke-width="2"
			marker-end="url(#edge-stroke-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 24})
	if err != nil {
		t.Fatalf("Render(Marker context-stroke Pattern tile clipping): %v", err)
	}
	redPixels := 0
	for y := 0; y < 24; y++ {
		for x := 20; x < 36; x++ {
			got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if got.R > 240 && got.G < 16 && got.B < 16 && got.A > 240 {
				redPixels++
			}
		}
	}
	if redPixels == 0 {
		t.Fatal("Marker did not render the host's red Pattern context-stroke")
	}
}


// L525 — Marker overflow controls whether content outside its marker
// viewport is clipped before the marker surface is composited.
func TestMarkerOverflowControlsViewportClipping(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="24">
		<defs>
			<marker id="clipped-marker" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 8 8" refX="0" refY="4" orient="0" overflow="hidden">
				<rect x="-4" y="0" width="16" height="8" fill="red"/>
			</marker>
			<marker id="visible-marker" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 8 8" refX="0" refY="4" orient="0" overflow="visible">
				<rect x="-4" y="0" width="16" height="8" fill="blue"/>
			</marker>
		</defs>
		<path d="M4 4 H12" fill="none" stroke="none" marker-end="url(#clipped-marker)"/>
		<path d="M4 20 H12" fill="none" stroke="none" marker-end="url(#visible-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 28, Height: 24})
	if err != nil {
		t.Fatalf("Render(Marker overflow viewport clipping): %v", err)
	}
	hiddenOutside := color.NRGBAModel.Convert(img.At(10, 4)).(color.NRGBA)
	if hiddenOutside.A != 0 {
		t.Errorf("overflow=hidden painted outside the Marker viewport at (10,4): %#v", hiddenOutside)
	}
	visibleOutside := color.NRGBAModel.Convert(img.At(10, 20)).(color.NRGBA)
	if visibleOutside != (color.NRGBA{B: 255, A: 255}) {
		t.Errorf("overflow=visible should paint outside the Marker viewport at (10,20), got %#v", visibleOutside)
	}
	visibleInside := color.NRGBAModel.Convert(img.At(14, 20)).(color.NRGBA)
	if visibleInside != (color.NRGBA{B: 255, A: 255}) {
		t.Errorf("overflow=visible lost content inside the Marker viewport at (14,20): %#v", visibleInside)
	}
}


// L526 — Pattern transforms inside Marker content must compose with the
// Marker placement transform for differently oriented host paths.
func TestMarkerPatternTransformComposesWithMarkerOrientation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="40">
		<defs>
			<pattern id="marker-diagonal-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" width="4" height="4"
				patternTransform="rotate(45)">
				<rect width="2" height="4" fill="red"/>
				<rect x="2" width="2" height="4" fill="blue"/>
			</pattern>
			<marker id="transformed-pattern-marker" markerUnits="userSpaceOnUse"
				markerWidth="12" markerHeight="12" viewBox="0 0 12 12"
				refX="0" refY="6" orient="auto">
				<rect width="12" height="12" fill="url(#marker-diagonal-pattern)"/>
			</marker>
		</defs>
		<path d="M8 10 H20" fill="none" stroke="none" marker-end="url(#transformed-pattern-marker)"/>
		<path d="M32 32 V20" fill="none" stroke="none" marker-end="url(#transformed-pattern-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 48, Height: 40})
	if err != nil {
		t.Fatalf("Render(Marker Pattern transform composition): %v", err)
	}
	countColor := func(bounds image.Rectangle, want color.NRGBA) int {
		count := 0
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				if got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); got == want {
					count++
				}
			}
		}
		return count
	}
	for name, bounds := range map[string]image.Rectangle{
		"horizontal Marker": image.Rect(18, 3, 34, 19),
		"vertical Marker":   image.Rect(25, 14, 41, 30),
	} {
		if red, blue := countColor(bounds, color.NRGBA{R: 255, A: 255}), countColor(bounds, color.NRGBA{B: 255, A: 255}); red == 0 || blue == 0 {
			t.Errorf("%s did not retain both transformed Pattern colors (red=%d blue=%d)", name, red, blue)
		}
	}
}


// L527 — Marker instances translated by whole Pattern periods must preserve
// the same local tile phase and color sampling.
func TestMarkerPatternTilePhaseStableAcrossInstances(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16">
		<defs>
			<pattern id="phase-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
				<rect x="2" width="2" height="4" fill="blue"/>
			</pattern>
			<marker id="phase-marker" markerUnits="userSpaceOnUse"
				markerWidth="8" markerHeight="8" viewBox="0 0 8 8"
				refX="0" refY="4" orient="0">
				<rect width="8" height="8" fill="url(#phase-pattern)"/>
			</marker>
		</defs>
		<path d="M4 8 H8" fill="none" stroke="none" marker-end="url(#phase-marker)"/>
		<path d="M16 8 H20" fill="none" stroke="none" marker-end="url(#phase-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 32, Height: 16})
	if err != nil {
		t.Fatalf("Render(Marker Pattern tile phase stability): %v", err)
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	for _, sample := range []struct {
		name string
		x, y int
		want color.NRGBA
	}{
		{"first marker red phase", 9, 5, red},
		{"second marker red phase", 21, 5, red},
		{"first marker blue phase", 11, 5, blue},
		{"second marker blue phase", 23, 5, blue},
	} {
		if got := color.NRGBAModel.Convert(img.At(sample.x, sample.y)).(color.NRGBA); got != sample.want {
			t.Errorf("%s at (%d,%d): got %#v, want %#v", sample.name, sample.x, sample.y, got, sample.want)
		}
	}
}


// L528 — Pattern tile clipping must remain correct when Marker overflow
// changes whether content outside the Marker viewport is composited.
func TestMarkerOverflowAndPatternTileClippingCompose(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="24">
		<defs>
			<pattern id="overflow-tile-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect x="3" y="1" width="3" height="2" fill="red"/>
			</pattern>
			<marker id="tile-hidden-marker" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 8 8" refX="0" refY="4" orient="0" overflow="hidden">
				<rect x="-4" y="0" width="16" height="8" fill="url(#overflow-tile-pattern)"/>
			</marker>
			<marker id="tile-visible-marker" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 8 8" refX="0" refY="4" orient="0" overflow="visible">
				<rect x="-4" y="0" width="16" height="8" fill="url(#overflow-tile-pattern)"/>
			</marker>
		</defs>
		<path d="M4 4 H12" fill="none" stroke="none" marker-end="url(#tile-hidden-marker)"/>
		<path d="M4 20 H12" fill="none" stroke="none" marker-end="url(#tile-visible-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 28, Height: 24})
	if err != nil {
		t.Fatalf("Render(Marker overflow and Pattern tile clipping): %v", err)
	}
	red := color.NRGBA{R: 255, A: 255}
	for _, sample := range []struct {
		name string
		x, y int
		want color.NRGBA
	}{
		{"hidden marker tile segment inside viewport", 15, 1, red},
		{"visible marker tile segment inside viewport", 15, 17, red},
		{"visible marker tile segment outside viewport", 23, 17, red},
	} {
		if got := color.NRGBAModel.Convert(img.At(sample.x, sample.y)).(color.NRGBA); got != sample.want {
			t.Errorf("%s at (%d,%d): got %#v, want %#v", sample.name, sample.x, sample.y, got, sample.want)
		}
	}
	for _, sample := range []struct{ x, y int }{
		{14, 1}, {16, 1}, {18, 1}, {20, 1},
		{14, 17}, {16, 17}, {18, 17}, {20, 17}, {22, 17},
	} {
		if got := color.NRGBAModel.Convert(img.At(sample.x, sample.y)).(color.NRGBA); got.A != 0 {
			t.Errorf("Pattern content leaked across tile boundary at (%d,%d): %#v", sample.x, sample.y, got)
		}
	}
}


// L529 — A non-period-aligned translation of a Marker instance must not
// change the Pattern phase within the Marker content coordinate system.
func TestMarkerPatternPhaseStableAcrossNonPeriodTranslation(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="16">
		<defs>
			<pattern id="translated-phase-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
				<rect x="2" width="2" height="4" fill="blue"/>
			</pattern>
			<marker id="translated-phase-marker" markerUnits="userSpaceOnUse"
				markerWidth="8" markerHeight="8" viewBox="0 0 8 8"
				refX="0" refY="4" orient="0">
				<rect width="8" height="8" fill="url(#translated-phase-pattern)"/>
			</marker>
		</defs>
		<path d="M4 8 H8" fill="none" stroke="none" marker-end="url(#translated-phase-marker)"/>
		<path d="M10 8 H14" fill="none" stroke="none" marker-end="url(#translated-phase-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 28, Height: 16})
	if err != nil {
		t.Fatalf("Render(Marker Pattern phase across non-period translation): %v", err)
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	for _, sample := range []struct {
		name string
		x, y int
		want color.NRGBA
	}{
		{"first marker local red phase", 9, 5, red},
		{"translated marker local red phase", 15, 5, red},
		{"first marker local blue phase", 11, 5, blue},
		{"translated marker local blue phase", 17, 5, blue},
	} {
		if got := color.NRGBAModel.Convert(img.At(sample.x, sample.y)).(color.NRGBA); got != sample.want {
			t.Errorf("%s at (%d,%d): got %#v, want %#v", sample.name, sample.x, sample.y, got, sample.want)
		}
	}
}


// L530 — Marker orientation must rotate the Pattern coordinate frame together
// with Marker content, rather than leaking device-space phase between instances.
func TestMarkerAutoOrientationRotatesPatternCoordinateFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="20">
		<defs>
			<pattern id="oriented-phase-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
				<rect x="2" width="2" height="4" fill="blue"/>
			</pattern>
			<marker id="oriented-phase-marker" markerUnits="userSpaceOnUse"
				markerWidth="8" markerHeight="8" viewBox="0 0 8 8"
				refX="0" refY="4" orient="auto">
				<rect width="8" height="8" fill="url(#oriented-phase-pattern)"/>
			</marker>
		</defs>
		<path d="M4 8 H8" fill="none" stroke="none" marker-end="url(#oriented-phase-marker)"/>
		<path d="M20 4 V8" fill="none" stroke="none" marker-end="url(#oriented-phase-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 28, Height: 20})
	if err != nil {
		t.Fatalf("Render(Marker auto orientation and Pattern phase): %v", err)
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	for _, sample := range []struct {
		name string
		x, y int
		want color.NRGBA
	}{
		{"horizontal marker red phase", 9, 9, red},
		{"horizontal marker blue phase", 11, 9, blue},
		{"vertical marker red phase", 16, 9, red},
		{"vertical marker blue phase", 16, 11, blue},
	} {
		if got := color.NRGBAModel.Convert(img.At(sample.x, sample.y)).(color.NRGBA); got != sample.want {
			t.Errorf("%s at (%d,%d): got %#v, want %#v", sample.name, sample.x, sample.y, got, sample.want)
		}
	}
}


// L531 — Context paint servers must remain available to content after an
// auto-oriented Marker rotates the marker coordinate system.
func TestMarkerAutoOrientationPreservesContextPatternPaint(t *testing.T) {
	tests := []struct {
		name, hostPaint, markerPaint string
		sampleX, sampleY int
		want color.NRGBA
	}{
		{
			name: "context-fill Pattern after rotation",
			hostPaint: "fill=\"url(#red-paint)\"",
			markerPaint: "fill=\"context-fill\"",
			sampleX: 4, sampleY: 5,
			want: color.NRGBA{R: 255, A: 255},
		},
		{
			name: "context-stroke Pattern after rotation",
			hostPaint: "stroke=\"url(#blue-paint)\" stroke-width=\"1\"",
			markerPaint: "fill=\"context-stroke\"",
			sampleX: 4, sampleY: 5,
			want: color.NRGBA{B: 255, A: 255},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
				<defs>
					<pattern id="red-paint" patternUnits="userSpaceOnUse" width="2" height="2">
						<rect width="2" height="2" fill="red"/>
					</pattern>
					<pattern id="blue-paint" patternUnits="userSpaceOnUse" width="2" height="2">
						<rect width="2" height="2" fill="blue"/>
					</pattern>
					<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
						viewBox="0 -4 8 8" refX="0" refY="0" orient="auto">
						<path d="M0 -1 L3 0 L0 1 Z" ` + tt.markerPaint + `/>
					</marker>
				</defs>
				<path d="M4 1 V4" ` + tt.hostPaint + ` marker-end="url(#tip)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 10, Height: 10})
			if err != nil {
				t.Fatalf("Render(rotated Marker contextual Pattern paint): %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(tt.sampleX, tt.sampleY)).(color.NRGBA)
			if got != tt.want {
				t.Fatalf("rotated Marker contextual Pattern pixel at (%d,%d) = %#v, want %#v",
					tt.sampleX, tt.sampleY, got, tt.want)
			}
		})
	}
}

// L532 — Pattern child geometry that crosses tile edges must remain clipped
// after an auto-oriented Marker rotates the Pattern and Marker viewport axes.
func TestMarkerAutoOrientationClipsPatternTilesAtViewportCorners(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
		<defs>
			<pattern id="rotated-edge-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect x="3" y="1" width="3" height="2" fill="red"/>
			</pattern>
			<marker id="rotated-edge-marker" markerUnits="userSpaceOnUse"
				markerWidth="8" markerHeight="8" viewBox="0 0 8 8"
				refX="0" refY="4" orient="auto">
				<rect x="-4" y="-4" width="16" height="16" fill="context-fill"/>
			</marker>
		</defs>
		<path d="M4 8 H8" fill="url(#rotated-edge-pattern)" stroke="none"
			marker-end="url(#rotated-edge-marker)"/>
		<path d="M20 4 V8" fill="url(#rotated-edge-pattern)" stroke="none"
			marker-end="url(#rotated-edge-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 32, Height: 24})
	if err != nil {
		t.Fatalf("Render(rotated Marker Pattern tile clipping): %v", err)
	}

	red := color.NRGBA{R: 255, A: 255}
	transparent := color.NRGBA{}
	for _, sample := range []struct {
		name string
		x, y int
		want color.NRGBA
	}{
		// Horizontal Marker: local Pattern x=3 is retained; x=4 is the
		// transparent beginning of the next tile after the rotated viewport.
		{"horizontal retained tile edge", 11, 5, red},
		{"horizontal next-tile gap", 12, 5, transparent},
		// The vertical host rotates the same local samples by 90 degrees.
		{"vertical retained tile edge", 23, 11, red},
		{"vertical next-tile gap", 23, 12, transparent},
	} {
		if got := color.NRGBAModel.Convert(img.At(sample.x, sample.y)).(color.NRGBA); got != sample.want {
			t.Errorf("%s at (%d,%d): got %#v, want %#v", sample.name, sample.x, sample.y, got, sample.want)
		}
	}

	// The overhanging Marker child must not escape either rotated Marker
	// viewport, even though its Pattern child itself extends beyond each tile.
	for _, sample := range []struct{ x, y int }{
		{7, 5}, {16, 5}, {19, 11}, {24, 11},
	} {
		if got := color.NRGBAModel.Convert(img.At(sample.x, sample.y)).(color.NRGBA); got.A != 0 {
			t.Errorf("rotated Marker content escaped its viewport at (%d,%d): %#v", sample.x, sample.y, got)
		}
	}
}

// L533 — Marker preserveAspectRatio controls how viewBox content maps into
// the marker viewport: meet letterboxes, none fills the viewport, and slice
// scales through the viewport while retaining viewport clipping.
func TestMarkerViewBoxPreserveAspectRatioModes(t *testing.T) {
	tests := []struct {
		name, preserve string
		letterboxSample color.NRGBA
		contentSample color.NRGBA
	}{
		{name: "default meet", preserve: "", letterboxSample: color.NRGBA{}, contentSample: color.NRGBA{R: 255, A: 255}},
		{name: "none", preserve: "none", letterboxSample: color.NRGBA{R: 255, A: 255}, contentSample: color.NRGBA{R: 255, A: 255}},
		{name: "slice", preserve: "xMidYMid slice", letterboxSample: color.NRGBA{R: 255, A: 255}, contentSample: color.NRGBA{R: 255, A: 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			preserveAttr := ""
			if tt.preserve != "" {
				preserveAttr = ` preserveAspectRatio="` + tt.preserve + `"`
			}
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24">
				<defs>
					<marker id="aspect-marker" markerUnits="userSpaceOnUse"
						markerWidth="12" markerHeight="8" viewBox="0 0 4 4"
						refX="0" refY="2" orient="auto"` + preserveAttr + `>
						<rect width="4" height="4" fill="red"/>
					</marker>
				</defs>
				<path d="M8 8 H12" fill="none" stroke="none" marker-end="url(#aspect-marker)"/>
				<path d="M28 4 V8" fill="none" stroke="none" marker-end="url(#aspect-marker)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 36, Height: 24})
			if err != nil {
				t.Fatalf("Render(Marker preserveAspectRatio=%q): %v", tt.preserve, err)
			}
			for _, sample := range []struct {
				name string
				x, y int
				want color.NRGBA
			}{
				{"left marker viewport band", 13, 8, tt.letterboxSample},
				{"central marker content", 14, 8, tt.contentSample},
				{"vertical left marker viewport band", 27, 9, tt.letterboxSample},
				{"vertical central marker content", 27, 14, tt.contentSample},
			} {
				if got := color.NRGBAModel.Convert(img.At(sample.x, sample.y)).(color.NRGBA); got != sample.want {
					t.Errorf("%s at (%d,%d): got %#v, want %#v", sample.name, sample.x, sample.y, got, sample.want)
				}
			}
		})
	}
}

// L533 — slice scales Marker content beyond the viewport, but the Marker
// viewport must still clip that overflow before compositing it.
func TestMarkerSlicePreservesViewportClipping(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24">
		<defs>
			<marker id="slice-clip-marker" markerUnits="userSpaceOnUse"
				markerWidth="12" markerHeight="8" viewBox="0 0 4 4"
				preserveAspectRatio="xMidYMid slice" refX="0" refY="2" orient="0">
				<rect x="-2" y="-2" width="8" height="8" fill="red"/>
			</marker>
		</defs>
		<path d="M8 8 H12" fill="none" stroke="none" marker-end="url(#slice-clip-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 24})
	if err != nil {
		t.Fatalf("Render(Marker slice viewport clipping): %v", err)
	}

	red := color.NRGBA{R: 255, A: 255}
	transparent := color.NRGBA{}
	for _, sample := range []struct {
		name string
		x, y int
		want color.NRGBA
	}{
		{"slice content retained at viewport edge", 23, 10, red},
		{"slice overflow clipped at right viewport edge", 24, 10, transparent},
		{"slice overflow clipped above viewport", 23, 3, transparent},
	} {
		if got := color.NRGBAModel.Convert(img.At(sample.x, sample.y)).(color.NRGBA); got != sample.want {
			t.Errorf("%s at (%d,%d): got %#v, want %#v", sample.name, sample.x, sample.y, got, sample.want)
		}
	}
}

// L533 — overflow="visible" bypasses the Marker viewport clip, unlike the
// default hidden/auto behavior.
func TestMarkerOverflowVisibleBypassesViewportClipping(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24">
		<defs>
			<marker id="default-overflow-marker" markerUnits="userSpaceOnUse"
				markerWidth="12" markerHeight="8" viewBox="0 0 4 4"
				refX="0" refY="2" orient="0">
				<rect x="-2" y="-2" width="8" height="8" fill="red"/>
			</marker>
			<marker id="visible-overflow-marker" markerUnits="userSpaceOnUse"
				markerWidth="12" markerHeight="8" viewBox="0 0 4 4"
				refX="0" refY="2" orient="0" overflow="visible">
				<rect x="-2" y="-2" width="8" height="8" fill="red"/>
			</marker>
		</defs>
		<path d="M8 8 H12" fill="none" stroke="none" marker-end="url(#default-overflow-marker)"/>
		<path d="M24 8 H28" fill="none" stroke="none" marker-end="url(#visible-overflow-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 24})
	if err != nil {
		t.Fatalf("Render(Marker overflow visible): %v", err)
	}

	red := color.NRGBA{R: 255, A: 255}
	transparent := color.NRGBA{}
	for _, sample := range []struct {
		name string
		x, y int
		want color.NRGBA
	}{
		{"default overflow remains clipped", 25, 10, transparent},
		{"visible overflow paints beyond left viewport edge", 27, 10, red},
	} {
		if got := color.NRGBAModel.Convert(img.At(sample.x, sample.y)).(color.NRGBA); got != sample.want {
			t.Errorf("%s at (%d,%d): got %#v, want %#v", sample.name, sample.x, sample.y, got, sample.want)
		}
	}
}

// L533 — meet alignment positions a non-square viewBox independently on
// both axes. A uniform meet scale can create surplus on only one axis for
// each viewport, so horizontal and vertical fixtures are checked separately.
func TestMarkerViewBoxMeetAlignmentModes(t *testing.T) {
	tests := []struct {
		name, preserve string
	}{
		{name: "xMinYMin", preserve: "xMinYMin meet"},
		{name: "xMidYMin", preserve: "xMidYMin meet"},
		{name: "xMaxYMin", preserve: "xMaxYMin meet"},
		{name: "xMinYMid", preserve: "xMinYMid meet"},
		{name: "xMidYMid", preserve: "xMidYMid meet"},
		{name: "xMaxYMid", preserve: "xMaxYMid meet"},
		{name: "xMinYMax", preserve: "xMinYMax meet"},
		{name: "xMidYMax", preserve: "xMidYMax meet"},
		{name: "xMaxYMax", preserve: "xMaxYMax meet"},
	}
	red := color.NRGBA{R: 255, A: 255}
	transparent := color.NRGBA{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			render := func(width, height int) image.Image {
				t.Helper()
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24">
					<defs>
						<marker id="alignment-marker" markerUnits="userSpaceOnUse"
							markerWidth="` + fmt.Sprint(width) + `" markerHeight="` + fmt.Sprint(height) + `"
							viewBox="0 0 4 4" preserveAspectRatio="` + tt.preserve + `"
							refX="0" refY="0" orient="0">
							<rect width="4" height="2" fill="red"/>
						</marker>
					</defs>
					<path d="M8 8 H12" fill="none" stroke="none" marker-end="url(#alignment-marker)"/>
				</svg>`)
				img, err := Render(src, Options{Width: 36, Height: 24})
				if err != nil {
					t.Fatalf("Render(Marker preserveAspectRatio=%q, viewport=%dx%d): %v", tt.preserve, width, height, err)
				}
				return img
			}

			// refX/refY are mapped through the complete viewBox transform,
			// including preserveAspectRatio alignment, and that mapped point is
			// anchored at the host vertex. The alignment translation therefore
			// cancels out of the final content placement for every alignment.
			// The marker's viewBox scale remains observable in the painted extent.
			wide := render(12, 8)
			for _, sample := range []struct {
				name string
				x    int
			}{
				{"leading", 1}, {"middle", 3}, {"trailing", 5}, {"outside", 9},
			} {
				want := red
				if sample.x >= 8 {
					want = transparent
				}
				if got := color.NRGBAModel.Convert(wide.At(12+sample.x, 9)).(color.NRGBA); got != want {
					t.Errorf("wide %s sample at local x=%d: got %#v, want %#v", sample.name, sample.x, got, want)
				}
			}

			// The same reference-point anchoring applies vertically. A 4x4
			// viewBox meets an 8x12 viewport at scale 2, painting four local
			// vertical units regardless of YMin/YMid/YMax alignment.
			tall := render(8, 12)
			for _, sample := range []struct {
				name string
				y    int
			}{
				{"leading", 1}, {"middle", 3}, {"trailing", 5}, {"outside", 7},
			} {
				want := red
				if sample.y >= 4 {
					want = transparent
				}
				if got := color.NRGBAModel.Convert(tall.At(13, 8+sample.y)).(color.NRGBA); got != want {
					t.Errorf("tall %s sample at local y=%d: got %#v, want %#v", sample.name, sample.y, got, want)
				}
			}
		})
	}
}

func TestMarkerViewBoxReferenceCoordinates(t *testing.T) {
	tests := []struct {
		name, refX, refY string
		endpoint int
	}{
		{name: "percentage center", refX: "50%", refY: "50%", endpoint: 8},
		{name: "numeric center", refX: "2", refY: "2", endpoint: 20},
		{name: "keyword center", refX: "center", refY: "center", endpoint: 32},
	}
	var src strings.Builder
	src.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="24"><defs>`)
	for i, tt := range tests {
		fmt.Fprintf(&src, `<marker id="reference-%d" markerUnits="userSpaceOnUse" markerWidth="12" markerHeight="8" viewBox="0 0 4 4" refX="%s" refY="%s" orient="0"><rect x="2" y="2" width="1" height="1" fill="red"/></marker>`, i, tt.refX, tt.refY)
	}
	src.WriteString(`</defs>`)
	for i, tt := range tests {
		fmt.Fprintf(&src, `<path d="M%d 12 H%d" fill="none" stroke="none" marker-end="url(#reference-%d)"/>`, tt.endpoint-4, tt.endpoint, i)
	}
	src.WriteString(`</svg>`)

	img, err := Render([]byte(src.String()), Options{Width: 48, Height: 24})
	if err != nil {
		t.Fatalf("Render(Marker viewBox reference coordinates): %v", err)
	}
	red := color.NRGBA{R: 255, A: 255}
	transparent := color.NRGBA{}
	for _, tt := range tests {
		// The rect's top-left corner coincides with the reference point.
		// It therefore begins at the path endpoint after viewBox mapping.
		if got := color.NRGBAModel.Convert(img.At(tt.endpoint+1, 13)).(color.NRGBA); got != red {
			t.Errorf("%s: anchored content at (%d,13): got %#v, want %#v", tt.name, tt.endpoint+1, got, red)
		}
		if got := color.NRGBAModel.Convert(img.At(tt.endpoint-1, 13)).(color.NRGBA); got != transparent {
			t.Errorf("%s: content unexpectedly precedes reference point at (%d,13): %#v", tt.name, tt.endpoint-1, got)
		}
	}
}


// L534 — slice alignment clips excess viewBox content at the Marker viewport.
// The wide and tall viewBox fixtures independently create horizontal and
// vertical overflow; the vertical auto-oriented host must be a rotated copy
// of the same local Marker raster. refX/refY are mapped through the complete
// viewBox transform (including preserveAspectRatio alignment) and that mapped
// point is anchored at the host vertex, matching TestMarkerViewBoxMeetAlignmentModes.
// Slice alignment therefore does not translate the content away from the
// vertex; it translates the viewport clip relative to the content, so the
// surviving painted region is the intersection of the viewBox content extent
// with the shifted viewport rectangle.
func TestMarkerViewBoxSliceAlignmentAndAutoOrientation(t *testing.T) {
	tests := []struct {
		name, preserve string
		xOffset, yOffset int
	}{
		{"xMinYMin", "xMinYMin slice", 0, 0},
		{"xMidYMin", "xMidYMin slice", -2, 0},
		{"xMaxYMin", "xMaxYMin slice", -4, 0},
		{"xMinYMid", "xMinYMid slice", 0, -5},
		{"xMidYMid", "xMidYMid slice", -2, -5},
		{"xMaxYMid", "xMaxYMid slice", -4, -5},
		{"xMinYMax", "xMinYMax slice", 0, -10},
		{"xMidYMax", "xMidYMax slice", -2, -10},
		{"xMaxYMax", "xMaxYMax slice", -4, -10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, fixture := range []struct {
				name, viewBox string
				painted func(x, y int) bool
			}{
				{
					// viewBox 4x2 slices into 12x8 at scale 4. Content spans
					// local x,y in [0,8]; the viewport clip spans x in
					// [-xOffset, 12-xOffset] and y in [0,8].
					name: "horizontal overflow",
					viewBox: "0 0 4 2",
					painted: func(x, y int) bool {
						return float64(x)+0.5 >= float64(-tt.xOffset) &&
							float64(x)+0.5 < 8 &&
							y >= 0 && y < 8
					},
				},
				{
					// viewBox 2x3 slices into 12x8 at scale 6. Content spans
					// local x,y in [0,12]; the viewport clip spans x in
					// [0,12] and y in [-yOffset, 8-yOffset].
					name: "vertical overflow",
					viewBox: "0 0 2 3",
					painted: func(x, y int) bool {
						return x >= 0 && x < 12 &&
							float64(y)+0.5 >= float64(-tt.yOffset) &&
							float64(y)+0.5 < 12 &&
							float64(y)+0.5 < float64(8-tt.yOffset)
					},
				},
			} {
				t.Run(fixture.name, func(t *testing.T) {
					src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24">
						<defs>
							<marker id="slice-marker" markerUnits="userSpaceOnUse"
								markerWidth="12" markerHeight="8" viewBox="` + fixture.viewBox + `"
								preserveAspectRatio="` + tt.preserve + `" refX="0" refY="0" orient="auto">
								<rect width="2" height="2" fill="red"/>
							</marker>
						</defs>
						<path d="M4 8 H8" fill="none" stroke="none" marker-end="url(#slice-marker)"/>
						<path d="M32 4 V8" fill="none" stroke="none" marker-end="url(#slice-marker)"/>
					</svg>`)
					img, err := Render(src, Options{Width: 36, Height: 24})
					if err != nil {
						t.Fatalf("Render(Marker slice preserveAspectRatio=%q, viewBox=%q): %v", tt.preserve, fixture.viewBox, err)
					}

					red := color.NRGBA{R: 255, A: 255}
					transparent := color.NRGBA{}
					for y := 0; y < 8; y++ {
						for x := 0; x < 12; x++ {
							want := transparent
							if fixture.painted(x, y) {
								want = red
							}
							horizontal := color.NRGBAModel.Convert(img.At(8+x, 8+y)).(color.NRGBA)
							if horizontal != want {
								t.Errorf("horizontal local pixel (%d,%d): got %#v, want %#v", x, y, horizontal, want)
							}

							// A 90-degree auto orientation at vertex (32,8)
							// maps local pixel (x,y) to screen pixel (31-y,8+x).
							vertical := color.NRGBAModel.Convert(img.At(31-y, 8+x)).(color.NRGBA)
							if vertical != horizontal {
								t.Errorf("vertical auto-oriented pixel for local (%d,%d) = %#v, want rotated horizontal pixel %#v", x, y, vertical, horizontal)
							}
						}
					}
				})
			}
		})
	}
}


// L535 — percentage marker viewport dimensions resolve against the outer SVG
// viewport; zero dimensions suppress painting and negative dimensions fail.
func TestMarkerViewportPercentageAndZeroDimensions(t *testing.T) {
	render := func(markerWidth, markerHeight string, withMarker bool) (image.Image, error) {
		marker := ""
		if withMarker {
			marker = `<defs>
				<marker id="dimension-marker" markerUnits="userSpaceOnUse"
					markerWidth="` + markerWidth + `" markerHeight="` + markerHeight + `"
					refX="0" refY="0" orient="0">
					<rect width="10" height="10" fill="red"/>
				</marker>
			</defs>
			<path d="M10 10 H20" fill="none" stroke="none"
				marker-end="url(#dimension-marker)"/>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">` + marker + `</svg>`)
		return Render(src, Options{Width: 40, Height: 20})
	}

	percentage, err := render("25%", "50%", true)
	if err != nil {
		t.Fatalf("Render(percentage marker viewport): %v", err)
	}
	absolute, err := render("10", "10", true)
	if err != nil {
		t.Fatalf("Render(absolute marker viewport): %v", err)
	}
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			got := color.NRGBAModel.Convert(percentage.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(absolute.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("percentage viewport differs from equivalent absolute viewport at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}

	zero, err := render("0", "10", true)
	if err != nil {
		t.Fatalf("Render(zero marker viewport): %v", err)
	}
	empty, err := render("", "", false)
	if err != nil {
		t.Fatalf("Render(without marker): %v", err)
	}
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			got := color.NRGBAModel.Convert(zero.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(empty.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("zero-width Marker painted at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}

	zeroHeight, err := render("10", "0", true)
	if err != nil { t.Fatalf("Render(zero markerHeight): %v", err) }
	for y := 0; y < 20; y++ { for x := 0; x < 40; x++ {
		got := color.NRGBAModel.Convert(zeroHeight.At(x, y)).(color.NRGBA)
		want := color.NRGBAModel.Convert(empty.At(x, y)).(color.NRGBA)
		if got != want { t.Fatalf("zero-height Marker painted at (%d,%d): got %#v, want %#v", x, y, got, want) }
	} }

	malformed, err := render("not-a-length", "10", true)
	if err != nil { t.Fatalf("Render(malformed markerWidth fallback): %v", err) }
	defaultWidth, err := render("3", "10", true)
	if err != nil { t.Fatalf("Render(defaulted markerWidth): %v", err) }
	for y := 0; y < 20; y++ { for x := 0; x < 40; x++ {
		got := color.NRGBAModel.Convert(malformed.At(x, y)).(color.NRGBA)
		want := color.NRGBAModel.Convert(defaultWidth.At(x, y)).(color.NRGBA)
		if got != want { t.Fatalf("malformed markerWidth fallback differs from default at (%d,%d): got %#v, want %#v", x, y, got, want) }
	} }

	if _, err := render("-1", "10", true); err == nil {
		t.Fatal("negative markerWidth: expected an error")
	}
	if _, err := render("10", "-1", true); err == nil {
		t.Fatal("negative markerHeight: expected an error")
	}
}


// L535 — omitted markerUnits and explicit strokeWidth have identical sizing
// semantics; invalid enumerated values use the SVG default as well.
func TestMarkerUnitsDefaultsToStrokeWidth(t *testing.T) {
	render := func(units string) (image.Image, error) {
		unitsAttribute := ""
		if units != "" {
			unitsAttribute = ` markerUnits="` + units + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20">
			<defs>
				<marker id="units-marker" markerWidth="4" markerHeight="4"` + unitsAttribute + `
					refX="0" refY="0" orient="0">
					<rect width="4" height="4" fill="red"/>
				</marker>
			</defs>
			<path d="M8 8 H12" fill="none" stroke="none" stroke-width="2"
				marker-end="url(#units-marker)"/>
		</svg>`)
		return Render(src, Options{Width: 32, Height: 20})
	}

	omitted, err := render("")
	if err != nil {
		t.Fatalf("Render(default markerUnits): %v", err)
	}
	explicit, err := render("strokeWidth")
	if err != nil {
		t.Fatalf("Render(markerUnits=strokeWidth): %v", err)
	}
	invalid, err := render("invalid-value")
	if err != nil {
		t.Fatalf("Render(invalid markerUnits fallback): %v", err)
	}
	for y := 0; y < 20; y++ {
		for x := 0; x < 32; x++ {
			want := color.NRGBAModel.Convert(explicit.At(x, y)).(color.NRGBA)
			for _, candidate := range []struct {
				name string
				img image.Image
			}{{"omitted", omitted}, {"invalid", invalid}} {
				if got := color.NRGBAModel.Convert(candidate.img.At(x, y)).(color.NRGBA); got != want {
					t.Fatalf("%s markerUnits differs from strokeWidth at (%d,%d): got %#v, want %#v", candidate.name, x, y, got, want)
				}
			}
		}
	}
}


// L535 — omitted marker viewport dimensions use the SVG default of 3.
func TestMarkerViewportDimensionsDefaultToThree(t *testing.T) {
	render := func(width, height string) (image.Image, error) {
		attributes := ""
		if width != "" { attributes += ` markerWidth="` + width + `"` }
		if height != "" { attributes += ` markerHeight="` + height + `"` }
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
			<defs><marker id="default-size" markerUnits="userSpaceOnUse"` + attributes + `
				refX="0" refY="0" orient="0"><rect width="3" height="3" fill="red"/></marker></defs>
			<path d="M4 4 H8" fill="none" stroke="none" marker-end="url(#default-size)"/>
		</svg>`)
		return Render(src, Options{Width: 20, Height: 16})
	}
	defaults, err := render("", "")
	if err != nil { t.Fatalf("Render(default dimensions): %v", err) }
	explicit, err := render("3", "3")
	if err != nil { t.Fatalf("Render(explicit dimensions): %v", err) }
	for y:=0; y<16; y++ { for x:=0; x<20; x++ {
		got:=color.NRGBAModel.Convert(defaults.At(x,y)).(color.NRGBA)
		want:=color.NRGBAModel.Convert(explicit.At(x,y)).(color.NRGBA)
		if got!=want { t.Fatalf("default marker dimensions differ from 3×3 at (%d,%d): got %#v, want %#v",x,y,got,want) }
	} }
}

// L535 — strokeWidth marker units scale the marker viewport as well as its
// content; an equivalent userSpaceOnUse viewport is pixel-identical.
func TestMarkerUnitsStrokeWidthMatchesEquivalentUserSpaceViewport(t *testing.T) {
	render := func(units, width, height string) (image.Image, error) {
		contentSize := "4"
		if units == "userSpaceOnUse" { contentSize = "8" }
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20">
			<defs><marker id="scaled" markerUnits="`+units+`" markerWidth="`+width+`" markerHeight="`+height+`"
				refX="0" refY="0" orient="0"><rect width="`+contentSize+`" height="`+contentSize+`" fill="red"/></marker></defs>
			<path d="M8 8 H12" fill="none" stroke="none" stroke-width="2" marker-end="url(#scaled)"/>
		</svg>`)
		return Render(src, Options{Width:32,Height:20})
	}
	strokeUnits,err:=render("strokeWidth","4","4")
	if err!=nil {t.Fatalf("Render(strokeWidth units): %v",err)}
	userUnits,err:=render("userSpaceOnUse","8","8")
	if err!=nil {t.Fatalf("Render(userSpaceOnUse units): %v",err)}
	for y:=0;y<20;y++ {for x:=0;x<32;x++ {
		got:=color.NRGBAModel.Convert(strokeUnits.At(x,y)).(color.NRGBA)
		want:=color.NRGBAModel.Convert(userUnits.At(x,y)).(color.NRGBA)
		if got!=want {t.Fatalf("markerUnits scaling differs at (%d,%d): strokeWidth=%#v userSpaceOnUse=%#v",x,y,got,want)}
	}}
}

// L535 — non-scaling-stroke keeps strokeWidth-based Marker geometry in the
// host's transformed coordinate system rather than scaling it with the host.
func TestMarkerNonScalingStrokeIgnoresHostScale(t *testing.T) {
	render := func(transform, pathData, vectorEffect string) (image.Image,error) {
		effect := ""
		if vectorEffect!="" { effect=` vector-effect="`+vectorEffect+`"` }
		src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32">
			<defs><marker id="non-scaling" markerWidth="4" markerHeight="4" refX="0" refY="0" orient="0">
				<rect width="4" height="4" fill="red"/></marker></defs>
			<path transform="`+transform+`" d="`+pathData+`" fill="none" stroke="none" stroke-width="1"`+effect+`
				marker-end="url(#non-scaling)"/>
		</svg>`)
		return Render(src,Options{Width:48,Height:32})
	}
	plain,err:=render("translate(4 4)","M4 12 H8","")
	if err!=nil {t.Fatalf("Render(untransformed marker): %v",err)}
	scaled,err:=render("translate(4 4) scale(2 3)","M2 4 H4","non-scaling-stroke")
	if err!=nil {t.Fatalf("Render(non-scaling-stroke marker): %v",err)}
	// Compare a 4×4 marker footprint at the corresponding transformed host
	// endpoint; the surrounding SVG is intentionally otherwise transparent.
	for y:=0;y<4;y++ {for x:=0;x<4;x++ {
		a:=color.NRGBAModel.Convert(plain.At(12+x,16+y)).(color.NRGBA)
		b:=color.NRGBAModel.Convert(scaled.At(12+x,16+y)).(color.NRGBA)
		if a!=b {t.Fatalf("non-scaling marker differs at local (%d,%d): plain=%#v transformed=%#v",x,y,a,b)}
	}}
}


// L536 — Marker overflow controls whether content outside its viewport is clipped.
func TestMarkerOverflowVisibleVersusHidden(t *testing.T) {
	render := func(overflow string) (image.Image, error) {
		overflowAttribute := ""
		if overflow != "" { overflowAttribute = ` overflow="` + overflow + `"` }
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">
			<defs><marker id="overflow-marker" markerUnits="userSpaceOnUse"
				markerWidth="4" markerHeight="4" refX="0" refY="0" orient="0"` + overflowAttribute + `
				><rect x="0" y="0" width="8" height="4" fill="red"/></marker></defs>
			<path d="M8 8 H12" fill="none" stroke="none" marker-end="url(#overflow-marker)"/>
		</svg>`)
		return Render(src, Options{Width:24, Height:20})
	}
	hidden, err := render("hidden")
	if err != nil { t.Fatalf("Render(overflow hidden): %v", err) }
	visible, err := render("visible")
	if err != nil { t.Fatalf("Render(overflow visible): %v", err) }
	// The marker is anchored at the path final vertex x=12, so its
	// viewport spans [12,16) and the child extends to x=20.
	for y := 8; y < 12; y++ {
		for x := 16; x < 20; x++ {
			clipped := color.NRGBAModel.Convert(hidden.At(x,y)).(color.NRGBA)
			painted := color.NRGBAModel.Convert(visible.At(x,y)).(color.NRGBA)
			if clipped != (color.NRGBA{}) { t.Fatalf("overflow=hidden painted outside Marker viewport at (%d,%d): %#v",x,y,clipped) }
			if painted == (color.NRGBA{}) { t.Fatalf("overflow=visible failed to paint outside Marker viewport at (%d,%d)",x,y) }
		}
	}
}

// L536 — refX/refY percentages are resolved against the Marker viewBox dimensions.
func TestMarkerReferencePercentagesUseViewBoxCoordinates(t *testing.T) {
	render := func(refX, refY string) (image.Image,error) {
		src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">
			<defs><marker id="ref-percent" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				viewBox="0 0 16 16" refX="`+refX+`" refY="`+refY+`" orient="0">
				<rect width="16" height="16" fill="red"/></marker></defs>
			<path d="M8 8 H12" fill="none" stroke="none" marker-end="url(#ref-percent)"/>
		</svg>`)
		return Render(src,Options{Width:24,Height:20})
	}
	percent,err:=render("50%","50%")
	if err!=nil {t.Fatalf("Render(percent ref): %v",err)}
	absolute,err:=render("8","8")
	if err!=nil {t.Fatalf("Render(absolute ref): %v",err)}
	for y:=0;y<20;y++ {for x:=0;x<24;x++ {
		got:=color.NRGBAModel.Convert(percent.At(x,y)).(color.NRGBA)
		want:=color.NRGBAModel.Convert(absolute.At(x,y)).(color.NRGBA)
		if got!=want {t.Fatalf("percentage ref coordinates differ from equivalent viewBox coordinates at (%d,%d): got %#v want %#v",x,y,got,want)}
	}}
}


// L536 — percentage ref coordinates remain equivalent to absolute values
// when the viewBox has a non-zero origin and preserveAspectRatio is none.
func TestMarkerReferencePercentagesWithViewBoxOriginAndNone(t *testing.T) {
	render := func(refX, refY string) (image.Image,error) {
		src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="24">
			<defs><marker id="ref-origin" markerUnits="userSpaceOnUse" markerWidth="12" markerHeight="8"
				viewBox="10 20 16 16" preserveAspectRatio="none" refX="`+refX+`" refY="`+refY+`" orient="0">
				<rect x="10" y="20" width="16" height="16" fill="red"/></marker></defs>
			<path d="M8 8 H12" fill="none" stroke="none" marker-end="url(#ref-origin)"/>
		</svg>`)
		return Render(src,Options{Width:28,Height:24})
	}
	percent,err:=render("50%","50%")
	if err!=nil {t.Fatalf("Render(percent refs with viewBox origin): %v",err)}
	absolute,err:=render("18","28")
	if err!=nil {t.Fatalf("Render(absolute refs with viewBox origin): %v",err)}
	for y:=0;y<24;y++ {for x:=0;x<28;x++ {
		got:=color.NRGBAModel.Convert(percent.At(x,y)).(color.NRGBA)
		want:=color.NRGBAModel.Convert(absolute.At(x,y)).(color.NRGBA)
		if got!=want {t.Fatalf("percentage refs with non-zero viewBox origin differ at (%d,%d): got %#v want %#v",x,y,got,want)}
	}}
}


// L536 — percentage reference coordinates map consistently through meet and slice.
func TestMarkerReferencePercentagesWithMeetAndSlice(t *testing.T) {
	for _, mode := range []string{"meet", "slice"} {
		t.Run(mode, func(t *testing.T) {
			render := func(refX, refY string) (image.Image,error) {
				src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
					<defs><marker id="ref-align" markerUnits="userSpaceOnUse" markerWidth="12" markerHeight="8"
						viewBox="10 20 16 16" preserveAspectRatio="xMidYMid `+mode+`" refX="`+refX+`" refY="`+refY+`" orient="0">
						<rect x="10" y="20" width="16" height="16" fill="red"/></marker></defs>
					<path d="M8 8 H12" fill="none" stroke="none" marker-end="url(#ref-align)"/>
				</svg>`)
				return Render(src,Options{Width:32,Height:24})
			}
			percent,err:=render("50%","50%")
			if err!=nil {t.Fatalf("Render(percent refs): %v",err)}
			absolute,err:=render("18","28")
			if err!=nil {t.Fatalf("Render(absolute refs): %v",err)}
			for y:=0;y<24;y++ {for x:=0;x<32;x++ {
				got:=color.NRGBAModel.Convert(percent.At(x,y)).(color.NRGBA)
				want:=color.NRGBAModel.Convert(absolute.At(x,y)).(color.NRGBA)
				if got!=want {t.Fatalf("%s percentage refs differ from absolute viewBox coordinates at (%d,%d): got %#v want %#v",mode,x,y,got,want)}
			}}
		})
	}
}


// L536 — viewBox alignment keywords do not change percentage ref coordinate resolution.
func TestMarkerReferencePercentagesWithViewBoxAlignments(t *testing.T) {
	for _, alignment := range []string{"xMinYMin meet", "xMaxYMax meet", "xMinYMax slice", "xMaxYMin slice"} {
		t.Run(strings.ReplaceAll(alignment, " ", "_"), func(t *testing.T) {
			render := func(refX, refY string) (image.Image,error) {
				src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
					<defs><marker id="ref-keyword" markerUnits="userSpaceOnUse" markerWidth="12" markerHeight="8"
						viewBox="10 20 16 16" preserveAspectRatio="`+alignment+`" refX="`+refX+`" refY="`+refY+`" orient="0">
						<rect x="10" y="20" width="16" height="16" fill="red"/></marker></defs>
					<path d="M8 8 H12" fill="none" stroke="none" marker-end="url(#ref-keyword)"/>
				</svg>`)
				return Render(src,Options{Width:32,Height:24})
			}
			percent,err:=render("125%","-25%")
			if err!=nil {t.Fatalf("Render(out-of-range percentage refs): %v",err)}
			absolute,err:=render("30","16")
			if err!=nil {t.Fatalf("Render(out-of-range absolute refs): %v",err)}
			for y:=0;y<24;y++ {for x:=0;x<32;x++ {
				got:=color.NRGBAModel.Convert(percent.At(x,y)).(color.NRGBA)
				want:=color.NRGBAModel.Convert(absolute.At(x,y)).(color.NRGBA)
				if got!=want {t.Fatalf("%s percentage refs differ from equivalent absolute coordinates at (%d,%d): got %#v want %#v",alignment,x,y,got,want)}
			}}
		})
	}
}


// L536 — percentage reference coordinates remain stable across equivalent markerUnits scales.
func TestMarkerReferencePercentagesAcrossMarkerUnits(t *testing.T) {
	render := func(units, width, height string) (image.Image,error) {
		src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="20">
			<defs><marker id="units-ref" markerUnits="`+units+`" markerWidth="`+width+`" markerHeight="`+height+`"
				viewBox="0 0 8 8" refX="50%" refY="50%" orient="0">
				<rect width="8" height="8" fill="red"/></marker></defs>
			<path d="M8 8 H20" fill="none" stroke="none" stroke-width="2" marker-end="url(#units-ref)"/>
		</svg>`)
		return Render(src,Options{Width:28,Height:20})
	}
	strokeWidth,err:=render("strokeWidth","4","4")
	if err!=nil {t.Fatalf("Render(strokeWidth markerUnits): %v",err)}
	userSpace,err:=render("userSpaceOnUse","8","8")
	if err!=nil {t.Fatalf("Render(userSpaceOnUse markerUnits): %v",err)}
	for y:=0;y<20;y++ {for x:=0;x<28;x++ {
		got:=color.NRGBAModel.Convert(strokeWidth.At(x,y)).(color.NRGBA)
		want:=color.NRGBAModel.Convert(userSpace.At(x,y)).(color.NRGBA)
		if got!=want {t.Fatalf("equivalent markerUnits percentage references differ at (%d,%d): got %#v want %#v",x,y,got,want)}
	}}
}


// L536 — non-scaling-stroke keeps the marker viewport and reference point fixed in device space.
func TestMarkerNonScalingStrokeReferenceAndViewportUnderNonUniformScale(t *testing.T) {
	render := func(transform, pathData string) (image.Image,error) {
		src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30">
			<defs><marker id="fixed-marker" markerWidth="6" markerHeight="6"
				viewBox="0 0 6 6" refX="0" refY="3" orient="0">
				<rect width="6" height="6" fill="red"/></marker></defs>
			<path transform="`+transform+`" d="`+pathData+`" fill="none"
				stroke="none" stroke-width="1" vector-effect="non-scaling-stroke"
				marker-end="url(#fixed-marker)"/>
		</svg>`)
		return Render(src,Options{Width:40,Height:30})
	}
	plain,err:=render("translate(4 4)","M4 12 H8")
	if err!=nil {t.Fatalf("Render(reference marker): %v",err)}
	scaled,err:=render("translate(4 4) scale(2 3)","M2 4 H4")
	if err!=nil {t.Fatalf("Render(non-uniformly transformed marker): %v",err)}
	for y:=0;y<30;y++ {for x:=0;x<40;x++ {
		got:=color.NRGBAModel.Convert(scaled.At(x,y)).(color.NRGBA)
		want:=color.NRGBAModel.Convert(plain.At(x,y)).(color.NRGBA)
		if got!=want {t.Fatalf("non-scaling marker differs under non-uniform host scale at (%d,%d): got %#v want %#v",x,y,got,want)}
	}}
}


// L537 — SVG 2 auto-start-reverse only reverses marker-start orientation.
func TestMarkerAutoStartReverseOrientation(t *testing.T) {
	points := []pathPoint{{x: 2, y: 3}, {x: 8, y: 3}, {x: 8, y: 9}}
	incoming := []pathPoint{{}, {x: 6, y: 0}, {x: 0, y: 6}}
	outgoing := []pathPoint{{x: 6, y: 0}, {x: 0, y: 6}, {}}
	for _, tc := range []struct {
		name string
		position int
		closed bool
	}{
		{name: "start", position: 0},
		{name: "mid", position: 1},
		{name: "end", position: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			auto := markerOrientation("auto", points, incoming, outgoing, tc.position, tc.closed, tc.position)
			reverse := markerOrientation("auto-start-reverse", points, incoming, outgoing, tc.position, tc.closed, tc.position)
			want := auto
			if tc.position == 0 { want += 180 }
			if math.Abs(reverse-want) > 1e-9 {
				t.Fatalf("auto-start-reverse at %s = %v degrees, want %v (auto=%v)", tc.name, reverse, want, auto)
			}
		})
	}
}


// L538 — auto-start-reverse orientation is checked through actual marker painting.
func TestMarkerAutoStartReverseRenderedGeometry(t *testing.T) {
	render := func(attribute, orient string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="28">
			<defs><marker id="arrow" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
				refX="0" refY="2" orient="` + orient + `">
				<path d="M0 0 L5 2 L0 4 Z" fill="red"/>
			</marker></defs>
			<path d="M10 10 L20 10 L20 20" fill="none" stroke="none" ` + attribute + `="url(#arrow)"/>
		</svg>`)
		return Render(src, Options{Width: 32, Height: 28})
	}
	for _, tc := range []struct {
		position string
		baseline string
	}{
		{position: "marker-start", baseline: "180"},
		{position: "marker-mid", baseline: "auto"},
		{position: "marker-end", baseline: "auto"},
	} {
		t.Run(tc.position, func(t *testing.T) {
			got, err := render(tc.position, "auto-start-reverse")
			if err != nil { t.Fatalf("Render(auto-start-reverse): %v", err) }
			want, err := render(tc.position, tc.baseline)
			if err != nil { t.Fatalf("Render(%s): %v", tc.baseline, err) }
			for y := 0; y < 28; y++ {
				for x := 0; x < 32; x++ {
					a := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
					b := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
					if a != b { t.Fatalf("auto-start-reverse %s differs from equivalent orientation at (%d,%d): got %#v want %#v", tc.position, x, y, a, b) }
				}
			}
		})
	}
}


// L539 — auto-start-reverse remains correct for diagonal, closed, and degenerate paths.
func TestMarkerAutoStartReverseComplexPathGeometry(t *testing.T) {
	render := func(path, orient string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="28">
			<defs><marker id="arrow" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
				refX="0" refY="2" orient="` + orient + `">
				<path d="M0 0 L5 2 L0 4 Z" fill="red"/>
			</marker></defs>
			<path d="` + path + `" fill="none" stroke="none" marker-start="url(#arrow)"/>
		</svg>`)
		return Render(src, Options{Width: 32, Height: 28})
	}
	assertEquivalent := func(t *testing.T, path, gotOrient, wantOrient string) {
		t.Helper()
		got, err := render(path, gotOrient)
		if err != nil { t.Fatalf("Render(%s): %v", gotOrient, err) }
		want, err := render(path, wantOrient)
		if err != nil { t.Fatalf("Render(%s): %v", wantOrient, err) }
		for y := 0; y < 28; y++ {
			for x := 0; x < 32; x++ {
				a := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
				b := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
				if a != b { t.Fatalf("orient=%s differs from %s at (%d,%d): got %#v want %#v", gotOrient, wantOrient, x, y, a, b) }
			}
		}
	}
	t.Run("diagonal open start", func(t *testing.T) {
		assertEquivalent(t, "M8 8 L16 16", "auto-start-reverse", "225deg")
	})
	t.Run("closed seam bisector", func(t *testing.T) {
		// Incoming tangent is -X and outgoing tangent is 45 degrees:
		// their normalized bisector is 112.5 degrees; start reversal adds 180.
		assertEquivalent(t, "M8 8 L16 16 L20 8 Z", "auto-start-reverse", "292.5deg")
	})
	t.Run("leading zero-length segment", func(t *testing.T) {
		got, err := render("M8 8 L8 8 L16 16", "auto-start-reverse")
		if err != nil { t.Fatalf("Render(path with zero-length segment): %v", err) }
		want, err := render("M8 8 L16 16", "auto-start-reverse")
		if err != nil { t.Fatalf("Render(simplified path): %v", err) }
		for y := 0; y < 28; y++ {
			for x := 0; x < 32; x++ {
				a := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
				b := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
				if a != b { t.Fatalf("leading zero-length segment changed marker orientation at (%d,%d): got %#v want %#v", x, y, a, b) }
			}
		}
	})
}


// L540 — auto-start-reverse follows analytic Bezier endpoint tangents.
func TestMarkerAutoStartReverseBezierEndpointTangents(t *testing.T) {
	render := func(pathData, orient string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="32">
			<defs><marker id="arrow" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				refX="0" refY="3" orient="` + orient + `">
				<path d="M0 0 L7 3 L0 6 Z" fill="red"/>
			</marker></defs>
			<path d="` + pathData + `" fill="none" stroke="none" marker-start="url(#arrow)"/>
		</svg>`)
		return Render(src, Options{Width: 36, Height: 32})
	}
	tests := []struct { name, path, explicit string }{
		{name: "cubic initial derivative", path: "M8 8 C8 18 18 18 28 8", explicit: "270deg"},
		{name: "quadratic initial derivative", path: "M8 8 Q8 18 28 8", explicit: "270deg"},
		{name: "cubic repeated initial control point", path: "M8 8 C8 8 18 18 28 8", explicit: "225deg"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := render(tc.path, "auto-start-reverse")
			if err != nil { t.Fatalf("Render(auto-start-reverse): %v", err) }
			want, err := render(tc.path, tc.explicit)
			if err != nil { t.Fatalf("Render(%s): %v", tc.explicit, err) }
			for y := 0; y < 32; y++ {
				for x := 0; x < 36; x++ {
					a := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
					b := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
					if a != b { t.Fatalf("Bezier auto-start-reverse differs from %s at (%d,%d): got %#v want %#v", tc.explicit, x, y, a, b) }
				}
			}
		})
	}
}


// L541 — rendered auto-start-reverse uses analytic elliptical-arc tangents.
func TestMarkerAutoStartReverseArcEndpointTangents(t *testing.T) {
	tests := []struct {
		name, path string
	}{
		{name: "small clockwise arc", path: "M8 16 A8 8 0 0 1 24 16"},
		{name: "small counterclockwise arc", path: "M8 16 A8 8 0 0 0 24 16"},
		{name: "rotated elliptical arc", path: "M8 16 A12 6 35 0 1 24 16"},
		{name: "large elliptical arc", path: "M8 16 A12 6 35 1 1 24 16"},
	}
	render := func(pathData, orient string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="32">
			<defs><marker id="arrow" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				refX="0" refY="3" orient="` + orient + `">
				<path d="M0 0 L7 3 L0 6 Z" fill="red"/>
			</marker></defs>
			<path d="` + pathData + `" fill="none" stroke="none" marker-start="url(#arrow)"/>
		</svg>`)
		return Render(src, Options{Width: 40, Height: 32})
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			paths, err := parsePath(tc.path)
			if err != nil { t.Fatalf("parsePath(%q): %v", tc.path, err) }
			if len(paths) != 1 || len(paths[0].vertices) < 2 { t.Fatalf("unexpected parsed arc path: %#v", paths) }
			angle := markerOrientation("auto", paths[0].vertices, paths[0].incoming, paths[0].outgoing, 0, false, 0) + 180
			explicit := fmt.Sprintf("%.12gdeg", angle)
			got, err := render(tc.path, "auto-start-reverse")
			if err != nil { t.Fatalf("Render(auto-start-reverse): %v", err) }
			want, err := render(tc.path, explicit)
			if err != nil { t.Fatalf("Render(%s): %v", explicit, err) }
			for y := 0; y < 32; y++ {
				for x := 0; x < 40; x++ {
					a := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
					b := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
					if a != b { t.Fatalf("arc auto-start-reverse differs from %s at (%d,%d): got %#v want %#v", explicit, x, y, a, b) }
				}
			}
		})
	}
}


// L542 — auto-start-reverse reverses only marker-start on arc paths.
func TestMarkerAutoStartReverseArcPositionSemantics(t *testing.T) {
	render := func(pathData, attribute, orient string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="32">
			<defs><marker id="arrow" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8"
				refX="0" refY="3" orient="` + orient + `">
				<path d="M0 0 L7 3 L0 6 Z" fill="red"/>
			</marker></defs>
			<path d="` + pathData + `" fill="none" stroke="none" ` + attribute + `="url(#arrow)"/>
		</svg>`)
		return Render(src, Options{Width: 40, Height: 32})
	}
	compare := func(t *testing.T, pathData, attribute, first, second string) {
		t.Helper()
		got, err := render(pathData, attribute, first)
		if err != nil { t.Fatalf("Render(%s, %s): %v", attribute, first, err) }
		want, err := render(pathData, attribute, second)
		if err != nil { t.Fatalf("Render(%s, %s): %v", attribute, second, err) }
		for y := 0; y < 32; y++ {
			for x := 0; x < 40; x++ {
				a := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
				b := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
				if a != b { t.Fatalf("%s orientation %s differs from %s at (%d,%d): got %#v want %#v", attribute, first, second, x, y, a, b) }
			}
		}
	}
	arc := "M8 16 A8 8 0 0 1 24 16"
	t.Run("start reverses analytic arc tangent", func(t *testing.T) {
		paths, err := parsePath(arc)
		if err != nil { t.Fatalf("parsePath(): %v", err) }
		angle := markerOrientation("auto", paths[0].vertices, paths[0].incoming, paths[0].outgoing, 0, false, 0) + 180
		compare(t, arc, "marker-start", "auto-start-reverse", fmt.Sprintf("%.12gdeg", angle))
	})
	t.Run("end is not reversed", func(t *testing.T) {
		compare(t, arc, "marker-end", "auto-start-reverse", "auto")
	})
	t.Run("mid is not reversed at an arc join", func(t *testing.T) {
		path := "M8 16 A8 8 0 0 1 16 24 A8 8 0 0 1 24 16"
		compare(t, path, "marker-mid", "auto-start-reverse", "auto")
	})
}


// L543 — path transforms preserve auto-start-reverse marker orientation semantics.
func TestMarkerAutoStartReverseTransformedPathGeometry(t *testing.T) {
	const pathData = "M8 8 L20 16"
	const explicit = "213.69006752597977deg" // Full-precision atan2(8,12) + 180 degrees.
	render := func(transform, orient string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64">
			<defs><marker id="arrow" markerUnits="userSpaceOnUse" markerWidth="9" markerHeight="9"
				refX="0" refY="3" orient="` + orient + `">
				<path d="M0 0 L8 3 L0 6 Z" fill="red"/>
			</marker></defs>
			<g transform="` + transform + `">
				<path d="` + pathData + `" fill="none" stroke="none" marker-start="url(#arrow)"/>
			</g>
		</svg>`)
		return Render(src, Options{Width: 64, Height: 64})
	}
	transforms := []struct { name, value string }{
		{name: "rotation", value: "rotate(35 16 16)"},
		{name: "uniform scale", value: "scale(1.5)"},
		{name: "non-uniform scale", value: "translate(4 4) scale(1.5 0.75)"},
		{name: "skew x", value: "translate(8 4) skewX(20)"},
		{name: "skew y", value: "translate(8 4) skewY(-15)"},
		{name: "nested transform", value: "translate(12 8) rotate(25) scale(1.2 0.8)"},
	}
	for _, tc := range transforms {
		t.Run(tc.name, func(t *testing.T) {
			got, err := render(tc.value, "auto-start-reverse")
			if err != nil { t.Fatalf("Render(auto-start-reverse): %v", err) }
			want, err := render(tc.value, explicit)
			if err != nil { t.Fatalf("Render(%s): %v", explicit, err) }
			for y := 0; y < 64; y++ {
				for x := 0; x < 64; x++ {
					a := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
					b := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
					if a != b { t.Fatalf("transformed auto-start-reverse differs from %s at (%d,%d): got %#v want %#v", explicit, x, y, a, b) }
				}
			}
		})
	}
}


// L544 — non-scaling-stroke derives automatic marker orientation from the
// transformed tangent, while keeping marker artwork in device-space geometry.
func TestMarkerNonScalingStrokeAutoStartReverseUsesTransformedTangent(t *testing.T) {
	const pathData = "M4 4 L16 12"
	const explicitDeviceAngle = "198.43494882292202deg" // Full float64 precision of atan2(8, 24) + 180 degrees.
	render := func(orient string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48">
			<defs><marker id="fixed-arrow" markerWidth="10" markerHeight="8" refX="0" refY="4"
				orient="` + orient + `">
				<path d="M0 0 L9 4 L0 8 Z" fill="red"/>
			</marker></defs>
			<path transform="translate(8 8) scale(2 1)" d="` + pathData + `"
				fill="none" stroke="none" stroke-width="2"
				vector-effect="non-scaling-stroke" marker-start="url(#fixed-arrow)"/>
		</svg>`)
		return Render(src, Options{Width: 64, Height: 48})
	}
	got, err := render("auto-start-reverse")
	if err != nil { t.Fatalf("Render(auto-start-reverse): %v", err) }
	want, err := render(explicitDeviceAngle)
	if err != nil { t.Fatalf("Render(%s): %v", explicitDeviceAngle, err) }
	for y := 0; y < 48; y++ {
		for x := 0; x < 64; x++ {
			a := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
			b := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
			if a != b { t.Fatalf("non-scaling-stroke auto-start-reverse differs from transformed device-space tangent at (%d,%d): got %#v want %#v", x, y, a, b) }
		}
	}
}


// L545 — non-scaling-stroke marker directions follow skewed device-space
// tangents, and auto-start-reverse remains position-specific.
func TestMarkerNonScalingStrokeAutoStartReverseAcrossSkewsAndPositions(t *testing.T) {
	const pathData = "M8 8 L20 16 L28 22"
	type transformCase struct {
		name string
		value string
		dx, dy float64
	}
	tanX := math.Tan(20 * math.Pi / 180)
	tanY := math.Tan(-15 * math.Pi / 180)
	cases := []transformCase{
		{name: "skewX", value: "translate(8 8) skewX(20)", dx: 12 + tanX*8, dy: 8},
		{name: "skewY", value: "translate(8 8) skewY(-15)", dx: 12, dy: 8 + tanY*12},
	}
	render := func(transform, position, orient string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48">
			<defs><marker id="fixed-arrow" markerWidth="10" markerHeight="8" refX="0" refY="4"
				orient="` + orient + `">
				<path d="M0 0 L9 4 L0 8 Z" fill="red"/>
			</marker></defs>
			<path transform="` + transform + `" d="` + pathData + `"
				fill="none" stroke="none" stroke-width="2"
				vector-effect="non-scaling-stroke" marker-` + position + `="url(#fixed-arrow)"/>
		</svg>`)
		return Render(src, Options{Width: 64, Height: 48})
	}
	for _, tc := range cases {
		for _, position := range []string{"start", "mid", "end"} {
			t.Run(tc.name+"/"+position, func(t *testing.T) {
				wantOrient := "auto"
				if position == "start" {
					angle := math.Atan2(tc.dy, tc.dx)*180/math.Pi + 180
					wantOrient = fmt.Sprintf("%.12gdeg", angle)
				}
				got, err := render(tc.value, position, "auto-start-reverse")
				if err != nil { t.Fatalf("Render(auto-start-reverse): %v", err) }
				want, err := render(tc.value, position, wantOrient)
				if err != nil { t.Fatalf("Render(%s): %v", wantOrient, err) }
				for y := 0; y < 48; y++ {
					for x := 0; x < 64; x++ {
						a := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
						b := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
						if a != b { t.Fatalf("%s %s marker differs from expected %s orientation at (%d,%d): got %#v want %#v", tc.name, position, wantOrient, x, y, a, b) }
					}
				}
			})
		}
	}
}


// L546 — closed-subpath marker positions under non-scaling-stroke use the
// transformed seam tangent, and auto-start-reverse only reverses marker-start.
func TestMarkerNonScalingStrokeAutoStartReverseClosedPathSeam(t *testing.T) {
	const transform = "matrix(1 0.25 0.4 1 8 8)"
	const pathData = "M8 8 L20 16 L20 24 Z"
	// The closing segment vector (-12, -16) maps to (-18.4, -19),
	// while the first segment (12, 8) maps to (15.2, 11). At the
	// closed seam, auto orientation bisects the normalized directions.
	inX, inY := -18.4/math.Hypot(18.4, 19), -19/math.Hypot(18.4, 19)
	outX, outY := 15.2/math.Hypot(15.2, 11), 11/math.Hypot(15.2, 11)
	startAngle := math.Atan2(inY+outY, inX+outX)*180/math.Pi + 180
	render := func(position, orient string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48">
			<defs><marker id="seam-arrow" markerWidth="10" markerHeight="8" refX="0" refY="4"
				orient="` + orient + `">
				<path d="M0 0 L9 4 L0 8 Z" fill="red"/>
			</marker></defs>
			<path transform="` + transform + `" d="` + pathData + `"
				fill="none" stroke="none" stroke-width="2"
				vector-effect="non-scaling-stroke" marker-` + position + `="url(#seam-arrow)"/>
		</svg>`)
		return Render(src, Options{Width: 64, Height: 48})
	}
	for _, tc := range []struct { position, expected string }{
		{position: "start", expected: fmt.Sprintf("%.12gdeg", startAngle)},
		{position: "mid", expected: "auto"},
		{position: "end", expected: "auto"},
	} {
		t.Run(tc.position, func(t *testing.T) {
			got, err := render(tc.position, "auto-start-reverse")
			if err != nil { t.Fatalf("Render(auto-start-reverse): %v", err) }
			want, err := render(tc.position, tc.expected)
			if err != nil { t.Fatalf("Render(%s): %v", tc.expected, err) }
			for y := 0; y < 48; y++ {
				for x := 0; x < 64; x++ {
					a := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
					b := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
					if a != b { t.Fatalf("closed path %s marker differs from expected %s orientation at (%d,%d): got %#v want %#v", tc.position, tc.expected, x, y, a, b) }
				}
			}
		})
	}
}


// L547 — zero-length segments at a closed non-scaling path seam must not
// perturb the start marker's inherited device-space tangent.
func TestMarkerNonScalingStrokeClosedSeamSkipsZeroLengthSegments(t *testing.T) {
	const transform = "translate(8 8) rotate(17) skewX(12) scale(1.4 0.8)"
	render := func(pathData string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48">
			<defs><marker id="seam-arrow" markerWidth="10" markerHeight="8" refX="0" refY="4"
				orient="auto-start-reverse">
				<path d="M0 0 L9 4 L0 8 Z" fill="red"/>
			</marker></defs>
			<path transform="` + transform + `" d="` + pathData + `"
				fill="none" stroke="none" stroke-width="2"
				vector-effect="non-scaling-stroke" marker-start="url(#seam-arrow)"/>
		</svg>`)
		return Render(src, Options{Width: 64, Height: 48})
	}
	base, err := render("M8 8 L20 16 L20 24 Z")
	if err != nil { t.Fatalf("Render(base closed path): %v", err) }
	variants := []struct { name, path string }{
		{name: "leading zero-length segment", path: "M8 8 L8 8 L20 16 L20 24 Z"},
		{name: "trailing zero-length segment", path: "M8 8 L20 16 L20 24 L20 24 Z"},
		{name: "explicit repeated seam vertex", path: "M8 8 L20 16 L20 24 L8 8 Z"},
		{name: "leading and trailing zero-length segments", path: "M8 8 L8 8 L20 16 L20 24 L20 24 Z"},
	}
	for _, tc := range variants {
		t.Run(tc.name, func(t *testing.T) {
			got, err := render(tc.path)
			if err != nil { t.Fatalf("Render(%q): %v", tc.path, err) }
			for y := 0; y < 48; y++ {
				for x := 0; x < 64; x++ {
					a := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
					b := color.NRGBAModel.Convert(base.At(x, y)).(color.NRGBA)
					if a != b { t.Fatalf("%s changed closed-seam start marker at (%d,%d): got %#v want %#v", tc.name, x, y, a, b) }
				}
			}
		})
	}
}


// L548 — zero-length closed marker seam segments with strokeWidth marker units.
func TestMarkerStrokeWidthClosedSeamSkipsZeroLengthSegments(t *testing.T) {
	const transform = "translate(3 2) skewX(17) scale(1.1 .9)"
	render := func(pathData string) (image.Image, error) {
		src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"64\" height=\"48\">" +
			"<defs><marker id=\"seam-arrow\" markerUnits=\"strokeWidth\" markerWidth=\"10\" markerHeight=\"8\" " +
			"refX=\"0\" refY=\"4\" orient=\"auto-start-reverse\">" +
			"<path d=\"M0 0 L9 4 L0 8 Z\" fill=\"red\"/></marker></defs>" +
			"<path transform=\"" + transform + "\" d=\"" + pathData + "\" " +
			"fill=\"none\" stroke=\"none\" stroke-width=\"2\" marker-start=\"url(#seam-arrow)\"/>" +
			"</svg>")
		return Render(src, Options{Width: 64, Height: 48})
	}
	base, err := render("M8 8 L20 16 L20 24 Z")
	if err != nil {
		t.Fatalf("Render(base closed path): %v", err)
	}
	variants := []struct{ name, path string }{
		{name: "leading zero-length segment", path: "M8 8 L8 8 L20 16 L20 24 Z"},
		{name: "trailing zero-length segment", path: "M8 8 L20 16 L20 24 L20 24 Z"},
		{name: "explicit repeated seam vertex", path: "M8 8 L20 16 L20 24 L8 8 Z"},
		{name: "leading and trailing zero-length segments", path: "M8 8 L8 8 L20 16 L20 24 L20 24 Z"},
	}
	for _, tc := range variants {
		t.Run(tc.name, func(t *testing.T) {
			got, err := render(tc.path)
			if err != nil {
				t.Fatalf("Render(%q): %v", tc.path, err)
			}
			for y := 0; y < 48; y++ {
				for x := 0; x < 64; x++ {
					a := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
					b := color.NRGBAModel.Convert(base.At(x, y)).(color.NRGBA)
					if a != b {
						t.Fatalf("%s changed strokeWidth closed-seam start marker at (%d,%d): got %#v want %#v", tc.name, x, y, a, b)
					}
				}
			}
		})
	}
}


// L550 — Marker overflow resolves through the CSS cascade and CSS-wide keywords.
func TestMarkerOverflowUsesCSSCascadeAndWideKeywords(t *testing.T) {
	tests := []struct {
		name, stylesheet, parentOverflow, markerOverflow, markerStyle string
		wantOutsideAlpha uint8
	}{
		{name: "stylesheet overrides presentation attribute", stylesheet: "marker { overflow: visible; }", markerOverflow: "hidden", wantOutsideAlpha: 128},
		{name: "inline normal overrides stylesheet normal", stylesheet: "marker { overflow: hidden; }", markerStyle: "overflow: visible", wantOutsideAlpha: 128},
		{name: "stylesheet important overrides inline normal", stylesheet: "marker { overflow: hidden !important; }", markerStyle: "overflow: visible", wantOutsideAlpha: 0},
		{name: "inline important overrides stylesheet important", stylesheet: "marker { overflow: hidden !important; }", markerStyle: "overflow: visible !important", wantOutsideAlpha: 128},
		{name: "inherit uses marker parent computed value", parentOverflow: "visible", markerOverflow: "inherit", wantOutsideAlpha: 128},
		{name: "inherit resolves stylesheet-computed visible parent value", stylesheet: "defs { overflow: visible; }", markerOverflow: "inherit", wantOutsideAlpha: 128},
		{name: "inherit resolves stylesheet-computed hidden parent value", stylesheet: "defs { overflow: hidden; }", markerOverflow: "inherit", wantOutsideAlpha: 0},
		{name: "inherit resolves parent initial keyword to auto", parentOverflow: "initial", markerOverflow: "inherit", wantOutsideAlpha: 128},
		{name: "inherit resolves parent unset keyword to auto", parentOverflow: "unset", markerOverflow: "inherit", wantOutsideAlpha: 128},
		{name: "initial restores CSS initial auto", markerOverflow: "initial", wantOutsideAlpha: 128},
		{name: "unset restores non-inherited initial auto", markerOverflow: "unset", wantOutsideAlpha: 128},
		{name: "revert exposes marker UA hidden rule", markerOverflow: "revert", wantOutsideAlpha: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			styleElement := ""
			if tt.stylesheet != "" {
				styleElement = "<style>" + tt.stylesheet + "</style>"
			}
			parentAttribute := ""
			if tt.parentOverflow != "" {
				parentAttribute = " overflow=\"" + tt.parentOverflow + "\""
			}
			markerAttribute := ""
			if tt.markerOverflow != "" {
				markerAttribute = " overflow=\"" + tt.markerOverflow + "\""
			}
			markerStyle := ""
			if tt.markerStyle != "" {
				markerStyle = " style=\"" + tt.markerStyle + "\""
			}
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">` +
				styleElement +
				`<defs` + parentAttribute + `>
					<marker id="box" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
						refX="0" refY="0" orient="0" opacity="0.5"` + markerAttribute + markerStyle + `>
						<rect x="0" y="0" width="8" height="2" fill="red"/>
					</marker>
				</defs>
				<path d="M3 3 L3 3" fill="none" stroke="none" marker-end="url(#box)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 12, 6
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			outside := color.NRGBAModel.Convert(img.At(7, 3)).(color.NRGBA)
			if outside.A != tt.wantOutsideAlpha {
				t.Fatalf("outside marker viewport pixel = %#v, want alpha %d", outside, tt.wantOutsideAlpha)
			}
		})
	}
}


// L551 — Invalid overflow presentation attributes use the SVG initial value;
// invalid CSS declarations are ignored instead of replacing lower priorities.
func TestMarkerOverflowInvalidValues(t *testing.T) {
	tests := []struct {
		name, stylesheet, markerOverflow, markerStyle string
		wantOutsideAlpha uint8
	}{
		{name: "invalid presentation attribute uses initial auto", markerOverflow: "sideways", wantOutsideAlpha: 128},
		{name: "SVG overflow clip keyword is not in the SVG value set", markerOverflow: "clip", wantOutsideAlpha: 128},
		{name: "invalid stylesheet declaration is ignored", stylesheet: "marker { overflow: sideways; }", markerOverflow: "visible", wantOutsideAlpha: 128},
		{name: "higher-specificity overflow clip is filtered before cascade", stylesheet: "marker { overflow: visible; } #box { overflow: clip; }", wantOutsideAlpha: 128},
		{name: "invalid inline declaration leaves stylesheet value", stylesheet: "marker { overflow: hidden; }", markerStyle: "overflow: sideways", wantOutsideAlpha: 0},
		{name: "invalid inline declaration leaves presentation value", markerOverflow: "visible", markerStyle: "overflow: sideways", wantOutsideAlpha: 128},
		{name: "invalid higher-specificity stylesheet declaration is filtered before cascade", stylesheet: "marker { overflow: visible; } #box { overflow: sideways; }", wantOutsideAlpha: 128},
		{name: "invalid later stylesheet declaration does not mask valid rule", stylesheet: "marker { overflow: visible; } marker { overflow: sideways; }", wantOutsideAlpha: 128},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			styleElement := ""
			if tt.stylesheet != "" { styleElement = "<style>" + tt.stylesheet + "</style>" }
			attribute := ""
			if tt.markerOverflow != "" { attribute = " overflow=\"" + tt.markerOverflow + "\"" }
			inline := ""
			if tt.markerStyle != "" { inline = " style=\"" + tt.markerStyle + "\"" }
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">` +
				styleElement + `<defs><marker id="box" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				refX="0" refY="0" orient="0" opacity="0.5"` + attribute + inline + `>
				<rect x="0" y="0" width="8" height="2" fill="red"/></marker></defs>
				<path d="M3 3 L3 3" fill="none" stroke="none" marker-end="url(#box)"/></svg>`)
			opts := DefaultOptions(); opts.Width, opts.Height = 12, 6
			img, err := Render(src, opts)
			if err != nil { t.Fatalf("Render() error = %v", err) }
			outside := color.NRGBAModel.Convert(img.At(7, 3)).(color.NRGBA)
			if outside.A != tt.wantOutsideAlpha { t.Fatalf("outside alpha = %d, want %d", outside.A, tt.wantOutsideAlpha) }
		})
	}
}


// L553 — Named cascade layers affect marker overflow according to CSS layer order.
func TestMarkerOverflowCascadeLayers(t *testing.T) {
	tests := []struct {
		name, stylesheet string
		wantOutsideAlpha uint8
	}{
		{name: "later normal layer wins", stylesheet: "@layer base, theme; @layer base { marker { overflow: hidden; } } @layer theme { marker { overflow: visible; } }", wantOutsideAlpha: 128},
		{name: "unlayered normal rule wins over layered rule", stylesheet: "@layer theme { marker { overflow: hidden; } } marker { overflow: visible; }", wantOutsideAlpha: 128},
		{name: "earlier important layer wins", stylesheet: "@layer base, theme; @layer base { marker { overflow: hidden !important; } } @layer theme { marker { overflow: visible !important; } }", wantOutsideAlpha: 0},
		{name: "layer statement establishes order before blocks", stylesheet: "@layer base, theme; @layer theme { marker { overflow: visible; } } @layer base { marker { overflow: hidden; } }", wantOutsideAlpha: 128},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6"><style>` + tt.stylesheet + `</style>
			<defs><marker id="box" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2" refX="0" refY="0" orient="0" opacity="0.5">
			<rect x="0" y="0" width="8" height="2" fill="red"/></marker></defs>
			<path d="M3 3 L3 3" fill="none" stroke="none" marker-end="url(#box)"/></svg>`)
			opts := DefaultOptions(); opts.Width, opts.Height = 12, 6
			img, err := Render(src, opts)
			if err != nil { t.Fatalf("Render() error = %v", err) }
			outside := color.NRGBAModel.Convert(img.At(7, 3)).(color.NRGBA)
			if outside.A != tt.wantOutsideAlpha { t.Fatalf("outside alpha = %d, want %d", outside.A, tt.wantOutsideAlpha) }
		})
	}
}


// L554 — revert-layer rolls marker overflow back to the preceding cascade layer.
func TestMarkerOverflowRevertLayer(t *testing.T) {
	tests := []struct { name, stylesheet string; markerStyle string; wantOutsideAlpha uint8 }{
		{name: "normal declaration reverts to preceding layer", stylesheet: "@layer base, theme; @layer base { marker { overflow: hidden; } } @layer theme { marker { overflow: visible; } marker { overflow: revert-layer; } }", wantOutsideAlpha: 0},
		{name: "important declaration reverts to preceding important layer", stylesheet: "@layer base, theme; @layer base { marker { overflow: hidden !important; } } @layer theme { marker { overflow: visible !important; } marker { overflow: revert-layer !important; } }", wantOutsideAlpha: 0},
		{name: "no lower author layer falls back to marker UA rule", stylesheet: "@layer theme { marker { overflow: visible; } marker { overflow: revert-layer; } }", wantOutsideAlpha: 0},
		{name: "inline revert-layer exposes author stylesheet", stylesheet: "marker { overflow: hidden; }", markerStyle: "overflow: revert-layer", wantOutsideAlpha: 0},
	}
	for _, tt := range tests { t.Run(tt.name, func(t *testing.T) {
		inline := ""; if tt.markerStyle != "" { inline = " style=\"" + tt.markerStyle + "\"" }
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6"><style>` + tt.stylesheet + `</style>
		<defs><marker id="box" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2" refX="0" refY="0" orient="0" opacity="0.5"` + inline + `>
		<rect x="0" y="0" width="8" height="2" fill="red"/></marker></defs>
		<path d="M3 3 L3 3" fill="none" stroke="none" marker-end="url(#box)"/></svg>`)
		opts := DefaultOptions(); opts.Width, opts.Height = 12, 6
		img, err := Render(src, opts); if err != nil { t.Fatalf("Render() error = %v", err) }
		outside := color.NRGBAModel.Convert(img.At(7, 3)).(color.NRGBA)
		if outside.A != tt.wantOutsideAlpha { t.Fatalf("outside alpha = %d, want %d", outside.A, tt.wantOutsideAlpha) }
	}) }
}


// L555 — layer identity and order remain stable across style elements.
func TestMarkerOverflowCascadeLayerAcrossStyleElements(t *testing.T) {
	tests := []struct { name, styles string; wantOutsideAlpha uint8 }{
		{name: "layer order statement in earlier style element", styles: `<style>@layer base, theme;</style><style>@layer base { marker { overflow: hidden; } }</style><style>@layer theme { marker { overflow: visible; } }</style>`, wantOutsideAlpha: 128},
		{name: "reopened named layer keeps its identity", styles: `<style>@layer theme { marker { overflow: hidden; } }</style><style>@layer theme { marker { overflow: visible; } }</style>`, wantOutsideAlpha: 128},
		{name: "anonymous layers have distinct identities", styles: `<style>@layer { marker { overflow: hidden; } }</style><style>@layer { marker { overflow: visible; } }</style>`, wantOutsideAlpha: 128},
	}
	for _, tt := range tests { t.Run(tt.name, func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">` + tt.styles + `
		<defs><marker id="box" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2" refX="0" refY="0" orient="0" opacity="0.5">
		<rect x="0" y="0" width="8" height="2" fill="red"/></marker></defs>
		<path d="M3 3 L3 3" fill="none" stroke="none" marker-end="url(#box)"/></svg>`)
		opts := DefaultOptions(); opts.Width, opts.Height = 12, 6
		img, err := Render(src, opts); if err != nil { t.Fatalf("Render() error = %v", err) }
		outside := color.NRGBAModel.Convert(img.At(7, 3)).(color.NRGBA)
		if outside.A != tt.wantOutsideAlpha { t.Fatalf("outside alpha = %d, want %d", outside.A, tt.wantOutsideAlpha) }
	}) }
}


// L556 — nested cascade layers are grouped under their parent in layer order.
func TestMarkerOverflowNestedCascadeLayerOrder(t *testing.T) {
	tests := []struct { name, stylesheet string; wantOutsideAlpha uint8 }{
		{name: "later top-level layer follows earlier parent's late nested layer", stylesheet: "@layer framework, utilities; @layer utilities { marker { overflow: hidden; } } @layer framework.theme { marker { overflow: visible; } }", wantOutsideAlpha: 0},
		{name: "parent normal declaration follows nested sublayer", stylesheet: "@layer framework { marker { overflow: visible; } @layer theme { marker { overflow: hidden; } } }", wantOutsideAlpha: 128},
		{name: "nested important declaration precedes parent important declaration", stylesheet: "@layer framework { marker { overflow: hidden !important; } @layer theme { marker { overflow: visible !important; } } }", wantOutsideAlpha: 128},
	}
	for _, tt := range tests { t.Run(tt.name, func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6"><style>` + tt.stylesheet + `</style>
		<defs><marker id="box" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2" refX="0" refY="0" orient="0" opacity="0.5">
		<rect x="0" y="0" width="8" height="2" fill="red"/></marker></defs>
		<path d="M3 3 L3 3" fill="none" stroke="none" marker-end="url(#box)"/></svg>`)
		opts := DefaultOptions(); opts.Width, opts.Height = 12, 6
		img, err := Render(src, opts); if err != nil { t.Fatalf("Render() error = %v", err) }
		outside := color.NRGBAModel.Convert(img.At(7, 3)).(color.NRGBA)
		if outside.A != tt.wantOutsideAlpha { t.Fatalf("outside alpha = %d, want %d", outside.A, tt.wantOutsideAlpha) }
	}) }
}


// L557 — nested layer identity, anonymous parents, and implicit sublayers.
func TestMarkerOverflowNestedCascadeLayerIdentity(t *testing.T) {
	tests := []struct { name, stylesheet string; wantOutsideAlpha uint8 }{
		{name: "same named child reopens within anonymous parent", stylesheet: "@layer { @layer inner { marker { overflow: hidden; } } @layer inner { marker { overflow: visible; } } }", wantOutsideAlpha: 128},
		{name: "same child name under distinct anonymous parents stays separate", stylesheet: "@layer { @layer inner { marker { overflow: hidden; } } } @layer { @layer inner { marker { overflow: visible; } } }", wantOutsideAlpha: 128},
		{name: "dotted nested name aliases nested block layer", stylesheet: "@layer framework.theme { marker { overflow: hidden; } } @layer framework { @layer theme { marker { overflow: visible; } } }", wantOutsideAlpha: 128},
		{name: "parent implicit sublayer follows nested child for normal rules", stylesheet: "@layer framework { @layer theme { marker { overflow: hidden; } } marker { overflow: visible; } }", wantOutsideAlpha: 128},
		{name: "parent implicit sublayer precedes nested child for important rules", stylesheet: "@layer framework { marker { overflow: hidden !important; } @layer theme { marker { overflow: visible !important; } } }", wantOutsideAlpha: 128},
	}
	for _, tt := range tests { t.Run(tt.name, func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6"><style>` + tt.stylesheet + `</style>
		<defs><marker id="box" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2" refX="0" refY="0" orient="0" opacity="0.5">
		<rect x="0" y="0" width="8" height="2" fill="red"/></marker></defs>
		<path d="M3 3 L3 3" fill="none" stroke="none" marker-end="url(#box)"/></svg>`)
		opts := DefaultOptions(); opts.Width, opts.Height = 12, 6
		img, err := Render(src, opts); if err != nil { t.Fatalf("Render() error = %v", err) }
		outside := color.NRGBAModel.Convert(img.At(7, 3)).(color.NRGBA)
		if outside.A != tt.wantOutsideAlpha { t.Fatalf("outside alpha = %d, want %d", outside.A, tt.wantOutsideAlpha) }
	}) }
}


// L558 — revert-layer rolls back nested and implicit outer layers correctly.
func TestMarkerOverflowRevertLayerNestedAndUnlayered(t *testing.T) {
	tests := []struct { name, stylesheet string; wantOutsideAlpha uint8 }{
		{name: "nested child rollback exposes parent implicit sublayer", stylesheet: "@layer framework { marker { overflow: hidden; } @layer theme { marker { overflow: visible; } marker { overflow: revert-layer; } } }", wantOutsideAlpha: 0},
		{name: "nested important rollback exposes parent important sublayer", stylesheet: "@layer framework { marker { overflow: hidden !important; } @layer theme { marker { overflow: visible !important; } marker { overflow: revert-layer !important; } } }", wantOutsideAlpha: 0},
		{name: "unlayered rollback exposes explicit layer", stylesheet: "@layer base { marker { overflow: hidden; } } marker { overflow: visible; } marker { overflow: revert-layer; }", wantOutsideAlpha: 0},
		{name: "unlayered rollback preserves presentation hint", stylesheet: "@layer base { marker { overflow: visible; } } marker { overflow: revert-layer; }", wantOutsideAlpha: 128},
	}
	for _, tt := range tests { t.Run(tt.name, func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6"><style>` + tt.stylesheet + `</style>
		<defs><marker id="box" overflow="hidden" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2" refX="0" refY="0" orient="0" opacity="0.5">
		<rect x="0" y="0" width="8" height="2" fill="red"/></marker></defs>
		<path d="M3 3 L3 3" fill="none" stroke="none" marker-end="url(#box)"/></svg>`)
		opts := DefaultOptions(); opts.Width, opts.Height = 12, 6
		img, err := Render(src, opts); if err != nil { t.Fatalf("Render() error = %v", err) }
		outside := color.NRGBAModel.Convert(img.At(7, 3)).(color.NRGBA)
		if outside.A != tt.wantOutsideAlpha { t.Fatalf("outside alpha = %d, want %d", outside.A, tt.wantOutsideAlpha) }
	}) }
}


// L561: Marker presentation attributes resolve percent-encoded local
// fragment IDs through the same CSS url() reference parser as ClipPath/Mask.
func TestMarkerPercentEncodedFragmentReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<marker id="markeré" markerUnits="userSpaceOnUse" markerWidth="3" markerHeight="2"
				refX="0" refY="1" orient="0">
				<rect x="0" y="0" width="3" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="none" marker-end="url(#marker%C3%A9)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(5, 2)
	if got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("percent-encoded Marker reference pixel = %#v, want opaque red", got)
	}
}


// L144 — refX/refY percentages and keywords use non-square viewBox content coordinates.
func TestMarkerReferenceCoordinatesWithNonSquareViewBox(t *testing.T) {
	cases := []struct {
		name, percentX, percentY, absoluteX, absoluteY, keywordX, keywordY string
	}{
		{name: "center", percentX: "50%", percentY: "50%", absoluteX: "30", absoluteY: "30", keywordX: "center", keywordY: "center"},
		{name: "quarter-three-quarter", percentX: "25%", percentY: "75%", absoluteX: "20", absoluteY: "35"},
		{name: "left-bottom", percentX: "0%", percentY: "100%", absoluteX: "10", absoluteY: "40", keywordX: "left", keywordY: "bottom"},
		{name: "right-top", percentX: "100%", percentY: "0%", absoluteX: "50", absoluteY: "20", keywordX: "right", keywordY: "top"},
	}
	alignments := []string{"xMinYMin meet", "xMaxYMax meet", "xMidYMid slice", "none"}
	for _, alignment := range alignments {
		t.Run(strings.ReplaceAll(alignment, " ", "_"), func(t *testing.T) {
			render := func(refX, refY string) (image.Image, error) {
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
					<defs><marker id="non-square-ref" markerUnits="userSpaceOnUse" markerWidth="12" markerHeight="8"
						viewBox="10 20 40 20" preserveAspectRatio="` + alignment + `" refX="` + refX + `" refY="` + refY + `" orient="0">
						<rect x="10" y="20" width="40" height="20" fill="red"/>
					</marker></defs>
					<path d="M8 12 H14" fill="none" stroke="none" marker-end="url(#non-square-ref)"/>
				</svg>`)
				return Render(src, Options{Width: 32, Height: 24})
			}
			for _, tc := range cases {
				percent, err := render(tc.percentX, tc.percentY)
				if err != nil { t.Fatalf("Render(%s percentage refs): %v", tc.name, err) }
				absolute, err := render(tc.absoluteX, tc.absoluteY)
				if err != nil { t.Fatalf("Render(%s absolute refs): %v", tc.name, err) }
				for y := 0; y < 24; y++ { for x := 0; x < 32; x++ {
					got := color.NRGBAModel.Convert(percent.At(x, y)).(color.NRGBA)
					want := color.NRGBAModel.Convert(absolute.At(x, y)).(color.NRGBA)
					if got != want { t.Fatalf("%s %s percentage refs differ from viewBox-space lengths at (%d,%d): got %#v want %#v", alignment, tc.name, x, y, got, want) }
				} }
				if tc.keywordX != "" {
					keyword, err := render(tc.keywordX, tc.keywordY)
					if err != nil { t.Fatalf("Render(%s keyword refs): %v", tc.name, err) }
					for y := 0; y < 24; y++ { for x := 0; x < 32; x++ {
						got := color.NRGBAModel.Convert(keyword.At(x, y)).(color.NRGBA)
						want := color.NRGBAModel.Convert(absolute.At(x, y)).(color.NRGBA)
						if got != want { t.Fatalf("%s %s keyword refs differ from viewBox-space lengths at (%d,%d): got %#v want %#v", alignment, tc.name, x, y, got, want) }
					} }
				}
			}
		})
	}
}


// L145 — marker viewport percentage dimensions use the active nested SVG user viewport.
func TestMarkerViewportPercentagesResolveAgainstNestedViewBox(t *testing.T) {
	render := func(markerWidth, markerHeight string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60">
			<svg x="10" y="8" width="40" height="20" viewBox="10 20 80 40">
				<defs><marker id="nested-viewport" markerUnits="userSpaceOnUse"
					markerWidth="` + markerWidth + `" markerHeight="` + markerHeight + `"
					viewBox="0 0 20 10" preserveAspectRatio="none" refX="0" refY="5" orient="0">
					<rect x="0" y="0" width="20" height="10" fill="red"/>
				</marker></defs>
				<path transform="translate(5 4) scale(1.2 0.8)" d="M20 25 H30"
					fill="none" stroke="none" marker-end="url(#nested-viewport)"/>
			</svg>
		</svg>`)
		return Render(src, Options{Width: 80, Height: 60})
	}
	percent, err := render("50%", "50%")
	if err != nil { t.Fatalf("Render(percentage marker viewport): %v", err) }
	absolute, err := render("40", "20")
	if err != nil { t.Fatalf("Render(absolute marker viewport): %v", err) }
	for y := 0; y < 60; y++ { for x := 0; x < 80; x++ {
		got := color.NRGBAModel.Convert(percent.At(x, y)).(color.NRGBA)
		want := color.NRGBAModel.Convert(absolute.At(x, y)).(color.NRGBA)
		if got != want { t.Fatalf("nested SVG marker viewport percentages differ from active viewBox dimensions at (%d,%d): got %#v want %#v", x, y, got, want) }
	} }
}


// L145 — marker viewport percentages also use a nested SVG viewport without a viewBox.
func TestMarkerViewportPercentagesResolveAgainstNestedViewportWithoutViewBox(t *testing.T) {
	render := func(width, height string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60">
			<svg x="8" y="6" width="40" height="20">
				<defs><marker id="nested-no-viewbox" markerUnits="userSpaceOnUse"
					markerWidth="` + width + `" markerHeight="` + height + `"
					viewBox="0 0 20 10" preserveAspectRatio="none" refX="0" refY="5" orient="0">
					<rect width="20" height="10" fill="red"/>
				</marker></defs>
				<path transform="rotate(17 20 10) skewX(12)" d="M10 10 H25"
					fill="none" stroke="none" marker-end="url(#nested-no-viewbox)"/>
			</svg>
		</svg>`)
		return Render(src, Options{Width: 80, Height: 60})
	}
	percent, err := render("50%", "50%")
	if err != nil { t.Fatalf("Render(nested viewport percentages): %v", err) }
	absolute, err := render("20", "10")
	if err != nil { t.Fatalf("Render(nested viewport absolute dimensions): %v", err) }
	for y := 0; y < 60; y++ { for x := 0; x < 80; x++ {
		got := color.NRGBAModel.Convert(percent.At(x, y)).(color.NRGBA)
		want := color.NRGBAModel.Convert(absolute.At(x, y)).(color.NRGBA)
		if got != want { t.Fatalf("nested SVG viewport percentages differ from equivalent absolute dimensions at (%d,%d): got %#v want %#v", x, y, got, want) }
	} }
}

// L145 — em/rem marker reference coordinates resolve against marker and root font sizes.
func TestMarkerReferenceFontRelativeCoordinatesMatchAbsoluteLengths(t *testing.T) {
	render := func(refX, refY string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32" font-size="12px">
			<defs><marker id="font-ref" markerUnits="userSpaceOnUse" markerWidth="20" markerHeight="12"
				viewBox="0 0 20 12" preserveAspectRatio="none" font-size="10px"
				refX="` + refX + `" refY="` + refY + `" orient="0">
				<rect width="20" height="12" fill="red"/>
			</marker></defs>
			<path d="M4 16 H8" fill="none" stroke="none" marker-end="url(#font-ref)"/>
		</svg>`)
		return Render(src, Options{Width: 48, Height: 32})
	}
	fontRelative, err := render("2em", "1rem")
	if err != nil { t.Fatalf("Render(font-relative marker refs): %v", err) }
	absolute, err := render("20", "12")
	if err != nil { t.Fatalf("Render(absolute marker refs): %v", err) }
	for y := 0; y < 32; y++ { for x := 0; x < 48; x++ {
		got := color.NRGBAModel.Convert(fontRelative.At(x, y)).(color.NRGBA)
		want := color.NRGBAModel.Convert(absolute.At(x, y)).(color.NRGBA)
		if got != want { t.Fatalf("font-relative marker refs differ from equivalent absolute lengths at (%d,%d): got %#v want %#v", x, y, got, want) }
	} }
}


// L145 — percentage reference coordinates may extend beyond the viewBox edges.
func TestMarkerReferenceCoordinatesAllowNegativeAndOverflowPercentages(t *testing.T) {
	tests := []struct {
		name string
		raw string
		extent float64
		want float64
	}{
		{name: "negative x percentage", raw: "-25%", extent: 40, want: -10},
		{name: "overflow x percentage", raw: "150%", extent: 40, want: 60},
		{name: "negative y percentage", raw: "-50%", extent: 20, want: -10},
		{name: "overflow y percentage", raw: "175%", extent: 20, want: 35},
		{name: "negative absolute coordinate", raw: "-12.5", extent: 40, want: -12.5},
		{name: "greater than extent absolute coordinate", raw: "64", extent: 40, want: 64},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := markerReferenceCoordinate(tt.raw, tt.extent, 7)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("markerReferenceCoordinate(%q, %v) = %v, want %v", tt.raw, tt.extent, got, tt.want)
			}
		})
	}
}

// L145 — records the current ex conversion separately from SVG font-metric conformance.
func TestMarkerReferenceExUnitUsesDocumentedHalfEmApproximation(t *testing.T) {
	tests := []struct {
		name, raw string
		fontSize, rootFontSize, want float64
	}{
		{name: "one ex at 8px", raw: "1ex", fontSize: 8, rootFontSize: 16, want: 4},
		{name: "two ex at 12px", raw: "2ex", fontSize: 12, rootFontSize: 16, want: 12},
		{name: "one ex at 20px with smaller root", raw: "1ex", fontSize: 20, rootFontSize: 10, want: 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := markerReferenceCoordinateWithFontMetrics(tt.raw, 100, 7, tt.fontSize, tt.rootFontSize)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("current %s conversion (font=%v root=%v) = %v, want half-em approximation %v", tt.raw, tt.fontSize, tt.rootFontSize, got, tt.want)
			}
		})
	}
}


// L145 — absolute pixel probes independently pin out-of-range refX placement.
func TestMarkerOutOfRangeReferenceCoordinatePixelProbes(t *testing.T) {
	tests := []struct {
		name, refX string
		pathEnd, sampleInside, sampleOutside int
	}{
		{name: "negative percentage shifts marker right", refX: "-25%", pathEnd: 8, sampleInside: 10, sampleOutside: 9},
		{name: "overflow percentage shifts marker left", refX: "150%", pathEnd: 16, sampleInside: 5, sampleOutside: 13},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12">
				<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="4"
					viewBox="0 0 8 4" preserveAspectRatio="none" refX="` + tt.refX + `" refY="0" orient="0">
					<rect width="8" height="4" fill="red"/>
				</marker></defs>
				<path d="M4 6 H` + fmt.Sprint(tt.pathEnd) + `" fill="none" stroke="none" marker-end="url(#m)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 24, Height: 12})
			if err != nil { t.Fatalf("Render(refX=%q): %v", tt.refX, err) }
			inside := color.NRGBAModel.Convert(img.At(tt.sampleInside, 6)).(color.NRGBA)
			if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
				t.Fatalf("inside pixel (%d,6) = %#v, want opaque red", tt.sampleInside, inside)
			}
			outside := color.NRGBAModel.Convert(img.At(tt.sampleOutside, 6)).(color.NRGBA)
			if outside.A != 0 { t.Fatalf("outside pixel (%d,6) = %#v, want transparent", tt.sampleOutside, outside) }
		})
	}
}


// L145 — absolute pixel probes pin refY overflow against the marker viewport clip.
func TestMarkerOutOfRangeReferenceYCoordinatePixelProbes(t *testing.T) {
	tests := []struct {
		name, refY string
		sampleX, sampleY int
		wantVisible bool
	}{
		{name: "negative percentage shifts artwork down into viewport", refY: "-25%", sampleX: 9, sampleY: 8, wantVisible: true},
		{name: "overflow percentage shifts artwork above viewport", refY: "150%", sampleX: 9, sampleY: 8, wantVisible: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="14">
				<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
					viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="` + tt.refY + `" orient="0">
					<rect width="4" height="4" fill="red"/>
				</marker></defs>
				<path d="M4 6 H8" fill="none" stroke="none" marker-end="url(#m)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 20, Height: 14})
			if err != nil { t.Fatalf("Render(refY=%q): %v", tt.refY, err) }
			pixel := color.NRGBAModel.Convert(img.At(tt.sampleX, tt.sampleY)).(color.NRGBA)
			visible := pixel.R > 240 && pixel.G < 20 && pixel.B < 20 && pixel.A > 240
			if visible != tt.wantVisible {
				t.Fatalf("pixel (%d,%d) for refY=%q = %#v, visible=%v, want visible=%v", tt.sampleX, tt.sampleY, tt.refY, pixel, visible, tt.wantVisible)
			}
		})
	}
}


// L145 — absolute pixel probes independently pin markerWidth/markerHeight percentage bases.
func TestMarkerViewportPercentagesAbsolutePixelProbes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60">
		<defs><marker id="percentage-viewport" markerUnits="userSpaceOnUse"
			markerWidth="50%" markerHeight="50%" viewBox="0 0 20 10"
			preserveAspectRatio="none" refX="0" refY="0" orient="0">
			<rect width="20" height="10" fill="red"/>
		</marker></defs>
		<path d="M5 20 H10" fill="none" stroke="none" marker-end="url(#percentage-viewport)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 80, Height: 60})
	if err != nil { t.Fatalf("Render(marker viewport percentages): %v", err) }
	for _, point := range []struct{x,y int}{{15,25},{49,49}} {
		got := color.NRGBAModel.Convert(img.At(point.x, point.y)).(color.NRGBA)
		if got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
			t.Fatalf("inside pixel (%d,%d) = %#v, want opaque red within 40x30 marker viewport", point.x, point.y, got)
		}
	}
	for _, point := range []struct{x,y int}{{50,25},{49,10},{49,50}} {
		got := color.NRGBAModel.Convert(img.At(point.x, point.y)).(color.NRGBA)
		if got.A != 0 {
			t.Fatalf("outside pixel (%d,%d) = %#v, want transparent beyond marker viewport", point.x, point.y, got)
		}
	}
}


// L145 — root viewBox percentages use the active user viewport dimensions.
func TestMarkerViewportPercentagesUseRootViewBoxDimensions(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="160" height="120"
		viewBox="10 20 80 60">
		<defs><marker id="root-viewbox-percentage" markerUnits="userSpaceOnUse"
			markerWidth="50%" markerHeight="50%" viewBox="0 0 20 10"
			preserveAspectRatio="none" refX="0" refY="0" orient="0">
			<rect width="20" height="10" fill="red"/>
		</marker></defs>
		<path d="M15 40 H20" fill="none" stroke="none"
			marker-end="url(#root-viewbox-percentage)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 160, Height: 120})
	if err != nil { t.Fatalf("Render(root viewBox marker percentages): %v", err) }
	// The root viewBox maps 80x60 user units to 160x120 output pixels.
	// A 50% marker viewport is therefore 40x30 user units (80x60 pixels).
	for _, point := range []struct{x,y int}{{20,50},{99,99}} {
		got := color.NRGBAModel.Convert(img.At(point.x, point.y)).(color.NRGBA)
		if got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
			t.Fatalf("inside pixel (%d,%d) = %#v, want opaque red inside the 80x60 output marker viewport", point.x, point.y, got)
		}
	}
	for _, point := range []struct{x,y int}{{100,50},{99,39},{99,100}} {
		got := color.NRGBAModel.Convert(img.At(point.x, point.y)).(color.NRGBA)
		if got.A != 0 {
			t.Fatalf("outside pixel (%d,%d) = %#v, want transparent beyond the root-viewBox marker viewport", point.x, point.y, got)
		}
	}
}


// L145 — markerUnits=strokeWidth scales the marker viewport as well as its content.
func TestMarkerViewportDimensionsScaleWithStrokeWidthAbsolutePixels(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
		<defs><marker id="stroke-scaled-viewport" markerUnits="strokeWidth"
			markerWidth="4" markerHeight="4" viewBox="0 0 4 4"
			preserveAspectRatio="none" refX="0" refY="0" orient="0">
			<rect width="4" height="4" fill="red"/>
		</marker></defs>
		<path d="M4 12 H8" fill="none" stroke="none" stroke-width="2"
			marker-end="url(#stroke-scaled-viewport)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 32, Height: 24})
	if err != nil { t.Fatalf("Render(strokeWidth-scaled marker viewport): %v", err) }
	// refX/refY are zero, so the scaled 8x8 viewport starts at the
	// marker-end vertex (8,12), rather than being centered on it.
	for _, point := range []struct{x,y int}{{9,13},{15,19}} {
		got := color.NRGBAModel.Convert(img.At(point.x, point.y)).(color.NRGBA)
		if got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
			t.Fatalf("inside pixel (%d,%d) = %#v, want opaque red inside the 8x8 scaled marker viewport anchored at (8,12)", point.x, point.y, got)
		}
	}
	for _, point := range []struct{x,y int}{{16,13},{15,20}} {
		got := color.NRGBAModel.Convert(img.At(point.x, point.y)).(color.NRGBA)
		if got.A != 0 {
			t.Fatalf("outside pixel (%d,%d) = %#v, want transparent outside the 8x8 scaled marker viewport", point.x, point.y, got)
		}
	}
}


// L145 — font-relative marker references use cascaded computed font sizes.
func TestMarkerReferenceFontRelativeCoordinatesUseCascadedFontSizes(t *testing.T) {
	render := func(referenceX, referenceY, markerFontSize string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32" class="root">
			<style>
				.root { font-size: 12px; }
				.marker-font { font-size: ` + markerFontSize + `; }
			</style>
			<defs><marker id="cascaded-font-ref" class="marker-font"
				markerUnits="userSpaceOnUse" markerWidth="20" markerHeight="12"
				viewBox="0 0 20 12" preserveAspectRatio="none"
				refX="` + referenceX + `" refY="` + referenceY + `" orient="0">
				<rect width="20" height="12" fill="red"/>
			</marker></defs>
			<path d="M4 16 H8" fill="none" stroke="none" marker-end="url(#cascaded-font-ref)"/>
		</svg>`)
		return Render(src, Options{Width: 48, Height: 32})
	}
	fontRelative, err := render("2em", "1rem", "10px")
	if err != nil { t.Fatalf("Render(cascaded font-relative marker refs): %v", err) }
	absolute, err := render("20", "12", "10px")
	if err != nil { t.Fatalf("Render(absolute marker refs): %v", err) }
	for y := 0; y < 32; y++ { for x := 0; x < 48; x++ {
		got := color.NRGBAModel.Convert(fontRelative.At(x, y)).(color.NRGBA)
		want := color.NRGBAModel.Convert(absolute.At(x, y)).(color.NRGBA)
		if got != want { t.Fatalf("cascaded font-relative marker refs differ from absolute lengths at (%d,%d): got %#v want %#v", x, y, got, want) }
	} }
}


// L145 — gradients sampled inside Pattern tiles remain correct in Marker viewports.
func TestMarkerPatternTileGradientComposesWithinViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16">
		<defs>
			<linearGradient id="marker-tile-gradient" gradientUnits="userSpaceOnUse"
				x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<pattern id="marker-gradient-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" width="8" height="8">
				<rect width="8" height="8" fill="url(#marker-tile-gradient)"/>
			</pattern>
			<marker id="marker-gradient-tile" markerUnits="userSpaceOnUse"
				markerWidth="8" markerHeight="8" viewBox="0 0 8 8"
				preserveAspectRatio="none" refX="0" refY="4" orient="0">
				<rect width="8" height="8" fill="url(#marker-gradient-pattern)"/>
			</marker>
		</defs>
		<path d="M4 8 H8" fill="none" stroke="none" marker-end="url(#marker-gradient-tile)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 16})
	if err != nil { t.Fatalf("Render(Marker Pattern gradient tile): %v", err) }
	left := color.NRGBAModel.Convert(img.At(9, 8)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(14, 8)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 {
		t.Fatalf("left marker tile gradient sample = %#v, want opaque red-dominant pixel", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Fatalf("right marker tile gradient sample = %#v, want opaque blue-dominant pixel", right)
	}
	outside := color.NRGBAModel.Convert(img.At(16, 8)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("pixel beyond marker viewport = %#v, want transparent", outside)
	}
}


// L145 — a host clipPath clips the marker paint as part of its referencing element.
func TestHostClipPathRestrictsMarkerPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<clipPath id="host-marker-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="5" height="6"/>
			</clipPath>
			<marker id="host-clipped-marker" markerUnits="userSpaceOnUse"
				markerWidth="4" markerHeight="2" viewBox="0 0 4 2"
				preserveAspectRatio="none" refX="0" refY="0" orient="0">
				<rect width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M3 3 L3 3" fill="none" stroke="none"
			clip-path="url(#host-marker-clip)" marker-end="url(#host-clipped-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 6})
	if err != nil { t.Fatalf("Render(host clipPath on Marker host): %v", err) }
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("marker pixel inside host clipPath = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(5, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("marker pixel outside host clipPath = %#v, want transparent", outside)
	}
}

// L146 — host clipPath coordinates follow the referencing element transform,
// and clip the marker paint in the same transformed user coordinate system.
func TestTransformedHostClipPathRestrictsMarkerPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6">
		<defs>
			<clipPath id="transformed-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="2" height="6"/>
			</clipPath>
			<marker id="transformed-host-marker" markerUnits="userSpaceOnUse"
				markerWidth="4" markerHeight="2" viewBox="0 0 4 2"
				preserveAspectRatio="none" refX="0" refY="0" orient="0">
				<rect width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M0 3 L0 3" transform="translate(3 0)" fill="none" stroke="none"
			clip-path="url(#transformed-host-clip)" marker-end="url(#transformed-host-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 6})
	if err != nil {
		t.Fatalf("Render(transformed host clipPath on Marker host): %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("marker pixel inside transformed host clipPath = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(5, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("marker pixel outside transformed host clipPath = %#v, want transparent", outside)
	}
}

// L147 — nested group transforms preserve host clipping for direct and use-instantiated marker hosts.
func TestNestedGroupTransformClipsDirectAndUseMarkerHostsEqually(t *testing.T) {
	render := func(useInstance bool) (image.Image, error) {
		host := `<path d="M0 2 L0 2" fill="none" stroke="none" marker-end="url(#nested-group-marker)"/>`
		if useInstance {
			host = `<use href="#nested-group-host"/>`
		}
		definitions := `<path id="nested-group-host" d="M0 2 L0 2" fill="none" stroke="none" marker-end="url(#nested-group-marker)"/>
			<clipPath id="nested-group-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="2" height="6"/>
			</clipPath>
			<marker id="nested-group-marker" markerUnits="userSpaceOnUse"
				markerWidth="4" markerHeight="2" viewBox="0 0 4 2"
				preserveAspectRatio="none" refX="0" refY="0" orient="0">
				<rect width="4" height="2" fill="red"/>
			</marker>`
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
			<defs>` + definitions + `</defs>
			<g transform="translate(2 1)">
				<g transform="translate(1 1)" clip-path="url(#nested-group-clip)">` + host + `</g>
			</g>
		</svg>`)
		return Render(src, Options{Width: 12, Height: 10})
	}
	direct, err := render(false)
	if err != nil { t.Fatalf("Render(direct nested-group marker): %v", err) }
	instanced, err := render(true)
	if err != nil { t.Fatalf("Render(use nested-group marker): %v", err) }
	for y := 0; y < 10; y++ {
		for x := 0; x < 12; x++ {
			got := color.NRGBAModel.Convert(instanced.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(direct.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("direct/use marker output differs at (%d,%d): direct=%#v use=%#v", x, y, want, got)
			}
		}
	}
	inside := color.NRGBAModel.Convert(direct.At(4, 4)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("marker pixel inside nested transformed clip = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(direct.At(5, 4)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("marker pixel outside nested transformed clip = %#v, want transparent", outside)
	}
}

// L148 — a transformed use ancestor preserves nested marker-host clipping and matches direct group rendering.
func TestTransformedUseAncestorPreservesNestedMarkerHostClip(t *testing.T) {
	render := func(useAncestor bool) (image.Image, error) {
		content := `<g transform="translate(1 1)">
			<g transform="translate(1 0)" clip-path="url(#use-ancestor-clip)">
				<path d="M0 2 L0 2" fill="none" stroke="none" marker-end="url(#use-ancestor-marker)"/>
			</g>
		</g>`
		if useAncestor {
			content = `<use href="#use-ancestor-content" transform="translate(2 1)"/>`
		} else {
			content = `<g transform="translate(2 1)">` + content + `</g>`
		}
		defs := `<g id="use-ancestor-content">` + `<g transform="translate(1 1)">
			<g transform="translate(1 0)" clip-path="url(#use-ancestor-clip)">
				<path d="M0 2 L0 2" fill="none" stroke="none" marker-end="url(#use-ancestor-marker)"/>
			</g>
		</g></g>
		<clipPath id="use-ancestor-clip" clipPathUnits="userSpaceOnUse">
			<rect x="0" y="0" width="2" height="6"/>
		</clipPath>
		<marker id="use-ancestor-marker" markerUnits="userSpaceOnUse"
			markerWidth="4" markerHeight="2" viewBox="0 0 4 2"
			preserveAspectRatio="none" refX="0" refY="0" orient="0">
			<rect width="4" height="2" fill="red"/>
		</marker>`
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
			<defs>` + defs + `</defs>` + content + `
		</svg>`)
		return Render(src, Options{Width: 12, Height: 10})
	}
	direct, err := render(false)
	if err != nil { t.Fatalf("Render(direct transformed marker ancestor): %v", err) }
	instanced, err := render(true)
	if err != nil { t.Fatalf("Render(transformed use marker ancestor): %v", err) }
	for y := 0; y < 10; y++ {
		for x := 0; x < 12; x++ {
			got := color.NRGBAModel.Convert(instanced.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(direct.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("direct/use transformed-ancestor marker output differs at (%d,%d): direct=%#v use=%#v", x, y, want, got)
			}
		}
	}
	inside := color.NRGBAModel.Convert(direct.At(5, 4)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("marker pixel inside transformed use ancestor clip = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(direct.At(6, 4)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("marker pixel outside transformed use ancestor clip = %#v, want transparent", outside)
	}
}

// L149 — a mask on the marker host applies to marker paint, not only to the host geometry.
func TestHostMaskRestrictsMarkerPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6">
		<defs>
			<mask id="host-marker-mask" maskUnits="userSpaceOnUse"
				maskContentUnits="userSpaceOnUse" x="0" y="0" width="5" height="6"
				mask-type="alpha">
				<rect x="0" y="0" width="5" height="6" fill="white"/>
			</mask>
			<marker id="host-masked-marker" markerUnits="userSpaceOnUse"
				markerWidth="4" markerHeight="2" viewBox="0 0 4 2"
				preserveAspectRatio="none" refX="0" refY="0" orient="0">
				<rect width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M3 3 L3 3" fill="none" stroke="none"
			mask="url(#host-marker-mask)" marker-end="url(#host-masked-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 6})
	if err != nil {
		t.Fatalf("Render(host mask on Marker host): %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("marker pixel inside host mask = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("marker pixel outside host mask region = %#v, want transparent", outside)
	}
}

// L150 — host ClipPath and Mask intersect on the complete marker paint.
func TestHostClipPathAndMaskIntersectOnMarkerPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<clipPath id="host-marker-intersection-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="6" height="6"/>
			</clipPath>
			<mask id="host-marker-intersection-mask" maskUnits="userSpaceOnUse"
				maskContentUnits="userSpaceOnUse" x="4" y="0" width="4" height="6"
				mask-type="alpha">
				<rect x="4" y="0" width="4" height="6" fill="white"/>
			</mask>
			<marker id="host-marker-intersection" markerUnits="userSpaceOnUse"
				markerWidth="4" markerHeight="2" viewBox="0 0 4 2"
				preserveAspectRatio="none" refX="0" refY="0" orient="0">
				<rect width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M3 3 L3 3" fill="none" stroke="none"
			clip-path="url(#host-marker-intersection-clip)"
			mask="url(#host-marker-intersection-mask)"
			marker-end="url(#host-marker-intersection)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 6})
	if err != nil {
		t.Fatalf("Render(host ClipPath and Mask on Marker host): %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("marker pixel inside both host ClipPath and Mask = %#v, want opaque red", inside)
	}
	maskExcluded := color.NRGBAModel.Convert(img.At(3, 3)).(color.NRGBA)
	if maskExcluded.A != 0 {
		t.Fatalf("marker pixel excluded by host Mask = %#v, want transparent", maskExcluded)
	}
	clipExcluded := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if clipExcluded.A != 0 {
		t.Fatalf("marker pixel excluded by host ClipPath = %#v, want transparent", clipExcluded)
	}
}

// L151 — a nested SVG viewport clips marker paint at its viewport boundary.
func TestNestedSVGViewportClipsMarkerPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8">
		<svg x="2" y="1" width="4" height="4">
			<defs>
				<marker id="nested-svg-viewport-marker" markerUnits="userSpaceOnUse"
					markerWidth="6" markerHeight="2" viewBox="0 0 6 2"
					preserveAspectRatio="none" refX="0" refY="0" orient="0">
					<rect width="6" height="2" fill="red"/>
				</marker>
			</defs>
			<path d="M1 2 L1 2" fill="none" stroke="none"
				marker-end="url(#nested-svg-viewport-marker)"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 14, Height: 8})
	if err != nil {
		t.Fatalf("Render(Marker crossing nested SVG viewport): %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("marker pixel inside nested SVG viewport = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("marker pixel beyond nested SVG viewport = %#v, want transparent", outside)
	}
	parentOutside := color.NRGBAModel.Convert(img.At(8, 3)).(color.NRGBA)
	if parentOutside.A != 0 {
		t.Fatalf("marker pixel farther beyond nested SVG viewport = %#v, want transparent", parentOutside)
	}
}

// L152 — overflow on a nested SVG controls clipping of Marker paint at its viewport edge.
func TestNestedSVGViewportOverflowVisiblePreservesMarkerPaint(t *testing.T) {
	render := func(overflow string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8">
			<svg x="2" y="1" width="4" height="4" overflow="` + overflow + `">
				<defs>
					<marker id="nested-svg-overflow-marker" markerUnits="userSpaceOnUse"
						markerWidth="6" markerHeight="2" viewBox="0 0 6 2"
						preserveAspectRatio="none" refX="0" refY="0" orient="0">
						<rect width="6" height="2" fill="red"/>
					</marker>
				</defs>
				<path d="M1 2 L1 2" fill="none" stroke="none"
					marker-end="url(#nested-svg-overflow-marker)"/>
			</svg>
		</svg>`)
		return Render(src, Options{Width: 14, Height: 8})
	}
	hidden, err := render("hidden")
	if err != nil {
		t.Fatalf("Render(nested SVG overflow hidden): %v", err)
	}
	visible, err := render("visible")
	if err != nil {
		t.Fatalf("Render(nested SVG overflow visible): %v", err)
	}
	insideHidden := color.NRGBAModel.Convert(hidden.At(4, 3)).(color.NRGBA)
	insideVisible := color.NRGBAModel.Convert(visible.At(4, 3)).(color.NRGBA)
	if insideHidden.A == 0 || insideVisible.A == 0 {
		t.Fatalf("marker inside nested viewport should paint for both overflow values: hidden=%#v visible=%#v", insideHidden, insideVisible)
	}
	outsideHidden := color.NRGBAModel.Convert(hidden.At(6, 3)).(color.NRGBA)
	if outsideHidden.A != 0 {
		t.Fatalf("overflow=hidden painted marker beyond nested viewport: %#v", outsideHidden)
	}
	outsideVisible := color.NRGBAModel.Convert(visible.At(6, 3)).(color.NRGBA)
	if outsideVisible.R < 240 || outsideVisible.G > 20 || outsideVisible.B > 20 || outsideVisible.A < 240 {
		t.Fatalf("overflow=visible marker pixel beyond nested viewport = %#v, want opaque red", outsideVisible)
	}
}

// L153 — nested SVG overflow and Marker-local overflow apply independent clips.
func TestNestedSVGAndMarkerOverflowCompose(t *testing.T) {
	render := func(svgOverflow, markerOverflow string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8">
			<svg x="2" y="1" width="4" height="4" overflow="` + svgOverflow + `">
				<defs>
					<marker id="combined-overflow-marker" markerUnits="userSpaceOnUse"
						markerWidth="6" markerHeight="2" viewBox="0 0 6 2"
						preserveAspectRatio="none" refX="0" refY="0" orient="0"
						overflow="` + markerOverflow + `">
						<rect x="0" y="0" width="8" height="2" fill="red"/>
					</marker>
				</defs>
				<path d="M1 2 L1 2" fill="none" stroke="none"
					marker-end="url(#combined-overflow-marker)"/>
			</svg>
		</svg>`)
		return Render(src, Options{Width: 14, Height: 8})
	}
	type scenario struct {
		svgOverflow, markerOverflow string
		wantBeyondSVG, wantBeyondMarker bool
	}
	cases := []scenario{
		{"hidden", "hidden", false, false},
		{"hidden", "visible", false, false},
		{"visible", "hidden", true, false},
		{"visible", "visible", true, true},
	}
	for _, tc := range cases {
		t.Run("svg_"+tc.svgOverflow+"_marker_"+tc.markerOverflow, func(t *testing.T) {
			img, err := render(tc.svgOverflow, tc.markerOverflow)
			if err != nil {
				t.Fatalf("Render(nested SVG overflow=%s, Marker overflow=%s): %v", tc.svgOverflow, tc.markerOverflow, err)
			}
			inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
			if inside.A == 0 {
				t.Fatalf("marker interior unexpectedly transparent for SVG overflow=%s Marker overflow=%s", tc.svgOverflow, tc.markerOverflow)
			}
			beyondSVG := color.NRGBAModel.Convert(img.At(7, 3)).(color.NRGBA)
			if got := beyondSVG.A != 0; got != tc.wantBeyondSVG {
				t.Fatalf("pixel beyond nested SVG viewport alpha=%d, want painted=%v (SVG overflow=%s Marker overflow=%s)", beyondSVG.A, tc.wantBeyondSVG, tc.svgOverflow, tc.markerOverflow)
			}
			beyondMarker := color.NRGBAModel.Convert(img.At(10, 3)).(color.NRGBA)
			if got := beyondMarker.A != 0; got != tc.wantBeyondMarker {
				t.Fatalf("pixel beyond Marker viewport alpha=%d, want painted=%v (SVG overflow=%s Marker overflow=%s)", beyondMarker.A, tc.wantBeyondMarker, tc.svgOverflow, tc.markerOverflow)
			}
		})
	}
}

// L154 — a Marker host instantiated through <use> remains clipped by its nested SVG viewport.
func TestUseInstantiatedMarkerHostRespectsNestedSVGViewport(t *testing.T) {
	render := func(useInstance bool) (image.Image, error) {
		host := `<path d="M1 2 L1 2" fill="none" stroke="none" marker-end="url(#use-nested-viewport-marker)"/>`
		if useInstance {
			host = `<use href="#use-nested-viewport-host"/>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8">
			<defs>
				<path id="use-nested-viewport-host" d="M1 2 L1 2" fill="none" stroke="none"
					marker-end="url(#use-nested-viewport-marker)"/>
				<marker id="use-nested-viewport-marker" markerUnits="userSpaceOnUse"
					markerWidth="6" markerHeight="2" viewBox="0 0 6 2"
					preserveAspectRatio="none" refX="0" refY="0" orient="0">
					<rect width="6" height="2" fill="red"/>
				</marker>
			</defs>
			<svg x="2" y="1" width="4" height="4" overflow="hidden">` + host + `</svg>
		</svg>`)
		return Render(src, Options{Width: 14, Height: 8})
	}
	direct, err := render(false)
	if err != nil {
		t.Fatalf("Render(direct marker host in nested SVG): %v", err)
	}
	instanced, err := render(true)
	if err != nil {
		t.Fatalf("Render(use-instantiated marker host in nested SVG): %v", err)
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 14; x++ {
			got := color.NRGBAModel.Convert(instanced.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(direct.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("direct/use nested viewport marker output differs at (%d,%d): direct=%#v use=%#v", x, y, want, got)
			}
		}
	}
	inside := color.NRGBAModel.Convert(instanced.At(4, 3)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("use-instantiated marker inside nested viewport = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(instanced.At(6, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("use-instantiated marker beyond nested viewport = %#v, want transparent", outside)
	}
}

// L155 — a Marker-bearing path inside a symbol keeps its paint and viewport clipping when instantiated by <use>.
func TestSymbolInstantiatedMarkerHostRespectsNestedSVGViewport(t *testing.T) {
	render := func(useSymbol bool) (image.Image, error) {
		host := `<path d="M1 2 L1 2" fill="none" stroke="none" marker-end="url(#symbol-nested-viewport-marker)"/>`
		if useSymbol {
			host = `<use href="#symbol-with-marker" x="0" y="0" width="8" height="4"/>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="10">
			<defs>
				<symbol id="symbol-with-marker" viewBox="0 0 8 4">
					<path d="M1 2 L1 2" fill="none" stroke="none"
						marker-end="url(#symbol-nested-viewport-marker)"/>
				</symbol>
				<marker id="symbol-nested-viewport-marker" markerUnits="userSpaceOnUse"
					markerWidth="6" markerHeight="2" viewBox="0 0 6 2"
					preserveAspectRatio="none" refX="0" refY="0" orient="0">
					<rect width="6" height="2" fill="red"/>
				</marker>
			</defs>
			<svg x="2" y="1" width="4" height="4" overflow="hidden">` + host + `</svg>
		</svg>`)
		return Render(src, Options{Width: 18, Height: 10})
	}
	direct, err := render(false)
	if err != nil {
		t.Fatalf("Render(direct marker path in nested SVG): %v", err)
	}
	instanced, err := render(true)
	if err != nil {
		t.Fatalf("Render(symbol-instantiated marker path in nested SVG): %v", err)
	}
	for y := 0; y < 10; y++ {
		for x := 0; x < 18; x++ {
			got := color.NRGBAModel.Convert(instanced.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(direct.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("direct/symbol marker output differs at (%d,%d): direct=%#v symbol=%#v", x, y, want, got)
			}
		}
	}
	inside := color.NRGBAModel.Convert(instanced.At(4, 3)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("symbol marker inside nested viewport = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(instanced.At(6, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("symbol marker beyond nested viewport = %#v, want transparent", outside)
	}
}

// L156 — transformed ancestors preserve Marker paint and nested SVG clipping for symbol instances.
func TestTransformedSymbolMarkerHostRespectsNestedSVGViewport(t *testing.T) {
	render := func(useSymbol bool) (image.Image, error) {
		host := `<path d="M1 2 L1 2" fill="none" stroke="none"
			marker-end="url(#transformed-symbol-nested-marker)"/>`
		if useSymbol {
			host = `<use href="#transformed-symbol-marker-host" x="0" y="0" width="8" height="4"/>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
			<defs>
				<symbol id="transformed-symbol-marker-host" viewBox="0 0 8 4">
					<path d="M1 2 L1 2" fill="none" stroke="none"
						marker-end="url(#transformed-symbol-nested-marker)"/>
				</symbol>
				<marker id="transformed-symbol-nested-marker" markerUnits="userSpaceOnUse"
					markerWidth="6" markerHeight="2" viewBox="0 0 6 2"
					preserveAspectRatio="none" refX="0" refY="0" orient="0">
					<rect width="6" height="2" fill="red"/>
				</marker>
			</defs>
			<svg x="2" y="1" width="6" height="6" overflow="hidden">
				<g transform="translate(1 1) scale(1.25)">` + host + `</g>
			</svg>
		</svg>`)
		return Render(src, Options{Width: 20, Height: 12})
	}
	direct, err := render(false)
	if err != nil {
		t.Fatalf("Render(direct transformed Marker host in nested SVG): %v", err)
	}
	instanced, err := render(true)
	if err != nil {
		t.Fatalf("Render(transformed symbol-instantiated Marker host in nested SVG): %v", err)
	}
	for y := 0; y < 12; y++ {
		for x := 0; x < 20; x++ {
			got := color.NRGBAModel.Convert(instanced.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(direct.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("direct/transformed-symbol marker output differs at (%d,%d): direct=%#v symbol=%#v", x, y, want, got)
			}
		}
	}
	inside := color.NRGBAModel.Convert(instanced.At(5, 5)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("transformed symbol marker inside nested viewport = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(instanced.At(8, 5)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("transformed symbol marker beyond nested viewport = %#v, want transparent", outside)
	}
}

// L157 — transforms on the <use> instance preserve the symbol's Marker viewport behavior.
func TestSymbolMarkerUseElementTransformRespectsNestedSVGViewport(t *testing.T) {
	render := func(useSymbol bool) (image.Image, error) {
		host := `<g transform="translate(1 1) scale(1.25)">
			<path d="M1 2 L1 2" fill="none" stroke="none"
				marker-end="url(#use-transform-symbol-marker)"/>
		</g>`
		if useSymbol {
			host = `<use href="#use-transform-symbol-host" x="0" y="0" width="8" height="4"
				transform="translate(1 1) scale(1.25)"/>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
			<defs>
				<symbol id="use-transform-symbol-host" viewBox="0 0 8 4">
					<path d="M1 2 L1 2" fill="none" stroke="none"
						marker-end="url(#use-transform-symbol-marker)"/>
				</symbol>
				<marker id="use-transform-symbol-marker" markerUnits="userSpaceOnUse"
					markerWidth="6" markerHeight="2" viewBox="0 0 6 2"
					preserveAspectRatio="none" refX="0" refY="0" orient="0">
					<rect width="6" height="2" fill="red"/>
				</marker>
			</defs>
			<svg x="2" y="1" width="6" height="6" overflow="hidden">` + host + `</svg>
		</svg>`)
		return Render(src, Options{Width: 20, Height: 12})
	}
	direct, err := render(false)
	if err != nil {
		t.Fatalf("Render(direct transformed Marker host in nested SVG): %v", err)
	}
	instanced, err := render(true)
	if err != nil {
		t.Fatalf("Render(symbol with transformed use element in nested SVG): %v", err)
	}
	for y := 0; y < 12; y++ {
		for x := 0; x < 20; x++ {
			got := color.NRGBAModel.Convert(instanced.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(direct.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("direct/use-transform symbol marker output differs at (%d,%d): direct=%#v symbol=%#v", x, y, want, got)
			}
		}
	}
	inside := color.NRGBAModel.Convert(instanced.At(5, 5)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("use-transform symbol marker inside nested viewport = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(instanced.At(8, 5)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("use-transform symbol marker beyond nested viewport = %#v, want transparent", outside)
	}
}

// L158 — symbol-instantiated Marker paint is clipped and masked at the use host.
func TestSymbolMarkerUseHostClipMaskComposeInNestedViewport(t *testing.T) {
	render := func(useSymbol bool) (image.Image, error) {
		host := `<g transform="translate(1 1) scale(1.25)"
			clip-path="url(#symbol-marker-host-clip)"
			mask="url(#symbol-marker-host-mask)">
			<path d="M1 2 L1 2" fill="none" stroke="none"
				marker-end="url(#symbol-marker-host-marker)"/>
		</g>`
		if useSymbol {
			host = `<use href="#symbol-marker-host" x="0" y="0" width="8" height="4"
				transform="translate(1 1) scale(1.25)"
				clip-path="url(#symbol-marker-host-clip)"
				mask="url(#symbol-marker-host-mask)"/>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
			<defs>
				<symbol id="symbol-marker-host" viewBox="0 0 8 4">
					<path d="M1 2 L1 2" fill="none" stroke="none"
						marker-end="url(#symbol-marker-host-marker)"/>
				</symbol>
				<clipPath id="symbol-marker-host-clip" clipPathUnits="userSpaceOnUse">
					<rect x="3" y="1" width="4" height="6"/>
				</clipPath>
				<mask id="symbol-marker-host-mask" maskUnits="userSpaceOnUse"
					maskContentUnits="userSpaceOnUse" x="5" y="1" width="4" height="6"
					mask-type="alpha">
					<rect x="5" y="1" width="4" height="6" fill="white"/>
				</mask>
				<marker id="symbol-marker-host-marker" markerUnits="userSpaceOnUse"
					markerWidth="6" markerHeight="2" viewBox="0 0 6 2"
					preserveAspectRatio="none" refX="0" refY="0" orient="0">
					<rect width="6" height="2" fill="red"/>
				</marker>
			</defs>
			<svg x="2" y="1" width="6" height="6" overflow="hidden">` + host + `</svg>
		</svg>`)
		return Render(src, Options{Width: 12, Height: 10})
	}
	direct, err := render(false)
	if err != nil {
		t.Fatalf("Render(direct Marker host with ClipPath and Mask): %v", err)
	}
	instanced, err := render(true)
	if err != nil {
		t.Fatalf("Render(symbol/use Marker host with ClipPath and Mask): %v", err)
	}
	for y := 0; y < 10; y++ {
		for x := 0; x < 12; x++ {
			got := color.NRGBAModel.Convert(instanced.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(direct.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("direct/symbol-use ClipPath+Mask output differs at (%d,%d): direct=%#v symbol-use=%#v", x, y, want, got)
			}
		}
	}
	inside := color.NRGBAModel.Convert(instanced.At(5, 5)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("symbol-use marker inside ClipPath and Mask intersection = %#v, want opaque red", inside)
	}
	maskExcluded := color.NRGBAModel.Convert(instanced.At(4, 5)).(color.NRGBA)
	if maskExcluded.A != 0 {
		t.Fatalf("symbol-use marker excluded by Mask = %#v, want transparent", maskExcluded)
	}
	clipExcluded := color.NRGBAModel.Convert(instanced.At(7, 5)).(color.NRGBA)
	if clipExcluded.A != 0 {
		t.Fatalf("symbol-use marker excluded by ClipPath = %#v, want transparent", clipExcluded)
	}
	viewportExcluded := color.NRGBAModel.Convert(instanced.At(8, 5)).(color.NRGBA)
	if viewportExcluded.A != 0 {
		t.Fatalf("symbol-use marker beyond nested viewport = %#v, want transparent", viewportExcluded)
	}
}

// L159 — non-zero-origin symbol viewBox keeps transformed use-host ClipPath/Mask coordinates stable.
func TestSymbolMarkerUseHostClipMaskWithNonZeroViewBox(t *testing.T) {
	render := func(useSymbol bool) (image.Image, error) {
		host := `<g transform="translate(1 1) scale(1.25)"
			clip-path="url(#symbol-marker-nonzero-clip)"
			mask="url(#symbol-marker-nonzero-mask)">
			<path d="M1 2 L1 2" fill="none" stroke="none"
				marker-end="url(#symbol-marker-nonzero-marker)"/>
		</g>`
		if useSymbol {
			host = `<use href="#symbol-marker-nonzero-host" x="0" y="0" width="8" height="4"
				transform="translate(1 1) scale(1.25)"
				clip-path="url(#symbol-marker-nonzero-clip)"
				mask="url(#symbol-marker-nonzero-mask)"/>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
			<defs>
				<symbol id="symbol-marker-nonzero-host" viewBox="10 20 8 4">
					<path d="M11 22 L11 22" fill="none" stroke="none"
						marker-end="url(#symbol-marker-nonzero-marker)"/>
				</symbol>
				<clipPath id="symbol-marker-nonzero-clip" clipPathUnits="userSpaceOnUse">
					<path d="M3 1 H7 V7 H3 Z"/>
				</clipPath>
				<mask id="symbol-marker-nonzero-mask" maskUnits="userSpaceOnUse"
					maskContentUnits="userSpaceOnUse" x="5" y="1" width="4" height="6"
					mask-type="alpha">
					<path d="M5 1 H9 V7 H5 Z" fill="white"/>
				</mask>
				<marker id="symbol-marker-nonzero-marker" markerUnits="userSpaceOnUse"
					markerWidth="6" markerHeight="2" viewBox="0 0 6 2"
					preserveAspectRatio="none" refX="0" refY="0" orient="0">
					<rect width="6" height="2" fill="red"/>
				</marker>
			</defs>
			<svg x="2" y="1" width="6" height="6" overflow="hidden">` + host + `</svg>
		</svg>`)
		return Render(src, Options{Width: 12, Height: 10})
	}
	direct, err := render(false)
	if err != nil {
		t.Fatalf("Render(direct Marker host with non-zero-origin symbol equivalent): %v", err)
	}
	instanced, err := render(true)
	if err != nil {
		t.Fatalf("Render(non-zero-origin symbol Marker host with ClipPath and Mask): %v", err)
	}
	for y := 0; y < 10; y++ {
		for x := 0; x < 12; x++ {
			got := color.NRGBAModel.Convert(instanced.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(direct.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("direct/non-zero-origin symbol output differs at (%d,%d): direct=%#v symbol=%#v", x, y, want, got)
			}
		}
	}
	inside := color.NRGBAModel.Convert(instanced.At(5, 5)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("non-zero-origin symbol marker inside ClipPath/Mask intersection = %#v, want opaque red", inside)
	}
	maskExcluded := color.NRGBAModel.Convert(instanced.At(4, 5)).(color.NRGBA)
	if maskExcluded.A != 0 {
		t.Fatalf("non-zero-origin symbol marker excluded by Mask = %#v, want transparent", maskExcluded)
	}
	clipExcluded := color.NRGBAModel.Convert(instanced.At(7, 5)).(color.NRGBA)
	if clipExcluded.A != 0 {
		t.Fatalf("non-zero-origin symbol marker excluded by ClipPath = %#v, want transparent", clipExcluded)
	}
	viewportExcluded := color.NRGBAModel.Convert(instanced.At(8, 5)).(color.NRGBA)
	if viewportExcluded.A != 0 {
		t.Fatalf("non-zero-origin symbol marker beyond nested viewport = %#v, want transparent", viewportExcluded)
	}
}

// L160 — non-uniform symbol viewport mapping and rotation preserve host clip/mask coordinates.
func TestSymbolMarkerUseHostClipMaskWithNonUniformViewportAndRotation(t *testing.T) {
	render := func(useSymbol bool) (image.Image, error) {
		host := `<g transform="translate(1 1) rotate(15)"
			clip-path="url(#symbol-marker-rotated-clip)"
			mask="url(#symbol-marker-rotated-mask)">
			<path d="M1.25 2 L1.25 2" fill="none" stroke="none"
				marker-end="url(#symbol-marker-rotated-marker)"/>
		</g>`
		if useSymbol {
			host = `<use href="#symbol-marker-rotated-host" x="0" y="0" width="10" height="4"
				transform="translate(1 1) rotate(15)"
				clip-path="url(#symbol-marker-rotated-clip)"
				mask="url(#symbol-marker-rotated-mask)"/>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="12">
			<defs>
				<symbol id="symbol-marker-rotated-host" viewBox="10 20 8 4">
					<path d="M11 22 L11 22" fill="none" stroke="none"
						marker-end="url(#symbol-marker-rotated-marker)"/>
				</symbol>
				<clipPath id="symbol-marker-rotated-clip" clipPathUnits="userSpaceOnUse">
					<path d="M3 1 H7 V9 H3 Z"/>
				</clipPath>
				<mask id="symbol-marker-rotated-mask" maskUnits="userSpaceOnUse"
					maskContentUnits="userSpaceOnUse" x="4" y="1" width="4" height="8"
					mask-type="alpha">
					<path d="M4 1 H8 V9 H4 Z" fill="white"/>
				</mask>
				<marker id="symbol-marker-rotated-marker" markerUnits="userSpaceOnUse"
					markerWidth="6" markerHeight="2" viewBox="0 0 6 2"
					preserveAspectRatio="none" refX="0" refY="0" orient="0">
					<rect width="6" height="2" fill="red"/>
				</marker>
			</defs>
			<svg x="2" y="1" width="6" height="8" overflow="hidden">` + host + `</svg>
		</svg>`)
		return Render(src, Options{Width: 14, Height: 12})
	}
	direct, err := render(false)
	if err != nil {
		t.Fatalf("Render(direct rotated Marker host): %v", err)
	}
	instanced, err := render(true)
	if err != nil {
		t.Fatalf("Render(non-uniform symbol viewport with rotated use host): %v", err)
	}
	for y := 0; y < 12; y++ {
		for x := 0; x < 14; x++ {
			got := color.NRGBAModel.Convert(instanced.At(x, y)).(color.NRGBA)
			want := color.NRGBAModel.Convert(direct.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("direct/non-uniform rotated symbol output differs at (%d,%d): direct=%#v symbol=%#v", x, y, want, got)
			}
		}
	}
	redPixels := 0
	for y := 0; y < 12; y++ {
		for x := 0; x < 14; x++ {
			pixel := color.NRGBAModel.Convert(instanced.At(x, y)).(color.NRGBA)
			if pixel.R > 240 && pixel.G < 20 && pixel.B < 20 && pixel.A > 240 {
				redPixels++
			}
		}
	}
	if redPixels == 0 {
		t.Fatal("rotated symbol Marker produced no fully opaque red pixels in the ClipPath/Mask intersection")
	}
	maskExcluded := color.NRGBAModel.Convert(instanced.At(3, 5)).(color.NRGBA)
	if maskExcluded.A != 0 {
		t.Fatalf("rotated symbol marker outside Mask = %#v, want transparent", maskExcluded)
	}
	clipExcluded := color.NRGBAModel.Convert(instanced.At(7, 5)).(color.NRGBA)
	if clipExcluded.A != 0 {
		t.Fatalf("rotated symbol marker outside ClipPath = %#v, want transparent", clipExcluded)
	}
	viewportExcluded := color.NRGBAModel.Convert(instanced.At(8, 5)).(color.NRGBA)
	if viewportExcluded.A != 0 {
		t.Fatalf("rotated symbol marker beyond nested viewport = %#v, want transparent", viewportExcluded)
	}
}

// L161 — CSS cascade on a symbol-instantiating use host applies ClipPath and Mask to Marker paint.
func TestSymbolMarkerUseHostClipMaskCSSCascade(t *testing.T) {
	tests := []struct {
		name, stylesheet, inlineStyle string
		insideX int
		outsideX int
	}{
		{
			name: "stylesheet rules apply to use host",
			stylesheet: ".host { clip-path: url(#css-host-clip-a); mask: url(#css-host-mask-a); }",
			insideX: 5, outsideX: 3,
		},
		{
			name: "inline style overrides stylesheet clip and mask",
			stylesheet: ".host { clip-path: url(#css-host-clip-a); mask: url(#css-host-mask-a); }",
			inlineStyle: "clip-path: url(#css-host-clip-b); mask: url(#css-host-mask-b)",
			insideX: 7, outsideX: 5,
		},
		{
			name: "important stylesheet declarations override inline normal",
			stylesheet: ".host { clip-path: url(#css-host-clip-b) !important; mask: url(#css-host-mask-b) !important; }",
			inlineStyle: "clip-path: url(#css-host-clip-a); mask: url(#css-host-mask-a)",
			insideX: 7, outsideX: 5,
		},
		{
			name: "inline important overrides stylesheet important",
			stylesheet: ".host { clip-path: url(#css-host-clip-a) !important; mask: url(#css-host-mask-a) !important; }",
			inlineStyle: "clip-path: url(#css-host-clip-b) !important; mask: url(#css-host-mask-b) !important",
			insideX: 7, outsideX: 5,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			render := func(useSymbol bool) (image.Image, error) {
				host := `<g class="host" style="` + tt.inlineStyle + `">
					<path d="M3 3 L3 3" fill="none" stroke="none"
						marker-end="url(#css-host-marker)"/>
				</g>`
				if useSymbol {
					host = `<use class="host" style="` + tt.inlineStyle + `"
						href="#css-host-symbol" x="0" y="0" width="8" height="4"/>`
				}
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
					<style>` + tt.stylesheet + `</style>
					<defs>
						<symbol id="css-host-symbol" viewBox="0 0 8 4">
							<path d="M3 3 L3 3" fill="none" stroke="none"
								marker-end="url(#css-host-marker)"/>
						</symbol>
						<clipPath id="css-host-clip-a" clipPathUnits="userSpaceOnUse">
							<rect x="4" y="0" width="4" height="6"/>
						</clipPath>
						<clipPath id="css-host-clip-b" clipPathUnits="userSpaceOnUse">
							<rect x="6" y="0" width="4" height="6"/>
						</clipPath>
						<mask id="css-host-mask-a" maskUnits="userSpaceOnUse"
							maskContentUnits="userSpaceOnUse" x="5" y="0" width="4" height="6"
							mask-type="alpha">
							<rect x="5" y="0" width="4" height="6" fill="white"/>
						</mask>
						<mask id="css-host-mask-b" maskUnits="userSpaceOnUse"
							maskContentUnits="userSpaceOnUse" x="7" y="0" width="4" height="6"
							mask-type="alpha">
							<rect x="7" y="0" width="4" height="6" fill="white"/>
						</mask>
						<marker id="css-host-marker" markerUnits="userSpaceOnUse"
							markerWidth="6" markerHeight="2" viewBox="0 0 6 2"
							preserveAspectRatio="none" refX="0" refY="0" orient="0">
							<rect width="6" height="2" fill="red"/>
						</marker>
					</defs>` + host + `
				</svg>`)
				return Render(src, Options{Width: 12, Height: 6})
			}
			direct, err := render(false)
			if err != nil {
				t.Fatalf("Render(direct CSS Marker host): %v", err)
			}
			instanced, err := render(true)
			if err != nil {
				t.Fatalf("Render(symbol/use CSS Marker host): %v", err)
			}
			for y := 0; y < 6; y++ {
				for x := 0; x < 12; x++ {
					got := color.NRGBAModel.Convert(instanced.At(x, y)).(color.NRGBA)
					want := color.NRGBAModel.Convert(direct.At(x, y)).(color.NRGBA)
					if got != want {
						t.Fatalf("direct/use CSS Marker output differs at (%d,%d): direct=%#v use=%#v", x, y, want, got)
					}
				}
			}
			inside := color.NRGBAModel.Convert(instanced.At(tt.insideX, 3)).(color.NRGBA)
			if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
				t.Fatalf("CSS Marker pixel at expected ClipPath/Mask intersection x=%d = %#v, want opaque red", tt.insideX, inside)
			}
			outside := color.NRGBAModel.Convert(instanced.At(tt.outsideX, 3)).(color.NRGBA)
			if outside.A != 0 {
				t.Fatalf("CSS Marker pixel excluded at x=%d = %#v, want transparent", tt.outsideX, outside)
			}
		})
	}
}

// L162 — CSS-wide keywords resolve host ClipPath and Mask independently on symbol use instances.
func TestSymbolMarkerUseHostClipMaskCSSWideKeywords(t *testing.T) {
	tests := []struct {
		name, hostStyle, parentStyle string
		insideX, outsideX int
	}{
		{
			name: "initial removes ClipPath while retaining Mask",
			hostStyle: "clip-path: initial; mask: url(#css-wide-mask-a)",
			insideX: 5, outsideX: 4,
		},
		{
			name: "unset removes non-inherited Mask while retaining ClipPath",
			hostStyle: "clip-path: url(#css-wide-clip-a); mask: unset",
			insideX: 4, outsideX: 3,
		},
		{
			name: "inherit resolves parent ClipPath and Mask",
			hostStyle: "clip-path: inherit; mask: inherit",
			parentStyle: "clip-path: url(#css-wide-clip-b); mask: url(#css-wide-mask-b)",
			insideX: 7, outsideX: 6,
		},
		{
			name: "revert returns both properties to cascade origin defaults",
			hostStyle: "clip-path: revert; mask: revert",
			insideX: 3, outsideX: 10,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			render := func(useSymbol bool) (image.Image, error) {
				host := `<g style="` + tt.hostStyle + `">
					<path d="M3 3 L3 3" fill="none" stroke="none"
						marker-end="url(#css-wide-marker)"/>
				</g>`
				if useSymbol {
					host = `<use href="#css-wide-symbol" x="0" y="0" width="8" height="4"
						style="` + tt.hostStyle + `"/>`
				}
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
					<defs>
						<symbol id="css-wide-symbol" viewBox="0 0 8 4">
							<path d="M3 3 L3 3" fill="none" stroke="none"
								marker-end="url(#css-wide-marker)"/>
						</symbol>
						<clipPath id="css-wide-clip-a" clipPathUnits="userSpaceOnUse">
							<rect x="4" y="0" width="4" height="6"/>
						</clipPath>
						<clipPath id="css-wide-clip-b" clipPathUnits="userSpaceOnUse">
							<rect x="6" y="0" width="4" height="6"/>
						</clipPath>
						<mask id="css-wide-mask-a" maskUnits="userSpaceOnUse"
							maskContentUnits="userSpaceOnUse" x="5" y="0" width="4" height="6"
							mask-type="alpha">
							<rect x="5" y="0" width="4" height="6" fill="white"/>
						</mask>
						<mask id="css-wide-mask-b" maskUnits="userSpaceOnUse"
							maskContentUnits="userSpaceOnUse" x="7" y="0" width="4" height="6"
							mask-type="alpha">
							<rect x="7" y="0" width="4" height="6" fill="white"/>
						</mask>
						<marker id="css-wide-marker" markerUnits="userSpaceOnUse"
							markerWidth="6" markerHeight="2" viewBox="0 0 6 2"
							preserveAspectRatio="none" refX="0" refY="0" orient="0">
							<rect width="6" height="2" fill="red"/>
						</marker>
					</defs>
					<g style="` + tt.parentStyle + `">` + host + `</g>
				</svg>`)
				return Render(src, Options{Width: 12, Height: 6})
			}
			direct, err := render(false)
			if err != nil {
				t.Fatalf("Render(direct CSS-wide Marker host): %v", err)
			}
			instanced, err := render(true)
			if err != nil {
				t.Fatalf("Render(symbol/use CSS-wide Marker host): %v", err)
			}
			for y := 0; y < 6; y++ {
				for x := 0; x < 12; x++ {
					got := color.NRGBAModel.Convert(instanced.At(x, y)).(color.NRGBA)
					want := color.NRGBAModel.Convert(direct.At(x, y)).(color.NRGBA)
					if got != want {
						t.Fatalf("direct/use CSS-wide Marker output differs at (%d,%d): direct=%#v use=%#v", x, y, want, got)
					}
				}
			}
			inside := color.NRGBAModel.Convert(instanced.At(tt.insideX, 3)).(color.NRGBA)
			if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
				t.Fatalf("CSS-wide Marker retained pixel at x=%d = %#v, want opaque red", tt.insideX, inside)
			}
			outside := color.NRGBAModel.Convert(instanced.At(tt.outsideX, 3)).(color.NRGBA)
			if outside.A != 0 {
				t.Fatalf("CSS-wide Marker excluded pixel at x=%d = %#v, want transparent", tt.outsideX, outside)
			}
		})
	}
}

// L163 — CSS custom properties resolve host ClipPath/Mask values for symbol use Marker paint.
func TestSymbolMarkerUseHostClipMaskCSSVariables(t *testing.T) {
	tests := []struct {
		name, parentStyle, hostStyle string
		insideX, outsideX int
	}{
		{
			name: "ancestor custom properties feed host effects",
			parentStyle: "--marker-clip: url(#css-var-clip-a); --marker-mask: url(#css-var-mask-a)",
			insideX: 5, outsideX: 4,
		},
		{
			name: "use host custom properties override inherited variables",
			parentStyle: "--marker-clip: url(#css-var-clip-a); --marker-mask: url(#css-var-mask-a)",
			hostStyle: "--marker-clip: url(#css-var-clip-b); --marker-mask: url(#css-var-mask-b)",
			insideX: 7, outsideX: 5,
		},
		{
			name: "missing custom properties use URL fallbacks",
			insideX: 5, outsideX: 4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			render := func(useSymbol bool) (image.Image, error) {
				host := `<g class="css-var-host" style="` + tt.hostStyle + `">
					<path d="M3 3 L3 3" fill="none" stroke="none"
						marker-end="url(#css-var-marker)"/>
				</g>`
				if useSymbol {
					host = `<use class="css-var-host" style="` + tt.hostStyle + `"
						href="#css-var-symbol" x="0" y="0" width="8" height="4"/>`
				}
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
					<style>
						.css-var-host {
							clip-path: var(--marker-clip, url(#css-var-clip-a));
							mask: var(--marker-mask, url(#css-var-mask-a));
						}
					</style>
					<defs>
						<symbol id="css-var-symbol" viewBox="0 0 8 4">
							<path d="M3 3 L3 3" fill="none" stroke="none"
								marker-end="url(#css-var-marker)"/>
						</symbol>
						<clipPath id="css-var-clip-a" clipPathUnits="userSpaceOnUse">
							<rect x="4" y="0" width="4" height="6"/>
						</clipPath>
						<clipPath id="css-var-clip-b" clipPathUnits="userSpaceOnUse">
							<rect x="6" y="0" width="4" height="6"/>
						</clipPath>
						<mask id="css-var-mask-a" maskUnits="userSpaceOnUse"
							maskContentUnits="userSpaceOnUse" x="5" y="0" width="4" height="6"
							mask-type="alpha">
							<rect x="5" y="0" width="4" height="6" fill="white"/>
						</mask>
						<mask id="css-var-mask-b" maskUnits="userSpaceOnUse"
							maskContentUnits="userSpaceOnUse" x="7" y="0" width="4" height="6"
							mask-type="alpha">
							<rect x="7" y="0" width="4" height="6" fill="white"/>
						</mask>
						<marker id="css-var-marker" markerUnits="userSpaceOnUse"
							markerWidth="6" markerHeight="2" viewBox="0 0 6 2"
							preserveAspectRatio="none" refX="0" refY="0" orient="0">
							<rect width="6" height="2" fill="red"/>
						</marker>
					</defs>
					<g style="` + tt.parentStyle + `">` + host + `</g>
				</svg>`)
				return Render(src, Options{Width: 12, Height: 6})
			}
			direct, err := render(false)
			if err != nil {
				t.Fatalf("Render(direct CSS-variable Marker host): %v", err)
			}
			instanced, err := render(true)
			if err != nil {
				t.Fatalf("Render(symbol/use CSS-variable Marker host): %v", err)
			}
			for y := 0; y < 6; y++ {
				for x := 0; x < 12; x++ {
					got := color.NRGBAModel.Convert(instanced.At(x, y)).(color.NRGBA)
					want := color.NRGBAModel.Convert(direct.At(x, y)).(color.NRGBA)
					if got != want {
						t.Fatalf("direct/use CSS-variable Marker output differs at (%d,%d): direct=%#v use=%#v", x, y, want, got)
					}
				}
			}
			inside := color.NRGBAModel.Convert(instanced.At(tt.insideX, 3)).(color.NRGBA)
			if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
				t.Fatalf("CSS-variable Marker retained pixel at x=%d = %#v, want opaque red", tt.insideX, inside)
			}
			outside := color.NRGBAModel.Convert(instanced.At(tt.outsideX, 3)).(color.NRGBA)
			if outside.A != 0 {
				t.Fatalf("CSS-variable Marker excluded pixel at x=%d = %#v, want transparent", tt.outsideX, outside)
			}
		})
	}
}


// L490 — zero-length marker directions stay within their subpath and wrap only at a closed seam.
func TestMarkerOrientationZeroLengthDirectionsStayWithinSubpathAndWrapClosedSeams(t *testing.T) {
	tests := []struct {
		name string
		points []pathPoint
		incoming []pathPoint
		outgoing []pathPoint
		index int
		closed bool
		position int
		want float64
	}{
		{
			name: "fully degenerate open subpath uses positive X instead of borrowing next moveto",
			points: []pathPoint{{2, 2}, {2, 2}},
			incoming: []pathPoint{{}, {}},
			outgoing: []pathPoint{{}, {}},
			index: 1,
			position: 1,
			want: 0,
		},
		{
			name: "following open subpath uses its own outgoing direction",
			points: []pathPoint{{8, 2}, {8, 8}},
			incoming: []pathPoint{{}, {0, 6}},
			outgoing: []pathPoint{{0, 6}, {}},
			index: 0,
			position: 1,
			want: 90,
		},
		{
			name: "closed seam skips repeated leading and trailing zero-length segments",
			points: []pathPoint{{2, 2}, {2, 2}, {8, 2}, {2, 2}, {2, 2}},
			incoming: []pathPoint{{}, {}, {6, 0}, {-6, 0}, {}},
			outgoing: []pathPoint{{}, {}, {6, 0}, {}, {}},
			index: 0,
			closed: true,
			position: 0,
			want: 180,
		},
		{
			name: "closed seam end marker wraps to the same subpath outgoing direction",
			points: []pathPoint{{2, 2}, {2, 2}, {8, 2}, {2, 2}, {2, 2}},
			incoming: []pathPoint{{}, {}, {6, 0}, {-6, 0}, {}},
			outgoing: []pathPoint{{}, {}, {6, 0}, {}, {}},
			index: 4,
			closed: true,
			position: 2,
			want: 180,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := markerOrientation("auto", tt.points, tt.incoming, tt.outgoing, tt.index, tt.closed, tt.position)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("markerOrientation(auto) = %v degrees, want %v", got, tt.want)
			}
		})
	}
}


// L491 — parser-generated tangent metadata for zero-length and degenerate curve segments.
func TestMarkerOrientationUsesParserCurveTangentsAcrossZeroLengthSegments(t *testing.T) {
	tests := []struct {
		name string
		path string
		vertex int
		want float64
	}{
		{
			name: "zero-length cubic at open-subpath start inherits following line",
			path: "M0 0 C0 0 0 0 0 0 L0 10",
			vertex: 1,
			want: 90,
		},
		{
			name: "zero-length quadratic at open-subpath start inherits following line",
			path: "M0 0 Q0 0 0 0 L10 0",
			vertex: 1,
			want: 0,
		},
		{
			name: "interior zero-length cubic inherits preceding and following segments",
			path: "M0 0 L10 0 C10 0 10 0 10 0 L10 10",
			vertex: 2,
			want: 45,
		},
		{
			name: "coincident cubic control points fall back to endpoint direction",
			path: "M0 0 C0 0 0 0 0 10",
			vertex: 1,
			want: 90,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := parsePath(tt.path)
			if err != nil {
				t.Fatalf("parsePath(%q) error = %v", tt.path, err)
			}
			if len(paths) != 1 {
				t.Fatalf("parsePath(%q) returned %d subpaths, want 1", tt.path, len(paths))
			}
			subpath := paths[0]
			if tt.vertex < 0 || tt.vertex >= len(subpath.vertices) {
				t.Fatalf("vertex index %d outside parsed vertices %#v", tt.vertex, subpath.vertices)
			}
			got := markerOrientation("auto", subpath.vertices, subpath.incoming, subpath.outgoing, tt.vertex, subpath.closed, 1)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("marker orientation = %v degrees, want %v; incoming=%#v outgoing=%#v", got, tt.want, subpath.incoming, subpath.outgoing)
			}
		})
	}
}


// L492 — zero-radius arcs retain line tangents; coincident-endpoint arcs are omitted.
func TestMarkerOrientationArcDegeneraciesFollowSVGPathRules(t *testing.T) {
	tests := []struct {
		name string
		path string
		want float64
	}{
		{
			name: "zero rx becomes a vertical line",
			path: "M0 0 A0 5 0 0 1 0 10",
			want: 90,
		},
		{
			name: "zero ry becomes a horizontal line",
			path: "M0 0 A5 0 0 0 1 10 0",
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := parsePath(tt.path)
			if err != nil {
				t.Fatalf("parsePath(%q) error = %v", tt.path, err)
			}
			if len(paths) != 1 || len(paths[0].vertices) != 2 {
				t.Fatalf("parsed arc geometry = %#v, want one two-vertex line subpath", paths)
			}
			subpath := paths[0]
			got := markerOrientation("auto", subpath.vertices, subpath.incoming, subpath.outgoing, 1, subpath.closed, 2)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("arc marker orientation = %v degrees, want %v; incoming=%#v outgoing=%#v", got, tt.want, subpath.incoming, subpath.outgoing)
			}
		})
	}

	t.Run("coincident endpoint arc contributes no marker vertex", func(t *testing.T) {
		paths, err := parsePath("M0 0 L10 0 A5 5 0 0 1 10 0 L10 10")
		if err != nil {
			t.Fatalf("parsePath(coincident endpoint arc) error = %v", err)
		}
		if len(paths) != 1 {
			t.Fatalf("parsed subpaths = %d, want 1", len(paths))
		}
		vertices := paths[0].vertices
		want := []pathPoint{{0, 0}, {10, 0}, {10, 10}}
		if len(vertices) != len(want) {
			t.Fatalf("vertices = %#v, want %#v; coincident-endpoint arc must be omitted", vertices, want)
		}
		for i := range want {
			if vertices[i] != want[i] {
				t.Fatalf("vertex %d = %#v, want %#v", i, vertices[i], want[i])
			}
		}
	})
}


// L494 — arc endpoint derivatives remain stable on both sides of the semicircle boundary and across scale.
func TestArcMarkerTangentsRemainStableNearSemicircleAcrossScales(t *testing.T) {
	ellipsePoint := func(rx, ry, rotation, theta float64) pathPoint {
		phi, angle := rotation*math.Pi/180, theta*math.Pi/180
		x, y := rx*math.Cos(angle), ry*math.Sin(angle)
		return pathPoint{
			x: math.Cos(phi)*x - math.Sin(phi)*y,
			y: math.Sin(phi)*x + math.Cos(phi)*y,
		}
	}
	ellipseTangent := func(rx, ry, rotation, theta float64, sweep bool) pathPoint {
		phi, angle := rotation*math.Pi/180, theta*math.Pi/180
		x, y := -rx*math.Sin(angle), ry*math.Cos(angle)
		sign := 1.0
		if !sweep {
			sign = -1
		}
		return pathPoint{
			x: sign * (math.Cos(phi)*x - math.Sin(phi)*y),
			y: sign * (math.Sin(phi)*x + math.Cos(phi)*y),
		}
	}
	assertSameDirection := func(t *testing.T, label string, got, want pathPoint) {
		t.Helper()
		gotLength, wantLength := math.Hypot(got.x, got.y), math.Hypot(want.x, want.y)
		if gotLength == 0 || wantLength == 0 ||
			math.IsNaN(gotLength) || math.IsInf(gotLength, 0) ||
			math.IsNaN(wantLength) || math.IsInf(wantLength, 0) {
			t.Fatalf("%s tangent has invalid magnitude: got=%#v want=%#v", label, got, want)
		}
		cross := (got.x/gotLength)*(want.y/wantLength) - (got.y/gotLength)*(want.x/wantLength)
		dot := (got.x/gotLength)*(want.x/wantLength) + (got.y/gotLength)*(want.y/wantLength)
		if math.Abs(cross) > 1e-8 || dot < 1-1e-8 {
			t.Errorf("%s tangent direction mismatch: got=%#v want=%#v (cross=%g dot=%g)", label, got, want, cross, dot)
		}
	}

	tests := []struct {
		name string
		endAngle float64
		largeArc bool
		sweep bool
	}{
		{name: "just below 180 degrees positive small sweep", endAngle: 199.999, largeArc: false, sweep: true},
		{name: "just above 180 degrees positive large sweep", endAngle: 200.001, largeArc: true, sweep: true},
		{name: "just below 180 degrees reverse large sweep", endAngle: 199.999, largeArc: true, sweep: false},
		{name: "just above 180 degrees reverse small sweep", endAngle: 200.001, largeArc: false, sweep: false},
	}
	for _, scale := range []float64{1e-150, 1, 1e150} {
		for _, tc := range tests {
			t.Run(tc.name+"/scale="+fmt.Sprintf("%g", scale), func(t *testing.T) {
				const rotation, startAngle = 31.0, 20.0
				rx, ry := 12*scale, 5*scale
				start := ellipsePoint(rx, ry, rotation, startAngle)
				end := ellipsePoint(rx, ry, rotation, tc.endAngle)
				out, in := arcEndpointTangents(start, end, rx, ry, rotation, tc.largeArc, tc.sweep)
				assertSameDirection(t, "start", out, ellipseTangent(rx, ry, rotation, startAngle, tc.sweep))
				assertSameDirection(t, "end", in, ellipseTangent(rx, ry, rotation, tc.endAngle, tc.sweep))
			})
		}
	}
}


// L495 — highly eccentric ellipses retain finite endpoint directions near their extrema.
func TestArcMarkerTangentsRemainStableForHighlyEccentricEllipses(t *testing.T) {
	ellipsePoint := func(rx, ry, rotation, theta float64) pathPoint {
		phi, angle := rotation*math.Pi/180, theta*math.Pi/180
		x, y := rx*math.Cos(angle), ry*math.Sin(angle)
		return pathPoint{
			x: math.Cos(phi)*x - math.Sin(phi)*y,
			y: math.Sin(phi)*x + math.Cos(phi)*y,
		}
	}
	ellipseTangent := func(rx, ry, rotation, theta float64) pathPoint {
		phi, angle := rotation*math.Pi/180, theta*math.Pi/180
		x, y := -rx*math.Sin(angle), ry*math.Cos(angle)
		return pathPoint{
			x: math.Cos(phi)*x - math.Sin(phi)*y,
			y: math.Sin(phi)*x + math.Cos(phi)*y,
		}
	}
	assertDirection := func(t *testing.T, label string, got, want pathPoint) {
		t.Helper()
		gl, wl := math.Hypot(got.x, got.y), math.Hypot(want.x, want.y)
		if gl == 0 || wl == 0 || math.IsNaN(gl) || math.IsInf(gl, 0) || math.IsNaN(wl) || math.IsInf(wl, 0) {
			t.Fatalf("%s has invalid tangent: got=%#v want=%#v", label, got, want)
		}
		cross := (got.x/gl)*(want.y/wl) - (got.y/gl)*(want.x/wl)
		dot := (got.x/gl)*(want.x/wl) + (got.y/gl)*(want.y/wl)
		if math.Abs(cross) > 1e-7 || dot < 1-1e-7 {
			t.Errorf("%s direction mismatch: got=%#v want=%#v (cross=%g dot=%g)", label, got, want, cross, dot)
		}
	}

	tests := []struct {
		name string
		rx, ry float64
		startAngle, endAngle float64
		rotation float64
	}{
		// Keep the rotated fixtures within float64's coordinate resolution:
		// with a 1e12 axis ratio, the minor-axis displacement after rotation
		// is smaller than the ULP of the major-axis world coordinates, so the
		// rounded endpoints no longer encode the analytic ellipse tangent.
		{name: "wide major axis near x extrema", rx: 1e6, ry: 1e3, startAngle: 0.0001, endAngle: 89.9999, rotation: 37},
		{name: "wide major axis near opposite x extrema", rx: 1e6, ry: 1e3, startAngle: 90.0001, endAngle: 179.9999, rotation: 37},
		// Rotated 1e9 axis ratios need angles whose minor-axis displacement
		// exceeds the major-axis coordinate ULP; tighter angles are not
		// representable in float64 and cannot encode the analytic tangent.
		{name: "wide major axis ratio 1e9", rx: 1e6, ry: 1e-3, startAngle: 0.01, endAngle: 89.9999, rotation: 37},
		{name: "wide major axis ratio 1e9 opposite extrema", rx: 1e6, ry: 1e-3, startAngle: 90.0001, endAngle: 179.99, rotation: 37},
		{name: "tall major axis near y extrema", rx: 1e3, ry: 1e6, startAngle: 0.0001, endAngle: 89.9999, rotation: 123},
		{name: "tall major axis near opposite y extrema", rx: 1e3, ry: 1e6, startAngle: 90.0001, endAngle: 179.9999, rotation: 123},
		{name: "tall major axis ratio 1e-9", rx: 1e-3, ry: 1e6, startAngle: 0.0001, endAngle: 89.99, rotation: 123},
		{name: "tall major axis ratio 1e-9 opposite extrema", rx: 1e-3, ry: 1e6, startAngle: 90.01, endAngle: 179.99, rotation: 123},
		// The full 1e12 ratio remains covered without rotation, where the
		// tiny axis is not destroyed by cancellation of large world values.
		{name: "extreme wide ratio without rotation", rx: 1e6, ry: 1e-6, startAngle: 0.0001, endAngle: 89.9999, rotation: 0},
		{name: "extreme tall ratio without rotation", rx: 1e-6, ry: 1e6, startAngle: 0.0001, endAngle: 89.9999, rotation: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			start := ellipsePoint(tc.rx, tc.ry, tc.rotation, tc.startAngle)
			end := ellipsePoint(tc.rx, tc.ry, tc.rotation, tc.endAngle)
			out, in := arcEndpointTangents(start, end, tc.rx, tc.ry, tc.rotation, false, true)
			assertDirection(t, "start", out, ellipseTangent(tc.rx, tc.ry, tc.rotation, tc.startAngle))
			assertDirection(t, "end", in, ellipseTangent(tc.rx, tc.ry, tc.rotation, tc.endAngle))
		})
	}
}


// L496 — arc tangent geometry stays finite across automatic radii-correction feasibility.
func TestArcMarkerTangentsRemainFiniteAcrossRadiiCorrectionBoundary(t *testing.T) {
	const rx, ry, rotation = 10.0, 2.5, 37.0
	phi := rotation * math.Pi / 180
	rotate := func(p pathPoint) pathPoint {
		return pathPoint{
			x: math.Cos(phi)*p.x - math.Sin(phi)*p.y,
			y: math.Sin(phi)*p.x + math.Cos(phi)*p.y,
		}
	}
	tests := []struct {
		name string
		halfChord float64
	}{
		{name: "just below nominal diameter", halfChord: 9.999999},
		{name: "exact nominal diameter", halfChord: 10},
		{name: "just above nominal diameter triggers correction", halfChord: 10.000001},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			start := rotate(pathPoint{x: -tc.halfChord})
			end := rotate(pathPoint{x: tc.halfChord})
			for _, sweep := range []bool{false, true} {
				out, in := arcEndpointTangents(start, end, rx, ry, rotation, false, sweep)
				for label, tangent := range map[string]pathPoint{"start": out, "end": in} {
					length := math.Hypot(tangent.x, tangent.y)
					if length == 0 || math.IsNaN(length) || math.IsInf(length, 0) {
						t.Errorf("sweep=%v %s tangent is invalid: %#v", sweep, label, tangent)
					}
				}
				if !finitePathPoint(out) || !finitePathPoint(in) {
					t.Errorf("sweep=%v returned non-finite tangents: %#v %#v", sweep, out, in)
				}
			}
		})
	}
}


// L497 — rotated endpoint chords with two local components keep corrected arc tangents finite.
func TestArcMarkerTangentsRemainFiniteForRotatedCorrectionComponents(t *testing.T) {
	const rotation = 41.0
	phi := rotation * math.Pi / 180
	rotate := func(x, y float64) pathPoint {
		return pathPoint{x: math.Cos(phi)*x - math.Sin(phi)*y, y: math.Sin(phi)*x + math.Cos(phi)*y}
	}
	tests := []struct {
		name string
		rx, ry float64
		xRatio, yRatio float64
	}{
		{name: "balanced components above boundary", rx: 10, ry: 2, xRatio: 0.800001, yRatio: 0.600001},
		{name: "x component dominates", rx: 1e120, ry: 1e-120, xRatio: 1.000001, yRatio: 1e-6},
		{name: "y component dominates", rx: 1e-120, ry: 1e120, xRatio: 1e-6, yRatio: 1.000001},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			xp, yp := tc.rx*tc.xRatio, tc.ry*tc.yRatio
			mid := rotate(xp, yp)
			start := pathPoint{x: -mid.x, y: -mid.y}
			end := pathPoint{x: mid.x, y: mid.y}
			for _, sweep := range []bool{false, true} {
				out, in := arcEndpointTangents(start, end, tc.rx, tc.ry, rotation, false, sweep)
				for label, tangent := range map[string]pathPoint{"start": out, "end": in} {
					length := math.Hypot(tangent.x, tangent.y)
					if length == 0 || math.IsNaN(length) || math.IsInf(length, 0) {
						t.Errorf("sweep=%v %s tangent invalid: %#v", sweep, label, tangent)
					}
				}
			}
		})
	}
}


// L498 — normalized minor radii may underflow even when diameter tangents remain defined.
func TestArcMarkerTangentsSurviveExtremeEccentricScaling(t *testing.T) {
	tests := []struct {
		name string
		start, end pathPoint
		rx, ry float64
		wantSweep pathPoint
	}{
		{
			name: "minor x radius underflows after normalization",
			start: pathPoint{x: 0, y: -1e300}, end: pathPoint{x: 0, y: 1e300},
			rx: 1e-300, ry: 1e300, wantSweep: pathPoint{x: 1},
		},
		{
			name: "minor y radius underflows after normalization",
			start: pathPoint{x: -1e300, y: 0}, end: pathPoint{x: 1e300, y: 0},
			rx: 1e300, ry: 1e-300, wantSweep: pathPoint{y: -1},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, sweep := range []bool{false, true} {
				start, end := arcEndpointTangents(tc.start, tc.end, tc.rx, tc.ry, 0, false, sweep)
				want := tc.wantSweep
				if !sweep {
					want.x, want.y = -want.x, -want.y
				}
				for label, got := range map[string]pathPoint{"start": start, "end": end} {
					length := math.Hypot(got.x, got.y)
					if math.Abs(length-1) > 1e-12 {
						t.Errorf("sweep=%v %s tangent length = %g, want unit tangent; got %#v", sweep, label, length, got)
					}
				}
				if start.x*want.x+start.y*want.y < 1-1e-12 {
					t.Errorf("sweep=%v start tangent = %#v, want direction %#v", sweep, start, want)
				}
				if end.x*want.x+end.y*want.y > -1+1e-12 {
					t.Errorf("sweep=%v end tangent = %#v, want opposite direction %#v", sweep, end, want)
				}
			}
		})
	}
}


// L499 — near-diameter chords retain tangent directions when the minor
// normalized radius underflows during common-scale normalization.
func TestArcMarkerTangentsSurviveNearDiameterExtremeEccentricity(t *testing.T) {
	tests := []struct {
		name string
		start, end pathPoint
		rx, ry float64
	}{
		{
			name: "short x axis with nonzero x chord",
			start: pathPoint{x: -5e-301, y: -8e299}, end: pathPoint{x: 5e-301, y: 8e299},
			rx: 1e-300, ry: 1e300,
		},
		{
			name: "short y axis with nonzero y chord",
			start: pathPoint{x: -8e299, y: -5e-301}, end: pathPoint{x: 8e299, y: 5e-301},
			rx: 1e300, ry: 1e-300,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, largeArc := range []bool{false, true} {
				for _, sweep := range []bool{false, true} {
					start, end := arcEndpointTangents(tc.start, tc.end, tc.rx, tc.ry, 0, largeArc, sweep)
					for label, got := range map[string]pathPoint{"start": start, "end": end} {
						length := math.Hypot(got.x, got.y)
						if length == 0 || math.IsNaN(length) || math.IsInf(length, 0) {
							t.Errorf("largeArc=%v sweep=%v %s tangent invalid: %#v", largeArc, sweep, label, got)
						}
					}
				}
			}
		})
	}
}


// L500 — independently derive ellipse endpoint derivatives from unit-circle
// center geometry and compare directions, not only finiteness.
func TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle(t *testing.T) {
	tests := []struct {
		name string
		rx, ry float64
		xRatio, yRatio float64
		rotation float64
	}{
		{name: "minor x axis", rx: 1e-300, ry: 1e300, xRatio: 0.5, yRatio: 0.8, rotation: 0},
		{name: "minor y axis", rx: 1e300, ry: 1e-300, xRatio: 0.8, yRatio: 0.5, rotation: 0},
		{name: "rotated near-diameter ellipse", rx: 1000, ry: 500, xRatio: 0.6, yRatio: 0.799999999999, rotation: 37},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			phi := tc.rotation * math.Pi / 180
			c, s := math.Cos(phi), math.Sin(phi)
			localX, localY := tc.rx*tc.xRatio, tc.ry*tc.yRatio
			mid := pathPoint{x: c*localX - s*localY, y: s*localX + c*localY}
			startPoint := pathPoint{x: -mid.x, y: -mid.y}
			endPoint := pathPoint{x: mid.x, y: mid.y}

			// Independent unit-circle center construction. For a chord whose
			// half-vector is (u,v), the center offset magnitude is sqrt(1-u²-v²).
			centerMagnitude := math.Sqrt(1 - tc.xRatio*tc.xRatio - tc.yRatio*tc.yRatio)
			for _, largeArc := range []bool{false, true} {
				for _, sweep := range []bool{false, true} {
					centerSign := 1.0
					if largeArc == sweep {
						centerSign = -1
					}
					// The fixture's start-to-end half-chord is
					// (-xRatio,-yRatio), matching halfDifference(start,end).
					chordX, chordY := -tc.xRatio, -tc.yRatio
					cx := centerSign * chordY * centerMagnitude
					cy := -centerSign * chordX * centerMagnitude
					startCos, startSin := chordX-cx, chordY-cy
					endCos, endSin := -chordX-cx, -chordY-cy
					oracle := func(cosTheta, sinTheta float64) pathPoint {
						tx, ty := -tc.rx*sinTheta, tc.ry*cosTheta
						mag := math.Max(math.Abs(tx), math.Abs(ty))
						tx, ty = tx/mag, ty/mag
						if !sweep {
							tx, ty = -tx, -ty
						}
						return pathPoint{x: c*tx - s*ty, y: s*tx + c*ty}
					}
					wantStart, wantEnd := oracle(startCos, startSin), oracle(endCos, endSin)
					gotStart, gotEnd := arcEndpointTangents(startPoint, endPoint, tc.rx, tc.ry, tc.rotation, largeArc, sweep)
					for label, pair := range map[string][2]pathPoint{"start": {gotStart, wantStart}, "end": {gotEnd, wantEnd}} {
						got, want := pair[0], pair[1]
						gotLength := math.Hypot(got.x, got.y)
						wantLength := math.Hypot(want.x, want.y)
						dot := (got.x*want.x + got.y*want.y) / (gotLength * wantLength)
						if gotLength == 0 || math.IsNaN(gotLength) || math.IsInf(gotLength, 0) || dot < 1-1e-12 {
							t.Errorf("largeArc=%v sweep=%v %s tangent=%#v, want direction %#v (dot=%g)", largeArc, sweep, label, got, want, dot)
						}
					}
				}
			}
		})
	}
}


// L501 — retain the ellipse-space tangent oracle when the normalized minor
// radius is subnormal but still representable (just above the underflow path).
func TestArcMarkerTangentsSubnormalMinorRadiusMatchEllipseDerivativeOracle(t *testing.T) {
	const rx, ry = 1e-160, 1e160
	const xRatio, yRatio = 0.5, 0.8
	localX, localY := rx*xRatio, ry*yRatio
	start := pathPoint{x: -localX, y: -localY}
	end := pathPoint{x: localX, y: localY}
	// The ratio remains a nonzero subnormal after common-scale normalization.
	if normalized := rx / ry; normalized == 0 || math.IsNaN(normalized) {
		t.Fatalf("fixture minor-radius ratio = %g, want nonzero subnormal", normalized)
	}
	centerMagnitude := math.Sqrt(1 - xRatio*xRatio - yRatio*yRatio)
	for _, largeArc := range []bool{false, true} {
		for _, sweep := range []bool{false, true} {
			// The actual start-to-end half-chord is negative in both
			// ellipse-space axes for this fixture. The endpoint-to-center
			// oracle must retain those signs when constructing the center
			// and endpoint parameter vectors.
			chordX, chordY := -xRatio, -yRatio
			centerSign := 1.0
			if largeArc == sweep { centerSign = -1 }
			cx := centerSign * chordY * centerMagnitude
			cy := -centerSign * chordX * centerMagnitude
			startCos, startSin := chordX-cx, chordY-cy
			endCos, endSin := -chordX-cx, -chordY-cy
			want := func(cosTheta, sinTheta float64) pathPoint {
				x, y := -rx*sinTheta, ry*cosTheta
				m := math.Max(math.Abs(x), math.Abs(y))
				x, y = x/m, y/m
				if !sweep { x, y = -x, -y }
				return pathPoint{x: x, y: y}
			}
			gotStart, gotEnd := arcEndpointTangents(start, end, rx, ry, 0, largeArc, sweep)
			for label, pair := range map[string][2]pathPoint{
				"start": {gotStart, want(startCos, startSin)},
				"end": {gotEnd, want(endCos, endSin)},
			} {
				got, expected := pair[0], pair[1]
				gl, el := math.Hypot(got.x, got.y), math.Hypot(expected.x, expected.y)
				dot := (got.x*expected.x + got.y*expected.y) / (gl*el)
				if gl == 0 || math.IsNaN(gl) || math.IsInf(gl, 0) || dot < 1-1e-12 {
					t.Errorf("largeArc=%v sweep=%v %s tangent=%#v, want %#v (dot=%g)", largeArc, sweep, label, got, expected, dot)
				}
			}
		}
	}
}


// L502 — probe normal, subnormal, least-subnormal, and underflowed normalized
// minor radii while preserving both endpoint chord components in float64.
func TestArcMarkerTangentsAcrossMinorRadiusRepresentabilityThresholds(t *testing.T) {
	tests := []struct {
		name string
		rx, ry float64
		wantRatio float64
	}{
		{name: "smallest normal ratio", rx: 2.2250738585072014e-148, ry: 1e160, wantRatio: 2.2250738585072014e-308},
		{name: "subnormal ratio", rx: 1.1e-148, ry: 1e160, wantRatio: 1.1e-308},
		{name: "deep subnormal ratio", rx: 1e-160, ry: 1e160, wantRatio: 1e-320},
		{name: "least positive subnormal ratio", rx: 5e-164, ry: 1e160, wantRatio: math.SmallestNonzeroFloat64},
		{name: "ratio rounds to zero", rx: 1e-165, ry: 1e160, wantRatio: 0},
	}
	const xRatio, yRatio = 0.5, 0.8
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ratio := tc.rx / tc.ry
			if ratio != tc.wantRatio {
				t.Fatalf("minor-radius ratio = %.17g, want %.17g", ratio, tc.wantRatio)
			}
			localX, localY := tc.rx*xRatio, tc.ry*yRatio
			if localX == 0 || localY == 0 {
				t.Fatalf("fixture lost an endpoint chord component: local=(%.17g, %.17g)", localX, localY)
			}
			start := pathPoint{x: -localX, y: -localY}
			end := pathPoint{x: localX, y: localY}

			// This oracle derives the unit-circle center independently from
			// the normalized chord, then evaluates the ellipse derivatives.
			centerMagnitude := math.Sqrt(1 - xRatio*xRatio - yRatio*yRatio)
			for _, largeArc := range []bool{false, true} {
				for _, sweep := range []bool{false, true} {
					centerSign := 1.0
					if largeArc == sweep {
						centerSign = -1
					}
					// halfDifference(start, end) is (start-end)/2, so
					// this symmetric fixture has negative ellipse-space
					// start coordinates. Keep the independent oracle aligned
					// with the SVG endpoint-to-center construction.
					cx := -centerSign * yRatio * centerMagnitude
					cy := centerSign * xRatio * centerMagnitude
					startCos, startSin := -xRatio-cx, -yRatio-cy
					endCos, endSin := xRatio-cx, yRatio-cy
					oracle := func(cosTheta, sinTheta float64) pathPoint {
						x, y := -tc.rx*sinTheta, tc.ry*cosTheta
						magnitude := math.Max(math.Abs(x), math.Abs(y))
						if magnitude == 0 || math.IsNaN(magnitude) || math.IsInf(magnitude, 0) {
							return pathPoint{}
						}
						x, y = x/magnitude, y/magnitude
						if !sweep {
							x, y = -x, -y
						}
						return pathPoint{x: x, y: y}
					}
					wantStart, wantEnd := oracle(startCos, startSin), oracle(endCos, endSin)
					gotStart, gotEnd := arcEndpointTangents(start, end, tc.rx, tc.ry, 0, largeArc, sweep)
					for label, pair := range map[string][2]pathPoint{
						"start": {gotStart, wantStart},
						"end": {gotEnd, wantEnd},
					} {
						got, want := pair[0], pair[1]
						gotLength, wantLength := math.Hypot(got.x, got.y), math.Hypot(want.x, want.y)
						if gotLength == 0 || math.IsNaN(gotLength) || math.IsInf(gotLength, 0) ||
							wantLength == 0 || math.IsNaN(wantLength) || math.IsInf(wantLength, 0) {
							t.Errorf("largeArc=%v sweep=%v %s invalid tangent: got=%#v want=%#v", largeArc, sweep, label, got, want)
							continue
						}
						dot := (got.x/gotLength)*(want.x/wantLength) + (got.y/gotLength)*(want.y/wantLength)
						if dot < 1-1e-12 {
							t.Errorf("largeArc=%v sweep=%v %s direction mismatch: got=%#v want=%#v (dot=%.17g)", largeArc, sweep, label, got, want, dot)
						}
					}
				}
			}
		})
	}
}


// L506 — marker endpoint tangents must use the same log-corrected ellipse
// radii as arc tessellation, even when the normalized minor chord is lost.
func TestArcMarkerTangentsAfterLogDomainRadiusCorrection(t *testing.T) {
	tests := []struct {
		name string
		xp, yp float64
	}{
		{name: "representable minor chord", xp: 1e160, yp: 2.5e-201},
		{name: "zero minor chord", xp: 1e160, yp: 0},
	}
	const rx, ry = 1e-160, 1e-200
	for _, tc := range tests {
		for _, largeArc := range []bool{false, true} {
			for _, sweep := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/large=%v/sweep=%v", tc.name, largeArc, sweep), func(t *testing.T) {
					start := pathPoint{x: -tc.xp, y: -tc.yp}
					end := pathPoint{x: tc.xp, y: tc.yp}
					gotStart, gotEnd := arcEndpointTangents(start, end, rx, ry, 0, largeArc, sweep)
					for label, tangent := range map[string]pathPoint{"start": gotStart, "end": gotEnd} {
						length := math.Hypot(tangent.x, tangent.y)
						if length == 0 || math.IsNaN(length) || math.IsInf(length, 0) {
							t.Errorf("%s tangent is not finite and nonzero: %#v", label, tangent)
						}
					}
					if math.Abs(gotStart.x) > 1e-12 || math.Abs(gotEnd.x) > 1e-12 {
						t.Errorf("major-axis aligned arc should have vertical endpoint tangents: start=%#v end=%#v", gotStart, gotEnd)
					}
					if math.Signbit(gotStart.y) == math.Signbit(gotEnd.y) {
						t.Errorf("opposite endpoints should have opposite tangent directions: start=%#v end=%#v", gotStart, gotEnd)
					}
				})
			}
		}
	}
}


// L507 — endpoint tangent directions are invariant under common scaling.
func TestArcMarkerTangentsAreInvariantUnderCommonScale(t *testing.T) {
	const rx, ry = 1000.0, 500.0
	const xRatio, yRatio = 0.5, 0.8
	baseStart := pathPoint{-rx * xRatio, -ry * yRatio}
	baseEnd := pathPoint{rx * xRatio, ry * yRatio}
	scales := []struct {
		name string
		factor float64
	}{{"small", 1e-100}, {"unit", 1}, {"large", 1e100}}
	for _, largeArc := range []bool{false, true} {
		for _, sweep := range []bool{false, true} {
			t.Run(fmt.Sprintf("large=%v/sweep=%v", largeArc, sweep), func(t *testing.T) {
				var reference [2]pathPoint
				for i, scale := range scales {
					t.Run(scale.name, func(t *testing.T) {
						factor := scale.factor
						start := pathPoint{baseStart.x * factor, baseStart.y * factor}
						end := pathPoint{baseEnd.x * factor, baseEnd.y * factor}
						gotStart, gotEnd := arcEndpointTangents(start, end, rx*factor, ry*factor, 0, largeArc, sweep)
						for endpoint, tangent := range []pathPoint{gotStart, gotEnd} {
							length := math.Hypot(tangent.x, tangent.y)
							if length == 0 || math.IsNaN(length) || math.IsInf(length, 0) {
								t.Fatalf("endpoint %d tangent is invalid: %#v", endpoint, tangent)
							}
							tangent.x, tangent.y = tangent.x/length, tangent.y/length
							if i == 0 {
								reference[endpoint] = tangent
							} else if math.Hypot(tangent.x-reference[endpoint].x, tangent.y-reference[endpoint].y) > 1e-10 {
								t.Errorf("endpoint %d normalized tangent = %#v, reference %#v", endpoint, tangent, reference[endpoint])
							}
						}
					})
				}
			})
		}
	}
}


// L508 — endpoint derivatives remain finite and nearly perpendicular to the
// chord as an elliptical arc approaches its diameter feasibility boundary.
// Rotated endpoint coordinates must preserve common-scale invariance as well.
func TestArcMarkerTangentsAreInvariantUnderCommonScaleWithRotation(t *testing.T) {
	const rx, ry = 1000.0, 500.0
	const xRatio, yRatio = 0.5, 0.8
	const rotation = 37.0
	phi := rotation * math.Pi / 180
	localX, localY := rx*xRatio, ry*yRatio
	mid := pathPoint{
		x: math.Cos(phi)*localX - math.Sin(phi)*localY,
		y: math.Sin(phi)*localX + math.Cos(phi)*localY,
	}
	scales := []struct {
		name string
		factor float64
	}{
		{name: "small", factor: 1e-100},
		{name: "unit", factor: 1},
		{name: "large", factor: 1e100},
	}
	for _, largeArc := range []bool{false, true} {
		for _, sweep := range []bool{false, true} {
			t.Run(fmt.Sprintf("large=%v/sweep=%v", largeArc, sweep), func(t *testing.T) {
				var reference [2]pathPoint
				for i, scale := range scales {
					start := pathPoint{x: -mid.x * scale.factor, y: -mid.y * scale.factor}
					end := pathPoint{x: mid.x * scale.factor, y: mid.y * scale.factor}
					got := [2]pathPoint{}
					got[0], got[1] = arcEndpointTangents(
						start, end, rx*scale.factor, ry*scale.factor,
						rotation, largeArc, sweep,
					)
					for endpoint, tangent := range got {
						length := math.Hypot(tangent.x, tangent.y)
						if length == 0 || math.IsNaN(length) || math.IsInf(length, 0) {
							t.Fatalf("%s scale endpoint %d has invalid tangent: %#v", scale.name, endpoint, tangent)
						}
						tangent.x, tangent.y = tangent.x/length, tangent.y/length
						if i == 0 {
							reference[endpoint] = tangent
						} else if math.Hypot(tangent.x-reference[endpoint].x, tangent.y-reference[endpoint].y) > 1e-10 {
							t.Errorf("%s scale endpoint %d tangent = %#v, reference %#v", scale.name, endpoint, tangent, reference[endpoint])
						}
					}
				}
			})
		}
	}
}

func TestArcMarkerTangentsNearDiameterFeasibilityBoundary(t *testing.T) {
	const rx, ry = 10.0, 4.0
	tests := []struct {
		name string
		halfChord float64
	}{
		{name: "just below diameter", halfChord: rx * (1 - 1e-12)},
		{name: "exact diameter", halfChord: rx},
		{name: "just above diameter", halfChord: rx * (1 + 1e-12)},
	}
	for _, tc := range tests {
		for _, largeArc := range []bool{false, true} {
			for _, sweep := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/large=%v/sweep=%v", tc.name, largeArc, sweep), func(t *testing.T) {
					start := pathPoint{-tc.halfChord, 0}
					end := pathPoint{tc.halfChord, 0}
					gotStart, gotEnd := arcEndpointTangents(start, end, rx, ry, 0, largeArc, sweep)
					for endpoint, tangent := range []pathPoint{gotStart, gotEnd} {
						length := math.Hypot(tangent.x, tangent.y)
						if length == 0 || math.IsNaN(length) || math.IsInf(length, 0) {
							t.Fatalf("endpoint %d tangent is invalid: %#v", endpoint, tangent)
						}
						if math.Abs(tangent.x/length) > 1e-5 {
							t.Errorf("endpoint %d tangent has excessive chord component: %#v", endpoint, tangent)
						}
					}
				})
			}
		}
	}
}


// L511 — repeated Z/z spellings do not alter marker orientation at the
// closed-subpath seam or leak a tangent into the following subpath.
func TestMarkerOrientationIsStableAcrossRepeatedClosepathSpellings(t *testing.T) {
	paths := []struct {
		name string
		data string
	}{
		{name: "single uppercase", data: "M0 0 L10 0 L10 10 Z L20 10"},
		{name: "single lowercase", data: "M0 0 L10 0 L10 10 z L20 10"},
		{name: "repeated uppercase", data: "M0 0 L10 0 L10 10 Z Z L20 10"},
		{name: "repeated lowercase", data: "M0 0 L10 0 L10 10 z z L20 10"},
		{name: "mixed repeated", data: "M0 0 L10 0 L10 10 Z z L20 10"},
	}
	var reference [2]float64
	for i, tc := range paths {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := parsePath(tc.data)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.data, err)
			}
			if len(parsed) != 2 || !parsed[0].closed || parsed[1].closed {
				t.Fatalf("parsed subpaths = %#v, want closed path and open continuation", parsed)
			}
			last := len(parsed[0].vertices) - 1
			if last < 1 {
				t.Fatalf("closed subpath has insufficient marker vertices: %#v", parsed[0].vertices)
			}
			angles := [2]float64{
				markerOrientation("auto", parsed[0].vertices, parsed[0].incoming, parsed[0].outgoing, 0, true, 1),
				markerOrientation("auto", parsed[0].vertices, parsed[0].incoming, parsed[0].outgoing, last, true, 1),
			}
			for endpoint, angle := range angles {
				if math.IsNaN(angle) || math.IsInf(angle, 0) {
					t.Fatalf("endpoint %d marker angle is not finite: %v", endpoint, angle)
				}
				if i == 0 {
					reference[endpoint] = angle
				} else if math.Abs(angle-reference[endpoint]) > 1e-9 {
					t.Errorf("endpoint %d angle = %v, reference %v", endpoint, angle, reference[endpoint])
				}
			}
		})
	}
}


// L516 — marker-mid orientation at command-family junctions is determined
// by the incoming and outgoing segment tangents, not by the command spelling.
func TestMarkerMidOrientationAtLineAndBezierJunctions(t *testing.T) {
	tests := []struct {
		name, path string
		index int
		want float64
	}{
		{name: "line into cubic", path: "M0 0 L10 0 C10 10 20 10 20 0", index: 1, want: 45},
		{name: "cubic into line", path: "M0 0 C0 10 10 10 10 0 L20 0", index: 1, want: -45},
		{name: "line into quadratic", path: "M0 0 L10 0 Q20 10 30 0", index: 1, want: 22.5},
		{name: "quadratic into line", path: "M0 0 Q10 10 20 0 L30 0", index: 1, want: -22.5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			paths, err := parsePath(tc.path)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.path, err)
			}
			if len(paths) != 1 {
				t.Fatalf("subpath count = %d, want 1", len(paths))
			}
			sub := paths[0]
			if tc.index >= len(sub.vertices) {
				t.Fatalf("junction index %d outside %d marker vertices", tc.index, len(sub.vertices))
			}
			got := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, tc.index, sub.closed, 1)
			if math.IsNaN(got) || math.IsInf(got, 0) || math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("marker-mid angle = %v, want finite %v degrees", got, tc.want)
			}
		})
	}
}

// L516 — repeated line parameter groups and explicit commands have the same
// marker orientation at every corresponding vertex.
func TestMarkerOrientationMatchesExpandedRepeatedLineGroups(t *testing.T) {
	pairs := []struct {
		name, compact, explicit string
	}{
		{name: "absolute", compact: "M0 0 L10 0 10 10 20 10", explicit: "M0 0 L10 0 L10 10 L20 10"},
		{name: "relative", compact: "M0 0 l10 0 0 10 10 0", explicit: "M0 0 l10 0 l0 10 l10 0"},
		{name: "horizontal vertical", compact: "M0 0 H10 V10 H20", explicit: "M0 0 L10 0 L10 10 L20 10"},
	}
	for _, tc := range pairs {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePath(tc.compact)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.compact, err)
			}
			want, err := parsePath(tc.explicit)
			if err != nil {
				t.Fatalf("parsePath(%q): %v", tc.explicit, err)
			}
			if len(got) != 1 || len(want) != 1 {
				t.Fatalf("subpath counts = %d/%d, want 1/1", len(got), len(want))
			}
			a, b := got[0], want[0]
			if len(a.vertices) != len(b.vertices) {
				t.Fatalf("marker vertex counts = %d/%d", len(a.vertices), len(b.vertices))
			}
			for i := range a.vertices {
				if a.vertices[i] != b.vertices[i] {
					t.Fatalf("vertex %d = %#v, explicit = %#v", i, a.vertices[i], b.vertices[i])
				}
				for _, mode := range []string{"auto", "auto-start-reverse"} {
					angleA := markerOrientation(mode, a.vertices, a.incoming, a.outgoing, i, a.closed, 1)
					angleB := markerOrientation(mode, b.vertices, b.incoming, b.outgoing, i, b.closed, 1)
					if math.IsNaN(angleA) || math.IsInf(angleA, 0) || math.Abs(angleA-angleB) > 1e-9 {
						t.Fatalf("%s orientation at vertex %d = %v, explicit = %v", mode, i, angleA, angleB)
					}
				}
			}
		})
	}
}


// L602: Marker uses the shared use-reference stack and must release its
// render-wide scope counter after the marker viewport has been composited.
func TestMarkerReferenceScopeAccountingRestoresBudget(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2" viewBox="0 0 4 2">
		<defs><marker id="budget-marker" markerUnits="userSpaceOnUse" markerWidth="1" markerHeight="1" refX="0" refY="0" orient="auto" viewBox="0 0 1 1"><rect width="1" height="1" fill="blue"/></marker></defs>
		<path d="M1 1 L3 1" fill="none" stroke="red" marker-start="url(#budget-marker)"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() marker scope fixture: %v", err)
	}
	budget := &temporarySurfaceBudget{}
	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("renderTreeWithBudget() marker scope fixture: %v", err)
	}
	if got := dst.RGBAAt(1, 1); got.B < 200 || got.A < 200 {
		t.Fatalf("Marker output = %#v, want visible blue marker pixel", got)
	}
	if budget.activeReferenceScopes != 0 || len(budget.maskStack) != 0 || len(budget.filterStack) != 0 || budget.usedPixels != 0 {
		t.Fatalf("Marker render leaked reference budget state: scopes=%d masks=%v filters=%v pixels=%d",
			budget.activeReferenceScopes, budget.maskStack, budget.filterStack, budget.usedPixels)
	}
}


// Marker placement must consume the same computed CSS d geometry as path painting.
func TestMarkersUseStylesheetCSSPathGeometry(t *testing.T) {
 src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="22" height="12">
  <style>.marked-path { d: path("M2 2 L8 2 L8 8 L16 8"); }</style>
  <defs>
   <marker id="start" markerUnits="userSpaceOnUse" markerWidth="2" markerHeight="2"
           refX="0" refY="0" orient="0">
    <rect width="2" height="2" fill="red"/>
   </marker>
   <marker id="middle" markerUnits="userSpaceOnUse" markerWidth="2" markerHeight="2"
           refX="0" refY="0" orient="0">
    <rect width="2" height="2" fill="green"/>
   </marker>
   <marker id="end" markerUnits="userSpaceOnUse" markerWidth="2" markerHeight="2"
           refX="0" refY="0" orient="0">
    <rect width="2" height="2" fill="blue"/>
   </marker>
  </defs>
  <path class="marked-path" d="M2 2 L4 2 L4 4 L6 4" fill="none" stroke="black"
        marker-start="url(#start)" marker-mid="url(#middle)" marker-end="url(#end)"/>
 </svg>`)
 opts := DefaultOptions()
 opts.Width, opts.Height = 22, 12
 img, err := Render(src, opts)
 if err != nil { t.Fatalf("Render: %v", err) }
 assertMarkerColor := func(x, y int, want string) {
  t.Helper()
  got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
  switch want {
  case "red":
   if got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240 {
    t.Fatalf("%s marker at (%d,%d) = %#v", want, x, y, got)
   }
  case "green":
   if got.G < 100 || got.R > 80 || got.B > 80 || got.A < 240 {
    t.Fatalf("%s marker at (%d,%d) = %#v", want, x, y, got)
   }
  case "blue":
   if got.B < 200 || got.R > 40 || got.G > 40 || got.A < 240 {
    t.Fatalf("%s marker at (%d,%d) = %#v", want, x, y, got)
   }
  }
 }
 assertMarkerColor(2, 2, "red")
 assertMarkerColor(8, 2, "green")
 assertMarkerColor(16, 8, "blue")
 // The old presentation-attribute path's middle/end vertices are elsewhere.
 if got := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA); got.G > 80 {
  t.Fatalf("marker-mid followed the presentation-attribute path: %#v", got)
 }
}

func TestComputedMarkerPropertyResolvesCSSCustomProperties(t *testing.T) {
 tests := []struct{name, style, stylesheet, want string}{
  {name:"inline custom property",style:"--tip: url(#inline-tip); marker-start: var(--tip)",want:"url(#inline-tip)"},
  {name:"custom property from stylesheet",style:"marker-start: var(--tip)",stylesheet:".shape { --tip: url(#sheet-tip); }",want:"url(#sheet-tip)"},
  {name:"var fallback",style:"marker-start: var(--missing, url(#fallback-tip))",want:"url(#fallback-tip)"},
  {name:"cyclic variable falls back to inherited marker",style:"--tip: var(--tip); marker-start: var(--tip)",want:"url(#inherited-tip)"},
 }
 for _,tc:=range tests {t.Run(tc.name,func(t *testing.T){root:=&svgNode{name:"svg",attrs:map[string]string{},children:[]*svgNode{}};if tc.stylesheet!=""{root.children=append(root.children,&svgNode{name:"style",text:tc.stylesheet,parent:root})};attrs:=map[string]string{"class":"shape","style":tc.style};n:=&svgNode{name:"path",parent:root,attrs:attrs};got:=computedMarkerProperty(n,"marker-start","url(#inherited-tip)",nil);if got!=tc.want{t.Fatalf("computed marker-start=%q want %q",got,tc.want)}})}
}


// CSS Cascade revert rolls an author declaration back to the user-agent origin.
// marker-start is inherited, but the UA initial value is none; it must not
// accidentally preserve an inherited marker from an ancestor.
func TestMarkerCascadeRevertUsesUserAgentInitialValue(t *testing.T) {
	t.Run("inline longhand", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
		parent := &svgNode{name: "g", parent: root, attrs: map[string]string{"marker-start": "url(#inherited)"}}
		node := &svgNode{name: "path", parent: parent, attrs: map[string]string{"style": "marker-start: revert"}}
		if got := markerCascadeProperty(node, "marker-start", "url(#inherited)"); got != "none" {
			t.Fatalf("marker-start after revert = %q, want none", got)
		}
	})

	t.Run("stylesheet shorthand", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
		root.children = append(root.children, &svgNode{name: "style", parent: root, text: ".shape { marker: revert; }"})
		parent := &svgNode{name: "g", parent: root, attrs: map[string]string{"marker-start": "url(#inherited)"}}
		node := &svgNode{name: "path", parent: parent, attrs: map[string]string{"class": "shape", "marker-start": "url(#hint)"}}
		if got := markerCascadeProperty(node, "marker-start", "url(#inherited)"); got != "none" {
			t.Fatalf("marker-start after shorthand revert = %q, want none", got)
		}
	})
}


// A stylesheet declaration that reverts its unlayered cascade layer must
// expose SVG presentation hints again; hints are lower-priority author
// declarations, not members of the unlayered stylesheet layer.
func TestMarkerCascadeRevertLayerRestoresPresentationHints(t *testing.T) {
	tests := []struct {
		name, property, presentation, stylesheet, inherited, want string
	}{
		{name: "marker-start longhand", property: "marker-start", presentation: "marker-start", stylesheet: ".shape { marker-start: revert-layer; }", inherited: "url(#parent)", want: "url(#hint)"},
		{name: "marker-mid longhand", property: "marker-mid", presentation: "marker-mid", stylesheet: ".shape { marker-mid: revert-layer; }", inherited: "url(#parent)", want: "url(#hint)"},
		{name: "marker-end longhand", property: "marker-end", presentation: "marker-end", stylesheet: ".shape { marker-end: revert-layer; }", inherited: "url(#parent)", want: "url(#hint)"},
		{name: "marker shorthand", property: "marker-start", presentation: "marker", stylesheet: ".shape { marker: revert-layer; }", inherited: "url(#parent)", want: "url(#hint)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
			root.children = append(root.children, &svgNode{name: "style", parent: root, text: tt.stylesheet})
			attrs := map[string]string{"class": "shape", tt.presentation: "url(#hint)"}
			node := &svgNode{name: "path", parent: root, attrs: attrs}
			if got := markerCascadeProperty(node, tt.property, tt.inherited); got != tt.want {
				t.Fatalf("%s after revert-layer = %q, want presentation hint %q", tt.property, got, tt.want)
			}
		})
	}
}


// Important declarations reverse cascade-layer order: the first declared
// important layer wins. Reverting that layer must expose the next important
// layer, or the presentation hint when no lower important declaration exists.
func TestMarkerCascadeImportantRevertLayer(t *testing.T) {
	tests := []struct {
		name, property, presentation, stylesheet, want string
	}{
		{
			name: "marker-start exposes lower important layer",
			property: "marker-start", presentation: "marker-start",
			stylesheet: "@layer top, base; @layer top { .shape { marker-start: revert-layer !important; } } @layer base { .shape { marker-start: url(#base) !important; } }",
			want: "url(#base)",
		},
		{
			name: "marker-mid exposes lower important layer",
			property: "marker-mid", presentation: "marker-mid",
			stylesheet: "@layer top, base; @layer top { .shape { marker-mid: revert-layer !important; } } @layer base { .shape { marker-mid: url(#base) !important; } }",
			want: "url(#base)",
		},
		{
			name: "marker-end exposes lower important layer",
			property: "marker-end", presentation: "marker-end",
			stylesheet: "@layer top, base; @layer top { .shape { marker-end: revert-layer !important; } } @layer base { .shape { marker-end: url(#base) !important; } }",
			want: "url(#base)",
		},
		{
			name: "marker shorthand exposes lower important layer",
			property: "marker-start", presentation: "marker-start",
			stylesheet: "@layer top, base; @layer top { .shape { marker: revert-layer !important; } } @layer base { .shape { marker: url(#base) !important; } }",
			want: "url(#base)",
		},
		{
			name: "important revert-layer falls back to presentation hint",
			property: "marker-end", presentation: "marker-end",
			stylesheet: "@layer top { .shape { marker-end: url(#top) !important; marker-end: revert-layer !important; } }",
			want: "url(#hint)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
			root.children = append(root.children, &svgNode{name: "style", parent: root, text: tt.stylesheet})
			node := &svgNode{name: "path", parent: root, attrs: map[string]string{
				"class": "shape", tt.presentation: "url(#hint)",
			}}
			if got := markerCascadeProperty(node, tt.property, "url(#inherited)"); got != tt.want {
				t.Fatalf("%s after important revert-layer = %q, want %q", tt.property, got, tt.want)
			}
		})
	}
}


// Nested layers share the parent layer's cascade context. Their declaration
// order must remain stable for both normal and important Marker declarations.
func TestMarkerCascadeNestedLayerRevertLayer(t *testing.T) {
	tests := []struct {
		name, property, stylesheet, want string
	}{
		{
			name: "nested normal layer rolls back to preceding sibling",
			property: "marker-start",
			stylesheet: "@layer components { @layer base { .shape { marker-start: url(#base); } } @layer theme { .shape { marker-start: revert-layer; } } }",
			want: "url(#base)",
		},
		{
			name: "nested important earlier layer rolls back to later sibling",
			property: "marker-mid",
			stylesheet: "@layer components { @layer base { .shape { marker-mid: revert-layer !important; } } @layer theme { .shape { marker-mid: url(#theme) !important; } } }",
			want: "url(#theme)",
		},
		{
			name: "anonymous nested important layer rolls back to named sibling",
			property: "marker-end",
			stylesheet: "@layer components { @layer { .shape { marker-end: revert-layer !important; } } @layer named { .shape { marker-end: url(#named) !important; } } }",
			want: "url(#named)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
			root.children = append(root.children, &svgNode{name: "style", parent: root, text: tt.stylesheet})
			node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
			if got := markerCascadeProperty(node, tt.property, "url(#inherited)"); got != tt.want {
				t.Fatalf("%s nested-layer result = %q, want %q", tt.property, got, tt.want)
			}
		})
	}
}


// Marker shorthand and longhands are separate cascade candidates for each
// expanded property. Reverting one winning layer must expose declarations
// from other layers regardless of whether they used shorthand or longhand.
func TestMarkerCascadeShorthandLonghandAcrossLayers(t *testing.T) {
	tests := []struct {
		name, property, stylesheet, want string
	}{
		{
			name: "longhand revert exposes lower-layer shorthand",
			property: "marker-start",
			stylesheet: "@layer base { .shape { marker: url(#base); } } @layer override { .shape { marker-start: revert-layer; } }",
			want: "url(#base)",
		},
		{
			name: "shorthand revert exposes lower-layer longhand",
			property: "marker-start",
			stylesheet: "@layer base { .shape { marker-start: url(#base-start); } } @layer override { .shape { marker: revert-layer; } }",
			want: "url(#base-start)",
		},
		{
			name: "shorthand revert preserves unrelated inherited longhands",
			property: "marker-mid",
			stylesheet: "@layer base { .shape { marker-start: url(#base-start); } } @layer override { .shape { marker: revert-layer; } }",
			want: "url(#inherited)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
			root.children = append(root.children, &svgNode{name: "style", parent: root, text: tt.stylesheet})
			node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
			if got := markerCascadeProperty(node, tt.property, "url(#inherited)"); got != tt.want {
				t.Fatalf("%s shorthand/longhand cascade = %q, want %q", tt.property, got, tt.want)
			}
		})
	}
}

// Revert-layer in the style attribute only rolls back the style declaration
// itself (CSSWG #6743); unlayered stylesheet declarations remain in play.
func TestMarkerCascadeInlineRevertLayerExposesUnlayeredStylesheet(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
	root.children = append(root.children,
		&svgNode{name: "style", parent: root, text: "@layer base { .shape { marker-end: url(#base); } } .shape { marker-end: url(#unlayered); }"},
	)
	node := &svgNode{name: "path", parent: root, attrs: map[string]string{
		"class": "shape", "style": "marker-end: revert-layer",
	}}
	if got := markerCascadeProperty(node, "marker-end", "url(#inherited)"); got != "url(#unlayered)" {
		t.Fatalf("inline marker-end revert-layer = %q, want unlayered stylesheet value", got)
	}
}


// Reopening a named parent layer must preserve its existing child-layer
// identities and first-declaration order. Dotted layer-order statements must
// establish the same nested order before the corresponding blocks are parsed.
func TestMarkerCascadeRepeatedNestedAndDottedLayerOrder(t *testing.T) {
	tests := []struct {
		name, property, stylesheet, want string
	}{
		{
			name: "reopened parent retains nested sibling order",
			property: "marker-start",
			stylesheet: "@layer components { @layer base { .shape { marker-start: url(#base); } } } @layer components { @layer theme { .shape { marker-start: revert-layer; } } }",
			want: "url(#base)",
		},
		{
			name: "dotted nested order controls important rollback",
			property: "marker-mid",
			stylesheet: "@layer components.theme, components.base; @layer components.theme { .shape { marker-mid: revert-layer !important; } } @layer components.base { .shape { marker-mid: url(#base) !important; } }",
			want: "url(#base)",
		},
		{
			name: "dotted nested order controls normal winner",
			property: "marker-end",
			stylesheet: "@layer components.theme, components.base; @layer components.theme { .shape { marker-end: url(#theme); } } @layer components.base { .shape { marker-end: revert-layer; } }",
			want: "url(#theme)",
		},
		{
			name: "repeated nested statement does not create a new layer",
			property: "marker-start",
			stylesheet: "@layer components { @layer base { .shape { marker-start: url(#first); } } } @layer components { @layer base { .shape { marker-start: revert-layer; } } }",
			want: "url(#inherited)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
			root.children = append(root.children, &svgNode{name: "style", parent: root, text: tt.stylesheet})
			node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
			if got := markerCascadeProperty(node, tt.property, "url(#inherited)"); got != tt.want {
				t.Fatalf("%s repeated/dotted layer result = %q, want %q", tt.property, got, tt.want)
			}
		})
	}
}


// Element-attached styles outrank stylesheet declarations of the same
// importance regardless of cascade layers, so inline !important beats named
// layer !important. Reverting the inline declaration exposes the layered one.
func TestMarkerCascadeInlineImportantLayerPrecedence(t *testing.T) {
	t.Run("inline important beats layered important", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
		root.children = append(root.children, &svgNode{name: "style", parent: root, text: "@layer base { .shape { marker-start: url(#layer) !important; } }"})
		node := &svgNode{name: "path", parent: root, attrs: map[string]string{
			"class": "shape", "style": "marker-start: url(#inline) !important",
		}}
		if got := markerCascadeProperty(node, "marker-start", "url(#inherited)"); got != "url(#inline)" {
			t.Fatalf("inline important lost cascade precedence: got %q, want inline value", got)
		}
	})

	t.Run("inline important revert-layer exposes layered important", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
		root.children = append(root.children, &svgNode{name: "style", parent: root, text: "@layer base { .shape { marker-mid: url(#layer) !important; } }"})
		node := &svgNode{name: "path", parent: root, attrs: map[string]string{
			"class": "shape", "style": "marker-mid: revert-layer !important",
		}}
		if got := markerCascadeProperty(node, "marker-mid", "url(#inherited)"); got != "url(#layer)" {
			t.Fatalf("inline important revert-layer = %q, want layered important value", got)
		}
	})

	t.Run("inline important revert-layer falls through to normal layered declaration", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
		root.children = append(root.children, &svgNode{name: "style", parent: root, text: "@layer base { .shape { marker-end: url(#layer); } }"})
		node := &svgNode{name: "path", parent: root, attrs: map[string]string{
			"class": "shape", "style": "marker-end: revert-layer !important",
		}}
		if got := markerCascadeProperty(node, "marker-end", "url(#inherited)"); got != "url(#layer)" {
			t.Fatalf("inline important revert-layer = %q, want normal layered value", got)
		}
	})
}


func TestComputedMarkerPropertyResolvesNestedLayerRollback(t *testing.T) {
	tests := []struct {
		name, style, stylesheet, inherited, want string
	}{
		{
			name: "nested rollback resolves lower-layer custom property",
			stylesheet: "@layer components { @layer base { .shape { --tip: url(#base); marker-start: var(--tip); } } } @layer components { @layer theme { .shape { marker-start: revert-layer; } } }",
			inherited: "url(#inherited)",
			want: "url(#base)",
		},
		{
			name: "inline important rollback resolves layered important value",
			style: "marker-mid: revert-layer !important",
			stylesheet: "@layer base { .shape { marker-mid: url(#layer) !important; } }",
			inherited: "url(#inherited)",
			want: "url(#layer)",
		},
		{
			name: "repeated nested layer rollback excludes the whole layer",
			stylesheet: "@layer components { @layer base { .shape { --tip: url(#first); marker-end: var(--tip); } } } @layer components { @layer base { .shape { marker-end: revert-layer; } } }",
			inherited: "url(#inherited)",
			want: "url(#inherited)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}, children: []*svgNode{}}
			if tt.stylesheet != "" {
				root.children = append(root.children, &svgNode{name: "style", parent: root, text: tt.stylesheet})
			}
			node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape", "style": tt.style}}
			key := "marker-start"
			if strings.Contains(tt.name, "inline important") { key = "marker-mid" }
			if strings.Contains(tt.name, "repeated nested") { key = "marker-end" }
			if got := computedMarkerProperty(node, key, tt.inherited, nil); got != tt.want {
				t.Fatalf("computed %s = %q, want %q", key, got, tt.want)
			}
		})
	}
}


func TestMarkerNestedLayerRollbackRendersSelectedMarker(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<style>
			@layer components {
				@layer base {
					.shape { --tip: url(#base-tip); marker-end: var(--tip); }
				}
			}
			@layer components {
				@layer theme {
					.shape { marker-end: revert-layer; }
				}
			}
		</style>
		<defs>
			<marker id="base-tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<rect x="0" y="-1" width="3" height="2" fill="red"/>
			</marker>
		</defs>
		<path class="shape" d="M1 2 L4 2" fill="none" stroke="none"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("nested-layer rollback marker pixel = %#v, want opaque red", got)
	}
}


func TestMarkerInheritanceAcrossGroupAndNestedSVG(t *testing.T) {
	tests := []struct {
		name, body string
	}{
		{
			name: "group ancestor",
			body: `<g marker-end="url(#tip)"><path d="M1 2 L4 2" fill="none" stroke="none"/></g>`,
		},
		{
			name: "nested svg descendant",
			body: `<g marker-end="url(#tip)"><svg x="0" y="0" width="8" height="4" viewBox="0 0 8 4"><path d="M1 2 L4 2" fill="none" stroke="none"/></svg></g>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs><marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
					<rect x="0" y="-1" width="3" height="2" fill="red"/>
				</marker></defs>` + tt.body + `</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
			if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
				t.Fatalf("inherited marker pixel = %#v, want opaque red", got)
			}
		})
	}
}

func TestMarkerInheritanceFromUseHost(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<rect x="0" y="-1" width="3" height="2" fill="red"/>
			</marker>
			<path id="shape" d="M1 2 L4 2" fill="none" stroke="none"/>
		</defs>
		<use href="#shape" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("use-host marker pixel = %#v, want opaque red", got)
	}
}


func TestMarkerAncestorRollbackIsInheritedByDescendant(t *testing.T) {
	tests := []struct {
		name, style, groupAttrs, wantColor string
	}{
		{
			name: "ancestor nested layer rollback",
			style: `@layer base { .host { marker-end: url(#base-tip); } } @layer theme { .host { marker-end: revert-layer; } }`,
			groupAttrs: `class="host"`,
			wantColor: "red",
		},
		{
			name: "ancestor rollback restores presentation hint",
			style: `.host { marker-end: revert-layer; }`,
			groupAttrs: `class="host" marker-end="url(#hint-tip)"`,
			wantColor: "blue",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<style>` + tt.style + `</style>
				<defs>
					<marker id="base-tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="red"/></marker>
					<marker id="hint-tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="blue"/></marker>
				</defs>
				<g ` + tt.groupAttrs + `><path d="M1 2 L4 2" fill="none" stroke="none"/></g>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
			switch tt.wantColor {
			case "red":
				if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
					t.Fatalf("descendant inherited marker = %#v, want opaque red", got)
				}
			case "blue":
				if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
					t.Fatalf("descendant inherited marker = %#v, want opaque blue", got)
				}
			}
		})
	}
}


func TestMarkerShorthandInheritanceAndChildLonghandOverride(t *testing.T) {
	tests := []struct {
		name, groupStyle, childStyle, want string
	}{
		{
			name: "child longhand overrides inherited shorthand",
			groupStyle: "marker: url(#red)",
			childStyle: "marker-end: url(#blue)",
			want: "blue",
		},
		{
			name: "child shorthand overrides inherited longhand",
			groupStyle: "marker-end: url(#red)",
			childStyle: "marker: url(#blue)",
			want: "blue",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<style>
					.host { ` + tt.groupStyle + `; }
					.shape { ` + tt.childStyle + `; }
				</style>
				<defs>
					<marker id="red" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="red"/></marker>
					<marker id="blue" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="blue"/></marker>
				</defs>
				<g class="host"><path class="shape" d="M1 2 L4 2" fill="none" stroke="none"/></g>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			// Sample well inside the triangular marker. (5,2) lies on
			// the triangle's sloped edge at pixel-center coordinates and
			// therefore measures antialias coverage rather than the fill.
			got := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
			switch tt.want {
			case "blue":
				if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
					t.Fatalf("child marker pixel = %#v, want opaque blue", got)
				}
			}
		})
	}
}

func TestMarkerUseReferencedElementOverridesHostInheritance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<marker id="red" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="red"/></marker>
			<marker id="blue" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="blue"/></marker>
			<path id="shape" d="M1 2 L4 2" fill="none" stroke="none" marker-end="url(#blue)"/>
		</defs>
		<use href="#shape" marker-end="url(#red)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// Pixel (5,2) is centered on the marker triangle's sloped edge;
	// sample (4,2), which is strictly inside the referenced blue marker.
	got := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("referenced element marker interior pixel = %#v, want opaque blue", got)
	}
}

func TestMarkerUseReferencedElementInheritsHostWhenUnspecified(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<marker id="red" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="red"/></marker>
			<path id="shape" d="M1 2 L4 2" fill="none" stroke="none"/>
		</defs>
		<use href="#shape" marker-end="url(#red)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// Pixel (5,2) is centered on the marker triangle's sloped edge;
	// sample (4,2), which is strictly inside the inherited red marker.
	got := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("referenced element inherited marker interior pixel = %#v, want opaque red", got)
	}
}


func TestMarkerUseReferencedElementRevertLayerOverridesHostInheritance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<style>
			@layer base { .referenced { marker-end: url(#blue); } }
			@layer theme { .referenced { marker-end: revert-layer; } }
		</style>
		<defs>
			<marker id="red" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="red"/></marker>
			<marker id="blue" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="blue"/></marker>
			<g id="shape" class="referenced"><path d="M1 2 L4 2" fill="none" stroke="none"/></g>
		</defs>
		<use href="#shape" marker-end="url(#red)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// Pixel (5,2) is centered on the marker triangle's sloped edge;
	// sample (4,2), which is strictly inside the referenced blue marker.
	got := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("referenced element revert-layer marker interior pixel = %#v, want opaque blue", got)
	}
}


func TestMarkerUseNestedReferencedGroupRollbackIsInherited(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<style>
			@layer base { .nested { marker-end: url(#blue); } }
			@layer theme { .nested { marker-end: revert-layer; } }
		</style>
		<defs>
			<marker id="red" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="red"/></marker>
			<marker id="blue" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="blue"/></marker>
			<g id="shape"><g class="nested"><path d="M1 2 L4 2" fill="none" stroke="none"/></g></g>
		</defs>
		<use href="#shape" marker-end="url(#red)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// Pixel (5,2) has its center on the triangle's sloped edge; sample
	// (4,2) instead, whose center is strictly inside the blue marker.
	got := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("nested referenced group marker interior pixel = %#v, want opaque blue", got)
	}
}

func TestMarkerPresentationAttributeSurvivesUnlayeredRevertLayer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<style>.shape { marker-end: revert-layer; }</style>
		<defs>
			<marker id="red" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="red"/></marker>
			<marker id="blue" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="blue"/></marker>
		</defs>
		<path class="shape" marker-end="url(#blue)" d="M1 2 L4 2" fill="none" stroke="none"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// Sample inside the triangle; x=5 lies on its lower antialiased edge.
	got := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("presentation-attribute marker pixel = %#v, want opaque blue", got)
	}
}


func TestMarkerShorthandPresentationAttributeSurvivesUnlayeredRevertLayer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<style>.shape { marker: revert-layer; }</style>
		<defs>
			<marker id="blue" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="blue"/></marker>
		</defs>
		<path class="shape" marker="url(#blue)" d="M1 2 L4 2" fill="none" stroke="none"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// Sample inside the triangle; x=5 lies on its lower antialiased edge.
	got := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("shorthand presentation-attribute marker pixel = %#v, want opaque blue", got)
	}
}


func TestMarkerOpacityCompositesOverlappingChildrenOnceWithViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
		<defs>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10"
				viewBox="0 0 10 10" refX="0" refY="5" orient="0" opacity=".5">
				<rect width="7" height="10" fill="red"/>
				<rect x="3" width="7" height="10" fill="blue"/>
			</marker>
		</defs>
		<path d="M2 10 L5 10" fill="none" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 20})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, x := range []int{9, 14} {
		got := color.NRGBAModel.Convert(img.At(x, 10)).(color.NRGBA)
		if got.A < 126 || got.A > 129 {
			t.Errorf("marker pixel alpha at x=%d = %d, want about 128 from one marker composite", x, got.A)
		}
	}
	got := color.NRGBAModel.Convert(img.At(9, 10)).(color.NRGBA)
	if got.B < 200 || got.R > 30 {
		t.Fatalf("overlapping marker child should remain blue: %#v", got)
	}
}


// L664: marker custom-property substitution must use inherited custom-property
// values and preserve the inherited marker value when substitution is invalid.
func TestComputedMarkerPropertyCustomPropertyFallbacks(t *testing.T) {
	tests := []struct {
		name, parentStyle, style, inherited, want string
	}{
		{
			name: "marker reference resolves inherited custom property",
			parentStyle: "--tip: url(#parent-tip)",
			style: "marker-end: var(--tip, url(#fallback-tip))",
			inherited: "none",
			want: "url(#parent-tip)",
		},
		{
			name: "nested var fallback resolves inherited custom property",
			parentStyle: "--tip: url(#nested-tip)",
			style: "marker-end: var(--missing, var(--tip, url(#fallback-tip)))",
			inherited: "none",
			want: "url(#nested-tip)",
		},
		{
			name: "cyclic custom property falls back to inherited marker",
			style: "--tip: var(--tip); marker-end: var(--tip)",
			inherited: "url(#inherited-tip)",
			want: "url(#inherited-tip)",
		},
		{
			name: "missing custom property uses marker fallback",
			style: "marker-end: var(--missing, url(#fallback-tip))",
			inherited: "none",
			want: "url(#fallback-tip)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parent := &svgNode{name: "g", attrs: map[string]string{"style": tt.parentStyle}}
			node := &svgNode{name: "path", parent: parent, attrs: map[string]string{"style": tt.style}}
			if got := computedMarkerProperty(node, "marker-end", tt.inherited, nil); got != tt.want {
				t.Fatalf("computed marker-end = %q, want %q", got, tt.want)
			}
		})
	}
}

// Keep the end-to-end regression beside the marker rendering tests: custom
// properties inherited from a group must resolve before the marker URL lookup.
func TestMarkerInheritedCustomPropertyRendersReferencedMarker(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<rect x="0" y="-1" width="3" height="2" fill="red"/>
			</marker>
		</defs>
		<g style="--tip: url(#tip)">
			<path d="M1 2 L4 2" fill="none" stroke="none" style="marker-end: var(--tip)"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("inherited custom-property marker pixel = %#v, want opaque red", got)
	}
}


// L665: marker var() resolution follows the nearest <use> host scope and
// does not leak custom properties from an outer use host into a nested one.
func TestMarkerCustomPropertyUseHostFallbackScopes(t *testing.T) {
	tests := []struct {
		name, definitions, instances, want string
	}{
		{
			name: "referenced path resolves custom property from use host",
			definitions: `<g id="shape"><path d="M1 2 L4 2" fill="none" stroke="none" style="marker-end: var(--tip)"/></g>`,
			instances: `<use href="#shape" style="--tip: url(#red)"/>`,
			want: "red",
		},
		{
			name: "nearest nested use host overrides outer use host",
			definitions: `<g id="inner"><path d="M1 2 L4 2" fill="none" stroke="none" style="marker-end: var(--tip)"/></g><g id="outer"><use href="#inner" style="--tip: url(#blue)"/></g>`,
			instances: `<use href="#outer" style="--tip: url(#red)"/>`,
			want: "blue",
		},
		{
			name: "referenced subtree custom property overrides use host",
			definitions: `<g id="shape" style="--tip: url(#blue)"><path d="M1 2 L4 2" fill="none" stroke="none" style="marker-end: var(--tip)"/></g>`,
			instances: `<use href="#shape" style="--tip: url(#red)"/>`,
			want: "blue",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<marker id="red" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 -1 L3 1 L0 1 Z" fill="red"/></marker>
					<marker id="blue" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 -1 L3 1 L0 1 Z" fill="blue"/></marker>
					` + tt.definitions + `
				</defs>
				` + tt.instances + `
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			// Sample the interior of a rectangular marker glyph so this regression
			// tests custom-property scope, not antialiased triangle-edge coverage.
			got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
			switch tt.want {
			case "red":
				if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
					t.Fatalf("use-host marker pixel = %#v, want opaque red", got)
				}
			case "blue":
				if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
					t.Fatalf("use-host marker pixel = %#v, want opaque blue", got)
				}
			}
		})
	}
}


// L666: marker shorthand and longhands share the same CSS-wide keyword
// computed-value behavior. Marker properties are inherited, so inherit,
// unset, revert, and a layer rollback with no lower declaration expose the
// parent's computed value; initial resets the property to none.
func TestComputedMarkerPropertyCSSWideKeywords(t *testing.T) {
	tests := []struct {
		name, declaration, inherited, want string
	}{
		{name: "longhand inherit", declaration: "marker-end: inherit", inherited: "url(#parent)", want: "url(#parent)"},
		{name: "longhand unset", declaration: "marker-end: unset", inherited: "url(#parent)", want: "url(#parent)"},
		{name: "longhand initial", declaration: "marker-end: initial", inherited: "url(#parent)", want: "none"},
		{name: "longhand revert", declaration: "marker-end: revert", inherited: "url(#parent)", want: "none"},
		{name: "longhand revert-layer", declaration: "marker-end: revert-layer", inherited: "url(#parent)", want: "url(#parent)"},
		{name: "shorthand inherit", declaration: "marker: inherit", inherited: "url(#parent)", want: "url(#parent)"},
		{name: "shorthand unset", declaration: "marker: unset", inherited: "url(#parent)", want: "url(#parent)"},
		{name: "shorthand initial", declaration: "marker: initial", inherited: "url(#parent)", want: "none"},
		{name: "shorthand revert", declaration: "marker: revert", inherited: "url(#parent)", want: "none"},
		{name: "shorthand revert-layer", declaration: "marker: revert-layer", inherited: "url(#parent)", want: "url(#parent)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parent := &svgNode{name: "g", attrs: map[string]string{"style": "marker-end: " + tt.inherited}}
			node := &svgNode{name: "path", parent: parent, attrs: map[string]string{"style": tt.declaration}}
			inherited := computedMarkerProperty(parent, "marker-end", "none", nil)
			if got := computedMarkerProperty(node, "marker-end", inherited, nil); got != tt.want {
				t.Fatalf("computed marker-end = %q, want %q", got, tt.want)
			}
		})
	}
}

// CSS-wide keywords on the marker shorthand must expand consistently to all
// three longhands, not just marker-end.
func TestComputedMarkerShorthandCSSWideKeywordsApplyToAllLonghands(t *testing.T) {
	for _, keyword := range []string{"initial", "inherit", "unset", "revert", "revert-layer"} {
		t.Run(keyword, func(t *testing.T) {
			parent := &svgNode{name: "g", attrs: map[string]string{
				"style": "marker-start: url(#start); marker-mid: url(#mid); marker-end: url(#end)",
			}}
			node := &svgNode{name: "path", parent: parent, attrs: map[string]string{"style": "marker: " + keyword}}
			want := []string{"none", "none", "none"}
			if keyword == "inherit" || keyword == "unset" || keyword == "revert-layer" {
				want = []string{"url(#start)", "url(#mid)", "url(#end)"}
			}
			parentComputed := inheritedSVGStyleForNode(parent)
			inherited := []string{
				parentComputed.markerStart,
				parentComputed.markerMid,
				parentComputed.markerEnd,
			}
			got := []string{
				computedMarkerProperty(node, "marker-start", inherited[0], nil),
				computedMarkerProperty(node, "marker-mid", inherited[1], nil),
				computedMarkerProperty(node, "marker-end", inherited[2], nil),
			}
			for i := range want {
				if got[i] != want[i] {
					t.Errorf("computed marker longhand[%d] = %q, want %q", i, got[i], want[i])
				}
			}
		})
	}
}


// L667: clip paths and masks are applied to the host element's complete
// painted output, including marker instances at path vertices.
func TestMarkerPaintIsClippedAndMaskedWithHostElement(t *testing.T) {
	tests := []struct {
		name, resource string
	}{
		{
			name: "clip path clips marker overflow",
			resource: `<clipPath id="limit" clipPathUnits="userSpaceOnUse"><rect x="0" y="0" width="5" height="6"/></clipPath>`,
		},
		{
			name: "mask clips marker overflow",
			resource: `<mask id="limit" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="5" height="6"><rect x="0" y="0" width="5" height="6" fill="white"/></mask>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attribute := "clip-path"
			if strings.Contains(tt.name, "mask") {
				attribute = "mask"
			}
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
				<defs>
					` + tt.resource + `
					<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="5" markerHeight="4" orient="0" refX="0" refY="0">
						<path d="M0 -2 L4 0 L0 2 Z" fill="red"/>
					</marker>
				</defs>
				<path d="M1 3 L4 3" fill="none" stroke="none" marker-end="url(#tip)" ` + attribute + `="url(#limit)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 12, 6
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
			if inside.R < 200 || inside.G > 30 || inside.B > 30 || inside.A < 240 {
				t.Fatalf("marker pixel inside host %s = %#v, want opaque red", attribute, inside)
			}
			outside := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
			if outside.A != 0 {
				t.Fatalf("marker overflow outside host %s = %#v, want transparent", attribute, outside)
			}
		})
	}
}


// L668: host-level ClipPath and Mask compose around the complete paint
// operation, including marker instances. The two regions deliberately have
// different horizontal bounds so each resource's exclusion is observable.
func TestMarkerHostClipPathAndMaskCompose(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="10" viewBox="0 0 14 10">
		<defs>
			<clipPath id="host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="8" height="10"/>
			</clipPath>
			<mask id="host-mask" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="3" y="0" width="7" height="10" mask-type="alpha">
				<rect x="3" y="0" width="7" height="10" fill="white"/>
			</mask>
			<marker id="wide-tip" markerUnits="userSpaceOnUse" markerWidth="12" markerHeight="4"
				refX="4" refY="0" orient="0">
				<rect x="0" y="0" width="12" height="4" fill="red"/>
			</marker>
		</defs>
		<path d="M3 3 L4 4" fill="none" stroke="none"
			marker-end="url(#wide-tip)" clip-path="url(#host-clip)" mask="url(#host-mask)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if inside.R < 200 || inside.G > 30 || inside.B > 30 || inside.A < 240 {
		t.Fatalf("marker pixel inside ClipPath ∩ Mask = %#v, want opaque red", inside)
	}
	maskExcluded := color.NRGBAModel.Convert(img.At(2, 5)).(color.NRGBA)
	if maskExcluded.A != 0 {
		t.Fatalf("marker pixel outside host Mask = %#v, want transparent", maskExcluded)
	}
	clipExcluded := color.NRGBAModel.Convert(img.At(9, 5)).(color.NRGBA)
	if clipExcluded.A != 0 {
		t.Fatalf("marker pixel outside host ClipPath = %#v, want transparent", clipExcluded)
	}
}


// L669: Pattern-backed marker paint remains subject to both host effects.
// The tile gap is also checked so masking/clipping does not flatten Pattern paint.
func TestPatternMarkerPaintRespectsHostClipPathMaskAndFilter(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="10" viewBox="0 0 14 10">
		<defs>
			<pattern id="stripe" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<rect id="filter-white" x="0" y="0" width="14" height="10" fill="white"/>
			<filter id="host-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="14" height="10">
				<feImage href="#filter-white" x="0" y="0" width="14" height="10" result="white"/>
				<feComposite in="SourceGraphic" in2="white" operator="in"/>
			</filter>
			<clipPath id="host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="8" height="10"/>
			</clipPath>
			<mask id="host-mask" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="3" y="0" width="7" height="10" mask-type="alpha">
				<rect x="3" y="0" width="7" height="10" fill="white"/>
			</mask>
			<marker id="pattern-tip" markerUnits="userSpaceOnUse" markerWidth="12" markerHeight="4"
				refX="4" refY="0" orient="0">
				<rect x="0" y="0" width="12" height="4" fill="url(#stripe)"/>
			</marker>
		</defs>
		<path d="M3 3 L4 4" fill="none" stroke="none"
			marker-end="url(#pattern-tip)" clip-path="url(#host-clip)" mask="url(#host-mask)" filter="url(#host-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	patternPaint := color.NRGBAModel.Convert(img.At(4, 5)).(color.NRGBA)
	if patternPaint.R < 200 || patternPaint.G > 30 || patternPaint.B > 30 || patternPaint.A < 240 {
		t.Fatalf("Pattern-backed marker pixel in host effect intersection = %#v, want opaque red", patternPaint)
	}
	patternGap := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if patternGap.A != 0 {
		t.Fatalf("Pattern tile gap inside host effect intersection = %#v, want transparent", patternGap)
	}
	maskExcluded := color.NRGBAModel.Convert(img.At(2, 5)).(color.NRGBA)
	if maskExcluded.A != 0 {
		t.Fatalf("Pattern-backed marker outside host Mask = %#v, want transparent", maskExcluded)
	}
	clipExcluded := color.NRGBAModel.Convert(img.At(9, 5)).(color.NRGBA)
	if clipExcluded.A != 0 {
		t.Fatalf("Pattern-backed marker outside host ClipPath = %#v, want transparent", clipExcluded)
	}
}


// L633: a failed host feImage after contextual Pattern-backed Marker paint
// must release render scopes and permit a same-tree, same-budget retry.
func TestPatternMarkerFilterFailureReleasesCacheAndAllowsRetry(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="10" viewBox="0 0 14 10">
		<defs>
			<pattern id="retry-stripe" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<filter id="retry-host-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="14" height="10">
				<feImage href="#retry-missing-target" x="0" y="0" width="14" height="10" result="image"/>
				<feComposite in="SourceGraphic" in2="image" operator="in"/>
			</filter>
			<marker id="retry-pattern-marker" markerUnits="userSpaceOnUse" markerWidth="12" markerHeight="4"
				refX="4" refY="0" orient="0">
				<rect x="0" y="0" width="12" height="4" fill="url(#retry-stripe)"/>
			</marker>
		</defs>
		<path d="M3 3 L4 4" fill="none" stroke="none"
			marker-end="url(#retry-pattern-marker)" filter="url(#retry-host-filter)"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	budget := &temporarySurfaceBudget{}
	dst := image.NewRGBA(image.Rect(0, 0, 14, 10))
	if _, _, err := renderTreeWithBudget(root, dst, budget); err == nil {
		t.Fatal("first render unexpectedly succeeded with an unresolved host feImage reference")
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		budget.activeReferenceScopes != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed Pattern/Marker/Filter render leaked state: masks=%v filters=%v scopes=%d pixels=%d",
			budget.maskStack, budget.filterStack, budget.activeReferenceScopes, budget.usedPixels)
	}
	if cache := budget.patternContexts; cache != nil {
		if len(cache.buildingDefinitions) != 0 {
			t.Fatalf("failed render retained Pattern build markers: %v", cache.buildingDefinitions)
		}
		for key, entry := range cache.entries {
			if entry.tile == nil || entry.bounds != entry.tile.Bounds() || entry.pixels <= 0 || entry.release == nil {
				t.Fatalf("failed host Filter left an incomplete Pattern cache entry for key %#v: %#v", key, entry)
			}
		}
	}

	var feImage *svgNode
	var findFeImage func(*svgNode)
	findFeImage = func(node *svgNode) {
		if node == nil || feImage != nil {
			return
		}
		if node.name == "feImage" {
			feImage = node
			return
		}
		for _, child := range node.children {
			findFeImage(child)
		}
	}
	findFeImage(root)
	if feImage == nil {
		t.Fatal("parsed fixture is missing host feImage")
	}
	feImage.attrs["href"] = "#retry-image-target"
	var defs *svgNode
	var findDefs func(*svgNode)
	findDefs = func(node *svgNode) {
		if node == nil || defs != nil {
			return
		}
		if node.name == "defs" {
			defs = node
			return
		}
		for _, child := range node.children {
			findDefs(child)
		}
	}
	findDefs(root)
	if defs == nil {
		t.Fatal("parsed fixture is missing defs")
	}
	defs.children = append(defs.children, &svgNode{name: "rect", attrs: map[string]string{
		"id": "retry-image-target", "x": "0", "y": "0", "width": "14", "height": "10", "fill": "white",
	}})

	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("same-tree, same-budget retry failed: %v", err)
	}
	got := color.NRGBAModel.Convert(dst.At(4, 5)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("retried Pattern-backed Marker pixel = %#v, want opaque red", got)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		budget.activeReferenceScopes != 0 || budget.usedPixels != 0 {
		t.Fatalf("successful retry leaked state: masks=%v filters=%v scopes=%d pixels=%d",
			budget.maskStack, budget.filterStack, budget.activeReferenceScopes, budget.usedPixels)
	}
	if cache := budget.patternContexts; cache != nil {
		if len(cache.buildingDefinitions) != 0 {
			t.Fatalf("successful retry retained Pattern build markers: %v", cache.buildingDefinitions)
		}
		if len(cache.entries) == 0 {
			t.Fatal("successful retry did not retain a completed contextual Pattern tile")
		}
		for key, entry := range cache.entries {
			if entry.tile == nil || entry.bounds != entry.tile.Bounds() || entry.pixels <= 0 || entry.release == nil {
				t.Fatalf("successful retry published an incomplete Pattern cache entry for key %#v: %#v", key, entry)
			}
		}
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("Pattern cache close retained %d temporary pixels", budget.usedPixels)
	}
}


// L670: a Marker -> Mask -> Marker edge must terminate at the active Marker
// reference while unwinding the render-wide resource counter cleanly.
func TestMarkerMaskMarkerCrossReferenceCycleUnwinds(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<mask id="marker-mask" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4" mask-type="alpha">
				<rect x="0" y="0" width="4" height="4" fill="white"/>
				<path d="M0 2 L3 2" fill="none" stroke="white" marker-end="url(#recursive-marker)"/>
			</mask>
			<marker id="recursive-marker" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="4" fill="red" mask="url(#marker-mask)"/>
			</marker>
		</defs>
		<path d="M2 3 L3 3" fill="none" stroke="none" marker-end="url(#recursive-marker)"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	budget := &temporarySurfaceBudget{}
	dst := image.NewRGBA(image.Rect(0, 0, 12, 8))
	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("renderTreeWithBudget() cross-kind Marker/Mask cycle error = %v", err)
	}
	got := color.NRGBAModel.Convert(dst.At(4, 4)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("outer Marker after recursive Mask content = %#v, want opaque red", got)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		budget.activeReferenceScopes != 0 || budget.usedPixels != 0 {
		t.Fatalf("cross-kind Marker/Mask cycle leaked render state: masks=%v filters=%v scopes=%d pixels=%d",
			budget.maskStack, budget.filterStack, budget.activeReferenceScopes, budget.usedPixels)
	}
}


// L671: errors while rendering Marker descendants must release both the
// Marker reference scope and its isolated surface, allowing a same-budget retry.
func TestMarkerDescendantFailureReleasesReferenceAndAllowsRetry(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<marker id="retry-marker" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				refX="0" refY="0" orient="0">
				<rect id="marker-child" x="0" y="0" width="4" height="4" fill="red"
					transform="translate(1, 2, 3)"/>
			</marker>
		</defs>
		<path d="M2 3 L3 3" fill="none" stroke="none" marker-end="url(#retry-marker)"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	budget := &temporarySurfaceBudget{}
	dst := image.NewRGBA(image.Rect(0, 0, 12, 8))
	if _, _, err := renderTreeWithBudget(root, dst, budget); !errors.Is(err, ErrUnsupportedTransform) {
		t.Fatalf("first renderTreeWithBudget() error = %v, want ErrUnsupportedTransform", err)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		budget.activeReferenceScopes != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed Marker render leaked state: masks=%v filters=%v scopes=%d pixels=%d",
			budget.maskStack, budget.filterStack, budget.activeReferenceScopes, budget.usedPixels)
	}

	var markerChild *svgNode
	var findChild func(*svgNode)
	findChild = func(node *svgNode) {
		if node == nil {
			return
		}
		if node.attrs["id"] == "marker-child" {
			markerChild = node
			return
		}
		for _, child := range node.children {
			findChild(child)
		}
	}
	findChild(root)
	if markerChild == nil {
		t.Fatal("parsed fixture is missing Marker child")
	}
	delete(markerChild.attrs, "transform")

	if _, _, err := renderTreeWithBudget(root, dst, budget); err != nil {
		t.Fatalf("same-document, same-budget retry failed: %v", err)
	}
	got := color.NRGBAModel.Convert(dst.At(4, 4)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("retried Marker pixel = %#v, want opaque red", got)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		budget.activeReferenceScopes != 0 || budget.usedPixels != 0 {
		t.Fatalf("successful Marker retry leaked state: masks=%v filters=%v scopes=%d pixels=%d",
			budget.maskStack, budget.filterStack, budget.activeReferenceScopes, budget.usedPixels)
	}
}


// L733: Marker content inherits presentation properties from its resource ancestors.
func TestMarkerContentInheritsFillFromDefs(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs style="fill: red">
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="0">
				<path d="M0 -1 L3 -1 L3 1 L0 1 Z"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(Marker inherited fill): %v", err)
	}
	// Sample the interior of the marker body, away from antialiased edges.
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("Marker content inherited pixel = %#v, want opaque red", got)
	}
}


// L744: marker resource references participate in custom-property
// substitution, including missing-variable fallback and invalid-value unset.
func TestMarkerPropertiesResolveCustomProperties(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<g style="--marker-ref: url(#child)">
			<path id="valid" style="marker-start: var(--marker-ref)"/>
			<path id="fallback" style="marker-start: var(--missing-marker, url(#fallback))"/>
			<path id="invalid" marker-start="url(#presentation)" style="marker-start: var(--missing-marker)"/>
		</g>
	</svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	nodes := make(map[string]*svgNode)
	var visit func(*svgNode)
	visit = func(n *svgNode) {
		if n == nil { return }
		if id := n.attrs["id"]; id != "" { nodes[id] = n }
		for _, child := range n.children { visit(child) }
	}
	visit(root)
	for _, tc := range []struct{name, want string}{
		{name:"valid inherited custom property", want:"url(#child)"},
		{name:"valid var fallback", want:"url(#fallback)"},
		{name:"invalid winning declaration uses inherited initial", want:"none"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := map[string]string{
				"valid inherited custom property":"valid",
				"valid var fallback":"fallback",
				"invalid winning declaration uses inherited initial":"invalid",
			}[tc.name]
			got := computedMarkerProperty(nodes[id], "marker-start", "none", nil)
			if got != tc.want {
				t.Fatalf("computed marker-start = %q, want %q", got, tc.want)
			}
		})
	}
}


// L746: Marker resource children resolve currentColor from the Marker
// resource's computed color and inherited custom-property environment.
func TestMarkerCurrentColorUsesResourceCustomPropertyContext(t *testing.T) {
	render := func(t *testing.T, defsStyle, markerStyle, hostColor string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24">
			<defs style="` + defsStyle + `">
				<marker id="m" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="8" style="` + markerStyle + `">
					<rect width="8" height="8" fill="currentColor"/>
				</marker>
			</defs>
			<path d="M8 12 L24 12" fill="none" stroke="none" color="` + hostColor + `" marker-end="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 36, Height: 24})
		if err != nil { t.Fatalf("Render(Marker custom color context): %v", err) }
		return img
	}

	inheritedVariable := render(t, `--marker-paint: green`, `color: var(--marker-paint)`, "red")
	literalGreen := render(t, "", `color: green`, "blue")
	assertMarkerImagesEqual(t, inheritedVariable, literalGreen, "Marker color resolves inherited custom property and does not use host currentColor")

	invalidVariable := render(t, `color: blue`, `color: var(--missing-marker-color)`, "red")
	literalBlue := render(t, "", `color: blue`, "green")
	assertMarkerImagesEqual(t, invalidVariable, literalBlue, "invalid Marker color var() inherits resource ancestor color")
}


// L749: CSS-wide Marker reference keywords are interpreted after var()
// substitution; these inherited properties retain the parent's computed
// reference for inherit, unset, and invalid-at-computed-value declarations.
func TestMarkerPropertiesResolveCSSWideKeywordsAfterCustomProperties(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<g style="marker-start: url(#parent)">
			<path id="initial" style="marker-start: var(--missing-initial, initial)"/>
			<path id="inherit" style="marker-start: var(--missing-inherit, inherit)"/>
			<path id="unset" style="marker-start: var(--missing-unset, unset)"/>
			<path id="invalid" style="--mode: not-a-marker-value; marker-start: var(--mode)"/>
			<path id="fallback" style="marker-start: var(--missing-mode, initial)"/>
		</g>
	</svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	nodes := make(map[string]*svgNode)
	var visit func(*svgNode)
	visit = func(n *svgNode) {
		if n == nil { return }
		if id := n.attrs["id"]; id != "" { nodes[id] = n }
		for _, child := range n.children { visit(child) }
	}
	visit(root)
	for _, tc := range []struct { id, want string }{
		{id: "initial", want: "none"},
		{id: "inherit", want: "url(#parent)"},
		{id: "unset", want: "url(#parent)"},
		{id: "invalid", want: "url(#parent)"},
		{id: "fallback", want: "none"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			got := computedMarkerProperty(nodes[tc.id], "marker-start", "url(#parent)", nil)
			if got != tc.want {
				t.Fatalf("computed marker-start = %q, want %q", got, tc.want)
			}
		})
	}
}


// L948: legacy clip:rect() is evaluated in Marker content user space after
// the marker viewport and reference-coordinate transforms have been applied.
func TestMarkerSVG11ClipRectUsesMarkerContentCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="4"
				refX="0" refY="0" orient="0" overflow="visible" clip="rect(0, 3, 4, 0)">
				<rect x="0" y="0" width="6" height="4" fill="red"/>
			</marker>
		</defs>
		<path d="M2 3 L4 3" fill="none" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(Marker clip:rect()): %v", err) }
	for _, point := range [][2]int{{5, 3}, {6, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("clipped Marker interior %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{7, 3}, {8, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 { t.Errorf("clipped Marker exterior %v = %#v, want transparent", point, got) }
	}
}

// SVG 1.1 clip:auto constrains a Marker to its viewport even if overflow is
// explicitly visible, independently of the Marker overflow property.
func TestMarkerSVG11ClipAutoClipsVisibleOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				refX="0" refY="0" orient="0" overflow="visible" clip="auto">
				<rect x="0" y="0" width="8" height="4" fill="green"/>
			</marker>
		</defs>
		<path d="M2 3 L4 3" fill="none" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(Marker clip:auto): %v", err) }
	inside := color.NRGBAModel.Convert(img.At(5, 3)).(color.NRGBA)
	if inside.G < 150 || inside.A < 240 { t.Fatalf("Marker viewport interior = %#v, want opaque green", inside) }
	outside := color.NRGBAModel.Convert(img.At(8, 3)).(color.NRGBA)
	if outside.A != 0 { t.Fatalf("Marker viewport exterior = %#v, want transparent", outside) }
}


// L1287: conditional attributes on a referenced Marker root do not suppress
// the marker instance; child graphics still use ordinary renderNode checks.
func TestMarkerConditionalAttributesDoNotDisableReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4"
		viewBox="0 0 8 4">
		<defs>
			<marker id="conditional-marker" markerUnits="userSpaceOnUse"
				markerWidth="4" markerHeight="4" refX="0" refY="0" orient="0"
				requiredFeatures="urn:renderer:unsupported"
				requiredExtensions="urn:renderer:unsupported" systemLanguage="fr">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"
					requiredFeatures="urn:renderer:unsupported"/>
				<rect x="0" y="-1" width="3" height="2" fill="green"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="black"
			marker-end="url(#conditional-marker)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4, Languages: []string{"en"}})
	if err != nil {
		t.Fatalf("Render(conditional Marker resource root): %v", err)
	}
	got := img.RGBAAt(5, 2)
	if got.G < 100 || got.R > 40 || got.A < 240 {
		t.Fatalf("eligible Marker child at (5,2) = %#v, want opaque green", got)
	}
}

// L1379: marker longhands and the marker shorthand use the shared
// post-substitution cascade resolver, so var()-produced revert-layer rolls
// back the winning layer before the marker reference is computed.
func TestComputedMarkerPropertyVarFallbackRevertLayer(t *testing.T) {
	cases := []struct {
		name, stylesheet, inlineStyle, hintName, hintValue, want string
	}{
		{
			name: "stylesheet longhand rolls back to lower named layer",
			stylesheet: "@layer base, override; @layer base { #target { marker-start: url(#base); } } @layer override { #target { marker-start: var(--missing, revert-layer); } }",
			want: "url(#base)",
		},
		{
			name: "stylesheet shorthand rolls back to lower longhand",
			stylesheet: "@layer base, override; @layer base { #target { marker-start: url(#base); } } @layer override { #target { marker: var(--missing, revert-layer); } }",
			want: "url(#base)",
		},
		{
			name: "inline longhand rolls back unlayered layer to named layer",
			stylesheet: "@layer base { #target { marker-start: url(#base); } }",
			inlineStyle: "marker-start: var(--missing, revert-layer)",
			want: "url(#base)",
		},
		{
			name: "exhausted author layers reveal presentation hint",
			stylesheet: "@layer only { #target { marker-start: var(--missing, revert-layer); } }",
			hintName: "marker-start",
			hintValue: "url(#hint)",
			want: "url(#hint)",
		},
		{
			name: "shorthand presentation hint remains a lower-priority source",
			stylesheet: "@layer only { #target { marker-start: var(--missing, revert-layer); } }",
			hintName: "marker",
			hintValue: "url(#hint)",
			want: "url(#hint)",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}}
			if tc.stylesheet != "" {
				root.children = []*svgNode{{name: "style", text: tc.stylesheet, parent: root}}
			}
			attrs := map[string]string{"id": "target"}
			if tc.inlineStyle != "" {
				attrs["style"] = tc.inlineStyle
			}
			if tc.hintName != "" {
				attrs[tc.hintName] = tc.hintValue
			}
			node := &svgNode{name: "path", attrs: attrs, parent: root}
			got := computedMarkerProperty(node, "marker-start", "url(#parent)", nil)
			if got != tc.want {
				t.Fatalf("computed marker-start = %q, want %q", got, tc.want)
			}
		})
	}
}


// L1478: compare the complete rendered Marker instance, not only the
// parser's tangent metadata, against the equivalent explicit SVG orientation.
func renderArcMarkerOrientationFixture(t *testing.T, orient, transform, pathData string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
				refX="0" refY="3" orient="` + orient + `">
				<path d="M0 0 L6 3 L0 6 Z" fill="red"/>
			</marker>
		</defs>
		<g transform="` + transform + `">
			<path d="` + pathData + `" fill="none" stroke="none" marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 24})
	if err != nil {
		t.Fatalf("Render(arc Marker orient=%q transform=%q path=%q): %v", orient, transform, pathData, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestRenderedArcMarkerAutoMatchesExplicitAnalyticTangent(t *testing.T) {
	const arc = "M5 10 A5 5 0 0 1 15 10"
	got := renderArcMarkerOrientationFixture(t, "auto", "", arc)
	want := renderArcMarkerOrientationFixture(t, "90deg", "", arc)
	if !bytes.Equal(got, want) {
		t.Fatal("arc Marker orient=auto raster differs from explicit 90-degree analytic endpoint tangent")
	}
}

func TestRenderedTransformedArcMarkerAutoTransformsWithParentGroup(t *testing.T) {
	const arc = "M5 10 A5 5 0 0 1 15 10"
	const transform = "rotate(90 10 10)"
	// The arc's local endpoint tangent is 90 degrees. The parent group
	// rotates both the path and its Marker instance, so the explicit
	// orientation remains 90 degrees in the element's local coordinate space.
	got := renderArcMarkerOrientationFixture(t, "auto", transform, arc)
	want := renderArcMarkerOrientationFixture(t, "90deg", transform, arc)
	if !bytes.Equal(got, want) {
		t.Fatal("transformed arc Marker orient=auto raster differs from explicit local 90-degree endpoint tangent")
	}
	untransformed := renderArcMarkerOrientationFixture(t, "auto", "", arc)
	if bytes.Equal(got, untransformed) {
		t.Fatal("parent group rotation did not change the rendered arc Marker instance")
	}
}

func renderClosedPathMarkerOrientationFixture(t *testing.T, startOrient, midOrient, endOrient string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24">
		<defs>
			<marker id="start" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6" refX="0" refY="3" orient="` + startOrient + `"><path d="M0 0 L6 3 L0 6 Z" fill="red"/></marker>
			<marker id="mid" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6" refX="0" refY="3" orient="` + midOrient + `"><path d="M0 0 L6 3 L0 6 Z" fill="green"/></marker>
			<marker id="end" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6" refX="0" refY="3" orient="` + endOrient + `"><path d="M0 0 L6 3 L0 6 Z" fill="blue"/></marker>
		</defs>
		<path d="M4 4 L12 4 L12 12 Z" fill="none" stroke="none"
			marker-start="url(#start)" marker-mid="url(#mid)" marker-end="url(#end)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 24})
	if err != nil {
		t.Fatalf("Render(closed-path Marker start=%q mid=%q end=%q): %v", startOrient, midOrient, endOrient, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestRenderedClosedPathMarkerAutoMatchesEndpointTangents(t *testing.T) {
	got := renderClosedPathMarkerOrientationFixture(t, "auto", "auto", "auto")
	want := renderClosedPathMarkerOrientationFixture(t, "0deg", "45deg", "-135deg")
	if !bytes.Equal(got, want) {
		t.Fatal("closed-path Marker auto raster differs from explicit start, middle-join, and closing-end tangents")
	}
}

func TestRenderedZeroRadiusArcMarkerAutoFallsBackToChord(t *testing.T) {
	const arc = "M5 10 A0 5 0 0 1 15 10"
	got := renderArcMarkerOrientationFixture(t, "auto", "", arc)
	want := renderArcMarkerOrientationFixture(t, "0deg", "", arc)
	if !bytes.Equal(got, want) {
		t.Fatal("zero-radius arc Marker orient=auto raster differs from explicit chord direction")
	}
}


// L1481: rendered marker-mid instances at a zero-length segment inherit
// the nearest non-zero incoming and outgoing directions (45-degree bisector).
func TestRenderedZeroLengthMarkerMidAutoMatchesExplicitBisector(t *testing.T) {
	render := func(orient string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">
			<defs>
				<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6"
					refX="0" refY="3" orient="` + orient + `">
					<path d="M0 0 L6 3 L0 6 Z" fill="red"/>
				</marker>
			</defs>
			<path d="M3 4 L10 4 L10 4 L10 11" fill="none" stroke="none" marker-mid="url(#tip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 20, Height: 20})
		if err != nil {
			t.Fatalf("Render(zero-length marker-mid orient=%q): %v", orient, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	got := render("auto")
	want := render("45deg")
	if !bytes.Equal(got, want) {
		t.Fatal("zero-length marker-mid auto raster differs from the explicit 45-degree nearest-tangent bisector")
	}
}


// L1482: zero-length vertices at a closed-subpath seam must inherit
// tangents only within that subpath, with endpoint-specific orientation.
func TestMarkerAutoOrientationAcrossClosedSeamZeroLengthRuns(t *testing.T) {
	paths, err := parsePath("M0 0 L0 0 L10 0 L10 10 L0 0 L0 0 Z")
	if err != nil {
		t.Fatalf("parsePath(closed seam zero-length runs): %v", err)
	}
	if len(paths) != 1 || !paths[0].closed {
		t.Fatalf("paths = %#v, want one closed subpath", paths)
	}
	sub := paths[0]
	start := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, 0, sub.closed, 0)
	if math.Abs(start-0) > 1e-9 {
		t.Errorf("closed seam marker-start angle = %v, want first non-zero outgoing tangent 0", start)
	}
	end := markerOrientation("auto", sub.vertices, sub.incoming, sub.outgoing, len(sub.vertices)-1, sub.closed, 2)
	if math.Abs(end-(-135)) > 1e-9 {
		t.Errorf("closed seam marker-end angle = %v, want closing incoming tangent -135", end)
	}
}

// L1482: a zero-length subpath must not borrow a tangent from the next
// subpath when marker orientation is resolved.
func TestMarkerAutoOrientationDoesNotLeakAcrossSubpaths(t *testing.T) {
	paths, err := parsePath("M4 4 L4 4 L4 4 M8 8 L8 18")
	if err != nil {
		t.Fatalf("parsePath(multiple subpaths): %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("got %d subpaths, want 2", len(paths))
	}
	zero := paths[0]
	if got := markerOrientation("auto", zero.vertices, zero.incoming, zero.outgoing, 1, zero.closed, 1); math.Abs(got) > 1e-9 {
		t.Errorf("all-zero first subpath marker angle = %v, want default positive X 0; must not inherit next subpath", got)
	}
	vertical := paths[1]
	if got := markerOrientation("auto", vertical.vertices, vertical.incoming, vertical.outgoing, 0, vertical.closed, 0); math.Abs(got-90) > 1e-9 {
		t.Errorf("second subpath marker-start angle = %v, want independent vertical tangent 90", got)
	}
}


// L1483: after closepath, a drawing command starts a fresh subpath whose
// marker tangent metadata must match parsing that subpath independently.
func TestMarkerTangentsAfterClosepathMatchIndependentSubpath(t *testing.T) {
	tests := []struct {
		name, combined, standalone string
	}{
		{
			name: "absolute line after close",
			combined: "M0 0 L10 0 L10 10 Z L20 10",
			standalone: "M0 0 L20 10",
		},
		{
			name: "repeated close before line",
			combined: "M0 0 L10 0 L10 10 Z z L20 10",
			standalone: "M0 0 L20 10",
		},
		{
			name: "relative moveto after close",
			combined: "M0 0 L10 0 L10 10 Z m20 10 l20 0",
			standalone: "M20 10 l20 0",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			combined, err := parsePath(tc.combined)
			if err != nil {
				t.Fatalf("parsePath(combined): %v", err)
			}
			standalone, err := parsePath(tc.standalone)
			if err != nil {
				t.Fatalf("parsePath(standalone): %v", err)
			}
			if len(combined) != 2 || len(standalone) != 1 {
				t.Fatalf("subpath counts = %d/%d, want 2/1", len(combined), len(standalone))
			}
			got, want := combined[1], standalone[0]
			if got.closed || want.closed {
				t.Fatal("continuation subpaths must remain open")
			}
			if len(got.vertices) != len(want.vertices) ||
				len(got.incoming) != len(want.incoming) ||
				len(got.outgoing) != len(want.outgoing) {
				t.Fatalf("marker metadata lengths differ: combined vertices/incoming/outgoing=%d/%d/%d, standalone=%d/%d/%d",
					len(got.vertices), len(got.incoming), len(got.outgoing),
					len(want.vertices), len(want.incoming), len(want.outgoing))
			}
			for i := range got.vertices {
				if got.vertices[i] != want.vertices[i] ||
					got.incoming[i] != want.incoming[i] ||
					got.outgoing[i] != want.outgoing[i] {
					t.Errorf("vertex %d metadata = point %#v incoming %#v outgoing %#v; standalone = %#v/%#v/%#v",
						i, got.vertices[i], got.incoming[i], got.outgoing[i],
						want.vertices[i], want.incoming[i], want.outgoing[i])
				}
				for _, position := range []int{0, 1, 2} {
					gotAngle := markerOrientation("auto", got.vertices, got.incoming, got.outgoing, i, got.closed, position)
					wantAngle := markerOrientation("auto", want.vertices, want.incoming, want.outgoing, i, want.closed, position)
					if math.IsNaN(gotAngle) || math.IsInf(gotAngle, 0) ||
						math.Abs(gotAngle-wantAngle) > 1e-9 {
						t.Errorf("position %d at vertex %d angle = %v, standalone = %v",
							position, i, gotAngle, wantAngle)
					}
				}
			}
		})
	}
}

// L1484 — non-finite and syntactically invalid marker viewport lengths use
// the initial 3-unit value; finite negative values remain errors.
func TestMarkerViewportLengthNonFiniteAndMalformedFallback(t *testing.T) {
	tests := []struct {
		name string
		raw string
	}{
		{name: "nan token", raw: "NaN"},
		{name: "positive infinity token", raw: "Infinity"},
		{name: "negative infinity token", raw: "-Infinity"},
		{name: "overflowing number", raw: "1e999"},
		{name: "overflowing percentage", raw: "1e999%"},
		{name: "unsupported calc expression", raw: "calc(1px + 2px)"},
		{name: "unknown unit", raw: "2qu"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := markerViewportLength(tt.raw, 20)
			if err != nil {
				t.Fatalf("markerViewportLength(%q) error = %v, want initial-value fallback", tt.raw, err)
			}
			if got != 3 {
				t.Fatalf("markerViewportLength(%q) = %v, want default 3", tt.raw, got)
			}
		})
	}
}

func TestRenderMarkerViewportNonFiniteValuesMatchDefaultDimensions(t *testing.T) {
	render := func(width, height string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="` + width + `" markerHeight="` + height + `" refX="0" refY="0" orient="0">
				<rect width="3" height="3" fill="red"/>
			</marker></defs>
			<path d="M8 12 H16" fill="none" stroke="none" marker-end="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 40, Height: 24})
		if err != nil {
			t.Fatalf("Render(markerWidth=%q, markerHeight=%q): %v", width, height, err)
		}
		return img
	}
	want := render("3", "3")
	for _, tt := range []struct{name, width, height string}{
		{name: "NaN width", width: "NaN", height: "3"},
		{name: "Infinity width", width: "Infinity", height: "3"},
		{name: "overflow width", width: "1e999", height: "3"},
		{name: "unknown width unit", width: "2qu", height: "3"},
		{name: "NaN height", width: "3", height: "NaN"},
		{name: "negative infinity height", width: "3", height: "-Infinity"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assertMarkerImagesEqual(t, render(tt.width, tt.height), want, "invalid/non-finite marker dimension falls back to 3")
		})
	}
}

// L1485 — asymmetric percentages resolve against the active nested viewBox,
// not the outer canvas or a transformed referencing path.
func TestMarkerViewportPercentagesUseActiveViewBoxBeforeElementTransforms(t *testing.T) {
	render := func(width, height string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="160" height="120">
			<svg x="12" y="10" width="40" height="20" viewBox="10 20 80 40">
				<defs><marker id="active-viewport" markerUnits="userSpaceOnUse"
					markerWidth="` + width + `" markerHeight="` + height + `"
					viewBox="0 0 20 30" preserveAspectRatio="none" refX="0" refY="15" orient="0">
					<rect width="20" height="30" fill="red"/>
				</marker></defs>
				<g transform="translate(3 2) scale(1.7 0.6)">
					<path d="M20 35 H30" fill="none" stroke="none"
						marker-end="url(#active-viewport)"/>
				</g>
			</svg>
		</svg>`)
		img, err := Render(src, Options{Width: 160, Height: 120})
		if err != nil {
			t.Fatalf("Render(markerWidth=%q, markerHeight=%q): %v", width, height, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	// The nested SVG's active viewBox is 80×40, so 25%×75% is
	// equivalent to 20×30 user units. The outer canvas is 160×120.
	percent := render("25%", "75%")
	absolute := render("20", "30")
	if !bytes.Equal(percent, absolute) {
		t.Fatal("marker percentages differ from absolute dimensions based on the active nested viewBox")
	}
}

// L1486 — markerUnits strokeWidth scales the viewport as a whole, including
// viewBox/preserveAspectRatio mapping and viewport clipping.
func TestMarkerStrokeWidthScalingComposesWithViewBoxMeetAndClipping(t *testing.T) {
	render := func(units, width, height string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24">
			<defs><marker id="scaled-viewbox" markerUnits="` + units + `"
				markerWidth="` + width + `" markerHeight="` + height + `"
				viewBox="0 0 4 2" preserveAspectRatio="xMidYMid meet"
				refX="0" refY="1" orient="0" overflow="hidden">
				<rect x="-2" y="-1" width="8" height="4" fill="red"/>
			</marker></defs>
			<path d="M8 12 H12" fill="none" stroke="none" stroke-width="2"
				marker-end="url(#scaled-viewbox)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 40, Height: 24})
		if err != nil { t.Fatalf("Render(units=%q width=%q height=%q): %v", units, width, height, err) }
		return append([]byte(nil), img.Pix...)
	}
	// A 4×4 marker viewport scaled by strokeWidth=2 must be raster-identical
	// to an 8×8 userSpaceOnUse viewport with the same marker content.
	got := render("strokeWidth", "4", "4")
	want := render("userSpaceOnUse", "8", "8")
	if !bytes.Equal(got, want) {
		t.Fatal("strokeWidth scaling differs from equivalent userSpaceOnUse viewport after viewBox meet and clipping")
	}
}

// L1487 — SVG 1.1 clip:auto is independent of Marker overflow, while
// clip:rect() is intersected with the viewport only when overflow clips it.
func TestMarkerLegacyClipInteractsWithOverflowVisibility(t *testing.T) {
	render := func(overflow, clip string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				refX="0" refY="0" orient="0" overflow="` + overflow + `" clip="` + clip + `">
				<rect x="0" y="0" width="8" height="4" fill="red"/>
			</marker></defs>
			<path d="M2 3 L4 3" fill="none" stroke="none" marker-end="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 16, Height: 8})
		if err != nil { t.Fatalf("Render(overflow=%q clip=%q): %v", overflow, clip, err) }
		return append([]byte(nil), img.Pix...)
	}
	autoVisible := render("visible", "auto")
	autoHidden := render("hidden", "auto")
	if !bytes.Equal(autoVisible, autoHidden) {
		t.Fatal("clip:auto must constrain the Marker viewport regardless of overflow visibility")
	}
	rectVisible := render("visible", "rect(0, 8, 4, 0)")
	rectHidden := render("hidden", "rect(0, 8, 4, 0)")
	if bytes.Equal(rectVisible, rectHidden) {
		t.Fatal("clip:rect() extending beyond the viewport must distinguish visible from hidden overflow")
	}
	// The Marker viewport begins at x=4 and ends at x=8. The legacy clip
	// extends to x=12, so only overflow=visible may paint at x=9.
	if got := rectVisible[(3*16+9)*4+3]; got == 0 {
		t.Fatal("overflow=visible with clip:rect() did not paint beyond the Marker viewport")
	}
	if got := rectHidden[(3*16+9)*4+3]; got != 0 {
		t.Fatal("overflow=hidden with clip:rect() painted beyond the Marker viewport")
	}
}

// L1488 — Marker clip:rect() resolves auto edges and negative coordinates in
// content user space; inverted and zero-area rectangles must paint nothing.
func TestMarkerSVG11ClipRectEdgeCases(t *testing.T) {
	tests := []struct {
		name, clip string
		wantOutside bool
		wantInterior bool
	}{
		{name: "auto right and bottom use viewport edges", clip: "rect(0, auto, auto, 0)", wantInterior: true},
		{name: "negative left edge expands clip outside viewport", clip: "rect(0, 8, 4, -2)", wantOutside: true, wantInterior: true},
		{name: "absolute px lengths match unitless coordinates", clip: "rect(0px, 8px, 4px, -2px)", wantOutside: true, wantInterior: true},
		{name: "inverted horizontal edges produce empty clip", clip: "rect(0, 2, 4, 4)"},
		{name: "zero width produces empty clip", clip: "rect(0, 4, 4, 4)"},
		{name: "zero height produces empty clip", clip: "rect(2, 8, 2, 0)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
				<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
					refX="0" refY="0" orient="0" overflow="visible" clip="` + tc.clip + `">
					<rect x="0" y="0" width="8" height="4" fill="red"/>
				</marker></defs>
				<path d="M2 3 L4 3" fill="none" stroke="none" marker-end="url(#m)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 16, Height: 8})
			if err != nil { t.Fatalf("Render(Marker clip=%q): %v", tc.clip, err) }
			outside := color.RGBAModel.Convert(img.At(9, 3)).(color.RGBA)
			inside := color.RGBAModel.Convert(img.At(5, 3)).(color.RGBA)
			if got := outside.A != 0; got != tc.wantOutside {
				t.Errorf("outside pixel alpha nonzero = %v, want %v (pixel %#v)", got, tc.wantOutside, outside)
			}
			if got := inside.A != 0; got != tc.wantInterior {
				t.Errorf("interior pixel alpha nonzero = %v, want %v (pixel %#v)", got, tc.wantInterior, inside)
			}
		})
	}
}

// L1489 — Marker clip is a non-inherited SVG 1.1 property; author CSS
// outranks presentation hints, and var() failures compute to unset.
func TestMarkerClipCascadeAndCustomPropertySubstitution(t *testing.T) {
	tests := []struct {
		name, markerAttrs, stylesheet, inlineStyle string
		wantOutside bool
	}{
		{
			name: "stylesheet overrides presentation attribute",
			markerAttrs: `clip="rect(0, 3, 4, 0)"`,
			stylesheet: `marker { clip: rect(0, 8, 4, 0); }`,
			wantOutside: true,
		},
		{
			name: "higher specificity stylesheet wins",
			markerAttrs: `class="wide" clip="rect(0, 3, 4, 0)"`,
			stylesheet: `marker { clip: rect(0, 3, 4, 0); } #m { clip: rect(0, 8, 4, 0); }`,
			wantOutside: true,
		},
		{
			name: "inline style overrides normal stylesheet",
			markerAttrs: `clip="rect(0, 3, 4, 0)"`,
			stylesheet: `marker { clip: rect(0, 3, 4, 0); }`,
			inlineStyle: `clip: rect(0, 8, 4, 0)`,
			wantOutside: true,
		},
		{
			name: "important stylesheet overrides normal inline style",
			markerAttrs: `clip="rect(0, 3, 4, 0)"`,
			stylesheet: `marker { clip: rect(0, 8, 4, 0) !important; }`,
			inlineStyle: `clip: rect(0, 3, 4, 0)`,
			wantOutside: true,
		},
		{
			name: "invalid higher specificity declaration is discarded before cascade",
			markerAttrs: `clip="rect(0, 8, 4, 0)"`,
			stylesheet: `marker { clip: rect(0, 8, 4, 0); } #m { clip: rect(0, 1vw, 4, 0); }`,
			wantOutside: true,
		},
		{
			name: "valid custom property substitution",
			markerAttrs: `clip="rect(0, 3, 4, 0)"`,
			stylesheet: `:root { --marker-clip: rect(0, 8, 4, 0); } marker { clip: var(--marker-clip); }`,
			wantOutside: true,
		},
		{
			name: "invalid custom property substitution computes to auto not presentation hint",
			markerAttrs: `clip="rect(0, 8, 4, 0)"`,
			stylesheet: `marker { clip: var(--missing-marker-clip); }`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
				<style>` + tc.stylesheet + `</style>
				<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
					refX="0" refY="0" orient="0" overflow="visible" ` + tc.markerAttrs + ` style="` + tc.inlineStyle + `">
					<rect x="0" y="0" width="8" height="4" fill="red"/>
				</marker></defs>
				<path d="M2 3 L4 3" fill="none" stroke="none" marker-end="url(#m)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 16, Height: 8})
			if err != nil {
				t.Fatalf("Render(Marker clip cascade): %v", err)
			}
			got := color.RGBAModel.Convert(img.At(9, 3)).(color.RGBA).A != 0
			if got != tc.wantOutside {
				t.Errorf("outside viewport pixel painted = %v, want %v", got, tc.wantOutside)
			}
		})
	}
}


// L1490 — SVG 1.1 clip is non-inherited with initial value auto. Explicit
// CSS-wide keywords and revert-layer must resolve before presentation hints.
func TestMarkerClipCSSWideKeywordsAndLayerRollback(t *testing.T) {
	tests := []struct {
		name, stylesheet, markerAttrs, markerStyle, want string
	}{
		{name: "explicit inherit uses parent computed value", markerStyle: "clip: inherit", want: "rect(0, 6, 4, 0)"},
		{name: "initial selects auto", markerStyle: "clip: initial", want: "auto"},
		{name: "unset selects non-inherited initial value", markerStyle: "clip: unset", want: "auto"},
		{name: "author revert selects initial rather than presentation hint", markerAttrs: `clip="rect(0, 8, 4, 0)"`, markerStyle: "clip: revert", want: "auto"},
		{
			name: "revert-layer exposes lower named layer",
			stylesheet: `@layer base { marker { clip: rect(0, 6, 4, 0); } }
				@layer theme { marker { clip: revert-layer; } }`,
			want: "rect(0, 6, 4, 0)",
		},
		{
			name: "revert-layer exposes presentation hint when no lower author value exists",
			stylesheet: `@layer theme { marker { clip: revert-layer; } }`,
			markerAttrs: `clip="rect(0, 8, 4, 0)"`,
			want: "rect(0, 8, 4, 0)",
		},
		{name: "clip does not inherit without explicit inherit", want: "auto"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">`
			if tc.stylesheet != "" {
				src += `<style>` + tc.stylesheet + `</style>`
			}
			src += `<defs><marker id="m" ` + tc.markerAttrs + ` style="` + tc.markerStyle + `"/></defs></svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil {
				t.Fatalf("parseSVG(): %v", err)
			}
			var marker *svgNode
			var visit func(*svgNode)
			visit = func(node *svgNode) {
				if node == nil || marker != nil {
					return
				}
				if node.name == "marker" {
					marker = node
					return
				}
				for _, child := range node.children {
					visit(child)
				}
			}
			visit(root)
			if marker == nil {
				t.Fatal("parsed document has no Marker")
			}
			parent := svgStyle{clip: "rect(0, 6, 4, 0)", fontSize: 16, maskType: "luminance"}
			got := styleFor(marker, parent).clip
			if got != tc.want {
				t.Fatalf("computed Marker clip = %q, want %q", got, tc.want)
			}
		})
	}
}


// L1504: Marker clip rectangles use the Marker element's selected font metric.
func TestMarkerSVG11ClipBoundsUseSelectedFontXHeight(t *testing.T) {
	const fontSize = 20.0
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
	marker := &svgNode{name: "marker", attrs: map[string]string{
		"clip": "rect(0, 4ex, 4ex, 0)",
	}}
	style := styleFor(marker, svgStyle{
		fontSize: fontSize, fontFamily: "ViewportFace",
		fontWeight: "normal", fontStyle: "normal",
	})
	selectedXHeight, err := svgComputedFontXHeight(style, budget)
	if err != nil {
		t.Fatalf("svgComputedFontXHeight(): %v", err)
	}
	style.xHeight = selectedXHeight
	bounds, applies := svg11ClipBounds(style.clip, &svgNode{
		name: "svg", attrs: map[string]string{"viewBox": "0 0 64 64"},
	}, 64, 64, style.fontSize, style.xHeight)
	if !applies || !bounds.valid ||
		math.Abs(bounds.maxX-49.6) > 1e-9 ||
		math.Abs(bounds.maxY-49.6) > 1e-9 {
		t.Fatalf("Marker clip bounds=%#v applies=%v, want max=(49.6,49.6)", bounds, applies)
	}
}


// L1505: selected-font x-height is exercised through actual Marker placement and Render.
func TestMarkerRenderClipUsesSelectedFontXHeight(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 100, 80
	opts.FontProvider = selectedXHeightRenderTestFontProvider{face: &selectedXHeightRenderTestFontFace{}}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80">
		<defs>
			<marker id="m" markerUnits="userSpaceOnUse"
				markerWidth="64" markerHeight="64" refX="0" refY="0"
				viewBox="0 0 64 64"
				style="clip:rect(0,4ex,4ex,0);font-family:Example Sans;font-size:20px">
				<rect width="64" height="64" fill="red"/>
			</marker>
		</defs>
		<path d="M 10 10 L 20 10" fill="none" stroke="none"
			marker-end="url(#m)"/>
	</svg>`)
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(Marker selected-font clip): %v", err)
	}
	// 45px from the Marker origin lies between the 0.5em fallback edge (40px)
	// and the selected 0.62em edge (49.6px), so this pixel distinguishes them.
	inside := color.NRGBAModel.Convert(img.At(65, 55)).(color.NRGBA)
	if inside.R < 240 || inside.G > 20 || inside.B > 20 || inside.A < 240 {
		t.Fatalf("inside Marker clip pixel = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(75, 65)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("outside Marker clip pixel = %#v, want transparent", outside)
	}
}


// L1632 — SVG 2 keeps marker resources available for reference even when
// the marker element or an ancestor is display:none in the source tree.
func TestReferencedMarkerRendersWhenMarkerOrAncestorIsDisplayNone(t *testing.T) {
	render := func(definition string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12">
			<defs>` + definition + `</defs>
			<path d="M4 6 L8 6" fill="none" stroke="none" marker-end="url(#m)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 24, Height: 12})
		if err != nil { t.Fatalf("Render(marker definition %q): %v", definition, err) }
		return append([]byte(nil), img.Pix...)
	}
	marker := `<marker id="m" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="6" refX="0" refY="3" orient="0"><rect width="6" height="6" fill="red"/></marker>`
	visible := render(marker)
	if bytes.Equal(visible, make([]byte, len(visible))) {
		t.Fatal("visible referenced marker produced an empty image")
	}
	markerHidden := render(strings.Replace(marker, `id="m"`, `id="m" style="display:none"`, 1))
	if !bytes.Equal(markerHidden, visible) {
		t.Fatal("referenced marker with display:none must render identically to the visible resource")
	}
	ancestorHidden := render(`<g style="display:none">` + marker + `</g>`)
	if !bytes.Equal(ancestorHidden, visible) {
		t.Fatal("referenced marker beneath a display:none ancestor must remain available")
	}

	// The same resource-availability rule applies when display:none comes
	// from a stylesheet rather than an element-attached style declaration.
	stylesheetSrc := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12">
		<style>.hidden{display:none}</style>
		<defs><g class="hidden">` + marker + `</g></defs>
		<path d="M4 6 L8 6" fill="none" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	stylesheetImage, err := Render(stylesheetSrc, Options{Width: 24, Height: 12})
	if err != nil { t.Fatalf("Render(stylesheet-hidden Marker ancestor): %v", err) }
	if !bytes.Equal(stylesheetImage.Pix, visible) {
		t.Fatal("referenced marker beneath a stylesheet display:none ancestor must remain available")
	}
}


// L1636: the renderer and future resource-aware bounds estimator share this
// exact host-space Marker placement transform.
func TestMarkerPlacementMatricesShareRendererGeometry(t *testing.T) {
	vertex := pathPoint{x: 3, y: 4}
	host := matrix{a: 2, d: 3, e: 10, f: 20}
	placement, viewport, err := markerPlacementMatrices(vertex, 0, 2, host, false)
	if err != nil {
		t.Fatalf("markerPlacementMatrices() error = %v", err)
	}
	if got, want := placement, (matrix{a: 2, d: 2, e: 3, f: 4}); got != want {
		t.Errorf("placement = %#v, want %#v", got, want)
	}
	if got, want := viewport, (matrix{a: 4, d: 6, e: 16, f: 32}); got != want {
		t.Errorf("viewport = %#v, want %#v", got, want)
	}

	// A quarter-turn must rotate the Marker basis around the selected vertex.
	placement, _, err = markerPlacementMatrices(vertex, 90, 1, identity(), false)
	if err != nil {
		t.Fatalf("quarter-turn placement error = %v", err)
	}
	if math.Abs(placement.a) > 1e-12 || math.Abs(placement.d) > 1e-12 ||
		math.Abs(placement.b-1) > 1e-12 || math.Abs(placement.c+1) > 1e-12 ||
		placement.e != vertex.x || placement.f != vertex.y {
		t.Errorf("quarter-turn placement = %#v", placement)
	}

	// Non-scaling-stroke placement is already in host space and must not
	// receive the referencing element's transform a second time.
	placement, viewport, err = markerPlacementMatrices(vertex, 0, 2, host, true)
	if err != nil {
		t.Fatalf("non-scaling placement error = %v", err)
	}
	if viewport != placement {
		t.Errorf("non-scaling viewport = %#v, want placement %#v", viewport, placement)
	}
	if got, want := viewport, (matrix{a: 2, d: 2, e: 3, f: 4}); got != want {
		t.Errorf("non-scaling viewport = %#v, want %#v", got, want)
	}
}

func TestMarkerPlacementMatricesRejectInvalidGeometry(t *testing.T) {
	cases := []struct {
		name string
		vertex pathPoint
		angle, scale float64
		transform matrix
	}{
		{name: "non-finite vertex", vertex: pathPoint{x: math.NaN(), y: 0}, scale: 1, transform: identity()},
		{name: "negative scale", vertex: pathPoint{}, scale: -1, transform: identity()},
		{name: "non-finite angle", vertex: pathPoint{}, angle: math.Inf(1), scale: 1, transform: identity()},
		{name: "non-finite host transform", vertex: pathPoint{}, scale: 1, transform: matrix{a: math.NaN(), d: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := markerPlacementMatrices(tc.vertex, tc.angle, tc.scale, tc.transform, false); err == nil {
				t.Fatal("markerPlacementMatrices() error = nil, want unsupported transform")
			}
		})
	}
}


// L1637: Marker content mapping must reuse nested SVG viewBox mapping and
// apply refX/refY only after that mapping has been established.
func TestMarkerViewportContentMatrixAppliesViewBoxThenReferencePoint(t *testing.T) {
	markerSVG := &svgNode{name: "svg", attrs: map[string]string{
		"width": "200", "height": "100", "viewBox": "10 20 100 50",
		"preserveAspectRatio": "none",
	}}
	got, visible, err := markerViewportContentMatrix(markerSVG, identity(), 200, 100, 5, 7, 16, 16)
	if err != nil {
		t.Fatalf("markerViewportContentMatrix() error = %v", err)
	}
	if !visible {
		t.Fatal("marker viewport unexpectedly not visible")
	}
	// translate(-M(ref)) * M anchors the viewBox reference point (5,7) at the
	// viewport origin: M maps it to (-10,-26), then the translation adds
	// (10,26).
	want := matrix{a: 2, d: 2, e: -10, f: -14}
	if got != want {
		t.Errorf("mapped content matrix = %#v, want %#v", got, want)
	}
}

func TestMarkerViewportContentMatrixPreservesHiddenAndInvalidViewBox(t *testing.T) {
	t.Run("zero viewBox is non-rendering", func(t *testing.T) {
		markerSVG := &svgNode{name: "svg", attrs: map[string]string{
			"width": "20", "height": "10", "viewBox": "0 0 0 10",
		}}
		got, visible, err := markerViewportContentMatrix(markerSVG, identity(), 20, 10, 0, 0, 16, 16)
		if err != nil {
			t.Fatalf("markerViewportContentMatrix() error = %v", err)
		}
		if visible {
			t.Fatalf("visible = true, matrix = %#v; want non-rendering viewport", got)
		}
	})
	t.Run("invalid viewBox propagates", func(t *testing.T) {
		markerSVG := &svgNode{name: "svg", attrs: map[string]string{
			"width": "20", "height": "10", "viewBox": "0 0 nope 10",
		}}
		if _, _, err := markerViewportContentMatrix(markerSVG, identity(), 20, 10, 0, 0, 16, 16); err == nil {
			t.Fatal("markerViewportContentMatrix() error = nil, want invalid viewBox error")
		}
	})
}


// L1638: transformed Marker child paint bounds must use the renderer's
// content matrix and apply viewport clipping only when overflow requires it.
func TestMarkerPaintBoundsMapAndClipInHostSpace(t *testing.T) {
	content := floatBounds{minX: 0, minY: 0, maxX: 10, maxY: 20, valid: true}
	viewWorld := matrix{a: 0, b: 1, c: -1, d: 0, e: 100, f: 0}
	viewport := floatBounds{minX: 85, minY: 2, maxX: 95, maxY: 8, valid: true}

	visible, ok := markerPaintBoundsInHostSpace(content, viewWorld, viewport, false)
	if !ok {
		t.Fatal("overflow-visible bounds mapping unexpectedly failed")
	}
	wantVisible := floatBounds{minX: 80, minY: 0, maxX: 100, maxY: 10, valid: true}
	if visible != wantVisible {
		t.Errorf("overflow-visible bounds = %#v, want %#v", visible, wantVisible)
	}

	clipped, ok := markerPaintBoundsInHostSpace(content, viewWorld, viewport, true)
	if !ok {
		t.Fatal("viewport-clipped bounds mapping unexpectedly failed")
	}
	if clipped != viewport {
		t.Errorf("clipped bounds = %#v, want %#v", clipped, viewport)
	}
}

func TestMarkerPaintBoundsRejectInvalidInputsAndAllowEmptyContent(t *testing.T) {
	content := floatBounds{minX: 0, minY: 0, maxX: 10, maxY: 10, valid: true}
	if _, ok := markerPaintBoundsInHostSpace(content, matrix{a: math.NaN(), d: 1}, floatBounds{}, false); ok {
		t.Fatal("non-finite content matrix must be rejected")
	}
	if _, ok := markerPaintBoundsInHostSpace(content, identity(), floatBounds{}, true); ok {
		t.Fatal("invalid viewport clip must be rejected when clipping is requested")
	}
	got, ok := markerPaintBoundsInHostSpace(floatBounds{}, identity(), floatBounds{}, false)
	if !ok || got.valid {
		t.Fatalf("empty content bounds = %#v, ok = %v; want empty successful result", got, ok)
	}
}


// L1639: the Marker viewport clip rectangle is transformed by placement only;
// viewBox and refX/refY belong to content mapping, not viewport clipping.
func TestMarkerViewportBoundsMapWithPlacementOnly(t *testing.T) {
	placement := matrix{a: 0, b: 2, c: -3, d: 0, e: 100, f: 50}
	got, ok := markerViewportBoundsInHostSpace(placement, 20, 10)
	if !ok {
		t.Fatal("markerViewportBoundsInHostSpace() unexpectedly failed")
	}
	want := floatBounds{minX: 70, minY: 50, maxX: 100, maxY: 90, valid: true}
	if got != want {
		t.Errorf("viewport bounds = %#v, want %#v", got, want)
	}
}

func TestMarkerViewportBoundsRejectInvalidDimensionsAndTransforms(t *testing.T) {
	for _, tc := range []struct {
		name string
		m matrix
		w, h float64
	}{
		{name: "zero width", m: identity(), w: 0, h: 10},
		{name: "negative height", m: identity(), w: 10, h: -1},
		{name: "non-finite width", m: identity(), w: math.Inf(1), h: 10},
		{name: "non-finite transform", m: matrix{a: math.NaN(), d: 1}, w: 10, h: 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := markerViewportBoundsInHostSpace(tc.m, tc.w, tc.h); ok {
				t.Fatal("markerViewportBoundsInHostSpace() unexpectedly accepted invalid input")
			}
		})
	}
}


// L1640: Marker resource bounds must keep child content mapping separate from
// viewport placement, then intersect only when overflow clips the viewport.
func TestMarkerResourcePaintBoundsComposeContentAndViewportMappings(t *testing.T) {
	content := floatBounds{minX: -20, minY: 0, maxX: 20, maxY: 40, valid: true}
	// The placement matrix establishes the viewport in host space. The
	// content matrix is deliberately different because it includes viewBox
	// mapping and refX/refY translation.
	viewportWorld := matrix{a: 0, b: 2, c: -3, d: 0, e: 100, f: 50}
	viewWorld := matrix{a: 0, b: 1, c: -1, d: 0, e: 100, f: 50}

	visible, ok := markerResourcePaintBoundsInHostSpace(content, viewWorld, viewportWorld, 20, 10, false)
	if !ok {
		t.Fatal("overflow-visible Marker bounds unexpectedly failed")
	}
	wantVisible := floatBounds{minX: 60, minY: 30, maxX: 100, maxY: 70, valid: true}
	if visible != wantVisible {
		t.Fatalf("overflow-visible bounds = %#v, want %#v", visible, wantVisible)
	}

	clipped, ok := markerResourcePaintBoundsInHostSpace(content, viewWorld, viewportWorld, 20, 10, true)
	if !ok {
		t.Fatal("viewport-clipped Marker bounds unexpectedly failed")
	}
	wantClipped := floatBounds{minX: 70, minY: 50, maxX: 100, maxY: 70, valid: true}
	if clipped != wantClipped {
		t.Fatalf("viewport-clipped bounds = %#v, want %#v", clipped, wantClipped)
	}
	if clipped == visible {
		t.Fatal("clipped and overflow-visible Marker bounds must differ for this fixture")
	}
}

func TestMarkerResourcePaintBoundsValidateViewportEvenForVisibleOverflow(t *testing.T) {
	content := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	if _, ok := markerResourcePaintBoundsInHostSpace(content, identity(), identity(), 0, 10, false); ok {
		t.Fatal("zero-width Marker viewport must fail even when overflow is visible")
	}
	if _, ok := markerResourcePaintBoundsInHostSpace(content, matrix{a: math.NaN(), d: 1}, identity(), 10, 10, true); ok {
		t.Fatal("non-finite content transform must fail closed")
	}
}

func TestMarkerContentGeometryBoundsMeasuresStyledChildSubtree(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{
		"markerWidth":"12", "markerHeight":"8", "viewBox":"0 0 24 16",
	}}
	rect := &svgNode{name:"rect", attrs:map[string]string{
		"x":"2", "y":"3", "width":"6", "height":"4", "transform":"translate(5 7)",
	}}
	marker.children = []*svgNode{rect}
	bounds, err := markerContentGeometryBounds(marker, nil, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:7, minY:10, maxX:13, maxY:14, valid:true}
	if bounds != want { t.Fatalf("Marker content bounds = %#v, want %#v", bounds, want) }
}

func TestMarkerContentGeometryBoundsHonorsEmptyAndInvalidViewports(t *testing.T) {
	empty := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"0", "markerHeight":"8"}}
	if bounds, err := markerContentGeometryBounds(empty, nil, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16}); err != nil || bounds.valid {
		t.Fatalf("zero Marker viewport bounds = %#v, err %v; want empty without error", bounds, err)
	}
	invalid := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"-1", "markerHeight":"8"}}
	if _, err := markerContentGeometryBounds(invalid, nil, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16}); err == nil {
		t.Fatal("negative Marker viewport dimension must fail")
	}
}

func TestMarkerContentGeometryBoundsIncludesNestedUseInstance(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	target := &svgNode{name:"rect", attrs:map[string]string{
		"id":"shape", "x":"2", "y":"3", "width":"6", "height":"4", "transform":"translate(1 2)",
	}}
	use := &svgNode{name:"use", attrs:map[string]string{"href":"#shape", "x":"11", "y":"13"}}
	marker.children = []*svgNode{use}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"shape":target}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:14, minY:18, maxX:20, maxY:22, valid:true}
	if bounds != want { t.Fatalf("Marker nested use bounds = %#v, want %#v", bounds, want) }
}

func TestMarkerContentGeometryBoundsStopsCyclicUseReference(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	use := &svgNode{name:"use", attrs:map[string]string{"href":"#shape"}}
	marker.children = []*svgNode{use}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"shape":use}, map[string]bool{"shape":true},
		100, 100, 16, 16, nil, svgStyle{fontSize:16})
	if err != nil { t.Fatal(err) }
	if bounds.valid { t.Fatalf("cyclic use must contribute no bounds, got %#v", bounds) }
}

func TestMarkerResourcePaintBoundsIntersectsContentClipInMappedSpace(t *testing.T) {
	content := floatBounds{minX:0, minY:0, maxX:10, maxY:10, valid:true}
	contentClip := floatBounds{minX:2, minY:3, maxX:6, maxY:8, valid:true}
	viewWorld := matrix{a:1, d:1, e:10, f:20}
	viewportWorld := matrix{a:1, d:1, e:10, f:20}
	bounds, ok := markerResourcePaintBoundsWithClipInHostSpace(content, viewWorld, viewportWorld,
		20, 20, contentClip, true, true)
	if !ok { t.Fatal("valid content clip and viewport should produce bounds") }
	want := floatBounds{minX:12, minY:23, maxX:16, maxY:28, valid:true}
	if bounds != want { t.Fatalf("clipped Marker resource bounds = %#v, want %#v", bounds, want) }
}

func TestMarkerResourcePaintBoundsEmptyContentClipSuppressesPaint(t *testing.T) {
	content := floatBounds{minX:0, minY:0, maxX:10, maxY:10, valid:true}
	bounds, ok := markerResourcePaintBoundsWithClipInHostSpace(content, identity(), identity(),
		20, 20, floatBounds{}, true, false)
	if !ok { t.Fatal("empty clip is a valid no-paint result") }
	if bounds.valid { t.Fatalf("empty content clip should suppress paint, got %#v", bounds) }
}

func TestMarkerClipPathBoundsInContentSpaceMeasuresGeometryAndTransform(t *testing.T) {
	clip := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clipPathUnits":"userSpaceOnUse", "transform":"translate(3 4)"}}
	rect := &svgNode{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{"x":"2","y":"5","width":"7","height":"6","transform":"translate(1 2)"}}
	clip.children = []*svgNode{rect}
	bounds, supported, err := markerClipPathBoundsInContentSpace(clip, nil, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16})
	if err != nil { t.Fatal(err) }
	if !supported { t.Fatal("userSpaceOnUse geometry clipPath should be supported") }
	want := floatBounds{minX:6,minY:11,maxX:13,maxY:17,valid:true}
	if bounds != want { t.Fatalf("clipPath bounds = %#v, want %#v", bounds, want) }
}

func TestMarkerClipPathBoundsRejectsObjectBoundingBoxAndIndirectUse(t *testing.T) {
	objectBox := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clipPathUnits":"objectBoundingBox"}}
	if _, supported, err := markerClipPathBoundsInContentSpace(objectBox, nil, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16}); err != nil || supported {
		t.Fatalf("objectBoundingBox clipPath should remain unsupported, supported=%v err=%v", supported, err)
	}
	clip := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI}
	indirect := &svgNode{name:"use", namespaceURI:svgNamespaceURI, attrs:map[string]string{"href":"#group"}}
	clip.children = []*svgNode{indirect}
	group := &svgNode{name:"g", namespaceURI:svgNamespaceURI}
	if _, supported, err := markerClipPathBoundsInContentSpace(clip, map[string]*svgNode{"group":group}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16}); err != nil || supported {
		t.Fatalf("indirect clipPath use should remain unsupported, supported=%v err=%v", supported, err)
	}
}

func TestMarkerChildClipPathBoundsIntersectsReferencedClip(t *testing.T) {
	child := &svgNode{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clip-path":"url(#clip)"}}
	clip := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clipPathUnits":"userSpaceOnUse"}}
	clip.children = []*svgNode{{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{"x":"4","y":"3","width":"5","height":"8"}}}
	ids := map[string]*svgNode{"clip":clip}
	paint := floatBounds{minX:0,minY:0,maxX:20,maxY:20,valid:true}
	got, supported, err := markerChildClipPathBounds(child, paint, ids, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16})
	if err != nil { t.Fatal(err) }
	if !supported { t.Fatal("supported user-space clipPath should be accepted") }
	want := floatBounds{minX:4,minY:3,maxX:9,maxY:11,valid:true}
	if got != want { t.Fatalf("clipped child bounds = %#v, want %#v", got, want) }
}

func TestMarkerChildClipPathBoundsFailsClosedForUnsupportedReference(t *testing.T) {
	child := &svgNode{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clip-path":"url(#missing)"}}
	paint := floatBounds{minX:0,minY:0,maxX:10,maxY:10,valid:true}
	if _, supported, err := markerChildClipPathBounds(child, paint, nil, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16}); err != nil || supported {
		t.Fatalf("missing clipPath should be rejected, supported=%v err=%v", supported, err)
	}
}

func TestMarkerSubtreeHasNestedClipPathDetectsGroupDescendant(t *testing.T) {
	group := &svgNode{name:"g", namespaceURI:svgNamespaceURI}
	group.children = []*svgNode{{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clip-path":"url(#clip)"}}}
	if !markerSubtreeHasNestedClipPath(group, nil, nil) {
		t.Fatal("nested descendant clip-path must be detected")
	}
}

func TestMarkerSubtreeHasNestedClipPathFollowsUseReference(t *testing.T) {
	use := &svgNode{name:"use", namespaceURI:svgNamespaceURI, attrs:map[string]string{"href":"#shape"}}
	target := &svgNode{name:"g", namespaceURI:svgNamespaceURI}
	target.children = []*svgNode{{name:"circle", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clip-path":"url(#clip)"}}}
	if !markerSubtreeHasNestedClipPath(use, map[string]*svgNode{"shape":target}, nil) {
		t.Fatal("clip-path inside referenced use target must be detected")
	}
}

func TestMarkerSubtreeHasNestedClipPathDetectsReferenceCycle(t *testing.T) {
	use := &svgNode{name:"use", namespaceURI:svgNamespaceURI, attrs:map[string]string{"href":"#self"}}
	if !markerSubtreeHasNestedClipPath(use, map[string]*svgNode{"self":use}, nil) {
		t.Fatal("cyclic use reference must fail closed")
	}
}

func TestMarkerClipPathBoundsRejectsNestedClipPathOnResourceAndChild(t *testing.T) {
	for _, tc := range []struct {
		name string
		resourceAttrs map[string]string
		childAttrs map[string]string
	}{
		{name:"resource", resourceAttrs:map[string]string{"clip-path":"url(#outer)"}},
		{name:"child", childAttrs:map[string]string{"clip-path":"url(#inner)"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clip := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:tc.resourceAttrs}
			clip.children = []*svgNode{{name:"rect", namespaceURI:svgNamespaceURI, attrs:tc.childAttrs}}
			if _, supported, err := markerClipPathBoundsInContentSpace(clip, nil, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16}); err != nil || supported {
				t.Fatalf("nested clipPath reference must be rejected, supported=%v err=%v", supported, err)
			}
		})
	}
}


func TestMarkerObjectBoundingBoxClipPathMapsNormalizedGeometry(t *testing.T) {
	child := &svgNode{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{"x":"10","y":"20","width":"40","height":"20","clip-path":"url(#clip)"}}
	clip := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clipPathUnits":"objectBoundingBox"}}
	clip.children = []*svgNode{{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{"x":"0.25","y":"0.25","width":"0.5","height":"0.5"}}}
	paint := floatBounds{minX:10,minY:20,maxX:50,maxY:40,valid:true}
	got, supported, err := markerChildClipPathBounds(child, paint, map[string]*svgNode{"clip":clip}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16})
	if err != nil { t.Fatal(err) }
	if !supported { t.Fatal("supported objectBoundingBox clipPath should be accepted") }
	want := floatBounds{minX:20,minY:25,maxX:40,maxY:35,valid:true}
	if got != want { t.Fatalf("objectBoundingBox clipped bounds = %#v, want %#v", got, want) }
}

func TestMarkerObjectBoundingBoxClipPathRejectsDegenerateTargetBounds(t *testing.T) {
	clip := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clipPathUnits":"objectBoundingBox"}}
	clip.children = []*svgNode{{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{"width":"1","height":"1"}}}
	zero := floatBounds{minX:0,minY:0,maxX:0,maxY:10,valid:true}
	if _, supported, err := markerClipPathBoundsInContentSpace(clip, nil, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16}, zero); err != nil || supported {
		t.Fatalf("degenerate object bounds must be rejected, supported=%v err=%v", supported, err)
	}
}

func TestMarkerObjectBoundingBoxClipPathRejectsAbsoluteLengthUnits(t *testing.T) {
	child := &svgNode{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{"x":"0","y":"0","width":"20","height":"10","clip-path":"url(#clip)"}}
	clip := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clipPathUnits":"objectBoundingBox"}}
	clip.children = []*svgNode{{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{"width":"10px","height":"1"}}}
	paint := floatBounds{minX:0,minY:0,maxX:20,maxY:10,valid:true}
	if _, supported, err := markerChildClipPathBounds(child, paint, map[string]*svgNode{"clip":clip}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16}); err != nil || supported {
		t.Fatalf("absolute lengths must not be interpreted as normalized objectBoundingBox units, supported=%v err=%v", supported, err)
	}
}

func TestMarkerObjectBoundingBoxClipPathAppliesClipTransformBeforeBBoxMapping(t *testing.T) {
	child := &svgNode{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"x":"10", "y":"20", "width":"40", "height":"20", "clip-path":"url(#clip)",
	}}
	clip := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"clipPathUnits":"objectBoundingBox", "transform":"translate(0.1 0.1)",
	}}
	clip.children = []*svgNode{{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"x":"0.25", "y":"0.25", "width":"0.5", "height":"0.5",
	}}}
	paint := floatBounds{minX:10, minY:20, maxX:50, maxY:40, valid:true}
	got, supported, err := markerChildClipPathBounds(child, paint,
		map[string]*svgNode{"clip":clip}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16})
	if err != nil { t.Fatal(err) }
	if !supported { t.Fatal("transformed objectBoundingBox clipPath should be supported") }
	want := floatBounds{minX:24, minY:27, maxX:44, maxY:37, valid:true}
	if got != want { t.Fatalf("transformed objectBoundingBox clipped bounds = %#v, want %#v", got, want) }
}

func TestMarkerObjectBoundingBoxClipPathSupportsPolygonPoints(t *testing.T) {
	child := &svgNode{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"x":"10", "y":"20", "width":"40", "height":"20", "clip-path":"url(#clip)",
	}}
	clip := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"clipPathUnits":"objectBoundingBox",
	}}
	clip.children = []*svgNode{{name:"polygon", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"points":"0.25,0.25 0.75,0.25 0.75,0.75 0.25,0.75",
	}}}
	paint := floatBounds{minX:10, minY:20, maxX:50, maxY:40, valid:true}
	got, supported, err := markerChildClipPathBounds(child, paint,
		map[string]*svgNode{"clip":clip}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16})
	if err != nil { t.Fatal(err) }
	if !supported { t.Fatal("polygon objectBoundingBox clipPath should be supported") }
	want := floatBounds{minX:20, minY:25, maxX:40, maxY:35, valid:true}
	if got != want { t.Fatalf("polygon objectBoundingBox clipped bounds = %#v, want %#v", got, want) }
}

func TestMarkerObjectBoundingBoxClipPathRejectsMalformedPolygonPoints(t *testing.T) {
	child := &svgNode{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"width":"20", "height":"10", "clip-path":"url(#clip)",
	}}
	clip := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"clipPathUnits":"objectBoundingBox",
	}}
	clip.children = []*svgNode{{name:"polygon", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"points":"0 0 1 nope 1 1",
	}}}
	paint := floatBounds{minX:0, minY:0, maxX:20, maxY:10, valid:true}
	if _, supported, err := markerChildClipPathBounds(child, paint,
		map[string]*svgNode{"clip":clip}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16}); err != nil || supported {
		t.Fatalf("malformed polygon points must be rejected, supported=%v err=%v", supported, err)
	}
}


func TestMarkerClipPathComposesNestedChildClipPaths(t *testing.T) {
	child := &svgNode{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"x":"0", "y":"0", "width":"20", "height":"20", "clip-path":"url(#outer)",
	}}
	outer := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clipPathUnits":"userSpaceOnUse"}}
	outer.children = []*svgNode{{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"x":"2", "y":"2", "width":"16", "height":"16", "clip-path":"url(#inner)",
	}}}
	inner := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clipPathUnits":"userSpaceOnUse"}}
	inner.children = []*svgNode{{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"x":"5", "y":"4", "width":"8", "height":"10",
	}}}
	ids := map[string]*svgNode{"outer":outer, "inner":inner}
	paint := floatBounds{minX:0,minY:0,maxX:20,maxY:20,valid:true}
	got, supported, err := markerChildClipPathBounds(child, paint, ids, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16})
	if err != nil { t.Fatal(err) }
	if !supported { t.Fatal("nested direct-child clipPath should be supported") }
	want := floatBounds{minX:5,minY:4,maxX:13,maxY:14,valid:true}
	if got != want { t.Fatalf("nested clipped bounds = %#v, want %#v", got, want) }
}

func TestMarkerClipPathNestedChildCycleFailsClosed(t *testing.T) {
	child := &svgNode{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"width":"20", "height":"20", "clip-path":"url(#a)",
	}}
	a := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clipPathUnits":"userSpaceOnUse"}}
	b := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clipPathUnits":"userSpaceOnUse"}}
	a.children = []*svgNode{{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"width":"20", "height":"20", "clip-path":"url(#b)",
	}}}
	b.children = []*svgNode{{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"width":"20", "height":"20", "clip-path":"url(#a)",
	}}}
	ids := map[string]*svgNode{"a":a, "b":b}
	paint := floatBounds{minX:0,minY:0,maxX:20,maxY:20,valid:true}
	if _, supported, err := markerChildClipPathBounds(child, paint, ids, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16}); err != nil || supported {
		t.Fatalf("cyclic nested clipPath must fail closed, supported=%v err=%v", supported, err)
	}
}


func TestMarkerClipPathNestedClipThroughUseRemainsFailClosed(t *testing.T) {
	use := &svgNode{name:"use", namespaceURI:svgNamespaceURI, attrs:map[string]string{"href":"#shape"}}
	target := &svgNode{name:"rect", namespaceURI:svgNamespaceURI, attrs:map[string]string{
		"width":"10", "height":"10", "clip-path":"url(#nested)",
	}}
	clip := &svgNode{name:"clipPath", namespaceURI:svgNamespaceURI, attrs:map[string]string{"clipPathUnits":"userSpaceOnUse"}}
	clip.children = []*svgNode{use}
	ids := map[string]*svgNode{"shape":target}
	if _, supported, err := markerClipPathBoundsInContentSpace(clip, ids, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16}); err != nil || supported {
		t.Fatalf("clipPath use target with an uncomposed clip must fail closed, supported=%v err=%v", supported, err)
	}
}


func TestMarkerContentGeometryBoundsOmitsZeroOpacityResource(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{
		"markerWidth":"20", "markerHeight":"20", "opacity":"0",
	}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"width":"10", "height":"10",
	}}}
	bounds, err := markerContentGeometryBounds(marker, nil, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	if bounds.valid { t.Fatalf("zero-opacity Marker resource must have empty paint bounds, got %#v", bounds) }
}

func TestMarkerContentGeometryBoundsOmitsZeroOpacityDirectChild(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	transparent := &svgNode{name:"g", attrs:map[string]string{"opacity":"0"}}
	transparent.children = []*svgNode{{name:"rect", attrs:map[string]string{"width":"10", "height":"10"}}}
	visible := &svgNode{name:"rect", attrs:map[string]string{"x":"12", "y":"3", "width":"4", "height":"5"}}
	marker.children = []*svgNode{transparent, visible}
	bounds, err := markerContentGeometryBounds(marker, nil, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:12,minY:3,maxX:16,maxY:8,valid:true}
	if bounds != want { t.Fatalf("zero-opacity child bounds = %#v, want %#v", bounds, want) }
}


func TestMarkerContentGeometryBoundsOmitsNestedZeroOpacityGroup(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	outer := &svgNode{name:"g"}
	transparent := &svgNode{name:"g", attrs:map[string]string{"opacity":"0"}}
	transparent.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"x":"1", "y":"2", "width":"10", "height":"8",
	}}}
	visible := &svgNode{name:"rect", attrs:map[string]string{
		"x":"14", "y":"3", "width":"4", "height":"5",
	}}
	outer.children = []*svgNode{transparent, visible}
	marker.children = []*svgNode{outer}
	bounds, err := markerContentGeometryBounds(marker, nil, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:14, minY:3, maxX:18, maxY:8, valid:true}
	if bounds != want { t.Fatalf("nested zero-opacity group bounds = %#v, want %#v", bounds, want) }
}


func TestMarkerContentGeometryBoundsClipsHiddenOverflowToViewBox(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{
		"markerWidth":"10", "markerHeight":"8", "viewBox":"10 20 10 8", "overflow":"hidden",
	}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"x":"5", "y":"18", "width":"20", "height":"14",
	}}}
	bounds, err := markerContentGeometryBounds(marker, nil, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:10, minY:20, maxX:20, maxY:28, valid:true}
	if bounds != want { t.Fatalf("hidden Marker overflow bounds = %#v, want %#v", bounds, want) }
}

func TestMarkerContentGeometryBoundsVisibleOverflowIsNotClipped(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{
		"markerWidth":"10", "markerHeight":"8", "viewBox":"10 20 10 8", "overflow":"visible",
	}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"x":"5", "y":"18", "width":"20", "height":"14",
	}}}
	bounds, err := markerContentGeometryBounds(marker, nil, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:5, minY:18, maxX:25, maxY:32, valid:true}
	if bounds != want { t.Fatalf("visible Marker overflow bounds = %#v, want %#v", bounds, want) }
}


func TestMarkerContentGeometryBoundsRejectsDirectMaskRegion(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{"width":"10", "height":"10", "mask":"url(#effect)"}}}
	_, err := markerContentGeometryBounds(marker, map[string]*svgNode{"effect":{name:"mask"}}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if !errors.Is(err, ErrUnsupportedTransform) { t.Fatalf("expected fail-closed unsupported bounds error, got %v", err) }
}

func TestMarkerContentGeometryBoundsRejectsMaskInsideUseTarget(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"use", attrs:map[string]string{"href":"#shape"}}}
	target := &svgNode{name:"rect", attrs:map[string]string{"width":"10", "height":"10", "mask":"url(#m)"}}
	_, err := markerContentGeometryBounds(marker, map[string]*svgNode{"shape":target,"m":{name:"mask"}}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if !errors.Is(err, ErrUnsupportedTransform) { t.Fatalf("expected fail-closed referenced mask error, got %v", err) }
}


func TestMarkerContentGeometryBoundsClipsObjectBoundingBoxMaskRegion(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{"width":"10", "height":"10", "mask":"url(#m)"}}}
	mask := &svgNode{name:"mask", attrs:map[string]string{"x":"0.25", "y":"0.2", "width":"0.5", "height":"0.6"}}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"m":mask}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:2.5, minY:2, maxX:7.5, maxY:8, valid:true}
	if bounds != want { t.Fatalf("objectBoundingBox mask bounds = %#v, want %#v", bounds, want) }
}

func TestMarkerContentGeometryBoundsSupportsDefaultUserSpaceMaskRegion(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{"width":"10", "height":"10", "mask":"url(#m)"}}}
	mask := &svgNode{name:"mask", attrs:map[string]string{"maskUnits":"userSpaceOnUse"}}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"m":mask}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:0, minY:0, maxX:10, maxY:10, valid:true}
	if bounds != want { t.Fatalf("default userSpaceOnUse mask bounds = %#v, want %#v", bounds, want) }
}

func TestMarkerContentGeometryBoundsClipsUserSpaceMaskRegionAfterTransform(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{"width":"10", "height":"10", "transform":"rotate(90)", "mask":"url(#m)"}}}
	mask := &svgNode{name:"mask", attrs:map[string]string{"maskUnits":"userSpaceOnUse", "x":"0", "y":"0", "width":"5", "height":"10"}}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"m":mask}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:-10, minY:0, maxX:0, maxY:5, valid:true}
	if bounds != want { t.Fatalf("transformed userSpaceOnUse mask bounds = %#v, want %#v", bounds, want) }
}

func TestMarkerContentGeometryBoundsRejectsInvalidUserSpaceMaskCoordinates(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{"width":"10", "height":"10", "mask":"url(#m)"}}}
	mask := &svgNode{name:"mask", attrs:map[string]string{"maskUnits":"userSpaceOnUse", "width":"not-a-number"}}
	_, err := markerContentGeometryBounds(marker, map[string]*svgNode{"m":mask}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if !errors.Is(err, ErrUnsupportedTransform) { t.Fatalf("expected unsupported invalid mask region error, got %v", err) }
}


func TestMarkerContentGeometryBoundsUsesObjectBoundingBoxFilterRegion(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{"width":"10", "height":"10", "transform":"rotate(90)", "filter":"url(#f)"}}}
	filter := &svgNode{name:"filter", attrs:map[string]string{"x":"0.25", "y":"0.2", "width":"0.5", "height":"0.6"}}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"f":filter}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:-8, minY:2.5, maxX:-2, maxY:7.5, valid:true}
	if bounds != want { t.Fatalf("transformed objectBoundingBox filter region bounds = %#v, want %#v", bounds, want) }
}

func TestMarkerContentGeometryBoundsUsesDefaultObjectBoundingBoxFilterRegion(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{"width":"10", "height":"10", "filter":"url(#f)"}}}
	filter := &svgNode{name:"filter"}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"f":filter}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:-1, minY:-1, maxX:11, maxY:11, valid:true}
	if bounds != want { t.Fatalf("default objectBoundingBox filter region bounds = %#v, want %#v", bounds, want) }
}

func TestMarkerContentGeometryBoundsRejectsUnsupportedFilterUnits(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{"width":"10", "height":"10", "filter":"url(#f)"}}}
	filter := &svgNode{name:"filter", attrs:map[string]string{"filterUnits":"unsupportedUnits"}}
	_, err := markerContentGeometryBounds(marker, map[string]*svgNode{"f":filter}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if !errors.Is(err, ErrUnsupportedTransform) { t.Fatalf("expected unsupported Filter coordinate system error, got %v", err) }
}


func TestMarkerContentGeometryBoundsRejectsFilterCombinedWithClipPath(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{"width":"10", "height":"10", "filter":"url(#f)", "clip-path":"url(#c)"}}}
	filter := &svgNode{name:"filter"}
	clip := &svgNode{name:"clipPath"}
	_, err := markerContentGeometryBounds(marker, map[string]*svgNode{"f":filter, "c":clip}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if !errors.Is(err, ErrUnsupportedTransform) { t.Fatalf("expected unsupported filter plus clip-path error, got %v", err) }
}


func TestMarkerContentGeometryBoundsSupportsPercentageObjectBoundingBoxFilterRegion(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{"width":"10", "height":"10", "filter":"url(#f)"}}}
	filter := &svgNode{name:"filter", attrs:map[string]string{"x":"25%", "y":"10%", "width":"50%", "height":"70%"}}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"f":filter}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:2.5, minY:1, maxX:7.5, maxY:8, valid:true}
	if bounds != want { t.Fatalf("percentage objectBoundingBox filter region = %#v, want %#v", bounds, want) }
}

func TestMarkerContentGeometryBoundsRejectsNegativeFilterRegionDimensions(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{"width":"10", "height":"10", "filter":"url(#f)"}}}
	filter := &svgNode{name:"filter", attrs:map[string]string{"width":"-0.5", "height":"1"}}
	_, err := markerContentGeometryBounds(marker, map[string]*svgNode{"f":filter}, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if !errors.Is(err, ErrUnsupportedTransform) { t.Fatalf("expected unsupported negative filter region dimension error, got %v", err) }
}

func TestMarkerContentGeometryBoundsSupportsFilterHrefInheritance(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{"width":"10", "height":"10", "filter":"url(#f)"}}}
	base := &svgNode{name:"filter", attrs:map[string]string{
		"filterUnits":"userSpaceOnUse", "x":"-20", "y":"-10", "width":"80", "height":"60",
	}}
	filter := &svgNode{name:"filter", attrs:map[string]string{"href":"#base"}}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"f":filter, "base":base}, nil,
		100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatalf("inherited userSpaceOnUse Filter bounds: %v", err) }
	if !bounds.valid || bounds.minX != 0 || bounds.minY != 0 || bounds.maxX != 20 || bounds.maxY != 20 {
		t.Fatalf("inherited Filter bounds = %+v, want Marker viewport [0,0]-[20,20]", bounds)
	}
}

func TestMarkerContentGeometryBoundsRejectsMissingFilterReference(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{"width":"10", "height":"10", "filter":"url(#missing)"}}}
	_, err := markerContentGeometryBounds(marker, nil, nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if !errors.Is(err, ErrUnsupportedTransform) { t.Fatalf("expected unsupported missing Filter reference error, got %v", err) }
}


func TestMarkerContentGeometryBoundsSupportsUserSpaceFilterRegion(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"width":"10", "height":"10", "transform":"matrix(0,1,-1,0,0,0)", "filter":"url(#f)",
	}}}
	filter := &svgNode{name:"filter", attrs:map[string]string{
		"filterUnits":"userSpaceOnUse", "x":"1", "y":"2", "width":"5", "height":"6",
	}}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"f":filter}, nil,
		100, 80, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:-8, minY:1, maxX:-2, maxY:6, valid:true}
	if bounds != want { t.Fatalf("userSpaceOnUse filter region bounds = %#v, want %#v", bounds, want) }
}

func TestMarkerContentGeometryBoundsUsesDefaultUserSpaceFilterRegion(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"width":"10", "height":"10", "filter":"url(#f)",
	}}}
	filter := &svgNode{name:"filter", attrs:map[string]string{"filterUnits":"userSpaceOnUse"}}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"f":filter}, nil,
		100, 80, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:-2, minY:-2, maxX:22, maxY:22, valid:true}
	if bounds != want { t.Fatalf("default userSpaceOnUse filter region = %#v, want %#v", bounds, want) }
}

func TestMarkerContentGeometryBoundsResolvesUserSpaceFilterPercentagesAgainstViewport(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"width":"10", "height":"10", "filter":"url(#f)",
	}}}
	filter := &svgNode{name:"filter", attrs:map[string]string{
		"filterUnits":"userSpaceOnUse", "x":"10%", "y":"25%", "width":"50%", "height":"50%",
	}}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"f":filter}, nil,
		100, 80, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	want := floatBounds{minX:2, minY:5, maxX:12, maxY:15, valid:true}
	if bounds != want { t.Fatalf("percentage userSpaceOnUse filter region = %#v, want %#v", bounds, want) }
}


func TestMarkerContentGeometryBoundsTreatsZeroUserSpaceFilterRegionAsEmpty(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"width":"10", "height":"10", "filter":"url(#f)",
	}}}
	filter := &svgNode{name:"filter", attrs:map[string]string{
		"filterUnits":"userSpaceOnUse", "x":"3", "y":"4", "width":"0", "height":"8",
	}}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"f":filter}, nil,
		100, 80, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	if bounds.valid { t.Fatalf("zero-width Filter region must produce empty bounds, got %#v", bounds) }
}

func TestMarkerContentGeometryBoundsTreatsZeroObjectBoundingBoxFilterRegionAsEmpty(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"width":"10", "height":"10", "filter":"url(#f)",
	}}}
	filter := &svgNode{name:"filter", attrs:map[string]string{"width":"0", "height":"1"}}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"f":filter}, nil,
		100, 80, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatal(err) }
	if bounds.valid { t.Fatalf("zero-width Filter region must produce empty bounds, got %#v", bounds) }
}


// L1663: affine content clip and placement-only viewport intersection must
// remain independent under rotation; overflow-visible skips only viewport clipping.
func TestMarkerResourcePaintBoundsAffineContentClipAndViewportIntersection(t *testing.T) {
	content := floatBounds{minX: -5, minY: -5, maxX: 15, maxY: 15, valid: true}
	contentClip := floatBounds{minX: -5, minY: 3, maxX: 6, maxY: 15, valid: true}
	// A quarter-turn plus translation makes the content clip's mapped bounds
	// differ from its local coordinates and from the placement-only viewport.
	rotation := matrix{a: 0, b: 1, c: -1, d: 0, e: 10, f: 20}

	visible, ok := markerResourcePaintBoundsWithClipInHostSpace(
		content, rotation, rotation, 20, 20, contentClip, true, false,
	)
	if !ok {
		t.Fatal("overflow-visible Marker resource bounds unexpectedly failed")
	}
	wantVisible := floatBounds{minX: -5, minY: 15, maxX: 7, maxY: 26, valid: true}
	if visible != wantVisible {
		t.Fatalf("overflow-visible affine clip bounds = %#v, want %#v", visible, wantVisible)
	}

	clipped, ok := markerResourcePaintBoundsWithClipInHostSpace(
		content, rotation, rotation, 20, 20, contentClip, true, true,
	)
	if !ok {
		t.Fatal("viewport-clipped Marker resource bounds unexpectedly failed")
	}
	wantClipped := floatBounds{minX: -5, minY: 20, maxX: 7, maxY: 26, valid: true}
	if clipped != wantClipped {
		t.Fatalf("viewport-clipped affine clip bounds = %#v, want %#v", clipped, wantClipped)
	}
	if clipped == visible {
		t.Fatal("viewport clipping must intersect the already-mapped content clip")
	}
}


// L1664: content clipping follows the viewBox/ref-adjusted content transform,
// while viewport clipping follows the independent Marker placement transform.
func TestMarkerResourcePaintBoundsUseIndependentContentAndViewportTransforms(t *testing.T) {
	content := floatBounds{minX: -5, minY: 3, maxX: 15, maxY: 18, valid: true}
	contentTransform := matrix{a: 2, d: 2, e: 10, f: 20}
	placementTransform := matrix{a: 1, d: 1, e: 10, f: 20}

	visible, ok := markerResourcePaintBoundsWithClipInHostSpace(
		content, contentTransform, placementTransform, 20, 20, content, true, false,
	)
	if !ok {
		t.Fatal("overflow-visible Marker bounds unexpectedly failed")
	}
	wantVisible := floatBounds{minX: 0, minY: 26, maxX: 40, maxY: 56, valid: true}
	if visible != wantVisible {
		t.Fatalf("content-mapped Marker bounds = %#v, want %#v", visible, wantVisible)
	}

	clipped, ok := markerResourcePaintBoundsWithClipInHostSpace(
		content, contentTransform, placementTransform, 20, 20, content, true, true,
	)
	if !ok {
		t.Fatal("viewport-clipped Marker bounds unexpectedly failed")
	}
	wantClipped := floatBounds{minX: 10, minY: 26, maxX: 30, maxY: 40, valid: true}
	if clipped != wantClipped {
		t.Fatalf("independently viewport-clipped Marker bounds = %#v, want %#v", clipped, wantClipped)
	}
}


// Marker root effects must run once around the complete child group. These
// tests intentionally put the effect on <marker>, not on its child geometry.
func TestMarkerRootClipPathAppliesToCompositedContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs>
			<clipPath id="half" clipPathUnits="userSpaceOnUse"><rect x="0" y="0" width="2" height="2"/></clipPath>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2" refX="0" refY="0" orient="0" clip-path="url(#half)">
				<rect x="0" y="0" width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" fill="none" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 6
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.R < 200 || inside.A < 240 { t.Fatalf("root clip inside pixel = %#v, want opaque red", inside) }
	outside := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if outside.A != 0 { t.Fatalf("root clip outside pixel = %#v, want transparent", outside) }
}

func TestMarkerRootMaskAppliesToCompositedContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs>
			<mask id="half" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white"/>
			</mask>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2" refX="0" refY="0" orient="0" mask="url(#half)">
				<rect x="0" y="0" width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" fill="none" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 6
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.R < 200 || inside.A < 240 { t.Fatalf("root mask inside pixel = %#v, want opaque red", inside) }
	outside := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if outside.A != 0 { t.Fatalf("root mask outside pixel = %#v, want transparent", outside) }
}

func TestMarkerRootFilterAppliesToCompositedContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs>
			<filter id="gray"><feColorMatrix type="saturate" values="0"/></filter>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2" refX="0" refY="0" orient="0" filter="url(#gray)">
				<rect x="0" y="0" width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" fill="none" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 6
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if got.A < 240 || got.R < 40 || got.R > 210 || got.R != got.G || got.G != got.B {
		t.Fatalf("root filter pixel = %#v, want opaque grayscale", got)
	}
}


func TestMarkerRootEffectsComposeTogetherAndApplyOpacityOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs>
			<clipPath id="clip" clipPathUnits="userSpaceOnUse"><rect x="0" y="0" width="2" height="2"/></clipPath>
			<mask id="mask" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white"/>
			</mask>
			<filter id="gray"><feColorMatrix type="saturate" values="0"/></filter>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				refX="0" refY="0" orient="0" opacity="0.5"
				clip-path="url(#clip)" mask="url(#mask)" filter="url(#gray)">
				<rect x="0" y="0" width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" fill="none" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 6
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.A < 110 || inside.A > 145 {
		t.Fatalf("combined root effects alpha = %d, want approximately 128 (single 0.5 opacity)", inside.A)
	}
	if inside.R != inside.G || inside.G != inside.B {
		t.Fatalf("combined root filter pixel = %#v, want grayscale", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if outside.A != 0 { t.Fatalf("combined root effects outside pixel = %#v, want transparent", outside) }
}


func TestMarkerRootClipPathUsesMarkerStylesheetAndCustomProperties(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<style>
			.marker-root-effect { --marker-clip: url(#half); clip-path: var(--marker-clip); }
		</style>
		<defs>
			<clipPath id="half" clipPathUnits="userSpaceOnUse"><rect x="0" y="0" width="2" height="2"/></clipPath>
			<marker id="m" class="marker-root-effect" markerUnits="userSpaceOnUse"
				markerWidth="4" markerHeight="2" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" fill="none" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 6
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.R < 200 || inside.A < 240 {
		t.Fatalf("stylesheet root clip inside pixel = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("stylesheet root clip outside pixel = %#v, want transparent", outside)
	}
}


func TestMarkerRootMaskAndFilterUseStylesheetCascade(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<style>
			marker.masked-filtered { mask: url(#half); filter: url(#gray); }
		</style>
		<defs>
			<mask id="half" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white"/>
			</mask>
			<filter id="gray"><feColorMatrix type="saturate" values="0"/></filter>
			<marker id="m" class="masked-filtered" markerUnits="userSpaceOnUse"
				markerWidth="4" markerHeight="2" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" fill="none" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 6
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.A < 240 || inside.R < 40 || inside.R > 210 || inside.R != inside.G || inside.G != inside.B {
		t.Fatalf("stylesheet root mask/filter pixel = %#v, want opaque grayscale", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("stylesheet root mask outside pixel = %#v, want transparent", outside)
	}
}


func TestMarkerRootClipPathCSSWideKeywords(t *testing.T) {
	tests := []struct {
		name string
		declaration string
		wantOutsidePaint bool
	}{
		{name: "inherit", declaration: "clip-path: inherit", wantOutsidePaint: false},
		{name: "initial", declaration: "clip-path: initial", wantOutsidePaint: true},
		{name: "unset", declaration: "clip-path: unset", wantOutsidePaint: true},
		{name: "revert", declaration: "clip-path: revert", wantOutsidePaint: true},
		{name: "revert-layer", declaration: "clip-path: revert-layer", wantOutsidePaint: true},
		{name: "invalid-custom-property", declaration: "clip-path: var(--missing-clip)", wantOutsidePaint: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
				<style>
					defs { clip-path: url(#half); }
					marker.keyword-test { ` + tc.declaration + ` }
				</style>
				<defs>
					<clipPath id="half" clipPathUnits="userSpaceOnUse"><rect x="0" y="0" width="2" height="2"/></clipPath>
					<marker id="m" class="keyword-test" markerUnits="userSpaceOnUse"
						markerWidth="4" markerHeight="2" refX="0" refY="0" orient="0">
						<rect x="0" y="0" width="4" height="2" fill="red"/>
					</marker>
				</defs>
				<path d="M1 3 L3 3" fill="none" stroke="none" marker-end="url(#m)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 10, 6
			img, err := Render(src, opts)
			if err != nil { t.Fatalf("Render() error = %v", err) }
			inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
			if inside.A < 240 || inside.R < 200 {
				t.Fatalf("inside pixel = %#v, want opaque red", inside)
			}
			outside := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
			if tc.wantOutsidePaint && outside.A < 240 {
				t.Fatalf("outside pixel = %#v, want paint for %s", outside, tc.name)
			}
			if !tc.wantOutsidePaint && outside.A != 0 {
				t.Fatalf("outside pixel = %#v, want inherited clipping", outside)
			}
		})
	}
}


func TestMarkerRootMaskAndFilterCSSWideKeywords(t *testing.T) {
	keywords := []struct {
		name string
		value string
		wantEffect bool
	}{
		{name: "inherit", value: "inherit", wantEffect: true},
		{name: "initial", value: "initial"},
		{name: "unset", value: "unset"},
		{name: "revert", value: "revert"},
		{name: "revert-layer", value: "revert-layer"},
		{name: "invalid-custom-property", value: "var(--missing-effect)"},
	}
	for _, property := range []string{"mask", "filter"} {
		for _, keyword := range keywords {
			t.Run(property+"/"+keyword.name, func(t *testing.T) {
				declaration := property + ": " + keyword.value
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
					<style>
						defs { mask: url(#half); filter: url(#gray); }
						marker.keyword-test { ` + declaration + ` }
					</style>
					<defs>
						<mask id="half" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
							x="0" y="0" width="2" height="2" mask-type="alpha">
							<rect x="0" y="0" width="2" height="2" fill="white"/>
						</mask>
						<filter id="gray"><feColorMatrix type="saturate" values="0"/></filter>
						<marker id="m" class="keyword-test" markerUnits="userSpaceOnUse"
							markerWidth="4" markerHeight="2" refX="0" refY="0" orient="0">
							<rect x="0" y="0" width="4" height="2" fill="red"/>
						</marker>
					</defs>
					<path d="M1 3 L3 3" fill="none" stroke="none" marker-end="url(#m)"/>
				</svg>`)
				opts := DefaultOptions()
				opts.Width, opts.Height = 10, 6
				img, err := Render(src, opts)
				if err != nil { t.Fatalf("Render() error = %v", err) }
				inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
				outside := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
				if property == "mask" {
					if inside.A < 240 { t.Fatalf("inside alpha = %d, want visible", inside.A) }
					if keyword.wantEffect && outside.A != 0 {
						t.Fatalf("inherited Mask outside alpha = %d, want transparent", outside.A)
					}
					if !keyword.wantEffect && outside.A < 240 {
						t.Fatalf("outside alpha = %d, want unmasked paint for %s", outside.A, keyword.name)
					}
				} else {
					if inside.A < 240 { t.Fatalf("inside alpha = %d, want visible", inside.A) }
					isGray := inside.R == inside.G && inside.G == inside.B
					if keyword.wantEffect && !isGray {
						t.Fatalf("inherited Filter pixel = %#v, want grayscale", inside)
					}
					if !keyword.wantEffect && (inside.R < 200 || inside.G > 30 || inside.B > 30) {
						t.Fatalf("unfiltered pixel = %#v, want red for %s", inside, keyword.name)
					}
				}
			})
		}
	}
}

func TestMarkerRootFilterUserSpacePercentagesUseMarkerViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs>
			<filter id="half-width" filterUnits="userSpaceOnUse"
				x="0%" y="0%" width="50%" height="100%">
				<feColorMatrix type="saturate" values="0"/>
			</filter>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				viewBox="0 0 4 2" refX="0" refY="0" orient="0" filter="url(#half-width)">
				<rect x="0" y="0" width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M2 3 L2 3" fill="none" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 6
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(3, 3)).(color.NRGBA)
	if inside.A < 240 || inside.R != inside.G || inside.G != inside.B {
		t.Fatalf("inside Marker Filter region pixel = %#v, want opaque grayscale", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(5, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("outside Marker Filter region pixel = %#v, want transparent", outside)
	}
}


func TestMarkerRootFilterUserSpacePercentagesUseMarkerViewportWithoutViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs>
			<filter id="half-width" filterUnits="userSpaceOnUse"
				x="0%" y="0%" width="50%" height="100%">
				<feColorMatrix type="saturate" values="0"/>
			</filter>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				refX="0" refY="0" orient="0" filter="url(#half-width)">
				<rect x="0" y="0" width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M2 3 L2 3" fill="none" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 6
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(3, 3)).(color.NRGBA)
	if inside.A < 240 || inside.R != inside.G || inside.G != inside.B {
		t.Fatalf("inside Marker Filter region pixel = %#v, want opaque grayscale", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(5, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("outside Marker Filter region pixel = %#v, want transparent", outside)
	}
}


func TestMarkerRootFilterPrimitivePercentagesUseMarkerViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs>
			<filter id="half-primitive" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2" primitiveUnits="userSpaceOnUse">
				<feColorMatrix x="0%" y="0%" width="50%" height="100%"
					type="saturate" values="0"/>
			</filter>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				refX="0" refY="0" orient="0" filter="url(#half-primitive)">
				<rect x="0" y="0" width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M2 3 L2 3" fill="none" stroke="none" marker-end="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 6
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(3, 3)).(color.NRGBA)
	if inside.A < 240 || inside.R != inside.G || inside.G != inside.B {
		t.Fatalf("inside primitive subregion pixel = %#v, want opaque grayscale", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(5, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("outside primitive subregion pixel = %#v, want transparent", outside)
	}
}


func TestMarkerRootFilterPercentagesRespectNonZeroViewBoxOrigin(t *testing.T) {
	for _, tc := range []struct{name, filter string}{
		{name:"filter region", filter:`<filter id="f" filterUnits="userSpaceOnUse" x="0%" y="0%" width="50%" height="100%"><feColorMatrix type="saturate" values="0"/></filter>`},
		{name:"primitive subregion", filter:`<filter id="f" filterUnits="userSpaceOnUse" x="10" y="20" width="4" height="2" primitiveUnits="userSpaceOnUse"><feColorMatrix x="0%" y="0%" width="50%" height="100%" type="saturate" values="0"/></filter>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
				<defs>`+tc.filter+`
					<marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
						viewBox="10 20 4 2" refX="10" refY="20" orient="0" filter="url(#f)">
						<rect x="10" y="20" width="4" height="2" fill="red"/>
					</marker>
				</defs>
				<path d="M2 3 L2 3" fill="none" stroke="none" marker-end="url(#m)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 10, 6
			img, err := Render(src, opts)
			if err != nil { t.Fatalf("Render() error = %v", err) }
			inside := color.NRGBAModel.Convert(img.At(3, 3)).(color.NRGBA)
			if inside.A < 240 || inside.R != inside.G || inside.G != inside.B {
				t.Fatalf("inside viewport-origin region pixel = %#v, want opaque grayscale", inside)
			}
			outside := color.NRGBAModel.Convert(img.At(5, 3)).(color.NRGBA)
			if outside.A != 0 {
				t.Fatalf("outside viewport-origin region pixel = %#v, want transparent", outside)
			}
		})
	}
}


func TestMarkerUserSpaceEffectBoundsRespectViewBoxOrigin(t *testing.T) {
	bounds := floatBounds{minX:10, minY:20, maxX:14, maxY:22, valid:true}
	filterNode := &svgNode{name:"rect", attrs:map[string]string{"filter":"url(#f)"}}
	filter := &svgNode{name:"filter", attrs:map[string]string{
		"filterUnits":"userSpaceOnUse", "x":"0%", "y":"0%", "width":"50%", "height":"100%",
	}}
	filterBounds, supported, err := markerUserSpaceFilterBounds(filterNode, bounds,
		map[string]*svgNode{"f":filter}, 4, 2, 10, 20)
	if err != nil || !supported {
		t.Fatalf("Marker userSpaceOnUse Filter bounds: supported=%v err=%v", supported, err)
	}
	want := floatBounds{minX:10, minY:20, maxX:12, maxY:22, valid:true}
	if filterBounds != want {
		t.Fatalf("Marker Filter bounds = %#v, want %#v", filterBounds, want)
	}

	maskNode := &svgNode{name:"rect", attrs:map[string]string{"mask":"url(#m)"}}
	mask := &svgNode{name:"mask", attrs:map[string]string{
		"maskUnits":"userSpaceOnUse", "x":"0%", "y":"0%", "width":"50%", "height":"100%",
	}}
	maskBounds, supported, err := markerUserSpaceMaskRegionBounds(maskNode,
		map[string]*svgNode{"m":mask}, 4, 2, 10, 20, identity())
	if err != nil || !supported {
		t.Fatalf("Marker userSpaceOnUse Mask bounds: supported=%v err=%v", supported, err)
	}
	if maskBounds != want {
		t.Fatalf("Marker Mask bounds = %#v, want %#v", maskBounds, want)
	}
}

func TestMarkerContentGeometryBoundsRestoresViewportOrigin(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{
		"markerWidth":"4", "markerHeight":"2", "viewBox":"10 20 4 2",
	}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"x":"10", "y":"20", "width":"2", "height":"1",
	}}}
	budget := &temporarySurfaceBudget{
		viewportWidth:30, viewportHeight:40, viewportOriginX:7, viewportOriginY:8,
	}
	if _, err := markerContentGeometryBounds(marker, nil, nil, 30, 40, 16, 16, budget, svgStyle{fontSize:16, opacity:1}); err != nil {
		t.Fatalf("markerContentGeometryBounds() error = %v", err)
	}
	if budget.viewportWidth != 30 || budget.viewportHeight != 40 ||
		budget.viewportOriginX != 7 || budget.viewportOriginY != 8 {
		t.Fatalf("Marker geometry leaked viewport state: width=%v height=%v origin=(%v,%v)",
			budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
}


// VP-046: nested SVG descendants inside Marker geometry bounds must resolve
// percentages in the nested viewBox, apply the nested viewport transform, and
// intersect the nested overflow clip in the correct coordinate space.
func TestMarkerNestedSVGViewportPercentagesAndOverflowBounds(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{
		"markerWidth":"4", "markerHeight":"2", "viewBox":"10 20 4 2", "overflow":"visible",
	}}
	marker.children = []*svgNode{{
		name:"svg", attrs:map[string]string{
			"x":"11", "y":"20", "width":"2", "height":"1",
			"viewBox":"100 200 20 10", "preserveAspectRatio":"none", "overflow":"hidden",
		},
		children:[]*svgNode{{name:"rect", attrs:map[string]string{
			"x":"50%", "y":"0", "width":"100%", "height":"100%",
		}}},
	}}
	// Match the parent links established by the XML parser: nested SVG
	// width/height attributes are resolved as nested viewport dimensions.
	marker.children[0].parent = marker
	marker.children[0].children[0].parent = marker.children[0]
	budget := &temporarySurfaceBudget{
		viewportWidth:30, viewportHeight:40, viewportOriginX:7, viewportOriginY:8,
	}
	got, err := markerContentGeometryBounds(marker, nil, nil, 30, 40, 16, 16, budget,
		svgStyle{fontSize:16, opacity:1})
	if err != nil {
		t.Fatalf("markerContentGeometryBounds() error = %v", err)
	}
	want := floatBounds{minX:12, minY:20, maxX:13, maxY:21, valid:true}
	if got != want {
		t.Fatalf("nested Marker SVG bounds = %#v, want %#v", got, want)
	}
	if budget.viewportWidth != 30 || budget.viewportHeight != 40 ||
		budget.viewportOriginX != 7 || budget.viewportOriginY != 8 {
		t.Fatalf("nested Marker SVG leaked viewport state: width=%v height=%v origin=(%v,%v)",
			budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
}

// VP-046: a nested SVG failure must unwind both nested and Marker viewport
// scopes, preserving the caller's percentage-coordinate context.
func TestMarkerNestedSVGViewportErrorRestoresViewportContext(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{
		"markerWidth":"4", "markerHeight":"2", "viewBox":"10 20 4 2",
	}}
	marker.children = []*svgNode{{
		name:"svg", attrs:map[string]string{
			"x":"11", "y":"20", "width":"2", "height":"1",
			"viewBox":"100 200 invalid 10",
		},
		children:[]*svgNode{{name:"rect", attrs:map[string]string{
			"x":"0", "y":"0", "width":"100%", "height":"100%",
		}}},
	}}
	budget := &temporarySurfaceBudget{
		viewportWidth:30, viewportHeight:40, viewportOriginX:7, viewportOriginY:8,
	}
	if _, err := markerContentGeometryBounds(marker, nil, nil, 30, 40, 16, 16, budget,
		svgStyle{fontSize:16, opacity:1}); err == nil {
		t.Fatal("expected malformed nested viewBox to fail")
	}
	if budget.viewportWidth != 30 || budget.viewportHeight != 40 ||
		budget.viewportOriginX != 7 || budget.viewportOriginY != 8 {
		t.Fatalf("failed nested Marker SVG leaked viewport state: width=%v height=%v origin=(%v,%v)",
			budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY)
	}
}


// VP-047: userSpaceOnUse Mask and Filter regions are expressed in Marker
// content coordinates and must follow the child transform exactly once.
func TestMarkerUserSpaceEffectBoundsFollowChildTransform(t *testing.T) {
	transform := matrix{a:0, b:2, c:-3, d:0, e:5, f:-4}
	want := floatBounds{minX:-61, minY:16, maxX:-55, maxY:20, valid:true}

	maskNode := &svgNode{name:"rect", attrs:map[string]string{"mask":"url(#m)"}}
	mask := &svgNode{name:"mask", attrs:map[string]string{
		"maskUnits":"userSpaceOnUse", "x":"0%", "y":"0%", "width":"50%", "height":"100%",
	}}
	maskBounds, supported, err := markerUserSpaceMaskRegionBounds(maskNode,
		map[string]*svgNode{"m":mask}, 4, 2, 10, 20, transform)
	if err != nil || !supported {
		t.Fatalf("transformed Marker userSpaceOnUse Mask bounds: supported=%v err=%v", supported, err)
	}
	if maskBounds != want {
		t.Fatalf("transformed Marker Mask bounds = %#v, want %#v", maskBounds, want)
	}

	filterNode := &svgNode{name:"rect", attrs:map[string]string{"filter":"url(#f)"}}
	filter := &svgNode{name:"filter", attrs:map[string]string{
		"filterUnits":"userSpaceOnUse", "x":"0%", "y":"0%", "width":"50%", "height":"100%",
	}}
	filterBounds, supported, err := markerUserSpaceFilterBounds(filterNode,
		floatBounds{minX:10, minY:20, maxX:14, maxY:22, valid:true},
		map[string]*svgNode{"f":filter}, 4, 2, 10, 20)
	if err != nil || !supported {
		t.Fatalf("Marker userSpaceOnUse Filter bounds: supported=%v err=%v", supported, err)
	}
	var transformedFilterBounds floatBounds
	if err := transformedFilterBounds.addBoundsChecked(filterBounds, transform); err != nil {
		t.Fatalf("transform Marker Filter bounds: %v", err)
	}
	if transformedFilterBounds != want {
		t.Fatalf("transformed Marker Filter bounds = %#v, want %#v", transformedFilterBounds, want)
	}
}

// VP-047: translated, non-uniformly scaled user-space regions must retain
// their full transformed AABB rather than scaling only their dimensions.
func TestMarkerUserSpaceEffectBoundsFollowTranslateAndNonUniformScale(t *testing.T) {
	transform := matrix{a:2, d:3, e:5, f:-4}
	want := floatBounds{minX:25, minY:56, maxX:29, maxY:62, valid:true}
	maskNode := &svgNode{name:"rect", attrs:map[string]string{"mask":"url(#m)"}}
	mask := &svgNode{name:"mask", attrs:map[string]string{
		"maskUnits":"userSpaceOnUse", "x":"0%", "y":"0%", "width":"50%", "height":"100%",
	}}
	got, supported, err := markerUserSpaceMaskRegionBounds(maskNode,
		map[string]*svgNode{"m":mask}, 4, 2, 10, 20, transform)
	if err != nil || !supported {
		t.Fatalf("scaled Marker userSpaceOnUse Mask bounds: supported=%v err=%v", supported, err)
	}
	if got != want {
		t.Fatalf("scaled Marker Mask bounds = %#v, want %#v", got, want)
	}
}


// VP-048: host transforms apply to tangent vectors (not points), so
// translation must not affect marker orientation and affine distortion must
// be reflected before the SVG auto join bisector is calculated.
func TestMarkerAutoOrientationUsesTransformedHostTangents(t *testing.T) {
	transform := matrix{a:2, b:1, c:3, d:4, e:100, f:-70}
	incoming := transformMarkerVectors([]pathPoint{{}, {x:1, y:0}, {x:1, y:0}}, transform)
	outgoing := transformMarkerVectors([]pathPoint{{x:0, y:1}, {x:0, y:1}, {}}, transform)
	if len(incoming) != 3 || len(outgoing) != 3 {
		t.Fatalf("transformed tangent lengths = %d/%d, want 3/3", len(incoming), len(outgoing))
	}
	if incoming[1] != (pathPoint{x:2, y:1}) || outgoing[1] != (pathPoint{x:3, y:4}) {
		t.Fatalf("transformed tangents = %#v/%#v, want (2,1)/(3,4)", incoming[1], outgoing[1])
	}
	points := []pathPoint{{x:0, y:0}, {x:1, y:0}, {x:1, y:1}}
	got := markerOrientation("auto", points, incoming, outgoing, 0, false, 0)
	want := math.Atan2(4, 3) * 180 / math.Pi
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("transformed marker-start angle = %.12g, want %.12g", got, want)
	}
	got = markerOrientation("auto", points, incoming, outgoing, 1, false, 1)
	inAngle := math.Atan2(1, 2)
	outAngle := math.Atan2(4, 3)
	want = (inAngle + outAngle) / 2 * 180 / math.Pi
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("transformed marker-mid angle = %.12g, want %.12g", got, want)
	}
	got = markerOrientation("auto", points, incoming, outgoing, 2, false, 2)
	want = math.Atan2(1, 2) * 180 / math.Pi
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("transformed marker-end angle = %.12g, want %.12g", got, want)
	}
}

// VP-048: transformed tangent metadata must preserve zero-length vertices
// without allowing a zero vector or the host translation to create a direction.
func TestMarkerTransformedTangentsPreserveZeroLengthVertices(t *testing.T) {
	transform := matrix{a:0, b:2, c:-3, d:0, e:500, f:-900}
	got := transformMarkerVectors([]pathPoint{{}, {x:1, y:0}, {}, {x:0, y:1}}, transform)
	want := []pathPoint{{}, {x:0, y:2}, {}, {x:-3, y:0}}
	if len(got) != len(want) {
		t.Fatalf("transformed tangent count = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("transformed tangent[%d] = %#v, want %#v", i, got[i], want[i])
		}
	}

	// Non-unit tangent magnitudes must also survive the affine linear part.
	scaled := transformMarkerVectors([]pathPoint{{x:2, y:0}, {x:0, y:3}}, transform)
	scaledWant := []pathPoint{{x:0, y:4}, {x:-9, y:0}}
	for i := range scaledWant {
		if scaled[i] != scaledWant[i] {
			t.Errorf("scaled transformed tangent[%d] = %#v, want %#v", i, scaled[i], scaledWant[i])
		}
	}
}


// VP-049: directly attached Mask and ClipPath regions compose by intersection
// in the same Marker child coordinate space.
func TestMarkerContentGeometryBoundsComposesMaskAndClipPath(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"width":"10", "height":"10", "mask":"url(#m)", "clip-path":"url(#c)",
	}}}
	mask := &svgNode{name:"mask", attrs:map[string]string{
		"maskUnits":"objectBoundingBox", "x":"25%", "y":"0%", "width":"50%", "height":"100%",
	}}
	clip := &svgNode{name:"clipPath", attrs:map[string]string{
		"clipPathUnits":"userSpaceOnUse",
	}, children:[]*svgNode{{name:"rect", attrs:map[string]string{
		"x":"2", "y":"1", "width":"5", "height":"7",
	}}}}
	got, err := markerContentGeometryBounds(marker, map[string]*svgNode{"m":mask, "c":clip},
		nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatalf("combined Marker Mask and ClipPath bounds: %v", err) }
	want := floatBounds{minX:2.5, minY:1, maxX:7, maxY:8, valid:true}
	if got != want { t.Fatalf("combined Mask ∩ ClipPath bounds = %#v, want %#v", got, want) }
}

// VP-049: combinations the bounds estimator cannot safely order must remain
// explicitly unsupported rather than silently dropping one paint effect.
func TestMarkerContentGeometryBoundsRejectsFilterCombinedWithMask(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"width":"10", "height":"10", "filter":"url(#f)", "mask":"url(#m)",
	}}}
	filter := &svgNode{name:"filter"}
	mask := &svgNode{name:"mask"}
	_, err := markerContentGeometryBounds(marker, map[string]*svgNode{"f":filter, "m":mask},
		nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if !errors.Is(err, ErrUnsupportedTransform) {
		t.Fatalf("combined Marker Filter and Mask error = %v, want ErrUnsupportedTransform", err)
	}
}


// VP-050: the Marker bounds estimator uses the Filter output region, not an
// individual primitive subregion. A later primitive may consume an earlier
// named result, and the filter's final output remains clipped by filter region.
func TestMarkerContentGeometryBoundsUsesFilterRegionAcrossPrimitiveChain(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"x":"2", "y":"3", "width":"6", "height":"4", "filter":"url(#f)",
	}}}
	filter := &svgNode{name:"filter", attrs:map[string]string{
		"x":"-25%", "y":"-50%", "width":"200%", "height":"300%",
	}, children:[]*svgNode{
		{name:"feGaussianBlur", attrs:map[string]string{"in":"SourceGraphic", "stdDeviation":"2", "x":"0", "y":"0", "width":"1", "height":"1", "result":"blurred"}},
		{name:"feOffset", attrs:map[string]string{"in":"blurred", "dx":"3", "dy":"-1"}},
	}}
	got, err := markerContentGeometryBounds(marker, map[string]*svgNode{"f":filter},
		nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatalf("Marker bounds for chained Filter primitives: %v", err) }
	want := floatBounds{minX:0.5, minY:1, maxX:12.5, maxY:13, valid:true}
	if got != want { t.Fatalf("chained Filter output bounds = %#v, want filter region %#v", got, want) }
}

// VP-050: inherited Filter graphs cannot be approximated using only the
// referencing element's Filter attributes; cyclic href chains fail closed.
func TestMarkerContentGeometryBoundsRejectsCyclicFilterHrefInheritance(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"width":"10", "height":"10", "filter":"url(#a)",
	}}}
	a := &svgNode{name:"filter", attrs:map[string]string{"href":"#b"}}
	b := &svgNode{name:"filter", attrs:map[string]string{"xlink:href":"#a"}}
	_, err := markerContentGeometryBounds(marker, map[string]*svgNode{"a":a, "b":b},
		nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if !errors.Is(err, ErrUnsupportedTransform) {
		t.Fatalf("cyclic Filter href inheritance error = %v, want ErrUnsupportedTransform", err)
	}
}


// VP-051: xlink:href inherits region attributes and primitive children.
func TestMarkerContentGeometryBoundsSupportsValidXLinkFilterInheritance(t *testing.T) {
	marker := &svgNode{name:"marker", attrs:map[string]string{"markerWidth":"20", "markerHeight":"20"}}
	marker.children = []*svgNode{{name:"rect", attrs:map[string]string{
		"x":"2", "y":"3", "width":"10", "height":"8", "filter":"url(#derived)",
	}}}
	base := &svgNode{name:"filter", attrs:map[string]string{
		"filterUnits":"userSpaceOnUse", "x":"-20", "y":"-10", "width":"80", "height":"60",
	}, children:[]*svgNode{{name:"feGaussianBlur", attrs:map[string]string{"stdDeviation":"4"}}}}
	derived := &svgNode{name:"filter", attrs:map[string]string{"xlink:href":"#base"}}
	bounds, err := markerContentGeometryBounds(marker, map[string]*svgNode{"derived":derived, "base":base},
		nil, 100, 100, 16, 16, nil, svgStyle{fontSize:16, opacity:1})
	if err != nil { t.Fatalf("valid xlink:href Filter inheritance: %v", err) }
	if !bounds.valid || bounds.minX != 0 || bounds.minY != 0 || bounds.maxX != 20 || bounds.maxY != 20 {
		t.Fatalf("inherited xlink:href Filter bounds = %+v, want Marker viewport [0,0]-[20,20]", bounds)
	}
}


// L1383 — context paints preserve the use host's computed currentColor.
func TestUseContextFillAndStrokeResolveHostCurrentColorPerInstance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs>
			<g id="context-shape">
				<rect width="4" height="3" fill="context-fill"/>
				<path d="M0 5 L4 5" fill="none" stroke="context-stroke" stroke-width="2"/>
			</g>
		</defs>
		<use href="#context-shape" x="0" y="0" color="#e02020" fill="currentColor" stroke="currentColor"/>
		<use href="#context-shape" x="8" y="0" color="#2040d0" fill="currentColor" stroke="currentColor"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	assert := func(x, y int, want color.NRGBA, label string) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want { t.Fatalf("%s pixel (%d,%d) = %#v, want %#v", label, x, y, got, want) }
	}
	assert(1, 1, color.NRGBA{R: 224, G: 32, B: 32, A: 255}, "first context-fill")
	assert(9, 1, color.NRGBA{R: 32, G: 64, B: 208, A: 255}, "second context-fill")
	assert(1, 5, color.NRGBA{R: 224, G: 32, B: 32, A: 255}, "first context-stroke")
	assert(9, 5, color.NRGBA{R: 32, G: 64, B: 208, A: 255}, "second context-stroke")
}


// L1384 — custom properties on each use host feed its context paints.
func TestUseContextPaintResolvesHostCustomPropertiesPerInstance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs>
			<g id="custom-context-shape">
				<rect width="4" height="3" fill="context-fill"/>
				<path d="M0 5 L4 5" fill="none" stroke="context-stroke" stroke-width="2"/>
			</g>
		</defs>
		<use href="#custom-context-shape" x="0" y="0"
			style="--host-fill: #d02030; --host-stroke: #20a050; fill: var(--host-fill); stroke: var(--host-stroke)"/>
		<use href="#custom-context-shape" x="8" y="0"
			style="--host-fill: var(--missing-fill, #2040d0); --host-stroke: var(--missing-stroke, #d08020); fill: var(--host-fill); stroke: var(--host-stroke)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	assert := func(x, y int, want color.NRGBA, label string) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want { t.Fatalf("%s pixel (%d,%d) = %#v, want %#v", label, x, y, got, want) }
	}
	assert(1, 1, color.NRGBA{R: 208, G: 32, B: 48, A: 255}, "first var-backed context-fill")
	assert(9, 1, color.NRGBA{R: 32, G: 64, B: 208, A: 255}, "fallback var-backed context-fill")
	assert(1, 5, color.NRGBA{R: 32, G: 160, B: 80, A: 255}, "first var-backed context-stroke")
	assert(9, 5, color.NRGBA{R: 208, G: 128, B: 32, A: 255}, "fallback var-backed context-stroke")
}


// L1385 — successful var() substitution with an invalid paint token does
// not select var()'s fallback; inherited fill and stroke remain the context paints.
func TestUseContextPaintInvalidComputedHostValuesInherit(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<g id="invalid-host-paint-shape">
				<rect width="4" height="3" fill="context-fill"/>
				<path d="M0 5 L4 5" fill="none" stroke="context-stroke" stroke-width="2"/>
			</g>
		</defs>
		<g fill="#20a050" stroke="#2040d0">
			<use href="#invalid-host-paint-shape"
				style="--bad-paint: not-a-paint; fill: var(--bad-paint, red); stroke: var(--bad-paint, yellow)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, tc := range []struct {
		x, y int
		want color.NRGBA
		name string
	}{
		{1, 1, color.NRGBA{R: 32, G: 160, B: 80, A: 255}, "context-fill inherits host parent, not var fallback"},
		{1, 5, color.NRGBA{R: 32, G: 64, B: 208, A: 255}, "context-stroke inherits host parent, not var fallback"},
	} {
		got := color.NRGBAModel.Convert(img.At(tc.x, tc.y)).(color.NRGBA)
		if got != tc.want { t.Errorf("%s pixel (%d,%d) = %#v, want %#v", tc.name, tc.x, tc.y, got, tc.want) }
	}
}


// L1819: repeated important layer rollback must continue into the unlayered
// author bucket before falling back to SVG presentation hints.
func TestMarkerCascadeRepeatedImportantRevertLayerReachesUnlayered(t *testing.T) {
 root := &svgNode{name:"svg",attrs:map[string]string{},children:[]*svgNode{}}
 root.children = append(root.children,&svgNode{name:"style",parent:root,text:"@layer top, base; @layer top { .shape { marker-start: revert-layer !important; } } @layer base { .shape { marker-start: revert-layer !important; } } .shape { marker-start: url(#unlayered) !important; }"})
 node := &svgNode{name:"path",parent:root,attrs:map[string]string{"class":"shape","marker-start":"url(#hint)"}}
 if got:=markerCascadeProperty(node,"marker-start","url(#inherited)");got!="url(#unlayered)" {
  t.Fatalf("marker-start after repeated important revert-layer = %q, want unlayered important url(#unlayered)",got)
 }
}

// L1820: a CSS-wide keyword in a custom property behaves as in any other
// property. The style attribute's revert-layer only rolls back the style
// declaration, leaving --marker-value at its guaranteed-invalid initial value,
// so var() substitution fails and the declaration computes to unset (inherit).
func TestMarkerCascadeVarSubstitutionOfRevertedCustomPropertyInherits(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", parent: root, text: "@layer low, high; @layer high { .shape { marker-start: var(--marker-value); } } @layer low { .shape { marker-start: url(#low); } }"}
	root.children = []*svgNode{style}
	node := &svgNode{name: "path", parent: root, attrs: map[string]string{
		"class": "shape",
		"style": "--marker-value: revert-layer",
	}}
	if got := computedMarkerProperty(node, "marker-start", "url(#inherited)", nil); got != "url(#inherited)" {
		t.Fatalf("var()-substituted invalid Marker value = %q, want inherited url(#inherited)", got)
	}
}

func TestMarkerCascadeInvalidVarSubstitutionDoesNotRevealLowerLayer(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", parent: root, text: "@layer low, high; @layer high { .shape { marker-start: var(--missing); } } @layer low { .shape { marker-start: url(#low); } }"}
	root.children = []*svgNode{style}
	node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
	if got := computedMarkerProperty(node, "marker-start", "url(#inherited)", nil); got != "url(#inherited)" {
		t.Fatalf("invalid computed Marker value = %q, want inherited url(#inherited) (not lower-layer url(#low))", got)
	}
}

// L1821: the Marker shorthand participates in each longhand's cascade; an
// invalid var() substitution computes to unset for every longhand.
func TestMarkerShorthandVarSubstitutionOfRevertedCustomPropertyInherits(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", parent: root, text: "@layer low, high; @layer high { .shape { marker: var(--marker-value); } } @layer low { .shape { marker: url(#low); } }"}
	root.children = []*svgNode{style}
	node := &svgNode{name: "path", parent: root, attrs: map[string]string{
		"class": "shape",
		"style": "--marker-value: revert-layer",
	}}
	for _, property := range []string{"marker-start", "marker-mid", "marker-end"} {
		if got := computedMarkerProperty(node, property, "url(#inherited)", nil); got != "url(#inherited)" {
			t.Errorf("%s after shorthand invalid var() = %q, want inherited url(#inherited)", property, got)
		}
	}
}

func TestMarkerShorthandInvalidVarSubstitutionUsesInheritedValue(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", parent: root, text: "@layer low, high; @layer high { .shape { marker: var(--missing); } } @layer low { .shape { marker: url(#low); } }"}
	root.children = []*svgNode{style}
	node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
	for _, property := range []string{"marker-start", "marker-mid", "marker-end"} {
		if got := computedMarkerProperty(node, property, "url(#inherited)", nil); got != "url(#inherited)" {
			t.Errorf("%s after invalid shorthand var() = %q, want inherited url(#inherited)", property, got)
		}
	}
}

// L1822: Marker shorthand and longhand declarations share one cascade stream.
// Their relative source order must decide only ties after importance, layer,
// specificity, and rule order have been compared.
func TestMarkerShorthandLonghandMixedDeclarationOrder(t *testing.T) {
	tests := []struct {
		name, declarations string
		wantStart, wantMid, wantEnd string
	}{
		{
			name: "longhand follows shorthand",
			declarations: "marker: url(#all); marker-start: url(#start)",
			wantStart: "url(#start)", wantMid: "url(#all)", wantEnd: "url(#all)",
		},
		{
			name: "shorthand follows longhand",
			declarations: "marker-start: url(#start); marker: url(#all)",
			wantStart: "url(#all)", wantMid: "url(#all)", wantEnd: "url(#all)",
		},
		{
			name: "mid longhand overrides shorthand",
			declarations: "marker: url(#all); marker-mid: url(#mid)",
			wantStart: "url(#all)", wantMid: "url(#mid)", wantEnd: "url(#all)",
		},
		{
			name: "end longhand overridden by later shorthand",
			declarations: "marker-end: url(#end); marker: url(#all)",
			wantStart: "url(#all)", wantMid: "url(#all)", wantEnd: "url(#all)",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}}
			style := &svgNode{name: "style", parent: root, text: ".shape { " + tc.declarations + "; }"}
			root.children = []*svgNode{style}
			node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
			for _, property := range []struct{ name, want string }{
				{"marker-start", tc.wantStart},
				{"marker-mid", tc.wantMid},
				{"marker-end", tc.wantEnd},
			} {
				if got := computedMarkerProperty(node, property.name, "none", nil); got != property.want {
					t.Errorf("%s = %q, want %q", property.name, got, property.want)
				}
			}
		})
	}
}

func TestMarkerShorthandLonghandCascadeAcrossInlineAndStylesheet(t *testing.T) {
	tests := []struct {
		name, stylesheet, inline, property, want string
	}{
		{
			name: "inline longhand overrides stylesheet shorthand",
			stylesheet: ".shape { marker: url(#sheet); }",
			inline: "marker-start: url(#inline-start)",
			property: "marker-start", want: "url(#inline-start)",
		},
		{
			name: "inline shorthand overrides stylesheet longhand",
			stylesheet: ".shape { marker-start: url(#sheet-start); }",
			inline: "marker: url(#inline)",
			property: "marker-start", want: "url(#inline)",
		},
		{
			name: "stylesheet longhand remains independent of inline shorthand",
			stylesheet: ".shape { marker-mid: url(#sheet-mid); }",
			inline: "marker: url(#inline)",
			property: "marker-mid", want: "url(#inline)",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}}
			style := &svgNode{name: "style", parent: root, text: tc.stylesheet}
			root.children = []*svgNode{style}
			node := &svgNode{name: "path", parent: root, attrs: map[string]string{
				"class": "shape", "style": tc.inline,
			}}
			if got := computedMarkerProperty(node, tc.property, "none", nil); got != tc.want {
				t.Fatalf("%s = %q, want %q", tc.property, got, tc.want)
			}
		})
	}
}

// L1823: !important changes the cascade before declaration order is considered.
// Marker shorthand and longhands must share the same importance and layer rules.
func TestMarkerImportantShorthandLonghandCascade(t *testing.T) {
	tests := []struct {
		name, declarations, property, want string
	}{
		{
			name: "important shorthand beats later normal longhand",
			declarations: "marker: url(#important) !important; marker-start: url(#normal)",
			property: "marker-start", want: "url(#important)",
		},
		{
			name: "important longhand beats later normal shorthand",
			declarations: "marker-start: url(#important) !important; marker: url(#normal)",
			property: "marker-start", want: "url(#important)",
		},
		{
			name: "later important longhand beats important shorthand",
			declarations: "marker: url(#all) !important; marker-mid: url(#mid) !important",
			property: "marker-mid", want: "url(#mid)",
		},
		{
			name: "later important shorthand beats important longhand",
			declarations: "marker-end: url(#end) !important; marker: url(#all) !important",
			property: "marker-end", want: "url(#all)",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}}
			style := &svgNode{name: "style", parent: root, text: ".shape { " + tc.declarations + "; }"}
			root.children = []*svgNode{style}
			node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
			if got := computedMarkerProperty(node, tc.property, "none", nil); got != tc.want {
				t.Fatalf("%s = %q, want %q", tc.property, got, tc.want)
			}
		})
	}
}

func TestMarkerImportantLayerOrderAcrossShorthandAndLonghand(t *testing.T) {
	tests := []struct {
		name, stylesheet, property, want string
	}{
		{
			name: "earlier layer important shorthand beats later layer important longhand",
			stylesheet: "@layer early, late; @layer early { .shape { marker: url(#early) !important; } } @layer late { .shape { marker-start: url(#late) !important; } }",
			property: "marker-start", want: "url(#early)",
		},
		{
			name: "earlier layer important longhand beats later layer important shorthand",
			stylesheet: "@layer early, late; @layer early { .shape { marker-mid: url(#early) !important; } } @layer late { .shape { marker: url(#late) !important; } }",
			property: "marker-mid", want: "url(#early)",
		},
		{
			name: "layered important longhand beats unlayered important shorthand",
			stylesheet: "@layer named { .shape { marker-end: url(#named) !important; } } .shape { marker: url(#unlayered) !important; }",
			property: "marker-end", want: "url(#named)",
		},
		{
			name: "layered important shorthand beats unlayered important longhand",
			stylesheet: "@layer named { .shape { marker: url(#named) !important; } } .shape { marker-start: url(#unlayered) !important; }",
			property: "marker-start", want: "url(#named)",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}}
			style := &svgNode{name: "style", parent: root, text: tc.stylesheet}
			root.children = []*svgNode{style}
			node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
			if got := computedMarkerProperty(node, tc.property, "none", nil); got != tc.want {
				t.Fatalf("%s = %q, want %q", tc.property, got, tc.want)
			}
		})
	}
}

func TestMarkerInlineImportantBeatsNamedLayerImportantAcrossShorthand(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", parent: root, text: "@layer named { .shape { marker: url(#layered) !important; } }"}
	root.children = []*svgNode{style}
	node := &svgNode{name: "path", parent: root, attrs: map[string]string{
		"class": "shape", "style": "marker-start: url(#inline) !important",
	}}
	if got := computedMarkerProperty(node, "marker-start", "none", nil); got != "url(#inline)" {
		t.Fatalf("inline important shorthand = %q, want url(#inline)", got)
	}
}

// L1824: nested and anonymous cascade layers must remain distinct candidates
// for Marker shorthand and longhands, including reversed important ordering.
func TestMarkerNestedLayerCascadeAcrossShorthandAndLonghand(t *testing.T) {
	tests := []struct {
		name, stylesheet, property, want string
	}{
		{
			name: "later nested layer wins normal cascade",
			stylesheet: "@layer outer { @layer first { .shape { marker: url(#first); } } @layer second { .shape { marker-start: url(#second); } } }",
			property: "marker-start", want: "url(#second)",
		},
		{
			name: "earlier nested layer wins important cascade",
			stylesheet: "@layer outer { @layer first { .shape { marker: url(#first) !important; } } @layer second { .shape { marker-start: url(#second) !important; } } }",
			property: "marker-start", want: "url(#first)",
		},
		{
			name: "nested layer beats parent layer for important",
			stylesheet: "@layer outer { .shape { marker: url(#parent) !important; } @layer inner { .shape { marker-mid: url(#inner) !important; } } }",
			property: "marker-mid", want: "url(#inner)",
		},
		{
			name: "parent layer beats nested layer for normal",
			stylesheet: "@layer outer { .shape { marker-end: url(#parent); } @layer inner { .shape { marker: url(#inner); } } }",
			property: "marker-end", want: "url(#parent)",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}}
			style := &svgNode{name: "style", parent: root, text: tc.stylesheet}
			root.children = []*svgNode{style}
			node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
			if got := computedMarkerProperty(node, tc.property, "none", nil); got != tc.want {
				t.Fatalf("%s = %q, want %q", tc.property, got, tc.want)
			}
		})
	}
}

func TestMarkerAnonymousLayerCascadeAcrossShorthandAndLonghand(t *testing.T) {
	tests := []struct {
		name, stylesheet, property, want string
	}{
		{
			name: "later anonymous layer wins normal cascade",
			stylesheet: "@layer { .shape { marker: url(#anonymous-first); } } @layer { .shape { marker-start: url(#anonymous-second); } }",
			property: "marker-start", want: "url(#anonymous-second)",
		},
		{
			name: "earlier anonymous layer wins important cascade",
			stylesheet: "@layer { .shape { marker: url(#anonymous-first) !important; } } @layer { .shape { marker-start: url(#anonymous-second) !important; } }",
			property: "marker-start", want: "url(#anonymous-first)",
		},
		{
			name: "anonymous important beats unlayered important",
			stylesheet: "@layer { .shape { marker: url(#anonymous) !important; } } .shape { marker-end: url(#unlayered) !important; }",
			property: "marker-end", want: "url(#anonymous)",
		},
		{
			name: "unlayered normal beats anonymous normal",
			stylesheet: "@layer { .shape { marker-mid: url(#anonymous); } } .shape { marker: url(#unlayered); }",
			property: "marker-mid", want: "url(#unlayered)",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}}
			style := &svgNode{name: "style", parent: root, text: tc.stylesheet}
			root.children = []*svgNode{style}
			node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
			if got := computedMarkerProperty(node, tc.property, "none", nil); got != tc.want {
				t.Fatalf("%s = %q, want %q", tc.property, got, tc.want)
			}
		})
	}
}

// L1825: stylesheet layer order is shared across style elements, while
// repeated named layers contribute to the same layer rather than new layers.
func TestMarkerCascadeAcrossMultipleStyleElements(t *testing.T) {
	tests := []struct {
		name, first, second, property, want string
	}{
		{
			name: "later unlayered stylesheet declaration wins",
			first: ".shape { marker: url(#first); }",
			second: ".shape { marker-start: url(#second); }",
			property: "marker-start", want: "url(#second)",
		},
		{
			name: "later named layer wins normal cascade",
			first: "@layer early { .shape { marker: url(#early); } }",
			second: "@layer late { .shape { marker-start: url(#late); } }",
			property: "marker-start", want: "url(#late)",
		},
		{
			name: "earlier named layer wins important cascade across style elements",
			first: "@layer early { .shape { marker: url(#early) !important; } }",
			second: "@layer late { .shape { marker-start: url(#late) !important; } }",
			property: "marker-start", want: "url(#early)",
		},
		{
			name: "repeated named layer merges across style elements",
			first: "@layer shared { .shape { marker: url(#first) !important; } }",
			second: "@layer shared { .shape { marker-start: url(#second) !important; } }",
			property: "marker-start", want: "url(#second)",
		},
		{
			name: "first declaration fixes named layer order across style elements",
			first: "@layer late { .shape { marker-start: url(#late) !important; } }",
			second: "@layer early { .shape { marker: url(#early) !important; } }",
			property: "marker-start", want: "url(#late)",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}}
			first := &svgNode{name: "style", parent: root, text: tc.first}
			second := &svgNode{name: "style", parent: root, text: tc.second}
			root.children = []*svgNode{first, second}
			node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
			if got := computedMarkerProperty(node, tc.property, "none", nil); got != tc.want {
				t.Fatalf("%s = %q, want %q", tc.property, got, tc.want)
			}
		})
	}
}

func TestMarkerInlineImportantBeatsNamedLayerImportantAcrossStyleElements(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	first := &svgNode{name: "style", parent: root, text: "@layer first { .shape { marker: url(#first) !important; } }"}
	second := &svgNode{name: "style", parent: root, text: "@layer second { .shape { marker-start: url(#second) !important; } }"}
	root.children = []*svgNode{first, second}
	node := &svgNode{name: "path", parent: root, attrs: map[string]string{
		"class": "shape", "style": "marker-start: url(#inline) !important",
	}}
	if got := computedMarkerProperty(node, "marker-start", "none", nil); got != "url(#inline)" {
		t.Fatalf("inline important across style elements = %q, want url(#inline)", got)
	}
}

func TestMarkerShorthandLonghandDeclarationOrderAcrossStyleElements(t *testing.T) {
	tests := []struct {
		name, first, second, property, want string
	}{
		{
			name: "later shorthand overrides earlier longhand",
			first: ".shape { marker-start: url(#longhand); }",
			second: ".shape { marker: url(#shorthand); }",
			property: "marker-start", want: "url(#shorthand)",
		},
		{
			name: "later longhand overrides earlier shorthand",
			first: ".shape { marker: url(#shorthand); }",
			second: ".shape { marker-start: url(#longhand); }",
			property: "marker-start", want: "url(#longhand)",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}}
			root.children = []*svgNode{
				{name: "style", parent: root, text: tc.first},
				{name: "style", parent: root, text: tc.second},
			}
			node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
			if got := computedMarkerProperty(node, tc.property, "none", nil); got != tc.want {
				t.Fatalf("%s = %q, want %q", tc.property, got, tc.want)
			}
		})
	}
}

// L1826: invalid specified Marker values are removed before cascade selection,
// while var() values remain deferred until computed-value substitution.
func TestMarkerInvalidSpecifiedValuesAreDiscardedBeforeCascade(t *testing.T) {
	tests := []struct {
		name, stylesheet, property, want string
	}{
		{
			name: "invalid longhand does not mask lower valid declaration",
			stylesheet: ".shape { marker-start: url(#valid); } .shape { marker-start: red; }",
			property: "marker-start", want: "url(#valid)",
		},
		{
			name: "invalid shorthand does not mask valid longhand",
			stylesheet: ".shape { marker-start: url(#longhand); } .shape { marker: red; }",
			property: "marker-start", want: "url(#longhand)",
		},
		{
			name: "invalid important shorthand does not mask valid normal longhand",
			stylesheet: ".shape { marker-start: url(#longhand); } .shape { marker: red !important; }",
			property: "marker-start", want: "url(#longhand)",
		},
		{
			name: "valid none shorthand resets longhand",
			stylesheet: ".shape { marker-start: url(#longhand); } .shape { marker: none; }",
			property: "marker-start", want: "none",
		},
		{
			name: "invalid inline shorthand does not mask stylesheet longhand",
			stylesheet: ".shape { marker-start: url(#stylesheet); }",
			property: "marker-start", want: "url(#stylesheet)",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}}
			root.children = []*svgNode{{name: "style", parent: root, text: tc.stylesheet}}
			attrs := map[string]string{"class": "shape"}
			if tc.name == "invalid inline shorthand does not mask stylesheet longhand" {
				attrs["style"] = "marker: red"
			}
			node := &svgNode{name: "path", parent: root, attrs: attrs}
			if got := computedMarkerProperty(node, tc.property, "none", nil); got != tc.want {
				t.Fatalf("%s = %q, want %q", tc.property, got, tc.want)
			}
		})
	}
}

func TestMarkerValueGrammarAndDeferredVarSubstitution(t *testing.T) {
	for _, value := range []string{
		"none", "inherit", "initial", "unset", "revert", "revert-layer",
		"url(#tip)", "url('#tip')", "url( '#tip' )", "var(--marker)", "var(--marker, none)", "var(--marker, url(#fallback))",
	} {
		if !validMarkerPropertyValue(value) {
			t.Errorf("validMarkerPropertyValue(%q) = false, want true", value)
		}
	}
	for _, value := range []string{
		"", "red", "url()", "url(#tip) red", "url(#tip) garbage",
		"url(#tip", "url(#tip))", "none extra", "red var(--marker)", "myvar(--marker)", "var()", "var(--)", "var(--) ", "var(--marker) red", "var(--marker",
	} {
		if validMarkerPropertyValue(value) {
			t.Errorf("validMarkerPropertyValue(%q) = true, want false", value)
		}
	}

	root := &svgNode{name: "svg", attrs: map[string]string{}}
	root.children = []*svgNode{{name: "style", parent: root, text: ".shape { marker-start: url(#lower); marker-start: var(--missing); }"}}
	node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
	if got := computedMarkerProperty(node, "marker-start", "inherit-value", nil); got != "inherit-value" {
		t.Fatalf("invalid winning var() = %q, want inherited value; lower declaration must not reappear", got)
	}
}

// L1827: Marker shorthand CSS-wide keywords must produce the same computed
// result for each of its three longhand properties.
func TestMarkerShorthandCSSWideKeywordsExpandConsistently(t *testing.T) {
	tests := []struct {
		keyword, want string
	}{
		{"inherit", "parent-marker"},
		{"unset", "parent-marker"},
		{"initial", "none"},
		{"revert", "none"},
		{"revert-layer", "parent-marker"},
	}
	for _, tc := range tests {
		for _, property := range []string{"marker-start", "marker-mid", "marker-end"} {
			t.Run(tc.keyword+"/"+property, func(t *testing.T) {
				root := &svgNode{name: "svg", attrs: map[string]string{}}
				root.children = []*svgNode{{name: "style", parent: root, text: ".shape { marker: " + tc.keyword + "; }"}}
				node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
				if got := computedMarkerProperty(node, property, "parent-marker", nil); got != tc.want {
					t.Fatalf("%s = %q, want %q", property, got, tc.want)
				}
			})
		}
	}
}

// L1828: nested var() fallback expressions are resolved recursively, and
// cyclic custom-property references select the outer fallback without
// exposing a lower cascade declaration.
func TestMarkerNestedVarFallbackAndCycleResolution(t *testing.T) {
	tests := []struct {
		name, declarations, want string
	}{
		{
			name: "nested custom property fallback",
			declarations: ".shape { --outer: var(--missing, url(#fallback)); marker-start: var(--outer); }",
			want: "url(#fallback)",
		},
		{
			name: "nested fallback expression",
			declarations: ".shape { marker-mid: var(--missing, var(--also-missing, none)); }",
			want: "none",
		},
		{
			name: "cyclic reference uses fallback",
			declarations: ".shape { --first: var(--second); --second: var(--first); marker-end: var(--first, url(#safe)); }",
			want: "url(#safe)",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}}
			root.children = []*svgNode{{name: "style", parent: root, text: tc.declarations}}
			node := &svgNode{name: "path", parent: root, attrs: map[string]string{"class": "shape"}}
			property := "marker-start"
			if tc.name == "nested fallback expression" { property = "marker-mid" }
			if tc.name == "cyclic reference uses fallback" { property = "marker-end" }
			if got := computedMarkerProperty(node, property, "inherited-marker", nil); got != tc.want {
				t.Fatalf("%s = %q, want %q", property, got, tc.want)
			}
		})
	}
}

// L1829: Marker references share CSS URL tokenization and URI fragment
// decoding, including escaped '#' and percent-encoded UTF-8 identifiers.
func TestMarkerURLFragmentEscapesAndEncoding(t *testing.T) {
	tests := []struct {
		name, raw, want string
	}{
		{"quoted fragment with whitespace", `url( "#tip" )`, "tip"},
		{"percent-encoded UTF-8", "url(#tip%C3%A9)", "tipé"},
		{"CSS hex escape for hash", `url(\23 tip)`, "tip"},
		{"literal plus remains plus", "url(#tip+name)", "tip+name"},
		{"encoded slash", "url(#tip%2Fname)", "tip/name"},
		{"malformed percent escape", "url(#tip%2G)", ""},
		{"invalid UTF-8 escape", "url(#tip%FF)", ""},
		{"empty fragment", "url(#)", ""},
		{"external document", "url(other.svg#tip)", ""},
		{"trailing token", "url(#tip) none", ""},
		{"unclosed quote", `url("#tip)`, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseGradientReference(tc.raw); got != tc.want {
				t.Fatalf("parseGradientReference(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestMarkerPercentEncodedUnicodeIDResolvesAtRenderTime(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<marker id="tipé" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="none" marker-end="url(#tip%C3%A9)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("percent-encoded Marker reference pixel = %#v, want opaque red", got)
	}
}

 
// L1839 — the Marker viewport clips pixels produced by descendant filters,
// not merely the unfiltered source geometry.
func TestMarkerViewportClipsDescendantFilterOutput(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<filter id="expand" x="-100%" y="-100%" width="300%" height="300%">
				<feOffset dx="1" dy="0"/>
			</filter>
			<marker id="bounded" markerUnits="userSpaceOnUse" markerWidth="2" markerHeight="2"
				refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="2" height="2" fill="red" filter="url(#expand)"/>
			</marker>
		</defs>
		<path d="M3 3 L3 3" fill="none" stroke="none" marker-end="url(#bounded)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 6})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if inside.R < 200 || inside.G > 30 || inside.B > 30 || inside.A < 240 {
		t.Fatalf("filtered Marker pixel inside viewport = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(5, 3)).(color.NRGBA)
	if outside.A != 0 {
		t.Fatalf("filtered Marker pixel outside viewport = %#v, want transparent", outside)
	}
}


// L1840 — Marker placement under a transformed <use> host must be identical
// to rendering the referenced geometry directly under the same transform.
func TestMarkerPlacementThroughTransformedUseMatchesExpandedGeometry(t *testing.T) {
	marker := `<defs>
		<marker id="use-marker" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="4"
			refX="0" refY="0" orient="auto">
			<path d="M0 -2 L6 0 L0 2 Z" fill="red"/>
		</marker>
		<path id="use-marked-path" d="M2 3 L8 7" fill="none" stroke="none"
			marker-end="url(#use-marker)"/>
	</defs>`
	transform := `translate(5 3) scale(1.5 1.2)`
	throughUse := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20">
		` + marker + `
		<use href="#use-marked-path" transform="` + transform + `"/>
	</svg>`
	expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20">
		<defs>
			<marker id="use-marker" markerUnits="userSpaceOnUse" markerWidth="6" markerHeight="4"
				refX="0" refY="0" orient="auto">
				<path d="M0 -2 L6 0 L0 2 Z" fill="red"/>
			</marker>
		</defs>
		<g transform="` + transform + `">
			<path d="M2 3 L8 7" fill="none" stroke="none" marker-end="url(#use-marker)"/>
		</g>
	</svg>`
	got, err := Render([]byte(throughUse), Options{Width: 32, Height: 20})
	if err != nil {
		t.Fatalf("Render(transformed use host): %v", err)
	}
	want, err := Render([]byte(expanded), Options{Width: 32, Height: 20})
	if err != nil {
		t.Fatalf("Render(expanded transformed host): %v", err)
	}
	for y := 0; y < 20; y++ {
		for x := 0; x < 32; x++ {
			if gotPixel, wantPixel := got.RGBAAt(x, y), want.RGBAAt(x, y); gotPixel != wantPixel {
				t.Fatalf("transformed <use> Marker raster differs from expanded geometry at (%d,%d): got %#v, want %#v",
					x, y, gotPixel, wantPixel)
			}
		}
	}
	painted := false
	for _, pixel := range got.Pix {
		if pixel != 0 {
			painted = true
			break
		}
	}
	if !painted {
		t.Fatal("transformed <use> Marker produced no paint")
	}
}


// L1841 — Marker placement must remain stable through nested Use shadow trees.
func TestMarkerPlacementThroughNestedUseMatchesExpandedGeometry(t *testing.T) {
	defs := `<defs>
		<marker id="nested-use-marker" markerUnits="userSpaceOnUse" markerWidth="5" markerHeight="4"
			refX="0" refY="0" orient="auto">
			<path d="M0 -2 L5 0 L0 2 Z" fill="red"/>
		</marker>
		<path id="nested-use-path" d="M1 2 L6 5" fill="none" stroke="none"
			marker-end="url(#nested-use-marker)"/>
		<g id="nested-use-inner">
			<use href="#nested-use-path" transform="translate(2 1)"/>
		</g>
	</defs>`
	throughNestedUse := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="22">
		` + defs + `
		<use href="#nested-use-inner" transform="translate(7 4) rotate(12)"/>
	</svg>`
	expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="22">
		<defs>
			<marker id="nested-use-marker" markerUnits="userSpaceOnUse" markerWidth="5" markerHeight="4"
				refX="0" refY="0" orient="auto">
				<path d="M0 -2 L5 0 L0 2 Z" fill="red"/>
			</marker>
		</defs>
		<g transform="translate(7 4) rotate(12)">
			<g transform="translate(2 1)">
				<path d="M1 2 L6 5" fill="none" stroke="none" marker-end="url(#nested-use-marker)"/>
			</g>
		</g>
	</svg>`
	got, err := Render([]byte(throughNestedUse), Options{Width: 32, Height: 22})
	if err != nil {
		t.Fatalf("Render(nested Use Marker): %v", err)
	}
	want, err := Render([]byte(expanded), Options{Width: 32, Height: 22})
	if err != nil {
		t.Fatalf("Render(expanded nested Use Marker): %v", err)
	}
	for y := 0; y < 22; y++ {
		for x := 0; x < 32; x++ {
			if gotPixel, wantPixel := got.RGBAAt(x, y), want.RGBAAt(x, y); gotPixel != wantPixel {
				t.Fatalf("nested Use Marker raster differs from expanded geometry at (%d,%d): got %#v, want %#v",
					x, y, gotPixel, wantPixel)
			}
		}
	}
	painted := false
	for _, pixel := range got.Pix {
		if pixel != 0 {
			painted = true
			break
		}
	}
	if !painted {
		t.Fatal("nested Use Marker produced no paint")
	}
}


// L1842 — the Marker viewport must clip overflow after nested Use transforms.
func TestNestedUseMarkerViewportClipsTransformedOverflow(t *testing.T) {
	defs := `<defs>
		<marker id="nested-clip-marker" markerUnits="userSpaceOnUse"
			markerWidth="4" markerHeight="4" viewBox="0 0 4 4"
			refX="0" refY="0" orient="0">
			<rect x="-2" y="-2" width="8" height="8" fill="red"/>
		</marker>
		<path id="nested-clip-path" d="M2 2 L8 2" fill="none" stroke="none"
			marker-end="url(#nested-clip-marker)"/>
		<g id="nested-clip-inner">
			<use href="#nested-clip-path" transform="translate(2 1)"/>
		</g>
	</defs>`
	throughNestedUse := `<svg xmlns="http://www.w3.org/2000/svg" width="28" height="16">
		` + defs + `
		<use href="#nested-clip-inner" transform="translate(7 4)"/>
	</svg>`
	expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="28" height="16">
		<defs>
			<marker id="nested-clip-marker" markerUnits="userSpaceOnUse"
				markerWidth="4" markerHeight="4" viewBox="0 0 4 4"
				refX="0" refY="0" orient="0">
				<rect x="-2" y="-2" width="8" height="8" fill="red"/>
			</marker>
		</defs>
		<g transform="translate(7 4)">
			<g transform="translate(2 1)">
				<path d="M2 2 L8 2" fill="none" stroke="none" marker-end="url(#nested-clip-marker)"/>
			</g>
		</g>
	</svg>`
	got, err := Render([]byte(throughNestedUse), Options{Width: 28, Height: 16})
	if err != nil {
		t.Fatalf("Render(nested Use Marker viewport): %v", err)
	}
	want, err := Render([]byte(expanded), Options{Width: 28, Height: 16})
	if err != nil {
		t.Fatalf("Render(expanded nested Marker viewport): %v", err)
	}
	for y := 0; y < 16; y++ {
		for x := 0; x < 28; x++ {
			if gotPixel, wantPixel := got.RGBAAt(x, y), want.RGBAAt(x, y); gotPixel != wantPixel {
				t.Fatalf("nested Use Marker viewport raster differs from expanded geometry at (%d,%d): got %#v, want %#v",
					x, y, gotPixel, wantPixel)
			}
		}
	}
	inside := got.RGBAAt(18, 8)
	if inside.R < 240 || inside.G > 10 || inside.B > 10 || inside.A < 240 {
		t.Fatalf("pixel inside transformed Marker viewport = %#v, want opaque red", inside)
	}
	for _, point := range [][2]int{{16, 8}, {21, 8}, {18, 6}, {18, 12}} {
		outside := got.RGBAAt(point[0], point[1])
		if outside.A != 0 {
			t.Errorf("pixel outside transformed Marker viewport at %v = %#v, want transparent", point, outside)
		}
	}
}


// L1843 — non-uniform transforms on nested Use instances must preserve Marker viewport clipping.
func TestNestedUseMarkerViewportClipsNonUniformScale(t *testing.T) {
	defs := `<defs>
		<marker id="nested-scale-marker" markerUnits="userSpaceOnUse"
			markerWidth="4" markerHeight="4" viewBox="0 0 4 4"
			refX="0" refY="0" orient="0">
			<rect x="-2" y="-2" width="8" height="8" fill="red"/>
		</marker>
		<path id="nested-scale-path" d="M2 2 L8 2" fill="none" stroke="none"
			marker-end="url(#nested-scale-marker)"/>
		<g id="nested-scale-inner">
			<use href="#nested-scale-path" transform="translate(2 1)"/>
		</g>
	</defs>`
	throughNestedUse := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24">
		` + defs + `
		<use href="#nested-scale-inner" transform="translate(7 4) scale(1.5 1.25)"/>
	</svg>`
	expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24">
		<defs>
			<marker id="nested-scale-marker" markerUnits="userSpaceOnUse"
				markerWidth="4" markerHeight="4" viewBox="0 0 4 4"
				refX="0" refY="0" orient="0">
				<rect x="-2" y="-2" width="8" height="8" fill="red"/>
			</marker>
		</defs>
		<g transform="translate(7 4) scale(1.5 1.25)">
			<g transform="translate(2 1)">
				<path d="M2 2 L8 2" fill="none" stroke="none" marker-end="url(#nested-scale-marker)"/>
			</g>
		</g>
	</svg>`
	got, err := Render([]byte(throughNestedUse), Options{Width: 40, Height: 24})
	if err != nil {
		t.Fatalf("Render(non-uniformly scaled nested Use Marker): %v", err)
	}
	want, err := Render([]byte(expanded), Options{Width: 40, Height: 24})
	if err != nil {
		t.Fatalf("Render(expanded non-uniformly scaled Marker): %v", err)
	}
	for y := 0; y < 24; y++ {
		for x := 0; x < 40; x++ {
			if gotPixel, wantPixel := got.RGBAAt(x, y), want.RGBAAt(x, y); gotPixel != wantPixel {
				t.Fatalf("non-uniform nested Use Marker raster differs from expanded geometry at (%d,%d): got %#v, want %#v",
					x, y, gotPixel, wantPixel)
			}
		}
	}
	inside := got.RGBAAt(24, 9)
	if inside.R < 240 || inside.G > 10 || inside.B > 10 || inside.A < 240 {
		t.Fatalf("pixel inside non-uniformly transformed Marker viewport = %#v, want opaque red", inside)
	}
	for _, point := range [][2]int{{21, 9}, {29, 9}, {24, 6}, {24, 14}} {
		outside := got.RGBAAt(point[0], point[1])
		if outside.A != 0 {
			t.Errorf("pixel outside non-uniformly transformed Marker viewport at %v = %#v, want transparent", point, outside)
		}
	}
}


// L1844 — rotation composed with non-uniform scaling must keep nested Use Marker clipping consistent.
func TestNestedUseMarkerViewportClipsRotatedNonUniformScale(t *testing.T) {
	defs := `<defs>
		<marker id="nested-rotate-marker" markerUnits="userSpaceOnUse"
			markerWidth="4" markerHeight="4" viewBox="0 0 4 4"
			refX="0" refY="0" orient="0">
			<rect x="-2" y="-2" width="8" height="8" fill="red"/>
		</marker>
		<path id="nested-rotate-path" d="M2 2 L8 2" fill="none" stroke="none"
			marker-end="url(#nested-rotate-marker)"/>
		<g id="nested-rotate-inner">
			<use href="#nested-rotate-path" transform="translate(2 1)"/>
		</g>
	</defs>`
	throughNestedUse := `<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32">
		` + defs + `
		<use href="#nested-rotate-inner" transform="translate(15 6) rotate(25) scale(1.5 1.25)"/>
	</svg>`
	expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32">
		<defs>
			<marker id="nested-rotate-marker" markerUnits="userSpaceOnUse"
				markerWidth="4" markerHeight="4" viewBox="0 0 4 4"
				refX="0" refY="0" orient="0">
				<rect x="-2" y="-2" width="8" height="8" fill="red"/>
			</marker>
		</defs>
		<g transform="translate(15 6) rotate(25) scale(1.5 1.25)">
			<g transform="translate(2 1)">
				<path d="M2 2 L8 2" fill="none" stroke="none" marker-end="url(#nested-rotate-marker)"/>
			</g>
		</g>
	</svg>`
	got, err := Render([]byte(throughNestedUse), Options{Width: 48, Height: 32})
	if err != nil {
		t.Fatalf("Render(rotated non-uniform nested Use Marker): %v", err)
	}
	want, err := Render([]byte(expanded), Options{Width: 48, Height: 32})
	if err != nil {
		t.Fatalf("Render(expanded rotated non-uniform Marker): %v", err)
	}
	painted := false
	for y := 0; y < 32; y++ {
		for x := 0; x < 48; x++ {
			gotPixel, wantPixel := got.RGBAAt(x, y), want.RGBAAt(x, y)
			if gotPixel != wantPixel {
				t.Fatalf("rotated non-uniform nested Use Marker raster differs from expanded geometry at (%d,%d): got %#v, want %#v",
					x, y, gotPixel, wantPixel)
			}
			if gotPixel.A != 0 {
				painted = true
			}
		}
	}
	if !painted {
		t.Fatal("rotated non-uniform nested Use Marker produced no paint")
	}
	if pixel := got.RGBAAt(0, 0); pixel.A != 0 {
		t.Fatalf("pixel outside rotated Marker instance = %#v, want transparent", pixel)
	}
}


// L1883: a Marker viewport validation error must unwind its reference scope
// and temporary surface budget before the failed render returns.
func TestMarkerReferenceScopeUnwindsAfterViewportError(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2" viewBox="0 0 4 2">
		<defs><marker id="invalid-budget-marker" markerUnits="userSpaceOnUse" markerWidth="-1" markerHeight="1"><rect width="1" height="1" fill="blue"/></marker></defs>
		<path d="M1 1 L3 1" fill="none" stroke="red" marker-start="url(#invalid-budget-marker)"/>
	</svg>`)
	root, err := parseSVG(bytes.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() marker error fixture: %v", err)
	}
	budget := &temporarySurfaceBudget{}
	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderTreeWithBudget(root, dst, budget); err == nil {
		t.Fatal("renderTreeWithBudget() accepted a negative Marker viewport dimension")
	}
	if budget.activeReferenceScopes != 0 || budget.usedPixels != 0 ||
		len(budget.maskStack) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("failed Marker render leaked budget state: scopes=%d pixels=%d masks=%v filters=%v",
			budget.activeReferenceScopes, budget.usedPixels, budget.maskStack, budget.filterStack)
	}
}


// L2152: a later non-marker node owns a duplicate ID; the earlier Marker
// must not remain reachable through marker-end.
func TestDuplicateIDWonByNonMarkerDisablesEarlierMarker(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs><marker id="shared" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="2" orient="auto"><rect width="4" height="4" fill="blue"/></marker></defs>
		<rect id="shared" width="1" height="1"/>
		<path d="M1 3 L5 3" fill="none" stroke="red" stroke-width="1" marker-end="url(#shared)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 6})
	if err != nil { t.Fatalf("Render duplicate ID shadowing marker: %v", err) }
	got := img.RGBAAt(8, 3)
	if got.A != 0 {
		t.Fatalf("shadowed Marker remained active at marker-only point: %#v, want transparent", got)
	}
}


// L2153: when multiple Markers share an ID, the final document target
// supplies the marker content.
func TestDuplicateMarkerIDUsesFinalResource(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<marker id="shared" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="2" orient="auto"><rect width="4" height="4" fill="red"/></marker>
			<marker id="shared" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="2" orient="auto"><rect width="4" height="4" fill="blue"/></marker>
		</defs>
		<path d="M1 4 L5 4" fill="none" stroke="none" marker-end="url(#shared)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil { t.Fatalf("Render duplicate Marker resources: %v", err) }
	got := img.RGBAAt(7, 4)
	if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
		t.Fatalf("final Marker target was not used at marker body: %#v, want opaque blue", got)
	}
}


func TestMarkerChildClipPathReferenceUsesDocumentURIContext(t *testing.T) {
	tests := []struct {
		name, href, effectiveBase string
		wantSupported bool
	}{
		{
			name: "absolute URI for current document",
			href: `url("https://example.test/drawing.svg#clip")`,
			effectiveBase: "https://example.test/drawing.svg",
			wantSupported: true,
		},
		{
			name: "fragment under external XML Base",
			href: "url(#clip)",
			effectiveBase: "https://cdn.example.test/sprite.svg",
			wantSupported: false,
		},
		{
			name: "absolute URI for another document",
			href: "url(https://cdn.example.test/other.svg#clip)",
			effectiveBase: "https://example.test/drawing.svg",
			wantSupported: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{documentBaseURI: "https://example.test/drawing.svg"}
			child := &svgNode{
				name: "rect",
				attrs: map[string]string{"clip-path": tc.href},
				parent: root,
				effectiveBaseURI: tc.effectiveBase,
			}
			clip := &svgNode{name: "clipPath", namespaceURI: svgNamespaceURI}
			_, supported, err := markerChildClipPathBoundsRecursive(
				child, floatBounds{}, map[string]*svgNode{"clip": clip},
				make(map[string]bool), 100, 100, 16, 16, nil, svgStyle{},
				make(map[*svgNode]bool),
			)
			if err != nil {
				t.Fatalf("markerChildClipPathBoundsRecursive() error = %v", err)
			}
			if supported != tc.wantSupported {
				t.Fatalf("supported = %v, want %v", supported, tc.wantSupported)
			}
		})
	}
}

func TestMarkerReferenceUsesEffectiveXMLBaseDocumentIdentity(t *testing.T) {
	tests := []struct {
		name, xmlBase string
		wantMarker bool
	}{
		{name: "relative base remains current document", xmlBase: "drawing.svg", wantMarker: true},
		{name: "relative base points to another resource", xmlBase: "assets/", wantMarker: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"12\" height=\"8\" xml:base=\"" + tc.xmlBase + "\">" +
				"<defs><marker id=\"arrow\" markerUnits=\"userSpaceOnUse\" markerWidth=\"4\" markerHeight=\"4\" refX=\"0\" refY=\"2\" orient=\"0\"><rect width=\"4\" height=\"4\" fill=\"blue\"/></marker></defs>" +
				"<path d=\"M1 4 L5 4\" fill=\"none\" stroke=\"none\" marker-end=\"url(#arrow)\"/></svg>")
			img, err := Render(source, Options{Width: 12, Height: 8, BaseURI: "https://example.test/drawing.svg"})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			got := img.RGBAAt(7, 4)
			if tc.wantMarker {
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Fatalf("same-document Marker reference pixel = %#v, want opaque blue", got)
				}
			} else if got.A != 0 {
				t.Fatalf("external-resource Marker reference painted local content: %#v, want transparent", got)
			}
		})
	}
}


// parseCSSAbsoluteLength is shared by SVG length-valued properties. CSS pt
// units must use the 96/72 CSS-pixel conversion, not integer division.
func TestCSSAbsoluteLengthConvertsAbsoluteUnitsToCSSPixels(t *testing.T) {
	tests := []struct {
		value string
		want  float64
	}{
		{value: "1px", want: 1},
		{value: "1in", want: 96},
		{value: "2.54cm", want: 96},
		{value: "25.4mm", want: 96},
		{value: "72pt", want: 96},
		{value: "6pc", want: 96},
	}
	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			got := parseCSSAbsoluteLength(test.value, math.NaN())
			if math.IsNaN(got) || math.Abs(got-test.want) > 1e-9 {
				t.Fatalf("parseCSSAbsoluteLength(%q) = %v, want %v CSS px", test.value, got, test.want)
			}
		})
	}
	if got := parseCSSAbsoluteLength("not-a-length", 17); got != 17 {
		t.Fatalf("invalid absolute length fallback = %v, want 17", got)
	}
}


// DEV-1016: refX/refY var() substitution uses the marker's computed custom
// property environment and resolves em against the marker's computed font size.
func TestComputedMarkerReferenceCoordinateResolvesLocalCustomProperty(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{"style": "font-size: 20px; --marker-ref: 1em"}}
	marker := &svgNode{
		name: "marker",
		parent: root,
		attrs: map[string]string{
			"style": "font-size: 12px; --marker-ref: calc(50% + 2px); refX: var(--marker-ref)",
		},
	}
	got := computedMarkerReferenceCoordinate(marker, "refX", 8, 10, -1, 12, 20)
	// 50% of the viewBox extent (4) plus 2px, then the non-zero
	// viewBox origin (10). The marker's local custom property overrides
	// the inherited 1em declaration.
	if math.Abs(got-16) > 1e-9 {
		t.Fatalf("computed refX with local custom property = %v, want 16", got)
	}
}

// An inherited custom property remains available when the refX declaration
// itself is specified on a descendant Marker; relative lengths are computed
// with the descendant's font metrics, not the ancestor's.
func TestComputedMarkerReferenceCoordinateResolvesInheritedCustomProperty(t *testing.T) {
	root := &svgNode{
		name: "svg",
		attrs: map[string]string{
			"style": "font-size: 20px; --marker-ref: calc(25% + 1em)",
		},
	}
	marker := &svgNode{
		name: "marker",
		parent: root,
		attrs: map[string]string{
			"style": "font-size: 12px; refX: var(--marker-ref)",
		},
	}
	got := computedMarkerReferenceCoordinate(marker, "refX", 8, 10, -1, 12, 20)
	// 25% of 8 is 2; 1em is computed using the marker's 12px font size;
	// the percentage contribution is then translated by viewBox min-x=10.
	if math.Abs(got-24) > 1e-9 {
		t.Fatalf("computed refX with inherited custom property = %v, want 24", got)
	}
}


// DEV-1017: custom-property values used by refX are computed in the Marker
// element's style context and must render identically to their resolved lengths.
func TestRenderMarkerReferenceCustomPropertyMatchesResolvedLength(t *testing.T) {
	render := func(t *testing.T, markerStyle, refX string) image.Image {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="24">
			<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="20" markerHeight="10"
				viewBox="0 0 20 10" ` + markerStyle + ` refX="` + refX + `" refY="5" orient="0">
				<rect x="0" y="0" width="5" height="10" fill="red"/>
			</marker></defs>
			<path d="M8 12 L32 12" fill="none" stroke="none" marker-end="url(#m)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 48, Height: 24})
		if err != nil {
			t.Fatalf("Render(markerStyle=%q, refX=%q): %v", markerStyle, refX, err)
		}
		return img
	}

	t.Run("marker-local custom property with length-percentage math", func(t *testing.T) {
		withVariable := render(t, `style="--reference: calc(50% + 2px)"`, "var(--reference)")
		resolved := render(t, "", "12")
		assertMarkerImagesEqual(t, withVariable, resolved,
			"Marker-local custom property calc(50% + 2px) equals refX=12")
	})

	t.Run("inherited custom property uses marker font metrics", func(t *testing.T) {
		renderWithRoot := func(t *testing.T, refX string) image.Image {
			t.Helper()
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="24"
				style="--reference: calc(25% + 1em)">
				<defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="20" markerHeight="10"
					viewBox="0 0 20 10" font-size="12px" refX="` + refX + `" refY="5" orient="0">
					<rect x="0" y="0" width="5" height="10" fill="red"/>
				</marker></defs>
				<path d="M8 12 L32 12" fill="none" stroke="none" marker-end="url(#m)"/>
			</svg>`)
			img, err := Render(source, Options{Width: 48, Height: 24})
			if err != nil {
				t.Fatalf("Render(refX=%q): %v", refX, err)
			}
			return img
		}
		withVariable := renderWithRoot(t, "var(--reference)")
		resolved := renderWithRoot(t, "17")
		assertMarkerImagesEqual(t, withVariable, resolved,
			"inherited custom property calc(25% + 1em) equals refX=17 at 12px font size")
	})
}


// DEV-1018: refX/refY custom-property substitution participates in the
// stylesheet cascade, including !important and var() fallback token streams.
func TestRenderMarkerReferenceCustomPropertyCascadeAndFallback(t *testing.T) {
	render := func(t *testing.T, styleElement, markerClass, inlineStyle, refX string) image.Image {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="24">
			<style>` + styleElement + `</style>
			<defs><marker id="m" class="` + markerClass + `" markerUnits="userSpaceOnUse"
				markerWidth="20" markerHeight="10" viewBox="0 0 20 10" style="` + inlineStyle + `"
				refX="` + refX + `" refY="5" orient="0">
				<rect width="5" height="10" fill="red"/>
			</marker></defs>
			<path d="M8 12 L32 12" fill="none" stroke="none" marker-end="url(#m)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 48, Height: 24})
		if err != nil {
			t.Fatalf("Render(style=%q, inline=%q, refX=%q): %v", styleElement, inlineStyle, refX, err)
		}
		return img
	}

	t.Run("stylesheet custom property", func(t *testing.T) {
		withVariable := render(t, `.marker { --reference: 12px; refX: var(--reference); }`, "marker", "", "0")
		resolved := render(t, "", "", "", "12")
		assertMarkerImagesEqual(t, withVariable, resolved,
			"stylesheet refX var() resolves the winning stylesheet custom property")
	})

	t.Run("important stylesheet custom property beats inline value", func(t *testing.T) {
		withVariable := render(t,
			`.marker { --reference: 12px !important; refX: var(--reference); }`,
			"marker", `--reference: 7px`, "0")
		resolved := render(t, "", "", "", "12")
		assertMarkerImagesEqual(t, withVariable, resolved,
			"important stylesheet custom property wins over normal inline custom property")
	})

	t.Run("var fallback", func(t *testing.T) {
		withFallback := render(t, "", "", "", "var(--missing, 12px)")
		resolved := render(t, "", "", "", "12")
		assertMarkerImagesEqual(t, withFallback, resolved,
			"missing custom property uses the var() fallback")
	})
}


// DEV-1019: marker placement on a referenced path must use the composed
// <use> instance transform, matching an equivalent directly transformed path.
func TestMarkerPlacementThroughNestedUseMatchesTransformedPath(t *testing.T) {
	render := func(t *testing.T, useInstance bool) image.Image {
		t.Helper()
		var subject string
		if useInstance {
			subject = `<defs><path id="marked" d="M2 8 L8 8" fill="none" stroke="none" marker-end="url(#tip)"/></defs>
				<g transform="translate(12 3)"><use href="#marked" transform="scale(1.5)"/></g>`
		} else {
			subject = `<path d="M2 8 L8 8" transform="translate(12 3) scale(1.5)"
				fill="none" stroke="none" marker-end="url(#tip)"/>`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="24" viewBox="0 0 48 24">
			<defs><marker id="tip" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="6"
				viewBox="0 0 8 6" refX="calc(25% + 1px)" refY="center" orient="auto">
				<path d="M0 0 L5 3 L0 6 Z" fill="red"/>
			</marker></defs>` + subject + `</svg>`)
		img, err := Render(source, Options{Width: 48, Height: 24})
		if err != nil {
			t.Fatalf("Render(useInstance=%v): %v", useInstance, err)
		}
		return img
	}

	fromUse := render(t, true)
	direct := render(t, false)
	assertMarkerImagesEqual(t, fromUse, direct,
		"nested use marker placement matches the equivalent transformed path")
}

// DEV-1020: refX/refY position keywords and zero-percentage CSS math are
// resolved against the Marker viewBox coordinate origin without shifting
// expressions that contain no effective percentage contribution.
func TestComputedMarkerReferenceCoordinateKeywordsAndZeroPercentageOrigin(t *testing.T) {
	tests := []struct {
		name, key, value string
		extent, origin, want float64
	}{
		{name: "refX left", key: "refX", value: "left", extent: 8, origin: 10, want: 10},
		{name: "refX center", key: "refX", value: "center", extent: 8, origin: 10, want: 14},
		{name: "refX right", key: "refX", value: "right", extent: 8, origin: 10, want: 18},
		{name: "refY top", key: "refY", value: "top", extent: 4, origin: 20, want: 20},
		{name: "refY center", key: "refY", value: "center", extent: 4, origin: 20, want: 22},
		{name: "refY bottom", key: "refY", value: "bottom", extent: 4, origin: 20, want: 24},
		{name: "zero percentage plus length remains absolute", key: "refX", value: "calc(0% + 2px)", extent: 8, origin: 10, want: 2},
		{name: "nonzero percentage adds viewBox origin", key: "refX", value: "calc(25% + 2px)", extent: 8, origin: 10, want: 14},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			marker := &svgNode{name: "marker", attrs: map[string]string{tt.key: tt.value}}
			got := computedMarkerReferenceCoordinate(marker, tt.key, tt.extent, tt.origin, -1, 16, 16)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("computed %s=%q with extent=%v origin=%v: got %v, want %v",
					tt.key, tt.value, tt.extent, tt.origin, got, tt.want)
			}
		})
	}
}

// DEV-1021: closed-subpath seam tangent resolution must not erase the
// marker-start identity used by orient="auto-start-reverse".
func TestMarkerOrientationAutoStartReverseAtClosedSubpathSeam(t *testing.T) {
	points := []pathPoint{{0, 0}, {10, 0}, {10, 10}, {0, 0}}
	incoming := []pathPoint{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	outgoing := []pathPoint{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

	auto := markerOrientationForPlacement("auto", points, incoming, outgoing, 0, true, 0, 1)
	reversed := markerOrientationForPlacement("auto-start-reverse", points, incoming, outgoing, 0, true, 0, 1)
	if delta := math.Mod(reversed-auto+360, 360); math.Abs(delta-180) > 1e-9 {
		t.Fatalf("closed-seam auto-start-reverse angle = %v, auto angle = %v, want 180-degree difference (got %v)", reversed, auto, delta)
	}

	// Open-subpath starts already preserve their marker-start identity in the
	// tangent resolver; the wrapper must not apply the reversal a second time.
	open := markerOrientationForPlacement("auto-start-reverse", points, incoming, outgoing, 0, false, 0, 0)
	if math.Abs(math.Mod(open+360, 360)-180) > 1e-9 {
		t.Fatalf("open marker-start angle = %v, want 180 degrees", open)
	}
}

// DEV-1023: auto-start-reverse is scoped to marker-start. The closed-seam
// tangent fallback must not rotate marker-mid or marker-end.
func TestMarkerOrientationAutoStartReverseOnlyReversesClosedSeamStart(t *testing.T) {
	points := []pathPoint{{0, 0}, {10, 0}, {10, 10}, {0, 0}}
	incoming := []pathPoint{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	outgoing := []pathPoint{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

	cases := []struct {
		name string
		markerPosition int
		orientationPosition int
		wantReversed bool
	}{
		{name: "start seam", markerPosition: 0, orientationPosition: 1, wantReversed: true},
		{name: "mid seam", markerPosition: 1, orientationPosition: 1},
		{name: "end seam", markerPosition: 2, orientationPosition: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			auto := markerOrientationForPlacement("auto", points, incoming, outgoing, 0, true, tc.markerPosition, tc.orientationPosition)
			reverse := markerOrientationForPlacement("auto-start-reverse", points, incoming, outgoing, 0, true, tc.markerPosition, tc.orientationPosition)
			delta := math.Mod(reverse-auto+360, 360)
			want := 0.0
			if tc.wantReversed {
				want = 180
			}
			if math.Abs(delta-want) > 1e-9 {
				t.Fatalf("auto-start-reverse delta at %s = %v, want %v degrees", tc.name, delta, want)
			}
		})
	}
}

// DEV-1024: markerUnits defaults to strokeWidth both when omitted and when
// an invalid enumerated value is supplied.
func TestRenderMarkerUnitsMissingAndInvalidValuesDefaultToStrokeWidth(t *testing.T) {
	render := func(t *testing.T, markerUnitsAttribute string) image.Image {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="24">
			<defs><marker id="m" markerWidth="8" markerHeight="8" refX="0" refY="0" orient="0">` + markerUnitsAttribute + `
				<path d="M0 -2 L6 0 L0 2 Z" fill="red"/>
			</marker></defs>
			<path d="M4 12 L20 12" fill="none" stroke="black" stroke-width="3" marker-end="url(#m)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 48, Height: 24})
		if err != nil {
			t.Fatalf("Render(markerUnits attribute %q): %v", markerUnitsAttribute, err)
		}
		return img
	}

	strokeWidth := render(t, `markerUnits="strokeWidth"`)
	assertMarkerImagesEqual(t, render(t, ""), strokeWidth,
		"omitted markerUnits defaults to strokeWidth")
	for _, invalid := range []string{"invalid", "userspaceonuse", "userSpaceOnUse extra"} {
		t.Run(invalid, func(t *testing.T) {
			got := render(t, `markerUnits="`+invalid+`"`)
			assertMarkerImagesEqual(t, got, strokeWidth,
				"invalid markerUnits defaults to strokeWidth")
		})
	}
}
