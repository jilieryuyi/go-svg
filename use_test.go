package svg2image

import (
	"sort"
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
)

// Consolidated from use_test.go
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
			<g id="leaf"><rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="2"/></g>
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
		{point: [2]int{1, 2}, want: "blue"},
		{point: [2]int{9, 2}, want: "purple"},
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
	got := color.RGBAModel.Convert(img.At(1, 1)).(color.RGBA)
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
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 32 16">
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
	for _, p := range [][2]int{{2, 1}, {3, 1}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.G < 200 || got.R > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("nested viewport percentage use pixel %v = %#v, want opaque lime", p, got)
		}
	}
	for _, p := range [][2]int{{1, 1}, {4, 1}, {2, 2}} {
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

// SVG length-percentage math for use x/y must resolve in the nearest
// nested viewport's user coordinate system before host transforms are composed.
func TestUsePercentagePositionCSSMathComposesWithNestedSVGTransform(t *testing.T) {
	render := func(axis, position string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
			<defs>
				<symbol id="math-position" viewBox="0 0 2 2" preserveAspectRatio="none">
					<rect width="2" height="2" fill="red"/>
				</symbol>
			</defs>
			<g transform="translate(1 0)">
				<svg x="0" y="0" width="8" height="4" viewBox="10 20 16 8" preserveAspectRatio="none" transform="translate(2 1)">
					<use href="#math-position" width="2" height="2" ` + axis + `="` + position + `"/>
				</svg>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(use %s=%q): %v", axis, position, err)
		}
		return img
	}

	for _, tc := range []struct {
		axis, expression, resolved string
	}{
		{axis: "x", expression: "calc(75% + 1px)", resolved: "13"},
		{axis: "y", expression: "calc(75% + 1px)", resolved: "7"},
	} {
		t.Run(tc.axis, func(t *testing.T) {
			mathPosition := render(tc.axis, tc.expression)
			resolvedPosition := render(tc.axis, tc.resolved)
			if !bytes.Equal(mathPosition.Pix, resolvedPosition.Pix) {
				t.Fatalf("%s=%q must match its resolved user-space coordinate %s", tc.axis, tc.expression, tc.resolved)
			}
		})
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
	for _, p := range [][2]int{{4, 2}, {6, 2}, {4, 3}, {7, 3}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("transformed percentage use pixel %v = %#v, want opaque red", p, got)
		}
	}
	for _, p := range [][2]int{{3, 2}, {8, 2}, {4, 1}, {4, 4}} {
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
	for _, p := range [][2]int{{8, 5}, {9, 6}, {14, 3}, {15, 3}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
			t.Errorf("rotated/skewed percentage use pixel %v = %#v, want opaque blue", p, got)
		}
	}
	for _, p := range [][2]int{{7, 4}, {10, 6}, {12, 2}, {18, 3}} {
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
				<rect x="-1" y="-1" width="6" height="5" fill="green"/>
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
	// The outer <use> references another <use>, not the Symbol itself.
	// Its width/height therefore must not replace the inner instance's 3×2
	// Symbol viewport. Check analytical bounds independently from raster output.
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil {
		t.Fatalf("parse nested-use bounds fixture: %v", err)
	}
	ids := map[string]*svgNode{
		"nested-symbol": root.children[0].children[0],
		"inner-use":     root.children[0].children[1],
	}
	bounds, err := nodeGeometryBoundsWithViewport(root.children[1], ids, make(map[string]bool), 16, 10, 16, 16, nil)
	if err != nil {
		t.Fatalf("nested-use geometry bounds: %v", err)
	}
	if !bounds.valid || bounds.minX != 6 || bounds.minY != 3 || bounds.maxX != 9 || bounds.maxY != 5 {
		t.Fatalf("nested-use geometry bounds = %#v, want inner Symbol instance [6,3]-[9,5] (outer use width/height must not resize it)", bounds)
	}

	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested use with symbol viewport): %v", err)
	}
	isLime := func(x, y int) bool {
		p := img.RGBAAt(x, y)
		return p.G > 220 && p.R < 40 && p.B < 40 && p.A > 240
	}
	// Report the complete painted footprint when nested instance placement diverges.
	painted := image.Rectangle{}
	foundPaint := false
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if isLime(x, y) {
				pixel := image.Rect(x, y, x+1, y+1)
				if !foundPaint { painted, foundPaint = pixel, true } else { painted = painted.Union(pixel) }
			}
		}
	}
	t.Logf("nested use lime painted bounds = %v (found=%v)", painted, foundPaint)
	for _, p := range [][2]int{{6, 3}, {8, 3}, {6, 4}, {8, 4}} {
		if !isLime(p[0], p[1]) {
			got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
			t.Errorf("pixel %v = %#v; should be inside the inner symbol's 3×2 viewport", p, got)
		}
	}
	for _, p := range [][2]int{{5, 3}, {9, 3}, {6, 2}, {6, 5}, {12, 5}} {
		if isLime(p[0], p[1]) {
			got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
			t.Errorf("pixel %v = %#v; should be outside the nested use instance", p, got)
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
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil {
		t.Fatalf("parse percentage-sized nested-use fixture: %v", err)
	}
	ids := map[string]*svgNode{
		"percentage-symbol": root.children[0].children[0],
		"percentage-inner": root.children[0].children[1],
	}
	bounds, err := nodeGeometryBoundsWithViewport(root.children[1], ids, make(map[string]bool), 20, 12, 16, 16, nil)
	if err != nil {
		t.Fatalf("percentage-sized nested-use geometry bounds: %v", err)
	}
	if !bounds.valid || math.Abs(bounds.minX-6) > 1e-9 || math.Abs(bounds.minY-3.6) > 1e-9 || math.Abs(bounds.maxX-14) > 1e-9 || math.Abs(bounds.maxY-8.4) > 1e-9 {
		t.Fatalf("percentage-sized nested-use geometry bounds = %#v, want [6,3.6]-[14,8.4]", bounds)
	}
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested use percentage position and symbol size): %v", err)
	}
	isBlue := func(x, y int) bool {
		p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return p.B > 220 && p.R < 40 && p.G < 40 && p.A > 240
	}
	// Report the complete painted footprint when nested instance placement diverges.
	painted := image.Rectangle{}
	foundPaint := false
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if isBlue(x, y) {
				pixel := image.Rect(x, y, x+1, y+1)
				if !foundPaint { painted, foundPaint = pixel, true } else { painted = painted.Union(pixel) }
			}
		}
	}
	t.Logf("nested use blue painted bounds = %v (found=%v)", painted, foundPaint)
	for _, p := range [][2]int{{6, 4}, {13, 4}, {6, 7}, {13, 7}} {
		if !isBlue(p[0], p[1]) {
			t.Errorf("pixel %v = %#v; should be inside the 8×4.8 symbol viewport at (6,3)", p, color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA))
		}
	}
	for _, p := range [][2]int{{5, 4}, {14, 4}, {6, 2}, {6, 9}, {16, 8}} {
		if isBlue(p[0], p[1]) {
			t.Errorf("pixel %v = %#v; should be outside the percentage-sized symbol instance", p, color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA))
		}
	}
}

func TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10" viewBox="0 0 16 10">
		<defs>
			<symbol id="transform-symbol" viewBox="0 0 2 1" preserveAspectRatio="none">
				<rect width="2" height="1" fill="red"/>
			</symbol>
			<use id="transformed-inner" href="#transform-symbol" x="1" y="1" width="2" height="2" transform="rotate(90)"/>
		</defs>
		<use href="#transformed-inner" x="8" y="2" transform="translate(1 0)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 10
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil {
		t.Fatalf("parse transformed nested-use fixture: %v", err)
	}
	ids := map[string]*svgNode{
		"transform-symbol": root.children[0].children[0],
		"transformed-inner": root.children[0].children[1],
	}
	bounds, err := nodeGeometryBoundsWithViewport(root.children[1], ids, make(map[string]bool), 16, 10, 16, 16, nil)
	if err != nil {
		t.Fatalf("transformed nested-use geometry bounds: %v", err)
	}
	if !bounds.valid || math.Abs(bounds.minX-6) > 1e-9 || math.Abs(bounds.minY-3) > 1e-9 || math.Abs(bounds.maxX-8) > 1e-9 || math.Abs(bounds.maxY-5) > 1e-9 {
		t.Fatalf("transformed nested-use geometry bounds = %#v, want [6,3]-[8,5]", bounds)
	}
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested use transform composition): %v", err)
	}
	isRed := func(x, y int) bool {
		p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return p.R > 220 && p.G < 40 && p.B < 40 && p.A > 240
	}
	// Report the complete painted footprint when nested instance placement diverges.
	painted := image.Rectangle{}
	foundPaint := false
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if isRed(x, y) {
				pixel := image.Rect(x, y, x+1, y+1)
				if !foundPaint { painted, foundPaint = pixel, true } else { painted = painted.Union(pixel) }
			}
		}
	}
	t.Logf("nested use red painted bounds = %v (found=%v)", painted, foundPaint)
	outerStyle := styleForWithBudget(root.children[1], svgStyle{fontSize: 16}, nil)
	outerTransform, outerTransformErr := nodeTransformWithContext(root.children[1], ids, make(map[string]bool), 16, 10, outerStyle.fontSize, 16, nil, outerStyle, floatBounds{}, false)
	if outerTransformErr != nil { t.Fatalf("outer use transform: %v", outerTransformErr) }
	t.Logf("outer use transform matrix = %#v", outerTransform)
	innerStyle := styleForWithBudget(ids["transformed-inner"], svgStyle{fontSize: 16}, nil)
	innerTransform, innerTransformErr := nodeTransformWithContext(ids["transformed-inner"], ids, make(map[string]bool), 16, 10, innerStyle.fontSize, 16, nil, innerStyle, floatBounds{}, false)
	if innerTransformErr != nil { t.Fatalf("inner use transform: %v", innerTransformErr) }
	t.Logf("inner use transform matrix = %#v", innerTransform)
	for _, p := range [][2]int{{6, 3}, {6, 4}, {7, 3}, {7, 4}} {
		if !isRed(p[0], p[1]) {
			t.Errorf("pixel %v = %#v; should be inside the composed transformed symbol instance", p, color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA))
		}
	}
	for _, p := range [][2]int{{5, 3}, {8, 3}, {7, 2}, {7, 5}, {10, 4}} {
		if isRed(p[0], p[1]) {
			t.Errorf("pixel %v = %#v; should be outside the composed transformed symbol instance", p, color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA))
		}
	}
}

// Consolidated from use_context_paint_pattern_test.go
// Use-instance context paint interacting with pattern paint servers.
func TestUseContextFillPatternContentResolvesContextStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="context-stroke"/>
			</pattern>
			<g id="shape"><rect width="8" height="4" fill="context-fill"
				stroke="blue" stroke-width="0"/></g>
		</defs>
		<use href="#shape" fill="url(#paint)" stroke="blue"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, x := range []int{0, 1, 4, 5} {
		got := img.RGBAAt(x, 2)
		if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
			t.Errorf("Pattern content context-stroke at x=%d = %#v, want opaque blue", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("Pattern content context-stroke gap at x=%d = %#v, want transparent", x, got)
		}
	}
}

func TestUseContextStrokePatternContentResolvesContextFill(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="context-fill"/>
			</pattern>
			<g id="shape"><rect x="0" y="1" width="8" height="2" fill="none"
				stroke="context-stroke" stroke-width="2"/></g>
		</defs>
		<use href="#shape" fill="red" stroke="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, x := range []int{0, 1, 4, 5} {
		got := img.RGBAAt(x, 1)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("Pattern content context-fill at x=%d = %#v, want opaque red", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 1); got.A != 0 {
			t.Errorf("Pattern content context-fill gap at x=%d = %#v, want transparent", x, got)
		}
	}
}

func TestUseContextFillResolvesPatternPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<g id="shape"><rect width="6" height="3" fill="context-fill"/></g>
		</defs>
		<use href="#shape" fill="url(#paint)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(3, 1)).(color.NRGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("context-fill Pattern pixel = %#v, want opaque red", got)
	}
}

func TestUseContextStrokeResolvesPatternPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect width="2" height="2" fill="blue"/>
			</pattern>
			<g id="shape">
				<rect x="1" y="1" width="5" height="2" fill="none"
					stroke="context-stroke" stroke-width="2"/>
			</g>
		</defs>
		<use href="#shape" stroke="url(#paint)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 5
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(3, 1)).(color.NRGBA)
	if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 200 {
		t.Fatalf("context-stroke Pattern pixel = %#v, want opaque blue", got)
	}
}

func TestNestedUseContextFillPreservesPatternPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="nested-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="2" height="4" fill="red"/>
			</pattern>
			<g id="nested-pattern-leaf">
				<rect width="8" height="4" fill="context-fill"/>
			</g>
			<g id="nested-pattern-wrapper">
				<use href="#nested-pattern-leaf"/>
			</g>
		</defs>
		<use href="#nested-pattern-wrapper" fill="url(#nested-context-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render(nested use context-fill Pattern): %v", err)
	}
	for _, x := range []int{0, 1, 4, 5} {
		got := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("nested context-fill Pattern at x=%d = %#v, want opaque red", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		got := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested context-fill Pattern gap at x=%d = %#v, want transparent", x, got)
		}
	}
}

func TestNestedUseContextStrokePreservesPatternPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<pattern id="nested-context-stroke-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="2" height="4" fill="blue"/>
			</pattern>
			<g id="nested-pattern-stroke-leaf">
				<path d="M0 2 H8" fill="none" stroke="context-stroke" stroke-width="2"/>
			</g>
			<g id="nested-pattern-stroke-wrapper">
				<use href="#nested-pattern-stroke-leaf"/>
			</g>
		</defs>
		<use href="#nested-pattern-stroke-wrapper" stroke="url(#nested-context-stroke-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render(nested use context-stroke Pattern): %v", err)
	}
	for _, x := range []int{0, 1, 4, 5} {
		got := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
		if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 200 {
			t.Errorf("nested context-stroke Pattern at x=%d = %#v, want opaque blue", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		got := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested context-stroke Pattern gap at x=%d = %#v, want transparent", x, got)
		}
	}
}

func TestNestedUseContextFillPatternTracksTranslatedInstance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4">
		<defs>
			<pattern id="translated-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="2" height="4" fill="red"/>
			</pattern>
			<g id="translated-pattern-leaf"><rect width="8" height="4" fill="context-fill"/></g>
			<g id="translated-pattern-wrapper"><use href="#translated-pattern-leaf"/></g>
		</defs>
		<use href="#translated-pattern-wrapper" transform="translate(2 0)"
			fill="url(#translated-context-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render(translated nested context-fill Pattern): %v", err)
	}
	for _, x := range []int{2, 3, 6, 7} {
		got := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("translated nested Pattern at x=%d = %#v, want opaque red", x, got)
		}
	}
	for _, x := range []int{4, 5, 8, 9} {
		got := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("translated nested Pattern gap at x=%d = %#v, want transparent", x, got)
		}
	}
}

func TestNestedUseContextStrokePatternTracksRotatedInstance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="12">
		<defs>
			<pattern id="rotated-context-stroke-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="2" height="4" fill="blue"/>
			</pattern>
			<g id="rotated-pattern-stroke-leaf">
				<path d="M0 0 H8" fill="none" stroke="context-stroke" stroke-width="3"/>
			</g>
			<g id="rotated-pattern-stroke-wrapper">
				<use href="#rotated-pattern-stroke-leaf"/>
			</g>
		</defs>
		<use href="#rotated-pattern-stroke-wrapper" transform="translate(8 1) rotate(90)"
			stroke="url(#rotated-context-stroke-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 12})
	if err != nil {
		t.Fatalf("Render(rotated nested context-stroke Pattern): %v", err)
	}
	for _, y := range []int{1, 2, 5, 6} {
		got := color.NRGBAModel.Convert(img.At(7, y)).(color.NRGBA)
		if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 200 {
			t.Errorf("rotated nested Pattern stroke at y=%d = %#v, want opaque blue", y, got)
		}
	}
	for _, y := range []int{3, 4, 7, 8} {
		got := color.NRGBAModel.Convert(img.At(7, y)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("rotated nested Pattern stroke gap at y=%d = %#v, want transparent", y, got)
		}
	}
}

func TestUseContextFillPatternContentResolvesHrefGradient(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="base" x1="0" y1="0" x2="1" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="red"/>
			</linearGradient>
			<linearGradient id="derived" href="#base"/>
			<pattern id="paint" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				patternContentUnits="userSpaceOnUse">
				<rect width="2" height="4" fill="url(#derived)"/>
			</pattern>
			<g id="shape"><rect width="8" height="4" fill="context-fill"/></g>
		</defs>
		<use href="#shape" fill="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range []image.Point{{0, 2}, {1, 2}, {4, 2}, {5, 2}} {
		got := img.RGBAAt(point.X, point.Y)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("context-fill nested Gradient pixel at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range []image.Point{{2, 2}, {3, 2}, {6, 2}, {7, 2}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Errorf("context-fill nested Gradient gap at %v = %#v, want transparent", point, got)
		}
	}
}

func TestUseContextStrokePatternContentResolvesHrefGradient(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<linearGradient id="base" x1="0" y1="0" x2="1" y2="0">
				<stop offset="0" stop-color="blue"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<linearGradient id="derived" href="#base"/>
			<pattern id="paint" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				patternContentUnits="userSpaceOnUse">
				<rect width="2" height="4" fill="url(#derived)"/>
			</pattern>
			<g id="shape"><rect x="0" y="1" width="8" height="2" fill="none"
				stroke="context-stroke" stroke-width="2"/></g>
		</defs>
		<use href="#shape" stroke="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range []image.Point{{1, 1}, {5, 1}} {
		got := img.RGBAAt(point.X, point.Y)
		if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
			t.Errorf("context-stroke nested Gradient pixel at %v = %#v, want opaque blue", point, got)
		}
	}
	for _, point := range []image.Point{{2, 1}, {3, 1}, {6, 1}, {7, 1}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Errorf("context-stroke nested Gradient gap at %v = %#v, want transparent", point, got)
		}
	}
}

func assertPatternPaintAt(t *testing.T, img *image.RGBA, points []image.Point, channel string) {
	t.Helper()
	for _, point := range points {
		got := img.RGBAAt(point.X, point.Y)
		switch channel {
		case "red":
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("pixel %v = %#v, want opaque red", point, got)
			}
		case "blue":
			if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
				t.Errorf("pixel %v = %#v, want opaque blue", point, got)
			}
		}
	}
}

func assertPatternGapsAt(t *testing.T, img *image.RGBA, points []image.Point) {
	t.Helper()
	for _, point := range points {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent Pattern gap", point, got)
		}
	}
}

func TestUseContextFillPatternObjectBBoxTileUserSpaceContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="paint" patternUnits="objectBoundingBox"
				patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="50%" height="100%">
				<rect x="0" y="0" width="1" height="4" fill="red"/>
			</pattern>
			<g id="shape"><rect width="8" height="4" fill="context-fill"/></g>
		</defs>
		<use href="#shape" fill="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertPatternPaintAt(t, img, []image.Point{{0, 2}, {4, 2}}, "red")
	assertPatternGapsAt(t, img, []image.Point{{1, 2}, {2, 2}, {3, 2}, {5, 2}, {6, 2}, {7, 2}})
}

func TestUseContextStrokePatternUserSpaceTileObjectBBoxContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="0.125" height="1" fill="blue"/>
			</pattern>
			<g id="shape">
				<rect x="0" y="1" width="8" height="2" fill="none"
					stroke="context-stroke" stroke-width="2"/>
			</g>
		</defs>
		<use href="#shape" stroke="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertPatternPaintAt(t, img, []image.Point{{0, 1}, {4, 1}}, "blue")
	assertPatternGapsAt(t, img, []image.Point{{1, 1}, {2, 1}, {3, 1}, {5, 1}, {6, 1}, {7, 1}})
}

func TestUseContextFillPatternOpacityAppliesOncePerInstance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="5">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" x="0" y="0"
				width="2" height="4" opacity="0.5">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<g id="shape"><rect width="4" height="4" fill="context-fill"/></g>
		</defs>
		<use href="#shape" x="0" fill="url(#paint)"/>
		<use href="#shape" x="6" fill="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{1, 2}, {3, 2}, {7, 2}, {9, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 240 || got.G > 15 || got.B > 15 {
			t.Errorf("Pattern instance pixel (%d,%d) = %#v, want red", point[0], point[1], got)
		}
		if got.A < 124 || got.A > 132 {
			t.Errorf("Pattern opacity should be applied once at (%d,%d), got alpha %d", point[0], point[1], got.A)
		}
	}
	for _, point := range [][2]int{{4, 2}, {5, 2}, {10, 2}, {11, 2}, {15, 2}} {
		if got := img.RGBAAt(point[0], point[1]); got.A != 0 {
			t.Errorf("Pattern instance leaked into gap at (%d,%d): %#v", point[0], point[1], got)
		}
	}
}

func TestUseContextStrokePatternInstancesKeepIndependentBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="7">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="4">
				<rect width="0.5" height="1" fill="blue"/>
			</pattern>
			<g id="shape"><rect x="0" y="1" width="6" height="2" fill="none" stroke="context-stroke" stroke-width="2"/></g>
			<g id="small-shape"><rect x="0" y="1" width="4" height="2" fill="none" stroke="context-stroke" stroke-width="2"/></g>
		</defs>
		<use href="#shape" x="0" stroke="url(#paint)"/>
		<use href="#small-shape" x="12" stroke="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 7})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, region := range []struct {
		name string
		minX int
		maxX int
	}{{"first instance", 0, 6}, {"second instance", 12, 16}} {
		blue := 0
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := region.minX; x < region.maxX; x++ {
				got := img.RGBAAt(x, y)
				if got.B > 220 && got.R < 40 && got.A > 180 {
					blue++
				}
			}
		}
		if blue == 0 {
			t.Errorf("%s received no Pattern context-stroke paint", region.name)
		}
	}
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 8; x < 10; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("Pattern paint leaked between instances at (%d,%d): %#v", x, y, got)
			}
		}
	}
}

func assertUseContextPatternPixels(t *testing.T, img *image.RGBA, points []image.Point, wantRed bool) {
	t.Helper()
	for _, point := range points {
		got := img.RGBAAt(point.X, point.Y)
		if wantRed {
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("Pattern paint at %v = %#v, want opaque red", point, got)
			}
		} else if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
			t.Errorf("Pattern paint at %v = %#v, want opaque blue", point, got)
		}
	}
}

func assertUseContextPatternTransparent(t *testing.T, img *image.RGBA, points []image.Point) {
	t.Helper()
	for _, point := range points {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Errorf("Pattern gap at %v = %#v, want transparent", point, got)
		}
	}
}

func TestUseContextFillPatternTransformUsesPatternCoordinateFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				patternTransform="translate(2 0) scale(2)">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<g id="shape"><rect width="16" height="4" fill="context-fill"/></g>
		</defs>
		<use href="#shape" fill="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertUseContextPatternPixels(t, img, []image.Point{{2, 2}, {3, 2}, {10, 2}, {11, 2}}, true)
	assertUseContextPatternTransparent(t, img, []image.Point{{0, 2}, {1, 2}, {4, 2}, {8, 2}, {12, 2}, {15, 2}})
}

func TestUseContextStrokePatternTransformUsesPatternCoordinateFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				patternTransform="translate(2 0) scale(2)">
				<rect width="1" height="4" fill="blue"/>
			</pattern>
			<g id="shape"><rect x="0" y="1.5" width="16" height="2" fill="none"
				stroke="context-stroke" stroke-width="1"/></g>
		</defs>
		<use href="#shape" stroke="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertUseContextPatternPixels(t, img, []image.Point{{2, 1}, {3, 1}, {10, 1}, {11, 1}}, false)
	assertUseContextPatternTransparent(t, img, []image.Point{{0, 1}, {1, 1}, {4, 1}, {8, 1}, {12, 1}, {15, 1}})
}

func TestUseContextFillPatternResolvesHrefDerivedNestedPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="inner-base" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="blue"/>
			</pattern>
			<pattern id="inner-derived" href="#inner-base" width="4"/>
			<pattern id="outer" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect width="0.5" height="1" fill="url(#inner-derived)"/>
			</pattern>
			<g id="shape"><rect width="8" height="4" fill="context-fill"/></g>
		</defs>
		<use href="#shape" fill="url(#outer)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertUseContextPatternPixels(t, img, []image.Point{{0, 2}, {4, 2}}, false)
	assertUseContextPatternTransparent(t, img, []image.Point{{1, 2}, {2, 2}, {3, 2}, {5, 2}, {6, 2}, {7, 2}})
}

func TestNestedUseContextFillPatternComposesPatternAndUseTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="8">
		<defs>
			<pattern id="composed-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				patternTransform="translate(1 0) scale(2 1)">
				<rect x="0" y="0" width="1" height="4" fill="red"/>
			</pattern>
			<g id="composed-pattern-leaf">
				<rect width="12" height="4" fill="context-fill"/>
			</g>
			<g id="composed-pattern-wrapper">
				<use href="#composed-pattern-leaf" transform="scale(1.5 1)"/>
			</g>
		</defs>
		<use href="#composed-pattern-wrapper" transform="translate(2 1)"
			fill="url(#composed-context-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 8})
	if err != nil {
		t.Fatalf("Render(composed nested Pattern transforms): %v", err)
	}
	// patternTransform scales both the stripe and the repeat tile. The
	// nested use then scales that pattern coordinate system by 1.5, and the
	// outer use translates it by two units: the repeat period is 12 user units.
	for _, point := range []image.Point{{4, 2}, {5, 2}, {16, 2}, {17, 2}} {
		got := img.RGBAAt(point.X, point.Y)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("composed context Pattern at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range []image.Point{{2, 2}, {7, 2}, {8, 2}, {10, 2}, {11, 2}, {14, 2}, {19, 2}} {
		got := img.RGBAAt(point.X, point.Y)
		if got.A != 0 {
			t.Errorf("composed context Pattern gap at %v = %#v, want transparent", point, got)
		}
	}
}


func assertUseContextPatternImagesEqual(t *testing.T, want, got *image.RGBA) {
	t.Helper()
	if want.Bounds() != got.Bounds() {
		t.Fatalf("image bounds differ: direct=%v context=%v", want.Bounds(), got.Bounds())
	}
	for y := want.Bounds().Min.Y; y < want.Bounds().Max.Y; y++ {
		for x := want.Bounds().Min.X; x < want.Bounds().Max.X; x++ {
			if a, b := want.RGBAAt(x, y), got.RGBAAt(x, y); a != b {
				t.Errorf("pixel (%d,%d) differs: direct=%#v context=%#v", x, y, a, b)
				return
			}
		}
	}
}

func TestNestedUseContextFillPatternNonCommutingTransformsMatchDirectPaint(t *testing.T) {
	const pattern = `<defs>
		<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
			x="0" y="0" width="4" height="4"
			patternTransform="translate(1 0) rotate(90) scale(2 1)">
			<rect width="1" height="4" fill="red"/>
		</pattern>
	</defs>`
	direct := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">` + pattern + `
		<g transform="translate(12 2) rotate(90) skewX(12)">
			<rect width="8" height="4" fill="url(#paint)"/>
		</g>
	</svg>`)
	context := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4"
				patternTransform="translate(1 0) rotate(90) scale(2 1)">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<g id="leaf"><rect width="8" height="4" fill="context-fill"/></g>
			<g id="wrapper"><use href="#leaf" transform="skewX(12)"/></g>
		</defs>
		<use href="#wrapper" transform="translate(12 2) rotate(90)" fill="url(#paint)"/>
	</svg>`)
	want, err := Render(direct, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render(direct Pattern paint): %v", err)
	}
	got, err := Render(context, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render(nested context-fill Pattern): %v", err)
	}
	assertUseContextPatternImagesEqual(t, want, got)
}

func TestNestedUseContextStrokePatternNonCommutingTransformsMatchDirectPaint(t *testing.T) {
	direct := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4"
				patternTransform="translate(1 0) rotate(90) scale(2 1)">
				<rect width="1" height="4" fill="blue"/>
			</pattern>
		</defs>
		<g transform="translate(12 2) rotate(90) skewX(12)">
			<path d="M0 1 H8" fill="none" stroke="url(#paint)" stroke-width="2"/>
		</g>
	</svg>`)
	context := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4"
				patternTransform="translate(1 0) rotate(90) scale(2 1)">
				<rect width="1" height="4" fill="blue"/>
			</pattern>
			<g id="leaf"><path d="M0 1 H8" fill="none" stroke="context-stroke" stroke-width="2"/></g>
			<g id="wrapper"><use href="#leaf" transform="skewX(12)"/></g>
		</defs>
		<use href="#wrapper" transform="translate(12 2) rotate(90)" stroke="url(#paint)"/>
	</svg>`)
	want, err := Render(direct, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render(direct Pattern stroke): %v", err)
	}
	got, err := Render(context, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render(nested context-stroke Pattern): %v", err)
	}
	assertUseContextPatternImagesEqual(t, want, got)
}


// Consolidated from use_filter_mask_clip_composition_test.go
func TestUseInstancesComposeFilterMaskAndClipIndependently(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16" viewBox="0 0 40 16">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="shift" filterUnits="userSpaceOnUse" x="0" y="0" width="40" height="16">
				<feOffset dx="2" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#shift)"/>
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
			t.Errorf("filtered, masked, and clipped use pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{8, 7}, {28, 7}, {17, 7}, {37, 7}, {3, 7}, {23, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("masked/clipped/outside use pixel %v = %#v, want transparent", point, got)
		}
	}
}

// Consolidated from use_nested_svg_test.go
// Nested SVG and use-instance rendering parity tests.
func renderUseCurrentColorInstance(t *testing.T, targetFill string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
		<defs>
			<g color="#e04020"><g id="shape"><rect width="6" height="6" fill="` + targetFill + `"/></g></g>
		</defs>
		<g color="#2040c0"><use href="#shape" x="2" y="1"/></g>
	</svg>`)
	img, err := Render(source, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render use currentColor instance with fill %q: %v", targetFill, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGUseInstanceCurrentColorInheritsFromUseElement(t *testing.T) {
	got := renderUseCurrentColorInstance(t, "currentColor")
	want := renderUseCurrentColorInstance(t, "#2040c0")
	if !bytes.Equal(got, want) {
		t.Fatal("use shadow-tree currentColor did not inherit from the use element")
	}
}

func renderNestedSVGCurrentColor(t *testing.T, childFill string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<g color="#8040c0">
			<svg x="2" y="1" width="8" height="8" viewBox="0 0 8 8">
				<rect width="8" height="8" fill="` + childFill + `"/>
			</svg>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render nested SVG currentColor child %q: %v", childFill, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGNestedSVGViewportPreservesCurrentColorInheritance(t *testing.T) {
	got := renderNestedSVGCurrentColor(t, "currentColor")
	want := renderNestedSVGCurrentColor(t, "#8040c0")
	if !bytes.Equal(got, want) {
		t.Fatal("nested SVG viewport changed inherited currentColor")
	}
}

// The symbol establishes a non-1:1 viewBox-to-use viewport mapping. The
// direct nested SVG is the equivalent viewport; translating both instances
// keeps the comparison focused on use shadow-tree coordinate propagation.
func TestTransformedUseNonDefaultSymbolViewBoxMatchesDirectNestedSVGEffects(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="14" viewBox="0 0 30 14">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="-1" y="-1" width="14" height="6">
				<feFlood flood-color="red"/>
			</filter>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="0" y="0" width="12" height="4">
				<rect width="12" height="4" fill="white"/>
			</mask>
			<clipPath id="c" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="0" width="8" height="4"/>
			</clipPath>
			<symbol id="fixture" viewBox="0 0 12 4" preserveAspectRatio="xMidYMid meet">
				<svg width="12" height="4" viewBox="0 0 12 4" overflow="visible">
					<rect x="-1" y="-1" width="14" height="6"
						filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
				</svg>
			</symbol>
		</defs>
		<svg x="1" y="2" width="8" height="6" viewBox="0 0 12 4"
			preserveAspectRatio="xMidYMid meet" transform="translate(2 1)">
			<rect x="-1" y="-1" width="14" height="6"
				filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
		</svg>
		<use href="#fixture" x="15" y="2" width="8" height="6"
			transform="translate(2 1)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 30, 14
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(direct and transformed symbol use with non-default viewBox): %v", err)
	}

	// The two viewport origins differ by 14 device pixels. Compare the full
	// nominal viewport, including letterboxed and effect-clipped pixels.
	for y := 2; y < 8; y++ {
		for x := 1; x < 9; x++ {
			direct := img.RGBAAt(x+2, y+1)
			instanced := img.RGBAAt(x+16, y+1)
			if direct != instanced {
				t.Errorf("direct pixel (%d,%d) = %#v, transformed use pixel (%d,%d) = %#v; want parity",
					x+2, y+1, direct, x+16, y+1, instanced)
			}
		}
	}
}

// Test that non-commuting affine operations on the viewport are propagated
// identically by direct nested SVG content and a symbol instantiated by use.
func TestNonCommutingAffineUseMatchesDirectNestedSVGEffects(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="-1" y="-1" width="14" height="6"><feFlood flood-color="red"/></filter>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="12" height="4"><rect width="12" height="4" fill="white"/></mask>
			<clipPath id="c" clipPathUnits="userSpaceOnUse"><rect x="2" width="8" height="4"/></clipPath>
			<symbol id="fixture" viewBox="0 0 12 4" preserveAspectRatio="xMidYMid meet">
				<svg width="12" height="4" viewBox="0 0 12 4" overflow="visible">
					<rect x="-1" y="-1" width="14" height="6" filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
				</svg>
			</symbol>
		</defs>
		<svg x="1" y="3" width="8" height="6" viewBox="0 0 12 4"
			preserveAspectRatio="xMidYMid meet" transform="rotate(17 4 2) skewX(12) translate(1 0)">
			<rect x="-1" y="-1" width="14" height="6" filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
		</svg>
		<!-- Compensate the viewport-host translation for the shared affine
		     linear transform: this makes the two rendered viewports differ by
		     exactly +14 device pixels in X and zero in Y. -->
		<use href="#fixture" x="15.25830392" y="-1.09320387" width="8" height="6"
			transform="rotate(17 4 2) skewX(12) translate(1 0)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 36, 24
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(non-commuting affine direct/use parity): %v", err)
	}
	for y := 0; y < 14; y++ {
		for x := 0; x < 10; x++ {
			direct := img.RGBAAt(x+1, y+3)
			instanced := img.RGBAAt(x+15, y+3)
			if direct != instanced {
				t.Errorf("direct pixel (%d,%d) = %#v, use pixel (%d,%d) = %#v; want parity",
					x+1, y+3, direct, x+15, y+3, instanced)
			}
		}
	}
}

// Verify that slice alignment and its cropped viewport region are equivalent
// when the same nested SVG content is instantiated through symbol/use.

func TestNonCommutingAffineUseIsolatesNestedSVGEffects(t *testing.T) {
	// Keep the affine transform on the target geometry, not on the differently
	// positioned viewport hosts. The direct and Use instances then differ by
	// the intended pure +14 device-pixel translation while both exercise the
	// same non-commuting affine transform through Filter/Mask/ClipPath.
	const allEffects = `filter="url(#f)" mask="url(#m)" clip-path="url(#c)"`
	fixture := `<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="-1" y="-1" width="14" height="6"><feFlood flood-color="red"/></filter>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="12" height="4"><rect width="12" height="4" fill="white"/></mask>
			<clipPath id="c" clipPathUnits="userSpaceOnUse"><rect x="2" width="8" height="4"/></clipPath>
			<symbol id="fixture" viewBox="0 0 12 4" preserveAspectRatio="xMidYMid meet">
				<svg width="12" height="4" viewBox="0 0 12 4" overflow="visible">
					<rect x="-1" y="-1" width="14" height="6" transform="rotate(17 4 2) skewX(12) translate(1 0)" ` + allEffects + `/>
				</svg>
			</symbol>
		</defs>
		<svg x="1" y="3" width="8" height="6" viewBox="0 0 12 4" preserveAspectRatio="xMidYMid meet">
			<!-- DIRECT_INNER_VIEWPORT_OPEN -->
			<rect x="-1" y="-1" width="14" height="6" transform="rotate(17 4 2) skewX(12) translate(1 0)" ` + allEffects + `/>
			<!-- DIRECT_INNER_VIEWPORT_CLOSE -->
		</svg>
		<use href="#fixture" x="15" y="3" width="8" height="6" />
	</svg>`
	cases := []struct { name, attrs string }{
		{name: "filter", attrs: `filter="url(#f)"`},
		{name: "mask", attrs: `mask="url(#m)"`},
		{name: "clip-path", attrs: `clip-path="url(#c)"`},
		{name: "filter-mask", attrs: `filter="url(#f)" mask="url(#m)"`},
		{name: "filter-clip", attrs: `filter="url(#f)" clip-path="url(#c)"`},
		{name: "mask-clip", attrs: `mask="url(#m)" clip-path="url(#c)"`},
		{name: "all", attrs: allEffects},
	}
	prepareDirectInnerViewport := func(src, _ string) string {
		openMarker := `<!-- DIRECT_INNER_VIEWPORT_OPEN -->`
		closeMarker := `<!-- DIRECT_INNER_VIEWPORT_CLOSE -->`
		if strings.Count(src, openMarker) != 1 || strings.Count(src, closeMarker) != 1 {
			t.Fatalf("direct_with_matching_inner_viewport: expected one pair of direct viewport markers, got open=%d close=%d",
				strings.Count(src, openMarker), strings.Count(src, closeMarker))
		}
		src = strings.Replace(src, openMarker,
			`<svg width="12" height="4" viewBox="0 0 12 4" overflow="visible">`, 1)
		return strings.Replace(src, closeMarker, `</svg>`, 1)
	}
	variants := []struct {
		name string
		prepare func(string, string) string
	}{
		{name: "baseline", prepare: func(src, _ string) string { return src }},
		// Remove the extra nested SVG under symbol: both direct and Use paths
		// then enter the painted rect through exactly one viewport boundary.
		{name: "use_without_inner_viewport", prepare: func(src, _ string) string {
			src = strings.Replace(src,
				`<svg width="12" height="4" viewBox="0 0 12 4" overflow="visible">`,
				`<g>`, 1)
			return strings.Replace(src, `</svg>
			</symbol>`, `</g>
			</symbol>`, 1)
		}},
		// Replace the symbol viewport itself with a normal group and move its
		// equivalent 8×6 viewBox viewport onto the referenced child. This
		// isolates symbol promotion from ordinary nested-SVG rendering.
		{name: "group_with_equivalent_child_viewport", prepare: func(src, _ string) string {
			src = strings.Replace(src,
				`<symbol id="fixture" viewBox="0 0 12 4" preserveAspectRatio="xMidYMid meet">`,
				`<g id="fixture">`, 1)
			// Match the direct host SVG's default overflow:hidden viewport.
			// Keeping overflow="visible" here would let the Use-side nested
			// viewport paint filtered/masked pixels outside the equivalent
			// direct viewport and make this parity fixture compare different
			// clipping semantics.
			oldViewport := `<svg width="12" height="4" viewBox="0 0 12 4" overflow="visible">`
			if strings.Count(src, oldViewport) != 1 {
				t.Fatalf("group_with_equivalent_child_viewport: expected one referenced child viewport, found %d", strings.Count(src, oldViewport))
			}
			src = strings.Replace(src, oldViewport,
				`<svg width="8" height="6" viewBox="0 0 12 4">`, 1)
			return strings.Replace(src, `</svg>
			</symbol>`, `</svg>
			</g>`, 1)
		}},
		// Add the same identity inner viewport to the direct branch: both paths
		// then cross two viewport boundaries before reaching the effect target.
		{name: "direct_with_matching_inner_viewport", prepare: prepareDirectInnerViewport},
	}
	for _, variant := range variants {
		t.Run(variant.name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					src := strings.ReplaceAll(fixture, allEffects, tc.attrs)
					src = variant.prepare(src, tc.attrs)
					opts := DefaultOptions()
					opts.Width, opts.Height = 36, 24
					img, err := Render([]byte(src), opts)
					if err != nil { t.Fatalf("Render(%s parity fixture): %v", tc.name, err) }
					directBounds, useBounds := image.Rectangle{}, image.Rectangle{}
					for y := 0; y < 24; y++ {
						for x := 0; x < 36; x++ {
							pixel := img.RGBAAt(x, y)
							if pixel.A == 0 { continue }
							if x < 14 { directBounds = directBounds.Union(image.Rect(x,y,x+1,y+1)) }
							if x >= 15 { useBounds = useBounds.Union(image.Rect(x,y,x+1,y+1)) }
						}
					}
					t.Logf("nonzero bounds: direct=%v use=%v", directBounds, useBounds)
					parityMismatch := false
					for y := 0; y < 14; y++ {
						for x := 0; x < 10; x++ {
							direct, instanced := img.RGBAAt(x+1, y+3), img.RGBAAt(x+15, y+3)
							if direct != instanced {
								parityMismatch = true
								t.Errorf("direct pixel (%d,%d) = %#v, use pixel (%d,%d) = %#v; want parity", x+1, y+3, direct, x+15, y+3, instanced)
							}
						}
					}
					if parityMismatch {
						// Diagnose effect composition without changing the asserted
						// rendering result: compare the same fixture with ClipPath
						// removed, and with Filter/Mask removed. This identifies
						// whether the first divergence is in the filtered/masked
						// target layer or in the final clip intersection.
						logStageBounds := func(stage string, stageSource string) {
							stageImage, stageErr := Render([]byte(stageSource), opts)
							if stageErr != nil {
								t.Logf("stage %s: Render failed: %v", stage, stageErr)
								return
							}
						left, right := image.Rectangle{}, image.Rectangle{}
							for py := 0; py < 24; py++ {
								for px := 0; px < 36; px++ {
									if stageImage.RGBAAt(px, py).A == 0 { continue }
										if px < 14 { left = left.Union(image.Rect(px, py, px+1, py+1)) }
										if px >= 15 { right = right.Union(image.Rect(px, py, px+1, py+1)) }
								}
							}
							t.Logf("stage %s bounds: direct=%v use=%v", stage, left, right)
						}
						withoutClip := strings.ReplaceAll(src, `clip-path="url(#c)"`, "")
						withoutFilter := strings.ReplaceAll(src, `filter="url(#f)"`, "")
						withoutMask := strings.ReplaceAll(src, `mask="url(#m)"`, "")
						withoutFilterMask := strings.ReplaceAll(withoutFilter, `mask="url(#m)"`, "")
						logStageBounds("without-clip", withoutClip)
						logStageBounds("without-filter", withoutFilter)
						logStageBounds("without-mask", withoutMask)
						logStageBounds("clip-only", withoutFilterMask)
					}
				})
			}
		})
	}
}

func TestUseSymbolViewBoxSliceAlignmentMatchesDirectNestedSVGEffects(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16" viewBox="0 0 32 16">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="-1" y="-1" width="14" height="6"><feFlood flood-color="red"/></filter>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="12" height="4"><rect width="12" height="4" fill="white"/></mask>
			<clipPath id="c" clipPathUnits="userSpaceOnUse"><rect x="2" width="8" height="4"/></clipPath>
			<symbol id="fixture" viewBox="0 0 12 4" preserveAspectRatio="xMaxYMax slice">
				<svg width="12" height="4" viewBox="0 0 12 4">
					<rect x="-1" y="-1" width="14" height="6" filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
				</svg>
			</symbol>
		</defs>
		<svg x="1" y="2" width="8" height="6" viewBox="0 0 12 4" preserveAspectRatio="xMaxYMax slice">
			<rect x="-1" y="-1" width="14" height="6" filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
		</svg>
		<use href="#fixture" x="15" y="2" width="8" height="6"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 32, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(slice direct/use parity): %v", err)
	}
	for y := 2; y < 8; y++ {
		for x := 1; x < 9; x++ {
			direct := img.RGBAAt(x, y)
			instanced := img.RGBAAt(x+14, y)
			if direct != instanced {
				t.Errorf("slice direct pixel (%d,%d) = %#v, use pixel (%d,%d) = %#v; want parity",
					x, y, direct, x+14, y, instanced)
			}
		}
	}
}

func TestTransformedUseSymbolViewportComposesNestedSVGFilterAndClipPath(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="14" viewBox="0 0 18 14">
		<defs>
			<symbol id="filtered-icon" viewBox="0 0 4 4" preserveAspectRatio="none">
				<svg width="4" height="4" viewBox="0 0 4 4">
					<defs>
						<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
							<feFlood flood-color="red"/>
						</filter>
						<clipPath id="left-half" clipPathUnits="userSpaceOnUse">
							<rect width="2" height="4"/>
						</clipPath>
					</defs>
					<rect width="4" height="4" filter="url(#f)" clip-path="url(#left-half)"/>
				</svg>
			</symbol>
		</defs>
		<use href="#filtered-icon" x="4" y="2" width="8" height="8" transform="translate(2 1)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 18, 14
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{6, 3}, {8, 6}, {9, 10}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
			t.Errorf("pixel inside transformed use/filter/clip viewport at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{5, 6}, {10, 6}, {13, 6}, {8, 11}, {14, 6}, {4, 6}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("pixel outside transformed use/filter/clip viewport at %v = %#v, want transparent", point, got)
		}
	}
}


func TestDirectAndUseNestedSVGFilterMaskClipRenderingParity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="10" viewBox="0 0 18 10">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="-2" y="-2" width="10" height="8"><feFlood flood-color="red"/></filter>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="6" height="4"><rect width="6" height="4" fill="white"/></mask>
			<clipPath id="c" clipPathUnits="userSpaceOnUse"><rect x="1" y="0" width="4" height="4"/></clipPath>
			<symbol id="fixture" viewBox="0 0 6 4" preserveAspectRatio="none">
				<svg width="6" height="4" viewBox="0 0 6 4">
					<rect x="-2" y="-2" width="10" height="8" filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
				</svg>
			</symbol>
		</defs>
		<svg x="1" y="2" width="6" height="4" viewBox="0 0 6 4">
			<rect x="-2" y="-2" width="10" height="8" filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
		</svg>
		<use href="#fixture" x="10" y="2" width="6" height="4"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 18, 10
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render(direct and use nested SVG effects): %v", err) }

	for y := 2; y < 6; y++ {
		for x := 1; x < 7; x++ {
			direct := img.RGBAAt(x, y)
			instanced := img.RGBAAt(x+9, y)
			if direct != instanced {
				t.Errorf("direct pixel (%d,%d) = %#v, use pixel (%d,%d) = %#v; want parity", x, y, direct, x+9, y, instanced)
			}
		}
	}
}


// L560: use href follows the shared same-document fragment grammar. A
// percent-encoded UTF-8 identifier resolves exactly; malformed escapes do not
// resolve a partial or differently decoded target.
func TestUseHrefPercentEncodedFragmentAndMalformedReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<rect id="sharedé" width="4" height="4" fill="green"/>
			<rect id="shared2Gtarget" width="4" height="4" fill="blue"/>
		</defs>
		<use href="#shared%C3%A9"/>
		<use href="#shared%2Gtarget" x="4"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	encoded := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if encoded.G < 120 || encoded.R > 30 || encoded.A < 240 {
		t.Fatalf("percent-encoded use href pixel = %#v, want opaque green", encoded)
	}
	malformed := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
	if malformed.A != 0 {
		t.Fatalf("malformed use href unexpectedly resolved a target: %#v", malformed)
	}
}


// L523: symbol viewport clipping must match an equivalent nested SVG viewport.
// Exercise all preserveAspectRatio modes and overflow values through use.
func TestUseSymbolViewportOverflowAndAspectRatioParity(t *testing.T) {
	tests := []struct {
		name, preserve, overflow string
	}{
		{"meet hidden", "xMidYMid meet", "hidden"},
		{"slice hidden", "xMaxYMax slice", "hidden"},
		{"none hidden", "none", "hidden"},
		{"none visible", "none", "visible"},
		{"none clip", "none", "clip"},
		{"none scroll", "none", "scroll"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"90\" height=\"30\">" +
				"<defs><symbol id=\"fixture\" viewBox=\"0 0 10 10\" preserveAspectRatio=\"" + tt.preserve + "\" overflow=\"" + tt.overflow + "\">" +
				"<rect x=\"-5\" y=\"-5\" width=\"30\" height=\"30\" fill=\"red\"/>" +
				"</symbol></defs>" +
				"<svg x=\"0\" y=\"0\" width=\"20\" height=\"10\" viewBox=\"0 0 10 10\" preserveAspectRatio=\"" + tt.preserve + "\" overflow=\"" + tt.overflow + "\">" +
				"<rect x=\"-5\" y=\"-5\" width=\"30\" height=\"30\" fill=\"red\"/>" +
				"</svg><use href=\"#fixture\" x=\"40\" y=\"0\" width=\"20\" height=\"10\"/></svg>")
			img, err := Render(src, Options{Width: 90, Height: 30})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 12; y++ {
				for x := 0; x < 22; x++ {
					direct := img.RGBAAt(x, y)
					instanced := img.RGBAAt(x+40, y)
					if direct != instanced {
						t.Fatalf("direct pixel (%d,%d) = %#v, symbol/use pixel (%d,%d) = %#v; want parity",
							x, y, direct, x+40, y, instanced)
					}
				}
			}
			if tt.preserve == "none" {
				outside := img.RGBAAt(25, 5)
				if tt.overflow == "visible" {
					if outside != (color.RGBA{R: 255, A: 255}) {
						t.Errorf("direct overflow-visible pixel = %#v, want opaque red", outside)
					}
				} else if outside != (color.RGBA{}) {
					t.Errorf("direct overflow=%q pixel outside viewport = %#v, want transparent", tt.overflow, outside)
				}
			}
		})
	}
}


// L524: use-level symbol viewport dimensions override the dimensions carried
// by the symbol template only when the supplied value is valid.
func TestUseSymbolViewportDimensionOverrideMatrix(t *testing.T) {
	render := func(width, height string) *image.RGBA {
		widthAttr, heightAttr := "", ""
		if width != "" { widthAttr = " width=\"" + width + "\"" }
		if height != "" { heightAttr = " height=\"" + height + "\"" }
		src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"80\" height=\"40\">" +
			"<defs><symbol id=\"s\" width=\"10\" height=\"10\" viewBox=\"0 0 10 10\">" +
			"<rect width=\"10\" height=\"10\" fill=\"red\"/>" +
			"</symbol></defs><use href=\"#s\"" + widthAttr + heightAttr + "/></svg>")
		img, err := Render(src, Options{Width: 80, Height: 40})
		if err != nil { t.Fatalf("Render(width=%q, height=%q): %v", width, height, err) }
		return img
	}
	base := render("", "")
	for _, tt := range []struct{ name, width, height string }{
		{"negative width ignored", "-1", ""},
		{"malformed width ignored", "wide", ""},
		{"negative height ignored", "", "-1"},
		{"malformed height ignored", "", "tall"},
		{"NaN width ignored", "NaN", ""},
		{"positive infinity width ignored", "+Inf", ""},
		{"negative infinity height ignored", "", "-Inf"},
		{"overflowing numeric width ignored", "1e309", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := render(tt.width, tt.height)
			for y := 0; y < 12; y++ {
				for x := 0; x < 12; x++ {
					if a, b := base.RGBAAt(x, y), got.RGBAAt(x, y); a != b {
						t.Fatalf("pixel (%d,%d) = %#v, baseline = %#v; invalid override should be ignored", x, y, b, a)
					}
				}
			}
		})
	}
	for _, tt := range []struct{ name, width, height string; point [2]int; wantPaint bool }{
		{"zero width disables viewport", "0", "", [2]int{1, 1}, false},
		{"zero height disables viewport", "", "0", [2]int{1, 1}, false},
		{"absolute override expands viewport with meet letterboxing", "20", "10", [2]int{14, 5}, true},
		{"percentage override resolves against parent", "50%", "50%", [2]int{29, 15}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := render(tt.width, tt.height).RGBAAt(tt.point[0], tt.point[1])
			painted := got.A != 0
			if painted != tt.wantPaint {
				t.Fatalf("pixel %v = %#v, painted=%v; want painted=%v", tt.point, got, painted, tt.wantPaint)
			}
		})
	}
}


// L525: each symbol use instance owns its resolved viewport dimensions.
func TestUseSymbolSiblingViewportDimensionIsolation(t *testing.T) {
	src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"90\" height=\"30\">" +
		"<defs><symbol id=\"tile\" viewBox=\"0 0 10 10\"><rect width=\"10\" height=\"10\" fill=\"red\"/></symbol></defs>" +
		"<use href=\"#tile\" x=\"0\" y=\"0\" width=\"10\" height=\"10\"/>" +
		"<use href=\"#tile\" x=\"20\" y=\"0\" width=\"20\" height=\"20\"/>" +
		"<use href=\"#tile\" x=\"55\" y=\"0\" width=\"10\" height=\"10\"/>" +
		"</svg>")
	img, err := Render(src, Options{Width: 90, Height: 30})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, point := range [][2]int{{5,5},{25,5},{35,15},{60,5}} {
		got := img.RGBAAt(point[0], point[1])
		if got != (color.RGBA{R:255,A:255}) {
			t.Errorf("instance interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{15,5},{45,5},{54,5},{66,5}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 { t.Errorf("instance exterior pixel %v = %#v, want transparent", point, got) }
	}
}

// Percentage dimensions on a use element are resolved against its nearest
// established nested SVG viewport, not the output image dimensions.
func TestUseSymbolPercentageDimensionsUseNearestViewport(t *testing.T) {
	src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"100\" height=\"50\">" +
		"<defs><symbol id=\"tile\" viewBox=\"0 0 10 10\"><rect width=\"10\" height=\"10\" fill=\"red\"/></symbol></defs>" +
		"<svg x=\"10\" y=\"5\" width=\"40\" height=\"20\" viewBox=\"0 0 40 20\">" +
		"<use href=\"#tile\" width=\"50%\" height=\"100%\"/>" +
		"</svg></svg>")
	img, err := Render(src, Options{Width: 100, Height: 50})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	for _, point := range [][2]int{{15,10},{25,10},{15,20}} {
		got := img.RGBAAt(point[0], point[1])
		if got != (color.RGBA{R:255,A:255}) {
			t.Errorf("nearest-viewport interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{31,10},{15,26},{55,10}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 { t.Errorf("nearest-viewport exterior pixel %v = %#v, want transparent", point, got) }
	}
}


// L526: symbol viewport clipping composes with ancestor clipPath, mask, and
// group opacity. Opacity is applied once to the complete use subtree.
func TestUseSymbolViewportClipMaskAndGroupOpacityComposition(t *testing.T) {
	src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"30\" height=\"15\">" +
		"<defs>" +
		"<symbol id=\"overlap\" viewBox=\"0 0 20 10\" overflow=\"hidden\">" +
		"<rect width=\"14\" height=\"10\" fill=\"red\"/>" +
		"<rect x=\"4\" width=\"14\" height=\"10\" fill=\"blue\" fill-opacity=\"0.6666667\"/>" +
		"</symbol>" +
		"<clipPath id=\"ancestorClip\" clipPathUnits=\"userSpaceOnUse\"><rect width=\"15\" height=\"10\"/></clipPath>" +
		"<mask id=\"ancestorMask\" maskUnits=\"userSpaceOnUse\" maskContentUnits=\"userSpaceOnUse\" x=\"0\" y=\"0\" width=\"20\" height=\"10\">" +
		"<rect width=\"8\" height=\"10\" fill=\"white\"/></mask>" +
		"</defs>" +
		"<g opacity=\"0.5\" clip-path=\"url(#ancestorClip)\" mask=\"url(#ancestorMask)\">" +
		"<use href=\"#overlap\" x=\"0\" y=\"0\" width=\"20\" height=\"10\"/>" +
		"</g></svg>")
	img, err := Render(src, Options{Width: 30, Height: 15})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	inside := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if inside.A < 126 || inside.A > 129 {
		t.Fatalf("overlapping symbol paints under group opacity alpha = %d, want about 128 (opacity applied once)", inside.A)
	}
	if inside.R < 80 || inside.R > 90 || inside.B < 165 || inside.B > 175 {
		t.Fatalf("overlap pixel = %#v, want source-over red/blue blend under one group opacity", inside)
	}
	for _, point := range [][2]int{{10,5},{17,5},{5,12}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("clipped/masked pixel %v = %#v, want transparent", point, got)
		}
	}
}


// L527: transforms on a nested SVG do not change the coordinate-space
// reference used to resolve percentages on a descendant use viewport.
func TestUseSymbolPercentageDimensionsUnderTransformedViewBoxParity(t *testing.T) {
	render := func(width, height string) *image.RGBA {
		src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"120\" height=\"90\">" +
			"<defs><symbol id=\"tile\" viewBox=\"0 0 10 10\"><rect width=\"10\" height=\"10\" fill=\"red\"/></symbol></defs>" +
			"<svg x=\"30\" y=\"20\" width=\"40\" height=\"20\" viewBox=\"5 7 40 20\" transform=\"skewX(20) rotate(10)\">" +
			"<use href=\"#tile\" x=\"5\" y=\"7\" width=\"" + width + "\" height=\"" + height + "\"/>" +
			"</svg></svg>")
		img, err := Render(src, Options{Width: 120, Height: 90})
		if err != nil { t.Fatalf("Render(width=%q, height=%q): %v", width, height, err) }
		return img
	}
	percent := render("50%", "100%")
	absolute := render("20", "20")
	for y := 0; y < 90; y++ {
		for x := 0; x < 120; x++ {
			if got, want := percent.RGBAAt(x, y), absolute.RGBAAt(x, y); got != want {
				t.Fatalf("transformed percentage viewport differs from equivalent absolute viewport at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
}


// L528: use/symbol viewport dimensions accept SVG absolute CSS length units.
// Equivalent physical lengths must produce the same viewport as CSS pixels.
func TestUseSymbolPhysicalLengthViewportDimensionParity(t *testing.T) {
	render := func(width, height string) *image.RGBA {
		src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"120\" height=\"60\">" +
			"<defs><symbol id=\"tile\" viewBox=\"0 0 96 48\"><rect width=\"96\" height=\"48\" fill=\"red\"/></symbol></defs>" +
			"<use href=\"#tile\" x=\"0\" y=\"0\" width=\"" + width + "\" height=\"" + height + "\"/>" +
			"</svg>")
		img, err := Render(src, Options{Width: 120, Height: 60})
		if err != nil { t.Fatalf("Render(width=%q, height=%q): %v", width, height, err) }
		return img
	}
	baseline := render("96px", "48px")
	for _, tt := range []struct{ name, width, height string }{
		{"inches", "1in", "0.5in"},
		{"centimeters", "2.54cm", "1.27cm"},
		{"millimeters", "25.4mm", "12.7mm"},
		{"quarter-millimeters", "101.6q", "50.8q"},
		{"points", "72pt", "36pt"},
		{"picas", "6pc", "3pc"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := render(tt.width, tt.height)
			for y := 0; y < 60; y++ {
				for x := 0; x < 120; x++ {
					if a, b := baseline.RGBAAt(x, y), got.RGBAAt(x, y); a != b {
						t.Fatalf("physical viewport differs from px baseline at (%d,%d): got %#v, want %#v", x, y, b, a)
					}
				}
			}
		})
	}
}


// L529: font-relative dimensions on use are resolved from the computed font
// size of the use element, including inherited and root-relative font sizes.
func TestUseSymbolFontRelativeViewportDimensionParity(t *testing.T) {
	render := func(fontSize, width, height string) *image.RGBA {
		src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"120\" height=\"60\" style=\"font-size:16px\">" +
			"<defs><symbol id=\"tile\" viewBox=\"0 0 32 16\"><rect width=\"32\" height=\"16\" fill=\"red\"/></symbol></defs>" +
			"<g style=\"font-size:" + fontSize + "\"><use href=\"#tile\" x=\"0\" y=\"0\" width=\"" + width + "\" height=\"" + height + "\"/></g>" +
			"</svg>")
		img, err := Render(src, Options{Width: 120, Height: 60})
		if err != nil { t.Fatalf("Render(font=%q, width=%q, height=%q): %v", fontSize, width, height, err) }
		return img
	}
	for _, tt := range []struct{ name, font, width, height string }{
		{"em", "16px", "2em", "1em"},
		{"ex", "16px", "4ex", "2ex"},
		{"inherited em", "24px", "1.3333333333333333em", "0.6666666666666666em"},
		{"rem", "24px", "2rem", "1rem"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := render(tt.font, tt.width, tt.height)
			want := render("16px", "32px", "16px")
			for y:=0;y<60;y++ { for x:=0;x<120;x++ {
				if a,b:=want.RGBAAt(x,y),got.RGBAAt(x,y); a!=b {
					t.Fatalf("font-relative viewport differs from absolute baseline at (%d,%d): got %#v, want %#v",x,y,b,a)
				}
			} }
		})
	}
}


// L530: isolate affine transform cases for percentage viewport sizing.
func TestUseSymbolPercentageDimensionsUnderIndividualTransforms(t *testing.T) {
	for _, transform := range []string{"rotate(17)", "skewX(23)"} {
		t.Run(transform, func(t *testing.T) {
			render := func(width, height string) *image.RGBA {
				src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"100\" height=\"80\">" +
					"<defs><symbol id=\"tile\" viewBox=\"0 0 10 10\"><rect width=\"10\" height=\"10\" fill=\"red\"/></symbol></defs>" +
					"<svg x=\"25\" y=\"20\" width=\"40\" height=\"20\" viewBox=\"5 7 40 20\" transform=\"" + transform + "\">" +
					"<use href=\"#tile\" x=\"5\" y=\"7\" width=\"" + width + "\" height=\"" + height + "\"/>" +
					"</svg></svg>")
				img, err := Render(src, Options{Width: 100, Height: 80})
				if err != nil { t.Fatalf("Render(%s, %q, %q): %v", transform, width, height, err) }
				return img
			}
			got, want := render("50%", "100%"), render("20", "20")
			for y:=0;y<80;y++ { for x:=0;x<100;x++ {
				if a,b:=want.RGBAAt(x,y),got.RGBAAt(x,y); a!=b {
					t.Fatalf("percentage viewport under %s differs at (%d,%d): got %#v, want %#v",transform,x,y,b,a)
				}
			} }
		})
	}
}

// use presentation attributes and stylesheet-computed properties are inherited
// by descendants of the referenced symbol instance.
func TestUseSymbolPresentationStyleInheritance(t *testing.T) {
	for _, tt := range []struct{name, useAttrs, style string}{
		{"presentation attribute", "fill=\"blue\"", ""},
		{"inline style", "style=\"fill:blue\"", ""},
		{"stylesheet", "class=\"paint\"", "<style>.paint { fill: blue; }</style>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"20\">" +
				tt.style +
				"<defs><symbol id=\"tile\" viewBox=\"0 0 10 10\"><rect width=\"10\" height=\"10\"/></symbol></defs>" +
				"<use href=\"#tile\" x=\"0\" y=\"0\" width=\"10\" height=\"10\" " + tt.useAttrs + "/>" +
				"</svg>")
			img, err := Render(src, Options{Width: 20, Height: 20})
			if err != nil { t.Fatalf("Render(): %v", err) }
			got := img.RGBAAt(5,5)
			if got.B < 250 || got.R > 5 || got.G > 5 || got.A < 250 {
				t.Fatalf("inherited symbol paint = %#v, want opaque blue", got)
			}
		})
	}
}


// L599: alternate same-document feImage and use references to ensure the
// shared reference-depth budget cannot be bypassed by switching mechanisms.
func buildMixedFeImageUseReferenceChainSVG(referenceCount int) []byte {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2" viewBox="0 0 2 2"><defs>`)
	for i := 0; i < referenceCount; i++ {
		if i+1 == referenceCount {
			fmt.Fprintf(&source, `<g id="node-%d"><svg x="0" y="0" width="2" height="2" viewBox="0 0 2 2"><rect width="2" height="2" fill="red"/></svg></g>`, i)
			continue
		}
		if i%2 == 0 {
			fmt.Fprintf(&source, `<g id="node-%d"><svg x="0" y="0" width="2" height="2" viewBox="0 0 2 2"><filter id="filter-%d" filterUnits="userSpaceOnUse" x="0" y="0" width="2" height="2"><feImage href="#node-%d" x="0" y="0" width="2" height="2"/></filter><rect width="2" height="2" filter="url(#filter-%d)"/></svg></g>`, i, i, i+1, i)
		} else {
			fmt.Fprintf(&source, `<g id="node-%d"><svg x="0" y="0" width="2" height="2" viewBox="0 0 2 2"><use href="#node-%d"/></svg></g>`, i, i+1)
		}
	}
	source.WriteString(`</defs><use href="#node-0"/></svg>`)
	return []byte(source.String())
}

func TestMixedFeImageUseReferenceDepthAcceptsExactLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	// Root use (1) + 85 feImage/filter pairs (170) + 85 nested use
	// references (85) = maxSVGReferenceDepth (256).
	if _, err := Render(buildMixedFeImageUseReferenceChainSVG(171), opts); err != nil {
		t.Fatalf("Render() at mixed feImage/use reference-depth limit returned error: %v", err)
	}
}

func TestMixedFeImageUseReferenceDepthRejectsOneOverLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render(buildMixedFeImageUseReferenceChainSVG(172), opts); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render() one over mixed feImage/use reference-depth limit error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestMixedFeImageUseReferenceCycleUnwindsWithoutRecursingForever(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs>
			<g id="image-target"><use href="#use-target"/></g>
			<g id="use-target">
				<filter id="nested-image" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
					<feImage href="#image-target" x="0" y="0" width="4" height="4"/>
				</filter>
				<rect width="4" height="4" filter="url(#nested-image)"/>
			</g>
		</defs>
		<use href="#use-target"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	if _, err := Render(src, opts); err != nil {
		t.Fatalf("Render() mixed feImage/use cycle should terminate safely, got %v", err)
	}
}


func TestMixedFeImageUseReferenceDepthAcceptsOneBelowLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	// One fewer active reference than maxSVGReferenceDepth must still render.
	if _, err := Render(buildMixedFeImageUseReferenceChainSVG(170), opts); err != nil {
		t.Fatalf("Render() one below mixed feImage/use reference-depth limit returned error: %v", err)
	}
}


func TestUseXLinkNamespacePrefixAndLocalFragmentMatrix(t *testing.T) {
	tests := []struct {
		name       string
		useAttrs   string
		want       string
	}{
		{
			name:     "alternate XLink namespace prefix",
			useAttrs: `legacy:href="#red"`,
			want:     "red",
		},
		{
			name:     "percent-encoded SVG2 href",
			useAttrs: `href="#shape%2Done"`,
			want:     "red",
		},
		{
			name:     "malformed SVG2 href does not fall back to XLink",
			useAttrs: `href="#bad%2" legacy:href="#blue"`,
			want:     "transparent",
		},
		{
			name:     "external SVG2 href does not fall back to XLink",
			useAttrs: `href="other.svg#red" legacy:href="#blue"`,
			want:     "transparent",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink" width="4" height="4" viewBox="0 0 4 4">
				<defs>
					<rect id="red" width="4" height="4" fill="red"/>
					<rect id="shape-one" width="4" height="4" fill="red"/>
					<rect id="blue" width="4" height="4" fill="blue"/>
				</defs>
				<use ` + tt.useAttrs + `/>
			</svg>`)
			img, err := Render(src, Options{Width: 4, Height: 4})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
			switch tt.want {
			case "red":
				if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
					t.Fatalf("use pixel = %#v, want opaque red", got)
				}
			case "transparent":
				if got.A != 0 {
					t.Fatalf("use pixel = %#v, want transparent", got)
				}
			}
		})
	}
}


func TestUseNestedInstancesResolveReferencedPaintServersIndependently(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<linearGradient id="shared-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="red"/>
			</linearGradient>
			<rect id="painted-tile" width="3" height="3" fill="url(#shared-gradient)"/>
			<g id="nested-wrapper"><use href="#painted-tile" x="1" y="1"/></g>
		</defs>
		<use href="#nested-wrapper" x="0" y="0"/>
		<use href="#nested-wrapper" x="6" y="0"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{2, 2}, {8, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("nested use paint-server pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{5, 2}, {11, 2}, {0, 0}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside nested use instances", point, got)
		}
	}
}


func TestUseNestedReferenceGeometryBoundsMatchInstancePlacement(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<rect id="geometry-leaf" x="3" y="4" width="5" height="6"/>
			<g id="geometry-wrapper"><use href="#geometry-leaf" x="1" y="2"/></g>
		</defs>
		<use href="#geometry-wrapper" x="10" y="20"/>
	</svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	ids := map[string]*svgNode{
		"geometry-leaf": root.children[0].children[0],
		"geometry-wrapper": root.children[0].children[1],
	}
	bounds, err := nodeGeometryBoundsForUseInstance(root.children[1], ids, make(map[string]bool), 100, 100, 16, 16, nil)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsForUseInstance() error = %v", err)
	}
	if !bounds.valid {
		t.Fatal("nested use instance produced invalid geometry bounds")
	}
	if bounds.minX != 14 || bounds.minY != 26 || bounds.maxX != 19 || bounds.maxY != 32 {
		t.Fatalf("nested use bounds = %#v, want [14,26]-[19,32]", bounds)
	}
}

func TestUseResourceTargetsDoNotContributeGeometryOrPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<linearGradient id="resource-gradient"><stop offset="0" stop-color="red"/></linearGradient>
			<g id="resource-defs"><defs><rect width="4" height="4" fill="red"/></defs></g>
		</defs>
		<use href="#resource-gradient"/>
		<use href="#resource-defs" x="4"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	ids := map[string]*svgNode{
		"resource-gradient": root.children[0].children[0],
		"resource-defs": root.children[0].children[1],
	}
	for i, use := range root.children[1:] {
		bounds, boundsErr := nodeGeometryBoundsWithViewport(use, ids, make(map[string]bool), 8, 4, 16, 16, nil)
		if boundsErr != nil {
			t.Fatalf("geometry bounds for resource use %d: %v", i, boundsErr)
		}
		if bounds.valid {
			t.Errorf("resource use %d contributed geometry bounds: %#v", i, bounds)
		}
	}
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{1, 1}, {5, 1}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got.A != 0 {
			t.Errorf("resource target pixel %v = %#v, want transparent", point, got)
		}
	}
}


func TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
		<defs>
			<symbol id="scaled-symbol" viewBox="0 0 10 10" preserveAspectRatio="none">
				<rect x="1" y="2" width="3" height="4" fill="red"/>
			</symbol>
		</defs>
		<use href="#scaled-symbol" x="5" y="6" width="20" height="10"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	symbol := root.children[0].children[0]
	ids := map[string]*svgNode{"scaled-symbol": symbol}
	bounds, err := nodeGeometryBoundsForUseInstance(root.children[1], ids, make(map[string]bool), 40, 24, 16, 16, nil)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsForUseInstance() error = %v", err)
	}
	if !bounds.valid || bounds.minX != 7 || bounds.minY != 8 || bounds.maxX != 13 || bounds.maxY != 12 {
		t.Fatalf("symbol instance bounds = %#v, want [7,8]-[13,12]", bounds)
	}
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 24
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{7, 8}, {12, 11}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("symbol instance pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{6, 8}, {13, 11}, {7, 12}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("symbol instance exterior pixel %v = %#v, want transparent", point, got)
		}
	}
}


func TestUseCycleUnwindsBeforeSiblingInstances(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<g id="partially-cyclic"><rect width="3" height="3" fill="red"/><use href="#partially-cyclic" x="1"/></g>
		</defs>
		<use href="#partially-cyclic" x="0"/>
		<use href="#partially-cyclic" x="6"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	target := root.children[0].children[0]
	ids := map[string]*svgNode{"partially-cyclic": target}
	useStack := make(map[string]bool)
	for i, use := range root.children[1:] {
		bounds, boundsErr := nodeGeometryBoundsForUseInstance(use, ids, useStack, 12, 4, 16, 16, nil)
		if boundsErr != nil {
			t.Fatalf("geometry bounds for sibling %d: %v", i, boundsErr)
		}
		wantMinX := float64(i * 6)
		if !bounds.valid || bounds.minX != wantMinX || bounds.minY != 0 || bounds.maxX != wantMinX+3 || bounds.maxY != 3 {
			t.Errorf("sibling %d bounds = %#v, want [%g,0]-[%g,3]", i, bounds, wantMinX, wantMinX+3)
		}
		if len(useStack) != 0 {
			t.Fatalf("reference stack after sibling %d = %#v, want empty", i, useStack)
		}
	}
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{1, 1}, {7, 1}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("sibling cycle instance pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{4, 1}, {10, 1}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got.A != 0 {
			t.Errorf("outside sibling cycle instances pixel %v = %#v, want transparent", point, got)
		}
	}
}


func TestUseGeometryDepthFailureUnwindsReferenceStackForShallowRetry(t *testing.T) {
	src := buildUseReferenceChainSVG(maxSVGReferenceDepth + 1)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	ids := make(map[string]*svgNode, maxSVGReferenceDepth+2)
	for _, node := range root.children[0].children {
		if id := node.attrs["id"]; id != "" {
			ids[id] = node
		}
	}
	stack := make(map[string]bool)
	_, err = nodeGeometryBoundsForUseInstance(root.children[1], ids, stack, 2, 2, 16, 16, nil)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("deep geometry reference error = %v, want ErrDocumentTooComplex", err)
	}
	if len(stack) != 0 {
		t.Fatalf("reference stack after depth failure = %d entries, want empty: %#v", len(stack), stack)
	}

	shallowRoot, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs><rect id="shallow" width="2" height="2"/></defs>
		<use href="#shallow"/>
	</svg>`))
	if err != nil {
		t.Fatalf("parse shallow SVG: %v", err)
	}
	shallowIDs := map[string]*svgNode{"shallow": shallowRoot.children[0].children[0]}
	bounds, err := nodeGeometryBoundsForUseInstance(shallowRoot.children[1], shallowIDs, stack, 2, 2, 16, 16, nil)
	if err != nil {
		t.Fatalf("shallow geometry retry after depth failure: %v", err)
	}
	if !bounds.valid || bounds.minX != 0 || bounds.minY != 0 || bounds.maxX != 2 || bounds.maxY != 2 {
		t.Fatalf("shallow retry bounds = %#v, want [0,0]-[2,2]", bounds)
	}
	if len(stack) != 0 {
		t.Fatalf("reference stack after shallow retry = %#v, want empty", stack)
	}
}


func TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="0 0 20 10">
		<defs>
			<pattern id="viewport-context-pattern" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<symbol id="viewport-context-symbol" viewBox="0 0 10 10" preserveAspectRatio="none">
				<rect width="100%" height="100%" fill="context-fill"/>
			</symbol>
		</defs>
		<use href="#viewport-context-symbol" width="20" height="10" fill="url(#viewport-context-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 10})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{0, 2}, {1, 2}, {8, 2}, {9, 2}, {16, 2}, {17, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("viewport context Pattern pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{3, 2}, {4, 2}, {12, 2}, {19, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("viewport context Pattern gap %v = %#v, want transparent", point, got)
		}
	}
}


// L640 — non-commuting transforms across an outer group, use host, and target subtree.
func TestUseNestedNonCommutingTransformsMatchGeometryAndRaster(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="35" viewBox="0 0 40 35">
		<defs>
			<g id="transformed-target" transform="translate(2 1)">
				<rect x="1" y="2" width="2" height="3" transform="scale(2 1)" fill="red"/>
			</g>
		</defs>
		<g transform="translate(30 5) scale(2)">
			<use href="#transformed-target" x="3" y="4" transform="rotate(90)"/>
		</g>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	target := root.children[0].children[0]
	ids := map[string]*svgNode{"transformed-target": target}

	bounds, err := nodeGeometryBoundsWithViewport(root, ids, make(map[string]bool), 40, 35, 16, 16, nil)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsWithViewport() error = %v", err)
	}
	if !bounds.valid || bounds.minX != 10 || bounds.minY != 19 || bounds.maxX != 16 || bounds.maxY != 27 {
		t.Fatalf("nested transformed use bounds = %#v, want [10,19]-[16,27]", bounds)
	}

	img, err := Render(src, Options{Width: 40, Height: 35})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{10, 19}, {12, 22}, {15, 26}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("transformed use interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{9, 22}, {16, 22}, {12, 18}, {12, 27}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("transformed use exterior pixel %v = %#v, want transparent", point, got)
		}
	}
}


// SVG 2: XML geometry attributes on use establish the instance viewport;
// CSS x/y/width/height declarations are not applicable to the use element.

func TestUseSymbolViewportResolvesPercentageGeometryAttributes(t *testing.T) {
 src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60" viewBox="0 0 100 60">
  <defs><symbol id="variable-symbol" viewBox="0 0 10 10" preserveAspectRatio="none"><rect width="100%" height="100%" fill="red"/></symbol></defs>
  <use href="#variable-symbol" x="20%" y="10%" width="50%" height="50%"/>
 </svg>`)
 root,err:=parseSVG(strings.NewReader(string(src)));if err!=nil{t.Fatalf("parseSVG(): %v",err)}
 ids:=map[string]*svgNode{"variable-symbol":root.children[0].children[0]}
 b,err:=nodeGeometryBoundsForUseInstance(root.children[1],ids,make(map[string]bool),100,60,16,16,nil);if err!=nil{t.Fatalf("bounds: %v",err)}
 if !b.valid||b.minX!=20||b.minY!=6||b.maxX!=70||b.maxY!=36{t.Fatalf("percentage use bounds = %#v",b)}
 img,err:=Render(src,Options{Width:100,Height:60});if err!=nil{t.Fatalf("Render(): %v",err)}
 for _,p:=range [][2]int{{21,7},{45,20},{69,35}}{v:=color.NRGBAModel.Convert(img.At(p[0],p[1])).(color.NRGBA);if v.R<200||v.G>30||v.B>30||v.A<240{t.Errorf("inside %v = %#v",p,v)}}
 for _,p:=range [][2]int{{19,20},{71,20},{45,5},{45,37}}{if v:=color.NRGBAModel.Convert(img.At(p[0],p[1])).(color.NRGBA);v.A!=0{t.Errorf("outside %v = %#v",p,v)}}
}

func TestUseInvalidCustomPropertyCoordinatesUseInitialValues(t *testing.T) {
 src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="60" height="30" viewBox="0 0 60 30">
  <defs><rect id="invalid-use-target" width="4" height="4" fill="red"/></defs>
  <use href="#invalid-use-target" x="50" y="20" style="--cycle-a:var(--cycle-b);--cycle-b:var(--cycle-a);x:var(--missing-x);y:var(--cycle-a)"/>
 </svg>`)
 root,err:=parseSVG(strings.NewReader(string(src)));if err!=nil{t.Fatalf("parseSVG(): %v",err)}
 ids:=map[string]*svgNode{"invalid-use-target":root.children[0].children[0]}
 b,err:=nodeGeometryBoundsForUseInstance(root.children[1],ids,make(map[string]bool),60,30,16,16,nil);if err!=nil{t.Fatalf("bounds: %v",err)}
 if !b.valid||b.minX!=50||b.minY!=20||b.maxX!=54||b.maxY!=24{t.Fatalf("CSS x/y unexpectedly changed XML use position: %#v",b)}
 img,err:=Render(src,Options{Width:60,Height:30});if err!=nil{t.Fatalf("Render(): %v",err)}
 for _,p:=range [][2]int{{51,21},{53,23}}{v:=color.NRGBAModel.Convert(img.At(p[0],p[1])).(color.NRGBA);if v.R<200||v.G>30||v.B>30||v.A<240{t.Errorf("inside %v = %#v",p,v)}}
 for _,p:=range [][2]int{{1,1},{10,10}}{if v:=color.NRGBAModel.Convert(img.At(p[0],p[1])).(color.NRGBA);v.A!=0{t.Errorf("outside %v = %#v",p,v)}}
}
func TestUseSymbolFontRelativeViewportUsesRootAndUseComputedFonts(t *testing.T) {
	render := func(rootFont, groupFont, useStyle, width, height string) *image.RGBA {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="60" style="font-size:` + rootFont + `">
			<defs><symbol id="font-context" viewBox="0 0 30 15" preserveAspectRatio="none">
				<rect width="100%" height="100%" fill="red"/>
			</symbol></defs>
			<g style="font-size:` + groupFont + `">
				<use href="#font-context" style="` + useStyle + `" width="` + width + `" height="` + height + `"/>
			</g>
		</svg>`)
		img, err := Render(src, Options{Width: 120, Height: 60})
		if err != nil {
			t.Fatalf("Render(root=%q, group=%q, use=%q, width=%q, height=%q): %v", rootFont, groupFont, useStyle, width, height, err)
		}
		return img
	}
	baseline := render("20px", "16px", "", "30px", "15px")
	for _, tt := range []struct {
		name, rootFont, groupFont, useStyle, width, height string
	}{
		{"root rem", "20px", "16px", "", "1.5rem", "0.75rem"},
		{"inherited em", "20px", "1.5em", "", "1em", "0.5em"},
		{"font size on use", "20px", "16px", "font-size:30px", "1em", "0.5em"},
		{"font size on use relative to parent", "20px", "20px", "font-size:1.5em", "1em", "0.5em"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := render(tt.rootFont, tt.groupFont, tt.useStyle, tt.width, tt.height)
			for y := 0; y < 60; y++ {
				for x := 0; x < 120; x++ {
					if want, actual := baseline.RGBAAt(x, y), got.RGBAAt(x, y); want != actual {
						t.Fatalf("font-relative viewport differs from 30px×15px baseline at (%d,%d): got %#v, want %#v", x, y, actual, want)
					}
				}
			}
		})
	}
}

// L533: finite viewport overrides can still overflow when mapped through a
// very small viewBox. Geometry measurement and raster rendering must fail
// consistently instead of accepting an infinite derived transform.
func TestUseSymbolFiniteViewportOverrideRejectsDerivedMatrixOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
		<defs><symbol id="tiny-viewbox" viewBox="0 0 1e-308 1e-308"><rect width="100%" height="100%" fill="red"/></symbol></defs>
		<use href="#tiny-viewbox" width="1e308" height="1e308"/>
	</svg>`)
	root, err := parseSVG(strings.NewReader(string(src)))
	if err != nil { t.Fatalf("parseSVG() error = %v", err) }
	ids := map[string]*svgNode{"tiny-viewbox": root.children[0].children[0]}
	use := root.children[1]
	if _, err := nodeGeometryBoundsForUseInstance(use, ids, make(map[string]bool), 20, 20, 16, 16, nil); !errors.Is(err, ErrUnsupportedTransform) {
		t.Fatalf("geometry bounds error = %v, want ErrUnsupportedTransform", err)
	}
	if _, err := Render(src, Options{Width: 20, Height: 20}); !errors.Is(err, ErrUnsupportedTransform) {
		t.Fatalf("Render() error = %v, want ErrUnsupportedTransform", err)
	}
}

// L534: an invalid computed width/height on use must not fall back to the
// overridden presentation attributes, and geometry measurement must match
// the viewport used by raster rendering.

func TestUseSymbolInvalidCustomPropertyCSSDimensionsAreIgnored(t *testing.T) {
 render:=func(use string)*image.RGBA{
  src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40"><defs><symbol id="invalid-size-symbol" viewBox="0 0 10 10" preserveAspectRatio="none"><rect width="100%" height="100%" fill="red"/></symbol></defs>`+use+`</svg>`)
  img,err:=Render(src,Options{Width:80,Height:40});if err!=nil{t.Fatalf("Render(): %v",err)};return img
 }
 invalid:=render(`<use href="#invalid-size-symbol" width="20" height="20" style="--cycle-a:var(--cycle-b);--cycle-b:var(--cycle-a);width:var(--missing-width);height:var(--cycle-a)"/>`)
 explicit:=render(`<use href="#invalid-size-symbol" width="20" height="20"/>`)
 if !bytes.Equal(invalid.Pix,explicit.Pix){t.Fatal("CSS width/height unexpectedly changed explicit use XML dimensions")}
}
func TestUseShadowTreeInheritsHostFillCascade(t *testing.T) {
	tests := []struct {
		name       string
		stylesheet string
		useAttrs   string
		childAttrs string
		want       color.NRGBA
	}{
		{
			name:     "presentation attribute",
			useAttrs: `fill="red"`,
			want:     color.NRGBA{R: 255, A: 255},
		},
		{
			name:     "inline style",
			useAttrs: `style="fill: blue"`,
			want:     color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "author stylesheet",
			stylesheet: `use { fill: lime }`,
			want:       color.NRGBA{G: 255, A: 255},
		},
		{
			name:       "important stylesheet beats inline normal",
			stylesheet: `use { fill: red !important }`,
			useAttrs:   `style="fill: blue"`,
			want:       color.NRGBA{R: 255, A: 255},
		},
		{
			name:       "referenced child declaration overrides host",
			useAttrs:   `fill="red"`,
			childAttrs: `fill="blue"`,
			want:       color.NRGBA{B: 255, A: 255},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
				<style>` + tc.stylesheet + `</style>
				<defs><symbol id="use-style-target" viewBox="0 0 8 8">
					<rect width="8" height="8" ` + tc.childAttrs + `/>
				</symbol></defs>
				<use href="#use-style-target" x="2" width="8" height="8" ` + tc.useAttrs + `/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 8})
			if err != nil {
				t.Fatalf("Render(Use shadow-tree style): %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(6, 4)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("Use interior pixel = %#v, want %#v", got, tc.want)
			}
			if outside := color.NRGBAModel.Convert(img.At(1, 4)).(color.NRGBA); outside.A != 0 {
				t.Fatalf("pixel outside Use viewport = %#v, want transparent", outside)
			}
		})
	}
}


// L738: referenced content inherits from the <use> instance tree, not from
// the referenced definition's original DOM ancestors.
func TestUseShadowTreeDoesNotInheritReferencedDOMAncestorStyle(t *testing.T) {
	tests := []struct {
		name       string
		defsAttrs  string
		useParent  string
		useAttrs   string
		want       color.NRGBA
	}{
		{
			name:      "definition ancestor fill does not leak",
			defsAttrs: `fill="red"`,
			want:      color.NRGBA{A: 255},
		},
		{
			name:      "use host fill overrides definition ancestor",
			defsAttrs: `fill="red"`,
			useAttrs:  `fill="blue"`,
			want:      color.NRGBA{B: 255, A: 255},
		},
		{
			name:      "use host inherits its actual parent",
			defsAttrs: `fill="red"`,
			useParent: `fill="lime"`,
			want:      color.NRGBA{G: 255, A: 255},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
				<defs ` + tc.defsAttrs + `>
					<symbol id="ancestor-style-target" viewBox="0 0 8 8">
						<rect width="8" height="8"/>
					</symbol>
				</defs>
				<g ` + tc.useParent + `>
					<use href="#ancestor-style-target" x="2" width="8" height="8" ` + tc.useAttrs + `/>
				</g>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 8})
			if err != nil {
				t.Fatalf("Render(Use definition ancestor isolation): %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(6, 4)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("Use instance inherited pixel = %#v, want %#v", got, tc.want)
			}
			if outside := color.NRGBAModel.Convert(img.At(1, 4)).(color.NRGBA); outside.A != 0 {
				t.Fatalf("pixel outside Use instance = %#v, want transparent", outside)
			}
		})
	}
}


// L739: inherited presentation values must remain attached to each nested
// Use instance, with declarations on the inner host and referenced child
// retaining their normal override behavior.
func TestNestedUseShadowTreeStyleInheritance(t *testing.T) {
	tests := []struct {
		name       string
		outerAttrs string
		innerAttrs string
		childAttrs string
		want       color.NRGBA
	}{
		{
			name:       "outer Use inheritance reaches nested instance",
			outerAttrs: `fill="red"`,
			want:       color.NRGBA{R: 255, A: 255},
		},
		{
			name:       "inner Use declaration overrides outer inheritance",
			outerAttrs: `fill="red"`,
			innerAttrs: `fill="blue"`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "referenced child declaration overrides both hosts",
			outerAttrs: `fill="red"`,
			innerAttrs: `fill="blue"`,
			childAttrs: `fill="lime"`,
			want:       color.NRGBA{G: 255, A: 255},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
				<defs>
					<symbol id="nested-use-leaf" viewBox="0 0 8 8">
						<rect width="8" height="8" ` + tc.childAttrs + `/>
					</symbol>
					<symbol id="nested-use-root" viewBox="0 0 8 8">
						<use href="#nested-use-leaf" width="8" height="8" ` + tc.innerAttrs + `/>
					</symbol>
				</defs>
				<use href="#nested-use-root" x="2" width="8" height="8" ` + tc.outerAttrs + `/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 8})
			if err != nil {
				t.Fatalf("Render(nested Use style inheritance): %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(6, 4)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("nested Use pixel = %#v, want %#v", got, tc.want)
			}
			if outside := color.NRGBAModel.Convert(img.At(1, 4)).(color.NRGBA); outside.A != 0 {
				t.Fatalf("pixel outside outer Use = %#v, want transparent", outside)
			}
		})
	}
}


// L740: custom properties declared on the Use host (or inherited by it)
// participate in var() substitution inside the referenced instance tree.
func TestUseShadowTreeInheritsHostCustomProperties(t *testing.T) {
	tests := []struct {
		name       string
		stylesheet string
		parentAttr string
		useAttrs   string
		want       color.NRGBA
	}{
		{
			name:     "inline custom property on Use host",
			useAttrs: `style="--instance-paint: red"`,
			want:     color.NRGBA{R: 255, A: 255},
		},
		{
			name:       "stylesheet custom property on Use host",
			stylesheet: `use { --instance-paint: lime }`,
			want:       color.NRGBA{G: 255, A: 255},
		},
		{
			name:       "custom property inherited by Use host",
			parentAttr: `style="--instance-paint: blue"`,
			want:       color.NRGBA{B: 255, A: 255},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
				<style>` + tc.stylesheet + `</style>
				<defs><symbol id="custom-property-target" viewBox="0 0 8 8">
					<rect width="8" height="8" fill="var(--instance-paint)"/>
				</symbol></defs>
				<g ` + tc.parentAttr + `>
					<use href="#custom-property-target" x="2" width="8" height="8" ` + tc.useAttrs + `/>
				</g>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 8})
			if err != nil {
				t.Fatalf("Render(Use custom property inheritance): %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(6, 4)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("Use custom-property pixel = %#v, want %#v", got, tc.want)
			}
			if outside := color.NRGBAModel.Convert(img.At(1, 4)).(color.NRGBA); outside.A != 0 {
				t.Fatalf("pixel outside Use instance = %#v, want transparent", outside)
			}
		})
	}
}


// L741: nested Use hosts establish nearer custom-property scopes; invalid
// cyclic or missing variables use the var() fallback.
func TestNestedUseCustomPropertyScopeAndVarFallback(t *testing.T) {
 tests := []struct { name, defsAttrs, outerAttrs, innerAttrs, childFill string; want color.NRGBA }{
  {name:"outer host custom property reaches nested instance", outerAttrs:"style=\"--instance-paint: red\"", childFill:"var(--instance-paint)", want:color.NRGBA{R:255,A:255}},
  {name:"inner host custom property overrides outer scope", outerAttrs:"style=\"--instance-paint: red\"", innerAttrs:"style=\"--instance-paint: blue\"", childFill:"var(--instance-paint)", want:color.NRGBA{B:255,A:255}},
  {name:"missing variable uses fallback", childFill:"var(--missing-paint, lime)", want:color.NRGBA{G:255,A:255}},
  {name:"cyclic variables use fallback", outerAttrs:"style=\"--paint-a: var(--paint-b); --paint-b: var(--paint-a)\"", childFill:"var(--paint-a, blue)", want:color.NRGBA{B:255,A:255}},
  {name:"definition ancestor custom property is not inherited", defsAttrs:"style=\"--instance-paint: red\"", childFill:"var(--instance-paint, lime)", want:color.NRGBA{G:255,A:255}},
 }
 for _, tc := range tests { t.Run(tc.name, func(t *testing.T) {
  src := []byte(fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"12\" height=\"8\"><defs %s><symbol id=\"custom-property-leaf\" viewBox=\"0 0 8 8\"><rect width=\"8\" height=\"8\" fill=\"%s\"/></symbol><symbol id=\"custom-property-outer\" viewBox=\"0 0 8 8\"><use href=\"#custom-property-leaf\" width=\"8\" height=\"8\" %s/></symbol></defs><use href=\"#custom-property-outer\" x=\"2\" width=\"8\" height=\"8\" %s/></svg>", tc.defsAttrs, tc.childFill, tc.innerAttrs, tc.outerAttrs))
  img, err := Render(src, Options{Width:12, Height:8}); if err != nil { t.Fatalf("Render(nested Use custom-property scope): %v", err) }
  got := color.NRGBAModel.Convert(img.At(6,4)).(color.NRGBA); if got != tc.want { t.Fatalf("nested Use custom-property pixel = %#v, want %#v", got, tc.want) }
  outside := color.NRGBAModel.Convert(img.At(1,4)).(color.NRGBA); if outside.A != 0 { t.Fatalf("pixel outside nested Use = %#v, want transparent", outside) }
 }) }
}


// L742: a winning declaration that becomes invalid after var() substitution
// computes as unset; it must not expose a lower-priority presentation hint or
// normal inline declaration.
func TestCSSVariableInvalidAtComputedValueDoesNotRevealLowerCascade(t *testing.T) {
	tests := []struct {
		name       string
		parentFill string
		childAttrs string
		stylesheet string
		want       color.NRGBA
	}{
		{
			name:       "invalid inline declaration inherits instead of presentation hint",
			parentFill: "lime",
			childAttrs: `fill="red" style="fill: var(--missing-paint)"`,
			want:       color.NRGBA{G: 255, A: 255},
		},
		{
			name:       "invalid stylesheet declaration inherits instead of presentation hint",
			parentFill: "lime",
			childAttrs: `fill="red"`,
			stylesheet: `rect { fill: var(--missing-paint) }`,
			want:       color.NRGBA{G: 255, A: 255},
		},
		{
			name:       "invalid important stylesheet beats normal inline then inherits",
			parentFill: "lime",
			childAttrs: `fill="red" style="fill: blue"`,
			stylesheet: `rect { fill: var(--missing-paint) !important }`,
			want:       color.NRGBA{G: 255, A: 255},
		},
		{
			name:       "invalid winning declaration uses initial inherited root value",
			childAttrs: `fill="red" style="fill: var(--missing-paint)"`,
			want:       color.NRGBA{A: 255},
		},
		{
			name:       "valid var fallback remains a valid winning declaration",
			childAttrs: `fill="red" style="fill: var(--missing-paint, blue)"`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "cyclic variable without fallback inherits",
			parentFill: "lime",
			childAttrs: `style="--paint-a: var(--paint-b); --paint-b: var(--paint-a); fill: var(--paint-a)"`,
			want:       color.NRGBA{G: 255, A: 255},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<style>` + tc.stylesheet + `</style>
				<g fill="` + tc.parentFill + `">
					<rect width="8" height="8" ` + tc.childAttrs + `/>
				</g>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 8})
			if err != nil {
				t.Fatalf("Render(invalid computed var() declaration): %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("computed fill pixel = %#v, want %#v", got, tc.want)
			}
		})
	}
}


// L754: paint servers inside a referenced subtree are shadow-tree content.
// Each Use instance must recompute inherited Gradient stops against its own
// host style rather than sharing the document-level cached Gradient.
func TestUseInstancesRecomputeGradientTemplateStopsPerHost(t *testing.T) {
	tests := []struct {
		name string
		stopColor string
		firstStyle string
		secondStyle string
		firstWant color.NRGBA
		secondWant color.NRGBA
	}{
		{
			name: "currentColor is isolated per Use host",
			stopColor: "currentColor",
			firstStyle: "color:red",
			secondStyle: "color:blue",
			firstWant: color.NRGBA{R:255,A:255},
			secondWant: color.NRGBA{B:255,A:255},
		},
		{
			name: "custom properties are isolated per Use host",
			stopColor: "var(--instance-paint, currentColor)",
			firstStyle: "color:red;--instance-paint:lime",
			secondStyle: "color:red;--instance-paint:blue",
			firstWant: color.NRGBA{G:255,A:255},
			secondWant: color.NRGBA{B:255,A:255},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
				<defs>
					<linearGradient id="template">
						<stop offset="0" stop-color="`+tc.stopColor+`"/>
						<stop offset="1" stop-color="`+tc.stopColor+`"/>
					</linearGradient>
					<symbol id="gradient-symbol" viewBox="0 0 8 8">
						<defs><linearGradient id="instance-gradient" href="#template"/></defs>
						<rect width="8" height="8" fill="url(#instance-gradient)"/>
					</symbol>
				</defs>
				<use href="#gradient-symbol" width="8" height="8" style="`+tc.firstStyle+`"/>
				<use href="#gradient-symbol" x="8" width="8" height="8" style="`+tc.secondStyle+`"/>
			</svg>`)
			img, err := Render(src, Options{Width:16, Height:8})
			if err != nil { t.Fatalf("Render(Use-scoped Gradient): %v", err) }
			firstPixel := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
			if firstPixel != tc.firstWant {
				t.Errorf("first instance pixel = %#v, want %#v", firstPixel, tc.firstWant)
			}
			secondPixel := color.NRGBAModel.Convert(img.At(12, 4)).(color.NRGBA)
			if secondPixel != tc.secondWant {
				t.Errorf("second instance pixel = %#v, want %#v", secondPixel, tc.secondWant)
			}
		})
	}
}

 // DEV-273: isolate per-Use template stop resolution from the raster paint lookup.
 // This verifies the computed host style and the exact Gradient object that the
 // Use shadow map is expected to supply to renderNode.
func mapKeysForTest[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values { keys = append(keys, key) }
	sort.Strings(keys)
	return keys
}

 func TestUseInstanceGradientTemplateStopsResolveInHostStyle(t *testing.T) {
 	tests := []struct {
 		name string
 		stopColor string
 		useStyle string
 		want color.NRGBA
 	}{
 		{name: "currentColor", stopColor: "currentColor", useStyle: "color:red", want: color.NRGBA{R:255,A:255}},
 		{name: "custom property", stopColor: "var(--instance-paint, currentColor)", useStyle: "color:red;--instance-paint:lime", want: color.NRGBA{G:255,A:255}},
 	}
 	for _, tc := range tests {
 		t.Run(tc.name, func(t *testing.T) {
 			source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
 				<defs>
 					<linearGradient id="template"><stop offset="0" stop-color="`+tc.stopColor+`"/><stop offset="1" stop-color="`+tc.stopColor+`"/></linearGradient>
 					<symbol id="gradient-symbol" viewBox="0 0 8 8">
 						<defs><linearGradient id="instance-gradient" href="#template"/></defs>
 						<rect width="8" height="8" fill="url(#instance-gradient)"/>
 					</symbol>
 				</defs>
 				<use href="#gradient-symbol" width="8" height="8" style="`+tc.useStyle+`"/>
 			</svg>`
 			root, err := parseSVG(strings.NewReader(source))
 			if err != nil { t.Fatalf("parseSVG: %v", err) }
 			if len(root.children) < 2 || len(root.children[0].children) < 2 {
 				t.Fatalf("unexpected fixture tree shape")
 			}
 			defs, use := root.children[0], root.children[1]
 			template, symbol := defs.children[0], defs.children[1]
 			if len(symbol.children) < 1 || len(symbol.children[0].children) < 1 {
 				t.Fatalf("symbol is missing its local Gradient")
 			}
 			localGradient := symbol.children[0].children[0]
 			ids := map[string]*svgNode{
 				"template": template, "gradient-symbol": symbol, "instance-gradient": localGradient,
 			}
 			initial := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16}
 			hostStyle := styleFor(use, initial)
 			hostColor := color.NRGBAModel.Convert(hostStyle.currentColor).(color.NRGBA)
 			if tc.name == "currentColor" && hostColor != (color.NRGBA{R:255,A:255}) {
 				t.Fatalf("Use host computed currentColor = %#v, want red", hostColor)
 			}
 			scope := cssCustomPropertyScope{host: use, targetRoot: symbol, instanceRoot: symbol}
 			instanceStyle := hostStyle
 			instanceStyle.customPropertyFallback = append([]cssCustomPropertyScope{scope}, hostStyle.customPropertyFallback...)
 			fallback := gradientTemplateFallbackNodes(symbol, ids, instanceStyle.customPropertyFallback)
 			shadow := parseGradientsWithViewportAndFallbackAndIDsAndStyle(symbol, 8, 8, fallback, ids, symbol, instanceStyle)
 			gradient := shadow["instance-gradient"]
 			if gradient == nil { t.Fatalf("shadow Gradient map does not contain instance-gradient; keys=%v", mapKeysForTest(shadow)) }
 			if len(gradient.stops) != 2 { t.Fatalf("shadow Gradient has %d stops, want 2", len(gradient.stops)) }
 			got := color.NRGBAModel.Convert(gradient.stops[0].col).(color.NRGBA)
 			if got != tc.want {
 				t.Fatalf("shadow Gradient first stop color = %#v, want %#v (host currentColor=%#v, fallback templates=%v)", got, tc.want, hostColor, mapKeysForTest(fallback))
 			}
 			gotRGBA := gradientStopRGBA(gradient.stops[0])
 			wantRGBA := [4]float64{float64(tc.want.R)/255, float64(tc.want.G)/255, float64(tc.want.B)/255, float64(tc.want.A)/255}
 			if gotRGBA != wantRGBA {
 				t.Fatalf("shadow Gradient first stop precise RGBA = %#v, want %#v", gotRGBA, wantRGBA)
 			}
 		})
 	}
 }

// L754: nested Use hosts establish a nearer paint-server style scope. A
// Gradient inside the inner referenced subtree must see the inner host's
// currentColor and custom properties, not the outer Use host's declarations.
func TestNestedUseInstancesRecomputeGradientStopsAtNearestHost(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<linearGradient id="template">
				<stop offset="0" stop-color="var(--instance-paint, currentColor)"/>
				<stop offset="1" stop-color="var(--instance-paint, currentColor)"/>
			</linearGradient>
			<symbol id="inner-symbol" viewBox="0 0 8 8">
				<defs><linearGradient id="inner-gradient" href="#template"/></defs>
				<rect width="8" height="8" fill="url(#inner-gradient)"/>
			</symbol>
			<symbol id="outer-symbol" viewBox="0 0 8 8">
				<use href="#inner-symbol" width="8" height="8" style="color:blue;--instance-paint:blue"/>
			</symbol>
		</defs>
		<use href="#outer-symbol" width="8" height="8" style="color:red;--instance-paint:red"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:8})
	if err != nil { t.Fatalf("Render(nested Use Gradient): %v", err) }
	got := color.NRGBAModel.Convert(img.At(4,4)).(color.NRGBA)
	want := color.NRGBA{B:255,A:255}
	if got != want { t.Fatalf("nested Use Gradient pixel = %#v, want nearest-host blue %#v", got, want) }

	// If the nearer nested host does not define the custom property, lookup
	// must continue to the enclosing Use host rather than jumping outside the
	// referenced subtree or using the inner host's unrelated currentColor.
	outerFallback := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<linearGradient id="template"><stop offset="0" stop-color="var(--instance-paint, currentColor)"/><stop offset="1" stop-color="var(--instance-paint, currentColor)"/></linearGradient>
			<symbol id="inner-symbol" viewBox="0 0 8 8"><defs><linearGradient id="inner-gradient" href="#template"/></defs><rect width="8" height="8" fill="url(#inner-gradient)"/></symbol>
			<symbol id="outer-symbol" viewBox="0 0 8 8"><use href="#inner-symbol" width="8" height="8" style="color:blue"/></symbol>
		</defs>
		<use href="#outer-symbol" width="8" height="8" style="color:red;--instance-paint:red"/>
	</svg>`)
	fallbackImage, err := Render(outerFallback, Options{Width:8, Height:8})
	if err != nil { t.Fatalf("Render(nested Use Gradient outer fallback): %v", err) }
	fallbackPixel := color.NRGBAModel.Convert(fallbackImage.At(4,4)).(color.NRGBA)
	if fallbackPixel != (color.NRGBA{R:255,A:255}) {
		t.Fatalf("nested Use Gradient outer fallback pixel = %#v, want enclosing-host red %#v", fallbackPixel, color.NRGBA{R:255,A:255})
	}
}


// L754: explicit inherit on non-inherited stop properties crosses the
// template boundary to the derived Gradient shadow host, not the source
// template Gradient's original DOM parent.
func TestUseGradientStopExplicitInheritUsesDerivedTemplateHost(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<linearGradient id="template" stop-color="red" stop-opacity="0.25">
				<stop offset="0" stop-color="inherit" stop-opacity="inherit"/>
				<stop offset="1" stop-color="inherit" stop-opacity="inherit"/>
			</linearGradient>
			<symbol id="inherited-stop-symbol" viewBox="0 0 8 8">
				<defs><linearGradient id="derived" href="#template" stop-color="blue" stop-opacity="0.5"/></defs>
				<rect width="8" height="8" fill="url(#derived)"/>
			</symbol>
		</defs>
		<use href="#inherited-stop-symbol" width="8" height="8"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:8})
	if err != nil { t.Fatalf("Render(Use Gradient explicit inherit): %v", err) }
	got := color.NRGBAModel.Convert(img.At(4,4)).(color.NRGBA)
	want := color.NRGBA{B:255,A:128}
	if got != want { t.Fatalf("inherited Gradient stop = %#v, want derived-host blue at 50%% opacity %#v", got, want) }
}


// L754: a paint server defined outside the referenced subtree is not reparented
// into the Use shadow tree. Its inherited color/custom properties come from
// its own definition ancestors, never from the element that references it.
func TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs style="color:blue">
			<linearGradient id="external-current">
				<stop offset="0" stop-color="currentColor"/><stop offset="1" stop-color="currentColor"/>
			</linearGradient>
			<linearGradient id="external-variable">
				<stop offset="0" stop-color="var(--instance-paint, lime)"/><stop offset="1" stop-color="var(--instance-paint, lime)"/>
			</linearGradient>
			<symbol id="external-gradient-user" viewBox="0 0 16 8">
				<rect width="8" height="8" fill="url(#external-current)"/>
				<rect x="8" width="8" height="8" fill="url(#external-variable)"/>
			</symbol>
		</defs>
		<use href="#external-gradient-user" width="16" height="8" style="color:red;--instance-paint:red"/>
	</svg>`)
	img, err := Render(src, Options{Width:16, Height:8})
	if err != nil { t.Fatalf("Render(external Gradient definition): %v", err) }
	for _, sample := range []struct{name string; x int; want color.NRGBA}{
		{name:"definition ancestor currentColor", x:4, want:color.NRGBA{B:255,A:255}},
		{name:"definition var() fallback", x:12, want:color.NRGBA{G:255,A:255}},
	} {
		got := color.NRGBAModel.Convert(img.At(sample.x,4)).(color.NRGBA)
		if got != sample.want { t.Errorf("%s pixel = %#v, want %#v", sample.name, got, sample.want) }
	}
}


// L755: an external userSpaceOnUse Gradient referenced from a symbol must
// resolve percentage coordinates in the symbol viewBox, not the outer SVG
// viewport used when the document-level Gradient cache was first built.
func TestUseExternalGradientPercentagesResolveInSymbolViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs>
			<linearGradient id="external" gradientUnits="userSpaceOnUse" x1="0%" y1="0%" x2="100%" y2="0%">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<symbol id="symbol" viewBox="0 0 8 8" preserveAspectRatio="none">
				<rect width="8" height="8" fill="url(#external)"/>
			</symbol>
		</defs>
		<use href="#symbol" width="16" height="8"/>
	</svg>`)
	img, err := Render(src, Options{Width:16, Height:8})
	if err != nil { t.Fatalf("Render(external Gradient in symbol viewport): %v", err) }
	got := color.NRGBAModel.Convert(img.At(15,4)).(color.NRGBA)
	if got.B <= got.R {
		t.Fatalf("rightmost symbol pixel = %#v, want blue-dominant color from 100%% viewBox gradient endpoint", got)
	}
}


// L756: stylesheet cascade paint-server references inside a Use instance
// participate in the same external-resource collection as presentation
// attributes and inline declarations.
func TestUseExternalGradientReferencedByStylesheet(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<style>
			.instance-paint { fill: url("#sheet-gradient"); }
		</style>
		<defs>
			<linearGradient id="sheet-gradient">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<symbol id="sheet-symbol" viewBox="0 0 16 8">
				<rect class="instance-paint" width="16" height="8"/>
			</symbol>
		</defs>
		<use href="#sheet-symbol" width="16" height="8"/>
	</svg>`)
	img, err := Render(src, Options{Width:16, Height:8})
	if err != nil { t.Fatalf("Render(stylesheet external Gradient in Use): %v", err) }
	left := color.NRGBAModel.Convert(img.At(1,4)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(14,4)).(color.NRGBA)
	if left.R <= left.B { t.Fatalf("left stylesheet Gradient pixel = %#v, want red-dominant", left) }
	if right.B <= right.R { t.Fatalf("right stylesheet Gradient pixel = %#v, want blue-dominant", right) }
}


// L757: external Gradient discovery must preserve url() references when an
// SVG2 paint fallback follows the URL in either stylesheet or inline style.
func TestUseExternalGradientReferencedWithPaintFallback(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<style>.sheet-paint { fill: url("#fallback-gradient") blue; }</style>
		<defs>
			<linearGradient id="fallback-gradient">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<symbol id="fallback-symbol" viewBox="0 0 16 8">
				<rect class="sheet-paint" width="8" height="8"/>
				<rect x="8" width="8" height="8" style="fill:url(#fallback-gradient) lime"/>
			</symbol>
		</defs>
		<use href="#fallback-symbol" width="16" height="8"/>
	</svg>`)
	img, err := Render(src, Options{Width:16, Height:8})
	if err != nil { t.Fatalf("Render(Gradient URL with paint fallback): %v", err) }
	for _, sample := range []struct{name string; x int; wantBlue bool}{
		{name:"stylesheet URL fallback", x:1, wantBlue:false},
		{name:"inline URL fallback", x:14, wantBlue:true},
	} {
		got := color.NRGBAModel.Convert(img.At(sample.x,4)).(color.NRGBA)
		if sample.wantBlue && got.B <= got.R { t.Errorf("%s pixel = %#v, want blue-dominant Gradient", sample.name, got) }
		if !sample.wantBlue && got.R <= got.B { t.Errorf("%s pixel = %#v, want red-dominant Gradient", sample.name, got) }
	}
}


// L757: an external userSpaceOnUse Gradient referenced below a nested svg
// must be rebuilt against that nested viewport, not the enclosing symbol.
func TestUseExternalGradientPercentagesResolveInNestedSVGViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs>
			<linearGradient id="nested-external" gradientUnits="userSpaceOnUse" x1="0%" y1="0%" x2="100%" y2="0%">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<symbol id="nested-symbol" viewBox="0 0 8 8">
				<svg x="0" y="0" width="4" height="8">
					<rect width="4" height="8" fill="url(#nested-external)"/>
				</svg>
			</symbol>
		</defs>
		<use href="#nested-symbol" width="16" height="8"/>
	</svg>`)
	img, err := Render(src, Options{Width:16, Height:8})
	if err != nil { t.Fatalf("Render(external Gradient in nested svg viewport): %v", err) }
	got := color.NRGBAModel.Convert(img.At(7,4)).(color.NRGBA)
	if got.B <= got.R {
		t.Fatalf("nested viewport endpoint pixel = %#v, want blue-dominant color at nested 100%% endpoint", got)
	}
}


// L758: nested SVG viewBox mappings transform userSpaceOnUse Gradient
// coordinates together with geometry. Meet/none show the full gradient;
// slice clips the transformed gradient at the nested viewport edge.
func TestUseExternalGradientCoordinatesFollowNestedPreserveAspectRatio(t *testing.T) {
	for _, tc := range []struct {
		name, preserve string
		wantBlue bool
	}{
		{name: "meet", preserve: "xMidYMid meet", wantBlue: true},
		{name: "slice", preserve: "xMidYMid slice", wantBlue: false},
		{name: "none", preserve: "none", wantBlue: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs>
					<linearGradient id="viewport-gradient" gradientUnits="userSpaceOnUse"
						x1="0%" y1="0%" x2="100%" y2="0%">
						<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
					</linearGradient>
					<symbol id="viewport-symbol" viewBox="0 0 8 8">
						<svg width="8" height="8" viewBox="0 0 16 8" preserveAspectRatio="` + tc.preserve + `">
							<rect width="16" height="8" fill="url(#viewport-gradient)"/>
						</svg>
					</symbol>
				</defs>
				<use href="#viewport-symbol" width="8" height="8"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 8})
			if err != nil { t.Fatalf("Render(nested preserveAspectRatio Gradient): %v", err) }
			got := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
			if tc.name == "slice" {
				// xMidYMid slice crops four user units from either side of the
				// 16-unit viewBox. The viewport-center sample maps to x=8,
				// so it must be a near-midpoint blend, not red-dominant.
				if got.R < 90 || got.B < 90 || math.Abs(float64(got.R)-float64(got.B)) > 40 {
					t.Fatalf("nested slice midpoint pixel = %#v, want a balanced red/blue blend after centered clipping", got)
				}
			} else if tc.wantBlue && got.B <= got.R {
				t.Fatalf("nested %s pixel = %#v, want blue-dominant full-width Gradient", tc.name, got)
			}
		})
	}
}

// L758: external Gradient href chains must be rebuilt consistently for each
// Use instance. Both instances share one external derived -> middle -> base
// template chain without losing the inherited stops.
func TestUseInstancesResolveExternalGradientHrefTemplateChain(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs>
			<linearGradient id="chain-base" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="8" y2="0">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<linearGradient id="chain-middle" href="#chain-base"/>
			<linearGradient id="chain-derived" href="#chain-middle"/>
			<symbol id="chain-symbol" viewBox="0 0 8 8">
				<rect width="8" height="8" fill="url(#chain-derived)"/>
			</symbol>
		</defs>
		<use href="#chain-symbol" width="8" height="8"/>
		<use href="#chain-symbol" x="8" width="8" height="8"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(multi-instance external Gradient href chain): %v", err) }
	for _, x := range []int{7, 15} {
		got := color.NRGBAModel.Convert(img.At(x, 4)).(color.NRGBA)
		if got.B <= got.R {
			t.Errorf("external Gradient href-chain endpoint at x=%d = %#v, want blue-dominant", x, got)
		}
	}
}

// L758: the final document ID target wins even when it shadows an earlier
// external Gradient with a non-paint-server element. The url() fallback paint
// must be used rather than accidentally resurrecting the earlier Gradient.
func TestUseExternalGradientDiscoveryHonorsFinalDuplicateIDTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<linearGradient id="duplicate-paint">
				<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
			</linearGradient>
			<symbol id="duplicate-symbol" viewBox="0 0 8 8">
				<rect width="8" height="8" fill="url(#duplicate-paint) lime"/>
			</symbol>
		</defs>
		<rect id="duplicate-paint" width="1" height="1"/>
		<use href="#duplicate-symbol" width="8" height="8"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil { t.Fatalf("Render(duplicate ID shadows external Gradient): %v", err) }
	got := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	want := color.NRGBA{G: 255, A: 255}
	if got != want {
		t.Fatalf("duplicate-ID paint fallback pixel = %#v, want lime %#v", got, want)
	}
}


// L759: gradientTransform is applied in Gradient coordinates before the
// nested SVG viewport CTM. Compare it with the equivalent translated
// userSpaceOnUse endpoints across all preserveAspectRatio mapping modes.
func TestUseExternalGradientTransformComposesWithNestedViewBox(t *testing.T) {
	for _, preserve := range []string{"xMidYMid meet", "xMidYMid slice", "none"} {
		t.Run(preserve, func(t *testing.T) {
			render := func(gradientAttrs string) *image.RGBA {
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
					<defs>
						<linearGradient id="external" gradientUnits="userSpaceOnUse" ` + gradientAttrs + `>
							<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
						</linearGradient>
						<symbol id="nested-symbol" viewBox="0 0 16 8">
							<svg width="8" height="8" viewBox="0 0 16 8" preserveAspectRatio="` + preserve + `">
								<rect width="16" height="8" fill="url(#external)"/>
							</svg>
						</symbol>
					</defs>
					<use href="#nested-symbol" width="8" height="8"/>
				</svg>`)
				img, err := Render(src, Options{Width: 8, Height: 8})
				if err != nil {
					t.Fatalf("Render(nested Gradient transform %q): %v", gradientAttrs, err)
				}
				return img
			}

			transformed := render(`x1="0" y1="0" x2="16" y2="0" gradientTransform="translate(4 0)"`)
			translatedEndpoints := render(`x1="4" y1="0" x2="20" y2="0"`)
			if !bytes.Equal(transformed.Pix, translatedEndpoints.Pix) {
				t.Fatalf("gradientTransform translation differs from equivalent translated endpoints")
			}
		})
	}
}


// L760: an external multi-level Gradient href chain must be rebuilt against
// the innermost nested SVG viewport, preserving inherited gradientTransform.
func TestUseExternalGradientHrefTransformUsesInnermostNestedViewport(t *testing.T) {
	render := func(external, override bool) *image.RGBA {
		derivedTransform := ""
		if override {
			derivedTransform = ` gradientTransform="scale(1.5)"`
		}
		gradientDefs := `<linearGradient id="base-gradient" gradientUnits="userSpaceOnUse"
			x1="0%" y1="0%" x2="100%" y2="0%" gradientTransform="translate(2 0)">
			<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
		</linearGradient>
		<linearGradient id="middle-gradient" href="#base-gradient"/>
		<linearGradient id="derived-gradient" href="#middle-gradient"` + derivedTransform + `/>`
		outerDefs := ""
		if external {
			outerDefs = "<defs>" + gradientDefs + `<symbol id="deep-symbol" viewBox="0 0 24 12">
				<svg x="1" y="1" width="10" height="10" viewBox="0 0 20 10" preserveAspectRatio="xMidYMid meet">
					<svg x="1" y="0" width="8" height="6" viewBox="0 0 16 12" preserveAspectRatio="xMaxYMax slice">
						<rect width="16" height="12" fill="url(#derived-gradient)"/>
					</svg>
				</svg>
			</symbol></defs>`
		} else {
			outerDefs = `<defs><symbol id="deep-symbol" viewBox="0 0 24 12">
				<svg x="1" y="1" width="10" height="10" viewBox="0 0 20 10" preserveAspectRatio="xMidYMid meet">
					<svg x="1" y="0" width="8" height="6" viewBox="0 0 16 12" preserveAspectRatio="xMaxYMax slice">
						<defs>` + gradientDefs + `</defs>
						<rect width="16" height="12" fill="url(#derived-gradient)"/>
					</svg>
				</svg>
			</symbol></defs>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">` +
			outerDefs + `<use href="#deep-symbol" x="1" y="0" width="14" height="12"/></svg>`)
		img, err := Render(src, Options{Width: 16, Height: 12})
		if err != nil {
			t.Fatalf("Render(external Gradient=%t, override=%t): %v", external, override, err)
		}
		return img
	}

	for _, override := range []bool{false, true} {
		external := render(true, override)
		local := render(false, override)
		if !bytes.Equal(external.Pix, local.Pix) {
			t.Fatalf("external multi-level Gradient href chain (override=%t) differs from equivalent innermost-viewport definition", override)
		}
	}
}


// L762: sibling nested SVG viewports must rebuild external Gradient percentage
// coordinates independently rather than leaking one sibling's viewport scope.
func TestUseExternalGradientScopesAreIsolatedAcrossSiblingViewports(t *testing.T) {
	render := func(external bool) *image.RGBA {
		gradient := `<linearGradient id="sibling-gradient" gradientUnits="userSpaceOnUse" x1="0%" y1="0%" x2="100%" y2="0%">
			<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>
		</linearGradient>`
		defs := ""
		if external {
			defs = "<defs>" + gradient + `<symbol id="sibling-symbol" viewBox="0 0 20 8">
				<svg x="0" y="0" width="6" height="8" viewBox="0 0 6 8" preserveAspectRatio="none">
					<rect width="6" height="8" fill="url(#sibling-gradient)"/>
				</svg>
				<svg x="8" y="0" width="12" height="8" viewBox="0 0 12 8" preserveAspectRatio="none">
					<rect width="12" height="8" fill="url(#sibling-gradient)"/>
				</svg>
			</symbol></defs>`
		} else {
			firstGradient := strings.Replace(gradient, "sibling-gradient", "first-gradient", 1)
			secondGradient := strings.Replace(gradient, "sibling-gradient", "second-gradient", 1)
			defs = `<defs><symbol id="sibling-symbol" viewBox="0 0 20 8">
				<svg x="0" y="0" width="6" height="8" viewBox="0 0 6 8" preserveAspectRatio="none">
					<defs>` + firstGradient + `</defs><rect width="6" height="8" fill="url(#first-gradient)"/>
				</svg>
				<svg x="8" y="0" width="12" height="8" viewBox="0 0 12 8" preserveAspectRatio="none">
					<defs>` + secondGradient + `</defs><rect width="12" height="8" fill="url(#second-gradient)"/>
				</svg>
			</symbol></defs>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="8">` +
			defs + `<use href="#sibling-symbol" width="20" height="8"/></svg>`)
		img, err := Render(src, Options{Width: 20, Height: 8})
		if err != nil {
			t.Fatalf("Render(sibling external Gradient=%t): %v", external, err)
		}
		return img
	}

	external := render(true)
	local := render(false)
	if !bytes.Equal(external.Pix, local.Pix) {
		t.Fatal("external Gradient viewport scope leaked between sibling nested SVG elements")
	}
}

// L772: a symbol without its own viewBox inherits the use-instance viewport.
// Percentage dimensions on a nested SVG inside that symbol must resolve
// against the instantiated viewport, including one-axis use overrides.
func TestUseSymbolWithoutViewBoxResolvesNestedSVGPercentagesFromInstanceViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<defs>
			<symbol id="percentage-symbol">
				<svg x="0" y="0" width="50%" height="50%" preserveAspectRatio="none">
					<rect width="100%" height="100%" fill="red"/>
				</svg>
			</symbol>
		</defs>
		<use href="#percentage-symbol" x="10" y="10" width="40" height="20"/>
		<use href="#percentage-symbol" x="80" y="10" width="80"/>
		<use href="#percentage-symbol" x="150" y="10" height="20"/>
	</svg>`)
	img, err := Render(src, Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(symbol without viewBox and nested percentage viewport): %v", err)
	}

	// Both dimensions overridden: the symbol viewport is 40x20, so its
	// percentage-sized nested SVG paints a 20x10 rectangle.
	for _, point := range [][2]int{{10, 10}, {29, 19}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != (color.NRGBA{R: 255, A: 255}) {
			t.Errorf("two-axis override pixel (%d,%d) = %#v, want opaque red", point[0], point[1], got)
		}
	}
	if got := img.RGBAAt(30, 19); got != (color.RGBA{}) {
		t.Errorf("two-axis override right boundary = %#v, want transparent", got)
	}

	// Width-only override: the symbol's omitted height uses the containing
	// viewport's 100% default. The nested SVG therefore measures 40x50.
	for _, point := range [][2]int{{80, 10}, {119, 59}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != (color.NRGBA{R: 255, A: 255}) {
			t.Errorf("width-only override pixel (%d,%d) = %#v, want opaque red", point[0], point[1], got)
		}
	}
	if got := img.RGBAAt(120, 59); got != (color.RGBA{}) {
		t.Errorf("width-only override right boundary = %#v, want transparent", got)
	}

	// Height-only override: the omitted symbol width uses the containing
	// viewport's 100% default. The nested SVG therefore measures 100x10.
	for _, point := range [][2]int{{150, 10}, {199, 19}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != (color.NRGBA{R: 255, A: 255}) {
			t.Errorf("height-only override pixel (%d,%d) = %#v, want opaque red", point[0], point[1], got)
		}
	}
	if got := img.RGBAAt(150, 20); got != (color.RGBA{}) {
		t.Errorf("height-only override bottom boundary = %#v, want transparent", got)
	}
}

// L773: omitted symbol viewport dimensions and explicit 100% dimensions are
// equivalent. A following nested SVG must still resolve percentages against
// the root viewport after the use instance has finished rendering.
func TestUseSymbolDefaultViewportMatchesExplicitPercentAndRestoresSibling(t *testing.T) {
	render := func(useDimensions string) *image.RGBA {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
			<defs>
				<symbol id="default-viewport-symbol">
					<svg x="0" y="0" width="50%" height="50%" preserveAspectRatio="none">
						<rect width="100%" height="100%" fill="red"/>
					</svg>
				</symbol>
			</defs>
			<use href="#default-viewport-symbol" x="0" y="0" ` + useDimensions + `/>
			<svg x="150" y="70" width="25%" height="20%" viewBox="0 0 50 20" preserveAspectRatio="none">
				<rect width="100%" height="100%" fill="lime"/>
			</svg>
		</svg>`)
		img, err := Render(src, Options{Width: 200, Height: 100})
		if err != nil {
			t.Fatalf("Render(use dimensions %q): %v", useDimensions, err)
		}
		return img
	}

	implicit := render("")
	explicit := render(`width="100%" height="100%"`)
	if !bytes.Equal(implicit.Pix, explicit.Pix) {
		t.Fatal("symbol with omitted use width/height differs from explicit 100% viewport dimensions")
	}

	// The symbol's nested 50%-by-50% SVG is based on a 200x100 instance
	// viewport and therefore paints 100x50 pixels.
	for _, point := range [][2]int{{0, 0}, {99, 49}} {
		if got := color.NRGBAModel.Convert(implicit.At(point[0], point[1])).(color.NRGBA); got != (color.NRGBA{R: 255, A: 255}) {
			t.Errorf("symbol default viewport pixel (%d,%d) = %#v, want opaque red", point[0], point[1], got)
		}
	}
	if got := implicit.RGBAAt(100, 49); got != (color.RGBA{}) {
		t.Errorf("symbol default viewport right boundary = %#v, want transparent", got)
	}

	// The later sibling's 25% x 20% viewport remains rooted at 200x100,
	// despite the symbol instance and its nested SVG establishing their own
	// viewport scopes.
	for _, point := range [][2]int{{150, 70}, {199, 89}} {
		if got := color.NRGBAModel.Convert(implicit.At(point[0], point[1])).(color.NRGBA); got != (color.NRGBA{R: 0, G: 255, A: 255}) {
			t.Errorf("sibling root viewport pixel (%d,%d) = %#v, want opaque lime", point[0], point[1], got)
		}
	}
	if got := implicit.RGBAAt(150, 90); got != (color.RGBA{}) {
		t.Errorf("sibling root viewport bottom boundary = %#v, want transparent", got)
	}
}

// L774: a zero width or height on a symbol instance produces an empty
// instance viewport. It must not suppress or contaminate later siblings.
func TestUseSymbolZeroViewportDimensionDoesNotPaintAndRestoresSibling(t *testing.T) {
	cases := []struct {
		name       string
		dimensions string
	}{
		{name: "zero-width", dimensions: `width="0" height="20"`},
		{name: "zero-height", dimensions: `width="40" height="0"`},
		{name: "both-zero", dimensions: `width="0" height="0"`},
	}

	render := func(use string) *image.RGBA {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
			<defs><symbol id="zero-viewport-symbol" viewBox="0 0 40 20">
				<rect width="40" height="20" fill="red"/>
			</symbol></defs>
			` + use + `
			<svg x="60" y="40" width="40%" height="33.333333%" viewBox="0 0 40 20" preserveAspectRatio="none">
				<rect width="40" height="20" fill="lime"/>
			</svg>
		</svg>`)
		img, err := Render(src, Options{Width: 100, Height: 60})
		if err != nil {
			t.Fatalf("Render(use %q): %v", use, err)
		}
		return img
	}

	baseline := render("")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			img := render(`<use href="#zero-viewport-symbol" x="5" y="5" ` + tc.dimensions + `/>`)
			if !bytes.Equal(img.Pix, baseline.Pix) {
				t.Fatal("zero-sized symbol instance changed pixels; expected it to paint nothing and leave sibling output unchanged")
			}
			for _, point := range [][2]int{{5, 5}, {20, 15}, {59, 39}} {
				if got := img.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
					t.Errorf("zero-sized use pixel (%d,%d) = %#v, want transparent", point[0], point[1], got)
				}
			}
			for _, point := range [][2]int{{60, 40}, {99, 59}} {
				if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != (color.NRGBA{R: 0, G: 255, A: 255}) {
					t.Errorf("following sibling pixel (%d,%d) = %#v, want opaque lime", point[0], point[1], got)
				}
			}
		})
	}
}

// L775: negative use viewport dimensions are invalid and are ignored;
// CSS geometry properties do not override use XML geometry attributes.


func TestUseSymbolNegativeDimensionsAndCSSGeometryCascade(t *testing.T) {
 render := func(attrs string) *image.RGBA {
  src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
   <defs><symbol id="cascade-symbol" viewBox="0 0 100 60"><rect width="100" height="60" fill="red"/></symbol></defs>
   `+attrs+`
  </svg>`)
  img,err:=Render(src,Options{Width:100,Height:60});if err!=nil{t.Fatalf("Render(%q): %v",attrs,err)};return img
 }
 cases:=[]struct{name,got,want string}{
  {"negative-width",`<use href="#cascade-symbol" width="-10" height="20"/>`,`<use href="#cascade-symbol" height="20"/>`},
  {"negative-height",`<use href="#cascade-symbol" width="40" height="-10"/>`,`<use href="#cascade-symbol" width="40"/>`},
  {"both-negative",`<use href="#cascade-symbol" width="-10" height="-20"/>`,`<use href="#cascade-symbol"/>`},
 }
 for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){if got,want:=render(tc.got),render(tc.want);!bytes.Equal(got.Pix,want.Pix){t.Fatal("negative dimension was not ignored independently")}})}
 // SVG 2 does not make width/height CSS properties applicable to <use>.
 css:=render(`<use href="#cascade-symbol" width="20" height="20" style="width:40px;height:30px"/>`)
 xml:=render(`<use href="#cascade-symbol" width="20" height="20"/>`)
 if !bytes.Equal(css.Pix,xml.Pix){t.Fatal("CSS width/height unexpectedly changed use XML geometry")}
 negativeCSS:=render(`<use href="#cascade-symbol" width="40" height="20" style="width:-10px;height:-10px"/>`)
 xml40x20:=render(`<use href="#cascade-symbol" width="40" height="20"/>`)
 if !bytes.Equal(negativeCSS.Pix,xml40x20.Pix){t.Fatal("CSS width/height unexpectedly affected use geometry")}
 cssPosition:=render(`<use href="#cascade-symbol" x="20" y="10" width="20" height="20" style="x:40px;y:30px"/>`)
 xmlPosition:=render(`<use href="#cascade-symbol" x="20" y="10" width="20" height="20"/>`)
 if !bytes.Equal(cssPosition.Pix,xmlPosition.Pix){t.Fatal("CSS x/y unexpectedly changed use XML geometry")}
 variablePosition:=render(`<use href="#cascade-symbol" x="20" y="10" width="20" height="20" style="--instance-x:40px;--instance-y:30px;x:var(--instance-x);y:var(--instance-y)"/>`)
 if !bytes.Equal(variablePosition.Pix,xmlPosition.Pix){t.Fatal("custom properties in CSS x/y unexpectedly changed use geometry")}
}
func TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions(t *testing.T) {
 render:=func(style,use string)*image.RGBA{
  src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60"><style>`+style+`</style>
   <defs><symbol id="stylesheet-symbol" viewBox="0 0 100 60"><rect width="100" height="60" fill="red"/></symbol>
   <symbol id="symbol-with-size" class="symbol-sized" width="40" height="30" viewBox="0 0 100 60"><rect width="100" height="60" fill="red"/></symbol></defs>`+use+`</svg>`)
  img,err:=Render(src,Options{Width:100,Height:60});if err!=nil{t.Fatalf("Render(): %v",err)};return img
 }
 stylesheet:=render(`.sized { width:40px;height:30px } #target { width:50px }`,
  `<use id="target" class="sized" href="#stylesheet-symbol" width="20" height="20"/>`)
 xml:=render("",`<use href="#stylesheet-symbol" width="20" height="20"/>`)
 if !bytes.Equal(stylesheet.Pix,xml.Pix){t.Fatal("stylesheet width/height must be ignored on use")}
 vars:=render(`.sized { width:var(--instance-width);height:var(--instance-height) }`,
  `<use class="sized" href="#stylesheet-symbol" width="20" height="20" style="--instance-width:40px;--instance-height:30px"/>`)
 if !bytes.Equal(vars.Pix,xml.Pix){t.Fatal("custom properties in CSS width/height must not resize use")}
 symbolCSS:=render(`.symbol-sized { width:10px;height:10px }`,
  `<use href="#symbol-with-size"/>`)
 symbolXML:=render("",`<use href="#symbol-with-size"/>`)
 if !bytes.Equal(symbolCSS.Pix,symbolXML.Pix){t.Fatal("CSS width/height unexpectedly changed symbol XML viewport attributes")}
}

func TestUseReferencedSVGStylesheetDimensionsAndViewportClipping(t *testing.T) {
 render:=func(style,use string)*image.RGBA{
  src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60"><style>`+style+`</style>
   <defs><svg id="referenced-svg" viewBox="0 0 100 60" preserveAspectRatio="none" overflow="hidden"><rect width="100" height="60" fill="red"/></svg></defs>`+use+`</svg>`)
  img,err:=Render(src,Options{Width:100,Height:60});if err!=nil{t.Fatalf("Render(): %v",err)};return img
 }
 got:=render(`.use-size { width:var(--instance-width);height:var(--instance-height) }`,
  `<use class="use-size" href="#referenced-svg" x="10" y="10" width="20" height="20" style="--instance-width:40px;--instance-height:30px"/>`)
 want:=render("",`<use href="#referenced-svg" x="10" y="10" width="20" height="20"/>`)
 if !bytes.Equal(got.Pix,want.Pix){t.Fatal("CSS width/height unexpectedly changed referenced SVG use viewport")}
 for _,p:=range [][2]int{{10,10},{29,29}}{v:=got.RGBAAt(p[0],p[1]);if v.R<240||v.G>10||v.B>10||v.A<240{t.Errorf("inside viewport %v = %#v",p,v)}}
 for _,p:=range [][2]int{{30,29},{29,30},{30,30},{9,10}}{if v:=got.RGBAAt(p[0],p[1]);v.A!=0{t.Errorf("outside viewport %v = %#v",p,v)}}
}

func TestUseReferencedSVGStylesheetDimensionsMatchGeometryBounds(t *testing.T) {
 parseCase:=func(width,height string)(*svgNode,map[string]*svgNode){
  src:=`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
   <style>.use-size { width:var(--instance-width);height:var(--instance-height) }</style>
   <defs><svg id="bounds-target" viewBox="0 0 100 60" preserveAspectRatio="none" overflow="hidden"><rect x="-10" y="-10" width="120" height="80" fill="red"/></svg></defs>
   <use class="use-size" href="#bounds-target" x="10" y="10" width="20" height="20" style="--instance-width:`+width+`;--instance-height:`+height+`"/>
  </svg>`
  root,err:=parseSVG(strings.NewReader(src));if err!=nil{t.Fatalf("parseSVG(): %v",err)}
  return root.children[2],map[string]*svgNode{"bounds-target":root.children[1].children[0]}
 }
 for _,tc:=range []struct{name,width,height string}{{"larger-css","40px","30px"},{"zero-css","0px","30px"}}{
  t.Run(tc.name,func(t *testing.T){
   use,ids:=parseCase(tc.width,tc.height)
   b,err:=nodeGeometryBoundsForUseInstance(use,ids,make(map[string]bool),100,60,16,16,nil);if err!=nil{t.Fatalf("bounds: %v",err)}
   if !b.valid||b.minX!=10||b.minY!=10||b.maxX!=30||b.maxY!=30{
    width,height:=nestedSVGViewportSizeInParent(ids["bounds-target"],100,60,16,16)
    t.Logf("use sizing: attrs=(%q,%q) resolved use=(%q,%q) css width/height=(%q,%q) target viewport=(%g,%g)",
     use.attrs["width"],use.attrs["height"],svgUseViewportDimensionAttribute(use,"width"),svgUseViewportDimensionAttribute(use,"height"),
     func()string{v,_:=styleProperty(use,"width");return v}(),func()string{v,_:=styleProperty(use,"height");return v}(),width,height)
    t.Fatalf("CSS dimensions changed use bounds: %#v; use attrs width=%q height=%q resolved XML width=%q height=%q cascade width=%q height=%q; target attrs width=%q height=%q parent=%v overflowClip=%v",
     b,use.attrs["width"],use.attrs["height"],svgUseViewportDimensionAttribute(use,"width"),svgUseViewportDimensionAttribute(use,"height"),
     func()string{v,_:=styleProperty(use,"width");return v}(),func()string{v,_:=styleProperty(use,"height");return v}(),
     ids["bounds-target"].attrs["width"],ids["bounds-target"].attrs["height"],ids["bounds-target"].parent!=nil,nestedSVGViewportClipsOverflow(ids["bounds-target"]))
   }
  })
 }
 img,err:=Render([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
  <style>.use-size { width:var(--instance-width);height:var(--instance-height) }</style>
  <defs><svg id="bounds-target" viewBox="0 0 100 60" preserveAspectRatio="none" overflow="hidden"><rect x="-10" y="-10" width="120" height="80" fill="red"/></svg></defs>
  <use class="use-size" href="#bounds-target" x="10" y="10" width="20" height="20" style="--instance-width:40px;--instance-height:30px"/>
 </svg>`),Options{Width:100,Height:60})
 if err!=nil{t.Fatalf("Render(): %v",err)}
 for _,p:=range [][2]int{{10,10},{29,29}}{if v:=img.RGBAAt(p[0],p[1]);v.R<240||v.A<240{t.Errorf("inside %v = %#v",p,v)}}
 for _,p:=range [][2]int{{9,10},{30,29},{29,30},{30,30}}{if v:=img.RGBAAt(p[0],p[1]);v.A!=0{t.Errorf("outside %v = %#v",p,v)}}
}
func TestUseReferencedSVGPercentageDimensionsMatchGeometryBounds(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
		<defs><svg id="percentage-target" viewBox="0 0 100 60" overflow="hidden">
			<rect width="100" height="60" fill="red"/>
		</svg></defs>
		<use href="#percentage-target" x="10" y="10" width="50%" height="50%"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parseSVG(): %v", err)
	}
	if len(root.children) != 2 || root.children[0].name != "defs" || len(root.children[0].children) != 1 || root.children[1].name != "use" {
		t.Fatalf("unexpected percentage-use document structure: %#v", root.children)
	}
	target := root.children[0].children[0]
	use := root.children[1]
	ids := map[string]*svgNode{"percentage-target": target}
	bounds, err := nodeGeometryBoundsForUseInstance(use, ids, make(map[string]bool), 100, 60, 16, 16, nil)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsForUseInstance(): %v", err)
	}
	if !bounds.valid || bounds.minX != 10 || bounds.minY != 10 || bounds.maxX != 60 || bounds.maxY != 40 {
		t.Fatalf("50%% use viewport bounds = %#v, want [10,10]-[60,40]", bounds)
	}

	got, err := Render([]byte(src), Options{Width: 100, Height: 60})
	if err != nil {
		t.Fatalf("Render(percentage dimensions): %v", err)
	}
	want, err := Render([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
		<defs><svg id="percentage-target" viewBox="0 0 100 60" overflow="hidden">
			<rect width="100" height="60" fill="red"/>
		</svg></defs>
		<use href="#percentage-target" x="10" y="10" width="50" height="30"/>
	</svg>`), Options{Width: 100, Height: 60})
	if err != nil {
		t.Fatalf("Render(explicit dimensions): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("percentage use dimensions differ from equivalent explicit parent-viewport dimensions")
	}
}

// L780: font-relative use viewport overrides use the computed font metrics.
func TestUseReferencedSVGFontRelativeDimensionsMatchGeometryBounds(t *testing.T) {
	for _, tc := range []struct {
		name, width, height string
		fontSize, rootFontSize float64
		wantWidth, wantHeight float64
	}{
		{name: "em-and-rem", width: "2em", height: "3rem", fontSize: 20, rootFontSize: 10, wantWidth: 40, wantHeight: 30},
		{name: "rem-and-em", width: "4rem", height: "1.5em", fontSize: 20, rootFontSize: 10, wantWidth: 40, wantHeight: 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
				<defs><svg id="font-target" viewBox="0 0 100 60" overflow="hidden">
					<rect width="100" height="60" fill="red"/>
				</svg></defs>
				<use href="#font-target" x="10" y="10" width="` + tc.width + `" height="` + tc.height + `"/>
			</svg>`
			root, err := parseSVG(strings.NewReader(src))
			if err != nil {
				t.Fatalf("parseSVG(): %v", err)
			}
			if len(root.children) != 2 || root.children[0].name != "defs" ||
				len(root.children[0].children) != 1 || root.children[1].name != "use" {
				t.Fatalf("unexpected font-relative use document structure: %#v", root.children)
			}
			target := root.children[0].children[0]
			use := root.children[1]
			bounds, err := nodeGeometryBoundsForUseInstance(use,
				map[string]*svgNode{"font-target": target}, make(map[string]bool),
				100, 60, tc.fontSize, tc.rootFontSize, nil)
			if err != nil {
				t.Fatalf("nodeGeometryBoundsForUseInstance(): %v", err)
			}
			if !bounds.valid || bounds.minX != 10 || bounds.minY != 10 ||
				bounds.maxX != 10+tc.wantWidth || bounds.maxY != 10+tc.wantHeight {
				t.Fatalf("font-relative use bounds = %#v, want [10,10]-[%g,%g]",
					bounds, 10+tc.wantWidth, 10+tc.wantHeight)
			}
		})
	}
}


// L781: nested Use percentage dimensions are resolved against each active
// containing SVG viewport, not the root viewport or a previous instance.
func TestNestedUsePercentageDimensionsFollowContainingViewport(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<defs><svg id="nested-percentage-target" viewBox="0 0 100 50" overflow="hidden">
			<rect width="100" height="50" fill="red"/>
		</svg></defs>
		<svg x="10" y="10" width="80" height="40" viewBox="0 0 80 40" preserveAspectRatio="none">
			<use href="#nested-percentage-target" x="5" y="5" width="50%" height="50%"/>
		</svg>
		<use href="#nested-percentage-target" x="110" y="10" width="50%" height="50%"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parseSVG(): %v", err)
	}
	target := root.children[0].children[0]
	nestedUse := root.children[1].children[0]
	rootUse := root.children[2]
	ids := map[string]*svgNode{"nested-percentage-target": target}

	for _, tc := range []struct {
		name string
		use *svgNode
		viewportWidth, viewportHeight float64
		minX, minY, maxX, maxY float64
	}{
		{name: "nested-viewport", use: nestedUse, viewportWidth: 80, viewportHeight: 40, minX: 5, minY: 5, maxX: 45, maxY: 25},
		{name: "root-viewport", use: rootUse, viewportWidth: 200, viewportHeight: 100, minX: 110, minY: 10, maxX: 210, maxY: 60},
	} {
		t.Run(tc.name+"-bounds", func(t *testing.T) {
			bounds, err := nodeGeometryBoundsForUseInstance(tc.use, ids, make(map[string]bool),
				tc.viewportWidth, tc.viewportHeight, 16, 16, nil)
			if err != nil {
				t.Fatalf("nodeGeometryBoundsForUseInstance(): %v", err)
			}
			if !bounds.valid || bounds.minX != tc.minX || bounds.minY != tc.minY ||
				bounds.maxX != tc.maxX || bounds.maxY != tc.maxY {
				t.Fatalf("use bounds = %#v, want [%g,%g]-[%g,%g]",
					bounds, tc.minX, tc.minY, tc.maxX, tc.maxY)
			}
		})
	}

	got, err := Render([]byte(src), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(percentage dimensions): %v", err)
	}
	explicit := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<defs><svg id="nested-percentage-target" viewBox="0 0 100 50" overflow="hidden">
			<rect width="100" height="50" fill="red"/>
		</svg></defs>
		<svg x="10" y="10" width="80" height="40" viewBox="0 0 80 40" preserveAspectRatio="none">
			<use href="#nested-percentage-target" x="5" y="5" width="40" height="20"/>
		</svg>
		<use href="#nested-percentage-target" x="110" y="10" width="100" height="50"/>
	</svg>`
	want, err := Render([]byte(explicit), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(explicit dimensions): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("nested and root Use percentage dimensions differ from their explicit containing-viewport equivalents")
	}
}


// L782: percentage dimensions on a nested Use resolve against the referenced
// SVG's viewBox viewport, consistently across differently sized outer instances.
func TestNestedUseChainPercentageDimensionsUseReferencedSVGViewport(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<defs>
			<svg id="inner-chain-target" viewBox="0 0 100 50" overflow="hidden">
				<rect width="100" height="50" fill="red"/>
			</svg>
			<svg id="outer-chain-target" viewBox="0 0 100 50" overflow="hidden">
				<use href="#inner-chain-target" x="10" y="5" width="50%" height="50%"/>
			</svg>
		</defs>
		<use href="#outer-chain-target" x="10" y="10" width="40" height="20"/>
		<use href="#outer-chain-target" x="100" y="10" width="100" height="50"/>
	</svg>`
	got, err := Render([]byte(src), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(nested Use percentage dimensions): %v", err)
	}

	explicit := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<defs>
			<svg id="inner-chain-target" viewBox="0 0 100 50" overflow="hidden">
				<rect width="100" height="50" fill="red"/>
			</svg>
			<svg id="outer-chain-target" viewBox="0 0 100 50" overflow="hidden">
				<use href="#inner-chain-target" x="10" y="5" width="50" height="25"/>
			</svg>
		</defs>
		<use href="#outer-chain-target" x="10" y="10" width="40" height="20"/>
		<use href="#outer-chain-target" x="100" y="10" width="100" height="50"/>
	</svg>`
	want, err := Render([]byte(explicit), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(explicit nested Use dimensions): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("nested Use percentage dimensions changed with the outer instance's physical viewport instead of its referenced SVG viewBox")
	}
}


// L783: three-level Use chains retain each referenced SVG's percentage viewport,
// and returning from a nested Use branch restores the outer referenced viewport
// for a following sibling Use.
func TestThreeLevelUseChainRestoresReferencedViewportForSibling(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<defs>
			<svg id="chain-inner" viewBox="0 0 100 50" overflow="hidden">
				<rect width="100" height="50" fill="red"/>
			</svg>
			<svg id="chain-middle" viewBox="0 0 100 50" overflow="hidden">
				<use href="#chain-inner" x="10" y="5" width="50%" height="50%"/>
			</svg>
			<svg id="chain-outer" viewBox="0 0 100 50" overflow="hidden">
				<use href="#chain-middle" width="100%" height="100%"/>
				<use href="#chain-inner" x="50" width="50%" height="100%"/>
			</svg>
		</defs>
		<use href="#chain-outer" x="10" y="10" width="40" height="20"/>
		<use href="#chain-outer" x="100" y="10" width="100" height="50"/>
	</svg>`
	got, err := Render([]byte(src), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(three-level Use chain): %v", err)
	}

	explicit := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<defs>
			<svg id="chain-inner" viewBox="0 0 100 50" overflow="hidden">
				<rect width="100" height="50" fill="red"/>
			</svg>
			<svg id="chain-middle" viewBox="0 0 100 50" overflow="hidden">
				<use href="#chain-inner" x="10" y="5" width="50" height="25"/>
			</svg>
			<svg id="chain-outer" viewBox="0 0 100 50" overflow="hidden">
				<use href="#chain-middle" width="100" height="50"/>
				<use href="#chain-inner" x="50" width="50" height="50"/>
			</svg>
		</defs>
		<use href="#chain-outer" x="10" y="10" width="40" height="20"/>
		<use href="#chain-outer" x="100" y="10" width="100" height="50"/>
	</svg>`
	want, err := Render([]byte(explicit), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(explicit three-level Use dimensions): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("three-level Use percentage dimensions or sibling viewport restoration differ from explicit referenced-viewBox dimensions")
	}
}


// L784: nested SVG viewports inside a three-level Use chain establish a local
// percentage basis, then restore the referenced parent viewport for siblings.
func TestThreeLevelUseChainNestedSVGViewportRestoresForSibling(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<defs>
			<svg id="nested-chain-inner" viewBox="0 0 100 50" overflow="hidden">
				<rect width="100" height="50" fill="red"/>
			</svg>
			<svg id="nested-chain-middle" viewBox="0 0 100 50" overflow="hidden">
				<svg x="10" y="5" width="80" height="40" viewBox="0 0 80 40" preserveAspectRatio="none">
					<use href="#nested-chain-inner" x="5" y="5" width="50%" height="50%"/>
				</svg>
				<use href="#nested-chain-inner" x="50" width="50%" height="100%"/>
			</svg>
			<svg id="nested-chain-outer" viewBox="0 0 100 50" overflow="hidden">
				<use href="#nested-chain-middle" width="100%" height="100%"/>
			</svg>
		</defs>
		<use href="#nested-chain-outer" x="10" y="10" width="40" height="20"/>
		<use href="#nested-chain-outer" x="100" y="10" width="100" height="50"/>
	</svg>`
	got, err := Render([]byte(src), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(nested SVG in three-level Use chain): %v", err)
	}

	explicit := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<defs>
			<svg id="nested-chain-inner" viewBox="0 0 100 50" overflow="hidden">
				<rect width="100" height="50" fill="red"/>
			</svg>
			<svg id="nested-chain-middle" viewBox="0 0 100 50" overflow="hidden">
				<svg x="10" y="5" width="80" height="40" viewBox="0 0 80 40" preserveAspectRatio="none">
					<use href="#nested-chain-inner" x="5" y="5" width="40" height="20"/>
				</svg>
				<use href="#nested-chain-inner" x="50" width="50" height="50"/>
			</svg>
			<svg id="nested-chain-outer" viewBox="0 0 100 50" overflow="hidden">
				<use href="#nested-chain-middle" width="100" height="50"/>
			</svg>
		</defs>
		<use href="#nested-chain-outer" x="10" y="10" width="40" height="20"/>
		<use href="#nested-chain-outer" x="100" y="10" width="100" height="50"/>
	</svg>`
	want, err := Render([]byte(explicit), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(explicit nested SVG Use dimensions): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("nested SVG viewport percentages or sibling viewport restoration differ from explicit dimensions")
	}
}


// useRasterDifferenceSummary reports the first differing pixel and the
// complete mismatch extent. Use-chain equivalence tests intentionally compare
// transformed raster output, so this diagnostic helps distinguish an inner
// viewport placement error from a sibling viewport-state leak.
func useRasterDifferenceSummary(got, want *image.RGBA) string {
	if got == nil || want == nil {
		return fmt.Sprintf("nil raster: got=%v want=%v", got == nil, want == nil)
	}
	bounds := got.Bounds().Intersect(want.Bounds())
	count := 0
	minX, minY := bounds.Max.X, bounds.Max.Y
	maxX, maxY := bounds.Min.X, bounds.Min.Y
	firstX, firstY := 0, 0
	var firstGot, firstWant [4]byte
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			gi, wi := got.PixOffset(x, y), want.PixOffset(x, y)
			if got.Pix[gi] == want.Pix[wi] && got.Pix[gi+1] == want.Pix[wi+1] &&
				got.Pix[gi+2] == want.Pix[wi+2] && got.Pix[gi+3] == want.Pix[wi+3] {
				continue
			}
			if count == 0 {
				firstX, firstY = x, y
				copy(firstGot[:], got.Pix[gi:gi+4])
				copy(firstWant[:], want.Pix[wi:wi+4])
			}
			count++
			if x < minX { minX = x }
			if y < minY { minY = y }
			if x+1 > maxX { maxX = x+1 }
			if y+1 > maxY { maxY = y+1 }
		}
	}
	if count == 0 && got.Bounds() == want.Bounds() {
		return "no differing pixels"
	}
	return fmt.Sprintf("%d differing pixels; extent=[%d,%d)-[%d,%d); first=(%d,%d) got=%v want=%v; bounds got=%v want=%v",
		count, minX, minY, maxX, maxY, firstX, firstY, firstGot, firstWant, got.Bounds(), want.Bounds())
}

// L785: non-zero viewBox origins participate in percentage-position
// resolution inside a nested SVG viewport, while a following sibling Use
// resumes the middle referenced SVG's own non-zero viewBox coordinate basis.
func TestThreeLevelUseChainNonZeroNestedViewBoxOriginsRestoreForSibling(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<defs>
			<svg id="origin-chain-inner" viewBox="100 200 80 40" overflow="hidden">
				<rect x="100" y="200" width="80" height="40" fill="red"/>
			</svg>
			<svg id="origin-chain-middle" viewBox="20 30 100 50" overflow="hidden">
				<svg x="30%" y="20%" width="80%" height="80%"
					viewBox="100 200 80 40" preserveAspectRatio="none">
					<use href="#origin-chain-inner" x="50%" y="25%"
						width="50%" height="50%"/>
				</svg>
				<use href="#origin-chain-inner" x="50%" y="20%"
					width="40%" height="60%"/>
			</svg>
			<svg id="origin-chain-outer" viewBox="0 0 100 50" overflow="hidden">
				<use href="#origin-chain-middle" width="100%" height="100%"/>
			</svg>
		</defs>
		<use href="#origin-chain-outer" x="10" y="10" width="40" height="20"/>
		<use href="#origin-chain-outer" x="100" y="10" width="100" height="50"/>
	</svg>`
	got, err := Render([]byte(src), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(non-zero nested viewBox origins): %v", err)
	}

	explicit := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<defs>
			<svg id="origin-chain-inner" viewBox="100 200 80 40" overflow="hidden">
				<rect x="100" y="200" width="80" height="40" fill="red"/>
			</svg>
			<svg id="origin-chain-middle" viewBox="20 30 100 50" overflow="hidden">
				<svg x="30" y="10" width="80" height="40"
					viewBox="100 200 80 40" preserveAspectRatio="none">
					<use href="#origin-chain-inner" x="40" y="10"
						width="40" height="20"/>
				</svg>
				<use href="#origin-chain-inner" x="50" y="10"
					width="40" height="30"/>
			</svg>
			<svg id="origin-chain-outer" viewBox="0 0 100 50" overflow="hidden">
				<use href="#origin-chain-middle" width="100" height="50"/>
			</svg>
		</defs>
		<use href="#origin-chain-outer" x="10" y="10" width="40" height="20"/>
		<use href="#origin-chain-outer" x="100" y="10" width="100" height="50"/>
	</svg>`
	want, err := Render([]byte(explicit), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(explicit non-zero-origin dimensions): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		// Isolate each outer instance before changing shared viewport state.
		// A failure in only one half distinguishes nested percentage resolution
		// from state leaking across the sibling boundary.
		cases := []struct {
			name string
			percentageSource string
			explicitSource string
		}{
			{
				name: "first outer instance",
				percentageSource: strings.Replace(src, `<use href="#origin-chain-outer" x="100" y="10" width="100" height="50"/>`, "", 1),
				explicitSource: strings.Replace(explicit, `<use href="#origin-chain-outer" x="100" y="10" width="100" height="50"/>`, "", 1),
			},
			{
				name: "second outer instance",
				percentageSource: strings.Replace(src, `<use href="#origin-chain-outer" x="10" y="10" width="40" height="20"/>`, "", 1),
				explicitSource: strings.Replace(explicit, `<use href="#origin-chain-outer" x="10" y="10" width="40" height="20"/>`, "", 1),
			},
		}
		for _, tc := range cases {
			gotPart, gotErr := Render([]byte(tc.percentageSource), Options{Width: 200, Height: 100})
			wantPart, wantErr := Render([]byte(tc.explicitSource), Options{Width: 200, Height: 100})
			if gotErr != nil || wantErr != nil {
				t.Errorf("%s diagnostic render errors: percentage=%v explicit=%v", tc.name, gotErr, wantErr)
				continue
			}
			if !bytes.Equal(gotPart.Pix, wantPart.Pix) {
				t.Errorf("%s mismatch: %s", tc.name, useRasterDifferenceSummary(gotPart, wantPart))
			} else {
				t.Logf("%s matches independently", tc.name)
			}
		}
		t.Fatalf("percentage positions/dimensions with non-zero nested viewBox origins or sibling viewport restoration differ from explicit coordinates: %s", useRasterDifferenceSummary(got, want))
	}
}


// L786: nested-origin percentage resolution remains stable when the complete
// three-level Use chain is composed with non-uniform scale, rotation, and skew.
func TestThreeLevelUseChainNonZeroOriginsUnderAffineTransforms(t *testing.T) {
	render := func(nestedViewport, nestedUse, siblingUse string) *image.RGBA {
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="220" height="120">
			<defs>
				<svg id="affine-origin-inner" viewBox="100 200 80 40" overflow="hidden">
					<rect x="100" y="200" width="80" height="40" fill="red"/>
				</svg>
				<svg id="affine-origin-middle" viewBox="20 30 100 50" overflow="hidden">
					<svg ` + nestedViewport + ` viewBox="100 200 80 40" preserveAspectRatio="none">
						<use href="#affine-origin-inner" ` + nestedUse + `/>
					</svg>
					<use href="#affine-origin-inner" ` + siblingUse + `/>
				</svg>
				<svg id="affine-origin-outer" viewBox="0 0 100 50" overflow="hidden">
					<use href="#affine-origin-middle" width="100%" height="100%"/>
				</svg>
			</defs>
			<g transform="translate(7 3) rotate(7 100 50) scale(1.2 0.8) skewX(5)">
				<use href="#affine-origin-outer" x="10" y="10" width="40" height="20"/>
				<use href="#affine-origin-outer" x="100" y="10" width="100" height="50"/>
			</g>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 220, Height: 120})
		if err != nil {
			t.Fatalf("Render(affine nested-origin Use chain): %v", err)
		}
		return img
	}

	got := render(
		`x="30%" y="20%" width="80%" height="80%"`,
		`x="50%" y="25%" width="50%" height="50%"`,
		`x="50%" y="20%" width="40%" height="60%"`,
	)
	want := render(
		`x="30" y="10" width="80" height="40"`,
		`x="40" y="10" width="40" height="20"`,
		`x="50" y="10" width="40" height="30"`,
	)
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatalf("non-zero-origin nested viewport percentages differ from explicit coordinates under composed non-uniform scale, rotation, and skew: %s", useRasterDifferenceSummary(got, want))
	}
}


// L790: CSS width/height declarations on the outer use are ignored; its XML
// viewport dimensions still agree between geometry bounds and raster output.

func TestUseCSSDimensionsDoNotOverrideNestedUseViewport(t *testing.T) {
 src:=`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="60">
  <style>.instance { width:var(--instance-width);height:var(--instance-height) }</style>
  <defs>
   <svg id="variable-inner" viewBox="100 200 80 40" overflow="hidden"><rect x="100" y="200" width="80" height="40" fill="red"/></svg>
   <svg id="variable-outer" viewBox="0 0 100 50" overflow="hidden"><use href="#variable-inner" x="10%" y="10%" width="50%" height="50%"/></svg>
  </defs>
  <use class="instance" href="#variable-outer" x="10" y="10" width="40" height="20" style="--instance-width:70px;--instance-height:40px"/>
 </svg>`
 root,err:=parseSVG(strings.NewReader(src));if err!=nil{t.Fatalf("parseSVG(): %v",err)}
 ids:=map[string]*svgNode{"variable-inner":root.children[1].children[0],"variable-outer":root.children[1].children[1]}
 b,err:=nodeGeometryBoundsForUseInstance(root.children[2],ids,make(map[string]bool),120,60,16,16,nil);if err!=nil{t.Fatalf("bounds: %v",err)}
 if !b.valid||b.minX!=10||b.minY!=10||b.maxX!=50||b.maxY!=30{t.Fatalf("use bounds = %#v, want [10,10]-[50,30]",b)}
 got,err:=Render([]byte(src),Options{Width:120,Height:60});if err!=nil{t.Fatalf("Render(): %v",err)}
 explicit:=strings.Replace(src,`class="instance" `,"",1)
 explicit=strings.Replace(explicit,` style="--instance-width:70px;--instance-height:40px"`,"",1)
 want,err:=Render([]byte(explicit),Options{Width:120,Height:60});if err!=nil{t.Fatalf("Render(explicit): %v",err)}
 if !bytes.Equal(got.Pix,want.Pix){t.Fatal("CSS width/height declarations changed explicit use XML viewport dimensions")}
}

func TestUseCSSDimensionsDoNotOverrideFractionalNestedUseViewport(t *testing.T) {
 variable:=`<svg xmlns="http://www.w3.org/2000/svg" width="180" height="90">
  <style>.fractional-instance { width:var(--instance-width);height:var(--instance-height) }</style>
  <defs>
   <svg id="fractional-inner" viewBox="100 200 80 40" overflow="hidden"><rect x="100" y="200" width="80" height="40" fill="red"/></svg>
   <svg id="fractional-outer" viewBox="0 0 100 50" overflow="hidden"><use href="#fractional-inner" x="25%" y="25%" width="50%" height="50%"/></svg>
  </defs>
  <g transform="translate(7.25 3.5) rotate(4 80 40) scale(1.1 0.9)">
   <use class="fractional-instance" href="#fractional-outer" x="10" y="10" width="39.5" height="19.25" style="--instance-width:80px;--instance-height:40px"/>
  </g></svg>`
 explicit:=`<svg xmlns="http://www.w3.org/2000/svg" width="180" height="90">
  <defs>
   <svg id="fractional-inner" viewBox="100 200 80 40" overflow="hidden"><rect x="100" y="200" width="80" height="40" fill="red"/></svg>
   <svg id="fractional-outer" viewBox="0 0 100 50" overflow="hidden"><use href="#fractional-inner" x="25%" y="25%" width="50%" height="50%"/></svg>
  </defs>
  <g transform="translate(7.25 3.5) rotate(4 80 40) scale(1.1 0.9)">
   <use href="#fractional-outer" x="10" y="10" width="39.5" height="19.25"/>
  </g></svg>`
 a,err:=Render([]byte(variable),Options{Width:180,Height:90});if err!=nil{t.Fatalf("Render(): %v",err)}
 b,err:=Render([]byte(explicit),Options{Width:180,Height:90});if err!=nil{t.Fatalf("Render(explicit): %v",err)}
 if !bytes.Equal(a.Pix,b.Pix){t.Fatal("CSS dimensions changed fractional XML use viewport under transform")}
}

func TestUseCSSDimensionsDoNotOverrideTransformedUseViewport(t *testing.T) {
 variable:=`<svg xmlns="http://www.w3.org/2000/svg" width="150" height="90">
  <defs>
   <svg id="instance-transform-inner" viewBox="100 200 80 40" overflow="hidden"><rect x="100" y="200" width="80" height="40" fill="red"/></svg>
   <svg id="instance-transform-outer" viewBox="0 0 100 50" overflow="hidden">
    <svg x="0.5px" y="0.25px" width="80%" height="80%" viewBox="100 200 80 40" preserveAspectRatio="none">
     <use href="#instance-transform-inner" x="25%" y="25%" width="50%" height="50%"/>
    </svg>
   </svg>
  </defs>
  <use href="#instance-transform-outer" x="18" y="12" width="39.5" height="19.25"
   style="--nested-x:0.5px;--nested-y:0.25px;--use-width:90px;--use-height:50px"
   transform="translate(3.25 1.5) rotate(6 30 20)"/>
 </svg>`
 explicit:=`<svg xmlns="http://www.w3.org/2000/svg" width="150" height="90">
  <defs>
   <svg id="instance-transform-inner" viewBox="100 200 80 40" overflow="hidden"><rect x="100" y="200" width="80" height="40" fill="red"/></svg>
   <svg id="instance-transform-outer" viewBox="0 0 100 50" overflow="hidden">
    <svg x="0.5px" y="0.25px" width="80%" height="80%" viewBox="100 200 80 40" preserveAspectRatio="none">
     <use href="#instance-transform-inner" x="25%" y="25%" width="50%" height="50%"/>
    </svg>
   </svg>
  </defs>
  <use href="#instance-transform-outer" x="18" y="12" width="39.5" height="19.25" transform="translate(3.25 1.5) rotate(6 30 20)"/>
 </svg>`
 a,err:=Render([]byte(variable),Options{Width:150,Height:90});if err!=nil{t.Fatalf("Render(): %v",err)}
 b,err:=Render([]byte(explicit),Options{Width:150,Height:90});if err!=nil{t.Fatalf("Render(explicit): %v",err)}
 if !bytes.Equal(a.Pix,b.Pix){t.Fatal("CSS width/height declarations changed fractional XML geometry under transform")}
}

func TestUseXMLGeometryAbsoluteLengthsAndTransformedBounds(t *testing.T) {
 markup:=`<svg xmlns="http://www.w3.org/2000/svg" width="220" height="140"><defs>
  <svg id="absolute-use-target" viewBox="0 0 100 60" overflow="hidden"><rect width="100" height="60" fill="red"/></svg>
 </defs><use href="#absolute-use-target" x="0.5in" y="12pt" width="1.25in" height="0.75in" transform="translate(3.25 1.5) rotate(6 30 20)"/></svg>`
 root,err:=parseSVG(strings.NewReader(markup));if err!=nil{t.Fatalf("parseSVG(): %v",err)}
 b,err:=nodeGeometryBoundsForUseInstance(root.children[1],map[string]*svgNode{"absolute-use-target":root.children[0].children[0]},make(map[string]bool),220,140,16,16,nil);if err!=nil{t.Fatalf("bounds: %v",err)}
 if !b.valid||math.Abs(b.minX-44.04345861442849)>1e-9||math.Abs(b.minY-19.40342475734467)>1e-9||math.Abs(b.maxX-170.91213541389234)>1e-9||math.Abs(b.maxY-103.55241681597877)>1e-9{t.Fatalf("absolute-length transformed use bounds = %#v",b)}
 img,err:=Render([]byte(markup),Options{Width:220,Height:140});if err!=nil{t.Fatalf("Render(): %v",err)}
 if img.Bounds().Dx()!=220||img.Bounds().Dy()!=140{t.Fatalf("render bounds = %v",img.Bounds())}
}
func TestUseSymbolNestedViewportClipMatchesDirectSVGUnderAncestorTransform(t *testing.T) {
	const prefix = `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80">
		<g transform="translate(7.5 4.25) rotate(9 55 35) scale(1.05 0.95)">
	`
	const suffix = `
		</g>
	</svg>`
	direct := prefix + `
		<svg x="18" y="12" width="42" height="28"
			viewBox="-5.5 3.25 30 20" preserveAspectRatio="none" overflow="hidden">
			<rect x="-20" y="-10" width="65" height="50" fill="teal"/>
		</svg>` + suffix
	instanced := prefix + `
		<use href="#viewport-symbol" x="18" y="12" width="42" height="28"/>
	` + suffix
	instanced = strings.Replace(instanced, `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80">`,
		`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80">
			<defs><symbol id="viewport-symbol" viewBox="-5.5 3.25 30 20"
				preserveAspectRatio="none" overflow="hidden">
				<rect x="-20" y="-10" width="65" height="50" fill="teal"/>
			</symbol></defs>`, 1)
	render := func(markup string) *image.RGBA {
		t.Helper()
		img, err := Render([]byte(markup), Options{Width: 120, Height: 80})
		if err != nil {
			t.Fatalf("Render(nested SVG/use symbol viewport): %v", err)
		}
		return img
	}
	directImage := render(direct)
	useImage := render(instanced)
	if !bytes.Equal(directImage.Pix, useImage.Pix) {
		t.Fatal("symbol instantiated by use does not match equivalent direct nested SVG viewport mapping and overflow clipping under ancestor transform")
	}
}


// L852: <use href="#svg"> width/height overrides must retain the referenced
// SVG viewport's clip and nested child viewport clipping under transforms.
func TestUseReferencedSVGNestedViewportClipMatchesDirectSVGWithDimensionOverrides(t *testing.T) {
	direct := `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80">
		<g transform="translate(8.25 5.5) rotate(-7 55 35) scale(1.1 0.9)">
			<svg x="17" y="11" width="42" height="28"
				viewBox="-4.5 2.25 30 20" preserveAspectRatio="none" overflow="hidden">
				<svg x="-8" y="-4" width="42" height="30"
					viewBox="10.5 -3.25 20 12" preserveAspectRatio="none" overflow="hidden">
					<rect x="-20" y="-20" width="80" height="60" fill="orange"/>
				</svg>
			</svg>
		</g>
	</svg>`
	instanced := `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80">
		<defs><svg id="referenced-viewport" width="90" height="70"
			viewBox="-4.5 2.25 30 20" preserveAspectRatio="none" overflow="hidden">
			<svg x="-8" y="-4" width="42" height="30"
				viewBox="10.5 -3.25 20 12" preserveAspectRatio="none" overflow="hidden">
				<rect x="-20" y="-20" width="80" height="60" fill="orange"/>
			</svg>
		</svg></defs>
		<g transform="translate(8.25 5.5) rotate(-7 55 35) scale(1.1 0.9)">
			<use href="#referenced-viewport" x="17" y="11" width="42" height="28"/>
		</g>
	</svg>`
	render := func(markup string) *image.RGBA {
		t.Helper()
		img, err := Render([]byte(markup), Options{Width: 120, Height: 80})
		if err != nil {
			t.Fatalf("Render(referenced SVG nested viewport): %v", err)
		}
		return img
	}
	directImage := render(direct)
	useImage := render(instanced)
	if !bytes.Equal(directImage.Pix, useImage.Pix) {
		t.Fatal("use width/height overrides changed referenced SVG viewport clipping or nested child viewport clipping")
	}
}


// L853: percentage XML dimensions on referenced SVG use instances must match
// equivalent nested SVG viewports without leaking state between siblings.

func TestUseReferencedSVGPercentageDimensionsMatchDirectSiblingViewports(t *testing.T) {
 direct:=`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80">
  <g transform="translate(5.25 3.5) rotate(4 55 35)">
   <svg x="10" y="8" width="48" height="32" fill="crimson" viewBox="-2.5 1.25 24 16" preserveAspectRatio="none" overflow="hidden"><rect x="-20" y="-20" width="70" height="55"/></svg>
   <svg x="70" y="20" width="30" height="20" fill="navy" viewBox="-2.5 1.25 24 16" preserveAspectRatio="none" overflow="hidden"><rect x="-20" y="-20" width="70" height="55"/></svg>
  </g></svg>`
 instanced:=`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80">
  <defs><svg id="sized-viewport" width="90" height="70" viewBox="-2.5 1.25 24 16" preserveAspectRatio="none" overflow="hidden"><rect x="-20" y="-20" width="70" height="55" fill="context-fill"/></svg></defs>
  <g transform="translate(5.25 3.5) rotate(4 55 35)">
   <use href="#sized-viewport" x="10" y="8" width="40%" height="40%" fill="crimson"/>
   <use href="#sized-viewport" x="70" y="20" width="25%" height="25%" fill="navy"/>
  </g></svg>`
 render:=func(s string)*image.RGBA{img,err:=Render([]byte(s),Options{Width:120,Height:80});if err!=nil{t.Fatalf("Render(): %v",err)};return img}
 if a,b:=render(direct),render(instanced);!bytes.Equal(a.Pix,b.Pix){
  for y:=0;y<a.Bounds().Dy();y++ { for x:=0;x<a.Bounds().Dx();x++ {
   directPixel,instancePixel:=a.RGBAAt(x,y),b.RGBAAt(x,y)
   if directPixel!=instancePixel {
    t.Fatalf("percentage XML geometry on use instances differs from equivalent nested SVG viewports; first differing pixel (%d,%d): direct=%#v use=%#v",x,y,directPixel,instancePixel)
   }
  }}
  t.Fatal("percentage XML geometry on use instances differs from equivalent nested SVG viewports; pixel buffers differ without an addressable pixel mismatch")
}
}

func TestUseReferencedSVGInvalidCustomPropertyDimensionsRestoreSiblingViewport(t *testing.T) {
 render:=func(first string)*image.RGBA{
  src:=`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80"><defs><svg id="intrinsic-viewport" width="90" height="70" viewBox="0 0 30 20" preserveAspectRatio="none" overflow="hidden"><rect x="-10" y="-10" width="60" height="40" fill="red"/></svg></defs>`+first+`<use href="#intrinsic-viewport" x="95" y="15" width="20" height="15"/></svg>`
  img,err:=Render([]byte(src),Options{Width:120,Height:80});if err!=nil{t.Fatalf("Render(): %v",err)};return img
 }
 baseline:=render(`<use href="#intrinsic-viewport" x="5" y="5" width="20" height="20"/>`)
 cssInvalid:=render(`<use href="#intrinsic-viewport" x="5" y="5" width="20" height="20" style="--cycle-a:var(--cycle-b);--cycle-b:var(--cycle-a);width:var(--missing-width);height:var(--cycle-a)"/>`)
 if !bytes.Equal(baseline.Pix,cssInvalid.Pix){t.Fatal("CSS width/height declarations changed XML-sized instance or contaminated sibling viewport")}
}
func TestUseReferencedSVGOverflowCascadeMatchesDirectNestedSVG(t *testing.T) {
	tests := []struct {
		name, stylesheet, directAttrs, referencedAttrs string
		wantVisible bool
	}{
		{
			name: "stylesheet overrides hidden presentation attribute",
			stylesheet: `.viewport { overflow: visible; }`,
			directAttrs: `overflow="hidden"`,
			referencedAttrs: `overflow="hidden"`,
			wantVisible: true,
		},
		{
			name: "stylesheet hidden overrides visible presentation attribute",
			stylesheet: `.viewport { overflow: hidden; }`,
			directAttrs: `overflow="visible"`,
			referencedAttrs: `overflow="visible"`,
			wantVisible: false,
		},
		{
			name: "inline hidden overrides visible stylesheet",
			stylesheet: `.viewport { overflow: visible; }`,
			directAttrs: `style="overflow: hidden"`,
			referencedAttrs: `style="overflow: hidden"`,
			wantVisible: false,
		},
		{
			name: "inline visible overrides hidden stylesheet",
			stylesheet: `.viewport { overflow: hidden; }`,
			directAttrs: `style="overflow: visible"`,
			referencedAttrs: `style="overflow: visible"`,
			wantVisible: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="90" height="30">
				<style>` + tt.stylesheet + `</style>
				<defs><svg id="overflow-target" class="viewport" width="20" height="20"
					viewBox="0 0 10 10" preserveAspectRatio="none" ` + tt.referencedAttrs + `>
					<rect x="-5" y="0" width="20" height="10" fill="red"/>
				</svg></defs>
				<svg class="viewport" x="5" y="5" width="20" height="20"
					viewBox="0 0 10 10" preserveAspectRatio="none" ` + tt.directAttrs + `>
					<rect x="-5" y="0" width="20" height="10" fill="red"/>
				</svg>
				<use href="#overflow-target" x="45" y="5" width="20" height="20"/>
			</svg>`
			img, err := Render([]byte(src), Options{Width: 90, Height: 30})
			if err != nil {
				t.Fatalf("Render(overflow cascade parity): %v", err)
			}
			for y := 0; y < 25; y++ {
				for x := 0; x < 30; x++ {
					direct := img.RGBAAt(x+0, y)
					instanced := img.RGBAAt(x+40, y)
					if direct != instanced {
						t.Fatalf("direct pixel (%d,%d) = %#v, referenced SVG use pixel (%d,%d) = %#v; want cascade/clip parity",
							x, y, direct, x+40, y, instanced)
					}
				}
			}
			outside := img.RGBAAt(42, 10)
			if tt.wantVisible {
				if outside.R < 240 || outside.A < 240 || outside.G > 10 || outside.B > 10 {
					t.Errorf("overflow-visible pixel = %#v, want opaque red outside the viewport", outside)
				}
			} else if outside.A != 0 {
				t.Errorf("overflow-hidden pixel = %#v, want transparent outside the viewport", outside)
			}
		})
	}
}


// L856: CSS-wide overflow keywords on referenced SVG instances must resolve
// from the instance's cascade context and match direct nested SVG behavior.
func TestUseReferencedSVGOverflowCSSWideKeywordsMatchDirectNestedSVG(t *testing.T) {
	tests := []struct {
		name, parentOverflow, presentation, keyword string
	}{
		{name: "inherit visible parent", parentOverflow: "visible", presentation: "hidden", keyword: "inherit"},
		{name: "inherit hidden parent", parentOverflow: "hidden", presentation: "visible", keyword: "inherit"},
		{name: "initial ignores visible presentation", presentation: "visible", keyword: "initial"},
		{name: "unset uses initial for non-inherited overflow", presentation: "hidden", keyword: "unset"},
		{name: "revert restores presentation attribute", presentation: "visible", keyword: "revert"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parentStyle := ""
			if tt.parentOverflow != "" {
				parentStyle = ` style="overflow:` + tt.parentOverflow + `"`
			}
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="90" height="30">
				<defs><svg id="wide-overflow-target" width="20" height="20"
					viewBox="0 0 10 10" preserveAspectRatio="none"
					overflow="` + tt.presentation + `" style="overflow:` + tt.keyword + `">
					<rect x="-5" y="0" width="20" height="10" fill="red"/>
				</svg></defs>
				<g` + parentStyle + `>
					<svg x="5" y="5" width="20" height="20" viewBox="0 0 10 10"
						preserveAspectRatio="none" overflow="` + tt.presentation + `"
						style="overflow:` + tt.keyword + `">
						<rect x="-5" y="0" width="20" height="10" fill="red"/>
					</svg>
					<use href="#wide-overflow-target" x="45" y="5" width="20" height="20"/>
				</g>
			</svg>`
			img, err := Render([]byte(src), Options{Width: 90, Height: 30})
			if err != nil {
				t.Fatalf("Render(CSS-wide overflow keyword): %v", err)
			}
			for y := 0; y < 25; y++ {
				for x := 0; x < 30; x++ {
					direct := img.RGBAAt(x, y)
					instanced := img.RGBAAt(x+40, y)
					if direct != instanced {
						t.Fatalf("direct pixel (%d,%d) = %#v, referenced SVG use pixel (%d,%d) = %#v; want CSS-wide keyword parity",
							x, y, direct, x+40, y, instanced)
					}
				}
			}
		})
	}
}


// L857: outer referenced SVG overflow and its nested child SVG overflow are
// independent clip scopes; their order must match direct nested SVG rendering.
func TestUseReferencedSVGNestedOverflowScopesComposeIndependently(t *testing.T) {
	tests := []struct {
		name, outerOverflow, innerOverflow string
		wantOuterOverflow bool
		wantInnerOverflow bool
	}{
		{name: "visible outer hidden inner", outerOverflow: "visible", innerOverflow: "hidden", wantOuterOverflow: true, wantInnerOverflow: false},
		{name: "hidden outer visible inner", outerOverflow: "hidden", innerOverflow: "visible", wantOuterOverflow: false, wantInnerOverflow: true},
		{name: "visible both scopes", outerOverflow: "visible", innerOverflow: "visible", wantOuterOverflow: true, wantInnerOverflow: true},
		{name: "hidden both scopes", outerOverflow: "hidden", innerOverflow: "hidden", wantOuterOverflow: false, wantInnerOverflow: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="90" height="36">
				<defs><svg id="nested-overflow-target" width="20" height="20"
					viewBox="0 0 20 20" preserveAspectRatio="none" overflow="` + tt.outerOverflow + `">
					<svg x="15" y="4" width="10" height="10"
						viewBox="0 0 10 10" preserveAspectRatio="none" overflow="` + tt.innerOverflow + `">
						<rect x="-5" y="0" width="20" height="10" fill="red"/>
					</svg>
				</svg></defs>
				<svg x="5" y="5" width="20" height="20" viewBox="0 0 20 20"
					preserveAspectRatio="none" overflow="` + tt.outerOverflow + `">
					<svg x="15" y="4" width="10" height="10"
						viewBox="0 0 10 10" preserveAspectRatio="none" overflow="` + tt.innerOverflow + `">
						<rect x="-5" y="0" width="20" height="10" fill="red"/>
					</svg>
				</svg>
				<use href="#nested-overflow-target" x="45" y="5" width="20" height="20"/>
			</svg>`
			img, err := Render([]byte(src), Options{Width: 90, Height: 36})
			if err != nil {
				t.Fatalf("Render(nested referenced SVG overflow scopes): %v", err)
			}
			for y := 0; y < 36; y++ {
				for x := 0; x < 35; x++ {
					direct := img.RGBAAt(x, y)
					instanced := img.RGBAAt(x+40, y)
					if direct != instanced {
						t.Fatalf("direct pixel (%d,%d) = %#v, use pixel (%d,%d) = %#v; nested overflow scopes differ",
							x, y, direct, x+40, y, instanced)
					}
				}
			}
			// The inner viewport starts at x=20 and extends to x=30. Its
			// content starts at x=15, so x=16 is outside the inner viewport
			// while still inside the outer one.
			innerOutside := img.RGBAAt(16, 12)
			if tt.wantInnerOverflow {
				if innerOutside.A == 0 {
					t.Errorf("inner overflow-visible pixel = %#v, want painted content", innerOutside)
				}
			} else if innerOutside.A != 0 {
				t.Errorf("inner overflow-hidden pixel = %#v, want transparent", innerOutside)
			}
			// The inner viewport extends past the outer viewport. x=26 is
			// outside the outer viewport and tests the outer clip independently.
			outerOutside := img.RGBAAt(26, 12)
			if tt.wantOuterOverflow {
				if outerOutside.A == 0 {
					t.Errorf("outer overflow-visible pixel = %#v, want painted content", outerOutside)
				}
			} else if outerOutside.A != 0 {
				t.Errorf("outer overflow-hidden pixel = %#v, want transparent", outerOutside)
			}
		})
	}
}


// L858: transformed nested viewport mappings with fractional viewBox origins
// must preserve each overflow clip scope when the subtree is instantiated.
func TestUseReferencedSVGNestedOverflowScopesUnderTransformsMatchDirectSVG(t *testing.T) {
	tests := []struct {
		name, outerOverflow, innerOverflow string
		transform string
	}{
		{name: "fractional origin rotated visible outer hidden inner", outerOverflow: "visible", innerOverflow: "hidden", transform: "translate(12.5 4.25) rotate(17 20 20)"},
		{name: "fractional origin scaled hidden outer visible inner", outerOverflow: "hidden", innerOverflow: "visible", transform: "translate(8.75 3.5) scale(1.35 0.8)"},
		{name: "fractional origin skewed visible both", outerOverflow: "visible", innerOverflow: "visible", transform: "translate(10.25 5.75) skewX(13)"},
		{name: "fractional origin rotated hidden both", outerOverflow: "hidden", innerOverflow: "hidden", transform: "translate(14.5 2.25) rotate(-11 18 18)"},
	}
	render := func(t *testing.T, tt struct {
		name, outerOverflow, innerOverflow string
		transform string
	}, useInstance bool) *image.RGBA {
		t.Helper()
		inner := `<svg x="12.25" y="3.5" width="13.5" height="11.25"
			viewBox="1.5 -0.75 10 10" preserveAspectRatio="none" overflow="` + tt.innerOverflow + `">
			<rect x="-4" y="-2" width="20" height="15" fill="red"/>
		</svg>`
		target := `<svg id="fractional-overflow-target" width="24.5" height="21.75"
			viewBox="-2.5 1.25 20 20" preserveAspectRatio="none" overflow="` + tt.outerOverflow + `">` + inner + `</svg>`
		content := `<svg x="5.25" y="4.5" width="24.5" height="21.75"
			viewBox="-2.5 1.25 20 20" preserveAspectRatio="none" overflow="` + tt.outerOverflow + `">` + inner + `</svg>`
		if useInstance {
			content = `<use href="#fractional-overflow-target" x="5.25" y="4.5" width="24.5" height="21.75"/>`
		}
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="96" height="72">
			<defs>` + target + `</defs>
			<g transform="` + tt.transform + `">` + content + `</g>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 96, Height: 72})
		if err != nil {
			t.Fatalf("Render(useInstance=%v): %v", useInstance, err)
		}
		return img
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			direct := render(t, tt, false)
			instanced := render(t, tt, true)
			for y := 0; y < 72; y++ {
				for x := 0; x < 96; x++ {
					want, got := direct.RGBAAt(x, y), instanced.RGBAAt(x, y)
					if want != got {
						t.Fatalf("direct pixel (%d,%d) = %#v, use pixel = %#v; transformed nested overflow scopes differ",
							x, y, want, got)
					}
				}
			}
		})
	}
}

// L858 sibling instances with distinct referenced overflow policies must not
// leak clip state into one another, regardless of their placement transforms.
func TestUseReferencedSVGSiblingOverflowPoliciesRemainIsolated(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="44">
		<defs>
			<svg id="sibling-visible" width="20" height="20" viewBox="0 0 20 20" overflow="visible">
				<rect x="-5" y="2" width="30" height="16" fill="red"/>
			</svg>
			<svg id="sibling-hidden" width="20" height="20" viewBox="0 0 20 20" overflow="hidden">
				<rect x="-5" y="2" width="30" height="16" fill="blue"/>
			</svg>
		</defs>
		<use href="#sibling-visible" x="10" y="10" transform="rotate(8 20 20)"/>
		<use href="#sibling-hidden" x="55" y="10" transform="rotate(-8 65 20)"/>
		<use href="#sibling-hidden" x="10" y="10" transform="translate(0 24)"/>
		<use href="#sibling-visible" x="55" y="10" transform="translate(0 24)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 100, Height: 44})
	if err != nil {
		t.Fatalf("Render(sibling referenced SVG overflow policies): %v", err)
	}
	// Each visible instance must paint beyond its left viewport edge; each
	// hidden instance must remain clipped. The checks are intentionally made
	// away from the transformed instances' rotated corners.
	if got := img.RGBAAt(7, 18); got.A == 0 {
		t.Errorf("visible sibling overflow pixel = %#v, want painted content", got)
	}
	if got := img.RGBAAt(52, 18); got.A != 0 {
		t.Errorf("hidden sibling overflow pixel = %#v, want transparent", got)
	}
	if got := img.RGBAAt(7, 40); got.A != 0 {
		t.Errorf("hidden sibling overflow pixel after visible instance = %#v, want transparent", got)
	}
	if got := img.RGBAAt(52, 40); got.A == 0 {
		t.Errorf("visible sibling overflow pixel after hidden instance = %#v, want painted content", got)
	}
}


// L859: a descendant clipPath and a nested SVG viewport overflow clip must
// intersect identically when the outer SVG is rendered directly or through
// a referenced-SVG <use> instance. The clipPath deliberately reaches beyond
// the inner viewport so the left-side sample distinguishes the viewport clip.
func TestUseReferencedSVGClipPathIntersectsNestedViewportOverflow(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="90" height="36">
		<defs>
			<clipPath id="partial-child-clip" clipPathUnits="userSpaceOnUse">
				<rect x="-5" y="0" width="10" height="10"/>
			</clipPath>
			<svg id="clipped-overflow-target" width="20" height="20"
				viewBox="0 0 20 20" overflow="visible">
				<svg x="15" y="4" width="10" height="10"
					viewBox="0 0 10 10" overflow="hidden">
					<rect x="-5" y="0" width="20" height="10"
						fill="red" clip-path="url(#partial-child-clip)"/>
				</svg>
			</svg>
		</defs>
		<svg x="5" y="5" width="20" height="20" viewBox="0 0 20 20"
			overflow="visible">
			<svg x="15" y="4" width="10" height="10"
				viewBox="0 0 10 10" overflow="hidden">
				<rect x="-5" y="0" width="20" height="10"
					fill="red" clip-path="url(#partial-child-clip)"/>
			</svg>
		</svg>
		<use href="#clipped-overflow-target" x="45" y="5" width="20" height="20"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 90, Height: 36})
	if err != nil {
		t.Fatalf("Render(nested viewport overflow with descendant clipPath): %v", err)
	}

	for y := 0; y < 36; y++ {
		for x := 0; x < 35; x++ {
			direct, instanced := img.RGBAAt(x, y), img.RGBAAt(x+40, y)
			if direct != instanced {
				t.Fatalf("direct pixel (%d,%d) = %#v, use pixel (%d,%d) = %#v; clipPath/viewport composition differs",
					x, y, direct, x+40, y, instanced)
			}
		}
	}

	// Inner viewport starts at global x=20. The clipPath reaches left of
	// that edge, but overflow:hidden must still remove the outside portion.
	if got := img.RGBAAt(18, 12); got.A != 0 {
		t.Errorf("paint outside nested viewport after clipPath = %#v, want transparent", got)
	}
	if got := img.RGBAAt(22, 12); got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Errorf("paint inside nested viewport and clipPath = %#v, want opaque red", got)
	}
}


// L860: clip-path on the referenced root and clip-path on the use host
// are independent scopes. Both must clip the same instance geometry without
// leaking into the neighboring instance.
func TestUseReferencedRootAndHostClipPathScopes(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="60" height="16">
		<defs>
			<clipPath id="instance-left-half" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="4" height="10"/>
			</clipPath>
			<g id="root-clipped" clip-path="url(#instance-left-half)">
				<rect width="10" height="10" fill="red"/>
			</g>
			<g id="host-clipped">
				<rect width="10" height="10" fill="blue"/>
			</g>
		</defs>
		<use href="#root-clipped" x="5" y="2"/>
		<use href="#host-clipped" x="25" y="2" clip-path="url(#instance-left-half)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 60, Height: 16})
	if err != nil {
		t.Fatalf("Render(referenced root and use host clip-path): %v", err)
	}

	for _, tc := range []struct {
		name string
		insideX, outsideX int
		wantBlue bool
	}{
		{name: "referenced root clip-path", insideX: 6, outsideX: 10},
		{name: "use host clip-path", insideX: 26, outsideX: 30, wantBlue: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inside := img.RGBAAt(tc.insideX, 6)
			if tc.wantBlue {
				if inside.A < 240 || inside.B < 200 || inside.R > 30 || inside.G > 30 {
					t.Errorf("inside clipped use instance = %#v, want opaque blue", inside)
				}
			} else if inside.A < 240 || inside.R < 200 || inside.G > 30 || inside.B > 30 {
				t.Errorf("inside clipped referenced root = %#v, want opaque red", inside)
			}
			outside := img.RGBAAt(tc.outsideX, 6)
			if outside.A != 0 {
				t.Errorf("outside clip-path boundary = %#v, want transparent", outside)
			}
		})
	}
}


// L861: the referenced root and the use host both contribute clip paths.
// Their result is the intersection of the two regions, not either clip alone.
func TestUseReferencedRootAndHostClipPathsIntersect(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="70" height="16">
		<defs>
			<clipPath id="root-window" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="6" height="10"/>
			</clipPath>
			<clipPath id="host-window" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="0" width="5" height="10"/>
			</clipPath>
			<g id="double-clipped" clip-path="url(#root-window)">
				<rect width="10" height="10" fill="green"/>
			</g>
		</defs>
		<use href="#double-clipped" x="45" y="2"
			clip-path="url(#host-window)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 70, Height: 16})
	if err != nil {
		t.Fatalf("Render(intersecting referenced-root and use-host clip paths): %v", err)
	}

	// Root clip in instance coordinates is [0,6); host clip is [3,8).
	// After the use x offset, their intersection is [48,51).
	for _, tc := range []struct {
		x int
		visible bool
	}{
		{x: 46, visible: false}, // outside host clip, inside root clip
		{x: 49, visible: true},  // inside both clips
		{x: 52, visible: false}, // inside host clip, outside root clip
	} {
		got := img.RGBAAt(tc.x, 6)
		if tc.visible {
			if got.A < 240 || got.G < 100 || got.R > 30 || got.B > 30 {
				t.Errorf("pixel (%d,6) = %#v, want opaque green in clip intersection", tc.x, got)
			}
		} else if got.A != 0 {
			t.Errorf("pixel (%d,6) = %#v, want transparent outside clip intersection", tc.x, got)
		}
	}
}


// L862: transform on the use host must move both its instance and its
// userSpaceOnUse clip region while preserving intersection with the
// referenced root's independent clip path.
func TestTransformedUseReferencedRootAndHostClipPathsIntersect(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="70" height="16">
		<defs>
			<clipPath id="transformed-root-window" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="6" height="10"/>
			</clipPath>
			<clipPath id="transformed-host-window" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="0" width="5" height="10"/>
			</clipPath>
			<g id="transformed-double-clipped" clip-path="url(#transformed-root-window)">
				<rect width="10" height="10" fill="purple"/>
			</g>
		</defs>
		<use href="#transformed-double-clipped" x="45" y="2"
			transform="translate(5 0)" clip-path="url(#transformed-host-window)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 70, Height: 16})
	if err != nil {
		t.Fatalf("Render(transformed intersecting referenced-root and use-host clip paths): %v", err)
	}

	// The host transform and x offset place the instance at x=50.
	// Root [0,6) and host [3,8) clips intersect at global x=[53,56).
	for _, tc := range []struct {
		x int
		visible bool
	}{
		{x: 51, visible: false}, // root clip only
		{x: 54, visible: true},  // intersection
		{x: 57, visible: false}, // host clip only
	} {
		got := img.RGBAAt(tc.x, 6)
		if tc.visible {
			if got.A < 240 || got.R < 100 || got.B < 100 || got.G > 30 {
				t.Errorf("pixel (%d,6) = %#v, want opaque purple in transformed clip intersection", tc.x, got)
			}
		} else if got.A != 0 {
			t.Errorf("pixel (%d,6) = %#v, want transparent outside transformed clip intersection", tc.x, got)
		}
	}
}


// L863: scaling the use host must scale both independent user-space
// clip regions and preserve their intersection after the use x/y offset.
func TestScaledUseReferencedRootAndHostClipPathsIntersect(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="130" height="32">
		<defs>
			<clipPath id="scaled-root-window" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="6" height="10"/>
			</clipPath>
			<clipPath id="scaled-host-window" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="0" width="5" height="10"/>
			</clipPath>
			<g id="scaled-double-clipped" clip-path="url(#scaled-root-window)">
				<rect width="10" height="10" fill="orange"/>
			</g>
		</defs>
		<use href="#scaled-double-clipped" x="45" y="2"
			transform="translate(5 0) scale(2)" clip-path="url(#scaled-host-window)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 130, Height: 32})
	if err != nil {
		t.Fatalf("Render(scaled intersecting referenced-root and use-host clip paths): %v", err)
	}

	// translate(5 0) scale(2) maps the use offset x=45 to x=95.
	// Root [0,6) maps to [95,107); host [3,8) maps to [101,117).
	// Their intersection is [101,107); y=2 is scaled to y=4.
	for _, tc := range []struct {
		x int
		visible bool
	}{
		{x: 98, visible: false},  // outside root clip
		{x: 103, visible: true}, // inside both clips
		{x: 110, visible: false}, // outside root clip, inside host clip
	} {
		got := img.RGBAAt(tc.x, 10)
		if tc.visible {
			if got.A < 240 || got.R < 200 || got.G < 70 || got.B > 30 {
				t.Errorf("pixel (%d,10) = %#v, want opaque orange in scaled clip intersection", tc.x, got)
			}
		} else if got.A != 0 {
			t.Errorf("pixel (%d,10) = %#v, want transparent outside scaled clip intersection", tc.x, got)
		}
	}
}


// L865: objectBoundingBox clip scopes on a referenced root and its use host
// must intersect after the host transform, without replacing one another.
func TestUseObjectBoundingBoxRootAndHostClipPathsIntersectUnderTransform(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="60" height="20">
		<defs>
			<clipPath id="object-root-left" clipPathUnits="objectBoundingBox">
				<rect x="0" y="0" width="0.5" height="1"/>
			</clipPath>
			<clipPath id="object-host-right" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0" width="0.5" height="1"/>
			</clipPath>
			<g id="object-bounds-root" clip-path="url(#object-root-left)">
				<rect width="12" height="10" fill="red"/>
			</g>
		</defs>
		<use href="#object-bounds-root" x="30" y="2"
			transform="translate(5 1)" clip-path="url(#object-host-right)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 60, Height: 20})
	if err != nil {
		t.Fatalf("Render(objectBoundingBox root and host clip paths): %v", err)
	}

	// The translated root clip covers global x=[35,41); the host clip
	// covers x=[38,44). Their intersection is therefore x=[38,41).
	for _, point := range [][2]int{{37, 6}, {42, 6}} {
		if got := img.RGBAAt(point[0], point[1]); got.A != 0 {
			t.Errorf("pixel outside one objectBoundingBox clip %v = %#v, want transparent", point, got)
		}
	}
	if got := img.RGBAAt(39, 6); got.A < 240 || got.R < 200 || got.G > 30 || got.B > 30 {
		t.Errorf("pixel in objectBoundingBox clip intersection = %#v, want opaque red", got)
	}
}


// L866: objectBoundingBox clip coordinates are normalized independently for
// each referenced instance, before the non-uniform host transform is applied.
// Fractional target bounds make accidental integer/viewport-based bounds visible.
func TestUseObjectBoundingBoxClipUsesFractionalPerInstanceBoundsUnderNonUniformTransform(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="48">
		<defs>
			<clipPath id="fractional-root-half" clipPathUnits="objectBoundingBox">
				<rect x="0" y="0" width="0.5" height="1"/>
			</clipPath>
			<clipPath id="fractional-host-middle" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0" width="0.5" height="1"/>
			</clipPath>
			<g id="fractional-small" clip-path="url(#fractional-root-half)">
				<rect x="0.5" y="0.25" width="6" height="4" fill="red"/>
			</g>
			<g id="fractional-large" clip-path="url(#fractional-root-half)">
				<rect x="0.5" y="0.25" width="10" height="4" fill="blue"/>
			</g>
		</defs>
		<use href="#fractional-small" x="10" y="8"
			transform="scale(2 1)" clip-path="url(#fractional-host-middle)"/>
		<use href="#fractional-large" x="40" y="8"
			transform="scale(2 1)" clip-path="url(#fractional-host-middle)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 100, Height: 48})
	if err != nil {
		t.Fatalf("Render(fractional per-instance objectBoundingBox clips): %v", err)
	}

	// Small target: local root half [0.5,3.5), host middle [2,5);
	// after scale(2 1) and use x=10, the overlap is [24,27).
	// Large target: root half [0.5,5.5), host middle [3,8);
	// after scale(2 1) and use x=40, the overlap is [86,96).
	for _, tc := range []struct {
		name string
		x int
		y int
		wantVisible bool
		wantBlue bool
	}{
		{name: "small before intersection", x: 22, y: 10},
		{name: "small intersection", x: 25, y: 10, wantVisible: true},
		{name: "small after intersection", x: 28, y: 10},
		{name: "large before intersection", x: 84, y: 10},
		{name: "large intersection", x: 90, y: 10, wantVisible: true, wantBlue: true},
		{name: "large after intersection", x: 98, y: 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := img.RGBAAt(tc.x, tc.y)
			if !tc.wantVisible {
				if got.A != 0 {
					t.Errorf("pixel (%d,%d) = %#v, want transparent outside instance clip intersection", tc.x, tc.y, got)
				}
				return
			}
			if got.A < 240 {
				t.Fatalf("pixel (%d,%d) = %#v, want opaque paint inside clip intersection", tc.x, tc.y, got)
			}
			if tc.wantBlue {
				if got.B < 200 || got.R > 30 || got.G > 30 {
					t.Errorf("large instance pixel = %#v, want blue", got)
				}
			} else if got.R < 200 || got.G > 30 || got.B > 30 {
				t.Errorf("small instance pixel = %#v, want red", got)
			}
		})
	}
}


// L867: stylesheet clip-path declarations on both a referenced root and its
// <use> host must remain separate clipping scopes and intersect.
func TestUseStylesheetClipPathOnReferencedRootAndHostIntersect(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="70" height="18">
		<style>
			#styled-root { clip-path: url(#styled-root-window); }
			.styled-host { clip-path: url(#styled-host-window); }
		</style>
		<defs>
			<clipPath id="styled-root-window" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="6" height="10"/>
			</clipPath>
			<clipPath id="styled-host-window" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="0" width="5" height="10"/>
			</clipPath>
			<g id="styled-root">
				<rect width="10" height="10" fill="teal"/>
			</g>
		</defs>
		<use href="#styled-root" class="styled-host" x="45" y="3"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 70, Height: 18})
	if err != nil {
		t.Fatalf("Render(stylesheet clip-path on referenced root and use host): %v", err)
	}

	for _, tc := range []struct {
		x int
		visible bool
	}{
		{x: 46, visible: false}, // outside host clip, inside root clip
		{x: 49, visible: true},  // intersection
		{x: 52, visible: false}, // outside root clip, inside host clip
	} {
		got := img.RGBAAt(tc.x, 7)
		if tc.visible {
			if got.A < 240 || got.G < 100 || got.B < 100 || got.R > 30 {
				t.Errorf("pixel (%d,7) = %#v, want opaque teal in stylesheet clip intersection", tc.x, got)
			}
		} else if got.A != 0 {
			t.Errorf("pixel (%d,7) = %#v, want transparent outside stylesheet clip intersection", tc.x, got)
		}
	}
}


// L868: CSS clip-path declarations override presentation attributes on both
// the referenced root and the <use> host, then the computed clips intersect.
func TestUseStylesheetClipPathOverridesPresentationAttributesOnBothScopes(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16">
		<style>
			#cascade-root { clip-path: url(#cascade-root-css); }
			.cascade-host { clip-path: url(#cascade-host-css); }
		</style>
		<defs>
			<clipPath id="cascade-root-attribute" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="2" height="10"/>
			</clipPath>
			<clipPath id="cascade-host-attribute" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="2" height="10"/>
			</clipPath>
			<clipPath id="cascade-root-css" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="0" width="6" height="10"/>
			</clipPath>
			<clipPath id="cascade-host-css" clipPathUnits="userSpaceOnUse">
				<rect x="5" y="0" width="3" height="10"/>
			</clipPath>
			<g id="cascade-root" clip-path="url(#cascade-root-attribute)">
				<rect width="10" height="10" fill="navy"/>
			</g>
		</defs>
		<use href="#cascade-root" x="20" y="2"
			class="cascade-host" clip-path="url(#cascade-host-attribute)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 40, Height: 16})
	if err != nil {
		t.Fatalf("Render(stylesheet clip-path cascade over presentation attributes): %v", err)
	}

	for _, tc := range []struct {
		x int
		visible bool
	}{
		{x: 21, visible: false}, // presentation attributes would expose this pixel
		{x: 25, visible: true},  // CSS root/host clip intersection
		{x: 28, visible: false}, // outside the host CSS clip
		{x: 29, visible: false}, // outside the root CSS clip
	} {
		got := img.RGBAAt(tc.x, 7)
		if tc.visible {
			if got.A < 240 || got.B < 100 || got.R > 30 || got.G > 30 {
				t.Errorf("pixel (%d,7) = %#v, want opaque navy in CSS clip intersection", tc.x, got)
			}
		} else if got.A != 0 {
			t.Errorf("pixel (%d,7) = %#v, want transparent outside CSS clip intersection", tc.x, got)
		}
	}
}


// L869: invalid clip-path URL references do not clip a Use instance. Cover
// unresolved fragments and references to an existing non-clipPath element on
// both the referenced root and the <use> host.
func TestUseInvalidClipPathReferencesDoNotApplyClipping(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="16">
		<defs>
			<rect id="not-a-clip-path" x="0" y="0" width="1" height="1"/>
			<g id="root-missing" clip-path="url(#missing-root-clip)">
				<rect width="10" height="10" fill="red"/>
			</g>
			<g id="root-wrong-target" clip-path="url(#not-a-clip-path)">
				<rect width="10" height="10" fill="green"/>
			</g>
			<g id="plain-root">
				<rect width="10" height="10" fill="blue"/>
			</g>
		</defs>
		<use href="#root-missing" x="0" y="2"/>
		<use href="#root-wrong-target" x="20" y="2"/>
		<use href="#plain-root" x="40" y="2"
			clip-path="url(#missing-host-clip)"/>
		<use href="#plain-root" x="60" y="2"
			clip-path="url(#not-a-clip-path)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 80, Height: 16})
	if err != nil {
		t.Fatalf("Render(invalid clip-path references on Use scopes): %v", err)
	}

	for _, tc := range []struct {
		name string
		x int
		r, g, b uint8
	}{
		{name: "missing root reference", x: 5, r: 255},
		{name: "wrong-type root reference", x: 25, g: 128},
		{name: "missing host reference", x: 45, b: 255},
		{name: "wrong-type host reference", x: 65, b: 255},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := img.RGBAAt(tc.x, 7)
			if got.A < 240 {
				t.Fatalf("pixel (%d,7) = %#v, want opaque paint because invalid clip-path must apply no clipping", tc.x, got)
			}
			if got.R < tc.r || got.G < tc.g || got.B < tc.b {
				t.Errorf("pixel (%d,7) = %#v, want expected source color (%d,%d,%d)", tc.x, got, tc.r, tc.g, tc.b)
			}
		})
	}
}


// L870: a valid empty clipPath has an empty clipping region. Unlike an
// unresolved or wrong-type URL (L869), it suppresses all referenced paint.
func TestUseEmptyClipPathClipsReferencedAndHostScopes(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16">
		<defs>
			<clipPath id="empty-root-clip"/>
			<clipPath id="empty-host-clip"/>
			<g id="empty-root-target" clip-path="url(#empty-root-clip)">
				<rect width="10" height="10" fill="red"/>
			</g>
			<g id="plain-blue-target">
				<rect width="10" height="10" fill="blue"/>
			</g>
		</defs>
		<use href="#empty-root-target" x="2" y="2"/>
		<use href="#plain-blue-target" x="22" y="2"
			clip-path="url(#empty-host-clip)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 40, Height: 16})
	if err != nil {
		t.Fatalf("Render(valid empty clipPath on Use scopes): %v", err)
	}

	for _, x := range []int{6, 26} {
		got := img.RGBAAt(x, 7)
		if got.A != 0 {
			t.Errorf("pixel (%d,7) = %#v, want transparent because a valid empty clipPath has an empty clipping region", x, got)
		}
	}
}


// L871: an empty clip at either Use scope must remain effective when the
// other scope contributes a non-empty clip. The two combinations also guard
// against an implementation accidentally replacing rather than intersecting
// the referenced-root and Use-host clip regions.
func TestUseEmptyClipPathIntersectsNonEmptyClipAcrossScopes(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16">
		<defs>
			<clipPath id="empty-root-scope"/>
			<clipPath id="empty-host-scope"/>
			<clipPath id="nonempty-root-scope">
				<rect x="0" y="0" width="10" height="10"/>
			</clipPath>
			<clipPath id="nonempty-host-scope">
				<rect x="0" y="0" width="10" height="10"/>
			</clipPath>
			<g id="empty-root-with-painted-child" clip-path="url(#empty-root-scope)">
				<rect width="10" height="10" fill="red"/>
			</g>
			<g id="nonempty-root-with-painted-child" clip-path="url(#nonempty-root-scope)">
				<rect width="10" height="10" fill="blue"/>
			</g>
		</defs>
		<use href="#empty-root-with-painted-child" x="2" y="2"
			clip-path="url(#nonempty-host-scope)"/>
		<use href="#nonempty-root-with-painted-child" x="22" y="2"
			clip-path="url(#empty-host-scope)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 40, Height: 16})
	if err != nil {
		t.Fatalf("Render(empty/non-empty clipPath combinations across Use scopes): %v", err)
	}

	for _, tc := range []struct {
		name string
		x int
	}{
		{name: "empty referenced-root clip with non-empty host clip", x: 6},
		{name: "non-empty referenced-root clip with empty host clip", x: 26},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := img.RGBAAt(tc.x, 7)
			if got.A != 0 {
				t.Errorf("pixel (%d,7) = %#v, want transparent because the intersection includes an empty clip region", tc.x, got)
			}
		})
	}
}


// L872: SVG URL references that directly or indirectly reference themselves
// are invalid circular references. The invalid clip-path edge must not recurse
// forever or turn the otherwise valid clip geometry into an empty clip.
func TestUseCircularClipPathReferencesAreIgnored(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16">
		<defs>
			<clipPath id="self-cycle" clip-path="url(#self-cycle)">
				<rect x="0" y="0" width="10" height="10"/>
			</clipPath>
			<clipPath id="cycle-a" clip-path="url(#cycle-b)">
				<rect x="0" y="0" width="8" height="10"/>
			</clipPath>
			<clipPath id="cycle-b" clip-path="url(#cycle-a)">
				<rect x="0" y="0" width="4" height="10"/>
			</clipPath>
			<g id="self-cycle-target">
				<rect width="20" height="10" fill="red"/>
			</g>
			<g id="mutual-cycle-target">
				<rect width="20" height="10" fill="blue"/>
			</g>
		</defs>
		<use href="#self-cycle-target" x="2" y="2"
			clip-path="url(#self-cycle)"/>
		<use href="#mutual-cycle-target" x="22" y="2"
			clip-path="url(#cycle-a)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 40, Height: 16})
	if err != nil {
		t.Fatalf("Render(circular clipPath references): %v", err)
	}

	for _, tc := range []struct {
		name string
		x int
		wantVisible bool
	}{
		{name: "self-cycle geometry remains usable", x: 7, wantVisible: true},
		{name: "self-cycle does not expand beyond own geometry", x: 15, wantVisible: false},
		{name: "mutual-cycle geometry remains usable", x: 25, wantVisible: true},
		{name: "mutual-cycle keeps the nested clip geometry boundary", x: 29, wantVisible: false},
		{name: "mutual-cycle does not expand beyond first clip geometry", x: 32, wantVisible: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := img.RGBAAt(tc.x, 7)
			if tc.wantVisible && got.A < 240 {
				t.Errorf("pixel (%d,7) = %#v, want visible paint", tc.x, got)
			}
			if !tc.wantVisible && got.A != 0 {
				t.Errorf("pixel (%d,7) = %#v, want transparent outside the clip geometry", tc.x, got)
			}
		})
	}
}


// L873: a <use> child of clipPath must directly reference a path, text, or
// basic shape. Referencing a container which then contains a shape is an
// indirect reference error, so the clipPath itself is ignored.
func TestUseClipPathRejectsIndirectUseReferences(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14">
		<defs>
			<g id="clip-container">
				<rect width="5" height="10"/>
			</g>
			<clipPath id="indirect-use-clip">
				<use href="#clip-container"/>
			</clipPath>
			<g id="paint-target">
				<rect width="20" height="10" fill="red"/>
			</g>
		</defs>
		<use href="#paint-target" x="2" y="2"
			clip-path="url(#indirect-use-clip)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render(clipPath with indirect Use reference): %v", err)
	}

	for _, x := range []int{4, 10, 18} {
		got := img.RGBAAt(x, 7)
		if got.A < 240 {
			t.Errorf("pixel (%d,7) = %#v, want visible paint because invalid clipPath must be ignored", x, got)
		}
	}
}

// L873: CSS Masking permits clip-path on a clipPath element itself. Its
// resulting region is the intersection of the element's own child silhouettes
// and the referenced clipPath region.
func TestUseNestedClipPathPropertyIntersectsClipRegions(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14">
		<defs>
			<clipPath id="nested-inner-clip">
				<rect x="0" y="0" width="5" height="10"/>
			</clipPath>
			<clipPath id="nested-outer-clip" clip-path="url(#nested-inner-clip)">
				<rect x="0" y="0" width="12" height="10"/>
			</clipPath>
			<g id="nested-clip-target">
				<rect width="20" height="10" fill="blue"/>
			</g>
		</defs>
		<use href="#nested-clip-target" x="2" y="2"
			clip-path="url(#nested-outer-clip)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render(nested clipPath property): %v", err)
	}

	for _, tc := range []struct {
		name string
		x int
		wantVisible bool
	}{
		{name: "inside nested intersection", x: 4, wantVisible: true},
		{name: "outside inner clip but inside outer clip", x: 9, wantVisible: false},
		{name: "outside outer clip", x: 17, wantVisible: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := img.RGBAAt(tc.x, 7)
			if tc.wantVisible && got.A < 240 {
				t.Errorf("pixel (%d,7) = %#v, want visible paint inside intersection", tc.x, got)
			}
			if !tc.wantVisible && got.A != 0 {
				t.Errorf("pixel (%d,7) = %#v, want transparent outside intersection", tc.x, got)
			}
		})
	}
}


// L874: clip-path on an individual child of clipPath is evaluated for that
// child before the child silhouettes are OR-combined. The second, unclipped
// child must remain visible even where the first child's clip excludes paint.
func TestUseClipPathChildClippingPrecedesSilhouetteUnion(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="28" height="14">
		<defs>
			<clipPath id="child-local-clip">
				<rect x="0" y="0" width="4" height="10"/>
			</clipPath>
			<clipPath id="combined-child-clip">
				<rect x="0" y="0" width="10" height="10"
					clip-path="url(#child-local-clip)"/>
				<rect x="12" y="0" width="4" height="10"/>
			</clipPath>
			<g id="child-clip-target">
				<rect width="24" height="10" fill="green"/>
			</g>
		</defs>
		<use href="#child-clip-target" x="2" y="2"
			clip-path="url(#combined-child-clip)"/>
	</svg>`
	img, err := Render([]byte(src), Options{Width: 28, Height: 14})
	if err != nil {
		t.Fatalf("Render(clip-path on individual clipPath child): %v", err)
	}

	for _, tc := range []struct {
		name string
		x int
		wantVisible bool
	}{
		{name: "inside clipped first child", x: 4, wantVisible: true},
		{name: "excluded by first child but not covered by second", x: 9, wantVisible: false},
		{name: "inside independent second child", x: 15, wantVisible: true},
		{name: "outside both child silhouettes", x: 23, wantVisible: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := img.RGBAAt(tc.x, 7)
			if tc.wantVisible && got.A < 240 {
				t.Errorf("pixel (%d,7) = %#v, want visible paint in OR-combined child silhouettes", tc.x, got)
			}
			if !tc.wantVisible && got.A != 0 {
				t.Errorf("pixel (%d,7) = %#v, want transparent outside OR-combined child silhouettes", tc.x, got)
			}
		})
	}
}


// L875: clipPath child silhouettes are OR-combined independently of document
// order. The overlapping area must remain part of the union, not be removed
// or attenuated by whichever child is processed second.
func TestUseClipPathChildSilhouetteUnionIsOrderIndependent(t *testing.T) {
	base := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14">
		<defs>
			<clipPath id="left-child-clip">
				<rect x="0" y="0" width="6" height="10"/>
			</clipPath>
			<clipPath id="union-clip">
				%s
			</clipPath>
			<g id="union-target"><rect width="22" height="10" fill="purple"/></g>
		</defs>
		<use href="#union-target" x="1" y="2" clip-path="url(#union-clip)"/>
	</svg>`
	firstOrder := `<rect x="0" y="0" width="10" height="10" clip-path="url(#left-child-clip)"/>
				<rect x="4" y="0" width="10" height="10"/>`
		reversedOrder := `<rect x="4" y="0" width="10" height="10"/>
				<rect x="0" y="0" width="10" height="10" clip-path="url(#left-child-clip)"/>`

	first, err := Render([]byte(fmt.Sprintf(base, firstOrder)), Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render(first clipPath child order): %v", err)
	}
	reversed, err := Render([]byte(fmt.Sprintf(base, reversedOrder)), Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render(reversed clipPath child order): %v", err)
	}

	for y := 0; y < 14; y++ {
		for x := 0; x < 24; x++ {
			if got, want := reversed.RGBAAt(x, y), first.RGBAAt(x, y); got != want {
				t.Fatalf("child order changed pixel (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}

	// The first child's clip restricts it to [0,6); the second child spans
	// [4,14). Their union is [0,14), including the overlap [4,6).
	for _, tc := range []struct {
		name string
		x int
		visible bool
	}{
		{name: "clipped first-child area", x: 2, visible: true},
		{name: "overlap belongs to union", x: 5, visible: true},
		{name: "unclipped sibling extension", x: 12, visible: true},
		{name: "outside union", x: 16, visible: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := first.RGBAAt(tc.x, 7)
			if tc.visible && (got.A < 240 || got.R < 100 || got.B < 100) {
				t.Errorf("pixel (%d,7) = %#v, want opaque purple in child silhouette union", tc.x, got)
			}
			if !tc.visible && got.A != 0 {
				t.Errorf("pixel (%d,7) = %#v, want transparent outside child silhouette union", tc.x, got)
			}
		})
	}
}


// L876: transforms on objectBoundingBox clipPath children must be resolved
// in the clip's normalized coordinate space before the target instance is
// painted. Compare a transformed child with its explicitly transformed
// equivalent, both through the same <use> instance.
func TestUseObjectBoundingBoxClipChildTransformMatchesResolvedGeometry(t *testing.T) {
	base := `<svg xmlns="http://www.w3.org/2000/svg" width="28" height="16">
		<defs>
			<clipPath id="transformed-child" clipPathUnits="objectBoundingBox">
				<rect x=".25" y="0" width=".5" height="1" transform="translate(.125 0)"/>
			</clipPath>
			<clipPath id="resolved-child" clipPathUnits="objectBoundingBox">
				<rect x=".375" y="0" width=".5" height="1"/>
			</clipPath>
			<g id="bbox-transform-target">
				<rect width="16" height="10" fill="orange"/>
			</g>
		</defs>
		<use href="#bbox-transform-target" x="3" y="3" clip-path="url(#%s)"/>
	</svg>`
	transformed, err := Render([]byte(fmt.Sprintf(base, "transformed-child")), Options{Width: 28, Height: 16})
	if err != nil {
		t.Fatalf("Render(objectBoundingBox child transform): %v", err)
	}
	resolved, err := Render([]byte(fmt.Sprintf(base, "resolved-child")), Options{Width: 28, Height: 16})
	if err != nil {
		t.Fatalf("Render(explicitly resolved objectBoundingBox child): %v", err)
	}

	for y := 0; y < 16; y++ {
		for x := 0; x < 28; x++ {
			if got, want := transformed.RGBAAt(x, y), resolved.RGBAAt(x, y); got != want {
				t.Fatalf("transformed clip child differs from resolved geometry at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
	for _, tc := range []struct {
		name string
		x int
		visible bool
	}{
		{name: "inside transformed normalized clip", x: 11, visible: true},
		{name: "before transformed clip", x: 8, visible: false},
		{name: "after transformed clip", x: 18, visible: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := transformed.RGBAAt(tc.x, 8)
			if tc.visible && got.A < 240 {
				t.Errorf("pixel (%d,8) = %#v, want visible paint", tc.x, got)
			}
			if !tc.visible && got.A != 0 {
				t.Errorf("pixel (%d,8) = %#v, want transparent paint", tc.x, got)
			}
		})
	}
}


// L877: userSpaceOnUse clipPath children retain their own transform in the
// referencing element's user coordinate system. The transformed child must
// match an explicitly resolved rectangle even when the <use> host has both
// x/y placement and a transform of its own.
func TestUseUserSpaceOnUseClipChildTransformMatchesResolvedGeometry(t *testing.T) {
	base := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20">
		<defs>
			<clipPath id="transformed-user-space" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="0" width="8" height="10" transform="translate(2 0)"/>
			</clipPath>
			<clipPath id="resolved-user-space" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="0" width="8" height="10"/>
			</clipPath>
			<g id="user-space-transform-target">
				<rect width="16" height="10" fill="teal"/>
			</g>
		</defs>
		<use href="#user-space-transform-target" x="3" y="3"
			transform="translate(2 1)" clip-path="url(#%s)"/>
	</svg>`
	transformed, err := Render([]byte(fmt.Sprintf(base, "transformed-user-space")), Options{Width: 32, Height: 20})
	if err != nil {
		t.Fatalf("Render(transformed userSpaceOnUse clip child): %v", err)
	}
	resolved, err := Render([]byte(fmt.Sprintf(base, "resolved-user-space")), Options{Width: 32, Height: 20})
	if err != nil {
		t.Fatalf("Render(resolved userSpaceOnUse clip child): %v", err)
	}

	for y := 0; y < 20; y++ {
		for x := 0; x < 32; x++ {
			if got, want := transformed.RGBAAt(x, y), resolved.RGBAAt(x, y); got != want {
				t.Fatalf("transformed userSpaceOnUse child differs from resolved geometry at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
	for _, tc := range []struct {
		name string
		x, y int
		visible bool
	}{
		{name: "inside transformed user-space clip", x: 12, y: 8, visible: true},
		{name: "before transformed clip", x: 8, y: 8, visible: false},
		{name: "after transformed clip", x: 19, y: 8, visible: false},
		{name: "outside target vertical extent", x: 12, y: 16, visible: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := transformed.RGBAAt(tc.x, tc.y)
			if tc.visible && got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want visible paint", tc.x, tc.y, got)
			}
			if !tc.visible && got.A != 0 {
				t.Errorf("pixel (%d,%d) = %#v, want transparent paint", tc.x, tc.y, got)
			}
		})
	}
}


// L878: a non-zero viewBox origin must not change the relationship between
// a userSpaceOnUse clip child's transform and its explicitly resolved
// geometry. The same referenced target and transformed <use> host are used
// for both fixtures so the raster comparison isolates clip geometry.
func TestUseObjectBoundingBoxFilterTurbulenceIncludesPlacementExactlyOnce(t *testing.T) {
	const combinedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<g id="object-box-turbulence-target"><rect width="8" height="8" fill="navy"/></g>
			<filter id="object-box-turbulence-filter" filterUnits="objectBoundingBox" primitiveUnits="objectBoundingBox">
				<feTurbulence baseFrequency="0.2 0.2" numOctaves="2" seed="7"/>
			</filter>
		</defs>
		<use href="#object-box-turbulence-target" x="3" y="4" filter="url(#object-box-turbulence-filter)"/>
	</svg>`
	const referenceSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<filter id="object-box-turbulence-filter" filterUnits="objectBoundingBox" primitiveUnits="objectBoundingBox">
				<feTurbulence baseFrequency="0.2 0.2" numOctaves="2" seed="7"/>
			</filter>
		</defs>
		<g transform="translate(3 4)" filter="url(#object-box-turbulence-filter)">
			<rect width="8" height="8" fill="navy"/>
		</g>
	</svg>`
	combined, err := Render([]byte(combinedSVG), Options{Width: 20, Height: 16})
	if err != nil { t.Fatalf("Render(use objectBoundingBox turbulence filter): %v", err) }
	reference, err := Render([]byte(referenceSVG), Options{Width: 20, Height: 16})
	if err != nil { t.Fatalf("Render(transformed group objectBoundingBox turbulence reference): %v", err) }
	for y := 0; y < 16; y++ {
		for x := 0; x < 20; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want { t.Fatalf("use objectBoundingBox turbulence placement differs from transformed group at (%d,%d): got %#v, want %#v", x, y, got, want) }
		}
	}
}

func TestUseUserSpaceOnUseFilterTransformPrecedesSupplementalXY(t *testing.T) {
	const combinedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">
		<defs>
			<g id="rotated-filter-target"><rect width="4" height="4" fill="navy"/></g>
			<filter id="rotated-filter" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
				x="0" y="0" width="24" height="20">
				<feFlood x="0" y="0" width="4" height="4" flood-color="white"/>
			</filter>
		</defs>
		<use href="#rotated-filter-target" x="3" y="4" transform="rotate(90 10 8)"
			filter="url(#rotated-filter)"/>
	</svg>`
	const referenceSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">
		<defs>
			<filter id="rotated-filter" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
				x="0" y="0" width="24" height="20">
				<feFlood x="0" y="0" width="4" height="4" flood-color="white"/>
			</filter>
		</defs>
		<g transform="rotate(90 10 8) translate(3 4)" filter="url(#rotated-filter)">
			<rect width="4" height="4" fill="navy"/>
		</g>
	</svg>`
	combined, err := Render([]byte(combinedSVG), Options{Width: 24, Height: 20})
	if err != nil {
		t.Fatalf("Render(use rotated filter host): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 24, Height: 20})
	if err != nil {
		t.Fatalf("Render(rotated translated group filter reference): %v", err)
	}
	for y := 0; y < 20; y++ {
		for x := 0; x < 24; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("use host transform/supplemental xy order differs from explicit group at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
}

func TestUseUserSpaceOnUseFilterPercentagePlacementMatchesExplicitGroup(t *testing.T) {
	const combinedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">
		<defs>
			<g id="percentage-filter-target"><rect width="4" height="4" fill="navy"/></g>
			<filter id="percentage-filter" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
				x="0" y="0" width="100%" height="100%">
				<feFlood x="0" y="0" width="4" height="4" flood-color="white"/>
			</filter>
		</defs>
		<use href="#percentage-filter-target" x="25%" y="25%" filter="url(#percentage-filter)"/>
	</svg>`
	const referenceSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">
		<defs>
			<filter id="percentage-filter" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
				x="0" y="0" width="100%" height="100%">
				<feFlood x="0" y="0" width="4" height="4" flood-color="white"/>
			</filter>
		</defs>
		<g transform="translate(6 5)" filter="url(#percentage-filter)">
			<rect width="4" height="4" fill="navy"/>
		</g>
	</svg>`
	combined, err := Render([]byte(combinedSVG), Options{Width: 24, Height: 20})
	if err != nil {
		t.Fatalf("Render(use percentage filter placement): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 24, Height: 20})
	if err != nil {
		t.Fatalf("Render(translated group percentage filter reference): %v", err)
	}
	for y := 0; y < 20; y++ {
		for x := 0; x < 24; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("use percentage filter placement differs from translated group at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
}

func TestUseUserSpaceOnUseFilterEmPlacementMatchesExplicitGroup(t *testing.T) {
	const combinedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
		<defs>
			<g id="em-filter-target"><rect width="4" height="4" fill="navy"/></g>
			<filter id="em-filter" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
				x="0" y="0" width="32" height="24">
				<feFlood x="0" y="0" width="4" height="4" flood-color="white"/>
			</filter>
		</defs>
		<use href="#em-filter-target" x="2em" y="1em" font-size="10" filter="url(#em-filter)"/>
	</svg>`
	const referenceSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24">
		<defs>
			<filter id="em-filter" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
				x="0" y="0" width="32" height="24">
				<feFlood x="0" y="0" width="4" height="4" flood-color="white"/>
			</filter>
		</defs>
		<g transform="translate(20 10)" filter="url(#em-filter)">
			<rect width="4" height="4" fill="navy"/>
		</g>
	</svg>`
	combined, err := Render([]byte(combinedSVG), Options{Width: 32, Height: 24})
	if err != nil {
		t.Fatalf("Render(use em filter placement): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 32, Height: 24})
	if err != nil {
		t.Fatalf("Render(translated group em filter reference): %v", err)
	}
	for y := 0; y < 24; y++ {
		for x := 0; x < 32; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("use em filter placement differs from translated group at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
}

func TestUseUserSpaceOnUseFilterPrimitiveRegionIncludesHostTransform(t *testing.T) {
	const combinedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<g id="primitive-region-target"><rect width="8" height="8" fill="navy"/></g>
			<filter id="primitive-region-filter" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="8">
				<feFlood x="0" y="0" width="8" height="8" flood-color="white"/>
			</filter>
		</defs>
		<use href="#primitive-region-target" x="3" y="4" filter="url(#primitive-region-filter)"/>
	</svg>`
	const referenceSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<filter id="primitive-region-filter" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="8">
				<feFlood x="0" y="0" width="8" height="8" flood-color="white"/>
			</filter>
		</defs>
		<g transform="translate(3 4)" filter="url(#primitive-region-filter)">
			<rect width="8" height="8" fill="navy"/>
		</g>
	</svg>`
	combined, err := Render([]byte(combinedSVG), Options{Width: 20, Height: 16})
	if err != nil { t.Fatalf("Render(use host filter primitive region): %v", err) }
	reference, err := Render([]byte(referenceSVG), Options{Width: 20, Height: 16})
	if err != nil { t.Fatalf("Render(transformed group primitive region reference): %v", err) }
	visible := 0
	for y := 0; y < 16; y++ {
		for x := 0; x < 20; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want { t.Fatalf("use host primitive region differs from transformed group at (%d,%d): got %#v, want %#v", x, y, got, want) }
			if got.A != 0 { visible++ }
		}
	}
	if visible != 8*8 { t.Fatalf("visible pixels = %d, want %d", visible, 8*8) }
}

func TestUseUserSpaceOnUseFilterTurbulenceSamplingIncludesHostTransform(t *testing.T) {
	const combinedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<g id="turbulence-target"><rect width="8" height="8" fill="navy"/></g>
			<filter id="turbulence-filter" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="8">
				<feTurbulence baseFrequency="0.17 0.11" numOctaves="2" seed="5"/>
			</filter>
		</defs>
		<use href="#turbulence-target" x="3" y="4" filter="url(#turbulence-filter)"/>
	</svg>`
	const referenceSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<filter id="turbulence-filter" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="8">
				<feTurbulence baseFrequency="0.17 0.11" numOctaves="2" seed="5"/>
			</filter>
		</defs>
		<g transform="translate(3 4)" filter="url(#turbulence-filter)">
			<rect width="8" height="8" fill="navy"/>
		</g>
	</svg>`
	combined, err := Render([]byte(combinedSVG), Options{Width: 20, Height: 16})
	if err != nil { t.Fatalf("Render(use host turbulence filter): %v", err) }
	reference, err := Render([]byte(referenceSVG), Options{Width: 20, Height: 16})
	if err != nil { t.Fatalf("Render(transformed group turbulence reference): %v", err) }
	for y := 0; y < 16; y++ {
		for x := 0; x < 20; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want { t.Fatalf("use host turbulence sampling differs from transformed group at (%d,%d): got %#v, want %#v", x, y, got, want) }
		}
	}
}

func TestUseUserSpaceOnUseFilterRegionIncludesHostXYTranslation(t *testing.T) {
	const combinedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<g id="filtered-target"><rect width="8" height="8" fill="navy"/></g>
			<filter id="host-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8">
				<feFlood flood-color="white"/>
			</filter>
		</defs>
		<use href="#filtered-target" x="3" y="4" filter="url(#host-filter)"/>
	</svg>`
	const referenceSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<filter id="host-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8">
				<feFlood flood-color="white"/>
			</filter>
		</defs>
		<g transform="translate(3 4)" filter="url(#host-filter)">
			<rect width="8" height="8" fill="navy"/>
		</g>
	</svg>`
	combined, err := Render([]byte(combinedSVG), Options{Width: 20, Height: 16})
	if err != nil { t.Fatalf("Render(use host userSpaceOnUse filter): %v", err) }
	reference, err := Render([]byte(referenceSVG), Options{Width: 20, Height: 16})
	if err != nil { t.Fatalf("Render(transformed group filter reference): %v", err) }
	visible := 0
	for y := 0; y < 16; y++ {
		for x := 0; x < 20; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want { t.Fatalf("use host filter region differs from transformed group at (%d,%d): got %#v, want %#v", x, y, got, want) }
			if got.A != 0 { visible++ }
		}
	}
	if visible != 8*8 { t.Fatalf("visible pixels = %d, want %d", visible, 8*8) }
}

func TestUseUserSpaceOnUseMaskPercentageRegionUsesViewBoxExtentWithoutOrigin(t *testing.T) {
	const combinedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20" viewBox="10 20 24 20">
		<defs>
			<g id="mask-origin-target"><rect x="12" y="10" width="8" height="8" fill="navy"/></g>
			<mask id="mask-origin" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="50%" y="50%" width="50%" height="50%">
				<rect x="12" y="10" width="8" height="8" fill="white"/>
			</mask>
		</defs>
		<use href="#mask-origin-target" x="3" y="4" mask="url(#mask-origin)"/>
	</svg>`
	const referenceSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20" viewBox="10 20 24 20">
		<defs>
			<mask id="mask-origin" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="50%" y="50%" width="50%" height="50%">
				<rect x="12" y="10" width="8" height="8" fill="white"/>
			</mask>
		</defs>
		<g transform="translate(3 4)" mask="url(#mask-origin)">
			<rect x="12" y="10" width="8" height="8" fill="navy"/>
		</g>
	</svg>`
	combined, err := Render([]byte(combinedSVG), Options{Width: 24, Height: 20})
	if err != nil { t.Fatalf("Render(use mask with percentage region and non-zero viewBox): %v", err) }
	reference, err := Render([]byte(referenceSVG), Options{Width: 24, Height: 20})
	if err != nil { t.Fatalf("Render(translated group percentage mask reference): %v", err) }
	for y := 0; y < 20; y++ {
		for x := 0; x < 24; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want { t.Fatalf("use mask percentage region differs from explicit translation at (%d,%d): got %#v, want %#v", x, y, got, want) }
		}
	}
}

func TestUseUserSpaceOnUseMaskResolvesCSSMathXY(t *testing.T) {
	render := func(x, y string) *image.RGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16" viewBox="0 0 24 16">
			<defs>
				<g id="masked-math-target"><rect width="4" height="4" fill="navy"/></g>
				<mask id="masked-math" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
					x="0" y="0" width="4" height="4">
					<rect width="4" height="4" fill="white"/>
				</mask>
			</defs>
			<use href="#masked-math-target" width="4" height="4" x="` + x + `" y="` + y + `" mask="url(#masked-math)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 24, Height: 16})
		if err != nil {
			t.Fatalf("Render(use mask position x=%q y=%q): %v", x, y, err)
		}
		return img
	}

	mathX := svgViewportCoordinate("calc(25% + 1px)", 0, 24, 0, 16, 16)
	mathY := svgViewportCoordinate("calc(25% + 1px)", 0, 16, 0, 16, 16)
	literalX := svgViewportCoordinate("7", 0, 24, 0, 16, 16)
	literalY := svgViewportCoordinate("5", 0, 16, 0, 16, 16)
	mathUse := &svgNode{name: "use", attrs: map[string]string{"x": "calc(25% + 1px)", "y": "calc(25% + 1px)"}}
	literalUse := &svgNode{name: "use", attrs: map[string]string{"x": "7", "y": "5"}}
	mathPlacement, mathPlacementErr := svgUsePlacementWithViewportOrigin(mathUse, 24, 16, 0, 0, 16, 16, 8)
	literalPlacement, literalPlacementErr := svgUsePlacementWithViewportOrigin(literalUse, 24, 16, 0, 0, 16, 16, 8)
	mathMaskPlacement, mathMaskPlacementErr := svgUseSupplementalTransform(mathUse, 24, 16, 16, 16, 8)
	literalMaskPlacement, literalMaskPlacementErr := svgUseSupplementalTransform(literalUse, 24, 16, 16, 16, 8)
	if mathPlacementErr != nil || literalPlacementErr != nil || mathMaskPlacementErr != nil || literalMaskPlacementErr != nil {
		t.Fatalf("use placement diagnostics failed: render math=%v literal=%v; mask math=%v literal=%v", mathPlacementErr, literalPlacementErr, mathMaskPlacementErr, literalMaskPlacementErr)
	}
	if mathX != literalX || mathY != literalY || mathPlacement != literalPlacement ||
		mathMaskPlacement != literalMaskPlacement || mathPlacement != mathMaskPlacement {
		t.Fatalf("CSS math coordinate resolution diverges before mask composition: math=(%g,%g) render=%#v mask=%#v literal=(%g,%g) render=%#v mask=%#v", mathX, mathY, mathPlacement, mathMaskPlacement, literalX, literalY, literalPlacement, literalMaskPlacement)
	}
	mathPosition := render("calc(25% + 1px)", "calc(25% + 1px)")
	resolvedPosition := render("7", "5")
	for y := 0; y < 16; y++ {
		for x := 0; x < 24; x++ {
			if got, want := mathPosition.RGBAAt(x, y), resolvedPosition.RGBAAt(x, y); got != want {
				t.Fatalf("CSS math use mask differs from resolved x/y at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
}

func TestUseUserSpaceOnUseMaskIncludesHostXYTranslation(t *testing.T) {
	const combinedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<g id="masked-target"><rect width="8" height="8" fill="navy"/></g>
			<mask id="host-mask" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="8">
				<rect width="8" height="8" fill="white"/>
			</mask>
		</defs>
		<use href="#masked-target" x="3" y="4" mask="url(#host-mask)"/>
	</svg>`
	const referenceSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<mask id="host-mask" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="8">
				<rect width="8" height="8" fill="white"/>
			</mask>
		</defs>
		<g transform="translate(3 4)" mask="url(#host-mask)">
			<rect width="8" height="8" fill="navy"/>
		</g>
	</svg>`
	combined, err := Render([]byte(combinedSVG), Options{Width: 20, Height: 16})
	if err != nil { t.Fatalf("Render(use host userSpaceOnUse mask): %v", err) }
	reference, err := Render([]byte(referenceSVG), Options{Width: 20, Height: 16})
	if err != nil { t.Fatalf("Render(transformed group mask reference): %v", err) }
	visible := 0
	for y := 0; y < 16; y++ {
		for x := 0; x < 20; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want { t.Fatalf("use host mask coordinate differs from transformed group at (%d,%d): got %#v, want %#v", x, y, got, want) }
			if got.A != 0 { visible++ }
		}
	}
	if visible != 8*8 { t.Fatalf("visible pixels = %d, want %d", visible, 8*8) }
}

func TestUseUserSpaceOnUseClipChildTransformWithNonZeroViewBoxOrigin(t *testing.T) {
	base := `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="20"
		viewBox="10 20 32 20">
		<defs>
			<clipPath id="transformed-origin-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="8" height="10" transform="translate(2 0)"/>
			</clipPath>
			<clipPath id="resolved-origin-clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="0" width="8" height="10"/>
			</clipPath>
			<g id="origin-clip-target">
				<rect width="16" height="10" fill="navy"/>
			</g>
		</defs>
		<use href="#origin-clip-target" x="13" y="22"
			transform="translate(1 1)" clip-path="url(#%s)"/>
	</svg>`
	transformed, err := Render([]byte(fmt.Sprintf(base, "transformed-origin-clip")), Options{Width: 32, Height: 20})
	if err != nil {
		t.Fatalf("Render(transformed clip with non-zero viewBox origin): %v", err)
	}
	resolved, err := Render([]byte(fmt.Sprintf(base, "resolved-origin-clip")), Options{Width: 32, Height: 20})
	if err != nil {
		t.Fatalf("Render(resolved clip with non-zero viewBox origin): %v", err)
	}

	visiblePixels := 0
	for y := 0; y < 20; y++ {
		for x := 0; x < 32; x++ {
			got, want := transformed.RGBAAt(x, y), resolved.RGBAAt(x, y)
			if got != want {
				t.Fatalf("non-zero viewBox origin changed resolved clip geometry at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				visiblePixels++
			}
		}
	}
	if visiblePixels == 0 {
		t.Fatal("clip comparison produced no visible pixels; fixture must exercise painted target geometry")
	}
	if visiblePixels >= 16*10 {
		t.Fatalf("clip left the entire target visible (%d pixels); fixture must exercise clipping", visiblePixels)
	}
}


// L879: clipping on a referenced child and clipping on the <use> host
// compose by intersection. The combined fixture is compared against a
// reference whose child-local and host clip rectangles are pre-intersected.
func TestUseChildLocalAndHostClipPathsComposeByIntersection(t *testing.T) {
	base := `<svg xmlns="http://www.w3.org/2000/svg" width="28" height="16">
		<defs>
			<clipPath id="child-local-clip">
				<rect x="0" y="0" width="10" height="10"/>
			</clipPath>
			<clipPath id="host-clip">
				<rect x="6" y="0" width="10" height="10"/>
			</clipPath>
			<clipPath id="preintersected-clip">
				<rect x="6" y="0" width="4" height="10"/>
			</clipPath>
			<g id="nested-clipped-target">
				<rect width="20" height="10" fill="maroon" clip-path="url(#child-local-clip)"/>
			</g>
			<g id="reference-target">
				<rect width="20" height="10" fill="maroon"/>
			</g>
		</defs>
		<use href="#%s" x="2" y="2" clip-path="url(#%s)"/>
	</svg>`
	combined, err := Render([]byte(fmt.Sprintf(base, "nested-clipped-target", "host-clip")), Options{Width: 28, Height: 16})
	if err != nil {
		t.Fatalf("Render(child-local plus host clip): %v", err)
	}
	reference, err := Render([]byte(fmt.Sprintf(base, "reference-target", "preintersected-clip")), Options{Width: 28, Height: 16})
	if err != nil {
		t.Fatalf("Render(pre-intersected reference clip): %v", err)
	}

	for y := 0; y < 16; y++ {
		for x := 0; x < 28; x++ {
			if got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y); got != want {
				t.Fatalf("child-local and host clips differ from intersection reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
	for _, tc := range []struct {
		name string
		x int
		visible bool
	}{
		{name: "inside both clips", x: 9, visible: true},
		{name: "inside child clip only", x: 4, visible: false},
		{name: "inside host clip only", x: 13, visible: false},
		{name: "outside both clips", x: 20, visible: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := combined.RGBAAt(tc.x, 7)
			if tc.visible && got.A < 240 {
				t.Errorf("pixel (%d,7) = %#v, want visible paint in clip intersection", tc.x, got)
			}
			if !tc.visible && got.A != 0 {
				t.Errorf("pixel (%d,7) = %#v, want transparent paint outside clip intersection", tc.x, got)
			}
		})
	}
}


// L880: sibling <use> instances that share a referenced target must retain
// independent host clip state. The combined render is compared with explicit
// rectangles carrying the corresponding per-instance clips.
func TestUseSiblingInstancesKeepHostClipStateIsolated(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="28" height="14">
		<defs>
			<g id="shared-sibling-target"><rect width="8" height="8" fill="teal"/></g>
			<clipPath id="first-instance-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="3" height="8"/>
			</clipPath>
			<clipPath id="second-instance-clip" clipPathUnits="userSpaceOnUse">
				<rect x="5" y="0" width="3" height="8"/>
			</clipPath>
		</defs>
		<use href="#shared-sibling-target" x="2" y="3" clip-path="url(#first-instance-clip)"/>
		<use href="#shared-sibling-target" x="16" y="3" clip-path="url(#second-instance-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="28" height="14">
		<defs>
			<clipPath id="first-instance-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="3" height="8"/>
			</clipPath>
			<clipPath id="second-instance-clip" clipPathUnits="userSpaceOnUse">
				<rect x="5" y="0" width="3" height="8"/>
			</clipPath>
		</defs>
		<rect width="8" height="8" fill="teal" transform="translate(2 3)" clip-path="url(#first-instance-clip)"/>
		<rect width="8" height="8" fill="teal" transform="translate(16 3)" clip-path="url(#second-instance-clip)"/>
	</svg>`
	combined, err := Render([]byte(combinedSVG), Options{Width: 28, Height: 14})
	if err != nil {
		t.Fatalf("Render(sibling use instances): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 28, Height: 14})
	if err != nil {
		t.Fatalf("Render(independent clipped references): %v", err)
	}

	for y := 0; y < 14; y++ {
		for x := 0; x < 28; x++ {
			if got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y); got != want {
				t.Fatalf("sibling use clip state leaked or differed from independent references at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
	for _, tc := range []struct {
		name string
		x, y int
		visible bool
	}{
		{name: "first instance own clip", x: 3, y: 5, visible: true},
		{name: "first instance outside own clip", x: 7, y: 5, visible: false},
		{name: "second instance own clip", x: 22, y: 5, visible: true},
		{name: "second instance outside own clip", x: 18, y: 5, visible: false},
		{name: "gap between instances", x: 13, y: 5, visible: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := combined.RGBAAt(tc.x, tc.y)
			if tc.visible && got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want visible paint", tc.x, tc.y, got)
			}
			if !tc.visible && got.A != 0 {
				t.Errorf("pixel (%d,%d) = %#v, want transparent paint", tc.x, tc.y, got)
			}
		})
	}
}


// L881: transformed sibling <use> hosts sharing one target must keep their
// userSpaceOnUse clip geometry attached to the correct instance. Compare the
// combined render with explicit rectangles using the same host transforms.
func TestUseTransformedSiblingInstancesKeepClipStateIsolated(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="28">
		<defs>
			<g id="transformed-shared-target"><rect width="8" height="6" fill="darkcyan"/></g>
			<clipPath id="translated-instance-clip" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="3" width="4" height="6"/>
			</clipPath>
			<clipPath id="rotated-instance-clip" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="1" width="4" height="6"/>
			</clipPath>
		</defs>
		<use href="#transformed-shared-target" x="2" y="2" transform="translate(2 1)"
			clip-path="url(#translated-instance-clip)"/>
		<use href="#transformed-shared-target" x="16" y="2" transform="rotate(8 20 5)"
			clip-path="url(#rotated-instance-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="28">
		<defs>
			<clipPath id="translated-instance-clip" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="3" width="4" height="6"/>
			</clipPath>
			<clipPath id="rotated-instance-clip" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="1" width="4" height="6"/>
			</clipPath>
		</defs>
		<rect width="8" height="6" fill="darkcyan"
			transform="translate(2 1) translate(2 2)" clip-path="url(#translated-instance-clip)"/>
		<rect width="8" height="6" fill="darkcyan"
			transform="rotate(8 20 5) translate(16 2)" clip-path="url(#rotated-instance-clip)"/>
	</svg>`
	combined, err := Render([]byte(combinedSVG), Options{Width: 40, Height: 28})
	if err != nil {
		t.Fatalf("Render(transformed sibling use instances): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 40, Height: 28})
	if err != nil {
		t.Fatalf("Render(transformed explicit references): %v", err)
	}

	combinedPixels, referencePixels := 0, 0
	for y := 0; y < 28; y++ {
		for x := 0; x < 40; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("transformed sibling use clip state differs from explicit references at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				combinedPixels++
			}
			if want.A != 0 {
				referencePixels++
			}
		}
	}
	if combinedPixels == 0 {
		t.Fatal("transformed sibling clip fixture produced no visible pixels")
	}
	if combinedPixels != referencePixels {
		t.Fatalf("visible pixel count = %d, reference = %d", combinedPixels, referencePixels)
	}
}


// L882: transforms nested inside the referenced target must compose with
// each sibling <use> host transform without leaking per-instance clip state.
// Explicit target clones provide the reference rendering for each instance.
func TestUseNestedTargetAndHostTransformsPreserveClipIsolation(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="44" height="30">
		<defs>
			<g id="nested-transform-target" transform="translate(1 1)">
				<g transform="scale(1.25)">
					<rect width="8" height="6" fill="indigo"/>
				</g>
			</g>
			<clipPath id="nested-first-clip" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="3" width="6" height="7"/>
			</clipPath>
			<clipPath id="nested-second-clip" clipPathUnits="userSpaceOnUse">
				<rect x="23" y="4" width="7" height="6"/>
			</clipPath>
		</defs>
		<use href="#nested-transform-target" transform="translate(1 1)"
			clip-path="url(#nested-first-clip)"/>
		<use href="#nested-transform-target" transform="translate(20 2) rotate(6 2 2)"
			clip-path="url(#nested-second-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="44" height="30">
		<defs>
			<clipPath id="nested-first-clip" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="3" width="6" height="7"/>
			</clipPath>
			<clipPath id="nested-second-clip" clipPathUnits="userSpaceOnUse">
				<rect x="23" y="4" width="7" height="6"/>
			</clipPath>
		</defs>
		<g transform="translate(1 1)" clip-path="url(#nested-first-clip)">
			<g transform="translate(1 1)">
				<g transform="scale(1.25)"><rect width="8" height="6" fill="indigo"/></g>
			</g>
		</g>
		<g transform="translate(20 2) rotate(6 2 2)" clip-path="url(#nested-second-clip)">
			<g transform="translate(1 1)">
				<g transform="scale(1.25)"><rect width="8" height="6" fill="indigo"/></g>
			</g>
		</g>
	</svg>`
	combined, err := Render([]byte(combinedSVG), Options{Width: 44, Height: 30})
	if err != nil {
		t.Fatalf("Render(nested target and host transforms): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 44, Height: 30})
	if err != nil {
		t.Fatalf("Render(explicit nested transform references): %v", err)
	}

	visiblePixels := 0
	for y := 0; y < 30; y++ {
		for x := 0; x < 44; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("nested target/host transform or clip context differs from explicit reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				visiblePixels++
			}
		}
	}
	if visiblePixels == 0 {
		t.Fatal("nested transform clip fixture produced no visible pixels")
	}
}


// L883: a clipPath on referenced child content and a separate host clipPath
// must compose for each transformed <use> instance. The reference explicitly
// expands the target tree while retaining the same child and host clips.
func TestUseTransformedInstancesComposeTargetLocalAndHostClips(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32">
		<defs>
			<clipPath id="target-local-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="7" height="5"/>
			</clipPath>
			<clipPath id="first-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="6" y="3" width="8" height="6"/>
			</clipPath>
			<clipPath id="second-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="24" y="5" width="7" height="6"/>
			</clipPath>
			<g id="locally-clipped-transformed-target" transform="translate(1 1)">
				<g transform="scale(1.25)">
					<rect width="9" height="7" fill="darkorange"
						clip-path="url(#target-local-clip)"/>
				</g>
			</g>
		</defs>
		<use href="#locally-clipped-transformed-target" transform="translate(1 1)"
			clip-path="url(#first-host-clip)"/>
		<use href="#locally-clipped-transformed-target" transform="translate(21 3) rotate(5 2 2)"
			clip-path="url(#second-host-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32">
		<defs>
			<clipPath id="target-local-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="7" height="5"/>
			</clipPath>
			<clipPath id="first-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="6" y="3" width="8" height="6"/>
			</clipPath>
			<clipPath id="second-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="24" y="5" width="7" height="6"/>
			</clipPath>
		</defs>
		<g transform="translate(1 1)" clip-path="url(#first-host-clip)">
			<g transform="translate(1 1)">
				<g transform="scale(1.25)">
					<rect width="9" height="7" fill="darkorange"
						clip-path="url(#target-local-clip)"/>
				</g>
			</g>
		</g>
		<g transform="translate(21 3) rotate(5 2 2)" clip-path="url(#second-host-clip)">
			<g transform="translate(1 1)">
				<g transform="scale(1.25)">
					<rect width="9" height="7" fill="darkorange"
						clip-path="url(#target-local-clip)"/>
				</g>
			</g>
		</g>
	</svg>`
	combined, err := Render([]byte(combinedSVG), Options{Width: 48, Height: 32})
	if err != nil {
		t.Fatalf("Render(transformed use with target-local and host clips): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 48, Height: 32})
	if err != nil {
		t.Fatalf("Render(explicit target expansion with nested clips): %v", err)
	}

	visiblePixels := 0
	for y := 0; y < 32; y++ {
		for x := 0; x < 48; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("use target-local and host clip composition differs from explicit expansion at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				visiblePixels++
			}
		}
	}
	if visiblePixels == 0 {
		t.Fatal("nested target-local and host clip fixture produced no visible pixels")
	}

	// The first instance's transformed child-local clip spans approximately
	// x=3.25..12.25, while its host clip spans x=6..14. These probes ensure
	// neither clipping level can be omitted while still matching a blank image.
	for _, tc := range []struct {
		name string
		x, y int
		visible bool
	}{
		{name: "first instance inside both clips", x: 8, y: 5, visible: true},
		{name: "first instance inside child clip only", x: 4, y: 5, visible: false},
		{name: "first instance inside host clip only", x: 13, y: 5, visible: false},
		{name: "first instance outside both clips", x: 15, y: 5, visible: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := combined.RGBAAt(tc.x, tc.y)
			if tc.visible && got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want visible paint in clip intersection", tc.x, tc.y, got)
			}
			if !tc.visible && got.A != 0 {
				t.Errorf("pixel (%d,%d) = %#v, want transparent paint outside clip intersection", tc.x, tc.y, got)
			}
		})
	}
}


// L885: objectBoundingBox clipping on referenced child geometry must compose
// with the userSpaceOnUse clip on its <use> host. The target rectangle has a
// non-origin, non-square bounding box so normalized clip coordinates are
// observably distinct from user-space coordinates.
func TestUseObjectBoundingBoxChildClipIntersectsUserSpaceHostClip(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
		<defs>
			<clipPath id="normalized-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0.2" width="0.5" height="0.6"/>
			</clipPath>
			<clipPath id="user-space-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="7" y="4" width="4" height="4"/>
			</clipPath>
			<g id="non-origin-target">
				<rect x="4" y="3" width="8" height="6" fill="crimson"
					clip-path="url(#normalized-child-clip)"/>
			</g>
		</defs>
		<use href="#non-origin-target" clip-path="url(#user-space-host-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
		<defs>
			<clipPath id="normalized-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0.2" width="0.5" height="0.6"/>
			</clipPath>
			<clipPath id="user-space-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="7" y="4" width="4" height="4"/>
			</clipPath>
		</defs>
		<g clip-path="url(#user-space-host-clip)">
			<rect x="4" y="3" width="8" height="6" fill="crimson"
				clip-path="url(#normalized-child-clip)"/>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 18, Height: 12})
	if err != nil {
		t.Fatalf("Render(mixed-unit nested clip through use): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 18, Height: 12})
	if err != nil {
		t.Fatalf("Render(explicit mixed-unit nested clip reference): %v", err)
	}
	for y := 0; y < 12; y++ {
		for x := 0; x < 18; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("mixed-unit child/host clip differs from explicit expansion at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
	for _, tc := range []struct {
		name string
		x, y int
		visible bool
	}{
		{name: "inside both clips", x: 8, y: 6, visible: true},
		{name: "inside child objectBoundingBox clip only", x: 6, y: 6},
		{name: "inside host userSpaceOnUse clip only", x: 10, y: 6},
		{name: "outside both clips", x: 12, y: 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := combined.RGBAAt(tc.x, tc.y)
			if tc.visible && got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want visible paint in intersection", tc.x, tc.y, got)
			}
			if !tc.visible && got.A != 0 {
				t.Errorf("pixel (%d,%d) = %#v, want transparent paint outside intersection", tc.x, tc.y, got)
			}
		})
	}
}


// L886: mixed objectBoundingBox child clipping and userSpaceOnUse host
// clipping must remain aligned when the <use> instance has both x/y placement
// and a transform. The explicit reference flattens those placements.
func TestUsePositionedTransformedMixedUnitChildAndHostClips(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="22" height="14">
		<defs>
			<clipPath id="positioned-normalized-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0.2" width="0.5" height="0.6"/>
			</clipPath>
			<clipPath id="positioned-user-space-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="7" y="4" width="5" height="5"/>
			</clipPath>
			<g id="positioned-non-origin-target">
				<rect x="4" y="3" width="8" height="6" fill="royalblue"
					clip-path="url(#positioned-normalized-child-clip)"/>
			</g>
		</defs>
		<use href="#positioned-non-origin-target" x="2" y="1"
			transform="translate(1 1)"
			clip-path="url(#positioned-user-space-host-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="22" height="14">
		<defs>
			<clipPath id="positioned-normalized-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0.2" width="0.5" height="0.6"/>
			</clipPath>
			<clipPath id="positioned-user-space-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="7" y="4" width="5" height="5"/>
			</clipPath>
		</defs>
		<g transform="translate(3 2)" clip-path="url(#positioned-user-space-host-clip)">
			<rect x="4" y="3" width="8" height="6" fill="royalblue"
				clip-path="url(#positioned-normalized-child-clip)"/>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 22, Height: 14})
	if err != nil {
		t.Fatalf("Render(positioned transformed mixed-unit use clips): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 22, Height: 14})
	if err != nil {
		t.Fatalf("Render(explicit positioned mixed-unit clip reference): %v", err)
	}
	for y := 0; y < 14; y++ {
		for x := 0; x < 22; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("positioned/transformed mixed-unit clip differs from explicit reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
	for _, tc := range []struct {
		name string
		x, y int
		visible bool
	}{
		{name: "inside transformed intersection", x: 11, y: 7, visible: true},
		{name: "inside transformed child clip only", x: 9, y: 7},
		{name: "inside transformed host clip only", x: 13, y: 7},
		{name: "outside transformed intersection", x: 15, y: 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := combined.RGBAAt(tc.x, tc.y)
			if tc.visible && got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want visible paint in transformed intersection", tc.x, tc.y, got)
			}
			if !tc.visible && got.A != 0 {
				t.Errorf("pixel (%d,%d) = %#v, want transparent paint outside transformed intersection", tc.x, tc.y, got)
			}
		})
	}
}


// L887: a transform on the referenced target subtree composes with the
// objectBoundingBox child clip and the independently transformed <use> host.
func TestUseTransformedTargetPreservesMixedUnitChildAndHostClips(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="15">
		<defs>
			<clipPath id="target-transform-bbox-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0.2" width="0.4" height="0.6"/>
			</clipPath>
			<clipPath id="target-transform-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="7" y="4" width="5" height="5"/>
			</clipPath>
			<g id="transformed-mixed-unit-target" transform="translate(1 0) scale(1.1)">
				<rect x="4" y="3" width="8" height="6" fill="seagreen"
					clip-path="url(#target-transform-bbox-clip)"/>
			</g>
		</defs>
		<use href="#transformed-mixed-unit-target" x="2" y="1"
			transform="translate(1 1)"
			clip-path="url(#target-transform-host-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="15">
		<defs>
			<clipPath id="target-transform-bbox-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0.2" width="0.4" height="0.6"/>
			</clipPath>
			<clipPath id="target-transform-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="7" y="4" width="5" height="5"/>
			</clipPath>
		</defs>
		<g transform="translate(3 2)" clip-path="url(#target-transform-host-clip)">
			<g transform="translate(1 0) scale(1.1)">
				<rect x="4" y="3" width="8" height="6" fill="seagreen"
					clip-path="url(#target-transform-bbox-clip)"/>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 24, Height: 15})
	if err != nil {
		t.Fatalf("Render(transformed target with mixed-unit use clips): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 24, Height: 15})
	if err != nil {
		t.Fatalf("Render(explicit transformed target mixed-unit reference): %v", err)
	}
	for y := 0; y < 15; y++ {
		for x := 0; x < 24; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("transformed target mixed-unit clips differ from explicit reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
	for _, tc := range []struct {
		name string
		x, y int
		visible bool
	}{
		{name: "inside transformed target and host intersection", x: 12, y: 7, visible: true},
		{name: "inside transformed child clip only", x: 9, y: 7},
		{name: "inside host clip only", x: 14, y: 7},
		{name: "outside both transformed clips", x: 16, y: 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := combined.RGBAAt(tc.x, tc.y)
			if tc.visible && got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want visible paint in transformed clip intersection", tc.x, tc.y, got)
			}
			if !tc.visible && got.A != 0 {
				t.Errorf("pixel (%d,%d) = %#v, want transparent paint outside transformed clip intersection", tc.x, tc.y, got)
			}
		})
	}
}


// L888: sibling <use> instances share one transformed target and its
// objectBoundingBox child clip, but each host owns an independent
// userSpaceOnUse clip and placement. Expanded references make clip-state
// leakage between instances observable.
func TestUseSiblingInstancesIsolateMixedUnitHostClips(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="34" height="15">
		<defs>
			<clipPath id="shared-target-bbox-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0.2" width="0.4" height="0.6"/>
			</clipPath>
			<clipPath id="first-sibling-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="9" y="6" width="8" height="5"/>
			</clipPath>
			<clipPath id="second-sibling-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="6" y="6" width="8" height="5"/>
			</clipPath>
			<g id="shared-transformed-bbox-target" transform="translate(1 0) scale(1.1)">
				<rect x="4" y="3" width="8" height="6" fill="mediumvioletred"
					clip-path="url(#shared-target-bbox-clip)"/>
			</g>
		</defs>
		<use href="#shared-transformed-bbox-target" x="2" y="1"
			transform="translate(1 1)" clip-path="url(#first-sibling-host-clip)"/>
		<use href="#shared-transformed-bbox-target" x="14" y="1"
			transform="translate(1 1)" clip-path="url(#second-sibling-host-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="34" height="15">
		<defs>
			<clipPath id="shared-target-bbox-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0.2" width="0.4" height="0.6"/>
			</clipPath>
			<clipPath id="first-sibling-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="9" y="6" width="8" height="5"/>
			</clipPath>
			<clipPath id="second-sibling-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="6" y="6" width="8" height="5"/>
			</clipPath>
		</defs>
		<g transform="translate(3 2)" clip-path="url(#first-sibling-host-clip)">
			<g transform="translate(1 0) scale(1.1)">
				<rect x="4" y="3" width="8" height="6" fill="mediumvioletred"
					clip-path="url(#shared-target-bbox-clip)"/>
			</g>
		</g>
		<g transform="translate(15 2)" clip-path="url(#second-sibling-host-clip)">
			<g transform="translate(1 0) scale(1.1)">
				<rect x="4" y="3" width="8" height="6" fill="mediumvioletred"
					clip-path="url(#shared-target-bbox-clip)"/>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 34, Height: 15})
	if err != nil {
		t.Fatalf("Render(sibling use instances with isolated mixed-unit clips): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 34, Height: 15})
	if err != nil {
		t.Fatalf("Render(independently expanded sibling mixed-unit references): %v", err)
	}
	for y := 0; y < 15; y++ {
		for x := 0; x < 34; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("sibling instance clip isolation differs from explicit references at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
	for _, tc := range []struct {
		name string
		x, y int
		visible bool
	}{
		{name: "first instance intersection", x: 12, y: 8, visible: true},
		{name: "first instance host-only edge", x: 16, y: 7},
		{name: "second instance intersection", x: 25, y: 9, visible: true},
		{name: "second instance host-only edge", x: 28, y: 7},
		{name: "gap between sibling host clips", x: 19, y: 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := combined.RGBAAt(tc.x, tc.y)
			if tc.visible && got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want visible paint in this instance's clip intersection", tc.x, tc.y, got)
			}
			if !tc.visible && got.A != 0 {
				t.Errorf("pixel (%d,%d) = %#v, want transparent paint outside this instance's child/host intersection", tc.x, tc.y, got)
			}
		})
	}
}


// L889: a host clip reused by the first and third sibling instances must not
// be replaced by the distinct middle host clip during instance traversal.
func TestUseThreeSiblingInstancesPreserveRepeatedAndDistinctMixedUnitClips(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="36" height="15">
		<defs>
			<clipPath id="three-instance-shared-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0.2" width="0.4" height="0.6"/>
			</clipPath>
			<clipPath id="three-instance-reused-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="6" y="4" width="8" height="5"/>
			</clipPath>
			<clipPath id="three-instance-middle-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="5" y="4" width="7" height="5"/>
			</clipPath>
			<g id="three-instance-shared-target" transform="translate(1 0) scale(1.1)">
				<rect x="4" y="3" width="8" height="6" fill="darkcyan"
					clip-path="url(#three-instance-shared-child-clip)"/>
			</g>
		</defs>
		<use href="#three-instance-shared-target" x="2" y="1"
			transform="translate(1 1)" clip-path="url(#three-instance-reused-host-clip)"/>
		<use href="#three-instance-shared-target" x="10" y="1"
			transform="translate(1 1)" clip-path="url(#three-instance-middle-host-clip)"/>
		<use href="#three-instance-shared-target" x="18" y="1"
			transform="translate(1 1)" clip-path="url(#three-instance-reused-host-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="36" height="15">
		<defs>
			<clipPath id="three-instance-shared-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0.2" width="0.4" height="0.6"/>
			</clipPath>
			<clipPath id="three-instance-reused-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="6" y="4" width="8" height="5"/>
			</clipPath>
			<clipPath id="three-instance-middle-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="5" y="4" width="7" height="5"/>
			</clipPath>
		</defs>
		<g transform="translate(3 2)" clip-path="url(#three-instance-reused-host-clip)">
			<g transform="translate(1 0) scale(1.1)">
				<rect x="4" y="3" width="8" height="6" fill="darkcyan"
					clip-path="url(#three-instance-shared-child-clip)"/>
			</g>
		</g>
		<g transform="translate(11 2)" clip-path="url(#three-instance-middle-host-clip)">
			<g transform="translate(1 0) scale(1.1)">
				<rect x="4" y="3" width="8" height="6" fill="darkcyan"
					clip-path="url(#three-instance-shared-child-clip)"/>
			</g>
		</g>
		<g transform="translate(19 2)" clip-path="url(#three-instance-reused-host-clip)">
			<g transform="translate(1 0) scale(1.1)">
				<rect x="4" y="3" width="8" height="6" fill="darkcyan"
					clip-path="url(#three-instance-shared-child-clip)"/>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 36, Height: 15})
	if err != nil {
		t.Fatalf("Render(three sibling instances with repeated and distinct clips): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 36, Height: 15})
	if err != nil {
		t.Fatalf("Render(expanded three-instance clip references): %v", err)
	}
	for y := 0; y < 15; y++ {
		for x := 0; x < 36; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("three-instance repeated/distinct clip state differs from explicit references at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
	for _, tc := range []struct {
		name string
		x, y int
		visible bool
	}{
		{name: "first instance with shared host clip", x: 12, y: 7, visible: true},
		{name: "middle instance with distinct host clip", x: 20, y: 7, visible: true},
		{name: "third instance reusing first host clip", x: 28, y: 7, visible: true},
		{name: "gap after first instance", x: 16, y: 7},
		{name: "gap after middle instance", x: 24, y: 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := combined.RGBAAt(tc.x, tc.y)
			if tc.visible && got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want visible paint for this sibling instance", tc.x, tc.y, got)
			}
			if !tc.visible && got.A != 0 {
				t.Errorf("pixel (%d,%d) = %#v, want transparent inter-instance gap", tc.x, tc.y, got)
			}
		})
	}
}


// L890: host transform lists deliberately combine translation and rotation,
// whose order is non-commutative. The first and third instances reuse a host
// clip while the middle instance uses a distinct clip.
func TestUseSiblingMixedUnitClipsWithNonCommutingHostTransforms(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="52" height="20">
		<defs>
			<clipPath id="rotated-shared-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0.2" width="0.4" height="0.6"/>
			</clipPath>
			<clipPath id="rotated-reused-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="52" height="20"/>
			</clipPath>
			<clipPath id="rotated-middle-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="5" y="4" width="9" height="9"/>
			</clipPath>
			<g id="rotated-shared-mixed-unit-target" transform="translate(1 0) scale(1.1)">
				<rect x="4" y="3" width="8" height="6" fill="darkslateblue"
					clip-path="url(#rotated-shared-child-clip)"/>
			</g>
		</defs>
		<use href="#rotated-shared-mixed-unit-target"
			transform="translate(3 2) rotate(8 0 0)"
			clip-path="url(#rotated-reused-host-clip)"/>
		<use href="#rotated-shared-mixed-unit-target"
			transform="translate(18 2) rotate(-6 0 0)"
			clip-path="url(#rotated-middle-host-clip)"/>
		<use href="#rotated-shared-mixed-unit-target"
			transform="translate(33 2) rotate(8 0 0)"
			clip-path="url(#rotated-reused-host-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="52" height="20">
		<defs>
			<clipPath id="rotated-shared-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.25" y="0.2" width="0.4" height="0.6"/>
			</clipPath>
			<clipPath id="rotated-reused-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="52" height="20"/>
			</clipPath>
			<clipPath id="rotated-middle-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="5" y="4" width="9" height="9"/>
			</clipPath>
		</defs>
		<g transform="translate(3 2) rotate(8 0 0)" clip-path="url(#rotated-reused-host-clip)">
			<g transform="translate(1 0) scale(1.1)">
				<rect x="4" y="3" width="8" height="6" fill="darkslateblue"
					clip-path="url(#rotated-shared-child-clip)"/>
			</g>
		</g>
		<g transform="translate(18 2) rotate(-6 0 0)" clip-path="url(#rotated-middle-host-clip)">
			<g transform="translate(1 0) scale(1.1)">
				<rect x="4" y="3" width="8" height="6" fill="darkslateblue"
					clip-path="url(#rotated-shared-child-clip)"/>
			</g>
		</g>
		<g transform="translate(33 2) rotate(8 0 0)" clip-path="url(#rotated-reused-host-clip)">
			<g transform="translate(1 0) scale(1.1)">
				<rect x="4" y="3" width="8" height="6" fill="darkslateblue"
					clip-path="url(#rotated-shared-child-clip)"/>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 52, Height: 20})
	if err != nil {
		t.Fatalf("Render(sibling use mixed-unit clips with non-commuting transforms): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 52, Height: 20})
	if err != nil {
		t.Fatalf("Render(expanded references with non-commuting transforms): %v", err)
	}
	visiblePixels := 0
	for y := 0; y < 20; y++ {
		for x := 0; x < 52; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("non-commuting sibling transform clip result differs from explicit references at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				visiblePixels++
			}
		}
	}
	if visiblePixels == 0 {
		t.Fatal("non-commuting transformed sibling fixture produced no visible pixels")
	}
	for _, tc := range []struct {
		name string
		x, y int
		visible bool
	}{
		{name: "first rotated instance", x: 11, y: 9, visible: true},
		{name: "middle rotated instance", x: 27, y: 8, visible: true},
		{name: "third rotated instance reusing first clip", x: 41, y: 9, visible: true},
		{name: "gap between first and middle instances", x: 18, y: 9},
		{name: "gap between middle and third instances", x: 34, y: 9},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := combined.RGBAAt(tc.x, tc.y)
			if tc.visible && got.A < 240 {
				t.Errorf("pixel (%d,%d) = %#v, want visible paint for transformed instance", tc.x, tc.y, got)
			}
			if !tc.visible && got.A != 0 {
				t.Errorf("pixel (%d,%d) = %#v, want transparent transformed inter-instance gap", tc.x, tc.y, got)
			}
		})
	}
}


// L891: translation-then-rotation and rotation-then-translation produce
// different matrices. Explicit references retain each transform-list order.
func TestUseTransformListOrderPreservesMixedUnitClipGeometry(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="42" height="28">
		<defs>
			<clipPath id="ordered-transform-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.2" y="0.15" width="0.6" height="0.7"/>
			</clipPath>
			<clipPath id="ordered-transform-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="42" height="28"/>
			</clipPath>
			<g id="ordered-transform-target" transform="scale(1.1)">
				<rect x="3" y="2" width="9" height="7" fill="darkgoldenrod"
					clip-path="url(#ordered-transform-child-clip)"/>
			</g>
		</defs>
		<use href="#ordered-transform-target"
			transform="translate(4 3) rotate(20 0 0)"
			clip-path="url(#ordered-transform-host-clip)"/>
		<use href="#ordered-transform-target"
			transform="rotate(20 0 0) translate(24 3)"
			clip-path="url(#ordered-transform-host-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="42" height="28">
		<defs>
			<clipPath id="ordered-transform-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.2" y="0.15" width="0.6" height="0.7"/>
			</clipPath>
			<clipPath id="ordered-transform-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="42" height="28"/>
			</clipPath>
		</defs>
		<g transform="translate(4 3) rotate(20 0 0)" clip-path="url(#ordered-transform-host-clip)">
			<g transform="scale(1.1)">
				<rect x="3" y="2" width="9" height="7" fill="darkgoldenrod"
					clip-path="url(#ordered-transform-child-clip)"/>
			</g>
		</g>
		<g transform="rotate(20 0 0) translate(24 3)" clip-path="url(#ordered-transform-host-clip)">
			<g transform="scale(1.1)">
				<rect x="3" y="2" width="9" height="7" fill="darkgoldenrod"
					clip-path="url(#ordered-transform-child-clip)"/>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 42, Height: 28})
	if err != nil {
		t.Fatalf("Render(mixed-unit clips with ordered transform lists): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 42, Height: 28})
	if err != nil {
		t.Fatalf("Render(explicit ordered transform references): %v", err)
	}
	leftPixels, rightPixels := 0, 0
	for y := 0; y < 28; y++ {
		for x := 0; x < 42; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("transform-list order differs from explicit reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				if x < 21 {
					leftPixels++
				} else {
					rightPixels++
				}
			}
		}
	}
	if leftPixels == 0 || rightPixels == 0 {
		t.Fatalf("ordered transform instances must both paint: left=%d right=%d", leftPixels, rightPixels)
	}
}


// L892: non-zero rotation centers and distinct userSpaceOnUse host clips
// exercise each sibling instance's local coordinate system independently.
func TestUseNonZeroRotationCentersKeepHostClipsInstanceLocal(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="48" height="30">
		<defs>
			<clipPath id="rotation-center-shared-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.2" y="0.15" width="0.6" height="0.7"/>
			</clipPath>
			<clipPath id="rotation-center-first-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="2" width="6" height="6"/>
			</clipPath>
			<clipPath id="rotation-center-second-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="6" y="2" width="6" height="6"/>
			</clipPath>
			<g id="rotation-center-shared-target" transform="scale(1.1)">
				<rect x="3" y="2" width="9" height="7" fill="teal"
					clip-path="url(#rotation-center-shared-child-clip)"/>
			</g>
		</defs>
		<use href="#rotation-center-shared-target"
			transform="translate(5 7) rotate(25 8 6)"
			clip-path="url(#rotation-center-first-host-clip)"/>
		<use href="#rotation-center-shared-target"
			transform="translate(27 7) rotate(-18 8 6)"
			clip-path="url(#rotation-center-second-host-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="48" height="30">
		<defs>
			<clipPath id="rotation-center-shared-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.2" y="0.15" width="0.6" height="0.7"/>
			</clipPath>
			<clipPath id="rotation-center-first-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="2" width="6" height="6"/>
			</clipPath>
			<clipPath id="rotation-center-second-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="6" y="2" width="6" height="6"/>
			</clipPath>
		</defs>
		<g transform="translate(5 7) rotate(25 8 6)" clip-path="url(#rotation-center-first-host-clip)">
			<g transform="scale(1.1)">
				<rect x="3" y="2" width="9" height="7" fill="teal"
					clip-path="url(#rotation-center-shared-child-clip)"/>
			</g>
		</g>
		<g transform="translate(27 7) rotate(-18 8 6)" clip-path="url(#rotation-center-second-host-clip)">
			<g transform="scale(1.1)">
				<rect x="3" y="2" width="9" height="7" fill="teal"
					clip-path="url(#rotation-center-shared-child-clip)"/>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 48, Height: 30})
	if err != nil {
		t.Fatalf("Render(non-zero rotation centers with instance-local host clips): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 48, Height: 30})
	if err != nil {
		t.Fatalf("Render(explicit non-zero rotation center references): %v", err)
	}
	firstPixels, secondPixels := 0, 0
	for y := 0; y < 30; y++ {
		for x := 0; x < 48; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("instance-local host clip differs from explicit reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				if x < 24 {
					firstPixels++
				} else {
					secondPixels++
				}
			}
		}
	}
	if firstPixels == 0 || secondPixels == 0 {
		t.Fatalf("both independently clipped instances must paint: first=%d second=%d", firstPixels, secondPixels)
	}
}


// L893: sibling instances combine non-zero rotation centers with different
// transform-list orders and instance-specific userSpaceOnUse host clips.
func TestUseRotationCentersAndTransformOrderKeepMixedUnitClipsAligned(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="56" height="36">
		<defs>
			<clipPath id="rotation-order-shared-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.2" y="0.15" width="0.6" height="0.7"/>
			</clipPath>
			<clipPath id="rotation-order-first-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="2" width="6" height="6"/>
			</clipPath>
			<clipPath id="rotation-order-second-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="6" y="2" width="6" height="6"/>
			</clipPath>
			<g id="rotation-order-shared-target" transform="scale(1.1)">
				<rect x="3" y="2" width="9" height="7" fill="saddlebrown"
					clip-path="url(#rotation-order-shared-child-clip)"/>
			</g>
		</defs>
		<use href="#rotation-order-shared-target"
			transform="translate(6 8) rotate(22 8 6)"
			clip-path="url(#rotation-order-first-host-clip)"/>
		<use href="#rotation-order-shared-target"
			transform="rotate(-17 8 6) translate(34 8)"
			clip-path="url(#rotation-order-second-host-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="56" height="36">
		<defs>
			<clipPath id="rotation-order-shared-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.2" y="0.15" width="0.6" height="0.7"/>
			</clipPath>
			<clipPath id="rotation-order-first-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="2" width="6" height="6"/>
			</clipPath>
			<clipPath id="rotation-order-second-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="6" y="2" width="6" height="6"/>
			</clipPath>
		</defs>
		<g transform="translate(6 8) rotate(22 8 6)" clip-path="url(#rotation-order-first-host-clip)">
			<g transform="scale(1.1)">
				<rect x="3" y="2" width="9" height="7" fill="saddlebrown"
					clip-path="url(#rotation-order-shared-child-clip)"/>
			</g>
		</g>
		<g transform="rotate(-17 8 6) translate(34 8)" clip-path="url(#rotation-order-second-host-clip)">
			<g transform="scale(1.1)">
				<rect x="3" y="2" width="9" height="7" fill="saddlebrown"
					clip-path="url(#rotation-order-shared-child-clip)"/>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 56, Height: 36})
	if err != nil {
		t.Fatalf("Render(rotation centers and transform order with mixed clips): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 56, Height: 36})
	if err != nil {
		t.Fatalf("Render(explicit rotation center transform-order references): %v", err)
	}
	firstPixels, secondPixels := 0, 0
	for y := 0; y < 36; y++ {
		for x := 0; x < 56; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("rotation center/transform order clip result differs from reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				if x < 28 {
					firstPixels++
				} else {
					secondPixels++
				}
			}
		}
	}
	if firstPixels == 0 || secondPixels == 0 {
		t.Fatalf("both transform-order instances must paint: first=%d second=%d", firstPixels, secondPixels)
	}
}


// L894: three instances reuse one transformed target; the outer instances
// share a host clip while the middle instance has its own clip and matrix.
func TestUseThreeSiblingRotationTransformsIsolateRepeatedHostClip(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="60" height="36">
		<defs>
			<clipPath id="three-rotation-shared-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.2" y="0.15" width="0.6" height="0.7"/>
			</clipPath>
			<clipPath id="three-rotation-reused-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="2" width="6" height="6"/>
			</clipPath>
			<clipPath id="three-rotation-middle-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="6" y="2" width="6" height="6"/>
			</clipPath>
			<g id="three-rotation-shared-target" transform="scale(1.1)">
				<rect x="3" y="2" width="9" height="7" fill="indigo"
					clip-path="url(#three-rotation-shared-child-clip)"/>
			</g>
		</defs>
		<use href="#three-rotation-shared-target"
			transform="translate(3 8) rotate(15 8 6)"
			clip-path="url(#three-rotation-reused-host-clip)"/>
		<use href="#three-rotation-shared-target"
			transform="rotate(-12 8 6) translate(22 8)"
			clip-path="url(#three-rotation-middle-host-clip)"/>
		<use href="#three-rotation-shared-target"
			transform="translate(41 8) rotate(18 8 6)"
			clip-path="url(#three-rotation-reused-host-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="60" height="36">
		<defs>
			<clipPath id="three-rotation-shared-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.2" y="0.15" width="0.6" height="0.7"/>
			</clipPath>
			<clipPath id="three-rotation-reused-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="2" width="6" height="6"/>
			</clipPath>
			<clipPath id="three-rotation-middle-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="6" y="2" width="6" height="6"/>
			</clipPath>
		</defs>
		<g transform="translate(3 8) rotate(15 8 6)" clip-path="url(#three-rotation-reused-host-clip)">
			<g transform="scale(1.1)">
				<rect x="3" y="2" width="9" height="7" fill="indigo"
					clip-path="url(#three-rotation-shared-child-clip)"/>
			</g>
		</g>
		<g transform="rotate(-12 8 6) translate(22 8)" clip-path="url(#three-rotation-middle-host-clip)">
			<g transform="scale(1.1)">
				<rect x="3" y="2" width="9" height="7" fill="indigo"
					clip-path="url(#three-rotation-shared-child-clip)"/>
			</g>
		</g>
		<g transform="translate(41 8) rotate(18 8 6)" clip-path="url(#three-rotation-reused-host-clip)">
			<g transform="scale(1.1)">
				<rect x="3" y="2" width="9" height="7" fill="indigo"
					clip-path="url(#three-rotation-shared-child-clip)"/>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 60, Height: 36})
	if err != nil {
		t.Fatalf("Render(three sibling instances with repeated rotated host clip): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 60, Height: 36})
	if err != nil {
		t.Fatalf("Render(explicit three-instance rotated clip references): %v", err)
	}
	instancePixels := [3]int{}
	for y := 0; y < 36; y++ {
		for x := 0; x < 60; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("three-instance rotation/clip isolation differs from reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				switch {
				case x < 20:
					instancePixels[0]++
				case x < 40:
					instancePixels[1]++
				default:
					instancePixels[2]++
				}
			}
		}
	}
	for i, count := range instancePixels {
		if count == 0 {
			t.Errorf("instance %d produced no visible pixels", i+1)
		}
	}
}


// L895: nested use instances retain inner and outer mixed-unit clip
// intersections independently across sibling branches.
func TestNestedUseKeepsInnerOuterMixedUnitClipsIsolated(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="40">
		<defs>
			<clipPath id="nested-use-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.15" y="0.2" width="0.7" height="0.6"/>
			</clipPath>
			<clipPath id="nested-use-inner-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="2" width="8" height="7"/>
			</clipPath>
			<clipPath id="nested-use-first-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="15" height="13"/>
			</clipPath>
			<clipPath id="nested-use-second-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="1" width="15" height="13"/>
			</clipPath>
			<g id="nested-use-leaf-target">
				<rect x="2" y="2" width="10" height="9" fill="darkslateblue"
					clip-path="url(#nested-use-child-clip)"/>
			</g>
			<g id="nested-use-middle-target">
				<use href="#nested-use-leaf-target" transform="translate(1 1)"
					clip-path="url(#nested-use-inner-host-clip)"/>
			</g>
		</defs>
		<use href="#nested-use-middle-target" transform="translate(5 8)"
			clip-path="url(#nested-use-first-outer-clip)"/>
		<use href="#nested-use-middle-target" transform="translate(35 8)"
			clip-path="url(#nested-use-second-outer-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="40">
		<defs>
			<clipPath id="nested-use-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.15" y="0.2" width="0.7" height="0.6"/>
			</clipPath>
			<clipPath id="nested-use-inner-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="2" width="8" height="7"/>
			</clipPath>
			<clipPath id="nested-use-first-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="15" height="13"/>
			</clipPath>
			<clipPath id="nested-use-second-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="1" width="15" height="13"/>
			</clipPath>
		</defs>
		<g transform="translate(5 8)" clip-path="url(#nested-use-first-outer-clip)">
			<g transform="translate(1 1)" clip-path="url(#nested-use-inner-host-clip)">
				<rect x="2" y="2" width="10" height="9" fill="darkslateblue"
					clip-path="url(#nested-use-child-clip)"/>
			</g>
		</g>
		<g transform="translate(35 8)" clip-path="url(#nested-use-second-outer-clip)">
			<g transform="translate(1 1)" clip-path="url(#nested-use-inner-host-clip)">
				<rect x="2" y="2" width="10" height="9" fill="darkslateblue"
					clip-path="url(#nested-use-child-clip)"/>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 64, Height: 40})
	if err != nil {
		t.Fatalf("Render(nested use with inner and outer mixed-unit clips): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 64, Height: 40})
	if err != nil {
		t.Fatalf("Render(explicit nested-use clip intersections): %v", err)
	}
	branchPixels := [2]int{}
	for y := 0; y < 40; y++ {
		for x := 0; x < 64; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("nested-use clip intersection differs from expanded reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				if x < 32 {
					branchPixels[0]++
				} else {
					branchPixels[1]++
				}
			}
		}
	}
	if branchPixels[0] == 0 || branchPixels[1] == 0 {
		t.Fatalf("both nested-use branches must paint independently: first=%d second=%d", branchPixels[0], branchPixels[1])
	}
}


// L896: nested instances combine an inner non-zero-center rotation with
// differently ordered outer sibling transforms and separate host clips.
func TestNestedUseInnerRotationAndOuterTransformOrderPreserveClips(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="68" height="42">
		<defs>
			<clipPath id="nested-order-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.15" y="0.2" width="0.7" height="0.6"/>
			</clipPath>
			<clipPath id="nested-order-inner-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="2" width="9" height="8"/>
			</clipPath>
			<clipPath id="nested-order-first-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="17" height="15"/>
			</clipPath>
			<clipPath id="nested-order-second-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="1" width="17" height="15"/>
			</clipPath>
			<g id="nested-order-leaf">
				<rect x="2" y="2" width="11" height="10" fill="darkcyan"
					clip-path="url(#nested-order-child-clip)"/>
			</g>
			<g id="nested-order-middle">
				<use href="#nested-order-leaf" transform="translate(1 1) rotate(12 6 5)"
					clip-path="url(#nested-order-inner-host-clip)"/>
			</g>
		</defs>
		<use href="#nested-order-middle" transform="translate(6 9) rotate(14 8 7)"
			clip-path="url(#nested-order-first-outer-clip)"/>
		<use href="#nested-order-middle" transform="rotate(-11 8 7) translate(37 9)"
			clip-path="url(#nested-order-second-outer-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="68" height="42">
		<defs>
			<clipPath id="nested-order-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.15" y="0.2" width="0.7" height="0.6"/>
			</clipPath>
			<clipPath id="nested-order-inner-host-clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="2" width="9" height="8"/>
			</clipPath>
			<clipPath id="nested-order-first-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="17" height="15"/>
			</clipPath>
			<clipPath id="nested-order-second-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="1" width="17" height="15"/>
			</clipPath>
		</defs>
		<g transform="translate(6 9) rotate(14 8 7)" clip-path="url(#nested-order-first-outer-clip)">
			<g transform="translate(1 1) rotate(12 6 5)" clip-path="url(#nested-order-inner-host-clip)">
				<rect x="2" y="2" width="11" height="10" fill="darkcyan"
					clip-path="url(#nested-order-child-clip)"/>
			</g>
		</g>
		<g transform="rotate(-11 8 7) translate(37 9)" clip-path="url(#nested-order-second-outer-clip)">
			<g transform="translate(1 1) rotate(12 6 5)" clip-path="url(#nested-order-inner-host-clip)">
				<rect x="2" y="2" width="11" height="10" fill="darkcyan"
					clip-path="url(#nested-order-child-clip)"/>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 68, Height: 42})
	if err != nil {
		t.Fatalf("Render(nested use with inner rotation and outer transform order): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 68, Height: 42})
	if err != nil {
		t.Fatalf("Render(explicit nested transform-order references): %v", err)
	}
	branchPixels := [2]int{}
	for y := 0; y < 42; y++ {
		for x := 0; x < 68; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("nested transform/clip result differs from explicit reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				if x < 34 {
					branchPixels[0]++
				} else {
					branchPixels[1]++
				}
			}
		}
	}
	if branchPixels[0] == 0 || branchPixels[1] == 0 {
		t.Fatalf("both nested transformed branches must paint: first=%d second=%d", branchPixels[0], branchPixels[1])
	}
}


// L897: three outer branches exercise reuse of the first host clip after
// a differently transformed middle branch, around one transformed inner use.
func TestNestedUseThreeOuterBranchesReuseHostClipWithoutStateLeak(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="84" height="44">
		<defs>
			<clipPath id="nested-three-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.15" y="0.2" width="0.7" height="0.6"/>
			</clipPath>
			<clipPath id="nested-three-inner-clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="2" width="9" height="8"/>
			</clipPath>
			<clipPath id="nested-three-reused-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="17" height="15"/>
			</clipPath>
			<clipPath id="nested-three-middle-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="1" width="17" height="15"/>
			</clipPath>
			<g id="nested-three-leaf">
				<rect x="2" y="2" width="11" height="10" fill="darkorange"
					clip-path="url(#nested-three-child-clip)"/>
			</g>
			<g id="nested-three-middle">
				<use href="#nested-three-leaf" transform="translate(1 1) rotate(12 6 5)"
					clip-path="url(#nested-three-inner-clip)"/>
			</g>
		</defs>
		<use href="#nested-three-middle" transform="translate(5 9) rotate(10 8 7)"
			clip-path="url(#nested-three-reused-outer-clip)"/>
		<use href="#nested-three-middle" transform="rotate(-11 8 7) translate(32 9)"
			clip-path="url(#nested-three-middle-outer-clip)"/>
		<use href="#nested-three-middle" transform="translate(59 9) rotate(18 8 7)"
			clip-path="url(#nested-three-reused-outer-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="84" height="44">
		<defs>
			<clipPath id="nested-three-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.15" y="0.2" width="0.7" height="0.6"/>
			</clipPath>
			<clipPath id="nested-three-inner-clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="2" width="9" height="8"/>
			</clipPath>
			<clipPath id="nested-three-reused-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="17" height="15"/>
			</clipPath>
			<clipPath id="nested-three-middle-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="1" width="17" height="15"/>
			</clipPath>
		</defs>
		<g transform="translate(5 9) rotate(10 8 7)" clip-path="url(#nested-three-reused-outer-clip)">
			<g transform="translate(1 1) rotate(12 6 5)" clip-path="url(#nested-three-inner-clip)">
				<rect x="2" y="2" width="11" height="10" fill="darkorange"
					clip-path="url(#nested-three-child-clip)"/>
			</g>
		</g>
		<g transform="rotate(-11 8 7) translate(32 9)" clip-path="url(#nested-three-middle-outer-clip)">
			<g transform="translate(1 1) rotate(12 6 5)" clip-path="url(#nested-three-inner-clip)">
				<rect x="2" y="2" width="11" height="10" fill="darkorange"
					clip-path="url(#nested-three-child-clip)"/>
			</g>
		</g>
		<g transform="translate(59 9) rotate(18 8 7)" clip-path="url(#nested-three-reused-outer-clip)">
			<g transform="translate(1 1) rotate(12 6 5)" clip-path="url(#nested-three-inner-clip)">
				<rect x="2" y="2" width="11" height="10" fill="darkorange"
					clip-path="url(#nested-three-child-clip)"/>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 84, Height: 44})
	if err != nil {
		t.Fatalf("Render(three nested-use branches with reused outer clip): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 84, Height: 44})
	if err != nil {
		t.Fatalf("Render(explicit three-branch nested clip references): %v", err)
	}
	branchPixels := [3]int{}
	for y := 0; y < 44; y++ {
		for x := 0; x < 84; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("nested branch clip reuse differs from explicit reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				switch {
				case x < 28:
					branchPixels[0]++
				case x < 56:
					branchPixels[1]++
				default:
					branchPixels[2]++
				}
			}
		}
	}
	for i, count := range branchPixels {
		if count == 0 {
			t.Errorf("nested branch %d produced no visible pixels", i+1)
		}
	}
}


// L898: non-zero-center transforms are composed through the nested use tree;
// the outer transform-list order varies while the first/third host clip is reused.
func TestNestedUseNonZeroCenterTransformsPreserveThreeBranchClipIsolation(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="84" height="44">
		<defs>
			<clipPath id="nested-four-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.15" y="0.2" width="0.7" height="0.6"/>
			</clipPath>
			<clipPath id="nested-four-inner-clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="2" width="9" height="8"/>
			</clipPath>
			<clipPath id="nested-four-reused-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="17" height="15"/>
			</clipPath>
			<clipPath id="nested-four-middle-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="1" width="17" height="15"/>
			</clipPath>
			<g id="nested-four-leaf">
				<rect x="2" y="2" width="11" height="10" fill="darkorange"
					clip-path="url(#nested-four-child-clip)"/>
			</g>
			<g id="nested-four-middle">
				<use href="#nested-four-leaf" transform="rotate(-9 6 5) translate(1 1)"
					clip-path="url(#nested-four-inner-clip)"/>
			</g>
		</defs>
		<use href="#nested-four-middle" transform="translate(5 9) rotate(13 8 7)"
			clip-path="url(#nested-four-reused-outer-clip)"/>
		<use href="#nested-four-middle" transform="translate(32 9) rotate(-16 8 7)"
			clip-path="url(#nested-four-middle-outer-clip)"/>
		<use href="#nested-four-middle" transform="translate(59 9) rotate(21 8 7)"
			clip-path="url(#nested-four-reused-outer-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="84" height="44">
		<defs>
			<clipPath id="nested-four-child-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.15" y="0.2" width="0.7" height="0.6"/>
			</clipPath>
			<clipPath id="nested-four-inner-clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="2" width="9" height="8"/>
			</clipPath>
			<clipPath id="nested-four-reused-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="17" height="15"/>
			</clipPath>
			<clipPath id="nested-four-middle-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="4" y="1" width="17" height="15"/>
			</clipPath>
		</defs>
		<g transform="translate(5 9) rotate(13 8 7)" clip-path="url(#nested-four-reused-outer-clip)">
			<g transform="rotate(-9 6 5) translate(1 1)" clip-path="url(#nested-four-inner-clip)">
				<rect x="2" y="2" width="11" height="10" fill="darkorange"
					clip-path="url(#nested-four-child-clip)"/>
			</g>
		</g>
		<g transform="translate(32 9) rotate(-16 8 7)" clip-path="url(#nested-four-middle-outer-clip)">
			<g transform="rotate(-9 6 5) translate(1 1)" clip-path="url(#nested-four-inner-clip)">
				<rect x="2" y="2" width="11" height="10" fill="darkorange"
					clip-path="url(#nested-four-child-clip)"/>
			</g>
		</g>
		<g transform="translate(59 9) rotate(21 8 7)" clip-path="url(#nested-four-reused-outer-clip)">
			<g transform="rotate(-9 6 5) translate(1 1)" clip-path="url(#nested-four-inner-clip)">
				<rect x="2" y="2" width="11" height="10" fill="darkorange"
					clip-path="url(#nested-four-child-clip)"/>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 84, Height: 44})
	if err != nil {
		t.Fatalf("Render(three nested-use branches with reused outer clip): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 84, Height: 44})
	if err != nil {
		t.Fatalf("Render(explicit three-branch nested clip references): %v", err)
	}
	branchPixels := [3]int{}
	for y := 0; y < 44; y++ {
		for x := 0; x < 84; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("nested branch clip reuse differs from explicit reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				switch {
				case x < 28:
					branchPixels[0]++
				case x < 56:
					branchPixels[1]++
				default:
					branchPixels[2]++
				}
			}
		}
	}
	for i, count := range branchPixels {
		if count == 0 {
			t.Errorf("nested branch %d produced no visible pixels", i+1)
		}
	}
}


// L899: nested <use> instances reference an SVG viewport with a non-zero
// viewBox origin and non-default preserveAspectRatio alignment.
func TestNestedUseReferencedSVGViewportPreservesViewBoxAndClips(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="96" height="48">
		<defs>
			<clipPath id="nested-viewport-leaf-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.1" y="0.15" width="0.8" height="0.7"/>
			</clipPath>
			<clipPath id="nested-viewport-inner-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="25" height="19"/>
			</clipPath>
			<clipPath id="nested-viewport-first-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="29" height="23"/>
			</clipPath>
			<clipPath id="nested-viewport-second-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="0" width="29" height="23"/>
			</clipPath>
			<svg id="nested-viewport-source" x="0" y="0" width="24" height="18"
				viewBox="10 20 12 8" preserveAspectRatio="xMaxYMid meet">
				<rect x="10" y="20" width="12" height="8" fill="mediumseagreen"
					clip-path="url(#nested-viewport-leaf-clip)"/>
			</svg>
			<g id="nested-viewport-middle">
				<use href="#nested-viewport-source" x="1" y="1" width="24" height="18"
					clip-path="url(#nested-viewport-inner-clip)"/>
			</g>
		</defs>
		<use href="#nested-viewport-middle" x="5" y="7"
			clip-path="url(#nested-viewport-first-outer-clip)"/>
		<use href="#nested-viewport-middle" x="53" y="7"
			clip-path="url(#nested-viewport-second-outer-clip)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="96" height="48">
		<defs>
			<clipPath id="nested-viewport-leaf-clip" clipPathUnits="objectBoundingBox">
				<rect x="0.1" y="0.15" width="0.8" height="0.7"/>
			</clipPath>
			<clipPath id="nested-viewport-inner-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="25" height="19"/>
			</clipPath>
			<clipPath id="nested-viewport-first-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="29" height="23"/>
			</clipPath>
			<clipPath id="nested-viewport-second-outer-clip" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="0" width="29" height="23"/>
			</clipPath>
		</defs>
		<g transform="translate(5 7)" clip-path="url(#nested-viewport-first-outer-clip)">
			<g transform="translate(1 1)" clip-path="url(#nested-viewport-inner-clip)">
				<svg x="0" y="0" width="24" height="18" viewBox="10 20 12 8"
					preserveAspectRatio="xMaxYMid meet">
					<rect x="10" y="20" width="12" height="8" fill="mediumseagreen"
						clip-path="url(#nested-viewport-leaf-clip)"/>
				</svg>
			</g>
		</g>
		<g transform="translate(53 7)" clip-path="url(#nested-viewport-second-outer-clip)">
			<g transform="translate(1 1)" clip-path="url(#nested-viewport-inner-clip)">
				<svg x="0" y="0" width="24" height="18" viewBox="10 20 12 8"
					preserveAspectRatio="xMaxYMid meet">
					<rect x="10" y="20" width="12" height="8" fill="mediumseagreen"
						clip-path="url(#nested-viewport-leaf-clip)"/>
				</svg>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 96, Height: 48})
	if err != nil {
		t.Fatalf("Render(nested use referencing aligned SVG viewport): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 96, Height: 48})
	if err != nil {
		t.Fatalf("Render(explicit nested SVG viewport references): %v", err)
	}
	branchPixels := [2]int{}
	for y := 0; y < 48; y++ {
		for x := 0; x < 96; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("nested SVG viewport/use result differs from explicit reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				if x < 48 {
					branchPixels[0]++
				} else {
					branchPixels[1]++
				}
			}
		}
	}
	if branchPixels[0] == 0 || branchPixels[1] == 0 {
		t.Fatalf("both referenced SVG viewport branches must paint: first=%d second=%d", branchPixels[0], branchPixels[1])
	}
}


// L900: preserveAspectRatio="none" maps non-square viewBoxes non-uniformly
// into differently sized referenced SVG viewports nested under <use>.
func TestNestedUseViewportNoneNonUniformScaleAndBoundaryClips(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="104" height="54">
		<defs>
			<clipPath id="nested-none-first-outer" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="31" height="25"/>
			</clipPath>
			<clipPath id="nested-none-second-outer" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="1" width="25" height="29"/>
			</clipPath>
			<clipPath id="nested-none-inner" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="28" height="27"/>
			</clipPath>
			<clipPath id="nested-none-first-leaf" clipPathUnits="objectBoundingBox">
				<rect x="0.1" y="0.15" width="0.8" height="0.7"/>
			</clipPath>
			<clipPath id="nested-none-second-leaf" clipPathUnits="objectBoundingBox">
				<rect x="0.2" y="0.1" width="0.6" height="0.8"/>
			</clipPath>
			<svg id="nested-none-first-source" x="0" y="0" width="24" height="18"
				viewBox="10 20 12 8" preserveAspectRatio="none">
				<rect x="10" y="20" width="12" height="8" fill="seagreen"
					clip-path="url(#nested-none-first-leaf)"/>
			</svg>
			<svg id="nested-none-second-source" x="0" y="0" width="18" height="22"
				viewBox="-7 5 6 14" preserveAspectRatio="none">
				<rect x="-7" y="5" width="6" height="14" fill="darkslateblue"
					clip-path="url(#nested-none-second-leaf)"/>
			</svg>
			<g id="nested-none-first-middle">
				<use href="#nested-none-first-source" x="1" y="1"
					clip-path="url(#nested-none-inner)"/>
			</g>
			<g id="nested-none-second-middle">
				<use href="#nested-none-second-source" x="1" y="1"
					clip-path="url(#nested-none-inner)"/>
			</g>
		</defs>
		<use href="#nested-none-first-middle" x="5" y="7"
			clip-path="url(#nested-none-first-outer)"/>
		<use href="#nested-none-second-middle" x="57" y="7"
			clip-path="url(#nested-none-second-outer)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="104" height="54">
		<defs>
			<clipPath id="nested-none-first-outer" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="31" height="25"/>
			</clipPath>
			<clipPath id="nested-none-second-outer" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="1" width="25" height="29"/>
			</clipPath>
			<clipPath id="nested-none-inner" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="28" height="27"/>
			</clipPath>
			<clipPath id="nested-none-first-leaf" clipPathUnits="objectBoundingBox">
				<rect x="0.1" y="0.15" width="0.8" height="0.7"/>
			</clipPath>
			<clipPath id="nested-none-second-leaf" clipPathUnits="objectBoundingBox">
				<rect x="0.2" y="0.1" width="0.6" height="0.8"/>
			</clipPath>
		</defs>
		<g transform="translate(5 7)" clip-path="url(#nested-none-first-outer)">
			<g transform="translate(1 1)" clip-path="url(#nested-none-inner)">
				<svg x="0" y="0" width="24" height="18" viewBox="10 20 12 8"
					preserveAspectRatio="none">
					<rect x="10" y="20" width="12" height="8" fill="seagreen"
						clip-path="url(#nested-none-first-leaf)"/>
				</svg>
			</g>
		</g>
		<g transform="translate(57 7)" clip-path="url(#nested-none-second-outer)">
			<g transform="translate(1 1)" clip-path="url(#nested-none-inner)">
				<svg x="0" y="0" width="18" height="22" viewBox="-7 5 6 14"
					preserveAspectRatio="none">
					<rect x="-7" y="5" width="6" height="14" fill="darkslateblue"
						clip-path="url(#nested-none-second-leaf)"/>
				</svg>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 104, Height: 54})
	if err != nil {
		t.Fatalf("Render(nested use with non-uniform SVG viewport scaling): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 104, Height: 54})
	if err != nil {
		t.Fatalf("Render(explicit non-uniform nested viewport references): %v", err)
	}
	branchPixels := [2]int{}
	for y := 0; y < 54; y++ {
		for x := 0; x < 104; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("nested preserveAspectRatio=none result differs from explicit reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				if x < 52 {
					branchPixels[0]++
				} else {
					branchPixels[1]++
				}
			}
		}
	}
	if branchPixels[0] == 0 || branchPixels[1] == 0 {
		t.Fatalf("both non-uniform viewport branches must paint: first=%d second=%d", branchPixels[0], branchPixels[1])
	}
	// Explicit boundary probes ensure the outer clip margins remain transparent.
	for _, point := range [][2]int{{4, 7}, {36, 7}, {56, 7}, {84, 7}, {5, 34}, {57, 38}} {
		x, y := point[0], point[1]
		if got := combined.RGBAAt(x, y); got.A != 0 {
			t.Errorf("viewport/clip boundary probe (%d,%d) must remain transparent, got %#v", x, y, got)
		}
	}
}


// L901: nested referenced SVG viewports retain preserveAspectRatio alignment
// offsets for non-zero viewBox origins when instantiated through <use>.
func TestNestedUseViewportPreserveAspectRatioAlignmentOffsets(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="108" height="42">
		<defs>
			<svg id="align-min" x="0" y="0" width="30" height="30"
				viewBox="10 20 12 8" preserveAspectRatio="xMinYMin meet">
				<rect x="10" y="20" width="12" height="8" fill="tomato"/>
			</svg>
			<svg id="align-mid" x="0" y="0" width="30" height="30"
				viewBox="10 20 12 8" preserveAspectRatio="xMidYMid meet">
				<rect x="10" y="20" width="12" height="8" fill="seagreen"/>
			</svg>
			<svg id="align-max" x="0" y="0" width="30" height="30"
				viewBox="10 20 12 8" preserveAspectRatio="xMaxYMax meet">
				<rect x="10" y="20" width="12" height="8" fill="royalblue"/>
			</svg>
		</defs>
		<use href="#align-min" x="2" y="4"/>
		<use href="#align-mid" x="38" y="4"/>
		<use href="#align-max" x="74" y="4"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="108" height="42">
		<svg x="2" y="4" width="30" height="30" viewBox="10 20 12 8"
			preserveAspectRatio="xMinYMin meet">
			<rect x="10" y="20" width="12" height="8" fill="tomato"/>
		</svg>
		<svg x="38" y="4" width="30" height="30" viewBox="10 20 12 8"
			preserveAspectRatio="xMidYMid meet">
			<rect x="10" y="20" width="12" height="8" fill="seagreen"/>
		</svg>
		<svg x="74" y="4" width="30" height="30" viewBox="10 20 12 8"
			preserveAspectRatio="xMaxYMax meet">
			<rect x="10" y="20" width="12" height="8" fill="royalblue"/>
		</svg>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 108, Height: 42})
	if err != nil {
		t.Fatalf("Render(nested use with preserveAspectRatio alignment variants): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 108, Height: 42})
	if err != nil {
		t.Fatalf("Render(explicit preserveAspectRatio alignment variants): %v", err)
	}
	branchPixels := [3]int{}
	for y := 0; y < 42; y++ {
		for x := 0; x < 108; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("nested preserveAspectRatio alignment differs from explicit reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				switch {
				case x < 36:
					branchPixels[0]++
				case x < 72:
					branchPixels[1]++
				default:
					branchPixels[2]++
				}
			}
		}
	}
	for i, count := range branchPixels {
		if count == 0 {
			t.Errorf("preserveAspectRatio alignment branch %d produced no visible pixels", i+1)
		}
	}
	// The meet scale leaves vertical letterboxing, but alignment determines
	// which edge receives it: xMinYMin has a bottom margin, xMidYMid has
	// margins at both edges, and xMaxYMax has a top margin.
	for _, probe := range []struct {
		name string
		x, y int
		wantPaint bool
	}{
		{name: "xMinYMin aligned top edge", x: 3, y: 4, wantPaint: true},
		{name: "xMinYMin bottom letterbox", x: 3, y: 33},
		{name: "xMidYMid top letterbox", x: 39, y: 4},
		{name: "xMidYMid bottom letterbox", x: 39, y: 33},
		{name: "xMaxYMax top letterbox", x: 75, y: 4},
		{name: "xMaxYMax aligned bottom edge", x: 75, y: 33, wantPaint: true},
	} {
		t.Run(probe.name, func(t *testing.T) {
			got := combined.RGBAAt(probe.x, probe.y)
			if probe.wantPaint && got.A == 0 {
				t.Errorf("alignment probe (%d,%d) must paint at the aligned edge", probe.x, probe.y)
			}
			if !probe.wantPaint && got.A != 0 {
				t.Errorf("alignment letterbox probe (%d,%d) must remain transparent, got %#v", probe.x, probe.y, got)
			}
		})
	}
}


// L902: <use> placement and the referenced SVG viewport's own x/y placement
// compose independently, including a viewport crossing its host clip edge.
func TestNestedUseAndReferencedSVGViewportOffsetsComposeWithClipping(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="52">
		<defs>
			<clipPath id="offset-host-left" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="19" height="24"/>
			</clipPath>
			<clipPath id="offset-host-right" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="18" height="24"/>
			</clipPath>
			<clipPath id="offset-viewport-inner" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="19" height="13"/>
			</clipPath>
			<svg id="offset-source-left" x="4" y="3" width="22" height="16"
				viewBox="10 20 11 8" preserveAspectRatio="none">
				<rect x="10" y="20" width="11" height="8" fill="darkorange"/>
			</svg>
			<svg id="offset-source-right" x="3" y="2" width="21" height="17"
				viewBox="-5 7 7 9" preserveAspectRatio="none">
				<rect x="-5" y="7" width="7" height="9" fill="teal"/>
			</svg>
			<g id="offset-left-middle">
				<use href="#offset-source-left" x="0" y="0"
					clip-path="url(#offset-viewport-inner)"/>
			</g>
			<g id="offset-right-middle">
				<use href="#offset-source-right" x="0" y="0"
					clip-path="url(#offset-viewport-inner)"/>
			</g>
		</defs>
		<use href="#offset-left-middle" x="8" y="6"
			clip-path="url(#offset-host-left)"/>
		<use href="#offset-right-middle" x="60" y="6"
			clip-path="url(#offset-host-right)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="52">
		<defs>
			<clipPath id="offset-host-left" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="19" height="24"/>
			</clipPath>
			<clipPath id="offset-host-right" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="18" height="24"/>
			</clipPath>
			<clipPath id="offset-viewport-inner" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="19" height="13"/>
			</clipPath>
		</defs>
		<g transform="translate(8 6)" clip-path="url(#offset-host-left)">
			<g clip-path="url(#offset-viewport-inner)">
				<svg x="4" y="3" width="22" height="16" viewBox="10 20 11 8"
					preserveAspectRatio="none">
					<rect x="10" y="20" width="11" height="8" fill="darkorange"/>
				</svg>
			</g>
		</g>
		<g transform="translate(60 6)" clip-path="url(#offset-host-right)">
			<g clip-path="url(#offset-viewport-inner)">
				<svg x="3" y="2" width="21" height="17" viewBox="-5 7 7 9"
					preserveAspectRatio="none">
					<rect x="-5" y="7" width="7" height="9" fill="teal"/>
				</svg>
			</g>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 100, Height: 52})
	if err != nil {
		t.Fatalf("Render(nested use and referenced SVG viewport offsets): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 100, Height: 52})
	if err != nil {
		t.Fatalf("Render(explicit use and viewport offset expansion): %v", err)
	}
	branchPixels := [2]int{}
	for y := 0; y < 52; y++ {
		for x := 0; x < 100; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("nested use/viewport offset composition differs at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				if x < 50 {
					branchPixels[0]++
				} else {
					branchPixels[1]++
				}
			}
		}
	}
	if branchPixels[0] == 0 || branchPixels[1] == 0 {
		t.Fatalf("both offset viewport instances must paint: left=%d right=%d", branchPixels[0], branchPixels[1])
	}
	// The translated host clip ends at x=27 and x=78 respectively; these
	// points lie immediately beyond those clip extents and must stay clear.
	for _, point := range [][2]int{{27, 15}, {27, 20}, {78, 15}, {78, 20}, {8, 6}, {60, 6}} {
		x, y := point[0], point[1]
		if got := combined.RGBAAt(x, y); got.A != 0 {
			t.Errorf("translated viewport/host-clip boundary (%d,%d) must be transparent, got %#v", x, y, got)
		}
	}
}


// L903: nested SVG overflow controls implicit viewport clipping independently
// from an explicit host clipPath when the viewport is referenced by <use>.
func TestNestedUseReferencedSVGViewportOverflowAndExplicitClipIntersection(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="30">
		<defs>
			<clipPath id="overflow-visible-host" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="30" height="24"/>
			</clipPath>
			<clipPath id="overflow-hidden-host" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="30" height="24"/>
			</clipPath>
			<svg id="overflow-visible-source" x="4" y="3" width="16" height="12"
				viewBox="0 0 16 12" overflow="visible">
				<rect x="-4" y="2" width="24" height="8" fill="crimson"/>
			</svg>
			<svg id="overflow-hidden-source" x="4" y="3" width="16" height="12"
				viewBox="0 0 16 12" overflow="hidden">
				<rect x="-4" y="2" width="24" height="8" fill="royalblue"/>
			</svg>
		</defs>
		<use href="#overflow-visible-source" x="8" y="6"
			clip-path="url(#overflow-visible-host)"/>
		<use href="#overflow-hidden-source" x="48" y="6"
			clip-path="url(#overflow-hidden-host)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="30">
		<defs>
			<clipPath id="overflow-visible-host" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="30" height="24"/>
			</clipPath>
			<clipPath id="overflow-hidden-host" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="30" height="24"/>
			</clipPath>
		</defs>
		<g transform="translate(8 6)" clip-path="url(#overflow-visible-host)">
			<svg x="4" y="3" width="16" height="12" viewBox="0 0 16 12"
				overflow="visible">
				<rect x="-4" y="2" width="24" height="8" fill="crimson"/>
			</svg>
		</g>
		<g transform="translate(48 6)" clip-path="url(#overflow-hidden-host)">
			<svg x="4" y="3" width="16" height="12" viewBox="0 0 16 12"
				overflow="hidden">
				<rect x="-4" y="2" width="24" height="8" fill="royalblue"/>
			</svg>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 80, Height: 30})
	if err != nil {
		t.Fatalf("Render(nested SVG viewport overflow through use): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 80, Height: 30})
	if err != nil {
		t.Fatalf("Render(explicit nested SVG overflow references): %v", err)
	}
	for y := 0; y < 30; y++ {
		for x := 0; x < 80; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("nested viewport overflow/host clip differs from explicit reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
	// overflow=visible extends four pixels beyond the left viewport edge;
	// overflow=hidden clips the same geometry to its viewport.
	if got := combined.RGBAAt(10, 14); got.A == 0 {
		t.Errorf("overflow=visible must paint outside the nested viewport within the host clip, got %#v", got)
	}
	if got := combined.RGBAAt(50, 14); got.A != 0 {
		t.Errorf("overflow=hidden must clip geometry outside the nested viewport, got %#v", got)
	}
	if got := combined.RGBAAt(14, 14); got.A == 0 {
		t.Errorf("both viewport variants must paint inside their viewport, got %#v", got)
	}
	if got := combined.RGBAAt(54, 14); got.A == 0 {
		t.Errorf("hidden viewport must retain its in-viewport geometry, got %#v", got)
	}
}


// L904: negative nested SVG viewport placement through <use> keeps partial
// visibility and intersects implicit viewport clipping with inner/host clips.
func TestNestedUseNegativeViewportPlacementPartialVisibilityAndClipIntersection(t *testing.T) {
	combinedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="92" height="48">
		<defs>
			<clipPath id="negative-host-left" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="24" height="22"/>
			</clipPath>
			<clipPath id="negative-host-right" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="23" height="22"/>
			</clipPath>
			<clipPath id="negative-inner-left" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="16" height="12"/>
			</clipPath>
			<clipPath id="negative-inner-right" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="14" height="13"/>
			</clipPath>
			<svg id="negative-source-left" x="-5" y="-3" width="20" height="16"
				viewBox="0 0 20 16" preserveAspectRatio="none">
				<rect x="-3" y="1" width="26" height="13" fill="darkorange"
					clip-path="url(#negative-inner-left)"/>
			</svg>
			<svg id="negative-source-right" x="-4" y="-5" width="18" height="19"
				viewBox="-6 4 9 11" preserveAspectRatio="none">
				<rect x="-9" y="5" width="16" height="9" fill="mediumseagreen"
					clip-path="url(#negative-inner-right)"/>
			</svg>
		</defs>
		<use href="#negative-source-left" x="8" y="6"
			clip-path="url(#negative-host-left)"/>
		<use href="#negative-source-right" x="56" y="7"
			clip-path="url(#negative-host-right)"/>
	</svg>`
	referenceSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="92" height="48">
		<defs>
			<clipPath id="negative-host-left" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="24" height="22"/>
			</clipPath>
			<clipPath id="negative-host-right" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="23" height="22"/>
			</clipPath>
			<clipPath id="negative-inner-left" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="16" height="12"/>
			</clipPath>
			<clipPath id="negative-inner-right" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="1" width="14" height="13"/>
			</clipPath>
		</defs>
		<g transform="translate(8 6)" clip-path="url(#negative-host-left)">
			<svg x="-5" y="-3" width="20" height="16" viewBox="0 0 20 16"
				preserveAspectRatio="none">
				<rect x="-3" y="1" width="26" height="13" fill="darkorange"
					clip-path="url(#negative-inner-left)"/>
			</svg>
		</g>
		<g transform="translate(56 7)" clip-path="url(#negative-host-right)">
			<svg x="-4" y="-5" width="18" height="19" viewBox="-6 4 9 11"
				preserveAspectRatio="none">
				<rect x="-9" y="5" width="16" height="9" fill="mediumseagreen"
					clip-path="url(#negative-inner-right)"/>
			</svg>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 92, Height: 48})
	if err != nil {
		t.Fatalf("Render(nested use with negative viewport placement): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 92, Height: 48})
	if err != nil {
		t.Fatalf("Render(explicit negative viewport placement): %v", err)
	}
	branchPixels := [2]int{}
	for y := 0; y < 48; y++ {
		for x := 0; x < 92; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("negative nested viewport result differs from explicit reference at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				if x < 46 {
					branchPixels[0]++
				} else {
					branchPixels[1]++
				}
			}
		}
	}
	if branchPixels[0] == 0 || branchPixels[1] == 0 {
		t.Fatalf("both partially visible negative viewport instances must paint: left=%d right=%d", branchPixels[0], branchPixels[1])
	}
	// Each source viewport begins at a negative local x/y. Its host clip
	// still bounds the translated instance; sample outside the host regions.
	for _, point := range [][2]int{{7, 6}, {33, 6}, {8, 29}, {55, 7}, {80, 7}, {56, 30}} {
		x, y := point[0], point[1]
		if got := combined.RGBAAt(x, y); got.A != 0 {
			t.Errorf("negative viewport host boundary probe (%d,%d) must be transparent, got %#v", x, y, got)
		}
	}
}


// L905: isolate the implicit clipping boundary of nested SVG viewports from
// explicit clipPaths, covering negative placement on either axis and both.
func TestNestedUseImplicitViewportClipNegativeAxisPlacements(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="72" height="48">
		<defs>
			<svg id="negative-x-only" x="-4" y="0" width="12" height="12"
				viewBox="0 0 12 12" preserveAspectRatio="none">
				<rect x="-8" y="-8" width="28" height="28" fill="darkorange"/>
			</svg>
			<svg id="negative-y-only" x="0" y="-4" width="12" height="12"
				viewBox="0 0 12 12" preserveAspectRatio="none">
				<rect x="-8" y="-8" width="28" height="28" fill="mediumseagreen"/>
			</svg>
			<svg id="negative-both" x="-4" y="-4" width="12" height="12"
				viewBox="0 0 12 12" preserveAspectRatio="none">
				<rect x="-8" y="-8" width="28" height="28" fill="royalblue"/>
			</svg>
			<svg id="fully-outside" x="-24" y="-24" width="8" height="8"
				viewBox="0 0 8 8" preserveAspectRatio="none">
				<rect x="-8" y="-8" width="24" height="24" fill="crimson"/>
			</svg>
		</defs>
		<use href="#negative-x-only" x="8" y="8"/>
		<use href="#negative-y-only" x="28" y="8"/>
		<use href="#negative-both" x="48" y="28"/>
		<use href="#fully-outside" x="0" y="0"/>
	</svg>`
	img, err := Render([]byte(svg), Options{Width: 72, Height: 48})
	if err != nil {
		t.Fatalf("Render(implicit nested viewport clipping): %v", err)
	}
	assertPainted := func(x, y int, name string) {
		t.Helper()
		if got := img.RGBAAt(x, y); got.A == 0 {
			t.Errorf("%s interior probe (%d,%d) must be painted", name, x, y)
		}
	}
	assertTransparent := func(x, y int, name string) {
		t.Helper()
		if got := img.RGBAAt(x, y); got.A != 0 {
			t.Errorf("%s exterior probe (%d,%d) must be transparent, got %#v", name, x, y, got)
		}
	}

	// The source rectangle overflows every side of each nested viewport.
	// Only the implicit viewport should establish these boundaries.
	assertTransparent(3, 13, "negative-x left edge")
	assertPainted(4, 13, "negative-x left edge")
	assertPainted(15, 13, "negative-x right interior")
	assertTransparent(16, 13, "negative-x right edge")
	assertTransparent(30, 3, "negative-y top edge")
	assertPainted(30, 4, "negative-y top interior")
	assertPainted(30, 15, "negative-y bottom interior")
	assertTransparent(30, 16, "negative-y bottom edge")
	assertTransparent(43, 23, "negative-both left edge")
	assertPainted(44, 24, "negative-both interior")
	assertPainted(55, 35, "negative-both far interior")
	assertTransparent(56, 35, "negative-both right edge")

	// The final referenced viewport lies wholly at negative coordinates.
	assertTransparent(0, 0, "fully outside viewport")
	assertTransparent(1, 1, "fully outside viewport")
}


// L906: fractional nested viewport placement through <use> must preserve the
// same viewport clip and raster bounds as an explicit translated SVG tree.
func TestNestedUseFractionalViewportPlacementMatchesExplicitExpansion(t *testing.T) {
	const combinedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="76" height="46">
		<defs>
			<svg id="fractional-source-a" x="0.5" y="-0.25" width="13.5" height="11.5"
				viewBox="-2.5 1.25 9 7.5" preserveAspectRatio="none">
				<rect x="-8" y="-6" width="24" height="22" fill="darkorange"/>
			</svg>
			<svg id="fractional-source-b" x="-0.375" y="0.625" width="12.25" height="10.75"
				viewBox="3.5 -2.25 7.25 8.5" preserveAspectRatio="none">
				<rect x="-5" y="-8" width="24" height="24" fill="mediumseagreen"/>
			</svg>
		</defs>
		<use href="#fractional-source-a" x="8.25" y="7.5"/>
		<use href="#fractional-source-b" x="39.625" y="22.25"/>
	</svg>`
	const referenceSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="76" height="46">
		<g transform="translate(8.25 7.5)">
			<svg x="0.5" y="-0.25" width="13.5" height="11.5"
				viewBox="-2.5 1.25 9 7.5" preserveAspectRatio="none">
				<rect x="-8" y="-6" width="24" height="22" fill="darkorange"/>
			</svg>
		</g>
		<g transform="translate(39.625 22.25)">
			<svg x="-0.375" y="0.625" width="12.25" height="10.75"
				viewBox="3.5 -2.25 7.25 8.5" preserveAspectRatio="none">
				<rect x="-5" y="-8" width="24" height="24" fill="mediumseagreen"/>
			</svg>
		</g>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 76, Height: 46})
	if err != nil {
		t.Fatalf("Render(fractional nested SVG viewports through use): %v", err)
	}
	reference, err := Render([]byte(referenceSVG), Options{Width: 76, Height: 46})
	if err != nil {
		t.Fatalf("Render(explicit fractional nested SVG viewport expansion): %v", err)
	}
	branchPixels := [2]int{}
	for y := 0; y < 46; y++ {
		for x := 0; x < 76; x++ {
			got, want := combined.RGBAAt(x, y), reference.RGBAAt(x, y)
			if got != want {
				t.Fatalf("fractional nested viewport differs from explicit expansion at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				if x < 38 {
					branchPixels[0]++
				} else {
					branchPixels[1]++
				}
			}
		}
	}
	if branchPixels[0] == 0 || branchPixels[1] == 0 {
		t.Fatalf("both fractional viewport instances must paint: first=%d second=%d", branchPixels[0], branchPixels[1])
	}
	// The viewport bounds are fractional in both document axes. These
	// exterior probes guard against an expanded child leaking past either
	// translated viewport; exact edge rasterization remains renderer-specific.
	for _, point := range [][2]int{{7, 13}, {23, 13}, {40, 21}, {53, 21}, {8, 20}, {54, 35}} {
		x, y := point[0], point[1]
		if got := combined.RGBAAt(x, y); got.A != 0 {
			t.Errorf("fractional viewport exterior probe (%d,%d) must be transparent, got %#v", x, y, got)
		}
	}
}


// L907: verify nested SVG viewport overflow defaults and CSS-wide overrides
// through a <use> instance, without explicit clipPath geometry.
func TestUseNestedSVGViewportOverflowDefaultAndCSSOverrides(t *testing.T) {
	cases := []struct {
		name       string
		declaration string
		clips      bool
	}{
		{name: "omitted defaults to nested viewport clipping", clips: true},
		{name: "hidden attribute", declaration: `overflow="hidden"`, clips: true},
		{name: "clip attribute", declaration: `overflow="clip"`, clips: true},
		{name: "scroll attribute", declaration: `overflow="scroll"`, clips: true},
		{name: "visible attribute", declaration: `overflow="visible"`, clips: false},
		{name: "initial resets to visible", declaration: `overflow="initial"`, clips: false},
		{name: "unset resets to visible", declaration: `overflow="unset"`, clips: false},
		{name: "auto behaves as visible", declaration: `overflow="auto"`, clips: false},
		{name: "visible CSS declaration", declaration: `style="overflow: visible"`, clips: false},
		{name: "hidden CSS declaration", declaration: `style="overflow: hidden"`, clips: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30">
				<defs>
					<svg id="overflow-target" x="4" y="4" width="10" height="10" %s>
						<rect x="-4" y="2" width="18" height="6" fill="crimson"/>
					</svg>
				</defs>
				<use href="#overflow-target" x="10" y="8"/>
			</svg>`, tc.declaration)
			img, err := Render([]byte(svg), Options{Width: 40, Height: 30})
			if err != nil {
				t.Fatalf("Render(nested SVG viewport overflow %s): %v", tc.name, err)
			}
			// The nested viewport occupies x=[14,24), y=[12,22). The
			// oversized child rectangle crosses both horizontal boundaries.
			for _, point := range [][2]int{{17, 15}, {20, 18}} {
				x, y := point[0], point[1]
				if got := img.RGBAAt(x, y); got.A == 0 {
					t.Errorf("inside viewport sample (%d,%d) must paint, got %#v", x, y, got)
				}
			}
			for _, point := range [][2]int{{12, 15}, {25, 15}} {
				x, y := point[0], point[1]
				got := img.RGBAAt(x, y)
				if tc.clips && got.A != 0 {
					t.Errorf("overflow clipping sample (%d,%d) must be transparent, got %#v", x, y, got)
				}
				if !tc.clips && got.A == 0 {
					t.Errorf("visible overflow sample (%d,%d) must paint, got %#v", x, y, got)
				}
			}
		})
	}
}


// L908: exercise computed overflow resolution through inherited values and
// custom properties on a referenced nested SVG viewport.
func TestUseNestedSVGViewportOverflowComputedValueResolution(t *testing.T) {
	cases := []struct {
		name        string
		wrapper     string
		declaration string
		clips       bool
	}{
		{
			name:    "inherit visible from parent group",
			wrapper: `<svg width="100%" height="100%" overflow="visible">%s</svg>`,
			declaration: `overflow="inherit"`,
			clips:   false,
		},
		{
			name:    "inherit hidden from parent group",
			wrapper: `<svg width="100%" height="100%" overflow="hidden">%s</svg>`,
			declaration: `overflow="inherit"`,
			clips:   true,
		},
		{
			name:        "custom property resolves to hidden",
			declaration: `style="--viewport-overflow: hidden; overflow: var(--viewport-overflow)"`,
			clips:       true,
		},
		{
			name:        "custom property fallback resolves to visible",
			declaration: `overflow="var(--missing-overflow, visible)"`,
			clips:       false,
		},
		{
			name:        "unresolved custom property uses initial value",
			declaration: `overflow="var(--missing-overflow)"`,
			clips:       false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			viewport := fmt.Sprintf(`<svg id="computed-overflow-target" x="4" y="4" width="10" height="10" %s>
				<rect x="-4" y="2" width="18" height="6" fill="royalblue"/>
			</svg>`, tc.declaration)
			if tc.wrapper != "" {
				viewport = strings.Replace(tc.wrapper, "%s", viewport, 1)
			}
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30">
				<defs>%s</defs>
				<use href="#computed-overflow-target" x="10" y="8"/>
			</svg>`, viewport)
			img, err := Render([]byte(svg), Options{Width: 40, Height: 30})
			if err != nil {
				t.Fatalf("Render(computed nested SVG overflow %s): %v", tc.name, err)
			}
			for _, point := range [][2]int{{17, 15}, {20, 18}} {
				x, y := point[0], point[1]
				if got := img.RGBAAt(x, y); got.A == 0 {
					t.Errorf("inside viewport sample (%d,%d) must paint, got %#v", x, y, got)
				}
			}
			for _, point := range [][2]int{{12, 15}, {25, 15}} {
				x, y := point[0], point[1]
				got := img.RGBAAt(x, y)
				if tc.clips && got.A != 0 {
					t.Errorf("computed overflow clipping sample (%d,%d) must be transparent, got %#v", x, y, got)
				}
				if !tc.clips && got.A == 0 {
					t.Errorf("computed visible overflow sample (%d,%d) must paint, got %#v", x, y, got)
				}
			}
		})
	}
}


// L783: a three-level reference chain crosses an outer <use>, a nested SVG
// viewport, and a second <use>; percentage dimensions must use each active
// viewport, and the root viewport must be restored before the next sibling.
func TestThreeLevelUseChainNestedViewportPercentagesAndSiblingRestoration(t *testing.T) {
	const combinedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="220" height="170">
		<defs>
			<rect id="use-chain-leaf" width="100" height="50" fill="darkorange"/>
			<svg id="use-chain-middle" width="100" height="50" viewBox="0 0 100 50">
				<use href="#use-chain-leaf" width="50%" height="50%"/>
			</svg>
			<svg id="use-chain-outer" width="120" height="60" viewBox="0 0 120 60">
				<svg x="10" y="5" width="50%" height="50%" viewBox="0 0 60 30"
					preserveAspectRatio="none">
					<use href="#use-chain-middle" width="50%" height="50%"/>
				</svg>
			</svg>
		</defs>
		<use href="#use-chain-outer" x="10" y="8" width="120" height="60"/>
		<use href="#use-chain-outer" x="10" y="70" width="180" height="90"/>
		<rect x="205" y="4" width="10" height="10" fill="royalblue"/>
	</svg>`
	const expandedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="220" height="170">
		<svg x="10" y="8" width="120" height="60" viewBox="0 0 120 60">
			<svg x="10" y="5" width="60" height="30" viewBox="0 0 60 30"
				preserveAspectRatio="none">
				<svg width="30" height="15" viewBox="0 0 100 50">
					<rect width="100" height="50" fill="darkorange"/>
				</svg>
			</svg>
		</svg>
		<svg x="10" y="70" width="180" height="90" viewBox="0 0 120 60">
			<svg x="10" y="5" width="60" height="30" viewBox="0 0 60 30"
				preserveAspectRatio="none">
				<svg width="30" height="15" viewBox="0 0 100 50">
					<!-- use width/height do not resize a referenced basic shape. -->
					<rect width="100" height="50" fill="darkorange"/>
				</svg>
			</svg>
		</svg>
		<rect x="205" y="4" width="10" height="10" fill="royalblue"/>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 220, Height: 170})
	if err != nil {
		t.Fatalf("Render(three-level nested use chain): %v", err)
	}
	expanded, err := Render([]byte(expandedSVG), Options{Width: 220, Height: 170})
	if err != nil {
		t.Fatalf("Render(explicit three-level use expansion): %v", err)
	}
	for y := 0; y < 170; y++ {
		for x := 0; x < 220; x++ {
			got, want := combined.RGBAAt(x, y), expanded.RGBAAt(x, y)
			if got != want {
				t.Fatalf("nested use percentage scope differs from explicit expansion at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
		}
	}
	if got := combined.RGBAAt(207, 6); got.B == 0 || got.A == 0 {
		t.Errorf("root-level sibling after both use chains must paint blue, got %#v", got)
	}
	if got := combined.RGBAAt(19, 15); got.A != 0 {
		t.Errorf("first nested viewport must not paint before its translated origin, got %#v", got)
	}
	if got := combined.RGBAAt(21, 14); got.A == 0 {
		t.Errorf("first nested use chain must paint inside its percentage-derived viewport, got %#v", got)
	}
	if got := combined.RGBAAt(26, 79); got.A == 0 {
		t.Errorf("second nested use chain must paint inside its independently scaled viewport, got %#v", got)
	}
}


// L784: three-level Use chains must retain non-zero viewBox origins and
// preserveAspectRatio mappings at each nested viewport, then restore the
// root percentage basis for a following sibling.
func TestThreeLevelUseChainNonZeroOriginsPreserveAspectRatioAndSiblingBasis(t *testing.T) {
	const combinedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="180">
		<defs>
			<svg id="origin-chain-leaf" viewBox="0 0 100 50"><rect width="100" height="50" fill="darkorange"/></svg>
			<svg id="origin-chain-middle" viewBox="-20 10 100 50">
				<use href="#origin-chain-leaf" x="-20" y="10" width="50%" height="50%"/>
			</svg>
			<svg id="origin-chain-outer-a" viewBox="5 -10 120 80">
				<svg x="15" y="8" width="50%" height="50%" viewBox="-8 4 60 30"
					preserveAspectRatio="xMinYMin meet">
					<use href="#origin-chain-middle" x="-8" y="4" width="50%" height="50%"/>
				</svg>
			</svg>
			<svg id="origin-chain-outer-b" viewBox="-12 6 120 80">
				<svg x="10" y="6" width="50%" height="50%" viewBox="4 -12 60 30"
					preserveAspectRatio="xMaxYMax slice">
					<use href="#origin-chain-middle" x="4" y="-12" width="50%" height="50%"/>
				</svg>
			</svg>
		</defs>
		<use href="#origin-chain-outer-a" x="8" y="6" width="120" height="80"/>
		<use href="#origin-chain-outer-b" x="130" y="8" width="100" height="90"/>
		<rect id="root-percentage-sibling" x="90%" y="90%" width="10%" height="10%" fill="royalblue"/>
	</svg>`
	const expandedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="180">
		<svg x="8" y="6" width="120" height="80" viewBox="5 -10 120 80">
			<svg x="15" y="8" width="60" height="40" viewBox="-8 4 60 30"
				preserveAspectRatio="xMinYMin meet">
				<svg x="-8" y="4" width="30" height="15" viewBox="-20 10 100 50">
					<svg x="-20" y="10" width="50" height="25" viewBox="0 0 100 50"><rect width="100" height="50" fill="darkorange"/></svg>
				</svg>
			</svg>
		</svg>
		<svg x="130" y="8" width="100" height="90" viewBox="-12 6 120 80">
			<svg x="10" y="6" width="60" height="40" viewBox="4 -12 60 30"
				preserveAspectRatio="xMaxYMax slice">
				<svg x="4" y="-12" width="30" height="15" viewBox="-20 10 100 50">
					<svg x="-20" y="10" width="50" height="25" viewBox="0 0 100 50"><rect width="100" height="50" fill="darkorange"/></svg>
				</svg>
			</svg>
		</svg>
		<rect id="root-percentage-sibling" x="90%" y="90%" width="10%" height="10%" fill="royalblue"/>
	</svg>`

	combined, err := Render([]byte(combinedSVG), Options{Width: 240, Height: 180})
	if err != nil {
		t.Fatalf("Render(three-level Use chain with non-zero viewBox origins): %v", err)
	}
	expanded, err := Render([]byte(expandedSVG), Options{Width: 240, Height: 180})
	if err != nil {
		t.Fatalf("Render(explicit non-zero-origin viewport expansion): %v", err)
	}
	painted := [2]int{}
	for y := 0; y < 180; y++ {
		for x := 0; x < 240; x++ {
			got, want := combined.RGBAAt(x, y), expanded.RGBAAt(x, y)
			if got != want {
				t.Fatalf("nested Use viewport mapping differs from explicit expansion at (%d,%d): got %#v, want %#v", x, y, got, want)
			}
			if got.A != 0 {
				if x < 130 {
					painted[0]++
				} else if x < 230 {
					painted[1]++
				}
			}
		}
	}
	if painted[0] == 0 || painted[1] == 0 {
		t.Fatalf("both non-zero-origin reference chains must paint: first=%d second=%d", painted[0], painted[1])
	}
	if got := combined.RGBAAt(228, 170); got.B == 0 || got.A == 0 {
		t.Errorf("root-level percentage sibling after both chains must use the 240x180 root viewport, got %#v", got)
	}
	if got := combined.RGBAAt(220, 165); got.B == 0 || got.A == 0 {
		t.Errorf("root percentage sibling interior must remain painted, got %#v", got)
	}
}


// L785: geometry bounds for a referenced SVG must include nested viewBox
// transforms and intersect the result with the nested viewport clip.
func TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip(t *testing.T) {
	const src = `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
		<defs>
			<svg id="bounds-nested-target" viewBox="10 20 100 50" overflow="hidden">
				<svg x="15" y="25" width="50%" height="60%" viewBox="-10 4 20 10"
					preserveAspectRatio="none" overflow="hidden">
					<rect x="-20" y="0" width="40" height="20" fill="crimson"/>
				</svg>
			</svg>
		</defs>
		<use href="#bounds-nested-target" x="20" y="10" width="100" height="50"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parseSVG(): %v", err)
	}
	target := root.children[0].children[0]
	use := root.children[1]
	ids := map[string]*svgNode{"bounds-nested-target": target}
	bounds, err := nodeGeometryBoundsForUseInstance(use, ids, make(map[string]bool), 200, 100, 16, 16, nil)
	if err != nil {
		t.Fatalf("nodeGeometryBoundsForUseInstance(): %v", err)
	}
	if !bounds.valid || math.Abs(bounds.minX-25) > 1e-9 || math.Abs(bounds.minY-15) > 1e-9 ||
		math.Abs(bounds.maxX-75) > 1e-9 || math.Abs(bounds.maxY-45) > 1e-9 {
		nested := target.children[0]
		nestedWidth,nestedHeight := nestedSVGViewportSizeInParent(nested,100,50,16,16)
		nestedMatrix,nestedVisible,nestedErr := nestedSVGViewportMatrixWithParentOrigin(nested,identity(),nestedWidth,nestedHeight,100,50,16,16,10,20)
		t.Fatalf("nested viewport geometry bounds = %#v, want clipped [25,15]-[75,45]; target parent=%v target clip=%v nested size=(%g,%g) matrix=%#v visible=%v err=%v nested parent=%v nested clip=%v",
		 bounds,target.parent!=nil,nestedSVGViewportClipsOverflow(target),nestedWidth,nestedHeight,nestedMatrix,nestedVisible,nestedErr,nested.parent!=nil,nestedSVGViewportClipsOverflow(nested))
	}

	img, err := Render([]byte(src), Options{Width: 200, Height: 100})
	if err != nil {
		t.Fatalf("Render(nested viewport geometry bounds fixture): %v", err)
	}
	for _, point := range [][2]int{{26, 16}, {50, 30}, {74, 44}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 80 || got.B > 80 || got.A < 240 {
			t.Errorf("inside nested viewport pixel %v = %#v, want opaque crimson", point, got)
		}
	}
	for _, point := range [][2]int{{24, 30}, {75, 30}, {50, 14}, {50, 45}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside nested viewport pixel %v = %#v, want transparent", point, got)
		}
	}
}


// L786: geometry bounds for referenced SVG viewports must match the
// explicitly expanded viewport tree for both meet and slice alignment.
func TestUseGeometryBoundsMatchExpandedNonZeroOriginMeetAndSlice(t *testing.T) {
	for _, tc := range []struct {
		name, align string
	}{
		{name: "meet", align: "xMinYMin meet"},
		{name: "slice", align: "xMaxYMax slice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="180">
				<defs>
					<svg id="bounds-align-target" viewBox="-10 5 100 50" preserveAspectRatio="` + tc.align + `">
						<rect x="-10" y="5" width="100" height="50" fill="darkorange"/>
					</svg>
				</defs>
				<use href="#bounds-align-target" x="20" y="10" width="120" height="80"/>
				<rect id="bounds-align-root-sibling" x="90%" y="90%" width="10%" height="10%" fill="royalblue"/>
			</svg>`
			expanded := `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="180">
				<svg x="20" y="10" width="120" height="80" viewBox="-10 5 100 50" preserveAspectRatio="` + tc.align + `">
					<rect x="-10" y="5" width="100" height="50" fill="darkorange"/>
				</svg>
				<rect id="bounds-align-root-sibling" x="90%" y="90%" width="10%" height="10%" fill="royalblue"/>
			</svg>`

			parseBounds := func(markup string) (floatBounds, *svgNode, error) {
				root, err := parseSVG(strings.NewReader(markup))
				if err != nil {
					return floatBounds{}, nil, err
				}
				ids := make(map[string]*svgNode)
				var index func(*svgNode)
				index = func(n *svgNode) {
					if id := n.attrs["id"]; id != "" {
						ids[id] = n
					}
					for _, child := range n.children {
						index(child)
					}
				}
				index(root)
				bounds, err := nodeGeometryBoundsWithViewport(root, ids, make(map[string]bool), 240, 180, 16, 16, nil)
				return bounds, root, err
			}
			gotBounds, gotRoot, err := parseBounds(src)
			if err != nil {
				t.Fatalf("geometry bounds for Use instance: %v", err)
			}
			wantBounds, wantRoot, err := parseBounds(expanded)
			if err != nil {
				t.Fatalf("geometry bounds for explicit viewport expansion: %v", err)
			}
			if !gotBounds.valid || !wantBounds.valid ||
				math.Abs(gotBounds.minX-wantBounds.minX) > 1e-9 ||
				math.Abs(gotBounds.minY-wantBounds.minY) > 1e-9 ||
				math.Abs(gotBounds.maxX-wantBounds.maxX) > 1e-9 ||
				math.Abs(gotBounds.maxY-wantBounds.maxY) > 1e-9 {
				useNode := gotRoot.children[1]
				targetNode := gotRoot.children[0].children[0]
				explicitNode := wantRoot.children[0]
				logViewport := func(label string, node *svgNode) {
					w, h := nestedSVGViewportSizeInParent(node, 240, 180, 16, 16)
					m, visible, matrixErr := nestedSVGViewportMatrix(node, identity(), w, h, 240, 180, 16, 16)
					t.Logf("%s viewport size=(%g,%g) matrix=%#v visible=%v err=%v", label, w, h, m, visible, matrixErr)
				}
				logViewport("referenced target", targetNode)
				logViewport("explicit nested svg", explicitNode)
				t.Logf("use attrs=%#v explicit attrs=%#v", useNode.attrs, explicitNode.attrs)
				targetWidth,targetHeight:=nestedSVGViewportSizeInParent(targetNode,240,180,16,16)
				targetMatrix,targetVisible,targetErr:=nestedSVGViewportMatrix(targetNode,identity(),targetWidth,targetHeight,240,180,16,16)
				explicitWidth,explicitHeight:=nestedSVGViewportSizeInParent(explicitNode,240,180,16,16)
				explicitMatrix,explicitVisible,explicitErr:=nestedSVGViewportMatrix(explicitNode,identity(),explicitWidth,explicitHeight,240,180,16,16)
				t.Fatalf("Use geometry bounds = %#v, explicit expansion = %#v; target viewport=(%g,%g) matrix=%#v visible=%v err=%v; explicit viewport=(%g,%g) matrix=%#v visible=%v err=%v; use x/y=(%q,%q)",
				 gotBounds,wantBounds,targetWidth,targetHeight,targetMatrix,targetVisible,targetErr,explicitWidth,explicitHeight,explicitMatrix,explicitVisible,explicitErr,useNode.attrs["x"],useNode.attrs["y"])
			}

			gotImage, err := Render([]byte(src), Options{Width: 240, Height: 180})
			if err != nil {
				t.Fatalf("Render(Use viewport): %v", err)
			}
			wantImage, err := Render([]byte(expanded), Options{Width: 240, Height: 180})
			if err != nil {
				t.Fatalf("Render(explicit viewport): %v", err)
			}
			for y := 0; y < 180; y++ {
				for x := 0; x < 240; x++ {
					if got, want := gotImage.RGBAAt(x, y), wantImage.RGBAAt(x, y); got != want {
						t.Fatalf("Use and explicit viewport raster differ at (%d,%d): got %#v, want %#v", x, y, got, want)
					}
				}
			}
			if got := gotImage.RGBAAt(228, 170); got.B == 0 || got.A == 0 {
				t.Errorf("root percentage sibling must retain the root viewport basis, got %#v", got)
			}
		})
	}
}


// L1040: use/symbol viewport dimension overrides share the SVG CSS math
// length resolver and reject invalid or negative computed values.
// XML width/height on use remain XML-only geometry attributes, but var()
// substitution still occurs at computed-value time for the viewport override.
func TestUseViewportDimensionAttributeResolvesCustomProperties(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60">
		<use href="#target" width="var(--instance-width)" height="var(--instance-height)"
			style="--instance-width:calc(25% + 5px);--instance-height:2em"/>
	</svg>`))
	if err != nil {
		t.Fatalf("parseSVG(): %v", err)
	}
	if len(root.children) != 1 || root.children[0].name != "use" {
		t.Fatalf("unexpected document structure: %#v", root.children)
	}
	use := root.children[0]
	if got := svgUseViewportDimensionAttribute(use, "width"); got != "calc(25% + 5px)" {
		t.Fatalf("computed use width attribute = %q, want calc(25%% + 5px)", got)
	}
	if got := svgUseViewportDimensionAttribute(use, "height"); got != "2em" {
		t.Fatalf("computed use height attribute = %q, want 2em", got)
	}
}

func TestUseViewportDimensionOverrideCSSMath(t *testing.T) {
	tests := []struct {
		name      string
		raw       string
		reference float64
		want      bool
	}{
		{name: "calc percentage and px", raw: "calc(50% + 2px)", reference: 20, want: true},
		{name: "min", raw: "min(75%, 12px)", reference: 20, want: true},
		{name: "max", raw: "max(25%, 8px)", reference: 20, want: true},
		{name: "clamp", raw: "clamp(2px, 50%, 12px)", reference: 20, want: true},
		{name: "clamp without lower bound", raw: "clamp(none, 50%, 12px)", reference: 20, want: true},
		{name: "clamp without upper bound", raw: "clamp(2px, 50%, none)", reference: 20, want: true},
		{name: "clamp without either bound", raw: "clamp(none, 50%, none)", reference: 20, want: true},
		{name: "negative calc", raw: "calc(10% - 3px)", reference: 20, want: false},
		{name: "negative percentage", raw: "-10%", reference: 20, want: false},
		{name: "zero", raw: "0", reference: 20, want: true},
		{name: "invalid math", raw: "calc(50% +)", reference: 20, want: false},
		{name: "empty", raw: "", reference: 20, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validUseViewportDimensionOverride(tt.raw, tt.reference, 16, 16); got != tt.want {
				t.Fatalf("validUseViewportDimensionOverride(%q, %g) = %v, want %v",
					tt.raw, tt.reference, got, tt.want)
			}
		})
	}
}


// L1281: SVG 2 use shadow-tree processing does not reject a referenced target
// solely because its root carries conditional-processing attributes.
func TestUseReferenceIgnoresTargetRootConditionalAttributes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<defs>
			<rect id="conditional-target" width="10" height="12" fill="red"
				requiredFeatures="urn:renderer:unadvertised-feature"
				requiredExtensions="urn:renderer:unadvertised-extension" systemLanguage="fr"/>
		</defs>
		<use href="#conditional-target" x="5"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 12})
	if err != nil { t.Fatalf("Render(use conditional target root): %v", err) }
	inside := color.NRGBAModel.Convert(img.At(8, 6)).(color.NRGBA)
	if inside.R < 200 || inside.G > 40 || inside.A < 240 {
		t.Fatalf("referenced target pixel = %#v, want opaque red", inside)
	}
	outside := color.NRGBAModel.Convert(img.At(2, 6)).(color.NRGBA)
	if outside.A != 0 { t.Fatalf("outside use instance pixel = %#v, want transparent", outside) }
}


// L1282: conditional processing remains active below a referenced use target
// root, including first-eligible-child selection in nested switch containers.
func TestUseShadowTreeNestedSwitchKeepsDescendantConditionalProcessing(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12">
		<defs>
			<g id="conditional-group">
				<switch>
					<rect width="8" height="12" fill="red"
						requiredFeatures="urn:renderer:unadvertised-feature"/>
					<rect x="8" width="8" height="12" fill="blue"/>
				</switch>
			</g>
		</defs>
		<use href="#conditional-group" x="4"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 12})
	if err != nil { t.Fatalf("Render(use nested switch): %v", err) }
	selected := color.NRGBAModel.Convert(img.At(14, 6)).(color.NRGBA)
	if selected.B < 200 || selected.R > 40 || selected.A < 240 {
		t.Fatalf("selected descendant pixel = %#v, want opaque blue", selected)
	}
	ineligible := color.NRGBAModel.Convert(img.At(6, 6)).(color.NRGBA)
	if ineligible.A != 0 { t.Fatalf("ineligible descendant pixel = %#v, want transparent", ineligible) }
	outside := color.NRGBAModel.Convert(img.At(2, 6)).(color.NRGBA)
	if outside.A != 0 { t.Fatalf("outside use instance pixel = %#v, want transparent", outside) }
}


// L1877: SVG2 href takes precedence over the legacy xlink:href attribute;
// xlink:href is consulted only when href is absent, not when it is unresolved.
func TestUseHrefPrecedenceOverXLinkHref(t *testing.T) {
	tests := []struct {
		name string
		use  string
		want color.NRGBA
	}{
		{
			name: "href wins when both are present",
			use:  `<use href="#red-target" xlink:href="#blue-target"/>`,
			want: color.NRGBA{R: 255, A: 255},
		},
		{
			name: "unresolved href does not fall back to xlink",
			use:  `<use href="#missing-target" xlink:href="#blue-target"/>`,
			want: color.NRGBA{},
		},
		{
			name: "xlink is used when href is absent",
			use:  `<use xlink:href="#blue-target"/>`,
			want: color.NRGBA{B: 255, A: 255},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="16" height="12">
				<defs>
					<rect id="red-target" width="8" height="12" fill="red"/>
					<rect id="blue-target" width="8" height="12" fill="blue"/>
				</defs>` + tt.use + `</svg>`)
			img, err := Render(src, Options{Width: 16, Height: 12})
			if err != nil {
				t.Fatalf("Render(): %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(4, 6)).(color.NRGBA)
			if got != tt.want {
				t.Fatalf("referenced pixel = %#v, want %#v", got, tt.want)
			}
		})
	}
}


// L1878: <use> accepts only valid local fragment references; external document
// URLs, bare identifiers, and malformed fragment escapes must not bind to a
// coincidentally named local element.
func TestUseRejectsNonLocalAndMalformedReferences(t *testing.T) {
	tests := []struct {
		name string
		href string
	}{
		{name: "absolute external URL", href: "https://example.invalid/asset.svg#shape"},
		{name: "relative external document URL", href: "asset.svg#shape"},
		{name: "bare identifier without fragment marker", href: "shape"},
		{name: "malformed percent escape", href: "#shape%ZZ"},
		{name: "empty fragment", href: "#"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
				<defs><rect id="shape" width="12" height="10" fill="red"/></defs>
				<use href="` + tt.href + `"/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 10})
			if err != nil {
				t.Fatalf("Render(): %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
			if got.A != 0 {
				t.Fatalf("reference %q unexpectedly resolved to local #shape: %#v", tt.href, got)
			}
		})
	}
}


// L1879: percent-encoded UTF-8 fragments identify the same local SVG ID as
// literal UTF-8, while invalid UTF-8 octets must not resolve to that target.
func TestUsePercentEncodedLocalFragmentReferences(t *testing.T) {
	tests := []struct {
		name string
		href string
		want color.NRGBA
	}{
		{
			name: "literal UTF-8 fragment",
			href: "#shapeé",
			want: color.NRGBA{R: 255, A: 255},
		},
		{
			name: "percent-encoded UTF-8 fragment",
			href: "#shape%C3%A9",
			want: color.NRGBA{R: 255, A: 255},
		},
		{
			name: "invalid UTF-8 fragment octet",
			href: "#shape%FF",
			want: color.NRGBA{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
				<defs><rect id="shapeé" width="12" height="10" fill="red"/></defs>
				<use href="` + tt.href + `"/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 10})
			if err != nil {
				t.Fatalf("Render(%q): %v", tt.href, err)
			}
			got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
			if got != tt.want {
				t.Fatalf("reference %q pixel = %#v, want %#v", tt.href, got, tt.want)
			}
		})
	}
}


// L1880: URI percent-escape hex digits are case-insensitive, and a decoded
// reserved-but-XML-Name-safe hyphen must match the literal SVG ID.
func TestUsePercentEscapeHexCaseAndDecodedHyphen(t *testing.T) {
	tests := []struct {
		name string
		href string
	}{
		{name: "uppercase hex digits", href: "#shape%2Done"},
		{name: "lowercase hex digits", href: "#shape%2done"},
		{name: "literal hyphen", href: "#shape-one"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
				<defs><rect id="shape-one" width="12" height="10" fill="red"/></defs>
				<use href="` + tt.href + `"/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 10})
			if err != nil {
				t.Fatalf("Render(%q): %v", tt.href, err)
			}
			got := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
			want := color.NRGBA{R: 255, A: 255}
			if got != want {
				t.Fatalf("reference %q pixel = %#v, want %#v", tt.href, got, want)
			}
		})
	}
}


// L2154: use resolves its fragment against the final document ID target,
// including when a later graphics element replaces an earlier target.
func TestUseUsesFinalDuplicateIDTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<g id="shared"><rect width="4" height="4" fill="red"/></g>
			<g id="shared"><rect width="4" height="4" fill="blue"/></g>
		</defs>
		<use href="#shared" x="2" y="1"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 6})
	if err != nil { t.Fatalf("Render use final duplicate ID target: %v", err) }
	got := img.RGBAAt(3, 2)
	if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
		t.Fatalf("use pixel = %#v, want opaque blue from final duplicate ID target", got)
	}
}


// L2155: a symbol reference must also use the final document ID target when
// a later symbol replaces an earlier symbol with the same ID.
func TestUseSymbolUsesFinalDuplicateIDTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<symbol id="shared-symbol" viewBox="0 0 4 4"><rect width="4" height="4" fill="red"/></symbol>
			<symbol id="shared-symbol" viewBox="0 0 4 4"><rect width="4" height="4" fill="blue"/></symbol>
		</defs>
		<use href="#shared-symbol" x="2" y="1" width="4" height="4"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 6})
	if err != nil { t.Fatalf("Render use final duplicate symbol target: %v", err) }
	got := img.RGBAAt(3, 2)
	if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
		t.Fatalf("symbol use pixel = %#v, want opaque blue from final duplicate symbol", got)
	}
}


func TestUseHrefResolvesAgainstXMLBaseAndDocumentIdentity(t *testing.T) {
	tests := []struct {
		name, rootAttrs, href, baseURI string
		wantRed bool
	}{
		{
			name: "absolute same-document URI resolves locally",
			rootAttrs: "",
			href: "https://example.test/drawing.svg#shape",
			baseURI: "https://example.test/drawing.svg",
			wantRed: true,
		},
		{
			name: "fragment under external XML Base is not a local ID",
			rootAttrs: ` xml:base="https://cdn.example.test/assets/sprite.svg"`,
			href: "#shape",
			wantRed: false,
		},
		{
			name: "fragment without any base retains standalone behavior",
			rootAttrs: "",
			href: "#shape",
			wantRed: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"` + tt.rootAttrs + `>
				<defs><rect id="shape" width="4" height="4" fill="red"/></defs>
				<use href="` + tt.href + `"/>
			</svg>`)
			img, err := Render(src, Options{Width: 4, Height: 4, BaseURI: tt.baseURI})
			if err != nil { t.Fatalf("Render() error = %v", err) }
			got := img.RGBAAt(2, 2)
			if tt.wantRed && (got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240) {
				t.Fatalf("pixel = %#v, want opaque red local reference", got)
			}
			if !tt.wantRed && got.A != 0 {
				t.Fatalf("pixel = %#v, want unresolved external reference to remain unpainted", got)
			}
		})
	}
}


// CSS math declarations are not applicable to use width/height; XML
// width/height attributes alone override the referenced symbol viewport.

func TestUseSymbolStylesheetCSSMathDimensionsAreIgnored(t *testing.T) {
 render:=func(style,use string)*image.RGBA{
  src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="60"><style>`+style+`</style>
   <defs><symbol id="math-sized" viewBox="0 0 100 60" preserveAspectRatio="none"><rect width="100" height="60" fill="red"/></symbol></defs>`+use+`</svg>`)
  img,err:=Render(src,Options{Width:100,Height:60});if err!=nil{t.Fatalf("Render(): %v",err)};return img
 }
 css:=render(`.math-sized { width:calc(50% - 10px);height:min(50%,20px) }`,`<use class="math-sized" href="#math-sized" x="5" y="7"/>`)
 plain:=render("",`<use href="#math-sized" x="5" y="7"/>`)
 if !bytes.Equal(css.Pix,plain.Pix){t.Fatal("CSS width/height math declarations must be ignored on use")}
}


// DEV-033b: SVG 2 appends the use x/y translation after the use element's
// transform list. Compare each instance against the equivalent explicit
// transform list so paint servers (including userSpaceOnUse masks) share the
// same composed coordinate frame.
func TestUseSupplementalXYTranslationAppendsAfterHostTransform(t *testing.T) {
	cases := []struct {
		name, hostTransform, expandedTransform string
	}{
		{name: "rotation", hostTransform: "rotate(30)", expandedTransform: "rotate(30) translate(20 10)"},
		{name: "non-uniform scale", hostTransform: "scale(1.5 0.75)", expandedTransform: "scale(1.5 0.75) translate(20 10)"},
		{name: "skew", hostTransform: "skewX(18)", expandedTransform: "skewX(18) translate(20 10)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defs := `<defs>
				<mask id="use-transform-mask" maskUnits="userSpaceOnUse"
					x="0" y="0" width="12" height="8" maskContentUnits="userSpaceOnUse">
					<rect x="0" y="0" width="12" height="8" fill="white"/>
				</mask>
				<g id="use-transform-target">
					<rect x="0" y="0" width="12" height="8" fill="crimson"/>
				</g>
			</defs>`
			useSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60">` + defs +
				`<use href="#use-transform-target" x="20" y="10" transform="` + tc.hostTransform + `" mask="url(#use-transform-mask)"/>` +
				`</svg>`
			expandedSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60">` + defs +
				`<g transform="` + tc.expandedTransform + `" mask="url(#use-transform-mask)"><rect x="0" y="0" width="12" height="8" fill="crimson"/></g>` +
				`</svg>`
			got, err := Render([]byte(useSVG), Options{Width: 80, Height: 60})
			if err != nil {
				t.Fatalf("Render(use instance): %v", err)
			}
			want, err := Render([]byte(expandedSVG), Options{Width: 80, Height: 60})
			if err != nil {
				t.Fatalf("Render(explicit transform expansion): %v", err)
			}
			for y := 0; y < 60; y++ {
				for x := 0; x < 80; x++ {
					if actual, expected := got.RGBAAt(x, y), want.RGBAAt(x, y); actual != expected {
						t.Fatalf("use supplemental translation differs from appended transform list at (%d,%d): got %#v, want %#v",
							x, y, actual, expected)
					}
				}
			}
		})
	}
}

func TestParsedSVGDocumentCachesStylesheetRules(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<style>rect { fill: blue; }</style>
		<rect id="target" width="2" height="2"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse stylesheet cache fixture: %v", err)
	}
	if !root.cssRulesCacheReady {
		t.Fatal("parsed SVG document did not initialize its stylesheet rule cache")
	}
	if len(root.cssRulesCache) != 1 {
		t.Fatalf("cached stylesheet rule count = %d, want 1", len(root.cssRulesCache))
	}
	target := root.children[1]
	if got, ok := styleProperty(target, "fill"); !ok || got != "blue" {
		t.Fatalf("cached stylesheet fill = %q, present=%v; want blue", got, ok)
	}
}

func TestSVGDocumentUsesContextPaintDetectionAndCache(t *testing.T) {
	plain := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{
		{name: "defs", namespaceURI: svgNamespaceURI, children: []*svgNode{
			{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "nested"}},
		}},
	}}
	plain.children[0].parent = plain
	plain.children[0].children[0].parent = plain.children[0]
	budget := &temporarySurfaceBudget{}
	if svgDocumentUsesContextPaint(plain.children[0].children[0], budget) {
		t.Fatal("document without context paints was reported as using context paint")
	}
	if !budget.contextPaintUsageChecked[plain] {
		t.Fatal("document context-paint scan result was not cached")
	}
	if budget.documentRootByNode[plain.children[0].children[0]] != plain {
		t.Fatal("document root was not memoized for a nested reference target")
	}
	if got := svgDocumentRoot(plain.children[0].children[0], budget); got != plain {
		t.Fatalf("memoized document root = %p, want %p", got, plain)
	}

	styled := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{
		{name: "style", namespaceURI: svgNamespaceURI, text: "rect { fill: context-fill; }", hasText: true},
		{name: "defs", namespaceURI: svgNamespaceURI, children: []*svgNode{
			{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"width": "2", "height": "2"}},
		}},
	}}
	styled.children[0].parent = styled
	styled.children[1].parent = styled
	styled.children[1].children[0].parent = styled.children[1]
	if !svgDocumentUsesContextPaint(styled.children[1].children[0], &temporarySurfaceBudget{}) {
		t.Fatal("embedded stylesheet context-fill declaration was not detected")
	}

	inline := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{
		{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"style": "stroke: context-stroke"}},
	}}
	inline.children[0].parent = inline
	if !svgDocumentUsesContextPaint(inline.children[0], &temporarySurfaceBudget{}) {
		t.Fatal("inline context-stroke declaration was not detected")
	}

	gradientDoc := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{
		{name: "defs", namespaceURI: svgNamespaceURI, children: []*svgNode{
			{name: "linearGradient", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "paint"}},
		}},
		{name: "rect", namespaceURI: svgNamespaceURI, attrs: map[string]string{"style": "fill: url(#paint)"}},
	}}
	gradientDoc.children[0].parent = gradientDoc
	gradientDoc.children[0].children[0].parent = gradientDoc.children[0]
	gradientDoc.children[1].parent = gradientDoc
	gradientBudget := &temporarySurfaceBudget{}
	if !svgDocumentNeedsGradientResolution(gradientDoc.children[1], gradientBudget) {
		t.Fatal("document gradient definition and URL paint were not detected")
	}
	if !gradientBudget.gradientResolutionUsageChecked[gradientDoc] {
		t.Fatal("gradient-resolution scan result was not cached")
	}
	if got := rootComputedFontSizeWithBudget(gradientDoc.children[1], gradientBudget); got != 16 {
		t.Fatalf("default root computed font size = %v, want 16", got)
	}
	if !gradientBudget.rootFontSizeChecked[gradientDoc] {
		t.Fatal("root computed font size was not memoized")
	}
	if svgDocumentNeedsGradientResolution(plain, &temporarySurfaceBudget{}) {
		t.Fatal("document without gradients or URL paint unexpectedly requires gradient resolution")
	}
}


// SVG 2 §7.8 limits CSS width/height sizing properties to the outermost
// <svg>. Nested SVG viewports keep their XML dimensions even when a stylesheet
// declares same-named CSS properties.
func TestNestedSVGViewportIgnoresCSSWidthAndHeight(t *testing.T) {
	base := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<style>.nested-viewport { width:4px; height:3px }</style>
		<svg class="nested-viewport" x="2" y="2" width="8" height="6" viewBox="0 0 8 6" preserveAspectRatio="none">
			<rect width="8" height="6" fill="red"/>
		</svg>
	</svg>`)
	withoutCSS := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12">
		<svg x="2" y="2" width="8" height="6" viewBox="0 0 8 6" preserveAspectRatio="none">
			<rect width="8" height="6" fill="red"/>
		</svg>
	</svg>`)
	got, err := Render(base, Options{Width: 20, Height: 12})
	if err != nil { t.Fatalf("Render(nested SVG with CSS sizing declarations): %v", err) }
	want, err := Render(withoutCSS, Options{Width: 20, Height: 12})
	if err != nil { t.Fatalf("Render(nested SVG XML sizing baseline): %v", err) }
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("CSS width/height declarations changed nested SVG XML viewport dimensions")
	}
	if p := got.RGBAAt(9, 7); p.R < 240 || p.A < 240 {
		t.Fatalf("nested SVG XML viewport was not preserved: pixel (9,7) = %#v", p)
	}
	if p := got.RGBAAt(10, 7); p.A != 0 {
		t.Fatalf("nested SVG CSS width unexpectedly expanded viewport: pixel (10,7) = %#v", p)
	}
}
