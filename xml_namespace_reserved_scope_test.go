package svg2image

import (
	"strings"
	"testing"
)

func TestParseSVGRejectsReservedNamespaceRebindingInNestedScope(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{
			name:   "xml prefix rebound to another URI",
			source: `<svg><g xmlns:xml="urn:not-xml"/></svg>`,
		},
		{
			name:   "xml prefix undeclared",
			source: `<svg><g xmlns:xml=""/></svg>`,
		},
		{
			name:   "xmlns prefix declared",
			source: `<svg><g xmlns:xmlns="urn:reserved"/></svg>`,
		},
		{
			name:   "XML namespace URI assigned to another prefix",
			source: `<svg><g xmlns:p="http://www.w3.org/XML/1998/namespace"/></svg>`,
		},
		{
			name:   "XMLNS namespace URI assigned to another prefix",
			source: `<svg><g xmlns:p="http://www.w3.org/2000/xmlns/"/></svg>`,
		},
		{
			name:   "XML namespace URI used as nested default namespace",
			source: `<svg><g xmlns="http://www.w3.org/XML/1998/namespace"/></svg>`,
		},
		{
			name:   "XMLNS namespace URI used as nested default namespace",
			source: `<svg><g xmlns="http://www.w3.org/2000/xmlns/"/></svg>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted invalid nested namespace declaration: %s", tt.source)
			}
		})
	}
}

func TestParseSVGAcceptsCorrectXMLPrefixRedeclarationInNestedScope(t *testing.T) {
	source := `<svg xmlns:xml="http://www.w3.org/XML/1998/namespace"><g xmlns:xml="http://www.w3.org/XML/1998/namespace" xml:lang="en"/></svg>`
	if _, err := parseSVG(strings.NewReader(source)); err != nil {
		t.Fatalf("parseSVG() rejected the required xml namespace binding in a nested scope: %v", err)
	}
}

func TestParseSVGAcceptsImplicitXMLNamespaceBinding(t *testing.T) {
	source := `<svg xml:lang="en"><g xml:space="preserve"/></svg>`
	if _, err := parseSVG(strings.NewReader(source)); err != nil {
		t.Fatalf("parseSVG() rejected the implicitly declared xml namespace: %v", err)
	}
}
func TestParseSVGAllowsDefaultNamespaceUndeclarationInNestedScope(t *testing.T) {
	source := "<svg xmlns=\"http://www.w3.org/2000/svg\"><g xmlns=\"\"><foreign/></g><rect/></svg>"
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected default namespace undeclaration: %v", err)
	}
	if got := root.children[0].name; got != "{http://www.w3.org/2000/svg}g" {
		t.Fatalf("nested g name = %q, want SVG expanded name", got)
	}
	if got := root.children[0].children[0].name; got != "foreign" {
		t.Fatalf("unqualified child name = %q, want foreign", got)
	}
	if got := root.children[1].name; got != "{http://www.w3.org/2000/svg}rect" {
		t.Fatalf("sibling rect name = %q, want SVG expanded name", got)
	}
}

func TestParseSVGRejectsReservedNamespaceURIOnDefaultDeclaration(t *testing.T) {
	tests := []string{
		"<svg xmlns=\"http://www.w3.org/XML/1998/namespace\"/>",
		"<svg xmlns=\"http://www.w3.org/2000/xmlns/\"/>",
	}
	for _, source := range tests {
		t.Run(source, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(source)); err == nil {
				t.Fatalf("parseSVG() accepted reserved namespace URI as default namespace: %s", source)
			}
		})
	}
}
