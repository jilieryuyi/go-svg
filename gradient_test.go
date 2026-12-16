package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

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
	g:=&svgGradient{x1:0,y1:0,x2:1,y2:0,units:"objectBoundingBox",spread:"repeat",transform:identity(),stops:[]gradientStop{{0,color.NRGBA{R:255,A:255}},{1,color.NRGBA{B:255,A:255}}}}}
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
	if got:=color.NRGBAModel.Convert(g.sample(0,0,image.Rect(0,0,10,10),identity())).(color.NRGBA);got.R<=got.B {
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
