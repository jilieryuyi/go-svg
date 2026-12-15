package svg2image

import (
 "bytes"
 "testing"
)

func TestSVGBinaryFilterPrimitivesOmittedBothInputsUseSVGDefaults(t *testing.T) {
 cases := []struct {
  name, primitive, explicit string
 }{
  {"blend-first", `<feBlend mode="multiply"/>`, `<feBlend in="SourceGraphic" in2="SourceGraphic" mode="multiply"/>`},
  {"composite-first", `<feComposite operator="in"/>`, `<feComposite in="SourceGraphic" in2="SourceGraphic" operator="in"/>`},
  {"displacement-first", `<feDisplacementMap scale="3" xChannelSelector="R" yChannelSelector="G"/>`, `<feDisplacementMap in="SourceGraphic" in2="SourceGraphic" scale="3" xChannelSelector="R" yChannelSelector="G"/>`},
  {"blend-after-flood", `<feBlend mode="multiply"/>`, `<feBlend in="prior" in2="prior" mode="multiply"/>`},
  {"composite-after-flood", `<feComposite operator="in"/>`, `<feComposite in="prior" in2="prior" operator="in"/>`},
  {"displacement-after-flood", `<feDisplacementMap scale="3" xChannelSelector="R" yChannelSelector="G"/>`, `<feDisplacementMap in="prior" in2="prior" scale="3" xChannelSelector="R" yChannelSelector="G"/>`},
 }
 for _, tc := range cases {
  t.Run(tc.name, func(t *testing.T) {
   render := func(primitive string) []byte {
    prefix := ""
    if tc.name == "blend-after-flood" || tc.name == "composite-after-flood" || tc.name == "displacement-after-flood" {
     prefix = `<feFlood flood-color="#80c040" result="prior"/>`
    }
    source := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
     <defs><filter id="binary-default" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4" color-interpolation-filters="sRGB">` + prefix + primitive + `</filter></defs>
     <g filter="url(#binary-default)">
      <rect width="2" height="4" fill="red"/>
      <rect x="2" width="2" height="4" fill="lime"/>
      <rect x="4" width="2" height="4" fill="blue"/>
     </g>
    </svg>`
    img, err := Render([]byte(source), Options{Width: 6, Height: 4})
    if err != nil { t.Fatalf("Render() error = %v", err) }
    return append([]byte(nil), img.Pix...)
   }
   implicit, explicit := render(tc.primitive), render(tc.explicit)
   if !bytes.Equal(implicit, explicit) {
    t.Fatal("omitted in and in2 must resolve to the SVG-defined defaults")
   }
  })
 }
}
