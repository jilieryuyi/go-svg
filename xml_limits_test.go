package svg2image

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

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

func TestParseSVGElementDepthLimitBoundary(t *testing.T) {
	if _, err := parseSVG(strings.NewReader(nestedSVG(maxSVGElementDepth))); err != nil {
		t.Fatalf("parseSVG() rejected depth limit %d: %v", maxSVGElementDepth, err)
	}
	_, err := parseSVG(strings.NewReader(nestedSVG(maxSVGElementDepth + 1)))
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("parseSVG() error at depth %d = %v, want ErrDocumentTooComplex", maxSVGElementDepth+1, err)
	}
}

func TestParseSVGElementCountLimitBoundary(t *testing.T) {
	if _, err := parseSVG(strings.NewReader(countedSVG(maxSVGElementCount))); err != nil {
		t.Fatalf("parseSVG() rejected element count limit %d: %v", maxSVGElementCount, err)
	}
	_, err := parseSVG(strings.NewReader(countedSVG(maxSVGElementCount + 1)))
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("parseSVG() error at element count %d = %v, want ErrDocumentTooComplex", maxSVGElementCount+1, err)
	}
}

func TestParseSVGAttributeCountLimitBoundary(t *testing.T) {
	if _, err := parseSVG(strings.NewReader(attributedSVG(maxSVGAttributesPerElement))); err != nil {
		t.Fatalf("parseSVG() rejected attribute limit %d: %v", maxSVGAttributesPerElement, err)
	}
	_, err := parseSVG(strings.NewReader(attributedSVG(maxSVGAttributesPerElement + 1)))
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("parseSVG() error at attribute count %d = %v, want ErrDocumentTooComplex", maxSVGAttributesPerElement+1, err)
	}
}
