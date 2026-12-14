package svg2image

import (
	"strings"
	"testing"
)

func TestParseSVGPreservesAttributeValueWhitespace(t *testing.T) {
	source := "<svg id=\"  leading\tmiddle\r\nline&#x9;ref&#xA;ref&#xD;ref\u00a0tail  \"/>"
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected attribute whitespace: %v", err)
	}
	want := "  leading\tmiddle\nline\tref\nref\rref\u00a0tail  "
	if got := root.attrs["id"]; got != want {
		t.Fatalf("id attribute = %q, want %q", got, want)
	}
}

func TestParseSVGPreservesWhitespaceOnlyAttribute(t *testing.T) {
	root, err := parseSVG(strings.NewReader("<svg data-space=\" \t\r\n \"/>"))
	if err != nil {
		t.Fatalf("parseSVG() rejected whitespace-only attribute: %v", err)
	}
	if got, want := root.attrs["data-space"], " \t\n "; got != want {
		t.Fatalf("whitespace-only attribute = %q, want %q", got, want)
	}
}
