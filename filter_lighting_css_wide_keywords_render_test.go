package svg2image

import (
	"bytes"
	"testing"
)

func renderLightingPropertyFixture(t *testing.T, primitive, lightingColor, style, parentStyle string) []byte {
	t.Helper()
	var lighting string
	switch primitive {
	case "feDiffuseLighting":
		lighting = `<feDiffuseLighting surfaceScale="1" diffuseConstant="1" lighting-color="` + lightingColor + `" style="` + style + `"><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`
	case "feSpecularLighting":
		lighting = `<feSpecularLighting surfaceScale="1" specularConstant="1" specularExponent="1" lighting-color="` + lightingColor + `" style="` + style + `"><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`
	default:
		t.Fatalf("unsupported lighting primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9">
		<defs><filter id="f" style="` + parentStyle + `"><feFlood flood-color="white" result="height"/>` + lighting + `</filter></defs>
		<rect width="9" height="9" fill="black" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 9})
	if err != nil {
		t.Fatalf("Render(%s lighting-color=%q style=%q parentStyle=%q): %v", primitive, lightingColor, style, parentStyle, err)
	}
	p := img.RGBAAt(4, 4)
	return []byte{p.R, p.G, p.B, p.A}
}

func TestSVGFilterLightingColorCSSWideKeywords(t *testing.T) {
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitive, func(t *testing.T) {
			parent := "lighting-color:#12a0e0"
			inherited := renderLightingPropertyFixture(t, primitive, "inherit", "", parent)
			literal := renderLightingPropertyFixture(t, primitive, "#12a0e0", "", "")
			if !bytes.Equal(inherited, literal) {
				t.Fatalf("inherit = %v, parent computed color = %v", inherited, literal)
			}

			for _, keyword := range []string{"initial", "unset"} {
				got := renderLightingPropertyFixture(t, primitive, keyword, "", parent)
				want := renderLightingPropertyFixture(t, primitive, "white", "", "")
				if !bytes.Equal(got, want) {
					t.Errorf("%s = %v, initial white = %v", keyword, got, want)
				}
			}
		})
	}
}

func TestSVGFilterLightingColorStyleOverridesPresentationAttribute(t *testing.T) {
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitive, func(t *testing.T) {
			got := renderLightingPropertyFixture(t, primitive, "#ff0000", "lighting-color:#12a0e0", "")
			want := renderLightingPropertyFixture(t, primitive, "#12a0e0", "", "")
			if !bytes.Equal(got, want) {
				t.Fatalf("style declaration did not override presentation attribute: got %v, want %v", got, want)
			}
		})
	}
}

func TestSVGFilterLightingColorAcceptsCSSColorFunction(t *testing.T) {
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		t.Run(primitive, func(t *testing.T) {
			got := renderLightingPropertyFixture(t, primitive, "color(srgb 1 0 0)", "", "")
			want := renderLightingPropertyFixture(t, primitive, "#ff0000", "", "")
			if !bytes.Equal(got, want) {
				t.Fatalf("color(srgb 1 0 0) = %v, literal red = %v", got, want)
			}
		})
	}
}

func TestSVGFilterLightingAcceptsLabColorFunctions(t *testing.T) {
	for _, primitive := range []string{"feDiffuseLighting", "feSpecularLighting"} {
		for _, input := range []string{"lab(100% 0 0)", "lch(100% 0 120)", "oklab(1 0 0)", "oklch(100% 0 240)"} {
			got := renderLightingPropertyFixture(t, primitive, input, "", "")
			want := renderLightingPropertyFixture(t, primitive, "#ffffff", "", "")
			if !bytes.Equal(got, want) { t.Errorf("%s %s = %v, white = %v", primitive, input, got, want) }
		}
	}
}
