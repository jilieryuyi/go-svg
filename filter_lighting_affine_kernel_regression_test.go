package svg2image

import (
	"image"
	"math"
	"testing"
)

// A planar alpha height field has a constant device-space gradient. Sampling
// it through rotated, sheared and non-uniformly scaled kernel vectors must
// recover that same gradient after the inverse-transpose conversion.
func TestSVGFilterSurfaceNormalFractionalKernelUnitsUnderComposedAffineTransform(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 21, 21))
	for y := 0; y < 21; y++ {
		for x := 0; x < 21; x++ {
			setLightingAlpha(src, x, y, uint8(5*x+3*y))
		}
	}

	want, ok := (svgFilterVector3{
		x: -4 * 5.0 / 255,
		y: -4 * 3.0 / 255,
		z: 1,
	}).normalized()
	if !ok {
		t.Fatal("failed to normalize expected planar surface normal")
	}

	transforms := []struct {
		name string
		m    matrix
	}{
		{"rotation and non-uniform scale", matrix{a: 0, b: 2, c: -3, d: 0}},
		{"shear and non-uniform scale", matrix{a: 1.5, b: 0.4, c: 0.7, d: 2}},
		{"reflection and shear", matrix{a: -1.2, b: 0.3, c: 0.5, d: 1.7}},
	}
	for _, test := range transforms {
		t.Run(test.name, func(t *testing.T) {
			got, err := svgFilterSurfaceNormalForTransform(
				src, 10, 10, 2, 0.75, 1.4, test.m,
			)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got.x-want.x) > 1e-10 ||
				math.Abs(got.y-want.y) > 1e-10 ||
				math.Abs(got.z-want.z) > 1e-10 {
				t.Fatalf("normal = %+v, want affine-invariant planar normal %+v", got, want)
			}
		})
	}
}
