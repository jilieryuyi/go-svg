package svg2image

import (
	"image/color"
	"strings"
	"testing"
)

// Consolidated from use_test.go
func TestUseRendersReferencedElementWithTranslation(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20" viewBox="0 0 30 20">
	<defs><rect id="tile" width="8" height="8" fill="red"/></defs>
	<use href="#tile" x="10" y="5"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(13,8)).(color.NRGBA)
	if got.R<200||got.G>30 {t.Fatalf("referenced rectangle pixel = %#v, want red",got)}
	outside:=color.NRGBAModel.Convert(img.At(3,3)).(color.NRGBA)
	if outside.A!=0 {t.Fatalf("unexpected paint outside use instance: %#v",outside)}
}

func TestUseInheritsPresentationFromUseElement(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">
	<defs><circle id="dot" cx="5" cy="5" r="4"/></defs>
	<use href="#dot" fill="blue" x="5"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(10,5)).(color.NRGBA)
	if got.B<200||got.R>30 {t.Fatalf("use inherited fill = %#v, want blue",got)}
}

func TestUseReferenceCycleIsBounded(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
	<defs><g id="a"><use href="#b"/></g><g id="b"><use href="#a"/></g></defs>
	<use href="#a"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=10;opts.Height=10
	if _,err:=Render(src,opts);err!=nil{t.Fatalf("cyclic use should be safely bounded, got %v",err)}
}


func TestUseInstantiatesSymbolViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10">
		<defs>
			<symbol id="icon" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="red"/>
			</symbol>
		</defs>
		<use href="#icon" x="3" y="2" width="4" height="4"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{3, 2}, {6, 5}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("symbol viewport pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{2, 2}, {7, 5}, {3, 6}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside symbol viewport", point, got)
		}
	}
}

func TestSymbolIsNotPaintedOutsideUse(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
		<symbol id="icon" viewBox="0 0 2 2"><rect width="2" height="2" fill="red"/></symbol>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.A != 0 {
		t.Fatalf("uninstantiated symbol pixel = %#v, want transparent", got)
	}
}


func TestUsePrefersSVG2HrefWheneverPresent(t *testing.T) {
	tests := []struct {
		name string
		href string
		xlinkHref string
		want string
	}{
		{name: "SVG 2 href wins", href: "#red", xlinkHref: "#blue", want: "red"},
		{name: "empty SVG 2 href remains authoritative", href: "", xlinkHref: "#blue", want: "transparent"},
		{name: "missing non-empty SVG 2 target does not fall back", href: "#missing", xlinkHref: "#blue", want: "transparent"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="10" height="10" viewBox="0 0 10 10">
				<defs>
					<rect id="red" width="5" height="5" fill="red"/>
					<rect id="blue" width="5" height="5" fill="blue"/>
				</defs>
				<use href="` + tt.href + `" xlink:href="` + tt.xlinkHref + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 10, 10
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
			switch tt.want {
			case "red":
				if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
					t.Fatalf("use pixel = %#v, want opaque red (SVG 2 href target)", got)
				}
			case "blue":
				if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
					t.Fatalf("use pixel = %#v, want opaque blue (XLink fallback target)", got)
				}
			case "transparent":
				if got.A != 0 {
					t.Fatalf("use pixel = %#v, want transparent when SVG 2 href is empty or unresolved", got)
				}
			}
		})
	}
}


func buildUseReferenceChainSVG(referenceCount int) []byte {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2" viewBox="0 0 2 2"><defs>`)
	for i := 0; i < referenceCount; i++ {
		fmt.Fprintf(&source, `<g id="node-%d">`, i)
		if i+1 < referenceCount {
			fmt.Fprintf(&source, `<use href="#node-%d"/>`, i+1)
		} else {
			source.WriteString(`<rect width="2" height="2" fill="red"/>`)
		}
		source.WriteString(`</g>`)
	}
	source.WriteString(`</defs><use href="#node-0"/></svg>`)
	return []byte(source.String())
}

func TestUseReferenceDepthAcceptsExactLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render(buildUseReferenceChainSVG(maxSVGReferenceDepth), opts); err != nil {
		t.Fatalf("Render() at exact reference-depth limit returned error: %v", err)
	}
}

func TestUseReferenceDepthRejectsOneOverLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render(buildUseReferenceChainSVG(maxSVGReferenceDepth+1), opts); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render() one over reference-depth limit error = %v, want ErrDocumentTooComplex", err)
	}
}


func TestUseAllowsSiblingInstancesOfSameReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs><rect id="tile" width="3" height="3" fill="red"/></defs>
		<use href="#tile" x="1"/>
		<use href="#tile" x="8"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, point := range [][2]int{{2, 1}, {9, 1}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("sibling use pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{5, 1}, {11, 1}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent between/outside instances", point, got)
		}
	}
}


func TestUseResolvesPercentEncodedFragmentIdentifiers(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<rect id="shape-one" width="3" height="3" fill="red"/>
			<rect id="✓" x="4" width="3" height="3" fill="blue"/>
		</defs>
		<use href="#shape%2Done"/>
		<use href="#%E2%9C%93"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, tc := range []struct {
		point [2]int
		want string
	}{
		{point: [2]int{1, 1}, want: "red"},
		{point: [2]int{5, 1}, want: "blue"},
	} {
		got := color.NRGBAModel.Convert(img.At(tc.point[0], tc.point[1])).(color.NRGBA)
		switch tc.want {
		case "red":
			if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
				t.Errorf("pixel %v = %#v, want opaque red", tc.point, got)
			}
		case "blue":
			if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
				t.Errorf("pixel %v = %#v, want opaque blue", tc.point, got)
			}
		}
	}
}

// Consolidated from use_symbol_aspect_ratio_alignment_test.go
func TestUseSymbolPreserveAspectRatioMaxAlignmentWithViewBoxOrigin(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8" viewBox="0 0 14 8">
		<defs>
			<symbol id="icon" viewBox="10 20 2 2" preserveAspectRatio="xMaxYMax">
				<rect x="10" y="20" width="2" height="2" fill="red"/>
			</symbol>
		</defs>
		<use href="#icon" x="2" y="1" width="8" height="4"/>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	got := color.NRGBAModel.Convert(img.At(9, 4)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("max-aligned symbol pixel = %#v, want opaque red", got)
	}

	for _, point := range [][2]int{{5, 4}, {6, 0}, {11, 4}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent", point, got)
		}
	}
}

// Consolidated from use_symbol_aspect_ratio_test.go
func TestUseSymbolPreserveAspectRatioMeetLetterboxes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<symbol id="icon" viewBox="0 0 2 2">
				<rect width="2" height="2" fill="red"/>
			</symbol>
		</defs>
		<use href="#icon" x="1" y="1" width="8" height="4"/>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, point := range [][2]int{{3, 2}, {6, 4}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("symbol content pixel %v = %#v, want opaque red", point, got)
		}
	}

	for _, point := range [][2]int{{1, 2}, {2, 2}, {7, 2}, {8, 2}, {4, 0}, {4, 6}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("letterbox or outside pixel %v = %#v, want transparent", point, got)
		}
	}
}

// Consolidated from use_symbol_percentage_viewport_test.go
func TestUseSymbolPercentageViewportUsesContainingSVGViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<symbol id="icon" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="red"/>
			</symbol>
		</defs>
		<use href="#icon" x="2" y="1" width="50%" height="50%"/>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, point := range [][2]int{{2, 1}, {7, 4}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("percentage-sized symbol pixel %v = %#v, want opaque red", point, got)
		}
	}

	for _, point := range [][2]int{{1, 1}, {8, 4}, {2, 5}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside 50%% symbol viewport", point, got)
		}
	}
}

// Consolidated from use_shared_mask_isolation_test.go
func TestUseInstancesKeepSharedObjectBoundingBoxMaskIsolated(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16" viewBox="0 0 40 16">
		<defs>
			<mask id="shared-mask" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<rect id="masked-shape" width="10" height="10" fill="red" mask="url(#shared-mask)"/>
		</defs>
		<use href="#masked-shape" x="2" y="3"/>
		<use href="#masked-shape" x="22" y="3"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, point := range [][2]int{{4, 7}, {24, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("visible use instance pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{9, 7}, {29, 7}, {17, 7}, {37, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("masked/outside use instance pixel %v = %#v, want transparent", point, got)
		}
	}
}

// Consolidated from use_href_empty_precedence_test.go
func TestUsePresentEmptyHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="4" height="4" viewBox="0 0 4 4">
		<defs><rect id="legacy-target" width="4" height="4" fill="red"/></defs>
		<use href="" xlink:href="#legacy-target"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("present empty SVG2 href unexpectedly rendered XLink target: %#v", got)
	}
}

func TestUseGeometryBoundsPresentEmptyHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">
		<defs><rect id="legacy-target" width="4" height="4"/></defs>
		<use href="" xlink:href="#legacy-target"/>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	use := root.children[1]
	bounds, err := nodeGeometryBounds(use, map[string]*svgNode{"legacy-target": root.children[0].children[0]}, make(map[string]bool))
	if err != nil {
		t.Fatalf("nodeGeometryBounds() error = %v", err)
	}
	if bounds.valid {
		t.Fatalf("present empty SVG2 href unexpectedly contributed XLink target bounds: %#v", bounds)
	}
}

// Consolidated from use_symbol_slice_test.go
func TestUseSymbolSliceClipsToViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<symbol id="wide" viewBox="0 0 4 2" preserveAspectRatio="xMidYMid slice">
				<rect x="0" y="0" width="1" height="2" fill="red"/>
				<rect x="1" y="0" width="2" height="2" fill="green"/>
				<rect x="3" y="0" width="1" height="2" fill="blue"/>
			</symbol>
		</defs>
		<use href="#wide" x="2" y="1" width="2" height="2"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// A square viewport displays the center of the 2:1 viewBox when using
	// xMidYMid slice, so only the central green region should remain visible.
	for _, point := range [][2]int{{2, 1}, {3, 1}, {2, 2}, {3, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.G < 100 || got.R > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("slice center pixel %v = %#v, want opaque green", point, got)
		}
	}
	for _, point := range [][2]int{{1, 1}, {4, 1}, {2, 0}, {2, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("slice overflow pixel %v = %#v, want transparent outside use viewport", point, got)
		}
	}
}

// Consolidated from use_filter_mask_composition_test.go
func TestUseInstancesComposeFilterAndMaskIndependently(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16" viewBox="0 0 40 16">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<filter id="shift" filterUnits="userSpaceOnUse" x="0" y="0" width="40" height="16">
				<feOffset dx="2" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" filter="url(#shift)"/>
		</defs>
		<use href="#effect-shape" x="2" y="3"/>
		<use href="#effect-shape" x="22" y="3"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, point := range [][2]int{{5, 7}, {25, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("filtered and masked use pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{3, 7}, {8, 7}, {23, 7}, {28, 7}, {17, 7}, {37, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("masked/outside use pixel %v = %#v, want transparent", point, got)
		}
	}
}

// Consolidated from use_context_stroke_user_space_pattern_render_test.go
// A context-stroke Pattern in a use shadow tree must stay anchored to the
// <use> context coordinate system. The referenced root translation moves
// the geometry but must not shift the Pattern phase.
func TestUseContextStrokeUserSpacePatternUsesUseCoordinateSystem(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4">
		<defs>
			<pattern id="use-user-space-stroke-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="3" height="2">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<g id="translated-stroke-pattern-target" transform="translate(4 0)">
				<rect x="0" y="1.5" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="2"/>
			</g>
		</defs>
		<use href="#translated-stroke-pattern-target" stroke="url(#use-user-space-stroke-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// At device x=5 the use-element coordinate has Pattern phase 2 (empty).
	// Rebasing through translate(4 0) would instead produce phase 1 (red).
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.A > 20 {
		t.Fatalf("translated context userSpace stroke Pattern pixel = %#v, want transparent phase", got)
	}
}

// Consolidated from use_symbol_overflow_test.go
func TestUseSymbolViewportOverflowClipping(t *testing.T) {
	tests := []struct {
		name       string
		overflow   string
		wantOutside bool
	}{
		{name: "default clips to symbol viewport"},
		{name: "visible allows overflow", overflow: ` overflow="visible"`, wantOutside: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="2" viewBox="0 0 6 2">
				<defs>
					<symbol id="icon" viewBox="0 0 2 2"` + tt.overflow + `>
						<rect x="-1" y="0" width="4" height="2" fill="red"/>
					</symbol>
				</defs>
				<use href="#icon" x="2" y="0" width="2" height="2"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 6, 2
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			inside := color.NRGBAModel.Convert(img.At(2, 1)).(color.NRGBA)
			if inside.R < 200 || inside.G > 30 || inside.B > 30 || inside.A < 240 {
				t.Fatalf("inside symbol viewport = %#v, want opaque red", inside)
			}

			outside := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
			if tt.wantOutside {
				if outside.R < 200 || outside.G > 30 || outside.B > 30 || outside.A < 240 {
					t.Errorf("overflow-visible pixel = %#v, want opaque red", outside)
				}
			} else if outside.A != 0 {
				t.Errorf("default-overflow pixel = %#v, want transparent outside viewport", outside)
			}
		})
	}
}

// Consolidated from use_nested_svg_filter_clip_render_test.go
func TestUseSymbolViewportComposesNestedSVGFilterAndClipPath(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<symbol id="filtered-icon" viewBox="0 0 4 4" preserveAspectRatio="none">
				<svg x="0" y="0" width="4" height="4" viewBox="0 0 4 4">
					<defs>
						<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
							<feFlood flood-color="red"/>
						</filter>
						<clipPath id="left-half" clipPathUnits="userSpaceOnUse">
							<rect x="0" y="0" width="2" height="4"/>
						</clipPath>
					</defs>
					<rect x="0" y="0" width="4" height="4" filter="url(#f)" clip-path="url(#left-half)"/>
				</svg>
			</symbol>
		</defs>
		<use href="#filtered-icon" x="4" y="2" width="8" height="8"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{4, 2}, {6, 5}, {7, 9}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
			t.Errorf("pixel inside instantiated filtered/clipped viewport at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{3, 5}, {8, 5}, {11, 5}, {6, 10}, {12, 5}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("pixel outside instantiated filtered/clipped viewport at %v = %#v, want transparent", point, got)
		}
	}
}
