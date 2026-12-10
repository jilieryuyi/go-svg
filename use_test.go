package svg2image

import (
	"image/color"
	"testing"
)

func TestUseRendersReferencedElementWithTranslation(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20" viewBox="0 0 30 20">
	<defs><rect id="tile" width="8" height="8" fill="red"/></defs>
	<use href="#tile" x="10" y="5"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(13,8)).(color.NRGBA)
	if got.R<200||got.G>30 {t.Fatalf("referenced rectangle pixel = %#v, want red",got)}
	outside:=color.NRGBAModel.Convert(img.At(3,3)).(color.NRGBA)
	if outside.A!=0 {t.Fatalf("unexpected paint outside use instance: %#v",outside)}
}

func TestUseInheritsPresentationFromUseElement(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">
	<defs><circle id="dot" cx="5" cy="5" r="4"/></defs>
	<use href="#dot" fill="blue" x="5"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(10,5)).(color.NRGBA)
	if got.B<200||got.R>30 {t.Fatalf("use inherited fill = %#v, want blue",got)}
}

func TestUseReferenceCycleIsBounded(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
	<defs><g id="a"><use href="#b"/></g><g id="b"><use href="#a"/></g></defs>
	<use href="#a"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=10;opts.Height=10
	if _,err:=Render(src,opts);err!=nil{t.Fatalf("cyclic use should be safely bounded, got %v",err)}
}
