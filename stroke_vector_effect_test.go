package svg2image

import (
    "image/color"
    "testing"
)

func TestNonScalingStrokeUsesHostCoordinateWidth(t *testing.T) {
    src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="30" viewBox="0 0 30 30">
        <path d="M2 4 L10 4" transform="scale(2,3)" fill="none" stroke="black" stroke-width="2" vector-effect="non-scaling-stroke"/>
        <path d="M2 8 L10 8" transform="scale(2,3)" fill="none" stroke="black" stroke-width="2"/>
    </svg>`)
    opts:=DefaultOptions();opts.Width,opts.Height=30,30
    img,err:=Render(src,opts)
    if err!=nil { t.Fatalf("Render() error = %v",err) }
    alpha:=func(x,y int) uint8 { return color.NRGBAModel.Convert(img.At(x,y)).(color.NRGBA).A }
    if got:=alpha(10,10);got!=0 { t.Fatalf("non-scaling stroke expanded beyond its host-space width: alpha=%d, want 0",got) }
    if got:=alpha(10,11);got<200 { t.Fatalf("non-scaling stroke interior alpha=%d, want >=200",got) }
    if got:=alpha(10,21);got<200 { t.Fatalf("ordinary scaled stroke interior alpha=%d, want >=200",got) }
    if got:=alpha(10,18);got!=0 { t.Fatalf("ordinary stroke unexpectedly became non-scaling: alpha=%d, want 0",got) }
}

func TestNonScalingStrokeVectorEffectIsNotInherited(t *testing.T) {
    src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="30" viewBox="0 0 30 30">
        <g vector-effect="non-scaling-stroke" transform="scale(2,3)">
            <path d="M2 4 L10 4" fill="none" stroke="black" stroke-width="2"/>
        </g>
    </svg>`)
    opts:=DefaultOptions();opts.Width,opts.Height=30,30
    img,err:=Render(src,opts)
    if err!=nil { t.Fatalf("Render() error = %v",err) }
    alpha:=color.NRGBAModel.Convert(img.At(10,10)).(color.NRGBA).A
    if alpha==0 { t.Fatal("vector-effect on a group should not be inherited by its child path") }
}
