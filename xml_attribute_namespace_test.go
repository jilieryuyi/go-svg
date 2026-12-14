package svg2image

import (
	"strings"
	"testing"
)

func TestParseSVGDoesNotAliasForeignNamespacedAttributes(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign" xmlns:legacy="http://www.w3.org/1999/xlink"><use id="instance" href="#svg2" foreign:href="#foreign" legacy:href="#legacy"/></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}

	use := root.children[0]
	if got := use.attrs["href"]; got != "#svg2" {
		t.Fatalf("unqualified SVG href = %q, want #svg2", got)
	}
	if got := use.attrs["xlink:href"]; got != "#legacy" {
		t.Fatalf("XLink href with an alternate prefix = %q, want #legacy", got)
	}
	if got := use.attrs["{urn:example:foreign}href"]; got != "#foreign" {
		t.Fatalf("foreign namespaced href = %q, want #foreign", got)
	}
	if _, ok := use.attrs["foreign:href"]; ok {
		t.Fatal("foreign attribute unexpectedly retained a lexical prefix key")
	}
}

func TestParseSVGForeignNamespacedAttributesCannotReplaceSVGHref(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign"><use id="instance" foreign:href="#foreign" href="#svg2"/></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	use := root.children[0]
	if got := use.attrs["href"]; got != "#svg2" {
		t.Fatalf("SVG href = %q, want #svg2", got)
	}
	if got := use.attrs["{urn:example:foreign}href"]; got != "#foreign" {
		t.Fatalf("foreign href = %q, want #foreign", got)
	}
}
