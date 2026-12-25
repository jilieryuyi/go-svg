package svg2image

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"errors"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"reflect"
	"strings"
	"testing"
)

const testSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="0 0 20 10"><rect width="20" height="10" fill="#ff0000"/></svg>`

func TestLegacyUnnamespacedSVGDocumentUsesSVGElementSemantics(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg viewBox="0 0 10 10"><g><rect width="10" height="10" fill="red"/></g></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	if root.namespaceURI != svgNamespaceURI || root.children[0].namespaceURI != svgNamespaceURI || root.children[0].children[0].namespaceURI != svgNamespaceURI {
		t.Fatalf("legacy unqualified SVG subtree namespaces = %q, %q, %q; want SVG namespace", root.namespaceURI, root.children[0].namespaceURI, root.children[0].children[0].namespaceURI)
	}
	img, err := Render([]byte(`<svg viewBox="0 0 10 10"><rect width="10" height="10" fill="red"/></svg>`), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := color.RGBAModel.Convert(img.At(5, 5)).(color.RGBA); got.R != 255 || got.A != 255 {
		t.Fatalf("legacy unnamespaced SVG presentation attribute rendered as %#v, want opaque red", got)
	}
}

func TestEmptyNamespaceDescendantOfLegacySVGRemainsForeign(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg><g xmlns=""><rect width="10" height="10" fill="red"/></g></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	child := root.children[0]
	if child.namespaceURI != "" || !child.foreignNamespace {
		t.Fatalf("legacy xmlns-empty child namespace=%q foreign=%t; want empty namespace and foreign identity", child.namespaceURI, child.foreignNamespace)
	}
	img, err := Render([]byte(`<svg viewBox="0 0 10 10"><g xmlns=""><rect width="10" height="10" fill="red"/></g></svg>`), Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(5, 5); got.A != 0 {
		t.Fatalf("explicit no-namespace descendant of legacy SVG unexpectedly rendered: %#v", got)
	}
}

func TestEmptyNamespaceDescendantOfNamespacedSVGRemainsForeign(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><g xmlns=""><rect width="10" height="10" fill="red"/></g></svg>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	child := root.children[0]
	if child.namespaceURI != "" || !child.foreignNamespace { t.Fatalf("xmlns-empty child namespace=%q foreign=%t; want empty namespace and foreign identity", child.namespaceURI, child.foreignNamespace) }
	img, err := Render([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><g xmlns=""><rect width="10" height="10" fill="red"/></g></svg>`), Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.RGBAAt(5, 5); got.A != 0 { t.Fatalf("explicit no-namespace descendant unexpectedly rendered: %#v", got) }
}

func TestRenderAndAspectRatio(t *testing.T) {
	opts:=DefaultOptions();opts.Width,opts.Height=40,0
	img,err:=Render([]byte(testSVG),opts);if err!=nil{t.Fatal(err)}
	if img.Bounds().Dx()!=40||img.Bounds().Dy()!=20{t.Fatalf("bounds=%v",img.Bounds())}
	r,g,b,a:=img.At(10,10).RGBA();if r<0xff00||g!=0||b!=0||a<0xff00{t.Fatalf("pixel=%04x %04x %04x %04x",r,g,b,a)}
}
func TestPrimitiveShapes(t *testing.T){
	src:=[]byte(`<svg viewBox="0 0 40 20"><circle cx="8" cy="8" r="5" fill="blue"/><ellipse cx="24" cy="8" rx="6" ry="4" fill="red"/><polygon points="5,15 15,15 10,19" fill="green"/></svg>`)
	img,err:=Render(src,Options{Width:80,Height:40});if err!=nil{t.Fatal(err)}
	if img.At(16,16).(color.RGBA).B==0 {t.Fatal("circle was not rasterized")}
	if img.At(48,16).(color.RGBA).R==0 {t.Fatal("ellipse was not rasterized")}
}
func TestPathLineAndBezierCommands(t *testing.T) {
	src:=[]byte(`<svg viewBox="0 0 40 20"><path d="M2 2 L18 2 L18 18 L2 18 Z" fill="#ff0000"/><path d="M22 16 Q30 0 38 16" fill="none" stroke="blue" stroke-width="1"/></svg>`)
	img,err:=Render(src,Options{Width:80,Height:40});if err!=nil{t.Fatal(err)}
	if img.At(10,10).(color.RGBA).R==0 {t.Fatal("closed path fill missing")}
	if img.At(60,16).(color.RGBA).B==0 && img.At(60,17).(color.RGBA).B==0 {t.Fatal("quadratic path stroke missing")}
}
func TestPathSupportsRelativeAndSmoothCommands(t *testing.T) {
	src:=[]byte(`<svg viewBox="0 0 32 20"><path d="M2 2 h8 v8 h-8 z M14 2 c2 0 2 4 4 4 s2 4 4 4 q2 2 4 0 t4 0" fill="none" stroke="red"/></svg>`)
	img,err:=Render(src,Options{Width:64,Height:40});if err!=nil{t.Fatal(err)}
	if img.At(4,4).(color.RGBA).A==0 {t.Fatal("relative path stroke missing")}
}
func TestAdaptiveBezierFlattening(t *testing.T) {
	paths,err:=parsePath("M0 0 C0 100 100 100 100 0")
	if err!=nil{t.Fatal(err)}
	if len(paths)!=1||len(paths[0].points)<=16 {t.Fatalf("expected adaptive curve subdivision beyond fixed 16 segments, got %d",len(paths[0].points))}
	last:=paths[0].points[len(paths[0].points)-1]
	if math.Abs(last.x-100)>1e-9||math.Abs(last.y)>1e-9 {t.Fatalf("curve endpoint drifted: %+v",last)}
}
func TestBezierToleranceTracksOutputScale(t *testing.T) {
	coarse,err:=parsePathWithTolerance("M0 0 C0 100 100 100 100 0",0.25);if err!=nil{t.Fatal(err)}
	fine,err:=parsePathWithTolerance("M0 0 C0 100 100 100 100 0",0.025);if err!=nil{t.Fatal(err)}
	if len(fine[0].points)<=len(coarse[0].points){t.Fatalf("fine tolerance should generate more points: coarse=%d fine=%d",len(coarse[0].points),len(fine[0].points))}
}
func TestAdaptiveQuadraticFlattening(t *testing.T) {
	paths,err:=parsePath("M0 0 Q50 100 100 0")
	if err!=nil{t.Fatal(err)}
	if len(paths[0].points)<=16 {t.Fatalf("expected adaptive quadratic subdivision, got %d",len(paths[0].points))}
}
func TestEmptySubpathBeforeVisibleSubpath(t *testing.T) {
	src:=[]byte(`<svg viewBox="0 0 10 10"><path d="M0 0 M1 1 L9 1 L9 9 L1 9 Z" fill="red"/></svg>`)
	img,err:=Render(src,Options{Width:20,Height:20});if err!=nil{t.Fatal(err)}
	if img.At(10,10).(color.RGBA).R==0 {t.Fatal("visible subpath after empty move was lost")}
}
func TestNestedAffineTransforms(t *testing.T) {
	src:=[]byte(`<svg viewBox="0 0 20 10"><g transform="translate(5 0)"><g transform="scale(2)"><rect width="2" height="2" fill="red"/></g></g></svg>`)
	img,err:=Render(src,Options{Width:40,Height:20});if err!=nil{t.Fatal(err)}
	if img.At(12,2).(color.RGBA).R==0 {t.Fatal("transformed rectangle missing")}
	if img.At(2,2).(color.RGBA).R!=0 {t.Fatal("transform was not applied")}
}
func TestRotateTransform(t *testing.T) {
	src:=[]byte(`<svg viewBox="0 0 20 20"><rect x="8" y="1" width="2" height="4" transform="rotate(90 10 10)" fill="blue"/></svg>`)
	img,err:=Render(src,Options{Width:40,Height:40});if err!=nil{t.Fatal(err)}
	if img.At(34,18).(color.RGBA).B==0 {t.Fatal("rotated rectangle missing")}
}
func TestRootPresentationAttributesAreInherited(t *testing.T) {
	src:=[]byte(`<svg viewBox="0 0 10 10" fill="red"><g><rect width="10" height="10"/></g></svg>`)
	img,err:=Render(src,Options{Width:10,Height:10});if err!=nil{t.Fatal(err)}
	if img.At(5,5).(color.RGBA).R==0 {t.Fatal("root fill was not inherited")}
}
func TestPreserveAspectRatioNone(t *testing.T) {
	src:=[]byte(`<svg viewBox="0 0 10 10" preserveAspectRatio="none"><rect width="10" height="10" fill="red"/></svg>`)
	img,err:=Render(src,Options{Width:20,Height:10});if err!=nil{t.Fatal(err)}
	if img.At(1,5).(color.RGBA).R==0||img.At(18,5).(color.RGBA).R==0 {t.Fatal("none should stretch to the full output viewport")}
}
func TestRotatedEllipse(t *testing.T) {
	src:=[]byte(`<svg viewBox="0 0 20 20"><ellipse cx="10" cy="10" rx="6" ry="2" transform="rotate(90 10 10)" fill="blue"/></svg>`)
	img,err:=Render(src,Options{Width:40,Height:40});if err!=nil{t.Fatal(err)}
	if img.At(20,10).(color.RGBA).B==0 {t.Fatal("rotated ellipse geometry missing")}
}
func TestEllipticalArcPathCommand(t *testing.T) {
	src:=[]byte(`<svg viewBox="0 0 20 20"><path d="M2 10 A8 8 0 0 1 18 10" fill="none" stroke="red" stroke-width="1"/></svg>`)
	img,err:=Render(src,Options{Width:40,Height:40});if err!=nil{t.Fatal(err)}
	if img.At(20,4).(color.RGBA).R==0 {t.Fatal("arc stroke missing")}
}
func TestArcRejectsInvalidFlags(t *testing.T) {
	_,err:=Render([]byte(`<svg viewBox="0 0 10 10"><path d="M1 1 A4 4 0 2 1 9 9"/></svg>`),Options{Width:10,Height:10})
	if err==nil {t.Fatal("expected invalid arc flag error")}
}
func TestEvenOddFillRuleAcrossSubpaths(t *testing.T) {
	src:=[]byte(`<svg viewBox="0 0 20 20"><path fill-rule="evenodd" fill="green" d="M1 1 H19 V19 H1 Z M5 5 H15 V15 H5 Z"/></svg>`)
	img,err:=Render(src,Options{Width:40,Height:40});if err!=nil{t.Fatal(err)}
	if img.At(4,4).(color.RGBA).G==0 {t.Fatal("outer ring missing")}
	if img.At(20,20).(color.RGBA).A!=0 {t.Fatal("evenodd inner hole should remain transparent")}
}
func TestAlphaCompositing(t *testing.T) {
	src:=[]byte(`<svg viewBox="0 0 10 10"><rect width="10" height="10" fill="red" opacity="0.5"/></svg>`)
	img,err:=Render(src,Options{Width:10,Height:10,Background:color.White});if err!=nil{t.Fatal(err)}
	r,g,b,a:=img.At(5,5).RGBA()
	if a!=0xffff||r<0xffff||g<0x7f00||g>0x8100||b<0x7f00||b>0x8100 {t.Fatalf("expected opaque pink, got %04x %04x %04x %04x",r,g,b,a)}
}
func TestConvertPNG(t *testing.T){data,err:=ToPNG([]byte(testSVG),20,10);if err!=nil{t.Fatal(err)};img,err:=png.Decode(bytes.NewReader(data));if err!=nil{t.Fatal(err)};if img.Bounds().Dx()!=20||img.Bounds().Dy()!=10{t.Fatalf("bounds=%v",img.Bounds())}}
func TestInputLimitsAndEmptyInput(t *testing.T){opts:=DefaultOptions();opts.MaxInputBytes=4;if _,err:=Render([]byte(testSVG),opts);!errors.Is(err,ErrInputTooLarge){t.Fatalf("got %v",err)};if _,err:=Render([]byte("  "),opts);!errors.Is(err,ErrEmptySVG){t.Fatalf("got %v",err)}}
func TestBackground(t *testing.T){opts:=DefaultOptions();opts.Width,opts.Height=20,10;opts.Background=color.White;img,err:=Render([]byte(testSVG),opts);if err!=nil{t.Fatal(err)};if _,_,_,a:=img.At(0,0).RGBA();a==0{t.Fatal("expected opaque output")}}
func TestPathRendering(t *testing.T){img,err:=Render([]byte(`<svg viewBox="0 0 10 10"><path d="M1 1 L9 1 L9 9 L1 9 Z" fill="#00ff00"/></svg>`),Options{Width:20,Height:20});if err!=nil{t.Fatal(err)};if img.At(10,10).(color.RGBA).G==0{t.Fatal("path was not rasterized")}}
func TestUnsupportedElement(t *testing.T){_,err:=Render([]byte(`<svg viewBox="0 0 10 10"><text x="0" y="8">x</text></svg>`),Options{Width:10,Height:10});if !errors.Is(err,ErrUnsupportedElement){t.Fatalf("got %v",err)}}
func TestReaderLimit(t *testing.T){opts:=DefaultOptions();opts.MaxInputBytes=8;if _,err:=RenderReader(bytes.NewBufferString(testSVG),opts);!errors.Is(err,ErrInputTooLarge){t.Fatalf("got %v",err)};if _,err:=ConvertReader(bytes.NewBufferString(testSVG),"png",opts);!errors.Is(err,ErrInputTooLarge){t.Fatalf("got %v",err)}}
func TestUnsupportedFormatBeforeParsing(t *testing.T){_,err:=Convert([]byte("<bad"),"tiff",DefaultOptions());if !errors.Is(err,ErrUnsupportedFormat){t.Fatalf("got %v",err)}}
func TestBMPEncoding(t *testing.T){data,err:=Convert([]byte(testSVG),"bmp",Options{Width:20,Height:10});if err!=nil{t.Fatal(err)};if len(data)<54||data[0]!='B'||data[1]!='M'{t.Fatalf("invalid BMP header: %v",data[:min(2,len(data))])}}

func FuzzParseTransformList(f *testing.F) {
	for _,seed:=range []string{"translate(2 3) scale(2)","rotate(45 10 10)","matrix(1 0 0 1 2 3)","skewX(10)",""}{f.Add(seed)}
	f.Fuzz(func(t *testing.T,data string){if len(data)>1<<16{return};_,_ = parseTransformList(data)})
}

func FuzzRenderBounded(f *testing.F) {
	for _,seed:=range []string{testSVG,`<svg viewBox="0 0 10 10"><path d="M0 0 A5 5 0 1 1 10 10"/></svg>`,`<svg><g transform="rotate(45)"><circle r="4"/></g></svg>`}{f.Add([]byte(seed))}
	f.Fuzz(func(t *testing.T,data []byte){if len(data)>1<<16{return};opts:=Options{Width:64,Height:64,MaxInputBytes:1<<16,MaxPixels:4096};_,_ = Render(data,opts)})
}

func TestStrokeLineCaps(t *testing.T) {
 for _,tc:=range []struct{name string;cap string;outside bool}{{"butt","butt",false},{"square","square",true},{"round","round",true}} {
  img:=image.NewRGBA(image.Rect(0,0,24,12));style:=svgStyle{lineCap:tc.cap,lineJoin:"miter"}
  drawStyledPolyline(img,[]image.Point{{6,6},{18,6}},false,color.RGBA{255,0,0,255},4,style)
  got:=img.RGBAAt(4,6).A!=0
  if got!=tc.outside{t.Fatalf("%s cap outside pixel=%v want %v",tc.name,got,tc.outside)}
 }
}
func TestStrokeDashArray(t *testing.T) {
 dash:=parseDashArray("4 3")
 if len(dash)!=2||dash[0]!=4||dash[1]!=3{t.Fatalf("unexpected dash pattern: %v",dash)}
 img:=image.NewRGBA(image.Rect(0,0,24,10))
 style:=svgStyle{lineCap:"butt",dashArray:dash}
 drawStyledPolyline(img,[]image.Point{{1,5},{22,5}},false,color.RGBA{0,0,255,255},2,style)
 if img.RGBAAt(2,5).A==0||img.RGBAAt(7,5).A!=0||img.RGBAAt(9,5).A==0{t.Fatal("dash pattern was not applied continuously")}
}
func TestOddStrokeDashArrayRepeats(t *testing.T) {
 dash:=parseDashArray("2,3,4")
 if len(dash)!=6{t.Fatalf("odd dash list must repeat: %v",dash)}
}

func TestPathStrokeCapAndDashAttributes(t *testing.T) {
 butt,err:=Render([]byte(`<svg viewBox="0 0 20 10"><path d="M5 5 H15" fill="none" stroke="red" stroke-width="4" stroke-linecap="butt"/></svg>`),Options{Width:20,Height:10});if err!=nil{t.Fatal(err)}
 round,err:=Render([]byte(`<svg viewBox="0 0 20 10"><path d="M5 5 H15" fill="none" stroke="red" stroke-width="4" stroke-linecap="round"/></svg>`),Options{Width:20,Height:10});if err!=nil{t.Fatal(err)}
 if butt.RGBAAt(3,5).A!=0||round.RGBAAt(3,5).A==0{t.Fatal("linecap attribute was not applied")}
 dashed,err:=Render([]byte(`<svg viewBox="0 0 20 10"><path d="M1 5 H19" fill="none" stroke="blue" stroke-width="2" stroke-dasharray="3 3"/></svg>`),Options{Width:20,Height:10});if err!=nil{t.Fatal(err)}
 if dashed.RGBAAt(2,5).A==0||dashed.RGBAAt(5,5).A!=0||dashed.RGBAAt(8,5).A==0{t.Fatal("stroke-dasharray attribute was not applied")}
}
func TestStrokeJoinModes(t *testing.T) {
 for _,join:=range []string{"round","bevel","miter"} {
  img:=image.NewRGBA(image.Rect(0,0,20,20))
  style:=svgStyle{lineCap:"butt",lineJoin:join,miterLimit:4}
  drawStyledPolyline(img,[]image.Point{{4,14},{10,4},{16,14}},false,color.RGBA{255,0,0,255},4,style)
  if img.RGBAAt(10,5).A==0{t.Fatalf("%s join did not cover the vertex region",join)}
 }
}

func TestCoverageRasterizerProducesPartialEdgePixels(t *testing.T) {
	img:=image.NewRGBA(image.Rect(0,0,12,12))
	fillPolygon(img,[]image.Point{{2,2},{9,5},{2,9}},color.RGBA{255,0,0,255})
	partial:=false
	for y:=0;y<12;y++{for x:=0;x<12;x++{a:=img.RGBAAt(x,y).A;if a>0&&a<255{partial=true}}}
	if !partial{t.Fatal("polygon edge should contain partially covered pixels")}
}
func TestStrokeCoverageProducesPartialEdgePixels(t *testing.T) {
	img:=image.NewRGBA(image.Rect(0,0,16,12))
	drawStrokeSegment(img,2,2,13,9,color.RGBA{0,0,255,255},2,"butt")
	partial:=false
	for y:=0;y<12;y++{for x:=0;x<16;x++{a:=img.RGBAAt(x,y).A;if a>0&&a<255{partial=true}}}
	if !partial{t.Fatal("diagonal stroke should contain partially covered pixels")}
}

func TestPathFillCoverageProducesPartialEdgePixels(t *testing.T) {
	img,err:=Render([]byte(`<svg viewBox="0 0 10 10"><path d="M1 1 L9 3 L2 9 Z" fill="red"/></svg>`),Options{Width:20,Height:20})
	if err!=nil{t.Fatal(err)}
	partial:=false
	for y:=0;y<20;y++{for x:=0;x<20;x++{a:=img.RGBAAt(x,y).A;if a>0&&a<255{partial=true}}}
	if !partial{t.Fatal("path fill should contain partially covered edge pixels")}
}

func TestFloatPathFillPreservesFractionalCoordinates(t *testing.T) {
 img:=image.NewRGBA(image.Rect(0,0,12,12))
 paths:=[][]pathPoint{{{1.25,1.25},{9.25,3.25},{2.25,9.25}}}
 fillFloatSubpaths(img,paths,color.RGBA{255,0,0,255},"nonzero")
 partial:=false
 for y:=0;y<12;y++ { for x:=0;x<12;x++ { a:=img.RGBAAt(x,y).A; if a>0&&a<255 {partial=true} } }
 if !partial {t.Fatal("fractional path coordinates should produce partial edge coverage")}
}
func TestFloatPathFillHonorsEvenOddHoles(t *testing.T) {
 img:=image.NewRGBA(image.Rect(0,0,20,20))
 paths:=[][]pathPoint{
  {{1.25,1.25},{18.75,1.25},{18.75,18.75},{1.25,18.75}},
  {{5.25,5.25},{14.75,5.25},{14.75,14.75},{5.25,14.75}},
 }
 fillFloatSubpaths(img,paths,color.RGBA{0,255,0,255},"evenodd")
 if img.RGBAAt(2,2).A==0 {t.Fatal("outer ring was not filled")}
 if img.RGBAAt(10,10).A!=0 {t.Fatal("evenodd hole should remain transparent")}
}

func TestFloatPathStrokePreservesFractionalCoordinates(t *testing.T) {
 img:=image.NewRGBA(image.Rect(0,0,16,12))
 style:=svgStyle{lineCap:"round",lineJoin:"round"}
 drawStyledPolylineFloat(img,[]pathPoint{{2.25,2.25},{13.25,8.75}},false,color.RGBA{0,0,255,255},1.5,style)
 partial:=false
 for y:=0;y<12;y++ { for x:=0;x<16;x++ { a:=img.RGBAAt(x,y).A; if a>0&&a<255 {partial=true} } }
 if !partial {t.Fatal("fractional stroke geometry should produce partial edge coverage")}
}
func TestEmptySubpathBeforeStrokedSubpath(t *testing.T) {
 src:=[]byte(`<svg viewBox="0 0 10 10"><path d="M0 0 M1 1 L9 1" fill="none" stroke="red" stroke-width="1"/></svg>`)
 img,err:=Render(src,Options{Width:20,Height:20})
 if err!=nil {t.Fatal(err)}
 if img.RGBAAt(10,2).A==0 {t.Fatal("stroke after empty subpath was lost")}
}

func TestPrimitiveFloatGeometryKeepsFractionalEdges(t *testing.T) {
 cases:=[]string{
  `<svg viewBox="0 0 10 10"><rect x="1.25" y="1.25" width="7.5" height="7.5" fill="red"/></svg>`,
  `<svg viewBox="0 0 10 10"><polygon points="1.25,1.25 8.75,2.5 2.5,8.75" fill="red"/></svg>`,
  `<svg viewBox="0 0 10 10"><ellipse cx="5.25" cy="5.25" rx="3.5" ry="2.25" fill="red"/></svg>`,
 }
 for i,src:=range cases{img,err:=Render([]byte(src),Options{Width:20,Height:20});if err!=nil{t.Fatalf("case %d: %v",i,err)};partial:=false;for y:=0;y<20;y++{for x:=0;x<20;x++{a:=img.RGBAAt(x,y).A;if a>0&&a<255{partial=true}}};if !partial{t.Fatalf("case %d did not retain fractional coverage",i)}}
}
func TestPrimitiveFloatStrokeJoin(t *testing.T) {
 img,err:=Render([]byte(`<svg viewBox="0 0 10 10"><polyline points="1.25,8.25 5.25,1.25 8.75,8.25" fill="none" stroke="blue" stroke-width="1.5" stroke-linejoin="miter"/></svg>`),Options{Width:20,Height:20})
 if err!=nil{t.Fatal(err)}
 if img.RGBAAt(10,3).A==0{t.Fatal("floating-point polyline join was not rasterized")}
}

func TestStrokeWidthUsesFullAffineTransform(t *testing.T) {
 src:=[]byte(`<svg viewBox="0 0 80 20"><g transform="scale(4 1)"><line x1="1" y1="5" x2="10" y2="5" stroke="red" stroke-width="2"/><line x1="12" y1="2" x2="12" y2="18" stroke="blue" stroke-width="2"/></g></svg>`)
 img,err:=Render(src,Options{Width:80,Height:20});if err!=nil{t.Fatal(err)}
 horizontal:=0
 for y:=0;y<20;y++{if img.RGBAAt(20,y).A>0{horizontal++}}
 vertical:=0
 for x:=40;x<56;x++{if img.RGBAAt(x,10).A>0{vertical++}}
 if horizontal<1||horizontal>3{t.Fatalf("horizontal stroke thickness=%d, want about 2 pixels",horizontal)}
 if vertical<6||vertical>10{t.Fatalf("vertical stroke thickness=%d, want about 8 pixels",vertical)}
}

func TestAffineStrokeOverlapsCompositeOnce(t *testing.T) {
 src:=[]byte("<svg viewBox=\"0 0 20 20\"><polyline points=\"3,16 10,3 17,16\" fill=\"none\" stroke=\"red\" stroke-opacity=\"0.5\" stroke-width=\"4\" stroke-linejoin=\"round\"/></svg>")
 img,err:=Render(src,Options{Width:20,Height:20});if err!=nil{t.Fatal(err)}
 a:=img.RGBAAt(10,3).A
 if a<110||a>145{t.Fatalf("join alpha=%d, want approximately 128 without overdraw",a)}
}

func TestAffineDashMeasuredBeforeTransform(t *testing.T) {
 src:=[]byte("<svg viewBox=\"0 0 50 12\"><g transform=\"scale(4 1)\"><line x1=\"1\" y1=\"5\" x2=\"11\" y2=\"5\" stroke=\"blue\" stroke-width=\"2\" stroke-dasharray=\"2 2\"/></g></svg>")
 img,err:=Render(src,Options{Width:50,Height:12});if err!=nil{t.Fatal(err)}
 if img.RGBAAt(6,5).A==0{t.Fatal("first dash should be visible")}
 if img.RGBAAt(15,5).A!=0{t.Fatal("dash gap should remain empty after anisotropic transform")}
 if img.RGBAAt(26,5).A==0{t.Fatal("second dash should be visible")}
}

func TestAffineSquareCapsExtendOutwardAtBothEnds(t *testing.T) {
 src:=[]byte(`<svg viewBox="0 0 20 10"><path d="M5 5 H15" fill="none" stroke="red" stroke-width="4" stroke-linecap="square"/></svg>`)
 img,err:=Render(src,Options{Width:20,Height:10});if err!=nil{t.Fatal(err)}
 if img.RGBAAt(3,5).A==0{t.Fatal("square start cap must extend before the first point")}
 if img.RGBAAt(16,5).A==0{t.Fatal("square end cap must extend beyond the last point")}
 if img.RGBAAt(2,5).A!=0||img.RGBAAt(17,5).A!=0{t.Fatal("square caps extended too far")}
}

func TestClosedAffineStrokeJoinsAtSeam(t *testing.T) {
 src:=[]byte(`<svg viewBox="0 0 20 20"><path d="M5 5 L15 5 L15 15 L5 15 Z" fill="none" stroke="red" stroke-width="4" stroke-linejoin="round"/></svg>`)
 img,err:=Render(src,Options{Width:20,Height:20});if err!=nil{t.Fatal(err)}
 if img.RGBAAt(5,5).A==0{t.Fatal("closed-path seam join was not rasterized")}
}

func TestEllipseTessellationAdaptsToOutputScale(t *testing.T) {
 small:=adaptiveEllipseSegments(10,10,identity())
 large:=adaptiveEllipseSegments(1000,1000,identity())
 stretched:=adaptiveEllipseSegments(100,10,matrix{a:8,d:1})
 if small<12||large<=small{t.Fatalf("expected larger ellipses to receive more segments: small=%d large=%d",small,large)}
 if stretched<=adaptiveEllipseSegments(100,10,identity()){t.Fatal("ellipse tessellation did not account for affine output scale")}
 if large>4096{t.Fatalf("segment limit exceeded: %d",large)}
}


func TestRenderIntrinsicAspectRatioPrefersExplicitAbsoluteRootDimensions(t *testing.T) {
	tests := []struct {
		name string
		svg string
		wantWidth, wantHeight int
	}{
		{
			name: "absolute dimensions override square viewBox ratio",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 10 10"><rect width="10" height="10" fill="red"/></svg>`,
			wantWidth: 400, wantHeight: 200,
		},
		{
			name: "physical units determine intrinsic ratio",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="2in" height="25.4mm" viewBox="0 0 10 10"><rect width="10" height="10" fill="red"/></svg>`,
			wantWidth: 192, wantHeight: 96,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render([]byte(tt.svg), Options{Width: 0, Height: tt.wantHeight})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			if got := img.Bounds().Dx(); got != tt.wantWidth {
				t.Fatalf("output width = %d, want %d", got, tt.wantWidth)
			}
			if got := img.Bounds().Dy(); got != tt.wantHeight {
				t.Fatalf("output height = %d, want %d", got, tt.wantHeight)
			}
		})
	}
}

func TestRenderIntrinsicAspectRatioFallsBackToViewBoxWhenRootDimensionIsNotAbsolute(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="50%" viewBox="0 0 10 10"><rect width="10" height="10" fill="red"/></svg>`)
	img, err := Render(src, Options{Width: 0, Height: 120})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.Bounds().Dx(); got != 120 {
		t.Fatalf("output width = %d, want 120 from square viewBox ratio", got)
	}
}


func TestRenderRootZeroViewportDimensionDisablesPainting(t *testing.T) {
	for _, svg := range []string{
		`<svg xmlns="http://www.w3.org/2000/svg" width="0" height="10" viewBox="0 0 10 10"><rect width="10" height="10" fill="red"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="0px" viewBox="0 0 10 10"><rect width="10" height="10" fill="red"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" width="0%" height="10" viewBox="0 0 10 10"><rect width="10" height="10" fill="red"/></svg>`,
	} {
		img, err := Render([]byte(svg), Options{Width: 20, Height: 20})
		if err != nil { t.Fatalf("Render() error = %v", err) }
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				if got := img.RGBAAt(x, y); got != (color.RGBA{}) {
					t.Fatalf("zero-sized root viewport painted pixel (%d,%d) = %#v", x, y, got)
				}
			}
		}
	}
}

func TestRenderNegativeRootDimensionIsIgnored(t *testing.T) {
	for _, tc := range []struct {
		name string
		svg  string
		sample image.Point
	}{
		{
			name: "negative width with viewBox",
			svg:  `<svg xmlns="http://www.w3.org/2000/svg" width="-10" height="10" viewBox="0 0 10 10"><rect width="10" height="10" fill="red"/></svg>`,
			sample: image.Pt(10, 10),
		},
		{
			name: "negative height without viewBox",
			svg:  `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="-10"><rect width="10" height="10" fill="red"/></svg>`,
			// With the invalid height ignored, the root user-space height
			// falls back to the requested output height (20). The 10-unit
			// rectangle occupies only the upper half of that viewport.
			sample: image.Pt(10, 5),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img, err := Render([]byte(tc.svg), Options{Width: 20, Height: 20})
			if err != nil { t.Fatalf("Render() error = %v; invalid negative size should be ignored", err) }
			if got := img.RGBAAt(tc.sample.X, tc.sample.Y); got != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("sample pixel (%d,%d) = %#v, want opaque red after ignoring negative dimension", tc.sample.X, tc.sample.Y, got)
			}
		})
	}
}


func TestRenderRootSVGDimensionsRespectInlineCSSCascade(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 10 10" style="width:200px;height:100px"><rect width="10" height="10" fill="red"/></svg>`)
	img, err := Render(src, Options{Width: 0, Height: 100})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.Bounds().Dx(); got != 200 {
		t.Fatalf("output width = %d, want 200 from inline CSS aspect ratio", got)
	}
}

func TestRenderRootSVGDimensionsRespectStylesheetCascade(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 10 10"><style>svg { width: 300px; height: 100px; }</style><rect width="10" height="10" fill="red"/></svg>`)
	img, err := Render(src, Options{Width: 0, Height: 100})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.Bounds().Dx(); got != 300 {
		t.Fatalf("output width = %d, want 300 from stylesheet aspect ratio", got)
	}
}

func TestRenderRootSVGInvalidNegativeCSSDimensionFallsBackToAttribute(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 10 10" style="width:-10px"><rect width="10" height="10" fill="red"/></svg>`)
	img, err := Render(src, Options{Width: 0, Height: 100})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.Bounds().Dx(); got != 200 {
		t.Fatalf("output width = %d, want 200 after ignoring invalid CSS width", got)
	}
}

func TestRenderRootSVGZeroCSSDimensionDisablesPainting(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 10 10" style="width:0px"><rect width="10" height="10" fill="red"/></svg>`)
	img, err := Render(src, Options{Width: 20, Height: 20})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.RGBAAt(10, 10); got != (color.RGBA{}) {
		t.Fatalf("zero CSS viewport painted center pixel = %#v, want transparent", got)
	}
}


func TestRenderRootPercentageDimensionsUseViewBoxIntrinsicRatio(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="25%" height="100%" viewBox="0 0 200 100"><rect width="200" height="100" fill="red"/></svg>`)
	img, err := Render(src, Options{Width: 0, Height: 100})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.Bounds().Dx(); got != 200 {
		t.Fatalf("output width = %d, want 200 from viewBox intrinsic ratio; percentages are not intrinsic dimensions", got)
	}
}

func TestRenderRootPercentageDimensionsDoNotOverrideExplicitRasterSurface(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="25%" height="50%"><rect width="80" height="40" fill="red"/></svg>`)
	img, err := Render(src, Options{Width: 80, Height: 40})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.Bounds().Dx(); got != 80 { t.Fatalf("output width = %d, want explicit raster width 80", got) }
	if got := img.Bounds().Dy(); got != 40 { t.Fatalf("output height = %d, want explicit raster height 40", got) }
	if got := img.RGBAAt(40, 20); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("center pixel = %#v, want opaque red across standalone raster viewport", got)
	}
}

func TestRenderRootAutoDimensionsUseStandaloneRasterFallback(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="auto" height="auto"><rect width="80" height="40" fill="red"/></svg>`)
	img, err := Render(src, Options{Width: 80, Height: 40})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.RGBAAt(40, 20); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("center pixel = %#v, want auto root dimensions to use the supplied standalone raster surface", got)
	}
}


func TestRenderRootIntrinsicSizingEdgeMatrix(t *testing.T) {
	tests := []struct {
		name string
		attributes string
		wantWidth int
	}{
		{
			name: "absolute pair takes precedence over viewBox",
			attributes: `width="200" height="100" viewBox="0 0 10 10"`,
			wantWidth: 200,
		},
		{
			name: "one percentage dimension falls back to viewBox ratio",
			attributes: `width="100" height="50%" viewBox="0 0 30 10"`,
			wantWidth: 300,
		},
		{
			name: "two percentage dimensions fall back to viewBox ratio",
			attributes: `width="25%" height="50%" viewBox="0 0 20 10"`,
			wantWidth: 200,
		},
		{
			name: "auto dimensions fall back to viewBox ratio",
			attributes: `width="auto" height="auto" viewBox="0 0 30 10"`,
			wantWidth: 300,
		},
		{
			name: "omitted dimensions use viewBox ratio",
			attributes: `viewBox="0 0 30 10"`,
			wantWidth: 300,
		},
		{
			name: "malformed dimension does not become intrinsic length",
			attributes: `width="not-a-length" height="100" viewBox="0 0 20 10"`,
			wantWidth: 200,
		},
		{
			name: "unsupported relative unit does not become intrinsic length",
			attributes: `width="2em" height="1em" viewBox="0 0 30 10"`,
			wantWidth: 300,
		},
		{
			name: "absolute pair works without viewBox",
			attributes: `width="200" height="100"`,
			wantWidth: 200,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" ` + tt.attributes + `><rect x="0" y="0" width="100%" height="100%" fill="red"/></svg>`)
			img, err := Render(src, Options{Width: 0, Height: 100})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			if got := img.Bounds().Dx(); got != tt.wantWidth {
				t.Fatalf("output width = %d, want %d", got, tt.wantWidth)
			}
		})
	}
}


func TestRenderRootSizingCascadeImportantAndInlinePrecedence(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 10 10" style="width:300px;height:200px"><style>svg { width:200px; height:100px !important; }</style><rect width="10" height="10" fill="red"/></svg>`)
	img, err := Render(src, Options{Width: 0, Height: 100})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.Bounds().Dx(); got != 300 {
		t.Fatalf("output width = %d, want 300: inline width wins while stylesheet !important height wins", got)
	}
}

func TestRenderRootSizingCascadeSpecificityBeatsSourceOrder(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" id="root" class="wide" width="100" height="100" viewBox="0 0 10 10"><style>.wide { width:200px; } #root { width:0px; }</style><rect width="10" height="10" fill="red"/></svg>`)
	img, err := Render(src, Options{Width: 20, Height: 20})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.RGBAAt(10, 10); got != (color.RGBA{}) {
		t.Fatalf("higher-specificity zero width did not disable painting: %#v", got)
	}
}

func TestRenderRootSizingCascadeLaterEqualSpecificityRuleWins(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 10 10"><style>svg { width:100px; } svg { width:200px; }</style><rect width="10" height="10" fill="red"/></svg>`)
	img, err := Render(src, Options{Width: 0, Height: 100})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.Bounds().Dx(); got != 200 {
		t.Fatalf("output width = %d, want 200 from later equal-specificity rule", got)
	}
}

func TestRenderRootSizingCascadeOverridesZeroPresentationAttribute(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="0" height="100" viewBox="0 0 10 10"><style>svg { width:100px; }</style><rect width="10" height="10" fill="red"/></svg>`)
	img, err := Render(src, Options{Width: 20, Height: 20})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.RGBAAt(10, 10); got != (color.RGBA{R:255,A:255}) {
		t.Fatalf("stylesheet override should restore painting, got center pixel %#v", got)
	}
}


// L519 — a nested parent/child transform chain must render identically to
// the same ordered transform list flattened onto the graphics element.
func TestNestedTransformChainMatchesFlattenedElementTransform(t *testing.T) {
	const nested = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 30">
		<g transform="translate(8 6) rotate(17 4 3)">
			<g transform="scale(1.4 0.8) skewX(11)">
				<g transform="translate(2 1)">
					<rect x="1" y="1" width="9" height="6" fill="#e02020"/>
					<path d="M1 1 L10 7" fill="none" stroke="#2040e0" stroke-width="0.8"/>
				</g>
			</g>
		</g>
	</svg>`
	const flattened = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 30">
		<g transform="translate(8 6) rotate(17 4 3) scale(1.4 0.8) skewX(11) translate(2 1)">
			<rect x="1" y="1" width="9" height="6" fill="#e02020"/>
			<path d="M1 1 L10 7" fill="none" stroke="#2040e0" stroke-width="0.8"/>
		</g>
	</svg>`
	opts := DefaultOptions()
	opts.Width, opts.Height = 120, 90
	got, err := Render([]byte(nested), opts)
	if err != nil {
		t.Fatalf("Render(nested): %v", err)
	}
	want, err := Render([]byte(flattened), opts)
	if err != nil {
		t.Fatalf("Render(flattened): %v", err)
	}
	if got.Bounds() != want.Bounds() {
		t.Fatalf("image bounds differ: nested=%v flattened=%v", got.Bounds(), want.Bounds())
	}
	painted := 0
	for y := got.Bounds().Min.Y; y < got.Bounds().Max.Y; y++ {
		for x := got.Bounds().Min.X; x < got.Bounds().Max.X; x++ {
			gr, gg, gb, ga := got.At(x, y).RGBA()
			wr, wg, wb, wa := want.At(x, y).RGBA()
			if gr != wr || gg != wg || gb != wb || ga != wa {
				t.Fatalf("nested and flattened renders differ at (%d,%d): (%d,%d,%d,%d) != (%d,%d,%d,%d)",
					x, y, gr, gg, gb, ga, wr, wg, wb, wa)
			}
			if ga != 0 {
				painted++
			}
		}
	}
	if painted == 0 {
		t.Fatal("transform comparison rendered no visible pixels")
	}
}

// L519 — a malformed transform on a nested child must fail the render and
// must not return a partially painted image.
func TestNestedMalformedChildTransformReturnsNoPartialImage(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 10">
		<rect width="5" height="5" fill="red"/>
		<g transform="translate(4 0)">
			<rect x="6" width="5" height="5" fill="blue" transform="rotate(10 2)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 20})
	if err == nil {
		t.Fatalf("Render() image=%v, want malformed nested transform error", img)
	}
	if img != nil {
		t.Fatalf("Render() returned a partial image %v with error %v", img.Bounds(), err)
	}
	if !errors.Is(err, ErrUnsupportedTransform) {
		t.Fatalf("Render() error = %v, want ErrUnsupportedTransform", err)
	}
}


// L682: root intrinsic sizing must use computed CSS custom-property values.
// An invalid var() declaration behaves as auto rather than reviving the
// presentation attribute that it superseded in the cascade.
func TestRenderRootSVGDimensionsResolveCSSCustomProperties(t *testing.T) {
	tests := []struct {
		name, attributes, style string
		wantWidth int
	}{
		{
			name: "custom property width and height",
			attributes: `width="100" height="100" viewBox="0 0 20 10"`,
			style: `--root-width: 240px; --root-height: 120px; width: var(--root-width); height: var(--root-height)`,
			wantWidth: 200,
		},
		{
			name: "nested fallback chain",
			attributes: `width="100" height="100" viewBox="0 0 30 10"`,
			style: `--fallback-width: 300px; width: var(--missing-width, var(--fallback-width)); height: 100px`,
			wantWidth: 300,
		},
		{
			name: "cyclic variable with fallback",
			attributes: `width="100" height="100" viewBox="0 0 20 10"`,
			style: `--width-a: var(--width-b); --width-b: var(--width-a); width: var(--width-a, 400px); height: 100px`,
			wantWidth: 400,
		},
		{
			name: "unresolved variable computes to auto",
			attributes: `width="100" height="100" viewBox="0 0 20 10"`,
			style: `width: var(--missing-width); height: 100px`,
			wantWidth: 200,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" ` + tt.attributes +
				` style="` + tt.style + `"><rect width="100%" height="100%" fill="red"/></svg>`)
			img, err := Render(src, Options{Width: 0, Height: 100})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			if got := img.Bounds().Dx(); got != tt.wantWidth {
				t.Fatalf("inferred output width = %d, want %d", got, tt.wantWidth)
			}
			center := color.NRGBAModel.Convert(img.At(tt.wantWidth/2, 50)).(color.NRGBA)
			if center.R < 200 || center.G > 30 || center.B > 30 || center.A < 240 {
				t.Fatalf("center pixel = %#v, want opaque red", center)
			}
		})
	}
}


func TestRootSVGMinMaxSizingConstraintsAffectIntrinsicViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"
		style="min-width:40px; max-height:5px">
		<rect width="100%" height="100%" fill="red"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	if gotW, gotH := rootSVGIntrinsicSize(root, 100, 100); gotW != 40 || gotH != 5 {
		t.Fatalf("root intrinsic used size = (%g,%g), want min-width/max-height constrained (40,5)", gotW, gotH)
	}
	// An explicitly supplied output height leaves width to be inferred from
	// the constrained root aspect ratio.
	img, err := Render(src, Options{Height:40})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := img.Bounds().Dx(); got != 320 {
		t.Fatalf("inferred output width = %d, want 320 from constrained 8:1 ratio", got)
	}
	if got := img.Bounds().Dy(); got != 40 {
		t.Fatalf("explicit output height = %d, want 40", got)
	}
	if got := img.RGBAAt(160, 20); got != (color.RGBA{R:255, A:255}) {
		t.Fatalf("root constrained viewport interior = %#v, want opaque red", got)
	}
}

func TestRootSVGMinWidthOverridesZeroWidthViewport(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="0" height="20" style="min-width:12px"/>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	if rootSVGHasZeroViewportDimension(root) {
		t.Fatal("zero width with a positive min-width must not disable the root viewport")
	}
	if gotW, gotH := rootSVGIntrinsicSize(root, 100, 100); gotW != 12 || gotH != 20 {
		t.Fatalf("root constrained size = (%g,%g), want (12,20)", gotW, gotH)
	}
}

func TestRootSVGPercentageMinMaxConstraintsUseFallbackViewport(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" style="min-width:50%; max-height:5%"/>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	if gotW, gotH := rootSVGIntrinsicSize(root, 200, 80); gotW != 100 || gotH != 4 {
		t.Fatalf("percentage constrained root size = (%g,%g), want (100,4)", gotW, gotH)
	}
}


// L803: one absolute root SVG dimension combines with the viewBox intrinsic
// ratio to derive the other dimension. CSS absolute units and var() use the
// same 96-dpi conversion as the rest of the renderer.
func TestRootSVGSingleIntrinsicDimensionUsesViewBoxRatio(t *testing.T) {
	tests := []struct {
		name, markup string
		wantWidth, wantHeight float64
	}{
		{
			name: "width in inches",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="2in" viewBox="0 0 8 4"/>`,
			wantWidth: 192, wantHeight: 96,
		},
		{
			name: "height in points",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" height="72pt" viewBox="0 0 8 4"/>`,
			wantWidth: 192, wantHeight: 96,
		},
		{
			name: "stylesheet physical unit",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 2"><style>svg { width: 2.54cm; }</style></svg>`,
			wantWidth: 96, wantHeight: 48,
		},
		{
			name: "custom property physical unit",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 2" style="--intrinsic-width: 1in; width:var(--intrinsic-width)"/>`,
			wantWidth: 96, wantHeight: 48,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tt.markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			gotWidth, gotHeight := rootSVGIntrinsicSize(root, 300, 150)
			if math.Abs(gotWidth-tt.wantWidth) > 1e-9 || math.Abs(gotHeight-tt.wantHeight) > 1e-9 {
				t.Fatalf("rootSVGIntrinsicSize() = (%g,%g), want (%g,%g)",
					gotWidth, gotHeight, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}

// A percentage root dimension is not an absolute intrinsic dimension; when
// the other dimension is also non-intrinsic, the viewBox remains the ratio
// source rather than the percentage token being mistaken for a pixel value.
func TestRootSVGPercentageDimensionsDoNotOverrideViewBoxIntrinsicRatio(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="100%" height="50%" viewBox="0 0 8 4"/>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	gotWidth, gotHeight := rootSVGIntrinsicSize(root, 300, 150)
	if gotWidth/gotHeight != 2 {
		t.Fatalf("percentage root dimensions produced ratio %g, want viewBox ratio 2 (size %gx%g)", gotWidth/gotHeight, gotWidth, gotHeight)
	}
}


// L804: root SVG min/max constraints are applied independently per axis.
// When min exceeds max on the same axis, the CSS sizing constraint rule
// preserves the minimum rather than producing an inverted used size.
func TestRootSVGMinMaxConstraintMatrix(t *testing.T) {
	tests := []struct {
		name, markup string
		fallbackWidth, fallbackHeight float64
		wantWidth, wantHeight float64
	}{
		{
			name: "max width clamps absolute width",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="80" style="max-width:120px"/>`,
			fallbackWidth: 300, fallbackHeight: 150, wantWidth: 120, wantHeight: 80,
		},
		{
			name: "min height expands absolute height",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="40" style="min-height:75px"/>`,
			fallbackWidth: 300, fallbackHeight: 150, wantWidth: 200, wantHeight: 75,
		},
		{
			name: "minimum wins conflicting same-axis constraints",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="80" style="min-width:150px; max-width:100px"/>`,
			fallbackWidth: 300, fallbackHeight: 150, wantWidth: 150, wantHeight: 80,
		},
		{
			name: "minimum does not shrink a larger intrinsic width",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="80" style="min-width:50%"/>`,
			fallbackWidth: 300, fallbackHeight: 120, wantWidth: 200, wantHeight: 80,
		},
		{
			name: "percentage constraints use corresponding fallback axis",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80" style="min-width:50%; max-height:25%"/>`,
			fallbackWidth: 300, fallbackHeight: 120, wantWidth: 150, wantHeight: 30,
		},
		{
			name: "custom property constraints resolve",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80" style="--minimum:140px; --maximum:60px; min-width:var(--minimum); max-height:var(--maximum)"/>`,
			fallbackWidth: 300, fallbackHeight: 150, wantWidth: 140, wantHeight: 60,
		},
		{
			name: "invalid custom property constraint is ignored",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="80" style="min-width:var(--missing); max-height:var(--missing)"/>`,
			fallbackWidth: 300, fallbackHeight: 150, wantWidth: 200, wantHeight: 80,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tt.markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			gotWidth, gotHeight := rootSVGIntrinsicSize(root, tt.fallbackWidth, tt.fallbackHeight)
			if gotWidth != tt.wantWidth || gotHeight != tt.wantHeight {
				t.Fatalf("rootSVGIntrinsicSize() = (%g,%g), want (%g,%g)",
					gotWidth, gotHeight, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}

// L804: a min/max-constrained root viewport supplies the aspect ratio used
// when Render infers one output dimension from the other.
func TestRenderRootSVGConstrainedViewportDeterminesInferredOutputRatio(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100"
		style="max-width:100px; max-height:80px" viewBox="0 0 20 10">
		<rect width="100%" height="100%" fill="red"/>
	</svg>`)
	img, err := Render(src, Options{Height: 40})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if gotW, gotH := img.Bounds().Dx(), img.Bounds().Dy(); gotW != 50 || gotH != 40 {
		t.Fatalf("inferred output size = %dx%d, want 50x40 from constrained 100x80 viewport", gotW, gotH)
	}
	if got := img.RGBAAt(25, 20); got != (color.RGBA{R:255, A:255}) {
		t.Fatalf("constrained viewport center = %#v, want opaque red", got)
	}
}


// L805: SVG 2 viewBox parsing distinguishes invalid negative extents from
// valid zero extents. Negative extents make the attribute behave as absent;
// zero extents remain present and disable rendering of the viewport.
func TestRootSVGViewBoxNegativeAndZeroExtentSemantics(t *testing.T) {
	tests := []struct {
		name, viewBox string
		wantPresent bool
		wantWidth, wantHeight float64
		wantErr bool
	}{
		{name: "negative width invalidates viewBox", viewBox: "0 0 -10 5", wantPresent: false},
		{name: "negative height invalidates viewBox", viewBox: "0 0 10 -5", wantPresent: false},
		{name: "zero width remains present", viewBox: "0 0 0 5", wantPresent: true, wantWidth: 0, wantHeight: 5},
		{name: "zero height remains present", viewBox: "0 0 10 0", wantPresent: true, wantWidth: 10, wantHeight: 0},
		{name: "malformed viewBox is rejected", viewBox: "0 0 10", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, width, height, present, err := parseViewBox(tt.viewBox)
			if tt.wantErr {
				if err == nil { t.Fatal("parseViewBox() error = nil, want malformed viewBox error") }
				return
			}
			if err != nil { t.Fatalf("parseViewBox() error = %v", err) }
			if present != tt.wantPresent || width != tt.wantWidth || height != tt.wantHeight {
				t.Fatalf("parseViewBox() = present:%v size:%gx%g, want present:%v size:%gx%g",
					present, width, height, tt.wantPresent, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}

func TestRootSVGNegativeViewBoxDoesNotSupplyIntrinsicAspectRatio(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="100" viewBox="0 0 -20 10"/>`))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	gotWidth, gotHeight := rootSVGIntrinsicSize(root, 300, 150)
	if gotWidth != 100 || gotHeight != 150 {
		t.Fatalf("negative viewBox intrinsic size = (%g,%g), want (100,150) without a viewBox ratio", gotWidth, gotHeight)
	}
}


// L806: root sizing declarations use the normal CSS cascade over SVG
// presentation attributes. CSS revert rolls back the author origin, which
// includes SVG presentation hints; it must not revive the width attribute.
func TestRootSVGWidthCascadeAndRevert(t *testing.T) {
	tests := []struct {
		name, markup string
		wantWidth, wantHeight float64
	}{
		{
			name: "stylesheet overrides presentation attribute",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="100" viewBox="0 0 8 4"><style>svg { width: 80px; }</style></svg>`,
			wantWidth: 80, wantHeight: 40,
		},
		{
			name: "inline style overrides stylesheet",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="100" viewBox="0 0 8 4" style="width:60px"><style>svg { width: 80px; }</style></svg>`,
			wantWidth: 60, wantHeight: 30,
		},
		{
			name: "inline revert does not revive presentation attribute",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="100" viewBox="0 0 8 4" style="width:revert"/>`,
			wantWidth: 8, wantHeight: 4,
		},
		{
			name: "stylesheet revert does not revive presentation attribute",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="100" viewBox="0 0 8 4"><style>svg { width: revert; }</style></svg>`,
			wantWidth: 8, wantHeight: 4,
		},
		{
			name: "inline important beats normal stylesheet",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="100" viewBox="0 0 8 4" style="width:50px !important"><style>svg { width: 80px; }</style></svg>`,
			wantWidth: 50, wantHeight: 25,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tt.markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			gotWidth, gotHeight := rootSVGIntrinsicSize(root, 300, 150)
			if gotWidth != tt.wantWidth || gotHeight != tt.wantHeight {
				t.Fatalf("rootSVGIntrinsicSize() = (%g,%g), want (%g,%g)",
					gotWidth, gotHeight, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}

func TestRootSVGInitialAndUnsetSizingKeywordsUseViewBoxRatio(t *testing.T) {
	for _, keyword := range []string{"initial", "unset", "inherit"} {
		t.Run(keyword, func(t *testing.T) {
			markup := `<svg xmlns="http://www.w3.org/2000/svg" width="100" viewBox="0 0 8 4" style="width:` + keyword + `"/>`
			root, err := parseSVG(strings.NewReader(markup))
			if err != nil { t.Fatalf("parseSVG() error = %v", err) }
			gotWidth, gotHeight := rootSVGIntrinsicSize(root, 300, 150)
			if gotWidth != 8 || gotHeight != 4 {
				t.Fatalf("rootSVGIntrinsicSize() for %s = (%g,%g), want (8,4)", keyword, gotWidth, gotHeight)
			}
		})
	}
}


// L1054: deriving one intrinsic root dimension from a viewBox must not lose
// representable results to an overflowing/underflowing intermediate product.
// If the final result itself is outside float64's positive finite range, keep
// the known axis and use the corresponding fallback dimension.
func TestRootSVGIntrinsicDimensionScalingIsFiniteAndStable(t *testing.T) {
	tests := []struct {
		name, markup string
		wantWidth, wantHeight float64
	}{
		{
			name: "large intermediate product with representable final height",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="1e200" viewBox="0 0 1e200 1e200"/>`,
			wantWidth: 1e200, wantHeight: 1e200,
		},
		{
			name: "tiny intermediate product with representable final height",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="1e-200" viewBox="0 0 1e-200 1e-200"/>`,
			wantWidth: 1e-200, wantHeight: 1e-200,
		},
		{
			name: "unrepresentable derived height uses fallback",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="2" viewBox="0 0 1e-308 1e308"/>`,
			wantWidth: 2, wantHeight: 150,
		},
		{
			name: "unrepresentable derived width uses fallback",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" height="2" viewBox="0 0 1e308 1e-308"/>`,
			wantWidth: 300, wantHeight: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := parseSVG(strings.NewReader(tt.markup))
			if err != nil {
				t.Fatalf("parseSVG() error = %v", err)
			}
			gotWidth, gotHeight := rootSVGIntrinsicSize(root, 300, 150)
			if !finiteMatrixValue(gotWidth) || !finiteMatrixValue(gotHeight) ||
				gotWidth <= 0 || gotHeight <= 0 ||
				math.Abs(gotWidth-tt.wantWidth) > math.Max(1e-12, math.Abs(tt.wantWidth)*1e-12) ||
				math.Abs(gotHeight-tt.wantHeight) > math.Max(1e-12, math.Abs(tt.wantHeight)*1e-12) {
				t.Fatalf("rootSVGIntrinsicSize() = (%g,%g), want finite positive (%g,%g)",
					gotWidth, gotHeight, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}


// L1056: multi-factor viewBox scaling must not overflow or underflow an
// intermediate ratio when the final raster aspect ratio is representable.
func TestRootSVGScaledProductRatioExtremeIntermediates(t *testing.T) {
	tests := []struct {
		name string
		value, a, b, c, d float64
		want float64
		ok bool
	}{
		{
			name: "opposing extreme factors retain finite result",
			value: 1e200, a: 1e200, b: 1e-200, c: 1e-200, d: 1e200,
			want: 1e200, ok: true,
		},
		{
			name: "final overflow is rejected",
			value: math.MaxFloat64, a: 1e200, b: 1, c: 1, d: 1,
		},
		{
			name: "final underflow is rejected",
			value: math.SmallestNonzeroFloat64, a: 1e-200, b: 1, c: 1, d: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := rootSVGScaledProductRatio(tt.value, tt.a, tt.b, tt.c, tt.d)
			if ok != tt.ok || ok && (got != tt.want || !finiteMatrixValue(got) || got <= 0) {
				t.Fatalf("rootSVGScaledProductRatio() = (%g,%v), want (%g,%v)", got, ok, tt.want, tt.ok)
			}
		})
	}
}


// pathLength scales author dash units by the measured path distance. This
// checks concrete dash and gap locations, not only equivalence between ratios.
func TestRenderPathLengthDashPhaseUsesMeasuredAuthorDistance(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 20"><path d="M5 10 H35" fill="none" stroke="black" stroke-width="2" stroke-linecap="butt" pathLength="10" stroke-dasharray="2 2"/></svg>`)
	img, err := Render(svg, Options{Width: 40, Height: 20})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for _, x := range []int{5, 8, 17, 20, 29, 32} {
		if img.RGBAAt(x, 10).A == 0 {
			t.Errorf("expected dash to cover (%d,10)", x)
		}
	}
	for _, x := range []int{12, 14, 24, 26} {
		if img.RGBAAt(x, 10).A != 0 {
			t.Errorf("expected dash gap at (%d,10), got alpha %d", x, img.RGBAAt(x, 10).A)
		}
	}
}


func TestRenderPathLengthScalesPositiveAndNegativeDashOffset(t *testing.T) {
	for _, offset := range []string{"1", "-1"} {
		t.Run("offset="+offset, func(t *testing.T) {
			render := func(pathLength, dash, dashOffset string) *image.RGBA {
				svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 20"><path d="M5 10 H35" fill="none" stroke="black" stroke-width="2" stroke-linecap="butt" pathLength="%s" stroke-dasharray="%s" stroke-dashoffset="%s"/></svg>`, pathLength, dash, dashOffset)
				img, err := Render([]byte(svg), Options{Width: 40, Height: 20})
				if err != nil { t.Fatalf("Render(): %v", err) }
				return img
			}
			first := render("10", "2 2", offset)
			second := render("20", "4 4", map[string]string{"1": "2", "-1": "-2"}[offset])
			for y := 0; y < first.Bounds().Dy(); y++ {
				for x := 0; x < first.Bounds().Dx(); x++ {
					if got, want := first.RGBAAt(x, y), second.RGBAAt(x, y); got != want {
						t.Fatalf("equivalent positive/negative dashoffset ratios differ at (%d,%d): %v != %v", x, y, got, want)
					}
				}
			}
		})
	}
}


// Odd-length dash arrays repeat their complete sequence before pathLength
// calibration. The rendered result must match the equivalent explicit even
// sequence, including the calibrated dash phase.
func TestRenderPathLengthOddDashArrayRepeatsBeforeCalibration(t *testing.T) {
	render := func(dash string) *image.RGBA {
		t.Helper()
		svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 16"><path d="M4 8 H44" fill="none" stroke="black" stroke-width="2" stroke-linecap="butt" pathLength="20" stroke-dasharray="%s" stroke-dashoffset="1"/></svg>`, dash)
		img, err := Render([]byte(svg), Options{Width: 48, Height: 16})
		if err != nil {
			t.Fatalf("Render(dasharray=%q): %v", dash, err)
		}
		return img
	}
	odd := render("2 3 4")
	explicitEven := render("2 3 4 2 3 4")
	for y := 0; y < odd.Bounds().Dy(); y++ {
		for x := 0; x < odd.Bounds().Dx(); x++ {
			if got, want := odd.RGBAAt(x, y), explicitEven.RGBAAt(x, y); got != want {
				t.Fatalf("odd dasharray differs from explicit repeated sequence at (%d,%d): %v != %v", x, y, got, want)
			}
		}
	}
}


// Percentage dash components are viewport-relative and must remain outside
// pathLength calibration, while absolute components in calc() are calibrated.
// Compare the calibrated mixed values against their explicitly resolved form.
func TestRenderPathLengthPreservesPercentageDashComponents(t *testing.T) {
	render := func(pathLength, dashArray, dashOffset string) *image.RGBA {
		t.Helper()
		calibration := ""
		if pathLength != "" {
			calibration = ` pathLength="` + pathLength + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 20"><path d="M5 10 H35" fill="none" stroke="black" stroke-width="2" stroke-linecap="butt"` + calibration +
			` stroke-dasharray="` + dashArray + `" stroke-dashoffset="` + dashOffset + `"/></svg>`
		img, err := Render([]byte(svg), Options{Width: 40, Height: 20})
		if err != nil {
			t.Fatalf("Render(pathLength=%q, dasharray=%q): %v", pathLength, dashArray, err)
		}
		return img
	}
	// The normalized viewport diagonal is sqrt((40^2+20^2)/2).
	// pathLength=10 on a 30-unit line applies a factor of three only to
	// absolute lengths: calc(10% + 2px) becomes calc(10% + 6px).
	calibrated := render("10", "calc(10% + 2px) 2px", "calc(5% + 1px)")
	resolved := render("", "calc(10% + 6px) 6px", "calc(5% + 3px)")
	for y := 0; y < calibrated.Bounds().Dy(); y++ {
		for x := 0; x < calibrated.Bounds().Dx(); x++ {
			if got, want := calibrated.RGBAAt(x, y), resolved.RGBAAt(x, y); got != want {
				t.Fatalf("percentage dash component was incorrectly pathLength-calibrated at (%d,%d): %v != %v", x, y, got, want)
			}
		}
	}
}


// Equivalent pathLength/dasharray ratios must produce identical rendered
// dash geometry on curves and elliptical arcs, not just on straight segments.
func TestRenderPathLengthCalibratesCurvedAndArcDashPatterns(t *testing.T) {
	paths := []struct {
		name string
		d string
		groupTransform string
		vectorEffect string
	}{
		{name: "cubic curve", d: "M5 25 C5 5 35 5 35 25"},
		{name: "elliptical arc", d: "M5 25 A15 10 25 0 1 35 25"},
		{name: "transformed cubic curve", d: "M5 25 C5 5 35 5 35 25", groupTransform: "translate(3 1) scale(1.5 0.75)"},
		{name: "transformed non-scaling elliptical arc", d: "M5 25 A15 10 25 0 1 35 25", groupTransform: "translate(3 1) scale(1.5 0.75)", vectorEffect: "non-scaling-stroke"},
	}
	for _, tc := range paths {
		t.Run(tc.name, func(t *testing.T) {
			render := func(pathLength, dash string) *image.RGBA {
				svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 40"><g transform="%s"><path d="%s" fill="none" stroke="black" stroke-width="2" stroke-linecap="butt" vector-effect="%s" pathLength="%s" stroke-dasharray="%s"/></g></svg>`, tc.groupTransform, tc.d, tc.vectorEffect, pathLength, dash)
				img, err := Render([]byte(svg), Options{Width: 80, Height: 64})
				if err != nil {
					t.Fatalf("Render(pathLength=%s, dash=%s): %v", pathLength, dash, err)
				}
				return img
			}
			first := render("20", "2 3")
			second := render("40", "4 6")
			for y := 0; y < first.Bounds().Dy(); y++ {
				for x := 0; x < first.Bounds().Dx(); x++ {
					if got, want := first.RGBAAt(x, y), second.RGBAAt(x, y); got != want {
						t.Fatalf("equivalent pathLength ratios differ at (%d,%d): %v != %v", x, y, got, want)
					}
				}
			}
		})
	}
}


// L1845: SVG 1.1 points lists are parsed as complete coordinate pairs. Invalid
// separators, malformed numbers, non-finite values, and trailing coordinates
// invalidate the whole list instead of silently retaining a valid prefix.
func TestSVGPointListGrammarAndMalformedInput(t *testing.T) {
	valid := []struct {
		name string
		raw  string
		want []pathPoint
	}{
		{name: "comma separated pairs", raw: "0,0 10,10", want: []pathPoint{{0, 0}, {10, 10}}},
		{name: "whitespace separated coordinates", raw: "0 0 10 10", want: []pathPoint{{0, 0}, {10, 10}}},
		{name: "comma whitespace and signed values", raw: " +1 , -2 , +3 , -4 ", want: []pathPoint{{1, -2}, {3, -4}}},
		{name: "decimal and exponent values", raw: ".5,1. 2e1,-3E-1", want: []pathPoint{{0.5, 1}, {20, -0.3}}},
		{name: "empty list", raw: " \t\n ", want: nil},
	}
	for _, tc := range valid {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			got, ok := parseSVGPointList(tc.raw)
			if !ok || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("parseSVGPointList(%q) = %#v, %v; want %#v, true", tc.raw, got, ok, tc.want)
			}
		})
	}
	invalid := []struct {
		name string
		raw  string
	}{
		{name: "odd coordinate count", raw: "0 0 10"},
		{name: "sign adjacency is not a separator", raw: "0-1 2 3"},
		{name: "leading comma", raw: ",0 0"},
		{name: "trailing comma", raw: "0 0,"},
		{name: "doubled comma", raw: "0,,0"},
		{name: "missing y coordinate", raw: "0,"},
		{name: "missing second pair coordinate", raw: "0 0 10,"},
		{name: "malformed numeric token", raw: "0 0 1e+ 2"},
		{name: "non-finite coordinate", raw: "0 0 +Inf 2"},
		{name: "overflowing exponent", raw: "0 0 1e999 2"},
		{name: "unexpected unit suffix", raw: "0 0 10px 20"},
	}
	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			got, ok := parseSVGPointList(tc.raw)
			if ok {
				t.Fatalf("parseSVGPointList(%q) accepted malformed points: %#v", tc.raw, got)
			}
			if got != nil {
				t.Fatalf("parseSVGPointList(%q) returned partial points: %#v", tc.raw, got)
			}
			if got := parseFloatPoints(tc.raw); got != nil {
				t.Fatalf("parseFloatPoints(%q) retained malformed prefix: %#v", tc.raw, got)
			}
		})
	}
}


// L1846: malformed polygon/polyline point lists must not leave partial paint
// or produce Marker instances; valid lists retain their normal fill/stroke.
func TestPolygonPolylinePointListRenderingRejectsMalformedGeometry(t *testing.T) {
	validCases := []struct {
		name string
		svg  string
		pixel image.Point
		want color.RGBA
	}{
		{
			name: "polygon fill",
			svg:  `<polygon points="2,2 18,2 18,18 2,18" fill="red"/>`,
			pixel: image.Pt(10, 10),
			want: color.RGBA{R: 255, A: 255},
		},
		{
			name: "polyline stroke",
			svg:  `<polyline points="2,10 10,2 18,10" fill="none" stroke="blue" stroke-width="2"/>`,
			pixel: image.Pt(10, 2),
			want: color.RGBA{B: 255, A: 255},
		},
	}
	for _, tc := range validCases {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">` + tc.svg + `</svg>`)
			img, err := Render(src, Options{Width: 20, Height: 20})
			if err != nil {
				t.Fatalf("Render(valid %s): %v", tc.name, err)
			}
			if got := img.At(tc.pixel.X, tc.pixel.Y).(color.RGBA); got != tc.want {
				t.Fatalf("valid %s pixel at %v = %#v, want %#v", tc.name, tc.pixel, got, tc.want)
			}
		})
	}

	invalidCases := []struct {
		name string
		elem string
		attr string
	}{
		{name: "polygon odd coordinate", elem: "polygon", attr: "2,2 18,2 18"},
		{name: "polyline odd coordinate", elem: "polyline", attr: "2,2 18,2 18"},
		{name: "polygon malformed trailing pair", elem: "polygon", attr: "2,2 18,2 18,18 2,"},
		{name: "polyline malformed middle pair", elem: "polyline", attr: "2,2 18,2 nope,18 2,18"},
	}
	for _, tc := range invalidCases {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24">
				<defs><marker id="m" markerWidth="4" markerHeight="4" refX="0" refY="0">
					<circle cx="2" cy="2" r="2" fill="red"/>
				</marker></defs>
				<` + tc.elem + ` points="` + tc.attr + `" fill="red" stroke="blue" stroke-width="2" marker-start="url(#m)" marker-mid="url(#m)" marker-end="url(#m)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 24, Height: 24})
			if err != nil {
				t.Fatalf("Render(invalid %s): %v", tc.elem, err)
			}
			for y := 0; y < 24; y++ {
				for x := 0; x < 24; x++ {
					if got := img.At(x, y).(color.RGBA); got.A != 0 {
						t.Fatalf("invalid %s point list %q painted pixel (%d,%d): %#v; want no geometry or Marker paint",
							tc.elem, tc.attr, x, y, got)
					}
				}
			}
		})
	}
}


// L1847: basic-shape geometry lengths share SVG viewport bases and reject
// negative/invalid dimensions without leaking paint.
func TestBasicShapeGeometryLengthResolutionMatrix(t *testing.T) {
	closeTo := func(got, want float64) bool { return math.Abs(got-want) < 1e-9 }
	if got := svgViewportLength("25%", -1, 200, 16, 16); !closeTo(got, 50) {
		t.Fatalf("25%% viewport length = %v, want 50", got)
	}
	if got := svgViewportLength("1e999", -1, 200, 16, 16); got != -1 {
		t.Fatalf("overflowing geometry length = %v, want fallback -1", got)
	}
	if got := svgViewportLength("NaN", -1, 200, 16, 16); got != -1 {
		t.Fatalf("non-finite geometry length = %v, want fallback -1", got)
	}
	if got := svgCircleRadius("-2", 200, 100, 16, 16); got != 0 {
		t.Fatalf("negative circle radius = %v, want zero", got)
	}
	if got := svgCircleRadius("10%", 200, 100, 16, 16); !closeTo(got, svgViewportNormalizedDiagonal(200, 100)*0.1) {
		t.Fatalf("percentage circle radius = %v, want normalized-diagonal percentage", got)
	}
	if rx, ry := svgEllipseRadii("10%", "20%", 200, 100, 16, 16); !closeTo(rx, 20) || !closeTo(ry, 20) {
		t.Fatalf("percentage ellipse radii = (%v,%v), want (20,20)", rx, ry)
	}
	if rx, ry := svgRectCornerRadii("auto", "25%", 200, 100, 80, 40, 16, 16); !closeTo(rx, 25) || !closeTo(ry, 20) {
		t.Fatalf("auto/clamped rect radii = (%v,%v), want (25,20)", rx, ry)
	}
	line := &svgNode{name: "line", attrs: map[string]string{"x1": "10%", "y1": "20%", "x2": "90%", "y2": "80%"}}
	endpoints := svgLineEndpoints(line, 200, 100, 16, 16)
	if len(endpoints) != 2 || !closeTo(endpoints[0].x, 20) || !closeTo(endpoints[0].y, 20) ||
		!closeTo(endpoints[1].x, 180) || !closeTo(endpoints[1].y, 80) {
		t.Fatalf("percentage line endpoints = %#v, want [(20,20),(180,80)]", endpoints)
	}

	invalidSVGs := []struct {
		name string
		elem string
	}{
		{name: "negative rectangle width", elem: `<rect x="2" y="2" width="-5" height="10" fill="red" stroke="blue" stroke-width="2"/>`},
		{name: "negative rectangle height", elem: `<rect x="2" y="2" width="10" height="-5" fill="red" stroke="blue" stroke-width="2"/>`},
		{name: "negative circle radius", elem: `<circle cx="10" cy="10" r="-4" fill="red" stroke="blue" stroke-width="2"/>`},
		{name: "non-finite rectangle width", elem: `<rect x="2" y="2" width="NaN" height="10" fill="red"/>`},
	}
	for _, tc := range invalidSVGs {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24">` + tc.elem + `</svg>`)
			img, err := Render(src, Options{Width: 24, Height: 24})
			if err != nil { t.Fatalf("Render(%s): %v", tc.name, err) }
			for y := 0; y < 24; y++ {
				for x := 0; x < 24; x++ {
					if got := img.At(x, y).(color.RGBA); got.A != 0 {
						t.Fatalf("%s painted pixel (%d,%d): %#v; want transparent", tc.name, x, y, got)
					}
				}
			}
		})
	}
}


// L1848: rectangle corner-radius used values and degenerate dimensions.
func TestRectangleCornerRadiusAutoInvalidAndDegenerateCases(t *testing.T) {
	closeTo := func(got, want float64) bool { return math.Abs(got-want) < 1e-9 }
	cases := []struct {
		name, rx, ry string
		boxWidth, boxHeight float64
		wantX, wantY float64
	}{
		{name: "both omitted", wantX: 0, wantY: 0},
		{name: "rx copies to ry", rx: "6", wantX: 6, wantY: 6},
		{name: "ry copies to rx", ry: "8", wantX: 8, wantY: 8},
		{name: "rx auto copies ry", rx: "auto", ry: "7", wantX: 7, wantY: 7},
		{name: "ry auto copies rx", rx: "9", ry: "auto", wantX: 9, wantY: 9},
		{name: "auto rx clamps to its own width", rx: "auto", ry: "8", boxWidth: 20, boxHeight: 10, wantX: 8, wantY: 5},
		{name: "auto ry clamps to its own height", rx: "8", ry: "auto", boxWidth: 10, boxHeight: 20, wantX: 5, wantY: 8},
		{name: "both auto", rx: "auto", ry: "auto", wantX: 0, wantY: 0},
		{name: "negative rx invalid", rx: "-3", ry: "5", wantX: 0, wantY: 5},
		{name: "negative ry invalid", rx: "4", ry: "-2", wantX: 4, wantY: 0},
		{name: "invalid rx", rx: "bogus", ry: "5", wantX: 0, wantY: 5},
		{name: "percentage axes", rx: "10%", ry: "20%", boxWidth: 40, boxHeight: 40, wantX: 20, wantY: 20},
		{name: "clamp each axis", rx: "90", ry: "90", wantX: 10, wantY: 10},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			boxWidth, boxHeight := tc.boxWidth, tc.boxHeight
			if boxWidth == 0 { boxWidth = 20 }
			if boxHeight == 0 { boxHeight = 20 }
			rx, ry := svgRectCornerRadii(tc.rx, tc.ry, 200, 100, boxWidth, boxHeight, 16, 16)
			if !closeTo(rx, tc.wantX) || !closeTo(ry, tc.wantY) {
				t.Fatalf("used radii=(%v,%v), want (%v,%v)", rx, ry, tc.wantX, tc.wantY)
			}
		})
	}

	render := func(t *testing.T, elem string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24">` + elem + `</svg>`)
		img, err := Render(src, Options{Width: 24, Height: 24})
		if err != nil { t.Fatalf("Render(%s): %v", elem, err) }
		return img
	}
	corner := image.Pt(2, 2)
	centerTop := image.Pt(12, 2)
	for _, tc := range []struct {
		name, elem string
		cornerPainted bool
	}{
		{name: "rx alone copies to ry", elem: `<rect x="2" y="2" width="20" height="20" rx="8" fill="red"/>`, cornerPainted: false},
		{name: "ry alone copies to rx", elem: `<rect x="2" y="2" width="20" height="20" ry="8" fill="red"/>`, cornerPainted: false},
		{name: "negative rx is ignored", elem: `<rect x="2" y="2" width="20" height="20" rx="-8" fill="red"/>`, cornerPainted: true},
		{name: "auto rx and ry are square", elem: `<rect x="2" y="2" width="20" height="20" rx="auto" ry="auto" fill="red"/>`, cornerPainted: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img := render(t, tc.elem)
			gotCorner := img.RGBAAt(corner.X, corner.Y).A != 0
			if gotCorner != tc.cornerPainted {
				t.Fatalf("corner painted=%v, want %v", gotCorner, tc.cornerPainted)
			}
			if img.RGBAAt(centerTop.X, centerTop.Y).A == 0 {
				t.Fatal("rectangle top edge center should remain painted")
			}
		})
	}

	for _, tc := range []struct{name, elem string}{
		{name: "zero width", elem: `<rect x="2" y="2" width="0" height="18" fill="red" stroke="blue" stroke-width="4"/>`},
		{name: "zero height", elem: `<rect x="2" y="2" width="18" height="0" fill="red" stroke="blue" stroke-width="4"/>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img := render(t, tc.elem)
			for y:=0;y<24;y++ { for x:=0;x<24;x++ {
				if img.RGBAAt(x,y).A != 0 { t.Fatalf("degenerate rect painted at (%d,%d)",x,y) }
			} }
		})
	}
}


// L1849: CSS geometry declarations participate in the cascade after SVG
// presentation attributes. Invalid declarations are discarded without
// erasing a valid presentation-attribute value.
func TestRectangleCornerRadiusCSSGeometryCascade(t *testing.T) {
	render := func(rect string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">` + rect + `</svg>`)
		img, err := Render(src, Options{Width: 32, Height: 32})
		if err != nil {
			t.Fatalf("Render(%s): %v", rect, err)
		}
		return img
	}
	assertSame := func(name string, got, want image.Image) {
		t.Helper()
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				gr, gg, gb, ga := got.At(x, y).RGBA()
				wr, wg, wb, wa := want.At(x, y).RGBA()
				if gr != wr || gg != wg || gb != wb || ga != wa {
					t.Fatalf("%s differs at (%d,%d): got (%d,%d,%d,%d), want (%d,%d,%d,%d)", name, x, y, gr, gg, gb, ga, wr, wg, wb, wa)
				}
			}
		}
	}

	// CSS geometry properties override the corresponding XML presentation
	// attributes; the two declarations must resolve to the same used radii.
	cssOverride := render(`<rect x="4" y="4" width="24" height="24" rx="8" ry="8" style="rx: 2px; ry: 2px" fill="red"/>`)
	attributeValue := render(`<rect x="4" y="4" width="24" height="24" rx="2" ry="2" fill="red"/>`)
	assertSame("CSS rx/ry override presentation attributes", cssOverride, attributeValue)

	// A malformed CSS declaration is invalid at parse time and must not
	// suppress the valid lower-priority presentation attribute.
	invalidDeclaration := render(`<rect x="4" y="4" width="24" height="24" rx="8" ry="8" style="rx: bogus; ry: bogus" fill="red"/>`)
	presentationAttribute := render(`<rect x="4" y="4" width="24" height="24" rx="8" ry="8" fill="red"/>`)
	assertSame("invalid CSS declarations preserve presentation attributes", invalidDeclaration, presentationAttribute)
}


// L1850: CSS geometry values are finalized after cascade, including custom
// property substitution and CSS-wide keywords. A failed var() substitution
// computes to the property's initial value rather than exposing an XML hint.
func TestRectangleCornerRadiusCustomPropertyInheritanceKeywords(t *testing.T) {
	render := func(rectStyle string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32"><g style="--corner: 6px">` +
			`<rect x="4" y="4" width="24" height="24" rx="2" ry="2" style="` + rectStyle + `" fill="red"/>` +
			`</g></svg>`)
		img, err := Render(src, Options{Width: 32, Height: 32})
		if err != nil { t.Fatalf("Render(%q): %v", rectStyle, err) }
		return img
	}
	want6Src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32"><rect x="4" y="4" width="24" height="24" rx="6" ry="6" fill="red"/></svg>`)
	want6, err := Render(want6Src, Options{Width: 32, Height: 32})
	if err != nil { t.Fatal(err) }
	want4Src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32"><rect x="4" y="4" width="24" height="24" rx="4" ry="4" fill="red"/></svg>`)
	want4, err := Render(want4Src, Options{Width: 32, Height: 32})
	if err != nil { t.Fatal(err) }
	assertSame := func(name string, got, want image.Image) {
		t.Helper()
		for y := 0; y < 32; y++ { for x := 0; x < 32; x++ {
			gr, gg, gb, ga := got.At(x,y).RGBA()
			wr, wg, wb, wa := want.At(x,y).RGBA()
			if gr != wr || gg != wg || gb != wb || ga != wa {
				t.Fatalf("%s differs at (%d,%d)", name, x, y)
			}
		} }
	}
	for _, tc := range []struct{name, style string; want image.Image}{
		{name:"inherit", style:"--corner: inherit; rx: var(--corner); ry: var(--corner)", want:want6},
		{name:"unset inherits custom property", style:"--corner: unset; rx: var(--corner); ry: var(--corner)", want:want6},
		{name:"initial makes custom property unavailable and uses fallback", style:"--corner: initial; rx: var(--corner, 4px); ry: var(--corner, 4px)", want:want4},
	} {
		t.Run(tc.name, func(t *testing.T) { assertSame(tc.name, render(tc.style), tc.want) })
	}
}

func TestRectangleCornerRadiusComputedCSSValues(t *testing.T) {
	render := func(t *testing.T, rect string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">` + rect + `</svg>`)
		img, err := Render(src, Options{Width: 32, Height: 32})
		if err != nil {
			t.Fatalf("Render(%s): %v", rect, err)
		}
		return img
	}
	assertSame := func(t *testing.T, name string, got, want image.Image) {
		t.Helper()
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				gr, gg, gb, ga := got.At(x, y).RGBA()
				wr, wg, wb, wa := want.At(x, y).RGBA()
				if gr != wr || gg != wg || gb != wb || ga != wa {
					t.Fatalf("%s differs at (%d,%d): got (%d,%d,%d,%d), want (%d,%d,%d,%d)", name, x, y, gr, gg, gb, ga, wr, wg, wb, wa)
				}
			}
		}
	}

	square := render(t, `<rect x="4" y="4" width="24" height="24" fill="red"/>`)
	rounded6 := render(t, `<rect x="4" y="4" width="24" height="24" rx="6" ry="6" fill="red"/>`)
	rounded4 := render(t, `<rect x="4" y="4" width="24" height="24" rx="4" ry="4" fill="red"/>`)

	for _, tc := range []struct {
		name, style string
		want image.Image
	}{
		{name: "var custom property", style: `--corner: 6px; rx: var(--corner); ry: var(--corner)`, want: rounded6},
		{name: "var fallback", style: `rx: var(--missing, 4px); ry: var(--missing, 4px)`, want: rounded4},
		{name: "initial keyword", style: `rx: initial`, want: square},
		{name: "unset keyword", style: `rx: unset`, want: square},
		{name: "unresolved var computes to initial", style: `rx: var(--missing)`, want: square},
		{name: "cyclic var computes to initial", style: `--a: var(--b); --b: var(--a); rx: var(--a)`, want: square},
		// CSS custom-property cycle detection includes var() references in
		// fallback arguments, even when the primary reference is available.
		{name: "self cycle in unused fallback computes to initial", style: `--present: 6px; --a: var(--present, var(--a)); rx: var(--a); ry: var(--a)`, want: square},
		{name: "mutual cycle in unused fallback computes to initial", style: `--present: 6px; --a: var(--present, var(--b)); --b: var(--a); rx: var(--a); ry: var(--a)`, want: square},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := render(t, `<rect x="4" y="4" width="24" height="24" rx="8" ry="8" style="` + tc.style + `" fill="red"/>`)
			assertSame(t, tc.name, got, tc.want)
		})
	}
}


// L1851: CSS-wide rollback distinguishes reverting the author origin from
// reverting only the unlayered inline layer. Negative CSS radius values remain
// cascade winners and compute to the initial (square-corner) value.
func TestRectangleCornerRadiusCascadeRollbackAndNegativeCSS(parent *testing.T) {
	parent.Helper()
	render := func(tb *testing.T, rx, ry, style string) image.Image {
		tb.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32"><rect x="4" y="4" width="24" height="24" rx="` + rx + `" ry="` + ry + `" style="` + style + `" fill="red"/></svg>`)
		img, err := Render(src, Options{Width: 32, Height: 32})
		if err != nil {
			tb.Fatalf("Render(rx=%q, ry=%q, style=%q): %v", rx, ry, style, err)
		}
		return img
	}
	assertSame := func(tb *testing.T, name string, got, want image.Image) {
		tb.Helper()
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				gr, gg, gb, ga := got.At(x, y).RGBA()
				wr, wg, wb, wa := want.At(x, y).RGBA()
				if gr != wr || gg != wg || gb != wb || ga != wa {
					tb.Fatalf("%s differs at (%d,%d): got (%d,%d,%d,%d), want (%d,%d,%d,%d)", name, x, y, gr, gg, gb, ga, wr, wg, wb, wa)
				}
			}
		}
	}

	square := render(parent, "0", "0", "")
	rounded4 := render(parent, "4", "4", "")
	rounded8 := render(parent, "8", "8", "")
	elliptical48 := render(parent, "4", "8", "")
	for _, tc := range []struct {
		name, rx, ry, style string
		want image.Image
	}{
		{name: "revert author origin computes rx to auto", rx: "4", ry: "8", style: "rx: revert", want: rounded8},
		{name: "revert inline layer exposes presentation hint", rx: "4", ry: "8", style: "rx: revert-layer", want: elliptical48},
		{name: "negative CSS rx computes to auto", rx: "8", ry: "4", style: "rx: -4px", want: rounded4},
		{name: "negative CSS math rx computes to auto", rx: "8", ry: "4", style: "rx: calc(-4px)", want: rounded4},
		{name: "negative CSS ry computes to auto", rx: "4", ry: "8", style: "ry: -4px", want: rounded4},
		{name: "both negative CSS radii compute to auto", rx: "8", ry: "4", style: "rx: -4px; ry: -4px", want: square},
	} {
		parent.Run(tc.name, func(sub *testing.T) {
			got := render(sub, tc.rx, tc.ry, tc.style)
			assertSame(sub, tc.name, got, tc.want)
		})
	}
}

// L1852: named cascade layers reverse their precedence for !important
// declarations. revert-layer removes only the winning layer's declarations.
func TestRectangleCornerRadiusNamedLayerRollbackAndImportantOrder(t *testing.T) {
	render := func(styleSheet, inlineStyle string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32"><style>` + styleSheet + `</style><rect x="4" y="4" width="24" height="24" rx="2" ry="2" style="` + inlineStyle + `" fill="red"/></svg>`)
		img, err := Render(src, Options{Width: 32, Height: 32})
		if err != nil {
			t.Fatalf("Render(stylesheet=%q, inline=%q): %v", styleSheet, inlineStyle, err)
		}
		return img
	}
	assertSame := func(name string, got, want image.Image) {
		t.Helper()
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				gr, gg, gb, ga := got.At(x, y).RGBA()
				wr, wg, wb, wa := want.At(x, y).RGBA()
				if gr != wr || gg != wg || gb != wb || ga != wa {
					t.Fatalf("%s differs at (%d,%d): got (%d,%d,%d,%d), want (%d,%d,%d,%d)", name, x, y, gr, gg, gb, ga, wr, wg, wb, wa)
				}
			}
		}
	}

	rounded4 := render("", "rx: 4px; ry: 4px")
	rounded8 := render("", "rx: 8px; ry: 8px")
	for _, tc := range []struct {
		name, sheet, inline string
		want image.Image
	}{
		{
			name: "named layer rollback exposes previous layer",
			sheet: `@layer base, theme;
				@layer base { rect { rx: 4px; ry: 4px; } }
				@layer theme {
					rect { rx: 8px; ry: 8px; }
					rect { rx: revert-layer; ry: revert-layer; }
				}`,
			want: rounded4,
		},
		{
			name: "important layer order is reversed",
			sheet: `@layer base, theme;
				@layer base { rect { rx: 4px !important; ry: 4px !important; } }
				@layer theme { rect { rx: 8px !important; ry: 8px !important; } }`,
			want: rounded4,
		},
		{
			name: "inline important beats layered important",
			sheet: `@layer base { rect { rx: 4px !important; ry: 4px !important; } }`,
			inline: "rx: 8px !important; ry: 8px !important",
			want: rounded8,
		},
		{
			name: "normal inline declaration does not beat stylesheet important",
			sheet: `@layer base { rect { rx: 4px !important; ry: 4px !important; } }`,
			inline: "rx: 8px; ry: 8px",
			want: rounded4,
		},
		{
			name: "normal inline declaration beats named layers",
			sheet: `@layer base { rect { rx: 4px; ry: 4px; } }`,
			inline: "rx: 8px; ry: 8px",
			want: rounded8,
		},
		{
			name: "inline revert-layer reveals named stylesheet layer",
			sheet: `@layer base { rect { rx: 4px; ry: 4px; } }`,
			inline: "rx: revert-layer; ry: revert-layer",
			want: rounded4,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertSame(tc.name, render(tc.sheet, tc.inline), tc.want)
		})
	}
}

func TestCollectCSSRulesMalformedLayerRegistrationIsAtomic(t *testing.T) {
	for _, tc := range []struct {
		name string
		bad  string
	}{
		{name: "malformed dotted block name", bad: "@layer parent..broken { rect { rx: 2px; } }"},
		{name: "malformed dotted statement list", bad: "@layer parent.valid, parent..broken;"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := &svgNode{name: "svg", children: []*svgNode{
				{name: "style", text: tc.bad},
				{name: "style", text: "@layer recovered { rect { rx: 7px; } }"},
			}}
			rules := collectCSSRules(root)
			if len(rules) != 1 {
				t.Fatalf("got %d rules after malformed layer syntax; want only the recovery rule", len(rules))
			}
			if rules[0].layer == "" || rules[0].layerOrder != 0 || rules[0].declarations["rx"] != "7px" {
				t.Fatalf("malformed layer syntax leaked registration state: %#v", rules[0])
			}
		})
	}
}

func TestCollectCSSRulesRecoversAfterStrayTopLevelClosingBrace(t *testing.T) {
	root := &svgNode{name: "svg", children: []*svgNode{
		{name: "style", text: `} @layer recovered { rect { rx: 7px; } }`},
	}}
	rules := collectCSSRules(root)
	if len(rules) != 1 {
		t.Fatalf("got %d rules after stray top-level closing brace; want 1", len(rules))
	}
	if rules[0].layer == "" || rules[0].layerOrder != 0 || rules[0].declarations["rx"] != "7px" {
		t.Fatalf("valid layer after stray closing brace was not recovered: %#v", rules[0])
	}
}

func TestCollectCSSRulesRepeatedOrderStatementsWithAnonymousParents(t *testing.T) {
	root := &svgNode{name: "svg", children: []*svgNode{
		{name: "style", text: `@layer alpha, beta;
			@layer { @layer child; rect { rx: 4px; } }`},
		{name: "style", text: `@layer beta, alpha;
			@layer { @layer child; rect { rx: 8px; } }`},
	}}
	rules := collectCSSRules(root)
	if len(rules) != 2 {
		t.Fatalf("got %d rules; want 2", len(rules))
	}
	if rules[0].layer == rules[1].layer {
		t.Fatalf("anonymous parent identities unexpectedly merged: %q", rules[0].layer)
	}
	if rules[0].layerOrder >= rules[1].layerOrder {
		t.Fatalf("later anonymous parent should retain later first-declaration order: %d >= %d", rules[0].layerOrder, rules[1].layerOrder)
	}
	if rules[0].declarations["rx"] != "4px" || rules[1].declarations["rx"] != "8px" {
		t.Fatalf("unexpected declarations: %#v", rules)
	}
}

func TestCollectCSSRulesInvalidGeometryDeclarationKeepsPreviousValue(t *testing.T) {
	root := &svgNode{name: "svg", children: []*svgNode{
		{name: "style", text: `rect { rx: 6px; rx: bogus; rx: 8px !important; rx: invalid !important; }`},
	}}
	rules := collectCSSRules(root)
	if len(rules) != 1 {
		t.Fatalf("got %d rules; want 1", len(rules))
	}
	if got := rules[0].declarations["rx"]; got != "8px" || !rules[0].important["rx"] {
		t.Fatalf("invalid later declarations replaced valid cascade winner: rx=%q important=%v", got, rules[0].important["rx"])
	}
}

func TestCollectCSSRulesLayerBudgetRollback(t *testing.T) {
	root := &svgNode{name: "svg"}
	style := &svgNode{name: "style", text: ""}
	root.children = append(root.children, style)
	const depth = 100
	for i := 0; i < depth; i++ { style.text += "@layer a{" }
	style.text += "rect { rx: 3px; }"
	for i := 0; i < depth; i++ { style.text += "}" }
	recovery := &svgNode{name: "style", text: "@layer recovered { rect { rx: 7px; } }"}
	root.children = append(root.children, recovery)

	rules := collectCSSRules(root)
	if len(rules) != 1 {
		t.Fatalf("collectCSSRules returned %d rules after over-budget stylesheet; want only the following stylesheet's rule", len(rules))
	}
	if rules[0].layer == "" || rules[0].layerOrder != 0 || rules[0].declarations["rx"] != "7px" {
		t.Fatalf("later stylesheet inherited partial layer state: %#v", rules[0])
	}
}

func TestRectangleCornerRadiusNestedAndRepeatedCascadeLayers(t *testing.T) {
	renderWithT := func(t *testing.T, styles []string, inline string) image.Image {
		t.Helper()
		sheet := ""
		for _, style := range styles { sheet += "<style>" + style + "</style>" }
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">` + sheet + `<rect x="4" y="4" width="24" height="24" rx="2" ry="2" style="` + inline + `" fill="red"/></svg>`)
		if strings.Contains(inline, "revert-layer") {
			debugRoot, parseErr := parseSVG(bytes.NewReader(src))
			if parseErr != nil { t.Fatalf("diagnostic parse: %v", parseErr) }
			var debugRect *svgNode
			var findRect func(*svgNode)
			findRect = func(n *svgNode) {
				if n == nil || debugRect != nil { return }
				if n.name == "rect" { debugRect = n; return }
				for _, child := range n.children { findRect(child) }
			}
			findRect(debugRoot)
			if debugRect != nil {
				got, ok := styleProperty(debugRect, "rx")
				t.Logf("revert-layer diagnostic: rx candidates=%#v inline=%q inlineOK=%v inlineImportant=%v stylesheetFallback=%#v computedRx=%q/%v",
					cssCascadeCandidates(debugRect, "rx"), func() string { v, _, _ := cssDeclarationValue(debugRect.attrs["style"], "rx"); return v }(),
					func() bool { _, ok, _ := cssDeclarationValue(debugRect.attrs["style"], "rx"); return ok }(),
					func() bool { _, _, important := cssDeclarationValue(debugRect.attrs["style"], "rx"); return important }(),
					func() []cssCascadeCandidate { c := cssCascadeCandidates(debugRect, "rx"); out := make([]cssCascadeCandidate, 0, len(c)); for _, candidate := range c { if !candidate.inline { out = append(out, candidate) } }; return out }(), got, ok)
			}
		}
		img, err := Render(src, Options{Width: 32, Height: 32})
		if err != nil { t.Fatalf("Render(styles=%q, inline=%q): %v", styles, inline, err) }
		return img
	}
	assertSame := func(t *testing.T, name string, got, want image.Image) {
		t.Helper()
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				gr, gg, gb, ga := got.At(x, y).RGBA()
				wr, wg, wb, wa := want.At(x, y).RGBA()
				if gr != wr || gg != wg || gb != wb || ga != wa {
					t.Fatalf("%s differs at (%d,%d): got (%d,%d,%d,%d), want (%d,%d,%d,%d)", name, x, y, gr, gg, gb, ga, wr, wg, wb, wa)
				}
			}
		}
	}
	rounded4 := renderWithT(t, nil, "rx: 4px; ry: 4px")
	rounded8 := renderWithT(t, nil, "rx: 8px; ry: 8px")
	for _, tc := range []struct {
		name string
		styles []string
		inline string
		want image.Image
	}{
		{
			name: "parent implicit sublayer follows nested child for normal declarations",
			styles: []string{`@layer framework {
				@layer theme { rect { rx: 8px; ry: 8px; } }
				rect { rx: 4px; ry: 4px; }
			}`},
			want: rounded4,
		},
		{
			name: "nested child wins important declarations against parent implicit sublayer",
			styles: []string{`@layer framework {
				@layer theme { rect { rx: 8px !important; ry: 8px !important; } }
				rect { rx: 4px !important; ry: 4px !important; }
			}`},
			want: rounded8,
		},
		{
			name: "same named layer continues across style elements and later rule wins",
			styles: []string{
				`@layer shared { rect { rx: 4px; ry: 4px; } }`,
				`@layer shared { rect { rx: 8px; ry: 8px; } }`,
			},
			want: rounded8,
		},
		{
			name: "dotted layer name aliases equivalent nested path",
			styles: []string{
				`@layer framework.base { rect { rx: 4px; ry: 4px; } }`,
				`@layer framework { @layer base { rect { rx: 8px; ry: 8px; } } }`,
			},
			want: rounded8,
		},
		{
			name: "important revert-layer skips same layer normal declarations",
			styles: []string{`@layer base, theme;
				@layer base { rect { rx: 4px !important; ry: 4px !important; } }
				@layer theme {
					rect { rx: 8px; ry: 8px; }
					rect { rx: revert-layer !important; ry: revert-layer !important; }
				}`},
			want: rounded4,
		},
		{
			name: "nested child revert-layer exposes parent implicit sublayer",
			styles: []string{`@layer framework {
				rect { rx: 4px; ry: 4px; }
				@layer theme {
					rect { rx: 8px; ry: 8px; }
					rect { rx: revert-layer; ry: revert-layer; }
				}
			}`},
			want: rounded4,
		},
		{
			name: "custom property revert-layer resolves from previous named layer",
			styles: []string{`@layer base { rect { --corner: 4px; } }
				@layer theme {
					rect { --corner: 8px; }
					rect { --corner: revert-layer; }
				}`},
			inline: "rx: var(--corner); ry: var(--corner)",
			want: rounded4,
		},
		{
			name: "inline important custom property revert-layer inherits ancestor value",
			styles: []string{`svg { --corner: 4px !important; }`},
			inline: "--corner: revert-layer !important; rx: var(--corner); ry: var(--corner)",
			want: rounded4,
		},
		{
			name: "invalid computed custom property does not use var fallback after substitution",
			styles: []string{`rect { --corner: red; rx: var(--corner, 4px); ry: 4px; }`},
			want: rounded4,
		},
		{
			name: "inline important custom property revert-layer preserves unlayered stylesheet important",
			styles: []string{`rect { --corner: 4px !important; }`},
			inline: "--corner: revert-layer !important; rx: var(--corner); ry: var(--corner)",
			want: rounded4,
		},
		{
			name: "inline important custom property revert-layer preserves layered stylesheet important",
			styles: []string{`@layer base { rect { --corner: 4px !important; } }`},
			inline: "--corner: revert-layer !important; rx: var(--corner); ry: var(--corner)",
			want: rounded4,
		},
		{
			name: "separate anonymous layers have unique identities and reverse important order",
			styles: []string{`@layer { rect { rx: 4px !important; ry: 4px !important; } }
				@layer { rect { rx: 8px !important; ry: 8px !important; } }`},
			want: rounded4,
		},
		{
			name: "same named child layer is shared within one anonymous parent",
			styles: []string{`@layer {
					@layer foo { rect { rx: 4px !important; ry: 4px !important; } }
					@layer foo { rect { rx: 8px !important; ry: 8px !important; } }
				}`},
			want: rounded8,
		},
		{
			name: "layer statement order is fixed by first declaration across style elements",
			styles: []string{
				`@layer alpha, beta;`,
				`@layer beta, alpha;
					@layer alpha { rect { rx: 4px !important; ry: 4px !important; } }
					@layer beta { rect { rx: 8px !important; ry: 8px !important; } }`,
			},
			want: rounded4,
		},
		{
			name: "inline important revert-layer preserves unlayered stylesheet important",
			styles: []string{`rect { rx: 4px !important; ry: 4px !important; }`},
			inline: "rx: revert-layer !important; ry: revert-layer !important",
			want: rounded4,
		},
		{
			name: "inline important revert-layer exposes stylesheet important declarations",
			styles: []string{`@layer base { rect { rx: 4px !important; ry: 4px !important; } }`},
			inline: "rx: revert-layer !important; ry: revert-layer !important",
			want: rounded4,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertSame(t, tc.name, renderWithT(t, tc.styles, tc.inline), tc.want)
		})
	}
}


// L1859: nested var() fallback chains must resolve in the custom property's
// defining element context, including inherited references. Nested @media and
// @layer recovery must not leak inactive or malformed layer registrations.
func TestCustomPropertyNestedFallbackResolvesInheritedValues(t *testing.T) {
	render := func(svg string) image.Image {
		t.Helper()
		img, err := Render([]byte(svg), Options{Width: 32, Height: 32})
		if err != nil {
			t.Fatalf("Render(): %v", err)
		}
		return img
	}
	assertSame := func(name string, got, want image.Image) {
		t.Helper()
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				gr, gg, gb, ga := got.At(x, y).RGBA()
				wr, wg, wb, wa := want.At(x, y).RGBA()
				if gr != wr || gg != wg || gb != wb || ga != wa {
					t.Fatalf("%s differs at (%d,%d)", name, x, y)
				}
			}
		}
	}

	got := render(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">
		<g style="--base: 6px">
			<g style="--nested: var(--missing, var(--base, 4px))">
				<rect x="4" y="4" width="24" height="24"
					style="rx: var(--nested, 2px); ry: var(--nested, 2px)" fill="red"/>
			</g>
		</g>
	</svg>`)
	want := render(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">
		<rect x="4" y="4" width="24" height="24" rx="6" ry="6" fill="red"/>
	</svg>`)
	assertSame("nested var() fallback resolves inherited custom property", got, want)

	// The inherited custom property's nested fallback is computed where that
	// property is declared, not against a descendant's later override.
	inherited := render(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">
		<g style="--base: 6px">
			<g style="--nested: var(--missing, var(--base, 4px))">
				<rect x="4" y="4" width="24" height="24"
					style="--base: 10px; rx: var(--nested); ry: var(--nested)" fill="red"/>
			</g>
		</g>
	</svg>`)
	assertSame("inherited custom property retains defining-context fallback", inherited, want)
}

func TestCollectCSSRulesNestedMediaLayerRecoveryBoundaries(t *testing.T) {
	root := &svgNode{name: "svg", children: []*svgNode{
		{name: "style", text: `
			@media print {
				@layer inactive { rect { rx: 1px; } }
			}
			@media screen {
				@layer parent..broken { rect { rx: 2px; } }
				@layer recovered { rect { rx: 7px; } }
			}
			@layer outside { rect { rx: 9px; } }
		`},
	}}
	rules := collectCSSRules(root)
	if len(rules) != 2 {
		t.Fatalf("got %d rules; want recovered nested layer and following outer layer; emitted rules: %#v", len(rules), rules)
	}
	if rules[0].layer == "" || rules[0].layerOrder != 0 || rules[0].declarations["rx"] != "7px" {
		t.Fatalf("inactive or malformed nested layer leaked state: %#v", rules[0])
	}
	if rules[1].layer == "" || rules[1].layerOrder != 1 || rules[1].declarations["rx"] != "9px" {
		t.Fatalf("outer layer ordering changed after nested recovery: %#v", rules[1])
	}

	// A stray closing brace after a valid nested media block is a recoverable
	// top-level parse error; the following layer must still be collected.
	recoveredRoot := &svgNode{name: "svg", children: []*svgNode{
		{name: "style", text: `@media screen { @layer active { rect { rx: 3px; } } } } @layer after { rect { rx: 8px; } }`},
	}}
	recovered := collectCSSRules(recoveredRoot)
	if len(recovered) != 2 {
		t.Fatalf("got %d rules after nested media recovery; want 2; emitted rules: %#v", len(recovered), recovered)
	}
	if recovered[0].layerOrder != 0 || recovered[0].declarations["rx"] != "3px" ||
		recovered[1].layerOrder != 1 || recovered[1].declarations["rx"] != "8px" {
		t.Fatalf("unexpected layer state after nested media recovery: %#v", recovered)
	}
}


// L1860: CSS custom-property dependency cycles include references inside
// fallback branches, while escaped function/property identifiers remain valid.
func TestCustomPropertyFallbackDependencyCyclesAndEscapedVarTokens(t *testing.T) {
	render := func(style string) (image.Image, error) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">
			<rect x="4" y="4" width="24" height="24" rx="2" ry="2" fill="red" style="` + style + `"/>
		</svg>`)
		return Render(src, Options{Width: 32, Height: 32})
	}
	assertSame := func(name string, got, want image.Image) error {
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				gr, gg, gb, ga := got.At(x, y).RGBA()
				wr, wg, wb, wa := want.At(x, y).RGBA()
				if gr != wr || gg != wg || gb != wb || ga != wa {
					return fmt.Errorf("%s differs at (%d,%d): got %#v want %#v", name, x, y, got.At(x, y), want.At(x, y))
				}
			}
		}
		return nil
	}

	rounded4, err := render("rx: 4px; ry: 4px")
	if err != nil { t.Fatal(err) }
	rounded6, err := render("rx: 6px; ry: 6px")
	if err != nil { t.Fatal(err) }
	for _, tc := range []struct {
		name  string
		style string
		want  image.Image
	}{
		{
			name: "cycle hidden in fallback invalidates primary despite available first choice",
			style: "--known: 8px; --a: var(--known, var(--b)); --b: var(--a); rx: var(--a, 4px); ry: var(--a, 4px)",
			want: rounded4,
		},
		{
			name: "fallback-only dependency cycle uses declaration-site fallback",
			style: "--a: var(--missing, var(--b)); --b: var(--a); rx: var(--a, 4px); ry: var(--a, 4px)",
			want: rounded4,
		},
		{
			name: "escaped var function identifier resolves",
			style: "--corner: 6px; rx: v\\61 r(--corner); ry: v\\61 r(--corner)",
			want: rounded6,
		},
		{
			name: "escaped custom property identifier resolves",
			style: "--corner: 6px; rx: var(--\\63 orner); ry: var(--\\63 orner)",
			want: rounded6,
		},
		{
			name: "comments around var arguments do not change tokenization",
			style: "--corner: 6px; rx: var(/* before */ --corner /* after */, 4px); ry: var(/* before */ --corner /* after */, 4px)",
			want: rounded6,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := render(tc.style)
			if err != nil { t.Fatalf("Render(style=%q): %v", tc.style, err) }
			if err := assertSame(tc.name, got, tc.want); err != nil { t.Fatal(err) }
		})
	}
}


// L1861: var() token recognition must not match identifier suffixes or strings;
// fallback argument parsing must preserve commas nested in functions.
func TestCSSVarTokenBoundariesAndNestedCommaFallback(t *testing.T) {
	render := func(style string) image.Image {
		t.Helper()
		var escapedStyle bytes.Buffer
		if err := xml.EscapeText(&escapedStyle, []byte(style)); err != nil {
			t.Fatalf("escape style attribute: %v", err)
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">
			<rect x="4" y="4" width="24" height="24" fill="red" style="` + escapedStyle.String() + `"/>
		</svg>`)
		img, err := Render(src, Options{Width: 32, Height: 32})
		if err != nil { t.Fatalf("Render(style=%q): %v", style, err) }
		return img
	}
	assertSame := func(name string, got, want image.Image) {
		t.Helper()
		for y:=0; y<32; y++ { for x:=0; x<32; x++ {
			gr,gg,gb,ga:=got.At(x,y).RGBA()
			wr,wg,wb,wa:=want.At(x,y).RGBA()
			if gr!=wr || gg!=wg || gb!=wb || ga!=wa { t.Fatalf("%s differs at (%d,%d)",name,x,y) }
		} }
	}
	red:=render("fill: rgb(255, 0, 0)")
	black:=render("fill: black")
	for _,tc:=range []struct{name,style string; want image.Image}{
		{name:"nested commas stay inside fallback function",style:"fill: var(--missing, rgb(255, 0, 0))",want:red},
		{name:"nested fallback with inner var and function commas",style:"--tone: var(--missing, rgb(255, 0, 0)); fill: var(--tone, rgb(0, 0, 255))",want:red},
		{name:"identifier suffix myvar is not a var function",style:"--tone: rgb(0, 0, 255); fill: myvar(--tone)",want:black},
		{name:"quoted var text is not substituted",style:"--tone: rgb(0, 0, 255); fill: \"var(--tone)\"",want:black},
		{name:"empty fallback is not treated as a non-empty color",style:"fill: var(--missing,)",want:black},
	}{
		t.Run(tc.name,func(t *testing.T){assertSame(tc.name,render(tc.style),tc.want)})
	}
}


// L1862: the var() scanner must balance nested CSS blocks without treating
// escaped delimiters, quoted delimiters, or comment contents as syntax.
func TestCSSVarFunctionScannerDelimiterAndDepthBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw string
		wantBalanced bool
	}{
		{name:"nested bracket and brace blocks",raw:`var(--x, fn([a, {b: c}]))`,wantBalanced:true},
		{name:"escaped closing parenthesis",raw:`var(--x, fn(a\)b))`,wantBalanced:true},
		{name:"quoted closing parenthesis",raw:`var(--x, fn(")"))`,wantBalanced:true},
		{name:"comment closing parenthesis",raw:`var(--x, fn(a/* ) */b))`,wantBalanced:true},
		{name:"mismatched nested delimiter",raw:`var(--x, fn([a, b))`,wantBalanced:false},
		{name:"unterminated comment",raw:`var(--x, fn(a/* ) ))`,wantBalanced:false},
	} {
		t.Run(tc.name,func(t *testing.T){
			open,ok:=cssVarFunctionTokenAt(tc.raw,0)
			if !ok { t.Fatal("expected var() function token") }
			_,balanced:=cssVarFunctionEnd(tc.raw,open)
			if balanced!=tc.wantBalanced { t.Fatalf("balanced=%v want %v",balanced,tc.wantBalanced) }
		})
	}

	// The resolver must fail safely at its documented recursion guard instead
	// of overflowing the stack on adversarially deep fallback expressions.
	raw:=""
	for i:=0;i<66;i++ { raw+="var(--missing," }
	raw+="1px"
	for i:=0;i<66;i++ { raw+=")" }
	if _,err:=resolveCSSVariables(nil,raw); err==nil {
		t.Fatal("expected deeply nested var() fallback to hit the recursion limit")
	}
}


// L1863: CSS comments are removed before tokenization, and escaped function
// identifiers must retain the complete escape sequence for identifier decoding.
func TestCSSVarFunctionTokenCommentsAndHexEscapes(t *testing.T) {
	for _, tc := range []struct{name, raw string; want bool}{
		{name:"comment before function",raw:`/* lead */var(--x)`,want:true},
		{name:"comment splits function identifier",raw:`v/**/ar(--x)`,want:true},
		{name:"comment before opening parenthesis",raw:`var/**/(--x)`,want:true},
		{name:"comment does not create identifier boundary",raw:`my/**/var(--x)`,want:false},
		{name:"single hex escape with terminator",raw:`v\61 r(--x)`,want:true},
		{name:"six digit escapes",raw:`\000076\000061\000072(--x)`,want:true},
		{name:"hex escape may be followed by a non-hex letter",raw:`v\61r(--x)`,want:true},
		{name:"hex escape consumes following hex digit",raw:`v\61f(--x)`,want:false},
		{name:"escaped newline is not an identifier escape",raw:"v\\\nr(--x)",want:false},
		{name:"unterminated comment in function name",raw:`va/* broken(--x)`,want:false},
	} {
		t.Run(tc.name,func(t *testing.T){
			_,got:=cssVarFunctionTokenAt(tc.raw,0)
			if got!=tc.want { t.Fatalf("cssVarFunctionTokenAt(%q)=%v want %v",tc.raw,got,tc.want) }
		})
	}
}


// L1864: escaped custom-property names and references must use the same decoded
// identifier, while inherited custom properties keep their parent's computed value.
func TestCSSVarEscapedCustomPropertyNamesAndInheritance(t *testing.T) {
	t.Run("escaped custom property name resolves",func(t *testing.T){
		n:=&svgNode{attrs:map[string]string{"style":`--\63 olor: blue`}}
		got,err:=resolveCSSVariables(n,`var(--\63 olor)`)
		if err!=nil { t.Fatalf("resolve escaped custom property: %v",err) }
		if got!="blue" { t.Fatalf("resolved=%q want blue",got) }
	})
	t.Run("escaped var function inside custom property value",func(t *testing.T){
		n:=&svgNode{attrs:map[string]string{"style":`--color: blue; --tone: v\61 r(--color)`}}
		got,err:=resolveCSSVariables(n,`var(--tone)`)
		if err!=nil { t.Fatalf("resolve escaped var() function: %v",err) }
		if got!="blue" { t.Fatalf("resolved=%q want blue",got) }
	})
	t.Run("comments and escapes compose in custom property value",func(t *testing.T){
		n:=&svgNode{attrs:map[string]string{"style":`--color: blue; --tone: v/**/\61 r(--color)`}}
		got,err:=resolveCSSVariables(n,`var(--tone)`)
		if err!=nil { t.Fatalf("resolve commented escaped var() function: %v",err) }
		if got!="blue" { t.Fatalf("resolved=%q want blue",got) }
	})
	t.Run("inherited custom property is computed on its parent",func(t *testing.T){
		parent:=&svgNode{attrs:map[string]string{"style":`--local: blue; --tone: var(--local)`}}
		child:=&svgNode{attrs:map[string]string{"style":`--local: red`},parent:parent}
		got,err:=resolveCSSVariables(child,`var(--tone)`)
		if err!=nil { t.Fatalf("resolve inherited custom property: %v",err) }
		if got!="blue" { t.Fatalf("resolved=%q want blue (parent computed value)",got) }
	})
	t.Run("escaped dependency participates in cycle detection",func(t *testing.T){
		n:=&svgNode{attrs:map[string]string{"style":`--a: var(--\62); --b: var(--a)`}}
		got,err:=resolveCSSVariables(n,`var(--a, green)`)
		if err!=nil { t.Fatalf("resolve cyclic fallback: %v",err) }
		if got!="green" { t.Fatalf("resolved=%q want green",got) }
	})
}


// L1865: dependency graph traversal must ignore non-token text and reject
// cycles even when the cyclic reference appears in a fallback branch.
func TestCSSCustomPropertyDependencyGraphBoundaries(t *testing.T) {
	t.Run("mutual dependency cycle uses outer fallback",func(t *testing.T){
		n:=&svgNode{attrs:map[string]string{"style":`--a: var(--b); --b: var(--a)`}}
		got,err:=resolveCSSVariables(n,`var(--a, green)`)
		if err!=nil { t.Fatalf("resolve cyclic graph fallback: %v",err) }
		if got!="green" { t.Fatalf("resolved=%q want green",got) }
	})
	t.Run("cycle hidden in fallback branch invalidates property",func(t *testing.T){
		n:=&svgNode{attrs:map[string]string{"style":`--a: blue; --b: var(--a, var(--b))`}}
		got,err:=resolveCSSVariables(n,`var(--b, green)`)
		if err!=nil { t.Fatalf("resolve fallback-cycle fallback: %v",err) }
		if got!="green" { t.Fatalf("resolved=%q want green",got) }
	})
	t.Run("quoted and commented var text is not a dependency",func(t *testing.T){
		n:=&svgNode{attrs:map[string]string{"style":`--a: "var(--b)" /* var(--b) */ blue; --b: red`}}
		if cssCustomPropertyHasDependencyCycle(n,"--a") {
			t.Fatal("quoted/commented var text must not form a dependency cycle")
		}
		got,err:=resolveCSSVariables(n,`var(--a)`)
		if err!=nil { t.Fatalf("resolve non-cycle property: %v",err) }
		if got!=`"var(--b)"  blue` { t.Fatalf("resolved=%q",got) }
	})
	t.Run("long acyclic chain fails closed at recursion boundary",func(t *testing.T){
		var style strings.Builder
		for i:=0;i<70;i++ { fmt.Fprintf(&style,"--p%d: var(--p%d); ",i,i+1) }
		style.WriteString("--p70: blue")
		n:=&svgNode{attrs:map[string]string{"style":style.String()}}
		got,err:=resolveCSSVariables(n,`var(--p0, green)`)
		if err!=nil { t.Fatalf("resolve guarded chain fallback: %v",err) }
		if got!="green" { t.Fatalf("resolved=%q want green (guarded chain must fail closed)",got) }
	})
}


// L1866: custom properties are inherited by default; CSS-wide keywords
// override that behavior and must remain case-insensitive at computed value.
func TestCSSCustomPropertyWideKeywordsAndCascade(t *testing.T) {
	render := func(parentStyle, childStyle, sheet string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">
			<style>`+sheet+`</style>
			<g style="`+parentStyle+`">
				<rect x="4" y="4" width="24" height="24" rx="2" ry="2"
					style="`+childStyle+`" fill="red"/>
			</g>
		</svg>`)
		img,err:=Render(src,Options{Width:32,Height:32})
		if err!=nil { t.Fatalf("Render(parent=%q child=%q sheet=%q): %v",parentStyle,childStyle,sheet,err) }
		return img
	}
	assertSame:=func(name string,got,want image.Image){
		t.Helper()
		for y:=0;y<32;y++ { for x:=0;x<32;x++ {
			gr,gg,gb,ga:=got.At(x,y).RGBA()
			wr,wg,wb,wa:=want.At(x,y).RGBA()
			if gr!=wr || gg!=wg || gb!=wb || ga!=wa { t.Fatalf("%s differs at (%d,%d)",name,x,y) }
		} }
	}
	rounded4:=render("--corner: 4px","rx: var(--corner); ry: var(--corner)","")
	rounded8:=render("--corner: 8px","rx: var(--corner); ry: var(--corner)","")
	cases:=[]struct{name,parent,child,sheet string; want image.Image}{
		{name:"unset inherits parent custom property",parent:"--corner: 4px",child:"--corner: unset; rx: var(--corner); ry: var(--corner)",want:rounded4},
		{name:"inherit explicitly inherits parent custom property",parent:"--corner: 4px",child:"--corner: inherit; rx: var(--corner); ry: var(--corner)",want:rounded4},
		{name:"initial makes custom property guaranteed-invalid",parent:"--corner: 4px",child:"--corner: initial; rx: var(--corner, 8px); ry: var(--corner, 8px)",want:rounded8},
		{name:"revert leaves author origin and becomes invalid without lower origin",parent:"--corner: 4px",child:"--corner: revert; rx: var(--corner, 8px); ry: var(--corner, 8px)",want:rounded8},
		{name:"wide keyword matching is case-insensitive",parent:"--corner: 4px",child:"--corner: InHeRiT; rx: var(--corner); ry: var(--corner)",want:rounded4},
		{name:"revert-layer rolls back only winning named layer",parent:"",child:"rx: var(--corner); ry: var(--corner)",sheet:"@layer base, theme; @layer base { rect { --corner: 4px; } } @layer theme { rect { --corner: 8px; } rect { --corner: revert-layer; } }",want:rounded4},
		{name:"important layer order remains reversed for custom properties",parent:"",child:"rx: var(--corner); ry: var(--corner)",sheet:"@layer base, theme; @layer base { rect { --corner: 4px !important; } } @layer theme { rect { --corner: 8px !important; } }",want:rounded4},
	}
	for _,tc:=range cases { t.Run(tc.name,func(t *testing.T){assertSame(tc.name,render(tc.parent,tc.child,tc.sheet),tc.want)}) }
}


// L1867: custom-property declarations follow the importance and inline
// cascade steps; invalid winning var() values compute to unset, not a lower
// declaration, while ordinary token values remain case-sensitive.
func TestCSSCustomPropertyImportanceInlineAndInvalidWinner(t *testing.T) {
	render:=func(t *testing.T, parent, sheet, inline string) image.Image {
		t.Helper()
		src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">
			<style>`+sheet+`</style>
			<g style="`+parent+`">
				<rect x="4" y="4" width="24" height="24" rx="2" ry="2"
					style="`+inline+`" fill="red"/>
			</g>
		</svg>`)
		if strings.Contains(inline, "--corner:") {
			debugRoot, parseErr := parseSVG(bytes.NewReader(src))
			if parseErr != nil { t.Fatalf("diagnostic parse: %v", parseErr) }
			var debugRect *svgNode
			var findRect func(*svgNode)
			findRect = func(n *svgNode) {
				if n == nil || debugRect != nil { return }
				if n.name == "rect" { debugRect = n; return }
				for _, child := range n.children { findRect(child) }
			}
			findRect(debugRoot)
			if debugRect != nil {
				custom, exists, definition := cssCustomPropertyValueWithNode(debugRect, "--corner")
				rx, rxOK := styleProperty(debugRect, "rx")
				resolved, resolveErr := resolveCSSVariables(debugRect, rx)
				t.Logf("custom-property diagnostic: candidates=%#v winner=%q exists=%v definition=%p inline=%q rx=%q/%v resolved=%q err=%v",
					cssCascadeCandidates(debugRect, "--corner"), custom, exists, definition, debugRect.attrs["style"], rx, rxOK, resolved, resolveErr)
			}
		}
		img,err:=Render(src,Options{Width:32,Height:32})
		if err!=nil { t.Fatalf("Render(parent=%q sheet=%q inline=%q): %v",parent,sheet,inline,err) }
		return img
	}
	assertSame:=func(t *testing.T, name string,got,want image.Image){
		t.Helper()
		for y:=0;y<32;y++ { for x:=0;x<32;x++ {
			gr,gg,gb,ga:=got.At(x,y).RGBA()
			wr,wg,wb,wa:=want.At(x,y).RGBA()
			if gr!=wr || gg!=wg || gb!=wb || ga!=wa { t.Fatalf("%s differs at (%d,%d): got %#v want %#v",name,x,y,got.At(x,y),want.At(x,y)) }
		} }
	}
	baseline:=func(t *testing.T, value string) image.Image {
		return render(t, "", "", "--corner: "+value+"; rx: var(--corner); ry: var(--corner)")
	}
	rounded4,rounded6,rounded8:=baseline(t,"4px"),baseline(t,"6px"),baseline(t,"8px")
	cases:=[]struct{name,parent,sheet,inline string; want image.Image}{
		{name:"stylesheet important beats normal inline custom property",sheet:"rect { --corner: 4px !important; }",inline:"--corner: 8px; rx: var(--corner); ry: var(--corner)",want:rounded4},
		{name:"inline important beats stylesheet important custom property",sheet:"rect { --corner: 4px !important; }",inline:"--corner: 8px !important; rx: var(--corner); ry: var(--corner)",want:rounded8},
		{name:"inline important beats layered important custom property",sheet:"@layer base { rect { --corner: 4px !important; } }",inline:"--corner: 8px !important; rx: var(--corner); ry: var(--corner)",want:rounded8},
		{name:"normal inline custom property beats normal stylesheet",sheet:"rect { --corner: 4px; }",inline:"--corner: 8px; rx: var(--corner); ry: var(--corner)",want:rounded8},
		{name:"later same-priority important declaration wins",sheet:"rect { --corner: 4px !important; --corner: 6px !important; }",inline:"rx: var(--corner); ry: var(--corner)",want:rounded6},
		{name:"important custom property in higher-priority layer wins",sheet:"@layer base, theme; @layer base { rect { --corner: 8px !important; } } @layer theme { rect { --corner: 4px !important; } }",inline:"rx: var(--corner); ry: var(--corner)",want:rounded8},
		{name:"invalid winning custom property does not expose lower declaration",sheet:"rect { --corner: 4px; --corner: var(--missing) !important; }",inline:"rx: var(--corner, 8px); ry: var(--corner, 8px)",want:rounded8},
		{name:"custom property names remain case-sensitive",parent:"--Corner: 4px",sheet:"rect { --corner: 8px; }",inline:"rx: var(--Corner); ry: var(--Corner)",want:rounded4},
		{name:"child invalid initial does not inherit parent value",parent:"--corner: 4px",inline:"--corner: initial; rx: var(--corner, 8px); ry: var(--corner, 8px)",want:rounded8},
	}
	t.Run("invalid winner resolves consumer fallback directly", func(t *testing.T) {
		n := &svgNode{attrs: map[string]string{"style": "--corner: 4px; --corner: var(--missing) !important"}}
		got, err := resolveCSSVariables(n, "var(--corner, 8px)")
		if err != nil { t.Fatalf("resolve invalid winning custom property: %v", err) }
		if got != "8px" { t.Fatalf("resolved=%q want 8px", got) }
	})
	for _,tc:=range cases { t.Run(tc.name,func(t *testing.T){assertSame(t, tc.name,render(t,tc.parent,tc.sheet,tc.inline),tc.want)}) }
}


// L1868: inherited custom properties retain the computed-value context of
// their defining ancestor; descendants and siblings cannot rebind var() names.
func TestCSSCustomPropertyInheritanceComputedContext(t *testing.T) {
	render:=func(parentStyle,childStyle,sheet string) image.Image {
		t.Helper()
		src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="32">
			<style>`+sheet+`</style>
			<g class="parent" style="`+parentStyle+`">
				<rect x="2" y="4" width="16" height="24" rx="2" ry="2" style="`+childStyle+`" fill="red"/>
				<rect x="22" y="4" width="16" height="24" rx="2" ry="2" style="`+childStyle+`" fill="red"/>
			</g>
		</svg>`)
		img,err:=Render(src,Options{Width:40,Height:32})
		if err!=nil { t.Fatalf("Render(parent=%q child=%q sheet=%q): %v",parentStyle,childStyle,sheet,err) }
		return img
	}
	assertSame:=func(name string,got,want image.Image){
		t.Helper()
		for y:=0;y<32;y++ { for x:=0;x<40;x++ {
			gr,gg,gb,ga:=got.At(x,y).RGBA()
			wr,wg,wb,wa:=want.At(x,y).RGBA()
			if gr!=wr || gg!=wg || gb!=wb || ga!=wa { t.Fatalf("%s differs at (%d,%d)",name,x,y) }
		} }
	}
	blue4:=render("--radius: 4px; --computed: var(--radius)","rx: var(--computed); ry: var(--computed)","")
	blue8:=render("--radius: 8px; --computed: var(--radius)","rx: var(--computed); ry: var(--computed)","")
	cases:=[]struct{name,parent,child,sheet string; want image.Image}{
		{name:"ancestor stylesheet selector supplies inherited property",sheet:".parent { --radius: 4px; }",child:"rx: var(--radius); ry: var(--radius)",want:blue4},
		{name:"child override cannot rebind inherited computed value",parent:"--radius: 4px; --computed: var(--radius)",child:"--radius: 8px; rx: var(--computed); ry: var(--computed)",want:blue4},
		{name:"sibling references share ancestor computed value",parent:"--radius: 4px; --computed: var(--radius)",child:"--radius: 8px; rx: var(--computed); ry: var(--computed)",want:blue4},
		{name:"parent invalid computed value is not rescued by child dependency",parent:"--computed: var(--missing)",child:"--missing: 8px; rx: var(--computed, 4px); ry: var(--computed, 4px)",want:blue4},
		{name:"explicit child inherit keeps ancestor definition context",parent:"--radius: 4px; --computed: var(--radius)",child:"--radius: 8px; --computed: inherit; rx: var(--computed); ry: var(--computed)",want:blue4},
		{name:"unset on child inherits nearest ancestor value",parent:"--radius: 4px",child:"--radius: unset; rx: var(--radius); ry: var(--radius)",want:blue4},
		{name:"local child declaration uses child dependency context",parent:"--radius: 4px",child:"--radius: var(--local); --local: 8px; rx: var(--radius); ry: var(--radius)",want:blue8},
	}
	for _,tc:=range cases { t.Run(tc.name,func(t *testing.T){assertSame(tc.name,render(tc.parent,tc.child,tc.sheet),tc.want)}) }
}


// L1869: custom properties inherited from a <use> host are visible in the
// referenced element's instance tree, and per-instance values stay isolated.
func TestCSSCustomPropertiesInUseShadowTree(t *testing.T) {
	render := func(source string) image.Image {
		t.Helper()
		img, err := Render([]byte(source), Options{Width: 64, Height: 32})
		if err != nil {
			t.Fatalf("Render(): %v", err)
		}
		return img
	}
	assertSame := func(name string, got, want image.Image) {
		t.Helper()
		for y := 0; y < 32; y++ {
			for x := 0; x < 64; x++ {
				gr, gg, gb, ga := got.At(x, y).RGBA()
				wr, wg, wb, wa := want.At(x, y).RGBA()
				if gr != wr || gg != wg || gb != wb || ga != wa {
					t.Fatalf("%s differs at (%d,%d): got %#v want %#v", name, x, y,
						got.At(x, y), want.At(x, y))
				}
			}
		}
	}

	const usePrefix = `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="32">
		<defs><rect id="rounded" width="24" height="24"
			style="rx:var(--corner); ry:var(--corner)" fill="red"/></defs>`
	const directPrefix = `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="32">`
	t.Run("use host custom property reaches referenced geometry", func(t *testing.T) {
		got := render(usePrefix + `
			<use href="#rounded" x="4" y="4" style="--corner:8px"/>
		</svg>`)
		want := render(directPrefix + `
			<rect x="4" y="4" width="24" height="24"
				style="--corner:8px; rx:var(--corner); ry:var(--corner)" fill="red"/>
		</svg>`)
		assertSame("use host inherited custom property", got, want)
	})

	t.Run("sibling use instances keep custom properties isolated", func(t *testing.T) {
		got := render(usePrefix + `
			<use href="#rounded" x="4" y="4" style="--corner:4px"/>
			<use href="#rounded" x="36" y="4" style="--corner:10px"/>
		</svg>`)
		want := render(directPrefix + `
			<rect x="4" y="4" width="24" height="24"
				style="--corner:4px; rx:var(--corner); ry:var(--corner)" fill="red"/>
			<rect x="36" y="4" width="24" height="24"
				style="--corner:10px; rx:var(--corner); ry:var(--corner)" fill="red"/>
		</svg>`)
		assertSame("isolated use instance custom properties", got, want)
	})
}


// L1870: inherited custom properties on an ancestor of <use> participate in
// the referenced instance's computed style.
func TestCSSCustomPropertiesInheritedByUseHost(t *testing.T) {
	render := func(source string) image.Image {
		t.Helper()
		img, err := Render([]byte(source), Options{Width: 40, Height: 32})
		if err != nil {
			t.Fatalf("Render(): %v", err)
		}
		return img
	}
	got := render(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="32">
		<defs><rect id="rounded" width="24" height="24"
			style="rx:var(--corner); ry:var(--corner)" fill="red"/></defs>
		<g style="--corner:8px"><use href="#rounded" x="4" y="4"/></g>
	</svg>`)
	want := render(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="32">
		<rect x="4" y="4" width="24" height="24"
			style="--corner:8px; rx:var(--corner); ry:var(--corner)" fill="red"/>
	</svg>`)
	for y := 0; y < 32; y++ {
		for x := 0; x < 40; x++ {
			gr, gg, gb, ga := got.At(x, y).RGBA()
			wr, wg, wb, wa := want.At(x, y).RGBA()
			if gr != wr || gg != wg || gb != wb || ga != wa {
				t.Fatalf("ancestor-inherited use custom property differs at (%d,%d): got %#v want %#v",
					x, y, got.At(x, y), want.At(x, y))
			}
		}
	}
}


// L1871: nested <use> instances inherit outer custom properties while an
// inner <use> may override them without changing its outer sibling instance.
func TestCSSCustomPropertiesAcrossNestedUseInstances(t *testing.T) {
	render := func(source string) image.Image {
		t.Helper()
		img, err := Render([]byte(source), Options{Width: 64, Height: 32})
		if err != nil {
			t.Fatalf("Render(): %v", err)
		}
		return img
	}
	assertSame := func(name string, got, want image.Image) {
		t.Helper()
		for y := 0; y < 32; y++ {
			for x := 0; x < 64; x++ {
				gr, gg, gb, ga := got.At(x, y).RGBA()
				wr, wg, wb, wa := want.At(x, y).RGBA()
				if gr != wr || gg != wg || gb != wb || ga != wa {
					t.Fatalf("%s differs at (%d,%d): got %#v want %#v", name, x, y,
						got.At(x, y), want.At(x, y))
				}
			}
		}
	}
	const defs = `<defs>
		<rect id="rounded" width="20" height="20"
			style="rx:var(--corner); ry:var(--corner)" fill="red"/>
		<g id="nested"><use href="#rounded"/></g>
	</defs>`
	t.Run("outer use property reaches nested use", func(t *testing.T) {
		got := render(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="32">` + defs + `
			<use href="#nested" x="4" y="4" style="--corner:8px"/>
		</svg>`)
		want := render(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="32">
			<rect x="4" y="4" width="20" height="20"
				style="--corner:8px; rx:var(--corner); ry:var(--corner)" fill="red"/>
		</svg>`)
		assertSame("outer custom property through nested use", got, want)
	})
	t.Run("inner use override is local to nested instance", func(t *testing.T) {
		// The nested target's inner <use> is intentionally overridden through
		// a second, independent definition so the two instance scopes differ.
		got := render(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="32">
			<defs>
				<rect id="rounded" width="20" height="20" style="rx:var(--corner); ry:var(--corner)" fill="red"/>
				<g id="outer"><use href="#rounded"/></g>
				<g id="innerOverride"><use href="#rounded" style="--corner:4px"/></g>
			</defs>
			<use href="#outer" x="4" y="4" style="--corner:8px"/>
			<use href="#innerOverride" x="36" y="4" style="--corner:8px"/>
		</svg>`)
		want := render(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="32">
			<rect x="4" y="4" width="20" height="20" style="--corner:8px; rx:var(--corner); ry:var(--corner)" fill="red"/>
			<rect x="36" y="4" width="20" height="20" style="--corner:4px; rx:var(--corner); ry:var(--corner)" fill="red"/>
		</svg>`)
		assertSame("nested use override isolation", got, want)
	})
}


// L1872: a recursive <use> reference terminates at the active instance
// boundary while preserving paint from non-recursive siblings.
func TestRecursiveUseReferenceTerminatesAndKeepsSiblingPaint(t *testing.T) {
	render := func(source string) image.Image {
		t.Helper()
		img, err := Render([]byte(source), Options{Width: 48, Height: 32})
		if err != nil {
			t.Fatalf("Render(): %v", err)
		}
		return img
	}
	got := render(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32">
		<defs>
			<g id="recursive">
				<rect x="2" y="3" width="18" height="18" fill="red"/>
				<use href="#recursive" x="4" y="4"/>
				<circle cx="34" cy="12" r="8" fill="blue"/>
			</g>
		</defs>
		<use href="#recursive"/>
	</svg>`)
	want := render(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32">
		<rect x="2" y="3" width="18" height="18" fill="red"/>
		<circle cx="34" cy="12" r="8" fill="blue"/>
	</svg>`)
	for y := 0; y < 32; y++ {
		for x := 0; x < 48; x++ {
			gr, gg, gb, ga := got.At(x, y).RGBA()
			wr, wg, wb, wa := want.At(x, y).RGBA()
			if gr != wr || gg != wg || gb != wb || ga != wa {
				t.Fatalf("recursive use termination differs at (%d,%d): got %#v want %#v",
					x, y, got.At(x, y), want.At(x, y))
			}
		}
	}
}


// L1873: mutual references between two reusable groups terminate at the
// active reference boundary without suppressing paint from either group.
func TestMutuallyRecursiveUseReferencesPreserveBothGroups(t *testing.T) {
	render := func(source string) image.Image {
		t.Helper()
		img, err := Render([]byte(source), Options{Width: 56, Height: 32})
		if err != nil {
			t.Fatalf("Render(): %v", err)
		}
		return img
	}
	got := render(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="32">
		<defs>
			<g id="group-a">
				<rect x="2" y="4" width="16" height="16" fill="red"/>
				<use href="#group-b" x="20"/>
			</g>
			<g id="group-b">
				<circle cx="8" cy="12" r="7" fill="blue"/>
				<use href="#group-a" x="20"/>
			</g>
		</defs>
		<use href="#group-a"/>
	</svg>`)
	want := render(`<svg xmlns="http://www.w3.org/2000/svg" width="56" height="32">
		<rect x="2" y="4" width="16" height="16" fill="red"/>
		<circle cx="28" cy="12" r="7" fill="blue"/>
	</svg>`)
	for y := 0; y < 32; y++ {
		for x := 0; x < 56; x++ {
			gr, gg, gb, ga := got.At(x, y).RGBA()
			wr, wg, wb, wa := want.At(x, y).RGBA()
			if gr != wr || gg != wg || gb != wb || ga != wa {
				t.Fatalf("mutually recursive use differs at (%d,%d): got %#v want %#v",
					x, y, got.At(x, y), want.At(x, y))
			}
		}
	}
}


// L1874: long acyclic <use> chains are accepted through the configured
// reference limit and rejected deterministically when they exceed it.
func TestUseReferenceDepthLimitForAcyclicChains(t *testing.T) {
	build := func(groupCount int) []byte {
		t.Helper()
		var source strings.Builder
		source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16"><defs>`)
		for i := 0; i < groupCount; i++ {
			fmt.Fprintf(&source, `<g id="g%d">`, i)
			if i+1 < groupCount {
				fmt.Fprintf(&source, `<use href="#g%d"/>`, i+1)
			} else {
				source.WriteString(`<rect width="16" height="16" fill="red"/>`)
			}
			source.WriteString(`</g>`)
		}
		source.WriteString(`</defs><use href="#g0"/></svg>`)
		return []byte(source.String())
	}

	// The outermost <use> plus 255 nested references yields 256 active
	// reference scopes, which is the documented maximum.
	if _, err := Render(build(maxSVGReferenceDepth), Options{Width: 16, Height: 16}); err != nil {
		t.Fatalf("chain at maxSVGReferenceDepth=%d should render: %v", maxSVGReferenceDepth, err)
	}

	// One additional reference must fail with the stable complexity sentinel.
	if _, err := Render(build(maxSVGReferenceDepth+1), Options{Width: 16, Height: 16}); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("chain beyond maxSVGReferenceDepth=%d: got %v, want ErrDocumentTooComplex", maxSVGReferenceDepth, err)
	}
}


// L1875: separate instances of one acyclic reference chain must release
// their active-reference scopes and paint independently at each placement.
func TestSiblingUseInstancesReuseAcyclicReferenceChain(t *testing.T) {
	render := func(source string) image.Image {
		t.Helper()
		img, err := Render([]byte(source), Options{Width: 48, Height: 20})
		if err != nil {
			t.Fatalf("Render(): %v", err)
		}
		return img
	}
	got := render(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="48" height="20">
		<defs>
			<g id="chain-a"><use href="#chain-b"/></g>
			<g id="chain-b"><rect x="1" y="2" width="12" height="14" fill="red"/></g>
		</defs>
		<use href="#chain-a" x="2"/>
		<use xlink:href="#chain-a" x="28"/>
	</svg>`)
	want := render(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="20">
		<rect x="3" y="2" width="12" height="14" fill="red"/>
		<rect x="29" y="2" width="12" height="14" fill="red"/>
	</svg>`)
	for y := 0; y < 20; y++ {
		for x := 0; x < 48; x++ {
			gr, gg, gb, ga := got.At(x, y).RGBA()
			wr, wg, wb, wa := want.At(x, y).RGBA()
			if gr != wr || gg != wg || gb != wb || ga != wa {
				t.Fatalf("sibling use instance differs at (%d,%d): got %#v want %#v",
					x, y, got.At(x, y), want.At(x, y))
			}
		}
	}
}


// L1876: unresolved references inside a reusable subtree are ignored without
// poisoning later paint or subsequent sibling instances of that subtree.
func TestUnresolvedUseReferenceDoesNotAffectFollowingInstances(t *testing.T) {
	render := func(source string) image.Image {
		t.Helper()
		img, err := Render([]byte(source), Options{Width: 48, Height: 20})
		if err != nil {
			t.Fatalf("Render(): %v", err)
		}
		return img
	}
	got := render(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="20">
		<defs>
			<g id="reusable">
				<use href="#missing-target"/>
				<rect x="1" y="2" width="12" height="14" fill="red"/>
			</g>
		</defs>
		<use href="#reusable" x="2"/>
		<use href="#reusable" x="28"/>
	</svg>`)
	want := render(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="20">
		<rect x="3" y="2" width="12" height="14" fill="red"/>
		<rect x="29" y="2" width="12" height="14" fill="red"/>
	</svg>`)
	for y := 0; y < 20; y++ {
		for x := 0; x < 48; x++ {
			gr, gg, gb, ga := got.At(x, y).RGBA()
			wr, wg, wb, wa := want.At(x, y).RGBA()
			if gr != wr || gg != wg || gb != wb || ga != wa {
				t.Fatalf("unresolved use affected later paint at (%d,%d): got %#v want %#v",
					x, y, got.At(x, y), want.At(x, y))
			}
		}
	}
}


func TestSVG11ConditionalProcessingSwitchUsesFirstEligibleChild(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><switch>
		<rect width="10" height="10" systemLanguage="fr" fill="red"/>
		<rect width="10" height="10" systemLanguage="en-US" fill="blue"/>
		<rect width="10" height="10" fill="green"/>
	</switch></svg>`)
	opts := Options{Width: 20, Height: 20, Languages: []string{"en"}}
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(10, 10)
	if got.B != 255 || got.R != 0 || got.G != 0 || got.A != 255 {
		t.Fatalf("switch should render first language-matching child (blue), got %#v", got)
	}
}

func TestSVG11ConditionalProcessingSwitchSkipsUnsupportedRequirements(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><switch>
		<rect width="10" height="10" requiredFeatures="http://www.w3.org/TR/SVG11/feature#Shape" fill="red"/>
		<rect width="10" height="10" requiredExtensions="https://example.invalid/extension/1.0" fill="blue"/>
		<rect width="10" height="10" requiredFeatures="" fill="yellow"/>
		<rect width="10" height="10" requiredExtensions="" fill="purple"/>
		<rect width="10" height="10" fill="green"/>
	</switch></svg>`)
	img, err := Render(src, Options{Width: 20, Height: 20})
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(10, 10)
	if got.R != 255 || got.G != 0 || got.B != 0 || got.A != 255 {
		t.Fatalf("switch should select the first child whose implemented Shape feature is supported, got %#v", got)
	}
}

func TestSVG11ConditionalProcessingRecognizesImplementedShapeFeature(t *testing.T) {
	const feature = "http://www.w3.org/TR/SVG11/feature#Shape"
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 70 10">
		<rect x="0" y="1" width="8" height="8" requiredFeatures="`+feature+`" fill="red"/>
		<circle cx="15" cy="5" r="4" requiredFeatures="`+feature+`" fill="red"/>
		<ellipse cx="25" cy="5" rx="4" ry="4" requiredFeatures="`+feature+`" fill="red"/>
		<line x1="31" y1="5" x2="39" y2="5" requiredFeatures="`+feature+`" stroke="red" stroke-width="2"/>
		<polyline points="41,5 49,5" requiredFeatures="`+feature+`" fill="none" stroke="red" stroke-width="2"/>
		<polygon points="51,9 55,1 59,9" requiredFeatures="`+feature+`" fill="red"/>
		<path d="M61 1 H69 V9 H61 Z" requiredFeatures="`+feature+`" fill="red"/>
	</svg>`)
	img, err := Render(src, Options{Width: 70, Height: 10})
	if err != nil { t.Fatal(err) }
	for _, point := range []image.Point{{4, 5}, {15, 5}, {25, 5}, {35, 5}, {45, 4}, {55, 5}, {65, 5}} {
		if got := img.RGBAAt(point.X, point.Y); got.A == 0 || got.R == 0 {
			t.Errorf("implemented Shape feature should render at %v, got %#v", point, got)
		}
	}
}

func TestSVG11RequiredFeaturesUsesWhitespaceSeparatedAllOfSemantics(t *testing.T) {
	shape := "http://www.w3.org/TR/SVG11/feature#Shape"
	unsupported := "urn:renderer:unsupported"
	cases := []struct { name string; value string; want bool }{
		{name: "single supported feature", value: shape, want: true},
		{name: "repeated supported feature", value: shape + " " + shape, want: true},
		{name: "tab separated supported features", value: shape + "\t" + shape, want: true},
		{name: "leading and trailing SVG whitespace", value: " \t" + shape + "\r\n ", want: true},
		{name: "unsupported feature after supported feature", value: shape + " " + unsupported, want: false},
		{name: "unsupported feature before supported feature", value: unsupported + " " + shape, want: false},
		{name: "comma is not a feature separator", value: shape + "," + unsupported, want: false},
		{name: "case sensitive feature URI", value: "http://www.w3.org/TR/SVG11/feature#shape", want: false},
		{name: "empty list", value: "", want: false},
		{name: "whitespace only list", value: " \t\r\n ", want: false},
		{name: "form feed is not list-of-strings whitespace", value: shape + "\f" + shape, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := requiredFeaturesSupported(tc.value, supportedSVG11FeatureStrings); got != tc.want {
				t.Fatalf("requiredFeaturesSupported(%q) = %t, want %t", tc.value, got, tc.want)
			}
		})
	}
}

func TestSVG11RequiredExtensionsUsesXMLWhitespaceSeparators(t *testing.T) {
	supported := map[string]struct{}{"urn:extension:one": {}}
	if !requiredExtensionsSupported("urn:extension:one", supported) {
		t.Fatal("single supported extension should match")
	}
	if requiredExtensionsSupported("urn:extension:one\furn:extension:one", supported) {
		t.Fatal("form feed must not split an SVG list-of-strings value")
	}
}


func TestSVG11ConditionalProcessingHonorsLanguageOnIndividualElement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">
		<a systemLanguage="en-US"><rect width="5" height="10" fill="red"/></a>
		<a systemLanguage="fr"><rect x="5" width="5" height="10" fill="blue"/></a>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 20, Languages: []string{"en"}})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(5, 10); got.R != 255 || got.A != 255 {
		t.Fatalf("matching a element should render, got %#v", got)
	}
	if got := img.RGBAAt(15, 10); got.A != 0 {
		t.Fatalf("non-matching a element should be skipped, got %#v", got)
	}
}

func TestSVG11ConditionalProcessingOutsideSwitchGatesElementRendering(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">
		<rect width="10" height="10" requiredFeatures="urn:renderer:unsupported" fill="red"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 20})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(10, 10); got.A != 0 {
		t.Fatalf("unsupported requiredFeatures outside switch must suppress the element, got %#v", got)
	}
}

func TestSVG11SystemLanguageUsesHyphenDelimitedPrefixOnly(t *testing.T) {
	if !systemLanguageMatches("en-US, fr", []string{"en"}) {
		t.Fatal("preferred language should match a hyphen-delimited prefix")
	}
	if systemLanguageMatches("en", []string{"en-US"}) {
		t.Fatal("a longer preferred language must not match a shorter systemLanguage tag")
	}
	if systemLanguageMatches("english", []string{"en"}) {
		t.Fatal("language matching must not use an arbitrary string prefix")
	}
	if systemLanguageMatches("en-US", nil) {
		t.Fatal("no configured language preferences must not match a language-gated element")
	}
}


func TestSVG11ConditionalProcessingDoesNotBlockUseReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">
		<defs><a id="localized" systemLanguage="fr"><rect width="5" height="10" fill="red"/></a></defs>
		<use href="#localized"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 20, Languages: []string{"en"}})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(5, 10); got.R != 255 || got.A != 255 {
		t.Fatalf("a directly gated element must remain available through use, got %#v", got)
	}
}

func TestSVG11ConditionalProcessingStillAppliesInsideUseShadowTree(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">
		<defs><g id="container">
			<a systemLanguage="fr"><rect width="10" height="10" fill="blue"/></a>
		</g></defs>
		<use href="#container"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 20, Languages: []string{"en"}})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(10, 10); got.A != 0 {
		t.Fatalf("descendant's own failed conditional test must still suppress it, got %#v", got)
	}
}


func TestSVG11SwitchEligibilityIgnoresDisplayAndVisibility(t *testing.T) {
	for _, tc := range []struct {
		name, presentation string
	}{
		{name: "display-none", presentation: "display=\"none\""},
		{name: "visibility-hidden", presentation: "visibility=\"hidden\""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><switch>
				<rect width="10" height="10" systemLanguage="en" `+tc.presentation+` fill="red"/>
				<rect width="10" height="10" fill="blue"/>
			</switch></svg>`)
			img, err := Render(src, Options{Width: 20, Height: 20, Languages: []string{"en"}})
			if err != nil { t.Fatal(err) }
			if got := img.RGBAAt(10, 10); got.A != 0 {
				t.Fatalf("switch must select first conditionally eligible child before display/visibility rendering, got %#v", got)
			}
		})
	}
}

// L2224: CSS :lang() inherits the nearest explicit XML language declaration,
// matches case-insensitive subtag prefixes, and treats an empty declaration
// as an explicit reset rather than falling back to an ancestor.
func TestCSSLanguagePseudoClassInheritanceAndSubtagBoundaries(t *testing.T) {
	const xmlLang = "{http://www.w3.org/XML/1998/namespace}lang"
	root := &svgNode{attrs: map[string]string{xmlLang: "EN-us"}}
	inherited := &svgNode{parent: root, attrs: map[string]string{}}
	overridden := &svgNode{parent: root, attrs: map[string]string{xmlLang: "fr-CA"}}
	reset := &svgNode{parent: root, attrs: map[string]string{xmlLang: ""}}
	unqualified := &svgNode{attrs: map[string]string{"lang": "de-DE"}}

	tests := []struct {
		name     string
		node     *svgNode
		argument string
		want     bool
	}{
		{name: "ancestor language exact", node: inherited, argument: "en-US", want: true},
		{name: "ancestor language prefix", node: inherited, argument: "en", want: true},
		{name: "explicit wildcard prefix", node: inherited, argument: "EN-*", want: true},
		{name: "case insensitive quoted argument", node: inherited, argument: "\"En-uS\"", want: true},
		{name: "subtag boundary rejects longer token", node: inherited, argument: "eng", want: false},
		{name: "subtag boundary rejects different region", node: inherited, argument: "en-GB", want: false},
		{name: "nearest declaration overrides ancestor", node: overridden, argument: "fr", want: true},
		{name: "ancestor does not leak through override", node: overridden, argument: "en", want: false},
		{name: "empty declaration resets inheritance", node: reset, argument: "en", want: false},
		{name: "wildcard matches known language", node: inherited, argument: "*", want: true},
		{name: "comma list matches any range", node: overridden, argument: "de, fr", want: true},
		{name: "unqualified language fallback", node: unqualified, argument: "de", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cssLanguageMatches(tt.node, tt.argument); got != tt.want {
				t.Fatalf("cssLanguageMatches(%q) = %v, want %v", tt.argument, got, tt.want)
			}
		})
	}
}

// L2225: verify CSS :lang() through the complete XML -> stylesheet -> selector ->
// public Render path, including inherited language, a nearer override, and
// an empty xml:lang reset that prevents ancestor matching.
func TestSVGRenderCSSLanguagePseudoClassInheritance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xml="http://www.w3.org/XML/1998/namespace" width="30" height="10" xml:lang="fr-CA">
		<style>
			rect:lang(fr) { fill: red; }
			rect:lang(en) { fill: blue; }
		</style>
		<rect x="0" y="0" width="10" height="10" fill="lime"/>
		<rect x="10" y="0" width="10" height="10" fill="lime" xml:lang="en-US"/>
		<rect x="20" y="0" width="10" height="10" fill="lime" xml:lang=""/>
	</svg>`)
	img, err := Render(src, Options{Width: 30, Height: 10})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for _, tc := range []struct {
		name string
		x int
		want color.RGBA
	}{
		{name: "inherited French language", x: 5, want: color.RGBA{R: 255, A: 255}},
		{name: "nearest English override", x: 15, want: color.RGBA{B: 255, A: 255}},
		{name: "empty language resets ancestor", x: 25, want: color.RGBA{G: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := color.RGBAModel.Convert(img.At(tc.x, 5)).(color.RGBA); got != tc.want {
				t.Fatalf("pixel (%d,5) = %#v, want %#v", tc.x, got, tc.want)
			}
		})
	}
}


// TestRenderCompressedSVGStreams covers both compressed SVG stream formats
// required by the SVG static viewer profile. The expanded document is still
// subject to the same input-byte limit as an ordinary SVG document.
func TestRenderCompressedSVGStreams(t *testing.T) {
	compressors := []struct {
		name string
		write func(*bytes.Buffer, []byte) error
	}{
		{name: "gzip", write: func(dst *bytes.Buffer, src []byte) error {
				w := gzip.NewWriter(dst)
				if _, err := w.Write(src); err != nil { _ = w.Close(); return err }
				return w.Close()
			}},
			{name: "zlib-deflate", write: func(dst *bytes.Buffer, src []byte) error {
				w := zlib.NewWriter(dst)
				if _, err := w.Write(src); err != nil { _ = w.Close(); return err }
				return w.Close()
			}},
	}
	for _, compressor := range compressors {
		t.Run(compressor.name, func(t *testing.T) {
			plain := []byte(testSVG)
			var encoded bytes.Buffer
			if err := compressor.write(&encoded, plain); err != nil { t.Fatal(err) }
			opts := DefaultOptions()
			opts.Width, opts.Height = 20, 10

			decoded, err := decodeSVGInput(encoded.Bytes(), opts.MaxInputBytes)
			if err != nil { t.Fatalf("decodeSVGInput(%s): %v", compressor.name, err) }
			if !bytes.Equal(decoded, plain) {
				t.Fatalf("decodeSVGInput(%s) changed SVG payload: got %d bytes, want %d", compressor.name, len(decoded), len(plain))
			}

			plainImage, err := Render(plain, opts)
			if err != nil { t.Fatalf("Render(plain SVG): %v", err) }
			img, err := Render(encoded.Bytes(), opts)
			if err != nil { t.Fatalf("Render(compressed SVG): %v", err) }
			if !reflect.DeepEqual(img.Pix, plainImage.Pix) {
				t.Fatalf("Render(%s SVG) differs from rendering its decoded payload", compressor.name)
			}
			if got := color.RGBAModel.Convert(img.At(5, 5)).(color.RGBA); got != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("compressed SVG pixel = %#v, want opaque red", got)
			}
			readerImage, err := RenderReader(bytes.NewReader(encoded.Bytes()), opts)
			if err != nil { t.Fatalf("RenderReader(compressed SVG): %v", err) }
			if !reflect.DeepEqual(img.Pix, readerImage.Pix) { t.Fatal("Render and RenderReader differ for compressed SVG") }
		})
	}
}

func TestRenderCompressedSVGEnforcesExpandedInputLimit(t *testing.T) {
	plain := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"1\" height=\"1\"><!--" +
		strings.Repeat("expanded-data-", 2048) + "--></svg>")
	var encoded bytes.Buffer
	writer := gzip.NewWriter(&encoded)
	if _, err := writer.Write(plain); err != nil { t.Fatal(err) }
	if err := writer.Close(); err != nil { t.Fatal(err) }
	if int64(encoded.Len()) >= 1024 { t.Fatalf("fixture did not compress below limit: %d bytes", encoded.Len()) }
	opts := DefaultOptions()
	opts.MaxInputBytes = 1024
	if _, err := Render(encoded.Bytes(), opts); !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("Render() error = %v, want ErrInputTooLarge", err)
	}
	if _, err := RenderReader(bytes.NewReader(encoded.Bytes()), opts); !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("RenderReader() error = %v, want ErrInputTooLarge", err)
	}
}

func TestRenderRejectsTruncatedCompressedSVG(t *testing.T) {
	for _, tc := range []struct { name string; data []byte }{
		{name: "gzip", data: []byte{0x1f, 0x8b, 0x08, 0x00}},
		{name: "zlib-deflate", data: []byte{0x78, 0x9c, 0x00}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Render(tc.data, DefaultOptions()); err == nil {
				t.Fatal("Render() accepted a truncated compressed stream")
			}
		})
	}
}


// SVG 2 Geometry Properties: ellipse rx/ry auto values and negative-value
// fallback resolve through the opposite radius. Keep these raster-equivalence
// cases beside the existing basic-shape geometry matrix.
func TestSVGEllipseAutoAndNegativeRadiiMatchResolvedGeometry(t *testing.T) {
	render := func(elem string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24">` + elem + `</svg>`)
		img, err := Render(src, Options{Width: 24, Height: 24, SVGVersion: SVGVersion2})
		if err != nil {
			t.Fatalf("Render(%s): %v", elem, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	reference := render(`<ellipse cx="12" cy="12" rx="6" ry="6" fill="red"/>`)
	for _, tc := range []struct {
		name string
		elem string
	}{
		{name: "auto ry copies rx", elem: `<ellipse cx="12" cy="12" rx="6" ry="auto" fill="red"/>`},
		{name: "auto rx copies ry", elem: `<ellipse cx="12" cy="12" rx="auto" ry="6" fill="red"/>`},
		{name: "negative ry computes to auto", elem: `<ellipse cx="12" cy="12" rx="6" ry="-6" fill="red"/>`},
		{name: "negative rx computes to auto", elem: `<ellipse cx="12" cy="12" rx="-6" ry="6" fill="red"/>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := render(tc.elem); !bytes.Equal(got, reference) {
				t.Fatalf("%s raster differs from the equivalent 6-by-6 ellipse", tc.name)
			}
		})
	}

	for _, tc := range []struct {
		name string
		elem string
	}{
		{name: "both auto", elem: `<ellipse cx="12" cy="12" rx="auto" ry="auto" fill="red"/>`},
		{name: "both negative", elem: `<ellipse cx="12" cy="12" rx="-6" ry="-6" fill="red"/>`},
		{name: "both omitted", elem: `<ellipse cx="12" cy="12" fill="red"/>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.elem)
			for i := 3; i < len(got); i += 4 {
				if got[i] != 0 {
					t.Fatalf("%s painted alpha at pixel index %d: %d; want no rendered geometry", tc.name, i/4, got[i])
				}
			}
		})
	}
}


// SVG 1.1 does not recognize "auto" as an rx/ry presentation-attribute
// length and does not define rx/ry as CSS geometry properties.
func TestSVG11EllipseDoesNotApplySVG2AutoRadiusSemantics(t *testing.T) {
	for _, tc := range []struct { name, radii string }{
		{name: "auto rx is invalid", radii: `rx="auto" ry="6"`},
		{name: "missing rx stays zero", radii: `ry="6"`},
		{name: "missing ry stays zero", radii: `rx="6"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24"><ellipse cx="12" cy="12" ` + tc.radii + ` fill="red"/></svg>`)
			img, err := Render(src, Options{Width: 24, Height: 24, SVGVersion: SVGVersion11})
			if err != nil { t.Fatalf("Render(SVG 1.1 ellipse): %v", err) }
			for i := 3; i < len(img.Pix); i += 4 {
				if img.Pix[i] != 0 {
					t.Fatalf("SVG 1.1 ellipse %s painted pixel %d; want no geometry", tc.name, i/4)
				}
			}
		})
	}
}


// SVG 1.1 keeps geometry in XML attributes; CSS geometry properties are an
// SVG 2 feature. The XML presentation attributes (including rect/ellipse
// rx/ry) must remain available in SVG 1.1 even when CSS declarations exist.
func TestSVG11GeometryAttributesDoNotUseSVG2CSSGeometryProperties(t *testing.T) {
	for _, tc := range []struct {
		name string
		node *svgNode
		key string
	}{
		{name: "circle cx", node: &svgNode{name: "circle", namespaceURI: svgNamespaceURI, svgVersion: SVGVersion11}, key: "cx"},
		{name: "circle cy", node: &svgNode{name: "circle", namespaceURI: svgNamespaceURI, svgVersion: SVGVersion11}, key: "cy"},
		{name: "circle r", node: &svgNode{name: "circle", namespaceURI: svgNamespaceURI, svgVersion: SVGVersion11}, key: "r"},
		{name: "ellipse rx", node: &svgNode{name: "ellipse", namespaceURI: svgNamespaceURI, svgVersion: SVGVersion11}, key: "rx"},
		{name: "ellipse ry", node: &svgNode{name: "ellipse", namespaceURI: svgNamespaceURI, svgVersion: SVGVersion11}, key: "ry"},
		{name: "rect rx", node: &svgNode{name: "rect", namespaceURI: svgNamespaceURI, svgVersion: SVGVersion11}, key: "rx"},
		{name: "rect ry", node: &svgNode{name: "rect", namespaceURI: svgNamespaceURI, svgVersion: SVGVersion11}, key: "ry"},
		{name: "rect x", node: &svgNode{name: "rect", namespaceURI: svgNamespaceURI, svgVersion: SVGVersion11}, key: "x"},
		{name: "rect width", node: &svgNode{name: "rect", namespaceURI: svgNamespaceURI, svgVersion: SVGVersion11}, key: "width"},
		{name: "line x1", node: &svgNode{name: "line", namespaceURI: svgNamespaceURI, svgVersion: SVGVersion11}, key: "x1"},
		{name: "line y1", node: &svgNode{name: "line", namespaceURI: svgNamespaceURI, svgVersion: SVGVersion11}, key: "y1"},
		{name: "line x2", node: &svgNode{name: "line", namespaceURI: svgNamespaceURI, svgVersion: SVGVersion11}, key: "x2"},
		{name: "line y2", node: &svgNode{name: "line", namespaceURI: svgNamespaceURI, svgVersion: SVGVersion11}, key: "y2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if svgGeometryCSSPropertyApplies(tc.node, tc.key) {
				t.Fatalf("SVG 1.1 %s unexpectedly accepts CSS geometry property", tc.name)
			}
			if !svgGeometryPresentationAttributeApplies(tc.node, tc.key) {
				t.Fatalf("SVG 1.1 %s XML attribute is not recognized", tc.name)
			}
		})
	}

	assertSame := func(name string, got, want image.Image) {
		t.Helper()
		b := got.Bounds()
		if b != want.Bounds() { t.Fatalf("%s bounds differ: %v vs %v", name, b, want.Bounds()) }
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				gr, gg, gb, ga := got.At(x, y).RGBA()
				wr, wg, wb, wa := want.At(x, y).RGBA()
				if gr != wr || gg != wg || gb != wb || ga != wa {
					t.Fatalf("%s differs at (%d,%d)", name, x, y)
				}
			}
		}
	}
	render := func(markup string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">` + markup + `</svg>`)
		img, err := Render(src, Options{Width: 32, Height: 32, SVGVersion: SVGVersion11})
		if err != nil { t.Fatalf("Render SVG 1.1: %v", err) }
		return img
	}
	assertSame("SVG 1.1 rect XML rx/ry survives CSS",
		render(`<rect x="4" y="4" width="24" height="24" rx="8" ry="8" style="rx:2px;ry:2px" fill="red"/>`),
		render(`<rect x="4" y="4" width="24" height="24" rx="8" ry="8" fill="red"/>`))
	assertSame("SVG 1.1 circle XML r survives CSS",
		render(`<circle cx="16" cy="16" r="10" style="r:3px" fill="red"/>`),
		render(`<circle cx="16" cy="16" r="10" fill="red"/>`))
	assertSame("SVG 1.1 circle XML cx survives CSS",
		render(`<circle cx="16" cy="16" r="10" style="cx:5px" fill="red"/>`),
		render(`<circle cx="16" cy="16" r="10" fill="red"/>`))
	assertSame("SVG 1.1 ellipse XML rx/ry survive CSS",
		render(`<ellipse cx="16" cy="16" rx="10" ry="7" style="rx:2px;ry:2px" fill="red"/>`),
		render(`<ellipse cx="16" cy="16" rx="10" ry="7" fill="red"/>`))
	assertSame("SVG 1.1 line XML endpoints survive CSS",
		render(`<line x1="4" y1="5" x2="28" y2="25" style="x1:28px;y1:5px;x2:4px;y2:25px" stroke="red" stroke-width="2"/>`),
		render(`<line x1="4" y1="5" x2="28" y2="25" stroke="red" stroke-width="2"/>`))

	renderSVG2 := func(markup string) image.Image {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">` + markup + `</svg>`)
		img, err := Render(src, Options{Width: 32, Height: 32, SVGVersion: SVGVersion2})
		if err != nil { t.Fatalf("Render SVG 2: %v", err) }
		return img
	}
	assertSame("SVG 2 line CSS endpoints override XML attributes",
		renderSVG2(`<line x1="4" y1="5" x2="28" y2="5" style="x1:4px;y1:5px;x2:4px;y2:25px" stroke="red" stroke-width="2"/>`),
		renderSVG2(`<line x1="4" y1="5" x2="4" y2="25" stroke="red" stroke-width="2"/>`))
}

func TestSVG2GeometryPropertyLengthGrammar(t *testing.T) {
	for _, key := range []string{"cx", "cy", "x1", "y1", "x2", "y2"} {
		t.Run(key, func(t *testing.T) {
			if !isSVGGeometryLengthProperty(key) {
				t.Fatalf("%s is missing from geometry length validation", key)
			}
			for _, raw := range []string{"0", "12px", "-3.5px", "25%", "1.25em", "calc(10px + 2%)"} {
				if !validSVGGeometryLengthValue(key, raw, false) {
					t.Errorf("%s should accept CSS geometry value %q", key, raw)
				}
			}
			for _, raw := range []string{"12", "2qu", "NaN", "Inf", "1px 2px"} {
				if validSVGGeometryLengthValue(key, raw, false) {
					t.Errorf("%s should reject invalid CSS geometry value %q", key, raw)
				}
			}
			if !validSVGGeometryLengthValue(key, "-12", true) {
				t.Errorf("%s XML presentation attribute should accept a unitless negative number", key)
			}
		})
	}
}

func TestSVG2InvalidCoordinateGeometryDeclarationsDoNotOverrideXMLAttributes(t *testing.T) {
	assertSame := func(t *testing.T, name string, got, want image.Image) {
		t.Helper()
		b := got.Bounds()
		if b != want.Bounds() { t.Fatalf("%s bounds differ: %v vs %v", name, b, want.Bounds()) }
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				gr, gg, gb, ga := got.At(x, y).RGBA()
				wr, wg, wb, wa := want.At(x, y).RGBA()
				if gr != wr || gg != wg || gb != wb || ga != wa {
					t.Fatalf("%s differs at (%d,%d)", name, x, y)
				}
			}
		}
	}
	render := func(t *testing.T, markup string) image.Image {
		t.Helper()
		src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"32\" height=\"32\">" + markup + "</svg>")
		img, err := Render(src, Options{Width: 32, Height: 32, SVGVersion: SVGVersion2})
		if err != nil { t.Fatalf("Render SVG 2: %v", err) }
		return img
	}
	cases := []struct { name, withInvalidCSS, withoutCSS string }{
		{
			name: "circle cx unitless nonzero",
			withInvalidCSS: "<circle cx=\"16\" cy=\"16\" r=\"8\" style=\"cx:4\" fill=\"red\"/>",
			withoutCSS: "<circle cx=\"16\" cy=\"16\" r=\"8\" fill=\"red\"/>",
		},
		{
			name: "circle cy unknown unit",
			withInvalidCSS: "<circle cx=\"16\" cy=\"16\" r=\"8\" style=\"cy:4qu\" fill=\"red\"/>",
			withoutCSS: "<circle cx=\"16\" cy=\"16\" r=\"8\" fill=\"red\"/>",
		},
		{
			name: "line x1 unitless nonzero",
			withInvalidCSS: "<line x1=\"4\" y1=\"5\" x2=\"28\" y2=\"25\" style=\"x1:20\" stroke=\"red\" stroke-width=\"2\"/>",
			withoutCSS: "<line x1=\"4\" y1=\"5\" x2=\"28\" y2=\"25\" stroke=\"red\" stroke-width=\"2\"/>",
		},
		{
			name: "line y2 unknown unit",
			withInvalidCSS: "<line x1=\"4\" y1=\"5\" x2=\"28\" y2=\"25\" style=\"y2:2qu\" stroke=\"red\" stroke-width=\"2\"/>",
			withoutCSS: "<line x1=\"4\" y1=\"5\" x2=\"28\" y2=\"25\" stroke=\"red\" stroke-width=\"2\"/>",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertSame(t, tc.name, render(t, tc.withInvalidCSS), render(t, tc.withoutCSS))
		})
	}
}
