package svg2image

import (
	"image/color"
	"testing"
)

func TestClipPathObjectBoundingBoxSupportsNestedGroupGeometry(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30">
	<defs><clipPath id="half" clipPathUnits="objectBoundingBox"><rect width="0.5" height="1"/></clipPath></defs>
	<g transform="translate(5 5)" clip-path="url(#half)">
		<rect width="20" height="10" fill="red"/>
		<rect x="10" width="20" height="10" fill="blue"/>
	</g></svg>`)
	opts:=DefaultOptions();opts.Width=40;opts.Height=30
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inside:=color.NRGBAModel.Convert(img.At(10,10)).(color.NRGBA)
	outside:=color.NRGBAModel.Convert(img.At(30,10)).(color.NRGBA)
	if inside.A==0{t.Fatalf("first half of group bbox should be visible: %#v",inside)}
	if outside.A!=0{t.Fatalf("outside group bbox clip should be transparent: %#v",outside)}
}

func TestInlineClipPathOverridesPresentationAttribute(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="10">
	<defs><clipPath id="left"><rect width="5" height="10"/></clipPath><clipPath id="right"><rect x="20" width="5" height="10"/></clipPath></defs>
	<rect width="30" height="10" fill="red" clip-path="url(#left)" style="clip-path:url(#right)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	left:=color.NRGBAModel.Convert(img.At(2,5)).(color.NRGBA)
	right:=color.NRGBAModel.Convert(img.At(22,5)).(color.NRGBA)
	if left.A!=0{t.Fatalf("presentation attribute should be overridden by inline style: %#v",left)}
	if right.A==0{t.Fatalf("inline style clip path should be active: %#v",right)}
}
