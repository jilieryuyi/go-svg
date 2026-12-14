package svg2image

import (
    "image/color"
    "testing"
)

func TestMarkerReferenceCoordinatesUseViewBoxCoordinateSystem(t *testing.T) {
    src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
        <defs>
            <marker id="box" markerUnits="userSpaceOnUse" markerWidth="10" markerHeight="10" viewBox="0 0 100 50" preserveAspectRatio="none" refX="center" refY="50%" orient="0">
                <rect x="0" y="0" width="100" height="50" fill="red"/>
            </marker>
        </defs>
        <path d="M20 10 L30 10" fill="none" stroke="black" marker-end="url(#box)"/>
    </svg>`)
    opts:=DefaultOptions()
    opts.Width,opts.Height=40,20
    img,err:=Render(src,opts)
    if err!=nil { t.Fatalf("Render() error = %v",err) }
    got:=color.NRGBAModel.Convert(img.At(22,10)).(color.NRGBA)
    if got.R<200 || got.G>30 || got.B>30 || got.A<240 { t.Fatalf("marker pixel = %#v, want opaque red using viewBox-space ref coordinates",got) }
}
