package svg2image

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"testing"
)

// Consolidated from gradient_test.go
func TestRenderLinearGradientOnRect(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="20" viewBox="0 0 100 20">
	<defs><linearGradient id="paint"><stop offset="0%" stop-color="#ff0000"/><stop offset="100%" stop-color="#0000ff"/></linearGradient></defs>
	<rect width="100" height="20" fill="url(#paint)"/></svg>`)
	opts:=DefaultOptions();opts.Width=100;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	left:=color.NRGBAModel.Convert(img.At(5,10)).(color.NRGBA)
	right:=color.NRGBAModel.Convert(img.At(94,10)).(color.NRGBA)
	if left.R<=left.B {t.Fatalf("left side should be red-dominant: %#v",left)}
	if right.B<=right.R {t.Fatalf("right side should be blue-dominant: %#v",right)}
}

func TestRenderLinearGradientOnPath(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
	<defs><linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="40" y2="0"><stop stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient></defs>
	<path d="M0 0H40V20H0Z" fill="url(#g)"/></svg>`)
	opts:=DefaultOptions();opts.Width=40;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	a:=color.NRGBAModel.Convert(img.At(2,10)).(color.NRGBA)
	b:=color.NRGBAModel.Convert(img.At(37,10)).(color.NRGBA)
	if a.R<=a.B||b.B<=b.R {t.Fatalf("unexpected path gradient endpoints: left=%#v right=%#v",a,b)}
}

func TestLinearGradientSpreadRepeat(t *testing.T) {
	g:=&svgGradient{x1:0,y1:0,x2:1,y2:0,units:"objectBoundingBox",spread:"repeat",transform:identity(),stops:[]gradientStop{{offset:0,col:color.NRGBA{R:255,A:255}},{offset:1,col:color.NRGBA{B:255,A:255}}}}
	bounds:=imageRectForGradientTest()
	a:=color.NRGBAModel.Convert(g.sample(5,5,bounds,identity())).(color.NRGBA)
	b:=color.NRGBAModel.Convert(g.sample(105,5,bounds,identity())).(color.NRGBA)
	if a!=b {t.Fatalf("repeat spread should repeat: %#v != %#v",a,b)}
}

func imageRectForGradientTest() image.Rectangle { return image.Rect(0,0,100,10) }

func TestRenderRadialGradient(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100">
	<defs><radialGradient id="spot" cx="50%" cy="50%" r="50%"><stop offset="0%" stop-color="white"/><stop offset="100%" stop-color="black"/></radialGradient></defs>
	<rect width="100" height="100" fill="url(#spot)"/></svg>`)
	opts:=DefaultOptions();opts.Width=100;opts.Height=100
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	center:=color.NRGBAModel.Convert(img.At(50,50)).(color.NRGBA)
	edge:=color.NRGBAModel.Convert(img.At(98,50)).(color.NRGBA)
	if center.R<=edge.R {t.Fatalf("radial center should be brighter than edge: center=%#v edge=%#v",center,edge)}
}

func TestGradientHrefInheritsStopsAndAttributes(t *testing.T) {
	root,err:=parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
	<defs>
		<linearGradient id="base" x1="0" y1="0" x2="1" y2="0">
			<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
		</linearGradient>
		<linearGradient id="derived" href="#base" x2="0"/>
	</defs></svg>`))
	if err!=nil {t.Fatal(err)}
	gradients:=parseGradients(root)
	g:=gradients["derived"]
	if g==nil {t.Fatal("derived gradient was not resolved")}
	if len(g.stops)!=2 {t.Fatalf("inherited stop count = %d, want 2",len(g.stops))}
	if g.x2!=0 {t.Fatalf("derived x2 = %v, want explicit override 0",g.x2)}
	if got := g.stops[0].col; got.R <= got.B {
		t.Fatalf("inherited first stop should be red: %#v",got)
	}
}

func TestGradientHrefChildStopsReplaceParentStops(t *testing.T) {
	root,err:=parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
	<defs>
		<linearGradient id="base"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient>
		<linearGradient id="child" href="#base"><stop offset="0" stop-color="green"/><stop offset="1" stop-color="green"/></linearGradient>
	</defs></svg>`))
	if err!=nil {t.Fatal(err)}
	g:=parseGradients(root)["child"]
	if g==nil||len(g.stops)!=2 {t.Fatalf("child gradient stops = %#v",g)}
	if got:=g.stops[0].col;got.G<=got.R {t.Fatalf("child stop should replace inherited stops: %#v",got)}
}

func TestGradientHrefCycleDoesNotResolve(t *testing.T) {
	root,err:=parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
	<defs><linearGradient id="a" href="#b"/><linearGradient id="b" href="#a"/></defs></svg>`))
	if err!=nil {t.Fatal(err)}
	gradients:=parseGradients(root)
	if gradients["a"]!=nil||gradients["b"]!=nil {t.Fatalf("cyclic gradients should not resolve: %#v",gradients)}
}

func TestRenderLinearGradientStrokeOnRect(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="30" viewBox="0 0 100 30">
	<defs><linearGradient id="strokePaint" gradientUnits="userSpaceOnUse" x1="2" y1="0" x2="98" y2="0"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient></defs>
	<rect x="2" y="2" width="96" height="26" fill="none" stroke="url(#strokePaint)" stroke-width="4"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=100;opts.Height=30
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	left:=color.NRGBAModel.Convert(img.At(3,3)).(color.NRGBA)
	right:=color.NRGBAModel.Convert(img.At(96,3)).(color.NRGBA)
	if left.A==0||right.A==0 {t.Fatalf("gradient stroke missing at edges: left=%#v right=%#v",left,right)}
	if left.R<=left.B||right.B<=right.R {t.Fatalf("stroke should sample gradient across geometry: left=%#v right=%#v",left,right)}
}

func TestRenderLinearGradientStrokeOnPath(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="30" viewBox="0 0 80 30">
	<defs><linearGradient id="g" gradientUnits="userSpaceOnUse" x1="2" y1="0" x2="78" y2="0"><stop stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient></defs>
	<path d="M2 15H78" fill="none" stroke="url(#g)" stroke-width="8"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=80;opts.Height=30
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	left:=color.NRGBAModel.Convert(img.At(4,15)).(color.NRGBA)
	right:=color.NRGBAModel.Convert(img.At(76,15)).(color.NRGBA)
	if left.A==0||right.A==0||left.R<=left.B||right.B<=right.R {t.Fatalf("unexpected gradient path stroke: left=%#v right=%#v",left,right)}
}

func TestGradientStrokeUsesCSSStyleAndOpacity(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="60" height="24" viewBox="0 0 60 24">
	<defs><linearGradient id="line" gradientUnits="userSpaceOnUse" x1="4" y1="0" x2="56" y2="0"><stop stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient></defs>
	<g style="stroke:url(#line);stroke-width:8;stroke-opacity:0.5">
	  <path d="M4 12H56" fill="none"/>
	</g></svg>`)
	opts:=DefaultOptions();opts.Width=60;opts.Height=24
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	left:=color.NRGBAModel.Convert(img.At(5,12)).(color.NRGBA)
	right:=color.NRGBAModel.Convert(img.At(54,12)).(color.NRGBA)
	if left.A<100||left.A>155||right.A<100||right.A>155 {t.Fatalf("stroke opacity was not applied: left=%#v right=%#v",left,right)}
	if left.R<=left.B||right.B<=right.R {t.Fatalf("inherited gradient paint not sampled: left=%#v right=%#v",left,right)}
}


func TestGradientStopInlineImportantOverridesPresentationAttributes(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
	<defs><linearGradient id="g">
		<stop offset="0" stop-color="red" stop-opacity="1" style="stop-color: blue !important; stop-opacity: 0.25 !important"/>
	</linearGradient></defs></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 1 {
		t.Fatalf("gradient stops = %#v", g)
	}
	got := g.stops[0].col
	if got.R != 0 || got.G != 0 || got.B != 255 {
		t.Fatalf("important stop-color = %#v, want blue", got)
	}
	if got.A != 64 {
		t.Fatalf("important stop-opacity alpha = %d, want 64", got.A)
	}
}

func TestGradientStopStyleHonorsImportantCascade(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
	<defs><linearGradient id="g">
		<stop offset="0" stop-color="red" stop-opacity="1"
			style="stop-color: blue !important; stop-color: red; stop-opacity: 0.25 !important; stop-opacity: 1"/>
	</linearGradient></defs></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 1 {
		t.Fatalf("gradient stops = %#v", g)
	}
	got := g.stops[0].col
	if got.R != 0 || got.G != 0 || got.B != 255 || got.A != 64 {
		t.Fatalf("important declarations lost to later normal declarations: %#v", got)
	}
}

func TestParseGradientOffsetUsesSVGNumberGrammar(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want float64
	}{
		{name: "unitless", raw: "0.25", want: 0.25},
		{name: "percentage", raw: "25%", want: 0.25},
		{name: "scientific", raw: "5e-1", want: 0.5},
		{name: "clamp below zero", raw: "-1", want: 0},
		{name: "clamp above one", raw: "150%", want: 1},
		{name: "length unit rejected", raw: "0.5px", want: 0},
		{name: "physical unit rejected", raw: "2cm", want: 0},
		{name: "hex float rejected", raw: "0x1p-1", want: 0},
		{name: "non-finite rejected", raw: "NaN", want: 0},
		{name: "trailing junk rejected", raw: "25%junk", want: 0},
		{name: "empty defaults to zero", raw: "", want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseGradientOffset(tt.raw); got != tt.want {
				t.Fatalf("parseGradientOffset(%q) = %g, want %g", tt.raw, got, tt.want)
			}
		})
	}
}

func TestGradientXLinkHrefFallbackWithAlternatePrefix(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink">
		<defs>
			<linearGradient id="base"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient>
			<linearGradient id="derived" legacy:href="#base"/>
		</defs></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	g := parseGradients(root)["derived"]
	if g == nil || len(g.stops) != 2 {
		t.Fatalf("alternate-prefix XLink inheritance failed: %#v", g)
	}
}

func TestGradientForeignHrefCannotOverrideSVGHref(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign">
		<defs>
			<linearGradient id="svg-base"><stop offset="0" stop-color="blue"/></linearGradient>
			<linearGradient id="foreign-base"><stop offset="0" stop-color="red"/></linearGradient>
			<linearGradient id="derived" href="#svg-base" foreign:href="#foreign-base"/>
		</defs></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	g := parseGradients(root)["derived"]
	if g == nil || len(g.stops) != 1 {
		t.Fatalf("SVG href inheritance failed: %#v", g)
	}
	if got := g.stops[0].col; got.B != 255 || got.R != 0 {
		t.Fatalf("gradient inherited foreign href target: %#v, want blue SVG target", got)
	}
}

func TestGradientForeignHrefAloneDoesNotResolveInheritance(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign">
		<defs>
			<linearGradient id="base"><stop offset="0" stop-color="red"/></linearGradient>
			<linearGradient id="derived" foreign:href="#base"/>
		</defs></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	g := parseGradients(root)["derived"]
	if g == nil {
		t.Fatal("derived gradient should resolve as a standalone gradient")
	}
	if len(g.stops) != 0 {
		t.Fatalf("foreign href unexpectedly supplied inherited stops: %#v", g.stops)
	}
}


func TestGradientEmptyHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">
		<defs>
			<linearGradient id="base"><stop offset="0" stop-color="red"/></linearGradient>
			<linearGradient id="derived" href="" xlink:href="#base"/>
		</defs></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	g := parseGradients(root)["derived"]
	if g == nil { t.Fatal("derived gradient should remain a standalone gradient") }
	if len(g.stops) != 0 {
		t.Fatalf("empty SVG2 href unexpectedly inherited XLink stops: %#v", g.stops)
	}
}

// Consolidated from gradient_current_color_render_test.go
func renderGradientCurrentColorStop(t *testing.T, stopMarkup string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<g color="#8040c0">
			<defs><linearGradient id="paint">` + stopMarkup + `</linearGradient></defs>
			<rect width="12" height="6" fill="url(#paint)"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 12, Height: 6})
	if err != nil {
		t.Fatalf("Render gradient stop %q: %v", stopMarkup, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGGradientStopColorCurrentColorUsesInheritedColor(t *testing.T) {
	got := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="currentColor"/>`)
	want := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="#8040c0"/>`)
	if !bytes.Equal(got, want) {
		t.Fatal("gradient stop-color currentColor differs from inherited color")
	}
}

func TestSVGGradientStopColorCurrentColorUsesStopLocalColorOverride(t *testing.T) {
	got := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="currentColor" style="color:#e04020"/>`)
	want := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="#e04020"/>`)
	if !bytes.Equal(got, want) {
		t.Fatal("gradient stop-color currentColor differs from stop-local computed color")
	}
}

// Consolidated from gradient_current_color_cascade_render_test.go
func TestSVGGradientStopColorCurrentColorRespectsImportantCascade(t *testing.T) {
	got := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="blue" style="stop-color:currentColor !important; stop-color:blue"/>`)
	want := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="#8040c0"/>`)
	if !bytes.Equal(got, want) {
		t.Fatal("gradient stop-color currentColor !important did not win the declaration cascade")
	}
}

func TestSVGGradientStopColorInitialAndUnsetUseBlackInitialValue(t *testing.T) {
	for _, keyword := range []string{"initial", "unset"} {
		t.Run(keyword, func(t *testing.T) {
			got := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="`+keyword+`"/>`)
			want := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="black"/>`)
			if !bytes.Equal(got, want) {
				t.Fatalf("stop-color:%s differs from its black initial value", keyword)
			}
		})
	}
}

func TestSVGGradientCurrentColorKeepsStopOpacityCascade(t *testing.T) {
	got := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="currentColor" stop-opacity="1" style="stop-opacity:0.25"/>`)
	want := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="#8040c0" stop-opacity="0.25"/>`)
	if !bytes.Equal(got, want) {
		t.Fatal("currentColor stop parsing changed stop-opacity style handling")
	}
}

// Consolidated from gradient_href_target_type_test.go
func TestGradientHrefToNonGradientTargetDoesNotInheritTargetContent(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<g id="not-gradient"><stop offset="0" stop-color="blue"/></g>
			<linearGradient id="derived" href="#not-gradient">
				<stop offset="0" stop-color="lime"/>
			</linearGradient>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	gradient := parseGradients(root)["derived"]
	if gradient == nil || len(gradient.stops) != 1 {
		t.Fatalf("local Gradient definition should remain usable without inheriting from a non-Gradient target: %#v", gradient)
	}
	got := gradient.stops[0].col
	if got.G < 200 || got.B > 10 {
		t.Fatalf("Gradient inherited non-Gradient content: %#v, want its own lime stop", got)
	}
}

func TestGradientMissingHrefTargetKeepsOwnStops(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="derived" href="#missing">
				<stop offset="0" stop-color="orange"/>
			</linearGradient>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	gradient := parseGradients(root)["derived"]
	if gradient == nil || len(gradient.stops) != 1 {
		t.Fatalf("missing optional href target should not discard the Gradient's own stops: %#v", gradient)
	}
	if gradient.stops[0].col.R < 200 || gradient.stops[0].col.G < 80 {
		t.Fatalf("own stop was not retained after missing href: %#v", gradient.stops[0].col)
	}
}

// Consolidated from gradient_href_precedence_test.go
func TestGradientHrefTakesPrecedenceOverXLinkHref(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">
		<defs>
			<linearGradient id="svg2"><stop offset="0" stop-color="red"/></linearGradient>
			<linearGradient id="legacy"><stop offset="0" stop-color="blue"/></linearGradient>
			<linearGradient id="derived" href="#svg2" xlink:href="#legacy"/>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	gradient := parseGradients(root)["derived"]
	if gradient == nil || len(gradient.stops) != 1 {
		t.Fatalf("derived gradient did not resolve SVG2 href: %#v", gradient)
	}
	if gradient.stops[0].col.R < 200 || gradient.stops[0].col.B > 10 {
		t.Fatalf("SVG2 href did not take precedence over XLink href: %#v", gradient.stops[0].col)
	}
}

func TestEmptyGradientHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">
		<defs>
			<linearGradient id="legacy"><stop offset="0" stop-color="blue"/></linearGradient>
			<linearGradient id="derived" href="" xlink:href="#legacy"/>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	gradient := parseGradients(root)["derived"]
	if gradient == nil {
		t.Fatal("self-contained empty Gradient definition should remain a valid definition")
	}
	if len(gradient.stops) != 0 {
		t.Fatalf("empty SVG2 href incorrectly inherited XLink stops: %#v", gradient.stops)
	}
}

// Consolidated from gradient_projection_numeric_test.go
func TestLinearGradientParameterExtremeScales(t *testing.T) {
	tests := []struct {
		name                 string
		x, x1, x2            float64
	}{
		{name: "ordinary", x: 5, x1: 0, x2: 10},
		{name: "very large", x: 5e199, x1: 0, x2: 1e200},
		{name: "very small", x: 5e-201, x1: 0, x2: 1e-200},
		{name: "overflowing endpoint difference", x: 0, x1: -1e308, x2: 1e308},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := linearGradientParameter(tt.x, 0, tt.x1, 0, tt.x2, 0); math.Abs(got-0.5) > 1e-14 {
				t.Fatalf("linearGradientParameter() = %g, want 0.5", got)
			}
		})
	}
}

func TestLinearGradientSampleAvoidsSquaredLengthOverflowAndUnderflow(t *testing.T) {
	stops := []gradientStop{
		{offset: 0, col: color.NRGBA{R: 255, A: 255}},
		{offset: 1, col: color.NRGBA{B: 255, A: 255}},
	}
	for _, scale := range []float64{1e-200, 1, 1e200} {
		g := &svgGradient{
			kind: "linearGradient", units: "userSpaceOnUse", spread: "pad", transform: identity(),
			x1: 0, y1: 0, x2: scale, y2: 0, stops: stops,
		}
		got := color.NRGBAModel.Convert(g.sample(scale/2, 0, image.Rect(0, 0, 1, 1), identity())).(color.NRGBA)
		if got.A != 255 || got.R < 127 || got.R > 128 || got.B < 127 || got.B > 128 {
			t.Fatalf("sample at %g midpoint = %#v, want opaque purple midpoint", scale, got)
		}
	}
}


func TestZeroLengthLinearGradientUsesLastStopColor(t *testing.T) {
	stops := []gradientStop{
		{offset: 0, col: color.NRGBA{R: 255, A: 255}},
		{offset: 1, col: color.NRGBA{B: 255, A: 255}},
	}
	g := &svgGradient{
		kind: "linearGradient", units: "userSpaceOnUse", spread: "pad",
		x1: 7, y1: -3, x2: 7, y2: -3, stops: stops,
	}
	for _, point := range [][2]float64{{0, 0}, {7, -3}, {1e200, -1e200}} {
		for _, transform := range []matrix{identity(), {}} {
			got := color.NRGBAModel.Convert(g.sample(point[0], point[1], image.Rect(0, 0, 1, 1), transform)).(color.NRGBA)
			if got != stops[len(stops)-1].col {
				t.Fatalf("zero-length gradient at %v with transform %#v = %#v, want final stop %#v", point, transform, got, stops[len(stops)-1].col)
			}
		}
	}
}

// Consolidated from gradient_numeric_safety_test.go
func TestRadialGradientRayHitAtExtremeScales(t *testing.T) {
	for _, scale := range []float64{1e-200, 1, 1e200} {
		hit, ok := radialGradientRayHit(scale, 0, 0, 0, scale)
		if !ok {
			t.Fatalf("radialGradientRayHit(%g scale) rejected a valid intersection", scale)
		}
		if math.Abs(hit-1) > 1e-14 {
			t.Fatalf("radialGradientRayHit(%g scale) = %g, want 1", scale, hit)
		}
	}
}

func TestRadialGradientRayHitUsesStableQuadraticRoots(t *testing.T) {
	// The positive root is approximately 1; the direct subtraction
	// loses precision when b is large and positive.
	hit, ok := radialGradientRayHit(-1, 0, -1e8, 0, 1e8+1)
	if !ok {
		t.Fatal("radialGradientRayHit rejected a valid tangent-scale intersection")
	}
	if !finiteMatrixValue(hit) || math.Abs(hit-1) > 1e-6 {
		t.Fatalf("radialGradientRayHit returned invalid hit %g", hit)
	}
}

func TestRadialGradientRayHitRejectsNoIntersectionAndInvalidInputs(t *testing.T) {
	if hit, ok := radialGradientRayHit(1, 0, 0, 2, 1); ok {
		t.Fatalf("radialGradientRayHit returned %g for a ray with no intersection", hit)
	}
	if hit, ok := radialGradientRayHit(math.NaN(), 0, 0, 0, 1); ok {
		t.Fatalf("radialGradientRayHit returned %g for NaN input", hit)
	}
}


func TestZeroRadiusRadialGradientUsesLastStopColor(t *testing.T) {
	last := color.NRGBA{G: 200, A: 128}
	g := &svgGradient{
		kind: "radialGradient", units: "userSpaceOnUse", spread: "pad",
		cx: 4, cy: 5, fx: 4, fy: 5, r: 0,
		stops: []gradientStop{
			{offset: 0, col: color.NRGBA{R: 255, A: 255}},
			{offset: 1, col: last},
		},
	}
	// A zero-radius gradient is a solid final-stop paint and does not need
	// an invertible gradient transform.
	got := color.NRGBAModel.Convert(g.sample(10, -20, image.Rect(0, 0, 1, 1), matrix{})).(color.NRGBA)
	if got != last {
		t.Fatalf("zero-radius radial gradient = %#v, want final stop %#v", got, last)
	}
}

func TestNegativeRadiusRadialGradientRemainsInvalid(t *testing.T) {
	g := &svgGradient{
		kind: "radialGradient", units: "userSpaceOnUse", r: -1,
		stops: []gradientStop{{offset: 1, col: color.NRGBA{A: 255}}},
	}
	if got := g.sample(0, 0, image.Rect(0, 0, 1, 1), identity()); got != nil {
		t.Fatalf("negative-radius radial gradient = %#v, want nil", got)
	}
}

// Consolidated from gradient_reference_depth_test.go
func buildGradientHrefChain(count int) *svgNode {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	defs := &svgNode{name: "defs", attrs: map[string]string{}}
	root.children = []*svgNode{defs}
	for i := 0; i < count; i++ {
		attrs := map[string]string{"id": fmt.Sprintf("gradient-%d", i)}
		if i+1 < count {
			attrs["href"] = fmt.Sprintf("#gradient-%d", i+1)
		}
		node := &svgNode{name: "linearGradient", attrs: attrs}
		if i+1 == count {
			node.children = []*svgNode{
				{name: "stop", attrs: map[string]string{"offset": "0", "stop-color": "red"}},
				{name: "stop", attrs: map[string]string{"offset": "1", "stop-color": "blue"}},
			}
		}
		defs.children = append(defs.children, node)
	}
	return root
}

func TestGradientHrefReferenceDepthAcceptsExactLimit(t *testing.T) {
	gradients := parseGradients(buildGradientHrefChain(maxSVGReferenceDepth))
	resolved := gradients["gradient-0"]
	if resolved == nil {
		t.Fatalf("gradient href chain at maximum supported depth %d was rejected", maxSVGReferenceDepth)
	}
	if len(resolved.stops) != 2 {
		t.Fatalf("terminal stops were not inherited through maximum-depth chain: %#v", resolved.stops)
	}
	if resolved.inheritanceDepth != maxSVGReferenceDepth-1 {
		t.Fatalf("resolved inheritance depth = %d, want %d", resolved.inheritanceDepth, maxSVGReferenceDepth-1)
	}
}

func TestGradientHrefReferenceDepthRejectsOneOverLimit(t *testing.T) {
	gradients := parseGradients(buildGradientHrefChain(maxSVGReferenceDepth + 1))
	if gradients["gradient-0"] != nil {
		t.Fatalf("gradient href chain beyond maximum supported depth %d was accepted", maxSVGReferenceDepth)
	}
}

func TestGradientHrefCycleDoesNotPoisonIndependentDefinitions(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="a" href="#b"/>
			<linearGradient id="b" href="#a"/>
			<linearGradient id="independent"><stop offset="0" stop-color="lime"/></linearGradient>
		</defs>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	gradients := parseGradients(root)
	if gradients["a"] != nil || gradients["b"] != nil {
		t.Fatalf("cyclic gradients should not resolve: %#v / %#v", gradients["a"], gradients["b"])
	}
	independent := gradients["independent"]
	if independent == nil || len(independent.stops) != 1 || independent.stops[0].col.G < 200 {
		t.Fatalf("independent gradient was affected by unrelated cycle: %#v", independent)
	}
}


func TestRadialGradientFocalRadiusChangesSampling(t *testing.T) {
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	g := &svgGradient{
		kind: "radialGradient", units: "objectBoundingBox", spread: "pad",
		cx: .5, cy: .5, fx: .5, fy: .5, r: .5, fr: .2,
		transform: identity(),
		stops: []gradientStop{{offset: 0, col: red}, {offset: 1, col: blue}},
	}
	bounds := image.Rect(0, 0, 100, 100)
	inside := color.NRGBAModel.Convert(g.sample(60, 50, bounds, identity())).(color.NRGBA)
	middle := color.NRGBAModel.Convert(g.sample(85, 50, bounds, identity())).(color.NRGBA)
	outside := color.NRGBAModel.Convert(g.sample(99, 50, bounds, identity())).(color.NRGBA)
	if inside != red {
		t.Fatalf("sample inside focal circle = %#v, want first stop %#v", inside, red)
	}
	if middle.R == red.R || middle.B == red.B || middle.A != 255 {
		t.Fatalf("sample between focal and outer circles = %#v, want an opaque interpolation", middle)
	}
	if outside.B <= outside.R {
		t.Fatalf("sample near outer circle = %#v, want blue-dominant output", outside)
	}
}

func TestRadialGradientFocalCircleParameterConcentricAndOffset(t *testing.T) {
	tests := []struct {
		name string
		x, y float64
		cx, cy, fx, fy float64
		r, fr float64
		want float64
	}{
		{name: "inside focal circle", x: .1, y: 0, cx: 0, cy: 0, fx: 0, fy: 0, r: .5, fr: .2, want: 0},
		{name: "between concentric circles", x: .35, y: 0, cx: 0, cy: 0, fx: 0, fy: 0, r: .5, fr: .2, want: .5},
		{name: "outside outer circle", x: .6, y: 0, cx: 0, cy: 0, fx: 0, fy: 0, r: .5, fr: .2, want: 4.0 / 3.0},
		{name: "offset focal center", x: .4, y: 0, cx: 0, cy: 0, fx: .1, fy: 0, r: .5, fr: .1, want: 2.0 / 3.0},
		{name: "focal point outside end circle at outer boundary", x: 1, y: 0, cx: 0, cy: 0, fx: 2, fy: 0, r: 1, fr: 0, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := radialGradientFocalCircleParameter(tt.x, tt.y, tt.cx, tt.cy, tt.fx, tt.fy, tt.r, tt.fr)
			if !ok || math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("focal-circle parameter = %g (ok=%v), want %g", got, ok, tt.want)
			}
		})
	}
}

func TestRadialGradientFocalRadiusHrefInheritanceAndOverride(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">
		<defs>
			<radialGradient id="base" fr=".2"><stop stop-color="red"/><stop offset="1" stop-color="blue"/></radialGradient>
			<radialGradient id="inherited" href="#base"/>
			<radialGradient id="overridden" xlink:href="#inherited" fr=".1"/>
			<radialGradient id="negative-template" fr="-.1"><stop stop-color="red"/></radialGradient>
			<radialGradient id="negative-inherited" href="#negative-template"/>
			<radialGradient id="negative-overridden" href="#negative-template" fr=".05"/>
		</defs>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	gradients := parseGradients(root)
	if got := gradients["inherited"]; got == nil || got.fr != .2 {
		t.Fatalf("inherited fr = %#v, want .2", got)
	}
	if got := gradients["overridden"]; got == nil || got.fr != .1 {
		t.Fatalf("overridden fr = %#v, want .1", got)
	}
	if got := gradients["negative-inherited"]; got == nil || got.fr >= 0 {
		t.Fatalf("negative template fr was not inherited: %#v", got)
	}
	if got := gradients["negative-overridden"]; got == nil || got.fr != .05 {
		t.Fatalf("valid derived fr did not override negative template value: %#v", got)
	}
}

func TestNegativeFocalRadiusRadialGradientRemainsInvalid(t *testing.T) {
	g := &svgGradient{
		kind: "radialGradient", units: "userSpaceOnUse", r: 1, fr: -.1,
		stops: []gradientStop{{offset: 0, col: color.NRGBA{R: 255, A: 255}}},
	}
	if got := g.sample(0, 0, image.Rect(0, 0, 1, 1), identity()); got != nil {
		t.Fatalf("negative focal radius radial gradient = %#v, want nil", got)
	}
}


func TestRadialGradientFocalCircleTransparentConeAndContainment(t *testing.T) {
	if _, ok := radialGradientFocalCircleParameter(0, 2, 0, 0, 2, 0, 1, .2); ok {
		t.Fatal("point outside the focal-circle cone unexpectedly resolved")
	}
	g := &svgGradient{
		kind: "radialGradient", units: "userSpaceOnUse", spread: "pad",
		cx: 0, cy: 0, fx: 0, fy: 0, r: .5, fr: .7,
		transform: identity(),
		stops: []gradientStop{
			{offset: 0, col: color.NRGBA{R: 255, A: 255}},
			{offset: 1, col: color.NRGBA{B: 255, A: 255}},
		},
	}
	if got := g.sample(.1, 0, image.Rect(0, 0, 1, 1), identity()); got != nil {
		t.Fatalf("fully containing focal circle produced paint %#v, want transparent/no paint", got)
	}
}

func TestRadialGradientMalformedFocalRadiusUsesInheritedValue(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<radialGradient id="base" fr=".25"><stop stop-color="red"/></radialGradient>
			<radialGradient id="derived" href="#base" fr="not-a-length"/>
		</defs>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	got := parseGradients(root)["derived"]
	if got == nil || got.fr != .25 {
		t.Fatalf("malformed derived fr = %#v, want inherited .25", got)
	}
}

func TestRadialGradientFocalCircleParameterRejectsNonFiniteValues(t *testing.T) {
	if parameter, ok := radialGradientFocalCircleParameter(math.NaN(), 0, 0, 0, 0, 0, 1, .2); ok {
		t.Fatalf("non-finite focal-circle parameter = %g, want rejection", parameter)
	}
	if parameter, ok := radialGradientFocalCircleParameter(0, 0, 0, 0, 0, 0, 1, math.Inf(1)); ok {
		t.Fatalf("infinite focal radius parameter = %g, want rejection", parameter)
	}
}


// SVG 2 retains the SVG 1.1 weighted-average result when spreadMethod=repeat
// and the zero-radius focal point lies exactly on the end-circle perimeter.
func TestRadialGradientFocalPointOnEndCircleRepeatUsesWeightedStopAverage(t *testing.T) {
	stops := []gradientStop{
		{offset: 0, col: color.NRGBA{R: 255, A: 255}},
		{offset: .25, col: color.NRGBA{G: 255, A: 255}},
		{offset: 1, col: color.NRGBA{B: 255, A: 255}},
	}
	g := &svgGradient{
		kind: "radialGradient", units: "userSpaceOnUse", spread: "repeat",
		cx: 0, cy: 0, fx: 1, fy: 0, r: 1, fr: 0,
		transform: identity(), stops: stops,
	}
	if !radialGradientFocalPointOnEndCircle(g) {
		t.Fatal("focal point on the end-circle perimeter was not detected")
	}
	want := color.NRGBA{R: 32, G: 128, B: 96, A: 255}
	for _, point := range [][2]float64{{1.5, 0}, {2, 0}, {1.25, .25}} {
		got, ok := color.NRGBAModel.Convert(g.sample(point[0], point[1], image.Rect(0, 0, 1, 1), identity())).(color.NRGBA)
		if !ok || got != want {
			t.Fatalf("outward boundary sample at %v = %#v (ok=%v), want weighted average %#v", point, got, ok, want)
		}
	}
	inside := color.NRGBAModel.Convert(g.sample(.5, 0, image.Rect(0, 0, 1, 1), identity())).(color.NRGBA)
	if inside == want || inside.A != 255 {
		t.Fatalf("inward sample = %#v, want ordinary gradient interpolation", inside)
	}
}

func TestRadialGradientNegativeRadiusValuesPropagateThroughMultiLevelTemplates(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<radialGradient id="base-r" r="-.25"><stop stop-color="red"/></radialGradient>
			<radialGradient id="middle-r" href="#base-r"/>
			<radialGradient id="derived-r" href="#middle-r"/>
			<radialGradient id="fixed-r" href="#middle-r" r=".4"/>
			<radialGradient id="base-fr" fr="-.15"><stop stop-color="blue"/></radialGradient>
			<radialGradient id="middle-fr" href="#base-fr"/>
			<radialGradient id="derived-fr" href="#middle-fr"/>
			<radialGradient id="fixed-fr" href="#middle-fr" fr=".05"/>
		</defs>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	gradients := parseGradients(root)
	for _, id := range []string{"base-r", "middle-r", "derived-r", "base-fr", "middle-fr", "derived-fr"} {
		g := gradients[id]
		if g == nil {
			t.Fatalf("gradient %q did not resolve", id)
		}
		if id == "base-r" || id == "middle-r" || id == "derived-r" {
			if g.r >= 0 {
				t.Fatalf("negative r did not propagate through %q: %#v", id, g)
			}
		} else if g.fr >= 0 {
			t.Fatalf("negative fr did not propagate through %q: %#v", id, g)
		}
	}
	if got := gradients["fixed-r"]; got == nil || got.r != .4 {
		t.Fatalf("valid derived r override = %#v, want .4", got)
	}
	if got := gradients["fixed-fr"]; got == nil || got.fr != .05 {
		t.Fatalf("valid derived fr override = %#v, want .05", got)
	}
}

// L350: the SVG 2 repeat-boundary average is weighted by stop-offset span,
// and each RGBA channel is integrated over the piecewise-linear stop ramp.
func TestRadialGradientFocalPointRepeatBoundaryUsesNonUniformOffsetAndAlphaAverage(t *testing.T) {
	stops := []gradientStop{
		{offset: .1, col: color.NRGBA{R: 255, A: 255}},
		{offset: .3, col: color.NRGBA{G: 255, A: 64}},
		{offset: .9, col: color.NRGBA{B: 255, A: 128}},
	}
	want := color.NRGBA{R: 31, G: 127, B: 95, A: 112}
	got := color.NRGBAModel.Convert(radialGradientRepeatBoundaryAverage(stops)).(color.NRGBA)
	if got != want {
		t.Fatalf("non-uniform stop average = %#v, want %#v", got, want)
	}

	g := &svgGradient{
		kind: "radialGradient", units: "userSpaceOnUse", spread: "repeat",
		cx: 0, cy: 0, fx: 1, fy: 0, r: 1, fr: 0,
		transform: identity(), stops: stops,
	}
	for _, point := range [][2]float64{{1.25, 0}, {2, 0}, {1.5, .5}} {
		got, ok := g.sample(point[0], point[1], image.Rect(0, 0, 1, 1), identity()).(color.NRGBA)
		if !ok || got != want {
			t.Fatalf("outward sample at %v = %#v (ok=%v), want weighted RGBA average %#v", point, got, ok, want)
		}
	}
}

// The edge predicate uses a small ULP-scaled tolerance: representational noise
// around the circle is accepted, but a visibly distinct radius is not.
func TestRadialGradientFocalPointOnEndCircleUsesULPScaledTolerance(t *testing.T) {
	g := &svgGradient{fr: 0, cx: 0, cy: 0, fx: 1, fy: 0, r: 1}
	if !radialGradientFocalPointOnEndCircle(g) {
		t.Fatal("exact end-circle boundary was not detected")
	}

	inside := 1.0
	outside := 1.0
	for i := 0; i < 4; i++ {
		inside = math.Nextafter(inside, 0)
		outside = math.Nextafter(outside, math.Inf(1))
	}
	g.fx = inside
	if !radialGradientFocalPointOnEndCircle(g) {
		t.Fatalf("four-ULP inward boundary perturbation was rejected: fx=%0.17g", inside)
	}
	g.fx = outside
	if !radialGradientFocalPointOnEndCircle(g) {
		t.Fatalf("four-ULP outward boundary perturbation was rejected: fx=%0.17g", outside)
	}

	for i := 0; i < 12; i++ {
		outside = math.Nextafter(outside, math.Inf(1))
	}
	g.fx = outside
	if radialGradientFocalPointOnEndCircle(g) {
		t.Fatalf("boundary predicate accepted a sixteen-ULP displacement: fx=%0.17g", outside)
	}
}

// L351: radial focal-circle coordinates use the non-uniform object bounding
// box mapping, while userSpaceOnUse retains user coordinates before the
// optional gradientTransform is applied.
func TestRadialGradientFocalCircleObjectBoundingBoxUsesNonUniformScale(t *testing.T) {
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	g := &svgGradient{
		kind: "radialGradient", units: "objectBoundingBox", spread: "pad",
		cx: .5, cy: .5, fx: .5, fy: .5, r: .5, fr: .1,
		transform: identity(),
		stops: []gradientStop{{offset: 0, col: red}, {offset: 1, col: blue}},
	}
	bounds := image.Rect(0, 0, 100, 50)
	horizontal := color.NRGBAModel.Convert(g.sample(75, 25, bounds, identity())).(color.NRGBA)
	vertical := color.NRGBAModel.Convert(g.sample(50, 37.5, bounds, identity())).(color.NRGBA)
	if horizontal != vertical {
		t.Fatalf("equal normalized radii should produce equal colors under non-uniform bbox scale: horizontal=%#v vertical=%#v", horizontal, vertical)
	}
	if horizontal == red || horizontal == blue {
		t.Fatalf("intermediate focal-circle sample = %#v, want interpolated color", horizontal)
	}
	center := color.NRGBAModel.Convert(g.sample(50, 25, bounds, identity())).(color.NRGBA)
	if center != red {
		t.Fatalf("focal-circle center = %#v, want first stop %#v", center, red)
	}
}

// User-space radial coordinates are transformed by gradientTransform after
// being expressed in the referencing element's current user coordinate space.
func TestRadialGradientFocalCircleUserSpaceAndGradientTransform(t *testing.T) {
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	transform, err := parseTransformList("translate(10,0)")
	if err != nil {
		t.Fatal(err)
	}
	g := &svgGradient{
		kind: "radialGradient", units: "userSpaceOnUse", spread: "pad",
		cx: 50, cy: 25, fx: 50, fy: 25, r: 25, fr: 5,
		transform: transform,
		stops: []gradientStop{{offset: 0, col: red}, {offset: 1, col: blue}},
	}
	bounds := image.Rect(0, 0, 100, 50)
	center := color.NRGBAModel.Convert(g.sample(60, 25, bounds, identity())).(color.NRGBA)
	if center != red {
		t.Fatalf("translated user-space focal center = %#v, want %#v", center, red)
	}
	mid := color.NRGBAModel.Convert(g.sample(85, 25, bounds, identity())).(color.NRGBA)
	if mid == red || mid == blue {
		t.Fatalf("translated user-space intermediate sample = %#v, want interpolation", mid)
	}
	withoutTransform := *g
	withoutTransform.transform = identity()
	unshifted := color.NRGBAModel.Convert(withoutTransform.sample(50, 25, bounds, identity())).(color.NRGBA)
	if unshifted != red {
		t.Fatalf("untransformed user-space focal center = %#v, want %#v", unshifted, red)
	}
	if got := color.NRGBAModel.Convert(withoutTransform.sample(60, 25, bounds, identity())).(color.NRGBA); got == red {
		t.Fatalf("gradientTransform identity control unexpectedly kept translated center: %#v", got)
	}
}

func TestRadialGradientCoordinateAndTransformTemplateInheritance(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">
		<defs>
			<radialGradient id="base" gradientUnits="userSpaceOnUse" gradientTransform="translate(10,0)" cx="50" cy="25" r="25" fr="5">
				<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
			</radialGradient>
			<radialGradient id="inherited" href="#base"/>
			<radialGradient id="units-override" xlink:href="#inherited" gradientUnits="objectBoundingBox"/>
			<radialGradient id="transform-override" href="#inherited" gradientTransform="scale(2)"/>
		</defs>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	gradients := parseGradients(root)
	base, inherited := gradients["base"], gradients["inherited"]
	if base == nil || inherited == nil {
		t.Fatalf("base/inherited gradient unresolved: base=%#v inherited=%#v", base, inherited)
	}
	if inherited.units != "userSpaceOnUse" || inherited.cx != 50 || inherited.cy != 25 || inherited.r != 25 || inherited.fr != 5 {
		t.Fatalf("inherited radial geometry = %#v, want user-space geometry from base", inherited)
	}
	if inherited.transform != base.transform {
		t.Fatalf("gradientTransform was not inherited: got %#v want %#v", inherited.transform, base.transform)
	}
	if got := gradients["units-override"]; got == nil || got.units != "objectBoundingBox" || got.transform != base.transform {
		t.Fatalf("explicit gradientUnits override should retain inherited transform: %#v", got)
	}
	if got := gradients["transform-override"]; got == nil || got.units != "userSpaceOnUse" || got.transform == base.transform {
		t.Fatalf("explicit gradientTransform override was not applied: %#v", got)
	}
}

// L351 end-to-end: a non-zero, non-square target bounding box maps normalized
// radial-gradient circles to ellipses in user space without losing the bbox
// origin offset.
func TestRenderRadialGradientObjectBoundingBoxFocalCircleWithOffsetBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="70" viewBox="0 0 120 70">
		<defs><radialGradient id="g" cx="50%" cy="50%" r="50%" fx="50%" fy="50%" fr="10%">
			<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
		</radialGradient></defs>
		<rect x="20" y="10" width="80" height="40" fill="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 120, 70
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	center := color.NRGBAModel.Convert(img.At(60, 30)).(color.NRGBA)
	horizontal := color.NRGBAModel.Convert(img.At(80, 30)).(color.NRGBA)
	vertical := color.NRGBAModel.Convert(img.At(60, 40)).(color.NRGBA)
	if center.R <= center.B {
		t.Fatalf("bbox focal center = %#v, want red-dominant first stop", center)
	}
	if horizontal == center || vertical == center {
		t.Fatalf("samples outside focal circle should interpolate: center=%#v horizontal=%#v vertical=%#v", center, horizontal, vertical)
	}
	channelDelta := func(a, b uint8) int {
		d := int(a) - int(b)
		if d < 0 { return -d }
		return d
	}
	if channelDelta(horizontal.R, vertical.R) > 4 ||
		channelDelta(horizontal.G, vertical.G) > 4 ||
		channelDelta(horizontal.B, vertical.B) > 4 {
		t.Fatalf("equal normalized bbox radii should be nearly equal: horizontal=%#v vertical=%#v", horizontal, vertical)
	}
}

// L351 end-to-end: gradientTransform is applied to userSpaceOnUse radial
// coordinates before the rendered target samples are mapped back to the ramp.
func TestRenderRadialGradientUserSpaceFocalCircleWithGradientTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="50" viewBox="0 0 100 50">
		<defs><radialGradient id="g" gradientUnits="userSpaceOnUse" gradientTransform="translate(10,0)"
			cx="50" cy="25" r="25" fx="50" fy="25" fr="5">
			<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
		</radialGradient></defs>
		<rect width="100" height="50" fill="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 100, 50
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	center := color.NRGBAModel.Convert(img.At(60, 25)).(color.NRGBA)
	untranslated := color.NRGBAModel.Convert(img.At(50, 25)).(color.NRGBA)
	if center.R <= center.B {
		t.Fatalf("translated user-space focal center = %#v, want red-dominant first stop", center)
	}
	if untranslated == center {
		t.Fatalf("translation did not move the focal center: center=%#v untranslated=%#v", center, untranslated)
	}
}

// L352: radial-gradient percentage coordinates in objectBoundingBox are
// normalized to the same unit-box values as equivalent unitless numbers.
func TestRadialGradientObjectBoundingBoxPercentagesMatchUnitCoordinates(t *testing.T) {
	parse := func(src string) *svgGradient {
		root, err := parseSVG(strings.NewReader(src))
		if err != nil {
			t.Fatal(err)
		}
		gradients := parseGradients(root)
		if gradients["g"] == nil {
			t.Fatalf("gradient not resolved in %s", src)
		}
		return gradients["g"]
	}
	percent := parse(`<svg xmlns="http://www.w3.org/2000/svg"><defs>
		<radialGradient id="g" cx="50%" cy="40%" fx="55%" fy="40%" r="45%" fr="5%">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</radialGradient>
	</defs></svg>`)
	unit := parse(`<svg xmlns="http://www.w3.org/2000/svg"><defs>
		<radialGradient id="g" cx=".5" cy=".4" fx=".55" fy=".4" r=".45" fr=".05">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</radialGradient>
	</defs></svg>`)
	if percent.units != "objectBoundingBox" || unit.units != "objectBoundingBox" {
		t.Fatalf("default gradientUnits = %q / %q, want objectBoundingBox", percent.units, unit.units)
	}
	got := []float64{percent.cx, percent.cy, percent.fx, percent.fy, percent.r, percent.fr}
	want := []float64{unit.cx, unit.cy, unit.fx, unit.fy, unit.r, unit.fr}
	for i := range got {
		if math.Abs(got[i]-want[i]) > 1e-12 {
			t.Fatalf("percentage coordinate %d = %.17g, unitless equivalent = %.17g", i, got[i], want[i])
		}
	}

	bounds := image.Rect(20, 10, 120, 60)
	for _, point := range [][2]float64{{75, 30}, {80, 30}, {95, 35}, {110, 45}} {
		a := color.NRGBAModel.Convert(percent.sample(point[0], point[1], bounds, identity())).(color.NRGBA)
		b := color.NRGBAModel.Convert(unit.sample(point[0], point[1], bounds, identity())).(color.NRGBA)
		if a != b {
			t.Fatalf("percentage/unitless sample mismatch at %v: %#v != %#v", point, a, b)
		}
	}
}

// L352: percentages remain normalized when inherited through a radial
// gradient template, and a derived explicit percentage replaces the parent.
func TestRadialGradientPercentageCoordinatesInheritAndOverride(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<radialGradient id="base" cx="25%" cy="75%" r="40%" fr="5%">
				<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
			</radialGradient>
			<radialGradient id="inherited" href="#base"/>
			<radialGradient id="overridden" href="#inherited" cx="60%" fr="10%"/>
		</defs>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	gradients := parseGradients(root)
	base, inherited, overridden := gradients["base"], gradients["inherited"], gradients["overridden"]
	if base == nil || inherited == nil || overridden == nil {
		t.Fatalf("base/inherited/overridden gradients unresolved: %#v %#v %#v", base, inherited, overridden)
	}
	if inherited.cx != .25 || inherited.cy != .75 || inherited.r != .4 || inherited.fr != .05 {
		t.Fatalf("percentage inheritance = %#v, want cx=.25 cy=.75 r=.4 fr=.05", inherited)
	}
	if overridden.cx != .6 || overridden.cy != .75 || overridden.r != .4 || overridden.fr != .1 {
		t.Fatalf("percentage override = %#v, want cx=.6 cy=.75 r=.4 fr=.1", overridden)
	}
}

// L353: userSpaceOnUse radial percentages use viewport width, height, and
// normalized diagonal independently (the latter for both r and fr).
func TestUserSpaceRadialGradientPercentagesUseViewportDimensions(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="10 20 200 100">
		<defs><radialGradient id="g" gradientUnits="userSpaceOnUse"
			cx="25%" cy="75%" fx="40%" fy="20%" r="50%" fr="10%">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</radialGradient></defs></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	g := parseGradientsWithViewport(root, 200, 100)["g"]
	if g == nil {
		t.Fatal("gradient not resolved")
	}
	diagonal := math.Hypot(200, 100) / math.Sqrt2
	want := []float64{50, 75, 80, 20, diagonal * .5, diagonal * .1}
	got := []float64{g.cx, g.cy, g.fx, g.fy, g.r, g.fr}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			t.Errorf("coordinate %d = %.12g, want %.12g", i, got[i], want[i])
		}
	}
}

// L353: omitted radial geometry retains the SVG 50% defaults in user space,
// and the default focal point follows the resolved center.
func TestUserSpaceRadialGradientPercentageDefaultsUseViewport(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="5 7 120 80">
		<defs><radialGradient id="g" gradientUnits="userSpaceOnUse">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</radialGradient></defs></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	g := parseGradientsWithViewport(root, 120, 80)["g"]
	diagonal := math.Hypot(120, 80) / math.Sqrt2
	want := []float64{60, 40, diagonal * .5, 60, 40, 0}
	got := []float64{g.cx, g.cy, g.r, g.fx, g.fy, g.fr}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			t.Errorf("default coordinate %d = %.12g, want %.12g", i, got[i], want[i])
		}
	}
}

// L353: viewport-relative radial percentages are converted before the root
// viewBox transform, so a non-zero viewBox origin does not change the lengths.
func TestRenderUserSpaceRadialGradientPercentagesWithNonZeroViewBoxOrigin(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="10 20 200 100">
		<defs><radialGradient id="g" gradientUnits="userSpaceOnUse"
			cx="50%" cy="50%" r="50%">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</radialGradient></defs>
		<rect x="10" y="20" width="200" height="100" fill="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 200, 100
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	center := color.NRGBAModel.Convert(img.At(90, 30)).(color.NRGBA)
	nearEdge := color.NRGBAModel.Convert(img.At(150, 30)).(color.NRGBA)
	farEdge := color.NRGBAModel.Convert(img.At(10, 30)).(color.NRGBA)
	if center.R <= center.B {
		t.Fatalf("viewport percentage center should be red-dominant: %#v", center)
	}
	if nearEdge.R >= center.R || nearEdge.B <= center.B {
		t.Fatalf("radial transition should advance toward blue: center=%#v nearEdge=%#v", center, nearEdge)
	}
	if farEdge.B <= farEdge.R {
		t.Fatalf("outside normalized-diagonal radius should be blue-dominant: %#v", farEdge)
	}
}

// L353: linear userSpaceOnUse percentage endpoints resolve against the
// viewport's corresponding axis, while numeric coordinates remain user units.
func TestUserSpaceLinearGradientPercentagesUseViewportAxes(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="10 20 200 100">
		<defs><linearGradient id="g" gradientUnits="userSpaceOnUse"
			x1="10%" y1="20%" x2="90%" y2="80%">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</linearGradient></defs></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	g := parseGradientsWithViewport(root, 200, 100)["g"]
	want := []float64{20, 20, 180, 80}
	got := []float64{g.x1, g.y1, g.x2, g.y2}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			t.Errorf("linear coordinate %d = %.12g, want %.12g", i, got[i], want[i])
		}
	}
}

// L353: the SVG initial x2=100% value resolves to the viewport width in
// userSpaceOnUse, rather than remaining the object-box unit value 1.
func TestUserSpaceLinearGradientDefaultEndpointUsesViewportWidth(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 320 90">
		<defs><linearGradient id="g" gradientUnits="userSpaceOnUse">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</linearGradient></defs></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	g := parseGradientsWithViewport(root, 320, 90)["g"]
	if g.x1 != 0 || g.y1 != 0 || g.x2 != 320 || g.y2 != 0 {
		t.Fatalf("default linear endpoints = (%g,%g)-(%g,%g), want (0,0)-(320,0)", g.x1, g.y1, g.x2, g.y2)
	}
}

// L354: gradients defined inside a nested SVG use that SVG's own viewBox
// dimensions for percentage lengths, not the outer document's viewport.
func TestRenderNestedSVGGradientPercentagesUseNearestViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="240" height="120" viewBox="0 0 240 120">
		<rect width="240" height="120" fill="white"/>
		<svg x="20" y="10" width="200" height="100" viewBox="10 20 100 50">
			<defs><radialGradient id="nested" gradientUnits="userSpaceOnUse"
				cx="50%" cy="50%" r="50%">
				<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
			</radialGradient></defs>
			<rect x="10" y="20" width="100" height="50" fill="url(#nested)"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 240, 120
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	center := color.NRGBAModel.Convert(img.At(120, 60)).(color.NRGBA)
	edge := color.NRGBAModel.Convert(img.At(30, 60)).(color.NRGBA)
	if center.R <= center.B {
		t.Fatalf("nested viewport gradient center should be red-dominant: %#v", center)
	}
	if edge.B <= edge.R {
		t.Fatalf("nested viewport gradient edge should be blue-dominant: %#v", edge)
	}
}

// L354: a nested SVG with no local gradients must preserve outer gradient
// definitions rather than replacing the inherited paint-server map.
func TestRenderNestedSVGWithoutGradientsKeepsOuterGradient(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="50" viewBox="0 0 100 50">
		<defs><linearGradient id="outer" gradientUnits="userSpaceOnUse" x1="0" x2="100">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</linearGradient></defs>
		<svg x="10" y="5" width="80" height="40" viewBox="0 0 80 40">
			<rect width="80" height="40" fill="url(#outer)"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 100, 50
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	left := color.NRGBAModel.Convert(img.At(15, 25)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(85, 25)).(color.NRGBA)
	if left.R <= left.B || right.B <= right.R {
		t.Fatalf("outer gradient should remain available in nested viewport: left=%#v right=%#v", left, right)
	}
}

// L355: a gradient declared in a nested viewport can inherit its stops and
// coordinate template from an href target declared by the enclosing SVG.
func TestRenderNestedSVGGradientInheritsOuterHrefTemplate(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="240" height="120" viewBox="0 0 240 120">
		<defs><radialGradient id="outer-template" gradientUnits="userSpaceOnUse"
			cx="50%" cy="50%" r="50%">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</radialGradient></defs>
		<svg x="20" y="10" width="200" height="100" viewBox="10 20 100 50">
			<defs><radialGradient id="nested-derived" href="#outer-template"/></defs>
			<rect x="10" y="20" width="100" height="50" fill="url(#nested-derived)"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 240, 120
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	center := color.NRGBAModel.Convert(img.At(120, 60)).(color.NRGBA)
	edge := color.NRGBAModel.Convert(img.At(30, 60)).(color.NRGBA)
	if center.R <= center.B {
		t.Fatalf("inherited nested gradient center should be red-dominant: %#v", center)
	}
	if edge.B <= edge.R {
		t.Fatalf("inherited nested gradient edge should be blue-dominant: %#v", edge)
	}
}

// L356: gradient templates may form an indirect href chain across viewport
// scopes; raw percentages must be resolved in the derived gradient's viewport.
func TestNestedGradientMultiLevelHrefInheritanceUsesLocalViewport(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="outer-template" gradientUnits="userSpaceOnUse" x1="0%" x2="80%">
				<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<linearGradient id="middle-template" href="#outer-template"/>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	nested, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs><linearGradient id="local-derived" href="#middle-template"/></defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	fallback := map[string]*svgNode{
		"outer-template": root.children[0].children[0],
		"middle-template": root.children[0].children[1],
	}
	gradients := parseGradientsWithViewportAndFallback(nested, 200, 100, fallback)
	g := gradients["local-derived"]
	if g == nil { t.Fatal("multi-level href template should resolve") }
	if g.kind != "linearGradient" || g.units != "userSpaceOnUse" {
		t.Fatalf("inherited kind/units = %q/%q", g.kind, g.units)
	}
	if math.Abs(g.x2-160) > 1e-9 {
		t.Fatalf("inherited x2 = %g, want 160 in the nested viewport", g.x2)
	}
	if len(g.stops) != 2 || g.stops[0].col.R <= g.stops[0].col.B {
		t.Fatalf("inherited stops were not cloned: %#v", g.stops)
	}
}

// L356: local gradient attributes override inherited template values before
// percentage lengths are converted against the nested viewport.
func TestNestedGradientHrefLocalCoordinateOverridesTemplate(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs><linearGradient id="template" gradientUnits="userSpaceOnUse" x1="0%" x2="80%">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</linearGradient></defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	nested, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs><linearGradient id="derived" href="#template" x2="25%"/></defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradientsWithViewportAndFallback(nested, 200, 100,
		map[string]*svgNode{"template": root.children[0].children[0]})["derived"]
	if g == nil { t.Fatal("derived gradient should resolve") }
	if math.Abs(g.x2-50) > 1e-9 {
		t.Fatalf("local x2 override = %g, want 50", g.x2)
	}
}

// L356: cyclic href templates are invalid and must not leak a partially
// resolved gradient into the scoped result.
func TestNestedGradientHrefCycleIsRejected(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="a" href="#b"/>
			<linearGradient id="b" href="#a"/>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	gradients := parseGradientsWithViewport(root, 100, 50)
	if gradients["a"] != nil || gradients["b"] != nil {
		t.Fatalf("cyclic gradients must not resolve: a=%#v b=%#v", gradients["a"], gradients["b"])
	}
}

// L357: linearGradient may template from radialGradient, but only the
// attributes defined for linearGradient are copied across the type boundary.
func TestLinearGradientHrefFromRadialInheritsOnlySharedAndLinearAttributes(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs><radialGradient id="radial-template" gradientUnits="userSpaceOnUse" x1="17%"
			cx="80%" cy="20%" r="70%" spreadMethod="reflect"
			gradientTransform="translate(5 7)">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</radialGradient></defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	nested, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs><linearGradient id="linear-derived" href="#radial-template"/></defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradientsWithViewportAndFallback(nested, 200, 100,
		map[string]*svgNode{"radial-template": root.children[0].children[0]})["linear-derived"]
	if g == nil { t.Fatal("cross-type linear gradient template should resolve") }
	if g.kind != "linearGradient" { t.Fatalf("kind = %q", g.kind) }
	if g.x1 != 0 || g.y1 != 0 || g.x2 != 200 || g.y2 != 0 {
		t.Fatalf("linear coordinates should use linear defaults, got (%g,%g)-(%g,%g)", g.x1,g.y1,g.x2,g.y2)
	}
	if g.units != "userSpaceOnUse" || g.spread != "reflect" || math.Abs(g.transform.e-5)>1e-9 || math.Abs(g.transform.f-7)>1e-9 {
		t.Fatalf("shared template attributes not inherited: units=%q spread=%q transform=%#v",g.units,g.spread,g.transform)
	}
	if len(g.stops)!=2 { t.Fatalf("expected inherited stops, got %d",len(g.stops)) }
}

// L357: radialGradient may template from linearGradient, but linear-only
// coordinates must not replace radial defaults.
func TestRadialGradientHrefFromLinearInheritsOnlySharedAndRadialAttributes(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs><linearGradient id="linear-template" gradientUnits="userSpaceOnUse" cx="17%"
			x1="20%" y1="10%" x2="90%" y2="80%" spreadMethod="repeat"
			gradientTransform="translate(3 4)">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</linearGradient></defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	nested, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs><radialGradient id="radial-derived" href="#linear-template"/></defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradientsWithViewportAndFallback(nested, 200, 100,
		map[string]*svgNode{"linear-template": root.children[0].children[0]})["radial-derived"]
	if g == nil { t.Fatal("cross-type radial gradient template should resolve") }
	if g.kind != "radialGradient" { t.Fatalf("kind = %q", g.kind) }
	wantR := math.Hypot(200,100)/math.Sqrt2*0.5
	if math.Abs(g.cx-100)>1e-9 || math.Abs(g.cy-50)>1e-9 || math.Abs(g.r-wantR)>1e-9 || math.Abs(g.fx-100)>1e-9 || math.Abs(g.fy-50)>1e-9 {
		t.Fatalf("radial coordinates should use radial defaults, got cx=%g cy=%g r=%g fx=%g fy=%g",g.cx,g.cy,g.r,g.fx,g.fy)
	}
	if g.units != "userSpaceOnUse" || g.spread != "repeat" || math.Abs(g.transform.e-3)>1e-9 || math.Abs(g.transform.f-4)>1e-9 {
		t.Fatalf("shared template attributes not inherited: units=%q spread=%q transform=%#v",g.units,g.spread,g.transform)
	}
	if len(g.stops)!=2 { t.Fatalf("expected inherited stops, got %d",len(g.stops)) }
}

// L358: gradientTransform is copied as an attribute through indirect template
// references. A local transform replaces that inherited attribute value.
func TestLinearGradientTransformMultiLevelHrefInheritanceAndOverride(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="base" gradientUnits="userSpaceOnUse"
				x1="10" y1="20" x2="110" y2="20" gradientTransform="translate(7 9)">
				<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<linearGradient id="middle" href="#base"/>
			<linearGradient id="inherited" href="#middle"/>
			<linearGradient id="overridden" href="#middle" gradientTransform="scale(2)"/>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	gradients := parseGradients(root)
	base, inherited, overridden := gradients["base"], gradients["inherited"], gradients["overridden"]
	if base == nil || inherited == nil || overridden == nil {
		t.Fatalf("template chain unresolved: base=%#v inherited=%#v overridden=%#v",base,inherited,overridden)
	}
	if inherited.transform != base.transform {
		t.Fatalf("multi-level transform = %#v, want inherited template transform %#v",inherited.transform,base.transform)
	}
	wantOverride, err := parseTransformList("scale(2)")
	if err != nil { t.Fatal(err) }
	if overridden.transform != wantOverride {
		t.Fatalf("local transform = %#v, want replacement %#v",overridden.transform,wantOverride)
	}
	if inherited.x1 != 10 || inherited.y1 != 20 || inherited.x2 != 110 || inherited.y2 != 20 {
		t.Fatalf("multi-level linear coordinates were not inherited: %#v",inherited)
	}
	if len(inherited.stops)!=2 || len(overridden.stops)!=2 {
		t.Fatalf("template stops not inherited through chain: inherited=%d overridden=%d",len(inherited.stops),len(overridden.stops))
	}
}

// L358: gradientTransform inherited through a nested SVG template scope must
// remain attached to the locally resolved gradient.
func TestNestedGradientTransformHrefInheritanceRendersLikeOuterTemplate(t *testing.T) {
	base := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
		<defs><linearGradient id="paint" gradientUnits="userSpaceOnUse"
			x1="0" y1="0" x2="40" y2="0" gradientTransform="translate(5 0)">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</linearGradient></defs>
		<rect width="40" height="20" fill="url(#paint)"/>
	</svg>`)
	nested := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
		<defs><linearGradient id="paint" gradientUnits="userSpaceOnUse"
			x1="0" y1="0" x2="40" y2="0" gradientTransform="translate(5 0)">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</linearGradient></defs>
		<svg x="0" y="0" width="40" height="20">
			<defs><linearGradient id="nested-paint" href="#paint"/></defs>
			<rect width="40" height="20" fill="url(#nested-paint)"/>
		</svg>
	</svg>`)
	baseImage, err := Render(base, Options{Width:40,Height:20})
	if err != nil { t.Fatal(err) }
	nestedImage, err := Render(nested, Options{Width:40,Height:20})
	if err != nil { t.Fatal(err) }
	if !bytes.Equal(baseImage.Pix,nestedImage.Pix) {
		t.Fatal("nested gradient template lost or changed inherited gradientTransform")
	}
}

// L359: SVG 2 descriptive children do not count as paint-server child content,
// so a gradient containing only title/desc/metadata inherits template stops.
func TestGradientHrefInheritsStopsWithOnlyDescriptiveChildren(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="base">
				<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<linearGradient id="title-only" href="#base"><title>Accessible label</title></linearGradient>
			<linearGradient id="descriptive-only" href="#base">
				<desc>Gradient description</desc><metadata>source metadata</metadata>
			</linearGradient>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	gradients := parseGradients(root)
	for _, id := range []string{"title-only","descriptive-only"} {
		g := gradients[id]
		if g == nil || len(g.stops)!=2 {
			t.Fatalf("%s should inherit both template stops despite descriptive children: %#v",id,g)
		}
		if g.stops[0].col.R != 255 || g.stops[1].col.B != 255 {
			t.Fatalf("%s inherited unexpected stop colors: %#v",id,g.stops)
		}
	}
}

// L359: a non-descriptive child makes the current gradient's child content
// authoritative; it must not silently inherit template stops just because
// that child is not itself a stop.
func TestGradientHrefDoesNotInheritStopsWhenNonDescriptiveChildExists(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="base">
				<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<linearGradient id="has-animation" href="#base">
				<animate attributeName="x2" from="0%" to="100%"/>
			</linearGradient>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["has-animation"]
	if g == nil { t.Fatal("gradient with non-descriptive child should remain defined") }
	if len(g.stops)!=0 {
		t.Fatalf("non-descriptive child should suppress template stop cloning, got %#v",g.stops)
	}
}

// L359: descriptive children do not suppress local stop content, and local
// stops replace the referenced template's stop list.
func TestGradientHrefLocalStopsReplaceTemplateAlongsideDescriptiveChildren(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="base">
				<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<linearGradient id="derived" href="#base">
				<title>Local gradient</title><stop stop-color="lime"/>
			</linearGradient>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["derived"]
	if g == nil || len(g.stops)!=1 {
		t.Fatalf("local stop should replace template stops: %#v",g)
	}
	if g.stops[0].col.G < 240 || g.stops[0].col.R > 10 {
		t.Fatalf("derived gradient did not retain its own lime stop: %#v",g.stops[0].col)
	}
}

// L359: descriptive metadata on a derived gradient must not change the
// rendered paint produced by its inherited template stops.
func TestRenderGradientHrefDescriptiveChildrenPreserveInheritedStops(t *testing.T) {
	base := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="8">
		<defs><linearGradient id="paint" x2="100%">
			<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
		</linearGradient></defs>
		<rect width="32" height="8" fill="url(#paint)"/>
	</svg>`)
	derived := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="8">
		<defs>
			<linearGradient id="paint" x2="100%">
				<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<linearGradient id="derived" href="#paint">
				<title>Inherited paint</title><desc>Descriptive-only child content</desc>
				<metadata>metadata</metadata>
			</linearGradient>
		</defs>
		<rect width="32" height="8" fill="url(#derived)"/>
	</svg>`)
	baseImage, err := Render(base, Options{Width:32,Height:8})
	if err != nil { t.Fatal(err) }
	derivedImage, err := Render(derived, Options{Width:32,Height:8})
	if err != nil { t.Fatal(err) }
	if !bytes.Equal(baseImage.Pix,derivedImage.Pix) {
		t.Fatal("descriptive-only children changed inherited gradient rendering")
	}
}


// L360: stop-color and stop-opacity are non-inherited properties by default,
// but explicit inherit resolves against the gradient definition tree.
func TestGradientStopCSSWideInheritUsesDefinitionParent(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs><linearGradient id="g" stop-color="red" stop-opacity="25%">
			<stop offset="0" stop-color="inherit" stop-opacity="inherit"/>
		</linearGradient></defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 1 { t.Fatalf("gradient stops = %#v", g) }
	got := g.stops[0].col
	if got.R != 255 || got.G != 0 || got.B != 0 || got.A != 64 {
		t.Fatalf("inherited stop color/opacity = %#v, want red at 25%% alpha", got)
	}
}

// L360: initial and unset use the initial values because these stop
// properties are non-inherited; an ancestor declaration must not leak in.
func TestGradientStopCSSWideInitialAndUnset(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs><linearGradient id="g" stop-color="red" stop-opacity="20%">
			<stop stop-color="initial" stop-opacity="initial"/>
			<stop style="stop-color: unset; stop-opacity: unset"/>
		</linearGradient></defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
	for i, stop := range g.stops {
		if stop.col.R != 0 || stop.col.G != 0 || stop.col.B != 0 || stop.col.A != 255 {
			t.Errorf("stop %d initial/unset result = %#v, want opaque black", i, stop.col)
		}
	}
}

// L360: inline declarations override presentation attributes and preserve
// !important/source-order precedence for both stop color and stop opacity.
func TestGradientStopInlineStyleCascadeAndPercentageOpacity(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
		<defs><linearGradient id="g">
			<stop offset="0" stop-color="red" stop-opacity="20%"
				style="stop-color: blue !important; stop-color: lime; stop-opacity: 80%; stop-opacity: 30% !important; stop-opacity: 10%"/>
			<stop offset="1" stop-color="blue" stop-opacity="20%"
				style="stop-color: blue !important; stop-opacity: 30% !important"/>
		</linearGradient></defs>
		<rect width="1" height="1" fill="url(#g)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 1, Height: 1})
	if err != nil { t.Fatal(err) }
	got := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA)
	if got.B != 255 || got.R != 0 || got.G != 0 || got.A != 77 {
		t.Fatalf("gradient stop cascade pixel = %#v, want blue with 30%% alpha", got)
	}
}


// L361: color-interpolation selects the working space for RGB stop channels;
// alpha remains linearly interpolated and the final pixel is encoded as sRGB.
func TestGradientColorInterpolationSRGBVersusLinearRGB(t *testing.T) {
	render := func(property string) color.NRGBA {
		t.Helper()
		svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
			<defs><linearGradient id="g" ` + property + `>
				<stop offset="0" stop-color="black" stop-opacity="0.25"/>
				<stop offset="1" stop-color="white" stop-opacity="0.75"/>
			</linearGradient></defs>
			<rect width="3" height="1" fill="url(#g)"/>
		</svg>`)
		img, err := Render(svg, Options{Width: 3, Height: 1})
		if err != nil { t.Fatalf("Render(%q): %v", property, err) }
		return color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA)
	}
	srgb := render(`color-interpolation="sRGB"`)
	linear := render(`color-interpolation="linearRGB"`)
	if srgb.R != 128 || srgb.G != 128 || srgb.B != 128 || srgb.A != 128 {
		t.Fatalf("sRGB midpoint = %#v, want (128,128,128,128)", srgb)
	}
	if linear.R != 188 || linear.G != 188 || linear.B != 188 || linear.A != 128 {
		t.Fatalf("linearRGB midpoint = %#v, want (188,188,188,128)", linear)
	}
}

// L361: color-interpolation is inherited by the gradient definition, but the
// referencing graphics element's value does not select gradient stop space.
func TestGradientColorInterpolationInheritanceAndReferenceBoundary(t *testing.T) {
	render := func(svg string) color.NRGBA {
		t.Helper()
		img, err := Render([]byte(svg), Options{Width: 3, Height: 1})
		if err != nil { t.Fatal(err) }
		return color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA)
	}
	inherited := render(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<g color-interpolation="linearRGB"><defs><linearGradient id="g">
			<stop offset="0" stop-color="black"/><stop offset="1" stop-color="white"/>
		</linearGradient></defs><rect width="3" height="1" fill="url(#g)"/></g>
	</svg>`)
	if inherited.R != 188 { t.Fatalf("ancestor-inherited gradient midpoint = %#v, want linearRGB 188", inherited) }

	referencingElement := render(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs><linearGradient id="g"><stop offset="0" stop-color="black"/><stop offset="1" stop-color="white"/></linearGradient></defs>
		<rect width="3" height="1" color-interpolation="linearRGB" fill="url(#g)"/>
	</svg>`)
	if referencingElement.R != 128 { t.Fatalf("referencing element changed gradient interpolation: %#v, want sRGB 128", referencingElement) }
}

// L361: SVG 2 selects color-interpolation from the gradient directly
// referenced by fill/stroke; it is not copied from an href template.
func TestGradientColorInterpolationDoesNotInheritFromHrefTemplate(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<linearGradient id="template" color-interpolation="linearRGB">
				<stop offset="0" stop-color="black"/><stop offset="1" stop-color="white"/>
			</linearGradient>
			<linearGradient id="derived" href="#template"/>
		</defs>
		<rect width="3" height="1" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 3, Height: 1})
	if err != nil { t.Fatal(err) }
	got := color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA)
	if got.R != 128 { t.Fatalf("derived gradient midpoint = %#v, want sRGB 128 (not template linearRGB)", got) }
}

// L361: inherited CSS-wide values and inline declarations are resolved on the
// gradient element itself; auto deterministically selects this renderer's sRGB path.
func TestGradientColorInterpolationCSSWideAndInlineStyle(t *testing.T) {
	render := func(attrs string) uint8 {
		t.Helper()
		svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
			<g color-interpolation="linearRGB"><defs><linearGradient id="g" ` + attrs + `>
				<stop offset="0" stop-color="black"/><stop offset="1" stop-color="white"/>
			</linearGradient></defs><rect width="3" height="1" fill="url(#g)"/></g>
		</svg>`)
		img, err := Render(svg, Options{Width: 3, Height: 1})
		if err != nil { t.Fatalf("Render(%q): %v", attrs, err) }
		return color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA).R
	}
	if got := render(`color-interpolation="inherit"`); got != 188 { t.Fatalf("inherit midpoint = %d, want 188", got) }
	if got := render(`color-interpolation="unset"`); got != 188 { t.Fatalf("unset midpoint = %d, want inherited 188", got) }
	if got := render(`color-interpolation="initial"`); got != 128 { t.Fatalf("initial midpoint = %d, want sRGB 128", got) }
	if got := render(`style="color-interpolation: linearRGB !important; color-interpolation: sRGB"`); got != 188 { t.Fatalf("inline !important midpoint = %d, want 188", got) }
	if got := render(`color-interpolation="auto"`); got != 128 { t.Fatalf("auto midpoint = %d, want deterministic sRGB 128", got) }
}


// L361: radial gradients use the same selected interpolation space as linear
// gradients; the focal/outer-circle geometry only determines the stop parameter.
func TestRadialGradientColorInterpolationUsesLinearRGB(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs><radialGradient id="g" gradientUnits="userSpaceOnUse"
			cx="0.5" cy="0.5" r="2" fx="0.5" fy="0.5" color-interpolation="linearRGB">
			<stop offset="0" stop-color="black"/><stop offset="1" stop-color="white"/>
		</radialGradient></defs>
		<rect width="3" height="1" fill="url(#g)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 3, Height: 1})
	if err != nil { t.Fatal(err) }
	got := color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA)
	if got.R != 188 || got.G != 188 || got.B != 188 {
		t.Fatalf("radial linearRGB midpoint = %#v, want 188 gray", got)
	}
}


// L362: at an equal-offset boundary the last stop in the group controls the
// color, producing the specified hard transition rather than the first stop.
func TestGradientDuplicateOffsetsLastStopOwnsBoundary(t *testing.T) {
	fixtures := []struct {
		name string
		stops string
		x float64
		want color.NRGBA
	}{
		{
			name: "interior boundary",
			stops: `<stop offset="0" stop-color="white"/><stop offset=".2" stop-color="red"/><stop offset=".2" stop-color="blue"/><stop offset="1" stop-color="black"/>`,
			x: 20, want: color.NRGBA{B: 255, A: 255},
		},
		{
			name: "first boundary",
			stops: `<stop offset="0" stop-color="red"/><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="white"/>`,
			x: 0, want: color.NRGBA{B: 255, A: 255},
		},
		{
			name: "last boundary",
			stops: `<stop offset="0" stop-color="red"/><stop offset="1" stop-color="white"/><stop offset="1" stop-color="blue"/>`,
			x: 100, want: color.NRGBA{B: 255, A: 255},
		},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">` + fixture.stops + `</linearGradient></defs></svg>`))
			if err != nil { t.Fatal(err) }
			g := parseGradients(root)["g"]
			if g == nil { t.Fatal("gradient was not parsed") }
			got := color.NRGBAModel.Convert(g.sample(fixture.x, 0.5, image.Rect(0, 0, 100, 1), identity())).(color.NRGBA)
			if got != fixture.want { t.Fatalf("boundary sample = %#v, want %#v", got, fixture.want) }
		})
	}
}

// L362: samples immediately before and after a duplicate interior offset stay
// on opposite sides of the hard transition.
func TestGradientDuplicateOffsetHardTransitionSides(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">
		<stop offset="0" stop-color="white"/><stop offset=".2" stop-color="red"/>
		<stop offset=".2" stop-color="blue"/><stop offset="1" stop-color="black"/>
	</linearGradient></defs></svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil { t.Fatal("gradient was not parsed") }
	bounds := image.Rect(0, 0, 100, 1)
	before := color.NRGBAModel.Convert(g.sample(19.999, 0.5, bounds, identity())).(color.NRGBA)
	after := color.NRGBAModel.Convert(g.sample(20.001, 0.5, bounds, identity())).(color.NRGBA)
	if before.R != 255 || before.B != 0 { t.Fatalf("pre-boundary sample = %#v, want red-side sample", before) }
	if after.B != 255 || after.R == 255 { t.Fatalf("post-boundary sample = %#v, want blue-side sample", after) }
}


// L363: repeat and reflect use their exact period boundaries, including
// negative parameters; repeat wraps 1 to 0 while reflect preserves the edge.
func TestGradientSpreadMethodExactAndNegativeBoundaries(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs>
		<linearGradient id="repeat" spreadMethod="repeat"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient>
		<linearGradient id="reflect" spreadMethod="reflect"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient>
	</defs></svg>`))
	if err != nil { t.Fatal(err) }
	gradients := parseGradients(root)
	bounds := image.Rect(0, 0, 100, 1)
	sample := func(id string, parameter float64) color.NRGBA {
		t.Helper()
		return color.NRGBAModel.Convert(gradients[id].sample(parameter*100, 0.5, bounds, identity())).(color.NRGBA)
	}
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	for _, parameter := range []float64{-2, -1, 0, 1, 2} {
		if got := sample("repeat", parameter); got != red {
			t.Errorf("repeat parameter %g = %#v, want wrapped start color %#v", parameter, got, red)
		}
	}
	for parameter, want := range map[float64]color.NRGBA{
		-2: red, -1: blue, 0: red, 1: blue, 2: red,
	} {
		if got := sample("reflect", parameter); got != want {
			t.Errorf("reflect parameter %g = %#v, want %#v", parameter, got, want)
		}
	}
}

// L363: decreasing stop offsets are raised to the preceding offset, and the
// later stop then owns that normalized duplicate boundary.
func TestGradientDecreasingOffsetClampsAndUsesLaterStop(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">
		<stop offset=".75" stop-color="red"/><stop offset=".25" stop-color="blue"/><stop offset="1" stop-color="white"/>
	</linearGradient></defs></svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 3 { t.Fatalf("gradient stops = %#v", g) }
	if g.stops[1].offset != .75 { t.Fatalf("decreasing offset normalized to %g, want .75", g.stops[1].offset) }
	got := color.NRGBAModel.Convert(g.sample(75, 0.5, image.Rect(0, 0, 100, 1), identity())).(color.NRGBA)
	want := color.NRGBA{B: 255, A: 255}
	if got != want { t.Fatalf("normalized duplicate boundary = %#v, want later blue stop %#v", got, want) }
}


// L364: SVG gradient stop colors and opacities are interpolated separately,
// not in premultiplied-alpha space. A transparent red stop therefore keeps
// its red component while alpha independently rises toward the second stop.
func TestGradientTransparentStopInterpolatesColorAndOpacitySeparately(t *testing.T) {
	for _, fixture := range []struct {
		name string
		colorSpace string
		wantR, wantG, wantB, wantA uint8
	}{
		{name: "sRGB", colorSpace: "sRGB", wantR: 128, wantG: 128, wantB: 0, wantA: 128},
		{name: "linearRGB", colorSpace: "linearRGB", wantR: 188, wantG: 188, wantB: 0, wantA: 128},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs>
				<linearGradient id="g" color-interpolation="` + fixture.colorSpace + `">
					<stop offset="0" stop-color="red" stop-opacity="0"/>
					<stop offset="1" stop-color="lime" stop-opacity="1"/>
				</linearGradient></defs></svg>`))
			if err != nil { t.Fatal(err) }
			g := parseGradients(root)["g"]
			if g == nil { t.Fatal("gradient was not parsed") }
			got := color.NRGBAModel.Convert(g.sample(50, 0.5, image.Rect(0, 0, 100, 1), identity())).(color.NRGBA)
			want := color.NRGBA{R: fixture.wantR, G: fixture.wantG, B: fixture.wantB, A: fixture.wantA}
			if got != want { t.Fatalf("transparent-stop midpoint = %#v, want %#v", got, want) }
		})
	}
}

// L364: when both stops have zero opacity, their RGB components are still
// interpolated independently; the zero-alpha result retains its unassociated
// color rather than being forced to transparent black.
func TestGradientZeroAlphaStopsRetainInterpolatedRGB(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs>
		<linearGradient id="g">
			<stop offset="0" stop-color="red" stop-opacity="0"/>
			<stop offset="1" stop-color="blue" stop-opacity="0"/>
		</linearGradient></defs></svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil { t.Fatal("gradient was not parsed") }
	got := color.NRGBAModel.Convert(g.sample(50, 0.5, image.Rect(0, 0, 100, 1), identity())).(color.NRGBA)
	want := color.NRGBA{R: 128, B: 128, A: 0}
	if got != want { t.Fatalf("zero-alpha midpoint = %#v, want %#v", got, want) }
}

// L364: SVG's transparent keyword is transparent black, not a color whose
// hidden RGB channels are inferred from the neighboring stop.
func TestGradientTransparentKeywordIsTransparentBlack(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs>
		<linearGradient id="g">
			<stop offset="0" stop-color="transparent"/>
			<stop offset="1" stop-color="lime"/>
		</linearGradient></defs></svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
	if g.stops[0].col != (color.NRGBA{}) {
		t.Fatalf("transparent keyword stop = %#v, want transparent black", g.stops[0].col)
	}
	got := color.NRGBAModel.Convert(g.sample(50, 0.5, image.Rect(0, 0, 100, 1), identity())).(color.NRGBA)
	want := color.NRGBA{G: 128, A: 128}
	if got != want { t.Fatalf("transparent keyword midpoint = %#v, want %#v", got, want) }
}

// L364: a transparent gradient sample is composited over the already-painted
// destination using ordinary source-over alpha compositing.
func TestGradientTransparentStopCompositesOverDestination(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs><linearGradient id="g">
			<stop offset="0" stop-color="red" stop-opacity="0"/>
			<stop offset="1" stop-color="lime" stop-opacity="1"/>
		</linearGradient></defs>
		<rect width="3" height="1" fill="white"/>
		<rect width="3" height="1" fill="url(#g)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 3, Height: 1})
	if err != nil { t.Fatal(err) }
	got := color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA)
	if got.A != 255 || got.R < 190 || got.R > 193 || got.G < 190 || got.G > 193 || got.B < 126 || got.B > 129 {
		t.Fatalf("transparent gradient composited pixel = %#v, want approximately (192,192,128,255)", got)
	}
}


// L365: stop-opacity multiplies alpha already present in stop-color; it does
// not replace it. Cover legacy rgba(), modern rgb() slash alpha, and alpha hex.
func TestGradientStopOpacityMultipliesAlphaBearingColorSyntax(t *testing.T) {
	fixtures := []struct {
		name, stopColor string
		wantAlpha uint8
	}{
		{name: "legacy rgba", stopColor: "rgba(255, 0, 0, 0.5)", wantAlpha: 64},
		{name: "modern rgb slash alpha", stopColor: "rgb(255 0 0 / 50%)", wantAlpha: 64},
		{name: "four digit hex", stopColor: "#f008", wantAlpha: 68},
		{name: "eight digit hex", stopColor: "#ff000080", wantAlpha: 64},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">
				<stop offset="0" stop-color="` + fixture.stopColor + `" stop-opacity="50%"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient></defs></svg>`))
			if err != nil { t.Fatal(err) }
			g := parseGradients(root)["g"]
			if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
			if got := g.stops[0].col.A; got != fixture.wantAlpha {
				t.Fatalf("computed stop alpha = %d, want %d", got, fixture.wantAlpha)
			}
		})
	}
}

// L365: the alpha channel resulting from stop-color alpha multiplied by
// stop-opacity is interpolated independently from RGB in both color spaces.
func TestGradientAlphaBearingStopsInterpolateResultingAlpha(t *testing.T) {
	for _, fixture := range []struct {
		name, colorSpace string
		wantR, wantG, wantA uint8
	}{
		{name: "sRGB", colorSpace: "sRGB", wantR: 128, wantG: 128, wantA: 80},
		{name: "linearRGB", colorSpace: "linearRGB", wantR: 188, wantG: 188, wantA: 80},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs>
				<linearGradient id="g" color-interpolation="` + fixture.colorSpace + `">
					<stop offset="0" stop-color="rgba(255, 0, 0, 0.5)" stop-opacity="50%"/>
					<stop offset="1" stop-color="rgb(0 255 0 / 75%)" stop-opacity="50%"/>
				</linearGradient></defs></svg>`))
			if err != nil { t.Fatal(err) }
			g := parseGradients(root)["g"]
			if g == nil { t.Fatal("gradient was not parsed") }
			got := color.NRGBAModel.Convert(g.sample(50, 0.5, image.Rect(0, 0, 100, 1), identity())).(color.NRGBA)
			want := color.NRGBA{R: fixture.wantR, G: fixture.wantG, A: fixture.wantA}
			if got != want { t.Fatalf("alpha-bearing midpoint = %#v, want %#v", got, want) }
		})
	}
}

// L365: currentColor carries its computed alpha into stop-color, and the
// stop's stop-opacity multiplies that alpha just like an explicit color.
func TestGradientCurrentColorAlphaMultipliesStopOpacity(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs>
		<linearGradient id="g" color="rgb(255 0 0 / 50%)">
			<stop offset="0" stop-color="currentColor" stop-opacity="50%"/>
			<stop offset="1" stop-color="blue"/>
		</linearGradient></defs></svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
	got := g.stops[0].col
	want := color.NRGBA{R: 255, A: 64}
	if got != want { t.Fatalf("currentColor stop = %#v, want %#v", got, want) }
}

// L365: explicit inherit on stop-color obtains the parent's alpha-bearing
// computed color, then stop-opacity is applied to the inherited alpha.
func TestGradientInheritedStopColorPreservesComputedAlpha(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs>
		<linearGradient id="g" stop-color="rgba(255, 0, 0, 0.5)" stop-opacity="50%">
			<stop offset="0" stop-color="inherit" stop-opacity="inherit"/>
		</linearGradient></defs></svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 1 { t.Fatalf("gradient stops = %#v", g) }
	want := color.NRGBA{R: 255, A: 64}
	if got := g.stops[0].col; got != want { t.Fatalf("inherited alpha-bearing stop = %#v, want %#v", got, want) }
}


// L366: CSS Color 4 color() stop colors are converted to the renderer's
// sRGB output representation before gradient interpolation. Linear-sRGB
// encoded input must therefore be transfer-encoded, not copied as sRGB bytes.
func TestGradientStopColorFunctionSRGBAndLinearSRGB(t *testing.T) {
	fixtures := []struct {
		name, value string
		want uint8
	}{
		{name: "encoded sRGB", value: "color(srgb 0.5 0.5 0.5)", want: 128},
		{name: "linear sRGB", value: "color(srgb-linear 0.5 0.5 0.5)", want: 188},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">
				<stop offset="0" stop-color="` + fixture.value + `"/>
				<stop offset="1" stop-color="black"/>
			</linearGradient></defs></svg>`))
			if err != nil { t.Fatal(err) }
			g := parseGradients(root)["g"]
			if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
			got := g.stops[0].col
			if got.R != fixture.want || got.G != fixture.want || got.B != fixture.want || got.A != 255 {
				t.Fatalf("stop-color %q = %#v, want opaque gray %d", fixture.value, got, fixture.want)
			}
		})
	}
}

// L366: out-of-gamut Display-P3 colors are mapped into the renderer's sRGB
// output gamut rather than wrapping negative or over-range channels to bytes.
func TestGradientStopDisplayP3ColorIsMappedIntoSRGBGamut(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">
		<stop offset="0" stop-color="color(display-p3 1 0 0)"/>
		<stop offset="1" stop-color="black"/>
	</linearGradient></defs></svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
	got := g.stops[0].col
	if got.R < 220 || got.G > 80 || got.B > 80 || got.A != 255 {
		t.Fatalf("Display-P3 red mapped to sRGB = %#v, want an in-gamut red hue", got)
	}
}


// L367: the advanced CSS color syntaxes accepted by parseColor are also
// accepted for SVG stop-color, and neutral Lab-family values remain neutral
// after conversion into the renderer's sRGB output representation.
func TestGradientStopLabAndOKLabNeutralColorFunctions(t *testing.T) {
	fixtures := []struct {
		name, value string
		want uint8
	}{
		{name: "Lab", value: "lab(50% 0 0)", want: 119},
		{name: "LCH zero chroma", value: "lch(50% 0 30)", want: 119},
		{name: "OKLab", value: "oklab(50% 0 0)", want: 99},
		{name: "OKLCH zero chroma", value: "oklch(50% 0 30)", want: 99},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">
				<stop offset="0" stop-color="` + fixture.value + `"/>
				<stop offset="1" stop-color="black"/>
			</linearGradient></defs></svg>`))
			if err != nil { t.Fatal(err) }
			g := parseGradients(root)["g"]
			if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
			got := g.stops[0].col
			if got.R != fixture.want || got.G != fixture.want || got.B != fixture.want || got.A != 255 {
				t.Fatalf("stop-color %q = %#v, want opaque neutral %d", fixture.value, got, fixture.want)
			}
		})
	}
}

// L367: HWB stop colors use the same computed color parser as ordinary SVG
// colors; hue 0 with zero whiteness/blackness is pure red.
func TestGradientStopHWBColorFunction(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">
		<stop offset="0" stop-color="hwb(0 0% 0% / 50%)"/>
		<stop offset="1" stop-color="black"/>
	</linearGradient></defs></svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
	want := color.NRGBA{R: 255, A: 128}
	if got := g.stops[0].col; got != want { t.Fatalf("HWB stop = %#v, want %#v", got, want) }
}


// L368: every supported RGB/XYZ color() source space must preserve the
// achromatic black and white endpoints when converted to the sRGB stop store.
func TestGradientStopColorFunctionWideSpaceAchromaticEndpoints(t *testing.T) {
	spaces := []struct {
		name, white string
	}{
		{name: "srgb", white: "1 1 1"},
		{name: "srgb-linear", white: "1 1 1"},
		{name: "display-p3", white: "1 1 1"},
		{name: "display-p3-linear", white: "1 1 1"},
		{name: "a98-rgb", white: "1 1 1"},
		{name: "rec2020", white: "1 1 1"},
		{name: "prophoto-rgb", white: "1 1 1"},
		{name: "xyz", white: "0.95047 1 1.08883"},
		{name: "xyz-d50", white: "0.96422 1 0.82521"},
		{name: "xyz-d65", white: "0.95047 1 1.08883"},
	}
	for _, space := range spaces {
		for _, endpoint := range []struct {
			name, channels string
			want uint8
		}{
			{name: "black", channels: "0 0 0", want: 0},
			{name: "white", channels: space.white, want: 255},
		} {
			t.Run(space.name+"/"+endpoint.name, func(t *testing.T) {
				root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">
					<stop offset="0" stop-color="color(` + space.name + ` ` + endpoint.channels + ` / 40%)"/>
					<stop offset="1" stop-color="black"/>
				</linearGradient></defs></svg>`))
				if err != nil { t.Fatal(err) }
				g := parseGradients(root)["g"]
				if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
				got := g.stops[0].col
				if got.R != endpoint.want || got.G != endpoint.want || got.B != endpoint.want || got.A != 102 {
					t.Fatalf("color(%s %s) = %#v, want neutral %d with alpha 102", space.name, endpoint.channels, got, endpoint.want)
				}
			})
		}
	}
}

// L368: alpha is independent of source color-space conversion, including
// wide-gamut coordinates which are subsequently mapped into the sRGB gamut.
func TestGradientStopWideColorSpacePreservesAlpha(t *testing.T) {
	for _, fixture := range []struct {
		space, channels string
	}{
		{space: "display-p3", channels: "1 0 0"},
		{space: "display-p3-linear", channels: "1 0 0"},
		{space: "a98-rgb", channels: "1 0 0"},
		{space: "rec2020", channels: "1 0 0"},
		{space: "prophoto-rgb", channels: "1 0 0"},
		{space: "xyz-d50", channels: "0.4361 0.2225 0.0139"},
		{space: "xyz-d65", channels: "0.4124 0.2126 0.0193"},
	} {
		t.Run(fixture.space, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">
				<stop offset="0" stop-color="color(` + fixture.space + ` ` + fixture.channels + ` / 37%)"/>
				<stop offset="1" stop-color="black"/>
			</linearGradient></defs></svg>`))
			if err != nil { t.Fatal(err) }
			g := parseGradients(root)["g"]
			if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
			if got := g.stops[0].col.A; got != 94 {
				t.Fatalf("color(%s ...) alpha = %d, want 94", fixture.space, got)
			}
		})
	}
}


// L369: stop-opacity is retained at float precision rather than rounded to
// 8-bit alpha while parsing. The compatibility NRGBA view remains available,
// but sampling exposes the unquantized value as NRGBA64.
func TestGradientStopOpacityPrecisionSurvivesUntilSampling(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">
		<stop offset="0" stop-color="rgba(255, 0, 0, 0.5)" stop-opacity="50%"/>
		<stop offset="1" stop-color="rgba(0, 0, 255, 0.5)" stop-opacity="50%"/>
	</linearGradient></defs></svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
	if got := g.stops[0].col.A; got != 64 {
		t.Fatalf("compatibility stop alpha = %d, want rounded 8-bit value 64", got)
	}
	got := g.sample(50, 0.5, image.Rect(0, 0, 100, 1), identity())
	nrgba, ok := got.(color.NRGBA64)
	if !ok { t.Fatalf("sample type = %T, want color.NRGBA64", got) }
	if nrgba.A != 16384 {
		t.Fatalf("sample alpha = %d, want unquantized 0.25 alpha (16384)", nrgba.A)
	}
	if nrgba.R != 32768 || nrgba.B != 32768 {
		t.Fatalf("sample RGB = %#v, want equal half-intensity red and blue", nrgba)
	}
}

// L369: linearRGB interpolation operates on normalized float channels and
// quantizes only when converted to the destination raster's channel depth.
func TestGradientLinearRGBInterpolationReturnsHighPrecisionColor(t *testing.T) {
	g := &svgGradient{
		kind: "linearGradient", x1: 0, y1: 0, x2: 1, y2: 0,
		units: "objectBoundingBox", spread: "pad", colorInterpolation: "linearRGB",
		transform: identity(),
		stops: []gradientStop{
			{offset: 0, col: color.NRGBA{R: 255, A: 255}, rgba: [4]float64{1, 0, 0, 1}},
			{offset: 1, col: color.NRGBA{B: 255, A: 255}, rgba: [4]float64{0, 0, 1, 1}},
		},
	}
	got := g.sample(50, 50, image.Rect(0, 0, 100, 100), identity())
	nrgba, ok := got.(color.NRGBA64)
	if !ok { t.Fatalf("sample type = %T, want color.NRGBA64", got) }
	// Linear-light midpoint is 0.735356... in encoded sRGB, retained at
	// 16-bit precision instead of being rounded to the nearest 8-bit value.
	if nrgba.R < 48190 || nrgba.R > 48210 || nrgba.B < 48190 || nrgba.B > 48210 || nrgba.A != 65535 {
		t.Fatalf("linearRGB midpoint = %#v, want approximately (0.73536, 0, 0.73536, 1)", nrgba)
	}
}


// L370: CSS Color 4 color() stop channels retain fractional source precision
// instead of passing through parseColor's legacy 8-bit NRGBA representation.
func TestGradientColorFunctionStopPreservesFractionalChannels(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">
		<stop offset="0" stop-color="color(srgb 0.501 0.253 0.751 / 0.37)" stop-opacity="0.6"/>
		<stop offset="1" stop-color="black"/>
	</linearGradient></defs></svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
	got := gradientStopRGBA(g.stops[0])
	want := [4]float64{0.501, 0.253, 0.751, 0.37 * 0.6}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-12 {
			t.Fatalf("precise stop channel %d = %.15f, want %.15f", i, got[i], want[i])
		}
	}
	if g.stops[0].col.R != 128 || g.stops[0].col.G != 65 || g.stops[0].col.B != 192 || g.stops[0].col.A != 57 {
		t.Fatalf("legacy 8-bit compatibility view = %#v, want rounded NRGBA(128,65,192,57)", g.stops[0].col)
	}
}

// L370: fractional Display-P3 components survive conversion to the renderer's
// sRGB working space without an intermediate 8-bit stop quantization.
func TestGradientDisplayP3StopPreservesFractionalConversion(t *testing.T) {
	const raw = "color(display-p3 0.61 0.27 0.43 / 0.42)"
	want, ok := parseCSSColorFunctionFloat(raw)
	if !ok { t.Fatalf("parseCSSColorFunctionFloat(%q) rejected a valid color()", raw) }
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">
		<stop offset="0" stop-color="` + raw + `"/>
		<stop offset="1" stop-color="black"/>
	</linearGradient></defs></svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
	got := gradientStopRGBA(g.stops[0])
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-12 {
			t.Fatalf("Display-P3 converted channel %d = %.15f, want %.15f", i, got[i], want[i])
		}
	}
}


// L371: Lab-family gradient stop values retain fractional converted sRGB
// channels through parsing rather than being rounded to 8-bit NRGBA.
func TestGradientLabFamilyStopsPreserveFractionalChannels(t *testing.T) {
	for _, fixture := range []struct {
		name, value string
	}{
		{name: "lab", value: "lab(54.321% 23.456 -17.891 / 0.73)"},
		{name: "lch", value: "lch(54.321% 31.415 217.3deg / 73%)"},
		{name: "oklab", value: "oklab(0.54321 0.12345 -0.06789 / 0.73)"},
		{name: "oklch", value: "oklch(0.54321 0.15678 217.3deg / 73%)"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			want, ok := parseCSSColorFunctionFloat(fixture.value)
			if !ok { t.Fatalf("precise parser rejected %q", fixture.value) }
			root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">
				<stop offset="0" stop-color="` + fixture.value + `"/>
				<stop offset="1" stop-color="black"/>
			</linearGradient></defs></svg>`))
			if err != nil { t.Fatal(err) }
			g := parseGradients(root)["g"]
			if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
			got := gradientStopRGBA(g.stops[0])
			for i := range want {
				if math.Abs(got[i]-want[i]) > 1e-12 {
					t.Fatalf("%s converted channel %d = %.15f, want %.15f", fixture.name, i, got[i], want[i])
				}
			}
			if math.Abs(got[0]*255-math.Round(got[0]*255)) < 1e-4 &&
				math.Abs(got[1]*255-math.Round(got[1]*255)) < 1e-4 &&
				math.Abs(got[2]*255-math.Round(got[2]*255)) < 1e-4 {
				t.Fatalf("%s unexpectedly has only 8-bit channel precision: %#v", fixture.name, got)
			}
		})
	}
}


// L372: RGB/HSL/HWB gradient stops retain fractional channels through the
// conversion path, including legacy comma and modern slash-alpha syntax.
func TestGradientRGBHSLHWBStopsPreserveFractionalChannels(t *testing.T) {
	for _, fixture := range []struct {
		name, value string
	}{
		{name: "rgb-modern", value: "rgb(12.345 67.891 123.456 / 0.73)"},
		{name: "rgb-percent", value: "rgb(12.345% 26.789% 48.123% / 73%)"},
		{name: "rgba-comma", value: "rgba(12.345, 67.891, 123.456, 0.73)"},
		{name: "hsl-modern", value: "hsl(217.3deg 63.21% 42.35% / 0.73)"},
		{name: "hwb-modern", value: "hwb(217.3deg 12.34% 23.45% / 73%)"},
		{name: "hwb-achromatic", value: "hwb(35deg 60.1% 55.2% / 0.4)"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			want, ok := parseCSSColorFunctionFloat(fixture.value)
			if !ok { t.Fatalf("precise parser rejected %q", fixture.value) }
			root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g">
				<stop offset="0" stop-color="` + fixture.value + `"/>
				<stop offset="1" stop-color="black"/>
			</linearGradient></defs></svg>`))
			if err != nil { t.Fatal(err) }
			g := parseGradients(root)["g"]
			if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
			got := gradientStopRGBA(g.stops[0])
			for i := range want {
				if math.Abs(got[i]-want[i]) > 1e-12 {
					t.Fatalf("%s channel %d = %.15f, want %.15f", fixture.name, i, got[i], want[i])
				}
			}
		})
	}
}


// L373: explicit stop-color inheritance retains the parent's fractional
// functional-color channels instead of inheriting its quantized NRGBA view.
func TestGradientInheritedFunctionalStopColorPreservesPrecision(t *testing.T) {
	const inherited = "color(srgb 0.31415 0.27182 0.16180 / 0.618)"
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs>
		<linearGradient id="g" stop-color="` + inherited + `">
			<stop offset="0" stop-color="inherit"/>
			<stop offset="1" stop-color="black"/>
		</linearGradient>
	</defs></svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
	got := gradientStopRGBA(g.stops[0])
	want := [4]float64{0.31415, 0.27182, 0.16180, 0.618}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-12 {
			t.Fatalf("inherited channel %d = %.15f, want %.15f", i, got[i], want[i])
		}
	}
}


// L374: currentColor and inherited CSS custom properties retain float channels.
func TestGradientCurrentColorAndVariableStopsPreservePrecision(t *testing.T) {
	for _, fixture := range []struct{name, markup string; want [4]float64}{
		{
			name: "currentColor from precise inherited color",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g" color="color(srgb 0.31415 0.27182 0.16180 / 0.618)"><stop offset="0" stop-color="currentColor"/><stop offset="1" stop-color="black"/></linearGradient></defs></svg>`,
			want: [4]float64{0.31415,0.27182,0.16180,0.618},
		},
		{
			name: "custom property with nested fallback",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g" style="--unused: var(--missing, color(srgb 0.27182 0.31415 0.16180 / 0.73))"><stop offset="0" stop-color="var(--unused)"/><stop offset="1" stop-color="black"/></linearGradient></defs></svg>`,
			want: [4]float64{0.27182,0.31415,0.16180,0.73},
		},
		{
			name: "inherited custom property",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g" style="--brand: color(srgb 0.12345 0.23456 0.34567 / 0.81)"><stop offset="0" stop-color="var(--brand)"/><stop offset="1" stop-color="black"/></linearGradient></defs></svg>`,
			want: [4]float64{0.12345,0.23456,0.34567,0.81},
		},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(fixture.markup))
			if err != nil { t.Fatal(err) }
			g := parseGradients(root)["g"]
			if g == nil || len(g.stops)!=2 { t.Fatalf("gradient stops = %#v",g) }
			got:=gradientStopRGBA(g.stops[0])
			for i:=range fixture.want { if math.Abs(got[i]-fixture.want[i])>1e-12 { t.Fatalf("channel %d = %.15f, want %.15f",i,got[i],fixture.want[i]) } }
		})
	}
}


// L375: CSS custom property names are case-sensitive, and cyclic values use
// the var() fallback at the reference site.
func TestGradientCustomPropertyCaseAndCycleFallback(t *testing.T) {
	for _, fixture := range []struct{name, markup string; want [4]float64}{
		{
			name: "case-sensitive names",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g" style="--Brand: color(srgb 0.11111 0.22222 0.33333 / 0.7); --brand: color(srgb 0.44444 0.55555 0.66666 / 0.8)"><stop offset="0" stop-color="var(--Brand)"/><stop offset="1" stop-color="black"/></linearGradient></defs></svg>`,
			want: [4]float64{0.11111,0.22222,0.33333,0.7},
		},
		{
			name: "cycle falls back at use site",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g" style="--cycle: var(--cycle)"><stop offset="0" stop-color="var(--cycle, color(srgb 0.21212 0.32323 0.43434 / 0.65))"/><stop offset="1" stop-color="black"/></linearGradient></defs></svg>`,
			want: [4]float64{0.21212,0.32323,0.43434,0.65},
		},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(fixture.markup))
			if err != nil { t.Fatal(err) }
			g := parseGradients(root)["g"]
			if g == nil || len(g.stops)!=2 { t.Fatalf("gradient stops = %#v",g) }
			got:=gradientStopRGBA(g.stops[0])
			for i:=range fixture.want { if math.Abs(got[i]-fixture.want[i])>1e-12 { t.Fatalf("channel %d = %.15f, want %.15f",i,got[i],fixture.want[i]) } }
		})
	}
}


// L376: stop-color is inherited; unset has the same inherited behavior.
func TestGradientStopColorInheritedAndUnsetPreservePrecision(t *testing.T) {
	for _, fixture := range []struct{name, stop string}{
		{name:"unspecified child stop-color", stop:`<stop offset="0"/>`},
		{name:"unset child stop-color", stop:`<stop offset="0" stop-color="unset"/>`},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			markup := `<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g" stop-color="color(srgb 0.31415 0.27182 0.16180 / 0.618)">` + fixture.stop + `<stop offset="1" stop-color="black"/></linearGradient></defs></svg>`
			root, err := parseSVG(strings.NewReader(markup))
			if err != nil { t.Fatal(err) }
			g:=parseGradients(root)["g"]
			if g==nil || len(g.stops)!=2 { t.Fatalf("gradient stops = %#v",g) }
			got:=gradientStopRGBA(g.stops[0])
			want:=[4]float64{0.31415,0.27182,0.16180,0.618}
			for i:=range want { if math.Abs(got[i]-want[i])>1e-12 { t.Fatalf("channel %d = %.15f, want %.15f",i,got[i],want[i]) } }
		})
	}
}


// L377: custom properties and currentColor resolve through the complete
// document ancestor chain, with the nearest custom-property declaration winning.
func TestGradientAncestorCustomPropertiesAndCurrentColor(t *testing.T) {
	for _, fixture := range []struct {
		name string
		markup string
		want [4]float64
	}{
		{
			name: "custom property inherited from root",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" style="--brand: color(srgb 0.12345 0.23456 0.34567 / 0.81)"><defs><linearGradient id="g"><stop offset="0" stop-color="var(--brand)"/><stop offset="1" stop-color="black"/></linearGradient></defs></svg>`,
			want: [4]float64{0.12345, 0.23456, 0.34567, 0.81},
		},
		{
			name: "nearest ancestor custom property wins",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" style="--brand: color(srgb 0.1 0.2 0.3)"><defs style="--brand: color(srgb 0.4 0.5 0.6 / 0.7)"><linearGradient id="g"><stop offset="0" stop-color="var(--brand)"/><stop offset="1" stop-color="black"/></linearGradient></defs></svg>`,
			want: [4]float64{0.4, 0.5, 0.6, 0.7},
		},
		{
			name: "stop-local custom property shadows ancestors",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" style="--brand: color(srgb 0.1 0.2 0.3)"><defs><linearGradient id="g" style="--brand: color(srgb 0.4 0.5 0.6)"><stop offset="0" style="--brand: color(srgb 0.7 0.8 0.9 / 0.6)" stop-color="var(--brand)"/><stop offset="1" stop-color="black"/></linearGradient></defs></svg>`,
			want: [4]float64{0.7, 0.8, 0.9, 0.6},
		},
		{
			name: "currentColor inherited from root",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" color="color(srgb 0.31415 0.27182 0.16180 / 0.618)"><defs><linearGradient id="g"><stop offset="0" stop-color="currentColor"/><stop offset="1" stop-color="black"/></linearGradient></defs></svg>`,
			want: [4]float64{0.31415, 0.27182, 0.16180, 0.618},
		},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(fixture.markup))
			if err != nil { t.Fatal(err) }
			g := parseGradients(root)["g"]
			if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
			got := gradientStopRGBA(g.stops[0])
			for i := range fixture.want {
				if math.Abs(got[i]-fixture.want[i]) > 1e-12 {
					t.Fatalf("channel %d = %.15f, want %.15f", i, got[i], fixture.want[i])
				}
			}
		})
	}
}


func TestGradientCustomPropertiesUseStylesheetCascade(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><style>.scope { --Brand: color(srgb 0.4 0.5 0.6 / 0.7) }</style><g class="scope"><linearGradient id="g"><stop offset="0" stop-color="var(--Brand)"/><stop offset="1" stop-color="black"/></linearGradient></g></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	gradient := root.children[1].children[0]
	got, err := resolveCSSVariables(gradient, "var(--Brand)")
	if err != nil || got != "color(srgb 0.4 0.5 0.6 / 0.7)" {
		t.Fatalf("cascaded custom property = %q, %v", got, err)
	}
	if _, err := resolveCSSVariables(gradient, "var(--brand)"); err == nil {
		t.Fatal("custom property names must remain case-sensitive")
	}
}

// L560: same-document href parsing is shared by Gradient, Pattern, and use.
// URI fragment decoding must preserve literal plus signs, decode percent
// escapes exactly once, and reject malformed escapes or invalid UTF-8.
func TestSVGLocalFragmentReferenceGrammar(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "trim surrounding XML whitespace", raw: " \t#target\n", want: "target"},
        {name: "reject NBSP before local fragment", raw: "\u00a0#target", want: ""},
        {name: "reject NBSP after local fragment", raw: "#target\u00a0", want: ""},
		{name: "decode percent-encoded plus", raw: "#target%2Bname", want: "target+name"},
		{name: "preserve literal plus", raw: "#target+name", want: "target+name"},
		{name: "decode UTF-8 fragment", raw: "#%E4%B8%AD%E6%96%87", want: "中文"},
		{name: "decode escaped slash", raw: "#a%2Fb", want: "a/b"},
		{name: "reject empty fragment", raw: "#", want: ""},
		{name: "reject external document", raw: "other.svg#target", want: ""},
		{name: "reject absolute external URI", raw: "https://example.invalid/a.svg#target", want: ""},
		{name: "reject malformed escape", raw: "#target%2", want: ""},
		{name: "reject invalid UTF-8", raw: "#%FF", want: ""},
		{name: "reject CSS url wrapper", raw: "url(#target)", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseSVGLocalFragmentReference(tt.raw); got != tt.want {
				t.Fatalf("parseSVGLocalFragmentReference(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestGradientHrefPercentEncodedFragmentAndMalformedReference(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="sharedé"><stop offset="0" stop-color="red"/></linearGradient>
			<linearGradient id="encoded" href="#shared%C3%A9"/>
			<linearGradient id="malformed" href="#shared%2Gtarget"><stop offset="0" stop-color="blue"/></linearGradient>
		</defs>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	gradients := parseGradients(root)
	if got := gradients["encoded"]; got == nil || len(got.stops) != 1 || got.stops[0].col.R < 240 {
		t.Fatalf("percent-encoded same-document Gradient href did not resolve: %#v", got)
	}
	if got := gradients["malformed"]; got == nil || len(got.stops) != 1 || got.stops[0].col.B < 240 {
		t.Fatalf("malformed fragment should be ignored while retaining own Gradient stops: %#v", got)
	}
}


// L561: CSS url() resource references used by ClipPath, Mask, Marker, and
// filters share strict local-fragment decoding without accepting document
// URLs or malformed percent escapes.
func TestSVGURLFragmentReferenceGrammar(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "percent-encoded UTF-8", raw: "url(#target%C3%A9)", want: "targeté"},
		{name: "quoted local fragment", raw: `url("#target")`, want: "target"},
		{name: "trim CSS whitespace around function", raw: " \turl(#target)\n", want: "target"},
		{name: "reject NBSP before function", raw: "\u00a0url(#target)", want: ""},
		{name: "reject NBSP after function", raw: "url(#target)\u00a0", want: ""},
		{name: "preserve quoted fragment NBSP", raw: `url("#target ")`, want: "target "},
		{name: "literal plus is preserved", raw: "url(#target+name)", want: "target+name"},
		{name: "reject external document", raw: "url(other.svg#target)", want: ""},
		{name: "reject malformed escape", raw: "url(#target%2G)", want: ""},
		{name: "reject non-fragment URL", raw: "url(data:image/png;base64,AA==)", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseGradientReference(tt.raw); got != tt.want {
				t.Fatalf("parseGradientReference(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}


func TestGradientHrefOverDepthRootDoesNotPoisonValidSubchain(t *testing.T) {
	root := buildGradientHrefChain(maxSVGReferenceDepth + 1)
	gradients := parseGradients(root)
	if gradients["gradient-0"] != nil {
		t.Fatalf("over-depth root gradient should not resolve")
	}
	// The terminal definition is independently addressable. Resolving the
	// over-depth root must unwind its visiting path so a later root can resolve.
	terminalID := fmt.Sprintf("gradient-%d", maxSVGReferenceDepth)
	terminal := gradients[terminalID]
	if terminal == nil || len(terminal.stops) != 2 {
		t.Fatalf("terminal gradient should resolve independently after rejected ancestor: %#v", terminal)
	}
	middleID := fmt.Sprintf("gradient-%d", maxSVGReferenceDepth-1)
	middle := gradients[middleID]
	if middle == nil || len(middle.stops) != 2 {
		t.Fatalf("last in-range gradient should inherit from terminal definition: %#v", middle)
	}
}

// L605: CSS custom-property expansion stops at its recursion boundary and
// falls back at the consuming stop rather than poisoning sibling gradients.
func TestGradientCustomPropertyExpansionDepthBoundary(t *testing.T) {
	makeMarkup := func(chainLength int) string {
		var declarations strings.Builder
		for i := 0; i < chainLength; i++ {
			name := fmt.Sprintf("--depth-%d", i)
			value := "color(srgb 0.12345 0.23456 0.34567 / 0.78)"
			if i+1 < chainLength {
				value = fmt.Sprintf("var(--depth-%d)", i+1)
			}
			fmt.Fprintf(&declarations, "%s: %s;", name, value)
		}
		return `<svg xmlns="http://www.w3.org/2000/svg"><defs>
		<linearGradient id="boundary" style="` + declarations.String() + `">
		<stop offset="0" stop-color="var(--depth-0, color(srgb 0.76543 0.65432 0.54321 / 0.67))"/>
		<stop offset="1" stop-color="black"/>
		</linearGradient>
		<linearGradient id="independent"><stop offset="0" stop-color="color(srgb 0.31415 0.27182 0.16180 / 0.618)"/><stop offset="1" stop-color="black"/></linearGradient>
		</defs></svg>`
	}
	for _, fixture := range []struct {
		name string
		chainLength int
		want [4]float64
	}{
		{name: "at recursion limit", chainLength: 33, want: [4]float64{0.12345, 0.23456, 0.34567, 0.78}},
		{name: "one beyond recursion limit uses fallback", chainLength: 34, want: [4]float64{0.76543, 0.65432, 0.54321, 0.67}},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(makeMarkup(fixture.chainLength)))
			if err != nil { t.Fatal(err) }
			gradients := parseGradients(root)
			for id, want := range map[string][4]float64{"boundary": fixture.want, "independent": {0.31415, 0.27182, 0.16180, 0.618}} {
				g := gradients[id]
				if g == nil || len(g.stops) != 2 { t.Fatalf("gradient %q = %#v", id, g) }
				got := gradientStopRGBA(g.stops[0])
				for channel := range want {
					if math.Abs(got[channel]-want[channel]) > 1e-12 {
						t.Fatalf("gradient %q channel %d = %.15f, want %.15f", id, channel, got[channel], want[channel])
					}
				}
			}
		})
	}
}

// L609: href templates must not inherit from a Gradient whose ID is shadowed
// by a later element of another type in the same document.
func TestGradientHrefTemplateRespectsFinalShadowingID(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<linearGradient id="base-gradient"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
			<linearGradient id="derived-gradient" href="#base-gradient"/>
		</defs>
		<rect id="base-gradient" x="0" y="0" width="1" height="1" fill="none"/>
		<rect x="0" y="0" width="8" height="8" fill="url(#derived-gradient) red"/>
		<linearGradient id="independent-gradient"><stop offset="0" stop-color="green"/><stop offset="1" stop-color="green"/></linearGradient>
		<rect x="8" y="0" width="8" height="8" fill="url(#independent-gradient)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("render shadowed Gradient href template: %v", err) }
	if got := img.RGBAAt(4, 4); got.R < 240 || got.G > 20 || got.A < 240 {
		t.Fatalf("derived Gradient inherited a shadowed href target instead of red fallback: %#v", got)
	}
	if got := img.RGBAAt(12, 4); got.G < 240 || got.A < 240 {
		t.Fatalf("independent Gradient was affected by shadowed href target: %#v", got)
	}
}

// L610: nested viewport Gradient scopes must honor the document's final ID
// map too; a later non-Gradient duplicate must shadow the earlier local paint
// server rather than letting the nested scope resurrect it.
func TestNestedSVGGradientScopeHonorsFinalShadowingID(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<linearGradient id="independent"><stop offset="0" stop-color="lime"/><stop offset="1" stop-color="lime"/></linearGradient>
		</defs>
		<svg x="0" y="0" width="8" height="8" viewBox="0 0 8 8">
			<defs>
				<linearGradient id="nested-shadow"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></linearGradient>
			</defs>
			<rect id="nested-shadow" x="0" y="0" width="1" height="1" fill="none"/>
			<rect x="0" y="0" width="8" height="8" fill="url(#nested-shadow) red"/>
		</svg>
		<rect x="8" y="0" width="8" height="8" fill="url(#independent)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("render nested Gradient with shadowed ID: %v", err) }
	if got := img.RGBAAt(4, 4); got.R < 240 || got.G > 20 || got.A < 240 {
		t.Fatalf("nested scope resurrected shadowed Gradient instead of red fallback: %#v", got)
	}
	if got := img.RGBAAt(12, 4); got.G < 240 || got.A < 240 {
		t.Fatalf("independent outer Gradient was affected by nested duplicate ID: %#v", got)
	}
}

// L611: duplicate IDs that resolve to a different Gradient kind must select
// the final target as the href template, preserving cross-type stop sharing.
func TestGradientHrefUsesFinalCrossTypeDuplicateIDTarget(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="shared-template"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="red"/></linearGradient>
			<radialGradient id="shared-template"><stop offset="0" stop-color="blue"/><stop offset="1" stop-color="blue"/></radialGradient>
			<linearGradient id="derived" href="#shared-template"/>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	ids := make(map[string]*svgNode)
	var collect func(*svgNode)
	collect = func(n *svgNode) {
		if id := n.attrs["id"]; id != "" { ids[id] = n }
		for _, child := range n.children { collect(child) }
	}
	collect(root)
	gradients := parseGradientsWithViewportAndIDs(root, 100, 50, ids)
	if gradients["shared-template"] == nil || gradients["shared-template"].kind != "radialGradient" {
		t.Fatalf("final duplicate ID target = %#v, want radialGradient", gradients["shared-template"])
	}
	derived := gradients["derived"]
	if derived == nil || len(derived.stops) != 2 {
		t.Fatalf("derived cross-type Gradient did not inherit final target stops: %#v", derived)
	}
	if derived.stops[0].col.B < 240 || derived.stops[0].col.R > 20 {
		t.Fatalf("derived Gradient inherited earlier shadowed stops instead of final radial target: %#v", derived.stops[0].col)
	}
}


func TestCSSCustomPropertyIgnoresNonCSSXMLAttribute(t *testing.T) {
	n := &svgNode{attrs: map[string]string{"--paint": "url(#not-a-css-declaration)"}}
	if value, ok := cssCustomPropertyValue(n, "--paint"); ok {
		t.Fatalf("XML attribute unexpectedly declared CSS custom property: %q", value)
	}
	n.attrs["style"] = "--paint: url(#from-style)"
	if value, ok := cssCustomPropertyValue(n, "--paint"); !ok || value != "url(#from-style)" {
		t.Fatalf("style attribute custom property = %q, %v; want CSS declaration", value, ok)
	}
}


// L743: stop-color is non-inherited; an invalid winning var() declaration
// computes to its initial black value rather than exposing a presentation hint.
func TestGradientStopColorInvalidAtComputedValueUsesInitialValue(t *testing.T) {
	got := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="red" style="stop-color: var(--missing-stop-color)"/>`)
	want := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="black"/>`)
	if !bytes.Equal(got, want) {
		t.Fatal("invalid winning stop-color var() declaration exposed the presentation attribute instead of using initial black")
	}
}

func TestGradientStopColorVarFallbackRemainsValid(t *testing.T) {
	got := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="red" style="stop-color: var(--missing-stop-color, blue)"/>`)
	want := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="blue"/>`)
	if !bytes.Equal(got, want) {
		t.Fatal("stop-color var() fallback did not resolve to blue")
	}
}


// L744: stop-opacity resolves custom properties before applying its
// non-inherited computed-value and CSS-wide keyword semantics.
func TestGradientStopOpacityCustomPropertyComputedValue(t *testing.T) {
	gotInvalid := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="red" stop-opacity="0.25" style="stop-opacity: var(--missing-opacity)"/>`)
	wantInitial := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="red" stop-opacity="1"/>`)
	if !bytes.Equal(gotInvalid, wantInitial) {
		t.Fatal("invalid stop-opacity var() did not compute to the initial opacity")
	}

	gotFallback := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="red" style="stop-opacity: var(--missing-opacity, 0.25)"/>`)
	wantFallback := renderGradientCurrentColorStop(t, `<stop offset="0" stop-color="red" stop-opacity="0.25"/>`)
	if !bytes.Equal(gotFallback, wantFallback) {
		t.Fatal("stop-opacity var() fallback did not resolve to 0.25")
	}
}


// L745: stop-color substitution happens before currentColor and CSS-wide
// keyword handling; invalid custom-property values use the non-inherited
// initial value rather than exposing the presentation attribute.
func TestGradientStopColorCustomPropertyCurrentColorAndInvalidValue(t *testing.T) {
	tests := []struct {
		name string
		stop string
		want string
	}{
		{
			name: "var resolves to currentColor",
			stop: `<stop offset="0" stop-color="red" style="--stop-paint: currentColor; stop-color: var(--stop-paint)"/>`,
			want: `<stop offset="0" stop-color="#8040c0"/>`,
		},
		{
			name: "var fallback resolves to currentColor",
			stop: `<stop offset="0" stop-color="red" style="stop-color: var(--missing-stop, currentColor)"/>`,
			want: `<stop offset="0" stop-color="#8040c0"/>`,
		},
		{
			name: "invalid winning declaration uses initial black",
			stop: `<stop offset="0" stop-color="red" style="stop-color: var(--missing-stop)"/>`,
			want: `<stop offset="0" stop-color="black"/>`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := renderGradientCurrentColorStop(t, tc.stop)
			want := renderGradientCurrentColorStop(t, tc.want)
			if !bytes.Equal(got, want) {
				t.Fatalf("gradient stop raster differs from expected computed stop color")
			}
		})
	}
}


// L751: gradientTransform is the SVG 2 presentation-attribute spelling of
// CSS transform. Verify var() substitution and CSS-wide computed values,
// including the interaction with href-template inheritance.
func TestGradientTransformCustomPropertyAndTemplateComputedValues(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs style="transform: translate(7px, 0px)">
			<linearGradient id="base" gradientTransform="translate(4px, 0px)">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<linearGradient id="template" href="#base"/>
			<linearGradient id="variable" href="#base" style="--shift: translate(2px, 0px); transform: var(--shift)"/>
			<linearGradient id="initial" href="#base" style="transform: var(--missing-initial, initial)"/>
			<linearGradient id="unset" href="#base" style="transform: var(--missing-unset, unset)"/>
			<linearGradient id="inherit" href="#base" style="transform: var(--missing-inherit, inherit)"/>
			<linearGradient id="invalid" href="#base" style="transform: var(--missing-transform)"/>
		</defs>
	</svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	gradients := parseGradients(root)
	want := map[string]float64{
		"base": 4, "template": 4, "variable": 2,
		"initial": 0, "unset": 0, "inherit": 7, "invalid": 0,
	}
	for id, translateX := range want {
		t.Run(id, func(t *testing.T) {
			g := gradients[id]
			if g == nil { t.Fatalf("gradient %q was not resolved", id) }
			if math.Abs(g.transform.e-translateX) > 1e-9 || math.Abs(g.transform.f) > 1e-9 {
				t.Fatalf("gradient transform translation = (%v,%v), want (%v,0)", g.transform.e, g.transform.f, translateX)
			}
		})
	}
}


// L752: gradientUnits and spreadMethod are SVG resource attributes, not CSS
// properties. Their valid local values override href templates; absent values
// inherit, while explicitly invalid values fall back to their initial values.
func TestGradientResourceAttributeValuesAndTemplateInheritance(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="base" gradientUnits="userSpaceOnUse" spreadMethod="repeat">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<linearGradient id="inherited" href="#base"/>
			<linearGradient id="valid" href="#base" gradientUnits="objectBoundingBox" spreadMethod="reflect"/>
			<linearGradient id="invalid" href="#base" gradientUnits="not-a-units-value" spreadMethod="mirror"/>
			<linearGradient id="default-units" gradientUnits="invalid"/>
			<linearGradient id="default-spread" spreadMethod="invalid"/>
		</defs>
	</svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	gradients := parseGradients(root)
	want := map[string]struct{ units, spread string }{
		"base": {"userSpaceOnUse", "repeat"},
		"inherited": {"userSpaceOnUse", "repeat"},
		"valid": {"objectBoundingBox", "reflect"},
		"invalid": {"objectBoundingBox", "pad"},
		"default-units": {"objectBoundingBox", "pad"},
		"default-spread": {"objectBoundingBox", "pad"},
	}
	for id, expected := range want {
		t.Run(id, func(t *testing.T) {
			g := gradients[id]
			if g == nil { t.Fatalf("gradient %q was not resolved", id) }
			if g.units != expected.units || g.spread != expected.spread {
				t.Fatalf("units/spread = %q/%q, want %q/%q", g.units, g.spread, expected.units, expected.spread)
			}
		})
	}
}


// L753: href-inherited Gradient stop children behave as a paint-server shadow
// tree. The template's stop declarations are cloned into the derived gradient,
// so inherited color and custom-property fallback resolve against each host.
func TestGradientTemplateStopsRecomputeInDerivedHostStyle(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="10">
		<defs>
			<linearGradient id="base" color="#ff0000">
				<stop offset="0" stop-color="currentColor" stop-opacity="var(--opacity, 0.5)"/>
				<stop offset="1" stop-color="var(--paint, currentColor)" stop-opacity="var(--opacity, 0.5)"/>
			</linearGradient>
			<linearGradient id="middle" href="#base" color="#00ff00"
				style="--paint: currentColor; --opacity: 0.5"/>
			<linearGradient id="derived" href="#middle" color="#0000ff"
				style="--paint: var(--derived-paint, currentColor); --derived-paint: currentColor; --opacity: 0.5"/>
		</defs>
		<rect x="0" y="0" width="10" height="10" fill="url(#base)"/>
		<rect x="10" y="0" width="10" height="10" fill="url(#middle)"/>
		<rect x="20" y="0" width="10" height="10" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 30, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, tc := range []struct {
		name string
		x int
		want color.NRGBA
	}{
		{name:"base definition context", x:5, want:color.NRGBA{R:255, A:128}},
		{name:"first template host", x:15, want:color.NRGBA{G:255, A:128}},
		{name:"nested template host", x:25, want:color.NRGBA{B:255, A:128}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := color.NRGBAModel.Convert(img.At(tc.x, 5)).(color.NRGBA)
			if got != tc.want { t.Fatalf("template stop pixel = %#v, want %#v", got, tc.want) }
		})
	}
}


// L753: stop-color is non-inherited. CSS unset therefore selects its initial
// black value even when an ancestor gradient carries a stop-color declaration.
func TestGradientStopColorUnsetUsesInitialInsteadOfGradientAncestor(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs><linearGradient id="g" stop-color="red">
			<stop offset="0" stop-color="unset"/>
		</linearGradient></defs>
	</svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 1 { t.Fatalf("gradient stops = %#v", g) }
	if got := g.stops[0].col; got.R != 0 || got.G != 0 || got.B != 0 || got.A != 255 {
		t.Fatalf("stop-color: unset = %#v, want opaque black initial value", got)
	}
}


// L1286: conditional attributes on a referenced gradient resource root do
// not suppress its paint operation; the gradient's stop list remains usable.
func TestGradientConditionalAttributesDoNotDisableReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4"
		viewBox="0 0 16 4">
		<defs>
			<linearGradient id="conditional-gradient" x1="0" y1="0" x2="1" y2="0"
				requiredFeatures="urn:renderer:unsupported"
				requiredExtensions="urn:renderer:unsupported" systemLanguage="fr">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
		</defs>
		<rect width="16" height="4" fill="url(#conditional-gradient)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 4, Languages: []string{"en"}})
	if err != nil {
		t.Fatalf("Render(conditional gradient resource root): %v", err)
	}
	left, right := img.RGBAAt(1, 2), img.RGBAAt(14, 2)
	if left.R <= left.B || left.A < 240 {
		t.Errorf("gradient start = %#v, want opaque red-dominant color", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Errorf("gradient end = %#v, want opaque blue-dominant color", right)
	}
}


// L1286: radial gradients share the referenced-resource root exception with
// linear gradients; conditional attributes on the root do not disable paint.
func TestRadialGradientConditionalAttributesDoNotDisableReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4"
		viewBox="0 0 16 4">
		<defs>
			<radialGradient id="conditional-radial" cx="0.5" cy="0.5" r="0.5"
				requiredFeatures="urn:renderer:unsupported"
				requiredExtensions="urn:renderer:unsupported" systemLanguage="fr">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</radialGradient>
		</defs>
		<rect width="16" height="4" fill="url(#conditional-radial)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 4, Languages: []string{"en"}})
	if err != nil {
		t.Fatalf("Render(conditional radialGradient resource root): %v", err)
	}
	center, edge := img.RGBAAt(8, 2), img.RGBAAt(0, 2)
	if center.R <= center.B || center.A < 240 {
		t.Errorf("radial gradient center = %#v, want opaque red-dominant color", center)
	}
	if edge.B <= edge.R || edge.A < 240 {
		t.Errorf("radial gradient edge = %#v, want opaque blue-dominant color", edge)
	}
}


// L1736: SVG 2 href takes precedence over legacy xlink:href for gradients.
// A present-but-empty href is not absence and must not activate legacy fallback.
func TestGradientHrefPrecedenceOverXLinkHref(t *testing.T) {
	const doc = `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">
	<defs>
		<linearGradient id="base" x1="0" y1="0" x2="1" y2="0">
			<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
		</linearGradient>
		<linearGradient id="modern" href="#base" xlink:href="#missing"/>
		<linearGradient id="legacy" xlink:href="#base"/>
		<linearGradient id="empty-modern" href="" xlink:href="#base"/>
	</defs></svg>`
	root, err := parseSVG(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("parse SVG: %v", err)
	}
	gradients := parseGradients(root)

	if got := gradients["modern"]; got == nil || len(got.stops) != 2 {
		t.Fatalf("SVG 2 href did not take precedence over xlink:href: gradient=%#v", got)
	}
	if got := gradients["legacy"]; got == nil || len(got.stops) != 2 {
		t.Fatalf("legacy xlink:href fallback failed when href is absent: gradient=%#v", got)
	}
	if got := gradients["empty-modern"]; got == nil || len(got.stops) != 0 {
		t.Fatalf("present empty href incorrectly activated xlink:href fallback: gradient=%#v", got)
	}
}


// L1737: gradients inside a referenced Use subtree compute inherited
// currentColor from the Use host, not from the original definition ancestry.
func TestGradientCurrentColorUsesNestedUseInstanceStyle(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="8" viewBox="0 0 20 8">
		<defs>
			<g id="shape">
				<linearGradient id="instance-paint">
					<stop offset="0" stop-color="currentColor"/>
					<stop offset="1" stop-color="currentColor"/>
				</linearGradient>
				<rect width="10" height="8" fill="url(#instance-paint)"/>
			</g>
		</defs>
		<use href="#shape" x="0" color="#ff0000"/>
		<use href="#shape" x="10" color="#0000ff"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 8})
	if err != nil {
		t.Fatalf("Render(gradient in Use instance): %v", err)
	}
	for _, tc := range []struct {
		name string
		x int
		want color.NRGBA
	}{
		{name: "first Use host", x: 4, want: color.NRGBA{R: 255, A: 255}},
		{name: "second Use host", x: 15, want: color.NRGBA{B: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := color.NRGBAModel.Convert(img.At(tc.x, 4)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("gradient stop color in Use instance = %#v, want %#v", got, tc.want)
			}
		})
	}
}


// L1738: custom properties declared on distinct Use hosts remain scoped to
// their own referenced gradient instances, alongside inherited currentColor.
func TestGradientCustomPropertiesAreIsolatedAcrossUseInstances(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="8" viewBox="0 0 20 8">
		<defs>
			<g id="custom-shape">
				<linearGradient id="custom-instance-paint">
					<stop offset="0" stop-color="var(--instance-paint)"/>
					<stop offset="1" stop-color="var(--instance-paint)"/>
				</linearGradient>
				<rect width="10" height="8" fill="url(#custom-instance-paint)"/>
			</g>
		</defs>
		<use href="#custom-shape" x="0" style="--instance-paint: #ff0000"/>
		<use href="#custom-shape" x="10" style="--instance-paint: #0000ff"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 8})
	if err != nil {
		t.Fatalf("Render(gradient custom properties in Use instances): %v", err)
	}
	for _, tc := range []struct {
		name string
		x int
		want color.NRGBA
	}{
		{name: "first Use custom property", x: 4, want: color.NRGBA{R: 255, A: 255}},
		{name: "second Use custom property", x: 15, want: color.NRGBA{B: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := color.NRGBAModel.Convert(img.At(tc.x, 4)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("gradient stop color in Use instance = %#v, want %#v", got, tc.want)
			}
		})
	}
}


// L1739: custom properties inherited by a nested Use host remain bound to
// the outer Use instance when the nested instance renders its referenced paint.
func TestGradientCustomPropertyFlowsThroughNestedUseInstances(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="8" viewBox="0 0 20 8">
		<defs>
			<g id="paint-leaf">
				<linearGradient id="nested-instance-paint">
					<stop offset="0" stop-color="var(--instance-paint)"/>
					<stop offset="1" stop-color="var(--instance-paint)"/>
				</linearGradient>
				<rect width="10" height="8" fill="url(#nested-instance-paint)"/>
			</g>
			<g id="paint-wrapper">
				<use href="#paint-leaf"/>
			</g>
		</defs>
		<use href="#paint-wrapper" x="0" style="--instance-paint: #ff0000"/>
		<use href="#paint-wrapper" x="10" style="--instance-paint: #0000ff"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 8})
	if err != nil {
		t.Fatalf("Render(gradient custom property through nested Use): %v", err)
	}
	for _, tc := range []struct {
		name string
		x int
		want color.NRGBA
	}{
		{name: "nested instance inherits first outer host", x: 4, want: color.NRGBA{R: 255, A: 255}},
		{name: "nested instance inherits second outer host", x: 15, want: color.NRGBA{B: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := color.NRGBAModel.Convert(img.At(tc.x, 4)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("nested gradient stop color = %#v, want %#v", got, tc.want)
			}
		})
	}
}


// L1740: stops inherited through a gradient href chain resolve custom
// properties in the consuming Use instance rather than the template's source scope.
func TestGradientHrefInheritedStopsUseConsumingNestedUseScope(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="8" viewBox="0 0 20 8">
		<defs>
			<linearGradient id="template-paint">
				<stop offset="0" stop-color="var(--instance-paint, #00ff00)"/>
				<stop offset="1" stop-color="var(--instance-paint, #00ff00)"/>
			</linearGradient>
			<linearGradient id="derived-paint" href="#template-paint"/>
			<g id="href-leaf">
				<rect width="10" height="8" fill="url(#derived-paint)"/>
			</g>
			<g id="href-wrapper">
				<use href="#href-leaf"/>
			</g>
		</defs>
		<use href="#href-wrapper" x="0" style="--instance-paint: #ff0000"/>
		<use href="#href-wrapper" x="10" style="--instance-paint: #0000ff"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 8})
	if err != nil {
		t.Fatalf("Render(inherited gradient stops in nested Use scope): %v", err)
	}
	for _, tc := range []struct {
		name string
		x int
		want color.NRGBA
	}{
		{name: "first inherited template stop", x: 4, want: color.NRGBA{R: 255, A: 255}},
		{name: "second inherited template stop", x: 15, want: color.NRGBA{B: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := color.NRGBAModel.Convert(img.At(tc.x, 4)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("href-inherited gradient stop color = %#v, want %#v", got, tc.want)
			}
		})
	}
}


// L1741: a custom property declared on the inner Use host overrides the
// inherited value from each outer Use host for href-inherited gradient stops.
func TestGradientHrefInheritedStopNestedUseHostOverridesOuterProperty(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="8" viewBox="0 0 20 8">
		<defs>
			<linearGradient id="override-template">
				<stop offset="0" stop-color="var(--instance-paint, #000000)"/>
				<stop offset="1" stop-color="var(--instance-paint, #000000)"/>
			</linearGradient>
			<linearGradient id="override-derived" href="#override-template"/>
			<g id="override-leaf">
				<rect width="10" height="8" fill="url(#override-derived)"/>
			</g>
			<g id="override-wrapper">
				<use href="#override-leaf" style="--instance-paint: #00ff00"/>
			</g>
		</defs>
		<use href="#override-wrapper" x="0" style="--instance-paint: #ff0000"/>
		<use href="#override-wrapper" x="10" style="--instance-paint: #0000ff"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 8})
	if err != nil {
		t.Fatalf("Render(inner Use custom-property override): %v", err)
	}
	for _, x := range []int{4, 15} {
		got := color.NRGBAModel.Convert(img.At(x, 4)).(color.NRGBA)
		want := color.NRGBA{G: 255, A: 255}
		if got != want {
			t.Errorf("inner Use override at x=%d = %#v, want %#v", x, got, want)
		}
	}
}


// L1742: nested var() fallbacks inside an inherited gradient stop resolve
// against each consuming nested Use instance's custom-property environment.
func TestGradientHrefInheritedStopNestedVarFallbackUsesInstanceScope(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="8" viewBox="0 0 20 8">
		<defs>
			<linearGradient id="fallback-template">
				<stop offset="0" stop-color="var(--instance-paint)"/>
				<stop offset="1" stop-color="var(--instance-paint)"/>
			</linearGradient>
			<linearGradient id="fallback-derived" href="#fallback-template"/>
			<g id="fallback-leaf">
				<rect width="10" height="8" fill="url(#fallback-derived)"/>
			</g>
			<g id="fallback-wrapper">
				<use href="#fallback-leaf"/>
			</g>
		</defs>
		<use href="#fallback-wrapper" x="0" style="--instance-paint: var(--missing-paint, var(--inner-paint, #000000)); --inner-paint: #ff0000"/>
		<use href="#fallback-wrapper" x="10" style="--instance-paint: var(--missing-paint, var(--inner-paint, #000000)); --inner-paint: #0000ff"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 8})
	if err != nil {
		t.Fatalf("Render(nested var fallback in href-inherited stop): %v", err)
	}
	for _, tc := range []struct {
		name string
		x int
		want color.NRGBA
	}{
		{name: "first instance nested fallback", x: 4, want: color.NRGBA{R: 255, A: 255}},
		{name: "second instance nested fallback", x: 15, want: color.NRGBA{B: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := color.NRGBAModel.Convert(img.At(tc.x, 4)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("nested fallback gradient stop = %#v, want %#v", got, tc.want)
			}
		})
	}
}


// L1743: CSS function identifiers may use escapes; an escaped spelling of
// var() must still substitute the custom property at computed-value time.
func TestGradientStopRecognizesEscapedVarFunctionIdentifier(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<linearGradient id="escaped-var">
				<stop offset="0" stop-color="v\\61 r(--paint)"/>
				<stop offset="1" stop-color="v\\61 r(--paint)"/>
			</linearGradient>
		</defs>
		<rect width="8" height="8" fill="url(#escaped-var)" style="--paint: #ff0000"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render(escaped var() function identifier): %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	want := color.NRGBA{R: 255, A: 255}
	if got != want {
		t.Fatalf("escaped var() gradient stop color = %#v, want %#v", got, want)
	}
}


// L1744: CSS comments are ignored while locating var() arguments and
// substituting custom-property values, but comment-like text inside strings
// remains ordinary string content.
func TestGradientVarCommentsDoNotCorruptArgumentsOrValues(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<linearGradient id="comment-value">
				<stop offset="0" stop-color="var(--paint)"/>
				<stop offset="1" stop-color="var(--paint)"/>
			</linearGradient>
			<linearGradient id="comment-fallback">
				<stop offset="0" stop-color="var(--missing, /* ) , var(--ignored) */ #0000ff)"/>
				<stop offset="1" stop-color="var(--missing, /* ) , var(--ignored) */ #0000ff)"/>
			</linearGradient>
		</defs>
		<rect x="0" y="0" width="8" height="8" fill="url(#comment-value)" style="--paint: #ff0000/* trailing comment */"/>
		<rect x="8" y="0" width="8" height="8" fill="url(#comment-fallback)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 8})
	if err != nil {
		t.Fatalf("Render(var() comments): %v", err)
	}
	cases := []struct {
		name string
		x int
		want color.NRGBA
	}{
		{name: "comment in custom property value", x: 4, want: color.NRGBA{R: 255, A: 255}},
		{name: "parentheses and comma inside fallback comment", x: 12, want: color.NRGBA{B: 255, A: 255}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := color.NRGBAModel.Convert(img.At(tc.x, 4)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("pixel at (%d, 4) = %#v, want %#v", tc.x, got, tc.want)
			}
		})
	}
}


// L1745: var() must be a complete CSS function token, not an identifier suffix.
func TestCSSVarFunctionRequiresIdentifierBoundary(t *testing.T) {
	for _, raw := range []string{"myvar(--paint)", "prefix/**/var(--paint)", "-var(--paint)"} {
		got, err := resolveCSSVariables(nil, raw)
		if err != nil { t.Fatalf("resolveCSSVariables(%q) error = %v", raw, err) }
		if got != raw { t.Errorf("resolveCSSVariables(%q) = %q, want unchanged input", raw, got) }
	}
}


// L1746: CSS component-value blocks shield fallback commas and delimiters.
func TestCSSVarBalancedComponentValueBlocks(t *testing.T) {
	for _, tc := range []struct { name, raw, want string }{
		{"square block comma", "var(--missing, [a,b])", "[a,b]"},
		{"curly block comma", "var(--missing, {a,b})", "{a,b}"},
		{"nested mixed blocks", "var(--missing, fn([a,b], {c,d}))", "fn([a,b], {c,d})"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open, ok := cssVarFunctionTokenAt(tc.raw, 0)
			if !ok { t.Fatal("var() function token not recognized") }
			close, ok := cssVarFunctionEnd(tc.raw, open)
			if !ok || close != len(tc.raw)-1 { t.Fatalf("function end = %d, %v", close, ok) }
			name, fallback, hasFallback, valid := cssVarArguments(tc.raw[open+1:close])
			if !valid || name != "--missing" || !hasFallback || fallback != tc.want {
				t.Fatalf("arguments = (%q, %q, %v, %v), want (--missing, %q, true, true)", name, fallback, hasFallback, valid, tc.want)
			}
		})
	}
}

func TestCSSVarClosingParenInsideComponentBlockDoesNotEndFunction(t *testing.T) {
	raw := "var(--missing, [a)b])"
	open, ok := cssVarFunctionTokenAt(raw, 0)
	if !ok { t.Fatal("var() function token not recognized") }
	close, ok := cssVarFunctionEnd(raw, open)
	if !ok || close != len(raw)-1 { t.Fatalf("function end = %d, %v; want %d, true", close, ok, len(raw)-1) }
	_, fallback, hasFallback, valid := cssVarArguments(raw[open+1:close])
	if !valid || !hasFallback || fallback != "[a)b]" { t.Fatalf("fallback = %q, %v, %v", fallback, hasFallback, valid) }
}


// L1747: fallbacks inside a cyclic custom-property dependency graph do not
// make the participating custom properties valid.
func TestCSSVarCycleFallbackDoesNotBreakDependencyCycle(t *testing.T) {
	n := &svgNode{attrs: map[string]string{
		"style": "--cycle-a: var(--cycle-b, 10px); --cycle-b: var(--cycle-a, 20px)",
	}}
	got, err := resolveCSSVariables(n, "var(--cycle-a, 30px)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "30px" { t.Fatalf("resolved value = %q, want use-site fallback 30px", got) }
}

func TestCSSVarCycleInFallbackDependencyInvalidatesProperty(t *testing.T) {
	n := &svgNode{attrs: map[string]string{
		"style": "--cycle: var(--cycle, 10px); --dependent: var(--missing, var(--cycle, 20px)); --stable: var(--missing, var(--cycle, 40px))",
	}}
	for _, tc := range []struct{ raw, want string }{
		{"var(--dependent, 30px)", "30px"},
		{"var(--stable, 50px)", "50px"},
	} {
		got, err := resolveCSSVariables(n, tc.raw)
		if err != nil { t.Fatalf("resolveCSSVariables(%q) error = %v", tc.raw, err) }
		if got != tc.want { t.Errorf("resolveCSSVariables(%q) = %q, want %q", tc.raw, got, tc.want) }
	}
}

func TestCSSVarAcyclicFallbackDependencyRemainsValid(t *testing.T) {
	n := &svgNode{attrs: map[string]string{
		"style": "--paint: var(--missing, #123456); --alias: var(--paint)",
	}}
	got, err := resolveCSSVariables(n, "var(--alias, #abcdef)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "#123456" { t.Fatalf("resolved value = %q, want #123456", got) }
}


func TestCSSVarDependencyCycleBeyondGraphDepthLimitIsInvalid(t *testing.T) {
	var declarations strings.Builder
	const count = 70
	for i := 0; i < count; i++ {
		next := (i + 1) % count
		fmt.Fprintf(&declarations, "--deep-%d: var(--deep-%d);", i, next)
	}
	n := &svgNode{attrs: map[string]string{"style": declarations.String()}}
	got, err := resolveCSSVariables(n, "var(--deep-0, 42px)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "42px" { t.Fatalf("resolved value = %q, want fallback 42px for over-depth cycle", got) }
}


func TestCSSCustomPropertyInheritedValueKeepsDefinitionScope(t *testing.T) {
	parent := &svgNode{attrs: map[string]string{
		"style": "--inherited-paint: var(--descendant-paint, #123456)",
	}}
	child := &svgNode{parent: parent, attrs: map[string]string{
		"style": "--descendant-paint: #abcdef",
	}}
	got, err := resolveCSSVariables(child, "var(--inherited-paint, #ff0000)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "#123456" {
		t.Fatalf("inherited custom property resolved in descendant scope: got %q, want parent-computed #123456", got)
	}
}


// L1748: CSS-wide keywords on custom properties preserve inheritance
// semantics and expose the guaranteed-invalid value where appropriate.
func TestCSSCustomPropertyWideKeywordSemantics(t *testing.T) {
	for _, tc := range []struct {
		name, declaration, want string
	}{
		{"inherit", "inherit", "#123456"},
		{"unset inherits", "unset", "#123456"},
		{"initial is invalid", "initial", "fallback"},
		{"revert inherits without lower origins", "revert", "#123456"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := &svgNode{attrs: map[string]string{"style": "--tone: #123456"}}
			child := &svgNode{parent: parent, attrs: map[string]string{"style": "--tone: " + tc.declaration}}
			got, err := resolveCSSVariables(child, "var(--tone, fallback)")
			if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
			if got != tc.want { t.Fatalf("resolved value = %q, want %q", got, tc.want) }
		})
	}
}

func TestCSSCustomPropertyUnsetWithoutInheritedValueUsesFallback(t *testing.T) {
	n := &svgNode{attrs: map[string]string{"style": "--tone: unset"}}
	got, err := resolveCSSVariables(n, "var(--tone, fallback)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "fallback" { t.Fatalf("resolved value = %q, want fallback", got) }
}


func TestCSSCustomPropertyRevertLayerUsesPreviousLayer(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@layer base { rect { --tone: #123456; } } @layer override { rect { --tone: revert-layer; } }", parent: root}
	target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
	root.children = []*svgNode{style, target}
	got, err := resolveCSSVariables(target, "var(--tone, fallback)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "#123456" { t.Fatalf("resolved value = %q, want previous layer #123456", got) }
}


func TestCSSCustomPropertyRevertLayerInNestedLayers(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@layer components { @layer base { rect { --tone: #234567; } } @layer theme { rect { --tone: revert-layer; } } }", parent: root}
	target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
	root.children = []*svgNode{style, target}
	got, err := resolveCSSVariables(target, "var(--tone, fallback)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "#234567" { t.Fatalf("resolved value = %q, want nested base layer #234567", got) }
}

func TestCSSCustomPropertyImportantRevertLayerUsesReverseLayerOrder(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@layer override { rect { --tone: revert-layer !important; } } @layer base { rect { --tone: #345678 !important; } }", parent: root}
	target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
	root.children = []*svgNode{style, target}
	got, err := resolveCSSVariables(target, "var(--tone, fallback)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "#345678" { t.Fatalf("resolved value = %q, want earlier important layer #345678", got) }
}


// A revert-layer in the style attribute only rolls back the style attribute
// itself (CSSWG #6743), so the highest-priority stylesheet declaration wins.
func TestCSSCustomPropertyInlineRevertLayerRevertsOnlyStyleAttribute(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@layer base { rect { --tone: #123456; } } @layer theme { rect { --tone: #234567; } } rect { --tone: #345678; }", parent: root}
	target := &svgNode{name: "rect", attrs: map[string]string{"style": "--tone: revert-layer"}, parent: root}
	root.children = []*svgNode{style, target}
	got, err := resolveCSSVariables(target, "var(--tone, fallback)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "#345678" { t.Fatalf("resolved value = %q, want unlayered stylesheet declaration #345678", got) }
}

func TestCSSCustomPropertyRevertDoesNotExposeLowerAuthorLayer(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@layer base { rect { --tone: #123456; } } rect { --tone: revert; }", parent: root}
	target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
	root.children = []*svgNode{style, target}
	got, err := resolveCSSVariables(target, "var(--tone, fallback)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "fallback" { t.Fatalf("resolved value = %q, want fallback because author revert does not reveal a lower author layer", got) }
}

func TestCSSCustomPropertyRevertLayerAcrossAnonymousLayers(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@layer { rect { --tone: #456789; } } @layer { rect { --tone: revert-layer; } }", parent: root}
	target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
	root.children = []*svgNode{style, target}
	got, err := resolveCSSVariables(target, "var(--tone, fallback)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "#456789" { t.Fatalf("resolved value = %q, want prior anonymous layer #456789", got) }
}


func TestCSSVarFallbackDependencyCreatesCycleEvenWhenPrimaryExists(t *testing.T) {
	n := &svgNode{attrs: map[string]string{
		"style": "--primary: #123456; --self: var(--primary, var(--self))",
	}}
	got, err := resolveCSSVariables(n, "var(--self, #abcdef)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "#abcdef" {
		t.Fatalf("resolved value = %q, want use-site fallback #abcdef because fallback reference participates in dependency cycle", got)
	}
}

func TestCSSVarUnusedAcyclicFallbackDependencyDoesNotInvalidateProperty(t *testing.T) {
	n := &svgNode{attrs: map[string]string{
		"style": "--primary: #123456; --backup: #abcdef; --paint: var(--primary, var(--backup))",
	}}
	got, err := resolveCSSVariables(n, "var(--paint, #000000)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "#123456" {
		t.Fatalf("resolved value = %q, want primary value #123456 while retaining an acyclic fallback dependency", got)
	}
}


func TestCSSVarMultipleSubstitutionsPreserveNestedFallbackComponents(t *testing.T) {
	n := &svgNode{attrs: map[string]string{
		"style": "--gap: 4px; --color: var(--missing, rgb(12, 34, 56))",
	}}
	got, err := resolveCSSVariables(n, "calc(var(--gap) * 2) solid var(--color)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	want := "calc(4px * 2) solid rgb(12, 34, 56)"
	if got != want { t.Fatalf("resolved value = %q, want %q", got, want) }
}

func TestCSSVarFallbackCommaInsideNestedFunctionIsNotArgumentSeparator(t *testing.T) {
	n := &svgNode{attrs: map[string]string{
		"style": "--paint: var(--missing, color-mix(in srgb, red 25%, blue))",
	}}
	got, err := resolveCSSVariables(n, "var(--paint, black)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	want := "color-mix(in srgb, red 25%, blue)"
	if got != want { t.Fatalf("resolved value = %q, want %q", got, want) }
}


func TestCSSMediaScreenAndAllRulesApplyToSVG(t *testing.T) {
	for _, media := range []string{"screen", "all"} {
		root := &svgNode{name: "svg", attrs: map[string]string{}}
		style := &svgNode{name: "style", text: "@media " + media + " { rect { --media-tone: #123456; } }", parent: root}
		target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
		root.children = []*svgNode{style, target}
		got, err := resolveCSSVariables(target, "var(--media-tone, fallback)")
		if err != nil { t.Fatalf("@media %s: resolveCSSVariables() error = %v", media, err) }
		if got != "#123456" { t.Fatalf("@media %s resolved value = %q, want #123456", media, got) }
	}
}

func TestCSSMediaPrintRuleDoesNotApplyToSVGScreenContext(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@media print { rect { --media-tone: #123456; } }", parent: root}
	target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
	root.children = []*svgNode{style, target}
	got, err := resolveCSSVariables(target, "var(--media-tone, fallback)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "fallback" { t.Fatalf("resolved value = %q, want fallback for print media in screen context", got) }
}

func TestCSSMediaFeatureQueryRemainsInactiveWithoutViewportEnvironment(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@media screen and (min-width: 1px) { rect { --media-tone: #123456; } }", parent: root}
	target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
	root.children = []*svgNode{style, target}
	got, err := resolveCSSVariables(target, "var(--media-tone, fallback)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "fallback" { t.Fatalf("resolved value = %q, want fallback for unevaluated media feature query", got) }
}

func TestCSSMediaRulesPreserveContainingCascadeLayer(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@layer base { @media screen { rect { --media-tone: #123456; } } } @layer theme { rect { --media-tone: #234567; } }", parent: root}
	target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
	root.children = []*svgNode{style, target}
	got, err := resolveCSSVariables(target, "var(--media-tone, fallback)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "#234567" { t.Fatalf("resolved value = %q, want later theme layer #234567", got) }
}


func TestCSSMediaQueryListUsesORSemantics(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  bool
	}{
		{"print, screen", true},
		{"print, all", true},
		{"print, speech", false},
		{"screen, print", true},
	} {
		if got := cssMediaQueryMatchesSVG(tc.query); got != tc.want {
			t.Errorf("cssMediaQueryMatchesSVG(%q) = %v, want %v", tc.query, got, tc.want)
		}
	}
}

func TestCSSMediaQueryModifiers(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  bool
	}{
		{"only screen", true},
		{"only print", false},
		{"not print", true},
		{"not screen", false},
		{"not all", false},
		{"not speech", false},
		{"only", false},
		{"screen and (min-width: 1px)", false},
	} {
		if got := cssMediaQueryMatchesSVG(tc.query); got != tc.want {
			t.Errorf("cssMediaQueryMatchesSVG(%q) = %v, want %v", tc.query, got, tc.want)
		}
	}
}

func TestCSSMediaQueryListAppliesMatchingRuleBody(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@media print, screen { rect { --media-tone: #123456; } }", parent: root}
	target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
	root.children = []*svgNode{style, target}
	got, err := resolveCSSVariables(target, "var(--media-tone, fallback)")
	if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
	if got != "#123456" { t.Fatalf("resolved value = %q, want #123456 from matching list member", got) }
}


// CSS custom-property names are case-sensitive, while escaped identifier
// spellings resolve to the same decoded name as their literal spelling.
func TestCSSCustomPropertyNamesPreserveCaseAndDecodeEscapes(t *testing.T) {
	n := &svgNode{attrs: map[string]string{
		"style": `--Tone: #ff0000; --tone: #0000ff; --caf\e9 : #00ff00`,
	}}
	for _, tc := range []struct {
		name string
		want string
	}{
		{"case-sensitive upper", "var(--Tone)"},
		{"case-sensitive lower", "var(--tone)"},
		{"escaped non-ASCII name", `var(--caf\e9 )`},
		{"case mismatch uses fallback", "var(--TONE, #abcdef)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveCSSVariables(n, tc.want)
			if err != nil { t.Fatalf("resolveCSSVariables() error = %v", err) }
			want := map[string]string{
				"case-sensitive upper": "#ff0000",
				"case-sensitive lower": "#0000ff",
				"escaped non-ASCII name": "#00ff00",
				"case mismatch uses fallback": "#abcdef",
			}[tc.name]
			if got != want { t.Fatalf("resolved value = %q, want %q", got, want) }
		})
	}
}


// CSS hexadecimal escapes consume at most six digits, treat CRLF as one
// optional terminator, and replace NULL, surrogate, and out-of-range scalars.
func TestCSSIdentifierEscapeCodePointBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  string
		want string
		ok   bool
	}{
		{name: "six hex digits", raw: "--x\\000041B", want: "--xAB", ok: true},
		{name: "CRLF terminator", raw: "--x\\41\r\nB", want: "--xAB", ok: true},
		{name: "tab terminator", raw: "--x\\41\tB", want: "--xAB", ok: true},
		{name: "null scalar replacement", raw: "--x\\0y", want: "--x\uFFFDy", ok: true},
		{name: "surrogate replacement", raw: "--x\\d800y", want: "--x\uFFFDy", ok: true},
		{name: "out of range replacement", raw: "--x\\110000y", want: "--x\uFFFDy", ok: true},
		{name: "escaped newline is invalid", raw: "--x\\ny", ok: false},
		{name: "escaped carriage return is invalid", raw: "--x\\ry", ok: false},
		{name: "escaped form feed is invalid", raw: "--x\\\fy", ok: false},
		{name: "trailing backslash is invalid", raw: "--x\\", ok: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := decodeCSSPropertyName(tc.raw)
			if ok != tc.ok { t.Fatalf("decodeCSSPropertyName(%q) valid = %v, want %v (value %q)", tc.raw, ok, tc.ok, got) }
			if ok && got != tc.want { t.Fatalf("decodeCSSPropertyName(%q) = %q, want %q", tc.raw, got, tc.want) }
		})
	}
}

// CSS whitespace is limited to ASCII space, tab, LF, CR, and form feed.
// Non-ASCII whitespace code points remain part of identifier tokens.
func TestCSSCustomPropertyIdentifierPreservesNonASCIIWhitespace(t *testing.T) {
	const nbsp = "\u00a0"
	name := "--tone" + nbsp
	if got, ok := decodeCSSPropertyName(" \t--tone \n"); !ok || got != "--tone" {
		t.Fatalf("ASCII CSS whitespace trimming = %q, valid %v; want --tone, true", got, ok)
	}
	if got, ok := decodeCSSPropertyName(name); !ok || got != name {
		t.Fatalf("non-ASCII identifier suffix = %q, valid %v; want %q, true", got, ok, name)
	}

	n := &svgNode{attrs: map[string]string{"style": name + ": #123456"}}
	got, err := resolveCSSVariables(n, "var("+name+")")
	if err != nil {
		t.Fatalf("resolveCSSVariables() error = %v", err)
	}
	if got != "#123456" {
		t.Fatalf("resolved value = %q, want #123456", got)
	}
}

// CSS selector tokenization must not treat Unicode whitespace as CSS whitespace.
func TestCSSSelectorAndAttributeSelectorPreserveNonASCIIWhitespace(t *testing.T) {
	const nbsp = "\u00a0"
	parts, ok := parseCSSSelector(nbsp + "rect")
	if !ok || len(parts) != 1 || parts[0].compound != nbsp+"rect" {
		t.Fatalf("parseCSSSelector(NBSP+rect) = %#v, %v; want one unchanged identifier", parts, ok)
	}
	ids, classes, types, ok := cssSpecificity(nbsp + "rect")
	if !ok || ids != 0 || classes != 0 || types != 1 {
		t.Fatalf("CSS specificity for NBSP-prefixed type selector = (%d,%d,%d), %v; want (0,0,1), true", ids, classes, types, ok)
	}

	name, op, value, flag, ok := parseCSSAttributeFlags("[data-x=foo" + nbsp + "]")
	if !ok || name != "data-x" || op != "=" || value != "foo"+nbsp || flag != "" {
		t.Fatalf("attribute selector with NBSP in identifier value = (%q,%q,%q,%q), %v", name, op, value, flag, ok)
	}
	if _, _, valid := parseCSSNthExpression("2n+1" + nbsp); valid {
		t.Fatal("non-ASCII whitespace must not be trimmed from an An+B expression")
	}
	if a, b, valid := parseCSSNthExpression("2n + 1"); !valid || a != 2 || b != 1 {
		t.Fatalf("ASCII-spaced An+B expression = (%d,%d), %v; want (2,1), true", a, b, valid)
	}

	node := &svgNode{attrs: map[string]string{"class": "a" + nbsp + "b", "data-x": "foo" + nbsp + "bar"}}
	if matchCSSCompoundWithin(node, ".a", nil) || matchCSSCompoundWithin(node, ".b", nil) {
		t.Fatal("NBSP must not split an SVG class attribute into two class tokens")
	}
	if !matchCSSCompoundWithin(node, ".a" + nbsp + "b", nil) {
		t.Fatal("class identifier containing NBSP should match as one token")
	}
	if matchCSSAttribute(node, "[data-x~=foo]") {
		t.Fatal("NBSP must not split an attribute ~= value into separate tokens")
	}

}

func TestCSSAtRulePreludesUseOnlyCSSWhitespace(t *testing.T) {
	const nbsp = "\u00a0"

	if cssMediaQueryMatchesSVG("screen" + nbsp + "print") {
		t.Fatal("NBSP must not split a media query into separate CSS tokens")
	}
	if !cssMediaQueryMatchesSVG("only\tscreen") {
		t.Fatal("TAB remains valid CSS whitespace in media query modifiers")
	}

	// Isolate identifier tokenization from the @namespace declaration scanner:
	// NBSP is a non-ASCII CSS name code point, not CSS whitespace.
	prefixToken, prefixEnd, prefixOK := cssReadNamespaceToken(nbsp+"svg \"urn:example:svg\"", 0)
	if !prefixOK || prefixToken != nbsp+"svg" {
		t.Fatalf("namespace prefix token = %q, end=%d, ok=%v; want the complete NBSP-prefixed identifier", prefixToken, prefixEnd, prefixOK)
	}
	decodedPrefix, decodedOK := decodeCSSIdentifierToken(prefixToken)
	if !decodedOK || decodedPrefix != nbsp+"svg" {
		t.Fatalf("decoded namespace prefix = %q, ok=%v; want NBSP+svg", decodedPrefix, decodedOK)
	}
	const namespacePrelude = nbsp + "svg \"urn:example:svg\""
	uriStart := cssSkipWhitespace(namespacePrelude, prefixEnd)
	uriToken, uriEnd, uriOK := cssReadNamespaceToken(namespacePrelude, uriStart)
	uri, uriValid := parseCSSNamespaceURI(uriToken)
	if !uriOK || !uriValid || uri != "urn:example:svg" || cssSkipWhitespace(namespacePrelude, uriEnd) != len(namespacePrelude) {
		t.Fatalf("namespace URI tokenization = token %q, end=%d, tokenOK=%v, uri=%q, uriOK=%v; want urn:example:svg", uriToken, uriEnd, uriOK, uri, uriValid)
	}

	namespaces, remaining, ok := parseCSSNamespacePrelude("@namespace" + nbsp + "svg \"urn:example:svg\"; rect{}")
	if !ok {
		t.Fatalf("parseCSSNamespacePrelude failed: namespaces=%#v remaining=%q", namespaces, remaining)
	}
	if _, exists := namespaces[nbsp+"svg"]; !exists {
		t.Fatalf("NBSP must remain part of the namespace prefix identifier; namespaces=%#v remaining=%q", namespaces, remaining)
	}
	if _, exists := namespaces["svg"]; exists {
		t.Fatal("NBSP-prefixed namespace identifier must not alias the plain svg prefix")
	}
	if remaining != "rect{}" {
		t.Fatalf("remaining stylesheet = %q, want rect{}", remaining)
	}

	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@layer" + nbsp + "{ rect { --layer-tone: #123456; } }", parent: root}
	root.children = []*svgNode{style}
	rules := collectCSSRules(root)
	if len(rules) != 1 || rules[0].layer == "" {
		t.Fatalf("NBSP layer-name prelude produced %#v; want one rule in a named layer", rules)
	}
}

func TestCSSDeclarationCommentRemovalPreservesTokenBoundaries(t *testing.T) {
	raw := `--co/**/lor: red/**/blue; --quoted: "a/**/b";`
	if got := stripCSSComments(raw); got != `--color: redblue; --quoted: "a/**/b";` {
		t.Fatalf("stripCSSComments() = %q; want comments removed without inserted whitespace", got)
	}
	decls := cssDeclarations(raw)
	if got := decls["--color"]; got != "redblue" {
		t.Fatalf("comment-joined custom property value = %q, want redblue", got)
	}
	if got := decls["--quoted"]; got != `"a/**/b"` {
		t.Fatalf("comment-like text inside string = %q, want literal comment text", got)
	}
}

func TestCSSDeclarationRecoveryAfterInvalidStringAndDelimiter(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{
			name: "newline terminates invalid string",
			raw:  "--broken: \"unterminated\n; --valid: #123456; --also-valid: green;",
		},
		{
			name: "mismatched closing delimiter",
			raw:  "--broken: ]; --valid: #123456; --also-valid: green;",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := cssDeclarations(tc.raw)
			if _, exists := got["--broken"]; exists {
				t.Fatalf("invalid declaration unexpectedly survived: %#v", got)
			}
			if got["--valid"] != "#123456" || got["--also-valid"] != "green" {
				t.Fatalf("declaration recovery result = %#v; want later valid declarations preserved", got)
			}
		})
	}
}

func TestCSSDeclarationValuesPreserveNonCSSWhitespace(t *testing.T) {
	const nbsp = "\u00a0"
	got := cssDeclarations("--custom-value: " + nbsp + "token" + nbsp + ";")
	if value, ok := got["--custom-value"]; !ok || value != nbsp+"token"+nbsp {
		t.Fatalf("custom property value = %q, present=%v; want NBSP preserved around token", value, ok)
	}

	value, important := stripCSSImportantDeclaration(nbsp + "token" + nbsp)
	if important || value != nbsp+"token"+nbsp {
		t.Fatalf("stripCSSImportantDeclaration() = (%q,%v); want unchanged NBSP-delimited value", value, important)
	}
}

func TestCSSMalformedAtRuleRecoveryPreservesFollowingRules(t *testing.T) {
	cases := []struct {
		name string
		css  string
	}{
		{
			name: "mismatched prelude delimiter",
			css:  `@unknown bad(]; rect { fill: red } circle { fill: blue }`,
		},
		{
			name: "newline terminates bad string",
			css:  "@unknown \"unterminated\n; rect { fill: red } circle { fill: blue }",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", attrs: map[string]string{}}
			style := &svgNode{name: "style", text: tc.css, parent: root}
			root.children = []*svgNode{style}
			rules := collectCSSRules(root)
			if len(rules) != 2 {
				t.Fatalf("collectCSSRules() returned %d rules (%#v); want both following qualified rules", len(rules), rules)
			}
			if rules[0].declarations["fill"] != "red" || rules[1].declarations["fill"] != "blue" {
				t.Fatalf("following rule declarations = %#v, %#v; want red then blue", rules[0].declarations, rules[1].declarations)
			}
		})
	}
}

func TestCSSDeclarationComponentValueCurlyBlocks(t *testing.T) {
	style := `--tokens: { color: red; opacity: .5 }; fill: blue`
	declarations := cssDeclarations(style)
	if got, want := declarations["--tokens"], "{ color: red; opacity: .5 }"; got != want {
		t.Fatalf("custom property block = %q, want %q", got, want)
	}
	if got, want := declarations["fill"], "blue"; got != want {
		t.Fatalf("following declaration = %q, want %q", got, want)
	}
}

func TestCSSDeclarationColonAndImportantInsideCurlyBlock(t *testing.T) {
	style := `--tokens: { color: red; priority: !important }; fill: blue !important; fill: green`
	declarations := cssDeclarations(style)
	if got, want := declarations["--tokens"], "{ color: red; priority: !important }"; got != want {
		t.Fatalf("custom property block = %q, want %q", got, want)
	}
	if got, want := declarations["fill"], "blue"; got != want {
		t.Fatalf("important declaration = %q, want %q", got, want)
	}
}

func TestCSSDeclarationRejectsMismatchedCurlyBlock(t *testing.T) {
	style := `--broken: { color: red ]; fill: green`
	declarations := cssDeclarations(style)
	if _, ok := declarations["--broken"]; ok {
		t.Fatal("mismatched curly block must not produce a custom-property declaration")
	}
	if got, want := declarations["fill"], "green"; got != want {
		t.Fatalf("declaration after malformed block = %q, want %q", got, want)
	}
}

func TestCSSPropertyIdentifierRejectsUnescapedPunctuation(t *testing.T) {
	cases := []string{
		`--bad!: red`,
			`--bad,token: red`,
			`--bad{token}: red`,
			`--bad#token: red`,
	}
	for _, declaration := range cases {
		t.Run(declaration, func(t *testing.T) {
			if got := cssDeclarations(declaration); len(got) != 0 {
				t.Fatalf("cssDeclarations(%q) = %#v; want invalid identifier ignored", declaration, got)
			}
		})
	}
}

func TestCSSPropertyIdentifierAllowsEscapedPunctuation(t *testing.T) {
	got := cssDeclarations(`--good\!: blue; --comma\,name: green`)
	if value, ok := got["--good!"]; !ok || value != "blue" {
		t.Fatalf("escaped exclamation custom property = %q, present=%v; want blue", value, ok)
	}
	if value, ok := got["--comma,name"]; !ok || value != "green" {
		t.Fatalf("escaped comma custom property = %q, present=%v; want green", value, ok)
	}
}

func TestCSSDeclarationEscapedDelimitersRemainInTokens(t *testing.T) {
	style := `--semi: one\;two; --colon\:name: green; fill: blue`
	got := cssDeclarations(style)
	if value, ok := got["--semi"]; !ok || value != `one\;two` {
		t.Fatalf("escaped semicolon value = %q, present=%v; want literal escaped separator", value, ok)
	}
	if value, ok := got["--colon:name"]; !ok || value != "green" {
		t.Fatalf("escaped colon property = %q, present=%v; want decoded custom-property name", value, ok)
	}
	if value, ok := got["fill"]; !ok || value != "blue" {
		t.Fatalf("declaration after escaped delimiters = %q, present=%v; want blue", value, ok)
	}
}

func TestCSSDeclarationEOFAndMalformedStringRecovery(t *testing.T) {
	style := "--broken: \"unterminated\n; --valid: green; --also-valid: blue"
	got := cssDeclarations(style)
	if _, ok := got["--broken"]; ok {
		t.Fatalf("unterminated string declaration unexpectedly survived: %#v", got)
	}
	if got["--valid"] != "green" || got["--also-valid"] != "blue" {
		t.Fatalf("valid declarations after string recovery = %#v; want green and blue", got)
	}

	got = cssDeclarations(`--unclosed: { nested: value`)
	if _, ok := got["--unclosed"]; ok {
		t.Fatalf("unclosed component-value block at EOF unexpectedly survived: %#v", got)
	}
}

func TestCSSCommentsRespectStringsAndEscapedDelimiters(t *testing.T) {
	style := `content: "/* not a comment */"; --literal: \/\*kept\*\/; fill: red/* removed */blue`
	got := cssDeclarations(style)
	if value := got["content"]; value != `"/* not a comment */"` {
		t.Fatalf("comment markers inside string = %q; want literal markers preserved", value)
	}
	if value := got["--literal"]; value != `\/\*kept\*\/` {
		t.Fatalf("escaped comment delimiters = %q; want escaped delimiters preserved", value)
	}
	if value := got["fill"]; value != "redblue" {
		t.Fatalf("comment removal between tokens = %q; want redblue", value)
	}
}

func TestCSSUnterminatedCommentConsumesRemainderOnly(t *testing.T) {
	got := cssDeclarations(`fill: red; --before: green; /* unterminated comment ; --after: blue`)
	if got["fill"] != "red" || got["--before"] != "green" {
		t.Fatalf("declarations before unterminated comment = %#v; want fill and --before", got)
	}
	if _, ok := got["--after"]; ok {
		t.Fatalf("text inside unterminated comment was parsed as declaration: %#v", got)
	}
}

// L1766: nested var() fallbacks preserve their own commas and escaped names.
func TestCSSVarNestedFallbackTokensAndEscapedCustomPropertyNames(t *testing.T) {
	for _, tc := range []struct {
		name, raw, want string
	}{
		{name: "comma in quoted fallback", raw: `var(--missing, "a,b")`, want: `"a,b"`},
		{name: "comma in nested function", raw: `var(--missing, color-mix(in srgb, red, blue))`, want: `color-mix(in srgb, red, blue)`},
		{name: "nested fallback function", raw: `var(--missing, var(--also-missing, rgb(1, 2, 3)))`, want: `rgb(1, 2, 3)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveCSSVariables(nil, tc.raw)
			if err != nil { t.Fatalf("resolveCSSVariables(%q): %v", tc.raw, err) }
			if got != tc.want { t.Fatalf("resolved = %q; want %q", got, tc.want) }
		})
	}

	n := &svgNode{attrs: map[string]string{"style": `--paint\21 : blue`}}
	got, err := resolveCSSVariables(n, `var(--paint\21 )`)
	if err != nil { t.Fatalf("escaped custom-property reference: %v", err) }
	if got != "blue" { t.Fatalf("escaped custom-property value = %q; want blue", got) }
}

// L1767: custom properties follow the normal important cascade and inherit
// only after the child element's own declarations have been considered.
func TestCSSCustomPropertyImportantCascadeAndInheritance(t *testing.T) {
	t.Run("stylesheet important beats inline normal", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}}
		style := &svgNode{name: "style", text: `rect { --tone: #111111 !important; } rect { --tone: #222222; }`, parent: root}
		target := &svgNode{name: "rect", attrs: map[string]string{"style": "--tone: #333333"}, parent: root}
		root.children = []*svgNode{style, target}
		got, err := resolveCSSVariables(target, "var(--tone, fallback)")
		if err != nil { t.Fatalf("resolveCSSVariables(): %v", err) }
		if got != "#111111" { t.Fatalf("winning custom property = %q; want stylesheet important #111111", got) }
	})

	t.Run("inline important wins same unlayered stylesheet important", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}}
		style := &svgNode{name: "style", text: `rect { --tone: #111111 !important; }`, parent: root}
		target := &svgNode{name: "rect", attrs: map[string]string{"style": "--tone: #222222 !important"}, parent: root}
		root.children = []*svgNode{style, target}
		got, err := resolveCSSVariables(target, "var(--tone, fallback)")
		if err != nil { t.Fatalf("resolveCSSVariables(): %v", err) }
		if got != "#222222" { t.Fatalf("winning custom property = %q; want inline important #222222", got) }
	})

	t.Run("child declaration overrides inherited important value", func(t *testing.T) {
		parent := &svgNode{name: "g", attrs: map[string]string{"style": "--tone: #111111 !important"}}
		child := &svgNode{name: "rect", attrs: map[string]string{"style": "--tone: #333333"}, parent: parent}
		got, err := resolveCSSVariables(child, "var(--tone, fallback)")
		if err != nil { t.Fatalf("resolveCSSVariables(): %v", err) }
		if got != "#333333" { t.Fatalf("child custom property = %q; want local value #333333", got) }
	})
}

// L1768: presentation attributes remain low-priority CSS hints, but their
// var() values are computed in the declaring SVG element's custom-property scope.
func TestSVGPresentationPaintAttributeCascadeAndCustomPropertyScope(t *testing.T) {
	t.Run("stylesheet declaration overrides presentation attribute", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{}}
		style := &svgNode{name: "style", namespaceURI: svgNamespaceURI, text: `rect { fill: #0000ff; }`, parent: root}
		target := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"fill": "#ff0000"}, parent: root}
		root.children = []*svgNode{style, target}
		got, ok := resolveSVGPaintCascade(target, "fill", svgStyle{}, color.Black)
		if !ok { t.Fatal("resolveSVGPaintCascade() did not return a paint value") }
		if got != "#0000ff" { t.Fatalf("computed fill = %q; want stylesheet #0000ff", got) }
	})

	t.Run("presentation attribute var uses local custom property", func(t *testing.T) {
		target := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{
			"fill": "var(--paint, #ff0000)",
			"style": "--paint: #00ff00",
		}}
		got, ok := resolveSVGPaintCascade(target, "fill", svgStyle{}, color.Black)
		if !ok { t.Fatal("resolveSVGPaintCascade() did not return a paint value") }
		if got != "#00ff00" { t.Fatalf("computed fill = %q; want local custom-property #00ff00", got) }
	})
}


// L1769: stylesheet-selected Use hosts establish independent inherited
// custom-property environments for their referenced gradient instances.
func TestGradientUseHostStylesheetCustomPropertiesAreIsolated(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="8" viewBox="0 0 20 8">
		<style>
			use.red { --instance-paint: #ff0000; }
			use.blue { --instance-paint: #0000ff; }
		</style>
		<defs>
			<g id="stylesheet-host-shape">
				<linearGradient id="stylesheet-host-paint">
					<stop offset="0" stop-color="var(--instance-paint, #00ff00)"/>
					<stop offset="1" stop-color="var(--instance-paint, #00ff00)"/>
				</linearGradient>
				<rect width="10" height="8" fill="url(#stylesheet-host-paint)"/>
			</g>
		</defs>
		<use href="#stylesheet-host-shape" x="0" class="red"/>
		<use href="#stylesheet-host-shape" x="10" class="blue"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 8})
	if err != nil { t.Fatalf("Render(Use host stylesheet custom properties): %v", err) }
	for _, tc := range []struct {
		name string
		x int
		want color.NRGBA
	}{
		{name: "stylesheet red host", x: 4, want: color.NRGBA{R: 255, A: 255}},
		{name: "stylesheet blue host", x: 15, want: color.NRGBA{B: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := color.NRGBAModel.Convert(img.At(tc.x, 4)).(color.NRGBA)
			if got != tc.want { t.Fatalf("Use instance paint = %#v, want %#v", got, tc.want) }
		})
	}
}


// L1770: exercise selector matching across the SVG document tree, including
// structural pseudo-classes and ancestor/sibling combinators.
func TestCSSSelectorStructuralAndCombinatorMatching(t *testing.T) {
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{}}
	defs := &svgNode{name: "defs", namespaceURI: svgNamespaceURI, attrs: map[string]string{}, parent: root}
	first := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "paint"}, parent: defs}
	second := &svgNode{name: "circle", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "skip"}, parent: defs}
	third := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "last"}, parent: defs}
	defs.children = []*svgNode{first, second, third}
	root.children = []*svgNode{defs}

	cases := []struct {
		name string
		node *svgNode
		selector string
		want bool
	}{
		{name: "document root", node: root, selector: ":root", want: true},
		{name: "non-root descendant", node: defs, selector: ":root", want: false},
		{name: "type and direct child", node: first, selector: "defs > rect", want: true},
		{name: "first child", node: first, selector: "rect:first-child", want: true},
		{name: "second element child", node: second, selector: "circle:nth-child(2)", want: true},
		{name: "last child", node: third, selector: "rect:last-child", want: true},
		{name: "adjacent sibling", node: second, selector: "rect + circle", want: true},
		{name: "general sibling", node: third, selector: "rect ~ rect", want: true},
		{name: "ancestor descendant", node: third, selector: "svg defs #last", want: true},
		{name: "is pseudo", node: second, selector: ":is(rect, circle.skip)", want: true},
		{name: "where pseudo", node: first, selector: ":where(rect.paint)", want: true},
		{name: "not pseudo", node: first, selector: "rect:not(.skip)", want: true},
		{name: "not pseudo rejects", node: second, selector: "circle:not(.skip)", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchCSSSelector(tc.node, tc.selector); got != tc.want {
				t.Fatalf("matchCSSSelector(%q) = %v, want %v", tc.selector, got, tc.want)
			}
		})
	}
}


// L1771: :scope matches the root element of the SVG document tree.
func TestCSSSelectorScopePseudoClass(t *testing.T) {
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{}}
	group := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{}, parent: root}
	child := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{}, parent: group}
	group.children = []*svgNode{child}
	root.children = []*svgNode{group}

	for _, tc := range []struct {
		name string
		node *svgNode
		selector string
		want bool
	}{
		{name: "scope matches document root", node: root, selector: ":scope", want: true},
		{name: "scope does not match descendant", node: group, selector: ":scope", want: false},
		{name: "scope combines with root type", node: root, selector: "svg:scope", want: true},
		{name: "scope descendant selector", node: child, selector: ":scope rect", want: false},
		{name: "root remains independently supported", node: root, selector: ":root", want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchCSSSelector(tc.node, tc.selector); got != tc.want {
				t.Fatalf("matchCSSSelector(%q) = %v, want %v", tc.selector, got, tc.want)
			}
		})
	}
	if _, _, _, ok := cssSpecificity(":scope"); !ok {
		t.Fatal(":scope must be accepted by selector parsing and specificity calculation")
	}
}


// L1772: verify filtered sibling positions for the An+B of selector syntax.
func TestCSSNthChildOfSelectorList(t *testing.T) {
	root := &svgNode{name: "ul", namespaceURI: svgNamespaceURI, attrs: map[string]string{}}
	items := []*svgNode{
		{name: "li", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "eligible"}, parent: root},
		{name: "li", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "skip"}, parent: root},
		{name: "li", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "eligible featured"}, parent: root},
		{name: "li", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "featured"}, parent: root},
		{name: "li", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "eligible"}, parent: root},
	}
	root.children = items

	cases := []struct {
		name string
		node *svgNode
		selector string
		want bool
	}{
		{name: "second eligible child", node: items[2], selector: ":nth-child(2 of .eligible)", want: true},
		{name: "first eligible child is not second", node: items[0], selector: ":nth-child(2 of .eligible)", want: false},
		{name: "last eligible child", node: items[4], selector: ":nth-last-child(1 of .eligible)", want: true},
		{name: "non-eligible child excluded", node: items[1], selector: ":nth-child(2 of .eligible)", want: false},
		{name: "selector list includes ID member", node: items[3], selector: ":nth-child(3 of .eligible, #featured)", want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchCSSSelector(tc.node, tc.selector); got != tc.want {
				t.Fatalf("matchCSSSelector(%q) = %v, want %v", tc.selector, got, tc.want)
			}
		})
	}

	ids, classes, types, ok := cssSpecificity("li:nth-child(2n of .eligible, #featured)")
	if !ok || ids != 1 || classes != 1 || types != 1 {
		t.Fatalf("filtered nth-child specificity = (%d,%d,%d), %v; want (1,1,1), true", ids, classes, types, ok)
	}
	if _, _, _, ok := cssSpecificity("li:nth-child(2 of .eligible, #featured)"); !ok {
		t.Fatal("valid nth-child of selector-list syntax should be accepted")
	}
	if _, _, _, ok := cssSpecificity("li:nth-child(2 of .eligible,)"); ok {
		t.Fatal("trailing empty selector-list member must be rejected")
	}
}


// L1773: exercise relational :has() with relative selector combinators.
func TestCSSHasRelationalPseudoClass(t *testing.T) {
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{}}
	outside := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "outside"}, parent: root}
	anchor := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "anchor"}, parent: root}
	child := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "target"}, parent: anchor}
	deep := &svgNode{name: "circle", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "deep"}, parent: child}
	child.children = []*svgNode{deep}
	anchor.children = []*svgNode{child}
	next := &svgNode{name: "circle", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "next"}, parent: root}
	last := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "last"}, parent: root}
	outside.children = []*svgNode{{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "target"}, parent: outside}}
	root.children = []*svgNode{outside, anchor, next, last}

	cases := []struct {
		name string
		node *svgNode
		selector string
		want bool
	}{
		{name: "descendant", node: anchor, selector: ".anchor:has(.target)", want: true},
		{name: "deep descendant", node: anchor, selector: ":has(.deep)", want: true},
		{name: "direct child", node: anchor, selector: ":has(> rect.target)", want: true},
		{name: "direct child rejects deeper descendant", node: anchor, selector: ":has(> .deep)", want: false},
		{name: "adjacent sibling", node: anchor, selector: ":has(+ circle.next)", want: true},
		{name: "general sibling", node: anchor, selector: ":has(~ .last)", want: true},
		{name: "no following sibling match", node: last, selector: ":has(+ .next)", want: false},
		{name: "relative selector cannot escape its anchor subtree", node: anchor, selector: ":has(.outside .target)", want: false},
		{name: "selector list alternatives", node: anchor, selector: ":has(> .missing, + .next)", want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchCSSSelector(tc.node, tc.selector); got != tc.want {
				t.Fatalf("matchCSSSelector(%q) = %v, want %v", tc.selector, got, tc.want)
			}
		})
	}

	ids, classes, types, ok := cssSpecificity(".anchor:has(> rect, #important)")
	if !ok || ids != 1 || classes != 1 || types != 0 {
		t.Fatalf(":has() specificity = (%d,%d,%d), %v; want (1,1,0), true", ids, classes, types, ok)
	}
	for _, invalid := range []string{":has()", ":has(> )", ":has(.target,)", ":has(:has(.nested))"} {
		if _, _, _, ok := cssSpecificity(invalid); ok {
			t.Errorf("cssSpecificity(%q) unexpectedly accepted invalid :has() syntax", invalid)
		}
	}
	if matchCSSSelector(anchor, ":has(.target,)") {
		t.Fatal(":has() must reject a relative selector list with an empty member")
	}
}


// L1774: CSS pseudo-class names are ASCII case-insensitive, including nested :has() rejection.
func TestCSSPseudoClassNamesCaseInsensitive(t *testing.T) {
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{}}
	anchor := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "anchor"}, parent: root}
	target := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "target"}, parent: anchor}
	anchor.children = []*svgNode{target}
	root.children = []*svgNode{anchor}

	if !matchCSSSelector(root, ":ROOT") {
		t.Fatal("uppercase :ROOT should match the SVG document root")
	}
	if !matchCSSSelector(anchor, ":NOT(.missing)") {
		t.Fatal("uppercase :NOT should match when its argument does not")
	}
	if !matchCSSSelector(anchor, ":HAS(> .target)") {
		t.Fatal("uppercase :HAS should match a direct child")
	}
	if _, _, _, ok := cssSpecificity(":HAS(> .target)"); !ok {
		t.Fatal("uppercase :HAS should be accepted by specificity parsing")
	}
	for _, invalid := range []string{":HAS(:HAS(.target))", ":HAS(:IS(:HAS(.target)))", ":HAS(:NOT(:HAS(.target)))"} {
		if _, _, _, ok := cssSpecificity(invalid); ok {
			t.Errorf("nested :has() must be rejected regardless of pseudo name case: %q", invalid)
		}
	}
}


// L1775: chained combinators in :has() keep the leading anchor relation.
func TestCSSHasRelativeCombinatorChains(t *testing.T) {
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{}}
	anchor := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "anchor"}, parent: root}
	foo := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "foo"}, parent: root}
	bar := &svgNode{name: "circle", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "bar"}, parent: root}
	baz := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "baz"}, parent: root}
	child := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "child"}, parent: anchor}
	peer := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "peer"}, parent: anchor}
	innerFoo := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "foo"}, parent: anchor}
	innerBar := &svgNode{name: "circle", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "bar"}, parent: anchor}
	anchor.children = []*svgNode{child, peer, innerFoo, innerBar}
	root.children = []*svgNode{anchor, foo, bar, baz}

	cases := []struct {
		name, selector string
		node *svgNode
		want bool
	}{
		{"adjacent chain", ":has(+ .foo + .bar)", anchor, true},
			{"general sibling chain", ":has(+ .foo ~ .baz)", anchor, true},
		{"general leading sibling chain", ":has(~ .bar + .baz)", anchor, true},
		{"direct child followed by sibling", ":has(> .child + .peer)", anchor, true},
		{"descendant sibling chain", ":has(.foo + .bar)", anchor, true},
		{"adjacent chain requires immediate first match", ":has(+ .bar + .baz)", anchor, false},
		{"missing final sibling", ":has(+ .foo + .missing)", anchor, false},
		{"nested is stays within anchor", ":has(:is(.outside .target))", anchor, false},
		{"nested where stays within anchor", ":has(:where(.outside .target))", anchor, false},
		{"nested is positive", ":has(:is(.child))", anchor, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchCSSSelector(tc.node, tc.selector); got != tc.want {
				t.Fatalf("matchCSSSelector(%q) = %v, want %v", tc.selector, got, tc.want)
			}
		})
	}
}


// L1776: CSS :has() traversal budget also counts selector relationship backtracking.
func TestCSSHasTraversalBudgetFailClosed(t *testing.T) {
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{}}
	anchor := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{}, parent: root}
	root.children = []*svgNode{anchor}
	for i := 0; i <= maxCSSHasTraversalNodes; i++ {
		child := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "present"}, parent: anchor}
		anchor.children = append(anchor.children, child)
	}
	if cssHasMatches(anchor, "> .missing") {
		t.Fatal(":has() must fail closed when candidate traversal exceeds its node budget")
	}

	parts, ok := parseCSSSelector(".start ~ .target")
	if !ok { t.Fatal("test selector should parse") }
	backtrackRoot := &svgNode{name: "g", attrs: map[string]string{}}
	for i := 0; i < 20; i++ {
		backtrackRoot.children = append(backtrackRoot.children, &svgNode{name: "rect", attrs: map[string]string{"class": "noise"}, parent: backtrackRoot})
	}
	candidate := &svgNode{name: "rect", attrs: map[string]string{"class": "target"}, parent: backtrackRoot}
	backtrackRoot.children = append(backtrackRoot.children, candidate)
	budget := 6
	if matchCSSRelativeCandidate(backtrackRoot, '>', candidate, parts, nil, &budget) {
		t.Fatal("relative selector backtracking must fail closed when its shared budget is exhausted")
	}
	if budget > 0 { t.Fatalf("expected relationship backtracking to exhaust budget, remaining=%d", budget) }
}


// L1777: nested logical and filtered-nth selector evaluation shares one budget.
func TestCSSNestedSelectorEvaluationBudget(t *testing.T) {
	root := &svgNode{name: "ul", namespaceURI: svgNamespaceURI, attrs: map[string]string{}}
	first := &svgNode{name: "li", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "eligible"}, parent: root}
	second := &svgNode{name: "li", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "eligible"}, parent: root}
	root.children = []*svgNode{first, second}

	lowBudgets := []struct { selector string; budget int }{
		{":is(.eligible)", 2},
		{":where(.eligible)", 2},
		{":not(.missing)", 2},
		// Three units reach the filtered sibling matcher: selector node,
		// nth pseudo, then the first filter-selector candidate.
		{":nth-child(1 of .eligible)", 3},
	}
	for _, tc := range lowBudgets {
		t.Run(tc.selector, func(t *testing.T) {
			budget := tc.budget
			if matchCSSSelectorWithinBudget(first, tc.selector, nil, &budget) {
				t.Fatalf("%s unexpectedly matched after exhausting the shared nested-evaluation budget", tc.selector)
			}
			if budget != 0 {
				t.Fatalf("%s should consume the available budget, remaining=%d", tc.selector, budget)
			}
		})
	}

	for _, selector := range []string{":is(.eligible)", ":where(.eligible)", ":not(.missing)", ":nth-child(1 of .eligible)"} {
		t.Run("sufficient budget "+selector, func(t *testing.T) {
			budget := 100
			if !matchCSSSelectorWithinBudget(first, selector, nil, &budget) {
				t.Fatalf("%s should match when the shared budget is sufficient", selector)
			}
			if budget >= 100 {
				t.Fatalf("%s did not debit the shared budget", selector)
			}
		})
	}
}


// L1778: structural and sibling scans are charged to the shared selector budget.
func TestCSSStructuralAndSiblingTraversalBudget(t *testing.T) {
	parent := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{}}
	children := make([]*svgNode, 40)
	for i := range children {
		children[i] = &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{}, parent: parent}
	}
	parent.children = children
	last := children[len(children)-1]

	for _, selector := range []string{":first-child", ":nth-child(1)", ":last-child", ":nth-last-child(1)"} {
		t.Run(selector, func(t *testing.T) {
			budget := 8
			if matchCSSSelectorWithinBudget(last, selector, nil, &budget) {
				t.Fatalf("%s unexpectedly matched after structural scanning exhausted the budget", selector)
			}
			if budget != 0 {
				t.Fatalf("%s should exhaust its structural scan budget, remaining=%d", selector, budget)
			}
		})
	}

	for _, direction := range []string{"next", "previous"} {
		t.Run(direction+" sibling lookup", func(t *testing.T) {
			budget := 5
			var sibling *svgNode
			var ok bool
			if direction == "next" {
				sibling, ok = nextCSSSiblingBudget(last, &budget)
			} else {
				sibling, ok = previousCSSSiblingBudget(last, &budget)
			}
			if ok || sibling != nil || budget != 0 {
				t.Fatalf("%s sibling lookup should fail closed on budget exhaustion: sibling=%v ok=%v remaining=%d", direction, sibling, ok, budget)
			}
		})
	}

	anchor := children[0]
	budget := 12
	if cssHasMatchesWithinBudget(anchor, "+ .missing", nil, &budget) {
		t.Fatal(":has() sibling candidate collection must fail closed when sibling scans exhaust the shared budget")
	}
	if budget != 0 {
		t.Fatalf(":has() sibling collection should exhaust the budget, remaining=%d", budget)
	}
}


// L1779: selector token scanning and shadow-boundary ancestor walks share
// the same bounded evaluation budget as selector matching.
func TestCSSSelectorParserAndBoundaryTraversalBudget(t *testing.T) {
	longSelector := "." + strings.Repeat("a", maxCSSHasTraversalNodes+8)
	budget := 16
	if _, ok := parseCSSSelectorWithinBudget(longSelector, &budget); ok {
		t.Fatal("long selector unexpectedly parsed after exhausting its byte budget")
	}
	if budget != 0 {
		t.Fatalf("long selector parse should exhaust budget, remaining=%d", budget)
	}

	escaped := `.name\000061`
	budget = 7
	if _, ok := parseCSSSelectorWithinBudget(escaped, &budget); ok {
		t.Fatal("escaped identifier unexpectedly parsed when escape bytes exceed budget")
	}
	if budget != 0 {
		t.Fatalf("escaped identifier should exhaust budget, remaining=%d", budget)
	}

	boundary := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{}}
	parent := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{}, parent: boundary}
	node := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{}, parent: parent}
	boundary.children = []*svgNode{parent}
	parent.children = []*svgNode{node}

	budget = 5 // Four selector bytes plus the candidate node; boundary walk cannot proceed.
	if matchCSSSelectorWithinBudget(node, "rect", boundary, &budget) {
		t.Fatal("selector unexpectedly matched after the shared boundary-walk budget was exhausted")
	}
	if budget != 0 {
		t.Fatalf("boundary walk should exhaust shared budget, remaining=%d", budget)
	}

	budget = 32
	if !matchCSSSelectorWithinBudget(node, "rect", boundary, &budget) {
		t.Fatal("selector should match with sufficient parse and boundary traversal budget")
	}
	if budget >= 32 {
		t.Fatal("successful selector evaluation did not charge parse/match/boundary work")
	}
}


// L1780: nested selector-list tokenization is charged to the active budget.
func TestCSSNestedSelectorListSplittingBudget(t *testing.T) {
	list := strings.Join([]string{".first", ".second", ".third", ".fourth", ".fifth"}, ",")
	budget := 12
	if _, ok := splitCSSSelectorListWithinBudget(list, &budget); ok {
		t.Fatal("large selector list unexpectedly split after exhausting its scan budget")
	}
	if budget != 0 {
		t.Fatalf("selector-list scan should exhaust budget, remaining=%d", budget)
	}
	for _, raw := range []string{`.a\000062,.c`, `.a[data-x="a,b"],.c`} {
		budget = 8
		if _, ok := splitCSSSelectorListWithinBudget(raw, &budget); ok || budget != 0 {
			t.Fatalf("escaped/quoted selector-list scan should fail closed on budget exhaustion: input=%q remaining=%d", raw, budget)
		}
	}

	node := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "yes"}}
	budget = 18
	if matchCSSSelectorWithinBudget(node, ":is(.yes,.no)", nil, &budget) {
		t.Fatal("nested :is() unexpectedly matched after its selector-list scan exhausted the shared budget")
	}
	if budget != 0 {
		t.Fatalf("nested :is() list scan should exhaust shared budget, remaining=%d", budget)
	}

	budget = 64
	if !matchCSSSelectorWithinBudget(node, ":is(.yes,.no)", nil, &budget) {
		t.Fatal("nested :is() should match with sufficient shared parse/list/match budget")
	}

	anchor := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{}}
	child := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"class": "target"}, parent: anchor}
	anchor.children = []*svgNode{child}
	budget = 30
	if matchCSSSelectorWithinBudget(anchor, ":has(> .target)", nil, &budget) {
		t.Fatal("nested :has() unexpectedly matched after relative selector parsing exhausted the shared budget")
	}
	if budget != 0 {
		t.Fatalf("relative :has() selector parsing should exhaust shared budget, remaining=%d", budget)
	}
	budget = 128
	if !matchCSSSelectorWithinBudget(anchor, ":has(> .target)", nil, &budget) {
		t.Fatal("relative :has() should match with sufficient shared budget")
	}
}


// L1781: pseudo-class name and argument scanning consume the caller's budget.
func TestCSSPseudoArgumentScanningBudget(t *testing.T) {
	selector := `:has(.target[data-note="long argument, with nested (tokens)"])`
	start := strings.IndexByte(selector, ':')
	budget := 12
	if _, _, _, ok := parseCSSPseudoAtWithinBudget(selector, start, &budget); ok {
		t.Fatal("long pseudo argument unexpectedly parsed after budget exhaustion")
	}
	if budget != 0 {
		t.Fatalf("pseudo parser should exhaust budget, remaining=%d", budget)
	}

	escaped := `:lang(en\\2d US)`
	budget = 8
	if _, _, _, ok := parseCSSPseudoAtWithinBudget(escaped, 0, &budget); ok || budget != 0 {
		t.Fatalf("escaped pseudo argument should exhaust budget, ok=%v remaining=%d", ok, budget)
	}

	budget = 256
	name, arg, next, ok := parseCSSPseudoAtWithinBudget(selector, start, &budget)
	if !ok || name != "has" || arg == "" || next != len(selector) {
		t.Fatalf("pseudo parser rejected valid input with sufficient budget: name=%q arg=%q next=%d ok=%v", name, arg, next, ok)
	}
	if budget >= 256 {
		t.Fatal("successful pseudo parsing did not debit the shared budget")
	}
}


// L1782: specificity recursion and selector-list maximum share one budget.
func TestCSSSpecificityRecursionBudget(t *testing.T) {
	nested := strings.Repeat(":is(", 24) + ".target" + strings.Repeat(")", 24)
	budget := 48
	if _, _, _, ok := cssSpecificityWithinBudget(nested, &budget); ok {
		t.Fatal("deep specificity recursion unexpectedly completed after budget exhaustion")
	}
	if budget != 0 {
		t.Fatalf("specificity recursion should exhaust budget, remaining=%d", budget)
	}

	list := strings.Join([]string{".a", "#b", "rect", ".c", "circle"}, ",")
	budget = 12
	if _, _, _, ok := cssMaxSpecificityWithinBudget(list, false, &budget); ok {
		t.Fatal("large specificity selector list unexpectedly completed after budget exhaustion")
	}
	if budget != 0 {
		t.Fatalf("specificity list should exhaust shared budget, remaining=%d", budget)
	}

	budget = 256
	ids, classes, types, ok := cssSpecificityWithinBudget(":is(.target,#chosen)", &budget)
	if !ok || ids != 1 || classes != 0 || types != 0 {
		t.Fatalf("unexpected valid specificity: ids=%d classes=%d types=%d ok=%v", ids, classes, types, ok)
	}
	if budget >= 256 {
		t.Fatal("successful specificity calculation did not debit budget")
	}
}


// L1783: helper scans nested under specificity must consume the active budget.
func TestCSSSpecificityHelperScanBudget(t *testing.T) {
	budget := 18
	selector := `[data-label="a long attribute value" i]`
	if _, _, _, ok := cssSpecificityWithinBudget(selector, &budget); ok {
		t.Fatal("attribute selector scan unexpectedly exceeded its shared budget")
	}
	if budget != 0 {
		t.Fatalf("attribute scan should exhaust budget, remaining=%d", budget)
	}

	budget = 12
	if _, _, _, ok := cssSpecificityWithinBudget(":nth-child(12345678901234567890n+1)", &budget); ok {
		t.Fatal("nth-expression scan unexpectedly exceeded its shared budget")
	}
	if budget != 0 {
		t.Fatalf("nth-expression scan should exhaust budget, remaining=%d", budget)
	}

	budget = 256
	if cssContainsHasPseudoWithinBudget(`:is(.ok,[data-x=":has("])`, 0, &budget) {
		t.Fatal("pseudo text inside an attribute string must not be treated as :has()")
	}
	if budget >= 256 {
		t.Fatal("pseudo detection did not debit the shared budget")
	}
}


// L1784: decoding and language/direction pseudo validation must stay bounded.
func TestCSSDecodeAndPseudoValidationBudget(t *testing.T) {
	budget := 7
	if _, ok := decodeCSSIdentifierWithinBudget(`escaped\000061`, &budget); ok {
		t.Fatal("identifier decoding unexpectedly exceeded budget")
	}
	if budget != 0 {
		t.Fatalf("identifier decoder should exhaust budget, remaining=%d", budget)
	}

	budget = 5
	if _, ok := decodeCSSStringWithinBudget(`long string`, &budget); ok {
		t.Fatal("string decoding unexpectedly exceeded budget")
	}
	if budget != 0 {
		t.Fatalf("string decoder should exhaust budget, remaining=%d", budget)
	}

	budget = 12
	if _, _, _, ok := cssSpecificityWithinBudget(":lang(en-US)", &budget); ok {
		t.Fatal("lang pseudo validation unexpectedly exceeded budget")
	}
	if budget != 0 {
		t.Fatalf("lang pseudo validation should exhaust budget, remaining=%d", budget)
	}

	budget = 10
	if _, _, _, ok := cssSpecificityWithinBudget(":dir(rtl)", &budget); ok {
		t.Fatal("dir pseudo validation unexpectedly exceeded budget")
	}
	if budget != 0 {
		t.Fatalf("dir pseudo validation should exhaust budget, remaining=%d", budget)
	}
}


// L1785: attribute namespace and value decoding must consume the active budget.
func TestCSSAttributeDecodeSharedBudget(t *testing.T) {
	budget := 256
	name, op, value, flag, ok := parseCSSAttributeFlagsWithinBudget(`[data-label="some value" i]`, &budget)
	if !ok || name != "data-label" || op != "=" && op != "" || value != "some value" || flag != "i" {
		t.Fatalf("unexpected attribute parse: name=%q op=%q value=%q flag=%q ok=%v", name, op, value, flag, ok)
	}
	if budget >= 256 {
		t.Fatal("attribute parsing did not debit shared budget")
	}

	budget = 20
	if _, _, _, _, ok := parseCSSAttributeFlagsWithinBudget(`[urn:example|data-label="long value"]`, &budget); ok {
		t.Fatal("namespace/value decoding unexpectedly exceeded budget")
	}
	if budget != 0 {
		t.Fatalf("attribute decoding should exhaust budget, remaining=%d", budget)
	}

	budget = 256
	if _, _, _, _, ok := parseCSSAttributeFlagsWithinBudget(`[data-label="a\\000062"]`, &budget); !ok {
		t.Fatal("valid escaped attribute value rejected")
	}
	if budget >= 256 {
		t.Fatal("escaped attribute value did not debit budget")
	}
}


// L1786: CSS escape consumers must stop at the exact escape boundary.
func TestCSSBudgetedAttributeEscapeBoundaries(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "hex escape with terminator", raw: `[data-x="a\000062\ c"]`, want: "ab c"},
		{name: "simple escaped quote", raw: `[data-x="a\"b"]`, want: `a"b`},
		{name: "escaped identifier", raw: `[data\2d x="v"]`, want: "v"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			budget := 512
			_, _, value, _, ok := parseCSSAttributeFlagsWithinBudget(tc.raw, &budget)
			if !ok || value != tc.want {
				if testing.Verbose() {
					largeBudget := 1 << 20
					largeName, largeOp, largeValue, largeFlag, largeOK := parseCSSAttributeFlagsWithinBudget(tc.raw, &largeBudget)
					end, boundaryOK := cssAttributeSelectorEnd(tc.raw, 0)
					t.Logf("attribute escape stages: raw=%q len=%d smallRemaining=%d large=(%q,%q,%q,%q,%v) largeRemaining=%d boundary=(%d,%v)", tc.raw, len(tc.raw), budget, largeName, largeOp, largeValue, largeFlag, largeOK, largeBudget, end, boundaryOK)
				}
				t.Fatalf("parse value=%q ok=%v, want %q", value, ok, tc.want)
			}
			if budget <= 0 || budget >= 512 {
				t.Fatalf("unexpected remaining budget %d", budget)
			}
		})
	}

	for _, raw := range []string{`\`, `\` + "\n", `\` + "\r", `\` + "\f"} {
		if _, ok := consumeCSSIdentifierEscape(raw, 0); ok {
			t.Fatalf("invalid/incomplete escape accepted: %q", raw)
		}
	}
}


// L1788: attribute-selector boundary scanning shares the caller budget.
func TestCSSAttributeSelectorScanBudget(t *testing.T) {
	raw := `[data-x="a\000062\ c"]`
	budget := 4
	if _, ok := cssAttributeSelectorEndWithinBudget(raw, 0, &budget); ok {
		t.Fatal("attribute pre-scan unexpectedly exceeded budget")
	}
	if budget != 0 {
		t.Fatalf("pre-scan should exhaust budget, remaining=%d", budget)
	}

	budget = len(raw)
	end, ok := cssAttributeSelectorEndWithinBudget(raw, 0, &budget)
	if !ok || end != len(raw) {
		t.Fatalf("valid escaped attribute boundary: end=%d ok=%v", end, ok)
	}
	if budget <= 0 {
		t.Fatalf("valid boundary scan unexpectedly exhausted exact-size budget")
	}

	budget = len(raw) + 64
	if _, _, value, _, ok := parseCSSAttributeFlagsWithinBudget(raw, &budget); !ok || value != "ab c" {
		t.Fatalf("escaped attribute parse value=%q ok=%v", value, ok)
	}
}

// L1789: :has() candidate-boundary and ancestor backtracking must share the traversal budget.
func TestCSSHasAncestorBoundaryChecksShareBudget(t *testing.T) {
	anchor := &svgNode{name: "svg"}
	middle := &svgNode{name: "g", parent: anchor}
	candidate := &svgNode{name: "g", parent: middle}
	anchor.children = []*svgNode{middle}
	middle.children = []*svgNode{candidate}
	parts := []cssSelectorPart{{compound: "g"}}

	budget := 4
	if matchCSSRelativeCandidate(anchor, ' ', candidate, parts, anchor, &budget) {
		t.Fatal("candidate boundary walk unexpectedly succeeded after exhausting the shared budget")
	}
	if budget != 0 {
		t.Fatalf("candidate boundary walk should exhaust shared budget, remaining=%d", budget)
	}

	budget = 64
	if !matchCSSRelativeCandidate(anchor, ' ', candidate, parts, anchor, &budget) {
		t.Fatal("valid descendant-relative selector failed with sufficient budget")
	}
	if budget >= 64 {
		t.Fatal("boundary and ancestor checks did not debit the shared budget")
	}

	// With no outer boundary, the descendant relationship walk still has to
	// charge every ancestor it inspects, rather than bypassing the budget.
	budget = 2
	if matchCSSRelativeCandidate(anchor, ' ', candidate, parts, nil, &budget) {
		t.Fatal("ancestor backtracking unexpectedly succeeded after budget exhaustion")
	}
	if budget != 0 {
		t.Fatalf("ancestor backtracking should exhaust shared budget, remaining=%d", budget)
	}
}

// L1790: namespace-qualified selector scans must consume the active budget.
func TestCSSQualifiedNameScanBudget(t *testing.T) {
	raw := "{urn:example}rect"

	budget := 5
	if _, _, ok := cssQualifiedNameEndWithinBudget(raw, 0, &budget); ok {
		t.Fatal("long namespace prefix unexpectedly bypassed the selector budget")
	}
	if budget != 0 {
		t.Fatalf("namespace scan should exhaust budget, remaining=%d", budget)
	}

	budget = 128
	name, end, ok := cssQualifiedNameEndWithinBudget(raw, 0, &budget)
	if !ok || name != "urn:example\x00rect" || end != len(raw) {
		t.Fatalf("qualified name parse name=%q end=%d ok=%v", name, end, ok)
	}
	if budget >= 128 {
		t.Fatal("successful namespace scan did not debit the shared budget")
	}

	budget = 4
	if _, _, _, ok := cssSpecificityWithinBudget(raw, &budget); ok {
		t.Fatal("specificity scan unexpectedly accepted an over-budget namespace")
	}
	if budget != 0 {
		t.Fatalf("specificity namespace scan should exhaust budget, remaining=%d", budget)
	}

	budget = 6
	node := &svgNode{name: "{urn:example}rect", namespaceURI: "urn:example", attrs: map[string]string{}}
	if matchCSSCompoundWithinBudget(node, raw, nil, &budget) {
		t.Fatal("compound matching unexpectedly accepted an over-budget namespace")
	}
	if budget != 0 {
		t.Fatalf("compound namespace scan should exhaust budget, remaining=%d", budget)
	}
}

// L1791: compound selector and namespace-wildcard scans share the caller budget.
func TestCSSCompoundAndAttributeWildcardBudget(t *testing.T) {
	node := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"{urn:long-namespace}data-value": "a deliberately long attribute value",
			"class": "alpha beta",
		},
	}

	budget := 2
	if matchCSSCompoundWithinBudget(node, "rect", nil, &budget) {
		t.Fatal("type selector unexpectedly bypassed the shared budget")
	}
	if budget != 0 {
		t.Fatalf("type selector should exhaust budget, remaining=%d", budget)
	}

	budget = 4
	if matchCSSAttributeWithinBudget(node, "[{*}*]", &budget) {
		t.Fatal("namespace wildcard attribute scan unexpectedly bypassed the shared budget")
	}
	if budget != 0 {
		t.Fatalf("attribute wildcard scan should exhaust budget, remaining=%d", budget)
	}

	budget = 256
	if !matchCSSAttributeWithinBudget(node, "[{*}*]", &budget) {
		t.Fatal("namespace wildcard attribute selector should match with sufficient budget")
	}
	if budget >= 256 {
		t.Fatal("namespace wildcard attribute scan did not debit the budget")
	}

	budget = 8
	if matchCSSCompoundWithinBudget(node, ":not(.alpha)", nil, &budget) {
		t.Fatal(":not() specificity and matching unexpectedly bypassed the shared budget")
	}
	if budget != 0 {
		t.Fatalf("nested :not() should exhaust shared budget, remaining=%d", budget)
	}
}

// L1792: namespace prelude scanning is bounded by the caller's stylesheet budget.
func TestCSSNamespacePreludeSharedBudget(t *testing.T) {
	raw := `@namespace svg "urn:example:svg"; rect{}`
	budget := len(raw) - 1
	if _, _, ok := parseCSSNamespacePreludeWithinBudget(raw, &budget); ok {
		t.Fatal("namespace prelude larger than the remaining budget was accepted")
	}
	if budget != 0 {
		t.Fatalf("over-budget namespace prelude should exhaust budget, remaining=%d", budget)
	}

	budget = len(raw)
	namespaces, remaining, ok := parseCSSNamespacePreludeWithinBudget(raw, &budget)
	if !ok {
		t.Fatal("namespace prelude should parse within an exactly-sized budget")
	}
	if namespaces["svg"] != "urn:example:svg" || remaining != "rect{}" {
		t.Fatalf("namespace parse namespaces=%v remaining=%q", namespaces, remaining)
	}
	if budget != 0 {
		t.Fatalf("namespace prelude should charge its full source span, remaining=%d", budget)
	}
}

// L1792: namespace selector rewriting must charge its complete source span.
func TestCSSNamespaceSelectorRewriteBudget(t *testing.T) {
	selector := `svg|rect:is(svg|circle, svg|path)`
	namespaces := map[string]string{"svg": "urn:example:svg"}

	budget := len(selector) - 1
	if _, ok := resolveCSSNamespaceSelectorsWithinBudget(selector, namespaces, &budget); ok {
		t.Fatal("namespace selector rewrite exceeded its budget")
	}
	if budget != 0 {
		t.Fatalf("over-budget namespace rewrite should exhaust budget, remaining=%d", budget)
	}

	budget = len(selector)
	resolved, ok := resolveCSSNamespaceSelectorsWithinBudget(selector, namespaces, &budget)
	if !ok {
		t.Fatal("namespace selector rewrite should succeed within exact budget")
	}
	if !strings.Contains(resolved, "{urn:example:svg}rect") || !strings.Contains(resolved, "{urn:example:svg}circle") || !strings.Contains(resolved, "{urn:example:svg}path") {
		t.Fatalf("namespace selector rewrite incomplete: %q", resolved)
	}
	if budget != 0 {
		t.Fatalf("namespace rewrite should charge complete selector span, remaining=%d", budget)
	}
}

// L1793: nested stylesheet blocks share one cumulative scan budget.
func TestCSSNestedAtRuleSharedStylesheetBudget(t *testing.T) {
	inner := "rect{--budget-probe:" + strings.Repeat("x", 350) + ";}"
	for i := 0; i < 30; i++ {
		inner = "@media all{" + inner + "}"
	}
	if len(inner) >= maxCSSHasTraversalNodes {
		t.Fatalf("fixture must fit the top-level budget: size=%d budget=%d", len(inner), maxCSSHasTraversalNodes)
	}
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	root.children = []*svgNode{{name: "style", text: inner, parent: root}}
	if rules := collectCSSRules(root); len(rules) != 0 {
		t.Fatalf("stylesheet exceeding cumulative nested scan budget published %d partial rules", len(rules))
	}
}

// L1794: declaration and rule-boundary scanners consume caller-owned budgets.
func TestCSSDeclarationAndRuleBoundaryBudgets(t *testing.T) {
	declarations := "fill:red;stroke:blue"
	budget := len(declarations) - 1
	if _, ok := splitCSSDeclarationsWithinBudget(declarations, &budget); ok {
		t.Fatal("declaration scan exceeded its budget")
	}
	if budget != 0 {
		t.Fatalf("declaration scan should exhaust budget, remaining=%d", budget)
	}
	budget = len(declarations)
	got, ok := splitCSSDeclarationsWithinBudget(declarations, &budget)
	if !ok || len(got) != 2 || got[0] != "fill:red" || got[1] != "stroke:blue" || budget != 0 {
		t.Fatalf("exact-budget declarations = %#v, ok=%v remaining=%d", got, ok, budget)
	}

	rule := "rect { fill: red; }"
	budget = len(rule) - 1
	if _, _, ok := cssRuleBlockBoundsWithinBudget(rule, &budget); ok {
		t.Fatal("rule boundary scan exceeded its budget")
	}
	if budget != 0 {
		t.Fatalf("rule boundary scan should exhaust budget, remaining=%d", budget)
	}
	budget = len(rule)
	open, close, ok := cssRuleBlockBoundsWithinBudget(rule, &budget)
	if !ok || open < 0 || close <= open || budget != 0 {
		t.Fatalf("exact-budget rule bounds = (%d,%d), ok=%v remaining=%d", open, close, ok, budget)
	}
}

// L1795: selector-list, namespace rewriting, specificity, and namespace
// registration all honor explicit cumulative resource limits.
func TestCSSSelectorPipelineSharedBudget(t *testing.T) {
	selector := "rect, circle, path"
	budget := len(selector) - 1
	if _, ok := splitCSSSelectorListWithinBudget(selector, &budget); ok || budget != 0 {
		t.Fatalf("selector list should reject exhausted budget, ok=%v remaining=%d", ok, budget)
	}
	budget = len(selector)
	parts, ok := splitCSSSelectorListWithinBudget(selector, &budget)
	if !ok || len(parts) != 3 || budget != 0 {
		t.Fatalf("exact-budget selector list = %#v, ok=%v remaining=%d", parts, ok, budget)
	}

	budget = len("svg|rect") - 1
	if _, ok := resolveCSSNamespaceSelectorsWithinBudget("svg|rect", map[string]string{"svg": "urn:svg"}, &budget); ok || budget != 0 {
		t.Fatalf("namespace rewrite should reject exhausted budget, ok=%v remaining=%d", ok, budget)
	}
	budget = len("rect") - 1
	if _, _, _, ok := cssSpecificityWithinBudget("rect", &budget); ok || budget != 0 {
		t.Fatalf("specificity should reject exhausted budget, ok=%v remaining=%d", ok, budget)
	}
}

func TestCSSNamespaceDeclarationCountLimit(t *testing.T) {
	var css strings.Builder
	for i := 0; i < maxCSSNamespaceCount-1; i++ {
		fmt.Fprintf(&css, "@namespace ns%d url(\"urn:%d\");", i, i)
	}
	budget := maxCSSHasTraversalNodes
	if _, _, ok := parseCSSNamespacePreludeWithinBudget(css.String(), &budget); !ok {
		t.Fatal("namespace declarations at the configured limit should parse")
	}
	fmt.Fprintf(&css, "@namespace overflow url(\"urn:overflow\");")
	budget = maxCSSHasTraversalNodes
	if namespaces, _, ok := parseCSSNamespacePreludeWithinBudget(css.String(), &budget); ok || namespaces != nil {
		t.Fatalf("namespace declarations above the configured limit should fail closed: namespaces=%d ok=%v", len(namespaces), ok)
	}
}

// L1796: CSS layer-name and layer-list tokenization must consume the
// caller's remaining stylesheet budget, including escaped identifier bytes.
func TestCSSLayerNameAndListBudgets(t *testing.T) {
	rawName := "outer\\.escaped.inner"
	budget := len(rawName) - 1
	if _, ok := parseCSSLayerNameWithinBudget(rawName, &budget); ok || budget != 0 {
		t.Fatalf("layer name should reject exhausted budget, ok=%v remaining=%d", ok, budget)
	}
	budget = len(rawName)
	parts, ok := parseCSSLayerNameWithinBudget(rawName, &budget)
	if !ok || len(parts) != 2 || parts[0] != "outer.escaped" || parts[1] != "inner" || budget != 0 {
		t.Fatalf("exact-budget layer name = %#v, ok=%v remaining=%d", parts, ok, budget)
	}

	rawList := "base, theme, overrides"
	budget = len(rawList) - 1
	if _, ok := splitCSSLayerNameListWithinBudget(rawList, &budget); ok || budget != 0 {
		t.Fatalf("layer list should reject exhausted budget, ok=%v remaining=%d", ok, budget)
	}
	budget = len(rawList)
	names, ok := splitCSSLayerNameListWithinBudget(rawList, &budget)
	if !ok || len(names) != 3 || budget != 0 {
		t.Fatalf("exact-budget layer list = %#v, ok=%v remaining=%d", names, ok, budget)
	}
}

// L1797: deeply nested named layers must flatten without recursive Go calls.
func TestCSSLayerFlatteningDeepNesting(t *testing.T) {
	const depth = 1024
	segments := make([]string, depth)
	for i := range segments { segments[i] = "a" }
	css := "@layer " + strings.Join(segments, ".") + " { rect { fill: red; } }"
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: css, parent: root}
	root.children = []*svgNode{style}
	rules := collectCSSRules(root)
	if len(rules) != 1 {
		t.Fatalf("collectCSSRules() returned %d rules, want 1", len(rules))
	}
	if rules[0].layer == "" || rules[0].layerOrder < 0 {
		t.Fatalf("deep layer was not assigned a flattened order: %#v", rules[0])
	}
}

func TestCSSLayerPathConstructionBudget(t *testing.T) {
	parent, segment := "3:one", "two"
	cost := len(parent) + len(strconv.Itoa(len(segment))) + 1 + len(segment)
	budget := cost - 1
	if _, ok := appendCSSLayerPathWithinBudget(parent, segment, &budget); ok || budget != 0 {
		t.Fatalf("over-budget path construction = ok %v, remaining %d", ok, budget)
	}
	budget = cost
	got, ok := appendCSSLayerPathWithinBudget(parent, segment, &budget)
	want := appendCSSLayerPath(parent, segment)
	if !ok || got != want || budget != 0 {
		t.Fatalf("exact-budget path = %q, ok %v, remaining %d; want %q", got, ok, budget, want)
	}
}

func TestCSSLayerDuplicateAndAnonymousIdentity(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@layer named; @layer named { rect { fill: red; } } @layer named { circle { fill: blue; } } @layer { path { fill: green; } } @layer { ellipse { fill: black; } }", parent: root}
	root.children = []*svgNode{style}
	rules := collectCSSRules(root)
	if len(rules) != 4 {
		t.Fatalf("collectCSSRules() returned %d rules, want 4", len(rules))
	}
	if rules[0].layer != rules[1].layer {
		t.Fatalf("repeated named layer paths differ: %q != %q", rules[0].layer, rules[1].layer)
	}
	if rules[2].layer == "" || rules[3].layer == "" || rules[2].layer == rules[3].layer {
		t.Fatalf("anonymous layers must have distinct non-empty identities: %q, %q", rules[2].layer, rules[3].layer)
	}
	if rules[0].layerOrder != rules[1].layerOrder {
		t.Fatalf("repeated named layer order differs: %d != %d", rules[0].layerOrder, rules[1].layerOrder)
	}
	if rules[2].layerOrder == rules[3].layerOrder {
		t.Fatalf("anonymous layer order unexpectedly shared: %d", rules[2].layerOrder)
	}
}


// L1799: a resource-rejected stylesheet must not leak partial cascade-layer
// registrations into later style elements in the same SVG document.
func TestCSSLayerBudgetRollbackAcrossStyleElements(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	var oversized strings.Builder
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&oversized, "@layer layer%04d%s;", i, strings.Repeat("x", 72))
	}
	first := &svgNode{name: "style", text: "@layer rejected { rect { fill: blue; } }" + oversized.String(), parent: root}
	second := &svgNode{name: "style", text: "@layer surviving { rect { fill: red; } }", parent: root}
	root.children = []*svgNode{first, second}

	rules := collectCSSRules(root)
	if len(rules) != 1 {
		t.Fatalf("collectCSSRules() returned %d rules after rejecting oversized stylesheet, want 1", len(rules))
	}
	if rules[0].layer == "" || rules[0].layerOrder != 0 {
		t.Fatalf("later stylesheet inherited rejected layer registrations: layer=%q order=%d", rules[0].layer, rules[0].layerOrder)
	}
}


// L1800: layer-order statements establish first-declaration order for both
// top-level and nested layers, regardless of the later block encounter order.
func TestCSSLayerOrderStatementsPrecedeBlockOrder(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@layer first, second; @layer second { rect { fill: red; } } @layer first { circle { fill: blue; } } @layer outer { @layer child-first, child-second; @layer child-second { path { fill: green; } } @layer child-first { ellipse { fill: black; } } }", parent: root}
	root.children = []*svgNode{style}

	rules := collectCSSRules(root)
	if len(rules) != 4 {
		t.Fatalf("collectCSSRules() returned %d rules, want 4", len(rules))
	}
	orders := make(map[string]int, len(rules))
	for _, rule := range rules {
		orders[rule.selector] = rule.layerOrder
	}
	want := map[string]int{
		"rect": 1,
		"circle": 0,
		"path": 3,
		"ellipse": 2,
	}
	for selector, expected := range want {
		if got, ok := orders[selector]; !ok || got != expected {
			t.Errorf("layer order for %q = %d (present=%v), want %d; all=%v", selector, got, ok, expected, orders)
		}
	}
}


// L1801: normal declarations prefer the unlayered bucket, while important
// declarations reverse named-layer order and keep unlayered author styles last.
func TestCSSLayerCascadeImportantAndUnlayeredPrecedence(t *testing.T) {
	t.Run("normal unlayered beats named layers", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}}
		style := &svgNode{name: "style", text: "@layer base { rect { fill: red; } } @layer theme { rect { fill: blue; } } rect { fill: green; }", parent: root}
		target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
		root.children = []*svgNode{style, target}
		candidates := cssCascadeCandidates(target, "fill")
		var winner cssCascadeCandidate
		for _, candidate := range candidates {
			if winner.value == "" || cssCascadeCandidateWins(candidate, winner) {
				winner = candidate
			}
		}
		if winner.value != "green" || winner.layer != "" {
			t.Fatalf("normal winner = value %q layer %q, want unlayered green", winner.value, winner.layer)
		}
	})
	t.Run("earliest named important layer beats later and unlayered", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}}
		style := &svgNode{name: "style", text: "@layer base { rect { fill: red !important; } } @layer theme { rect { fill: blue !important; } } rect { fill: green !important; }", parent: root}
		target := &svgNode{name: "rect", attrs: map[string]string{"style": "fill: black !important"}, parent: root}
		root.children = []*svgNode{style, target}
		candidates := cssCascadeCandidates(target, "fill")
		var winner cssCascadeCandidate
		for _, candidate := range candidates {
			if winner.value == "" || cssCascadeCandidateWins(candidate, winner) {
				winner = candidate
			}
		}
		if winner.value != "red" || winner.layer == "" {
			t.Fatalf("important winner = value %q layer %q, want earliest named layer red", winner.value, winner.layer)
		}
	})
}


// L1802: declarations in a parent layer's implicit sublayer follow its
// nested layers for normal cascade order; important order is reversed.
func TestCSSNestedLayerParentAndChildCascadeOrder(t *testing.T) {
	t.Run("parent implicit sublayer follows nested layer", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}}
		style := &svgNode{name: "style", text: "@layer framework { @layer theme { rect { fill: blue; } } rect { fill: red; } }", parent: root}
		target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
		root.children = []*svgNode{style, target}
		candidates := cssCascadeCandidates(target, "fill")
		var winner cssCascadeCandidate
		for _, candidate := range candidates {
			if winner.value == "" || cssCascadeCandidateWins(candidate, winner) {
				winner = candidate
			}
		}
		if winner.value != "red" || winner.layer != "framework" {
			t.Fatalf("normal winner = value %q layer %q, want parent implicit sublayer red", winner.value, winner.layer)
		}
	})
	t.Run("nested layer wins reversed important order", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}}
		style := &svgNode{name: "style", text: "@layer framework { @layer theme { rect { fill: blue !important; } } rect { fill: red !important; } }", parent: root}
		target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
		root.children = []*svgNode{style, target}
		candidates := cssCascadeCandidates(target, "fill")
		var winner cssCascadeCandidate
		for _, candidate := range candidates {
			if winner.value == "" || cssCascadeCandidateWins(candidate, winner) {
				winner = candidate
			}
		}
		if winner.value != "blue" || winner.layer != "framework.theme" {
			t.Fatalf("important winner = value %q layer %q, want nested layer framework.theme", winner.value, winner.layer)
		}
	})
}


// L1803: dotted layer paths and nested block declarations share one named
// layer identity, while revert-layer only rolls back the innermost layer.
func TestCSSLayerDottedPathMatchesNestedBlocks(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@layer framework.theme { rect { fill: red; } } @layer framework { @layer theme { circle { fill: blue; } } }", parent: root}
	root.children = []*svgNode{style}
	rules := collectCSSRules(root)
	if len(rules) != 2 {
		t.Fatalf("collectCSSRules() returned %d rules, want 2", len(rules))
	}
	if rules[0].layer != rules[1].layer || rules[0].layerOrder != rules[1].layerOrder {
		t.Fatalf("dotted and nested layer declarations differ: (%q,%d) != (%q,%d)", rules[0].layer, rules[0].layerOrder, rules[1].layer, rules[1].layerOrder)
	}
	if rules[0].layer != "framework.theme" {
		t.Fatalf("canonical layer path = %q, want framework.theme", rules[0].layer)
	}
}

// A later sibling layer wins before a revert-layer declaration in an
// earlier nested layer can become the cascade winner.
func TestCSSCustomPropertyLaterSiblingLayerWinsBeforeNestedRevertLayer(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@layer framework { @layer theme { rect { --tone: #222222; } @layer dark { rect { --tone: revert-layer; } } } @layer base { rect { --tone: #111111; } } }", parent: root}
	target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
	root.children = []*svgNode{style, target}
	got, err := resolveCSSVariables(target, "var(--tone, fallback)")
	if err != nil {
		t.Fatalf("resolveCSSVariables() error = %v", err)
	}
	if got != "#111111" {
		t.Fatalf("resolved value = %q, want later sibling layer #111111; nested revert-layer is not the cascade winner", got)
	}
}


// L1804: anonymous nested layers have independent identities, and later
// stylesheets continue the document-wide first-declaration layer ordering.
func TestCSSAnonymousNestedLayersRemainDistinctAcrossStylesheets(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	first := &svgNode{name: "style", text: "@layer framework { @layer { rect { --tone: #111111; } } }", parent: root}
	second := &svgNode{name: "style", text: "@layer framework { @layer { rect { --tone: revert-layer; } } @layer theme { rect { --tone: #222222; } } }", parent: root}
	target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
	root.children = []*svgNode{first, second, target}

	got, err := resolveCSSVariables(target, "var(--tone, fallback)")
	if err != nil {
		t.Fatalf("resolveCSSVariables() error = %v", err)
	}
	if got != "#222222" {
		t.Fatalf("resolved value = %q, want named theme layer #222222 after anonymous-layer rollback", got)
	}

	rules := collectCSSRules(root)
	var frameworkTheme []cssStyleRule
	for _, rule := range rules {
		if rule.layer == "framework.theme" {
			frameworkTheme = append(frameworkTheme, rule)
		}
	}
	if len(frameworkTheme) != 1 {
		t.Fatalf("framework.theme rules = %d, want 1; anonymous layer must not alias named theme: %#v", len(frameworkTheme), frameworkTheme)
	}
}

func TestCSSLayerOrderContinuesAcrossStyleElements(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	first := &svgNode{name: "style", text: "@layer base { rect { fill: red; } } @layer theme { circle { fill: blue; } }", parent: root}
	second := &svgNode{name: "style", text: "@layer base { path { fill: green; } } @layer overlay { ellipse { fill: black; } }", parent: root}
	root.children = []*svgNode{first, second}

	rules := collectCSSRules(root)
	orders := make(map[string]int)
	layersBySelector := make(map[string]string)
	for _, rule := range rules {
		orders[rule.selector] = rule.layerOrder
		layersBySelector[rule.selector] = rule.layer
	}
	if len(rules) != 4 {
		t.Fatalf("collectCSSRules() returned %d rules, want 4: %#v", len(rules), rules)
	}
	if orders["rect"] != 0 || orders["path"] != 0 ||
		orders["circle"] != 1 || orders["ellipse"] != 2 {
		t.Fatalf("cross-stylesheet layer order = %#v, want base=0 theme=1 overlay=2", orders)
	}
	if layersBySelector["rect"] == "" || layersBySelector["rect"] != layersBySelector["path"] {
		t.Fatalf("same named layer across style elements has inconsistent identity: rect=%q path=%q", layersBySelector["rect"], layersBySelector["path"])
	}
	if layersBySelector["circle"] == layersBySelector["rect"] ||
		layersBySelector["ellipse"] == layersBySelector["rect"] ||
		layersBySelector["circle"] == layersBySelector["ellipse"] {
		t.Fatalf("distinct named layers share an identity: %#v", layersBySelector)
	}
}

// L1805: important revert-layer rolls back only the winning nested layer;
// anonymous layers participate in the same reversed important ordering.
func TestCSSImportantRevertLayerNestedScopeAndAnonymousOrder(t *testing.T) {
	t.Run("nested important rollback reveals parent layer", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}}
		style := &svgNode{name: "style", text: "@layer framework { @layer base { rect { --tone: #111111 !important; } } @layer theme { @layer dark { rect { --tone: revert-layer !important; } } } }", parent: root}
		target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
		root.children = []*svgNode{style, target}
		got, err := resolveCSSVariables(target, "var(--tone, fallback)")
		if err != nil {
			t.Fatalf("resolveCSSVariables() error = %v", err)
		}
		if got != "#111111" {
			t.Fatalf("resolved value = %q, want earlier important base layer #111111", got)
		}
	})
	t.Run("anonymous important layers reverse order independently", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}}
		style := &svgNode{name: "style", text: "@layer { rect { --tone: #222222 !important; } } @layer { rect { --tone: #333333 !important; } }", parent: root}
		target := &svgNode{name: "rect", attrs: map[string]string{}, parent: root}
		root.children = []*svgNode{style, target}
		got, err := resolveCSSVariables(target, "var(--tone, fallback)")
		if err != nil {
			t.Fatalf("resolveCSSVariables() error = %v", err)
		}
		if got != "#222222" {
			t.Fatalf("resolved value = %q, want first anonymous important layer #222222", got)
		}
	})
}


// L1806: malformed layer names and order statements are skipped without
// preventing subsequent valid layer rules from being collected.
func TestCSSInvalidLayerSyntaxRecoversAtNextRule(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{name: "style", text: "@layer invalid..path { rect { fill: red; } } @layer valid { circle { fill: blue; } } @layer first,,second; @layer later { path { fill: green; } }", parent: root}
	root.children = []*svgNode{style}
	rules := collectCSSRules(root)
	if len(rules) != 2 {
		t.Fatalf("collectCSSRules() returned %d rules, want 2 valid rules after malformed layer syntax: %#v", len(rules), rules)
	}
	if rules[0].selector != "circle" || rules[0].layer == "" || !strings.Contains(rules[0].layer, "valid") {
		t.Fatalf("first recovered rule = %#v, want circle in valid layer", rules[0])
	}
	if rules[1].selector != "path" || rules[1].layer == "" || !strings.Contains(rules[1].layer, "later") {
		t.Fatalf("second recovered rule = %#v, want path in later layer", rules[1])
	}
}


// appendCSSNamedLayerBudgetStyles registers distinct named layers in bounded
// style elements so the layer-count tests exercise the global layer cap rather
// than the independent per-stylesheet scan budget.
func appendCSSNamedLayerBudgetStyles(root *svgNode, count int) {
	const perStyle = 100
	for start := 0; start < count; start += perStyle {
		end := start + perStyle
		if end > count { end = count }
		names := make([]string, 0, end-start)
		for i := start; i < end; i++ { names = append(names, fmt.Sprintf("budget-%04d", i)) }
		root.children = append(root.children, &svgNode{
			name: "style", text: "@layer " + strings.Join(names, ", ") + ";", parent: root,
		})
	}
}

// appendCSSAnonymousLayerBudgetStyles keeps each style element below the
// cumulative rule-boundary scan budget while sharing the document-wide layer
// registry across style elements.
func appendCSSAnonymousLayerBudgetStyles(root *svgNode, count int) {
	const perStyle = 20
	for start := 0; start < count; start += perStyle {
		end := start + perStyle
		if end > count { end = count }
		var css strings.Builder
		for i := start; i < end; i++ { css.WriteString("@layer {}") }
		root.children = append(root.children, &svgNode{name: "style", text: css.String(), parent: root})
	}
}

// L1807: exhausting the global named-layer limit in a later stylesheet
// rolls back that stylesheet while preserving earlier style elements.
func TestCSSLayerCountLimitRollsBackAndAllowsNextStylesheet(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	appendCSSNamedLayerBudgetStyles(root, maxCSSLayerCount-1)
	root.children = append(root.children,
		&svgNode{name: "style", text: "@layer overflow { rect { fill: blue; } } @layer over-limit;", parent: root},
		&svgNode{name: "style", text: "@layer survivor { rect { fill: red; } }", parent: root},
	)
	rules := collectCSSRules(root)
	if len(rules) != 1 {
		t.Fatalf("collectCSSRules() returned %d rules, want only the following stylesheet rule: %#v", len(rules), rules)
	}
	if rules[0].layer == "" || !strings.Contains(rules[0].layer, "survivor") || rules[0].layerOrder != maxCSSLayerCount-1 {
		t.Fatalf("following stylesheet layer = %q order %d, want survivor at order %d", rules[0].layer, rules[0].layerOrder, maxCSSLayerCount-1)
	}
}


// L1808: anonymous layers consume the same document-wide layer-count
// budget as named layers, independent of the per-style scan budget.
func TestCSSAnonymousLayerCountLimitRollsBack(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	appendCSSAnonymousLayerBudgetStyles(root, maxCSSLayerCount-1)
	root.children = append(root.children,
		&svgNode{name: "style", text: "@layer {} @layer { rect { fill: black; } }", parent: root},
		&svgNode{name: "style", text: "@layer recovered { rect { fill: red; } }", parent: root},
	)
	rules := collectCSSRules(root)
	if len(rules) != 1 {
		t.Fatalf("collectCSSRules() returned %d rules, want only recovered stylesheet rule", len(rules))
	}
	if rules[0].layer == "" || !strings.Contains(rules[0].layer, "recovered") || rules[0].layerOrder != maxCSSLayerCount-1 {
		t.Fatalf("recovered layer = %q order %d, want recovered at order %d", rules[0].layer, rules[0].layerOrder, maxCSSLayerCount-1)
	}
}

// L1809: a comma-separated layer-order statement must not publish a prefix
// of its registrations when a later member crosses the global layer cap.
func TestCSSLayerOrderStatementRegistrationIsAtomicAtLayerLimit(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	appendCSSNamedLayerBudgetStyles(root, maxCSSLayerCount-1)
	root.children = append(root.children,
		&svgNode{name: "style", text: "rect { fill: blue; } @layer overflow-first, overflow-second;", parent: root},
		&svgNode{name: "style", text: "@layer survivor { rect { fill: red; } }", parent: root},
	)
	rules := collectCSSRules(root)
	if len(rules) != 1 {
		t.Fatalf("collectCSSRules() returned %d rules, want only the recovered stylesheet rule: %#v", len(rules), rules)
	}
	if rules[0].layer == "" || !strings.Contains(rules[0].layer, "survivor") {
		t.Fatalf("recovered rule layer = %q, want survivor", rules[0].layer)
	}
	if rules[0].layerOrder != maxCSSLayerCount-1 {
		t.Fatalf("recovered layer order = %d, want %d; partial registration from rejected list may have leaked", rules[0].layerOrder, maxCSSLayerCount-1)
	}
}


// L1810: a malformed later member invalidates the complete layer-order list;
// valid prefixes must not be registered before parsing the full list.
func TestCSSMalformedLayerOrderListDoesNotRegisterPrefix(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{
		name: "style",
		text: "@layer should-not-register, invalid..member; @layer recovered { rect { fill: red; } }",
		parent: root,
	}
	root.children = []*svgNode{style}
	rules := collectCSSRules(root)
	if len(rules) != 1 {
		t.Fatalf("collectCSSRules() returned %d rules, want the rule after malformed layer-order list: %#v", len(rules), rules)
	}
	if rules[0].selector != "rect" || rules[0].layer == "" || !strings.Contains(rules[0].layer, "recovered") {
		t.Fatalf("recovered rule = %#v, want rect in recovered layer", rules[0])
	}
	if rules[0].layerOrder != 0 {
		t.Fatalf("recovered layer order = %d, want 0; malformed list prefix may have been registered", rules[0].layerOrder)
	}
}


// L1811: escaped dots inside CSS identifiers are distinct from nesting dots;
// equivalent dotted and nested spellings share identity, while sibling
// parents and escaped-segment boundaries remain isolated.
func TestCSSLayerEscapedDotIdentityAndParentIsolation(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	style := &svgNode{
		name: "style",
		text: "@layer outer\\.escaped.inner { rect { fill: red; } } " +
			"@layer outer\\.escaped { @layer inner { circle { fill: blue; } } } " +
			"@layer outer { @layer escaped.inner { path { fill: green; } } } " +
			"@layer other { @layer inner { ellipse { fill: black; } } }",
		parent: root,
	}
	root.children = []*svgNode{style}
	rules := collectCSSRules(root)
	if len(rules) != 4 {
		t.Fatalf("collectCSSRules() returned %d rules, want 4: %#v", len(rules), rules)
	}
	if rules[0].layer != rules[1].layer || rules[0].layerOrder != rules[1].layerOrder {
		t.Fatalf("escaped dotted and nested paths differ: (%q,%d) != (%q,%d)",
			rules[0].layer, rules[0].layerOrder, rules[1].layer, rules[1].layerOrder)
	}
	if rules[0].layer == rules[2].layer || rules[0].layerOrder == rules[2].layerOrder {
		t.Fatalf("escaped dot was confused with a nesting boundary: escaped path=(%q,%d), nested path=(%q,%d)",
			rules[0].layer, rules[0].layerOrder, rules[2].layer, rules[2].layerOrder)
	}
	if rules[2].layer == rules[3].layer || rules[2].layerOrder == rules[3].layerOrder {
		t.Fatalf("same child name under different parents was aliased: left=(%q,%d), right=(%q,%d)",
			rules[2].layer, rules[2].layerOrder, rules[3].layer, rules[3].layerOrder)
	}
}


// L1812: CSS hexadecimal and simple escapes are charged by their complete
// source spelling, decoded without losing identifier boundaries, and do not
// turn escaped commas into layer-list separators.
func TestCSSLayerEscapedIdentifierBudgetAndListBoundaries(t *testing.T) {
	rawName := `theme\2e dark`
	budget := len(rawName)
	parts, ok := parseCSSLayerNameWithinBudget(rawName, &budget)
	if !ok || len(parts) != 1 || parts[0] != "theme.dark" || budget != 0 {
		t.Fatalf("hex-escaped identifier = %#v, ok=%v remaining=%d; want one decoded segment theme.dark", parts, ok, budget)
	}

	rawList := `one\,two,three`
	budget = len(rawList)
	names, ok := splitCSSLayerNameListWithinBudget(rawList, &budget)
	if !ok || len(names) != 2 || names[0] != `one\,two` || names[1] != "three" || budget != 0 {
		t.Fatalf("escaped-comma layer list = %#v, ok=%v remaining=%d; want two members", names, ok, budget)
	}
	budget = len(names[0])
	parts, ok = parseCSSLayerNameWithinBudget(names[0], &budget)
	if !ok || len(parts) != 1 || parts[0] != "one,two" || budget != 0 {
		t.Fatalf("simple-escaped comma identifier = %#v, ok=%v remaining=%d; want one decoded segment one,two", parts, ok, budget)
	}

	budget = len(`bad\`)
	if _, ok := parseCSSLayerNameWithinBudget(`bad\`, &budget); ok {
		t.Fatal("trailing backslash must not be accepted as a complete CSS layer identifier")
	}
}

// L1813: repeated declarations reuse existing layer identities, while each
// previously unseen segment in a nested path consumes one global layer slot.
func TestCSSLayerDuplicateReuseAndNestedPathCountLimit(t *testing.T) {
	t.Run("duplicate path does not consume another global slot", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}}
		appendCSSNamedLayerBudgetStyles(root, maxCSSLayerCount-1)
		root.children = append(root.children, &svgNode{name: "style", text: "@layer budget-0000; @layer budget-0000; @layer survivor { rect { fill: red; } }", parent: root})
		rules := collectCSSRules(root)
		if len(rules) != 1 { t.Fatalf("collectCSSRules() returned %d rules, want only survivor rule", len(rules)) }
		if rules[0].layer == "" || !strings.Contains(rules[0].layer, "survivor") || rules[0].layerOrder != maxCSSLayerCount-1 { t.Fatalf("survivor layer=%q order=%d, want order %d", rules[0].layer, rules[0].layerOrder, maxCSSLayerCount-1) }
	})
	t.Run("nested intermediate segments consume slots and rollback atomically", func(t *testing.T) {
		root := &svgNode{name: "svg", attrs: map[string]string{}}
		appendCSSNamedLayerBudgetStyles(root, maxCSSLayerCount-3)
		root.children = append(root.children,
			&svgNode{name: "style", text: "@layer outer.inner.leaf { rect { fill: blue; } } @layer overflow { circle { fill: black; } }", parent: root},
			&svgNode{name: "style", text: "@layer survivor { path { fill: red; } }", parent: root},
		)
		rules := collectCSSRules(root)
		if len(rules) != 1 { t.Fatalf("collectCSSRules() returned %d rules, want only following stylesheet rule: %#v", len(rules), rules) }
		if rules[0].selector != "path" || rules[0].layer == "" || !strings.Contains(rules[0].layer, "survivor") { t.Fatalf("recovered rule=%#v, want path in survivor layer", rules[0]) }
		if rules[0].layerOrder != maxCSSLayerCount-3 { t.Fatalf("survivor layer order=%d, want %d; nested partial registrations leaked", rules[0].layerOrder, maxCSSLayerCount-3) }
	})
}

// L1814: layer identity is document-wide across stylesheets, while
// anonymous layers and equal child names under different parents stay distinct.
func TestCSSLayerIdentityAcrossStylesheets(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	first := &svgNode{name: "style", text: "@layer shared.child { rect { fill: red; } } @layer left.child { circle { fill: blue; } } @layer { path { fill: green; } }", parent: root}
	second := &svgNode{name: "style", text: "@layer shared.child { ellipse { fill: black; } } @layer right.child { polygon { fill: orange; } } @layer { line { stroke: purple; } }", parent: root}
	root.children = []*svgNode{first, second}
	rules := collectCSSRules(root)
	if len(rules) != 6 { t.Fatalf("collectCSSRules() returned %d rules, want 6: %#v", len(rules), rules) }
	bySelector := make(map[string]cssStyleRule, len(rules))
	for _, rule := range rules { bySelector[rule.selector] = rule }
	for _, selector := range []string{"rect", "circle", "path", "ellipse", "polygon", "line"} { if _, ok := bySelector[selector]; !ok { t.Fatalf("missing %q rule: %#v", selector, rules) } }
	if bySelector["rect"].layer != bySelector["ellipse"].layer || bySelector["rect"].layerOrder != bySelector["ellipse"].layerOrder { t.Fatalf("same named path across stylesheets lost identity: rect=%#v ellipse=%#v", bySelector["rect"], bySelector["ellipse"]) }
	if bySelector["circle"].layer == bySelector["polygon"].layer || bySelector["circle"].layerOrder == bySelector["polygon"].layerOrder { t.Fatalf("same child name under distinct parents was aliased: circle=%#v polygon=%#v", bySelector["circle"], bySelector["polygon"]) }
	if bySelector["path"].layer == bySelector["line"].layer || bySelector["path"].layerOrder == bySelector["line"].layerOrder { t.Fatalf("anonymous layers in separate stylesheets must have independent identities: path=%#v line=%#v", bySelector["path"], bySelector["line"]) }
}

// L1815: nested layer flattening is parent-grouped and post-order, even when
// a child is first declared after a later top-level sibling or in another sheet.
func TestCSSLayerFlatteningGroupsLateChildrenBeforeParentAndNextSibling(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	first := &svgNode{name: "style", text: "@layer outer { @layer early { rect { fill: red; } } } @layer sibling { circle { fill: blue; } }", parent: root}
	second := &svgNode{name: "style", text: "@layer outer { path { fill: green; } @layer late { ellipse { fill: black; } } }", parent: root}
	root.children = []*svgNode{first, second}
	rules := collectCSSRules(root)
	if len(rules) != 4 { t.Fatalf("collectCSSRules() returned %d rules, want 4: %#v", len(rules), rules) }
	want := map[string]int{"rect": 0, "ellipse": 1, "path": 2, "circle": 3}
	got := make(map[string]int, len(rules))
	for _, rule := range rules { got[rule.selector] = rule.layerOrder }
	for selector, order := range want { if actual, ok := got[selector]; !ok || actual != order { t.Errorf("layer order for %q = %d (present=%v), want %d; all=%v", selector, actual, ok, order, got) } }
	if got["rect"] == got["ellipse"] || got["ellipse"] == got["path"] || got["path"] == got["circle"] { t.Fatalf("flattened layer order is not strictly grouped: %v", got) }
}

 
// L1816: important layer reversal, parent/child precedence, unlayered
// placement, and source order within one layer are checked together.
func TestCSSImportantLayerCascadeAcrossStylesheetsAndNestedLayers(t *testing.T) {
 t.Run("earliest nested important layer wins across all later buckets", func(t *testing.T) {
  root := &svgNode{name:"svg", attrs:map[string]string{}}
  first := &svgNode{name:"style", text:"@layer outer { @layer early { rect { fill: blue !important; } } rect { fill: red !important; } }", parent:root}
  second := &svgNode{name:"style", text:"@layer later { rect { fill: green !important; } } rect { fill: black !important; }", parent:root}
  target := &svgNode{name:"rect", attrs:map[string]string{"style":"fill: white !important"}, parent:root}
  root.children = []*svgNode{first, second, target}
  candidates := cssCascadeCandidates(target,"fill")
  var winner cssCascadeCandidate
  for _, candidate := range candidates { if winner.value == "" || cssCascadeCandidateWins(candidate,winner) { winner = candidate } }
  if winner.value != "blue" || winner.layer == "" || !strings.Contains(winner.layer,"early") {
   t.Fatalf("important winner = %#v, want earliest nested layer blue",winner)
  }
 })
 t.Run("later stylesheet declaration wins within the same layer", func(t *testing.T) {
  root := &svgNode{name:"svg", attrs:map[string]string{}}
  first := &svgNode{name:"style", text:"@layer shared { rect { fill: red !important; } }", parent:root}
  second := &svgNode{name:"style", text:"@layer shared { rect { fill: blue !important; } }", parent:root}
  target := &svgNode{name:"rect", attrs:map[string]string{}, parent:root}
  root.children = []*svgNode{first,second,target}
  candidates := cssCascadeCandidates(target,"fill")
  var winner cssCascadeCandidate
  for _, candidate := range candidates { if winner.value == "" || cssCascadeCandidateWins(candidate,winner) { winner = candidate } }
  if winner.value != "blue" || winner.layer == "" {
   t.Fatalf("same-layer important winner = %#v, want later stylesheet blue",winner)
  }
 })
}


// L1817: revert-layer removes declarations from the complete named layer,
// including matching declarations contributed by later stylesheet elements.
func TestCSSRevertLayerRemovesSameNamedLayerAcrossStylesheets(t *testing.T) {
 root := &svgNode{name:"svg", attrs:map[string]string{}}
 first := &svgNode{name:"style", text:"@layer base { rect { --tone: #111111; } } @layer theme { rect { --tone: #222222; } }", parent:root}
 second := &svgNode{name:"style", text:"@layer theme { rect { --tone: revert-layer; } }", parent:root}
 target := &svgNode{name:"rect", attrs:map[string]string{}, parent:root}
 root.children = []*svgNode{first,second,target}
 got, err := resolveCSSVariables(target,"var(--tone, fallback)")
 if err != nil { t.Fatalf("resolveCSSVariables() error = %v",err) }
 if got != "#111111" { t.Fatalf("resolved value = %q, want base layer #111111 after complete theme rollback",got) }
}


// L1818: exhausting a layer rollback falls through to inherited computed
// values, while an invalid winning var() value does not reveal lower layers.
func TestCSSRevertLayerInheritanceAndInvalidVarBoundary(t *testing.T) {
 t.Run("rollback to inherited value preserves parent computation scope",func(t *testing.T) {
  root:=&svgNode{name:"svg",attrs:map[string]string{}}
  parent:=&svgNode{name:"g",parent:root,attrs:map[string]string{"style":"--tone: var(--descendant-tone, #123456)"}}
  style:=&svgNode{name:"style",parent:root,text:"@layer theme { rect { --tone: revert-layer; } }"}
  child:=&svgNode{name:"rect",parent:parent,attrs:map[string]string{"style":"--descendant-tone: #abcdef"}}
  root.children=[]*svgNode{style,parent}
  parent.children=[]*svgNode{child}
  got,err:=resolveCSSVariables(child,"var(--tone, fallback)")
  if err!=nil { t.Fatalf("resolveCSSVariables() error = %v",err) }
  if got!="#123456" { t.Fatalf("resolved value = %q, want inherited parent-computed #123456",got) }
 })
 t.Run("invalid winning substitution does not expose lower layer",func(t *testing.T) {
  root:=&svgNode{name:"svg",attrs:map[string]string{}}
  style:=&svgNode{name:"style",parent:root,text:"@layer base { rect { --tone: #123456; } } @layer theme { rect { --tone: var(--missing-tone); } }"}
  child:=&svgNode{name:"rect",parent:root,attrs:map[string]string{}}
  root.children=[]*svgNode{style,child}
  got,err:=resolveCSSVariables(child,"var(--tone, fallback)")
  if err!=nil { t.Fatalf("resolveCSSVariables() error = %v",err) }
  if got!="fallback" { t.Fatalf("resolved value = %q, want use-site fallback; invalid winner must not expose base layer",got) }
 })
}


// External paint servers keep their source DOM custom-property inheritance,
 // then consult the consuming Use host when the source tree has no definition.
func TestGradientExternalResourceCustomPropertyLookupUsesDOMThenUseHost(t *testing.T) {
	root := &svgNode{name: "svg", attrs: map[string]string{"style": "--resource-tone: #123456"}}
	defs := &svgNode{name: "defs", parent: root, attrs: map[string]string{}}
	shape := &svgNode{name: "g", parent: defs, attrs: map[string]string{"id": "shape"}}
	gradient := &svgNode{name: "linearGradient", parent: defs, attrs: map[string]string{"id": "external"}}
	stop := &svgNode{name: "stop", parent: gradient, attrs: map[string]string{}}
	use := &svgNode{name: "use", parent: root, attrs: map[string]string{"style": "--host-tone: #abcdef"}}
	instance := &svgNode{name: "g", attrs: map[string]string{}}
	root.children = []*svgNode{defs, use}
	defs.children = []*svgNode{shape, gradient}
	gradient.children = []*svgNode{stop}

	scopes := []cssCustomPropertyScope{{host: use, targetRoot: shape, instanceRoot: instance}}
	for _, tc := range []struct {
		name string
		expr string
		want string
	}{
		{name: "resource DOM ancestry wins", expr: "var(--resource-tone)", want: "#123456"},
		{name: "Use host supplies missing property", expr: "var(--host-tone)", want: "#abcdef"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := resolveCSSCustomPropertiesWithFallbacks(stop, scopes, tc.expr, 0)
			if !ok || got != tc.want {
				t.Fatalf("resolved %q = %q, %v; want %q", tc.expr, got, ok, tc.want)
			}
		})
	}
}

// L1739: Gradient dependency discovery resolves paint URLs supplied through
// CSS custom properties inherited from each Use host. The referenced subtree
// must rebuild the external Gradient in the host's custom-property scope.
func TestGradientUseHostCustomPropertyDiscoversExternalPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="8" viewBox="0 0 20 8">
		<defs>
			<linearGradient id="shared-paint">
				<stop offset="0" stop-color="var(--instance-stop)"/>
				<stop offset="1" stop-color="var(--instance-stop)"/>
			</linearGradient>
			<g id="shape"><rect width="10" height="8" fill="var(--instance-paint)"/></g>
		</defs>
		<use href="#shape" x="0" style="--instance-paint: url(#shared-paint); --instance-stop: #ff0000"/>
		<use href="#shape" x="10" style="--instance-paint: url(#shared-paint); --instance-stop: #0000ff"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 8})
	if err != nil { t.Fatalf("Render(Use-host custom-property Gradient reference): %v", err) }
	for _, tc := range []struct {
		name string
		x int
		want color.NRGBA
	}{
		{name: "first Use host", x: 4, want: color.NRGBA{R: 255, A: 255}},
		{name: "second Use host", x: 15, want: color.NRGBA{B: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := color.NRGBAModel.Convert(img.At(tc.x, 4)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("Use-host custom-property Gradient pixel = %#v, want %#v", got, tc.want)
			}
		})
	}
}

// L2321: SVG radial-gradient r/fr are lengths; em/ex resolve against the
// computed font metrics of the gradient definition, not the referencing shape.
func TestUserSpaceRadialGradientFontRelativeRadii(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<g style="font-size:20px">
			<defs><radialGradient id="g" gradientUnits="userSpaceOnUse" cx="50" cy="50" r="2em" fr="1ex">
				<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
			</radialGradient></defs>
		</g>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	got := parseGradientsWithViewport(root, 100, 100)["g"]
	if got == nil {
		t.Fatal("radial gradient was not resolved")
	}
	if got.r != 40 || got.fr != 10 {
		t.Fatalf("font-relative radii = r:%g fr:%g, want r:40 fr:10", got.r, got.fr)
	}
}


// SVG userSpaceOnUse gradient coordinates are lengths, not just unitless
// numbers. Font-relative units apply to linear and radial coordinates alike.
func TestUserSpaceGradientCoordinatesResolveFontRelativeLengths(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<g style="font-size:20px">
			<defs>
				<linearGradient id="linear" gradientUnits="userSpaceOnUse" x1="1em" y1="2ex" x2="3em" y2="4ex">
					<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
				</linearGradient>
				<radialGradient id="radial" gradientUnits="userSpaceOnUse" cx="1em" cy="2ex" r="3em" fx="4em" fy="5ex" fr="1ex">
					<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
				</radialGradient>
			</defs>
		</g>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	gradients := parseGradientsWithViewport(root, 100, 100)
	linear, radial := gradients["linear"], gradients["radial"]
	if linear == nil || radial == nil {
		t.Fatalf("gradients not resolved: linear=%v radial=%v", linear != nil, radial != nil)
	}
	if linear.x1 != 20 || linear.y1 != 20 || linear.x2 != 60 || linear.y2 != 40 {
		t.Fatalf("linear coordinates = (%g,%g)-(%g,%g), want (20,20)-(60,40)", linear.x1, linear.y1, linear.x2, linear.y2)
	}
	if radial.cx != 20 || radial.cy != 20 || radial.r != 60 || radial.fx != 80 || radial.fy != 50 || radial.fr != 10 {
		t.Fatalf("radial coordinates = cx:%g cy:%g r:%g fx:%g fy:%g fr:%g, want 20,20,60,80,50,10", radial.cx, radial.cy, radial.r, radial.fx, radial.fy, radial.fr)
	}
}


// Gradient coordinate grammar depends on gradientUnits: user space accepts
// lengths, while objectBoundingBox accepts only normalized numbers/percentages.
func TestGradientCoordinateLengthGrammar(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw string
		units string
		fontSize float64
		xHeight float64
		fallback float64
		want float64
	}{
		{name:"user-space inches", raw:"1in", units:"userSpaceOnUse", fallback:-7, want:96},
		{name:"user-space centimeters", raw:"2.54cm", units:"userSpaceOnUse", fallback:-7, want:96},
		{name:"user-space millimeters", raw:"25.4mm", units:"userSpaceOnUse", fallback:-7, want:96},
		{name:"user-space points", raw:"72pt", units:"userSpaceOnUse", fallback:-7, want:96},
		{name:"user-space picas", raw:"6pc", units:"userSpaceOnUse", fallback:-7, want:96},
		{name:"user-space percentage", raw:"50%", units:"userSpaceOnUse", fallback:-7, want:0.5},
		{name:"object-box number", raw:"0.25", units:"objectBoundingBox", fallback:-7, want:0.25},
		{name:"object-box percentage", raw:"25%", units:"objectBoundingBox", fallback:-7, want:0.25},
		{name:"object-box rejects pixels", raw:"12px", units:"objectBoundingBox", fallback:-7, want:-7},
		{name:"object-box rejects em", raw:"2em", units:"objectBoundingBox", fontSize:20, fallback:-7, want:-7},
		{name:"user-space rejects unknown unit", raw:"2qu", units:"userSpaceOnUse", fallback:-7, want:-7},
		{name:"user-space rejects malformed em", raw:"2emx", units:"userSpaceOnUse", fontSize:20, fallback:-7, want:-7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := parseGradientLength(tc.raw, tc.fallback, tc.units, tc.fontSize, tc.xHeight)
			if got != tc.want {
				t.Fatalf("parseGradientLength(%q, %q) = %g, want %g", tc.raw, tc.units, got, tc.want)
			}
		})
	}
}

func TestGradientFontRelativeLengthFallbacks(t *testing.T) {
	if got := parseGradientLength("2ex", -1, "userSpaceOnUse", 20, 0); got != 20 {
		t.Fatalf("missing x-height fallback = %g, want 20 (1em)", got)
	}
	if got := parseGradientLength("2ex", -1, "userSpaceOnUse", 20, math.NaN()); got != 20 {
		t.Fatalf("non-finite x-height fallback = %g, want 20 (1em)", got)
	}
	if got := parseGradientLength("2em", -1, "userSpaceOnUse", 0, 10); got != -1 {
		t.Fatalf("invalid font-size fallback = %g, want -1", got)
	}
}

// User-space gradient percentages resolve against the viewport axis selected
// by each coordinate; radial radii use the normalized viewport diagonal.
func TestGradientViewportPercentageCoordinateBases(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="linear" gradientUnits="userSpaceOnUse" x1="25%" y1="50%" x2="75%" y2="100%"/>
			<radialGradient id="radial" gradientUnits="userSpaceOnUse" cx="25%" cy="50%" r="50%" fx="75%" fy="100%" fr="25%"/>
			<linearGradient id="object-box" gradientUnits="objectBoundingBox" x1="25%" y1="50%" x2="75%" y2="100%"/>
		</defs>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}

	const viewportWidth, viewportHeight = 200.0, 100.0
	gradients := parseGradientsWithViewport(root, viewportWidth, viewportHeight)
	linear, radial, objectBox := gradients["linear"], gradients["radial"], gradients["object-box"]
	if linear == nil || radial == nil || objectBox == nil {
		t.Fatalf("gradient resolution failed: linear=%v radial=%v object-box=%v", linear != nil, radial != nil, objectBox != nil)
	}

	if linear.x1 != 50 || linear.y1 != 50 || linear.x2 != 150 || linear.y2 != 100 {
		t.Fatalf("linear viewport percentages = (%g,%g)-(%g,%g), want (50,50)-(150,100)", linear.x1, linear.y1, linear.x2, linear.y2)
	}

	diagonal := math.Hypot(viewportWidth, viewportHeight) / math.Sqrt2
	if radial.cx != 50 || radial.cy != 50 || radial.fx != 150 || radial.fy != 100 ||
		math.Abs(radial.r-diagonal*0.5) > 1e-9 || math.Abs(radial.fr-diagonal*0.25) > 1e-9 {
		t.Fatalf("radial viewport percentages = cx:%g cy:%g fx:%g fy:%g r:%g fr:%g, want 50,50,150,100,%g,%g",
			radial.cx, radial.cy, radial.fx, radial.fy, radial.r, radial.fr, diagonal*0.5, diagonal*0.25)
	}

	if objectBox.x1 != .25 || objectBox.y1 != .5 || objectBox.x2 != .75 || objectBox.y2 != 1 {
		t.Fatalf("objectBoundingBox percentages were viewport-scaled: (%g,%g)-(%g,%g), want (.25,.5)-(.75,1)",
			objectBox.x1, objectBox.y1, objectBox.x2, objectBox.y2)
	}
}

// Exercise zero-radius radial-gradient boundary behavior through SVG parsing,
// not only by constructing the internal gradient representation directly.
func TestParsedZeroRadiusRadialGradientBoundary(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<radialGradient id="zero" gradientUnits="userSpaceOnUse" cx="12" cy="8" r="0" fr="0">
				<stop stop-color="#ff0000"/><stop offset="1" stop-color="#00c880" stop-opacity=".5"/>
			</radialGradient>
			<radialGradient id="zero-with-focal-radius" gradientUnits="userSpaceOnUse" r="0" fr=".1">
				<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
			</radialGradient>
			<radialGradient id="equal-focal-and-end-circles" gradientUnits="userSpaceOnUse" cx="4" cy="6" fx="4" fy="6" r=".25" fr=".25">
				<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
			</radialGradient>
			<radialGradient id="negative-end-radius" gradientUnits="userSpaceOnUse" r="-.25">
				<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
			</radialGradient>
			<radialGradient id="negative-focal-radius" gradientUnits="userSpaceOnUse" r=".5" fr="-.1">
				<stop stop-color="red"/><stop offset="1" stop-color="blue"/>
			</radialGradient>
		</defs>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}

	gradients := parseGradients(root)
	zero := gradients["zero"]
	if zero == nil || zero.r != 0 || zero.fr != 0 {
		t.Fatalf("parsed zero-radius gradient = %#v, want r=0 and fr=0", zero)
	}
	want := color.NRGBA{G: 200, B: 128, A: 128}
	if got := zero.sample(100, -50, image.Rect(0, 0, 1, 1), matrix{}); got != want {
		t.Fatalf("parsed zero-radius gradient sample = %#v, want final stop %#v", got, want)
	}

	contained := gradients["zero-with-focal-radius"]
	if contained == nil || contained.r != 0 || contained.fr != .1 {
		t.Fatalf("parsed zero-radius/positive-focal-radius gradient = %#v, want r=0 and fr=.1", contained)
	}
	if got := contained.sample(0, 0, image.Rect(0, 0, 1, 1), identity()); got != nil {
		t.Fatalf("zero end radius with positive focal radius produced paint %#v, want no paint", got)
	}

	equal := gradients["equal-focal-and-end-circles"]
	if equal == nil || equal.r != .25 || equal.fr != .25 {
		t.Fatalf("equal focal/end circles = %#v, want r=fr=.25", equal)
	}
	if got := equal.sample(4, 6, image.Rect(0, 0, 1, 1), identity()); got != nil {
		t.Fatalf("coincident equal focal/end circles produced paint %#v, want no gradient", got)
	}

	for _, id := range []string{"negative-end-radius", "negative-focal-radius"} {
		if got := gradients[id]; got == nil {
			t.Fatalf("negative-radius gradient %q was not parsed", id)
		} else if paint := got.sample(0, 0, image.Rect(0, 0, 1, 1), identity()); paint != nil {
			t.Fatalf("negative-radius gradient %q produced paint %#v, want no paint", id, paint)
		}
	}
}



func TestSVG11RadialGradientFocalPointRelocation(t *testing.T) {
	cases := []struct {
		name string
		fx, fy, wantX, wantY float64
	}{
		{name: "inside", fx: 3, fy: 4, wantX: 3, wantY: 4},
		{name: "on circle", fx: 6, fy: 8, wantX: 6, wantY: 8},
		{name: "outside circle", fx: 12, fy: 16, wantX: 6, wantY: 8},
		{name: "zero direction", fx: 0, fy: 0, wantX: 0, wantY: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x, y := relocateSVG11RadialFocalPoint(0, 0, tc.fx, tc.fy, 10)
			if math.Abs(x-tc.wantX) > 1e-12 || math.Abs(y-tc.wantY) > 1e-12 {
				t.Fatalf("relocated focus = (%g,%g), want (%g,%g)", x, y, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestSVGVersionOptionValidation(t *testing.T) {
	if _, err := Render([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>`), Options{Width: 1, Height: 1, SVGVersion: SVGVersion(255)}); !errors.Is(err, ErrInvalidSVGVersion) {
		t.Fatalf("invalid SVG version error = %v, want %v", err, ErrInvalidSVGVersion)
	}
}

func TestSVG11RadialGradientProfileIgnoresFocalCircleRadius(t *testing.T) {
	gradient := &svgGradient{kind: "radialGradient", fx: 12, fy: 16, cx: 0, cy: 0, r: 10, fr: 4}
	gradients := map[string]*svgGradient{"g": gradient}
	applyGradientSVGVersion(gradients, SVGVersion11)
	if !gradient.svg11FocalPointRelocation {
		t.Fatal("SVG 1.1 profile did not enable focal-point relocation")
	}
	if gradient.fr != 4 {
		t.Fatalf("profile application mutated parsed fr = %g, want original 4", gradient.fr)
	}
}


func TestRenderRadialGradientSVG11ProfileRelocatesOutsideFocalPoint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
		<defs><radialGradient id="g" gradientUnits="userSpaceOnUse" cx="10" cy="10" r="5" fx="20" fy="10">
			<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
		</radialGradient></defs>
		<rect width="20" height="20" fill="url(#g)"/>
	</svg>`)
	v2 := DefaultOptions()
	v2.Width, v2.Height = 20, 20
	img2, err := Render(src, v2)
	if err != nil { t.Fatal(err) }
	v11 := v2
	v11.SVGVersion = SVGVersion11
	img11, err := Render(src, v11)
	if err != nil { t.Fatal(err) }
	p2 := color.NRGBAModel.Convert(img2.At(10, 10)).(color.NRGBA)
	p11 := color.NRGBAModel.Convert(img11.At(10, 10)).(color.NRGBA)
	if p2.A == p11.A && p2.R == p11.R && p2.G == p11.G && p2.B == p11.B {
		t.Fatalf("SVG 1.1 focal relocation produced same center pixel as SVG 2: v2=%#v v11=%#v", p2, p11)
	}
}



// SVG numeric/enum attributes use XML whitespace, not the broader Unicode
// whitespace set. NBSP must remain part of the token and make it invalid.
func TestGradientAttributesUseSVGWhitespaceOnly(t *testing.T) {
	const nbsp = "\u00a0"
	for _, tc := range []struct {
		name string
		raw string
		units string
		want float64
	}{
		{name: "XML whitespace percentage", raw: " \t50%\r\n", units: "userSpaceOnUse", want: .5},
		{name: "NBSP prefix percentage rejected", raw: nbsp + "50%", units: "userSpaceOnUse", want: -7},
		{name: "NBSP suffix percentage rejected", raw: "50%" + nbsp, units: "userSpaceOnUse", want: -7},
		{name: "NBSP around object box number rejected", raw: nbsp + "0.5", units: "objectBoundingBox", want: -7},
		{name: "XML whitespace object box number", raw: " \t0.5\r\n", units: "objectBoundingBox", want: .5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseGradientLength(tc.raw, -7, tc.units, 16, 8); got != tc.want {
				t.Fatalf("parseGradientLength(%q, %q) = %g, want %g", tc.raw, tc.units, got, tc.want)
			}
		})
	}
	if got := parseGradientOffset("0.5" + nbsp); got != 0 {
		t.Fatalf("NBSP-suffixed stop offset = %g, want invalid-offset fallback 0", got)
	}
	if got := gradientUnitsValue(nbsp + "userSpaceOnUse"); got != "objectBoundingBox" {
		t.Fatalf("NBSP-prefixed gradientUnits = %q, want initial value objectBoundingBox", got)
	}
	if got := gradientSpreadMethodValue("repeat" + nbsp); got != "pad" {
		t.Fatalf("NBSP-suffixed spreadMethod = %q, want initial value pad", got)
	}
}

func TestGradientHrefUsesEffectiveXMLBaseDocumentIdentity(t *testing.T) {
	tests := []struct { name, xmlBase string; wantBlue bool }{
		{name: "relative base remains current document", xmlBase: "drawing.svg", wantBlue: true},
		{name: "relative base points to another resource", xmlBase: "assets/", wantBlue: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			derivedStops := ""
			paintBase := ""
			if !tc.wantBlue {
				derivedStops = "<stop offset=\"0\" stop-color=\"red\"/><stop offset=\"1\" stop-color=\"red\"/>"
				// Keep the paint-server lookup in this SVG document while the
				// Gradient's own href inherits the external assets/ XML Base.
				paintBase = " xml:base=\"../drawing.svg\""
			}
			src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"4\" height=\"4\" xml:base=\"" + tc.xmlBase + "\">" +
				"<defs><linearGradient id=\"base\"><stop offset=\"0\" stop-color=\"blue\"/><stop offset=\"1\" stop-color=\"blue\"/></linearGradient>" +
				"<linearGradient id=\"derived\" href=\"#base\">" + derivedStops + "</linearGradient></defs>" +
				"<rect" + paintBase + " width=\"4\" height=\"4\" fill=\"url(#derived)\"/></svg>")
			img, err := Render(src, Options{Width: 4, Height: 4, BaseURI: "https://example.test/drawing.svg"})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
			if tc.wantBlue {
				if got.B < 240 || got.R > 10 || got.A < 240 { t.Fatalf("same-document Gradient href pixel = %#v, want opaque blue", got) }
			} else if got.R < 240 || got.B > 10 || got.A < 240 {
				t.Fatalf("external-resource Gradient href must not inherit local stops: %#v, want opaque red", got)
			}
		})
	}
}

// SVG numeric tokens use XML whitespace only. The generic CSS length helper
// trims Unicode whitespace, so gradient parsing must reject NBSP at token edges.
func TestUserSpaceGradientLengthsUseSVGWhitespaceAndNumericGrammar(t *testing.T) {
	const nbsp = string(rune(0x00a0))
	for _, tc := range []struct {
		name string
		raw  string
		want float64
	}{
		{name: "XML whitespace percentage", raw: " \t50%\r\n", want: 0.5},
		{name: "NBSP prefix percentage", raw: nbsp + "50%", want: -7},
		{name: "NBSP suffix percentage", raw: "50%" + nbsp, want: -7},
		{name: "NBSP prefix number", raw: nbsp + "2", want: -7},
		{name: "NBSP suffix number", raw: "2" + nbsp, want: -7},
		{name: "NBSP before unit", raw: "2" + nbsp + "px", want: -7},
		{name: "whitespace between number and unit", raw: "2 px", want: -7},
		{name: "absolute pixel length", raw: "2px", want: 2},
		{name: "absolute inch length", raw: "1in", want: 96},
		{name: "XML whitespace around length", raw: " \t1cm\r\n", want: 96 / 2.54},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseGradientLength(tc.raw, -7, "userSpaceOnUse", 16, 8); math.Abs(got-tc.want) > 1e-12 {
				t.Fatalf("parseGradientLength(%q) = %g, want %g", tc.raw, got, tc.want)
			}
		})
	}
}

func TestRenderRadialGradientFocalRadiusDiffersBySVGVersion(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24">
		<defs><radialGradient id="g" gradientUnits="userSpaceOnUse"
			cx="12" cy="12" fx="12" fy="12" r="10" fr="5">
			<stop offset="0" stop-color="red"/>
			<stop offset="1" stop-color="blue"/>
		</radialGradient></defs>
		<rect width="24" height="24" fill="url(#g)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 24

	svg2, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() SVG 2 gradient: %v", err)
	}
	opts.SVGVersion = SVGVersion11
	svg11, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() SVG 1.1 gradient: %v", err)
	}

	// This pixel lies between the focal and end circles in SVG 2. With
	// fr=5 its interpolation parameter is smaller than in SVG 1.1, where
	// the unsupported focal radius is ignored and the focus radius is zero.
	svg2Pixel := color.NRGBAModel.Convert(svg2.At(18, 12)).(color.NRGBA)
	svg11Pixel := color.NRGBAModel.Convert(svg11.At(18, 12)).(color.NRGBA)
	if svg2Pixel.A < 245 || svg2Pixel.R <= svg2Pixel.B {
		t.Fatalf("SVG 2 sample between focal and end circles = %#v, want opaque red-dominant interpolation", svg2Pixel)
	}
	if svg11Pixel == svg2Pixel {
		t.Fatalf("SVG 1.1 sample unexpectedly retained SVG 2 focal radius: SVG 1.1=%#v SVG 2=%#v", svg11Pixel, svg2Pixel)
	}
	if svg11Pixel.A < 245 || svg11Pixel.B <= svg11Pixel.R {
		t.Fatalf("SVG 1.1 sample = %#v, want blue-dominant interpolation from zero-radius focus", svg11Pixel)
	}
}

// Numeric suffixes must be adjacent to the SVG number token.
func TestGradientNumericSuffixMustBeAdjacent(t *testing.T) {
	for _, tc := range []struct { raw string; want float64 }{
		{"50%", 0.5}, {" 50% ", 0.5}, {"50 %", -7}, {"50\t%", -7},
		{"2em", 32}, {"2ex", 16}, {"2 em", -7}, {"2\tex", -7}, {"0x1p2em", -7},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			if got := parseGradientLength(tc.raw, -7, "userSpaceOnUse", 16, 8); math.Abs(got-tc.want) > 1e-12 {
				t.Fatalf("parseGradientLength(%q) = %g, want %g", tc.raw, got, tc.want)
			}
		})
	}
	for _, raw := range []string{"50 %", "50\t%"} {
		if _, ok := parseGradientPercentageValue(raw); ok { t.Errorf("accepted separated percentage %q", raw) }
		if got := parseGradientNumber(raw, -7); got != -7 { t.Errorf("parseGradientNumber(%q) = %g, want fallback", raw, got) }
	}
}

func TestRenderGradientInvalidCoordinateKeepsViewportDefault(t *testing.T) {
	render := func(coordinate string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="20">
		<defs><linearGradient id="g" gradientUnits="userSpaceOnUse" ` + coordinate + `>
		<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
		</linearGradient></defs><rect width="100" height="20" fill="url(#g)"/></svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 100, 20
		img, err := Render(src, opts)
		if err != nil { t.Fatal(err) }
		return img
	}
	want := render("")
	for _, value := range []string{"50 %", "\u00a050%", "50%\u00a0", "2 em", "0x1p2em"} {
		t.Run(value, func(t *testing.T) {
			got := render(`x2="` + value + `"`)
			for _, x := range []int{0, 25, 50, 75, 99} {
				if got.At(x, 10) != want.At(x, 10) {
					t.Fatalf("invalid x2=%q at x=%d: got %v want default %v", value, x, got.At(x, 10), want.At(x, 10))
				}
			}
		})
	}
}

func TestGradientZeroFontRelativeLength(t *testing.T) {
	for _, raw := range []string{"2em", "2ex", "0em", "0ex"} {
		t.Run(raw, func(t *testing.T) {
			if got := parseGradientLength(raw, -7, "userSpaceOnUse", 0, 0); got != 0 {
				t.Fatalf("parseGradientLength(%q) = %g, want zero", raw, got)
			}
		})
	}
}

func TestCSSURLWhitespaceBeforeEscape(t *testing.T) {
	for _, raw := range []string{`url(#a \62)`, `url(#a \))`} {
		if _, _, ok := parseCSSURLFunction(raw); ok {
			t.Errorf("accepted invalid URL token %q", raw)
		}
	}
	for _, raw := range []string{`url(#a\62 )`, `url("#a b")`} {
		if _, _, ok := parseCSSURLFunction(raw); !ok {
			t.Errorf("rejected valid URL token %q", raw)
		}
	}
}
