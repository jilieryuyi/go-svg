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

func TestPatternHrefReferenceDepthAcceptsLimitAndStopsInheritanceBeyondLimit(t *testing.T) {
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
		if !ok || resolved == nil {
			t.Fatalf("local Pattern should remain usable when its optional href chain exceeds depth %d", maxSVGReferenceDepth)
		}
		if _, exists := resolved.attrs["width"]; exists {
			t.Fatal("width must remain unresolved after the over-depth template chain is stopped")
		}
		if len(visiting) != 0 {
			t.Fatalf("resolution leaked %d entries in the visiting set", len(visiting))
		}

		independent := &svgNode{name: "pattern", attrs: map[string]string{"id": "independent"}}
		ids["independent"] = independent
		resolved, ok = resolvePatternDefinition(independent, ids, visiting)
		if !ok || resolved == nil {
			t.Fatal("independent Pattern should resolve after an over-depth chain is rejected")
		}
	})
}


func FuzzResolvePatternDefinitionTerminatesAndCleansVisiting(f *testing.F) {
	f.Add([]byte{0})
	f.Add([]byte{1, 2, 3, 0, 4, 5, 6, 7})
	f.Add([]byte{255, 254, 253, 252, 251, 250, 249, 248})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0, 0})

	f.Fuzz(func(t *testing.T, edges []byte) {
		// Bound graph construction so fuzzing explores resolver behavior,
		// rather than spending time allocating enormous synthetic documents.
		if len(edges) > maxSVGReferenceDepth*2 {
			t.Skip()
		}
		count := len(edges)
		if count == 0 {
			count = 1
		}
		ids := make(map[string]*svgNode, count)
		nodes := make([]*svgNode, count)
		for i := range nodes {
			id := fmt.Sprintf("fuzz-%d", i)
			nodes[i] = &svgNode{name: "pattern", attrs: map[string]string{"id": id}}
			ids[id] = nodes[i]
		}
		for i := range nodes {
			if i >= len(edges) || edges[i] == 0 {
				continue
			}
			target := int(edges[i]) % count
			nodes[i].attrs["href"] = "#fuzz-" + fmt.Sprint(target)
		}

		visiting := make(map[string]bool)
		resolved, ok := resolvePatternDefinition(nodes[0], ids, visiting)
		if len(visiting) != 0 {
			t.Fatalf("resolver leaked %d visiting entries after resolution (ok=%v resolved=%v)", len(visiting), ok, resolved != nil)
		}
		if ok != (resolved != nil) {
			t.Fatalf("resolver returned inconsistent result: ok=%v resolved=%v", ok, resolved != nil)
		}

		// Reusing the same visiting map must not inherit stale cycle state.
		resolvedAgain, okAgain := resolvePatternDefinition(nodes[0], ids, visiting)
		if len(visiting) != 0 {
			t.Fatalf("second resolution leaked %d visiting entries", len(visiting))
		}
		if okAgain != ok || (resolvedAgain != nil) != (resolved != nil) {
			t.Fatalf("resolution changed across identical calls: first=(%v,%v) second=(%v,%v)",
				ok, resolved != nil, okAgain, resolvedAgain != nil)
		}
	})
}
