package svg2image

import (
	"strings"
	"testing"
)

func TestParseSVGPreservesXMLSpaceAndLangPerElement(t *testing.T) {
	source := `<svg xml:space="preserve" xml:lang="en"><g xml:space="default"><rect/></g><circle xml:lang="fr"/></svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected XML namespace attributes: %v", err)
	}

	const xmlNS = "http://www.w3.org/XML/1998/namespace"
	if got := root.attrs["{"+xmlNS+"}space"]; got != "preserve" {
		t.Fatalf("root xml:space = %q, want preserve", got)
	}
	if got := root.attrs["{"+xmlNS+"}lang"]; got != "en" {
		t.Fatalf("root xml:lang = %q, want en", got)
	}

	group := root.children[0]
	if got := group.attrs["{"+xmlNS+"}space"]; got != "default" {
		t.Fatalf("group xml:space = %q, want default", got)
	}
	if _, exists := group.attrs["{"+xmlNS+"}lang"]; exists {
		t.Fatal("parser copied inherited xml:lang onto a child instead of preserving per-element declarations")
	}

	if got := root.children[1].attrs["{"+xmlNS+"}lang"]; got != "fr" {
		t.Fatalf("circle xml:lang = %q, want fr", got)
	}
	if _, exists := root.children[1].attrs["{"+xmlNS+"}space"]; exists {
		t.Fatal("parser copied inherited xml:space onto a sibling")
	}
}

func TestParseSVGPreservesXMLBasePerElement(t *testing.T) {
	source := `<svg xml:base="assets/"><g xml:base="../shared/"><rect/></g><circle/></svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected xml:base: %v", err)
	}

	const xmlBase = "{http://www.w3.org/XML/1998/namespace}base"
	if got := root.attrs[xmlBase]; got != "assets/" {
		t.Fatalf("root xml:base = %q, want assets/", got)
	}
	group := root.children[0]
	if got := group.attrs[xmlBase]; got != "../shared/" {
		t.Fatalf("group xml:base = %q, want ../shared/", got)
	}
	if _, exists := group.children[0].attrs[xmlBase]; exists {
		t.Fatal("parser synthesized inherited xml:base onto a descendant")
	}
	if _, exists := root.children[1].attrs[xmlBase]; exists {
		t.Fatal("parser synthesized inherited xml:base onto a sibling")
	}
}
