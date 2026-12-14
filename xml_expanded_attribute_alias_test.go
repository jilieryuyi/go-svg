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
