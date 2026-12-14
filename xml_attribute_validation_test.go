package svg2image

import (
	"strings"
	"testing"
)

func TestParseSVGRejectsDuplicateAttributesAndInvalidNamespaceBindings(t *testing.T) {
	tests := []struct {
		name string
		source string
	}{
		{name: "duplicate unqualified attribute", source: `<svg width="1" width="2"/>`},
		{name: "duplicate prefixed attribute", source: `<svg xmlns:p="urn:example" p:value="1" p:value="2"/>`},
		{name: "duplicate namespace prefix declaration", source: `<svg xmlns:p="urn:first" xmlns:p="urn:second"/>`},
		{name: "wrong xml prefix binding", source: `<svg xmlns:xml="urn:not-xml"/>`},
		{name: "reserved xmlns prefix declaration", source: `<svg xmlns:xmlns="urn:reserved"/>`},
		{name: "empty prefixed namespace binding", source: `<svg xmlns:p=""/>`},
		{name: "XML namespace bound to another prefix", source: `<svg xmlns:p="http://www.w3.org/XML/1998/namespace"/>`},
		{name: "xmlns namespace URI bound to a prefix", source: `<svg xmlns:p="http://www.w3.org/2000/xmlns/"/>`},
		{name: "XML namespace cannot be the default namespace", source: `<svg xmlns="http://www.w3.org/XML/1998/namespace"/>`},
		{name: "xmlns namespace URI cannot be the default namespace", source: `<svg xmlns="http://www.w3.org/2000/xmlns/"/>`},
		{name: "undeclared attribute prefix", source: `<svg p:value="1"/>`},
		{name: "undeclared element prefix", source: `<svg><p:rect/></svg>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted invalid XML attributes: %s", tt.source)
			}
		})
	}
}

func TestParseSVGAcceptsCorrectReservedXMLNamespaceBinding(t *testing.T) {
	if _, err := parseSVG(strings.NewReader(`<svg xmlns:xml="http://www.w3.org/XML/1998/namespace"/>`)); err != nil {
		t.Fatalf("parseSVG() rejected the required xml namespace binding: %v", err)
	}
}
func TestParseSVGAcceptsInheritedNamespacePrefix(t *testing.T) {
	if _, err := parseSVG(strings.NewReader(`<svg xmlns:p="urn:example"><p:metadata p:value="ok"/></svg>`)); err != nil {
		t.Fatalf("parseSVG() rejected inherited namespace declarations: %v", err)
	}
}
