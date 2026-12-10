package svg2image

import (
	"image/color"
	"testing"
)

func TestClipPathObjectBoundingBoxSupportsUseInstance(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
	<defs>
		<rect id="shape" x="4" y="2" width="20" height="10"/>
		<clipPath id="half" clipPathUnits="objectBoundingBox"><rect width="0.5" height="1"/></clipPath>
	</defs>
	<use href="#shape" x="10" y="3" fill="purple" clip-path="url(#half)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=40;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inside:=color.NRGBAModel.Convert(img.At(19,8)).(color.NRGBA)
	outside:=color.NRGBAModel.Convert(img.At(29,8)).(color.NRGBA)
	if inside.A==0{t.Fatalf("use instance's first half should be visible: %#v",inside)}
	if outside.A!=0{t.Fatalf("use instance's second half should be clipped: %#v",outside)}
}
