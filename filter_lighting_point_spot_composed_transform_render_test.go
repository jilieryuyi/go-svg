package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGFilterPointSpotLightingComposedTransformsMatchEquivalentMatrix(t *testing.T) {
	for _, lightTag := range []string{"fePointLight", "feSpotLight"} {
		t.Run(lightTag, func(t *testing.T) {
			light := `<fePointLight x="6" y="6" z="14"/>`
			if lightTag == "feSpotLight" {
				light = `<feSpotLight x="6" y="6" z="14" pointsAtX="6" pointsAtY="6" pointsAtZ="0" specularExponent="2" limitingConeAngle="70"/>`
			}
			filter := `<defs>
				<filter id="composed-light" filterUnits="userSpaceOnUse" x="0" y="0" width="24" height="20" color-interpolation-filters="sRGB">
					<feFlood flood-color="white" x="0.2" y="0.2" width="0.6" height="0.6" result="height-map"/>
					<feSpecularLighting in="height-map" surfaceScale="2" specularConstant="1" specularExponent="4" lighting-color="#ffffff">` + light + `</feSpecularLighting>
				</filter>
			</defs>`
			nested := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">` + filter + `
				<g transform="matrix(1 0.5 0.75 1 0.5 0.25)">
					<rect x="2" y="2" width="8" height="8" transform="translate(0.5 0.25)" fill="black" filter="url(#composed-light)"/>
				</g></svg>`
			flat := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">` + filter + `
				<rect x="2" y="2" width="8" height="8" transform="matrix(1 0.5 0.75 1 1.1875 0.75)" fill="black" filter="url(#composed-light)"/>
			</svg>`
			gotNested, err := Render([]byte(nested), Options{Width: 24, Height: 20})
			if err != nil {
				t.Fatalf("Render nested transforms: %v", err)
			}
			gotFlat, err := Render([]byte(flat), Options{Width: 24, Height: 20})
			if err != nil {
				t.Fatalf("Render composed matrix: %v", err)
			}
			if !bytes.Equal(gotNested.Pix, gotFlat.Pix) {
				t.Fatal("nested ancestor/element transforms differ from equivalent composed matrix for point/spot Lighting")
			}
		})
	}
}


func TestSVGFilterSpotLightingTransformedAxisAndConeBoundaryMatchEquivalentMatrix(t *testing.T) {
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitive, func(t *testing.T) {
			light := `<feSpotLight x="8" y="8" z="12" pointsAtX="8" pointsAtY="8" pointsAtZ="0" specularExponent="4" limitingConeAngle="12"/>`
			lighting := `<` + primitive + ` in="height-map" surfaceScale="2" lighting-color="#ffffff"`
			if primitive == "feDiffuseLighting" {
				lighting += ` diffuseConstant="1">` + light + `</feDiffuseLighting>`
			} else {
				lighting += ` specularConstant="1" specularExponent="8">` + light + `</feSpecularLighting>`
			}
			filter := `<defs>
				<filter id="spot-cone" filterUnits="userSpaceOnUse" x="0" y="0" width="24" height="20" color-interpolation-filters="sRGB">
					<feFlood flood-color="white" x="0.1" y="0.1" width="0.8" height="0.8" result="height-map"/>
					` + lighting + `
				</filter>
			</defs>`
			nested := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">` + filter + `
				<g transform="matrix(1 0.5 0.75 1 0.5 0.25)">
					<rect x="2" y="2" width="12" height="12" transform="translate(0.5 0.25)" fill="black" filter="url(#spot-cone)"/>
				</g></svg>`
			flat := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">` + filter + `
				<rect x="2" y="2" width="12" height="12" transform="matrix(1 0.5 0.75 1 1.1875 0.75)" fill="black" filter="url(#spot-cone)"/>
			</svg>`
			gotNested, err := Render([]byte(nested), Options{Width: 24, Height: 20})
			if err != nil {
				t.Fatalf("Render nested spotlight transform: %v", err)
			}
			gotFlat, err := Render([]byte(flat), Options{Width: 24, Height: 20})
			if err != nil {
				t.Fatalf("Render equivalent composed spotlight transform: %v", err)
			}
			if !bytes.Equal(gotNested.Pix, gotFlat.Pix) {
				t.Fatal("transformed spotlight axis/cone differs from equivalent device-space light and target coordinates")
			}

			visible := 0
			partial := 0
			for i := 0; i < len(gotNested.Pix); i += 4 {
				r, g, b, a := gotNested.Pix[i], gotNested.Pix[i+1], gotNested.Pix[i+2], gotNested.Pix[i+3]
				if r != 0 || g != 0 || b != 0 || a != 0 {
					visible++
				}
				if primitive == "feDiffuseLighting" && (r > 0 && r < 255 || g > 0 && g < 255 || b > 0 && b < 255) {
					partial++
				}
				if primitive == "feSpecularLighting" && a > 0 && a < 255 {
					partial++
				}
			}
			if visible == 0 {
				t.Fatal("transformed spotlight produced no visible contribution")
			}
			if partial == 0 {
				t.Fatal("narrow transformed spotlight cone produced no partially covered/attenuated pixel")
			}
		})
	}
}
