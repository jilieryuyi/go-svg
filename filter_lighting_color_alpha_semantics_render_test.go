package svg2image

import (
	"bytes"
	"testing"
)

func renderLightingAlphaFixture(t *testing.T, primitive, lightingColor string) []byte {
	t.Helper()
	var lighting string
	switch primitive {
	case "feDiffuseLighting":
		lighting = `<feDiffuseLighting surfaceScale="1" diffuseConstant="0.5" lighting-color="` + lightingColor + `"><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`
	case "feSpecularLighting":
		lighting = `<feSpecularLighting surfaceScale="1" specularConstant="0.5" specularExponent="1" lighting-color="` + lightingColor + `"><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`
	default:
		t.Fatalf("unsupported lighting primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9">
		<defs><filter id="f"><feFlood flood-color="white" result="height"/>` + lighting + `</filter></defs>
		<rect width="9" height="9" fill="black" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 9})
	if err != nil {
		t.Fatalf("Render(%s lighting-color=%q): %v", primitive, lightingColor, err)
	}
	p := img.RGBAAt(4, 4)
	return []byte{p.R, p.G, p.B, p.A}
}

func TestSVGFilterDiffuseLightingIgnoresLightingColorAlpha(t *testing.T) {
	opaque := renderLightingAlphaFixture(t, "feDiffuseLighting", "#ff8040")
	translucent := renderLightingAlphaFixture(t, "feDiffuseLighting", "#ff804080")
	if !bytes.Equal(opaque, translucent) {
		t.Fatalf("feDiffuseLighting must use lighting-color RGB while retaining opaque output: opaque=%v translucent=%v", opaque, translucent)
	}
	if opaque[3] != 255 {
		t.Fatalf("feDiffuseLighting alpha = %d, want opaque 255", opaque[3])
	}
}

func TestSVGFilterSpecularLightingIgnoresLightingColorAlpha(t *testing.T) {
	opaque := renderLightingAlphaFixture(t, "feSpecularLighting", "#ff8040")
	translucent := renderLightingAlphaFixture(t, "feSpecularLighting", "#ff804080")
	if !bytes.Equal(opaque, translucent) {
		t.Fatalf("feSpecularLighting must derive output alpha from maximum specular RGB, not lighting-color alpha: opaque=%v translucent=%v", opaque, translucent)
	}
	if opaque[3] != opaque[0] {
		t.Fatalf("feSpecularLighting alpha = %d, want max RGB %d", opaque[3], opaque[0])
	}
}
