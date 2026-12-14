package svg2image

import (
	"errors"
	"strings"
	"testing"
)

func TestParseSVGDistinguishesForeignNamespaceElements(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign"><foreign:rect width="2" height="2"/></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	if got, want := root.children[0].name, "{urn:example:foreign}rect"; got != want {
		t.Fatalf("foreign element name = %q, want %q", got, want)
	}

	_, err = Render([]byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign" width="2" height="2"><foreign:rect width="2" height="2"/></svg>`), Options{Width: 2, Height: 2})
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("Render() error = %v, want ErrUnsupportedElement", err)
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
	if got, want := group.name, "{}g"; got != want {
		t.Fatalf("namespace-reset group name = %q, want %q", got, want)
	}
	if got, want := group.children[0].name, "{}rect"; got != want {
		t.Fatalf("namespace-reset child name = %q, want %q", got, want)
	}
	if got := group.children[1].name; got != "rect" {
		t.Fatalf("explicitly prefixed SVG child name = %q, want rect", got)
	}
	if got := root.children[1].name; got != "rect" {
		t.Fatalf("SVG child after namespace reset = %q, want rect", got)
	}
}

func TestRenderRejectsUnnamespacedElementInsideSVGNamespaceDocument(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2"><g xmlns=""><rect width="2" height="2" fill="red"/></g></svg>`)
	_, err := Render(source, Options{Width: 2, Height: 2})
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("Render() error = %v, want ErrUnsupportedElement for namespace-reset subtree", err)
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
			if err == nil || !strings.Contains(err.Error(), "character data outside root element") && !strings.Contains(err.Error(), "multiple root elements") {
				t.Fatalf("parseSVG() error = %v, want rejection of content outside root", err)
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
