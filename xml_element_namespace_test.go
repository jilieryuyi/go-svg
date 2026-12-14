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
