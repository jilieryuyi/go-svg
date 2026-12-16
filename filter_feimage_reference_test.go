package svg2image

import (
	"errors"
	"image"
	"image/color"
	"strconv"
	"strings"
	"testing"
)

// --- Consolidated from filter_feimage_fragment_uri_test.go ---
func TestSVGSameDocumentFragmentIDPercentDecodesUTF8(t *testing.T) {
	got, ok := svgSameDocumentFragmentID("#caf%C3%A9")
	if !ok {
		t.Fatal("expected percent-encoded fragment to be accepted")
	}
	if got != "café" {
		t.Fatalf("decoded fragment = %q, want %q", got, "café")
	}
}

func TestSVGSameDocumentFragmentIDPreservesPlus(t *testing.T) {
	got, ok := svgSameDocumentFragmentID("#icon+name")
	if !ok {
		t.Fatal("expected literal plus in fragment to be accepted")
	}
	if got != "icon+name" {
		t.Fatalf("decoded fragment = %q, want literal plus", got)
	}
}

func TestSVGSameDocumentFragmentIDRejectsInvalidReferences(t *testing.T) {
	for _, href := range []string{"", "#", "image.svg#icon", "#bad%2", "#bad%GG", "#bad%C3%28"} {
		t.Run(href, func(t *testing.T) {
			if got, ok := svgSameDocumentFragmentID(href); ok {
				t.Fatalf("accepted invalid fragment %q as %q", href, got)
			}
		})
	}
}

func TestValidateFilterImageReferenceCyclesPercentDecodesFragment(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{{
		name: "feImage", attrs: map[string]string{"href": "#caf%C3%A9"},
	}}}
	target := &svgNode{name: "g", children: []*svgNode{{
		name: "feImage", attrs: map[string]string{"href": "#caf%C3%A9"},
	}}}
	ids := map[string]*svgNode{"café": target}
	if err := validateFilterImageReferenceCycles(filter, ids); err == nil {
		t.Fatal("expected percent-decoded self-reference to be detected as cyclic")
	}
}

func TestSVGDataURISchemeIsCaseInsensitive(t *testing.T) {
	for _, href := range []string{"data:image/png;base64,AA==", "DATA:image/png;base64,AA==", "Data:image/png;base64,AA=="} {
		if !isSVGDataURI(href) {
			t.Errorf("did not recognize data URI scheme in %q", href)
		}
	}
	if isSVGDataURI("datax:image/png;base64,AA==") {
		t.Fatal("recognized non-data URI scheme")
	}
}

// --- Consolidated from filter_feimage_reference_cleanup_test.go ---
func TestRenderFeImageFragmentReleasesSurfaceAndStackOnError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := image.Rect(0, 0, 3, 2)
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate feImage surface: %v", err)
	}
	stack := make(map[string]bool)
	wantErr := errors.New("injected nested feImage render failure")
	gotErr := renderFeImageFragment(surface, bounds, stack, "feImage:nested", release, func() error {
		return wantErr
	})
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("render error = %v, want injected error", gotErr)
	}
	if len(stack) != 0 {
		t.Fatalf("reference stack after failed nested render = %v, want empty", stack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after failed nested render = %d, want 0", budget.usedPixels)
	}
}

func TestRenderFeImageFragmentReleasesSurfaceAndStackOnPanic(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := image.Rect(0, 0, 3, 2)
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate feImage surface: %v", err)
	}
	stack := make(map[string]bool)
	func() {
		defer func() {
			if got := recover(); got != "injected nested feImage panic" {
				t.Fatalf("panic = %v, want injected nested feImage panic", got)
			}
		}()
		_ = renderFeImageFragment(surface, bounds, stack, "feImage:panic", release, func() error {
			panic("injected nested feImage panic")
		})
	}()
	if len(stack) != 0 {
		t.Fatalf("reference stack after panicking nested render = %v, want empty", stack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after panicking nested render = %d, want 0", budget.usedPixels)
	}
}

func TestRenderFeImageFragmentKeepsSuccessfulSurfaceForFilterPipeline(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := image.Rect(0, 0, 3, 2)
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate feImage surface: %v", err)
	}
	stack := make(map[string]bool)
	if err := renderFeImageFragment(surface, bounds, stack, "feImage:success", release, func() error {
		return nil
	}); err != nil {
		t.Fatalf("successful nested render: %v", err)
	}
	if len(stack) != 0 {
		t.Fatalf("reference stack after successful nested render = %v, want empty", stack)
	}
	if budget.usedPixels != 6 {
		t.Fatalf("temporary pixels after successful nested render = %d, want 6 until pipeline release", budget.usedPixels)
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after pipeline release = %d, want 0", budget.usedPixels)
	}
}

// --- Consolidated from filter_feimage_reference_depth_test.go ---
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

// --- Consolidated from filter_feimage_reference_stack_test.go ---
func TestRenderWithSVGReferenceStackCleansUpAfterError(t *testing.T) {
	stack := make(map[string]bool)
	wantErr := errors.New("nested fragment render failed")

	err := renderWithSVGReferenceStack(stack, "fragment", func() error {
		if !stack["fragment"] {
			t.Fatal("reference key is not active during nested render")
		}
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("renderWithSVGReferenceStack() error = %v, want %v", err, wantErr)
	}
	if stack["fragment"] {
		t.Fatal("reference key remained active after render error")
	}
}

func TestRenderWithSVGReferenceStackCleansUpAfterPanic(t *testing.T) {
	stack := make(map[string]bool)
	func() {
		defer func() {
			if got := recover(); got != "nested fragment panic" {
				t.Fatalf("panic = %v, want nested fragment panic", got)
			}
		}()
		_ = renderWithSVGReferenceStack(stack, "fragment", func() error {
			panic("nested fragment panic")
		})
	}()
	if stack["fragment"] {
		t.Fatal("reference key remained active after panic")
	}
}

func TestRenderFeImageFragmentReleasesSurfaceAfterRenderError(t *testing.T) {
	stack := make(map[string]bool)
	out := image.NewRGBA(image.Rect(0, 0, 2, 2))
	wantErr := errors.New("nested fragment render failed")
	released := false

	err := renderFeImageFragment(out, out.Bounds(), stack, "fragment", func() {
		released = true
	}, func() error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("renderFeImageFragment() error = %v, want %v", err, wantErr)
	}
	if !released {
		t.Fatal("temporary surface was not released after render error")
	}
	if stack["fragment"] {
		t.Fatal("reference key remained active after render error")
	}
}


func TestRenderRecoversAfterNestedFeImageRenderError(t *testing.T) {
	broken := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<g id="broken-fragment"><svg width="4" height="4" transform="translate(invalid)"><rect width="4" height="4" fill="red"/></svg></g>
			<filter id="broken-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<feImage href="#broken-fragment" x="0" y="0" width="4" height="4"/>
			</filter>
		</defs>
		<rect width="4" height="4" filter="url(#broken-filter)"/>
	</svg>`)
	if _, err := Render(broken, Options{Width: 4, Height: 4}); err == nil {
		t.Fatal("Render() error = nil, want nested feImage transform error")
	}

	valid := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><rect width="4" height="4" fill="red"/></svg>`)
	img, err := Render(valid, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render() after nested feImage error failed: %v", err)
	}
	if got, want := img.RGBAAt(2, 2), (color.RGBA{R: 255, A: 255}); got != want {
		t.Fatalf("pixel after recovery = %#v, want %#v", got, want)
	}
}

// --- Consolidated from filter_feimage_repeated_fragment_render_test.go ---
// Reusing the same same-document fragment in sibling feImage primitives is
// acyclic. The first fragment render must release its active-reference entry
// before the second primitive resolves the same target.
func TestFeImageAllowsRepeatedAcyclicFragmentReferences(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<rect id="shared-fragment" x="0" y="0" width="4" height="4" fill="lime"/>
			<filter id="repeat-filter" x="0" y="0" width="8" height="4" filterUnits="userSpaceOnUse">
				<feImage href="#shared-fragment" x="0" y="0" width="4" height="4" result="left"/>
				<feImage href="#shared-fragment" x="4" y="0" width="4" height="4" result="right"/>
				<feMerge>
					<feMergeNode in="left"/>
					<feMergeNode in="right"/>
				</feMerge>
			</filter>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="none" filter="url(#repeat-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	lime := color.NRGBA{G: 255, A: 255}
	for _, point := range [][2]int{{1, 1}, {6, 1}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != lime {
			t.Errorf("repeated feImage fragment pixel at %v = %#v, want %#v", point, got, lime)
		}
	}
}
