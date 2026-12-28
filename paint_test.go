package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"testing"
)

// Consolidated from paint_test.go
func TestUnifiedPaintRasterizerMatchesSolidFill(t *testing.T) {
	paths := [][]pathPoint{{{1.1, 1.2}, {7.8, 1.4}, {6.9, 7.7}, {1.3, 6.8}}}
	want := image.NewRGBA(image.Rect(0, 0, 10, 10))
	got := image.NewRGBA(image.Rect(0, 0, 10, 10))
	paint := color.NRGBA{R: 30, G: 120, B: 210, A: 180}
	fillFloatSubpaths(want, paths, paint, "nonzero")
	rasterizeFloatPaint(got, paths, "nonzero", func(_, _ float64) color.Color { return paint })
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			if got.RGBAAt(x, y) != want.RGBAAt(x, y) {
				t.Fatalf("pixel (%d,%d): unified=%#v legacy=%#v", x, y, got.RGBAAt(x, y), want.RGBAAt(x, y))
			}
		}
	}
}

func TestRasterizeFloatPaintWithErrorStopsAtFirstFailedSample(t *testing.T) {
	failure := errors.New("paint sampling failed")
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	paths := [][]pathPoint{{{0, 0}, {4, 0}, {4, 4}, {0, 4}}}
	calls := 0
	err := rasterizeFloatPaintWithError(dst, paths, "nonzero", func(_, _ float64) (color.Color, error) {
		calls++
		return nil, failure
	})
	if !errors.Is(err, failure) { t.Fatalf("error = %v, want %v", err, failure) }
	if calls != 1 { t.Fatalf("sample calls = %d, want 1", calls) }
}

func TestResolveSVGPaintSelectsGradientAndSolid(t *testing.T) {
	solid := color.NRGBA{R: 1, G: 2, B: 3, A: 255}
	style := svgStyle{fill: solid}
	if _, ok := resolveSVGPaint(style, nil, nil).(solidSVGPaint); !ok {
		t.Fatal("solid fill did not resolve to solidSVGPaint")
	}
	gradient := &svgGradient{kind: "linearGradient", stops: []gradientStop{{offset: 0, col: color.NRGBA{A: 255}}}}
	style.fillRef = "paint"
	if got, ok := resolveSVGPaint(style, map[string]*svgGradient{"paint": gradient}, nil).(gradientSVGPaint); !ok || got.gradient != gradient {
		t.Fatal("gradient reference did not resolve to gradientSVGPaint")
	}
	style.fillRef = "missing"
	if _, ok := resolveSVGPaint(style, nil, nil).(solidSVGPaint); !ok {
		t.Fatal("unresolved paint reference should retain solid fallback")
	}
	if got := resolveSVGPaint(svgStyle{}, nil, nil); got != nil {
		t.Fatalf("empty style resolved to %#v, want nil", got)
	}
}

// Consolidated from paint_fallback_render_test.go
func renderPaintFallbackFilterFixture(t *testing.T, property, value string) []byte {
	t.Helper()
	target := ""
	if property == "fill" {
		target = `<rect x="1" y="3" width="5" height="4" fill="` + value + `" stroke="none" filter="url(#f)"/>`
	} else {
		target = `<path d="M2 5H9" fill="none" stroke="` + value + `" stroke-width="4" filter="url(#f)"/>`
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="f"><feOffset in="` + map[string]string{"fill": "FillPaint", "stroke": "StrokePaint"}[property] + `" dx="2"/></filter></defs>
		` + target + `
	</svg>`)
	img, err := Render(source, Options{Width: 16, Height: 12})
	if err != nil { t.Fatalf("Render(%s fallback %q): %v", property, value, err) }
	return append([]byte(nil), img.Pix...)
}

func TestSVGFilterPaintServerFallbackRendersForFillAndStroke(t *testing.T) {
	for _, tc := range []struct{ property, fallback, literal string }{
		{"fill", "url(#missing-fill) #e04020", "#e04020"},
		{"stroke", "url('#missing-stroke') #20c080", "#20c080"},
	} {
		t.Run(tc.property+"/"+tc.fallback, func(t *testing.T) {
			got := renderPaintFallbackFilterFixture(t, tc.property, tc.fallback)
			want := renderPaintFallbackFilterFixture(t, tc.property, tc.literal)
			if !bytes.Equal(got, want) {
				t.Fatalf("%s paint-server fallback %q differs from literal paint %q", tc.property, tc.fallback, tc.literal)
			}
		})
	}
}

// Consolidated from paint_server_current_color_tree_render_test.go
func renderPatternCurrentColorContent(t *testing.T, childFill string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<g color="#8040c0">
			<defs><pattern id="paint" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="` + childFill + `"/>
			</pattern></defs>
			<rect width="12" height="8" fill="url(#paint)"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render pattern child fill %q: %v", childFill, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGPatternContentCurrentColorUsesDefinitionAncestor(t *testing.T) {
	got := renderPatternCurrentColorContent(t, "currentColor")
	want := renderPatternCurrentColorContent(t, "#8040c0")
	if !bytes.Equal(got, want) {
		t.Fatal("pattern child currentColor differs from definition-ancestor color")
	}
}

func renderMarkerCurrentColorContent(t *testing.T, childFill string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10">
		<g color="#8040c0">
			<defs><marker id="arrow" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="2">
				<path d="M0 0L4 2L0 4Z" fill="` + childFill + `"/>
			</marker></defs>
			<path d="M3 5H10" fill="none" stroke="black" stroke-width="1" marker-end="url(#arrow)"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 16, Height: 10})
	if err != nil {
		t.Fatalf("Render marker child fill %q: %v", childFill, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGMarkerContentCurrentColorUsesDefinitionAncestor(t *testing.T) {
	got := renderMarkerCurrentColorContent(t, "currentColor")
	want := renderMarkerCurrentColorContent(t, "#8040c0")
	if !bytes.Equal(got, want) {
		t.Fatal("marker child currentColor differs from definition-ancestor color")
	}
}

// Consolidated from paint_server_current_color_href_hosts_render_test.go
func renderGradientCurrentColorHrefHosts(t *testing.T, stopColor string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<g color="#e04020">
			<defs><linearGradient id="base"><stop offset="0" stop-color="` + stopColor + `"/></linearGradient></defs>
		</g>
		<g color="#20a060"><defs><linearGradient id="derived" href="#base"/></defs></g>
		<g color="#2040c0"><rect x="0" y="0" width="8" height="8" fill="url(#derived)"/></g>
		<g color="#c0a020"><rect x="8" y="0" width="8" height="8" fill="url(#derived)"/></g>
	</svg>`)
	img, err := Render(source, Options{Width: 16, Height: 8})
	if err != nil {
		t.Fatalf("Render gradient href currentColor hosts: %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGGradientHrefInheritedCurrentColorStopsStayBoundToDefinition(t *testing.T) {
	got := renderGradientCurrentColorHrefHosts(t, "currentColor")
	want := renderGradientCurrentColorHrefHosts(t, "#e04020")
	if !bytes.Equal(got, want) {
		t.Fatal("inherited gradient stops changed currentColor with derived definition or paint host")
	}
}

func renderPatternCurrentColorHrefHosts(t *testing.T, childFill string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<g color="#e04020">
			<defs><pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="` + childFill + `"/>
			</pattern></defs>
		</g>
		<g color="#20a060">
			<defs><pattern id="derived" href="#base"/></defs>
		</g>
		<g color="#2040c0"><rect x="0" y="0" width="8" height="8" fill="url(#derived)"/></g>
		<g color="#c0a020"><rect x="8" y="0" width="8" height="8" fill="url(#derived)"/></g>
	</svg>`)
	img, err := Render(source, Options{Width: 16, Height: 8})
	if err != nil {
		t.Fatalf("Render pattern href currentColor hosts: %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGPatternHrefContentCurrentColorUsesReferencingPatternTree(t *testing.T) {
	got := renderPatternCurrentColorHrefHosts(t, "currentColor")
	want := renderPatternCurrentColorHrefHosts(t, "#20a060")
	if !bytes.Equal(got, want) {
		t.Fatal("inherited pattern content currentColor did not use the referencing pattern's computed color")
	}
}

// Consolidated from paint_rasterizer_test.go
func TestRasterizeFloatPaintFillsInterior(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	red := color.RGBA{R: 255, A: 255}

	rasterizeFloatPaint(dst, [][]pathPoint{{
		{x: 1, y: 1},
		{x: 3, y: 1},
		{x: 3, y: 3},
		{x: 1, y: 3},
	}}, "nonzero", func(_, _ float64) color.Color {
		return red
	})

	if got := dst.RGBAAt(1, 1); got != red {
		t.Fatalf("interior pixel = %#v, want %#v", got, red)
	}
	if got := dst.RGBAAt(0, 0); got.A != 0 {
		t.Fatalf("exterior pixel alpha = %d, want 0", got.A)
	}
}

func TestRasterizeFloatPaintHonorsEvenOddHoles(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 6, 6))
	blue := color.RGBA{B: 255, A: 255}
	paths := [][]pathPoint{
		{{x: 0, y: 0}, {x: 6, y: 0}, {x: 6, y: 6}, {x: 0, y: 6}},
		{{x: 2, y: 2}, {x: 4, y: 2}, {x: 4, y: 4}, {x: 2, y: 4}},
	}

	rasterizeFloatPaint(dst, paths, "evenodd", func(_, _ float64) color.Color {
		return blue
	})

	if got := dst.RGBAAt(1, 1); got != blue {
		t.Fatalf("outer region pixel = %#v, want %#v", got, blue)
	}
	if got := dst.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("hole pixel alpha = %d, want 0", got.A)
	}
}

func TestRasterizeFloatPaintClipsToDestinationBounds(t *testing.T) {
	dst := image.NewRGBA(image.Rect(2, 2, 4, 4))
	green := color.RGBA{G: 255, A: 255}
	paths := [][]pathPoint{{
		{x: -10, y: -10},
		{x: 10, y: -10},
		{x: 10, y: 10},
		{x: -10, y: 10},
	}}

	rasterizeFloatPaint(dst, paths, "nonzero", func(_, _ float64) color.Color {
		return green
	})

	if got := dst.RGBAAt(2, 2); got != green {
		t.Fatalf("clipped interior pixel = %#v, want %#v", got, green)
	}
}

func TestRasterizeFloatPaintHandlesExtremeAndNonFiniteBounds(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	calls := 0
	sample := func(_, _ float64) color.Color {
		calls++
		return color.White
	}
	for _, points := range [][]pathPoint{
		{{x: 1e300, y: 1e300}, {x: 1e300 + 1e290, y: 1e300}, {x: 1e300, y: 1e300 + 1e290}},
		{{x: 0, y: 0}, {x: 2, y: 0}, {x: math.NaN(), y: 2}},
		{{x: 0, y: 0}, {x: 2, y: 0}, {x: math.Inf(1), y: 2}},
	} {
		rasterizeFloatPaint(dst, [][]pathPoint{points}, "nonzero", sample)
	}
	if calls != 0 {
		t.Fatalf("sample called %d times for invalid or off-canvas geometry, want 0", calls)
	}
}

func TestRasterizeFloatPaintHandlesExtremeCrossingEdges(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	paths := [][]pathPoint{{
		{x: -1e300, y: -1e300},
		{x: 1e300, y: -1e300},
		{x: 1e300, y: 1e300},
		{x: -1e300, y: 1e300},
	}}
	rasterizeFloatPaint(dst, paths, "nonzero", func(_, _ float64) color.Color {
		return white
	})
	if got := dst.RGBAAt(1, 1); got != white {
		t.Fatalf("interior pixel with extreme crossing edges = %#v, want %#v", got, white)
	}
}

// Consolidated from paint_fallback_reference_resolution_render_test.go
func renderPaintFallbackDocument(t *testing.T, source string) []byte {
	t.Helper()
	img, err := Render([]byte(source), Options{Width: 12, Height: 6})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGPaintFallbackResolvedGradientOverridesFallback(t *testing.T) {
	withFallback := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<linearGradient id="base"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="red"/></linearGradient>
			<linearGradient id="middle" href="#base"/>
			<linearGradient id="paint" href="#middle"/>
		</defs>
		<rect width="12" height="6" fill="url(#paint) blue"/>
	</svg>`
	withoutFallback := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<linearGradient id="base"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="red"/></linearGradient>
			<linearGradient id="middle" href="#base"/>
			<linearGradient id="paint" href="#middle"/>
		</defs>
		<rect width="12" height="6" fill="url(#paint)"/>
	</svg>`
	got := renderPaintFallbackDocument(t, withFallback)
	want := renderPaintFallbackDocument(t, withoutFallback)
	if !bytes.Equal(got, want) {
		t.Fatal("resolved multi-level Gradient must take precedence over its fallback color")
	}
}

func TestSVGPaintFallbackUsedWhenGradientHrefCycleCannotResolve(t *testing.T) {
	withFallback := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<linearGradient id="a" href="#b"/>
			<linearGradient id="b" href="#a"/>
		</defs>
		<rect width="12" height="6" fill="url(#a) #20c080"/>
	</svg>`
	literal := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<rect width="12" height="6" fill="#20c080"/>
	</svg>`
	got := renderPaintFallbackDocument(t, withFallback)
	want := renderPaintFallbackDocument(t, literal)
	if !bytes.Equal(got, want) {
		t.Fatal("unresolved cyclic Gradient should use explicit SVG2 fallback paint")
	}
}

func TestSVGPaintFallbackUsedWhenPatternHrefCycleCannotResolve(t *testing.T) {
	withFallback := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<pattern id="a" href="#b"/>
			<pattern id="b" href="#a"/>
		</defs>
		<rect width="12" height="6" fill="url(#a) #8040c0"/>
	</svg>`
	literal := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<rect width="12" height="6" fill="#8040c0"/>
	</svg>`
	got := renderPaintFallbackDocument(t, withFallback)
	want := renderPaintFallbackDocument(t, literal)
	if !bytes.Equal(got, want) {
		t.Fatal("unresolved cyclic Pattern should use explicit SVG2 fallback paint")
	}
}


func TestSVGPaintFallbackResolvedPatternOverridesFallback(t *testing.T) {
	withFallback := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="6"><rect width="4" height="6" fill="red"/></pattern>
			<pattern id="middle" href="#base"/>
			<pattern id="paint" href="#middle"/>
		</defs>
		<rect width="12" height="6" fill="url(#paint) blue"/>
	</svg>`
	withoutFallback := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="6"><rect width="4" height="6" fill="red"/></pattern>
			<pattern id="middle" href="#base"/>
			<pattern id="paint" href="#middle"/>
		</defs>
		<rect width="12" height="6" fill="url(#paint)"/>
	</svg>`
	if got, want := renderPaintFallbackDocument(t, withFallback), renderPaintFallbackDocument(t, withoutFallback); !bytes.Equal(got, want) {
		t.Fatal("resolved multi-level Pattern must take precedence over its fallback color")
	}
}

// Consolidated from paint_fallback_test.go
func TestParseSVGPaintReferenceFallbackGrammar(t *testing.T) {
	current := color.NRGBA{R: 18, G: 160, B: 224, A: 255}
	tests := []struct {
		name string
		input string
		wantRef string
		want color.NRGBA
		wantValid bool
	}{
		{name: "color fallback", input: "url(#paint) red", wantRef: "paint", want: color.NRGBA{R: 255, A: 255}, wantValid: true},
		{name: "quoted double URL and currentColor", input: `url("#paint") currentColor`, wantRef: "paint", want: current, wantValid: true},
		{name: "quoted single URL and functional color", input: `url('#paint') rgb(0 128 255 / 50%)`, wantRef: "paint", want: color.NRGBA{G: 128, B: 255, A: 128}, wantValid: true},
		{name: "none fallback", input: "url(#paint) none", wantRef: "paint", wantValid: true},
		{name: "omitted fallback", input: "url(#paint)", wantRef: "paint", wantValid: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ref, fallback, valid := parseSVGPaintReference(tc.input, current)
			if valid != tc.wantValid || ref != tc.wantRef {
				t.Fatalf("parseSVGPaintReference(%q) = (%q, %v, %v), want ref %q valid %v", tc.input, ref, fallback, valid, tc.wantRef, tc.wantValid)
			}
			if tc.want.A == 0 {
				if fallback != nil { t.Fatalf("fallback = %#v, want nil", fallback) }
				return
			}
			got := color.NRGBAModel.Convert(fallback).(color.NRGBA)
			if got != tc.want { t.Fatalf("fallback = %#v, want %#v", got, tc.want) }
		})
	}
}

func TestParseSVGPaintReferenceRejectsInvalidURLsAndFallbacks(t *testing.T) {
	for _, input := range []string{
		"url(#paint",
		"url() red",
		"url(#) red",
		"url(other) red",
		"url(#paint) not-a-color",
		"url(#paint) url(#other)",
		"url(#paint) red blue",
		"url(#paint) #12xz",
	} {
		if ref, fallback, valid := parseSVGPaintReference(input, color.Black); valid || ref != "" || fallback != nil {
			t.Errorf("parseSVGPaintReference(%q) = (%q, %#v, %v), want invalid", input, ref, fallback, valid)
		}
	}
}

func TestSVGStyleResolvesFillAndStrokePaintFallbacks(t *testing.T) {
	parent := svgStyle{fill: color.Black, stroke: color.Black, currentColor: color.NRGBA{R: 18, G: 160, B: 224, A: 255}, opacity: 1, fillOpacity: 1, strokeOpacity: 1}
	node := &svgNode{attrs: map[string]string{
		"fill": `url("#missing-fill") currentColor`,
		"stroke": "url(#missing-stroke) #20c080",
	}}
	got := styleFor(node, parent)
	if got.fillRef != "missing-fill" || color.NRGBAModel.Convert(got.fill).(color.NRGBA) != (color.NRGBA{R: 18, G: 160, B: 224, A: 255}) {
		t.Fatalf("fill fallback style = (ref %q, color %#v)", got.fillRef, got.fill)
	}
	if got.strokeRef != "missing-stroke" || color.NRGBAModel.Convert(got.stroke).(color.NRGBA) != (color.NRGBA{G: 192, B: 128, A: 255}) {
		t.Fatalf("stroke fallback style = (ref %q, color %#v)", got.strokeRef, got.stroke)
	}
}

func TestSVGStyleInvalidPaintDeclarationDoesNotReplaceInheritedPaint(t *testing.T) {
	inherited := color.NRGBA{R: 30, G: 90, B: 150, A: 255}
	parent := svgStyle{fill: inherited, stroke: inherited, currentColor: color.Black}
	node := &svgNode{attrs: map[string]string{"fill": "url(#missing) invalid-fallback", "stroke": "url(#missing) invalid-fallback"}}
	got := styleFor(node, parent)
	if got.fill != inherited || got.stroke != inherited || got.fillRef != "" || got.strokeRef != "" {
		t.Fatalf("invalid paint declarations changed inherited paint: fill=(%q,%#v) stroke=(%q,%#v)", got.fillRef, got.fill, got.strokeRef, got.stroke)
	}
}


func TestResolvedPaintServerTakesPrecedenceOverFallback(t *testing.T) {
	parent := svgStyle{fill: color.Black, currentColor: color.Black}
	node := &svgNode{attrs: map[string]string{"fill": "url(#paint) red"}}
	style := styleFor(node, parent)
	gradient := &svgGradient{kind: "linearGradient", stops: []gradientStop{{offset: 0, col: color.NRGBA{R: 0, G: 0, B: 255, A: 255}}}}
	if _, ok := resolveSVGPaint(style, map[string]*svgGradient{"paint": gradient}, nil).(gradientSVGPaint); !ok {
		t.Fatal("resolved gradient should take precedence over fallback color")
	}
	pattern := &svgPattern{}
	if _, ok := resolveSVGPaint(style, nil, map[string]*svgPattern{"paint": pattern}).(patternSVGPaint); !ok {
		t.Fatal("resolved pattern should take precedence over fallback color")
	}
	if _, ok := resolveSVGPaint(style, nil, nil).(solidSVGPaint); !ok {
		t.Fatal("unresolved paint server should resolve to its explicit solid fallback")
	}
}

func TestSVGPaintServerNoneFallbackResolvesTransparent(t *testing.T) {
	parent := svgStyle{fill: color.Black, currentColor: color.Black}
	node := &svgNode{attrs: map[string]string{"fill": "url(#missing) none"}}
	style := styleFor(node, parent)
	if style.fillRef != "missing" || style.fill != nil {
		t.Fatalf("none fallback style = (ref %q, fill %#v), want missing reference and transparent fallback", style.fillRef, style.fill)
	}
	if got := resolveSVGPaint(style, nil, nil); got != nil {
		t.Fatalf("unresolved none fallback resolved to %#v, want transparent paint", got)
	}
}


func TestParseSVGPaintReferenceExternalIRIUsesFallback(t *testing.T) {
	for _, input := range []string{
		"url(icons.svg#paint) orange",
		`url("https://example.test/paint.svg#shape") currentColor`,
	} {
		ref, fallback, valid := parseSVGPaintReference(input, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
		if !valid || ref == "" || fallback == nil {
			t.Fatalf("parseSVGPaintReference(%q) = (%q, %#v, %v), want valid external IRI and fallback", input, ref, fallback, valid)
		}
	}
}


// URL tokenizer and fallback grammar cases belong to the paint module.
func TestParseSVGPaintReferenceFallbackGrammarURLReferenceCases(t *testing.T) {
	current := parseColor("#123456")
	tests := []struct {
		name string
		raw string
		wantRef string
		wantFallback color.Color
		wantValid bool
	}{
		{name: "none fallback", raw: "url(#missing) none", wantRef: "missing", wantValid: true},
		{name: "omitted fallback", raw: "url(#missing)", wantRef: "missing", wantValid: true},
		{name: "currentColor fallback", raw: "url(#missing) currentColor", wantRef: "missing", wantFallback: current, wantValid: true},
		{name: "hex color fallback", raw: "url(#missing) #123456", wantRef: "missing", wantFallback: current, wantValid: true},
		{name: "CSS initial is not a fallback paint", raw: "url(#missing) initial"},
		{name: "CSS inherit is not a fallback paint", raw: "url(#missing) inherit"},
		{name: "CSS unset is not a fallback paint", raw: "url(#missing) unset"},
		{name: "two fallback tokens", raw: "url(#missing) red blue"},
		{name: "trailing junk", raw: "url(#missing) red !important"},
		{name: "whitespace-only omitted fallback", raw: "url(#missing)   ", wantRef: "missing", wantValid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ref, fallback, valid := parseSVGPaintReference(tt.raw, current)
			if ref != tt.wantRef || valid != tt.wantValid {
				t.Fatalf("parseSVGPaintReference(%q) = (%q, %#v, %v), want ref %q valid %v", tt.raw, ref, fallback, valid, tt.wantRef, tt.wantValid)
			}
			if tt.wantFallback == nil {
				if fallback != nil {
					t.Fatalf("fallback = %#v, want nil", fallback)
				}
				return
			}
			got := color.NRGBAModel.Convert(fallback).(color.NRGBA)
			want := color.NRGBAModel.Convert(tt.wantFallback).(color.NRGBA)
			if got != want {
				t.Fatalf("fallback = %#v, want %#v", got, want)
			}
		})
	}
}

// Consolidated from current_color_test.go
func TestCurrentColorResolvesFillAndStroke(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20">
		<g color="#12a0e0">
			<rect x="0" y="0" width="10" height="10" fill="currentColor"/>
			<rect x="15" y="0" width="10" height="10" fill="none" stroke="currentColor" stroke-width="4"/>
		</g>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	fill:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	stroke:=color.NRGBAModel.Convert(img.At(15,5)).(color.NRGBA)
	if fill.R<15||fill.G<155||fill.B<215||fill.A<240 {t.Fatalf("currentColor fill mismatch: %#v",fill)}
	if stroke.R<15||stroke.G<155||stroke.B<215||stroke.A<240 {t.Fatalf("currentColor stroke mismatch: %#v",stroke)}
}

func TestCurrentColorStylePropertyIsOrderIndependent(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<rect width="10" height="10" style="fill:currentColor;color:#ff0000"/>
		<rect x="10" width="10" height="10" style="color:#0000ff;fill:currentColor"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	red:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	blue:=color.NRGBAModel.Convert(img.At(15,5)).(color.NRGBA)
	if red.R<240||red.G>15||red.B>15 {t.Fatalf("CSS currentColor should be red independent of declaration order: %#v",red)}
	if blue.B<240||blue.R>15||blue.G>15 {t.Fatalf("CSS currentColor should be blue independent of declaration order: %#v",blue)}
}

func TestCurrentColorDefaultsToBlack(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><rect width="10" height="10" fill="currentColor"/></svg>`)
	opts:=DefaultOptions();opts.Width=10;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	if got.R>5||got.G>5||got.B>5||got.A<240 {t.Fatalf("default currentColor should be black: %#v",got)}
}

func TestPaintInitialAndInheritKeywords(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="10">
		<g fill="#00aa00" stroke="#0000ff" stroke-width="2">
			<rect width="10" height="10" style="fill:inherit"/>
			<rect x="10" width="10" height="10" style="fill:initial;stroke:initial"/>
			<rect x="20" width="10" height="10" style="fill:unset"/>
		</g>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	inherited:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	initial:=color.NRGBAModel.Convert(img.At(15,5)).(color.NRGBA)
	unset:=color.NRGBAModel.Convert(img.At(25,5)).(color.NRGBA)
	if inherited.G<150||inherited.R>20 {t.Fatalf("fill:inherit should preserve parent paint: %#v",inherited)}
	if initial.R>15||initial.G>15||initial.B>15 {t.Fatalf("fill:initial should use initial black paint: %#v",initial)}
	if unset.G<150||unset.R>20 {t.Fatalf("fill:unset should inherit parent paint: %#v",unset)}
}

func TestCSSInheritOverridesPresentationAttribute(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<g fill="#00aa00">
			<rect width="10" height="10" fill="#ff0000" style="fill:inherit"/>
			<rect x="10" width="10" height="10" fill="#ff0000" style="fill:unset"/>
		</g>
	</svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	for _,x:=range []int{5,15} {
		got:=color.NRGBAModel.Convert(img.At(x,5)).(color.NRGBA)
		if got.G<150||got.R>20 {t.Fatalf("CSS inherit/unset must override presentation attribute at x=%d: %#v",x,got)}
	}
}

func TestCurrentColorInitialResetsToBlack(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">
		<g color="#ff0000"><rect width="10" height="10" style="color:initial;fill:currentColor"/></g>
	</svg>`)
	opts:=DefaultOptions();opts.Width=10;opts.Height=10
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(5,5)).(color.NRGBA)
	if got.R>5||got.G>5||got.B>5||got.A<240 {t.Fatalf("color:initial should reset currentColor to black: %#v",got)}
}


// L743: inherited stroke becomes unset when the winning var() declaration is
// invalid at computed-value time; lower cascade candidates are not reselected.
func TestStrokeInvalidAtComputedValueUsesInheritedValue(t *testing.T) {
	tests := []struct {
		name       string
		stylesheet string
		childAttrs string
		want       color.NRGBA
	}{
		{
			name:       "invalid inline value beats presentation hint",
			childAttrs: `stroke="red" style="stroke: var(--missing-stroke)"`,
			want:       color.NRGBA{G: 255, A: 255},
		},
		{
			name:       "invalid stylesheet value beats presentation hint",
			stylesheet: `rect { stroke: var(--missing-stroke) }`,
			childAttrs: `stroke="red"`,
			want:       color.NRGBA{G: 255, A: 255},
		},
		{
			name:       "invalid important stylesheet beats normal inline value",
			stylesheet: `rect { stroke: var(--missing-stroke) !important }`,
			childAttrs: `stroke="red" style="stroke: blue"`,
			want:       color.NRGBA{G: 255, A: 255},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<style>` + tc.stylesheet + `</style>
				<g stroke="lime" stroke-width="2" fill="none">
					<rect x="3" y="3" width="6" height="6" ` + tc.childAttrs + `/>
				</g>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render(invalid computed stroke): %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("computed stroke pixel = %#v, want %#v", got, tc.want)
			}
		})
	}
}


// L743: color is inherited and must resolve var() at computed-value time,
// including the unset behavior for invalid winning declarations.
func TestColorCustomPropertyComputedValueCascade(t *testing.T) {
	tests := []struct {
		name       string
		parentAttr string
		childAttrs string
		stylesheet string
		want       color.NRGBA
	}{
		{
			name:       "invalid inline declaration inherits instead of presentation hint",
			parentAttr: `color="lime"`,
			childAttrs: `color="red" style="color: var(--missing-color)"`,
			want:       color.NRGBA{G: 255, A: 255},
		},
		{
			name:       "invalid stylesheet declaration inherits instead of presentation hint",
			parentAttr: `color="lime"`,
			childAttrs: `color="red"`,
			stylesheet: `rect { color: var(--missing-color) }`,
			want:       color.NRGBA{G: 255, A: 255},
		},
		{
			name:       "invalid important stylesheet beats normal inline then inherits",
			parentAttr: `color="lime"`,
			childAttrs: `color="red" style="color: blue"`,
			stylesheet: `rect { color: var(--missing-color) !important }`,
			want:       color.NRGBA{G: 255, A: 255},
		},
		{
			name:       "valid inherited custom property resolves color",
			parentAttr: `style="--instance-color: blue"`,
			childAttrs: `style="color: var(--instance-color)"`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "valid var fallback resolves color",
			childAttrs: `style="color: var(--missing-color, blue)"`,
			want:       color.NRGBA{B: 255, A: 255},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<style>` + tc.stylesheet + `</style>
				<g ` + tc.parentAttr + `>
					<rect width="8" height="8" fill="currentColor" ` + tc.childAttrs + `/>
				</g>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 8})
			if err != nil {
				t.Fatalf("Render(color custom property computed value): %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("computed currentColor pixel = %#v, want %#v", got, tc.want)
			}
		})
	}
}


// L913: audit inherited presentation-property computation as one module-level
// matrix. These assertions exercise the existing styleFor path directly; they
// are source-level regressions until executed in a Go environment.
func TestSVGPresentationPropertiesInheritComputedValues(t *testing.T) {
	parentNode := &svgNode{namespaceURI: "http://www.w3.org/2000/svg", name: "g", attrs: map[string]string{
		"fill": "#123456",
		"stroke": "#abcdef",
		"color": "#804020",
		"stroke-width": "3",
		"fill-opacity": "0.4",
		"stroke-opacity": "0.6",
		"fill-rule": "evenodd",
		"clip-rule": "evenodd",
		"stroke-linecap": "round",
		"stroke-linejoin": "bevel",
		"stroke-miterlimit": "7",
		"stroke-dasharray": "2 3",
		"stroke-dashoffset": "1.5",
		"visibility": "hidden",
		"font-size": "20",
		"color-interpolation-filters": "sRGB",
		"opacity": "0.25",
		"vector-effect": "non-scaling-stroke",
	}}
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16,
	}
	parent := styleFor(parentNode, base)
	child := styleFor(&svgNode{namespaceURI: "http://www.w3.org/2000/svg", name: "rect", attrs: map[string]string{}}, parent)

	if got := color.NRGBAModel.Convert(child.fill).(color.NRGBA); got != (color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}) {
		t.Errorf("inherited fill = %#v", got)
	}
	if got := color.NRGBAModel.Convert(child.stroke).(color.NRGBA); got != (color.NRGBA{R: 0xab, G: 0xcd, B: 0xef, A: 0xff}) {
		t.Errorf("inherited stroke = %#v", got)
	}
	if got := color.NRGBAModel.Convert(child.currentColor).(color.NRGBA); got != (color.NRGBA{R: 0x80, G: 0x40, B: 0x20, A: 0xff}) {
		t.Errorf("inherited currentColor = %#v", got)
	}
	if child.strokeWidth != 3 || child.fillOpacity != 0.4 || child.strokeOpacity != 0.6 {
		t.Errorf("inherited stroke/fill metrics = width %v fill-opacity %v stroke-opacity %v", child.strokeWidth, child.fillOpacity, child.strokeOpacity)
	}
	if child.fillRule != "evenodd" || child.clipRule != "evenodd" {
		t.Errorf("inherited fill/clip rules = %q/%q", child.fillRule, child.clipRule)
	}
	if child.lineCap != "round" || child.lineJoin != "bevel" || child.miterLimit != 7 {
		t.Errorf("inherited stroke geometry = %q/%q/%v", child.lineCap, child.lineJoin, child.miterLimit)
	}
	if len(child.dashArray) != 2 || child.dashArray[0] != 2 || child.dashArray[1] != 3 || child.dashOffset != 1.5 {
		t.Errorf("inherited dash pattern = %v offset %v", child.dashArray, child.dashOffset)
	}
	if child.visibility != "hidden" || child.fontSize != 20 || child.colorInterpolationFilters != "sRGB" {
		t.Errorf("inherited visibility/font/filter interpolation = %q/%v/%q", child.visibility, child.fontSize, child.colorInterpolationFilters)
	}
	// These two properties are deliberately not inherited.
	if child.opacity != 1 {
		t.Errorf("opacity inherited as %v, want initial 1", child.opacity)
	}
	if child.nonScalingStroke {
		t.Error("vector-effect/non-scaling-stroke unexpectedly inherited")
	}
}

// L913: explicit CSS-wide initial values must reset the supported properties
// to their initial values rather than retaining the parent's computed values.
func TestSVGPresentationPropertiesInitialValueMatrix(t *testing.T) {
	parent := svgStyle{
		fill: color.NRGBA{R: 1, A: 255}, stroke: color.NRGBA{G: 2, A: 255},
		currentColor: color.NRGBA{B: 3, A: 255}, strokeWidth: 9,
		opacity: 0.25, fillOpacity: 0.2, strokeOpacity: 0.3,
		fillRule: "evenodd", clipRule: "evenodd", lineCap: "round",
		lineJoin: "bevel", miterLimit: 8, dashArray: []float64{2, 4},
		dashOffset: 3, visibility: "hidden", fontSize: 24,
		colorInterpolationFilters: "sRGB",
	}
	node := &svgNode{name: "rect", attrs: map[string]string{
		"fill": "initial", "stroke": "initial", "color": "initial",
		"stroke-width": "initial", "opacity": "initial",
		"fill-opacity": "initial", "stroke-opacity": "initial",
		"fill-rule": "initial", "clip-rule": "initial",
		"stroke-linecap": "initial", "stroke-linejoin": "initial",
		"stroke-miterlimit": "initial", "stroke-dasharray": "initial",
		"stroke-dashoffset": "initial", "visibility": "initial",
		"font-size": "initial", "color-interpolation-filters": "initial",
	}}
	got := styleFor(node, parent)
	if c := color.NRGBAModel.Convert(got.fill).(color.NRGBA); c != (color.NRGBA{A: 255}) {
		t.Errorf("fill initial = %#v, want opaque black", c)
	}
	if got.stroke != nil {
		t.Errorf("stroke initial = %#v, want none", got.stroke)
	}
	if c := color.NRGBAModel.Convert(got.currentColor).(color.NRGBA); c != (color.NRGBA{A: 255}) {
		t.Errorf("color initial = %#v, want opaque black", c)
	}
	if got.strokeWidth != 1 || got.opacity != 1 || got.fillOpacity != 1 || got.strokeOpacity != 1 {
		t.Errorf("initial opacity/width values = %v/%v/%v/%v", got.strokeWidth, got.opacity, got.fillOpacity, got.strokeOpacity)
	}
	if got.fillRule != "nonzero" || got.clipRule != "nonzero" {
		t.Errorf("initial fill/clip rules = %q/%q", got.fillRule, got.clipRule)
	}
	if got.lineCap != "butt" || got.lineJoin != "miter" || got.miterLimit != 4 {
		t.Errorf("initial stroke geometry = %q/%q/%v", got.lineCap, got.lineJoin, got.miterLimit)
	}
	if len(got.dashArray) != 0 || got.dashOffset != 0 {
		t.Errorf("initial dash values = %v offset %v", got.dashArray, got.dashOffset)
	}
	if got.visibility != "visible" || got.fontSize != 16 || got.colorInterpolationFilters != "linearRGB" {
		t.Errorf("initial visibility/font/filter interpolation = %q/%v/%q", got.visibility, got.fontSize, got.colorInterpolationFilters)
	}
}


// L914: malformed declarations must be skipped without preventing later
// declarations from participating, and the last valid declaration for a
// property wins at the same origin and importance.
func TestCSSDeclarationParsingRecoveryAndDuplicateOrder(t *testing.T) {
	tests := []struct {
		name       string
		stylesheet string
		attributes string
	}{
		{
			name:       "stylesheet recovers after malformed declaration",
			stylesheet: `rect { fill: red; malformed declaration; stroke: blue; fill: lime; }`,
		},
		{
			name:       "inline style recovers after malformed declaration",
			attributes: `style="fill: red; malformed declaration; stroke: blue; fill: lime"`,
		},
		{
			name:       "stylesheet skips unknown property and keeps later declarations",
			stylesheet: `rect { unknown-property: purple; fill: lime; stroke: blue; }`,
		},
		{
			name:       "inline style skips empty property and keeps later declarations",
			attributes: `style=": purple; fill: lime; stroke: blue"`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<style>` + tc.stylesheet + `</style>
				<rect x="2" y="2" width="8" height="8" fill="black"
					stroke="none" stroke-width="2" ` + tc.attributes + `/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render(declaration recovery): %v", err)
			}
			fill := color.NRGBAModel.Convert(img.At(6, 6)).(color.NRGBA)
			if fill.G < 240 || fill.R > 15 || fill.B > 15 || fill.A < 240 {
				t.Errorf("recovered/last fill declaration = %#v, want opaque lime", fill)
			}
			stroke := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
			if stroke.B < 240 || stroke.R > 15 || stroke.G > 15 || stroke.A < 240 {
				t.Errorf("declaration after malformed/unknown entry = %#v, want opaque blue stroke", stroke)
			}
		})
	}
}


// L915: importance outranks later normal declarations, while source order
// decides between declarations with equal importance. Invalid priority suffixes
// must not be promoted to important declarations.
func TestCSSImportantDeclarationPriorityAndSourceOrder(t *testing.T) {
	tests := []struct {
		name       string
		stylesheet string
		attributes string
		wantFill   color.NRGBA
		wantStroke color.NRGBA
	}{
		{
			name:       "stylesheet important beats later normal declarations",
			stylesheet: `rect { fill: red !important; fill: lime; stroke: blue !important; stroke: green; }`,
			wantFill:   color.NRGBA{R: 255, A: 255},
			wantStroke: color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "inline important beats later normal declarations",
			attributes: `style="fill: red !important; fill: lime; stroke: blue !important; stroke: green"`,
			wantFill:   color.NRGBA{R: 255, A: 255},
			wantStroke: color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "later important declaration wins equal priority",
			stylesheet: `rect { fill: red !important; fill: lime !important; stroke: blue !important; stroke: green !important; }`,
			wantFill:   color.NRGBA{G: 255, A: 255},
			wantStroke: color.NRGBA{G: 128, A: 255},
		},
		{
			name:       "malformed importance suffix is not promoted",
			attributes: `style="fill: red !important junk; fill: lime; stroke: blue !important junk; stroke: green"`,
			wantFill:   color.NRGBA{G: 255, A: 255},
			wantStroke: color.NRGBA{G: 128, A: 255},
		},
		{
			name:       "whitespace after priority delimiter remains important",
			attributes: `style="fill: red ! important; fill: lime; stroke: blue ! important; stroke: green"`,
			wantFill:   color.NRGBA{R: 255, A: 255},
			wantStroke: color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "escaped priority identifier remains important",
			attributes: `style="fill: red !impor\74 ant; fill: lime; stroke: blue !impor\74 ant; stroke: green"`,
			wantFill:   color.NRGBA{R: 255, A: 255},
			wantStroke: color.NRGBA{B: 255, A: 255},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<style>` + tc.stylesheet + `</style>
				<rect x="2" y="2" width="8" height="8" fill="black"
					stroke="none" stroke-width="2" ` + tc.attributes + `/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render(important declaration cascade): %v", err)
			}
			fill := color.NRGBAModel.Convert(img.At(6, 6)).(color.NRGBA)
			if fill != tc.wantFill {
				t.Errorf("computed fill = %#v, want %#v", fill, tc.wantFill)
			}
			stroke := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
			if stroke != tc.wantStroke {
				t.Errorf("computed stroke = %#v, want %#v", stroke, tc.wantStroke)
			}
		})
	}
}


// L915: author stylesheet declarations outrank SVG presentation hints;
// inline declarations outrank normal stylesheet declarations, while !important
// stylesheet declarations still outrank normal inline declarations.
func TestSVGPresentationHintStylesheetAndInlineCascade(t *testing.T) {
	tests := []struct {
		name       string
		stylesheet string
		attributes string
		target     string
		want       color.NRGBA
	}{
		{
			name:       "stylesheet overrides presentation hint",
			stylesheet: `rect { fill: blue }`,
			attributes: `fill="red"`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "inline style overrides normal stylesheet",
			stylesheet: `rect { fill: blue }`,
			attributes: `fill="red" style="fill: lime"`,
			want:       color.NRGBA{G: 255, A: 255},
		},
		{
			name:       "important stylesheet overrides normal inline style",
			stylesheet: `rect { fill: blue !important }`,
			attributes: `fill="red" style="fill: lime"`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "more specific class selector overrides type selector",
			stylesheet: `rect { fill: red } .target { fill: blue }`,
			attributes: `class="target"`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "more specific id selector overrides class selector",
			stylesheet: `.target { fill: red } #chosen { fill: blue }`,
			attributes: `id="chosen" class="target"`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "later equal-specificity rule wins",
			stylesheet: `rect { fill: red } rect { fill: lime }`,
			want:       color.NRGBA{G: 255, A: 255},
		},
		{
			name:       "where contributes zero specificity",
			stylesheet: `rect { fill: lime } :where(#target) { fill: red }`,
			target:     `<rect id="target" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{G: 255, A: 255},
		},
		{
			name:       "is uses maximum argument specificity",
			stylesheet: `.target { fill: lime } :is(rect, #target) { fill: red }`,
			target:     `<rect id="target" class="target" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{R: 255, A: 255},
		},
		{
			name:       "not uses maximum argument specificity",
			stylesheet: `.target { fill: lime } rect:not(#other, .missing) { fill: red }`,
			target:     `<rect id="target" class="target" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{R: 255, A: 255},
		},
		{
			name:       "is ignores invalid selector-list branches",
			stylesheet: `.target { fill: lime } :is(:unknown, #target) { fill: red }`,
			target:     `<rect id="target" class="target" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{R: 255, A: 255},
		},
		{
			name:       "not rejects an unforgiving invalid selector list",
			stylesheet: `.target { fill: lime } rect:not(#other, :unknown) { fill: red }`,
			target:     `<rect id="target" class="target" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{G: 255, A: 255},
		},
		{
			name:       "nested is and where preserve selector-list grouping",
			stylesheet: `.target { fill: lime } :is(:where(.target), #other) { fill: red }`,
			target:     `<rect id="target" class="target" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{R: 255, A: 255},
		},
		{
			name:       "comma inside quoted attribute value is not a list separator",
			stylesheet: `:is([data-label="a,b"], #other) { fill: red }`,
			target:     `<rect id="target" data-label="a,b" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{R: 255, A: 255},
		},
		{
			name:       "comma inside nested attribute selector stays grouped",
			stylesheet: `:is(:not([data-label="x,y"]), #other) { fill: red }`,
			target:     `<rect id="target" data-label="a,b" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{R: 255, A: 255},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			target := tc.target
			if target == "" {
				target = `<rect x="2" y="2" width="8" height="8" fill="black" ` + tc.attributes + `/>`
			}
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<style>` + tc.stylesheet + `</style>
				` + target + `
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render(presentation hint and author cascade): %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(6, 6)).(color.NRGBA)
			if got != tc.want {
				t.Errorf("computed fill = %#v, want %#v", got, tc.want)
			}
		})
	}
}


// L916: exercise the supported embedded-CSS selector grammar through actual
// style resolution. Keep selector cases together so future grammar changes can
// extend one table rather than proliferating test files.
func TestSVGStylesheetSelectorMatching(t *testing.T) {
	tests := []struct {
		name       string
		stylesheet string
		target     string
		want       color.NRGBA
	}{
		{
			name:       "type selector",
			stylesheet: `rect { fill: blue }`,
			target:     `<rect id="target" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "universal selector",
			stylesheet: `* { fill: blue }`,
			target:     `<rect id="target" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "id and class compound",
			stylesheet: `#target.hot { fill: blue }`,
			target:     `<rect id="target" class="hot cold" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "attribute exact match",
			stylesheet: `[data-kind="hot"] { fill: blue }`,
			target:     `<rect id="target" data-kind="hot" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "attribute token match",
			stylesheet: `[data-kind~="hot"] { fill: blue }`,
			target:     `<rect id="target" data-kind="warm hot cold" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "attribute prefix match",
			stylesheet: `[data-kind^="ho"] { fill: blue }`,
			target:     `<rect id="target" data-kind="hot" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "descendant combinator",
			stylesheet: `svg g rect { fill: blue }`,
			target:     `<g><rect id="target" x="2" y="2" width="8" height="8"/></g>`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "child combinator",
			stylesheet: `g > rect { fill: blue }`,
			target:     `<g><rect id="target" x="2" y="2" width="8" height="8"/></g>`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "adjacent sibling combinator",
			stylesheet: `circle + rect { fill: blue }`,
			target:     `<g><circle cx="1" cy="1" r="1"/><rect id="target" x="2" y="2" width="8" height="8"/></g>`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "general sibling combinator",
			stylesheet: `circle ~ rect { fill: blue }`,
			target:     `<g><circle cx="1" cy="1" r="1"/><rect id="target" x="2" y="2" width="8" height="8"/></g>`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "escaped class identifier",
			stylesheet: `.ta\72 get { fill: blue }`,
			target:     `<rect id="target" class="target" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "selector group",
			stylesheet: `.not-present, rect { fill: blue }`,
			target:     `<rect id="target" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{B: 255, A: 255},
		},
		{
			name:       "namespace-qualified SVG type",
			stylesheet: `@namespace svg "http://www.w3.org/2000/svg"; svg|rect { fill: blue }`,
			target:     `<rect id="target" x="2" y="2" width="8" height="8"/>`,
			want:       color.NRGBA{B: 255, A: 255},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<style>` + tc.stylesheet + `</style>
				` + tc.target + `
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render(selector matching): %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(6, 6)).(color.NRGBA)
			if got != tc.want {
				t.Errorf("computed fill = %#v, want %#v", got, tc.want)
			}
		})
	}
}


// L917: CSS :empty must count every character-data node, including whitespace,
// while ignoring comments and requiring the absence of element children.
func TestCSSStructuralPseudoClassEmptyCharacterData(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{name: "empty element", body: "", want: true},
		{name: "whitespace character data", body: " \n\t ", want: false},
		{name: "non-whitespace character data", body: "content", want: false},
		{name: "comment only", body: "<!-- comment -->", want: true},
		{name: "element child", body: "<rect/>", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root, err := parseSVG(bytes.NewBufferString(
				`<svg xmlns="http://www.w3.org/2000/svg"><g>` + tc.body + `</g></svg>`,
			))
			if err != nil {
				t.Fatalf("parseSVG: %v", err)
			}
			if len(root.children) != 1 {
				t.Fatalf("root children = %d, want 1", len(root.children))
			}
			got := cssPseudo(root.children[0], "empty", "")
			if got != tc.want {
				t.Errorf(":empty = %v, want %v", got, tc.want)
			}
		})
	}
}


// L918: CSS *-of-type positions are based on the expanded element name,
// including the namespace URI, not merely the local name.
func TestCSSOfTypePseudoClassesRespectNamespaces(t *testing.T) {
	root, err := parseSVG(bytes.NewBufferString(`
		<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:foreign">
			<g>
				<rect id="svg-first"/>
				<foreign:rect id="foreign-only"/>
				<rect id="svg-second"/>
			</g>
		</svg>`))
	if err != nil {
		t.Fatalf("parseSVG: %v", err)
	}
	if len(root.children) != 1 || len(root.children[0].children) != 3 {
		t.Fatalf("unexpected parsed sibling structure")
	}
	siblings := root.children[0].children
	cases := []struct {
		name string
		node *svgNode
		pseudo string
		argument string
		want bool
	}{
		{name: "first SVG rect is first of type", node: siblings[0], pseudo: "first-of-type", want: true},
		{name: "foreign rect is first of its own type", node: siblings[1], pseudo: "first-of-type", want: true},
		{name: "foreign rect is last of its own type", node: siblings[1], pseudo: "last-of-type", want: true},
		{name: "second SVG rect is not first of type", node: siblings[2], pseudo: "first-of-type", want: false},
		{name: "second SVG rect is second of type", node: siblings[2], pseudo: "nth-of-type", argument: "2", want: true},
		{name: "foreign rect is not second of SVG type", node: siblings[1], pseudo: "nth-of-type", argument: "2", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := cssPseudo(tc.node, tc.pseudo, tc.argument); got != tc.want {
				t.Errorf("%s(%q) = %v, want %v", tc.pseudo, tc.argument, got, tc.want)
			}
		})
	}
}


// L919: nth-child filtering counts only siblings matching the selector list,
// while nth arithmetic must remain correct at signed integer boundaries.
func TestCSSNthChildFilteredPositionsAndArithmetic(t *testing.T) {
	root, err := parseSVG(bytes.NewBufferString(`
		<svg xmlns="http://www.w3.org/2000/svg">
			<g>
				<rect id="pick-1" class="pick"/>
				<circle id="skip" class="skip"/>
				<rect id="pick-2" class="pick"/>
				<rect id="other" class="other"/>
				<rect id="pick-3" class="pick"/>
			</g>
		</svg>`))
	if err != nil {
		t.Fatalf("parseSVG: %v", err)
	}
	siblings := root.children[0].children
	cases := []struct {
		name string
		index int
		pseudo string
		argument string
		want bool
	}{
		{name: "second matching child", index: 2, pseudo: "nth-child", argument: "2 of .pick", want: true},
		{name: "first matching child is not second", index: 0, pseudo: "nth-child", argument: "2 of .pick", want: false},
		{name: "second matching child from end", index: 2, pseudo: "nth-last-child", argument: "2 of .pick", want: true},
		{name: "fourth matching child from end is absent", index: 0, pseudo: "nth-last-child", argument: "4 of .pick", want: false},
		{name: "selector list includes other", index: 3, pseudo: "nth-child", argument: "3 of .pick, .other", want: true},
		{name: "odd filtered position", index: 4, pseudo: "nth-child", argument: "odd of .pick", want: true},
		{name: "even filtered position", index: 2, pseudo: "nth-child", argument: "even of .pick", want: true},
		{name: "filtered selector excludes target", index: 1, pseudo: "nth-child", argument: "1 of .pick", want: false},
		{name: "malformed formula rejected", index: 2, pseudo: "nth-child", argument: "2n+-1 of .pick", want: false},
		{name: "empty filter rejected", index: 2, pseudo: "nth-child", argument: "2n of ", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := cssPseudo(siblings[tc.index], tc.pseudo, tc.argument); got != tc.want {
				t.Errorf("%s(%q) = %v, want %v", tc.pseudo, tc.argument, got, tc.want)
			}
		})
	}

	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	arithmetic := []struct {
		name string
		position, a, b int
		want bool
	}{
		{name: "positive coefficient with minimum offset", position: 1, a: 1, b: minInt, want: true},
		{name: "negative coefficient with maximum offset", position: 1, a: -1, b: maxInt, want: true},
		{name: "minimum coefficient does not overflow", position: 1, a: minInt, b: maxInt, want: false},
		{name: "zero coefficient is exact", position: 2, a: 0, b: 2, want: true},
		{name: "negative sequence cannot grow upward", position: 3, a: -2, b: 1, want: false},
	}
	for _, tc := range arithmetic {
		t.Run(tc.name, func(t *testing.T) {
			if got := cssNthMatches(tc.position, tc.a, tc.b); got != tc.want {
				t.Errorf("cssNthMatches(%d, %d, %d) = %v, want %v", tc.position, tc.a, tc.b, got, tc.want)
			}
		})
	}
}


func TestCSSBasicStructuralPseudoClassPositions(t *testing.T) {
	root, err := parseSVG(bytes.NewBufferString(`
		<svg xmlns="http://www.w3.org/2000/svg">
			<g id="parent"><rect id="first"/><circle id="middle"/><rect id="last"/></g>
			<g id="single"><path/></g>
		</svg>`))
	if err != nil {
		t.Fatalf("parseSVG: %v", err)
	}
	parent, single := root.children[0], root.children[1]
	cases := []struct {
		name string
		node *svgNode
		pseudo string
		want bool
	}{
		{name: "document element is root", node: root, pseudo: "root", want: true},
		{name: "child is not root", node: parent, pseudo: "root", want: false},
		{name: "first child", node: parent.children[0], pseudo: "first-child", want: true},
		{name: "last child", node: parent.children[2], pseudo: "last-child", want: true},
		{name: "middle is not first child", node: parent.children[1], pseudo: "first-child", want: false},
		{name: "single element child", node: single.children[0], pseudo: "only-child", want: true},
		{name: "multiple element children", node: parent.children[0], pseudo: "only-child", want: false},
		{name: "first rect of type", node: parent.children[0], pseudo: "first-of-type", want: true},
		{name: "last rect of type", node: parent.children[2], pseudo: "last-of-type", want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := cssPseudo(tc.node, tc.pseudo, ""); got != tc.want {
				t.Errorf("%s = %v, want %v", tc.pseudo, got, tc.want)
			}
		})
	}
}


// L922: functional selector arguments retain CSS escapes and namespace semantics.
func TestCSSFunctionalPseudoEscapesAndNamespaces(t *testing.T) {
	root, err := parseSVG(bytes.NewBufferString(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foo="urn:example:shapes"><g><rect id="target" class="target"/></g></svg>`))
	if err != nil {
		t.Fatalf("parseSVG: %v", err)
	}
	target := root.children[0].children[0]
	for _, tc := range []struct {
		name     string
		selector string
		want     bool
	}{
		{name: "escaped class in is", selector: `:is(.ta\72 get)`, want: true},
		{name: "escaped class in where", selector: `:where(.ta\72 get)`, want: true},
		{name: "escaped class in not", selector: `:not(.other\2d class)`, want: true},
		{name: "nonmatching escaped class in is", selector: `:is(.other\2d class)`, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchCSSSelector(target, tc.selector); got != tc.want {
				t.Errorf("matchCSSSelector(%q) = %v, want %v", tc.selector, got, tc.want)
			}
		})
	}

	resolved, ok := resolveCSSNamespaceSelectors(`:is(foo|rect, :not(svg|circle))`, map[string]string{
		"foo": "urn:example:shapes",
		"svg": "http://www.w3.org/2000/svg",
	})
	if !ok {
		t.Fatal("resolveCSSNamespaceSelectors rejected nested namespace selectors")
	}
	if want := `:is({urn:example:shapes}rect, :not({http://www.w3.org/2000/svg}circle))`; resolved != want {
		t.Errorf("resolved selector = %q, want %q", resolved, want)
	}
}

func TestCSSSelectorListRejectsMalformedFunctionalArguments(t *testing.T) {
	for _, selector := range []string{
		`:is(.valid, :not(.broken)`,
		`:is([data-value="unterminated], .valid)`,
		`:is(.valid, .dangling\)`,
	} {
		t.Run(selector, func(t *testing.T) {
			if matchCSSSelector(&svgNode{name: "rect", attrs: map[string]string{"class": "valid"}}, selector) {
				t.Errorf("malformed selector %q unexpectedly matched", selector)
			}
			if _, _, _, ok := cssSpecificity(selector); ok {
				t.Errorf("malformed selector %q unexpectedly had specificity", selector)
			}
		})
	}
}


// L923: forgiving and unforgiving functional selector lists handle empty members differently.
func TestCSSFunctionalPseudoEmptyListMembers(t *testing.T) {
	node := &svgNode{name: "rect", attrs: map[string]string{"class": "valid"}}
	for _, tc := range []struct {
		name     string
		selector string
		want     bool
	}{
		{name: "is ignores trailing empty member", selector: `:is(.valid,)`, want: true},
		{name: "where ignores leading empty member", selector: `:where(, .valid)`, want: true},
		{name: "not rejects trailing empty member", selector: `:not(.other,)`, want: false},
		{name: "not rejects leading empty member", selector: `:not(, .other)`, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchCSSSelector(node, tc.selector); got != tc.want {
				t.Errorf("matchCSSSelector(%q) = %v, want %v", tc.selector, got, tc.want)
			}
		})
	}
	if _, _, _, ok := cssSpecificity(`:not(.other,)`); ok {
		t.Fatal("strict :not() selector list with an empty member must be invalid")
	}
	if _, _, _, ok := cssSpecificity(`:is(.valid,)`); !ok {
		t.Fatal("forgiving :is() selector list should retain its valid member")
	}
}

func TestCSSDefaultNamespacePropagatesIntoFunctionalSelectors(t *testing.T) {
	got, ok := applyCSSDefaultNamespace(`:is(rect, :not(circle))`, "http://www.w3.org/2000/svg")
	if !ok {
		t.Fatal("applyCSSDefaultNamespace rejected nested functional selectors")
	}
	want := `:is({http://www.w3.org/2000/svg}rect, :not({http://www.w3.org/2000/svg}circle))`
	if got != want {
		t.Errorf("default namespace result = %q, want %q", got, want)
	}
}


// L924: functional selector nesting is bounded at the configured CSS depth,
// and a rejected over-depth rule must not prevent following rules from applying.
func TestCSSFunctionalSelectorNestingDepthBoundaryAndRecovery(t *testing.T) {
	node := &svgNode{name: "rect", attrs: map[string]string{"class": "target"}}
	atLimit := strings.Repeat(":is(", maxCSSNestingDepth) + ".target" + strings.Repeat(")", maxCSSNestingDepth)
	if !matchCSSSelector(node, atLimit) {
		t.Fatal("functional selector at maxCSSNestingDepth did not match")
	}
	if _, _, _, ok := cssSpecificity(atLimit); !ok {
		t.Fatal("functional selector at maxCSSNestingDepth has no valid specificity")
	}

	overLimit := strings.Repeat(":is(", maxCSSNestingDepth+1) + ".target" + strings.Repeat(")", maxCSSNestingDepth+1)
	if matchCSSSelector(node, overLimit) {
		t.Fatal("functional selector beyond maxCSSNestingDepth unexpectedly matched")
	}
	if _, _, _, ok := cssSpecificity(overLimit); ok {
		t.Fatal("functional selector beyond maxCSSNestingDepth unexpectedly has valid specificity")
	}

	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<style>
			.target { fill: red; }
			` + overLimit + ` { fill: blue; }
			.target { fill: lime; }
		</style>
		<rect class="target" width="12" height="12"/>
	</svg>`)
	img, err := Render(source, Options{Width: 12, Height: 12})
	if err != nil {
		t.Fatalf("Render(stylesheet with over-depth selector): %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(6, 6)).(color.NRGBA)
	if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("later valid rule after over-depth selector produced %#v, want opaque lime", got)
	}
}


// L925: specificity counters reject arithmetic overflow instead of wrapping,
// while long but representable selectors retain their exact tuple.
func TestCSSSpecificityAccumulationBoundaries(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	if got, ok := addCSSSpecificity(maxInt-1, 1); !ok || got != maxInt {
		t.Fatalf("maximum representable specificity addition = (%d, %v), want (%d, true)", got, ok, maxInt)
	}
	if _, ok := addCSSSpecificity(maxInt, 1); ok {
		t.Fatal("specificity addition overflow was accepted")
	}
	if _, ok := addCSSSpecificity(0, -1); ok {
		t.Fatal("negative specificity increment was accepted")
	}

	const classCount = 8192
	selector := strings.Repeat(".x", classCount)
	ids, classes, types, ok := cssSpecificity(selector)
	if !ok {
		t.Fatal("long representable class selector was rejected")
	}
	if ids != 0 || classes != classCount || types != 0 {
		t.Fatalf("specificity = (%d, %d, %d), want (0, %d, 0)", ids, classes, types, classCount)
	}

	// Specificity is compared as a tuple, not as a packed or weighted scalar.
	idHeavy := strings.Repeat(".x", 100) + "#target"
	classHeavy := strings.Repeat(".x", 101)
	a, b, c, ok := cssSpecificity(idHeavy)
	if !ok {
		t.Fatal("ID-heavy selector was rejected")
	}
	d, e, f, ok := cssSpecificity(classHeavy)
	if !ok {
		t.Fatal("class-heavy selector was rejected")
	}
	if !(a > d || a == d && (b > e || b == e && c > f)) {
		t.Fatalf("specificity tuple (%d,%d,%d) should outrank (%d,%d,%d)", a, b, c, d, e, f)
	}
}


// L926: balanced CSS blocks beyond the nesting budget are discarded as a
// single malformed rule/at-rule, without suppressing later valid rules.
func TestCSSOverDepthBalancedBlocksRecoverFollowingRules(t *testing.T) {
	nested := strings.Repeat("x{", maxCSSNestingDepth) +
		"ignored: red;" + strings.Repeat("}", maxCSSNestingDepth)
	stylesheet := "rect {" + nested + "}" +
		"@unknown {" + nested + "}" +
		"rect { fill: lime; }"

	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<style>` + stylesheet + `</style>
		<rect width="12" height="12" fill="red"/>
	</svg>`)
	img, err := Render(source, Options{Width: 12, Height: 12})
	if err != nil {
		t.Fatalf("Render(stylesheet with balanced over-depth blocks): %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(6, 6)).(color.NRGBA)
	if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("valid rule after over-depth rule/at-rule produced %#v, want opaque lime", got)
	}
}


// L927: at-rule and namespace prelude scanners must track delimiter types,
// enforce the shared nesting budget, and recover after malformed preludes.
func TestCSSAtRuleAndNamespacePreludeDelimiterValidation(t *testing.T) {
	remaining, ok := skipCSSAtRule("@media screen and ([)] { .bad { fill: red; } } rect { fill: lime; }")
	if ok {
		t.Fatal("skipCSSAtRule accepted a prelude with mismatched delimiters")
	}
	if !strings.Contains(remaining, "rect { fill: lime; }") {
		t.Fatalf("at-rule recovery lost following stylesheet content: %q", remaining)
	}

	namespaces, rest, ok := parseCSSNamespacePrelude(
		`@namespace broken ([)]; @namespace svg "urn:test"; svg|rect { fill: lime; }`,
	)
	if !ok {
		t.Fatal("parseCSSNamespacePrelude rejected content after a malformed namespace declaration")
	}
	if got := namespaces["svg"]; got != "urn:test" {
		t.Fatalf("valid namespace after malformed declaration = %q, want %q", got, "urn:test")
	}
	if !strings.Contains(rest, "svg|rect") {
		t.Fatalf("namespace prelude recovery lost following qualified rule: %q", rest)
	}
}


// L929: malformed declarations are discarded at the next top-level separator,
// while escaped CRLF string continuations remain valid CSS string content.
func TestCSSDeclarationRecoveryAndEscapedLineContinuation(t *testing.T) {
	declarations := splitCSSDeclarations("fill: rgb(1, 2, 3]; fill: lime; stroke: black")
	if len(declarations) != 3 || strings.TrimSpace(declarations[0]) != "" ||
		strings.TrimSpace(declarations[1]) != "fill: lime" ||
		strings.TrimSpace(declarations[2]) != "stroke: black" {
		t.Fatalf("declaration recovery = %#v, want invalid first declaration and two preserved declarations", declarations)
	}

	property, value, ok := splitCSSPropertyValue("font-family: \"A\\\r\nB\"")
	if !ok || strings.TrimSpace(property) != "font-family" || !strings.Contains(value, "\\\r\n") {
		t.Fatalf("escaped CRLF continuation was not retained: (%q, %q, %v)", property, value, ok)
	}
	if _, _, ok := splitCSSPropertyValue("font-family: \"A\r\nB\""); ok {
		t.Fatal("raw CRLF inside a CSS string was accepted")
	}

	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<rect width="12" height="12" style="fill: rgb(1, 2, 3]; fill: lime; stroke: black"/>
	</svg>`)
	img, err := Render(source, Options{Width: 12, Height: 12})
	if err != nil {
		t.Fatalf("Render after malformed inline declaration: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(6, 6)).(color.NRGBA)
	if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("valid declaration after malformed inline declaration produced %#v, want opaque lime", got)
	}
}


// L928: namespace URL tokens share the CSS nesting budget and string rules.
func TestCSSNamespaceURLTokenBoundaries(t *testing.T) {
	valid := `url("urn:example:shapes")`
	token, next, ok := cssReadNamespaceToken(valid, 0)
	if !ok || next != len(valid) || token != valid {
		t.Fatalf("cssReadNamespaceToken(%q) = (%q, %d, %v)", valid, token, next, ok)
	}
	if uri, ok := parseCSSNamespaceURI(token); !ok || uri != "urn:example:shapes" {
		t.Fatalf("parseCSSNamespaceURI(%q) = (%q, %v)", token, uri, ok)
	}

	rawNewline := "url(\"urn:example:\nshapes\")"
	if token, _, ok := cssReadNamespaceToken(rawNewline, 0); ok {
		t.Fatalf("cssReadNamespaceToken accepted raw newline in URL string: %q", token)
	}

	overNested := "url(" + strings.Repeat("(", maxCSSNestingDepth) +
		"urn:example" + strings.Repeat(")", maxCSSNestingDepth+1) + ")"
	if token, _, ok := cssReadNamespaceToken(overNested, 0); ok {
		t.Fatalf("cssReadNamespaceToken accepted URL nesting beyond %d: %q", maxCSSNestingDepth, token)
	}

	escapedClose := `url(urn:example\)shapes)`
	if token, next, ok := cssReadNamespaceToken(escapedClose, 0); !ok || next != len(escapedClose) || token != escapedClose {
		t.Fatalf("escaped URL close delimiter = (%q, %d, %v)", token, next, ok)
	}
}


// L930: escaped CSS string continuations consume LF, CR, FF, and CRLF
// consistently, while presentation attributes remain below author CSS.
func TestCSSLineContinuationFormsAndSVGPresentationCascade(t *testing.T) {
	continuations := []struct {
		name string
		escape string
	}{
		{name: "LF", escape: "\\\n"},
		{name: "CR", escape: "\\\r"},
		{name: "FF", escape: "\\\f"},
		{name: "CRLF", escape: "\\\r\n"},
	}
	for _, tc := range continuations {
		t.Run(tc.name, func(t *testing.T) {
			declaration := "font-family: \"A" + tc.escape + "B\""
			property, value, ok := splitCSSPropertyValue(declaration)
			if !ok || strings.TrimSpace(property) != "font-family" || !strings.Contains(value, tc.escape) {
				t.Fatalf("splitCSSPropertyValue(%q) = (%q, %q, %v)", declaration, property, value, ok)
			}
			if next, ok := consumeCSSStringEscape("x"+tc.escape+"y", 1); !ok || next != 1+len(tc.escape) {
				t.Fatalf("consumeCSSStringEscape(%q) = (%d, %v), want end %d", tc.escape, next, ok, 1+len(tc.escape))
			}
		})
	}

	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="10">
		<style>rect { fill: lime }</style>
		<rect width="10" height="10" fill="red"/>
		<rect x="10" width="10" height="10" fill="red" style="fill: blue"/>
		<rect x="20" width="10" height="10" fill="red" style="fill: blue !important"/>
	</svg>`)
	img, err := Render(src, Options{Width: 30, Height: 10})
	if err != nil {
		t.Fatalf("Render presentation-attribute cascade: %v", err)
	}
	want := []color.NRGBA{{G: 255, A: 255}, {B: 255, A: 255}, {B: 255, A: 255}}
	for i, x := range []int{5, 15, 25} {
		got := color.NRGBAModel.Convert(img.At(x, 5)).(color.NRGBA)
		if got != want[i] {
			t.Errorf("cascade pixel at x=%d = %#v, want %#v", x, got, want[i])
		}
	}
}


// L931: inherited presentation hints remain overridable by declarations
// attached to the descendant element in the author cascade.
func TestSVGPresentationAttributeInheritanceAndAuthorOverride(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="10">
		<style>.sheet { fill: lime }</style>
		<g fill="red">
			<rect width="10" height="10"/>
			<rect x="10" width="10" height="10" class="sheet"/>
			<rect x="20" width="10" height="10" style="fill: blue"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 30, Height: 10})
	if err != nil {
		t.Fatalf("Render inherited presentation attribute: %v", err)
	}
	want := []color.NRGBA{{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255}}
	for i, x := range []int{5, 15, 25} {
		got := color.NRGBAModel.Convert(img.At(x, 5)).(color.NRGBA)
		if got != want[i] {
			t.Errorf("presentation inheritance pixel at x=%d = %#v, want %#v", x, got, want[i])
		}
	}
}


// L932: SVG 1.1 inherited paint and visibility properties are inherited,
// while element-local CSS declarations override inherited values.
func TestSVG11InheritedPaintAndVisibility(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
		<g fill="red" stroke="blue" stroke-width="2">
			<rect x="0" y="0" width="10" height="10"/>
			<rect x="10" y="0" width="10" height="10" style="fill: lime"/>
		</g>
		<g visibility="hidden">
			<rect x="20" y="0" width="10" height="10"/>
			<rect x="30" y="0" width="10" height="10" visibility="visible"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 20})
	if err != nil {
		t.Fatalf("Render inherited paint and visibility: %v", err)
	}
	assertPixel := func(x, y int, want color.NRGBA) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got != want {
			t.Errorf("pixel (%d,%d) = %#v, want %#v", x, y, got, want)
		}
	}
	assertPixel(5, 5, color.NRGBA{R: 255, A: 255})
	assertPixel(1, 5, color.NRGBA{B: 255, A: 255})
	assertPixel(15, 5, color.NRGBA{G: 255, A: 255})
	assertPixel(25, 5, color.NRGBA{})
	assertPixel(35, 5, color.NRGBA{A: 255})
}

// XML attribute names are case-sensitive: an uppercase FILL attribute is
// not the SVG 1.1 lowercase fill presentation attribute.
func TestSVGPresentationAttributeXMLNameCaseSensitivity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">
		<rect x="0" width="10" height="10" FILL="lime"/>
		<rect x="10" width="10" height="10" fill="red"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 10})
	if err != nil {
		t.Fatalf("Render case-sensitive presentation attributes: %v", err)
	}
	want := []color.NRGBA{{R: 0, G: 0, B: 0, A: 255}, {R: 255, A: 255}}
	for i, x := range []int{5, 15} {
		got := color.NRGBAModel.Convert(img.At(x, 5)).(color.NRGBA)
		if got != want[i] {
			t.Errorf("case-sensitive presentation attribute pixel at x=%d = %#v, want %#v", x, got, want[i])
		}
	}
}


// L933: legacy SVG 1.1 presentation properties must remain recognized
// independently of the renderer's separately tracked SVG 2 extensions.
func TestSVG11LegacyPresentationPropertyWhitelist(t *testing.T) {
	node := &svgNode{name: "g", namespaceURI: "http://www.w3.org/2000/svg"}
	for _, property := range []string{
		"clip", "color-profile", "color-rendering",
		"glyph-orientation-horizontal", "kerning",
	} {
		if !svgPresentationAttributeApplies(node, property) {
			t.Errorf("SVG 1.1 presentation property %q was not recognized on g", property)
		}
	}
	foreign := &svgNode{name: "g", namespaceURI: "urn:example"}
	for _, property := range []string{
		"clip", "color-profile", "color-rendering",
		"glyph-orientation-horizontal", "kerning",
	} {
		if svgPresentationAttributeApplies(foreign, property) {
			t.Errorf("presentation property %q incorrectly applied outside SVG namespace", property)
		}
	}
	if svgPresentationAttributeApplies(node, "not-a-presentation-property") {
		t.Fatal("unknown property was accepted as an SVG presentation attribute")
	}
}


// L934: SVG 1.1 Appendix M.2 gives the legacy properties a bounded
// element set. Namespace-qualified lookalike attributes are not presentation
// attributes and must not shadow the unqualified SVG attribute.
func TestSVG11LegacyPresentationAttributeElementApplicability(t *testing.T) {
	allowed := []string{
		"a", "altGlyph", "animate", "animateColor", "circle", "clipPath",
		"defs", "ellipse", "feBlend", "feColorMatrix", "feComponentTransfer",
		"feComposite", "feConvolveMatrix", "feDiffuseLighting",
		"feDisplacementMap", "feFlood", "feGaussianBlur", "feImage",
		"feMerge", "feMorphology", "feOffset", "feSpecularLighting",
		"feTile", "feTurbulence", "filter", "font", "foreignObject",
		"g", "glyph", "glyphRef", "image", "line", "linearGradient",
		"marker", "mask", "missing-glyph", "path", "pattern", "polygon",
		"polyline", "radialGradient", "rect", "stop", "svg", "switch",
		"symbol", "text", "textPath", "tref", "tspan", "use",
	}
	legacy := []string{"clip", "color-profile", "color-rendering", "glyph-orientation-horizontal", "kerning"}
	for _, element := range allowed {
		node := &svgNode{name: element, namespaceURI: "http://www.w3.org/2000/svg"}
		for _, property := range legacy {
			if !svgPresentationAttributeApplies(node, property) {
				t.Errorf("%s presentation attribute %q rejected on SVG 1.1 Appendix M.2 element", property, element)
			}
		}
	}
	for _, element := range []string{"animateMotion", "animateTransform", "set", "style", "title", "desc", "metadata"} {
		node := &svgNode{name: element, namespaceURI: "http://www.w3.org/2000/svg"}
		for _, property := range legacy {
			if svgPresentationAttributeApplies(node, property) {
				t.Errorf("%s presentation attribute unexpectedly accepted on %s", property, element)
			}
		}
	}
}

func TestSVGPresentationAttributeIgnoresNamespacedLookalike(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:p="urn:foreign">
		<rect p:fill="lime"/>
		<rect fill="red"/>
	</svg>`
	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG(namespaced presentation lookalike): %v", err)
	}
	if got, ok := styleProperty(root.children[0], "fill"); ok {
		t.Fatalf("namespaced p:fill unexpectedly entered the presentation cascade: %q", got)
	}
	if got, ok := styleProperty(root.children[1], "fill"); !ok || got != "red" {
		t.Fatalf("unqualified SVG fill = %q, %v; want red", got, ok)
	}
}


// L935: the entire SVG 1.1 Appendix M.2 property column shares one element set.
func TestSVG11PresentationAttributePropertyAndElementMatrix(t *testing.T) {
	properties := []string{
		"alignment-baseline", "baseline-shift", "clip-path", "clip-rule",
		"clip", "color-interpolation-filters", "color-interpolation",
		"color-profile", "color-rendering", "color", "cursor", "direction",
		"display", "dominant-baseline", "enable-background", "fill-opacity",
		"fill-rule", "fill", "filter", "flood-color", "flood-opacity",
		"font-family", "font-size-adjust", "font-size", "font-stretch",
		"font-style", "font-variant", "font-weight",
		"glyph-orientation-horizontal", "glyph-orientation-vertical",
		"image-rendering", "kerning", "letter-spacing", "lighting-color",
		"marker-end", "marker-mid", "marker-start", "mask", "opacity",
		"overflow", "pointer-events", "shape-rendering", "stop-color",
		"stop-opacity", "stroke-dasharray", "stroke-dashoffset",
		"stroke-linecap", "stroke-linejoin", "stroke-miterlimit",
		"stroke-opacity", "stroke-width", "stroke", "text-anchor",
		"text-decoration", "text-rendering", "unicode-bidi", "visibility",
		"word-spacing", "writing-mode",
	}
	allowed := []string{
		"a", "altGlyph", "animate", "animateColor", "circle", "clipPath",
		"defs", "ellipse", "feBlend", "feColorMatrix", "feComponentTransfer",
		"feComposite", "feConvolveMatrix", "feDiffuseLighting",
		"feDisplacementMap", "feFlood", "feGaussianBlur", "feImage",
		"feMerge", "feMorphology", "feOffset", "feSpecularLighting",
		"feTile", "feTurbulence", "filter", "font", "foreignObject",
		"g", "glyph", "glyphRef", "image", "line", "linearGradient",
		"marker", "mask", "missing-glyph", "path", "pattern", "polygon",
		"polyline", "radialGradient", "rect", "stop", "svg", "switch",
		"symbol", "text", "textPath", "tref", "tspan", "use",
	}
	for _, property := range properties {
		if !svg11PresentationAttributeProperty(property) {
			t.Errorf("Appendix M.2 property %q is missing from the implementation inventory", property)
		}
		for _, element := range allowed {
			node := &svgNode{name: element, namespaceURI: "http://www.w3.org/2000/svg"}
			// SVG animation elements use fill as an animation timing attribute;
			// it is not the CSS fill presentation attribute on those elements.
			if property == "fill" && (element == "animate" || element == "animateColor") {
				if svgPresentationAttributeApplies(node, property) {
					t.Errorf("fill timing attribute on %q was treated as a presentation attribute", element)
				}
				continue
			}
			if !svgPresentationAttributeApplies(node, property) {
				t.Errorf("SVG 1.1 property %q rejected on Appendix M.2 element %q", property, element)
			}
		}
	}
	for _, element := range []string{"animateMotion", "animateTransform", "set", "style", "title", "desc", "metadata"} {
		node := &svgNode{name: element, namespaceURI: "http://www.w3.org/2000/svg"}
		for _, property := range properties {
			if svgPresentationAttributeApplies(node, property) {
				t.Errorf("SVG 1.1 property %q unexpectedly accepted on %q", property, element)
			}
		}
	}
	if svgPresentationAttributeApplies(&svgNode{name: "g", namespaceURI: "http://www.w3.org/2000/svg"}, "paint-order") == false {
		t.Fatal("SVG 2 extension property paint-order lost its SVG 2 mapping")
	}
}


// L936: verify the initial/inherited split for core SVG 1.1 paint properties.
func TestSVG11CorePaintPropertyInheritanceAndInitialValues(t *testing.T) {
	parent := svgStyle{
		fill: color.NRGBA{R: 10, G: 20, B: 30, A: 255},
		stroke: color.NRGBA{R: 40, G: 50, B: 60, A: 255},
		strokeWidth: 3,
		opacity: 0.35,
		fillOpacity: 0.4,
		strokeOpacity: 0.6,
		fillRule: "evenodd",
		clipRule: "evenodd",
		visibility: "hidden",
		lineCap: "round",
		lineJoin: "bevel",
		miterLimit: 7,
		dashArray: []float64{2, 3},
		dashOffset: 4,
		fontSize: 20,
		currentColor: color.NRGBA{R: 70, G: 80, B: 90, A: 255},
	}
	child := &svgNode{name: "path", namespaceURI: "http://www.w3.org/2000/svg", attrs: map[string]string{}}
	computed := styleFor(child, parent)
	if computed.opacity != 1 {
		t.Errorf("opacity inherited as %v; SVG 1.1 initial value is 1 and property is non-inherited", computed.opacity)
	}
	if computed.fillOpacity != parent.fillOpacity || computed.strokeOpacity != parent.strokeOpacity {
		t.Errorf("inherited paint opacity mismatch: fill=%v stroke=%v", computed.fillOpacity, computed.strokeOpacity)
	}
	if computed.strokeWidth != parent.strokeWidth || computed.fillRule != parent.fillRule || computed.visibility != parent.visibility {
		t.Errorf("inherited paint properties mismatch: stroke-width=%v fill-rule=%q visibility=%q", computed.strokeWidth, computed.fillRule, computed.visibility)
	}
	if computed.lineCap != parent.lineCap || computed.lineJoin != parent.lineJoin || computed.miterLimit != parent.miterLimit {
		t.Errorf("inherited stroke geometry properties mismatch: cap=%q join=%q miter=%v", computed.lineCap, computed.lineJoin, computed.miterLimit)
	}
	if len(computed.dashArray) != 2 || computed.dashArray[0] != 2 || computed.dashArray[1] != 3 || computed.dashOffset != parent.dashOffset {
		t.Errorf("inherited dash properties mismatch: array=%v offset=%v", computed.dashArray, computed.dashOffset)
	}

	child.attrs = map[string]string{
		"opacity": "initial",
		"fill-opacity": "initial",
		"stroke-width": "initial",
		"fill-rule": "initial",
		"visibility": "initial",
		"stroke-linecap": "initial",
		"stroke-linejoin": "initial",
		"stroke-miterlimit": "initial",
		"stroke-dasharray": "initial",
		"stroke-dashoffset": "initial",
	}
	computed = styleFor(child, parent)
	if computed.opacity != 1 || computed.fillOpacity != 1 || computed.strokeWidth != 1 {
		t.Errorf("initial paint values mismatch: opacity=%v fill-opacity=%v stroke-width=%v", computed.opacity, computed.fillOpacity, computed.strokeWidth)
	}
	if computed.fillRule != "nonzero" || computed.visibility != "visible" || computed.lineCap != "butt" || computed.lineJoin != "miter" || computed.miterLimit != 4 {
		t.Errorf("initial enum values mismatch: fill-rule=%q visibility=%q cap=%q join=%q miter=%v", computed.fillRule, computed.visibility, computed.lineCap, computed.lineJoin, computed.miterLimit)
	}
	if len(computed.dashArray) != 0 || computed.dashOffset != 0 {
		t.Errorf("initial dash values mismatch: array=%v offset=%v", computed.dashArray, computed.dashOffset)
	}
}



func TestSVGStrokeLengthPercentagesUseNormalizedViewportDiagonal(t *testing.T) {
	if got := normalizedSVGViewportDiagonal(100, 100); math.Abs(got-100) > 1e-9 {
		t.Fatalf("normalized viewport diagonal = %v, want 100", got)
	}
	parent := svgStyle{
		strokeWidth: 3, dashArray: []float64{2, 4}, dashOffset: 1,
		fontSize: 20, viewportDiagonal: 100,
	}
	node := &svgNode{name: "path", namespaceURI: "http://www.w3.org/2000/svg", attrs: map[string]string{
		"stroke-width": "25%",
		"stroke-dasharray": "10% 2px calc(5% + 1px)",
		"stroke-dashoffset": "-15%",
	}}
	computed := styleFor(node, parent)
	if math.Abs(computed.strokeWidth-25) > 1e-9 {
		t.Errorf("stroke-width percentage = %v, want 25", computed.strokeWidth)
	}
	wantDash := []float64{10, 2, 6, 10, 2, 6}
	if len(computed.dashArray) != len(wantDash) {
		t.Fatalf("stroke-dasharray = %v, want %v", computed.dashArray, wantDash)
	}
	for i, want := range wantDash {
		if math.Abs(computed.dashArray[i]-want) > 1e-9 {
			t.Errorf("dash[%d] = %v, want %v", i, computed.dashArray[i], want)
		}
	}
	if math.Abs(computed.dashOffset+15) > 1e-9 {
		t.Errorf("negative stroke-dashoffset percentage = %v, want -15", computed.dashOffset)
	}
}

func TestSVGStrokeLengthPercentagesRequireViewportAndPreserveValueConstraints(t *testing.T) {
	parent := svgStyle{strokeWidth: 7, dashArray: []float64{3, 2}, dashOffset: 4, viewportDiagonal: 100}
	node := &svgNode{name: "path", namespaceURI: "http://www.w3.org/2000/svg", attrs: map[string]string{
		"stroke-width": "-1%",
		"stroke-dasharray": "2% -1%",
		"stroke-dashoffset": "-2%",
	}}
	computed := styleFor(node, parent)
	if computed.strokeWidth != parent.strokeWidth {
		t.Errorf("negative stroke-width should compute as unset: got %v want %v", computed.strokeWidth, parent.strokeWidth)
	}
	if len(computed.dashArray) != len(parent.dashArray) || computed.dashArray[0] != 3 || computed.dashArray[1] != 2 {
		t.Errorf("negative dash component should compute as unset: got %v want %v", computed.dashArray, parent.dashArray)
	}
	if computed.dashOffset != -2 {
		t.Errorf("signed dash offset percentage = %v, want -2", computed.dashOffset)
	}
	withoutViewport := svgStyle{strokeWidth: 9, viewportDiagonal: 0}
	if got := svgStrokeLength("10%", math.NaN(), withoutViewport); finiteMatrixValue(got) {
		t.Errorf("percentage without an active viewport unexpectedly resolved to %v", got)
	}
	if got := svgStrokeLength("2px", math.NaN(), withoutViewport); got != 2 {
		t.Errorf("absolute length without viewport = %v, want 2", got)
	}
}

// L937: SVG 1.1 color is inherited and supplies currentColor; font-size is
// inherited by text descendants and computes percentages against its parent.
func TestSVG11ColorAndFontSizeComputedInheritance(t *testing.T) {
	parentColor := color.NRGBA{R: 25, G: 100, B: 175, A: 255}
	parent := svgStyle{currentColor: parentColor, fontSize: 20}
	node := &svgNode{name: "text", namespaceURI: "http://www.w3.org/2000/svg", attrs: map[string]string{}}

	computed := styleFor(node, parent)
	if got := color.NRGBAModel.Convert(computed.currentColor).(color.NRGBA); got != parentColor {
		t.Fatalf("color should inherit its parent computed value: got %#v want %#v", got, parentColor)
	}
	if computed.fontSize != 20 {
		t.Fatalf("font-size should inherit its parent computed value: got %v want 20", computed.fontSize)
	}

	node.attrs = map[string]string{"font-size": "150%", "color": "#cc3300"}
	computed = styleFor(node, parent)
	if computed.fontSize != 30 {
		t.Errorf("font-size percentage should compute against parent: got %v want 30", computed.fontSize)
	}
	wantColor := color.NRGBA{R: 204, G: 51, B: 0, A: 255}
	if got := color.NRGBAModel.Convert(computed.currentColor).(color.NRGBA); got != wantColor {
		t.Errorf("specified color should become currentColor: got %#v want %#v", got, wantColor)
	}

	node.attrs = map[string]string{"font-size": "initial", "color": "initial"}
	computed = styleFor(node, parent)
	if computed.fontSize != 16 {
		t.Errorf("font-size initial should resolve to the renderer's 16px medium-font baseline: got %v", computed.fontSize)
	}
	if got := color.NRGBAModel.Convert(computed.currentColor).(color.NRGBA); got != (color.NRGBA{A: 255}) {
		t.Errorf("color initial should resolve to the default black baseline: got %#v", got)
	}
}


// L938: Appendix M.2 presentation-attribute eligibility does not override
// the property-specific applies-to constraints in SVG 1.1.
func TestSVG11PropertySpecificAppliesToConstraints(t *testing.T) {
	svgNS := "http://www.w3.org/2000/svg"
	clip := &svgNode{name: "clipPath", namespaceURI: svgNS}
	clipChild := &svgNode{name: "path", namespaceURI: svgNS, parent: clip, attrs: map[string]string{"clip-rule": "evenodd"}}
	outsideClip := &svgNode{name: "path", namespaceURI: svgNS, attrs: map[string]string{"clip-rule": "evenodd"}}
	filterPrimitive := &svgNode{name: "feGaussianBlur", namespaceURI: svgNS, attrs: map[string]string{"color-interpolation-filters": "sRGB"}}
	ordinaryShape := &svgNode{name: "rect", namespaceURI: svgNS, attrs: map[string]string{
		"color-interpolation-filters": "sRGB",
		"stop-color": "red",
		"stop-opacity": "0.25",
		"flood-color": "blue",
		"flood-opacity": "0.5",
	}}
	stop := &svgNode{name: "stop", namespaceURI: svgNS, attrs: map[string]string{"stop-color": "red", "stop-opacity": "0.25"}}
	flood := &svgNode{name: "feFlood", namespaceURI: svgNS, attrs: map[string]string{"flood-color": "blue", "flood-opacity": "0.5"}}

	tests := []struct {
		name string
		node *svgNode
		property string
		want string
		wantOK bool
	}{
		{"clip-rule inside clipPath", clipChild, "clip-rule", "evenodd", true},
		{"clip-rule outside clipPath", outsideClip, "clip-rule", "", false},
		{"filter interpolation on primitive", filterPrimitive, "color-interpolation-filters", "sRGB", true},
		{"filter interpolation on shape", ordinaryShape, "color-interpolation-filters", "", false},
		{"stop color on stop", stop, "stop-color", "red", true},
		{"stop color on shape", ordinaryShape, "stop-color", "", false},
		{"stop opacity on shape", ordinaryShape, "stop-opacity", "", false},
		{"flood color on feFlood", flood, "flood-color", "blue", true},
		{"flood opacity on feFlood", flood, "flood-opacity", "0.5", true},
		{"flood color on shape", ordinaryShape, "flood-color", "", false},
		{"flood opacity on shape", ordinaryShape, "flood-opacity", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := styleProperty(tc.node, tc.property)
			if got != tc.want || ok != tc.wantOK {
				t.Fatalf("styleProperty(%s): got (%q, %v), want (%q, %v)", tc.property, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}


// L939: verify additional SVG 1.1 applies-to sets independently of
// presentation-attribute eligibility.
func TestSVG11ColorAndFilterPropertyApplicability(t *testing.T) {
	svgNS := "http://www.w3.org/2000/svg"
	tests := []struct {
		name string
		node *svgNode
		property string
		wantOK bool
	}{
		{"color-interpolation on graphics element", &svgNode{name: "path", namespaceURI: svgNS, attrs: map[string]string{"color-interpolation": "linearRGB"}}, "color-interpolation", true},
		{"color-interpolation on container", &svgNode{name: "g", namespaceURI: svgNS, attrs: map[string]string{"color-interpolation": "linearRGB"}}, "color-interpolation", true},
		{"color-interpolation on animateColor", &svgNode{name: "animateColor", namespaceURI: svgNS, attrs: map[string]string{"color-interpolation": "linearRGB"}}, "color-interpolation", true},
		{"color-interpolation not on gradient stop", &svgNode{name: "stop", namespaceURI: svgNS, attrs: map[string]string{"color-interpolation": "linearRGB"}}, "color-interpolation", false},
		{"filter on graphics element", &svgNode{name: "rect", namespaceURI: svgNS, attrs: map[string]string{"filter": "url(#f)"}}, "filter", true},
		{"filter on container", &svgNode{name: "g", namespaceURI: svgNS, attrs: map[string]string{"filter": "url(#f)"}}, "filter", true},
		{"filter not on gradient stop", &svgNode{name: "stop", namespaceURI: svgNS, attrs: map[string]string{"filter": "url(#f)"}}, "filter", false},
		{"lighting-color on diffuse lighting", &svgNode{name: "feDiffuseLighting", namespaceURI: svgNS, attrs: map[string]string{"lighting-color": "white"}}, "lighting-color", true},
		{"lighting-color not on blur", &svgNode{name: "feGaussianBlur", namespaceURI: svgNS, attrs: map[string]string{"lighting-color": "white"}}, "lighting-color", false},
		{"color-profile on image", &svgNode{name: "image", namespaceURI: svgNS, attrs: map[string]string{"color-profile": "sRGB"}}, "color-profile", true},
		{"color-profile not on path", &svgNode{name: "path", namespaceURI: svgNS, attrs: map[string]string{"color-profile": "sRGB"}}, "color-profile", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, got := styleProperty(tc.node, tc.property)
			if got != tc.wantOK {
				t.Fatalf("styleProperty(%s) applicability = %v, want %v", tc.property, got, tc.wantOK)
			}
		})
	}
}


// L940: SVG 1.1 viewport properties do not apply to arbitrary graphics
// elements. color-profile additionally depends on the referenced image type,
// which cannot be determined from the SVG element name alone.
func TestSVG11ViewportPropertyApplicability(t *testing.T) {
	svgNS := "http://www.w3.org/2000/svg"
	tests := []struct {
		name string
		node *svgNode
		property string
		wantOK bool
	}{
		{"overflow on svg viewport", &svgNode{name: "svg", namespaceURI: svgNS, attrs: map[string]string{"overflow": "hidden"}}, "overflow", true},
		{"overflow on pattern", &svgNode{name: "pattern", namespaceURI: svgNS, attrs: map[string]string{"overflow": "hidden"}}, "overflow", true},
		{"overflow on marker", &svgNode{name: "marker", namespaceURI: svgNS, attrs: map[string]string{"overflow": "hidden"}}, "overflow", true},

		{"overflow on symbol viewport", &svgNode{name: "symbol", namespaceURI: svgNS, attrs: map[string]string{"overflow": "hidden"}}, "overflow", true},
		{"overflow on image viewport", &svgNode{name: "image", namespaceURI: svgNS, attrs: map[string]string{"overflow": "hidden"}}, "overflow", true},
		{"overflow on foreignObject viewport", &svgNode{name: "foreignObject", namespaceURI: svgNS, attrs: map[string]string{"overflow": "hidden"}}, "overflow", true},
		{"clip on symbol viewport", &svgNode{name: "symbol", namespaceURI: svgNS, attrs: map[string]string{"clip": "auto"}}, "clip", true},
		{"clip on image viewport", &svgNode{name: "image", namespaceURI: svgNS, attrs: map[string]string{"clip": "auto"}}, "clip", true},
		{"clip on foreignObject viewport", &svgNode{name: "foreignObject", namespaceURI: svgNS, attrs: map[string]string{"clip": "auto"}}, "clip", true},
		{"overflow not on rect", &svgNode{name: "rect", namespaceURI: svgNS, attrs: map[string]string{"overflow": "hidden"}}, "overflow", false},
		{"clip on svg viewport", &svgNode{name: "svg", namespaceURI: svgNS, attrs: map[string]string{"clip": "auto"}}, "clip", true},
		{"clip on pattern", &svgNode{name: "pattern", namespaceURI: svgNS, attrs: map[string]string{"clip": "auto"}}, "clip", true},
		{"clip on marker", &svgNode{name: "marker", namespaceURI: svgNS, attrs: map[string]string{"clip": "auto"}}, "clip", true},
		{"clip not on mask in SVG 1.1", &svgNode{name: "mask", namespaceURI: svgNS, attrs: map[string]string{"clip": "auto"}}, "clip", false},
		{"clip not on path", &svgNode{name: "path", namespaceURI: svgNS, attrs: map[string]string{"clip": "auto"}}, "clip", false},
		{"color-profile image element remains resource-dependent", &svgNode{name: "image", namespaceURI: svgNS, attrs: map[string]string{"color-profile": "sRGB"}}, "color-profile", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, got := styleProperty(tc.node, tc.property)
			if got != tc.wantOK {
				t.Fatalf("styleProperty(%s) applicability = %v, want %v", tc.property, got, tc.wantOK)
			}
		})
	}
}

// L1381: fill and stroke interpret CSS-wide rollback keywords after custom
// property substitution while preserving their inherited paint semantics.
func TestSVGFillStrokeUseSharedPostSubstitutionCascadeResolver(t *testing.T) {
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI}
	root.children = []*svgNode{{
		name: "style", namespaceURI: svgNamespaceURI, parent: root,
		text: "@layer base, override; " +
			"@layer base { #target { fill: red; stroke: blue; } } " +
			"@layer override { #target { fill: var(--missing, revert-layer); stroke: var(--missing, revert-layer); } }",
	}}
	node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target"}, parent: root}
	got := styleFor(node, svgStyle{fill: color.Black, stroke: color.Black})
	fill := color.NRGBAModel.Convert(got.fill).(color.NRGBA)
	stroke := color.NRGBAModel.Convert(got.stroke).(color.NRGBA)
	if fill != (color.NRGBA{R: 255, A: 255}) {
		t.Fatalf("fill after var()-produced revert-layer = %#v, want red", fill)
	}
	if stroke != (color.NRGBA{B: 255, A: 255}) {
		t.Fatalf("stroke after var()-produced revert-layer = %#v, want blue", stroke)
	}

	t.Run("presentation hint returns after author layer exhaustion", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer only { #target { fill: var(--missing, revert-layer); } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target", "fill": "lime"}, parent: root}
		got := styleFor(node, svgStyle{fill: color.Black})
		green := color.NRGBAModel.Convert(got.fill).(color.NRGBA)
		if green != (color.NRGBA{G: 255, A: 255}) {
			t.Fatalf("fill after author-layer exhaustion = %#v, want lime", green)
		}
	})
}

// L1382: color participates in the shared post-substitution cascade before
// currentColor is consumed by fill/stroke.
func TestSVGColorUsesSharedPostSubstitutionCascadeResolver(t *testing.T) {
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI}
	root.children = []*svgNode{{
		name: "style", namespaceURI: svgNamespaceURI, parent: root,
		text: "@layer base, override; " +
			"@layer base { #target { color: red; fill: currentColor; } } " +
			"@layer override { #target { color: var(--missing, revert-layer); } }",
	}}
	node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target"}, parent: root}
	got := styleFor(node, svgStyle{currentColor: color.Black, fill: color.Black})
	current := color.NRGBAModel.Convert(got.currentColor).(color.NRGBA)
	fill := color.NRGBAModel.Convert(got.fill).(color.NRGBA)
	if current != (color.NRGBA{R: 255, A: 255}) || fill != current {
		t.Fatalf("currentColor/fill after rollback = (%#v, %#v), want red", current, fill)
	}

	t.Run("presentation hint is restored after author rollback", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer only { #target { color: var(--missing, revert-layer); } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target", "color": "lime"}, parent: root}
		got := styleFor(node, svgStyle{currentColor: color.Black})
		current := color.NRGBAModel.Convert(got.currentColor).(color.NRGBA)
		if current != (color.NRGBA{G: 255, A: 255}) {
			t.Fatalf("currentColor after author-layer exhaustion = %#v, want lime", current)
		}
	})

	t.Run("invalid computed color inherits", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "#target { color: var(--missing); }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target"}, parent: root}
		parentColor := color.NRGBA{B: 255, A: 255}
		got := styleFor(node, svgStyle{currentColor: parentColor})
		current := color.NRGBAModel.Convert(got.currentColor).(color.NRGBA)
		if current != parentColor {
			t.Fatalf("currentColor after invalid substitution = %#v, want inherited %#v", current, parentColor)
		}
	})
}


// L1386: stroke line-cap, line-join, and miter-limit use the same
// post-substitution cascade rollback as stroke geometry properties.
func TestSVGStrokeStylePropertiesUsePostSubstitutionCascadeResolver(t *testing.T) {
	t.Run("var fallback restores lower author layer", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer base, override; " +
				"@layer base { #target { stroke-linecap: round; stroke-linejoin: bevel; stroke-miterlimit: 7; } } " +
				"@layer override { #target { stroke-linecap: var(--missing, revert-layer); stroke-linejoin: var(--missing, revert-layer); stroke-miterlimit: var(--missing, revert-layer); } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target"}, parent: root}
		got := styleFor(node, svgStyle{lineCap: "butt", lineJoin: "miter", miterLimit: 4})
		if got.lineCap != "round" || got.lineJoin != "bevel" || got.miterLimit != 7 {
			t.Fatalf("stroke style after revert-layer = (%q, %q, %v), want (round, bevel, 7)",
				got.lineCap, got.lineJoin, got.miterLimit)
		}
	})

	t.Run("invalid raw values are discarded before cascade", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer base, override; " +
				"@layer base { #target { stroke-linecap: square; stroke-linejoin: round; stroke-miterlimit: 6; } } " +
				"@layer override { #target { stroke-linecap: diagonal; stroke-linejoin: sharp; stroke-miterlimit: 0; } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target"}, parent: root}
		got := styleFor(node, svgStyle{lineCap: "butt", lineJoin: "miter", miterLimit: 4})
		if got.lineCap != "square" || got.lineJoin != "round" || got.miterLimit != 6 {
			t.Fatalf("stroke style after invalid raw declarations = (%q, %q, %v), want (square, round, 6)",
				got.lineCap, got.lineJoin, got.miterLimit)
		}
	})

	t.Run("invalid substituted values compute as unset", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer base, override; " +
				"@layer base { #target { stroke-linecap: square; stroke-linejoin: bevel; stroke-miterlimit: 8; } } " +
				"@layer override { #target { stroke-linecap: var(--missing); stroke-linejoin: var(--missing); stroke-miterlimit: var(--missing); } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"id": "target"}, parent: root}
		got := styleFor(node, svgStyle{lineCap: "round", lineJoin: "round", miterLimit: 5})
		if got.lineCap != "round" || got.lineJoin != "round" || got.miterLimit != 5 {
			t.Fatalf("invalid computed stroke style = (%q, %q, %v), want inherited (round, round, 5)",
				got.lineCap, got.lineJoin, got.miterLimit)
		}
	})

	t.Run("presentation hints return after author layer exhaustion", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, children: []*svgNode{{
			name: "style", namespaceURI: svgNamespaceURI,
			text: "@layer only { #target { stroke-linecap: var(--missing, revert-layer); stroke-linejoin: var(--missing, revert-layer); stroke-miterlimit: var(--missing, revert-layer); } }",
		}}}
		root.children[0].parent = root
		node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{
			"id": "target", "stroke-linecap": "square", "stroke-linejoin": "bevel", "stroke-miterlimit": "9",
		}, parent: root}
		got := styleFor(node, svgStyle{lineCap: "butt", lineJoin: "miter", miterLimit: 4})
		if got.lineCap != "square" || got.lineJoin != "bevel" || got.miterLimit != 9 {
			t.Fatalf("presentation stroke hints = (%q, %q, %v), want (square, bevel, 9)",
				got.lineCap, got.lineJoin, got.miterLimit)
		}
	})
}


// L1387: pathLength calibrates author-specified stroke dash distances without
// changing the path geometry or stroke width.
func TestSVGPathLengthScalesStrokeDashDistances(t *testing.T) {
	render := func(pathLength string) *image.RGBA {
		t.Helper()
		attribute := ""
		if pathLength != "" {
			attribute = `pathLength="` + pathLength + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="22" height="10">
			<path d="M1 5 H21" ` + attribute + ` fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
		</svg>`)
		img, err := Render(source, Options{Width: 22, Height: 10})
		if err != nil {
			t.Fatalf("Render(pathLength=%q): %v", pathLength, err)
		}
		return img
	}
	withoutCalibration := render("")
	withCalibration := render("10")
	pixel := func(img *image.RGBA, x int) color.NRGBA {
		return color.NRGBAModel.Convert(img.At(x, 5)).(color.NRGBA)
	}
	if got := pixel(withoutCalibration, 4); got.A != 0 {
		t.Fatalf("uncalibrated dash at x=4 = %#v, want gap", got)
	}
	if got := pixel(withCalibration, 4); got.A == 0 {
		t.Fatalf("pathLength-calibrated dash at x=4 is transparent, want extended dash")
	}
	if got := pixel(withCalibration, 6); got.A != 0 {
		t.Fatalf("pathLength-calibrated gap at x=6 = %#v, want transparent", got)
	}
	if got := pixel(withCalibration, 10); got.A == 0 {
		t.Fatalf("second calibrated dash at x=10 is transparent, want painted")
	}
}

func TestSVGPathLengthScaleValidationAndMultipleSubpaths(t *testing.T) {
	paths := []pathSubpath{
		{points: []pathPoint{{x: 0, y: 0}, {x: 3, y: 0}}},
		{points: []pathPoint{{x: 0, y: 4}, {x: 0, y: 8}}},
	}
	if got := svgPathLengthScale("3.5", paths); math.Abs(got-2) > 1e-9 {
		t.Fatalf("combined pathLength scale = %v, want 2", got)
	}
	for _, raw := range []string{"", "0", "-1", "NaN", "Inf", "invalid"} {
		if got := svgPathLengthScale(raw, paths); got != 1 {
			t.Errorf("invalid pathLength %q scale = %v, want 1", raw, got)
		}
	}
}


// L1387: stroke percentages inside a nested SVG resolve against that
// viewport's normalized diagonal rather than the root document viewport.
func TestSVGStrokePercentagesUseNestedViewportAtRenderTime(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100">
		<svg x="0" y="0" width="50" height="50" viewBox="0 0 50 50">
			<path d="M5 25 H45" fill="none" stroke="black" stroke-width="10%" stroke-dasharray="10% 10%"/>
		</svg>
	</svg>`)
	img, err := Render(source, Options{Width: 100, Height: 100})
	if err != nil {
		t.Fatalf("Render nested SVG stroke percentages: %v", err)
	}
	pixel := func(x, y int) color.NRGBA {
		return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
	}
	if got := pixel(8, 25); got.A == 0 {
		t.Fatalf("first nested-viewport dash at (8,25) is transparent")
	}
	if got := pixel(12, 25); got.A != 0 {
		t.Fatalf("nested-viewport dash gap at (12,25) = %#v, want transparent", got)
	}
}


func TestSVGPathLengthScalesStrokeDashOffset(t *testing.T) {
	render := func(pathLength string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="22" height="10">
			<path d="M1 5 H21" ` + pathLength + ` fill="none" stroke="black" stroke-width="2" stroke-dasharray="4 4" stroke-dashoffset="1"/>
		</svg>`)
		img, err := Render(source, Options{Width: 22, Height: 10})
		if err != nil {
			t.Fatalf("Render(pathLength attribute %q): %v", pathLength, err)
		}
		return img
	}
	withoutCalibration := render("")
	withCalibration := render(`pathLength="10"`)
	uncalibrated := color.NRGBAModel.Convert(withoutCalibration.At(5, 5)).(color.NRGBA)
	calibrated := color.NRGBAModel.Convert(withCalibration.At(5, 5)).(color.NRGBA)
	if uncalibrated.A != 0 {
		t.Fatalf("uncalibrated dash offset pixel = %#v, want gap", uncalibrated)
	}
	if calibrated.A == 0 {
		t.Fatal("pathLength-scaled dash offset did not extend the first dash to x=5")
	}
}


// L1388: stroke-relative font units use the computed element font size,
// while rem uses the computed root font size (including root var() values).
func TestSVGStrokeRelativeFontUnitsUseComputedFontBases(t *testing.T) {
	t.Run("em and ex use the inherited computed font size", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{"font-size": "20px"}}
		group := &svgNode{name: "g", namespaceURI: svgNamespaceURI, attrs: map[string]string{"font-size": "10px"}, parent: root}
		path := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{
			"stroke-width": "1em", "stroke-dasharray": "1ex 1rem",
		}, parent: group}
		rootSize := rootComputedFontSize(root)
		rootStyle := styleFor(root, svgStyle{fontSize: 16, rootFontSize: rootSize, strokeWidth: 1})
		groupStyle := styleFor(group, rootStyle)
		got := styleFor(path, groupStyle)
		if got.strokeWidth != 10 {
			t.Fatalf("stroke-width 1em = %v, want 10", got.strokeWidth)
		}
		if len(got.dashArray) != 2 || got.dashArray[0] != 5 || got.dashArray[1] != 20 {
			t.Fatalf("stroke-dasharray 1ex 1rem = %v, want [5 20]", got.dashArray)
		}
	})

	t.Run("root rem basis includes custom-property substitution", func(t *testing.T) {
		root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{
			"style": "--root-size: 24px; font-size: var(--root-size)",
		}}
		path := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{
			"stroke-width": "1rem",
		}, parent: root}
		rootSize := rootComputedFontSize(root)
		if rootSize != 24 {
			t.Fatalf("root computed font size = %v, want 24", rootSize)
		}
		rootStyle := styleFor(root, svgStyle{fontSize: 16, rootFontSize: rootSize, strokeWidth: 1})
		got := styleFor(path, rootStyle)
		if got.strokeWidth != 24 {
			t.Fatalf("stroke-width 1rem with root var() font-size = %v, want 24", got.strokeWidth)
		}
	})
}


// L1389: pathLength calibration measures curves more tightly than the
// display tessellation so dash scaling is not dominated by coarse flattening.
func TestSVGPathLengthCurveMeasurementUsesTightTolerance(t *testing.T) {
	tests := []struct {
		name string
		data string
		want float64
		tolerance float64
	}{
		{name: "cubic", data: "M0 0 C0 10 10 10 10 0", want: 20, tolerance: 0.02},
		{name: "elliptical arc", data: "M0 0 A10 10 0 0 1 20 0", want: math.Pi * 10, tolerance: 0.05},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			paths, err := parsePathWithTolerance(tc.data, 0.001)
			if err != nil {
				t.Fatalf("parsePathWithTolerance: %v", err)
			}
			got := svgPathLengthScale("1", paths)
			if math.Abs(got-tc.want) > tc.tolerance {
				t.Fatalf("measured curve length = %.6f, want %.6f ± %.3f", got, tc.want, tc.tolerance)
			}
		})
	}
}


// L1390: pathLength calibration includes the closing edge of closed
// subpaths and accumulates distance across every subpath in the path element.
func TestSVGPathLengthIncludesClosedAndMultipleSubpaths(t *testing.T) {
	paths := []pathSubpath{
		{points: []pathPoint{{x: 0, y: 0}, {x: 3, y: 0}, {x: 3, y: 4}}, closed: true},
		{points: []pathPoint{{x: 10, y: 0}, {x: 10, y: 6}}},
	}
	// First subpath length is 3 + 4 + 5 (closing edge); second is 6.
	if got := svgPathLengthScale("9", paths); math.Abs(got-2) > 1e-9 {
		t.Fatalf("closed and multiple subpath scale = %v, want 2", got)
	}
}

// pathLength is measured in the path's own user coordinate system; applying
// an element transform must not change its author-to-user distance ratio.
func TestSVGPathLengthCalibrationUsesLocalUserSpaceGeometry(t *testing.T) {
	local := []pathSubpath{{
		points: []pathPoint{{x: 0, y: 0}, {x: 3, y: 0}, {x: 3, y: 4}},
	}}
	// renderPathElement computes the calibration from parsed local-user-space
	// paths before creating transformed floatPaths for rasterization.
	if got := svgPathLengthScale("7", local); math.Abs(got-5.0/7.0) > 1e-12 {
		t.Fatalf("local-user-space pathLength scale = %v, want %v", got, 5.0/7.0)
	}
}


func TestSVGPathLengthDashCalibrationPrecedesElementTransform(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="26" height="10">
		<path transform="scale(2)" d="M1 2 H11" pathLength="5"
			fill="none" stroke="black" stroke-width="1" stroke-dasharray="2 2"/>
	</svg>`)
	img, err := Render(source, Options{Width: 26, Height: 10})
	if err != nil {
		t.Fatalf("Render transformed pathLength path: %v", err)
	}
	pixel := func(x int) color.NRGBA {
		return color.NRGBAModel.Convert(img.At(x, 4)).(color.NRGBA)
	}
	if got := pixel(5); got.A == 0 {
		t.Fatalf("first transformed calibrated dash at x=5 is transparent")
	}
	if got := pixel(10); got.A != 0 {
		t.Fatalf("transformed calibrated gap at x=10 = %#v, want transparent", got)
	}
	if got := pixel(18); got.A == 0 {
		t.Fatalf("second transformed calibrated dash at x=18 is transparent")
	}
}


// L1391: non-scaling strokes are dashed along transformed host-space
// geometry, while pathLength calibration is computed from local path length.
func TestSVGPathLengthWithNonScalingStrokeUsesHostSpaceDashDistances(t *testing.T) {
	render := func(vectorEffect string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="26" height="12">
			<path transform="scale(2)" d="M1 4 H11" pathLength="5"
				fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"
				vector-effect="` + vectorEffect + `"/>
		</svg>`)
		img, err := Render(source, Options{Width: 26, Height: 12})
		if err != nil {
			t.Fatalf("Render vector-effect=%q: %v", vectorEffect, err)
		}
		return img
	}
	nonScaling := render("non-scaling-stroke")
	normal := render("none")
	alpha := func(img *image.RGBA, x, y int) uint8 {
		return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA).A
	}
	// Local length 10 / author pathLength 5 calibrates each dash unit by 2.
	// The transformed centerline spans x=2..22, so each 2-unit author dash
	// occupies 4 host pixels, followed by a 4-pixel gap.
	for _, x := range []int{3, 4, 11, 12, 19, 20} {
		if got := alpha(nonScaling, x, 8); got == 0 {
			t.Errorf("non-scaling calibrated dash pixel x=%d is transparent", x)
		}
	}
	for _, x := range []int{7, 8, 15, 16} {
		if got := alpha(nonScaling, x, 8); got != 0 {
			t.Errorf("non-scaling calibrated gap pixel x=%d alpha=%d, want 0", x, got)
		}
	}
	// The normal stroke's width is scaled with the transform; the
	// non-scaling stroke keeps its specified two-pixel width.
	if got := alpha(nonScaling, 4, 6); got != 0 {
		t.Errorf("non-scaling stroke extends above its fixed-width footprint: alpha=%d", got)
	}
	if got := alpha(normal, 4, 6); got == 0 {
		t.Errorf("ordinary transformed stroke did not scale its width")
	}
}

// A non-scaling stroke's dash offset is applied after mapping the centerline
// into host space, but the author pathLength ratio still calibrates the value.
func TestSVGPathLengthDashOffsetWithNonScalingStroke(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="26" height="12">
		<path transform="scale(2)" d="M1 4 H11" pathLength="5"
			fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"
			stroke-dashoffset="1" vector-effect="non-scaling-stroke"/>
	</svg>`)
	img, err := Render(source, Options{Width: 26, Height: 12})
	if err != nil {
		t.Fatalf("Render non-scaling stroke with pathLength dash offset: %v", err)
	}
	alpha := func(x int) uint8 {
		return color.NRGBAModel.Convert(img.At(x, 8)).(color.NRGBA).A
	}
	// The calibrated offset is two host pixels. It shifts the first dash
	// boundary from x=2 to x=4 (the SVG dash offset sign convention).
	if got := alpha(2); got == 0 {
		t.Fatalf("offset calibrated dash should paint its leading edge at x=2")
	}
	if got := alpha(6); got == 0 {
		t.Fatalf("offset calibrated gap sample at x=6 unexpectedly painted")
	}
}


// L1392: non-scaling stroke keeps a fixed host-space width under a
// non-uniform scale while dash distances follow the transformed centerline.
func TestSVGNonScalingStrokeWithNonUniformScale(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="18">
		<path transform="scale(2 3)" d="M2 1 V5" pathLength="2"
			fill="none" stroke="black" stroke-width="2" stroke-dasharray="0.5 0.5"
			vector-effect="non-scaling-stroke"/>
	</svg>`)
	img, err := Render(source, Options{Width: 14, Height: 18})
	if err != nil {
		t.Fatalf("Render non-uniform non-scaling stroke: %v", err)
	}
	alpha := func(x, y int) uint8 {
		return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA).A
	}
	// The local vertical length is four, calibrated by pathLength=2;
	// scaleY=3 maps each one-unit dash to three output pixels.
	for _, y := range []int{4, 5, 10, 11} {
		if got := alpha(4, y); got == 0 {
			t.Errorf("expected non-uniform calibrated dash at (4,%d)", y)
		}
	}
	for _, y := range []int{7, 8, 13, 14} {
		if got := alpha(4, y); got != 0 {
			t.Errorf("non-uniform calibrated gap at (4,%d) alpha=%d, want 0", y, got)
		}
	}
	// The non-scaling stroke stays two output pixels wide rather than
	// inheriting the scaleX=2 / scaleY=3 expansion.
	if got := alpha(2, 4); got != 0 {
		t.Errorf("non-scaling stroke expanded across x under non-uniform scale: alpha=%d", got)
	}
}

// Rotation changes the centerline orientation but must not scale the
// non-scaling stroke width or reset the calibrated dash phase.
func TestSVGNonScalingStrokeWithRotationAndTranslation(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<path transform="translate(12 1) rotate(90)" d="M1 1 H7" pathLength="3"
			fill="none" stroke="black" stroke-width="2" stroke-dasharray="1 1"
			stroke-dashoffset="0.5" vector-effect="non-scaling-stroke"/>
	</svg>`)
	img, err := Render(source, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render rotated non-scaling stroke: %v", err)
	}
	alpha := func(x, y int) uint8 {
		return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA).A
	}
	// Rotation maps the six-unit horizontal path to a six-unit vertical
	// centerline. pathLength=3 doubles each dash distance; the half-unit
	// offset is calibrated in the same author-distance coordinate space.
	for _, y := range []int{5, 6} {
		if got := alpha(11, y); got == 0 {
			t.Errorf("expected rotated calibrated dash at (11,%d)", y)
		}
	}
	if got := alpha(9, 5); got != 0 {
		t.Errorf("rotated non-scaling stroke width expanded beyond host footprint: alpha=%d", got)
	}
}


// L1394: non-scaling-stroke dash segmentation measures the transformed
// centerline in host space, including affine shear (not local path length).
func TestSVGNonScalingStrokeDashSegmentationUsesAffineHostDistance(t *testing.T) {
	local := []pathPoint{{x: 0, y: 0}, {x: 0, y: 4}}
	shear := matrix{a: 1, b: 0, c: 1, d: 1}
	host := transformFloatPoints(local, shear)
	runs := splitDashRuns(host, false, []float64{2, 2}, 0)
	if len(runs) != 2 {
		t.Fatalf("host-space dash segmentation produced %d runs, want 2: %#v", len(runs), runs)
	}
	closePoint := func(got pathPoint, x, y float64) bool {
		return math.Abs(got.x-x) < 1e-9 && math.Abs(got.y-y) < 1e-9
	}
	// The sheared host centerline is (0,0)..(4,4), length 4*sqrt(2).
	// A two-unit dash ends at (sqrt(2),sqrt(2)); the next dash starts
	// after a two-unit gap at (2*sqrt(2),2*sqrt(2)).
	if !closePoint(runs[0][0], 0, 0) ||
		!closePoint(runs[0][len(runs[0])-1], math.Sqrt2, math.Sqrt2) {
		t.Fatalf("first host-space dash endpoints = %#v", runs[0])
	}
	if !closePoint(runs[1][0], 2*math.Sqrt2, 2*math.Sqrt2) ||
		!closePoint(runs[1][len(runs[1])-1], 4, 4) {
		t.Fatalf("second host-space dash endpoints = %#v", runs[1])
	}
}


// L1395: reflections preserve host-space dash distances and phase from the
// transformed path's start point, even when the affine determinant is negative.
func TestSVGNonScalingStrokeDashSegmentationUnderReflection(t *testing.T) {
	local := []pathPoint{{x: 1, y: 2}, {x: 9, y: 2}}
	reflection := matrix{a: -1, d: 1, e: 12}
	host := transformFloatPoints(local, reflection)
	runs := splitDashRuns(host, false, []float64{2, 2}, 1)
	if len(runs) != 3 {
		t.Fatalf("reflected host-space dash segmentation produced %d runs, want 3: %#v", len(runs), runs)
	}
	closePoint := func(got pathPoint, x, y float64) bool {
		return math.Abs(got.x-x) < 1e-9 && math.Abs(got.y-y) < 1e-9
	}
	// Reflection maps the path from (11,2) toward (3,2). Positive offset
	// consumes one unit of the initial dash, leaving a one-unit first run.
	if !closePoint(runs[0][0], 11, 2) ||
		!closePoint(runs[0][len(runs[0])-1], 10, 2) {
		t.Fatalf("reflected first dash endpoints = %#v, want (11,2)..(10,2)", runs[0])
	}
	if !closePoint(runs[1][0], 8, 2) ||
		!closePoint(runs[1][len(runs[1])-1], 6, 2) {
		t.Fatalf("reflected second dash endpoints = %#v, want (8,2)..(6,2)", runs[1])
	}
	if !closePoint(runs[2][0], 4, 2) ||
		!closePoint(runs[2][len(runs[2])-1], 3, 2) {
		t.Fatalf("reflected final dash endpoints = %#v, want (4,2)..(3,2)", runs[2])
	}
}

// Closed non-scaling-stroke paths keep first/last dash intervals separate
// even when their endpoints coincide at the path seam.
func TestSVGNonScalingStrokeClosedDashRunsRemainSeparateAtSeam(t *testing.T) {
	closed := []pathPoint{
		{x: 0, y: 0}, {x: 4, y: 0}, {x: 4, y: 4}, {x: 0, y: 4}, {x: 0, y: 0},
	}
	runs := splitDashRuns(closed, true, []float64{3, 2}, 0)
	if len(runs) != 4 {
		t.Fatalf("closed host-space dash segmentation produced %d runs, want 4: %#v", len(runs), runs)
	}
	want := [][2]pathPoint{
		{{x: 0, y: 0}, {x: 3, y: 0}},
		{{x: 4, y: 1}, {x: 4, y: 4}},
		{{x: 2, y: 4}, {x: 0, y: 1}},
		{{x: 0, y: 1}, {x: 0, y: 0}},
	}
	for i, endpoints := range want {
		got := runs[i]
		if got[0] != endpoints[0] || got[len(got)-1] != endpoints[1] {
			t.Errorf("dash run %d endpoints = %#v..%#v, want %#v..%#v",
				i, got[0], got[len(got)-1], endpoints[0], endpoints[1])
		}
	}
	// The first dash starts at the seam and the last dash ends there. They
	// remain distinct intervals so each retains its own endpoint cap.
	if runs[0][0] != (pathPoint{x: 0, y: 0}) ||
		runs[len(runs)-1][len(runs[len(runs)-1])-1] != (pathPoint{x: 0, y: 0}) {
		t.Fatal("closed-path seam endpoints were lost")
	}
}


// L1396: odd-length dash arrays repeat their complete sequence to produce
// an even-length alternating dash/gap pattern.
func TestSVGStrokeDashOddArrayRepeatsPattern(t *testing.T) {
	path := []pathPoint{{x: 0, y: 0}, {x: 24, y: 0}}
	runs := splitDashRuns(path, false, []float64{2, 1, 3}, 0)
	if len(runs) != 6 {
		t.Fatalf("odd dash array produced %d runs, want 6: %#v", len(runs), runs)
	}
	want := [][2]float64{{0, 2}, {3, 6}, {8, 9}, {12, 14}, {15, 18}, {20, 21}}
	for i, pair := range want {
		got := runs[i]
		if math.Abs(got[0].x-pair[0]) > 1e-9 ||
			math.Abs(got[len(got)-1].x-pair[1]) > 1e-9 {
			t.Errorf("odd dash run %d = %.3f..%.3f, want %.3f..%.3f",
				i, got[0].x, got[len(got)-1].x, pair[0], pair[1])
		}
	}
}

// Zero-valued dash entries retain zero-length on-runs without losing the
// current path position or entering a non-advancing loop.
func TestSVGStrokeDashZeroEntriesAdvanceSafely(t *testing.T) {
	path := []pathPoint{{x: 0, y: 0}, {x: 8, y: 0}}
	tests := []struct {
		name string
		pattern []float64
		want [][2]float64
	}{
		{name: "zero gap", pattern: []float64{2, 0, 2, 2}, want: [][2]float64{{0, 2}, {2, 4}, {6, 8}}},
		{name: "zero dash", pattern: []float64{0, 2, 2, 2}, want: [][2]float64{{0, 0}, {2, 4}, {6, 8}}},
		{name: "consecutive zero entries", pattern: []float64{0, 0, 2, 2}, want: [][2]float64{{0, 0}, {0, 2}, {4, 4}, {4, 6}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runs := splitDashRuns(path, false, tc.pattern, 0)
			if len(runs) != len(tc.want) {
				t.Fatalf("pattern %v produced %d runs, want %d: %#v", tc.pattern, len(runs), len(tc.want), runs)
			}
			for i, pair := range tc.want {
				got := runs[i]
				if math.Abs(got[0].x-pair[0]) > 1e-9 ||
					math.Abs(got[len(got)-1].x-pair[1]) > 1e-9 {
					t.Errorf("run %d = %.3f..%.3f, want %.3f..%.3f",
						i, got[0].x, got[len(got)-1].x, pair[0], pair[1])
				}
			}
		})
	}
}

// Dash offset is normalized modulo the complete repeated pattern; positive
// and negative offsets that differ by one period produce identical runs.
func TestSVGStrokeDashOffsetNormalizesAcrossPositiveAndNegativePeriods(t *testing.T) {
	path := []pathPoint{{x: 0, y: 0}, {x: 16, y: 0}}
	pattern := []float64{3, 2}
	base := splitDashRuns(path, false, pattern, 1)
	positive := splitDashRuns(path, false, pattern, 11)
	negative := splitDashRuns(path, false, pattern, -9)
	if len(base) != len(positive) || len(base) != len(negative) {
		t.Fatalf("normalized offsets changed run counts: base=%d positive=%d negative=%d",
			len(base), len(positive), len(negative))
	}
	assertSame := func(name string, got [][]pathPoint) {
		t.Helper()
		for i := range base {
			if len(base[i]) != len(got[i]) {
				t.Errorf("%s run %d has %d points, want %d", name, i, len(got[i]), len(base[i]))
				continue
			}
			for j := range base[i] {
				if math.Abs(base[i][j].x-got[i][j].x) > 1e-9 ||
					math.Abs(base[i][j].y-got[i][j].y) > 1e-9 {
					t.Errorf("%s run %d point %d = %#v, want %#v",
						name, i, j, got[i][j], base[i][j])
				}
			}
		}
	}
	assertSame("positive period", positive)
	assertSame("negative period", negative)
}

// Repeated vertices and zero-length segments do not consume dash distance or
// split an otherwise continuous dash run.
func TestSVGStrokeDashRepeatedVerticesDoNotConsumeDistance(t *testing.T) {
	path := []pathPoint{
		{x: 0, y: 0}, {x: 2, y: 0}, {x: 2, y: 0},
		{x: 4, y: 0}, {x: 4, y: 0}, {x: 8, y: 0},
	}
	runs := splitDashRuns(path, false, []float64{4, 2}, 0)
	if len(runs) != 2 {
		t.Fatalf("repeated vertices produced %d runs, want 2: %#v", len(runs), runs)
	}
	want := [][2]float64{{0, 4}, {6, 8}}
	for i, pair := range want {
		got := runs[i]
		if math.Abs(got[0].x-pair[0]) > 1e-9 ||
			math.Abs(got[len(got)-1].x-pair[1]) > 1e-9 {
			t.Errorf("repeated-vertex run %d = %.3f..%.3f, want %.3f..%.3f",
				i, got[0].x, got[len(got)-1].x, pair[0], pair[1])
		}
	}
}


// SVG specifies an all-zero dash list as a solid stroke, not an empty stroke.
func TestSVGStrokeDashAllZeroPatternFallsBackToSolidPath(t *testing.T) {
	path := []pathPoint{{x: 1, y: 2}, {x: 8, y: 2}}
	for _, pattern := range [][]float64{{0}, {0, 0}, {0, 0, 0}} {
		runs := splitDashRuns(path, false, pattern, 0)
		if len(runs) != 1 || len(runs[0]) != len(path) ||
			runs[0][0] != path[0] || runs[0][1] != path[1] {
			t.Errorf("all-zero pattern %v = %#v, want solid path %#v", pattern, runs, path)
		}
	}
}

// A zero-length dash remains a zero-length subpath so round and square
// linecaps can paint the required dot/square.
func TestSVGStrokeZeroLengthDashUsesLineCap(t *testing.T) {
	for _, capStyle := range []string{"round", "square"} {
		t.Run(capStyle, func(t *testing.T) {
			img := image.NewRGBA(image.Rect(0, 0, 12, 12))
			path := []pathPoint{{x: 6, y: 6}, {x: 6, y: 6}}
			style := svgStyle{lineCap: capStyle}
			affineStrokeSolid(img, path, false,
				func(_, _ float64) color.Color { return color.Black },
				4, style, identity())
			alpha := func(x, y int) uint8 {
				return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA).A
			}
			if got := alpha(5, 5); got == 0 {
				t.Fatalf("zero-length %s dash did not paint its cap", capStyle)
			}
			if capStyle == "round" && alpha(4, 4) != 0 {
				t.Errorf("round zero-length dash painted square corner at (4,4)")
			}
			if capStyle == "square" && alpha(4, 4) == 0 {
				t.Errorf("square zero-length dash omitted its corner at (4,4)")
			}
		})
	}
}


// A zero-length subpath starts at distance zero. If the dash phase is on,
// retain the zero-length dash so round/square caps can be painted.
func TestSVGStrokeDashOnZeroLengthSubpathRespectsLineCap(t *testing.T) {
	for _, tc := range []struct {
		name string
		cap  string
		want bool
	}{
		{name: "round", cap: "round", want: true},
		{name: "square", cap: "square", want: true},
		{name: "butt", cap: "butt", want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<path d="M6 6 L6 6" fill="none" stroke="black" stroke-width="4"
					stroke-linecap="` + tc.cap + `" stroke-dasharray="2 2"/>
			</svg>`)
			img, err := Render(source, Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render zero-length dashed subpath: %v", err)
			}
			alpha := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA).A
			if got := alpha > 0; got != tc.want {
				t.Errorf("center pixel painted=%v, want %v (alpha=%d)", got, tc.want, alpha)
			}
		})
	}
}

// A zero-length dash at an interior segment boundary is retained, while a
// dash that would begin exactly at the terminal path distance is not emitted.
func TestSVGStrokeZeroDashAtSegmentBoundaryAndPathEnd(t *testing.T) {
	pattern := []float64{2, 2, 0, 2}
	interior := []pathPoint{{x: 0, y: 0}, {x: 4, y: 0}, {x: 8, y: 0}}
	runs := splitDashRuns(interior, false, pattern, 0)
	if len(runs) != 3 {
		t.Fatalf("interior boundary produced %d runs, want 3: %#v", len(runs), runs)
	}
	if runs[1][0] != (pathPoint{x: 4, y: 0}) || runs[1][1] != runs[1][0] {
		t.Errorf("zero dash at segment boundary = %#v, want point (4,0)", runs[1])
	}
	terminal := splitDashRuns(interior[:2], false, pattern, 0)
	if len(terminal) != 1 {
		t.Fatalf("terminal boundary produced %d runs, want only initial dash: %#v", len(terminal), terminal)
	}
}

// Dashoffset changes whether a zero-length on-entry is located at the
// subpath origin: phase zero includes it; a phase inside the following gap
// does not.
func TestSVGStrokeZeroDashAtOriginDependsOnDashOffset(t *testing.T) {
	path := []pathPoint{{x: 0, y: 0}, {x: 8, y: 0}}
	pattern := []float64{0, 2, 2, 2}
	atOrigin := splitDashRuns(path, false, pattern, 0)
	shifted := splitDashRuns(path, false, pattern, 1)
	if len(atOrigin) != 3 || atOrigin[0][0] != atOrigin[0][1] ||
		atOrigin[0][0] != (pathPoint{x: 0, y: 0}) {
		t.Fatalf("zero dash at origin = %#v, want origin zero dash, one visible dash, and later zero dash", atOrigin)
	}
	if len(shifted) != 3 {
		t.Fatalf("shifted phase produced %d runs, want two visible dash runs and one interior zero dash: %#v", len(shifted), shifted)
	}
	for _, run := range shifted {
		if len(run) == 2 && run[0] == run[1] && run[0] == path[0] {
			t.Fatalf("shifted phase unexpectedly retained origin zero dash: %#v", shifted)
		}
	}
}

// A wholly zero-length path still has an origin dash when the initial
// dash phase is on; a phase inside a gap yields no dash.
func TestSVGStrokeDashZeroLengthGeometryUsesInitialPhase(t *testing.T) {
	path := []pathPoint{{x: 3, y: 4}, {x: 3, y: 4}}
	on := splitDashRuns(path, false, []float64{2, 2}, 0)
	off := splitDashRuns(path, false, []float64{2, 2}, 3)
	if len(on) != 1 || on[0][0] != path[0] || on[0][1] != path[0] {
		t.Fatalf("zero-length geometry on-phase = %#v, want one zero run", on)
	}
	if len(off) != 0 {
		t.Fatalf("zero-length geometry gap-phase = %#v, want no dash", off)
	}
}


// L1399: dash phase restarts at the beginning of each subpath in one path
// element; it does not continue from the previous subpath's terminal distance.
func TestSVGStrokeDashPhaseRestartsForEachSubpath(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="14">
		<path d="M2 3 H14 M2 9 H14" fill="none" stroke="black"
			stroke-width="2" stroke-dasharray="3 3" stroke-dashoffset="1"/>
	</svg>`)
	img, err := Render(source, Options{Width: 18, Height: 14})
	if err != nil {
		t.Fatalf("Render multiple dashed subpaths: %v", err)
	}
	alpha := func(x, y int) uint8 {
		return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA).A
	}
	for x := 0; x < 18; x++ {
		if upper, lower := alpha(x, 3), alpha(x, 9); upper != lower {
			t.Errorf("subpath dash phase differs at x=%d: first alpha=%d, second alpha=%d", x, upper, lower)
		}
	}
	if alpha(2, 3) == 0 || alpha(5, 3) != 0 || alpha(8, 3) == 0 {
		t.Fatalf("unexpected initial dash phase: samples x=2:%d x=5:%d x=8:%d",
			alpha(2, 3), alpha(5, 3), alpha(8, 3))
	}
}

// A repeated vertex is a zero-length segment inside a non-zero subpath. It
// must not restart dash phase or consume path distance.
func TestSVGStrokeZeroLengthSegmentPreservesDashPhase(t *testing.T) {
	plain := []pathPoint{{x: 1, y: 4}, {x: 9, y: 4}}
	withZeroSegment := []pathPoint{{x: 1, y: 4}, {x: 1, y: 4}, {x: 9, y: 4}}
	want := splitDashRuns(plain, false, []float64{2, 2}, 1)
	got := splitDashRuns(withZeroSegment, false, []float64{2, 2}, 1)
	if len(got) != len(want) {
		t.Fatalf("zero-length segment produced %d runs, want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if len(got[i]) != len(want[i]) {
			t.Fatalf("run %d has %d points, want %d: got=%#v want=%#v", i, len(got[i]), len(want[i]), got[i], want[i])
		}
		for j := range want[i] {
			if got[i][j] != want[i][j] {
				t.Errorf("run %d point %d = %#v, want %#v", i, j, got[i][j], want[i][j])
			}
		}
	}
}

// The same zero-length subpath cap contract must survive normal and
// non-scaling stroke rendering, without affecting a neighboring subpath.
func TestSVGZeroLengthSubpathLineCapsAcrossStrokeModes(t *testing.T) {
	for _, mode := range []string{"none", "non-scaling-stroke"} {
		for _, capStyle := range []string{"round", "square", "butt"} {
			t.Run(mode+"/"+capStyle, func(t *testing.T) {
				source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="12">
					<path transform="scale(2)" d="M3 3 L3 3 M1 2 H5"
						fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"
						stroke-linecap="` + capStyle + `" vector-effect="` + mode + `"/>
				</svg>`)
				img, err := Render(source, Options{Width: 14, Height: 12})
				if err != nil {
					t.Fatalf("Render zero-length subpath (%s): %v", mode, err)
				}
				painted := color.NRGBAModel.Convert(img.At(6, 6)).(color.NRGBA).A > 0
				want := capStyle != "butt"
				if painted != want {
					t.Errorf("zero-length subpath center painted=%v, want %v", painted, want)
				}
				// The independent horizontal subpath remains visible in both modes.
				if alpha := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA).A; alpha == 0 {
					t.Errorf("neighboring non-zero subpath disappeared (alpha=%d)", alpha)
				}
			})
		}
	}
}


// L1400: line and polyline use the shared zero-length stroke path for both
// ordinary and non-scaling strokes, including the SVG linecap distinction.
func TestSVGZeroLengthLineAndPolylineCapsAcrossStrokeModes(t *testing.T) {
	for _, element := range []struct {
		name string
		markup string
	}{
		{name: "line", markup: `<line x1="3" y1="3" x2="3" y2="3"`},
		{name: "polyline", markup: `<polyline points="3,3 3,3"`},
	} {
		for _, mode := range []string{"none", "non-scaling-stroke"} {
			for _, capStyle := range []string{"round", "square", "butt"} {
				t.Run(element.name+"/"+mode+"/"+capStyle, func(t *testing.T) {
					source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="12">
						` + element.markup + ` fill="none" stroke="black" stroke-width="2"
							stroke-linecap="` + capStyle + `" vector-effect="` + mode + `"
							transform="scale(2)"/>
					</svg>`)
					img, err := Render(source, Options{Width: 14, Height: 12})
					if err != nil {
						t.Fatalf("Render zero-length %s (%s): %v", element.name, mode, err)
					}
					painted := color.NRGBAModel.Convert(img.At(6, 6)).(color.NRGBA).A > 0
					if want := capStyle != "butt"; painted != want {
						t.Errorf("center painted=%v, want %v for %s cap", painted, want, capStyle)
					}
				})
			}
		}
	}
}

// A repeated polygon vertex contributes a zero-length edge only; it must not
// change the closed outline's dash geometry or raster output.
func TestSVGPolygonRepeatedVertexPreservesDashedStroke(t *testing.T) {
	render := func(points string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
			<polygon points="` + points + `" fill="none" stroke="black" stroke-width="2"
				stroke-dasharray="3 2" stroke-linejoin="round"/>
		</svg>`)
		img, err := Render(source, Options{Width: 16, Height: 16})
		if err != nil {
			t.Fatalf("Render polygon points %q: %v", points, err)
		}
		return img
	}
	withRepeatedVertex := render("2,2 12,2 12,2 12,12 2,12")
	withoutRepeatedVertex := render("2,2 12,2 12,12 2,12")
	if !bytes.Equal(withRepeatedVertex.Pix, withoutRepeatedVertex.Pix) {
		t.Fatal("repeated zero-length polygon edge changed dashed stroke raster")
	}
}


// L1401: SVG 2 linecaps also define the shape of zero-length closed
// subpaths; this is distinct from the ordinary open-subpath endpoint rule.
func TestSVGClosedZeroLengthSubpathLineCaps(t *testing.T) {
	for _, mode := range []string{"none", "non-scaling-stroke"} {
		for _, capStyle := range []string{"round", "square", "butt"} {
			t.Run(mode+"/"+capStyle, func(t *testing.T) {
				source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="12">
					<path d="M3 3 L3 3 Z" transform="scale(2)" fill="none" stroke="black"
						stroke-width="2" stroke-linecap="` + capStyle + `"
						vector-effect="` + mode + `"/>
				</svg>`)
				img, err := Render(source, Options{Width: 14, Height: 12})
				if err != nil {
					t.Fatalf("Render closed zero-length subpath (%s): %v", mode, err)
				}
				painted := color.NRGBAModel.Convert(img.At(6, 6)).(color.NRGBA).A > 0
				if want := capStyle != "butt"; painted != want {
					t.Errorf("closed zero-length subpath painted=%v, want %v for %s cap", painted, want, capStyle)
				}
			})
		}
	}
}

// For a non-degenerate closed subpath, the seam is a join, not two capped
// endpoints; changing stroke-linecap must not change its raster.
func TestSVGClosedPathSeamUsesLineJoinNotLineCap(t *testing.T) {
	render := func(capStyle string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
			<path d="M3 3 H12 V12 H3 Z" fill="none" stroke="black" stroke-width="3"
				stroke-linejoin="miter" stroke-linecap="` + capStyle + `"/>
		</svg>`)
		img, err := Render(source, Options{Width: 16, Height: 16})
		if err != nil {
			t.Fatalf("Render closed path with %s linecap: %v", capStyle, err)
		}
		return img
	}
	if !bytes.Equal(render("butt").Pix, render("round").Pix) ||
		!bytes.Equal(render("butt").Pix, render("square").Pix) {
		t.Fatal("closed-path seam changed when only stroke-linecap changed")
	}
}

// An explicit zero-length closepath segment must preserve the same closed
// geometry, dash phase, and seam join as the implicit non-zero closepath edge.
func TestSVGZeroLengthClosepathPreservesDashedClosedStroke(t *testing.T) {
	render := func(data string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
			<path d="` + data + `" fill="none" stroke="black" stroke-width="2"
				stroke-dasharray="3 2" stroke-dashoffset="1" stroke-linejoin="round"/>
		</svg>`)
		img, err := Render(source, Options{Width: 16, Height: 16})
		if err != nil {
			t.Fatalf("Render closed path %q: %v", data, err)
		}
		return img
	}
	implicitClose := render("M2 2 H12 V12 H2 Z")
	explicitLineThenZeroClose := render("M2 2 H12 V12 H2 2 Z")
	if !bytes.Equal(implicitClose.Pix, explicitLineThenZeroClose.Pix) {
		t.Fatal("zero-length closepath changed dashed closed-stroke raster")
	}
}


// A manual lineto back to the initial coordinate remains open: unlike
// closepath, it uses endpoint caps instead of joining the seam.
func TestSVGManualClosureRemainsOpenAtStrokeSeam(t *testing.T) {
	render := func(data, capStyle string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
			<path d="` + data + `" fill="none" stroke="black" stroke-width="3"
				stroke-linejoin="miter" stroke-linecap="` + capStyle + `"/>
		</svg>`)
		img, err := Render(source, Options{Width: 16, Height: 16})
		if err != nil {
			t.Fatalf("Render path %q with %s cap: %v", data, capStyle, err)
		}
		return img
	}
	closedButt, closedRound := render("M3 3 H12 V12 H3 Z", "butt"), render("M3 3 H12 V12 H3 Z", "round")
	if !bytes.Equal(closedButt.Pix, closedRound.Pix) {
		t.Fatal("closed path seam unexpectedly used stroke-linecap")
	}
	openButt, openRound := render("M3 3 H12 V12 H3 V3", "butt"), render("M3 3 H12 V12 H3 V3", "round")
	if bytes.Equal(openButt.Pix, openRound.Pix) {
		t.Fatal("manually closed open subpath ignored its endpoint linecaps")
	}
}


// An offset exactly at the end of an on-entry selects a zero-length dash at
// the subpath origin before the following gap begins.
func TestSVGStrokeDashOffsetAtDashEndRetainsZeroLengthStartDash(t *testing.T) {
	path := []pathPoint{{x: 0, y: 0}, {x: 8, y: 0}}
	runs := splitDashRuns(path, false, []float64{3, 2}, 3)
	if len(runs) != 3 {
		t.Fatalf("dash-end offset produced %d runs, want zero dash plus two visible dashes: %#v", len(runs), runs)
	}
	if runs[0][0] != path[0] || runs[0][1] != path[0] {
		t.Fatalf("initial boundary dash = %#v, want zero-length dash at origin", runs[0])
	}
	want := [][2]float64{{2, 5}, {7, 8}}
	for i, pair := range want {
		got := runs[i+1]
		if math.Abs(got[0].x-pair[0]) > 1e-9 || math.Abs(got[len(got)-1].x-pair[1]) > 1e-9 {
			t.Errorf("visible dash %d = %.3f..%.3f, want %.3f..%.3f",
				i, got[0].x, got[len(got)-1].x, pair[0], pair[1])
		}
	}
}

// The same exact-boundary offset still yields a round/square-cap event when
// the complete subpath has zero geometric length.
func TestSVGStrokeDashOffsetAtDashEndOnZeroLengthSubpath(t *testing.T) {
	path := []pathPoint{{x: 4, y: 5}, {x: 4, y: 5}}
	runs := splitDashRuns(path, false, []float64{3, 2}, 3)
	if len(runs) != 1 || runs[0][0] != path[0] || runs[0][1] != path[0] {
		t.Fatalf("zero-length subpath dash-end offset = %#v, want one zero-length origin dash", runs)
	}
}


// Zero-valued dash entries at the start of a closed contour are retained,
// but the algorithm must not emit a duplicate terminal event at the seam.
func TestSVGStrokeDashZeroEntriesAtClosedPathSeam(t *testing.T) {
	path := []pathPoint{
		{x: 0, y: 0}, {x: 3, y: 0}, {x: 3, y: 3}, {x: 0, y: 3}, {x: 0, y: 0},
	}
	pattern := []float64{0, 4, 4, 4}
	base := splitDashRuns(path, true, pattern, 0)
	if len(base) != 2 {
		t.Fatalf("closed path produced %d dash intervals, want origin zero-dash and one visible dash: %#v", len(base), base)
	}
	if len(base[0]) != 2 || base[0][0] != path[0] || base[0][1] != path[0] {
		t.Fatalf("first interval = %#v, want one zero-length dash at seam origin", base[0])
	}
	if base[1][0] != (pathPoint{x: 3, y: 1}) ||
		base[1][len(base[1])-1] != (pathPoint{x: 1, y: 3}) {
		t.Fatalf("visible interval endpoints = %#v..%#v, want (3,1)..(1,3)",
			base[1][0], base[1][len(base[1])-1])
	}
	for _, offset := range []float64{12, -12} {
		got := splitDashRuns(path, true, pattern, offset)
		if len(got) != len(base) {
			t.Errorf("offset %v produced %d intervals, want %d: %#v", offset, len(got), len(base), got)
			continue
		}
		for i := range base {
			if len(got[i]) != len(base[i]) {
				t.Errorf("offset %v interval %d has %d points, want %d", offset, i, len(got[i]), len(base[i]))
				continue
			}
			for j := range base[i] {
				if got[i][j] != base[i][j] {
					t.Errorf("offset %v interval %d point %d = %#v, want %#v", offset, i, j, got[i][j], base[i][j])
				}
			}
		}
	}
}

// A zero-length on-entry immediately before the final gap is emitted when
// it falls inside the subpath, but never duplicated at the terminal seam.
func TestSVGStrokeDashTrailingZeroEntryDoesNotDuplicateClosedSeam(t *testing.T) {
	path := []pathPoint{
		{x: 0, y: 0}, {x: 3, y: 0}, {x: 3, y: 3}, {x: 0, y: 3}, {x: 0, y: 0},
	}
	// The period is six; the twelve-unit contour traverses it twice.
	runs := splitDashRuns(path, true, []float64{2, 2, 0, 2}, 0)
	if len(runs) != 4 {
		t.Fatalf("closed path produced %d intervals, want two positive dashes and two interior zero dashes: %#v", len(runs), runs)
	}
	zeroCount := 0
	for i, run := range runs {
		if len(run) == 2 && run[0] == run[1] {
			zeroCount++
			if run[0] == path[0] {
				t.Errorf("unexpected zero dash duplicated at terminal/start seam: run %d %#v", i, run)
			}
		}
	}
	if zeroCount != 2 {
		t.Errorf("found %d interior zero-length dash intervals, want 2: %#v", zeroCount, runs)
	}
}


// A zero-length gap must not cause the following zero-length on-entry to
// disappear when the preceding positive dash is flushed at the same point.
func TestSVGStrokeZeroDashAfterZeroGapRetainsIndependentCapEvent(t *testing.T) {
	path := []pathPoint{{x: 0, y: 0}, {x: 8, y: 0}}
	runs := splitDashRuns(path, false, []float64{2, 0, 0, 2}, 0)
	if len(runs) != 4 {
		t.Fatalf("zero-gap pattern produced %d intervals, want two positive and two zero-length dashes: %#v", len(runs), runs)
	}
	want := [][2]float64{{0, 2}, {2, 2}, {4, 6}, {6, 6}}
	for i, pair := range want {
		got := runs[i]
		if math.Abs(got[0].x-pair[0]) > 1e-9 ||
			math.Abs(got[len(got)-1].x-pair[1]) > 1e-9 {
			t.Errorf("run %d = %.3f..%.3f, want %.3f..%.3f",
				i, got[0].x, got[len(got)-1].x, pair[0], pair[1])
		}
	}
}


// L1403: pathLength calibrates absolute dash lengths and offsets, but not
// viewport-relative percentages. The latter are already resolved against the
// current viewport and remain unchanged when pathLength is present.
func TestSVGPathLengthDoesNotScalePercentageDashComponents(t *testing.T) {
 render := func(pathLength, dashArray, dashOffset string) *image.RGBA {
  t.Helper()
  attribute := ""
  if pathLength != "" { attribute = `pathLength="` + pathLength + `"` }
  source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
   <path d="M1 10 H39" ` + attribute + ` fill="none" stroke="black" stroke-width="2"
    stroke-dasharray="` + dashArray + `" stroke-dashoffset="` + dashOffset + `"/>
  </svg>`)
  img, err := Render(source, Options{Width: 40, Height: 20})
  if err != nil { t.Fatalf("Render(pathLength=%q dasharray=%q dashoffset=%q): %v", pathLength, dashArray, dashOffset, err) }
  return img
 }
 pixel := func(img *image.RGBA, x int) uint8 { return color.NRGBAModel.Convert(img.At(x, 10)).(color.NRGBA).A }
 t.Run("percentage dasharray is not calibrated", func(t *testing.T) {
  without := render("", "10% 10%", "0")
  with := render("10", "10% 10%", "0")
  for x := 1; x < 39; x++ {
   if a, b := pixel(without, x), pixel(with, x); a != b {
    t.Fatalf("alpha at x=%d changed from %d to %d when pathLength was added", x, a, b)
   }
  }
 })
 t.Run("percentage dashoffset is not calibrated", func(t *testing.T) {
  without := render("", "4 4", "10%")
  with := render("10", "4 4", "10%")
  for x := 1; x < 39; x++ {
   if a, b := pixel(without, x), pixel(with, x); a != b {
    t.Fatalf("alpha at x=%d changed from %d to %d when pathLength was added", x, a, b)
   }
  }
 })
 t.Run("mixed absolute and percentage entries", func(t *testing.T) {
  without := render("", "2 10%", "0")
  with := render("10", "2 10%", "0")
  if pixel(without, 4) != 0 || pixel(with, 4) == 0 {
   t.Fatalf("absolute dash component was not independently calibrated: without=%d with=%d", pixel(without, 4), pixel(with, 4))
  }
  if pixel(with, 10) != 0 {
   t.Fatalf("percentage gap should remain viewport-relative after calibration: alpha=%d", pixel(with, 10))
  }
 })
}


func TestSVGPathLengthDashCalibrationMetadataPreservesOddList(t *testing.T) {
	parent := svgStyle{viewportDiagonal: 100, fontSize: 16, rootFontSize: 16}
	values, scaleEntries, unscaledParts := parseDashArrayWithViewportPathLength("2 10% 3", parent)
	wantValues := []float64{2, 10, 3, 2, 10, 3}
	wantScale := []bool{true, false, true, true, false, true}
	if len(values) != len(wantValues) || len(scaleEntries) != len(wantScale) || len(unscaledParts) != len(wantScale) {
		t.Fatalf("parsed values/scale metadata lengths = %d/%d, want %d/%d", len(values), len(scaleEntries), len(wantValues), len(wantScale))
	}
	for i := range wantValues {
		if math.Abs(values[i]-wantValues[i]) > 1e-9 {
			t.Errorf("dash[%d] = %v, want %v", i, values[i], wantValues[i])
		}
		if scaleEntries[i] != wantScale[i] {
			t.Errorf("dash[%d] pathLength scale flag = %v, want %v", i, scaleEntries[i], wantScale[i])
		}
		wantUnscaled := []float64{0, 10, 0, 0, 10, 0}
		if math.Abs(unscaledParts[i]-wantUnscaled[i]) > 1e-9 {
			t.Errorf("dash[%d] unscaled percentage part = %v, want %v", i, unscaledParts[i], wantUnscaled[i])
		}
	}
}


func TestSVGPathLengthNonScalingStrokeUsesHostPathDistance(t *testing.T) {
 render := func(vectorEffect string) *image.RGBA {
  t.Helper()
  source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="20">
   <path d="M1 10 H21" transform="scale(2)" pathLength="10"
    fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"
    vector-effect="` + vectorEffect + `"/>
  </svg>`)
  img, err := Render(source, Options{Width: 50, Height: 20})
  if err != nil { t.Fatalf("Render(vector-effect=%q): %v", vectorEffect, err) }
  return img
 }
 normal := render("none")
 nonScaling := render("non-scaling-stroke")
 alpha := func(img *image.RGBA, x int) uint8 {
  return color.NRGBAModel.Convert(img.At(x, 10)).(color.NRGBA).A
 }
 // In host coordinates the transformed path is 40 units long. With
 // pathLength=10, a dash of 2 author units therefore occupies 8 host units.
 if alpha(nonScaling, 7) == 0 {
  t.Fatalf("non-scaling-stroke dash at x=7 is transparent; pathLength must calibrate host-space distance")
 }
 if alpha(nonScaling, 11) != 0 {
  t.Fatalf("non-scaling-stroke gap at x=11 = %d, want transparent", alpha(nonScaling, 11))
 }
 if alpha(normal, 7) == 0 {
  t.Fatalf("normal transformed stroke dash at x=7 is transparent")
 }
}


func TestSVGPathLengthCalibrationMetadataInheritsWithDashStyle(t *testing.T) {
 parent := svgStyle{
  dashArray: []float64{10, 5},
  dashArrayPathLengthScale: []bool{false, true},
  dashArrayPathLengthUnscaled: []float64{10, 0},
  dashOffset: 3,
  dashOffsetPathLengthScale: false,
  dashOffsetPathLengthUnscaled: 3,
 }
 node := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{
  "stroke-dasharray": "inherit",
  "stroke-dashoffset": "inherit",
 }}
 computed := styleFor(node, parent)
 if len(computed.dashArrayPathLengthScale) != 2 ||
  computed.dashArrayPathLengthScale[0] || !computed.dashArrayPathLengthScale[1] {
  t.Fatalf("inherited dash pathLength flags = %v, want [false true]", computed.dashArrayPathLengthScale)
 }
 if computed.dashOffsetPathLengthScale {
  t.Fatalf("inherited percentage dashoffset was marked for pathLength scaling")
 }
 if len(computed.dashArrayPathLengthUnscaled) != 2 || computed.dashArrayPathLengthUnscaled[0] != 10 || computed.dashArrayPathLengthUnscaled[1] != 0 || computed.dashOffsetPathLengthUnscaled != 3 {
  t.Fatalf("inherited unscaled dash portions = %v offset %v", computed.dashArrayPathLengthUnscaled, computed.dashOffsetPathLengthUnscaled)
 }
 if len(computed.dashArray) != 2 || computed.dashArray[0] != 10 || computed.dashArray[1] != 5 || computed.dashOffset != 3 {
  t.Fatalf("inherited dash values = %v offset %v, want [10 5] offset 3", computed.dashArray, computed.dashOffset)
 }
}


// L1403: pathLength zero is valid. Positive absolute dash distances become
// infinite while zero entries remain zero; percentage entries are unaffected.
func TestSVGPathLengthZeroUsesInfiniteCalibration(t *testing.T) {
 render := func(pathLength, dashArray, lineCap string) *image.RGBA {
  t.Helper()
  source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12">
   <path d="M2 6 H22" pathLength="` + pathLength + `" fill="none"
    stroke="black" stroke-width="2" stroke-dasharray="` + dashArray + `"
    stroke-linecap="` + lineCap + `"/>
  </svg>`)
  img, err := Render(source, Options{Width:24, Height:12})
  if err != nil { t.Fatalf("Render(pathLength=%q dasharray=%q): %v", pathLength, dashArray, err) }
  return img
 }
 alpha := func(img *image.RGBA, x int) uint8 {
  return color.NRGBAModel.Convert(img.At(x,6)).(color.NRGBA).A
 }
 t.Run("positive entries become infinite", func(t *testing.T) {
  got := render("0", "4 4", "butt")
  solid := render("", "none", "butt")
  for x:=2; x<22; x++ {
   if alpha(got,x) != alpha(solid,x) { t.Fatalf("alpha at x=%d = %d, want solid-stroke alpha %d",x,alpha(got,x),alpha(solid,x)) }
  }
 })
 t.Run("zero on entry remains a cap event", func(t *testing.T) {
  got := render("0", "0 4", "round")
  if alpha(got,2)==0 { t.Fatal("zero-length on-entry lost its round-cap event") }
  if alpha(got,8)!=0 { t.Fatal("infinite gap unexpectedly painted the rest of the path") }
 })
 t.Run("percentage entries are not calibrated", func(t *testing.T) {
  got := render("0", "10% 10%", "butt")
  without := render("", "10% 10%", "butt")
  for x:=2; x<22; x++ {
   if alpha(got,x)!=alpha(without,x) { t.Fatalf("percentage dash changed at x=%d with pathLength=0",x) }
  }
 })
}
func TestSVGPathLengthZeroScaleAndZeroGeometry(t *testing.T) {
 paths := []pathSubpath{{points: []pathPoint{{x:1,y:1},{x:1,y:1}}}}
 if got:=svgPathLengthScale("0",paths); !math.IsInf(got,1) { t.Fatalf("zero pathLength scale = %v, want +Inf",got) }
 if got:=svgPathLengthScale("10",paths); got!=0 { t.Fatalf("positive pathLength on zero geometry scale = %v, want 0",got) }
 if got:=svgPathLengthScale("-1",paths); got!=1 { t.Fatalf("negative pathLength scale = %v, want fallback 1",got) }
}
func TestSVGPathLengthCSSPropertyOverridesPresentationAttribute(t *testing.T) {
 source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="10">
  <path d="M1 5 H29" pathLength="10" style="path-length: 5px"
   fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
 </svg>`)
 img, err := Render(source, Options{Width:30,Height:10})
 if err != nil { t.Fatalf("Render CSS path-length override: %v",err) }
 alpha := func(x int) uint8 { return color.NRGBAModel.Convert(img.At(x,5)).(color.NRGBA).A }
 if alpha(10)==0 { t.Fatal("CSS path-length did not override the pathLength presentation attribute") }
 if alpha(14)!=0 { t.Fatal("CSS path-length override did not end the first calibrated dash") }
}


func TestSVGPathLengthCalcScalesOnlyAbsoluteDashContribution(t *testing.T) {
 parent := svgStyle{viewportDiagonal: 100, fontSize: 16, rootFontSize: 16}
 values, scaleEntries, unscaled := parseDashArrayWithViewportPathLength("calc(10% + 2px) 10%", parent)
 if len(values)!=2 || len(scaleEntries)!=2 || len(unscaled)!=2 {
  t.Fatalf("calc dash parse lengths = %d/%d/%d, want 2/2/2",len(values),len(scaleEntries),len(unscaled))
 }
 if math.Abs(values[0]-12)>1e-9 || math.Abs(unscaled[0]-10)>1e-9 || !scaleEntries[0] {
  t.Fatalf("mixed calc parts = value %v unscaled %v scale=%v, want 12, 10, true",values[0],unscaled[0],scaleEntries[0])
 }
 if math.Abs(values[1]-10)>1e-9 || math.Abs(unscaled[1]-10)>1e-9 || scaleEntries[1] {
  t.Fatalf("percentage-only parts = value %v unscaled %v scale=%v, want 10, 10, false",values[1],unscaled[1],scaleEntries[1])
 }
 source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
  <path d="M1 10 H39" pathLength="19" fill="none" stroke="black" stroke-width="2"
   stroke-dasharray="calc(10% + 2px) 10%"/>
 </svg>`)
 img, err := Render(source, Options{Width:40,Height:20})
 if err != nil { t.Fatalf("Render mixed calc dash: %v",err) }
 alpha := func(x int) uint8 { return color.NRGBAModel.Convert(img.At(x,10)).(color.NRGBA).A }
 if alpha(7)==0 { t.Fatal("absolute component of calc() was not calibrated") }
 if alpha(9)!=0 { t.Fatal("mixed calc() percentage gap/dash boundary was incorrectly scaled") }
}


func TestSVGPathLengthDashOffsetCalcPreservesPercentagePart(t *testing.T) {
 parent := svgStyle{viewportDiagonal:100,fontSize:16,rootFontSize:16}
 value, unscaled, valid := svgStrokeLengthPathLengthParts("calc(10% + 2px)",parent)
 if !valid || math.Abs(value-12)>1e-9 || math.Abs(unscaled-10)>1e-9 {
  t.Fatalf("dashoffset calc parts = %v/%v valid=%v, want 12/10/true",value,unscaled,valid)
 }
 node := &svgNode{name:"path",namespaceURI:svgNamespaceURI,attrs:map[string]string{"stroke-dashoffset":"calc(10% + 2px)"}}
 computed := styleFor(node,parent)
 if math.Abs(computed.dashOffset-12)>1e-9 || math.Abs(computed.dashOffsetPathLengthUnscaled-10)>1e-9 || !computed.dashOffsetPathLengthScale {
  t.Fatalf("computed dashoffset = %v unscaled=%v scale=%v, want 12/10/true",computed.dashOffset,computed.dashOffsetPathLengthUnscaled,computed.dashOffsetPathLengthScale)
 }
}


func TestSVGPathLengthInvalidCSSDeclarationFallsBackToPresentationAttribute(t *testing.T) {
 source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="10">
  <path d="M1 5 H29" pathLength="10" style="path-length: 5"
   fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
 </svg>`)
 img, err := Render(source, Options{Width:30,Height:10})
 if err != nil { t.Fatalf("Render invalid unitless CSS path-length: %v",err) }
 alpha := func(x int) uint8 { return color.NRGBAModel.Convert(img.At(x,5)).(color.NRGBA).A }
 if alpha(6)==0 { t.Fatal("invalid CSS declaration suppressed the valid pathLength presentation attribute") }
 if alpha(8)!=0 { t.Fatal("presentation-attribute calibration did not end the first dash") }
}


func TestSVGPathLengthVariableMustResolveToCSSLength(t *testing.T) {
 source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="10">
  <path d="M1 5 H29" pathLength="10" style="--pl: 5; path-length: var(--pl)"
   fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
 </svg>`)
 img, err := Render(source, Options{Width:30,Height:10})
 if err != nil { t.Fatalf("Render invalid variable path-length: %v",err) }
 alpha := func(x int) uint8 { return color.NRGBAModel.Convert(img.At(x,5)).(color.NRGBA).A }
 // A syntactically valid var() declaration wins the cascade, then its
 // invalid substituted length computes to the property's initial value.
 // It must not revive the lower-priority pathLength presentation hint.
 if alpha(4)!=0 {
  t.Fatal("invalid-at-computed-value path-length unexpectedly applied the presentation attribute")
 }
}

// L1404: SVG 2 path-length is limited to geometry elements. Its XML
// pathLength presentation hint must not leak onto containers or resources.
func TestSVGPathLengthPresentationHintApplicability(t *testing.T) {
	geometry := []string{"circle", "ellipse", "line", "path", "polygon", "polyline", "rect"}
	for _, name := range geometry {
		t.Run(name, func(t *testing.T) {
			node := &svgNode{
				name: name, namespaceURI: svgNamespaceURI,
				attrs: map[string]string{"pathLength": "10"},
			}
			if !svgPathLengthPropertyAppliesTo(node) {
				t.Fatalf("path-length must apply to SVG %s", name)
			}
			got, ok := styleProperty(node, "path-length")
			if !ok || got != "10" {
				t.Fatalf("pathLength presentation hint = (%q, %v), want (10, true)", got, ok)
			}
		})
	}

	for _, name := range []string{"svg", "g", "defs", "use", "symbol", "text", "foreignObject", "linearGradient"} {
		t.Run("reject_"+name, func(t *testing.T) {
			node := &svgNode{
				name: name, namespaceURI: svgNamespaceURI,
				attrs: map[string]string{"pathLength": "10"},
			}
			if svgPathLengthPropertyAppliesTo(node) {
				t.Fatalf("path-length unexpectedly applies to SVG %s", name)
			}
			if _, ok := styleProperty(node, "path-length"); ok {
				t.Fatalf("pathLength presentation hint unexpectedly applies to SVG %s", name)
			}
		})
	}

	nonSVG := &svgNode{
		name: "path", namespaceURI: "urn:example:not-svg",
		attrs: map[string]string{"pathLength": "10"},
	}
	if svgPathLengthPropertyAppliesTo(nonSVG) {
		t.Fatal("path-length must not apply to a path in a foreign namespace")
	}
}

// L1405: path-length calibration must reach every SVG geometry renderer,
// not only the dedicated path-element renderer.
func TestSVGPathLengthCalibrationAppliesToAllGeometryElements(t *testing.T) {
	fixtures := []struct {
		name    string
		element string
	}{
		{name: "line", element: `<line x1="5" y1="15" x2="25" y2="15"/>`},
		{name: "polyline", element: `<polyline points="5,15 25,15"/>`},
		{name: "polygon", element: `<polygon points="5,5 25,5 15,25"/>`},
		{name: "rect", element: `<rect x="5" y="5" width="20" height="10"/>`},
		{name: "circle", element: `<circle cx="15" cy="15" r="8"/>`},
		{name: "ellipse", element: `<ellipse cx="15" cy="15" rx="10" ry="6"/>`},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			render := func(pathLength string) *image.RGBA {
				t.Helper()
				attribute := ""
				if pathLength != "" {
					attribute = ` pathLength="` + pathLength + `"`
				}
				element := strings.Replace(fixture.element, "/>", attribute+` fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>`, 1)
				source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="30">` + element + `</svg>`)
				img, err := Render(source, Options{Width: 32, Height: 30})
				if err != nil {
					t.Fatalf("Render(pathLength=%q): %v", pathLength, err)
				}
				return img
			}
			baseline := render("")
			calibrated := render("1")
			different := false
			for y := 0; y < 30 && !different; y++ {
				for x := 0; x < 32; x++ {
					before := color.NRGBAModel.Convert(baseline.At(x, y)).(color.NRGBA)
					after := color.NRGBAModel.Convert(calibrated.At(x, y)).(color.NRGBA)
					if before.A != after.A {
						different = true
						break
					}
				}
			}
			if !different {
				t.Fatal("pathLength did not change the geometry's rendered dash pattern")
			}
		})
	}
}

// L1406: path-length var() values in referenced geometry must see the
// custom-property scope inherited from the referencing use host.
func TestSVGPathLengthUsesUseHostCustomPropertyFallback(t *testing.T) {
	host := &svgNode{
		name: "use", namespaceURI: svgNamespaceURI,
		attrs: map[string]string{"style": "--pl: 1px"},
	}
	target := &svgNode{
		name: "path", namespaceURI: svgNamespaceURI,
		attrs: map[string]string{"style": "path-length: var(--pl)"},
	}
	fallback := cssCustomPropertyScope{
		host: host, targetRoot: target, instanceRoot: target,
	}
	style := svgStyle{
		fontSize: 16, rootFontSize: 16, viewportDiagonal: 100,
		customPropertyFallback: []cssCustomPropertyScope{fallback},
	}
	got, ok := svgComputedPathLength(target, style)
	if !ok || math.Abs(got-1) > 1e-9 {
		t.Fatalf("host-fallback path-length = (%v, %v), want (1, true)", got, ok)
	}

	// A declaration in the referenced instance wins over the host fallback.
	target.attrs["style"] = "--pl: 2px; path-length: var(--pl)"
	got, ok = svgComputedPathLength(target, style)
	if !ok || math.Abs(got-2) > 1e-9 {
		t.Fatalf("instance-local path-length = (%v, %v), want (2, true)", got, ok)
	}
}

func TestSVGPathLengthUseHostVariableMatchesDirectGeometry(t *testing.T) {
	direct := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="30">
		<line x1="5" y1="15" x2="25" y2="15" pathLength="1"
		 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
	</svg>`)
	instance := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="30">
		<defs><line id="target" x1="5" y1="15" x2="25" y2="15"
		 style="path-length: var(--pl)" fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></defs>
		<use href="#target" style="--pl: 1px"/>
	</svg>`)
	want, err := Render(direct, Options{Width: 32, Height: 30})
	if err != nil {
		t.Fatalf("Render direct pathLength geometry: %v", err)
	}
	got, err := Render(instance, Options{Width: 32, Height: 30})
	if err != nil {
		t.Fatalf("Render use-host path-length variable: %v", err)
	}
	for y := 0; y < 30; y++ {
		for x := 0; x < 32; x++ {
			if before, after := want.RGBAAt(x, y), got.RGBAAt(x, y); before != after {
				t.Fatalf("pixel (%d,%d): use-host variable=%#v, direct pathLength=%#v", x, y, after, before)
			}
		}
	}
}

// L1408: nested use-instance custom properties resolve nearest host first,
// then outer shadow-tree ancestry and outer use hosts. Cycles use var() fallback.
func TestSVGPathLengthNestedUseHostCustomPropertyResolution(t *testing.T) {
	document := &svgNode{name: "svg", namespaceURI: svgNamespaceURI, attrs: map[string]string{"style": "--pl: 9px"}}
	outerUse := &svgNode{name: "use", namespaceURI: svgNamespaceURI, parent: document, attrs: map[string]string{"style": "--pl: 4px"}}
	outerRoot := &svgNode{name: "g", namespaceURI: svgNamespaceURI, parent: document}
	innerUse := &svgNode{name: "use", namespaceURI: svgNamespaceURI, parent: outerRoot, attrs: map[string]string{"style": "--pl: 2px"}}
	innerRoot := &svgNode{name: "g", namespaceURI: svgNamespaceURI, parent: outerRoot}
	path := &svgNode{name: "path", namespaceURI: svgNamespaceURI, parent: innerRoot, attrs: map[string]string{"style": "path-length: var(--pl)"}}
	fallbacks := []cssCustomPropertyScope{
		{host: innerUse, hostBoundary: outerRoot, targetRoot: innerRoot, instanceRoot: innerRoot},
		{host: outerUse, hostBoundary: document, targetRoot: outerRoot, instanceRoot: outerRoot},
	}
	style := svgStyle{
		fontSize: 16, rootFontSize: 16, viewportDiagonal: 100,
		customPropertyFallback: fallbacks,
	}
	assertLength := func(label string, want float64) {
		t.Helper()
		got, ok := svgComputedPathLength(path, style)
		if !ok || math.Abs(got-want) > 1e-9 {
			t.Fatalf("%s path-length = (%v, %v), want (%v, true)", label, got, ok, want)
		}
	}

	assertLength("nearest inner use host", 2)
	delete(innerUse.attrs, "style")
	assertLength("outer use host", 4)
	delete(outerUse.attrs, "style")
	assertLength("document ancestor", 9)

	// A declaration in the referenced instance wins over every host scope.
	innerRoot.attrs = map[string]string{"style": "--pl: 1px"}
	assertLength("instance-local declaration", 1)

	// A cyclic host variable is invalid; the var() fallback is used.
	innerRoot.attrs = nil
	innerUse.attrs = map[string]string{"style": "--pl: var(--cycle); --cycle: var(--pl)"}
	path.attrs["style"] = "path-length: var(--pl, 3px)"
	assertLength("cyclic variable fallback", 3)
}

func TestSVGPathLengthNestedUseHostsMatchDirectGeometry(t *testing.T) {
	render := func(source []byte) *image.RGBA {
		t.Helper()
		img, err := Render(source, Options{Width: 32, Height: 30})
		if err != nil { t.Fatalf("Render nested path-length fixture: %v", err) }
		return img
	}
	direct := func(pathLength string) []byte {
		return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="30">
			<line x1="5" y1="15" x2="25" y2="15" pathLength="` + pathLength + `"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
		</svg>`)
	}
	nested := func(innerStyle, outerStyle string) []byte {
		return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="30">
			<defs>
				<line id="target" x1="5" y1="15" x2="25" y2="15"
				 style="path-length: var(--pl, 3px)" fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
				<g id="inner"><use href="#target" style="` + innerStyle + `"/></g>
				<g id="outer"><use href="#inner" style="` + outerStyle + `"/></g>
			</defs>
			<use href="#outer" style="--pl: 6px"/>
		</svg>`)
	}
	cases := []struct {
		name string
		innerStyle string
		outerStyle string
		wantPathLength string
	}{
		{name: "nearest inner host", innerStyle: "--pl: 2px", outerStyle: "--pl: 4px", wantPathLength: "2"},
		{name: "outer host fallback", innerStyle: "", outerStyle: "--pl: 4px", wantPathLength: "4"},
		{name: "cyclic inner variable uses fallback", innerStyle: "--pl: var(--cycle); --cycle: var(--pl)", outerStyle: "--pl: 4px", wantPathLength: "3"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := render(direct(tc.wantPathLength))
			got := render(nested(tc.innerStyle, tc.outerStyle))
			for y := 0; y < 30; y++ {
				for x := 0; x < 32; x++ {
					if before, after := want.RGBAAt(x, y), got.RGBAAt(x, y); before != after {
						t.Fatalf("pixel (%d,%d): nested=%#v, direct pathLength=%#v", x, y, after, before)
					}
				}
			}
		})
	}
}

func TestSVGPathLengthNestedUseTransformMatchesDirectPath(t *testing.T) {
	const width, height = 64, 48
	transform := `matrix(1 0.25 0.5 1 4 1)`
	render := func(source []byte) *image.RGBA {
		t.Helper()
		img, err := Render(source, Options{Width: width, Height: height})
		if err != nil { t.Fatalf("Render transformed nested path-length fixture: %v", err) }
		return img
	}
	for _, vectorEffect := range []string{"none", "non-scaling-stroke"} {
		t.Run(vectorEffect, func(t *testing.T) {
			attributes := ` fill="none" stroke="black" stroke-width="2" stroke-dasharray="1 1" vector-effect="` + vectorEffect + `"`
			direct := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48">
				<path d="M 5 15 C 10 0 20 30 25 15" pathLength="4" transform="` + transform + `"` + attributes + `/>
			</svg>`)
			nested := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48">
				<defs>
					<path id="target" d="M 5 15 C 10 0 20 30 25 15" style="path-length: var(--pl, 3px)"` + attributes + `/>
					<g id="inner"><use href="#target" style="--pl: 4px" transform="` + transform + `"/></g>
					<g id="outer"><use href="#inner" style="--pl: 6px"/></g>
				</defs>
				<use href="#outer"/>
			</svg>`)
			want, got := render(direct), render(nested)
			for y := 0; y < height; y++ {
				for x := 0; x < width; x++ {
					if before, after := want.RGBAAt(x, y), got.RGBAAt(x, y); before != after {
						t.Fatalf("pixel (%d,%d): nested=%#v, direct=%#v", x, y, after, before)
					}
				}
			}
		})
	}
}

func TestSVGPathLengthUsesAggregateSubpathDistance(t *testing.T) {
	cases := []struct {
		name string
		data string
		pathLength string
	}{
		{name: "multiple drawable subpaths", data: "M 5 8 H 15 M 5 20 H 15", pathLength: "2"},
		{name: "moveto-only subpath adds no distance", data: "M 5 8 M 20 8 H 30", pathLength: "1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			render := func(dash string) *image.RGBA {
				t.Helper()
				source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="28">
					<path d="` + tc.data + `" pathLength="` + tc.pathLength + `"
					 fill="none" stroke="black" stroke-width="2" stroke-dasharray="` + dash + `"/>
				</svg>`)
				img, err := Render(source, Options{Width: 36, Height: 28})
				if err != nil { t.Fatalf("Render(dasharray=%q): %v", dash, err) }
				return img
			}
			want, got := render("none"), render("1 1")
			for y := 0; y < 28; y++ {
				for x := 0; x < 36; x++ {
					if before, after := want.RGBAAt(x, y), got.RGBAAt(x, y); before != after {
						t.Fatalf("pixel (%d,%d): dashed=%#v, solid=%#v; pathLength must scale from aggregate drawable distance", x, y, after, before)
					}
				}
			}
		})
	}
}


 
// L1440: the closing edge contributes to pathLength calibration. A square
// has four ten-unit edges; pathLength=4 therefore makes each dash unit ten.
func TestSVGPathLengthClosedSubpathIncludesClosingSegment(t *testing.T) {
	render := func(calibration, dashArray string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="36">
			<path d="M8 8 H18 V18 H8 Z" ` + calibration + `
				fill="none" stroke="black" stroke-width="2" stroke-linecap="butt"
				stroke-linejoin="miter" stroke-dasharray="` + dashArray + `"/>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 36})
		if err != nil { t.Fatalf("Render closed path calibration=%q dasharray=%q: %v", calibration, dashArray, err) }
		return img
	}
	calibrated := render(`pathLength="4"`, "1 1")
	explicit := render("", "10 10")
	if !bytes.Equal(calibrated.Pix, explicit.Pix) {
		t.Fatal("closed-path pathLength calibration differs from explicit perimeter-derived dash lengths")
	}
}


 
// L1441: pathLength uses the aggregate closed-plus-open geometry, while
// stroke dash phase restarts for the open subpath after the closed contour.
func TestSVGPathLengthDashOffsetRestartsAfterClosedSubpath(t *testing.T) {
	render := func(paths string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="32">` + paths + `</svg>`)
		img, err := Render(source, Options{Width: 40, Height: 32})
		if err != nil { t.Fatalf("Render closed/open path dash fixture: %v", err) }
		return img
	}
	const common = `fill="none" stroke="black" stroke-width="2" stroke-linecap="butt" stroke-linejoin="miter"`
	calibrated := render(`<path d="M8 8 H18 V18 H8 Z M22 8 H32" pathLength="5"
		stroke-dasharray="1 1" stroke-dashoffset="0.5" ` + common + `/>`)
	// The closed contour has perimeter 40 and the open subpath has length 10:
	// total actual length 50 / author length 5 = ten user units per dash unit.
	// Splitting into two elements makes the per-subpath phase restart explicit.
	explicit := render(`<path d="M8 8 H18 V18 H8 Z" stroke-dasharray="10 10"
		stroke-dashoffset="5" ` + common + `/>
		<path d="M22 8 H32" stroke-dasharray="10 10"
		stroke-dashoffset="5" ` + common + `/>`)
	if !bytes.Equal(calibrated.Pix, explicit.Pix) {
		t.Fatal("pathLength dash calibration leaked phase across a closed-to-open subpath boundary")
	}
}

func TestSVGPathLengthEllipseSamplingUsesTighterTolerance(t *testing.T) {
	transform := matrix{a: 2, d: 1}
	const tolerance = 0.01
	coarse := adaptiveEllipseSegments(80, 40, transform)
	fine := adaptiveEllipseSegmentsWithTolerance(80, 40, transform, tolerance)
	if fine <= coarse {
		t.Fatalf("pathLength ellipse segments = %d, want more than raster segments %d", fine, coarse)
	}
	transformedRadius := 160.0
	sagitta := transformedRadius * (1 - math.Cos(math.Pi/float64(fine)))
	if sagitta > tolerance+1e-9 {
		t.Fatalf("pathLength ellipse sagitta = %g, want <= %g output pixels", sagitta, tolerance)
	}
	if got := adaptiveEllipseSegmentsWithTolerance(80, 40, transform, 0.25); got != coarse {
		t.Fatalf("default ellipse sampling = %d, want existing raster count %d", got, coarse)
	}
}

func TestSVGPathLengthEllipseSamplingHonorsSegmentBudget(t *testing.T) {
	for _, radius := range []float64{1e6, 1e100, 1e300} {
		got := adaptiveEllipseSegmentsWithTolerance(radius, radius, identity(), 0.01)
		if got != 4096 {
			t.Fatalf("ellipse radius %g produced %d segments, want bounded maximum 4096", radius, got)
		}
	}
	if got := adaptiveEllipseSegmentsWithTolerance(100, 80, identity(), 0.01); got > 4096 || got < 12 {
		t.Fatalf("ordinary ellipse segment count = %d, want [12,4096]", got)
	}
}

func TestSVGPathLengthEllipseSamplingReportsCapApproximationLimit(t *testing.T) {
	const radius, tolerance = 1e6, 0.01
	segments := adaptiveEllipseSegmentsWithTolerance(radius, radius, identity(), tolerance)
	if segments != 4096 {
		t.Fatalf("ellipse segments = %d, want capped maximum 4096", segments)
	}
	sagitta := radius * (1 - math.Cos(math.Pi/float64(segments)))
	if sagitta <= tolerance {
		t.Fatalf("capped ellipse sagitta = %g, want to expose that tolerance %g cannot be met at the cap", sagitta, tolerance)
	}
}

func TestSVGPathLengthEllipseSamplingHandlesAffineExtremes(t *testing.T) {
	matrices := []struct {
		name string
		value matrix
	}{
		{name: "singular", value: matrix{}},
		{name: "reflected", value: matrix{a: -1, d: 1}},
		{name: "near singular", value: matrix{a: 1, d: 1e-12}},
		{name: "strong shear", value: matrix{a: 1, c: 1e6, d: 1}},
	}
	for _, tc := range matrices {
		t.Run(tc.name, func(t *testing.T) {
			got := adaptiveEllipseSegmentsWithTolerance(80, 40, tc.value, 0.01)
			if got < 12 || got > 4096 {
				t.Fatalf("ellipse segment count = %d, want bounded range [12,4096]", got)
			}
		})
	}
}

func TestSVGGeometrySamplingToleranceRequiresValidPathLength(t *testing.T) {
	cases := []struct {
		name string
		attrs map[string]string
		want float64
	}{
		{name: "missing path-length", attrs: nil, want: 0.25},
		{name: "valid path-length", attrs: map[string]string{"path-length": "12"}, want: 0.01},
		{name: "invalid path-length", attrs: map[string]string{"path-length": "not-a-length"}, want: 0.25},
		{name: "unresolved variable", attrs: map[string]string{"path-length": "var(--missing)"}, want: 0.25},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: tc.attrs}
			if got := svgGeometrySamplingTolerance(n, svgStyle{}); got != tc.want {
				t.Fatalf("geometry sampling tolerance = %g, want %g", got, tc.want)
			}
		})
	}
}


func TestSVGGeometrySamplingToleranceUsesComputedPathLengthCascade(t *testing.T) {
	cases := []struct {
		name string
		attrs map[string]string
		wantLength float64
		wantValid bool
		wantTolerance float64
	}{
		{name: "presentation attribute", attrs: map[string]string{"pathLength": "12"}, wantLength: 12, wantValid: true, wantTolerance: 0.01},
		{name: "inline CSS overrides presentation attribute", attrs: map[string]string{"pathLength": "12", "style": "path-length: 24"}, wantLength: 24, wantValid: true, wantTolerance: 0.01},
		{name: "custom property value", attrs: map[string]string{"style": "--sample-length: 36; path-length: var(--sample-length)"}, wantLength: 36, wantValid: true, wantTolerance: 0.01},
		{name: "zero is a valid computed length", attrs: map[string]string{"pathLength": "0"}, wantLength: 0, wantValid: true, wantTolerance: 0.01},
		{name: "negative CSS value is invalid", attrs: map[string]string{"style": "path-length: -1"}, wantTolerance: 0.25},
		{name: "percentage CSS value is invalid", attrs: map[string]string{"style": "path-length: 10%"}, wantTolerance: 0.25},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n := &svgNode{name: "rect", namespaceURI: svgNamespaceURI, attrs: tc.attrs}
			style := styleFor(n, svgStyle{})
			gotLength, gotValid := svgComputedPathLength(n, style)
			if gotValid != tc.wantValid || gotValid && gotLength != tc.wantLength {
				t.Fatalf("computed path-length = (%g, %v), want (%g, %v)", gotLength, gotValid, tc.wantLength, tc.wantValid)
			}
			if got := svgGeometrySamplingTolerance(n, style); got != tc.wantTolerance {
				t.Fatalf("geometry sampling tolerance = %g, want %g", got, tc.wantTolerance)
			}
		})
	}
}





func TestSVGPathLengthStylesheetCascadePrecedence(t *testing.T) {
	render := func(css, pathLength, inline string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>` + css + `</style>
			<path id="target" d="M2 6 H34" pathLength="` + pathLength + `" style="` + inline + `"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render path-length fixture: %v", err) }
		return img
	}
	assertSame := func(name string, got, want *image.RGBA) {
		t.Helper()
		for y := 0; y < 12; y++ {
			for x := 0; x < 36; x++ {
				if a, b := got.RGBAAt(x, y), want.RGBAAt(x, y); a != b {
					t.Fatalf("%s differs at (%d,%d): got %#v want %#v", name, x, y, a, b)
				}
			}
		}
	}

	t.Run("stylesheet overrides presentation hint", func(t *testing.T) {
		assertSame("stylesheet over presentation hint", render(`path { path-length: 5px; }`, "10", ""),
			render("", "5", ""))
	})
	t.Run("higher specificity stylesheet wins", func(t *testing.T) {
		got := render(`path { path-length: 5px; } #target { path-length: 3px; }`, "10", "")
		want := render("", "3", "")
		assertSame("ID selector over type selector", got, want)
	})
	t.Run("inline declaration wins over normal stylesheet", func(t *testing.T) {
		got := render(`path { path-length: 5px; }`, "10", "path-length: 3px")
		want := render("", "3", "")
		assertSame("inline over stylesheet", got, want)
	})
	t.Run("invalid stylesheet declaration is discarded before cascade", func(t *testing.T) {
		got := render(`path { path-length: 5; }`, "10", "")
		want := render("", "10", "")
		assertSame("invalid unitless stylesheet value", got, want)
	})
	t.Run("invalid inline declaration leaves stylesheet candidate eligible", func(t *testing.T) {
		got := render(`path { path-length: 5px; }`, "10", "path-length: 5")
		want := render("", "5", "")
		assertSame("invalid inline falls back to stylesheet", got, want)
	})
}







func TestSVGPathLengthInvalidAtComputedValueDoesNotUseVarFallbackOrPresentationHint(t *testing.T) {
	render := func(attributes, style string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<path d="M2 6 H34" ` + attributes + ` style="` + style + `"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render invalid-at-computed-value fixture: %v", err) }
		return img
	}
	assertSame := func(name string, got, want *image.RGBA) {
		t.Helper()
		for y := 0; y < 12; y++ {
			for x := 0; x < 36; x++ {
				if a, b := got.RGBAAt(x, y), want.RGBAAt(x, y); a != b {
					t.Fatalf("%s differs at (%d,%d): got %#v want %#v", name, x, y, a, b)
				}
			}
		}
	}
	// The custom property exists, so var() fallback is not selected. Its
	// substituted unitless value is invalid for path-length at computed-value
	// time; the non-inherited property therefore computes to its initial none.
	want := render("", "")
	assertSame("invalid substituted value ignores var fallback and presentation hint",
		render("pathLength=\"10\"", "--pl: 5; path-length: var(--pl, 3px)"), want)
}

func TestSVGPathLengthCustomPropertyCSSWideKeywords(t *testing.T) {
	render := func(parentStyle, childStyle string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<g style="` + parentStyle + `">
				<path d="M2 6 H34" pathLength="10" style="` + childStyle + `"
				 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
			</g>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render custom-property keyword fixture: %v", err) }
		return img
	}
	direct := func(pathLength string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<path d="M2 6 H34" pathLength="` + pathLength + `"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render direct keyword baseline: %v", err) }
		return img
	}
	assertSame := func(name string, got, want *image.RGBA) {
		t.Helper()
		for y := 0; y < 12; y++ {
			for x := 0; x < 36; x++ {
				if a, b := got.RGBAAt(x, y), want.RGBAAt(x, y); a != b {
					t.Fatalf("%s differs at (%d,%d): got %#v want %#v", name, x, y, a, b)
				}
			}
		}
	}

	t.Run("inherit resolves from parent custom property", func(t *testing.T) {
		assertSame("inherit", render("--pl: 5px", "--pl: inherit; path-length: var(--pl)"), direct("5"))
	})
	t.Run("unset inherits custom property", func(t *testing.T) {
		assertSame("unset", render("--pl: 5px", "--pl: unset; path-length: var(--pl)"), direct("5"))
	})
	t.Run("initial makes custom property invalid and uses var fallback", func(t *testing.T) {
		assertSame("initial", render("--pl: 5px", "--pl: initial; path-length: var(--pl, 3px)"), direct("3"))
	})
	t.Run("revert inherits parent computed custom property", func(t *testing.T) {
		assertSame("revert", render("--pl: 5px", "--pl: revert; path-length: var(--pl, 3px)"), direct("5"))
	})
	t.Run("revert-layer reveals lower unlayered declaration", func(t *testing.T) {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>
				@layer base { g { --pl: 5px; } }
				@layer override { g { --pl: revert-layer; } }
			</style>
			<g><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		got, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render revert-layer fixture: %v", err) }
		want := direct("5")
		assertSame("revert-layer lower layer", got, want)
	})

	t.Run("important revert-layer reveals next important layer in reverse order", func(t *testing.T) {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>
				@layer base, override;
				@layer base { g { --pl: revert-layer !important; } }
				@layer override { g { --pl: 5px !important; } }
			</style>
			<g><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		got, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render important revert-layer fixture: %v", err) }
		assertSame("important revert-layer reverse order", got, direct("5"))
	})


	t.Run("nested parent layer rollback reveals last nested sublayer", func(t *testing.T) {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>
				@layer framework {
					@layer base { g { --pl: 5px; } }
					@layer theme { g { --pl: 7px; } }
					g { --pl: revert-layer; }
				}
			</style>
			<g><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		got, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render nested layer rollback fixture: %v", err) }
		assertSame("nested parent layer rollback", got, direct("7"))
	})
	t.Run("anonymous layer rollback reveals preceding anonymous layer", func(t *testing.T) {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>
				@layer { g { --pl: 5px; } }
				@layer { g { --pl: revert-layer; } }
			</style>
			<g><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		got, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render anonymous layer rollback fixture: %v", err) }
		assertSame("anonymous layer rollback", got, direct("5"))
	})


	t.Run("repeated named layer across style elements remains one layer", func(t *testing.T) {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>@layer foundation;</style>
			<style>@layer foundation { g { --pl: 5px; } }</style>
			<style>@layer foundation { g { --pl: 7px; } }</style>
			<g><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		got, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render repeated named layer fixture: %v", err) }
		assertSame("repeated named layer", got, direct("7"))
	})
	t.Run("layer order statement before later style element rules controls precedence", func(t *testing.T) {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>@layer foundation, theme;</style>
			<style>@layer theme { g { --pl: 7px; } }</style>
			<style>@layer foundation { g { --pl: 5px; } }</style>
			<g><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		got, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render cross-style layer order fixture: %v", err) }
		assertSame("cross-style layer order", got, direct("7"))
	})
	t.Run("important earlier layer beats later important and unlayered normal", func(t *testing.T) {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>
				@layer foundation, theme;
				@layer foundation { g { --pl: 5px !important; } }
				@layer theme { g { --pl: 7px !important; } }
			</style>
			<style>g { --pl: 9px; }</style>
			<g><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		got, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render mixed importance layer fixture: %v", err) }
		assertSame("important earlier layer", got, direct("5"))
	})


	t.Run("nested layer order statement governs declarations across style elements", func(t *testing.T) {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>@layer framework { @layer base, theme; }</style>
			<style>@layer framework.theme { g { --pl: 7px; } }</style>
			<style>@layer framework.base { g { --pl: 5px; } }</style>
			<g><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		got, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render nested layer order fixture: %v", err) }
		assertSame("nested layer order", got, direct("7"))
	})
	t.Run("nested important revert-layer exposes next important sublayer", func(t *testing.T) {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>
				@layer framework {
					@layer theme, base;
					@layer theme { g { --pl: revert-layer !important; } }
				}
			</style>
			<style>@layer framework.base { g { --pl: 5px !important; } }</style>
			<g><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		got, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render nested important rollback fixture: %v", err) }
		assertSame("nested important revert-layer", got, direct("5"))
	})


	t.Run("dotted and nested block paths share nested layer identity", func(t *testing.T) {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>@layer framework.theme { g { --pl: 5px; } }</style>
			<style>@layer framework { @layer theme { g { --pl: 7px; } } }</style>
			<g><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		got, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render nested layer identity fixture: %v", err) }
		assertSame("dotted and nested layer identity", got, direct("7"))
	})
	t.Run("layer precedence is resolved before selector specificity", func(t *testing.T) {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>
				@layer foundation { #target { --pl: 5px; } }
				@layer theme { g { --pl: 7px; } }
			</style>
			<g id="target"><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		got, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render layer specificity fixture: %v", err) }
		assertSame("later layer beats higher specificity", got, direct("7"))
	})
	t.Run("specificity decides within the same layer before source order", func(t *testing.T) {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>
				@layer foundation {
					#target { --pl: 5px; }
					g { --pl: 7px; }
				}
			</style>
			<g id="target"><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		got, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render same-layer specificity fixture: %v", err) }
		assertSame("same-layer specificity", got, direct("5"))
	})

}

func TestSVGPathLengthInheritedCustomProperties(t *testing.T) {
	render := func(parentStyle, stylesheet, pathStyle string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>` + stylesheet + `</style>
			<g style="` + parentStyle + `">
				<path id="target" d="M2 6 H34" style="` + pathStyle + `"
				 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
			</g>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render inherited custom-property fixture: %v", err) }
		return img
	}
	direct := func(pathLength string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<path d="M2 6 H34" pathLength="` + pathLength + `"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render direct pathLength baseline: %v", err) }
		return img
	}
	assertSame := func(name string, got, want *image.RGBA) {
		t.Helper()
		for y := 0; y < 12; y++ {
			for x := 0; x < 36; x++ {
				if a, b := got.RGBAAt(x, y), want.RGBAAt(x, y); a != b {
					t.Fatalf("%s differs at (%d,%d): got %#v want %#v", name, x, y, a, b)
				}
			}
		}
	}

	t.Run("inline ancestor custom property inherits", func(t *testing.T) {
		assertSame("ancestor custom property", render("--pl: 5px", "", "path-length: var(--pl)"), direct("5"))
	})
	t.Run("stylesheet ancestor custom property inherits", func(t *testing.T) {
		assertSame("stylesheet inherited custom property", render("", `g { --pl: 5px; }`, "path-length: var(--pl)"), direct("5"))
	})
	t.Run("var fallback supplies missing inherited property", func(t *testing.T) {
		assertSame("var fallback", render("", "", "path-length: var(--missing, 5px)"), direct("5"))
	})
	t.Run("local cyclic custom property uses var fallback", func(t *testing.T) {
		assertSame("cyclic var fallback", render("--pl: var(--cycle); --cycle: var(--pl)", "", "path-length: var(--pl, 5px)"), direct("5"))
	})
	t.Run("local custom property overrides inherited value", func(t *testing.T) {
		assertSame("local custom property", render("--pl: 9px", "", "--pl: 3px; path-length: var(--pl)"), direct("3"))
	})
}

func TestSVGComputedPathLengthCSSWideKeywords(t *testing.T) {
	t.Run("initial and unset use initial none", func(t *testing.T) {
		for _, keyword := range []string{"initial", "unset"} {
			t.Run(keyword, func(t *testing.T) {
				n := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"style": "path-length: " + keyword}}
				style := styleFor(n, svgStyle{})
				if got, ok := svgComputedPathLength(n, style); ok {
					t.Fatalf("computed path-length = %g, want initial none", got)
				}
			})
		}
	})
	t.Run("revert keywords expose no modeled lower origin or layer", func(t *testing.T) {
		for _, keyword := range []string{"revert", "revert-layer"} {
			t.Run(keyword, func(t *testing.T) {
				n := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"style": "path-length: " + keyword}}
				style := styleFor(n, svgStyle{})
				if got, ok := svgComputedPathLength(n, style); ok {
					t.Fatalf("computed path-length = %g, want no value after %s", got, keyword)
				}
			})
		}
	})
	t.Run("explicit inherit reads parent computed value", func(t *testing.T) {
		parent := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"pathLength": "42"}}
		child := &svgNode{name: "path", namespaceURI: svgNamespaceURI, parent: parent, attrs: map[string]string{"style": "path-length: inherit"}}
		parentStyle := styleFor(parent, svgStyle{})
		childStyle := styleFor(child, parentStyle)
		got, ok := svgComputedPathLength(child, childStyle)
		if !ok || got != 42 {
			t.Fatalf("inherited computed path-length = (%g, %v), want (42, true)", got, ok)
		}
	})
	t.Run("property remains non-inherited by default", func(t *testing.T) {
		parent := &svgNode{name: "path", namespaceURI: svgNamespaceURI, attrs: map[string]string{"pathLength": "42"}}
		child := &svgNode{name: "path", namespaceURI: svgNamespaceURI, parent: parent}
		parentStyle := styleFor(parent, svgStyle{})
		childStyle := styleFor(child, parentStyle)
		if got, ok := svgComputedPathLength(child, childStyle); ok {
			t.Fatalf("child inherited path-length = %g, want initial none", got)
		}
	})
}


// SVG CSS Syntax: an escaped dot belongs to one identifier segment, while
// an unescaped dot separates nested layer names. These identities must remain
// distinct when layer order and revert-layer are evaluated.
func TestSVGPathLengthEscapedLayerNameIdentity(t *testing.T) {
	render := func(styles string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>` + styles + `</style>
			<g><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render escaped layer fixture: %v", err) }
		return img
	}
	direct := func(pathLength string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<path d="M2 6 H34" pathLength="` + pathLength + `"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render direct pathLength baseline: %v", err) }
		return img
	}
	assertSame := func(name string, got, want *image.RGBA) {
		t.Helper()
		for y := 0; y < 12; y++ {
			for x := 0; x < 36; x++ {
				if a, b := got.RGBAAt(x, y), want.RGBAAt(x, y); a != b {
					t.Fatalf("%s differs at (%d,%d): got %#v want %#v", name, x, y, a, b)
				}
			}
		}
	}
	cases := []struct {
		name, styles, want string
	}{
		{
			name: "normal escaped identifier before nested layer",
			styles: `@layer framework\.theme { g { --pl: 5px; } }
				@layer framework { @layer theme { g { --pl: 7px; } } }`,
			want: "7",
		},
		{
			name: "normal nested layer before escaped identifier",
			styles: `@layer framework { @layer theme { g { --pl: 7px; } } }
				@layer framework\.theme { g { --pl: 5px; } }`,
			want: "5",
		},
		{
			name: "important earlier escaped identifier wins reverse order",
			styles: `@layer framework\.theme { g { --pl: 5px !important; } }
				@layer framework { @layer theme { g { --pl: 7px !important; } } }`,
			want: "5",
		},
		{
			name: "important earlier nested layer wins reverse order",
			styles: `@layer framework { @layer theme { g { --pl: 7px !important; } } }
				@layer framework\.theme { g { --pl: 5px !important; } }`,
			want: "7",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertSame(tc.name, render(tc.styles), direct(tc.want))
		})
	}
}


// Reopening a named nested layer from a later style element must retain the
// original layer identity. revert-layer removes every candidate in that layer,
// including candidates from earlier style elements, before choosing the next
// eligible layer in normal or important cascade order.
func TestSVGPathLengthReopenedNestedLayerRollback(t *testing.T) {
	render := func(styles string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>@layer framework { @layer base, theme; }</style>
			` + styles + `
			<g id="target"><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render reopened nested layer fixture: %v", err) }
		return img
	}
	direct := func(pathLength string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<path d="M2 6 H34" pathLength="` + pathLength + `"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render direct pathLength baseline: %v", err) }
		return img
	}
	assertSame := func(name string, got, want *image.RGBA) {
		t.Helper()
		for y := 0; y < 12; y++ {
			for x := 0; x < 36; x++ {
				if a, b := got.RGBAAt(x, y), want.RGBAAt(x, y); a != b {
					t.Fatalf("%s differs at (%d,%d): got %#v want %#v", name, x, y, a, b)
				}
			}
		}
	}
	t.Run("normal rollback removes earlier declarations from reopened layer", func(t *testing.T) {
		styles := `<style>@layer framework.base { g { --pl: 7px; } }</style>
			<style>@layer framework.theme { g { --pl: 5px; } }</style>
			<style>@layer framework.theme { g { --pl: revert-layer; } }</style>`
		assertSame("normal reopened layer rollback", render(styles), direct("7"))
	})
	t.Run("important rollback exposes next layer in reversed order", func(t *testing.T) {
		styles := `<style>@layer framework.theme { g { --pl: 5px !important; } }</style>
			<style>@layer framework.base { g { --pl: revert-layer !important; } }</style>`
		assertSame("important reopened layer rollback", render(styles), direct("5"))
	})
	t.Run("specificity selects rollback before same-layer source order", func(t *testing.T) {
		styles := `<style>@layer framework.base { g { --pl: 7px; } }</style>
			<style>@layer framework.theme {
				g { --pl: 5px; }
				#target { --pl: revert-layer; }
			}</style>`
		assertSame("same-layer specificity rollback", render(styles), direct("7"))
	})
}


func TestSVGPathLengthInvalidCSSDeclarationsAreDiscardedBeforeCascade(t *testing.T) {
	render := func(styles, inline string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>` + styles + `</style>
			<path id="target" d="M2 6 H34" style="` + inline + `"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render invalid path-length declaration fixture: %v", err) }
		return img
	}
	direct := func(pathLength string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<path d="M2 6 H34" pathLength="` + pathLength + `"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render direct pathLength baseline: %v", err) }
		return img
	}
	assertSame := func(name string, got, want *image.RGBA) {
		t.Helper()
		for y := 0; y < 12; y++ {
			for x := 0; x < 36; x++ {
				if a, b := got.RGBAAt(x, y), want.RGBAAt(x, y); a != b {
					t.Fatalf("%s differs at (%d,%d): got %#v want %#v", name, x, y, a, b)
				}
			}
		}
	}
	t.Run("invalid more-specific stylesheet declaration preserves lower rule", func(t *testing.T) {
		styles := `path { path-length: 5px; }
			#target { path-length: 10%; }`
		assertSame("invalid stylesheet candidate", render(styles, ""), direct("5"))
	})
	t.Run("invalid later stylesheet declaration preserves earlier declaration", func(t *testing.T) {
		styles := `#target { path-length: 5px; path-length: -1px; }`
		assertSame("invalid later stylesheet declaration", render(styles, ""), direct("5"))
	})
	t.Run("invalid later important stylesheet declaration preserves earlier important declaration", func(t *testing.T) {
		styles := `#target { path-length: 5px !important; path-length: 10% !important; }`
		assertSame("invalid later important declaration", render(styles, ""), direct("5"))
	})
	t.Run("invalid later inline declaration preserves earlier inline declaration", func(t *testing.T) {
		assertSame("invalid later inline declaration", render("", "path-length: 5px; path-length: 10%"), direct("5"))
	})
	t.Run("invalid inline declaration leaves stylesheet candidate eligible", func(t *testing.T) {
		assertSame("invalid inline declaration", render(`#target { path-length: 7px; }`, "path-length: -1px"), direct("7"))
	})
}


func TestSVGPathLengthCSSValueGrammarBoundaries(t *testing.T) {
	cases := []struct {
		value string
		valid bool
	}{
		{"none", true},
		{"inherit", true},
		{"initial", true},
		{"unset", true},
		{"revert", true},
		{"revert-layer", true},
		{"0", true},
		{"+0", true},
		{"-0", true},
		{"0e0", true},
		{"1", false},
		{"1e2", false},
		{"-1", false},
		{"0px", true},
		{"-0px", true},
		{"+0px", true},
		{"1px", true},
		{"1e2px", true},
		{"1.25e-2px", true},
		{"-1px", false},
		{"-1e2px", false},
		{"10%", false},
		{"1em", true},
		{"1rem", true},
		{"1in", true},
		{"1pt", true},
		{"1vw", false},
		{"1deg", false},
		{"1s", false},
		{"NaNpx", false},
		{"Infpx", false},
		{"1e999px", false},
		{"calc(2px + 3px)", true},
		{"calc(2px - 3px)", false},
		{"calc(-0px)", true},
		{"min(2px, 3px)", true},
		{"max(2px, 3px)", true},
		{"clamp(1px, 2px, 3px)", true},
		{"calc(2px + 3)", false},
		{"calc(2%)", false},
		{"var(--author-length)", true},
		{"calc(var(--author-length) + 1px)", true},
	}
	for _, tc := range cases {
		t.Run(tc.value, func(t *testing.T) {
			if got := validSVGPathLengthCSSValue(tc.value); got != tc.valid {
				t.Fatalf("validSVGPathLengthCSSValue(%q) = %v, want %v", tc.value, got, tc.valid)
			}
		})
	}
}


func TestSVGPathLengthCSSWideKeywordsOverridePresentationAttribute(t *testing.T) {
	render := func(style, pathLength string) *image.RGBA {
		t.Helper()
		attribute := ""
		if pathLength != "" { attribute = ` pathLength="` + pathLength + `"` }
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<path d="M2 6 H34"` + attribute + ` style="` + style + `"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render path-length CSS-wide keyword fixture: %v", err) }
		return img
	}
	assertSame := func(name string, got, want *image.RGBA) {
		t.Helper()
		for y := 0; y < 12; y++ {
			for x := 0; x < 36; x++ {
				if a, b := got.RGBAAt(x, y), want.RGBAAt(x, y); a != b {
					t.Fatalf("%s differs at (%d,%d): got %#v want %#v", name, x, y, a, b)
				}
			}
		}
	}
	withoutAuthorLength := render("", "")
	for _, keyword := range []string{"none", "initial", "unset", "revert"} {
		t.Run(keyword, func(t *testing.T) {
			assertSame(keyword+" suppresses presentation hint", render("path-length: "+keyword, "5"), withoutAuthorLength)
		})
	}
	t.Run("inline revert-layer exposes presentation hint", func(t *testing.T) {
		assertSame("revert-layer restores presentation hint", render("path-length: revert-layer", "5"), render("", "5"))
	})
}


// L1430: CSS path-length zero must use the same infinite distance calibration
// as the mapped pathLength presentation attribute on every supported geometry.
func TestSVGPathLengthCSSZeroCalibrationAcrossGeometry(t *testing.T) {
	fixtures := []struct {
		name, element string
	}{
		{name: "line", element: `<line x1="5" y1="15" x2="25" y2="15"/>`},
		{name: "polyline", element: `<polyline points="5,15 25,15"/>`},
		{name: "polygon", element: `<polygon points="5,5 25,5 15,25"/>`},
		{name: "rect", element: `<rect x="5" y="5" width="20" height="10"/>`},
		{name: "circle", element: `<circle cx="15" cy="15" r="8"/>`},
		{name: "ellipse", element: `<ellipse cx="15" cy="15" rx="10" ry="6"/>`},
		{name: "path", element: `<path d="M5 15 H25"/>`},
	}
	render := func(t *testing.T, element, calibration string) *image.RGBA {
		t.Helper()
		svg := strings.Replace(element, "/>", calibration+` fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2" stroke-linecap="round"/>`, 1)
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="30">` + svg + `</svg>`)
		img, err := Render(source, Options{Width: 32, Height: 30})
		if err != nil {
			t.Fatalf("Render %s with %s: %v", element, calibration, err)
		}
		return img
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			attribute := render(t, fixture.element, `pathLength="0"`)
			css := render(t, fixture.element, `style="path-length: 0px"`)
			for y := 0; y < 30; y++ {
				for x := 0; x < 32; x++ {
					got := color.NRGBAModel.Convert(css.At(x, y)).(color.NRGBA)
					want := color.NRGBAModel.Convert(attribute.At(x, y)).(color.NRGBA)
					if got != want {
						t.Fatalf("CSS zero calibration differs from presentation attribute at (%d,%d): got %#v want %#v", x, y, got, want)
					}
				}
			}
		})
	}
}


// L1431: CSS path-length and the pathLength presentation mapping must produce
// identical mixed absolute/percentage dash patterns on every geometry host.
func TestSVGPathLengthMixedDashComponentsAcrossGeometry(t *testing.T) {
	fixtures := []struct {
		name, element string
	}{
		{name: "path", element: `<path d="M5 15 H27"/>`},
		{name: "rect", element: `<rect x="5" y="5" width="22" height="20"/>`},
		{name: "circle", element: `<circle cx="16" cy="15" r="10"/>`},
		{name: "ellipse", element: `<ellipse cx="16" cy="15" rx="11" ry="8"/>`},
		{name: "line", element: `<line x1="5" y1="15" x2="27" y2="15"/>`},
		{name: "polyline", element: `<polyline points="5,15 12,5 20,24 27,15"/>`},
		{name: "polygon", element: `<polygon points="5,5 27,5 27,24 5,24"/>`},
	}
	render := func(t *testing.T, element, calibration string) *image.RGBA {
		t.Helper()
		element = strings.Replace(element, "/>", calibration+` fill="none" stroke="black" stroke-width="2"
			stroke-dasharray="calc(10% + 2px) 10% 3px"
			stroke-dashoffset="calc(5% + 1px)"/>`, 1)
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="34" height="30">` + element + `</svg>`)
		img, err := Render(source, Options{Width: 34, Height: 30})
		if err != nil {
			t.Fatalf("Render %s with %s: %v", element, calibration, err)
		}
		return img
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			fromAttribute := render(t, fixture.element, `pathLength="1"`)
			fromCSS := render(t, fixture.element, `style="path-length: 1px"`)
			for y := 0; y < 30; y++ {
				for x := 0; x < 34; x++ {
					got := color.NRGBAModel.Convert(fromCSS.At(x, y)).(color.NRGBA)
					want := color.NRGBAModel.Convert(fromAttribute.At(x, y)).(color.NRGBA)
					if got != want {
						t.Fatalf("CSS path-length differs from presentation mapping at (%d,%d): got %#v want %#v", x, y, got, want)
					}
				}
			}
		})
	}
}


// L1432: odd dash lists are repeated before pathLength calibration, and
// negative dashoffset phase must be identical for CSS and XML presentation
// forms on every supported geometry host.
func TestSVGPathLengthOddDashNegativeOffsetAcrossGeometry(t *testing.T) {
	fixtures := []struct {
		name, element string
	}{
		{name: "path", element: `<path d="M5 15 H27"/>`},
		{name: "rect", element: `<rect x="5" y="5" width="22" height="20"/>`},
		{name: "circle", element: `<circle cx="16" cy="15" r="10"/>`},
		{name: "ellipse", element: `<ellipse cx="16" cy="15" rx="11" ry="8"/>`},
		{name: "line", element: `<line x1="5" y1="15" x2="27" y2="15"/>`},
		{name: "polyline", element: `<polyline points="5,15 12,5 20,24 27,15"/>`},
		{name: "polygon", element: `<polygon points="5,5 27,5 27,24 5,24"/>`},
	}
	render := func(t *testing.T, element, calibration string) *image.RGBA {
		t.Helper()
		element = strings.Replace(element, "/>", calibration+` fill="none" stroke="black" stroke-width="2"
			stroke-dasharray="2 1 3" stroke-dashoffset="-2"/>`, 1)
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="34" height="30">` + element + `</svg>`)
		img, err := Render(source, Options{Width: 34, Height: 30})
		if err != nil {
			t.Fatalf("Render %s with %s: %v", element, calibration, err)
		}
		return img
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			fromAttribute := render(t, fixture.element, `pathLength="1"`)
			fromCSS := render(t, fixture.element, `style="path-length: 1px"`)
			for y := 0; y < 30; y++ {
				for x := 0; x < 34; x++ {
					got := color.NRGBAModel.Convert(fromCSS.At(x, y)).(color.NRGBA)
					want := color.NRGBAModel.Convert(fromAttribute.At(x, y)).(color.NRGBA)
					if got != want {
						t.Fatalf("CSS path-length differs from presentation mapping at (%d,%d): got %#v want %#v", x, y, got, want)
					}
				}
			}
		})
	}
}


// L1433: zero-length dash cap events survive pathLength=0 calibration and
// use the same CSS-property and presentation-attribute mapping on all hosts.
func TestSVGPathLengthZeroDashCapsAcrossGeometry(t *testing.T) {
	fixtures := []struct {
		name, element string
	}{
		{name: "path", element: `<path d="M5 15 H27"/>`},
		{name: "rect", element: `<rect x="5" y="5" width="22" height="20"/>`},
		{name: "circle", element: `<circle cx="16" cy="15" r="10"/>`},
		{name: "ellipse", element: `<ellipse cx="16" cy="15" rx="11" ry="8"/>`},
		{name: "line", element: `<line x1="5" y1="15" x2="27" y2="15"/>`},
		{name: "polyline", element: `<polyline points="5,15 12,5 20,24 27,15"/>`},
		{name: "polygon", element: `<polygon points="5,5 27,5 27,24 5,24"/>`},
	}
	render := func(t *testing.T, element, calibration, capStyle string) *image.RGBA {
		t.Helper()
		element = strings.Replace(element, "/>", calibration+` fill="none" stroke="black" stroke-width="3"
			stroke-dasharray="0 4" stroke-dashoffset="0" stroke-linecap="`+capStyle+`"/>`, 1)
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="34" height="30">` + element + `</svg>`)
		img, err := Render(source, Options{Width: 34, Height: 30})
		if err != nil {
			t.Fatalf("Render %s with %s cap and %s: %v", element, capStyle, calibration, err)
		}
		return img
	}
	for _, fixture := range fixtures {
		for _, capStyle := range []string{"butt", "round", "square"} {
			t.Run(fixture.name+"/"+capStyle, func(t *testing.T) {
				fromAttribute := render(t, fixture.element, `pathLength="0"`, capStyle)
				fromCSS := render(t, fixture.element, `style="path-length: 0px"`, capStyle)
				if !bytes.Equal(fromCSS.Pix, fromAttribute.Pix) {
					t.Fatalf("CSS path-length zero changed zero-dash %s-cap raster relative to pathLength attribute", capStyle)
				}
			})
		}
	}
}


// L1434: a zero-length dash located at the start of a closed contour is a
// cap event, not a seam join; pathLength=0 must preserve that distinction.
func TestSVGPathLengthZeroDashAtClosedSeam(t *testing.T) {
	fixtures := []struct {
		name, element string
	}{
		{name: "closed path", element: `<path d="M8 8 H24 V24 H8 Z"/>`},
		{name: "polygon", element: `<polygon points="8,8 24,8 24,24 8,24"/>`},
	}
	render := func(t *testing.T, element, calibration, capStyle string) *image.RGBA {
		t.Helper()
		element = strings.Replace(element, "/>", calibration+` fill="none" stroke="black" stroke-width="4"
			stroke-dasharray="0 4" stroke-dashoffset="0" stroke-linecap="`+capStyle+`" stroke-linejoin="round"/>`, 1)
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32">` + element + `</svg>`)
		img, err := Render(source, Options{Width: 32, Height: 32})
		if err != nil {
			t.Fatalf("Render %s with %s cap and %s: %v", element, capStyle, calibration, err)
		}
		return img
	}
	for _, fixture := range fixtures {
		for _, capStyle := range []string{"butt", "round", "square"} {
			t.Run(fixture.name+"/"+capStyle, func(t *testing.T) {
				fromAttribute := render(t, fixture.element, `pathLength="0"`, capStyle)
				fromCSS := render(t, fixture.element, `style="path-length: 0px"`, capStyle)
				if !bytes.Equal(fromCSS.Pix, fromAttribute.Pix) {
					t.Fatal("CSS path-length zero changed closed-seam zero-dash raster relative to pathLength attribute")
				}
				center := color.NRGBAModel.Convert(fromCSS.At(8, 8)).(color.NRGBA).A > 0
				wantCenter := capStyle != "butt"
				if center != wantCenter {
					t.Errorf("closed-seam zero dash center painted=%v for %s cap, want %v", center, capStyle, wantCenter)
				}
			})
		}
	}
}


// L1435: zero calibration applies only to absolute components of mixed
// dash values; percentage contributions and zero-length cap events survive.
func TestSVGPathLengthZeroMixedDashComponents(t *testing.T) {
	render := func(pathLength, dashArray string) *image.RGBA {
		t.Helper()
		calibration := ""
		if pathLength != "" {
			calibration = `pathLength="` + pathLength + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20">
			<path d="M1 10 H39" ` + calibration + ` fill="none" stroke="black" stroke-width="2"
				stroke-dasharray="` + dashArray + `" stroke-linecap="round"/>
		</svg>`)
		img, err := Render(source, Options{Width: 40, Height: 20})
		if err != nil {
			t.Fatalf("Render pathLength=%q dasharray=%q: %v", pathLength, dashArray, err)
		}
		return img
	}
	t.Run("percentage-only entries remain unchanged", func(t *testing.T) {
		without := render("", "0 10%")
		withZero := render("0", "0 10%")
		if !bytes.Equal(withZero.Pix, without.Pix) {
			t.Fatal("pathLength=0 changed a percentage-only gap or its zero-length round-cap event")
		}
	})
	t.Run("mixed calc gap retains zero dash event", func(t *testing.T) {
		got := render("0", "0 calc(10% + 2px)")
		alpha := func(x int) uint8 {
			return color.NRGBAModel.Convert(got.At(x, 10)).(color.NRGBA).A
		}
		if alpha(1) == 0 {
			t.Fatal("zero-length on-entry lost its round cap before an infinitely calibrated mixed gap")
		}
		if alpha(10) != 0 {
			t.Fatal("positive absolute part of mixed calc gap did not calibrate to an infinite gap")
		}
	})
	t.Run("mixed calc on-entry covers finite contour", func(t *testing.T) {
		got := render("0", "calc(10% + 2px) 10%")
		solid := render("", "none")
		if !bytes.Equal(got.Pix, solid.Pix) {
			t.Fatal("infinite calibrated on-entry failed to cover the finite contour")
		}
	})
}


// L1436: mixed dasharray and dashoffset values must use the same pathLength
// coordinate space as the stroke geometry, for both ordinary and
// non-scaling strokes under an element transform.
func TestSVGPathLengthMixedDashValuesAcrossTransformModes(t *testing.T) {
	render := func(t *testing.T, calibration, vectorEffect string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16">
			<path transform="translate(1 0) scale(2)" d="M1 4 H13" ` + calibration + `
				fill="none" stroke="black" stroke-width="2"
				stroke-dasharray="calc(10% + 2px) 10%"
				stroke-dashoffset="calc(5% + 1px)"
				vector-effect="` + vectorEffect + `"/>
		</svg>`)
		img, err := Render(source, Options{Width: 32, Height: 16})
		if err != nil {
			t.Fatalf("Render calibration=%q vector-effect=%q: %v", calibration, vectorEffect, err)
		}
		return img
	}
	for _, vectorEffect := range []string{"none", "non-scaling-stroke"} {
		t.Run(vectorEffect, func(t *testing.T) {
			fromAttribute := render(t, `pathLength="6"`, vectorEffect)
			fromCSS := render(t, `style="path-length: 6px"`, vectorEffect)
			if !bytes.Equal(fromCSS.Pix, fromAttribute.Pix) {
				t.Fatal("CSS path-length and pathLength attribute disagree for transformed mixed dasharray/dashoffset")
			}
		})
	}
}


// L1437: pathLength calibration must remain equivalent across CSS and
// presentation-attribute authoring when transforms are split across nested
// groups, including non-uniform scale and rotation.
func TestSVGPathLengthNestedTransformMatrixAcrossStrokeModes(t *testing.T) {
	const width, height = 48, 40
	cases := []struct {
		name, wrappers string
	}{
		{name: "nested non-uniform scale", wrappers: `<g transform="translate(4 3)"><g transform="scale(2 0.75)">%s</g></g>`},
		{name: "nested rotation and translation", wrappers: `<g transform="translate(28 2)"><g transform="rotate(90)">%s</g></g>`},
		{name: "nested shear and non-uniform scale", wrappers: `<g transform="translate(5 4)"><g transform="matrix(1 0.25 0.5 1 0 0)"><g transform="scale(1.5 0.75)">%s</g></g></g>`},
	}
	render := func(t *testing.T, wrappers, calibration, vectorEffect string) *image.RGBA {
		t.Helper()
		path := `<path d="M2 8 H14" ` + calibration + `
			fill="none" stroke="black" stroke-width="2"
			stroke-dasharray="calc(10% + 2px) 10%"
			stroke-dashoffset="calc(5% + 1px)"
			vector-effect="` + vectorEffect + `"/>`
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="40">` +
			strings.Replace(wrappers, "%s", path, 1) + `</svg>`)
		img, err := Render(source, Options{Width: width, Height: height})
		if err != nil {
			t.Fatalf("Render nested transform calibration=%q vector-effect=%q: %v", calibration, vectorEffect, err)
		}
		return img
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, vectorEffect := range []string{"none", "non-scaling-stroke"} {
				t.Run(vectorEffect, func(t *testing.T) {
					fromAttribute := render(t, tc.wrappers, `pathLength="6"`, vectorEffect)
					fromCSS := render(t, tc.wrappers, `style="path-length: 6px"`, vectorEffect)
					if !bytes.Equal(fromCSS.Pix, fromAttribute.Pix) {
						t.Fatal("CSS path-length and pathLength attribute disagree under nested transforms")
					}
				})
			}
		})
	}
}


// L1438-L1439: independently verify transformed pathLength dash coordinates
// against explicit local/host-space dash lengths, including rotation.
func TestSVGPathLengthNestedTransformDashCoordinates(t *testing.T) {
	const width, height = 48, 32
	const geometry = "d=\"M2 8 L14 20\" fill=\"none\" stroke=\"black\" stroke-width=\"1\""
	render := func(t *testing.T, wrappers, path, vectorEffect string) *image.RGBA {
		t.Helper()
		element := "<path " + path + " vector-effect=\"" + vectorEffect + "\"/>"
		source := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"32\">" + strings.Replace(wrappers, "%s", element, 1) + "</svg>")
		img, err := Render(source, Options{Width: width, Height: height})
		if err != nil { t.Fatalf("Render vector-effect=%q path=%q: %v", vectorEffect, path, err) }
		return img
	}
	// Rotate the local diagonal before the non-uniform scale. This makes the
	// composed host-space length differ from the unrotated scale-only case.
	angle := math.Pi / 6
	rotatedX := 12 * (math.Cos(angle) - math.Sin(angle))
	rotatedY := 12 * (math.Sin(angle) + math.Cos(angle))
	rotatedHostDash := math.Hypot(2*rotatedX, 0.75*rotatedY) / 6
	cases := []struct {
		name, wrappers string
		hostDash float64
	}{
		{
			name: "nested non-uniform scale",
			wrappers: "<g transform=\"translate(4 3)\"><g transform=\"scale(2 0.75)\">%s</g></g>",
			hostDash: math.Hypot(24, 9) / 6,
		},
		{
			name: "rotation followed by nested non-uniform scale",
			wrappers: "<g transform=\"translate(8 5)\"><g transform=\"scale(2 0.75)\"><g transform=\"rotate(30)\">%s</g></g></g>",
			hostDash: rotatedHostDash,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []struct { name, vectorEffect string; expectedDash float64 }{
				{name: "ordinary stroke local distance", vectorEffect: "none", expectedDash: 2 * math.Sqrt2},
				{name: "non-scaling stroke composed host distance", vectorEffect: "non-scaling-stroke", expectedDash: tc.hostDash},
			} {
				t.Run(mode.name, func(t *testing.T) {
					calibrated := render(t, tc.wrappers, geometry+" pathLength=\"6\" stroke-dasharray=\"1 1\"", mode.vectorEffect)
					dash := strconv.FormatFloat(mode.expectedDash, 'g', -1, 64)
					explicit := render(t, tc.wrappers, geometry+" stroke-dasharray=\""+dash+" "+dash+"\"", mode.vectorEffect)
					if !bytes.Equal(calibrated.Pix, explicit.Pix) {
						t.Fatalf("calibrated dashes differ from explicit %.12g-unit dashes", mode.expectedDash)
					}
				})
			}
		})
	}
}


// L1446: non-path geometry consumers use the same local/host pathLength
// coordinate spaces as path elements under a composed affine transform.
func TestSVGPathLengthTransformedNonPathGeometryDashCoordinates(t *testing.T) {
	const width, height = 64, 48
	angle := math.Pi / 6
	transform := func(p pathPoint) pathPoint {
		x := p.x*math.Cos(angle) - p.y*math.Sin(angle)
		y := p.x*math.Sin(angle) + p.y*math.Cos(angle)
		return pathPoint{x: 2*x, y: 0.75*y}
	}
	cases := []struct {
		name, element string
		points []pathPoint
		closed bool
	}{
		{name: "line", element: `<line x1="2" y1="8" x2="14" y2="20"`, points: []pathPoint{{x:2,y:8},{x:14,y:20}}},
		{name: "polyline", element: `<polyline points="2,8 14,20 22,8"`, points: []pathPoint{{x:2,y:8},{x:14,y:20},{x:22,y:8}}},
		{name: "polygon", element: `<polygon points="2,8 14,20 22,8"`, points: []pathPoint{{x:2,y:8},{x:14,y:20},{x:22,y:8}}, closed:true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			localLength, hostLength := 0.0, 0.0
			for i:=1;i<len(tc.points);i++ {
				localLength += math.Hypot(tc.points[i].x-tc.points[i-1].x,tc.points[i].y-tc.points[i-1].y)
				a,b:=transform(tc.points[i-1]),transform(tc.points[i])
				hostLength += math.Hypot(b.x-a.x,b.y-a.y)
			}
			if tc.closed {
				localLength += math.Hypot(tc.points[0].x-tc.points[len(tc.points)-1].x,tc.points[0].y-tc.points[len(tc.points)-1].y)
				a,b:=transform(tc.points[0]),transform(tc.points[len(tc.points)-1])
				hostLength += math.Hypot(b.x-a.x,b.y-a.y)
			}
			render := func(calibration, dash, vectorEffect string) *image.RGBA {
				t.Helper()
				element:=tc.element+` fill="none" stroke="black" stroke-width="1.25" stroke-linecap="butt" stroke-linejoin="miter" stroke-dasharray="`+dash+`" vector-effect="`+vectorEffect+`"`+calibration+`/>`
				source:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48"><g transform="translate(18 12)"><g transform="scale(2 0.75)"><g transform="rotate(30)">`+element+`</g></g></g></svg>`)
				img,err:=Render(source,Options{Width:width,Height:height})
				if err!=nil { t.Fatalf("Render %s: %v",tc.name,err) }
				return img
			}
			for _,mode:=range []struct{name,vectorEffect string; length float64}{
				{name:"ordinary local-space stroke",vectorEffect:"none",length:localLength},
				{name:"non-scaling host-space stroke",vectorEffect:"non-scaling-stroke",length:hostLength},
			}{
				t.Run(mode.name,func(t *testing.T){
					calibrated:=render(` pathLength="6"`,"1 1",mode.vectorEffect)
					d:=strconv.FormatFloat(mode.length/6,'g',17,64)
					explicit:=render("",d+" "+d,mode.vectorEffect)
					if !bytes.Equal(calibrated.Pix,explicit.Pix){
						t.Fatalf("pathLength dash coordinates differ from explicit %.12g-unit reference",mode.length/6)
					}
				})
			}
		})
	}
}


// L1447: referenced geometry keeps its own pathLength/path-length semantics
// inside use instances; the use host supplies only inherited custom properties
// and transforms, while a declaration on the referenced geometry wins.
func TestSVGPathLengthUseReferencedGeometryInstances(t *testing.T) {
	const width, height = 72, 56
	fixtures := []struct {
		name, geometry, transform string
	}{
		{name: "circle", geometry: `<circle cx="20" cy="18" r="9"`, transform: `rotate(17 20 18) scale(1.2 0.8)`},
		{name: "ellipse", geometry: `<ellipse cx="20" cy="18" rx="12" ry="7"`, transform: `rotate(17 20 18) scale(1.2 0.8)`},
		{name: "rect", geometry: `<rect x="8" y="9" width="24" height="16"`, transform: `rotate(17 20 18) scale(1.2 0.8)`},
		{name: "path", geometry: `<path d="M8 18 C12 2 28 34 32 18"`, transform: `rotate(17 20 18) scale(1.2 0.8)`},
	}
	render := func(source string) []byte {
		t.Helper()
		img, err := Render([]byte(source), Options{Width: width, Height: height})
		if err != nil { t.Fatalf("Render use path-length fixture: %v", err) }
		return append([]byte(nil), img.Pix...)
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			shape := fixture.geometry + ` fill="none" stroke="black" stroke-width="1.5" stroke-linecap="butt" stroke-dasharray="1 1"/>`
			direct := `<svg xmlns="http://www.w3.org/2000/svg" width="72" height="56"><g transform="` + fixture.transform + `">` +
				strings.TrimSuffix(shape, "/>") + ` pathLength="4"/></g></svg>`
			instance := `<svg xmlns="http://www.w3.org/2000/svg" width="72" height="56"><defs>` +
				strings.TrimSuffix(shape, "/>") + ` id="target" style="path-length: var(--pl)"/></defs><use href="#target" style="--pl: 4px" transform="` +
				fixture.transform + `"/></svg>`
			if got, want := render(instance), render(direct); !bytes.Equal(got, want) {
				t.Fatalf("referenced %s path-length instance differs from direct geometry", fixture.name)
			}
		})
	}
}

// L1447: cascade on referenced geometry is evaluated in the instance tree:
// path-length CSS overrides its pathLength presentation hint, and an
// instance-local custom property/declaration outranks the use-host fallback.
func TestSVGPathLengthUseReferencedGeometryCascadePriority(t *testing.T) {
	const prefix = `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="28">`
	const suffix = ` fill="none" stroke="black" stroke-width="2" stroke-dasharray="1 1"`
	render := func(source string) []byte {
		t.Helper()
		img, err := Render([]byte(source), Options{Width: 40, Height: 28})
		if err != nil { t.Fatalf("Render referenced path-length cascade: %v", err) }
		return append([]byte(nil), img.Pix...)
	}
	geometry := `<path d="M4 14 H36"`
	cases := []struct {
		name, targetAttrs, hostStyle, directAttrs string
	}{
		{
			name: "host variable supplies referenced CSS value",
			targetAttrs: `style="path-length: var(--pl)"`,
			hostStyle: `--pl: 4px`,
			directAttrs: `pathLength="4"`,
		},
		{
			name: "referenced CSS overrides presentation hint",
			targetAttrs: `pathLength="4" style="path-length: var(--pl)"`,
			hostStyle: `--pl: 2px`,
			directAttrs: `style="path-length: 2px"`,
		},
		{
			name: "referenced local variable overrides host",
			targetAttrs: `style="--pl: 3px; path-length: var(--pl)"`,
			hostStyle: `--pl: 2px`,
			directAttrs: `style="path-length: 3px"`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := geometry + ` ` + tc.targetAttrs + suffix + `/>`
			instance := prefix + `<defs>` + target + `</defs><use href="#target" style="` + tc.hostStyle + `"/></svg>`
			// Give the definition an ID without changing its geometry/style.
			instance = strings.Replace(instance, `<path d="M4 14 H36"`, `<path id="target" d="M4 14 H36"`, 1)
			direct := prefix + geometry + ` ` + tc.directAttrs + suffix + `/></svg>`
			if got, want := render(instance), render(direct); !bytes.Equal(got, want) {
				t.Fatalf("referenced geometry cascade differs from direct equivalent")
			}
		})
	}
}

// L1448: independently derive circle/ellipse arc length under local and
// composed host-space metrics, rather than comparing only equivalent SVG
// authoring forms. Simpson integration is used for the ellipse perimeter.
func TestSVGPathLengthCircleEllipseTransformedDashCoordinates(t *testing.T) {
	const width, height = 64, 48
	const intervals = 1 << 14
	perimeter := func(rx, ry float64, host bool) float64 {
		if rx == ry && !host {
			return 2 * math.Pi * rx
		}
		// Integrate |dP/dt| over one revolution. For host-space measurements,
		// apply the composed rotate(30) then non-uniform scale(2, .75).
		speed := func(theta float64) float64 {
			dx := -rx * math.Sin(theta)
			dy := ry * math.Cos(theta)
			if host {
				c, s := math.Cos(math.Pi/6), math.Sin(math.Pi/6)
				dx, dy = 2*(dx*c-dy*s), 0.75*(dx*s+dy*c)
			}
			return math.Hypot(dx, dy)
		}
		step := 2 * math.Pi / intervals
		sum := speed(0) + speed(2*math.Pi)
		for i := 1; i < intervals; i++ {
			weight := 2.0
			if i%2 == 1 {
				weight = 4
			}
			sum += weight * speed(float64(i)*step)
		}
		return sum * step / 3
	}
	fixtures := []struct {
		name, element string
		rx, ry float64
	}{
		{name: "circle", element: `<circle cx="0" cy="0" r="6"`, rx: 6, ry: 6},
		{name: "ellipse", element: `<ellipse cx="0" cy="0" rx="9" ry="5"`, rx: 9, ry: 5},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			render := func(calibration, dash, vectorEffect string) *image.RGBA {
				t.Helper()
				element := fixture.element + ` fill="none" stroke="black" stroke-width="1.5"
					stroke-linecap="butt" stroke-dasharray="` + dash + `" vector-effect="` + vectorEffect + `"` + calibration + `/>`
				source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48">
					<g transform="translate(32 24)"><g transform="scale(2 0.75)"><g transform="rotate(30)">` + element + `</g></g></g>
				</svg>`)
				img, err := Render(source, Options{Width: width, Height: height})
				if err != nil {
					t.Fatalf("Render %s with %s: %v", fixture.name, vectorEffect, err)
				}
				return img
			}
			for _, mode := range []struct {
				name, vectorEffect string
				host bool
			}{
				{name: "ordinary local-space stroke", vectorEffect: "none"},
				{name: "non-scaling composed host-space stroke", vectorEffect: "non-scaling-stroke", host: true},
			} {
				t.Run(mode.name, func(t *testing.T) {
					length := perimeter(fixture.rx, fixture.ry, mode.host)
					dash := strconv.FormatFloat(length/6, 'g', 17, 64)
					calibrated := render(` pathLength="6"`, "1 1", mode.vectorEffect)
					explicit := render("", dash+" "+dash, mode.vectorEffect)
					if !bytes.Equal(calibrated.Pix, explicit.Pix) {
						t.Fatalf("calibrated arc-length dashes differ from independently integrated %.12g-unit perimeter", length)
					}
				})
			}
		})
	}
}

// L1450: a pathLength-only precision pass may exceed the arc subdivision
// ceiling without making an otherwise renderable path fail.
func TestSVGPathLengthRendererFallsBackWhenArcMeasurementExceedsCap(t *testing.T) {
	const data = "M2 32 H30 M-10000000000 0 A10000000000 10000000000 0 0 1 10000000000 0"
	if _, err := parsePathWithTolerance(data, 0.25); err != nil {
		t.Fatalf("ordinary display tessellation: %v", err)
	}
	if _, err := parsePathWithTolerance(data, 0.01); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("tight pathLength measurement error = %v, want ErrDocumentTooComplex", err)
	}

	render := func(pathLength string) *image.RGBA {
		t.Helper()
		attribute := ""
		if pathLength != "" {
			attribute = `pathLength="` + pathLength + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64">
			<path d="` + data + `" ` + attribute + `
				fill="none" stroke="black" stroke-width="2"/>
		</svg>`)
		img, err := Render(source, Options{Width: 64, Height: 64})
		if err != nil {
			t.Fatalf("Render(pathLength=%q): %v", pathLength, err)
		}
		return img
	}
	ordinary := render("")
	calibrated := render("100")
	if !bytes.Equal(ordinary.Pix, calibrated.Pix) {
		t.Fatal("pathLength-only measurement failure changed an otherwise solid stroke")
	}
	if got := color.NRGBAModel.Convert(calibrated.At(10, 32)).(color.NRGBA); got.A == 0 {
		t.Fatalf("visible ordinary subpath disappeared after pathLength measurement fallback: %#v", got)
	}
}

// L1451: when the optional tight arc measurement exceeds its cap, dashed
// output must use the retained display geometry for pathLength calibration.
func TestSVGPathLengthDashFallbackUsesRetainedGeometry(t *testing.T) {
	const data = "M-10000000000 0 A10000000000 10000000000 0 0 1 10000000000 0 M2 12 H30"
	const scale = 2.0
	paths, err := parsePathWithTolerance(data, 0.25/scale)
	if err != nil { t.Fatalf("display-tolerance parse: %v", err) }
	if _, err := parsePathWithTolerance(data, 0.01/scale); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("tight pathLength parse error = %v, want ErrDocumentTooComplex", err)
	}
	localLength, hostLength := 0.0, 0.0
	for _, sub := range paths {
		for i := 1; i < len(sub.points); i++ {
			dx, dy := sub.points[i].x-sub.points[i-1].x, sub.points[i].y-sub.points[i-1].y
			localLength += math.Hypot(dx, dy)
			hostLength += math.Hypot(dx*scale, dy*scale)
		}
	}
	if !finiteMatrixValue(localLength) || localLength <= 0 || !finiteMatrixValue(hostLength) || hostLength <= 0 {
		t.Fatalf("retained path lengths are not finite and positive: local=%v host=%v", localLength, hostLength)
	}
	render := func(calibrated bool, vectorEffect, explicitDash, explicitOffset string) *image.RGBA {
		t.Helper()
		calibration, dashArray := "", explicitDash+" "+explicitDash
		if calibrated { calibration = `pathLength="1"`; dashArray = "0.25 0.25" }
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64">
			<path transform="scale(2)" d="` + data + `" ` + calibration + `
				fill="none" stroke="black" stroke-width="2" stroke-dasharray="` + dashArray + `"
				stroke-dashoffset="` + explicitOffset + `" vector-effect="` + vectorEffect + `"/>
		</svg>`)
		img, err := Render(source, Options{Width: 64, Height: 64})
		if err != nil { t.Fatalf("Render(calibrated=%v, vector-effect=%q): %v", calibrated, vectorEffect, err) }
		return img
	}
	for _, vectorEffect := range []string{"none", "non-scaling-stroke"} {
		t.Run(vectorEffect, func(t *testing.T) {
			length := localLength
			if vectorEffect == "non-scaling-stroke" { length = hostLength }
			explicitDash := strconv.FormatFloat(length*0.25, 'g', 17, 64)
			explicitOffset := strconv.FormatFloat(length*0.125, 'g', 17, 64)
			got := render(true, vectorEffect, explicitDash, "0.125")
			want := render(false, vectorEffect, explicitDash, explicitOffset)
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("pathLength dash output differs from explicit distances derived from retained geometry")
			}
			if pixel := color.NRGBAModel.Convert(got.At(20, 24)).(color.NRGBA); pixel.A == 0 {
				t.Fatalf("fallback-calibrated dash did not paint the visible tail segment: %#v", pixel)
			}
		})
	}
}

// L1452: pathLength fallback must account for every subpath and the closing
// edge of closed subpaths, including non-uniformly transformed geometry.
func TestSVGPathLengthDashFallbackMultipleClosedSubpaths(t *testing.T) {
	const data = "M-10000000000 0 A10000000000 10000000000 0 0 1 10000000000 0 M10 10 L30 10 L30 30 Z"
	const sx, sy = 2.0, 0.5
	paths, err := parsePathWithTolerance(data, 0.25/2)
	if err != nil { t.Fatalf("display-tolerance parse: %v", err) }
	if _, err := parsePathWithTolerance(data, 0.01/2); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("tight pathLength parse error = %v, want ErrDocumentTooComplex", err)
	}
	localLength, hostLength := 0.0, 0.0
	for _, sub := range paths {
		if len(sub.points) < 2 { continue }
		for i := 1; i < len(sub.points); i++ {
			dx, dy := sub.points[i].x-sub.points[i-1].x, sub.points[i].y-sub.points[i-1].y
			localLength += math.Hypot(dx, dy)
			hostLength += math.Hypot(dx*sx, dy*sy)
		}
		if sub.closed && sub.points[len(sub.points)-1] != sub.points[0] {
			dx := sub.points[0].x-sub.points[len(sub.points)-1].x
			dy := sub.points[0].y-sub.points[len(sub.points)-1].y
			localLength += math.Hypot(dx, dy)
			hostLength += math.Hypot(dx*sx, dy*sy)
		}
	}
	if len(paths) != 2 || !paths[1].closed {
		t.Fatalf("fixture did not produce two subpaths with a closed second subpath: %#v", paths)
	}
	if !finiteMatrixValue(localLength) || localLength <= 0 || !finiteMatrixValue(hostLength) || hostLength <= 0 {
		t.Fatalf("fallback lengths must be finite and positive: local=%v host=%v", localLength, hostLength)
	}
	render := func(calibrated bool, vectorEffect, dash, offset string) *image.RGBA {
		t.Helper()
		calibration, dashArray := "", dash+" "+dash
		if calibrated { calibration = `pathLength="1"`; dashArray = "0.2 0.2" }
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="128" height="64">
			<path transform="scale(2,0.5)" d="` + data + `" ` + calibration + `
				fill="none" stroke="black" stroke-width="2" stroke-dasharray="` + dashArray + `"
				stroke-dashoffset="` + offset + `" vector-effect="` + vectorEffect + `"/>
		</svg>`)
		img, err := Render(source, Options{Width: 128, Height: 64})
		if err != nil { t.Fatalf("Render(calibrated=%v, vector-effect=%q): %v", calibrated, vectorEffect, err) }
		return img
	}
	for _, vectorEffect := range []string{"none", "non-scaling-stroke"} {
		t.Run(vectorEffect, func(t *testing.T) {
			length := localLength
			if vectorEffect == "non-scaling-stroke" { length = hostLength }
			dash := strconv.FormatFloat(length*0.2, 'g', 17, 64)
			offset := strconv.FormatFloat(length*0.13, 'g', 17, 64)
			got, want := render(true, vectorEffect, dash, "0.13"), render(false, vectorEffect, dash, offset)
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("multi-subpath pathLength output differs from explicit distances including closure")
			}
			painted := false
			for y:=4; y<18 && !painted; y++ { for x:=18; x<64; x++ {
				if got.RGBAAt(x,y).A != 0 { painted=true; break }
			} }
			if !painted { t.Fatal("closed second subpath produced no visible dashed stroke") }
		})
	}
}

// L1453: each SVG subpath starts its dash pattern at the subpath origin;
// zero-length subpaths must not advance the next subpath's dash phase.
func TestSVGStrokeDashPhaseRestartsForEachSubpathCompoundAndZeroLength(t *testing.T) {
	render := func(paths string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="32">
			<g fill="none" stroke="black" stroke-width="2" stroke-linecap="butt"
			   stroke-dasharray="8 8" stroke-dashoffset="0">` + paths + `</g>
		</svg>`)
		img, err := Render(source, Options{Width:64, Height:32})
		if err != nil { t.Fatalf("Render(%q): %v", paths, err) }
		return img
	}
	compound := render(`<path d="M4 8 L52 8 M4 20 L52 20"/>`)
	separate := render(`<path d="M4 8 L52 8"/><path d="M4 20 L52 20"/>`)
	if !bytes.Equal(compound.Pix, separate.Pix) {
		t.Fatal("dash phase did not restart at the second subpath origin")
	}
	withZeroLength := render(`<path d="M4 8 L52 8 M12 14 L12 14 M4 20 L52 20"/>`)
	if !bytes.Equal(compound.Pix, withZeroLength.Pix) {
		t.Fatal("zero-length subpath changed the dash phase or visible output of later subpaths")
	}
	// The first dash on the second subpath must begin at its own origin.
	if got := compound.RGBAAt(4,20).A; got == 0 {
		t.Fatalf("second subpath origin should be in the initial dash: alpha=%d", got)
	}
}

// L1454: pathLength calibration must preserve per-subpath dash resets, and
// degenerate closed subpaths must not perturb later painted geometry.
func TestSVGPathLengthDashPhaseRestartsAcrossDegenerateClosedSubpaths(t *testing.T) {
	render := func(paths string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="72" height="40">
			<path d="` + paths + `" pathLength="100" fill="none" stroke="black"
				stroke-width="2" stroke-linecap="butt" stroke-dasharray="10 10"
				stroke-dashoffset="0"/>
		</svg>`)
		img, err := Render(source, Options{Width:72, Height:40})
		if err != nil { t.Fatalf("Render(%q): %v", paths, err) }
		return img
	}
	base := render("M4 8 L64 8 M4 28 L64 28")
	withMoveOnly := render("M4 8 L64 8 M20 18 M4 28 L64 28")
	withZeroClosed := render("M4 8 L64 8 M20 18 Z M4 28 L64 28")
	withDegenerateClose := render("M4 8 L64 8 M20 18 L20 18 Z M4 28 L64 28")
	for name, candidate := range map[string]*image.RGBA{
		"move-only": withMoveOnly,
		"zero-length-closed": withZeroClosed,
		"degenerate-close": withDegenerateClose,
	} {
		t.Run(name, func(t *testing.T) {
			if !bytes.Equal(base.Pix, candidate.Pix) {
				t.Fatalf("%s subpath changed pathLength-calibrated dash output", name)
			}
		})
	}
	if base.RGBAAt(4,28).A == 0 {
		t.Fatal("second calibrated subpath did not restart at the initial dash phase")
	}
}

// L1455: combine cap-triggered pathLength measurement fallback with
// per-subpath dash resets and degenerate-subpath isolation.
func TestSVGPathLengthFallbackRestartsDashPhaseAfterDegenerateSubpaths(t *testing.T) {
	const prefix = "M-10000000000 0 A10000000000 10000000000 0 0 1 10000000000 0 "
	const visible = "M10 10 L30 10 L30 30 Z M40 40 L60 40"
	const transformX, transformY = 2.0, 0.5
	const displayPath = prefix + visible
	paths, err := parsePathWithTolerance(displayPath, 0.25/transformX)
	if err != nil { t.Fatalf("display-tolerance parse: %v", err) }
	if _, err := parsePathWithTolerance(displayPath, 0.01/transformX); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("tight pathLength measurement error = %v, want ErrDocumentTooComplex", err)
	}
	localLength, hostLength := 0.0, 0.0
	for _, sub := range paths {
		if len(sub.points) < 2 { continue }
		for i:=1; i<len(sub.points); i++ {
			dx,dy:=sub.points[i].x-sub.points[i-1].x,sub.points[i].y-sub.points[i-1].y
			localLength += math.Hypot(dx,dy)
			hostLength += math.Hypot(dx*transformX,dy*transformY)
		}
		if sub.closed && sub.points[len(sub.points)-1] != sub.points[0] {
			dx:=sub.points[0].x-sub.points[len(sub.points)-1].x
			dy:=sub.points[0].y-sub.points[len(sub.points)-1].y
			localLength += math.Hypot(dx,dy)
			hostLength += math.Hypot(dx*transformX,dy*transformY)
		}
	}
	if !finiteMatrixValue(localLength) || localLength<=0 || !finiteMatrixValue(hostLength) || hostLength<=0 {
		t.Fatalf("invalid retained geometry lengths: local=%v host=%v",localLength,hostLength)
	}
	render := func(t *testing.T, paths, vectorEffect string, calibrated bool, dash string) *image.RGBA {
		t.Helper()
		calibration := ""
		if calibrated { calibration = `pathLength="1"`; dash = "0.2" }
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="128" height="64">
			<path transform="scale(2,0.5)" d="`+paths+`" `+calibration+`
				fill="none" stroke="black" stroke-width="2" stroke-linecap="butt"
				stroke-dasharray="`+dash+` `+dash+`" stroke-dashoffset="0"
				vector-effect="`+vectorEffect+`"/>
		</svg>`)
		img,err:=Render(source,Options{Width:128,Height:64})
		if err!=nil { t.Fatalf("Render(calibrated=%v, vector-effect=%q): %v",calibrated,vectorEffect,err) }
		return img
	}
	for _,vectorEffect:=range []string{"none","non-scaling-stroke"} {
		t.Run(vectorEffect,func(t *testing.T) {
			length:=localLength
			if vectorEffect=="non-scaling-stroke" { length=hostLength }
			explicitDash:=strconv.FormatFloat(length*0.2,'g',17,64)
			base:=render(t,displayPath,vectorEffect,true,"")
			withDegenerates:=render(t,prefix+"M10 10 L30 10 L30 30 Z M20 18 M22 18 Z M24 18 L24 18 Z M40 40 L60 40",vectorEffect,true,"")
			if !bytes.Equal(base.Pix,withDegenerates.Pix) {
				t.Fatal("degenerate subpaths changed fallback-calibrated dash phase on later subpaths")
			}
			explicit:=render(t,displayPath,vectorEffect,false,explicitDash)
			if !bytes.Equal(base.Pix,explicit.Pix) {
				t.Fatal("fallback-calibrated output differs from explicit retained-geometry distances")
			}
			for name,region:=range map[string][4]int{
				"closed-subpath":{18,4,64,18},
				"following-open-subpath":{78,18,122,22},
			} {
				t.Run(name,func(t *testing.T) {
					painted:=false
					for y:=region[1];y<region[3]&&!painted;y++ {
						for x:=region[0];x<region[2];x++ {
							if base.RGBAAt(x,y).A!=0 { painted=true;break }
						}
					}
					if !painted { t.Fatalf("%s produced no visible dashed stroke",name) }
				})
			}
		})
	}
}


// L1378: inherited paint properties must retain their XML presentation
// hints below author layers, so revert-layer (including a var() fallback)
// restores the hint rather than computing to the property initial value.
func TestSVGPaintRevertLayerRestoresPresentationHints(t *testing.T) {
	cases := []struct {
		name, attribute, value string
	}{
		{name: "fill", attribute: "fill", value: "#d02020"},
		{name: "stroke", attribute: "stroke", value: "#2040d0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			render := func(stylesheet string) *image.RGBA {
				t.Helper()
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20">
					<style>` + stylesheet + `</style>
					<rect x="3" y="3" width="18" height="14" ` + tc.attribute + `="` + tc.value + `"
						fill-opacity="1" stroke-width="4"/>
				</svg>`)
				img, err := Render(src, Options{Width: 24, Height: 20})
				if err != nil { t.Fatalf("Render(%q): %v", stylesheet, err) }
				return img
			}
			baseline := render("")
			for _, stylesheet := range []string{
				"@layer override { rect { " + tc.name + ": revert-layer; } }",
				"@layer override { rect { " + tc.name + ": var(--missing, revert-layer); } }",
			} {
				got := render(stylesheet)
				if !bytes.Equal(got.Pix, baseline.Pix) {
					t.Fatalf("%s revert-layer did not restore presentation hint for stylesheet %q", tc.name, stylesheet)
				}
			}
			painted := 0
			for i := 3; i < len(baseline.Pix); i += 4 {
				if baseline.Pix[i] != 0 { painted++ }
			}
			if painted == 0 { t.Fatal("baseline presentation hint produced no visible pixels") }
		})
	}
}

 
// L1381: currentColor must remain tied to the computed color of the resource
// definition tree, and color layer rollback must expose the XML hint to
// Marker, Pattern, and Gradient resource content.
func TestSVGCurrentColorResourceContextsRestoreColorPresentationHint(t *testing.T) {
	cases := []struct {
		name, resources string
	}{
		{name: "marker", resources: `
			<defs><marker id="resource" markerUnits="userSpaceOnUse" markerWidth="5" markerHeight="5" refX="0" refY="2">
				<path d="M0 0L5 2L0 4Z" fill="currentColor"/>
			</marker></defs>
			<path d="M3 5H19" fill="none" stroke="black" stroke-width="1" marker-end="url(#resource)"/>`},
		{name: "pattern", resources: `
			<defs><pattern id="resource" patternUnits="userSpaceOnUse" width="5" height="5">
				<rect width="5" height="5" fill="currentColor"/>
			</pattern></defs>
			<rect width="24" height="12" fill="url(#resource)"/>`},
		{name: "gradient", resources: `
			<defs><linearGradient id="resource">
				<stop offset="0" stop-color="currentColor"/><stop offset="1" stop-color="currentColor"/>
			</linearGradient></defs>
			<rect width="24" height="12" fill="url(#resource)"/>`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			render := func(stylesheet string) []byte {
				t.Helper()
				source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12" color="#8040c0">
					<style>` + stylesheet + `</style>
					<g>` + tc.resources + `</g>
				</svg>`)
				img, err := Render(source, Options{Width: 24, Height: 12})
				if err != nil { t.Fatalf("Render(%q): %v", stylesheet, err) }
				return append([]byte(nil), img.Pix...)
			}
			baseline := render("")
			for _, stylesheet := range []string{
				"@layer override { svg { color: revert-layer; } }",
				"@layer override { svg { color: var(--missing, revert-layer); } }",
			} {
				if got := render(stylesheet); !bytes.Equal(got, baseline) {
					t.Fatalf("resource currentColor changed after color presentation-hint rollback: %q", stylesheet)
				}
			}
			painted := 0
			for i := 3; i < len(baseline); i += 4 {
				if baseline[i] != 0 { painted++ }
			}
			if painted == 0 { t.Fatal("resource baseline produced no visible pixels") }
		})
	}
}

 
// L1382: a referenced subtree inherits color from each use host, and nested
// use instances must continue from the immediately enclosing instance style.
func TestSVGUseShadowTreeInheritsHostCurrentColorPerInstance(t *testing.T) {
	render := func(content string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="18">
			` + content + `
		</svg>`)
		img, err := Render(source, Options{Width: 20, Height: 18})
		if err != nil { t.Fatalf("Render use shadow tree: %v", err) }
		return append([]byte(nil), img.Pix...)
	}
	referenced := render(`
		<defs>
			<g id="shape"><rect width="6" height="6" fill="currentColor"/></g>
			<g id="nested"><use href="#shape" x="9" y="1"/></g>
		</defs>
		<use href="#shape" x="1" y="1" color="#e03020"/>
		<use href="#shape" x="9" y="1" color="#2040d0"/>
		<use href="#nested" x="1" y="10" color="#20a050"/>`)
	direct := render(`
		<rect x="1" y="1" width="6" height="6" fill="#e03020"/>
		<rect x="9" y="1" width="6" height="6" fill="#2040d0"/>
		<rect x="10" y="11" width="6" height="6" fill="#20a050"/>`)
	if !bytes.Equal(referenced, direct) {
		t.Fatal("use shadow-tree currentColor did not inherit independently from each direct and nested use host")
	}
	painted := 0
	for i := 3; i < len(referenced); i += 4 {
		if referenced[i] != 0 { painted++ }
	}
	if painted == 0 { t.Fatal("use shadow-tree baseline produced no visible pixels") }
}

// L1896: a valid all-zero dash list computes to an undashed stroke and must
// override, rather than be discarded in favor of, an inherited dash pattern.
func TestSVGStrokeAllZeroDashArrayOverridesInheritedPattern(t *testing.T) {
	render := func(declaration string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12" viewBox="0 0 36 12">
			<g fill="none" stroke="black" stroke-width="4" stroke-linecap="butt"
				stroke-dasharray="4 4">
				<path d="M2 6 H34" ` + declaration + `/>
			</g>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil {
			t.Fatalf("Render(%q): %v", declaration, err)
		}
		return img
	}
	solid := render(`stroke-dasharray="none"`)
	for _, tc := range []struct {
		name, declaration string
	}{
		{name: "single zero", declaration: `stroke-dasharray="0"`},
		{name: "even zero list", declaration: `stroke-dasharray="0 0"`},
		{name: "odd zero list", declaration: `stroke-dasharray="0 0 0"`},
		{name: "style attribute", declaration: `style="stroke-dasharray: 0 0"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.declaration)
			if !bytes.Equal(got.Pix, solid.Pix) {
				t.Fatal("all-zero dasharray failed to override the inherited dashed pattern with a solid stroke")
			}
		})
	}
}

// L1897: var() substitution is validated at computed-value time. An invalid
// substituted dash list computes as unset (stroke-dasharray is inherited),
// while a valid var() fallback remains an explicit child value.
func TestSVGStrokeDashArrayVarComputedValueAndFallback(t *testing.T) {
	render := func(childStyle string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="12" viewBox="0 0 40 12">
			<g fill="none" stroke="black" stroke-width="4" stroke-linecap="butt"
				stroke-dasharray="4 4">
				<path d="M2 6 H38" style="` + childStyle + `"/>
			</g>
		</svg>`)
		img, err := Render(source, Options{Width: 40, Height: 12})
		if err != nil {
			t.Fatalf("Render(style=%q): %v", childStyle, err)
		}
		return img
	}
	assertSame := func(name string, got, want *image.RGBA) {
		t.Helper()
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("%s: rendered pixels differ from expected computed-value behavior", name)
		}
	}

	t.Run("invalid substituted negative list computes as unset", func(t *testing.T) {
		got := render(`--bad-dash: -1; stroke-dasharray: 2 2; stroke-dasharray: var(--bad-dash)`)
		want := render(`stroke-dasharray: unset`)
		assertSame("invalid var() must inherit parent pattern, not revive lower declaration", got, want)
	})
	t.Run("valid fallback is substituted", func(t *testing.T) {
		got := render(`stroke-dasharray: var(--missing-dash, 2 2)`)
		want := render(`stroke-dasharray: 2 2`)
		assertSame("var() fallback", got, want)
	})
	t.Run("invalid fallback computes as unset", func(t *testing.T) {
		got := render(`stroke-dasharray: var(--missing-dash, -1)`)
		want := render(`stroke-dasharray: unset`)
		assertSame("invalid var() fallback", got, want)
	})
}

// L1898: dependency cycles include var() references in fallback branches,
// even when the primary reference is currently defined.
func TestSVGStrokeDashArrayCustomPropertyCyclesAndNestedFallbacks(t *testing.T) {
	render := func(style string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="44" height="12">
			<g fill="none" stroke="black" stroke-width="4" stroke-linecap="butt"
				stroke-dasharray="4 4">
				<path d="M2 6 H42" style="` + style + `"/>
			</g>
		</svg>`)
		img, err := Render(source, Options{Width: 44, Height: 12})
		if err != nil {
			t.Fatalf("Render(style=%q): %v", style, err)
		}
		return img
	}
	assertSame := func(name string, got, want *image.RGBA) {
		t.Helper()
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("%s: rendered pixels differ", name)
		}
	}

	t.Run("mutual dependency cycle uses outer fallback", func(t *testing.T) {
		got := render(`--dash-a: var(--dash-b); --dash-b: var(--dash-a); stroke-dasharray: var(--dash-a, 2 2)`)
		want := render(`stroke-dasharray: 2 2`)
		assertSame("mutual cycle fallback", got, want)
	})
	t.Run("fallback dependency participates in cycle detection", func(t *testing.T) {
		got := render(`--dash-a: 2 2; --dash-b: var(--dash-a, var(--dash-b)); stroke-dasharray: var(--dash-b, 6 2)`)
		want := render(`stroke-dasharray: 6 2`)
		assertSame("fallback self-cycle invalidates custom property", got, want)
	})
	t.Run("nested fallback resolves when primary is missing", func(t *testing.T) {
		got := render(`stroke-dasharray: var(--missing-a, var(--missing-b, 2 2))`)
		want := render(`stroke-dasharray: 2 2`)
		assertSame("nested fallback", got, want)
	})
}

// L1899: author-origin revert reaches the property's initial value when
// user/UA origin declarations are outside the renderer's cascade model.
func TestSVGStrokeRevertUsesInitialValues(t *testing.T) {
	parent := svgStyle{
		lineCap: "round",
		lineJoin: "bevel",
		miterLimit: 9,
	}
	for _, tc := range []struct {
		name, declaration string
		want string
		read func(svgStyle) string
	}{
		{name: "linecap direct revert", declaration: "stroke-linecap: revert", want: "butt", read: func(s svgStyle) string { return s.lineCap }},
		{name: "linecap var fallback revert", declaration: "stroke-linecap: var(--missing, revert)", want: "butt", read: func(s svgStyle) string { return s.lineCap }},
		{name: "linejoin direct revert", declaration: "stroke-linejoin: revert", want: "miter", read: func(s svgStyle) string { return s.lineJoin }},
		{name: "linejoin var fallback revert", declaration: "stroke-linejoin: var(--missing, revert)", want: "miter", read: func(s svgStyle) string { return s.lineJoin }},
		{name: "miterlimit direct revert", declaration: "stroke-miterlimit: revert", want: "4", read: func(s svgStyle) string { return strconv.FormatFloat(s.miterLimit, 'f', -1, 64) }},
		{name: "miterlimit var fallback revert", declaration: "stroke-miterlimit: var(--missing, revert)", want: "4", read: func(s svgStyle) string { return strconv.FormatFloat(s.miterLimit, 'f', -1, 64) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{
				name: "path",
				namespaceURI: svgNamespaceURI,
				attrs: map[string]string{"style": tc.declaration},
			}
			got := tc.read(styleFor(node, parent))
			if got != tc.want {
				t.Fatalf("computed value = %q, want initial value %q", got, tc.want)
			}
		})
	}
}

// L1900: revert-layer removes declarations from the current layer/inline
// step only within the same importance tier.
func TestCSSRevertLayerPreservesOtherImportanceTier(t *testing.T) {
	identity := func(value string) (string, bool) { return value, true }
	t.Run("important stylesheet rollback retains same-layer normal declaration", func(t *testing.T) {
		got, ok := resolveCSSCascadeCandidates([]cssCascadeCandidate{
			{value: "revert-layer", important: true, layer: "theme", layerRank: 2, ids: 1},
			{value: "normal-theme", important: false, layer: "theme", layerRank: 2, ids: 1},
		}, identity)
		if !ok || got.value != "normal-theme" {
			t.Fatalf("revert-layer result = (%q, %v), want normal-theme", got.value, ok)
		}
	})
	t.Run("important inline rollback retains normal inline declaration", func(t *testing.T) {
		got, ok := resolveCSSCascadeCandidates([]cssCascadeCandidate{
			{value: "revert-layer", important: true, inline: true, layer: "", layerRank: -1, declarationOrder: 1},
			{value: "normal-inline", important: false, inline: true, layer: "", layerRank: 1, declarationOrder: 0},
		}, identity)
		if !ok || got.value != "normal-inline" {
			t.Fatalf("inline revert-layer result = (%q, %v), want normal-inline", got.value, ok)
		}
	})
	t.Run("important inline rollback exposes stylesheet important before normal inline", func(t *testing.T) {
		got, ok := resolveCSSCascadeCandidates([]cssCascadeCandidate{
			{value: "revert-layer", important: true, inline: true, layer: "", layerRank: -1, declarationOrder: 1},
			{value: "normal-inline", important: false, inline: true, layer: "", layerRank: 1, declarationOrder: 0},
			{value: "important-sheet", important: true, layer: "base", layerRank: 1, ids: 1},
		}, identity)
		if !ok || got.value != "important-sheet" {
			t.Fatalf("inline revert-layer result = (%q, %v), want important-sheet", got.value, ok)
		}
	})
}


// L1901: custom-property revert-layer rollback preserves the opposite
// importance tier, just like the ordinary-property cascade.
func TestSVGCustomPropertyRevertLayerPreservesOtherImportanceTier(t *testing.T) {
	render := func(stylesheet, groupStyle string) *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="12">
			<style>` + stylesheet + `</style>
			<g style="` + groupStyle + `"><path d="M2 6 H34" style="path-length: var(--pl, 3px)"
			 fill="none" stroke="black" stroke-width="2" stroke-dasharray="2 2"/></g>
		</svg>`)
		img, err := Render(source, Options{Width: 36, Height: 12})
		if err != nil { t.Fatalf("Render custom-property revert-layer fixture: %v", err) }
		return img
	}
	t.Run("important stylesheet rollback retains normal declaration in same layer", func(t *testing.T) {
		baseline := render(`@layer theme { g { --pl: 5px; } }`, "")
		got := render(`@layer theme {
			g { --pl: 5px; }
			g { --pl: revert-layer !important; }
		}`, "")
		if !bytes.Equal(got.Pix, baseline.Pix) {
			t.Fatal("important stylesheet rollback discarded the normal declaration in the same layer")
		}
	})
	t.Run("important inline rollback retains normal stylesheet declaration", func(t *testing.T) {
		baseline := render(`@layer theme { g { --pl: 5px; } }`, "")
		got := render(`@layer theme { g { --pl: 5px; } }`, "--pl: revert-layer !important")
		if !bytes.Equal(got.Pix, baseline.Pix) {
			t.Fatal("important inline rollback discarded the normal stylesheet declaration")
		}
	})
}


// L1902: custom-property CSS-wide keywords preserve their computed-value
// inheritance and guaranteed-invalid initial/revert behavior.
func TestSVGCustomPropertyCSSWideKeywordMatrix(t *testing.T) {
	render := func(parentStyle, childStyle, stylesheet string) *image.RGBA {
		t.Helper()
		style := ""
		if childStyle != "" { style = ` style="` + childStyle + `"` }
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="44" height="12">
			<style>` + stylesheet + `</style>
			<g style="` + parentStyle + `" fill="none" stroke="black" stroke-width="4" stroke-linecap="butt">
				<path d="M2 6 H42" ` + style + ` stroke-dasharray="var(--dash, 6 2)"/>
			</g>
		</svg>`)
		img, err := Render(source, Options{Width: 44, Height: 12})
		if err != nil { t.Fatalf("Render(parent=%q child=%q): %v", parentStyle, childStyle, err) }
		return img
	}
	assertSame := func(name string, got, want *image.RGBA) {
		t.Helper()
		if !bytes.Equal(got.Pix, want.Pix) { t.Fatalf("%s: rendered pixels differ", name) }
	}
	parent := "--dash: 2 2"
	inherited := render(parent, "", "")
	inheritedBaseline := render(parent, "stroke-dasharray: 2 2", "")
	invalidBaseline := render(parent, "stroke-dasharray: 6 2", "")
	assertSame("inheritance baseline", inherited, inheritedBaseline)

	for _, keyword := range []string{"inherit", "unset"} {
		t.Run(keyword+" inherits the parent computed custom property", func(t *testing.T) {
			got := render(parent, "--dash: "+keyword, "")
			assertSame(keyword, got, inheritedBaseline)
		})
	}
	t.Run("initial becomes guaranteed-invalid and uses var fallback", func(t *testing.T) {
		got := render(parent, "--dash: initial", "")
		assertSame("initial", got, invalidBaseline)
	})
	t.Run("revert inherits parent computed custom property", func(t *testing.T) {
		got := render(parent, "--dash: revert", "")
		assertSame("revert", got, inheritedBaseline)
	})
	t.Run("CSS-wide keywords are ASCII case-insensitive", func(t *testing.T) {
		got := render(parent, "--dash: INITIAL", "")
		assertSame("uppercase initial", got, invalidBaseline)
	})
	t.Run("revert-layer exposes the preceding cascade layer", func(t *testing.T) {
		got := render("", "", `@layer base, theme;
			@layer base { g { --dash: 2 2; } }
			@layer theme { g { --dash: revert-layer; } }`)
		assertSame("layer rollback", got, inheritedBaseline)
	})
}


// L1903: CSS-wide keywords supplied by var() fallbacks are interpreted at
// computed-value time, while a custom property's own initial value is invalid.
func TestSVGStrokeLinecapCSSWideKeywordVarFallbacks(t *testing.T) {
	parent := svgStyle{lineCap: "round"}
	for _, tc := range []struct {
		name, declaration, want string
	}{
		{name: "fallback initial", declaration: "stroke-linecap: var(--missing, initial)", want: "butt"},
		{name: "fallback inherit", declaration: "stroke-linecap: var(--missing, inherit)", want: "round"},
		{name: "fallback unset", declaration: "stroke-linecap: var(--missing, unset)", want: "round"},
		{name: "fallback revert", declaration: "stroke-linecap: var(--missing, revert)", want: "butt"},
		{name: "fallback keyword case folding", declaration: "stroke-linecap: var(--missing, INITIAL)", want: "butt"},
		{name: "custom property initial activates fallback", declaration: "--cap: initial; stroke-linecap: var(--cap, round)", want: "round"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{
				name: "path", namespaceURI: svgNamespaceURI,
				attrs: map[string]string{"style": tc.declaration},
			}
			got := styleFor(node, parent).lineCap
			if got != tc.want {
				t.Fatalf("computed stroke-linecap = %q, want %q", got, tc.want)
			}
		})
	}
}


// L1908: stop properties retain cascade candidates until var() substitution.
 
// L1909: gradient-stop rollback must preserve stylesheet-layer metadata,
// currentColor context, and the explicit-inherit template host boundary.
func TestSVGGradientStopLayerRollbackAndCurrentColor(t *testing.T) {
	root := &svgNode{name: "svg", namespaceURI: svgNamespaceURI}
	root.children = []*svgNode{{
		name: "style", namespaceURI: svgNamespaceURI, parent: root,
		text: "@layer base, override; " +
			"@layer base { #target { stop-color: red; stop-opacity: 0.25; } } " +
			"@layer override { #target { stop-color: var(--missing, revert-layer); stop-opacity: var(--missing, revert-layer); } }",
	}}
	stop := &svgNode{name: "stop", namespaceURI: svgNamespaceURI,
		attrs: map[string]string{"id": "target"}, parent: root}
	got, _ := computedGradientStopRGBA(stop, [4]float64{0, 0, 0, 1}, nil)
	if got != ([4]float64{1, 0, 0, 1}) {
		t.Fatalf("stop-color after layered rollback = %v, want opaque red", got)
	}
	if opacity := computedGradientStopOpacity(stop, nil); opacity != 0.25 {
		t.Fatalf("stop-opacity after layered rollback = %v, want 0.25", opacity)
	}

	current := [4]float64{0.2, 0.4, 0.8, 1}
	stop.attrs["style"] = "stop-color: var(--missing, currentColor)"
	got, _ = computedGradientStopRGBA(stop, current, nil)
	if got != current {
		t.Fatalf("var()-fallback currentColor = %v, want %v", got, current)
	}
}

func TestSVGGradientStopExplicitInheritUsesTemplateHostBoundary(t *testing.T) {
	host := &svgNode{name: "linearGradient", namespaceURI: svgNamespaceURI,
		attrs: map[string]string{"style": "stop-color: blue; stop-opacity: 0.4"}}
	template := &svgNode{name: "linearGradient", namespaceURI: svgNamespaceURI}
	stop := &svgNode{name: "stop", namespaceURI: svgNamespaceURI,
		attrs: map[string]string{"style": "stop-color: inherit; stop-opacity: inherit"}, parent: template}
	scope := []cssCustomPropertyScope{{host: host, targetRoot: template}}
	got, _ := computedGradientStopRGBA(stop, [4]float64{0, 0, 0, 1}, scope)
	if got != ([4]float64{0, 0, 1, 1}) {
		t.Fatalf("template-host inherited stop-color = %v, want opaque blue", got)
	}
	if opacity := computedGradientStopOpacity(stop, scope); opacity != 0.4 {
		t.Fatalf("template-host inherited stop-opacity = %v, want 0.4", opacity)
	}
}

func TestSVGGradientStopCascadeRollback(t *testing.T) {
	black := [4]float64{0, 0, 0, 1}
	red := [4]float64{1, 0, 0, 1}
	blue := [4]float64{0, 0, 1, 1}
	for _, tc := range []struct {
		name, style string
		want [4]float64
		opacity float64
	}{
		{"inline rollback exposes presentation hints", "stop-color: var(--missing, revert-layer); stop-opacity: var(--missing, revert-layer)", red, 0.25},
		{"author revert reaches initial", "stop-color: revert; stop-opacity: revert", black, 1},
		{"variable revert reaches initial", "stop-color: var(--missing, revert); stop-opacity: var(--missing, revert)", black, 1},
		{"invalid substitution does not expose hints", "stop-color: var(--missing); stop-opacity: var(--missing)", black, 1},
		{"ordinary override", "stop-color: blue; stop-opacity: 0.75", blue, 0.75},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := &svgNode{name: "stop", namespaceURI: svgNamespaceURI,
				attrs: map[string]string{"stop-color": "red", "stop-opacity": "0.25", "style": tc.style}}
			got, _ := computedGradientStopRGBA(n, black, nil)
			if got != tc.want { t.Fatalf("stop color = %v, want %v", got, tc.want) }
			if got := computedGradientStopOpacity(n, nil); got != tc.opacity {
				t.Fatalf("stop opacity = %v, want %v", got, tc.opacity)
			}
		})
	}
}


func TestSVGPaintServerCustomPropertyResolvesInDocumentURIContext(t *testing.T) {
	const baseURI = "https://example.test/art.svg"
	render := func(t *testing.T, customProperty, consumerAttrs string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" style="--paint: ` + customProperty + `">
			<defs><linearGradient id="paint"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="red"/></linearGradient></defs>
			<rect width="12" height="6" ` + consumerAttrs + `/>
		</svg>`)
		img, err := Render(source, Options{Width: 12, Height: 6, BaseURI: baseURI})
		if err != nil {
			t.Fatalf("Render custom-property paint %q: %v", customProperty, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	t.Run("absolute URI to current document resolves Gradient", func(t *testing.T) {
		got := render(t, "url(https://example.test/art.svg#paint)", `style="fill: var(--paint) blue"`)
		want := render(t, "url(#paint)", `style="fill: var(--paint) blue"`)
		if !bytes.Equal(got, want) {
			t.Fatal("same-document absolute URI supplied through var() did not resolve to the local Gradient")
		}
	})

	t.Run("XML Base externalizes fragment and uses fallback", func(t *testing.T) {
		got := render(t, "url(#paint)", `xml:base="https://cdn.example.test/other.svg" style="fill: var(--paint) blue"`)
		want := render(t, "url(#missing)", `style="fill: var(--paint) blue"`)
		if !bytes.Equal(got, want) {
			t.Fatal("fragment under external XML Base incorrectly resolved to the local Gradient instead of using fallback")
		}
	})
}


func TestSVGPaintServerCustomPropertyResolvesInStrokeDocumentURIContext(t *testing.T) {
	const baseURI = "https://example.test/art.svg"
	render := func(t *testing.T, customProperty, consumerAttrs string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" style="--paint: ` + customProperty + `">
			<defs><linearGradient id="paint"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="red"/></linearGradient></defs>
			<path d="M1 3 H11" fill="none" ` + consumerAttrs + `/>
		</svg>`)
		img, err := Render(source, Options{Width: 12, Height: 6, BaseURI: baseURI})
		if err != nil { t.Fatalf("Render custom-property stroke %q: %v", customProperty, err) }
		return append([]byte(nil), img.Pix...)
	}

	t.Run("absolute same-document URI supplied through var resolves Gradient", func(t *testing.T) {
		got := render(t, "url(https://example.test/art.svg#paint)", `style="stroke: var(--paint) blue; stroke-width: 3"`)
		want := render(t, "url(#paint)", `style="stroke: var(--paint) blue; stroke-width: 3"`)
		if !bytes.Equal(got, want) {
			t.Fatal("same-document absolute URI supplied through var() did not resolve to the local stroke Gradient")
		}
	})

	t.Run("external XML Base rejects local Gradient and uses stroke fallback", func(t *testing.T) {
		got := render(t, "url(#paint)", `xml:base="https://cdn.example.test/other.svg" style="stroke: var(--paint) blue; stroke-width: 3"`)
		want := render(t, "url(#missing)", `style="stroke: var(--paint) blue; stroke-width: 3"`)
		if !bytes.Equal(got, want) {
			t.Fatal("stroke fragment under external XML Base incorrectly resolved to the local Gradient instead of using fallback")
		}
	})
}
