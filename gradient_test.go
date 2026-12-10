package svg2image

import (
	"image/color"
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
	<defs><linearGradient id="g"><stop stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient></defs>
	<path d="M0 0H40V20H0Z" fill="url(#g)"/></svg>`)
	opts:=DefaultOptions();opts.Width=40;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	a:=color.NRGBAModel.Convert(img.At(2,10)).(color.NRGBA)
	b:=color.NRGBAModel.Convert(img.At(37,10)).(color.NRGBA)
	if a.R<=a.B||b.B<=b.R {t.Fatalf("unexpected path gradient endpoints: left=%#v right=%#v",a,b)}
}

func TestLinearGradientSpreadRepeat(t *testing.T) {
	g:=&linearGradient{x1:0,y1:0,x2:1,y2:0,units:"objectBoundingBox",spread:"repeat",transform:identity(),stops:[]gradientStop{{0,color.NRGBA{R:255,A:255}},{1,color.NRGBA{B:255,A:255}}}}}
	bounds:=imageRectForGradientTest()
	a:=color.NRGBAModel.Convert(g.sample(5,5,bounds,identity())).(color.NRGBA)
	b:=color.NRGBAModel.Convert(g.sample(105,5,bounds,identity())).(color.NRGBA)
	if a!=b {t.Fatalf("repeat spread should repeat: %#v != %#v",a,b)}
}

func imageRectForGradientTest() image.Rectangle { return image.Rect(0,0,100,10) }
