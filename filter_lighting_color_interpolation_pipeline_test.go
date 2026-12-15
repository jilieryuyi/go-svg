package svg2image

import (
	"bytes"
	"testing"
)

func renderLightingColorInterpolationFixture(t *testing.T, primitive, filterAttrs, primitiveAttrs string) []byte {
	return renderLightingColorInterpolationFixtureWithColor(t, primitive, filterAttrs, primitiveAttrs, "#808080")
}

func renderLightingColorInterpolationFixtureWithColor(t *testing.T, primitive, filterAttrs, primitiveAttrs, lightingColor string) []byte {
	t.Helper()
	lighting := ""
	switch primitive {
	case "feDiffuseLighting":
		lighting = `<feDiffuseLighting surfaceScale="1" diffuseConstant="0.5" lighting-color="` + lightingColor + `" ` + primitiveAttrs + `><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`
	case "feSpecularLighting":
		lighting = `<feSpecularLighting surfaceScale="1" specularConstant="0.5" specularExponent="1" lighting-color="` + lightingColor + `" ` + primitiveAttrs + `><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`
	default:
		t.Fatalf("unsupported lighting fixture %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9">
		<defs><filter id="f" ` + filterAttrs + `>` + lighting + `</filter></defs>
		<rect x="1" y="1" width="7" height="7" fill="#204060" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 9, 9
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(%s, filterAttrs=%q, primitiveAttrs=%q): %v", primitive, filterAttrs, primitiveAttrs, err)
	}
	pixel := img.RGBAAt(4, 4)
	return []byte{pixel.R, pixel.G, pixel.B, pixel.A}
}

func TestSVGFilterDiffuseLightingColorInterpolationPipeline(t *testing.T) {
	defaultResult := renderLightingColorInterpolationFixture(t, "feDiffuseLighting", "", "")
	explicitLinear := renderLightingColorInterpolationFixture(t, "feDiffuseLighting", `color-interpolation-filters="linearRGB"`, "")
	explicitSRGB := renderLightingColorInterpolationFixture(t, "feDiffuseLighting", `color-interpolation-filters="sRGB"`, "")
	primitiveOverride := renderLightingColorInterpolationFixture(t, "feDiffuseLighting", `color-interpolation-filters="sRGB"`, `color-interpolation-filters="linearRGB"`)

	if !bytes.Equal(defaultResult, explicitLinear) {
		t.Fatalf("feDiffuseLighting default = %v, explicit linearRGB = %v", defaultResult, explicitLinear)
	}
	if !bytes.Equal(defaultResult, primitiveOverride) {
		t.Fatalf("feDiffuseLighting primitive linearRGB override = %v, default = %v", primitiveOverride, defaultResult)
	}
	if bytes.Equal(defaultResult, explicitSRGB) {
		t.Fatalf("feDiffuseLighting sRGB output %v must differ from default linearRGB %v", explicitSRGB, defaultResult)
	}
	if defaultResult[3] != 255 || explicitSRGB[3] != 255 {
		t.Fatalf("diffuse lighting must produce opaque pixels: default=%v sRGB=%v", defaultResult, explicitSRGB)
	}
	if defaultResult[0] < 90 || defaultResult[0] > 96 || explicitSRGB[0] < 63 || explicitSRGB[0] > 65 {
		t.Fatalf("unexpected diffuse lighting transfer results: linearRGB=%v sRGB=%v", defaultResult, explicitSRGB)
	}
}

func TestSVGFilterSpecularLightingColorInterpolationPipeline(t *testing.T) {
	defaultResult := renderLightingColorInterpolationFixture(t, "feSpecularLighting", "", "")
	explicitLinear := renderLightingColorInterpolationFixture(t, "feSpecularLighting", `color-interpolation-filters="linearRGB"`, "")
	explicitSRGB := renderLightingColorInterpolationFixture(t, "feSpecularLighting", `color-interpolation-filters="sRGB"`, "")
	primitiveOverride := renderLightingColorInterpolationFixture(t, "feSpecularLighting", `color-interpolation-filters="sRGB"`, `color-interpolation-filters="linearRGB"`)

	if !bytes.Equal(defaultResult, explicitLinear) {
		t.Fatalf("feSpecularLighting default = %v, explicit linearRGB = %v", defaultResult, explicitLinear)
	}
	if !bytes.Equal(defaultResult, primitiveOverride) {
		t.Fatalf("feSpecularLighting primitive linearRGB override = %v, default = %v", primitiveOverride, defaultResult)
	}
	if bytes.Equal(defaultResult, explicitSRGB) {
		t.Fatalf("feSpecularLighting sRGB output %v must differ from default linearRGB %v", explicitSRGB, defaultResult)
	}
	if defaultResult[3] == 0 || explicitSRGB[3] == 0 {
		t.Fatalf("specular lighting should produce a visible highlight: linearRGB=%v sRGB=%v", defaultResult, explicitSRGB)
	}
	if defaultResult[0] <= explicitSRGB[0] {
		t.Fatalf("linearRGB specular output should be brighter: linearRGB=%v sRGB=%v", defaultResult, explicitSRGB)
	}
}

func TestSVGFilterLightingColorInterpolationPreservesColoredChannelRatios(t *testing.T) {
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitive, func(t *testing.T) {
			linear := renderLightingColorInterpolationFixtureWithColor(t, primitive, `color-interpolation-filters="linearRGB"`, "", "#804020")
			srgb := renderLightingColorInterpolationFixtureWithColor(t, primitive, `color-interpolation-filters="sRGB"`, "", "#804020")
			if len(linear) != 4 || len(srgb) != 4 {
				t.Fatalf("unexpected pixel sizes: linear=%v sRGB=%v", linear, srgb)
			}
			// A flat, front-facing height field gives equal scalar lighting
			// intensity to each channel. The selected color space changes the
			// transfer curve, but must not collapse the authored RGB ratios.
			for name, pixel := range map[string][]byte{"linearRGB": linear, "sRGB": srgb} {
				if pixel[0] == 0 || pixel[1] == 0 || pixel[2] == 0 {
					t.Fatalf("%s colored lighting pixel has a zero channel: %v", name, pixel)
				}
				if !(pixel[0] > pixel[1] && pixel[1] > pixel[2]) {
					t.Fatalf("%s colored lighting channels lost #804020 ordering: %v", name, pixel)
				}
			}
			if primitive == "feDiffuseLighting" {
				if linear[3] != 255 || srgb[3] != 255 {
					t.Fatalf("diffuse lighting must remain opaque: linear=%v sRGB=%v", linear, srgb)
				}
			} else {
				if linear[3] <= linear[0] || srgb[3] <= srgb[0] {
					t.Fatalf("specular alpha must be the maximum straight channel and exceed premultiplied red: linear=%v sRGB=%v", linear, srgb)
				}
			}
		})
	}
}
