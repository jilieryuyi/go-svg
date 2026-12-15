package svg2image

import (
	"bytes"
	"strings"
	"testing"
)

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
