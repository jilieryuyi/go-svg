package svg2image

import (
	"bytes"
	"testing"
)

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
