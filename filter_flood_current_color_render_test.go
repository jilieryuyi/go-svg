package svg2image

import (
	"bytes"
	"testing"
)

func renderFloodCurrentColorFixture(t *testing.T, primitive, floodColor string) []byte {
	t.Helper()
	var filterPrimitive string
	switch primitive {
	case "feFlood":
		filterPrimitive = `<feFlood flood-color="` + floodColor + `" flood-opacity="1"/>`
	case "feDropShadow":
		filterPrimitive = `<feDropShadow dx="0" dy="0" stdDeviation="0" flood-color="` + floodColor + `" flood-opacity="1"/>`
	default:
		t.Fatalf("unsupported primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
		<g color="#12a0e0"><defs><filter id="f" color-interpolation-filters="sRGB">` + filterPrimitive + `</filter></defs>
		<rect x="2" y="2" width="3" height="3" fill="white" filter="url(#f)"/></g>
	</svg>`)
	img, err := Render(source, Options{Width: 7, Height: 7})
	if err != nil {
		t.Fatalf("Render(%s flood-color=%q): %v", primitive, floodColor, err)
	}
	p := img.RGBAAt(3, 3)
	return []byte{p.R, p.G, p.B, p.A}
}

func TestSVGFeFloodResolvesCurrentColor(t *testing.T) {
	got := renderFloodCurrentColorFixture(t, "feFlood", "currentColor")
	want := renderFloodCurrentColorFixture(t, "feFlood", "#12a0e0")
	if !bytes.Equal(got, want) {
		t.Fatalf("feFlood currentColor = %v, inherited color = %v", got, want)
	}
}

func TestSVGFeDropShadowResolvesCurrentColor(t *testing.T) {
	got := renderFloodCurrentColorFixture(t, "feDropShadow", "currentColor")
	want := renderFloodCurrentColorFixture(t, "feDropShadow", "#12a0e0")
	if !bytes.Equal(got, want) {
		t.Fatalf("feDropShadow currentColor = %v, inherited color = %v", got, want)
	}
}
func TestSVGFeFloodCurrentColorUsesFilterDefinitionTreeNotReferencingElement(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
		<g color="#12a0e0">
			<defs><filter id="f" color-interpolation-filters="sRGB"><feFlood flood-color="currentColor"/></filter></defs>
		</g>
		<g color="#e04020">
			<rect width="7" height="7" fill="white" filter="url(#f)"/>
		</g>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 7, Height: 7})
	if err != nil { t.Fatalf("Render filter currentColor scope: %v", err) }
	got := img.RGBAAt(3, 3)
	if got.B < 250 || got.R > 5 || got.G > 5 || got.A < 250 {
		t.Fatalf("center pixel = %#v, want opaque blue from filter definition ancestor, not red referencing ancestor", got)
	}
}
