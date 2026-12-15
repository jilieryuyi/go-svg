package svg2image

import (
	"strings"
	"testing"
)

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
