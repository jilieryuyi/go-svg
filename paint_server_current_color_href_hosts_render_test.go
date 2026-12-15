package svg2image

import (
	"bytes"
	"testing"
)

func renderGradientCurrentColorHrefHosts(t *testing.T, stopColor string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<g color="#e04020">
			<defs><linearGradient id="base"><stop offset="0" stop-color="` + stopColor + `"/></linearGradient></defs>
		</g>
		<g color="#20a060"><defs><linearGradient id="derived" href="#base"/></defs></g>
		<g color="#2040c0"><rect x="0" y="0" width="8" height="8" fill="url(#derived)"/></g>
		<g color="#c0a020"><rect x="8" y="0" width="8" height="8" fill="url(#derived)"/></g>
	</svg>`)
	img, err := Render(source, Options{Width: 16, Height: 8})
	if err != nil {
		t.Fatalf("Render gradient href currentColor hosts: %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGGradientHrefInheritedCurrentColorStopsStayBoundToDefinition(t *testing.T) {
	got := renderGradientCurrentColorHrefHosts(t, "currentColor")
	want := renderGradientCurrentColorHrefHosts(t, "#e04020")
	if !bytes.Equal(got, want) {
		t.Fatal("inherited gradient stops changed currentColor with derived definition or paint host")
	}
}

func renderPatternCurrentColorHrefHosts(t *testing.T, childFill string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<g color="#e04020">
			<defs><pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="` + childFill + `"/>
			</pattern></defs>
		</g>
		<g color="#20a060">
			<defs><pattern id="derived" href="#base"/></defs>
		</g>
		<g color="#2040c0"><rect x="0" y="0" width="8" height="8" fill="url(#derived)"/></g>
		<g color="#c0a020"><rect x="8" y="0" width="8" height="8" fill="url(#derived)"/></g>
	</svg>`)
	img, err := Render(source, Options{Width: 16, Height: 8})
	if err != nil {
		t.Fatalf("Render pattern href currentColor hosts: %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGPatternHrefContentCurrentColorUsesReferencingPatternTree(t *testing.T) {
	got := renderPatternCurrentColorHrefHosts(t, "currentColor")
	want := renderPatternCurrentColorHrefHosts(t, "#20a060")
	if !bytes.Equal(got, want) {
		t.Fatal("inherited pattern content currentColor did not use the referencing pattern's computed color")
	}
}
