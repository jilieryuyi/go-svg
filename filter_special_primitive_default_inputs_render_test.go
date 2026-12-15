package svg2image

import (
	"bytes"
	"testing"
)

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
