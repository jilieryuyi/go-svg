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


// A chain containing exactly the configured number of active references is
// valid. Exercise the preflight walker directly to isolate its boundary from
// subsequent rendering of the referenced content.
func TestMixedFeImageUseReferenceChainAcceptsExactDepthLimit(t *testing.T) {
	ids := make(map[string]*svgNode, maxSVGReferenceDepth)
	for i := 0; i < maxSVGReferenceDepth; i++ {
		id := "mixed-boundary-" + strconv.Itoa(i)
		fragment := &svgNode{name: "g", attrs: map[string]string{"id": id}}
		if i+1 < maxSVGReferenceDepth {
			nextID := "mixed-boundary-" + strconv.Itoa(i+1)
			if i%2 == 0 {
				fragment.children = []*svgNode{{name: "use", attrs: map[string]string{"href": "#" + nextID}}}
			} else {
				fragment.children = []*svgNode{{name: "feImage", attrs: map[string]string{"href": "#" + nextID}}}
			}
		} else {
			fragment.children = []*svgNode{{name: "rect", attrs: map[string]string{}}}
		}
		ids[id] = fragment
	}

	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "mixed-boundary-filter"},
		children: []*svgNode{{
			name: "feImage",
			attrs: map[string]string{"href": "#mixed-boundary-0"},
		}},
	}
	if err := validateFilterImageReferenceCycles(filter, ids); err != nil {
		t.Fatalf("validateFilterImageReferenceCycles() error = %v, want success at exact depth %d", err, maxSVGReferenceDepth)
	}
}


// The exact-boundary chain must also survive the complete public rendering
// path, not merely the preflight validator.
func TestMixedFeImageUseReferenceChainRendersAtExactDepthLimit(t *testing.T) {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><defs>`)
	for i := 0; i < maxSVGReferenceDepth; i++ {
		source.WriteString(`<g id="mixed-render-boundary-`)
		source.WriteString(strconv.Itoa(i))
		source.WriteString(`">`)
		if i+1 < maxSVGReferenceDepth {
			if i%2 == 0 {
				source.WriteString(`<use href="#mixed-render-boundary-`)
			} else {
				source.WriteString(`<feImage href="#mixed-render-boundary-`)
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
	source.WriteString(`<filter id="mixed-render-boundary-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"><feImage href="#mixed-render-boundary-0" x="0" y="0" width="4" height="4"/></filter></defs><rect width="4" height="4" fill="none" filter="url(#mixed-render-boundary-filter)"/></svg>`)

	if _, err := Render([]byte(source.String()), Options{Width: 4, Height: 4}); err != nil {
		t.Fatalf("Render() error = %v, want success at exact mixed reference depth %d", err, maxSVGReferenceDepth)
	}
}
