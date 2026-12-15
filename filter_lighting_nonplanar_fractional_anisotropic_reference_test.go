package svg2image

import (
	"image"
	"math"
	"testing"
)

// lightingTestBilinearAlpha independently evaluates a pixel-center bilinear
// sample. The fixture used below keeps every requested coordinate in bounds.
func lightingTestBilinearAlpha(src *image.RGBA, x, y float64) float64 {
	fx, fy := x-0.5, y-0.5
	x0, y0 := int(math.Floor(fx)), int(math.Floor(fy))
	tx, ty := fx-float64(x0), fy-float64(y0)
	alpha := func(px, py int) float64 {
		return float64(src.RGBAAt(px, py).A) / 255
	}
	a := alpha(x0, y0)*(1-tx) + alpha(x0+1, y0)*tx
	b := alpha(x0, y0+1)*(1-tx) + alpha(x0+1, y0+1)*tx
	return a*(1-ty) + b*ty
}

func TestSVGFilterSurfaceNormalNonPlanarFractionalAnisotropicReference(t *testing.T) {
	bounds := image.Rect(3, 5, 14, 16)
	src := image.NewRGBA(bounds)
	// A quantized bilinear surface includes a cross term, so its local
	// gradient varies with position and cannot pass by comparing two
	// sampling distances against each other.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			u, v := float64(x-bounds.Min.X), float64(y-bounds.Min.Y)
			alpha := 35 + 5*u + 3*v + 2*u*v
			setLightingAlpha(src, x, y, uint8(alpha))
		}
	}

	const (
		x, y = 8, 10
		kx, ky = 0.65, 1.35
		surfaceScale = 2.25
	)
	transforms := []struct {
		name string
		m matrix
	}{
		{"identity", matrix{a: 1, d: 1}},
		{"rotation", matrix{a: 0, b: 1, c: -1, d: 0}},
		{"non-uniform-scale", matrix{a: 2, d: 0.5}},
		{"shear", matrix{a: 1, b: 0.4, c: 0.7, d: 1}},
	}
	for _, test := range transforms {
		t.Run(test.name, func(t *testing.T) {
			m := test.m
			var sumX, sumY float64
			for row := -1; row <= 1; row++ {
				for col := -1; col <= 1; col++ {
					sx := float64(x) + 0.5 + float64(col)*m.a*kx + float64(row)*m.c*ky
					sy := float64(y) + 0.5 + float64(col)*m.b*kx + float64(row)*m.d*ky
					sample := lightingTestBilinearAlpha(src, sx, sy)
					wx := []float64{1, 2, 1}[row+1] * []float64{-1, 0, 1}[col+1]
					wy := []float64{-1, 0, 1}[row+1] * []float64{1, 2, 1}[col+1]
					sumX += wx * sample
					sumY += wy * sample
				}
			}
			du := surfaceScale * sumX / (4 * kx)
			dv := surfaceScale * sumY / (4 * ky)
			got, err := svgFilterSurfaceNormalForTransform(src, x, y, surfaceScale, kx, ky, m)
			if err != nil {
				t.Fatal(err)
			}
			det := m.a*m.d - m.b*m.c
			gx := (m.d*du - m.b*dv) / det
			gy := (-m.c*du + m.a*dv) / det
			want, ok := (svgFilterVector3{x: -gx, y: -gy, z: 1}).normalized()
			if !ok {
				t.Fatal("failed to normalize independently calculated normal")
			}
			if math.Abs(got.x-want.x) > 1e-12 ||
				math.Abs(got.y-want.y) > 1e-12 ||
				math.Abs(got.z-want.z) > 1e-12 {
				t.Fatalf("normal = %+v, independently calculated reference = %+v (du=%v dv=%v)", got, want, du, dv)
			}
		})
	}
	transforms := []struct {
		name string
		m matrix
	}{
		{"identity", matrix{a: 1, d: 1}},
		{"rotation", matrix{a: 0, b: 1, c: -1, d: 0}},
		{"non-uniform-scale", matrix{a: 2, d: 0.5}},
		{"shear", matrix{a: 1, b: 0.4, c: 0.7, d: 1}},
	}
	for _, test := range transforms {
		t.Run(test.name, func(t *testing.T) {
			m := test.m
			got, err := svgFilterSurfaceNormalForTransform(src, x, y, surfaceScale, kx, ky, m)
			if err != nil {
				t.Fatal(err)
			}
			det := m.a*m.d - m.b*m.c
			gx := (m.d*du - m.b*dv) / det
			gy := (-m.c*du + m.a*dv) / det
			want, ok := (svgFilterVector3{x: -gx, y: -gy, z: 1}).normalized()
			if !ok {
				t.Fatal("failed to normalize independently calculated normal")
			}
			if math.Abs(got.x-want.x) > 1e-12 ||
				math.Abs(got.y-want.y) > 1e-12 ||
				math.Abs(got.z-want.z) > 1e-12 {
				t.Fatalf("normal = %+v, independently calculated reference = %+v (du=%v dv=%v)", got, want, du, dv)
			}
		})
	}
}
