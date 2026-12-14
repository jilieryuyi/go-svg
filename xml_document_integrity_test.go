package svg2image

import (
	"bytes"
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

func TestParseSVGEnforcesXMLDeclarationPositionAndReservedTarget(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr bool
	}{
		{name: "declaration at document start", source: `<?xml version="1.0" encoding="UTF-8"?><svg/>`},
		{name: "stylesheet processing instruction", source: `<?xml-stylesheet type="text/css"?><svg/>`},
		{name: "declaration after comment", source: `<!--leading--><?xml version="1.0"?><svg/>`, wantErr: true},
		{name: "declaration after processing instruction", source: `<?before value?><?xml version="1.0"?><svg/>`, wantErr: true},
		{name: "declaration inside root", source: `<svg><?xml version="1.0"?></svg>`, wantErr: true},
		{name: "duplicate declaration", source: `<?xml version="1.0"?><?xml version="1.0"?><svg/>`, wantErr: true},
		{name: "uppercase reserved target", source: `<?XML version="1.0"?><svg/>`, wantErr: true},
		{name: "mixed case reserved target", source: `<?XmL version="1.0"?><svg/>`, wantErr: true},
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

func TestParseSVGValidatesXMLDeclarationGrammar(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr bool
	}{
		{name: "version only", source: `<?xml version="1.0"?><svg/>`},
		{name: "encoding and standalone yes", source: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><svg/>`},
		{name: "standalone no", source: `<?xml version="1.0" standalone='no'?><svg/>`},
		{name: "missing version", source: `<?xml encoding="UTF-8"?><svg/>`, wantErr: true},
		{name: "missing version value", source: `<?xml version?><svg/>`, wantErr: true},
		{name: "unsupported version", source: `<?xml version="1.1"?><svg/>`, wantErr: true},
		{name: "invalid standalone value", source: `<?xml version="1.0" standalone="maybe"?><svg/>`, wantErr: true},
		{name: "encoding before version", source: `<?xml encoding="UTF-8" version="1.0"?><svg/>`, wantErr: true},
		{name: "duplicate standalone", source: `<?xml version="1.0" standalone="yes" standalone="no"?><svg/>`, wantErr: true},
		{name: "invalid encoding name", source: `<?xml version="1.0" encoding="8BIT"?><svg/>`, wantErr: true},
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

func TestParseSVGValidatesProcessingInstructionTargets(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr bool
	}{
		{name: "hyphenated target", source: `<?build-step ready?><svg/>`},
		{name: "colon in target", source: `<?vendor:hint value?><svg/>`},
		{name: "unicode target", source: `<?构建 状态?><svg/>`},
		{name: "target cannot start with digit", source: `<?1invalid value?><svg/>`, wantErr: true},
		{name: "target cannot start with punctuation", source: `<?-invalid value?><svg/>`, wantErr: true},
		{name: "unterminated processing instruction", source: `<?build-step value<svg/>`, wantErr: true},
		{name: "empty processing instruction target", source: `<? value?><svg/>`, wantErr: true},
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

func TestParseSVGAcceptsDocumentBoundaryWhitespaceAndMarkupCombinations(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "whitespace before and after root", source: " \n\t<svg/> \r\n"},
		{name: "comments and whitespace around root", source: " \n<!--before-->\t<svg/>\r<!--after--> "},
		{name: "processing instructions and whitespace around root", source: " \n<?before value?>\t<svg/>\r<?after value?> "},
		{name: "mixed boundary markup", source: "\n<!--before--><?before value?> <svg/> <!--after--><?after value?>\n"},
		{name: "empty element with boundary markup", source: "<!--before--><?before value?><svg/><?after value?><!--after-->"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err != nil {
				t.Fatalf("parseSVG() rejected valid document boundary markup: %v", err)
			}
		})
	}
}

func TestParseSVGRejectsNonWhitespaceCharacterDataOutsideRoot(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "text before root", source: "text<svg/>"},
		{name: "text after root", source: "<svg/>text"},
		{name: "text between comments and root", source: "<!--before-->text<svg/>"},
		{name: "text after processing instruction", source: "<?before value?>text<svg/>"},
		{name: "whitespace followed by text after root", source: "<svg/> \n text"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted character data outside the root: %s", tt.source)
			}
		})
	}
}

func TestParseSVGEnforcesUTF8InputBoundary(t *testing.T) {
	tests := []struct {
		name    string
		source  []byte
		wantErr bool
	}{
		{name: "UTF-8 declaration uppercase", source: []byte(`<?xml version="1.0" encoding="UTF-8"?><svg/>`)},
		{name: "UTF-8 declaration lowercase", source: []byte(`<?xml version="1.0" encoding="utf-8"?><svg/>`)},
		{name: "UTF-8 byte order mark", source: append([]byte{0xEF, 0xBB, 0xBF}, []byte("<svg/>")...)},
		{name: "UTF-8 byte order mark before declaration", source: append([]byte{0xEF, 0xBB, 0xBF}, []byte(`<?xml version="1.0" encoding="UTF-8"?><svg/>`)...)},
		{name: "invalid UTF-8 byte in document", source: []byte{'<', 's', 'v', 'g', '>', 0xFF, '<', '/', 's', 'v', 'g', '>'}, wantErr: true},
		{name: "non-UTF-8 declaration", source: []byte(`<?xml version="1.0" encoding="ISO-8859-1"?><svg/>`), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseSVG(bytes.NewReader(tt.source))
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseSVG() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseSVGRejectsDocumentsWithoutARootElement(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "empty input", source: ""},
		{name: "whitespace only", source: " \n\t\r"},
		{name: "comment only", source: "<!--document comment-->"},
		{name: "processing instruction only", source: "<?build-step ready?>"},
		{name: "declaration only", source: `<?xml version="1.0"?>`},
		{name: "BOM only", source: "\uFEFF"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted a document without an SVG root: %q", tt.source)
			}
		})
	}
}

func TestParseSVGRejectsNonXMLWhitespaceOutsideRoot(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "non-breaking space before root", source: "\u00a0<svg/>"},
		{name: "non-breaking space after root", source: "<svg/>\u00a0"},
		{name: "em space before root", source: "\u2003<svg/>"},
		{name: "em space after root", source: "<svg/>\u2003"},
		{name: "next line character before root", source: "\u0085<svg/>"},
		{name: "next line character after root", source: "<svg/>\u0085"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted non-XML whitespace outside the root: %q", tt.source)
			}
		})
	}
}

func TestParseSVGRejectsCharactersForbiddenByXML10(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "control character in text", source: "<svg>\x01</svg>"},
		{name: "control character in attribute", source: "<svg id=\"bad\x01value\"/>"},
		{name: "control character in comment", source: "<svg><!--bad\x01comment--></svg>"},
		{name: "control character in processing instruction", source: "<?build bad\x01value?><svg/>"},
		{name: "control character in element content after valid text", source: "<svg>valid\x0btext</svg>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted XML 1.0-forbidden character in %q", tt.source)
			}
		})
	}
}

func TestParseSVGAcceptsXML10WhitespaceCharacters(t *testing.T) {
	source := "<svg id=\"tab\tvalue\">line1\nline2\rline3</svg>"
	if _, err := parseSVG(strings.NewReader(source)); err != nil {
		t.Fatalf("parseSVG() rejected XML 1.0 whitespace characters: %v", err)
	}
}

func TestParseSVGAcceptsXML10LegalNonASCIICharacters(t *testing.T) {
	source := "<svg id=\"\u0085\">\u007f\u0085\u2028</svg>"
	if _, err := parseSVG(strings.NewReader(source)); err != nil {
		t.Fatalf("parseSVG() rejected characters allowed by XML 1.0: %v", err)
	}
}

func TestParseSVGDecodesPredefinedAndNumericAttributeReferences(t *testing.T) {
	source := `<svg id="A&amp;B &lt;C&gt; &quot;D&quot; &apos;E&apos; &#65; &#x42;"/>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected predefined or numeric character references: %v", err)
	}
	if got, want := root.attrs["id"], "A&B <C> \"D\" 'E' A B"; got != want {
		t.Fatalf("decoded id = %q, want %q", got, want)
	}
}

func TestParseSVGRejectsInvalidEntityAndCharacterReferences(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "unknown named entity", source: `<svg id="&unknown;"/>`},
		{name: "unterminated named entity", source: `<svg id="&amp"/>`},
		{name: "empty numeric reference", source: `<svg id="&#;"/>`},
		{name: "invalid decimal reference", source: `<svg id="&#ZZ;"/>`},
		{name: "invalid hexadecimal reference", source: `<svg id="&#xGG;"/>`},
		{name: "zero character reference", source: `<svg id="&#0;"/>`},
		{name: "forbidden control character reference", source: `<svg id="&#1;"/>`},
		{name: "surrogate character reference", source: `<svg id="&#xD800;"/>`},
		{name: "out of Unicode range reference", source: `<svg id="&#x110000;"/>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted invalid entity/character reference: %s", tt.source)
			}
		})
	}
}
func TestParseSVGRejectsUnsupportedXMLDirectives(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "unknown declaration before root", source: "<!BOGUS payload><svg/>"},
		{name: "unknown declaration after root", source: "<svg/><!BOGUS payload>"},
		{name: "element declaration", source: "<!ELEMENT svg EMPTY><svg/>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted unsupported XML directive: %s", tt.source)
			}
		})
	}
}
