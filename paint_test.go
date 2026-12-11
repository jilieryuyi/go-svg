package svg2image

import (
	"image"
	"image/color"
	"testing"
)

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

func TestResolveSVGPaintSelectsGradientAndSolid(t *testing.T) {
	solid := color.NRGBA{R: 1, G: 2, B: 3, A: 255}
	style := svgStyle{fill: solid}
	if _, ok := resolveSVGPaint(style, nil).(solidSVGPaint); !ok {
		t.Fatal("solid fill did not resolve to solidSVGPaint")
	}
	gradient := &svgGradient{kind: "linearGradient", stops: []gradientStop{{offset: 0, col: color.NRGBA{A: 255}}}}
	style.fillRef = "paint"
	if got, ok := resolveSVGPaint(style, map[string]*svgGradient{"paint": gradient}).(gradientSVGPaint); !ok || got.gradient != gradient {
		t.Fatal("gradient reference did not resolve to gradientSVGPaint")
	}
	style.fillRef = "missing"
	if _, ok := resolveSVGPaint(style, nil).(solidSVGPaint); !ok {
		t.Fatal("unresolved paint reference should retain solid fallback")
	}
	if got := resolveSVGPaint(svgStyle{}, nil); got != nil {
		t.Fatalf("empty style resolved to %#v, want nil", got)
	}
}
