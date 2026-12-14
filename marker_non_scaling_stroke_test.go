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
    if got:=pixel(28,5);got.A!=0 { t.Fatalf("non-scaling marker extended with the element transform: pixel(28,5)=%#v, want transparent",got) }
    if got:=pixel(24,5);got.R<180 || got.G>50 || got.B>50 || got.A<100 { t.Fatalf("non-scaling marker body pixel = %#v, want visible red",got) }
    if got:=pixel(28,10);got.R<180 || got.G>50 || got.B>50 || got.A<100 { t.Fatalf("ordinary marker pixel = %#v, want marker to scale with its referencing element",got) }
}

func TestNonScalingStrokeMarkerIgnoresNonUniformElementScale(t *testing.T) {
    src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30" viewBox="0 0 40 30">
        <defs><marker id="tip" orient="0"><path d="M0 -1 L3 0 L0 1 Z" fill="red"/></marker></defs>
        <path d="M2 3 L10 3" transform="scale(2,3)" fill="none" stroke="black" stroke-width="2" vector-effect="non-scaling-stroke" marker-end="url(#tip)"/>
        <path d="M2 7 L10 7" transform="scale(2,3)" fill="none" stroke="black" stroke-width="2" marker-end="url(#tip)"/>
    </svg>`)
    opts:=DefaultOptions();opts.Width,opts.Height=40,30
    img,err:=Render(src,opts)
    if err!=nil { t.Fatalf("Render() error = %v",err) }
    pixel:=func(x,y int) color.NRGBA { return color.NRGBAModel.Convert(img.At(x,y)).(color.NRGBA) }
    if got:=pixel(22,6);got.A!=0 { t.Fatalf("non-scaling marker was stretched vertically: pixel(22,6)=%#v, want transparent",got) }
    if got:=pixel(22,18);got.R<180 || got.G>50 || got.B>50 || got.A<100 { t.Fatalf("ordinary marker did not inherit non-uniform scale: pixel(22,18)=%#v, want visible red",got) }
}
