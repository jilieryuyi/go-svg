package svg2image

import (
    "image/color"
    "testing"
)

func TestMarkerViewportDimensionsResolvePercentages(t *testing.T) {
    src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
        <defs>
            <marker id="box" markerUnits="userSpaceOnUse" markerWidth="50%" markerHeight="50%" viewBox="0 0 100 50" preserveAspectRatio="none" orient="0">
                <rect x="0" y="0" width="100" height="50" fill="red"/>
            </marker>
        </defs>
        <path d="M2 10 L10 10" fill="none" stroke="black" marker-end="url(#box)"/>
    </svg>`)
    opts:=DefaultOptions()
    opts.Width,opts.Height=40,20
    img,err:=Render(src,opts)
    if err!=nil { t.Fatalf("Render() error = %v",err) }
    // 50% of the root viewport produces a 20 by 10 marker viewport.
    inside:=color.NRGBAModel.Convert(img.At(15,12)).(color.NRGBA)
    if inside.R<200 || inside.G>30 || inside.B>30 || inside.A<240 { t.Fatalf("inside marker = %#v, want opaque red",inside) }
    outside:=color.NRGBAModel.Convert(img.At(31,12)).(color.NRGBA)
    if outside.A!=0 { t.Fatalf("outside marker viewport = %#v, want transparent",outside) }
}
