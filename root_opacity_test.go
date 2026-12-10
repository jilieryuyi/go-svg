package svg2image

import (
	"image/color"
	"testing"
)

func TestRootSVGOpacityCompositesOverlappingChildrenOnce(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" opacity="0.5">
	<rect width="15" height="10" fill="red"/><rect x="5" width="15" height="10" fill="blue"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(7,5)).(color.NRGBA)
	if got.A<120||got.A>136{t.Fatalf("root overlap alpha = %d, want about 128",got.A)}
	if got.B<200||got.R>30{t.Fatalf("top child should be blue: %#v",got)}
}
