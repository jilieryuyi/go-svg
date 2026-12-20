package svg2image

import (
	"image/color"
	"testing"
)

func TestDisplayNoneSuppressesElementAndDescendants(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<g style="display:none"><rect width="10" height="10" fill="red"/></g>
		<rect x="10" width="10" height="10" fill="blue" style="display:none"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	for _,p:=range []struct{x,y int}{{5,5},{15,5}} {
		got:=color.NRGBAModel.Convert(img.At(p.x,p.y)).(color.NRGBA)
		if got.A!=0 {t.Fatalf("display:none pixel (%d,%d) should be transparent: %#v",p.x,p.y,got)}
	}
}

func TestVisibilityIsInheritedButCanBeOverridden(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="10">
		<g visibility="hidden">
			<rect width="10" height="10" fill="red"/>
			<rect x="10" width="10" height="10" fill="green" visibility="visible"/>
		</g>
		<rect x="20" width="10" height="10" fill="blue"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	hidden:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	overridden:=color.NRGBAModel.Convert(img.At(15,5)).(color.NRGBA)
	visible:=color.NRGBAModel.Convert(img.At(25,5)).(color.NRGBA)
	if hidden.A!=0 {t.Fatalf("inherited hidden element should be transparent: %#v",hidden)}
	if overridden.G<100||overridden.A<200 {t.Fatalf("child visibility override should paint green: %#v",overridden)}
	if visible.B<200||visible.A<200 {t.Fatalf("default visible element should paint blue: %#v",visible)}
}

func TestVisibilityCanBeSetThroughStyleAttribute(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<rect width="10" height="10" fill="red" style="visibility:hidden"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=10;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	if got.A!=0 {t.Fatalf("style visibility:hidden should suppress paint: %#v",got)}
}
