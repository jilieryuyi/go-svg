package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGFilterLightingComposedTransformsMatchEquivalentMatrix(t *testing.T) {
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitiveTag, func(t *testing.T) {
			lightingAttrs := `surfaceScale="1" lighting-color="#ffffff"`
			if primitiveTag == "feDiffuseLighting" {
				lightingAttrs += ` diffuseConstant="1"`
			} else {
				lightingAttrs += ` specularConstant="1" specularExponent="1"`
			}
			filter := `<defs>
				<filter id="composed-light-input" filterUnits="userSpaceOnUse" x="0" y="0" width="20" height="16" primitiveUnits="objectBoundingBox" color-interpolation-filters="sRGB">
					<feFlood flood-color="white" x="0.25" y="0.25" width="0.5" height="0.5" result="height-map"/>
					<PRIMITIVE in="height-map" ` + lightingAttrs + `><feDistantLight azimuth="0" elevation="90"/></PRIMITIVE>
				</filter>
			</defs>`
			nested := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">` + filter + `
				<g transform="matrix(1 0.5 0.75 1 0.5 0.25)">
					<rect x="2" y="2" width="8" height="8" transform="translate(0.5 0.25)" fill="black" filter="url(#composed-light-input)"/>
				</g></svg>`
			flat := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">` + filter + `
				<rect x="2" y="2" width="8" height="8" transform="matrix(1 0.5 0.75 1 1.1875 0.75)" fill="black" filter="url(#composed-light-input)"/>
			</svg>`
			nested = bytes.ReplaceAll([]byte(nested), []byte("PRIMITIVE"), []byte(primitiveTag))
			flat = bytes.ReplaceAll([]byte(flat), []byte("PRIMITIVE"), []byte(primitiveTag))
			gotNested, err := Render(nested, Options{Width: 20, Height: 16})
			if err != nil {
				t.Fatalf("Render nested transform form: %v", err)
			}
			gotFlat, err := Render(flat, Options{Width: 20, Height: 16})
			if err != nil {
				t.Fatalf("Render equivalent matrix form: %v", err)
			}
			if !bytes.Equal(gotNested.Pix, gotFlat.Pix) {
				t.Errorf("nested ancestor/element transforms differ from equivalent composed matrix")
			}
		})
	}
}
