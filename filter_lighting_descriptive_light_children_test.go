package svg2image

import (
	"bytes"
	"testing"
)

func TestParseSVGFilterLightingAllowsDescriptiveChildrenInsideLightSource(t *testing.T) {
	for _, kind := range []string{"feDistantLight", "fePointLight", "feSpotLight"} {
		t.Run(kind, func(t *testing.T) {
			light := lightingNode(kind, nil,
				lightingNode("title", nil),
				lightingNode("desc", nil),
				lightingNode("metadata", nil, lightingNode("rdf:RDF", nil, lightingNode("rdf:Description", nil))),
			)
			primitive := lightingNode("feDiffuseLighting", nil, light)
			got, err := parseSVGFilterLighting(primitive)
			if err != nil {
				t.Fatalf("parse descriptive light source children: %v", err)
			}
			if got.light.kind != kind {
				t.Fatalf("light kind = %q, want %q", got.light.kind, kind)
			}
		})
	}
}

func TestParseSVGFilterLightingStillRejectsDynamicLightSourceChildren(t *testing.T) {
	primitive := lightingNode("feDiffuseLighting", nil,
		lightingNode("fePointLight", nil, lightingNode("animate", nil)),
	)
	if _, err := parseSVGFilterLighting(primitive); err == nil {
		t.Fatal("expected dynamic light-source child to remain unsupported")
	}
}

func TestSVGFilterLightingDescriptiveLightSourceChildrenPreservePixels(t *testing.T) {
	render := func(lightChildren string) []byte {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" width="12" height="12">
			<defs><filter id="f" x="0" y="0" width="100%" height="100%">
				<feDiffuseLighting surfaceScale="2" diffuseConstant="1">` + lightChildren + `</feDiffuseLighting>
			</filter></defs>
			<rect width="12" height="12" fill="white" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 12, 12
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", lightChildren, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	plain := render(`<fePointLight x="6" y="6" z="12"/>`)
	descriptive := render(`<fePointLight x="6" y="6" z="12"><title>Point light</title><desc>Lighting source</desc><metadata><rdf:RDF><rdf:Description/></rdf:RDF></metadata></fePointLight>`)
	if !bytes.Equal(plain, descriptive) {
		t.Fatal("descriptive light-source children changed rendered pixels")
	}
}
