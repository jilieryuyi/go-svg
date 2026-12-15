package svg2image

import (
	"strings"
	"testing"
)

func lightingNode(name string, attrs map[string]string, children ...*svgNode) *svgNode {
	if attrs == nil { attrs = map[string]string{} }
	return &svgNode{name: name, attrs: attrs, children: children}
}

func TestParseSVGFilterLightingDefaultsAndLightSources(t *testing.T) {
	tests := []struct {
		name string
		primitive *svgNode
		wantKind string
	}{
		{
			name: "diffuse distant light",
			primitive: lightingNode("feDiffuseLighting", nil,
				lightingNode("metadata", nil, lightingNode("rdf:RDF", nil, lightingNode("rdf:Description", nil))),
				lightingNode("feDistantLight", nil)),
			wantKind: "feDistantLight",
		},
		{
			name: "diffuse point light",
			primitive: lightingNode("feDiffuseLighting", map[string]string{"surfaceScale":"2.5", "diffuseConstant":"0.8", "kernelUnitLength":"2 3"},
				lightingNode("fePointLight", map[string]string{"x":"10", "y":"20", "z":"30"})),
			wantKind: "fePointLight",
		},
		{
			name: "specular spot light",
			primitive: lightingNode("feSpecularLighting", map[string]string{"specularConstant":"0.7", "specularExponent":"24", "lighting-color":"#abcdef"},
				lightingNode("title", nil), lightingNode("feSpotLight", map[string]string{"x":"1", "y":"2", "z":"3", "pointsAtX":"4", "pointsAtY":"5", "pointsAtZ":"6", "specularExponent":"8", "limitingConeAngle":"45"})),
			wantKind: "feSpotLight",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseSVGFilterLighting(test.primitive)
			if err != nil { t.Fatal(err) }
			if got.light.kind != test.wantKind { t.Fatalf("light kind = %q, want %q", got.light.kind, test.wantKind) }
			if got.lightingColor == "" { t.Fatal("lighting-color default was not populated") }
		})
	}
}

func TestParseSVGFilterLightingRejectsInvalidContent(t *testing.T) {
	tests := []struct {
		name string
		primitive *svgNode
		want string
	}{
		{"missing light", lightingNode("feDiffuseLighting", nil), "requires exactly one"},
		{"duplicate lights", lightingNode("feDiffuseLighting", nil, lightingNode("fePointLight", nil), lightingNode("feDistantLight", nil)), "exactly one"},
		{"unknown child", lightingNode("feDiffuseLighting", nil, lightingNode("feUnknownLight", nil)), "lighting child"},
		{"nested light child", lightingNode("feDiffuseLighting", nil, lightingNode("fePointLight", nil, lightingNode("g", nil))), "must not contain child"},
		{"negative surface scale", lightingNode("feDiffuseLighting", map[string]string{"surfaceScale":"-1"}, lightingNode("fePointLight", nil)), "surfaceScale"},
		{"negative diffuse constant", lightingNode("feDiffuseLighting", map[string]string{"diffuseConstant":"-0.1"}, lightingNode("fePointLight", nil)), "diffuseConstant"},
		{"specular exponent too high", lightingNode("feSpecularLighting", map[string]string{"specularExponent":"129"}, lightingNode("fePointLight", nil)), "specularExponent"},
		{"zero kernel unit", lightingNode("feDiffuseLighting", map[string]string{"kernelUnitLength":"0"}, lightingNode("fePointLight", nil)), "kernelUnitLength"},
		{"invalid lighting color", lightingNode("feDiffuseLighting", map[string]string{"lighting-color":"not-a-color"}, lightingNode("fePointLight", nil)), "lighting-color"},
		{"distant elevation range", lightingNode("feDiffuseLighting", nil, lightingNode("feDistantLight", map[string]string{"elevation":"91"})), "elevation"},
		{"spot exponent range", lightingNode("feSpecularLighting", nil, lightingNode("feSpotLight", map[string]string{"specularExponent":"0"})), "specularExponent"},
		{"spot cone range", lightingNode("feDiffuseLighting", nil, lightingNode("feSpotLight", map[string]string{"limitingConeAngle":"181"})), "limitingConeAngle"},
		{"non-finite coordinate", lightingNode("feDiffuseLighting", nil, lightingNode("fePointLight", map[string]string{"x":"NaN"})), "invalid SVG"},
		{"non-SVG hexadecimal number", lightingNode("feDiffuseLighting", nil, lightingNode("fePointLight", map[string]string{"x":"0x1p2"})), "invalid SVG"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := parseSVGFilterLighting(test.primitive)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("parseSVGFilterLighting error = %v, want substring %q", err, test.want)
			}
		})
	}
}

func TestParseSVGFilterLightingRequiresLightingPrimitive(t *testing.T) {
	if _, err := parseSVGFilterLighting(lightingNode("feOffset", nil)); err == nil {
		t.Fatal("expected non-lighting primitive to be rejected")
	}
}

 
func TestParseSVGFilterLightingAcceptsWideSpotCone(t *testing.T) {
	got, err := parseSVGFilterLighting(lightingNode("feDiffuseLighting", nil,
		lightingNode("feSpotLight", map[string]string{"limitingConeAngle": "120"})))
	if err != nil {
		t.Fatal(err)
	}
	if angle := got.light.values["limitingConeAngle"]; angle != 120 {
		t.Fatalf("limitingConeAngle = %v, want 120", angle)
	}
}
