package svg2image

import (
	"image/color"
	"testing"
)

func TestMarkerViewBoxMapsAndClipsViewport(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6" viewBox="0 0 10 6">
		<defs>
			<marker id="box" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				viewBox="0 0 2 2" preserveAspectRatio="none" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="2" fill="red"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" fill="none" stroke="black" marker-end="url(#box)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=10,6
	img,err:=Render(src,opts);if err!=nil{t.Fatalf("Render() error = %v",err)}
	inside:=color.NRGBAModel.Convert(img.At(6,3)).(color.NRGBA)
	if inside.R<200 || inside.G>30 || inside.B>30 || inside.A<240 {t.Fatalf("inside marker pixel = %#v, want opaque red",inside)}
	outside:=color.NRGBAModel.Convert(img.At(7,3)).(color.NRGBA)
	if outside.A!=0 {t.Fatalf("outside marker viewport pixel = %#v, want transparent",outside)}
}
