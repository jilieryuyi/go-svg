package svg2image

import (
	"image/color"
	"testing"
)

func TestSystemColorValuesUseInheritedComputedColorWhenUnsupported(t *testing.T) {
	parent := svgStyle{
		currentColor: color.RGBA{R: 210, A: 255},
		fill:         color.RGBA{G: 190, A: 255},
		stroke:       color.RGBA{B: 170, A: 255},
	}
	child := &svgNode{attrs: map[string]string{
		"color":  "CanvasText",
		"fill":   "AccentColor",
		"stroke": "VisitedText",
	}}

	got := styleFor(child, parent)
	for name, pair := range map[string][2]color.Color{
		"color":  {got.currentColor, parent.currentColor},
		"fill":   {got.fill, parent.fill},
		"stroke": {got.stroke, parent.stroke},
	} {
		actual := color.NRGBAModel.Convert(pair[0]).(color.NRGBA)
		want := color.NRGBAModel.Convert(pair[1]).(color.NRGBA)
		if actual != want {
			t.Errorf("%s computed color = %#v, want inherited %#v", name, actual, want)
		}
	}
}

func TestUnsupportedSystemColorIsNotAcceptedAsSVG2PaintFallback(t *testing.T) {
	if got := parsePaintColor("CanvasText", color.Black); got != nil {
		t.Fatalf("parsePaintColor(system color) = %#v, want nil without a color-scheme context", got)
	}
	if reference, fallback, valid := parseSVGPaintReference("url(#paint) CanvasText", color.Black); valid {
		t.Fatalf("parseSVGPaintReference returned (%q, %#v, true); unsupported system-color fallback must invalidate the declaration", reference, fallback)
	}
}
