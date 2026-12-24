package svg2image

import (
	"errors"
	"fmt"
	"image/color"
	"strings"
	"testing"
)

// Shared SVG reference depth, namespace, target-type, and stack safety tests.
func TestGradientHrefNamespacePrefixMatrix(t *testing.T) {
	t.Run("alternate XLink prefix is accepted", func(t *testing.T) {
		root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink">
			<defs>
				<linearGradient id="base"><stop offset="0" stop-color="lime"/></linearGradient>
				<linearGradient id="derived" legacy:href="#base"/>
			</defs>
		</svg>`))
		if err != nil {
			t.Fatal(err)
		}
		got := parseGradients(root)["derived"]
		if got == nil || len(got.stops) != 1 || got.stops[0].col.G < 200 {
			t.Fatalf("alternate-prefix XLink href did not inherit stops: %#v", got)
		}
	})

	t.Run("foreign namespace href is ignored", func(t *testing.T) {
		root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign">
			<defs>
				<linearGradient id="base"><stop offset="0" stop-color="lime"/></linearGradient>
				<linearGradient id="derived" foreign:href="#base"><stop offset="0" stop-color="red"/></linearGradient>
			</defs>
		</svg>`))
		if err != nil {
			t.Fatal(err)
		}
		got := parseGradients(root)["derived"]
		if got == nil || len(got.stops) != 1 || got.stops[0].col.R < 200 || got.stops[0].col.G > 10 {
			t.Fatalf("foreign namespace href must not replace local Gradient content: %#v", got)
		}
	})
}

func TestPatternHrefNamespacePrefixMatrix(t *testing.T) {
	t.Run("alternate XLink prefix is accepted", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink" width="4" height="4" viewBox="0 0 4 4">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="blue"/></pattern>
				<pattern id="derived" legacy:href="#base"/>
			</defs>
			<rect width="4" height="4" fill="url(#derived)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 4, Height: 4})
		if err != nil {
			t.Fatal(err)
		}
		got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
		if got.B < 240 || got.R > 10 || got.G > 10 || got.A < 240 {
			t.Fatalf("alternate-prefix XLink Pattern pixel = %#v, want opaque blue", got)
		}
	})

	t.Run("foreign namespace href is ignored", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign" width="4" height="4" viewBox="0 0 4 4">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="blue"/></pattern>
				<pattern id="derived" foreign:href="#base" patternUnits="userSpaceOnUse" width="4" height="4"/>
			</defs>
			<rect width="4" height="4" fill="url(#derived)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 4, Height: 4})
		if err != nil {
			t.Fatal(err)
		}
		got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
		if got.A != 0 {
			t.Fatalf("foreign namespace href unexpectedly inherited Pattern content: %#v", got)
		}
	})
}

func TestGradientInheritanceDepthIsBounded(t *testing.T) {
	const chainLength = maxSVGReferenceDepth + 32
	var src strings.Builder
	src.WriteString("<svg><defs>")
	for i := 0; i < chainLength; i++ {
		fmt.Fprintf(&src, "<linearGradient id=\"g%d\" href=\"#g%d\"/>", i, i+1)
	}
	fmt.Fprintf(&src, "<linearGradient id=\"g%d\"><stop offset=\"0\" stop-color=\"red\"/></linearGradient>", chainLength)
	src.WriteString("</defs></svg>")

	root, err := parseSVG(strings.NewReader(src.String()))
	if err != nil {
		t.Fatalf("parseSVG returned error: %v", err)
	}
	gradients := parseGradients(root)
	if gradients["g0"] != nil {
		t.Fatal("gradient with an over-depth inheritance chain should not be resolved")
	}
	if gradients[fmt.Sprintf("g%d", chainLength)] == nil {
		t.Fatal("terminal gradient should remain resolvable")
	}
}

func TestUseReferenceDepthIsBounded(t *testing.T) {
	const chainLength = maxSVGReferenceDepth + 2
	ids := make(map[string]*svgNode, chainLength)
	for i := 0; i < chainLength; i++ {
		ids[fmt.Sprintf("u%d", i)] = &svgNode{name: "use", attrs: map[string]string{"href": fmt.Sprintf("#u%d", i+1)}}
	}
	ids[fmt.Sprintf("u%d", chainLength)] = &svgNode{name: "rect", attrs: map[string]string{"width": "1", "height": "1"}}

	stack := make(map[string]bool)
	for i := 0; i < maxSVGReferenceDepth; i++ {
		stack[fmt.Sprintf("u%d", i)] = true
	}
	_, err := nodeGeometryBounds(ids[fmt.Sprintf("u%d", maxSVGReferenceDepth-1)], ids, stack)
	if err == nil {
		t.Fatal("expected over-depth use reference chain to be rejected")
	}
	if err != ErrDocumentTooComplex {
		t.Fatalf("error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestClipPathReferenceDepthIsBounded(t *testing.T) {
 const chainLength = maxSVGReferenceDepth + 2
 var src strings.Builder
 src.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"4\" height=\"4\"><defs>")
 for i:=0;i<chainLength;i++ {
  fmt.Fprintf(&src,"<clipPath id=\"c%d\"><rect width=\"4\" height=\"4\" clip-path=\"url(#c%d)\"/></clipPath>",i,i+1)
 }
 fmt.Fprintf(&src,"<clipPath id=\"c%d\"><rect width=\"4\" height=\"4\"/></clipPath>",chainLength)
 src.WriteString("</defs><rect width=\"4\" height=\"4\" fill=\"red\" clip-path=\"url(#c0)\"/></svg>")
 opts:=DefaultOptions();opts.Width=4;opts.Height=4
 _,err:=Render([]byte(src.String()),opts)
 if !errors.Is(err,ErrDocumentTooComplex) {
  t.Fatalf("Render error = %v, want ErrDocumentTooComplex",err)
 }
}

func TestActiveSVGReferenceDepthCountsAllReferenceKinds(t *testing.T) {
	budget := &temporarySurfaceBudget{
		maskStack:   map[string]bool{"mask-a": true, "mask-b": true},
		filterStack: map[string]bool{"filter-a": true},
	}
	useStack := map[string]bool{"use-a": true, "feImage:b": true}
	clipStack := map[string]bool{"clip-a": true, "clip-b": true, "clip-c": true}

	if got, want := activeSVGReferenceDepth(useStack, clipStack, budget), 8; got != want {
		t.Fatalf("activeSVGReferenceDepth() = %d, want %d", got, want)
	}
}


func TestActiveSVGReferenceDepthIncludesPatternBuildScopesWithoutDoubleCounting(t *testing.T) {
	budget := &temporarySurfaceBudget{
		maskStack:   map[string]bool{"mask": true},
		filterStack: map[string]bool{"filter": true},
		patternContexts: &patternContextCache{
			buildingDefinitions: map[string]bool{"pattern-a": true, "pattern-b": true},
		},
	}
	useStack := map[string]bool{"use": true}
	clipStack := map[string]bool{"clip": true}

	// Four visible per-kind scopes plus two active Pattern builds.
	if got, want := activeSVGReferenceDepth(useStack, clipStack, budget), 6; got != want {
		t.Fatalf("active depth with Pattern builds = %d, want %d", got, want)
	}

	// activeReferenceScopes may represent the same scopes when nested Pattern
	// rendering has created fresh local use/clip maps. max(), not addition,
	// must avoid counting those scopes twice.
	budget.activeReferenceScopes = 6
	if got, want := activeSVGReferenceDepth(useStack, clipStack, budget), 6; got != want {
		t.Fatalf("active depth with mirrored scope count = %d, want %d", got, want)
	}

	// When the original local maps are no longer visible, the shared counter
	// can legitimately be larger than the currently visible per-kind maps.
	budget.activeReferenceScopes = 9
	if got, want := activeSVGReferenceDepth(nil, nil, budget), 9; got != want {
		t.Fatalf("active depth with hidden caller scopes = %d, want %d", got, want)
	}
}

func TestActiveSVGReferenceDepthHandlesNilAndEmptyStacks(t *testing.T) {
	if got := activeSVGReferenceDepth(nil, nil, nil); got != 0 {
		t.Fatalf("empty activeSVGReferenceDepth() = %d, want 0", got)
	}

	budget := &temporarySurfaceBudget{}
	if got := activeSVGReferenceDepth(map[string]bool{"use": true}, nil, budget); got != 1 {
		t.Fatalf("single-stack activeSVGReferenceDepth() = %d, want 1", got)
	}
}

func TestActiveSVGReferenceDepthCountsNestedMechanismsTowardLimit(t *testing.T) {
	budget := &temporarySurfaceBudget{
		maskStack:   make(map[string]bool),
		filterStack: make(map[string]bool),
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)
	for i := 0; i < maxSVGReferenceDepth; i++ {
		switch i % 4 {
		case 0:
			useStack[string(rune('a'+i))] = true
		case 1:
			clipStack[string(rune('a'+i))] = true
		case 2:
			budget.maskStack[string(rune('a'+i))] = true
		case 3:
			budget.filterStack[string(rune('a'+i))] = true
		}
	}

	if got := activeSVGReferenceDepth(useStack, clipStack, budget); got != maxSVGReferenceDepth {
		t.Fatalf("combined reference depth = %d, want %d", got, maxSVGReferenceDepth)
	}
}

func TestRenderWithSVGReferenceStackCleansNestedKeyOnError(t *testing.T) {
	stack := map[string]bool{"outer": true}
	wantErr := errors.New("injected referenced render error")
	gotErr := renderWithSVGReferenceStack(stack, "nested", func() error {
		if !stack["outer"] || !stack["nested"] {
			t.Fatalf("reference stack inside nested render = %v, want outer and nested", stack)
		}
		return wantErr
	})
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("render error = %v, want injected error", gotErr)
	}
	if len(stack) != 1 || !stack["outer"] {
		t.Fatalf("reference stack after error = %v, want only outer", stack)
	}
}

func TestRenderWithSVGReferenceStackCleansNestedKeyOnPanic(t *testing.T) {
	stack := map[string]bool{"outer": true}
	func() {
		defer func() {
			if got := recover(); got != "injected referenced render panic" {
				t.Fatalf("panic = %v, want injected referenced render panic", got)
			}
		}()
		_ = renderWithSVGReferenceStack(stack, "nested", func() error {
			panic("injected referenced render panic")
		})
	}()
	if len(stack) != 1 || !stack["outer"] {
		t.Fatalf("reference stack after panic = %v, want only outer", stack)
	}
}

func TestRenderWithSVGReferenceStackCleansKeyAfterSuccess(t *testing.T) {
	stack := make(map[string]bool)
	if err := renderWithSVGReferenceStack(stack, "reference", func() error {
		if !stack["reference"] {
			t.Fatal("reference key not present during nested render")
		}
		return nil
	}); err != nil {
		t.Fatalf("nested render: %v", err)
	}
	if len(stack) != 0 {
		t.Fatalf("reference stack after success = %v, want empty", stack)
	}
}

func TestUseTranslationRejectsNestedTransformOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
	<defs><rect id="shape" width="1" height="1"/></defs>
	<g transform="translate(1e308 0)"><use href="#shape" x="1e308"/></g>
	</svg>`)
	_, err := Render(src, Options{Width: 10, Height: 10})
	if err == nil {
		t.Fatal("Render() error = nil, want nested use transform overflow error")
	}
}

func TestClipPathTransformRejectsCompositionOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
	<defs><clipPath id="clip" transform="translate(1e308 0)"><rect width="1" height="1"/></clipPath></defs>
	<g transform="translate(1e308 0)"><rect width="1" height="1" fill="red" clip-path="url(#clip)"/></g>
	</svg>`)
	_, err := Render(src, Options{Width: 10, Height: 10})
	if err == nil {
		t.Fatal("Render() error = nil, want clip transform composition overflow error")
	}
}

func TestMaskTransformRejectsCompositionOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
	<defs><mask id="mask" maskUnits="userSpaceOnUse" x="-1e308" y="0" width="1" height="1" maskContentUnits="userSpaceOnUse" transform="translate(1e308 0)"><rect width="1" height="1" fill="white"/></mask></defs>
	<g transform="translate(1e308 0)"><rect width="1" height="1" fill="red" mask="url(#mask)"/></g>
	</svg>`)
	_, err := Render(src, Options{Width: 10, Height: 10})
	if err == nil {
		t.Fatal("Render() error = nil, want mask transform composition overflow error")
	}
}

func TestWrongTypeClipPathReferenceIsIgnored(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><linearGradient id="wrong"><stop offset="0" stop-color="red"/></linearGradient></defs>
		<rect width="4" height="4" fill="blue" clip-path="url(#wrong)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil { t.Fatalf("wrong-type clip-path should be ignored: %v", err) }
	got := img.RGBAAt(2, 2)
	if got.B < 240 || got.R > 10 || got.A < 240 { t.Fatalf("wrong-type clip-path changed target rendering: %#v", got) }
}

func TestWrongTypeMaskReferenceReturnsUnsupportedElement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><clipPath id="wrong"><rect width="4" height="4"/></clipPath></defs>
		<rect width="4" height="4" fill="blue" mask="url(#wrong)"/>
	</svg>`)
	_, err := Render(src, Options{Width: 4, Height: 4})
	if !errors.Is(err, ErrUnsupportedElement) { t.Fatalf("wrong-type mask reference error = %v, want ErrUnsupportedElement", err) }
}

func TestWrongTypeFilterReferenceReturnsUnsupportedElement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><mask id="wrong"><rect width="4" height="4" fill="white"/></mask></defs>
		<rect width="4" height="4" fill="blue" filter="url(#wrong)"/>
	</svg>`)
	_, err := Render(src, Options{Width: 4, Height: 4})
	if !errors.Is(err, ErrUnsupportedElement) { t.Fatalf("wrong-type filter reference error = %v, want ErrUnsupportedElement", err) }
}

func TestWrongTypePaintServerReferenceUsesSVG2Fallback(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><rect id="not-a-paint-server" width="4" height="4" fill="red"/></defs>
		<rect width="4" height="4" fill="url(#not-a-paint-server) blue"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil { t.Fatalf("unresolved paint server with fallback should render: %v", err) }
	got := img.RGBAAt(2, 2)
	if got.B < 240 || got.R > 10 || got.A < 240 { t.Fatalf("paint fallback pixel = %#v, want opaque blue", got) }
}

func TestUseReferenceToNonRenderableResourceDoesNotRenderResourceChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><linearGradient id="not-renderable"><stop offset="0" stop-color="red"/></linearGradient></defs>
		<use href="#not-renderable"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil { t.Fatalf("use of a non-renderable resource should not crash: %v", err) }
	if got := img.RGBAAt(2, 2); got.A != 0 { t.Fatalf("non-renderable resource produced pixels: %#v", got) }
}

// Consolidated from url_reference_tokenizer_test.go
// Consolidated from url_reference_tokenizer_test.go
func TestParseGradientReferenceCSSURLTokens(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "plain fragment", raw: "url(#marker)", want: "marker"},
		{name: "case insensitive function", raw: "URL(#marker)", want: "marker"},
		{name: "whitespace around target", raw: "url(  #marker  )", want: "marker"},
		{name: "quoted double string", raw: `url("#marker")`, want: "marker"},
		{name: "quoted single string", raw: `url( '#marker' )`, want: "marker"},
		{name: "hex escape", raw: `url(#marker\2d tip)`, want: "marker-tip"},
		{name: "quoted escaped LF continuation", raw: "url(\"#mar\\\nker\")", want: "marker"},
		{name: "quoted escaped CRLF continuation", raw: "url(\"#mar\\\r\nker\")", want: "marker"},
		{name: "hex escape with CRLF terminator", raw: "url(#marker\\2d\r\ntip)", want: "marker-tip"},
		{name: "escaped close parenthesis", raw: `url(#marker\)tip)`, want: "marker)tip"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseGradientReference(tt.raw); got != tt.want {
				t.Fatalf("parseGradientReference(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestParseGradientReferenceRejectsMalformedAndExternalURLs(t *testing.T) {
	for _, raw := range []string{
		"url(other.svg#marker)",
		"url(#)",
		"url(#marker",
		"url(#marker) trailing",
		"url(#marker other)",
		`url("#marker)`,
		"url (#marker)",
		"url(#marker\\",
		"url(#marker\\2d\r\n tip)",
	} {
		t.Run(raw, func(t *testing.T) {
			if got := parseGradientReference(raw); got != "" {
				t.Fatalf("parseGradientReference(%q) = %q, want empty", raw, got)
			}
		})
	}
}

func TestParseSVGPaintReferenceUsesCSSURLTokenizer(t *testing.T) {
	fallback := parseColor("red")
	for _, raw := range []string{
		`URL( "#missing" ) red`,
		`url( #missing ) red`,
	} {
		ref, gotFallback, ok := parseSVGPaintReference(raw, color.Black)
		if !ok || ref != "missing" || gotFallback == nil || gotFallback != fallback {
			t.Fatalf("parseSVGPaintReference(%q) = (%q, %#v, %v), want missing/red/true", raw, ref, gotFallback, ok)
		}
	}
	ref, gotFallback, ok := parseSVGPaintReference("url(other.svg#missing) blue", color.Black)
	if !ok || ref != "other.svg#missing" || gotFallback == nil {
		t.Fatalf("external paint fallback = (%q, %#v, %v), want unresolved reference with fallback", ref, gotFallback, ok)
	}
}


func TestParseGradientReferencePercentEncodedFragments(t *testing.T) {
	tests := []struct {
		raw string
		want string
	}{
		{raw: "url(#marker%2Dtip)", want: "marker-tip"},
		{raw: "url(%23marker)", want: ""},
		{raw: "url(#caf%C3%A9)", want: "café"},
		{raw: "url(#a+b)", want: "a+b"},
		{raw: "url(#bad%2)", want: ""},
		{raw: "url(#bad%GG)", want: ""},
		{raw: "url(#bad%C3%28)", want: ""},
	}
	for _, tt := range tests {
		if got := parseGradientReference(tt.raw); got != tt.want {
			t.Errorf("parseGradientReference(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}

func TestDecodeSVGFragmentIdentifier(t *testing.T) {
	for _, tt := range []struct{ raw, want string; valid bool }{
		{"space%20name", "space name", true},
		{"plus+sign", "plus+sign", true},
		{"percent%25", "percent%", true},
		{"slash%2Fpart", "slash/part", true},
		{"bad%", "", false},
		{"bad%XZ", "", false},
		{"bad%C0%AF", "", false},
		{"", "", false},
	} {
		got, valid := decodeSVGFragmentIdentifier(tt.raw)
		if got != tt.want || valid != tt.valid {
			t.Errorf("decodeSVGFragmentIdentifier(%q) = (%q, %v), want (%q, %v)", tt.raw, got, valid, tt.want, tt.valid)
		}
	}
}

func TestParseSVGPaintReferencePercentEncodedFragment(t *testing.T) {
	ref, fallback, valid := parseSVGPaintReference("url(#paint%2Dserver) blue", parseColor("red"))
	if !valid || ref != "paint-server" || fallback == nil {
		t.Fatalf("parseSVGPaintReference() = (%q, %#v, %v), want decoded local ref and blue fallback", ref, fallback, valid)
	}
	if got := color.NRGBAModel.Convert(fallback).(color.NRGBA); got.B == 0 {
		t.Fatalf("fallback = %#v, want blue", got)
	}
	for _, raw := range []string{"url(#bad%2) red", "url(#bad%C3%28) red"} {
		if _, _, valid := parseSVGPaintReference(raw, nil); valid {
			t.Errorf("parseSVGPaintReference(%q) unexpectedly accepted malformed fragment encoding", raw)
		}
	}
}

func TestParseSVGLocalFragmentReference(t *testing.T) {
	tests := []struct{ raw, want string }{
		{"#shape%2Done", "shape-one"},
		{"  #shape%20one  ", "shape one"},
		{"#plus+sign", "plus+sign"},
		{"other.svg#shape", ""},
		{"#bad%2", ""},
		{"#bad%C3%28", ""},
		{"# ", ""},
		{"'#shape'", ""},
		{"url(#shape)", ""},
	}
	for _, tt := range tests {
		if got := parseSVGLocalFragmentReference(tt.raw); got != tt.want {
			t.Errorf("parseSVGLocalFragmentReference(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}

// Consolidated from url_reference_paint_none_fallback_render_test.go
func TestSVG2PaintServerNoneFallbackRendersNoPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<rect width="4" height="4" fill="url(#missing) none"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.A != 0 {
		t.Fatalf("none fallback pixel = %#v, want transparent", got)
	}
}

// Consolidated from url_reference_percent_encoded_gradient_render_test.go
func TestPercentEncodedGradientFragmentRenders(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><linearGradient id="paint-gradient"><stop offset="0" stop-color="#ff0000"/></linearGradient></defs>
		<rect width="4" height="4" fill="url(#paint%2Dgradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A == 0 {
		t.Fatalf("percent-encoded gradient pixel = %#v, want opaque red", got)
	}
}

// Consolidated from url_reference_filter_render_test.go
func TestFilterReferenceUsesSharedCSSURLTokenizer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4">
				<feFlood flood-color="red"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="blue" filter="URL( '#f' )"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("filtered pixel = %#v, want visible red flood output", got)
	}
}

// Consolidated from url_reference_mask_render_test.go
func TestMaskReferenceUsesSharedCSSURLTokenizer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="4" height="4" fill="white"/>
			</mask>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="red" mask="URL( '#m' )"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
	outside := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
	if inside.R < 180 || inside.G > 50 || inside.B > 50 || inside.A < 100 {
		t.Fatalf("inside mask pixel = %#v, want visible red", inside)
	}
	if outside.A != 0 {
		t.Fatalf("outside mask pixel = %#v, want transparent", outside)
	}
}

// Consolidated from url_reference_gradient_render_test.go
func TestGradientPaintUsesSharedCSSURLTokenizer(t *testing.T) {
	tests := []struct {
		name string
		paint string
	}{
		{name: "quoted case-insensitive URL", paint: `URL( "#g" )`},
		{name: "hex-escaped fragment identifier", paint: `url(#\67 )`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4">
				<defs><linearGradient id="g"><stop stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient></defs>
				<rect width="16" height="4" fill='` + tt.paint + `'/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 16, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			left := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
			right := color.NRGBAModel.Convert(img.At(14, 2)).(color.NRGBA)
			if left.R <= left.B || right.B <= right.R {
				t.Fatalf("gradient endpoints = left %#v, right %#v; want red-to-blue gradient", left, right)
			}
		})
	}
}

// Consolidated from url_reference_marker_render_test.go
func TestMarkerReferenceUsesSharedCSSURLTokenizer(t *testing.T) {
	tests := []struct {
		name string
		ref  string
	}{
		{name: "quoted case-insensitive URL", ref: `URL( "#tip" )`},
		{name: "hex-escaped fragment identifier", ref: `url(#t\69 p)`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
						<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
					</marker>
				</defs>
				<path d="M1 2 L4 2" fill="none" stroke="black" marker-end='` + tt.ref + `'/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
			if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
				t.Fatalf("marker pixel = %#v, want visible red marker", got)
			}
		})
	}
}

// Consolidated from url_reference_clip_render_test.go
func TestClipPathReferenceUsesSharedCSSURLTokenizer(t *testing.T) {
	tests := []struct {
		name string
		ref  string
	}{
		{name: "quoted case-insensitive URL", ref: `URL( "#clip" )`},
		{name: "hex-escaped fragment identifier", ref: `url(#c\6c ip)`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs>
					<clipPath id="clip"><rect x="0" y="0" width="4" height="4"/></clipPath>
				</defs>
				<rect x="0" y="0" width="8" height="4" fill="red" clip-path='` + tt.ref + `' />
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			inside := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
			outside := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
			if inside.R < 180 || inside.G > 50 || inside.B > 50 || inside.A < 100 {
				t.Fatalf("inside clip pixel = %#v, want visible red", inside)
			}
			if outside.A != 0 {
				t.Fatalf("outside clip pixel = %#v, want transparent", outside)
			}
		})
	}
}

// Consolidated from url_reference_paint_fallback_render_test.go
func TestSVG2PaintServerFallbackRendersWhenReferenceIsUnresolved(t *testing.T) {
	tests := []struct {
		name string
		paint string
	}{
		{name: "missing local paint server", paint: `url(#missing) red`},
		{name: "unsupported external paint server", paint: `url(other.svg#paint) red`},
		{name: "quoted URL with fallback", paint: `URL( "#missing" ) #00ff00`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			xmlPaint := strings.ReplaceAll(tt.paint, `"`, "&quot;")
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
				<rect width="4" height="4" fill="` + xmlPaint + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 4, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
			if got.A < 240 {
				t.Fatalf("fallback pixel = %#v, want opaque fallback paint", got)
			}
			if tt.name == "quoted URL with fallback" {
				if got.G < 240 || got.R > 10 || got.B > 10 {
					t.Fatalf("fallback pixel = %#v, want green", got)
				}
			} else if got.R < 240 || got.G > 10 || got.B > 10 {
				t.Fatalf("fallback pixel = %#v, want red", got)
			}
		})
	}
}

// Consolidated from url_reference_css_unicode_escape_test.go
func TestParseGradientReferenceCSSUnicodeAndSimpleEscapes(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "hex escape decodes Latin-1 identifier",
			raw:  `url(#caf\E9 )`,
			want: "café",
		},
		{
			name: "six digit escape decodes supplementary identifier",
			raw:  `url(#icon-\01F600 )`,
			want: "icon-😀",
		},
		{
			name: "simple escape preserves punctuation",
			raw:  `url(#shape\+active)`,
			want: "shape+active",
		},
		{
			name: "CSS escape followed by URI percent escape",
			raw:  `url(#shape\25 2D)`,
			want: "shape-",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseGradientReference(tt.raw); got != tt.want {
				t.Fatalf("parseGradientReference(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestParseGradientReferenceRejectsInvalidCSSUnicodeEscapes(t *testing.T) {
	// Invalid CSS code points must fail before strings.Builder.WriteRune can
	// normalize them to U+FFFD and accidentally resolve a different ID.
	for _, raw := range []string{
		"url(#shape\\)",
		"url(#shape\\\n)",
		"url(#shape\\D800 )",
		"url(#shape\\110000 )",
	} {
		t.Run(raw, func(t *testing.T) {
			if got := parseGradientReference(raw); got != "" {
				t.Fatalf("parseGradientReference(%q) = %q, want empty", raw, got)
			}
		})
	}
}

// Consolidated from url_reference_pattern_render_test.go
func TestPatternPaintUsesSharedCSSURLTokenizer(t *testing.T) {
	tests := []struct {
		name string
		paint string
	}{
		{name: "quoted case-insensitive URL", paint: `URL( "#p" )`},
		{name: "hex-escaped fragment identifier", paint: `url(#\70 )`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			xmlPaint := strings.ReplaceAll(tt.paint, `"` , "&quot;")
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4">
					<rect width="2" height="4" fill="red"/>
				</pattern></defs>
				<rect width="8" height="4" fill="` + xmlPaint + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			red := color.NRGBAModel.Convert(img.At(0, 2)).(color.NRGBA)
			gap := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
			repeat := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
			if red.R < 180 || red.A < 100 {
				t.Fatalf("pattern tile pixel = %#v, want visible red", red)
			}
			if gap.A != 0 {
				t.Fatalf("pattern gap pixel = %#v, want transparent", gap)
			}
			if repeat.R < 180 || repeat.A < 100 {
				t.Fatalf("repeated pattern pixel = %#v, want visible red", repeat)
			}
		})
	}
}

// --- Consolidated from url_reference_css_unicode_consumer_render_test.go ---
func TestSVGReferenceConsumersResolveCSSUnicodeEscapedIDs(t *testing.T) {
	tests := []struct {
		name string
		svg  string
		x, y int
		want color.NRGBA
	}{
		{
			name: "marker",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><marker id="café" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><path d="M0 -1 L3 0 L0 1 Z" fill="red"/></marker></defs>
				<path d="M1 2 L4 2" fill="none" stroke="black" marker-end="url(#caf\E9 )"/>
			</svg>`,
			x: 5, y: 2, want: color.NRGBA{R: 255, A: 255},
		},
		{
			name: "clip-path",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><clipPath id="café"><rect width="4" height="4"/></clipPath></defs>
				<rect width="8" height="4" fill="red" clip-path="url(#caf\E9 )"/>
			</svg>`,
			x: 1, y: 2, want: color.NRGBA{R: 255, A: 255},
		},
		{
			name: "mask",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><mask id="café" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"><rect width="4" height="4" fill="white"/></mask></defs>
				<rect width="8" height="4" fill="red" mask="url(#caf\E9 )"/>
			</svg>`,
			x: 1, y: 2, want: color.NRGBA{R: 255, A: 255},
		},
		{
			name: "filter",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><filter id="café" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4"><feFlood flood-color="red"/></filter></defs>
				<rect width="8" height="4" fill="blue" filter="url(#caf\E9 )"/>
			</svg>`,
			x: 3, y: 2, want: color.NRGBA{R: 255, A: 255},
		},
		{
			name: "paint server",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
				<defs><linearGradient id="café"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="red"/></linearGradient></defs>
				<rect width="4" height="4" fill="url(#caf\E9 )"/>
			</svg>`,
			x: 2, y: 2, want: color.NRGBA{R: 255, A: 255},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render([]byte(tt.svg), opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(tt.x, tt.y)).(color.NRGBA)
			if got.R < tt.want.R-20 || got.G > 50 || got.B > 50 || got.A < 100 {
				t.Fatalf("pixel (%d,%d) = %#v, want visible red", tt.x, tt.y, got)
			}
		})
	}
}

// --- Consolidated from url_reference_malformed_consumer_render_test.go ---
func TestClipPathRejectsMalformedCSSAndPercentEncodedReferences(t *testing.T) {
	tests := []struct {
		name string
		ref  string
	}{
		{name: "malformed percent escape must not resolve literal percent ID", ref: "url(#bad%2)"},
		{name: "surrogate CSS escape must not resolve replacement character ID", ref: "url(#bad\\D800 )"},
		{name: "out of range CSS escape must not resolve replacement character ID", ref: "url(#bad\\110000 )"},
		{name: "escaped newline is invalid", ref: "url(#bad\\\n)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs>
					<clipPath id="bad%2"><rect width="4" height="4"/></clipPath>
					<clipPath id="bad�"><rect width="4" height="4"/></clipPath>
				</defs>
				<rect width="8" height="4" fill="red" clip-path="` + tt.ref + `"/>
			</svg>`
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 4
			img, err := Render([]byte(source), opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for _, x := range []int{1, 6} {
				got := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
				if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
					t.Fatalf("pixel (%d,2) = %#v, want unclipped red output", x, got)
				}
			}
		})
	}
}

// --- Consolidated from url_reference_percent_encoded_href_render_test.go ---
func TestUsePercentEncodedHrefRendersReferencedElement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs><rect id="shape-one" width="4" height="4" fill="red"/></defs>
		<use href="#shape%2Done"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 || got.A == 0 {
		t.Fatalf("encoded use href pixel = %#v, want opaque red", got)
	}
}

func TestGradientHrefPercentEncodedFragmentInheritsStops(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="base-gradient"><stop offset="0" stop-color="lime"/></linearGradient>
			<linearGradient id="derived-gradient" href="#base%2Dgradient"/>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	gradient := parseGradients(root)["derived-gradient"]
	if gradient == nil || len(gradient.stops) != 1 || gradient.stops[0].col.G < 200 {
		t.Fatalf("percent-encoded gradient href did not inherit base stops: %#v", gradient)
	}
}

func TestPatternHrefPercentEncodedFragmentInheritsTemplate(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs>
			<pattern id="base-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived-pattern" href="#base%2Dpattern"/>
		</defs>
		<rect width="4" height="4" fill="url(#derived-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 240 || got.R > 10 || got.G > 10 || got.A == 0 {
		t.Fatalf("encoded pattern href pixel = %#v, want opaque blue", got)
	}
}


func TestParseDocumentBaseURIValidation(t *testing.T) {
	for _, raw := range []string{" ", "relative/path.svg", "https://example.test/a b.svg", "://bad"} {
		if _, err := parseDocumentBaseURI(raw); err == nil { t.Errorf("parseDocumentBaseURI(%q) unexpectedly succeeded", raw) }
	}
	if _, err := parseDocumentBaseURI(""); err != nil { t.Errorf("empty BaseURI must preserve standalone mode: %v", err) }
	for _, raw := range []string{"https://example.test/a.svg", "urn:example:svg-document"} {
		if _, err := parseDocumentBaseURI(raw); err != nil { t.Errorf("parseDocumentBaseURI(%q) error = %v", raw, err) }
	}
}

func TestClassifyURIReferenceUsesCurrentDocumentIdentity(t *testing.T) {
	const doc = "https://example.test/docs/main.svg"
	tests := []struct { raw, base string; want uriReferenceKind; fragment string }{
		{"#shape", doc, uriReferenceLocalFragment, "shape"},
		{"#shape%2Done", doc, uriReferenceLocalFragment, "shape-one"},
		{"#shape%252Done", doc, uriReferenceLocalFragment, "shape%2Done"},
		{"other.svg#shape", doc, uriReferenceExternal, "shape"},
		{"/other.svg#shape", doc, uriReferenceExternal, "shape"},
		{"?version=2#shape", doc, uriReferenceExternal, "shape"},
		{"#shape", "", uriReferenceLocalFragment, "shape"},
		{"other.svg#shape", "", uriReferenceExternal, "shape"},
		{"#bad%2", doc, uriReferenceInvalid, ""},
	}
	for _, tt := range tests {
		got := classifyURIReference(tt.raw, tt.base, doc)
		if got.kind != tt.want || got.fragment != tt.fragment { t.Errorf("classifyURIReference(%q) = {kind:%v fragment:%q}, want {%v %q}", tt.raw, got.kind, got.fragment, tt.want, tt.fragment) }
	}
}


func TestClassifyURIReferenceDoesNotAssumeLocalDocumentUnderXMLBase(t *testing.T) {
	for _, base := range []string{"assets/", "https://cdn.example.test/icons.svg"} {
		got := classifyURIReference("#shape", base, "")
		if got.kind != uriReferenceExternal {
			t.Errorf("fragment under effective base %q classified as %v, want external when document identity is unknown", base, got.kind)
		}
	}
	if got := classifyURIReference("#shape", "", ""); got.kind != uriReferenceLocalFragment {
		t.Fatalf("standalone fragment classified as %v, want legacy local fragment", got.kind)
	}
}


func TestSVGNodeReferenceHelpersRespectDocumentIdentity(t *testing.T) {
	root := &svgNode{documentBaseURI: "https://example.test/drawing.svg"}
	node := &svgNode{parent: root, effectiveBaseURI: "https://example.test/drawing.svg"}
	if got := svgNodeLocalFragmentReference(node, "https://example.test/drawing.svg#shape"); got != "shape" {
		t.Errorf("same-document href fragment = %q, want shape", got)
	}
	if got := svgNodeLocalFragmentReference(node, "https://cdn.example.test/other.svg#shape"); got != "" {
		t.Errorf("external href fragment = %q, want unresolved", got)
	}
	if got := svgNodeCSSURLReference(node, "url(https://example.test/drawing.svg#paint)"); got != "paint" {
		t.Errorf("same-document CSS url fragment = %q, want paint", got)
	}
	if got := svgNodeCSSURLReference(node, "url(https://cdn.example.test/other.svg#paint)"); got != "" {
		t.Errorf("external CSS url fragment = %q, want unresolved", got)
	}
	if got := svgNodeCSSURLPaintReference(node, "url(https://example.test/drawing.svg#paint) blue"); got != "paint" {
		t.Errorf("same-document CSS paint fallback URL = %q, want paint", got)
	}
	if got := svgNodeCSSURLPaintReference(node, "url(https://cdn.example.test/other.svg#paint) blue"); got != "" {
		t.Errorf("external CSS paint fallback URL = %q, want unresolved", got)
	}
	externalBaseNodeForPaint := &svgNode{parent: root, effectiveBaseURI: "https://cdn.example.test/sprite.svg"}
	if got := svgNodeCSSURLPaintReference(externalBaseNodeForPaint, "url(#paint) blue"); got != "" {
		t.Errorf("CSS paint fallback under external XML Base = %q, want unresolved", got)
	}

	standaloneRoot := &svgNode{}
	standaloneNode := &svgNode{parent: standaloneRoot}
	if got := svgNodeLocalFragmentReference(standaloneNode, "#shape"); got != "shape" {
		t.Errorf("standalone href fragment = %q, want shape", got)
	}
	externalBaseNode := &svgNode{parent: standaloneRoot, effectiveBaseURI: "https://cdn.example.test/sprite.svg"}
	if got := svgNodeLocalFragmentReference(externalBaseNode, "#shape"); got != "" {
		t.Errorf("fragment under external XML Base = %q, want unresolved", got)
	}
}


func TestSVGNodePaintReferenceUsesDocumentURIIdentity(t *testing.T) {
	root := &svgNode{documentBaseURI: "https://example.test/drawing.svg"}
	node := &svgNode{parent: root, effectiveBaseURI: "https://example.test/drawing.svg"}
	if ref, fallback, valid := parseSVGNodePaintReference(node, "url(https://example.test/drawing.svg#paint) blue", color.Black); !valid || ref != "paint" || fallback == nil {
		t.Fatalf("same-document paint = (%q, %v, %v), want local paint reference and fallback", ref, fallback, valid)
	}
	if ref, fallback, valid := parseSVGNodePaintReference(node, "url(https://cdn.example.test/other.svg#paint) blue", color.Black); !valid || ref != "https://cdn.example.test/other.svg#paint" || fallback == nil {
		t.Fatalf("external paint = (%q, %v, %v), want unresolved external URI and fallback", ref, fallback, valid)
	}
	externalBaseNode := &svgNode{parent: root, effectiveBaseURI: "https://cdn.example.test/sprite.svg"}
	if ref, fallback, valid := parseSVGNodePaintReference(externalBaseNode, "url(#paint) blue", color.Black); !valid || ref != "#paint" || fallback == nil {
		t.Fatalf("paint under external XML Base = (%q, %v, %v), want unresolved fragment URI and fallback", ref, fallback, valid)
	}
}


// TestClassifyURIReferenceNormalizesDocumentIdentity keeps URI resource
// comparison aligned with RFC 3986 normalization without conflating distinct
// query strings or explicit non-default ports.
func TestClassifyURIReferenceNormalizesDocumentIdentity(t *testing.T) {
	tests := []struct {
		name, raw, base, document string
		want                     uriReferenceKind
	}{
		{
			name: "scheme and host are case insensitive",
			raw: "HTTPS://EXAMPLE.TEST/docs/main.svg#shape",
			base: "https://example.test/docs/main.svg",
			document: "https://example.test/docs/main.svg",
			want: uriReferenceLocalFragment,
		},
		{
			name: "relative dot segment resolves to current document",
			raw: "./main.svg#shape",
			base: "https://example.test/docs/main.svg",
			document: "https://example.test/docs/main.svg",
			want: uriReferenceLocalFragment,
		},
		{
			name: "escaped unreserved path octet is equivalent",
			raw: "https://example.test/docs/%6dain.svg#shape",
			base: "https://example.test/docs/main.svg",
			document: "https://example.test/docs/main.svg",
			want: uriReferenceLocalFragment,
		},
		{
			name: "query remains part of resource identity",
			raw: "https://example.test/docs/main.svg?revision=2#shape",
			base: "https://example.test/docs/main.svg",
			document: "https://example.test/docs/main.svg",
			want: uriReferenceExternal,
		},
		{
			name: "same query identifies same resource",
			raw: "https://example.test/docs/main.svg?revision=%32#shape",
			base: "https://example.test/docs/main.svg?revision=2",
			document: "https://example.test/docs/main.svg?revision=2",
			want: uriReferenceLocalFragment,
		},
		{
			name: "reserved escape hex digits are case insensitive",
			raw: "https://example.test/docs/a%2fb.svg#shape",
			base: "https://example.test/docs/a%2Fb.svg",
			document: "https://example.test/docs/a%2Fb.svg",
			want: uriReferenceLocalFragment,
		},
		{
			name: "reserved escaped slash is not a path separator",
			raw: "https://example.test/docs/a%2Fb.svg#shape",
			base: "https://example.test/docs/a/b.svg",
			document: "https://example.test/docs/a/b.svg",
			want: uriReferenceExternal,
		},
		{
			name: "empty query marker remains significant",
			raw: "https://example.test/docs/main.svg?#shape",
			base: "https://example.test/docs/main.svg",
			document: "https://example.test/docs/main.svg",
			want: uriReferenceExternal,
		},
		{
			name: "different explicit port remains external",
			raw: "https://example.test:8443/docs/main.svg#shape",
			base: "https://example.test/docs/main.svg",
			document: "https://example.test/docs/main.svg",
			want: uriReferenceExternal,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyURIReference(tt.raw, tt.base, tt.document)
			if got.kind != tt.want {
				t.Fatalf("classifyURIReference() kind = %v, want %v (raw=%q base=%q document=%q)",
					got.kind, tt.want, tt.raw, tt.base, tt.document)
			}
		})
	}
}


// URI references preserve the distinction between XML attribute whitespace
// and whitespace inside quoted CSS url() strings.
func TestSVGReferenceWhitespaceContexts(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="base"><stop offset="0" stop-color="red"/></linearGradient><linearGradient id="nbsp" href="&#160;#base"><stop offset="0" stop-color="blue"/></linearGradient></defs></svg>`))
	if err != nil { t.Fatal(err) }
	gradients := parseGradients(root)
	if got := gradients["nbsp"]; got == nil || len(got.stops) != 1 || got.stops[0].col.B < 240 {
		t.Fatalf("NBSP-prefixed href unexpectedly resolved a template: %#v", got)
	}
	if got := svgNodeLocalFragmentReference(root.children[0].children[0], "\u00a0#base"); got != "" {
		t.Fatalf("NBSP-prefixed XML URI reference = %q, want invalid", got)
	}
	if got := svgNodeLocalFragmentReference(root.children[0].children[0], " \t#base\r\n"); got != "base" {
		t.Fatalf("XML-whitespace-wrapped URI reference = %q, want base", got)
	}
	if got := svgNodeCSSURLPaintReference(root, `url("#base ")`); got != "base " {
		t.Fatalf("quoted CSS URL fragment was altered: %q", got)
	}
}

// XML Base is computed for the complete element tree before URI consumers run.
// Keep these checks beside the existing URI identity/reference tests.
func TestAssignEffectiveBaseURIsResolvesAndInheritsRelativeValues(t *testing.T) {
	source := "<svg xmlns=\"http://www.w3.org/2000/svg\" xml:base=\"../assets/\"><g xml:base=\"../shared/\"><rect id=\"target\"/></g></svg>"
	root, err := parseSVG(strings.NewReader(source))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	documentBase, err := parseDocumentBaseURI("https://example.test/docs/main.svg")
	if err != nil { t.Fatal(err) }
	if err := assignEffectiveBaseURIs(root, documentBase); err != nil { t.Fatalf("assignEffectiveBaseURIs() error = %v", err) }
	if got, want := root.effectiveBaseURI, "https://example.test/assets/"; got != want { t.Fatalf("root effective base = %q, want %q", got, want) }
	group := root.children[0]
	if got, want := group.effectiveBaseURI, "https://example.test/shared/"; got != want { t.Fatalf("group effective base = %q, want %q", got, want) }
	if got, want := group.children[0].effectiveBaseURI, group.effectiveBaseURI; got != want { t.Fatalf("inherited child base = %q, want %q", got, want) }
	if got, want := root.documentBaseURI, "https://example.test/docs/main.svg"; got != want { t.Fatalf("document identity = %q, want %q", got, want) }
}

func TestAssignEffectiveBaseURIsKeepsRelativeBaseWithoutDocumentIdentity(t *testing.T) {
	root, err := parseSVG(strings.NewReader("<svg xmlns=\"http://www.w3.org/2000/svg\" xml:base=\"assets/\"><g xml:base=\"../shared/\"/></svg>"))
	if err != nil { t.Fatal(err) }
	if err := assignEffectiveBaseURIs(root, nil); err != nil { t.Fatalf("assignEffectiveBaseURIs() error = %v", err) }
	if got, want := root.effectiveBaseURI, "assets/"; got != want { t.Fatalf("root effective base = %q, want %q", got, want) }
	if got, want := root.children[0].effectiveBaseURI, "shared/"; got != want { t.Fatalf("child effective base = %q, want %q", got, want) }
	if root.documentBaseURI != "" { t.Fatalf("document identity without BaseURI = %q, want empty", root.documentBaseURI) }
}

func TestAssignEffectiveBaseURIsRejectsWhitespaceInXMLBase(t *testing.T) {
	root, err := parseSVG(strings.NewReader("<svg xmlns=\"http://www.w3.org/2000/svg\" xml:base=\"assets/ bad/\"/>"))
	if err != nil { t.Fatal(err) }
	if err := assignEffectiveBaseURIs(root, nil); err == nil { t.Fatal("assignEffectiveBaseURIs() accepted XML Base containing whitespace") }
}

func TestRenderUsesBaseURIAndXMLBaseForSameDocumentReferences(t *testing.T) {
	source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"4\" height=\"4\" xml:base=\"main.svg\"><defs><rect id=\"shape\" width=\"4\" height=\"4\" fill=\"red\"/></defs><use href=\"#shape\"/></svg>")
	img, err := Render(source, Options{Width: 4, Height: 4, BaseURI: "https://example.test/docs/main.svg"})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240 { t.Fatalf("same-document use pixel = %#v, want opaque red", got) }
}

func TestRenderDoesNotTreatXMLBaseRelativeFragmentAsLocalDocument(t *testing.T) {
	source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"4\" height=\"4\" xml:base=\"assets/\"><defs><rect id=\"shape\" width=\"4\" height=\"4\" fill=\"red\"/></defs><use href=\"#shape\"/></svg>")
	img, err := Render(source, Options{Width: 4, Height: 4, BaseURI: "https://example.test/docs/main.svg"})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	if got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA); got.A != 0 { t.Fatalf("reference under a different XML Base document painted locally: %#v", got) }
}


func TestNestedSVGUseReferenceInheritsEffectiveXMLBaseDocumentIdentity(t *testing.T) {
	tests := []struct {
		name, xmlBase string
		wantLocal bool
	}{
		{name: "nested base resolves to current document", xmlBase: "main.svg", wantLocal: true},
		{name: "nested base resolves to another document", xmlBase: "assets/", wantLocal: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><rect id="shape" width="4" height="4" fill="red"/></defs>
				<svg x="0" y="0" width="4" height="4" xml:base="` + tc.xmlBase + `">
					<use href="#shape"/>
				</svg>
			</svg>`)
			img, err := Render(source, Options{Width: 8, Height: 4, BaseURI: "https://example.test/docs/main.svg"})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
			if tc.wantLocal {
				if got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240 {
					t.Fatalf("nested SVG same-document use pixel = %#v, want opaque red", got)
				}
			} else if got.A != 0 {
				t.Fatalf("nested SVG use under external XML Base painted local target: %#v, want transparent", got)
			}
		})
	}
}
