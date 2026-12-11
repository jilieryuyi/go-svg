package svg2image

import (
	"image/color"
	"testing"
)

func TestCurrentColorResolvesFillAndStroke(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20">
		<g color="#12a0e0">
			<rect x="0" y="0" width="10" height="10" fill="currentColor"/>
			<rect x="15" y="0" width="10" height="10" fill="none" stroke="currentColor" stroke-width="4"/>
		</g>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	fill:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	stroke:=color.NRGBAModel.Convert(img.At(15,5)).(color.NRGBA)
	if fill.R<15||fill.G<155||fill.B<215||fill.A<240 {t.Fatalf("currentColor fill mismatch: %#v",fill)}
	if stroke.R<15||stroke.G<155||stroke.B<215||stroke.A<240 {t.Fatalf("currentColor stroke mismatch: %#v",stroke)}
}

func TestCurrentColorStylePropertyIsOrderIndependent(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<rect width="10" height="10" style="fill:currentColor;color:#ff0000"/>
		<rect x="10" width="10" height="10" style="color:#0000ff;fill:currentColor"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	red:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	blue:=color.NRGBAModel.Convert(img.At(15,5)).(color.NRGBA)
	if red.R<240||red.G>15||red.B>15 {t.Fatalf("CSS currentColor should be red independent of declaration order: %#v",red)}
	if blue.B<240||blue.R>15||blue.G>15 {t.Fatalf("CSS currentColor should be blue independent of declaration order: %#v",blue)}
}

func TestCurrentColorDefaultsToBlack(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><rect width="10" height="10" fill="currentColor"/></svg>`)
	opts:=DefaultOptions();opts.Width=10;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	if got.R>5||got.G>5||got.B>5||got.A<240 {t.Fatalf("default currentColor should be black: %#v",got)}
}

func TestPaintInitialAndInheritKeywords(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="10">
		<g fill="#00aa00" stroke="#0000ff" stroke-width="2">
			<rect width="10" height="10" style="fill:inherit"/>
			<rect x="10" width="10" height="10" style="fill:initial;stroke:initial"/>
			<rect x="20" width="10" height="10" style="fill:unset"/>
		</g>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inherited:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	initial:=color.NRGBAModel.Convert(img.At(15,5)).(color.NRGBA)
	unset:=color.NRGBAModel.Convert(img.At(25,5)).(color.NRGBA)
	if inherited.G<150||inherited.R>20 {t.Fatalf("fill:inherit should preserve parent paint: %#v",inherited)}
	if initial.R<240||initial.G>15||initial.B>15 {t.Fatalf("fill:initial should use initial black paint: %#v",initial)}
	if unset.G<150||unset.R>20 {t.Fatalf("fill:unset should inherit parent paint: %#v",unset)}
}

func TestCSSInheritOverridesPresentationAttribute(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<g fill="#00aa00">
			<rect width="10" height="10" fill="#ff0000" style="fill:inherit"/>
			<rect x="10" width="10" height="10" fill="#ff0000" style="fill:unset"/>
		</g>
	</svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	for _,x:=range []int{5,15} {
		got:=color.NRGBAModel.Convert(img.At(x,5)).(color.NRGBA)
		if got.G<150||got.R>20 {t.Fatalf("CSS inherit/unset must override presentation attribute at x=%d: %#v",x,got)}
	}
}

func TestCurrentColorInitialResetsToBlack(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<g color="#ff0000"><rect width="10" height="10" style="color:initial;fill:currentColor"/></g>
	</svg>`)
	opts:=DefaultOptions();opts.Width=10;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	if got.R>5||got.G>5||got.B>5||got.A<240 {t.Fatalf("color:initial should reset currentColor to black: %#v",got)}
}
