package svg2image

import (
	"image/color"
	"strings"
	"testing"
)

func TestGroupOpacityCompositesOverlappingChildrenOnce(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="0 0 20 10">
	<g opacity="0.5">
		<rect x="0" y="0" width="15" height="10" fill="red"/>
		<rect x="5" y="0" width="15" height="10" fill="blue"/>
	</g></svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	overlap:=color.NRGBAModel.Convert(img.At(7,5)).(color.NRGBA)
	onlyTop:=color.NRGBAModel.Convert(img.At(17,5)).(color.NRGBA)
	if overlap.A<120||overlap.A>136 {t.Fatalf("overlap alpha = %d, want about 128 (group opacity applied once)",overlap.A)}
	if onlyTop.A<120||onlyTop.A>136 {t.Fatalf("single-child alpha = %d, want about 128",onlyTop.A)}
	if overlap.B<200||overlap.R>30 {t.Fatalf("top child should remain blue in overlap: %#v",overlap)}
}

func TestNestedGroupOpacityMultiplies(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
	<g opacity="0.5"><g opacity="0.5"><rect width="10" height="10" fill="green"/></g></g></svg>`)
	opts:=DefaultOptions();opts.Width=10;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	if got.A<55||got.A>72 {t.Fatalf("nested group alpha = %d, want about 64",got.A)}
}

// Consolidated from root_opacity_test.go
func TestRootSVGOpacityCompositesOverlappingChildrenOnce(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" opacity="0.5">
	<rect width="15" height="10" fill="red"/><rect x="5" width="15" height="10" fill="blue"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(7,5)).(color.NRGBA)
	if got.A<120||got.A>136{t.Fatalf("root overlap alpha = %d, want about 128",got.A)}
	if got.B<200||got.R>30{t.Fatalf("top child should be blue: %#v",got)}
}

// Consolidated from opacity_percent_test.go
// Consolidated from opacity_percent_test.go
func TestParseOpacitySupportsPercentages(t *testing.T) {
	tests := []struct { raw string; want float64 }{
		{"0.5", 0.5}, {"50%", 0.5}, {" 25% ", 0.25},
		{"150%", 1.5}, {"-10%", -0.1}, {"invalid%", 1}, {"NaN%", 1}, {"", 1},
	}
	for _, tt := range tests { if got := parseOpacity(tt.raw, 1); got != tt.want { t.Errorf("parseOpacity(%q) = %v, want %v", tt.raw, got, tt.want) } }
}

func TestGradientStopOpacitySupportsPercentage(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="g"><stop offset="0" stop-color="blue" stop-opacity="25%"/><stop offset="1" stop-color="red" style="stop-opacity: 50%"/></linearGradient></defs></svg>`))
	if err != nil { t.Fatal(err) }
	g := parseGradients(root)["g"]
	if g == nil || len(g.stops) != 2 { t.Fatalf("gradient stops = %#v", g) }
	if got := color.NRGBAModel.Convert(g.stops[0].col).(color.NRGBA).A; got != 64 { t.Errorf("presentation stop-opacity alpha = %d, want 64", got) }
	if got := color.NRGBAModel.Convert(g.stops[1].col).(color.NRGBA).A; got != 128 { t.Errorf("style stop-opacity alpha = %d, want 128", got) }
}

func TestRenderFillAndElementOpacityPercentages(t *testing.T) {
	for _, attr := range []string{`fill-opacity="50%"`, `opacity="50%"`, `style="fill-opacity:50%"`, `style="opacity:50%"`} {
		t.Run(attr, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><rect width="8" height="8" fill="red" ` + attr + `/></svg>`)
			opts := DefaultOptions(); opts.Width, opts.Height = 8, 8
			img, err := Render(src, opts); if err != nil { t.Fatal(err) }
			got := img.RGBAAt(4, 4)
			if got.R < 240 || got.A < 126 || got.A > 129 { t.Fatalf("pixel = %#v, want red with half alpha", got) }
		})
	}
}

func TestRenderStrokeOpacityPercentage(t *testing.T) {
	for _, attr := range []string{`stroke-opacity="50%"`, `style="stroke-opacity:50%"`} {
		t.Run(attr, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<path d="M2 6H10" fill="none" stroke="red" stroke-width="4" ` + attr + `/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 12, 12
			img, err := Render(src, opts)
			if err != nil { t.Fatal(err) }
			got := img.RGBAAt(6, 6)
			if got.R < 240 || got.A < 126 || got.A > 129 {
				t.Fatalf("stroke pixel = %#v, want red with half alpha", got)
			}
		})
	}
}

func TestRenderCombinedOpacityPercentages(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<rect width="8" height="8" fill="red" opacity="50%" fill-opacity="50%"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	got := img.RGBAAt(4, 4)
	if got.R < 240 || got.A < 62 || got.A > 65 {
		t.Fatalf("combined opacity pixel = %#v, want red with quarter alpha", got)
	}
}

// Consolidated from opacity_inheritance_compositing_render_test.go
func renderOpacityInheritanceFixture(t *testing.T, body string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">` + body + `</svg>`)
	img, err := Render(source, Options{Width: 20, Height: 10})
	if err != nil {
		t.Fatalf("Render opacity fixture: %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGFillOpacityIsInheritedAndAppliedPerPaintOperation(t *testing.T) {
	inherited := renderOpacityInheritanceFixture(t, `
		<g fill-opacity=".5">
			<rect width="15" height="10" fill="red"/>
			<rect x="5" width="15" height="10" fill="blue"/>
		</g>
	`)
	explicit := renderOpacityInheritanceFixture(t, `
		<rect width="15" height="10" fill="red" fill-opacity=".5"/>
		<rect x="5" width="15" height="10" fill="blue" fill-opacity=".5"/>
	`)
	if string(inherited) != string(explicit) {
		t.Fatal("group fill-opacity inheritance differs from applying the inherited value to each child paint")
	}

	// fill-opacity belongs to each paint operation: two overlapping half-alpha
	// paints produce 75% accumulated alpha, unlike group opacity's one-time
	// post-composition application.
	overlap := inherited[(5*20+7)*4 : (5*20+7)*4+4]
	single := inherited[(5*20+17)*4 : (5*20+17)*4+4]
	if overlap[3] < 190 || overlap[3] > 192 {
		t.Fatalf("overlap alpha = %d, want about 191 (two per-paint 50%% alphas)", overlap[3])
	}
	if single[3] < 126 || single[3] > 129 {
		t.Fatalf("single-paint alpha = %d, want about 128", single[3])
	}
	if overlap[2] < 165 || overlap[2] > 175 || overlap[0] < 80 || overlap[0] > 90 {
		t.Fatalf("overlap color = %v, want source-over mix of half-alpha red and blue", overlap)
	}
}

func TestSVGGroupOpacityRemainsDistinctFromInheritedFillOpacity(t *testing.T) {
	fillOpacity := renderOpacityInheritanceFixture(t, `
		<g fill-opacity=".5">
			<rect width="15" height="10" fill="red"/>
			<rect x="5" width="15" height="10" fill="blue"/>
		</g>
	`)
	groupOpacity := renderOpacityInheritanceFixture(t, `
		<g opacity=".5">
			<rect width="15" height="10" fill="red"/>
			<rect x="5" width="15" height="10" fill="blue"/>
		</g>
	`)
	fillAlpha := fillOpacity[(5*20+7)*4+3]
	groupAlpha := groupOpacity[(5*20+7)*4+3]
	if fillAlpha < 190 || fillAlpha > 192 {
		t.Fatalf("fill-opacity overlap alpha = %d, want about 191", fillAlpha)
	}
	if groupAlpha < 126 || groupAlpha > 129 {
		t.Fatalf("group opacity overlap alpha = %d, want about 128", groupAlpha)
	}
	if fillAlpha <= groupAlpha+50 {
		t.Fatalf("fill-opacity and group opacity collapsed to equivalent behavior: fill=%d group=%d", fillAlpha, groupAlpha)
	}
}


// Opacity is non-inherited by default, but an explicit inherit keyword must
// see the parent's computed value even across an isolated group surface.
func TestExplicitOpacityInheritanceAcrossGroups(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="15" height="5">
		<g opacity=".5">
			<rect width="5" height="5" fill="red" opacity="inherit"/>
			<g opacity="inherit"><rect x="5" width="5" height="5" fill="green"/></g>
			<rect x="10" width="5" height="5" fill="blue"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 15, Height: 5})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, tc := range []struct{x int; wantAlpha uint8}{
		{x:2, wantAlpha:64}, // explicit leaf opacity inherits .5, then group opacity applies .5
		{x:7, wantAlpha:64}, // nested group opacity explicitly inherits .5
		{x:12, wantAlpha:128}, // absent opacity remains the initial value 1
	} {
		got := color.NRGBAModel.Convert(img.At(tc.x, 2)).(color.NRGBA)
		if got.A < tc.wantAlpha-2 || got.A > tc.wantAlpha+2 {
			t.Errorf("pixel alpha at x=%d = %d, want %d", tc.x, got.A, tc.wantAlpha)
		}
	}
}

// A child with no opacity declaration must not inherit the group's opacity as
// a property value; only the isolated group compositing step applies it.
func TestOpacityDoesNotBecomeInheritedForUnspecifiedChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="5">
		<g opacity=".4"><rect width="10" height="5" fill="purple"/></g>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 5})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.A < 100 || got.A > 104 {
		t.Fatalf("ordinary child alpha = %d, want about 102 from one group composite", got.A)
	}
}


// SVG 2 defines use as a compositing group for its shadow content. Its opacity
// must be applied once to the complete referenced subtree, not to each child.
func TestUseOpacityCompositesReferencedSubtreeOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<defs><g id="overlap">
			<rect width="15" height="10" fill="red"/>
			<rect x="5" width="15" height="10" fill="blue"/>
		</g></defs>
		<use href="#overlap" opacity=".5"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, x := range []int{7, 17} {
		got := color.NRGBAModel.Convert(img.At(x, 5)).(color.NRGBA)
		if got.A < 126 || got.A > 129 {
			t.Errorf("pixel alpha at x=%d = %d, want about 128 from one use-group composite", x, got.A)
		}
	}
	got := color.NRGBAModel.Convert(img.At(7, 5)).(color.NRGBA)
	if got.B < 200 || got.R > 30 { t.Fatalf("overlapping referenced child should remain blue: %#v", got) }
}


// SVG 2 lists a elements among containers to which group opacity applies.
func TestAnchorOpacityCompositesOverlappingChildrenOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<a opacity=".5">
			<rect width="15" height="10" fill="red"/>
			<rect x="5" width="15" height="10" fill="blue"/>
		</a>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, x := range []int{7, 17} {
		got := color.NRGBAModel.Convert(img.At(x, 5)).(color.NRGBA)
		if got.A < 126 || got.A > 129 {
			t.Errorf("anchor pixel alpha at x=%d = %d, want about 128 from one group composite", x, got.A)
		}
	}
	got := color.NRGBAModel.Convert(img.At(7, 5)).(color.NRGBA)
	if got.B < 200 || got.R > 30 { t.Fatalf("overlapping anchor child should remain blue: %#v", got) }
}

// A symbol becomes the instance root when referenced by use. Its own opacity
// and the host use opacity are separate group effects and therefore multiply.
func TestSymbolAndUseOpacityComposeAsNestedGroups(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<defs><symbol id="icon" viewBox="0 0 20 10" opacity=".5">
			<rect width="15" height="10" fill="red"/>
			<rect x="5" width="15" height="10" fill="blue"/>
		</symbol></defs>
		<use href="#icon" width="20" height="10" opacity=".5"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, x := range []int{7, 17} {
		got := color.NRGBAModel.Convert(img.At(x, 5)).(color.NRGBA)
		if got.A < 62 || got.A > 66 {
			t.Errorf("nested symbol/use alpha at x=%d = %d, want about 64", x, got.A)
		}
	}
	got := color.NRGBAModel.Convert(img.At(7, 5)).(color.NRGBA)
	if got.B < 200 || got.R > 30 { t.Fatalf("overlapping symbol child should remain blue: %#v", got) }
}

// switch is a container group: it selects one eligible child, then applies
// its opacity once to the selected child subtree.
func TestSwitchOpacityCompositesSelectedChildOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<switch opacity=".5">
			<g><rect width="15" height="10" fill="red"/><rect x="5" width="15" height="10" fill="blue"/></g>
			<rect width="20" height="10" fill="green"/>
		</switch>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, x := range []int{7, 17} {
		got := color.NRGBAModel.Convert(img.At(x, 5)).(color.NRGBA)
		if got.A < 126 || got.A > 129 { t.Errorf("switch alpha at x=%d = %d, want about 128", x, got.A) }
	}
	got := color.NRGBAModel.Convert(img.At(7, 5)).(color.NRGBA)
	if got.B < 200 || got.R > 30 { t.Fatalf("selected switch child should preserve blue top child: %#v", got) }
}

// Unsupported requiredExtensions must not be treated as an eligible switch child.
func TestSwitchSkipsChildWithUnsupportedRequiredExtensions(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<switch>
			<rect requiredExtensions="urn:unsupported:feature" width="10" height="10" fill="red"/>
			<rect width="10" height="10" fill="green"/>
		</switch>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 10})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if got.G < 200 || got.R > 30 { t.Fatalf("switch should skip unsupported extension child and select green fallback: %#v", got) }
}

func TestSystemLanguageMatchesPreferredLanguagePrefix(t *testing.T) {
	cases := []struct { value string; preferred []string; want bool }{
		{"zh-Hans-CN, en", []string{"zh-Hans"}, true},
		{"zh-TW, en", []string{"zh"}, true},
		{"en", []string{"en-US"}, false},
		{"en-US", []string{"en"}, true},
		{"en", []string{"en-US"}, false},
		{"zh-Hans", []string{"zh-Hans-CN"}, false},
		{"fr", []string{"en-US", "zh-CN"}, false},
		{" , ", []string{"en"}, false},
		{"EN", []string{"en-us"}, true},
		{"en_US", []string{"en"}, false},
	}
	for _, tc := range cases {
		if got := systemLanguageMatches(tc.value, tc.preferred); got != tc.want { t.Errorf("systemLanguageMatches(%q, %v) = %v, want %v", tc.value, tc.preferred, got, tc.want) }
	}
}

func TestSwitchSelectsFirstMatchingSystemLanguage(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<switch>
			<rect systemLanguage="fr" width="10" height="10" fill="red"/>
			<rect systemLanguage="zh-Hans-CN" width="10" height="10" fill="blue"/>
			<rect width="10" height="10" fill="green"/>
		</switch>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 10, Languages: []string{"zh-Hans"}})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if got.B < 200 || got.R > 30 { t.Fatalf("switch selected wrong language child: %#v", got) }
}

func TestSwitchFallsBackWhenNoSystemLanguageMatches(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<switch>
			<rect systemLanguage="fr" width="10" height="10" fill="red"/>
			<rect systemLanguage="ja" width="10" height="10" fill="blue"/>
			<rect width="10" height="10" fill="green"/>
		</switch>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 10, Languages: []string{"en-US"}})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if got.G < 200 || got.R > 30 { t.Fatalf("switch should select unconditional fallback: %#v", got) }
}

func TestConditionalProcessingAppliesOutsideSwitch(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<rect systemLanguage="fr" width="10" height="10" fill="red"/>
		<g systemLanguage="zh-Hans-CN"><rect x="10" width="10" height="10" fill="blue"/></g>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 10, Languages: []string{"zh-Hans-CN"}})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	left := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if left.A != 0 { t.Fatalf("non-matching direct child should not render: %#v", left) }
	right := color.NRGBAModel.Convert(img.At(15, 5)).(color.NRGBA)
	if right.B < 200 || right.R > 30 { t.Fatalf("matching conditional container should render descendants: %#v", right) }
}

func TestConditionalProcessingAppliesToRootSVG(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" systemLanguage="fr"><rect width="10" height="10" fill="red"/></svg>`)
	img, err := Render(src, Options{Width: 10, Height: 10, Languages: []string{"en-US"}})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if got.A != 0 { t.Fatalf("root SVG failing systemLanguage must suppress its subtree: %#v", got) }
}

func TestConditionalProcessingDoesNotBlockUseReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs><g id="conditional" systemLanguage="fr" requiredExtensions="https://example.test/unsupported/1.0"><rect width="10" height="10" fill="red"/></g></defs>
		<use href="#conditional"/>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 10, Languages: []string{"en-US"}})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if got.A == 0 || got.R < 200 { t.Fatalf("use must render a referenced target even when its own systemLanguage does not match: %#v", got) }
}

func TestValidLanguageTagBCP47Syntax(t *testing.T) {
	valid := []string{"en", "en-US", "zh-Hans-CN", "sr-Latn-RS", "de-CH-1901", "sl-rozaj-biske", "en-a-foo", "en-x-private", "x-private", "i-klingon", "sgn-BE-FR", "und", "abcd", "abcdefgh"}
	for _, tag := range valid { if !validLanguageTag(tag) { t.Errorf("validLanguageTag(%q) = false, want true", tag) } }
	invalid := []string{"", "en_US", "en--US", "e", "abcdefghi-j", "en-a", "en-a-foo-a-bar", "en-1901-1901", "x", "en-ä", "Kn", "en-123456789"}
	for _, tag := range invalid { if validLanguageTag(tag) { t.Errorf("validLanguageTag(%q) = true, want false", tag) } }
}

func TestSystemLanguageRejectsMalformedAndReversePrefixTags(t *testing.T) {
	cases := []struct { value string; preferred []string; want bool }{
		{"en_US", []string{"en-US"}, false},
		{"en--US", []string{"en"}, false},
		{"en", []string{"en-US"}, false},
		{"en-US", []string{"en"}, true},
		{"zh-Hans", []string{"zh-Hans-CN"}, false},
		{"zh-Hans-CN", []string{"zh-Hans"}, true},
	}
	for _, tc := range cases { if got := systemLanguageMatches(tc.value, tc.preferred); got != tc.want { t.Errorf("systemLanguageMatches(%q, %v) = %v, want %v", tc.value, tc.preferred, got, tc.want) } }
}

func TestRequiredExtensionsUsesAllOfURITokens(t *testing.T) {
	supported := map[string]struct{}{
		"https://example.test/svg/ext-a/1.0": {},
		"https://example.test/svg/ext-b/2.0": {},
	}
	cases := []struct { value string; want bool }{
		{"https://example.test/svg/ext-a/1.0", true},
		{"https://example.test/svg/ext-a/1.0 https://example.test/svg/ext-b/2.0", true},
		{"https://example.test/svg/ext-a/1.0\thttps://example.test/svg/ext-b/2.0", true},
		{"https://example.test/svg/ext-a/1.0 https://example.test/svg/unknown/1.0", false},
		{"", false},
		{" \t\r\n\f ", false},
	}
	for _, tc := range cases {
		if got := requiredExtensionsSupported(tc.value, supported); got != tc.want { t.Errorf("requiredExtensionsSupported(%q) = %v, want %v", tc.value, got, tc.want) }
	}
}

func TestRendererDoesNotClaimUnregisteredRequiredExtensions(t *testing.T) {
	for _, value := range []string{"https://example.test/svg/ext/1.0", "https://example.test/svg/ext-a/1.0 https://example.test/svg/ext-b/2.0", ""} {
		n := &svgNode{name: "rect", attrs: map[string]string{"requiredExtensions": value}}
		if conditionalProcessingMatches(n, nil) { t.Errorf("renderer must not claim unsupported extension requirements: %q", value) }
	}
}

func TestConditionalProcessingStillAppliesToUseDescendants(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<defs><g id="conditional" systemLanguage="fr"><rect systemLanguage="fr" width="10" height="10" fill="red"/></g></defs>
		<use href="#conditional"/>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 10, Languages: []string{"en-US"}})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if got.A != 0 { t.Fatalf("conditional processing on a referenced target's descendants must remain active: %#v", got) }
}

func TestConditionalProcessingInsideMaskContent(t *testing.T) {
	for _, tc := range []struct { language string; wantVisible bool }{{"en", false}, {"fr", true}} {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><defs><mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="10" height="10"><rect width="10" height="10" fill="white" systemLanguage="fr"/></mask></defs><rect width="10" height="10" fill="red" mask="url(#m)"/></svg>`)
		img, err := Render(src, Options{Width: 10, Height: 10, Languages: []string{tc.language}}); if err != nil { t.Fatalf("Render(%s) error = %v", tc.language, err) }
		got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
		if (got.A > 0) != tc.wantVisible { t.Errorf("mask child for language %s: alpha=%d, want visible=%v", tc.language, got.A, tc.wantVisible) }
	}
}

func TestConditionalProcessingInsideClipPathContent(t *testing.T) {
	for _, tc := range []struct { language string; wantVisible bool }{{"en", false}, {"fr", true}} {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><defs><clipPath id="c"><rect width="10" height="10" systemLanguage="fr"/></clipPath></defs><rect width="10" height="10" fill="red" clip-path="url(#c)"/></svg>`)
		img, err := Render(src, Options{Width: 10, Height: 10, Languages: []string{tc.language}}); if err != nil { t.Fatalf("Render(%s) error = %v", tc.language, err) }
		got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
		if (got.A > 0) != tc.wantVisible { t.Errorf("clipPath child for language %s: alpha=%d, want visible=%v", tc.language, got.A, tc.wantVisible) }
	}
}

func TestConditionalProcessingInsidePatternContent(t *testing.T) {
	for _, tc := range []struct { language string; wantVisible bool }{{"en", false}, {"fr", true}} {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><defs><pattern id="p" patternUnits="userSpaceOnUse" width="10" height="10"><rect width="10" height="10" fill="red" systemLanguage="fr"/></pattern></defs><rect width="10" height="10" fill="url(#p)"/></svg>`)
		img, err := Render(src, Options{Width: 10, Height: 10, Languages: []string{tc.language}}); if err != nil { t.Fatalf("Render(%s) error = %v", tc.language, err) }
		got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
		if (got.A > 0) != tc.wantVisible { t.Errorf("pattern child for language %s: alpha=%d, want visible=%v", tc.language, got.A, tc.wantVisible) }
	}
}

func TestConditionalProcessingOnNeverRenderedResourceRootsDoesNotSuppressEffects(t *testing.T) {
	cases := []struct { name, source string }{
		{"mask", `<defs><mask id="m" systemLanguage="fr" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="10" height="10"><rect width="10" height="10" fill="white"/></mask></defs><rect width="10" height="10" fill="red" mask="url(#m)"/>`},
		{"clipPath", `<defs><clipPath id="c" systemLanguage="fr"><rect width="10" height="10"/></clipPath></defs><rect width="10" height="10" fill="red" clip-path="url(#c)"/>`},
		{"pattern", `<defs><pattern id="p" systemLanguage="fr" patternUnits="userSpaceOnUse" width="10" height="10"><rect width="10" height="10" fill="red"/></pattern></defs><rect width="10" height="10" fill="url(#p)"/>`},
	}
	for _, tc := range cases {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">`+tc.source+`</svg>`)
		img, err := Render(src, Options{Width: 10, Height: 10, Languages: []string{"en"}}); if err != nil { t.Fatalf("%s Render() error = %v", tc.name, err) }
		got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
		if got.A == 0 { t.Errorf("conditional attribute on never-rendered %s resource root must not suppress its effect", tc.name) }
	}
}

func TestConditionalProcessingInsideMarkerContent(t *testing.T) {
	for _, tc := range []struct { language string; wantVisible bool }{{"en", false}, {"fr", true}} {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12"><defs><marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="0" orient="0"><rect width="4" height="4" fill="red" systemLanguage="fr"/></marker></defs><path d="M2 4 L3 4" fill="none" stroke="black" marker-end="url(#m)"/></svg>`)
		img, err := Render(src, Options{Width: 12, Height: 12, Languages: []string{tc.language}}); if err != nil { t.Fatalf("Render(%s) error = %v", tc.language, err) }
		got := color.NRGBAModel.Convert(img.At(4, 5)).(color.NRGBA)
		if (got.R > 200 && got.A > 0) != tc.wantVisible { t.Errorf("marker child for language %s: pixel=%#v, want visible=%v", tc.language, got, tc.wantVisible) }
	}
}

func TestConditionalProcessingOnNeverRenderedMarkerRootDoesNotSuppressMarker(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12"><defs><marker id="m" systemLanguage="fr" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="0" orient="0"><rect width="4" height="4" fill="red"/></marker></defs><path d="M2 4 L3 4" fill="none" stroke="black" marker-end="url(#m)"/></svg>`)
	img, err := Render(src, Options{Width: 12, Height: 12, Languages: []string{"en"}}); if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(4, 5)).(color.NRGBA)
	if got.R < 200 || got.A == 0 { t.Fatalf("conditional attribute on never-rendered marker root must not suppress its effect: %#v", got) }
}
