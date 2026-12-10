package svg2image

import (
	"image/color"
	"testing"
)

func TestClipPathAndGroupOpacityComposeAsSingleLayer(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">
	<defs><clipPath id="c"><circle cx="10" cy="10" r="8"/></clipPath></defs>
	<g opacity="0.5" clip-path="url(#c)">
		<rect width="15" height="20" fill="red"/>
		<rect x="5" width="15" height="20" fill="blue"/>
	</g></svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inside:=color.NRGBAModel.Convert(img.At(10,10)).(color.NRGBA)
	outside:=color.NRGBAModel.Convert(img.At(1,1)).(color.NRGBA)
	if inside.A<120||inside.A>136{t.Fatalf("clipped group alpha = %d, want about 128",inside.A)}
	if inside.B<200||inside.R>30{t.Fatalf("top child should be blue: %#v",inside)}
	if outside.A!=0{t.Fatalf("outside clip should remain transparent: %#v",outside)}
}
