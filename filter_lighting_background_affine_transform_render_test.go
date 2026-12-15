package svg2image

import (
	"bytes"
	"strings"
	"testing"
)

// The enable-background rectangle is expressed in the transformed group's
// user coordinate system. Compare it with an equivalent local filter region;
// the group transform must affect both identically.
func TestSVGLightingBackgroundInputsHonorAffineTransformedEnableBackgroundRegion(t *testing.T) {
	transforms := []struct {
		name string
		value string
	}{
		{name: "translate", value: "translate(1.25 0.5)"},
		{name: "non-uniform-scale", value: "scale(0.75 1.25)"},
		{name: "rotate", value: "rotate(12 2 2)"},
		{name: "shear-and-translate", value: "matrix(0.9 0.2 -0.15 1.1 1.25 0.5)"},
	}
	for _, transform := range transforms {
		for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
			for _, backdropInput := range []string{"BackgroundImage", "BackgroundAlpha"} {
				t.Run(transform.name+"/"+primitiveTag+"/"+backdropInput, func(t *testing.T) {
					lightingAttrs := `surfaceScale="2" lighting-color="#e0b080"`
					if primitiveTag == "feDiffuseLighting" {
						lightingAttrs += ` diffuseConstant="1"`
					} else {
						lightingAttrs += ` specularConstant="1" specularExponent="6"`
					}
					render := func(useBackdrop bool) []byte {
						t.Helper()
						heightSource := `<feFlood flood-color="white" flood-opacity="0.5" x="-1.5" y="0.5" width="5.25" height="3.5" result="height-map"/>`
						scope := ""
						if useBackdrop {
							heightSource = `<feComposite in="` + backdropInput + `" in2="SourceGraphic" operator="in" result="height-map"/>`
							scope = `<g transform="` + transform.value + `" enable-background="new -1.5 0.5 5.25 3.5"><rect width="6" height="4" fill="#804020" opacity="0.5"/>`
						} else {
							scope = `<g transform="` + transform.value + `">`
						}
						filter := `<filter id="lighting" filterUnits="userSpaceOnUse" x="-2" y="0" width="7" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">` + heightSource + `
							<PRIMITIVE in="height-map" x="-2" y="0" width="7" height="5" ` + lightingAttrs + `><feDistantLight azimuth="25" elevation="40"/></PRIMITIVE>
						</filter>`
						svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7"><defs>` + filter + `</defs>` + scope + `
							<rect width="6" height="4" fill="#204060" filter="url(#lighting)"/>
						</g></svg>`
						svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
						img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
						if err != nil {
							t.Fatalf("Render affine-transformed enable-background Lighting fixture (backdrop=%t): %v", useBackdrop, err)
						}
						return append([]byte(nil), img.Pix...)
					}
					if got, want := render(true), render(false); !bytes.Equal(got, want) {
						t.Fatalf("Lighting from %s differs from equivalent transformed local height map", backdropInput)
					}
				})
			}
		}
	}
}
