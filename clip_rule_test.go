package svg2image

import (
	"image/color"
	"testing"
)

func TestClipPathEvenOddRuleCreatesHole(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="30" viewBox="0 0 30 30">
	<defs><clipPath id="ring"><path clip-rule="evenodd" d="M2 2H28V28H2Z M10 10H20V20H10Z"/></clipPath></defs>
	<rect width="30" height="30" fill="green" clip-path="url(#ring)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=30
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	ring:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	hole:=color.NRGBAModel.Convert(img.At(15,15)).(color.NRGBA)
	if ring.G<100||ring.A==0{t.Fatalf("ring should be painted: %#v",ring)}
	if hole.A!=0{t.Fatalf("evenodd clip hole should be transparent: %#v",hole)}
}
