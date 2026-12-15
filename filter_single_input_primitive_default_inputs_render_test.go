package svg2image

import (
 "bytes"
 "testing"
)

func TestSVGSingleInputFilterPrimitivesOmittedInUseSVGDefault(t *testing.T) {
 cases := []struct{name, primitive, firstExplicit, laterExplicit string}{
  {"color-matrix", `<feColorMatrix type="saturate" values="0.5"/>`, `<feColorMatrix in="SourceGraphic" type="saturate" values="0.5"/>`, `<feColorMatrix in="prior" type="saturate" values="0.5"/>`},
  {"component-transfer", `<feComponentTransfer><feFuncR type="linear" slope="0.5"/></feComponentTransfer>`, `<feComponentTransfer in="SourceGraphic"><feFuncR type="linear" slope="0.5"/></feComponentTransfer>`, `<feComponentTransfer in="prior"><feFuncR type="linear" slope="0.5"/></feComponentTransfer>`},
  {"gaussian-blur", `<feGaussianBlur stdDeviation="0"/>`, `<feGaussianBlur in="SourceGraphic" stdDeviation="0"/>`, `<feGaussianBlur in="prior" stdDeviation="0"/>`},
  {"morphology", `<feMorphology operator="dilate" radius="0"/>`, `<feMorphology in="SourceGraphic" operator="dilate" radius="0"/>`, `<feMorphology in="prior" operator="dilate" radius="0"/>`},
  {"offset", `<feOffset dx="0" dy="0"/>`, `<feOffset in="SourceGraphic" dx="0" dy="0"/>`, `<feOffset in="prior" dx="0" dy="0"/>`},
  {"convolve-matrix", `<feConvolveMatrix order="1" kernelMatrix="1"/>`, `<feConvolveMatrix in="SourceGraphic" order="1" kernelMatrix="1"/>`, `<feConvolveMatrix in="prior" order="1" kernelMatrix="1"/>`},
 }
 for _, tc := range cases {
  for _, first := range []bool{true,false} {
   label := "after-previous"
   explicit := tc.laterExplicit
   prefix := `<feFlood flood-color="#80c040" result="prior"/>`
   if first { label="first"; explicit=tc.firstExplicit; prefix="" }
   t.Run(tc.name+"/"+label,func(t *testing.T){
    render := func(primitive string) []byte {
     source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="4">
      <defs><filter id="single-default" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="4" color-interpolation-filters="sRGB">`+prefix+primitive+`</filter></defs>
      <rect width="5" height="4" fill="#d04020" filter="url(#single-default)"/>
     </svg>`
     img,err:=Render([]byte(source),Options{Width:5,Height:4})
     if err!=nil {t.Fatalf("Render() error = %v",err)}
     return append([]byte(nil),img.Pix...)
    }
    implicit, explicitPixels := render(tc.primitive),render(explicit)
    if !bytes.Equal(implicit,explicitPixels) {t.Fatal("omitted in must match the first SourceGraphic or preceding-result default")}
   })
  }
 }
}

func TestSVGFeMergeNodeOmittedInUsesSVGDefault(t *testing.T) {
 cases:=[]struct{name,prefix,implicit,explicit string}{
  {"first","",`<feMerge><feMergeNode/></feMerge>`,`<feMerge><feMergeNode in="SourceGraphic"/></feMerge>`},
  {"after-previous",`<feFlood flood-color="#80c040" result="prior"/>`,`<feMerge><feMergeNode/></feMerge>`,`<feMerge><feMergeNode in="prior"/></feMerge>`},
 }
 for _,tc:=range cases {t.Run(tc.name,func(t *testing.T){
  render:=func(merge string)[]byte{
   source:=`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="4"><defs><filter id="merge-default" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="4" color-interpolation-filters="sRGB">`+tc.prefix+merge+`</filter></defs><rect width="5" height="4" fill="#d04020" filter="url(#merge-default)"/></svg>`
   img,err:=Render([]byte(source),Options{Width:5,Height:4});if err!=nil{t.Fatalf("Render() error = %v",err)}
   return append([]byte(nil),img.Pix...)
  }
  if !bytes.Equal(render(tc.implicit),render(tc.explicit)){t.Fatal("omitted feMergeNode in must match its first/current default")}
 })}
}
