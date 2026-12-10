package svg2image

import (
	"image/color"
	"testing"
)

func TestGroupOpacityCompositesOverlappingChildrenOnce(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="0 0 20 10">
	<g opacity="0.5">
		<rect x="0" y="0" width="15" height="10" fill="red"/>
		<rect x="5" y="0" width="15" height="10" fill="blue"/>
	</g></svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	overlap:=color.NRGBAModel.Convert(img.At(7,5)).(color.NRGBA)
	onlyTop:=color.NRGBAModel.Convert(img.At(17,5)).(color.NRGBA)
	if overlap.A<120||overlap.A>136 {t.Fatalf("overlap alpha = %d, want about 128 (group opacity applied once)",overlap.A)}
	if onlyTop.A<120||onlyTop.A>136 {t.Fatalf("single-child alpha = %d, want about 128",onlyTop.A)}
	if overlap.B<200||overlap.R>30 {t.Fatalf("top child should remain blue in overlap: %#v",overlap)}
}

func TestNestedGroupOpacityMultiplies(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
	<g opacity="0.5"><g opacity="0.5"><rect width="10" height="10" fill="green"/></g></g></svg>`)
	opts:=DefaultOptions();opts.Width=10;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	if got.A<55||got.A>72 {t.Fatalf("nested group alpha = %d, want about 64",got.A)}
}
