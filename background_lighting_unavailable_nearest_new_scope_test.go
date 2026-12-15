package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

// Lighting must observe the nearest new Background scope, even when that
// scope's explicit region is empty. It must not fall through to an available
// ancestor backdrop while evaluating an feImage-referenced target.
func TestNestedFeImageLightingDoesNotFallBackPastUnavailableNearestNewScope(t *testing.T) {
	for _, primitive := range []struct {
		name string
		markup string
	}{
		{
			name: "diffuse",
			markup: `<feDiffuseLighting in="BackgroundAlpha" surfaceScale="1" diffuseConstant="1" lighting-color="white"><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`,
		},
		{
			name: "specular",
			markup: `<feSpecularLighting in="BackgroundAlpha" surfaceScale="1" specularConstant="1" specularExponent="4" lighting-color="white"><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`,
		},
	} {
		t.Run(primitive.name, func(t *testing.T) {
			render := func(t *testing.T, filterReferencedTarget bool) *image.RGBA {
				t.Helper()
				innerFilter, innerFilterRef := "", ""
				if filterReferencedTarget {
					innerFilter = `<filter id="inner-lighting">
						` + primitive.markup + `
						<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in" result="image-read"/>
						<feComposite in="image-read" in2="BackgroundAlpha" operator="in"/>
					</filter>`
					innerFilterRef = `filter="url(#inner-lighting)"`
				}
				svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
					<defs>
						` + innerFilter + `
						<filter id="outer-feimage"><feImage href="#nested-target" x="0" y="0" width="2" height="1"/></filter>
						<rect id="nested-target" width="2" height="1" fill="lime" ` + innerFilterRef + `/>
					</defs>
					<g enable-background="new">
						<rect width="2" height="1" fill="red"/>
						<g enable-background="new 0 0 0 1">
							<rect width="2" height="1" fill="blue" filter="url(#outer-feimage)"/>
						</g>
					</g>
				</svg>`
				dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
				if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
					t.Fatalf("render nested feImage %s Lighting fixture (referenced filter=%t): %v", primitive.name, filterReferencedTarget, err)
				}
				return dst
			}

			withLighting := render(t, true)
			withoutLighting := render(t, false)
			for x := 0; x < 2; x++ {
				if got, want := withLighting.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
					t.Errorf("pixel (%d,0) with nested %s backdrop reads = %#v, want untouched outer red %#v", x, primitive.name, got, want)
				}
				if got := withoutLighting.RGBAAt(x, 0); got == (color.RGBA{R: 255, A: 255}) {
					t.Errorf("pixel (%d,0) without nested target filter = %#v, want visible referenced lime image", x, got)
				}
			}
		})
	}
}
