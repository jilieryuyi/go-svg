package svg2image

import (
	"strings"
	"testing"
)

func TestParseSVGRejectsUnsupportedXMLDeclaredEncoding(t *testing.T) {
	source := `<?xml version="1.0" encoding="ISO-8859-1"?><svg/>`
	if _, err := parseSVG(strings.NewReader(source)); err == nil {
		t.Fatal("parseSVG() accepted a non-UTF-8 encoding without a charset decoder")
	}
}

func TestParseSVGAcceptsUTF8XMLDeclaration(t *testing.T) {
	source := `<?xml version="1.0" encoding="UTF-8"?><svg/>`
	if _, err := parseSVG(strings.NewReader(source)); err != nil {
		t.Fatalf("parseSVG() rejected UTF-8 XML declaration: %v", err)
	}
}

func TestParseSVGRejectsTruncatedAndMismatchedXML(t *testing.T) {
	tests := []struct {
		name string
		source string
	}{
		{name: "truncated root", source: `<svg>`},
		{name: "truncated child", source: `<svg><g></svg>`},
		{name: "mismatched end tag", source: `<svg><g></rect></svg>`},
		{name: "unclosed child", source: `<svg><g/></svg`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted malformed XML: %s", tt.source)
			}
		})
	}
}
