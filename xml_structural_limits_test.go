package svg2image

import (
	"strconv"
	"strings"
	"testing"
)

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
