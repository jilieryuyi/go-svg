package svg2image

import (
	"fmt"
	"strings"
	"testing"
)

func buildGradientHrefChain(count int) *svgNode {
	root := &svgNode{name: "svg", attrs: map[string]string{}}
	defs := &svgNode{name: "defs", attrs: map[string]string{}}
	root.children = []*svgNode{defs}
	for i := 0; i < count; i++ {
		attrs := map[string]string{"id": fmt.Sprintf("gradient-%d", i)}
		if i+1 < count {
			attrs["href"] = fmt.Sprintf("#gradient-%d", i+1)
		}
		node := &svgNode{name: "linearGradient", attrs: attrs}
		if i+1 == count {
			node.children = []*svgNode{
				{name: "stop", attrs: map[string]string{"offset": "0", "stop-color": "red"}},
				{name: "stop", attrs: map[string]string{"offset": "1", "stop-color": "blue"}},
			}
		}
		defs.children = append(defs.children, node)
	}
	return root
}

func TestGradientHrefReferenceDepthAcceptsExactLimit(t *testing.T) {
	gradients := parseGradients(buildGradientHrefChain(maxSVGReferenceDepth))
	resolved := gradients["gradient-0"]
	if resolved == nil {
		t.Fatalf("gradient href chain at maximum supported depth %d was rejected", maxSVGReferenceDepth)
	}
	if len(resolved.stops) != 2 {
		t.Fatalf("terminal stops were not inherited through maximum-depth chain: %#v", resolved.stops)
	}
	if resolved.inheritanceDepth != maxSVGReferenceDepth-1 {
		t.Fatalf("resolved inheritance depth = %d, want %d", resolved.inheritanceDepth, maxSVGReferenceDepth-1)
	}
}

func TestGradientHrefReferenceDepthRejectsOneOverLimit(t *testing.T) {
	gradients := parseGradients(buildGradientHrefChain(maxSVGReferenceDepth + 1))
	if gradients["gradient-0"] != nil {
		t.Fatalf("gradient href chain beyond maximum supported depth %d was accepted", maxSVGReferenceDepth)
	}
}

func TestGradientHrefCycleDoesNotPoisonIndependentDefinitions(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="a" href="#b"/>
			<linearGradient id="b" href="#a"/>
			<linearGradient id="independent"><stop offset="0" stop-color="lime"/></linearGradient>
		</defs>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	gradients := parseGradients(root)
	if gradients["a"] != nil || gradients["b"] != nil {
		t.Fatalf("cyclic gradients should not resolve: %#v / %#v", gradients["a"], gradients["b"])
	}
	independent := gradients["independent"]
	if independent == nil || len(independent.stops) != 1 || independent.stops[0].col.G < 200 {
		t.Fatalf("independent gradient was affected by unrelated cycle: %#v", independent)
	}
}
