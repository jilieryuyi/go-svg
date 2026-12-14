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

func TestParseSVGResolvesXMLAttributesThroughAlternatePrefix(t *testing.T) {
	source := `<svg xmlns:meta="http://www.w3.org/XML/1998/namespace" meta:base="assets/" meta:lang="en" meta:space="preserve"/>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected XML namespace attributes with an alternate prefix: %v", err)
	}

	const xmlNS = "{http://www.w3.org/XML/1998/namespace}"
	for name, want := range map[string]string{
		xmlNS + "base":  "assets/",
		xmlNS + "lang":  "en",
		xmlNS + "space": "preserve",
	} {
		if got := root.attrs[name]; got != want {
			t.Errorf("attribute %q = %q, want %q", name, got, want)
		}
	}
	for _, lexical := range []string{"meta:base", "meta:lang", "meta:space"} {
		if _, exists := root.attrs[lexical]; exists {
			t.Errorf("attribute map retained lexical prefixed key %q instead of expanded name", lexical)
		}
	}
}

func TestParseSVGPreservesXMLAttributesOnForeignNamespaceElements(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:f="urn:foreign"><f:widget xml:base="data/" xml:lang="ja" xml:space="preserve"/></svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected XML attributes on a foreign-namespace element: %v", err)
	}
	if len(root.children) != 1 {
		t.Fatalf("root has %d children, want 1", len(root.children))
	}
	foreign := root.children[0]
	if foreign.name != "{urn:foreign}widget" {
		t.Fatalf("foreign element name = %q, want {urn:foreign}widget", foreign.name)
	}

	const xmlNS = "{http://www.w3.org/XML/1998/namespace}"
	for name, want := range map[string]string{
		xmlNS + "base":  "data/",
		xmlNS + "lang":  "ja",
		xmlNS + "space": "preserve",
	} {
		if got := foreign.attrs[name]; got != want {
			t.Errorf("foreign element attribute %q = %q, want %q", name, got, want)
		}
	}
}

func TestParseSVGResetsDefaultNamespaceWithoutResettingXMLAttributeNamespace(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg"><foreign xmlns=""><item xml:lang="en"/></foreign></svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected a default namespace reset: %v", err)
	}
	if len(root.children) != 1 {
		t.Fatalf("root has %d children, want 1", len(root.children))
	}
	foreign := root.children[0]
	if foreign.name != "foreign" {
		t.Fatalf("element after xmlns reset = %q, want unqualified foreign", foreign.name)
	}
	if len(foreign.children) != 1 {
		t.Fatalf("foreign element has %d children, want 1", len(foreign.children))
	}
	item := foreign.children[0]
	if item.name != "item" {
		t.Fatalf("unprefixed child after xmlns reset = %q, want unqualified item", item.name)
	}
	const xmlLang = "{http://www.w3.org/XML/1998/namespace}lang"
	if got := item.attrs[xmlLang]; got != "en" {
		t.Fatalf("xml:lang after default namespace reset = %q, want en", got)
	}
	if _, ok := item.attrs["lang"]; ok {
		t.Fatal("xml:lang was incorrectly stored as an unqualified attribute")
	}
}
