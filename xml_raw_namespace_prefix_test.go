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
