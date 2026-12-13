package svg2image

import (
	"errors"
	"testing"
)

func TestSVGFilterOffsetMovesSourceGraphic(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs><filter id="f"><feOffset dx="3" dy="2"/></filter></defs>
		<rect x="1" y="1" width="3" height="3" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=12,12
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	if got:=img.RGBAAt(4,3);got.R<240||got.A<240{t.Fatalf("offset output pixel = %#v",got)}
	if got:=img.RGBAAt(1,1);got.A!=0{t.Fatalf("original source position should be transparent, got %#v",got)}
}

func TestSVGFilterGaussianBlurSoftensEdges(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
		<defs><filter id="f"><feGaussianBlur stdDeviation="1"/></filter></defs>
		<rect x="6" y="6" width="4" height="4" fill="blue" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=16,16
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	center:=img.RGBAAt(8,8);edge:=img.RGBAAt(5,8)
	if center.B<100||center.A==0{t.Fatalf("blur center = %#v",center)}
	if edge.A==0||edge.A>=center.A{t.Fatalf("blur edge alpha = %d, center alpha = %d; want a soft partial edge",edge.A,center.A)}
}

func TestSVGFilterPrimitivesChainInDocumentOrder(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
		<defs><filter id="f"><feOffset dx="2"/><feOffset dy="3"/></filter></defs>
		<rect x="1" y="1" width="2" height="2" fill="green" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=16,16
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	if got:=img.RGBAAt(3,4);got.G<100||got.A<240{t.Fatalf("chained filter output = %#v",got)}
	if got:=img.RGBAAt(3,1);got.A!=0{t.Fatalf("intermediate location should be transparent, got %#v",got)}
}

func TestSVGFilterRejectsUnsupportedPrimitives(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feBlend mode="multiply"/></filter></defs>
		<rect width="8" height="8" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	if _,err:=Render(src,opts);!errors.Is(err,ErrUnsupportedElement){t.Fatalf("Render error = %v, want ErrUnsupportedElement",err)}
}

func TestSVGFilterRejectsInvalidBlurDeviation(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feGaussianBlur stdDeviation="-1"/></filter></defs>
		<rect width="8" height="8" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	if _,err:=Render(src,opts);err==nil{t.Fatal("negative blur deviation should be rejected")}
}

func TestSVGFilterRejectsUnboundedBlurDeviation(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feGaussianBlur stdDeviation="65"/></filter></defs>
		<rect width="8" height="8" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	if _,err:=Render(src,opts);err==nil{t.Fatal("blur deviation above the configured bound should be rejected")}
}

func TestSVGFilterFloodCreatesConfiguredColorAndOpacity(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feFlood flood-color="#00ff00" flood-opacity="0.5"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4)
	if got.G<240||got.A<120||got.A>136{t.Fatalf("flood result = %#v, want green with about 50%% alpha",got)}
}

func TestSVGFilterFloodDefaultsToBlack(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feFlood/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,8
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=img.RGBAAt(4,4)
	if got.R>5||got.G>5||got.B>5||got.A<240{t.Fatalf("default flood result = %#v, want opaque black",got)}
}
