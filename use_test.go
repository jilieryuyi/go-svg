package svg2image

import (
	"fmt"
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

// Consolidated use-instance nested reference, namespace, and symbol sizing coverage.
func TestNestedUseContextFillAndContextStrokeUseNearestInstance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<g id="leaf"><rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="1"/></g>
			<g id="branch"><use href="#leaf" x="1"/></g>
		</defs>
		<use href="#branch" x="1" y="1" fill="red" stroke="blue"/>
		<use href="#branch" x="9" y="1" fill="lime" stroke="purple"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, tc := range []struct {
		point [2]int
		fill string
	}{
		{point: [2]int{3, 2}, fill: "red"},
		{point: [2]int{11, 2}, fill: "lime"},
	} {
		got := img.RGBAAt(tc.point[0], tc.point[1])
		switch tc.fill {
		case "red":
			if got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240 {
				t.Errorf("nested use context-fill at %v = %#v, want opaque red", tc.point, got)
			}
		case "lime":
			if got.G < 240 || got.R > 10 || got.B > 10 || got.A < 240 {
				t.Errorf("nested use context-fill at %v = %#v, want opaque lime", tc.point, got)
			}
		}
	}
	for _, tc := range []struct {
		point [2]int
		want string
	}{
		{point: [2]int{3, 1}, want: "blue"},
		{point: [2]int{11, 1}, want: "purple"},
	} {
		got := img.RGBAAt(tc.point[0], tc.point[1])
		if got.A < 240 {
			t.Errorf("nested use context-stroke at %v = %#v, want opaque %s stroke", tc.point, got, tc.want)
		}
		if tc.want == "blue" && (got.B < 200 || got.R > 30 || got.G > 30) {
			t.Errorf("nested use context-stroke at %v = %#v, want blue", tc.point, got)
		}
		if tc.want == "purple" && (got.R < 100 || got.B < 100) {
			t.Errorf("nested use context-stroke at %v = %#v, want purple", tc.point, got)
		}
	}
}

func TestUseReferenceCycleWithNestedViewportFilterAndClipPathIsBounded(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<symbol id="a" viewBox="0 0 4 4">
				<svg width="4" height="4" viewBox="0 0 4 4">
					<defs>
						<filter id="f" x="0" y="0" width="4" height="4" filterUnits="userSpaceOnUse">
							<feFlood flood-color="red"/>
						</filter>
						<clipPath id="c" clipPathUnits="userSpaceOnUse"><rect width="2" height="4"/></clipPath>
					</defs>
					<rect width="4" height="4" filter="url(#f)" clip-path="url(#c)"/>
					<use href="#b"/>
				</svg>
			</symbol>
			<g id="b"><use href="#a"/></g>
		</defs>
		<use href="#a" x="2" y="2" width="4" height="4"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() with cyclic nested viewport references should be bounded, got %v", err)
	}
	for _, point := range [][2]int{{2, 2}, {3, 4}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
			t.Errorf("non-cyclic content at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{4, 3}, {6, 3}, {1, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("unexpected paint at %v = %#v, want transparent outside clip/instance", point, got)
		}
	}
}

func TestUseReferenceDepthLimitWithSymbolAndNestedViewport(t *testing.T) {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2" viewBox="0 0 2 2"><defs>`)
	for i := 0; i < maxSVGReferenceDepth-1; i++ {
		fmt.Fprintf(&source, `<symbol id="symbol-%d" viewBox="0 0 2 2"><svg width="2" height="2" viewBox="0 0 2 2"><use href="#symbol-%d"/></svg></symbol>`, i, i+1)
	}
	fmt.Fprintf(&source, `<symbol id="symbol-%d" viewBox="0 0 2 2"><rect width="2" height="2" fill="red"/></symbol>`, maxSVGReferenceDepth-1)
	source.WriteString(`</defs><use href="#symbol-0" width="2" height="2"/></svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render([]byte(source.String()), opts); err != nil {
		t.Fatalf("Render() at mixed Symbol/nested-viewport reference depth limit returned error: %v", err)
	}
}

func TestUseXLinkHrefFallbackWithAlternatePrefix(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink" width="2" height="2" viewBox="0 0 2 2">
		<defs>
			<rect id="target" width="2" height="2" fill="blue"/>
		</defs>
		<use legacy:href="#target"/>
	</svg>`)
	img, err := Render(src, Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.RGBAModel.Convert(img.At(0, 0)).(color.RGBA)
	if want := (color.RGBA{B: 255, A: 255}); got != want {
		t.Fatalf("rendered pixel = %#v, want %#v", got, want)
	}
}

func TestUseForeignHrefCannotOverrideSVGHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign" width="2" height="2" viewBox="0 0 2 2">
		<defs>
			<rect id="svg-target" width="2" height="2" fill="blue"/>
			<rect id="foreign-target" width="2" height="2" fill="red"/>
		</defs>
		<use href="#svg-target" foreign:href="#foreign-target"/>
	</svg>`)
	img, err := Render(src, Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.RGBAModel.Convert(img.At(0, 0)).(color.RGBA)
	if want := (color.RGBA{B: 255, A: 255}); got != want {
		t.Fatalf("rendered pixel = %#v, want %#v", got, want)
	}
}

func TestUseForeignHrefAloneDoesNotResolveReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign" width="2" height="2" viewBox="0 0 2 2">
		<defs><rect id="target" width="2" height="2" fill="red"/></defs>
		<use foreign:href="#target"/>
	</svg>`)
	img, err := Render(src, Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.RGBAModel.Convert(img.At(0, 0)).(color.RGBA)
	if want := (color.RGBA{}); got != want {
		t.Fatalf("rendered pixel = %#v, want transparent %#v", got, want)
	}
}

func TestUseSymbolGeometrySizeDefaultsAndUseOverrides(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="sized" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="red"/>
			</symbol>
		</defs>
		<use href="#sized" x="1" y="1"/>
		<use href="#sized" x="7" y="1" width="6" height="4"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(symbol geometry defaults and use overrides): %v", err)
	}

	assertRed := func(x, y int) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("pixel (%d,%d) = %#v, want opaque red", x, y, got)
		}
	}
	assertClear := func(x, y int) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel (%d,%d) = %#v, want transparent", x, y, got)
		}
	}

	// Without dimensions on <use>, the symbol's own geometry dimensions apply.
	for _, p := range [][2]int{{1, 1}, {4, 2}} {
		assertRed(p[0], p[1])
	}
	for _, p := range [][2]int{{5, 1}, {1, 3}, {6, 2}} {
		assertClear(p[0], p[1])
	}

	// Explicit dimensions on <use> override the symbol's 4×2 defaults.
	for _, p := range [][2]int{{7, 1}, {12, 4}} {
		assertRed(p[0], p[1])
	}
	for _, p := range [][2]int{{13, 1}, {7, 5}, {6, 2}} {
		assertClear(p[0], p[1])
	}
}

func TestUseSymbolGeometrySingleAxisOverridesPreserveOtherSymbolDimension(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="8" viewBox="0 0 18 8">
		<defs>
			<symbol id="sized" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="blue"/>
			</symbol>
		</defs>
		<use href="#sized" x="1" y="1" width="6"/>
		<use href="#sized" x="10" y="1" height="4"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 18, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(single-axis symbol size overrides): %v", err)
	}

	assertBlue := func(x, y int) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
			t.Errorf("pixel (%d,%d) = %#v, want opaque blue", x, y, got)
		}
	}
	assertClear := func(x, y int) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel (%d,%d) = %#v, want transparent", x, y, got)
		}
	}

	// Width-only override: 6×2. Height-only override: 4×4.
	for _, p := range [][2]int{{1, 1}, {6, 2}, {10, 1}, {13, 4}} {
		assertBlue(p[0], p[1])
	}
	for _, p := range [][2]int{{7, 1}, {1, 3}, {14, 1}, {10, 5}, {9, 2}} {
		assertClear(p[0], p[1])
	}
}

func TestUseSymbolPercentageGeometryDefaultsResolveAgainstContainingViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="percent" width="50%" height="50%" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="green"/>
			</symbol>
		</defs>
		<use href="#percent" x="2" y="1"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(percentage symbol geometry defaults): %v", err)
	}
	for _, p := range [][2]int{{2, 1}, {9, 4}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.G < 100 || got.R > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("percentage-sized symbol pixel %v = %#v, want opaque green", p, got)
		}
	}
	for _, p := range [][2]int{{1, 1}, {10, 4}, {2, 5}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside 50%% symbol viewport", p, got)
		}
	}
}

func TestUseSymbolZeroWidthOrHeightDisablesInstanceRendering(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="8" viewBox="0 0 18 8">
		<defs>
			<symbol id="sized" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="purple"/>
			</symbol>
		</defs>
		<use href="#sized" x="1" y="1" width="0"/>
		<use href="#sized" x="8" y="1" height="0"/>
		<use href="#sized" x="13" y="1"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 18, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(zero-sized symbol use instances): %v", err)
	}
	for _, p := range [][2]int{{1, 1}, {4, 2}, {8, 1}, {11, 2}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("zero-sized use pixel %v = %#v, want transparent", p, got)
		}
	}
	for _, p := range [][2]int{{13, 1}, {16, 2}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.R < 100 || got.B < 100 || got.A < 240 {
			t.Errorf("default-sized symbol pixel %v = %#v, want opaque purple", p, got)
		}
	}
}

func TestUseSymbolNegativeDimensionsAreIgnoredAndSymbolDefaultsRemain(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="sized" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="orange"/>
			</symbol>
		</defs>
		<use href="#sized" x="1" y="1" width="-3"/>
		<use href="#sized" x="8" y="1" height="-3"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(negative symbol use dimensions): %v", err)
	}
	for _, p := range [][2]int{{1, 1}, {4, 2}, {8, 1}, {11, 2}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.R < 200 || got.G < 70 || got.B > 30 || got.A < 240 {
			t.Errorf("negative override fallback pixel %v = %#v, want opaque orange from symbol defaults", p, got)
		}
	}
	for _, p := range [][2]int{{5, 1}, {1, 3}, {12, 1}, {8, 3}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside default symbol viewport", p, got)
		}
	}
}

func TestUseSymbolPercentageOverridesResolveOnceAndNegativePercentagesAreIgnored(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="sized" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="cyan"/>
			</symbol>
		</defs>
		<use href="#sized" x="1" y="1" width="50%" height="50%"/>
		<use href="#sized" x="10" y="1" width="-50%" height="-50%"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(percentage symbol use overrides): %v", err)
	}
	for _, p := range [][2]int{{1, 1}, {8, 4}, {10, 1}, {13, 2}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.G < 200 || got.B < 200 || got.R > 30 || got.A < 240 {
			t.Errorf("percentage symbol instance pixel %v = %#v, want opaque cyan", p, got)
		}
	}
	for _, p := range [][2]int{{9, 1}, {1, 5}, {14, 1}, {10, 3}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside resolved symbol viewport", p, got)
		}
	}
}

func TestUseSymbolPercentageXAndYResolveAgainstContainingViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="positioned" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="magenta"/>
			</symbol>
		</defs>
		<use href="#positioned" x="25%" y="25%"/>
		<use href="#positioned" x="50%" y="50%"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(percentage use x/y): %v", err)
	}
	for _, p := range [][2]int{{4, 2}, {7, 3}, {8, 4}, {11, 5}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.R < 200 || got.B < 200 || got.G > 30 || got.A < 240 {
			t.Errorf("percentage-positioned symbol pixel %v = %#v, want opaque magenta", p, got)
		}
	}
	for _, p := range [][2]int{{3, 2}, {8, 3}, {12, 4}, {4, 5}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside percentage-positioned instances", p, got)
		}
	}
}

func TestUsePercentagePositionUsesNearestNestedSVGViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="nested-position" width="8" height="4" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="lime"/>
			</symbol>
		</defs>
		<svg x="0" y="0" width="8" height="4" viewBox="0 0 16 8" preserveAspectRatio="none">
			<use href="#nested-position" x="50%" y="50%"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(use percentage position in nested viewBox): %v", err)
	}
	for _, p := range [][2]int{{4, 2}, {5, 2}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.G < 200 || got.R > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("nested viewport percentage use pixel %v = %#v, want opaque lime", p, got)
		}
	}
	for _, p := range [][2]int{{3, 2}, {6, 2}, {4, 3}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside nested percentage-positioned symbol", p, got)
		}
	}
}

func TestUsePercentagePositionWithNonZeroNestedViewBoxOrigin(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="offset-viewbox" width="8" height="4" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="yellow"/>
			</symbol>
		</defs>
		<svg x="0" y="0" width="8" height="4" viewBox="10 20 16 8" preserveAspectRatio="none">
			<use href="#offset-viewbox" x="75%" y="275%"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(use percentage position with non-zero viewBox origin): %v", err)
	}
	for _, p := range [][2]int{{1, 1}, {3, 1}, {1, 2}, {4, 2}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.R < 200 || got.G < 200 || got.B > 30 || got.A < 240 {
			t.Errorf("non-zero viewBox percentage use pixel %v = %#v, want opaque yellow", p, got)
		}
	}
	for _, p := range [][2]int{{0, 1}, {5, 1}, {1, 0}, {1, 3}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside non-zero viewBox positioned symbol", p, got)
		}
	}
}

func TestUsePercentagePositionComposesWithNestedSVGTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="transformed-position" width="8" height="4" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="red"/>
			</symbol>
		</defs>
		<g transform="translate(1 0)">
			<svg x="0" y="0" width="8" height="4" viewBox="10 20 16 8" preserveAspectRatio="none" transform="translate(2 1)">
				<use href="#transformed-position" x="75%" y="275%"/>
			</svg>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(transformed nested SVG percentage use): %v", err)
	}
	for _, p := range [][2]int{{4, 3}, {6, 3}, {4, 4}, {7, 4}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("transformed percentage use pixel %v = %#v, want opaque red", p, got)
		}
	}
	for _, p := range [][2]int{{3, 3}, {8, 3}, {4, 2}, {4, 5}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside transformed symbol instance", p, got)
		}
	}
}

func TestUsePercentagePositionComposesWithRotateAndSkewTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="0 0 20 10">
		<defs>
			<symbol id="transformed" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="blue"/>
			</symbol>
		</defs>
		<g transform="translate(12 -4) rotate(90)">
			<use href="#transformed" x="40%" y="20%"/>
		</g>
		<g transform="translate(1 0) skewX(10)">
			<use href="#transformed" x="60%" y="20%"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 20, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(use percentage position with rotate/skew): %v", err)
	}
	for _, p := range [][2]int{{8, 4}, {9, 5}, {13, 2}, {15, 3}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
			t.Errorf("rotated/skewed percentage use pixel %v = %#v, want opaque blue", p, got)
		}
	}
	for _, p := range [][2]int{{7, 4}, {10, 6}, {12, 2}, {17, 3}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside transformed instances", p, got)
		}
	}
}

func TestNestedSVGViewportClipsOverflowByDefaultAndHonorsVisible(t *testing.T) {
	render := func(overflow string) *image.RGBA {
		t.Helper()
		overflowAttr := ""
		if overflow != "" {
			overflowAttr = ` overflow="` + overflow + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8" viewBox="0 0 10 8">
			<svg x="2" y="2" width="4" height="3" viewBox="0 0 4 3" preserveAspectRatio="none"` + overflowAttr + `>
				<rect x="-1" y="0" width="6" height="3" fill="green"/>
			</svg>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 10, 8
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(nested SVG overflow=%q): %v", overflow, err)
		}
		return img
	}
	isGreen := func(img *image.RGBA, x, y int) bool {
		p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return p.G > 80 && p.G > p.R*2 && p.G > p.B*2 && p.A > 240
	}
	clipped := render("")
	for _, p := range [][2]int{{2, 3}, {5, 3}, {3, 2}, {3, 4}} {
		if !isGreen(clipped, p[0], p[1]) {
			t.Errorf("default overflow pixel %v should be inside nested viewport", p)
		}
	}
	for _, p := range [][2]int{{1, 3}, {6, 3}, {3, 1}, {3, 5}} {
		if isGreen(clipped, p[0], p[1]) {
			t.Errorf("default overflow pixel %v should be clipped by nested viewport", p)
		}
	}
	visible := render("visible")
	for _, p := range [][2]int{{1, 3}, {6, 3}, {3, 1}, {3, 5}} {
		if !isGreen(visible, p[0], p[1]) {
			t.Errorf("overflow=visible pixel %v should remain visible outside nested viewport", p)
		}
	}
}

func TestUseWidthAndHeightDoNotResizeReferencedGraphicsElement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<rect id="ordinary-rect" x="1" y="1" width="2" height="2" fill="orange"/>
		</defs>
		<use href="#ordinary-rect" x="5" y="2" width="6" height="4"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(use width/height on ordinary graphics element): %v", err)
	}
	isOrange := func(x, y int) bool {
		p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return p.R > 200 && p.G > 80 && p.G < 210 && p.B < 40 && p.A > 240
	}
	for _, p := range [][2]int{{6, 3}, {7, 3}, {6, 4}, {7, 4}} {
		if !isOrange(p[0], p[1]) {
			t.Errorf("pixel %v should contain the unscaled referenced rectangle", p)
		}
	}
	for _, p := range [][2]int{{5, 3}, {8, 3}, {9, 3}, {6, 2}, {6, 5}, {10, 5}} {
		if isOrange(p[0], p[1]) {
			t.Errorf("pixel %v should remain outside the native-size use instance", p)
		}
	}
}

func TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10" viewBox="0 0 16 10">
		<defs>
			<symbol id="nested-symbol" width="2" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="lime"/>
			</symbol>
			<use id="inner-use" href="#nested-symbol" x="1" y="1" width="3" height="2"/>
		</defs>
		<use href="#inner-use" x="5" y="2" width="8" height="6"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested use with symbol viewport): %v", err)
	}
	isLime := func(x, y int) bool {
		p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return p.G > 220 && p.R > 220 && p.B < 40 && p.A > 240
	}
	for _, p := range [][2]int{{6, 3}, {8, 3}, {6, 4}, {8, 4}} {
		if !isLime(p[0], p[1]) {
			t.Errorf("pixel %v should be inside the inner symbol's 3×2 viewport", p)
		}
	}
	for _, p := range [][2]int{{5, 3}, {9, 3}, {6, 2}, {6, 5}, {12, 5}} {
		if isLime(p[0], p[1]) {
			t.Errorf("pixel %v should be outside the nested use instance", p)
		}
	}
}

func TestNestedUsePercentagePositionAndSymbolSizeUseContainingViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12" viewBox="0 0 20 12">
		<defs>
			<symbol id="percentage-symbol" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="blue"/>
			</symbol>
			<use id="percentage-inner" href="#percentage-symbol" x="20%" y="20%" width="40%" height="40%"/>
		</defs>
		<use href="#percentage-inner" x="10%" y="10%" width="80%" height="80%"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 20, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested use percentage position and symbol size): %v", err)
	}
	isBlue := func(x, y int) bool {
		p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return p.B > 220 && p.R < 40 && p.G < 40 && p.A > 240
	}
	for _, p := range [][2]int{{6, 3}, {13, 3}, {6, 6}, {13, 6}} {
		if !isBlue(p[0], p[1]) {
			t.Errorf("pixel %v should be inside the 8×4 symbol viewport at (6,3)", p)
		}
	}
	for _, p := range [][2]int{{5, 3}, {14, 3}, {6, 2}, {6, 7}, {16, 8}} {
		if isBlue(p[0], p[1]) {
			t.Errorf("pixel %v should be outside the percentage-sized symbol instance", p)
		}
	}
}

func TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10" viewBox="0 0 16 10">
		<defs>
			<symbol id="transform-symbol" viewBox="0 0 2 1" preserveAspectRatio="none">
				<rect width="2" height="1" fill="red"/>
			</symbol>
			<use id="transformed-inner" href="#transform-symbol" x="1" y="1" transform="rotate(90)"/>
		</defs>
		<use href="#transformed-inner" x="8" y="2" transform="translate(1 0)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested use transform composition): %v", err)
	}
	isRed := func(x, y int) bool {
		p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return p.R > 220 && p.G < 40 && p.B < 40 && p.A > 240
	}
	for _, p := range [][2]int{{7, 3}, {7, 4}, {8, 3}, {8, 4}} {
		if !isRed(p[0], p[1]) {
			t.Errorf("pixel %v should be inside the composed transformed symbol instance", p)
		}
	}
	for _, p := range [][2]int{{6, 3}, {9, 3}, {7, 2}, {7, 5}, {10, 4}} {
		if isRed(p[0], p[1]) {
			t.Errorf("pixel %v should be outside the composed transformed symbol instance", p)
		}
	}
}
