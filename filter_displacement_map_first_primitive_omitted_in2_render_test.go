package svg2image

import (
 "bytes"
 "testing"
)

func TestSVGDisplacementMapFirstPrimitiveOmittedIn2DefaultsToSourceGraphic(t *testing.T) {
 render := func(in2 string) []byte {
  second := ""
  if in2 != "" { second = ` in2="` + in2 + `"` }
  source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
   <defs><filter id="displacement-first" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" color-interpolation-filters="sRGB">
    <feDisplacementMap in="SourceGraphic"` + second + ` scale="4" xChannelSelector="R" yChannelSelector="G"/>
   </filter></defs>
   <g filter="url(#displacement-first)">
    <rect width="2" height="4" fill="red"/>
    <rect x="2" width="2" height="4" fill="lime"/>
    <rect x="4" width="2" height="4" fill="blue"/>
    <rect x="6" width="2" height="4" fill="white"/>
   </g>
  </svg>`
  img, err := Render([]byte(source), Options{Width: 8, Height: 4})
  if err != nil { t.Fatalf("Render() error = %v", err) }
  return append([]byte(nil), img.Pix...)
 }
 implicit, explicit := render(""), render("SourceGraphic")
 if !bytes.Equal(implicit, explicit) {
  t.Fatal("first feDisplacementMap with omitted in2 must match explicit SourceGraphic input")
 }
}
