package svg2image

import (
	"fmt"
	"strings"
	"testing"
)

func TestContextualPatternDeepAcyclicChainDoesNotBlockIndependentPattern(t *testing.T) {
	const chainLength = maxSVGReferenceDepth + 2
	var src strings.Builder
	src.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4"><defs>`)
	for i := 0; i < chainLength; i++ {
		fmt.Fprintf(&src, `<pattern id="deep%d" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4"><rect width="1" height="1" fill="url(#deep%d)"/></pattern>`, i, i+1)
	}
	fmt.Fprintf(&src, `<pattern id="deep%d" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4"><rect width="1" height="1" fill="blue"/></pattern>`, chainLength)
	src.WriteString(`<pattern id="independent" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4"><rect width="0.25" height="1" fill="blue"/></pattern></defs>`)
	src.WriteString(`<rect x="0" y="0" width="4" height="4" fill="url(#deep0)"/><rect x="4" y="0" width="4" height="4" fill="url(#independent)"/></svg>`)

	img, err := Render([]byte(src.String()), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("deep acyclic contextual Pattern chain should fail closed without aborting the document: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.A != 0 {
		t.Fatalf("over-depth contextual Pattern chain unexpectedly painted at x=1: %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("independent contextual Pattern was blocked by deep chain: %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("independent contextual Pattern gap unexpectedly painted: %#v", got)
	}
}
