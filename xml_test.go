package svg2image

import (
	"image/color"
	"strconv"
	"strings"
	"testing"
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
	if len(root.attrs) != 1 {
		t.Fatalf("ordinary attribute count = %d, want only xml:lang", len(root.attrs))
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
