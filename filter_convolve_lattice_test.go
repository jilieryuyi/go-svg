package svg2image

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestConvolveMatrixWithUnitLengthUsesAnisotropicAxisSteps(t *testing.T) {
	t.Run("horizontal step", func(t *testing.T) {
		bounds := image.Rect(-2, 5, 3, 6)
		src, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
		for x, value := range []uint8{10, 20, 30, 40, 50} {
			src.SetRGBA(bounds.Min.X+x, 5, color.RGBA{R: value, A: 255})
		}
		convolveMatrixRGBAWithUnitLength(dst, src, []float64{1, 0, 0}, 3, 1,
			1, 0, 1, 0, "duplicate", false,
			matrix{a: 2}, matrix{a: 0, b: 1})
		if got := dst.RGBAAt(-1, 5).R; got != 40 {
			t.Fatalf("horizontal anisotropic sample = %d, want 40 (two raster pixels to the right)", got)
		}
	})

	t.Run("vertical step", func(t *testing.T) {
		bounds := image.Rect(4, -3, 5, 2)
		src, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
		for y, value := range []uint8{10, 20, 30, 40, 50} {
			src.SetRGBA(4, bounds.Min.Y+y, color.RGBA{R: value, A: 255})
		}
		convolveMatrixRGBAWithUnitLength(dst, src, []float64{1, 0, 0}, 1, 3,
			1, 0, 0, 1, "duplicate", false,
			matrix{a: 1, b: 0}, matrix{a: 0, b: 2})
		if got := dst.RGBAAt(4, -2).R; got != 40 {
			t.Fatalf("vertical anisotropic sample = %d, want 40 (two raster pixels down)", got)
		}
	})
}

func TestConvolveMatrixWithUnitLengthInterpolatesFractionalAxisSteps(t *testing.T) {
	t.Run("fractional horizontal step", func(t *testing.T) {
		bounds := image.Rect(-2, 7, 3, 8)
		src, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
		for x, value := range []uint8{10, 20, 30, 40, 50} {
			src.SetRGBA(bounds.Min.X+x, 7, color.RGBA{R: value, A: 255})
		}
		convolveMatrixRGBAWithUnitLength(dst, src, []float64{1, 0, 0}, 3, 1,
			1, 0, 1, 0, "duplicate", false,
			matrix{a: 1.5}, matrix{a: 0, b: 1})
		if got := dst.RGBAAt(-1, 7).R; got != 35 {
			t.Fatalf("fractional horizontal sample = %d, want 35", got)
		}
	})

	t.Run("fractional vertical step", func(t *testing.T) {
		bounds := image.Rect(6, -3, 7, 2)
		src, dst := image.NewRGBA(bounds), image.NewRGBA(bounds)
		for y, value := range []uint8{10, 20, 30, 40, 50} {
			src.SetRGBA(6, bounds.Min.Y+y, color.RGBA{R: value, A: 255})
		}
		convolveMatrixRGBAWithUnitLength(dst, src, []float64{1, 0, 0}, 1, 3,
			1, 0, 0, 1, "duplicate", false,
			matrix{a: 1, b: 0}, matrix{a: 0, b: 1.5})
		if got := dst.RGBAAt(6, -2).R; got != 35 {
			t.Fatalf("fractional vertical sample = %d, want 35", got)
		}
	})
}


func TestConvolveSamplingLatticeIsInvariantUnderRasterTranslation(t *testing.T) {
	bounds := image.Rect(-7, 11, 9, 23)
	transform := matrix{a: 1.25, b: 0.35, c: -0.2, d: 0.8, e: 13, f: -4}
	base, err := newSVGFilterLightingSamplingLattice(bounds, transform, 1.5, 0.75)
	if err != nil {
		t.Fatalf("construct base lattice: %v", err)
	}

	const shiftX, shiftY = 19, -13
	shiftedBounds := bounds.Add(image.Pt(shiftX, shiftY))
	shiftedTransform := transform
	shiftedTransform.e += shiftX
	shiftedTransform.f += shiftY
	shifted, err := newSVGFilterLightingSamplingLattice(shiftedBounds, shiftedTransform, 1.5, 0.75)
	if err != nil {
		t.Fatalf("construct translated lattice: %v", err)
	}
	if base.bounds != shifted.bounds {
		t.Fatalf("translation changed lattice bounds: base=%v shifted=%v", base.bounds, shifted.bounds)
	}
	if base.latticeToRaster.a != shifted.latticeToRaster.a ||
		base.latticeToRaster.b != shifted.latticeToRaster.b ||
		base.latticeToRaster.c != shifted.latticeToRaster.c ||
		base.latticeToRaster.d != shifted.latticeToRaster.d {
		t.Fatalf("translation changed lattice basis: base=%+v shifted=%+v", base.latticeToRaster, shifted.latticeToRaster)
	}
	if shifted.latticeToRaster.e-base.latticeToRaster.e != shiftX ||
		shifted.latticeToRaster.f-base.latticeToRaster.f != shiftY {
		t.Fatalf("raster translation was not preserved: base=%+v shifted=%+v", base.latticeToRaster, shifted.latticeToRaster)
	}

	baseX, baseY := base.rasterToLattice.point(float64(bounds.Min.X)+0.5, float64(bounds.Min.Y)+0.5)
	shiftXPoint, shiftYPoint := shifted.rasterToLattice.point(float64(shiftedBounds.Min.X)+0.5, float64(shiftedBounds.Min.Y)+0.5)
	if math.Abs(baseX-shiftXPoint) > 1e-9 || math.Abs(baseY-shiftYPoint) > 1e-9 {
		t.Fatalf("translated raster origin changed lattice phase: base=(%g,%g) shifted=(%g,%g)", baseX, baseY, shiftXPoint, shiftYPoint)
	}
	if math.Abs(baseX-0.5) > 1e-9 || math.Abs(baseY-0.5) > 1e-9 {
		t.Fatalf("lattice does not anchor its first pixel center: got (%g,%g), want (0.5,0.5)", baseX, baseY)
	}
}

func TestConvolveSamplingLatticeAffineRoundTrip(t *testing.T) {
	bounds := image.Rect(-5, 8, 12, 21)
	transform := matrix{a: 0.8, b: 0.6, c: -0.45, d: 1.1, e: 7, f: -9}
	lattice, err := newSVGFilterLightingSamplingLattice(bounds, transform, 1.25, 0.6)
	if err != nil {
		t.Fatalf("construct rotated/sheared lattice: %v", err)
	}

	points := [][2]float64{
		{float64(bounds.Min.X) + 0.5, float64(bounds.Min.Y) + 0.5},
		{float64(bounds.Max.X) - 0.5, float64(bounds.Min.Y) + 0.5},
		{float64(bounds.Min.X) + 0.5, float64(bounds.Max.Y) - 0.5},
		{float64(bounds.Max.X) - 0.5, float64(bounds.Max.Y) - 0.5},
		{1.25, 13.75},
	}
	for _, point := range points {
		lx, ly := lattice.rasterToLattice.point(point[0], point[1])
		rx, ry := lattice.latticeToRaster.point(lx, ly)
		if math.Abs(rx-point[0]) > 1e-8 || math.Abs(ry-point[1]) > 1e-8 {
			t.Errorf("affine lattice round trip (%g,%g) -> (%g,%g) -> (%g,%g)", point[0], point[1], lx, ly, rx, ry)
		}
	}
}
