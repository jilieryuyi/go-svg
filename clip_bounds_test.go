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

func TestClipPathObjectBoundingBoxUsesCubicExtrema(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100">
		<defs><clipPath id="upper" clipPathUnits="objectBoundingBox"><rect width="1" height="0.5"/></clipPath></defs>
		<path d="M0 0 C0 100 100 100 100 0 Z" fill="red" clip-path="url(#upper)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 100, 100
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	inside := color.NRGBAModel.Convert(img.At(50, 20)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(50, 45)).(color.NRGBA)
	if inside.R < 200 || inside.A < 200 {
		t.Fatalf("point inside the cubic path and upper half of its true bounds should be painted: %#v", inside)
	}
	// The cubic's true vertical maximum is 75, not its control-point
	// maximum of 100. The objectBoundingBox clip therefore ends at y=37.5.
	if outside.A != 0 {
		t.Fatalf("clip should use the cubic's exact 75-unit bound, not its control points: %#v", outside)
	}
}

func TestClipPathObjectBoundingBoxUsesEllipticalArcExtrema(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100">
		<defs><clipPath id="upper" clipPathUnits="objectBoundingBox"><rect width="1" height="0.5"/></clipPath></defs>
		<path d="M0 50 A50 25 0 0 1 100 50 L0 50 Z" fill="blue" clip-path="url(#upper)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 100, 100
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	inside := color.NRGBAModel.Convert(img.At(50, 35)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(50, 40)).(color.NRGBA)
	if inside.B < 200 || inside.A < 200 {
		t.Fatalf("point inside the arc and upper half of its bounds should be painted: %#v", inside)
	}
	// The upper semicircle has bounds y=[25,50], so the first half of
	// its object bounding box ends at y=37.5.
	if outside.A != 0 {
		t.Fatalf("clip should use the arc's exact 25-unit minimum y: %#v", outside)
	}
}
