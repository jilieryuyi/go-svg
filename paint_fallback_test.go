package svg2image

import (
	"image/color"
	"testing"
)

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
