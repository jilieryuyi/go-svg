package svg2image

import (
	"strings"
	"testing"
)

func TestParseSVGRestoresInheritedNamespaceAfterPrefixShadowing(t *testing.T) {
	source := `<s:svg xmlns:s="http://www.w3.org/2000/svg" xmlns="http://www.w3.org/2000/svg" xmlns:p="urn:outer">
		<g xmlns:p="urn:inner"><p:rect p:kind="inner"/></g>
		<p:rect p:kind="outer"/>
	</s:svg>`

	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	if root.name != "svg" {
		t.Fatalf("root name = %q, want svg", root.name)
	}
	if len(root.children) != 2 {
		t.Fatalf("root children = %d, want 2", len(root.children))
	}

	innerGroup := root.children[0]
	if innerGroup.name != "g" || len(innerGroup.children) != 1 {
		t.Fatalf("inner group = %#v, want g with one child", innerGroup)
	}
	innerRect := innerGroup.children[0]
	if innerRect.name != "{urn:inner}rect" {
		t.Fatalf("inner rect name = %q, want {urn:inner}rect", innerRect.name)
	}
	if got := innerRect.attrs["{urn:inner}kind"]; got != "inner" {
		t.Fatalf("inner namespaced attribute = %q, want inner", got)
	}

	outerRect := root.children[1]
	if outerRect.name != "{urn:outer}rect" {
		t.Fatalf("outer rect name = %q, want {urn:outer}rect", outerRect.name)
	}
	if got := outerRect.attrs["{urn:outer}kind"]; got != "outer" {
		t.Fatalf("outer namespaced attribute = %q, want outer", got)
	}
}

func TestParseSVGRestoresDefaultNamespaceAfterNestedUndeclaration(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg">
		<g xmlns=""><rect/></g>
		<rect/>
	</svg>`

	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	if len(root.children) != 2 {
		t.Fatalf("root children = %d, want 2", len(root.children))
	}
	if got := root.children[0].children[0].name; got != "{}rect" {
		t.Fatalf("unqualified nested rect name = %q, want {}rect", got)
	}
	if got := root.children[1].name; got != "rect" {
		t.Fatalf("restored SVG rect name = %q, want rect", got)
	}
}

func TestParseSVGRestoresXLinkHrefAfterPrefixShadowing(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:p="http://www.w3.org/1999/xlink">
		<g xmlns:p="urn:foreign"><rect p:href="#not-xlink"/></g>
		<rect p:href="#xlink-target"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	if len(root.children) != 2 {
		t.Fatalf("root children = %d, want 2", len(root.children))
	}

	innerRect := root.children[0].children[0]
	if got := innerRect.attrs["{urn:foreign}href"]; got != "#not-xlink" {
		t.Fatalf("shadowed-prefix href = %q, want #not-xlink", got)
	}
	if _, ok := innerRect.attrs["xlink:href"]; ok {
		t.Fatal("foreign namespace href was incorrectly treated as XLink href")
	}

	outerRect := root.children[1]
	if got := outerRect.attrs["xlink:href"]; got != "#xlink-target" {
		t.Fatalf("restored XLink href = %q, want #xlink-target", got)
	}
}
