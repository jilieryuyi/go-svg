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


// A planar field has the same analytic normal at every source position. The
// edge/corner stencil selection must therefore remain correct when the
// kernel axes are rotated or reflected, not only when the CTM is identity or
// a mild shear. Use offset image bounds to exercise PixOffset as well.
func TestSVGFilterSurfaceNormalAffineKernelsAtAllOffsetBoundaries(t *testing.T) {
	bounds := image.Rect(-5, 4, 16, 25)
	src := image.NewRGBA(bounds)
	const alphaX, alphaY = 5.0, 3.0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			setLightingAlpha(src, x, y, uint8(alphaX*float64(x-bounds.Min.X)+alphaY*float64(y-bounds.Min.Y)))
		}
	}
	want, ok := (svgFilterVector3{
		x: -4 * alphaX / 255,
		y: -4 * alphaY / 255,
		z: 1,
	}).normalized()
	if !ok {
		t.Fatal("failed to normalize expected planar surface normal")
	}

	positions := []struct {
		name string
		x, y int
	}{
		{"top-left", bounds.Min.X, bounds.Min.Y},
		{"top", 5, bounds.Min.Y},
		{"top-right", bounds.Max.X - 1, bounds.Min.Y},
		{"left", bounds.Min.X, 14},
		{"interior", 5, 14},
		{"right", bounds.Max.X - 1, 14},
		{"bottom-left", bounds.Min.X, bounds.Max.Y - 1},
		{"bottom", 5, bounds.Max.Y - 1},
		{"bottom-right", bounds.Max.X - 1, bounds.Max.Y - 1},
	}
	transforms := []struct {
		name string
		m    matrix
	}{
		{"identity", identity()},
		{"quarter-turn", matrix{a: 0, b: 1, c: -1, d: 0}},
		{"horizontal-reflection", matrix{a: -1, d: 1}},
		{"vertical-reflection", matrix{a: 1, d: -1}},
		{"rotated-reflection", matrix{a: 0, b: 1, c: 1, d: 0}},
		{"30-degree-rotation", matrix{a: 0.8660254037844386, b: 0.5, c: -0.5, d: 0.8660254037844386}},
		{"45-degree-rotation", matrix{a: 0.7071067811865476, b: 0.7071067811865475, c: -0.7071067811865475, d: 0.7071067811865476}},
		{"rotated-anisotropic-scale", matrix{a: 1.7320508075688772, b: 1, c: -0.5, d: 0.8660254037844386}},
		{"rotated-reflection-anisotropic-scale", matrix{a: -1.7320508075688772, b: 1, c: 0.5, d: 0.8660254037844386}},
		{"shear", matrix{a: 1, b: 0.35, c: -0.2, d: 1}},
	}
	kernels := []struct {
		name string
		x, y float64
	}{
		{"fractional-isotropic", 0.5, 0.5},
		{"fractional-anisotropic", 0.5, 1.75},
		{"noninteger-anisotropic", 1.25, 2.5},
	}
	for _, transform := range transforms {
		t.Run(transform.name, func(t *testing.T) {
			for _, kernel := range kernels {
				t.Run(kernel.name, func(t *testing.T) {
					for _, position := range positions {
						t.Run(position.name, func(t *testing.T) {
							got, err := svgFilterSurfaceNormalForTransform(
								src, position.x, position.y, 2, kernel.x, kernel.y, transform.m,
							)
							if err != nil {
								t.Fatal(err)
							}
							if math.Abs(got.x-want.x) > 0.012 ||
								math.Abs(got.y-want.y) > 0.012 ||
								math.Abs(got.z-want.z) > 0.012 {
								t.Fatalf("normal at (%d,%d), kernelUnitLength=(%v,%v), transform=%+v: got %+v, want %+v",
									position.x, position.y, kernel.x, kernel.y, transform.m, got, want)
							}
						})
					}
				})
			}
		})
	}
}
