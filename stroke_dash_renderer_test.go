package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestStyledPolylineDashUsesBoundedSplitter(t *testing.T) {
	for _, tc := range []struct {
		name string
		draw func(*image.RGBA, []pathPoint, bool, color.Color, float64, svgStyle)
	}{
		{
			name: "float",
			draw: drawStyledPolylineFloat,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
			style := svgStyle{dashArray: []float64{1e-12, 1e-12}, lineCap: "round", lineJoin: "round", miterLimit: 4}
			tc.draw(dst, []pathPoint{{1, 4}, {1 + 4e-12, 4}}, false, color.White, 2, style)
		})
	}
}

func TestIntegerStyledPolylineDashUsesBoundedSplitter(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	style := svgStyle{dashArray: []float64{1, 1}, lineCap: "round", lineJoin: "round", miterLimit: 4}
	drawStyledPolyline(dst, []image.Point{{1, 4}, {7, 4}}, false, color.White, 2, style)
	if dst.RGBAAt(1, 4).A == 0 {
		t.Fatal("expected first dash to render")
	}
	if dst.RGBAAt(3, 4).A != 0 {
		t.Fatal("expected dash gap to remain transparent")
	}
}
