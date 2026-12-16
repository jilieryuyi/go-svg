package svg2image

import (
	"bytes"
	"strings"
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

// Consolidated related SVG filter tests.
func TestSVGSpecialFilterPrimitivesOmittedInUseSVGDefault(t *testing.T) {
	cases := []struct {
		name, implicit, firstExplicit, laterExplicit string
	}{
		{"tile", `<feTile/>`, `<feTile in="SourceGraphic"/>`, `<feTile in="prior"/>`},
		{"diffuse-lighting", `<feDiffuseLighting><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`, `<feDiffuseLighting in="SourceGraphic"><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`, `<feDiffuseLighting in="prior"><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`},
		{"specular-lighting", `<feSpecularLighting><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`, `<feSpecularLighting in="SourceGraphic"><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`, `<feSpecularLighting in="prior"><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`},
		{"drop-shadow", `<feDropShadow dx="0" dy="0" stdDeviation="0" flood-color="#204080"/>`, `<feDropShadow in="SourceGraphic" dx="0" dy="0" stdDeviation="0" flood-color="#204080"/>`, `<feDropShadow in="prior" dx="0" dy="0" stdDeviation="0" flood-color="#204080"/>`},
	}

	for _, tc := range cases {
		for _, first := range []bool{true, false} {
			label, explicit, prefix := "after-previous", tc.laterExplicit, `<feFlood flood-color="#80c040" result="prior"/>`
			if first {
				label, explicit, prefix = "first", tc.firstExplicit, ""
			}
			t.Run(tc.name+"/"+label, func(t *testing.T) {
				render := func(primitive string) []byte {
					source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="4">
						<defs><filter id="special-default" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="4" color-interpolation-filters="sRGB">` + prefix + primitive + `</filter></defs>
						<rect width="5" height="4" fill="#d04020" filter="url(#special-default)"/>
					</svg>`
					img, err := Render([]byte(source), Options{Width: 5, Height: 4})
					if err != nil {
						t.Fatalf("Render() error = %v", err)
					}
					return append([]byte(nil), img.Pix...)
				}
				if implicit, explicitPixels := render(tc.implicit), render(explicit); !bytes.Equal(implicit, explicitPixels) {
					t.Fatal("omitted in must match SourceGraphic on the first primitive or the preceding result thereafter")
				}
			})
		}
	}
}

func TestSVGFeImageResourceIsIndependentOfStrayInAttribute(t *testing.T) {
	render := func(input string) []byte {
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
			<defs>
				<filter id="image-input" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" color-interpolation-filters="sRGB">
					<feImage href="#image-source" ` + input + `/>
				</filter>
			</defs>
			<rect id="image-source" width="2" height="2" fill="#e04020"/>
			<rect x="2" width="2" height="3" fill="#204080" filter="url(#image-input)"/>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 4, Height: 3})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		return append([]byte(nil), img.Pix...)
	}
	if implicit, stray := render(""), render(`in="BackgroundImage"`); !bytes.Equal(implicit, stray) {
		t.Fatal("feImage content must be selected by href, independently of an in attribute")
	}
}

func TestSVGTileOmittedInputUsesNamedResultRegionInsteadOfFilterRegion(t *testing.T) {
	render := func(input string) []byte {
		inputAttr := ""
		if input != "" {
			inputAttr = ` in="` + input + `"`
		}
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6">
			<defs><filter id="tile-regions" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="6" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="#e02020" x="1" y="1" width="2" height="2" result="small"/>
				<feTile` + inputAttr + ` x="5" y="1" width="4" height="3"/>
			</filter></defs>
			<rect width="10" height="6" fill="#2040e0" filter="url(#tile-regions)"/>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 10, Height: 6})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		return append([]byte(nil), img.Pix...)
	}
	if implicit, explicit := render(""), render("small"); !bytes.Equal(implicit, explicit) {
		t.Fatal("feTile omitted in after feFlood must tile the named result's 2x2 subregion, not the full filter region")
	}
}

func TestSVGLightingOmittedInputPreservesNamedResultSubregion(t *testing.T) {
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitive, func(t *testing.T) {
			render := func(input string) []byte {
				inputAttr := ""
				if input != "" {
					inputAttr = ` in="` + input + `"`
				}
				lightingAttrs := `surfaceScale="1" lighting-color="#ff8040"`
				if primitive == "feDiffuseLighting" {
					lightingAttrs += ` diffuseConstant="1"`
				} else {
					lightingAttrs += ` specularConstant="1" specularExponent="1"`
				}
				source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6">
					<defs><filter id="lighting-regions" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="6" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="white" x="1" y="1" width="2" height="2" result="height-map"/>
						<PRIMITIVE` + inputAttr + ` x="5" y="1" width="4" height="3" ` + lightingAttrs + `>
							<feDistantLight azimuth="0" elevation="90"/>
						</PRIMITIVE>
					</filter></defs>
					<rect width="10" height="6" fill="#2040e0" filter="url(#lighting-regions)"/>
				</svg>`
				source = strings.ReplaceAll(source, "PRIMITIVE", primitive)
				img, err := Render([]byte(source), Options{Width: 10, Height: 6})
				if err != nil {
					t.Fatalf("Render() error = %v", err)
				}
				return append([]byte(nil), img.Pix...)
			}
			if implicit, explicit := render(""), render("height-map"); !bytes.Equal(implicit, explicit) {
				t.Fatal("omitted lighting input after feFlood must preserve the named input's subregion")
			}
		})
	}
}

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
