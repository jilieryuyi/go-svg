package svg2image

import (
	"image/color"
	"testing"
)

func TestMarkerContextStrokePaintsMarkerGeometry(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="red" marker-end="url(#tip)"/>
	</svg>`)
	opts:=DefaultOptions()
	opts.Width,opts.Height=8,4
	img,err:=Render(src,opts)
	if err!=nil {t.Fatalf("Render() error = %v",err)}
	got:=color.NRGBAModel.Convert(img.At(5,2)).(color.NRGBA)
	if got.R<200 || got.G>30 || got.B>30 || got.A<240 {t.Fatalf("marker context-stroke pixel = %#v, want opaque red",got)}
}
