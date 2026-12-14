package svg2image

import (
	"strings"
	"testing"
)

func TestParseSVGDoesNotExposeNamespaceDeclarationsAsAttributes(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" xml:lang="en"/>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected namespace declarations: %v", err)
	}
	for _, key := range []string{"xmlns", "{xmlns}xlink", "{http://www.w3.org/2000/xmlns/}xlink"} {
		if _, exists := root.attrs[key]; exists {
			t.Errorf("namespace declaration leaked into ordinary attributes as %q", key)
		}
	}
	if got, want := root.attrs["{http://www.w3.org/XML/1998/namespace}lang"], "en"; got != want {
		t.Fatalf("xml:lang = %q, want %q", got, want)
	}
	if len(root.attrs) != 1 {
		t.Fatalf("ordinary attribute count = %d, want only xml:lang", len(root.attrs))
	}
}
