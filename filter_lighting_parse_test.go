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


func TestParseSVGFilterLightingAppliesNormativeDefaults(t *testing.T) {
	tests := []struct {
		name string
		primitive *svgNode
		wantKind string
		wantValues map[string]float64
	}{
		{
			name: "diffuse distant light",
			primitive: lightingNode("feDiffuseLighting", nil, lightingNode("feDistantLight", nil)),
			wantKind: "feDistantLight",
			wantValues: map[string]float64{"azimuth": 0, "elevation": 0},
		},
		{
			name: "diffuse point light",
			primitive: lightingNode("feDiffuseLighting", nil, lightingNode("fePointLight", nil)),
			wantKind: "fePointLight",
			wantValues: map[string]float64{"x": 0, "y": 0, "z": 0},
		},
		{
			name: "specular spot light",
			primitive: lightingNode("feSpecularLighting", nil, lightingNode("feSpotLight", nil)),
			wantKind: "feSpotLight",
			wantValues: map[string]float64{
				"x": 0, "y": 0, "z": 0,
				"pointsAtX": 0, "pointsAtY": 0, "pointsAtZ": 0,
				"specularExponent": 1,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSVGFilterLighting(tc.primitive)
			if err != nil {
				t.Fatalf("parseSVGFilterLighting: %v", err)
			}
			if got.surfaceScale != 1 {
				t.Errorf("surfaceScale = %v, want default 1", got.surfaceScale)
			}
			if got.kernelUnitX != 1 || got.kernelUnitY != 1 {
				t.Errorf("kernelUnitLength defaults = (%v,%v), want (1,1)", got.kernelUnitX, got.kernelUnitY)
			}
			if got.lightingColor != "white" {
				t.Errorf("lighting-color default = %q, want white", got.lightingColor)
			}
			if got.light.kind != tc.wantKind {
				t.Fatalf("light kind = %q, want %q", got.light.kind, tc.wantKind)
			}
			for key, want := range tc.wantValues {
				if value, ok := got.light.values[key]; !ok || value != want {
					t.Errorf("light %s = %v (present %v), want %v", key, value, ok, want)
				}
			}
			if _, exists := got.light.values["limitingConeAngle"]; exists {
				t.Error("omitted limitingConeAngle must remain absent, not become an explicit zero-degree cone")
			}
			if tc.primitive.name == "feDiffuseLighting" {
				if got.diffuseConstant != 1 {
					t.Errorf("diffuseConstant default = %v, want 1", got.diffuseConstant)
				}
			}
			if tc.wantKind == "feSpecularLighting" {
				if got.specularConstant != 1 || got.specularExponent != 1 {
					t.Errorf("specular defaults = constant %v, exponent %v; want (1,1)", got.specularConstant, got.specularExponent)
				}
			}
		})
	}
}


func TestParseSVGFilterLightingDistinguishesOmittedAndZeroLimitingCone(t *testing.T) {
	parse := func(attrs map[string]string) svgFilterLightingParameters {
		t.Helper()
		got, err := parseSVGFilterLighting(lightingNode("feDiffuseLighting", nil,
			lightingNode("feSpotLight", attrs)))
		if err != nil {
			t.Fatalf("parseSVGFilterLighting(%v): %v", attrs, err)
		}
		return got
	}

	omitted := parse(nil)
	if _, exists := omitted.light.values["limitingConeAngle"]; exists {
		t.Fatal("omitted limitingConeAngle must not create a limiting cone")
	}

	explicitZero := parse(map[string]string{"limitingConeAngle": "0"})
	if angle, exists := explicitZero.light.values["limitingConeAngle"]; !exists || angle != 0 {
		t.Fatalf("explicit limitingConeAngle=0 stored as (%v, present %v), want (0, true)", angle, exists)
	}

	explicitMaximum := parse(map[string]string{"limitingConeAngle": "180"})
	if angle, exists := explicitMaximum.light.values["limitingConeAngle"]; !exists || angle != 180 {
		t.Fatalf("explicit limitingConeAngle=180 stored as (%v, present %v), want (180, true)", angle, exists)
	}
}


func TestParseSVGFilterLightingExpandsKernelUnitLengthComponents(t *testing.T) {
	tests := []struct {
		name string
		raw string
		wantX, wantY float64
	}{
		{name: "single value expands to both axes", raw: "1.25", wantX: 1.25, wantY: 1.25},
		{name: "comma-separated anisotropic values", raw: "0.5, 2.75", wantX: 0.5, wantY: 2.75},
		{name: "whitespace-separated anisotropic values", raw: "0.75 3.5", wantX: 0.75, wantY: 3.5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSVGFilterLighting(lightingNode("feDiffuseLighting",
				map[string]string{"kernelUnitLength": tc.raw},
				lightingNode("feDistantLight", nil)))
			if err != nil {
				t.Fatalf("parseSVGFilterLighting: %v", err)
			}
			if got.kernelUnitX != tc.wantX || got.kernelUnitY != tc.wantY {
				t.Fatalf("kernelUnitLength = (%v,%v), want (%v,%v)", got.kernelUnitX, got.kernelUnitY, tc.wantX, tc.wantY)
			}
		})
	}
}


func TestParseSVGFilterDistantLightAcceptsAzimuthWrapAndElevationEndpoints(t *testing.T) {
	tests := []struct {
		name string
		azimuth, elevation string
		wantAzimuth, wantElevation float64
	}{
		{name: "negative multi-turn azimuth and lower elevation endpoint", azimuth: "-720", elevation: "-90", wantAzimuth: -720, wantElevation: -90},
		{name: "wrapped azimuth and upper elevation endpoint", azimuth: "450", elevation: "90", wantAzimuth: 450, wantElevation: 90},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSVGFilterLighting(lightingNode("feDiffuseLighting", nil,
				lightingNode("feDistantLight", map[string]string{
					"azimuth": tc.azimuth, "elevation": tc.elevation,
				})))
			if err != nil {
				t.Fatalf("parseSVGFilterLighting: %v", err)
			}
			if got.light.values["azimuth"] != tc.wantAzimuth || got.light.values["elevation"] != tc.wantElevation {
				t.Fatalf("DistantLight angles = (%v,%v), want (%v,%v)",
					got.light.values["azimuth"], got.light.values["elevation"], tc.wantAzimuth, tc.wantElevation)
			}
		})
	}
}


func TestParseSVGFilterLightingAcceptsInertAnimationChildrenOnLightSource(t *testing.T) {
	for _, name := range []string{"feDistantLight", "fePointLight", "feSpotLight"} {
		t.Run(name, func(t *testing.T) {
			light := lightingNode(name, nil,
				lightingNode("title", nil),
				lightingNode("animate", map[string]string{"attributeName": "x"}),
				lightingNode("script", nil),
				lightingNode("set", map[string]string{"attributeName": "y"}))
			primitive := lightingNode("feDiffuseLighting", nil, light)
			if _, err := parseSVGFilterLighting(primitive); err != nil {
				t.Fatalf("expected permitted inert light-source children: %v", err)
			}
		})
	}
}

func TestParseSVGFilterLightingRejectsUnsupportedLightSourceChild(t *testing.T) {
	primitive := lightingNode("feDiffuseLighting", nil,
		lightingNode("fePointLight", nil, lightingNode("feOffset", nil)))
	if _, err := parseSVGFilterLighting(primitive); err == nil {
		t.Fatal("expected unsupported light-source child to be rejected")
	}
}

func TestParseSVGFilterLightingRejectsAnimationDirectlyOnPrimitive(t *testing.T) {
	primitive := lightingNode("feDiffuseLighting", nil,
		lightingNode("animate", nil),
		lightingNode("fePointLight", nil))
	if _, err := parseSVGFilterLighting(primitive); err == nil {
		t.Fatal("expected animation directly inside lighting primitive to be rejected")
	}
}
