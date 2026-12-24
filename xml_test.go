package svg2image

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
)

// Consolidated from xml_namespace_attribute_filter_test.go
func TestParseSVGDoesNotExposeNamespaceDeclarationsAsAttributes(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" xml:lang="en"/>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected namespace declarations: %v", err)
	}
	for _, key := range []string{"xmlns", "{xmlns}xlink", "{http://www.w3.org/2000/xmlns/}xlink"} {
		if _, exists := root.attrs[key]; exists {
			t.Errorf("namespace declaration leaked into ordinary attributes as %q", key)
		}
	}
	if got, want := root.attrs["{http://www.w3.org/XML/1998/namespace}lang"], "en"; got != want {
		t.Fatalf("xml:lang = %q, want %q", got, want)
	}
	// xml:lang is retained under both its expanded XML name (for
	// namespace-aware selectors) and the canonical xml:lang alias (for
	// language inheritance). Namespace declarations themselves must not
	// appear in the ordinary attribute map.
	if len(root.attrs) != 2 {
		t.Fatalf("ordinary attribute count = %d, want expanded xml:lang and its canonical alias", len(root.attrs))
	}
	for key := range root.attrs {
		if key != "{http://www.w3.org/XML/1998/namespace}lang" && key != "xml:lang" {
			t.Errorf("unexpected ordinary attribute %q = %q", key, root.attrs[key])
		}
	}
}

// Consolidated from xml_attribute_whitespace_test.go
func TestParseSVGPreservesAttributeValueWhitespace(t *testing.T) {
	source := "<svg id=\"  leading\tmiddle\r\nline&#x9;ref&#xA;ref&#xD;ref\u00a0tail  \"/>"
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected attribute whitespace: %v", err)
	}
	want := "  leading\tmiddle\nline\tref\nref\rref\u00a0tail  "
	if got := root.attrs["id"]; got != want {
		t.Fatalf("id attribute = %q, want %q", got, want)
	}
}

func TestParseSVGPreservesWhitespaceOnlyAttribute(t *testing.T) {
	root, err := parseSVG(strings.NewReader("<svg data-space=\" \t\r\n \"/>"))
	if err != nil {
		t.Fatalf("parseSVG() rejected whitespace-only attribute: %v", err)
	}
	if got, want := root.attrs["data-space"], " \t\n "; got != want {
		t.Fatalf("whitespace-only attribute = %q, want %q", got, want)
	}
}

// Consolidated from xml_href_precedence_test.go
func TestParseSVGPreservesSVG2AndXLinkHrefSeparately(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink">
		<use href="#svg2-target" legacy:href="#legacy-target"/>
	</svg>`

	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	if len(root.children) != 1 {
		t.Fatalf("root children = %d, want 1", len(root.children))
	}

	use := root.children[0]
	if use.name != "use" {
		t.Fatalf("child name = %q, want use", use.name)
	}
	if got := use.attrs["href"]; got != "#svg2-target" {
		t.Errorf("SVG 2 href = %q, want #svg2-target", got)
	}
	if got := use.attrs["xlink:href"]; got != "#legacy-target" {
		t.Errorf("XLink href = %q, want #legacy-target", got)
	}
	if _, ok := use.attrs["{http://www.w3.org/1999/xlink}href"]; ok {
		t.Error("XLink href was not normalized to the legacy xlink:href key")
	}
}

// Consolidated from xml_attribute_namespace_test.go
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

// Consolidated from xml_markup_constructs_test.go
func TestParseSVGAcceptsValidCommentsAndCDATA(t *testing.T) {
	source := "<!--before--><svg><!--inside--><![CDATA[<path data-x='1'> & text]]></svg><!--after-->"
	if _, err := parseSVG(strings.NewReader(source)); err != nil {
		t.Fatalf("parseSVG() rejected valid comments or CDATA: %v", err)
	}
}

func TestParseSVGRejectsMalformedCommentsAndCDATA(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "double hyphen in comment", source: "<svg><!--bad--comment--></svg>"},
		{name: "hyphen immediately before comment close", source: "<svg><!--bad---></svg>"},
		{name: "unterminated comment", source: "<svg><!--unfinished</svg>"},
		{name: "unterminated CDATA", source: "<svg><![CDATA[unfinished</svg>"},
		{name: "CDATA terminator outside CDATA", source: "<svg>text]]></svg>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted malformed XML markup: %s", tt.source)
			}
		})
	}
}

func TestParseSVGRejectsXMLDeclarationAfterMarkup(t *testing.T) {
	tests := []string{
		"<!--leading comment--><?xml version=\"1.0\"?><svg/>",
		"<?build ready?><?xml version=\"1.0\"?><svg/>",
		"<svg/><?xml version=\"1.0\"?>",
		"<?XML version=\"1.0\"?><svg/>",
	}
	for _, source := range tests {
		t.Run(source, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(source)); err == nil {
				t.Fatalf("parseSVG() accepted misplaced or incorrectly cased XML declaration: %s", source)
			}
		})
	}
}

// Consolidated from xml_namespace_render_test.go
func TestRenderRespectsNamespaceIdentityAcrossNestedPrefixScopes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<foreign:rect xmlns:foreign="urn:foreign" x="0" width="4" height="4" fill="red"/>
		<g xmlns:p="http://www.w3.org/2000/svg">
			<p:rect x="4" width="4" height="4" fill="green"/>
			<g xmlns:p="urn:foreign">
				<p:rect x="8" width="4" height="4" fill="red"/>
			</g>
			<p:rect x="12" width="4" height="4" fill="blue"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 4

	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	tests := []struct {
		name string
		x    int
		want string
	}{
		{name: "foreign rect does not alias SVG rect", x: 2, want: "transparent"},
		{name: "SVG-prefixed rect renders", x: 6, want: "green"},
		{name: "nested foreign prefix rebinding is isolated", x: 10, want: "transparent"},
		{name: "outer SVG prefix binding is restored", x: 14, want: "blue"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := color.NRGBAModel.Convert(img.At(tt.x, 2)).(color.NRGBA)
			switch tt.want {
			case "transparent":
				if got.A != 0 {
					t.Fatalf("pixel = %#v, want transparent", got)
				}
			case "green":
				if got.G < 100 || got.R > 40 || got.B > 40 || got.A < 240 {
					t.Fatalf("pixel = %#v, want opaque green", got)
				}
			case "blue":
				if got.B < 200 || got.R > 40 || got.G > 40 || got.A < 240 {
					t.Fatalf("pixel = %#v, want opaque blue", got)
				}
			}
		})
	}
}

// Consolidated from xml_expanded_attribute_alias_test.go
func TestParseSVGRejectsDuplicateExpandedAttributesAcrossPrefixAliases(t *testing.T) {
	source := `<svg xmlns:p="urn:shared" xmlns:q="urn:shared" p:role="first" q:role="second"/>`
	if _, err := parseSVG(strings.NewReader(source)); err == nil {
		t.Fatal("parseSVG() accepted two attributes with the same expanded name through different prefixes")
	}
}

func TestParseSVGKeepsUnqualifiedAndNamespacedAttributesDistinct(t *testing.T) {
	source := `<svg xmlns:p="urn:shared" role="plain" p:role="namespaced"/>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	if got := root.attrs["role"]; got != "plain" {
		t.Fatalf("unqualified role = %q, want plain", got)
	}
	if got := root.attrs["{urn:shared}role"]; got != "namespaced" {
		t.Fatalf("namespaced role = %q, want namespaced", got)
	}
}

func TestParseSVGDoesNotApplyDefaultNamespaceToUnqualifiedAttributes(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:s="http://www.w3.org/2000/svg" id="plain" s:id="namespaced"/>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	if got := root.attrs["id"]; got != "plain" {
		t.Fatalf("unqualified id = %q, want plain", got)
	}
	if got := root.attrs["{http://www.w3.org/2000/svg}id"]; got != "namespaced" {
		t.Fatalf("prefixed id = %q, want namespaced", got)
	}
}

func TestParseSVGRejectsDuplicateXMLAttributesAcrossPrefixAliases(t *testing.T) {
	source := `<svg xmlns:meta="http://www.w3.org/XML/1998/namespace" xml:base="assets/" meta:base="../shared/"/>`
	if _, err := parseSVG(strings.NewReader(source)); err == nil {
		t.Fatal("parseSVG() accepted duplicate xml:base attributes through the xml and meta prefixes")
	}
}

// Consolidated from xml_parser_fuzz_test.go
// FuzzParseSVG checks that arbitrary UTF-8 and malformed XML input never
// panics the parser. Successful parses must always produce an SVG root.
func FuzzParseSVG(f *testing.F) {
	seeds := []string{
		"<svg/>",
		"<svg xmlns=\"http://www.w3.org/2000/svg\"><g id=\"x\"/></svg>",
		"<?xml version=\"1.0\" encoding=\"UTF-8\"?><svg/>",
		"<svg id=\"&amp;&#65;&#x42;\"/>",
		"<svg xmlns:p=\"urn:example\" p:id=\"x\"/>",
		"<svg><g></svg>",
		"<svg id=\"&unknown;\"/>",
		"<svg><!-- unterminated",
		"<!DOCTYPE svg><svg/>",
		"<svg>\x01</svg>",
		"<svg>" + strings.Repeat("<g>", maxSVGElementDepth) + strings.Repeat("</g>", maxSVGElementDepth) + "</svg>",
		"<svg" + strings.Repeat(" a=\"x\"", maxSVGAttributesPerElement+1) + "/>",
		"<!UNKNOWN declaration><svg/>",
		"<!ELEMENT svg EMPTY><svg/>",
		"<svg xmlns:xml=\"urn:invalid\"/>",
		"<svg xmlns:p=\"http://www.w3.org/2000/xmlns/\"/>",
		"<?XmL version=\"1.0\"?><svg/>",
		"<svg xmlns:a=\"urn:shared\" xmlns:b=\"urn:shared\" a:id=\"1\" b:id=\"2\"/>",
		"<svg xmlns:p=\"urn:outer\"><g xmlns:p=\"urn:inner\"><p:rect/></g><p:rect/></svg>",
		"<svg><a:b:c/></svg>",
		"<svg p:rect=\"x\"/>",
		"<svg xmlns:p=\"urn:outer\"><g xmlns:p=\"\"><p:rect/></g></svg>",
		"<svg xmlns:a=\"urn:same\" xmlns:b=\"urn:same\" a:id=\"1\" b:id=\"2\"/>",
		"<svg xmlns=\"urn:foreign\"><g xmlns=\"\"><rect/></g></svg>",
		"<svg xmlns:p=\"urn:outer\"><g xmlns:p=\"urn:inner\" p:id=\"x\"/></svg>",
		"",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		root, err := parseSVG(strings.NewReader(input))
		if err == nil {
			if root == nil {
				t.Fatal("parseSVG() returned a nil root without an error")
			}
			if root.name != "svg" {
				t.Fatalf("successful parse returned root %q, want svg", root.name)
			}
		}
	})
}

// Consolidated from xml_structural_limits_test.go
func TestParseSVGElementDepthLimitBoundary(t *testing.T) {
	accepted := "<svg>" + strings.Repeat("<g>", maxSVGElementDepth-1) +
		strings.Repeat("</g>", maxSVGElementDepth-1) + "</svg>"
	if _, err := parseSVG(strings.NewReader(accepted)); err != nil {
		t.Fatalf("parseSVG() rejected exactly %d nested elements: %v", maxSVGElementDepth, err)
	}

	rejected := "<svg>" + strings.Repeat("<g>", maxSVGElementDepth) +
		strings.Repeat("</g>", maxSVGElementDepth) + "</svg>"
	if _, err := parseSVG(strings.NewReader(rejected)); err != ErrDocumentTooComplex {
		t.Fatalf("parseSVG() error at depth limit = %v, want %v", err, ErrDocumentTooComplex)
	}
}

func TestParseSVGAttributeCountLimitBoundary(t *testing.T) {
	var accepted strings.Builder
	accepted.WriteString("<svg")
	for i := 0; i < maxSVGAttributesPerElement; i++ {
		accepted.WriteString(" a")
		accepted.WriteString(strconv.Itoa(i))
		accepted.WriteString("=\"x\"")
	}
	accepted.WriteString("/>")
	if _, err := parseSVG(strings.NewReader(accepted.String())); err != nil {
		t.Fatalf("parseSVG() rejected exactly %d attributes: %v", maxSVGAttributesPerElement, err)
	}

	rejected := accepted.String()
	rejected = strings.TrimSuffix(rejected, "/>") + " overflow=\"x\"/>"
	if _, err := parseSVG(strings.NewReader(rejected)); err != ErrDocumentTooComplex {
		t.Fatalf("parseSVG() error above attribute limit = %v, want %v", err, ErrDocumentTooComplex)
	}
}

func TestParseSVGElementCountLimitBoundary(t *testing.T) {
	accepted := "<svg>" + strings.Repeat("<g/>", maxSVGElementCount-1) + "</svg>"
	if _, err := parseSVG(strings.NewReader(accepted)); err != nil {
		t.Fatalf("parseSVG() rejected exactly %d elements: %v", maxSVGElementCount, err)
	}

	rejected := "<svg>" + strings.Repeat("<g/>", maxSVGElementCount) + "</svg>"
	if _, err := parseSVG(strings.NewReader(rejected)); err != ErrDocumentTooComplex {
		t.Fatalf("parseSVG() error above element-count limit = %v, want %v", err, ErrDocumentTooComplex)
	}
}

// Consolidated from xml_expanded_attribute_names_test.go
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

// --- Consolidated from xml_attribute_validation_test.go ---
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

// --- Consolidated from xml_document_integrity_test.go ---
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

// --- Consolidated from xml_element_namespace_test.go ---
func TestParseSVGDistinguishesForeignNamespaceElements(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign"><foreign:rect width="2" height="2"/></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	foreign := root.children[0]
	if got, want := foreign.name, "{urn:example:foreign}rect"; got != want {
		t.Fatalf("foreign element name = %q, want %q", got, want)
	}
	if got, want := foreign.namespaceURI, "urn:example:foreign"; got != want {
		t.Fatalf("foreign element namespace = %q, want %q", got, want)
	}

	// Foreign-namespace content is retained for XML identity but ignored by
	// the SVG renderer rather than treated as an unsupported SVG primitive.
	img, err := Render([]byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign" width="2" height="2"><foreign:rect width="2" height="2"/></svg>`), Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("Render() foreign namespace content: %v", err)
	}
	if got := img.RGBAAt(0, 0).A; got != 0 {
		t.Fatalf("foreign namespace content alpha = %d, want transparent", got)
	}
}

func TestParseSVGAcceptsExplicitSVGElementNamespace(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg:svg xmlns:svg="http://www.w3.org/2000/svg"><svg:rect width="1" height="1"/></svg:svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	if got := root.name; got != "svg" {
		t.Fatalf("root name = %q, want svg", got)
	}
	if got := root.children[0].name; got != "rect" {
		t.Fatalf("child name = %q, want rect", got)
	}
}

func TestParseSVGRejectsForeignNamespaceRoot(t *testing.T) {
	_, err := parseSVG(strings.NewReader(`<foreign:svg xmlns:foreign="urn:example:foreign"/>`))
	if err == nil || !strings.Contains(err.Error(), "root element must be svg") {
		t.Fatalf("parseSVG() error = %v, want foreign root rejection", err)
	}
}

func TestParseSVGDoesNotTreatExplicitlyUnnamespacedDescendantsAsSVG(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:svg="http://www.w3.org/2000/svg">
		<g xmlns=""><rect width="1" height="1"/><svg:rect width="1" height="1"/></g>
		<rect width="1" height="1"/>
	</svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	group := root.children[0]
	if got := group.name; got != "g" {
		t.Fatalf("namespace-reset group local name = %q, want g", got)
	}
	if got := group.namespaceURI; got != "" || !group.foreignNamespace {
		t.Fatalf("namespace-reset group identity = (%q, foreign=%t), want no namespace and foreign", got, group.foreignNamespace)
	}
	if got := group.children[0].name; got != "rect" {
		t.Fatalf("namespace-reset child local name = %q, want rect", got)
	}
	if got := group.children[0].namespaceURI; got != "" || !group.children[0].foreignNamespace {
		t.Fatalf("namespace-reset child identity = (%q, foreign=%t), want no namespace and foreign", got, group.children[0].foreignNamespace)
	}
	if got := group.children[1].namespaceURI; got != svgNamespaceURI || group.children[1].foreignNamespace {
		t.Fatalf("explicitly prefixed SVG child identity = (%q, foreign=%t), want SVG namespace", got, group.children[1].foreignNamespace)
	}
	if got := root.children[1].namespaceURI; got != svgNamespaceURI || root.children[1].foreignNamespace {
		t.Fatalf("SVG child after namespace reset identity = (%q, foreign=%t), want SVG namespace", got, root.children[1].foreignNamespace)
	}
}

func TestRenderIgnoresExplicitlyUnnamespacedSubtreeInsideSVGDocument(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2"><g xmlns=""><rect width="2" height="2" fill="red"/></g><rect width="1" height="1" fill="blue"/></svg>`)
	img, err := Render(source, Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("Render() namespace-reset subtree: %v", err)
	}
	if got := img.RGBAAt(0, 0); got.B != 255 || got.A != 255 {
		t.Fatalf("valid SVG sibling pixel = %#v, want opaque blue", got)
	}
	if got := img.RGBAAt(1, 1).A; got != 0 {
		t.Fatalf("namespace-reset subtree pixel alpha = %d, want transparent", got)
	}
}

func TestParseSVGRetainsLegacyNoNamespaceDocumentCompatibility(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg><g><rect width="1" height="1"/></g></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() legacy document error = %v", err)
	}
	if got := root.children[0].name; got != "g" {
		t.Fatalf("legacy group name = %q, want g", got)
	}
	if got := root.children[0].children[0].name; got != "rect" {
		t.Fatalf("legacy rect name = %q, want rect", got)
	}
}

func TestParseSVGRejectsNonWhitespaceOutsideRoot(t *testing.T) {
	for _, source := range []string{
		`before<svg xmlns="http://www.w3.org/2000/svg"/>`,
		`<svg xmlns="http://www.w3.org/2000/svg"/>after`,
		`<svg xmlns="http://www.w3.org/2000/svg"/>trailing<svg xmlns="http://www.w3.org/2000/svg"/>`,
	} {
		t.Run(source, func(t *testing.T) {
			_, err := parseSVG(strings.NewReader(source))
			if err == nil {
				t.Fatal("parseSVG() accepted non-whitespace content outside the root element")
			}
		})
	}
}

func TestParseSVGIgnoresXMLMiscAndCDATAWithinRoot(t *testing.T) {
	source := `<?xml version="1.0"?>
<!-- before root -->
<svg xmlns="http://www.w3.org/2000/svg">
	<?renderer keep?>
	<desc><![CDATA[description text]]></desc>
</svg>
<!-- after root -->`
	if _, err := parseSVG(strings.NewReader(source)); err != nil {
		t.Fatalf("parseSVG() rejected legal XML comments, processing instruction, or CDATA: %v", err)
	}
}

// --- Consolidated from xml_limits_test.go ---
func nestedSVG(elementDepth int) string {
	var b strings.Builder
	b.Grow(elementDepth*8)
	for i := 0; i < elementDepth; i++ {
		if i == 0 {
			b.WriteString("<svg>")
		} else {
			b.WriteString("<g>")
		}
	}
	for i := elementDepth - 1; i >= 0; i-- {
		if i == 0 {
			b.WriteString("</svg>")
		} else {
			b.WriteString("</g>")
		}
	}
	return b.String()
}

func countedSVG(elementCount int) string {
	var b strings.Builder
	b.Grow(elementCount*7 + 11)
	b.WriteString("<svg>")
	for i := 1; i < elementCount; i++ {
		b.WriteString("<g/>")
	}
	b.WriteString("</svg>")
	return b.String()
}

func attributedSVG(attributeCount int) string {
	var b strings.Builder
	b.WriteString("<svg")
	for i := 0; i < attributeCount; i++ {
		fmt.Fprintf(&b, " a%d=\"v\"", i)
	}
	b.WriteString("/>")
	return b.String()
}

func TestParseSVGElementDepthLimitBoundaryXMLConsolidated2(t *testing.T) {
	if _, err := parseSVG(strings.NewReader(nestedSVG(maxSVGElementDepth))); err != nil {
		t.Fatalf("parseSVG() rejected depth limit %d: %v", maxSVGElementDepth, err)
	}
	_, err := parseSVG(strings.NewReader(nestedSVG(maxSVGElementDepth + 1)))
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("parseSVG() error at depth %d = %v, want ErrDocumentTooComplex", maxSVGElementDepth+1, err)
	}
}

func TestParseSVGElementCountLimitBoundaryXMLConsolidated2(t *testing.T) {
	if _, err := parseSVG(strings.NewReader(countedSVG(maxSVGElementCount))); err != nil {
		t.Fatalf("parseSVG() rejected element count limit %d: %v", maxSVGElementCount, err)
	}
	_, err := parseSVG(strings.NewReader(countedSVG(maxSVGElementCount + 1)))
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("parseSVG() error at element count %d = %v, want ErrDocumentTooComplex", maxSVGElementCount+1, err)
	}
}

func TestParseSVGAttributeCountLimitBoundaryXMLConsolidated2(t *testing.T) {
	if _, err := parseSVG(strings.NewReader(attributedSVG(maxSVGAttributesPerElement))); err != nil {
		t.Fatalf("parseSVG() rejected attribute limit %d: %v", maxSVGAttributesPerElement, err)
	}
	_, err := parseSVG(strings.NewReader(attributedSVG(maxSVGAttributesPerElement + 1)))
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("parseSVG() error at attribute count %d = %v, want ErrDocumentTooComplex", maxSVGAttributesPerElement+1, err)
	}
}

// --- Consolidated from xml_namespace_reserved_scope_test.go ---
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
	if got := root.children[0].name; got != "g" {
		t.Fatalf("nested g name = %q, want SVG expanded name", got)
	}
	if got := root.children[0].children[0].name; got != "foreign" {
		t.Fatalf("unqualified child name = %q, want foreign", got)
	}
	if got := root.children[1].name; got != "rect" {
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

// --- Consolidated from xml_namespace_scope_test.go ---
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
	unqualified := root.children[0].children[0]
	if unqualified.name != "rect" || unqualified.namespaceURI != "" || !unqualified.foreignNamespace {
		t.Fatalf("unqualified nested rect identity = (name=%q, namespace=%q, foreign=%t), want no-namespace foreign rect", unqualified.name, unqualified.namespaceURI, unqualified.foreignNamespace)
	}
	restored := root.children[1]
	if restored.name != "rect" || restored.namespaceURI != svgNamespaceURI || restored.foreignNamespace {
		t.Fatalf("restored SVG rect identity = (name=%q, namespace=%q, foreign=%t), want SVG rect", restored.name, restored.namespaceURI, restored.foreignNamespace)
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

// --- Consolidated from xml_qname_validation_test.go ---
func TestIsXMLNCName(t *testing.T) {
	tests := []struct {
		name string
		value string
		want bool
	}{
		{name: "ASCII name", value: "svgElement", want: true},
		{name: "underscore start", value: "_private", want: true},
		{name: "hyphen and period after start", value: "svg-icon.v2", want: true},
		{name: "digits after start", value: "path2", want: true},
		{name: "Unicode start", value: "图形", want: true},
		{name: "combining mark after start", value: "a\u0301", want: true},
		{name: "empty", value: "", want: false},
		{name: "leading digit", value: "2path", want: false},
		{name: "leading hyphen", value: "-path", want: false},
		{name: "colon", value: "a:b", want: false},
		{name: "space", value: "a b", want: false},
		{name: "invalid punctuation", value: "a@b", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isXMLNCName(tt.value); got != tt.want {
				t.Fatalf("isXMLNCName(%q) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}

func TestParseSVGRejectsMalformedQualifiedNames(t *testing.T) {
	tests := []struct {
		name string
		source string
	}{
		{name: "multiple colons in element name", source: "<a:b:c/>"},
		{name: "multiple colons in attribute name", source: "<svg a:b:c=\"value\"/>"},
		{name: "digit-leading namespace prefix", source: "<1bad:svg xmlns:1bad=\"urn:test\"/>"},
		{name: "digit-leading local element name", source: "<svg><p:1bad xmlns:p=\"urn:test\"/></svg>"},
		{name: "colon in local attribute name", source: "<svg xmlns:p=\"urn:test\" p:a:b=\"value\"/>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted malformed qualified name: %s", tt.source)
			}
		})
	}
}

func TestParseSVGAcceptsUnicodeQualifiedNames(t *testing.T) {
	source := "<svg xmlns:图形=\"urn:shapes\"><图形:路径 图形:编号=\"1\"/></svg>"
	if _, err := parseSVG(strings.NewReader(source)); err != nil {
		t.Fatalf("parseSVG() rejected legal Unicode qualified names: %v", err)
	}
}

// --- Consolidated from xml_raw_namespace_prefix_test.go ---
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

// --- Consolidated from xml_space_language_attribute_test.go ---
func TestParseSVGPreservesXMLSpaceAndLangPerElement(t *testing.T) {
	source := `<svg xml:space="preserve" xml:lang="en"><g xml:space="default"><rect/></g><circle xml:lang="fr"/></svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected XML namespace attributes: %v", err)
	}

	const xmlNS = "http://www.w3.org/XML/1998/namespace"
	if got := root.attrs["{"+xmlNS+"}space"]; got != "preserve" {
		t.Fatalf("root xml:space = %q, want preserve", got)
	}
	if got := root.attrs["{"+xmlNS+"}lang"]; got != "en" {
		t.Fatalf("root xml:lang = %q, want en", got)
	}

	group := root.children[0]
	if got := group.attrs["{"+xmlNS+"}space"]; got != "default" {
		t.Fatalf("group xml:space = %q, want default", got)
	}
	if _, exists := group.attrs["{"+xmlNS+"}lang"]; exists {
		t.Fatal("parser copied inherited xml:lang onto a child instead of preserving per-element declarations")
	}

	if got := root.children[1].attrs["{"+xmlNS+"}lang"]; got != "fr" {
		t.Fatalf("circle xml:lang = %q, want fr", got)
	}
	if _, exists := root.children[1].attrs["{"+xmlNS+"}space"]; exists {
		t.Fatal("parser copied inherited xml:space onto a sibling")
	}
}

func TestParseSVGPreservesXMLBasePerElement(t *testing.T) {
	source := `<svg xml:base="assets/"><g xml:base="../shared/"><rect/></g><circle/></svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected xml:base: %v", err)
	}

	const xmlBase = "{http://www.w3.org/XML/1998/namespace}base"
	if got := root.attrs[xmlBase]; got != "assets/" {
		t.Fatalf("root xml:base = %q, want assets/", got)
	}
	group := root.children[0]
	if got := group.attrs[xmlBase]; got != "../shared/" {
		t.Fatalf("group xml:base = %q, want ../shared/", got)
	}
	if _, exists := group.children[0].attrs[xmlBase]; exists {
		t.Fatal("parser synthesized inherited xml:base onto a descendant")
	}
	if _, exists := root.children[1].attrs[xmlBase]; exists {
		t.Fatal("parser synthesized inherited xml:base onto a sibling")
	}
}

func TestParseSVGRejectsXMLNamespaceAliasPrefix(t *testing.T) {
	// The XML namespace URI is reserved for the literal "xml" prefix.
	// Namespaces in XML forbids binding it to an arbitrary alias.
	source := `<svg xmlns:meta="http://www.w3.org/XML/1998/namespace" meta:base="assets/" meta:lang="en" meta:space="preserve"/>`
	if _, err := parseSVG(strings.NewReader(source)); err == nil || !strings.Contains(err.Error(), "reserved XML namespace") {
		t.Fatalf("parseSVG() error = %v, want reserved XML namespace rejection", err)
	}
}

func TestParseSVGPreservesXMLAttributesOnForeignNamespaceElements(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:f="urn:foreign"><f:widget xml:base="data/" xml:lang="ja" xml:space="preserve"/></svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected XML attributes on a foreign-namespace element: %v", err)
	}
	if len(root.children) != 1 {
		t.Fatalf("root has %d children, want 1", len(root.children))
	}
	foreign := root.children[0]
	if foreign.name != "{urn:foreign}widget" {
		t.Fatalf("foreign element name = %q, want {urn:foreign}widget", foreign.name)
	}

	const xmlNS = "{http://www.w3.org/XML/1998/namespace}"
	for name, want := range map[string]string{
		xmlNS + "base":  "data/",
		xmlNS + "lang":  "ja",
		xmlNS + "space": "preserve",
	} {
		if got := foreign.attrs[name]; got != want {
			t.Errorf("foreign element attribute %q = %q, want %q", name, got, want)
		}
	}
}

func TestRenderIgnoresUnqualifiedSubtreeAfterDefaultNamespaceReset(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2"><g xmlns=""><rect width="2" height="2" fill="red"/></g><rect width="2" height="2" fill="blue"/></svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(source), dst); err != nil {
		t.Fatalf("renderDocument() rejected unqualified subtree: %v", err)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("pixel after unqualified subtree = %#v, want SVG sibling blue", got)
	}
}

func TestParseSVGResetsDefaultNamespaceWithoutResettingXMLAttributeNamespace(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg"><foreign xmlns=""><item xml:lang="en"/></foreign></svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected a default namespace reset: %v", err)
	}
	if len(root.children) != 1 {
		t.Fatalf("root has %d children, want 1", len(root.children))
	}
	foreign := root.children[0]
	if foreign.name != "foreign" || !foreign.foreignNamespace {
		t.Fatalf("element after xmlns reset = %q, want unqualified foreign", foreign.name)
	}
	if len(foreign.children) != 1 {
		t.Fatalf("foreign element has %d children, want 1", len(foreign.children))
	}
	item := foreign.children[0]
	if item.name != "item" || !item.foreignNamespace {
		t.Fatalf("unprefixed child after xmlns reset = %q, want unqualified item", item.name)
	}
	const xmlLang = "{http://www.w3.org/XML/1998/namespace}lang"
	if got := item.attrs[xmlLang]; got != "en" {
		t.Fatalf("xml:lang after default namespace reset = %q, want en", got)
	}
	if _, ok := item.attrs["lang"]; ok {
		t.Fatal("xml:lang was incorrectly stored as an unqualified attribute")
	}
}

// L997: expanded namespace identity must survive parsing for both elements and
// attributes. Only the standard XLink href namespace is normalized to its
// legacy lookup key; arbitrary foreign attributes remain disjoint from SVG
// attributes even when they share a local name.
func TestParseSVGPreservesForeignNamespaceIdentityForElementsAndAttributes(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg"
		xmlns:a="urn:extension" xmlns:b="urn:extension"
		xmlns:xlink="http://www.w3.org/1999/xlink" xmlns:ext="urn:other">
		<rect id="target" fill="green" a:fill="red" ext:href="#not-xlink" xlink:href="#target"/>
		<a:widget b:role="custom" a:href="#foreign"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected foreign namespace identity fixture: %v", err)
	}
	if len(root.children) != 2 {
		t.Fatalf("root has %d children, want 2", len(root.children))
	}
	rect, widget := root.children[0], root.children[1]
	if rect.name != "rect" || rect.namespaceURI != svgNamespaceURI {
		t.Fatalf("SVG rect expanded name = %q", rect.name)
	}
	if got := rect.attrs["fill"]; got != "green" {
		t.Fatalf("unqualified fill = %q, want green", got)
	}
	if got := rect.attrs["{urn:extension}fill"]; got != "red" {
		t.Fatalf("foreign fill attribute = %q, want red", got)
	}
	if got := rect.attrs["{urn:other}href"]; got != "#not-xlink" {
		t.Fatalf("foreign href attribute = %q, want #not-xlink", got)
	}
	if got := rect.attrs["xlink:href"]; got != "#target" {
		t.Fatalf("XLink href = %q, want #target", got)
	}
	if got := widget.name; got != "{urn:extension}widget" {
		t.Fatalf("foreign element expanded name = %q", got)
	}
	if got := widget.attrs["{urn:extension}role"]; got != "custom" {
		t.Fatalf("foreign element attribute expanded name value = %q, want custom", got)
	}
	if got := widget.attrs["{urn:extension}href"]; got != "#foreign" {
		t.Fatalf("foreign href = %q, want #foreign", got)
	}
}


// L2158 baseline: ordinary SVG text character data is currently only signaled
// through hasText; its source-order payload is not retained. Keep this test
// until the ordered text-content model replaces the legacy representation.
func TestParseSVGTextContentBaselineDoesNotRetainOrderedCharacterData(t *testing.T) {
	source := `<svg><text>before<tspan>middle</tspan>after<![CDATA[tail]]><!--ignored--></text></svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected text-content baseline fixture: %v", err)
	}
	if len(root.children) != 1 || root.children[0].name != "text" {
		t.Fatalf("root text children = %#v, want one text element", root.children)
	}
	textNode := root.children[0]
	if !textNode.hasText {
		t.Fatal("text element hasText = false, want true")
	}
	if textNode.text != "" {
		t.Fatalf("ordinary SVG text payload = %q, want current baseline empty value", textNode.text)
	}
	if len(textNode.content) != 0 {
		t.Fatalf("ordinary SVG ordered content length = %d, want current baseline 0", len(textNode.content))
	}
	if len(textNode.children) != 1 || textNode.children[0].name != "tspan" {
		t.Fatalf("text child elements = %#v, want the single tspan child", textNode.children)
	}
	span := textNode.children[0]
	if !span.hasText || span.text != "" || len(span.content) != 0 {
		t.Fatalf("tspan text baseline = {hasText:%v text:%q content:%d}, want {true, empty, 0}", span.hasText, span.text, len(span.content))
	}
}


func TestAssignEffectiveBaseURIsInheritsXMLBaseWithoutMutatingAttributes(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xml:base="assets/"><g xml:base="../shared/"><rect/></g><circle/></svg>`))
	if err != nil { t.Fatal(err) }
	base, err := parseDocumentBaseURI("https://example.test/docs/main.svg")
	if err != nil { t.Fatal(err) }
	if err := assignEffectiveBaseURIs(root, base); err != nil { t.Fatal(err) }
	if got, want := root.effectiveBaseURI, "https://example.test/docs/assets/"; got != want { t.Fatalf("root base = %q, want %q", got, want) }
	if got, want := root.children[0].effectiveBaseURI, "https://example.test/docs/shared/"; got != want { t.Fatalf("group base = %q, want %q", got, want) }
	if got, want := root.children[0].children[0].effectiveBaseURI, "https://example.test/docs/shared/"; got != want { t.Fatalf("rect base = %q, want %q", got, want) }
	if got, want := root.children[1].effectiveBaseURI, "https://example.test/docs/assets/"; got != want { t.Fatalf("sibling base = %q, want %q", got, want) }
	if _, ok := root.children[0].children[0].attrs[xmlBaseAttribute]; ok { t.Fatal("inherited xml:base was synthesized into authored attributes") }
}

func TestAssignEffectiveBaseURIsResolvesAbsoluteAndQueryReferences(t *testing.T) {
	source := `<svg xml:base="https://example.test/a/b.svg?old#document"><g xml:base="../assets/"><rect xml:base="?v=2"/><circle xml:base="#shape"/></g><path xml:base=""/></svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() rejected XML Base URI references: %v", err)
	}
	if err := assignEffectiveBaseURIs(root, nil); err != nil {
		t.Fatalf("assignEffectiveBaseURIs() error = %v", err)
	}

	cases := []struct {
		name string
		node *svgNode
		want string
	}{
		{"absolute root", root, "https://example.test/a/b.svg?old#document"},
		{"relative path", root.children[0], "https://example.test/assets/"},
		{"query-only reference", root.children[0].children[0], "https://example.test/assets/?v=2"},
		{"fragment-only reference", root.children[0].children[1], "https://example.test/assets/#shape"},
		{"empty reference inherits", root.children[1], "https://example.test/a/b.svg?old#document"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.node.effectiveBaseURI; got != tc.want {
				t.Errorf("effectiveBaseURI = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAssignEffectiveBaseURIsPreservesRelativeBaseWithoutDocumentBase(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xml:base="assets/"><g xml:base="../shared/"/></svg>`))
	if err != nil { t.Fatal(err) }
	if err := assignEffectiveBaseURIs(root, nil); err != nil { t.Fatal(err) }
	if got, want := root.children[0].effectiveBaseURI, "shared/"; got != want { t.Fatalf("relative effective base = %q, want %q", got, want) }
}


func TestRenderValidatesBaseURIAndXMLBase(t *testing.T) {
	for _, base := range []string{"relative/document.svg", "https://example.test/bad path.svg"} {
		_, err := Render([]byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), Options{Width: 2, Height: 2, BaseURI: base})
		if !errors.Is(err, ErrInvalidBaseURI) {
			t.Errorf("Render(BaseURI=%q) error = %v, want ErrInvalidBaseURI", base, err)
		}
	}
	_, err := Render([]byte(`<svg xmlns="http://www.w3.org/2000/svg" xml:base="bad path/"/>`), Options{Width: 2, Height: 2, BaseURI: "https://example.test/main.svg"})
	if err == nil || !strings.Contains(err.Error(), "resolve XML Base") {
		t.Errorf("Render() with malformed xml:base error = %v, want XML Base resolution error", err)
	}
	if _, err := Render([]byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), Options{Width: 2, Height: 2}); err != nil {
		t.Errorf("Render() with empty BaseURI = %v, want compatibility success", err)
	}
}


// TestParseSVGSupportsUTF16BOMAndSignatureAutodetection verifies the XML-required UTF-16
// encodings are decoded before token parsing and retain non-ASCII attribute data.
func TestParseSVGSupportsUTF16ByteOrderMarks(t *testing.T) {
	for _, tc := range []struct {
		name string
		order binary.ByteOrder
		bom []byte
	}{
		{name: "big endian", order: binary.BigEndian, bom: []byte{0xFE, 0xFF}},
		{name: "little endian", order: binary.LittleEndian, bom: []byte{0xFF, 0xFE}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := []rune(`<?xml version="1.0" encoding="UTF-16"?><svg title="雪😀"/>`)
			data := append([]byte(nil), tc.bom...)
			for _, r := range source {
				for _, unit := range utf16.Encode([]rune{r}) {
					var pair [2]byte
					tc.order.PutUint16(pair[:], unit)
					data = append(data, pair[:]...)
				}
			}
			root, err := parseSVG(bytes.NewReader(data))
			if err != nil { t.Fatalf("parseSVG(UTF-16) error = %v", err) }
			if got, want := root.attrs["title"], "雪😀"; got != want { t.Fatalf("title = %q, want %q", got, want) }
		})
	}
}

// TestParseSVGSupportsUTF16DeclarationSignatureWithoutBOM covers the XML
// Appendix F byte signatures when the XML declaration itself identifies UTF-16.
func TestParseSVGSupportsUTF16DeclarationSignatureWithoutBOM(t *testing.T) {
	for _, tc := range []struct {
		name string
		order binary.ByteOrder
	}{
		{name: "big endian", order: binary.BigEndian},
		{name: "little endian", order: binary.LittleEndian},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := []rune(`<?xml version="1.0" encoding="UTF-16"?><svg title="雪😀"/>`)
			var data []byte
			for _, r := range source {
				for _, unit := range utf16.Encode([]rune{r}) {
					var pair [2]byte
					tc.order.PutUint16(pair[:], unit)
					data = append(data, pair[:]...)
				}
			}
			root, err := parseSVG(bytes.NewReader(data))
			if err != nil { t.Fatalf("parseSVG(UTF-16 signature) error = %v", err) }
			if got, want := root.attrs["title"], "雪😀"; got != want {
				t.Fatalf("title = %q, want %q", got, want)
			}
		})
	}
}

// TestParseSVGSupportsUTF16RootSignatureWithoutBOM covers UTF-16 SVG documents
// whose first markup is the root element rather than an XML declaration.
func TestParseSVGSupportsUTF16RootSignatureWithoutBOM(t *testing.T) {
	for _, tc := range []struct {
		name string
		order binary.ByteOrder
	}{
		{name: "big endian", order: binary.BigEndian},
		{name: "little endian", order: binary.LittleEndian},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var data []byte
			for _, r := range []rune(`<svg title="雪😀"/>`) {
				for _, unit := range utf16.Encode([]rune{r}) {
					var pair [2]byte
					tc.order.PutUint16(pair[:], unit)
					data = append(data, pair[:]...)
				}
			}
			root, err := parseSVG(bytes.NewReader(data))
			if err != nil { t.Fatalf("parseSVG(UTF-16 root signature) error = %v", err) }
			if got, want := root.attrs["title"], "雪😀"; got != want {
				t.Fatalf("title = %q, want %q", got, want)
			}
		})
	}
}
// TestParseSVGRejectsMalformedUTF16AndEncodingMismatch ensures malformed
// code-unit sequences and contradictory declarations fail closed.
func TestParseSVGRejectsMalformedUTF16AndEncodingMismatch(t *testing.T) {
	for _, tc := range []struct { name string; data []byte }{
		{name: "odd trailing byte", data: []byte{0xFE, 0xFF, 0x00, 0x3C, 0x00}},
		{name: "unpaired high surrogate", data: []byte{0xFE, 0xFF, 0xD8, 0x00}},
		{name: "unpaired low surrogate", data: []byte{0xFF, 0xFE, 0x00, 0xDC}},
		{name: "declaration mismatch", data: func() []byte {
			var out []byte
			for _, r := range []rune(`<?xml version="1.0" encoding="UTF-8"?><svg/>`) {
				out = append(out, 0xFE, 0xFF, byte(r>>8), byte(r))
			}
			return out
		}()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseSVG(bytes.NewReader(tc.data)); err == nil { t.Fatal("parseSVG() accepted malformed or mismatched UTF-16 input") }
		})
	}
}


// XML 1.0 forbids numeric references to surrogate code points and noncharacters.
type xmlTestChunkReader struct {
	reader io.Reader
	chunkSize int
}

func (r *xmlTestChunkReader) Read(p []byte) (int, error) {
	if len(p) > r.chunkSize {
		p = p[:r.chunkSize]
	}
	return r.reader.Read(p)
}

func TestParseSVGDoesNotExpandNumericReferencesInUTF16MarkupLiterals(t *testing.T) {
	source := []rune(`<?xml version="1.0" encoding="UTF-16"?><?probe value="&#X41;"?><svg id="&#65;" data-single='&#66;' data-gt='a>b&#68;' data-entity="&amp;" data-escaped="&amp;#65;"><!-- &#X41; --><![CDATA[&#X41;]]><?inside &#X41;?><style>&#67;&amp;<![CDATA[&#69;]]>&amp;#70;</style></svg>`)
	data := []byte{0xFE, 0xFF}
	for _, r := range source {
		for _, unit := range utf16.Encode([]rune{r}) {
			var pair [2]byte
			binary.BigEndian.PutUint16(pair[:], unit)
			data = append(data, pair[:]...)
		}
	}
	for _, chunkSize := range []int{1, 2, 3, 7, 64} {
		t.Run(fmt.Sprintf("chunk-%d", chunkSize), func(t *testing.T) {
			root, err := parseSVG(&xmlTestChunkReader{
				reader: bytes.NewReader(data),
				chunkSize: chunkSize,
			})
			if err != nil {
				t.Fatalf("parseSVG(UTF-16) rejected character-reference-looking markup literals: %v", err)
			}
			if got := root.attrs["id"]; got != "A" {
				t.Fatalf("attribute id = %q, want A", got)
			}
			if got := root.attrs["data-single"]; got != "B" {
				t.Fatalf("single-quoted attribute = %q, want B", got)
			}
			if got := root.attrs["data-gt"]; got != "a>bD" {
				t.Fatalf("quoted attribute containing > = %q, want a>bD", got)
			}
			if got := root.attrs["data-entity"]; got != "&" {
				t.Fatalf("predefined entity attribute = %q, want &", got)
			}
			if got := root.attrs["data-escaped"]; got != "&#65;" { t.Fatalf("escaped numeric-looking attribute = %q, want literal &#65;", got) }
			gotStyleText := ""
			gotStyleName := ""
			if len(root.children) > 0 {
				gotStyleName = root.children[0].name
				gotStyleText = root.children[0].text
			}
			if len(root.children) != 1 || gotStyleName != "style" || gotStyleText != "C&&#69;&#70;" {
				t.Fatalf("style character-reference content: children=%d first-name=%q first-text=%q, want one style child with text %q", len(root.children), gotStyleName, gotStyleText, "C&&#69;&#70;")
			}
		})
	}
}

func TestParseSVGDoesNotExpandNumericReferencesInMarkupLiterals(t *testing.T) {
	// XML character references are recognized in text and attribute values,
	// but remain literal in comments, CDATA sections, and processing instructions.
	source := `<?probe value="&#X41;"?><svg id="&#65;" data-single='&#66;' data-gt='a>b&#68;' data-entity="&amp;" data-escaped="&amp;#65;"><!-- &#X41; --><![CDATA[&#X41;]]><?inside &#X41;?><style>&#67;&amp;<![CDATA[&#69;]]>&amp;#70;</style></svg>`
	for _, chunkSize := range []int{1, 2, 3, 7, 64} {
		t.Run(fmt.Sprintf("chunk-%d", chunkSize), func(t *testing.T) {
			root, err := parseSVG(&xmlTestChunkReader{
				reader: strings.NewReader(source),
				chunkSize: chunkSize,
			})
			if err != nil {
				t.Fatalf("parseSVG() rejected character-reference-looking text in markup literals: %v", err)
			}
			if got := root.attrs["id"]; got != "A" {
				t.Fatalf("attribute id = %q, want A", got)
			}
			if got := root.attrs["data-single"]; got != "B" {
				t.Fatalf("single-quoted attribute = %q, want B", got)
			}
			if got := root.attrs["data-gt"]; got != "a>bD" {
				t.Fatalf("quoted attribute containing > = %q, want a>bD", got)
			}
			if got := root.attrs["data-entity"]; got != "&" {
				t.Fatalf("predefined entity attribute = %q, want &", got)
			}
			if got := root.attrs["data-escaped"]; got != "&#65;" { t.Fatalf("escaped numeric-looking attribute = %q, want literal &#65;", got) }
			gotStyleText := ""
			gotStyleName := ""
			if len(root.children) > 0 {
				gotStyleName = root.children[0].name
				gotStyleText = root.children[0].text
			}
			if len(root.children) != 1 || gotStyleName != "style" || gotStyleText != "C&&#69;&#70;" {
				t.Fatalf("style character-reference content: children=%d first-name=%q first-text=%q, want one style child with text %q", len(root.children), gotStyleName, gotStyleText, "C&&#69;&#70;")
			}
		})
	}
}

func TestParseSVGRejectsInvalidNumericReferencesInTextAndQuotedAttributesAcrossChunks(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
	}{
		{name: "character data", source: `<svg>&#X41;</svg>`},
		{name: "double-quoted attribute", source: `<svg id="&#X41;"/>`},
		{name: "single-quoted attribute", source: `<svg id='&#X41;'/>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, chunkSize := range []int{1, 2, 3, 7, 64} {
				t.Run(fmt.Sprintf("chunk-%d", chunkSize), func(t *testing.T) {
					if _, err := parseSVG(&xmlTestChunkReader{
						reader: strings.NewReader(tc.source),
						chunkSize: chunkSize,
					}); err == nil {
						t.Fatalf("parseSVG() accepted invalid numeric reference in %q", tc.source)
					}
				})
			}
		})
	}
}

func TestParseSVGRejectsInvalidXMLNumericCharacterReferences(t *testing.T) {
	for _, source := range []string{
		`<svg id="&#xD800;"/>`,
		`<svg id="&#xDFFF;"/>`,
		`<svg id="&#55296;"/>`,
		`<svg id="&#x110000;"/>`,
		`<svg id="&#xFFFE;"/>`,
		`<svg>&#xFFFF;</svg>`,
		`<svg id="&#X41;"/>`,
		`<svg id="&#X1F600;"/>`,
	} {
		t.Run(source, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(source)); err == nil {
				t.Fatalf("parseSVG() accepted forbidden numeric character reference in %q", source)
			}
		})
	}
}

func TestParseSVGAcceptsValidXMLNumericCharacterReferences(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`<svg id="&#x9;"/>`, "\t"},
		{`<svg id="&#x20;"/>`, " "},
		{`<svg id="&#x1F600;"/>`, "😀"},
	} {
		root, err := parseSVG(strings.NewReader(tc.source))
		if err != nil { t.Fatalf("parseSVG(%q) error = %v", tc.source, err) }
		if got := root.attrs["id"]; got != tc.want { t.Errorf("id = %q, want %q", got, tc.want) }
	}
}


func TestXMLNumericReferenceReaderHandlesChunkBoundaries(t *testing.T) {
	input := strings.Repeat("x", 4095) + `&#x1F600;` + strings.Repeat("y", 4095)
	reader := &xmlNumericReferenceReader{reader: bufio.NewReader(strings.NewReader(input))}
	var got strings.Builder
	buf := make([]byte, 7)
	for {
		n, err := reader.Read(buf)
		got.Write(buf[:n])
		if err != nil {
			if err != io.EOF { t.Fatalf("Read() error = %v", err) }
			break
		}
	}
	expected := strings.Replace(input, `&#x1F600;`, `&#x1f600;`, 1)
	if got.String() != expected { t.Fatalf("reader output differs across chunk boundaries: got suffix %q, want suffix %q", got.String()[len(got.String())-12:], expected[len(expected)-12:]) }
}

func TestXMLNumericReferenceReaderRejectsSurrogateAcrossChunkBoundaries(t *testing.T) {
	input := strings.Repeat("x", 4095) + `&#xD800;`
	reader := &xmlNumericReferenceReader{reader: bufio.NewReader(strings.NewReader(input))}
	buf := make([]byte, 31)
	for {
		_, err := reader.Read(buf)
		if err != nil {
			if !strings.Contains(err.Error(), "invalid XML character reference") { t.Fatalf("Read() error = %v", err) }
			return
		}
	}
}


func TestParseSVGAcceptsLongLeadingZeroXMLNumericReferences(t *testing.T) {
	for _, source := range []string{
		`<svg id="&#000000000000000000000000000000000000000000065;"/>`,
		`<svg id="&#x000000000000000000000000000000000000041;"/>`,
	} {
		root, err := parseSVG(strings.NewReader(source))
		if err != nil { t.Fatalf("parseSVG(%q) error = %v", source, err) }
		if got := root.attrs["id"]; got != "A" { t.Errorf("id = %q, want A", got) }
	}
}


// TestParseSVGXMLDeclaredEncodingNamesAreCaseInsensitive follows XML's
// case-insensitive encoding-name comparison for both supported byte encodings.
func TestParseSVGXMLDeclaredEncodingNamesAreCaseInsensitive(t *testing.T) {
	t.Run("UTF-8", func(t *testing.T) {
		if _, err := parseSVG(strings.NewReader(`<?xml version="1.0" encoding="utf-8"?><svg/>`)); err != nil {
			t.Fatalf("parseSVG() rejected case-insensitive UTF-8 encoding name: %v", err)
		}
	})

	for _, tc := range []struct {
		name  string
		order binary.ByteOrder
		bom   []byte
	}{
		{name: "big endian", order: binary.BigEndian, bom: []byte{0xFE, 0xFF}},
		{name: "little endian", order: binary.LittleEndian, bom: []byte{0xFF, 0xFE}},
	} {
		t.Run("UTF-16/"+tc.name, func(t *testing.T) {
			source := []rune(`<?xml version="1.0" encoding="utf-16"?><svg title="雪😀"/>`)
			data := append([]byte(nil), tc.bom...)
			for _, r := range source {
				for _, unit := range utf16.Encode([]rune{r}) {
					var pair [2]byte
					tc.order.PutUint16(pair[:], unit)
					data = append(data, pair[:]...)
				}
			}
			root, err := parseSVG(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("parseSVG() rejected case-insensitive UTF-16 encoding name: %v", err)
			}
			if got, want := root.attrs["title"], "雪😀"; got != want {
				t.Fatalf("title = %q, want %q", got, want)
			}
		})
	}
}
