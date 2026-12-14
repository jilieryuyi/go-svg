package svg2image

import (
	"strings"
	"testing"
)

func TestParseSVGRejectsDuplicateExpandedAttributesAcrossPrefixAliases(t *testing.T) {
	source := `<svg xmlns:p="urn:shared" xmlns:q="urn:shared" p:role="first" q:role="second"/>`
	if _, err := parseSVG(strings.NewReader(source)); err == nil {
		t.Fatal("parseSVG() accepted two attributes with the same expanded name through different prefixes")
	}
}

func TestParseSVGKeepsUnqualifiedAndNamespacedAttributesDistinct(t *testing.T) {
	source := `<svg xmlns:p="urn:shared" role="plain" p:role="namespaced"/>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	if got := root.attrs["role"]; got != "plain" {
		t.Fatalf("unqualified role = %q, want plain", got)
	}
	if got := root.attrs["{urn:shared}role"]; got != "namespaced" {
		t.Fatalf("namespaced role = %q, want namespaced", got)
	}
}

func TestParseSVGDoesNotApplyDefaultNamespaceToUnqualifiedAttributes(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:s="http://www.w3.org/2000/svg" id="plain" s:id="namespaced"/>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	if got := root.attrs["id"]; got != "plain" {
		t.Fatalf("unqualified id = %q, want plain", got)
	}
	if got := root.attrs["{http://www.w3.org/2000/svg}id"]; got != "namespaced" {
		t.Fatalf("prefixed id = %q, want namespaced", got)
	}
}

func TestParseSVGRejectsDuplicateXMLAttributesAcrossPrefixAliases(t *testing.T) {
	source := `<svg xmlns:meta="http://www.w3.org/XML/1998/namespace" xml:base="assets/" meta:base="../shared/"/>`
	if _, err := parseSVG(strings.NewReader(source)); err == nil {
		t.Fatal("parseSVG() accepted duplicate xml:base attributes through the xml and meta prefixes")
	}
}
