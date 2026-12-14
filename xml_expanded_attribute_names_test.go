package svg2image

import (
	"strings"
	"testing"
)

func TestParseSVGRejectsDuplicateAttributesByExpandedName(t *testing.T) {
	source := `<svg xmlns:p="urn:shared" xmlns:q="urn:shared" p:id="first" q:id="second"/>`
	if _, err := parseSVG(strings.NewReader(source)); err == nil {
		t.Fatal("parseSVG() accepted attributes with different prefixes but the same expanded name")
	}
}

func TestParseSVGAllowsSameLocalAttributeAcrossNamespaces(t *testing.T) {
	source := `<svg xmlns:p="urn:one" xmlns:q="urn:two" id="plain" p:id="one" q:id="two"/>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected distinct expanded attribute names: %v", err)
	}
	for key, want := range map[string]string{"id":"plain", "{urn:one}id":"one", "{urn:two}id":"two"} {
		if got := root.attrs[key]; got != want {
			t.Errorf("attribute %q = %q, want %q", key, got, want)
		}
	}
}

func TestParseSVGDefaultNamespaceDoesNotApplyToUnprefixedAttributes(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" id="plain"/>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected unprefixed attribute with a default namespace: %v", err)
	}
	if got := root.attrs["id"]; got != "plain" {
		t.Fatalf("unprefixed id attribute = %q, want plain", got)
	}
	if _, exists := root.attrs["{http://www.w3.org/2000/svg}id"]; exists {
		t.Fatal("default namespace was incorrectly applied to an unprefixed attribute")
	}
}

func TestParseSVGNamespacePrefixShadowingIsScoped(t *testing.T) {
	source := `<svg xmlns:p="urn:outer"><g xmlns:p="urn:inner"><p:rect/></g><p:rect/></svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected valid namespace prefix shadowing: %v", err)
	}
	if got, want := root.children[0].children[0].name, "{urn:inner}rect"; got != want {
		t.Fatalf("inner prefixed element = %q, want %q", got, want)
	}
	if got, want := root.children[1].name, "{urn:outer}rect"; got != want {
		t.Fatalf("sibling prefixed element = %q, want %q", got, want)
	}
}
