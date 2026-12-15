package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGFilterDistantLightingNestedRotationAndReflectionMatchComposedMatrix(t *testing.T) {
	cases := []struct {
		name       string
		parent     string
		child      string
		composed   string
	}{
		{
			name:     "reflection-with-shear",
			parent:   "matrix(0 1 1 0 0 0)",
			child:    "matrix(1 0.25 0.5 1 0.5 0.25)",
			composed: "matrix(0.25 1 1 0.5 0.25 0.5)",
		},
		{
			name:     "rotation-with-shear",
			parent:   "matrix(0 1 -1 0 20 0)",
			child:    "matrix(1 0.25 0.5 1 0.5 0.25)",
			composed: "matrix(-0.25 1 -1 0.5 19.75 0.5)",
		},
	}

	for _, tc := range cases {
		for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
			t.Run(tc.name+"/"+primitive, func(t *testing.T) {
				lighting := `<` + primitive + ` in="height-map" surfaceScale="2" lighting-color="#ffffff"`
				if primitive == "feDiffuseLighting" {
					lighting += ` diffuseConstant="1"><feDistantLight azimuth="35" elevation="45"/></feDiffuseLighting>`
				} else {
					lighting += ` specularConstant="1" specularExponent="8"><feDistantLight azimuth="35" elevation="45"/></feSpecularLighting>`
				}
				filter := `<defs>
					<filter id="distant-transform" filterUnits="userSpaceOnUse" x="0" y="0" width="24" height="20" color-interpolation-filters="sRGB">
						<feFlood flood-color="white" x="0.1" y="0.1" width="0.8" height="0.8" result="height-map"/>
						` + lighting + `
					</filter>
				</defs>`
				nested := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">` + filter + `
					<g transform="` + tc.parent + `">
						<rect x="2" y="2" width="12" height="12" transform="` + tc.child + `" fill="black" filter="url(#distant-transform)"/>
					</g></svg>`
				flat := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">` + filter + `
					<rect x="2" y="2" width="12" height="12" transform="` + tc.composed + `" fill="black" filter="url(#distant-transform)"/>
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
					t.Fatal("nested rotation/reflection and shear differ from the equivalent composed matrix for DistantLight")
				}

				visible := 0
				for i := 0; i < len(gotNested.Pix); i += 4 {
					if gotNested.Pix[i] != 0 || gotNested.Pix[i+1] != 0 || gotNested.Pix[i+2] != 0 || gotNested.Pix[i+3] != 0 {
						visible++
					}
				}
				if visible == 0 {
					t.Fatal("transformed DistantLight produced no visible contribution")
				}
			})
		}
	}
}
