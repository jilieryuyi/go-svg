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

func TestParseSVGAcceptsXMLCommentsCDATAAndProcessingInstructions(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{
			name:   "comments around and inside root",
			source: `<!--before--><svg><!--inside--><g/></svg><!--after-->`,
		},
		{
			name:   "CDATA inside root",
			source: `<svg><![CDATA[plain text]]></svg>`,
		},
		{
			name:   "processing instructions around root",
			source: `<?before value?><svg><?inside value?><g/></svg><?after value?>`,
		},
		{
			name:   "mixed comments CDATA and processing instructions",
			source: `<?xml-stylesheet type="text/css" href="style.css"?><!--start--><svg><![CDATA[content]]><!--middle--><?render mode?><g/></svg><!--end-->`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err != nil {
				t.Fatalf("parseSVG() rejected valid XML markup: %v", err)
			}
		})
	}
}

func TestParseSVGRejectsMalformedXMLCommentsAndCDATA(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "comment contains double hyphen", source: `<svg><!--not--valid--></svg>`},
		{name: "unterminated comment", source: `<svg><!--unfinished</svg>`},
		{name: "unterminated CDATA", source: `<svg><![CDATA[unfinished</svg>`},
		{name: "CDATA outside document element", source: `<![CDATA[outside]]><svg/>`},
		{name: "non-whitespace text after root", source: `<svg/>trailing`},
		{name: "second document element", source: `<svg/><svg/>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted malformed XML markup: %s", tt.source)
			}
		})
	}
}

func TestParseSVGRejectsDocumentTypeDeclarations(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "internal subset", source: `<!DOCTYPE svg [<!ENTITY label "unsafe">]><svg/>`},
		{name: "external subset", source: `<!DOCTYPE svg SYSTEM "https://example.invalid/external.dtd"><svg/>`},
		{name: "external public subset", source: `<!DOCTYPE svg PUBLIC "-//EXAMPLE//DTD SVG//EN" "https://example.invalid/svg.dtd"><svg/>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted unsupported document type declaration: %s", tt.source)
			}
		})
	}
}
