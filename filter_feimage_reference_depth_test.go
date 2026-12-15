package svg2image

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

// The preflight walk must apply one combined depth budget to a same-document
// feImage chain, rejecting the first reference beyond the configured limit.
func TestFeImageReferenceChainRejectsDepthBeyondLimit(t *testing.T) {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><defs>`)
	for i := 0; i <= maxSVGReferenceDepth; i++ {
		source.WriteString(`<g id="fragment-`)
		source.WriteString(strconv.Itoa(i))
		source.WriteString(`">`)
		if i < maxSVGReferenceDepth {
			source.WriteString(`<feImage href="#fragment-`)
			source.WriteString(strconv.Itoa(i + 1))
			source.WriteString(`" x="0" y="0" width="4" height="4"/>`)
		} else {
			source.WriteString(`<rect width="4" height="4" fill="red"/>`)
		}
		source.WriteString(`</g>`)
	}
	source.WriteString(`<filter id="depth-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"><feImage href="#fragment-0" x="0" y="0" width="4" height="4"/></filter></defs><rect width="4" height="4" fill="none" filter="url(#depth-filter)"/></svg>`)

	_, err := Render([]byte(source.String()), Options{Width: 4, Height: 4})
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render() error = %v, want ErrDocumentTooComplex after %d nested fragment references", err, maxSVGReferenceDepth)
	}
}

 
// feImage and use references share one depth budget during the filter
// preflight walk. Alternating the mechanisms must not reset that budget.
func TestMixedFeImageUseReferenceChainRejectsDepthBeyondLimit(t *testing.T) {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><defs>`)
	for i := 0; i <= maxSVGReferenceDepth; i++ {
		source.WriteString(`<g id="mixed-fragment-`)
		source.WriteString(strconv.Itoa(i))
		source.WriteString(`">`)
		if i < maxSVGReferenceDepth {
			if i%2 == 0 {
				source.WriteString(`<use href="#mixed-fragment-`)
			} else {
				source.WriteString(`<feImage href="#mixed-fragment-`)
			}
			source.WriteString(strconv.Itoa(i + 1))
			if i%2 == 0 {
				source.WriteString(`"/>`)
			} else {
				source.WriteString(`" x="0" y="0" width="4" height="4"/>`)
			}
		} else {
			source.WriteString(`<rect width="4" height="4" fill="red"/>`)
		}
		source.WriteString(`</g>`)
	}
	source.WriteString(`<filter id="mixed-depth-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"><feImage href="#mixed-fragment-0" x="0" y="0" width="4" height="4"/></filter></defs><rect width="4" height="4" fill="none" filter="url(#mixed-depth-filter)"/></svg>`)

	_, err := Render([]byte(source.String()), Options{Width: 4, Height: 4})
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render() error = %v, want ErrDocumentTooComplex after mixed reference chain exceeds depth %d", err, maxSVGReferenceDepth)
	}
}
