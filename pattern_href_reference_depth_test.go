package svg2image

import (
	"fmt"
	"testing"
)

func makePatternHrefChain(length int) (*svgNode, map[string]*svgNode) {
	ids := make(map[string]*svgNode, length)
	for i := 0; i < length; i++ {
		attrs := map[string]string{"id": fmt.Sprintf("p%d", i)}
		if i+1 < length {
			attrs["href"] = fmt.Sprintf("#p%d", i+1)
		}
		ids[attrs["id"]] = &svgNode{name: "pattern", attrs: attrs}
	}
	return ids["p0"], ids
}

func TestPatternHrefReferenceDepthAcceptsLimitAndRejectsLimitPlusOne(t *testing.T) {
	t.Run("at limit", func(t *testing.T) {
		root, ids := makePatternHrefChain(maxSVGReferenceDepth)
		resolved, ok := resolvePatternDefinition(root, ids, make(map[string]bool))
		if !ok || resolved == nil {
			t.Fatalf("Pattern href chain at depth limit %d should resolve", maxSVGReferenceDepth)
		}
	})

	t.Run("over limit", func(t *testing.T) {
		root, ids := makePatternHrefChain(maxSVGReferenceDepth + 1)
		visiting := make(map[string]bool)
		resolved, ok := resolvePatternDefinition(root, ids, visiting)
		if ok || resolved != nil {
			t.Fatalf("Pattern href chain at depth %d should be rejected", maxSVGReferenceDepth+1)
		}
		if len(visiting) != 0 {
			t.Fatalf("failed resolution leaked %d entries in the visiting set", len(visiting))
		}

		independent := &svgNode{name: "pattern", attrs: map[string]string{"id": "independent"}}
		ids["independent"] = independent
		resolved, ok = resolvePatternDefinition(independent, ids, visiting)
		if !ok || resolved == nil {
			t.Fatal("independent Pattern should resolve after an over-depth chain is rejected")
		}
	})
}
