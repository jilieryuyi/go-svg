package svg2image

import (
	"strings"
	"testing"
)

func TestParseSVGRejectsUndeclaredPrefixMatchingAnotherNamespaceURI(t *testing.T) {
	source := `<svg xmlns:q="p"><p:rect/></svg>`
	if _, err := parseSVG(strings.NewReader(source)); err == nil {
		t.Fatal("parseSVG() accepted an undeclared p prefix because another prefix maps to the literal URI p")
	}
}

func TestParseSVGResolvesRawNamespacePrefixes(t *testing.T) {
	tests := []struct {
		name string
		source string
		wantErr bool
	}{
		{name: "declared prefix", source: `<s:svg xmlns:s="http://www.w3.org/2000/svg"><s:rect/></s:svg>`},
		{name: "inherited prefix", source: `<svg xmlns:p="urn:shape"><g><p:rect/></g></svg>`},
		{name: "undeclared attribute prefix", source: `<svg p:flag="yes"/>`, wantErr: true},
		{name: "wrong closing prefix", source: `<p:svg xmlns:p="urn:svg" xmlns:q="urn:svg"></q:svg>`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseSVG(strings.NewReader(tt.source))
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseSVG() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseSVGMatchesClosingTagsByLexicalQName(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr bool
	}{
		{
			name:   "same prefix and local name",
			source: `<p:svg xmlns:p="http://www.w3.org/2000/svg"></p:svg>`,
		},
		{
			name:    "different prefix with same namespace URI",
			source:  `<p:svg xmlns:p="http://www.w3.org/2000/svg" xmlns:q="http://www.w3.org/2000/svg"></q:svg>`,
			wantErr: true,
		},
		{
			name:    "different prefix with same local name and different URI",
			source:  `<p:svg xmlns:p="http://www.w3.org/2000/svg" xmlns:q="urn:other"></q:svg>`,
			wantErr: true,
		},
		{
			name:    "different local name with same prefix",
			source:  `<p:svg xmlns:p="http://www.w3.org/2000/svg"></p:g>`,
			wantErr: true,
		},
		{
			name:   "default namespace closing name",
			source: `<svg xmlns="http://www.w3.org/2000/svg"></svg>`,
		},
		{
			name:    "prefixed opening and unprefixed closing",
			source:  `<p:svg xmlns:p="http://www.w3.org/2000/svg"></svg>`,
			wantErr: true,
		},
		{
			name:    "unprefixed opening and prefixed closing",
			source:  `<svg xmlns:p="http://www.w3.org/2000/svg"></p:svg>`,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseSVG(strings.NewReader(tt.source))
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseSVG() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseSVGRejectsMalformedXMLQualifiedNames(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "leading colon in element name", source: `<:svg/>`},
		{name: "trailing colon in element name", source: `<svg: xmlns:svg="urn:svg"/>`},
		{name: "multiple colons in element name", source: `<a:b:c xmlns:a="urn:a"/>`},
		{name: "leading colon in attribute name", source: `<svg :flag="yes"/>`},
		{name: "multiple colons in attribute name", source: `<svg a:b:c="yes" xmlns:a="urn:a"/>`},
		{name: "invalid character in element name", source: `<1svg/>`},
		{name: "invalid character in attribute name", source: `<svg bad@name="yes"/>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted malformed XML qualified name: %s", tt.source)
			}
		})
	}
}

func TestParseSVGAcceptsValidXMLQualifiedNamesAndUnicode(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "single unprefixed name", source: `<svg><g/></svg>`},
		{name: "single declared prefix", source: `<s:svg xmlns:s="http://www.w3.org/2000/svg"><s:g/></s:svg>`},
		{name: "unicode element name", source: `<svg><形状/></svg>`},
		{name: "unicode attribute name", source: `<svg 属性="值"/>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err != nil {
				t.Fatalf("parseSVG() rejected valid XML qualified name: %v", err)
			}
		})
	}
}
