package svg2image

import (
	"bytes"
	"image/color"
	"math"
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
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="red" marker-end="url(#tip)"/>
	</svg>`)
	opts:=DefaultOptions()
	opts.Width,opts.Height=8,4
	img,err:=Render(src,opts)
	if err!=nil {t.Fatalf("Render() error = %v",err)}
	got:=color.NRGBAModel.Convert(img.At(5,2)).(color.NRGBA)
	if got.R<200 || got.G>30 || got.B>30 || got.A<240 {t.Fatalf("marker context-stroke pixel = %#v, want opaque red",got)}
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
    got:=color.NRGBAModel.Convert(img.At(22,10)).(color.NRGBA)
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
	node:=&svgNode{name:"path",attrs:map[string]string{"fill":"context-stroke","stroke":"context-fill"}}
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
