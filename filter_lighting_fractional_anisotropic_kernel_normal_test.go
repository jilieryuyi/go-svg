package svg2image

import (
	"image"
	"math"
	"testing"
)

func TestSVGFilterSurfaceNormalFractionalAnisotropicKernelsPreservePlanarGradient(t *testing.T) {
	bounds := image.Rect(7, 11, 14, 18)
	src := image.NewRGBA(bounds)
	const alphaX, alphaY = 15, 10
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			setLightingAlpha(src, x, y, uint8(20+(x-bounds.Min.X)*alphaX+(y-bounds.Min.Y)*alphaY))
		}
	}

	positions := []struct {
		name string
		x, y int
	}{
		{"top-left", bounds.Min.X, bounds.Min.Y},
		{"top", bounds.Min.X + 3, bounds.Min.Y},
		{"top-right", bounds.Max.X - 1, bounds.Min.Y},
		{"left", bounds.Min.X, bounds.Min.Y + 3},
		{"interior", bounds.Min.X + 3, bounds.Min.Y + 3},
		{"right", bounds.Max.X - 1, bounds.Min.Y + 3},
		{"bottom-left", bounds.Min.X, bounds.Max.Y - 1},
		{"bottom", bounds.Min.X + 3, bounds.Max.Y - 1},
		{"bottom-right", bounds.Max.X - 1, bounds.Max.Y - 1},
	}

	const surfaceScale = 1.7
	for _, position := range positions {
		t.Run(position.name, func(t *testing.T) {
			// A planar alpha field has a constant gradient. Changing the
			// sampling distance must therefore leave its normal unchanged.
			// The fractional, anisotropic offsets exercise bilinear samples
			// while the integer-unit result provides a metamorphic baseline.
			fractional, err := svgFilterSurfaceNormal(src, position.x, position.y, surfaceScale, 0.65, 1.35)
			if err != nil {
				t.Fatal(err)
			}
			unit, err := svgFilterSurfaceNormal(src, position.x, position.y, surfaceScale, 1, 1)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(fractional.x-unit.x) > 1e-12 ||
				math.Abs(fractional.y-unit.y) > 1e-12 ||
				math.Abs(fractional.z-unit.z) > 1e-12 {
				t.Fatalf("fractional anisotropic normal = %+v, unit-kernel normal = %+v", fractional, unit)
			}
		})
	}
}
