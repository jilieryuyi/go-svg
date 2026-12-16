package svg2image

import (
	"bytes"
	"image/color"
	"testing"
)

// --- Consolidated from filter_flood_css_wide_keywords_render_test.go ---
func renderFloodWideKeywordFixture(t *testing.T, primitive, value, parentColor, style string) []byte {
	t.Helper()
	var effect string
	switch primitive {
	case "feFlood":
		effect = `<feFlood flood-color="` + value + `" flood-opacity="1" style="` + style + `"/>`
	case "feDropShadow":
		effect = `<feDropShadow dx="0" dy="0" stdDeviation="0" flood-color="` + value + `" flood-opacity="1" style="` + style + `"/>`
	default:
		t.Fatalf("unsupported primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
		<defs><filter id="f" flood-color="` + parentColor + `" color-interpolation-filters="sRGB">` + effect + `</filter></defs>
		<rect x="2" y="2" width="3" height="3" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 7, Height: 7})
	if err != nil {
		t.Fatalf("Render(%s flood-color=%q parent=%q style=%q): %v", primitive, value, parentColor, style, err)
	}
	p := img.RGBAAt(3, 3)
	return []byte{p.R, p.G, p.B, p.A}
}

func TestSVGFilterFloodColorCSSWideKeywords(t *testing.T) {
	for _, primitive := range []string{"feFlood", "feDropShadow"} {
		t.Run(primitive, func(t *testing.T) {
			inherited := renderFloodWideKeywordFixture(t, primitive, "inherit", "#12a0e0", "")
			literal := renderFloodWideKeywordFixture(t, primitive, "#12a0e0", "", "")
			if !bytes.Equal(inherited, literal) {
				t.Errorf("inherit = %v, parent computed flood-color = %v", inherited, literal)
			}

			for _, keyword := range []string{"initial", "unset"} {
				got := renderFloodWideKeywordFixture(t, primitive, keyword, "#12a0e0", "")
				want := renderFloodWideKeywordFixture(t, primitive, "black", "", "")
				if !bytes.Equal(got, want) {
					t.Errorf("%s = %v, initial black = %v", keyword, got, want)
				}
			}
		})
	}
}

func TestSVGFilterFloodColorInlineStyleOverridesPresentationAttribute(t *testing.T) {
	got := renderFloodWideKeywordFixture(t, "feFlood", "#ff0000", "", "flood-color:#12a0e0")
	want := renderFloodWideKeywordFixture(t, "feFlood", "#12a0e0", "", "")
	if !bytes.Equal(got, want) {
		t.Fatalf("inline flood-color override = %v, want %v", got, want)
	}
}

func TestSVGFilterFloodColorAcceptsCSSColorFunction(t *testing.T) {
	got := renderFloodWideKeywordFixture(t, "feFlood", "color(srgb 1 0 0)", "", "")
	want := renderFloodWideKeywordFixture(t, "feFlood", "#ff0000", "", "")
	if !bytes.Equal(got, want) {
		t.Fatalf("color(srgb 1 0 0) = %v, literal red = %v", got, want)
	}
}

func TestSVGFilterFloodAcceptsLabColorFunctions(t *testing.T) {
	for _, input := range []string{"lab(100% 0 0)", "lch(100% 0 120)", "oklab(1 0 0)", "oklch(100% 0 240)"} {
		got := renderFloodWideKeywordFixture(t, "feFlood", input, "", "")
		want := renderFloodWideKeywordFixture(t, "feFlood", "#ffffff", "", "")
		if !bytes.Equal(got, want) { t.Errorf("%s = %v, white = %v", input, got, want) }
	}
}

// --- Consolidated from filter_flood_current_color_render_test.go ---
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

// --- Consolidated from filter_flood_opacity_percentage_render_test.go ---
func TestSVGFeFloodOpacityAcceptsPercentage(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" flood-opacity="50%"/>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render percentage flood-opacity: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.R < 250 || got.G > 5 || got.B > 5 || got.A < 126 || got.A > 129 {
		t.Fatalf("center pixel = %#v, want red with 50%% alpha", got)
	}
}

func TestSVGFeFloodInlineStyleOverridesPercentagePresentationAttribute(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" flood-opacity="100%" style="flood-color: blue; flood-opacity: 25%"/>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render inline flood style: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.B < 250 || got.R > 5 || got.G > 5 || got.A < 63 || got.A > 65 {
		t.Fatalf("center pixel = %#v, want blue with 25%% alpha from inline style", got)
	}
}
