package svg2image

import (
	"bytes"
	"testing"
)

func renderLightingCurrentColorFixture(t *testing.T, primitive, colorMarkup string) []byte {
	t.Helper()
	var lighting string
	switch primitive {
	case "feDiffuseLighting":
		lighting = `<feDiffuseLighting surfaceScale="1" diffuseConstant="1" lighting-color="currentColor" ` + colorMarkup + `><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`
	case "feSpecularLighting":
		lighting = `<feSpecularLighting surfaceScale="1" specularConstant="1" specularExponent="1" lighting-color="currentColor" ` + colorMarkup + `><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`
	default:
		t.Fatalf("unsupported lighting primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9">
		<g color="#12a0e0"><defs><filter id="f"><feFlood flood-color="white" result="height"/>` + lighting + `</filter></defs>
		<rect width="9" height="9" fill="black" filter="url(#f)"/></g>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 9})
	if err != nil {
		t.Fatalf("Render(%s currentColor fixture): %v", primitive, err)
	}
	p := img.RGBAAt(4, 4)
	return []byte{p.R, p.G, p.B, p.A}
}

func renderLightingLiteralColorFixture(t *testing.T, primitive, lightingColor string) []byte {
	t.Helper()
	var lighting string
	switch primitive {
	case "feDiffuseLighting":
		lighting = `<feDiffuseLighting surfaceScale="1" diffuseConstant="1" lighting-color="` + lightingColor + `"><feDistantLight azimuth="0" elevation="90"/></feDiffuseLighting>`
	case "feSpecularLighting":
		lighting = `<feSpecularLighting surfaceScale="1" specularConstant="1" specularExponent="1" lighting-color="` + lightingColor + `"><feDistantLight azimuth="0" elevation="90"/></feSpecularLighting>`
	default:
		t.Fatalf("unsupported lighting primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9">
		<g color="#12a0e0"><defs><filter id="f"><feFlood flood-color="white" result="height"/>` + lighting + `</filter></defs>
		<rect width="9" height="9" fill="black" filter="url(#f)"/></g>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 9})
	if err != nil {
		t.Fatalf("Render(%s literal color fixture): %v", primitive, err)
	}
	p := img.RGBAAt(4, 4)
	return []byte{p.R, p.G, p.B, p.A}
}

func TestSVGFilterDiffuseLightingResolvesCurrentColor(t *testing.T) {
	got := renderLightingCurrentColorFixture(t, "feDiffuseLighting", "")
	want := renderLightingLiteralColorFixture(t, "feDiffuseLighting", "#12a0e0")
	if !bytes.Equal(got, want) {
		t.Fatalf("diffuse lighting currentColor = %v, literal inherited color = %v", got, want)
	}
	styled := renderLightingCurrentColorFixture(t, "feDiffuseLighting", `style="color:#12a0e0; lighting-color:currentColor"`)
	if !bytes.Equal(styled, want) {
		t.Fatalf("diffuse lighting style currentColor = %v, literal inherited color = %v", styled, want)
	}
	localOverride := renderLightingCurrentColorFixture(t, "feDiffuseLighting", `style="color:#e04020; lighting-color:currentColor"`)
	localLiteral := renderLightingLiteralColorFixture(t, "feDiffuseLighting", "#e04020")
	if !bytes.Equal(localOverride, localLiteral) {
		t.Fatalf("diffuse lighting primitive-local color override = %v, literal local color = %v", localOverride, localLiteral)
	}
}

func TestSVGFilterSpecularLightingResolvesCurrentColor(t *testing.T) {
	got := renderLightingCurrentColorFixture(t, "feSpecularLighting", "")
	want := renderLightingLiteralColorFixture(t, "feSpecularLighting", "#12a0e0")
	if !bytes.Equal(got, want) {
		t.Fatalf("specular lighting currentColor = %v, literal inherited color = %v", got, want)
	}
	styled := renderLightingCurrentColorFixture(t, "feSpecularLighting", `style="color:#12a0e0; lighting-color:currentColor"`)
	if !bytes.Equal(styled, want) {
		t.Fatalf("specular lighting style currentColor = %v, literal inherited color = %v", styled, want)
	}
	localOverride := renderLightingCurrentColorFixture(t, "feSpecularLighting", `style="color:#e04020; lighting-color:currentColor"`)
	localLiteral := renderLightingLiteralColorFixture(t, "feSpecularLighting", "#e04020")
	if !bytes.Equal(localOverride, localLiteral) {
		t.Fatalf("specular lighting primitive-local color override = %v, literal local color = %v", localOverride, localLiteral)
	}
}
