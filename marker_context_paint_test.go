package svg2image

import (
	"image/color"
	"testing"
)

func TestStyleForResolvesMarkerContextPaint(t *testing.T) {
	red:=color.RGBA{R:255,A:255}
	blue:=color.RGBA{B:255,A:255}
	parent:=svgStyle{
		fill:red,
		stroke:blue,
		contextFill:red,
		contextStroke:blue,
	}
	node:=&svgNode{name:"path",attrs:map[string]string{"fill":"context-stroke","stroke":"context-fill"}}
	got:=styleFor(node,parent)
	if got.fill!=blue {t.Fatalf("fill=context-stroke resolved to %#v, want %#v",got.fill,blue)}
	if got.stroke!=red {t.Fatalf("stroke=context-fill resolved to %#v, want %#v",got.stroke,red)}
}

func TestStyleForResolvesMarkerContextPaintReferences(t *testing.T) {
	parent:=svgStyle{fillRef:"paint-server-fill",strokeRef:"paint-server-stroke",contextFillRef:"paint-server-fill",contextStrokeRef:"paint-server-stroke"}
	node:=&svgNode{name:"path",attrs:map[string]string{"fill":"context-fill","stroke":"context-stroke"}}
	got:=styleFor(node,parent)
	if got.fillRef!="paint-server-fill" {t.Fatalf("fill reference = %q",got.fillRef)}
	if got.strokeRef!="paint-server-stroke" {t.Fatalf("stroke reference = %q",got.strokeRef)}
}
