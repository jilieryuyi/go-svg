package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

// L1327: exercise Unicode and whitespace-bearing result identifiers through
// rendering and named input-region propagation without splitting the Filter
// module's existing test inventory into several small files.
func TestSVGFilterUnicodeAndEscapedWhitespaceResultNamesRender(t *testing.T) {
	cases := []struct {
		name       string
		primitives string
		want       color.RGBA
	}{
		{
			name: "non-ASCII Latin identifier",
			primitives: `<feFlood flood-color="#00ff00" result="café"/><feOffset in="café" dx="0" dy="0"/>`,
			want: color.RGBA{G: 255, A: 255},
		},
		{
			name: "Greek identifier",
			primitives: `<feFlood flood-color="#0000ff" result="δοκιμή"/><feOffset in="δοκιμή" dx="0" dy="0"/>`,
			want: color.RGBA{B: 255, A: 255},
		},
		{
			name: "CSS escaped whitespace equivalent spelling",
			primitives: `<feFlood flood-color="#00ff00" result="layer\ bar"/><feOffset in="layer\20 bar" dx="0" dy="0"/>`,
			want: color.RGBA{G: 255, A: 255},
		},
		{
			name: "composed and decomposed identifiers remain distinct",
			primitives: `<feFlood flood-color="#00ff00" result="é"/><feFlood flood-color="#0000ff" result="e&#x301;"/><feOffset in="é" dx="0" dy="0"/>`,
			want: color.RGBA{G: 255, A: 255},
		},
		{
			name: "decomposed identifier resolves by exact code points",
			primitives: `<feFlood flood-color="#00ff00" result="é"/><feFlood flood-color="#0000ff" result="e&#x301;"/><feOffset in="e&#x301;" dx="0" dy="0"/>`,
			want: color.RGBA{B: 255, A: 255},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><filter id="f">` + tc.primitives + `</filter></defs>
				<rect x="1" y="1" width="6" height="6" fill="red" filter="url(#f)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			img, err := Render(source, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if got := img.RGBAAt(4, 4); got != tc.want {
				t.Fatalf("rendered center pixel = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestSVGFilterUnicodeAndEscapedWhitespaceNamesPropagateInputRegions(t *testing.T) {
	cases := []struct {
		name string
		result string
		input string
	}{
		{name: "Unicode", result: "café", input: "café"},
		{name: "escaped whitespace", result: `layer\ bar`, input: `layer\20 bar`},
		{name: "decomposed Unicode", result: "e&#x301;", input: "e&#x301;"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg"><filter>` +
				`<feFlood result="` + tc.result + `"/><feOffset in="` + tc.input + `"/></filter></svg>`
			root, err := parseSVG(strings.NewReader(source))
			if err != nil {
				t.Fatalf("parseSVG() error = %v", err)
			}
			filter := root.children[0]
			decoded, valid := parseSVGFilterCustomIdent(tc.result)
			if !valid {
				t.Fatalf("result identifier %q unexpectedly invalid", tc.result)
			}
			region := image.Rect(2, 3, 7, 9)
			key := filterIdentStorageValue(decoded)
			got := filterPrimitiveInputRegion(filter.children[1], image.Rect(0, 0, 12, 12), image.Rect(0, 0, 12, 12), map[string]image.Rectangle{
				key: region,
			})
			if got != region {
				t.Fatalf("input region = %#v, want named result region %#v (key %q)", got, region, key)
			}
			if gotInput := filter.children[1].attrs["in"]; gotInput != key {
				t.Fatalf("normalized input key = %q, want %q", gotInput, key)
			}
		})
	}
}

func TestSVGFilterIdentifierStorageKeysDoNotAliasUnicodeAndWhitespaceNames(t *testing.T) {
	plain := filterIdentStorageValue("layer")
	spaced := filterIdentStorageValue(" layer")
	if plain == spaced {
		t.Fatalf("plain and whitespace-bearing identifiers share storage key %q", plain)
	}
	if strings.ContainsRune(spaced, ' ') {
		t.Fatalf("whitespace-bearing storage key was not protected: %q", spaced)
	}
	if got := filterIdentStorageValue("café"); got != "café" {
		t.Fatalf("ordinary Unicode identifier changed during storage: %q", got)
	}
}
