package svg2image

import (
    "image/color"
    "testing"
)

func TestMarkerUnitsStrokeWidthHonorsNonScalingStroke(t *testing.T) {
    src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
        <defs><marker id="tip" orient="0"><path d="M0 -1 L3 0 L0 1 Z" fill="red"/></marker></defs>
        <path d="M2 2.5 L10 2.5" transform="scale(2)" fill="none" stroke="black" stroke-width="2" vector-effect="non-scaling-stroke" marker-end="url(#tip)"/>
        <path d="M2 5 L10 5" transform="scale(2)" fill="none" stroke="black" stroke-width="2" marker-end="url(#tip)"/>
    </svg>`)
    opts:=DefaultOptions();opts.Width,opts.Height=40,20
    img,err:=Render(src,opts)
    if err!=nil { t.Fatalf("Render() error = %v",err) }
    pixel:=func(x,y int) color.NRGBA { return color.NRGBAModel.Convert(img.At(x,y)).(color.NRGBA) }
    scaled:=pixel(28,5)
    if scaled.A!=0 { t.Fatalf("non-scaling marker extended with the element transform: pixel(28,5)=%#v, want transparent",scaled) }
    if got:=pixel(24,5);got.R<180 || got.G>50 || got.B>50 || got.A<100 { t.Fatalf("non-scaling marker body pixel = %#v, want visible red",got) }
    ordinary:=pixel(28,10)
    if ordinary.R<180 || ordinary.G>50 || ordinary.B>50 || ordinary.A<100 { t.Fatalf("ordinary marker pixel = %#v, want marker to scale with its referencing element",ordinary) }
}
