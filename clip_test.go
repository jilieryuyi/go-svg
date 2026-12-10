package svg2image

import (
	"image/color"
	"testing"
)

func TestClipPathCircleClipsRectangle(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="0 0 40 40">
	<defs><clipPath id="round"><circle cx="20" cy="20" r="10"/></clipPath></defs>
	<rect width="40" height="40" fill="red" clip-path="url(#round)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=40;opts.Height=40
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	center:=color.NRGBAModel.Convert(img.At(20,20)).(color.NRGBA)
	corner:=color.NRGBAModel.Convert(img.At(2,2)).(color.NRGBA)
	if center.R<200||center.A<200{t.Fatalf("clip center should remain painted: %#v",center)}
	if corner.A!=0{t.Fatalf("outside clip should be transparent: %#v",corner)}
}

func TestClipPathSupportsTransformAndCSSProperty(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20" viewBox="0 0 30 20">
	<defs><clipPath id="box"><rect x="0" y="0" width="5" height="10"/></clipPath></defs>
	<rect x="10" y="0" width="20" height="20" fill="blue" style="clip-path:url(#box)" transform="translate(5 0)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inside:=color.NRGBAModel.Convert(img.At(16,5)).(color.NRGBA)
	outside:=color.NRGBAModel.Convert(img.At(22,5)).(color.NRGBA)
	if inside.B<200{t.Fatalf("transformed clip interior should be blue: %#v",inside)}
	if outside.A!=0{t.Fatalf("outside transformed clip should be transparent: %#v",outside)}
}

func TestClipPathRejectsUnsupportedObjectBoundingBoxUnits(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
	<defs><clipPath id="c" clipPathUnits="objectBoundingBox"><rect width="1" height="1"/></clipPath></defs>
	<rect width="10" height="10" clip-path="url(#c)"/></svg>`)
	opts:=DefaultOptions();opts.Width=10;opts.Height=10
	if _,err:=Render(src,opts);err==nil{t.Fatal("expected explicit unsupported clipPathUnits error")}
}
