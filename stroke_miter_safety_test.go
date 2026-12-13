package svg2image

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestStrokeMiterPointRejectsUnstableGeometry(t *testing.T) {
	vertex := pathPoint{0, 0}
	p1 := pathPoint{0, 1}
	p2 := pathPoint{1, 0}
	tests := []struct {
		name string
		r, limit float64
		ax, ay, bx, by float64
	}{
		{name: "zero radius", r: 0, limit: 4, ax: 1, by: 1},
		{name: "infinite radius", r: math.Inf(1), limit: 4, ax: 1, by: 1},
		{name: "nan limit", r: 1, limit: math.NaN(), ax: 1, by: 1},
		{name: "infinite limit", r: 1, limit: math.Inf(1), ax: 1, by: 1},
		{name: "parallel edges", r: 1, limit: 4, ax: 1, bx: 1},
		{name: "near parallel edges", r: 1, limit: 4, ax: 1, ay: 1e-15, bx: 1, by: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if point, ok := strokeMiterPoint(vertex, p1, p2, tt.ax, tt.ay, tt.bx, tt.by, tt.r, tt.limit); ok {
				t.Fatalf("unexpected miter point %#v for unstable geometry", point)
			}
		})
	}
}

func TestStrokeMiterPointHonorsLimitAndAllowsValidCorner(t *testing.T) {
	vertex := pathPoint{0, 0}
	p1 := pathPoint{0, 1}
	p2 := pathPoint{1, 0}
	point, ok := strokeMiterPoint(vertex, p1, p2, 1, 0, 0, 1, 1, 4)
	if !ok {
		t.Fatal("expected a valid right-angle miter")
	}
	if math.IsNaN(point.x) || math.IsInf(point.x, 0) || math.IsNaN(point.y) || math.IsInf(point.y, 0) {
		t.Fatalf("miter point is not finite: %#v", point)
	}
	if _, ok := strokeMiterPoint(vertex, p1, p2, 1, 0, 0, 1, 1, 0.5); ok {
		t.Fatal("miter exceeding limit should fall back to bevel")
	}
}

func TestDrawFloatStrokeJoinIgnoresNonFiniteWidth(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	points := []pathPoint{{1, 1}, {4, 1}, {4, 4}}
	for _, width := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		drawFloatStrokeJoin(dst, points[0], points[1], points[2], color.White, width, "miter", 4)
	}
	for i, value := range dst.Pix {
		if value != 0 {
			t.Fatalf("non-finite stroke width modified destination at byte %d", i)
		}
	}
}
