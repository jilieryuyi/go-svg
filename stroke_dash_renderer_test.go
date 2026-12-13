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
	style := svgStyle{dashArray: []float64{1, 1}, lineCap: "butt", lineJoin: "round", miterLimit: 4}
	drawStyledPolyline(dst, []image.Point{{1, 4}, {7, 4}}, false, color.White, 2, style)
	if dst.RGBAAt(1, 4).A == 0 {
		t.Fatal("expected first dash to render")
	}
	if dst.RGBAAt(2, 4).A != 0 {
		t.Fatal("expected dash gap to remain transparent")
	}
}

func TestClosedDashWithoutGapsUsesJoinAtSeam(t *testing.T) {
	floatPath := []pathPoint{{2, 2}, {10, 2}, {10, 10}, {2, 10}}
	floatSolid := image.NewRGBA(image.Rect(0, 0, 14, 14))
	floatDashed := image.NewRGBA(image.Rect(0, 0, 14, 14))
	solidStyle := svgStyle{lineCap: "round", lineJoin: "miter", miterLimit: 4}
	dashedStyle := solidStyle
	dashedStyle.dashArray = []float64{100, 10}
	drawStyledPolylineFloat(floatSolid, floatPath, true, color.White, 4, solidStyle)
	drawStyledPolylineFloat(floatDashed, floatPath, true, color.White, 4, dashedStyle)
	if string(floatSolid.Pix) != string(floatDashed.Pix) {
		t.Fatal("fully dashed closed float stroke differs from solid closed stroke")
	}

	intPath := []image.Point{{2, 2}, {10, 2}, {10, 10}, {2, 10}}
	intSolid := image.NewRGBA(image.Rect(0, 0, 14, 14))
	intDashed := image.NewRGBA(image.Rect(0, 0, 14, 14))
	drawStyledPolyline(intSolid, intPath, true, color.White, 4, solidStyle)
	drawStyledPolyline(intDashed, intPath, true, color.White, 4, dashedStyle)
	if string(intSolid.Pix) != string(intDashed.Pix) {
		t.Fatal("fully dashed closed integer stroke differs from solid closed stroke")
	}
}
