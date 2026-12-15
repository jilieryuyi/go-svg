package svg2image

import (
	"bytes"
	"strings"
	"testing"
)

// SVG transform lists are order-sensitive. The list and matrix fixtures below
// encode the same affine transforms; nested groups additionally verify that
// the enable-background owner inherits the complete ancestor transform.
func TestSVGLightingBackgroundTransformListOrderAndNestedScopeComposition(t *testing.T) {
	cases := []struct {
		name string
		group string
	}{
		{
			name: "translate-then-scale",
			group: `<g transform="translate(1 0) scale(0.75 1.25)" enable-background="new -1.5 0.5 5.25 3.5">`,
		},
		{
			name: "scale-then-translate",
			group: `<g transform="scale(0.75 1.25) translate(1 0)" enable-background="new -1.5 0.5 5.25 3.5">`,
		},
	}
	matrixGroups := []string{
		`<g transform="matrix(0.75 0 0 1.25 1 0)" enable-background="new -1.5 0.5 5.25 3.5">`,
		`<g transform="matrix(0.75 0 0 1.25 0.75 0)" enable-background="new -1.5 0.5 5.25 3.5">`,
	}
	for i, tc := range cases {
		for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
			for _, backdropInput := range []string{"BackgroundImage", "BackgroundAlpha"} {
				t.Run(tc.name+"/"+primitiveTag+"/"+backdropInput, func(t *testing.T) {
					render := func(group, nestedPrefix, nestedSuffix string) []byte {
						t.Helper()
						lightingAttrs := `surfaceScale="2" lighting-color="#e0b080"`
						if primitiveTag == "feDiffuseLighting" {
							lightingAttrs += ` diffuseConstant="1"`
						} else {
							lightingAttrs += ` specularConstant="1" specularExponent="6"`
						}
						filter := `<filter id="lighting" filterUnits="userSpaceOnUse" x="-2" y="0" width="7" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
							<feComposite in="` + backdropInput + `" in2="SourceGraphic" operator="in" result="height-map"/>
							<PRIMITIVE in="height-map" x="-2" y="0" width="7" height="5" ` + lightingAttrs + `><feDistantLight azimuth="25" elevation="40"/></PRIMITIVE>
						</filter>`
						svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7"><defs>` + filter + `</defs>` + nestedPrefix + group + `
							<rect width="6" height="4" fill="#804020" opacity="0.5"/>
							<rect width="6" height="4" fill="#204060" filter="url(#lighting)"/>
						` + nestedSuffix + `</g></svg>`
						svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
						img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
						if err != nil {
							t.Fatalf("Render transform-list Lighting fixture: %v", err)
						}
						return append([]byte(nil), img.Pix...)
					}
					got := render(tc.group, "", "")
					want := render(matrixGroups[i], "", "")
					if !bytes.Equal(got, want) {
						t.Fatalf("transform list output differs from its equivalent affine matrix for %s", backdropInput)
					}
				})
			}
		}
	}

	// The nested transform product translate(1,0) * scale(0.75,1.25)
	// is matrix(0.75,0,0,1.25,1,0) under SVG's transform-list rules.
	for _, primitiveTag := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, backdropInput := range []string{"BackgroundImage", "BackgroundAlpha"} {
			t.Run("nested-scope/"+primitiveTag+"/"+backdropInput, func(t *testing.T) {
				render := func(nested bool) []byte {
					t.Helper()
					lightingAttrs := `surfaceScale="2" lighting-color="#e0b080"`
					if primitiveTag == "feDiffuseLighting" {
						lightingAttrs += ` diffuseConstant="1"`
					} else {
						lightingAttrs += ` specularConstant="1" specularExponent="6"`
					}
					filter := `<filter id="lighting" filterUnits="userSpaceOnUse" x="-2" y="0" width="7" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feComposite in="` + backdropInput + `" in2="SourceGraphic" operator="in" result="height-map"/>
						<PRIMITIVE in="height-map" x="-2" y="0" width="7" height="5" ` + lightingAttrs + `><feDistantLight azimuth="25" elevation="40"/></PRIMITIVE>
					</filter>`
					prefix, group, suffix := "", "", ""
					if nested {
						prefix = `<g transform="translate(1 0)">`
						group = `<g transform="scale(0.75 1.25)" enable-background="new -1.5 0.5 5.25 3.5">`
						suffix = `</g>`
					} else {
						group = `<g transform="matrix(0.75 0 0 1.25 1 0)" enable-background="new -1.5 0.5 5.25 3.5">`
					}
					svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7"><defs>` + filter + `</defs>` + prefix + group + `
						<rect width="6" height="4" fill="#804020" opacity="0.5"/>
						<rect width="6" height="4" fill="#204060" filter="url(#lighting)"/>
					</g>` + suffix + `</svg>`
					svg = strings.ReplaceAll(svg, "PRIMITIVE", primitiveTag)
					img, err := Render([]byte(svg), Options{Width: 8, Height: 7})
					if err != nil {
						t.Fatalf("Render nested transformed Lighting scope: %v", err)
					}
					return append([]byte(nil), img.Pix...)
				}
				if got, want := render(true), render(false); !bytes.Equal(got, want) {
					t.Fatalf("nested transformed enable-background scope differs from equivalent flattened matrix for %s", backdropInput)
				}
			})
		}
	}
}
