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

func TestConvolvePrimitiveUnitMatrixMapsObjectBoundingBox(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "3", "y": "5", "width": "12", "height": "7",
		},
	}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "objectBoundingBox"}}
	got, err := convolvePrimitiveUnitMatrix(target, filter, identity(), nil)
	if err != nil {
		t.Fatalf("convolvePrimitiveUnitMatrix: %v", err)
	}
	if got.a != 12 || got.d != 7 || got.e != 3 || got.f != 5 {
		t.Fatalf("objectBoundingBox primitive transform = %+v, want scale(12,7)+translate(3,5)", got)
	}

	// kernelUnitLength values are lengths in primitive user space. Verify
	// their independent X/Y basis vectors are mapped through the object box.
	unitX, unitY := 0.25, 0.5
	stepX := matrix{a: got.a * unitX, b: got.b * unitX}
	stepY := matrix{a: got.c * unitY, b: got.d * unitY}
	if stepX.a != 3 || stepX.b != 0 || stepY.a != 0 || stepY.d != 3.5 {
		t.Fatalf("objectBoundingBox kernel steps = X:%+v Y:%+v, want X=(3,0), Y=(0,3.5)", stepX, stepY)
	}
}

func TestConvolvePrimitiveUnitMatrixPreservesFilterTransform(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "2", "y": "4", "width": "10", "height": "6"},
	}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "objectBoundingBox"}}
	filterTransform := matrix{a: 2, b: 0.5, c: -0.25, d: 3, e: 8, f: -2}
	got, err := convolvePrimitiveUnitMatrix(target, filter, filterTransform, nil)
	if err != nil {
		t.Fatalf("convolvePrimitiveUnitMatrix: %v", err)
	}
	want, err := multiplyFiniteMatrices(filterTransform, matrix{a: 10, d: 6, e: 2, f: 4})
	if err != nil {
		t.Fatalf("construct expected transform: %v", err)
	}
	if math.Abs(got.a-want.a) > 1e-9 || math.Abs(got.b-want.b) > 1e-9 ||
		math.Abs(got.c-want.c) > 1e-9 || math.Abs(got.d-want.d) > 1e-9 ||
		math.Abs(got.e-want.e) > 1e-9 || math.Abs(got.f-want.f) > 1e-9 {
		t.Fatalf("objectBoundingBox transform = %+v, want composed transform %+v", got, want)
	}
}

func TestConvolveLatticeResamplingPreservesTranslatedRasterPixels(t *testing.T) {
	bounds := image.Rect(-3, 6, 2, 9)
	src := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			offset := src.PixOffset(x, y)
			src.Pix[offset] = uint8((x - bounds.Min.X) * 30)
			src.Pix[offset+1] = uint8((y - bounds.Min.Y) * 40)
			src.Pix[offset+2] = 90
			src.Pix[offset+3] = 255
		}
	}
	lattice, err := newSVGFilterLightingSamplingLattice(bounds, matrix{a: 1, d: 1}, 1, 1)
	if err != nil {
		t.Fatalf("construct identity lattice: %v", err)
	}
	latticeInput := image.NewRGBA(lattice.bounds)
	if err := resampleSVGFilterConvolveInput(latticeInput, src, lattice); err != nil {
		t.Fatalf("resample convolve input: %v", err)
	}
	latticeOutput := image.NewRGBA(lattice.bounds)
	copy(latticeOutput.Pix, latticeInput.Pix)
	restored := image.NewRGBA(bounds)
	if err := resampleSVGFilterConvolveOutput(restored, latticeOutput, lattice); err != nil {
		t.Fatalf("restore convolve output: %v", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			got, want := restored.RGBAAt(x, y), src.RGBAAt(x, y)
			if got != want {
				t.Fatalf("identity lattice round trip at (%d,%d) = %#v, want %#v", x, y, got, want)
			}
		}
	}
}


func TestSVGConvolveKernelUnitLengthUsesObjectBoundingBoxPrimitiveUnits(t *testing.T) {
	render := func(kernelUnitLength string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10">
			<defs><filter id="f" primitiveUnits="objectBoundingBox" filterRes="32 20" x="-100%" y="-100%" width="300%" height="300%">
				<feConvolveMatrix order="2 1" kernelMatrix="0 1" targetX="0" targetY="0"
					edgeMode="duplicate" kernelUnitLength="` + kernelUnitLength + `"/>
			</filter></defs>
			<g filter="url(#f)">
				<rect x="2" y="3" width="2" height="4" fill="black"/>
				<rect x="4" y="3" width="2" height="4" fill="white"/>
				<rect x="6" y="3" width="2" height="4" fill="black"/>
				<rect x="8" y="3" width="2" height="4" fill="white"/>
			</g>
		</svg>`)
		img, err := Render(source, Options{Width: 16, Height: 10})
		if err != nil {
			t.Fatalf("Render(kernelUnitLength=%q): %v", kernelUnitLength, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	quarter := render("0.25")
	half := render("0.5")
	if string(quarter) == string(half) {
		t.Fatal("objectBoundingBox kernelUnitLength values 0.25 and 0.5 must map to different device-space sample distances")
	}
}


func TestConvolveLatticeResamplingPreservesTransparentFringe(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 2)
	src := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			src.SetRGBA(x, y, color.RGBA{R: 220, G: 40, B: 10, A: 255})
		}
	}

	// A two-device-pixel lattice step leaves the final device pixel between
	// the last lattice sample and the transparent area beyond the lattice.
	// Output restoration must interpolate this fringe rather than extending
	// opaque edge colors.
	lattice, err := newSVGFilterLightingSamplingLattice(bounds, identity(), 2, 1)
	if err != nil {
		t.Fatalf("construct coarse lattice: %v", err)
	}
	latticeInput := image.NewRGBA(lattice.bounds)
	if err := resampleSVGFilterConvolveInput(latticeInput, src, lattice); err != nil {
		t.Fatalf("resample convolve input: %v", err)
	}
		restored := image.NewRGBA(bounds)
	if err := resampleSVGFilterConvolveOutput(restored, latticeInput, lattice); err != nil {
		t.Fatalf("restore convolve output: %v", err)
	}
	first := restored.RGBAAt(bounds.Min.X, bounds.Min.Y)
	fringe := restored.RGBAAt(bounds.Max.X-1, bounds.Min.Y)
	if first.A == 0 {
		t.Fatal("first source pixel unexpectedly became transparent")
	}
	if fringe.A == 0 || fringe.A >= 255 {
		t.Fatalf("restored boundary alpha = %d, want a partially transparent interpolation fringe", fringe.A)
	}
	if fringe.R > fringe.A || fringe.G > fringe.A || fringe.B > fringe.A {
		t.Fatalf("restored fringe is not premultiplied RGBA: %#v", fringe)
	}
}


func TestConvolveSamplingLatticeComposesFilterResAndObjectBoundingBox(t *testing.T) {
	userBounds := image.Rect(10, 20, 110, 70)
	filterSpace, err := newSVGFilterRasterSpace(userBounds, 300, 125)
	if err != nil {
		t.Fatalf("create anisotropic filterRes space: %v", err)
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "20", "y": "25", "width": "40", "height": "10"},
	}
	filter := &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "objectBoundingBox"}}
	primitiveTransform, err := convolvePrimitiveUnitMatrix(target, filter, identity(), nil)
	if err != nil {
		t.Fatalf("resolve objectBoundingBox primitive transform: %v", err)
	}
	rasterTransform, err := svgFilterRasterMatrix(filterSpace, primitiveTransform)
	if err != nil {
		t.Fatalf("compose filterRes raster transform: %v", err)
	}
	lattice, err := newSVGFilterLightingSamplingLattice(filterSpace.rasterBounds, rasterTransform, 0.25, 0.5)
	if err != nil {
		t.Fatalf("construct combined filterRes/objectBoundingBox lattice: %v", err)
	}
	if math.Abs(lattice.latticeToRaster.a-30) > 1e-9 ||
		math.Abs(lattice.latticeToRaster.d-12.5) > 1e-9 {
		t.Fatalf("combined lattice basis = %+v, want X=30 and Y=12.5", lattice.latticeToRaster)
	}
	if lattice.bounds.Empty() || lattice.bounds.Dx() > filterSpace.rasterBounds.Dx() ||
		lattice.bounds.Dy() > filterSpace.rasterBounds.Dy() {
		t.Fatalf("combined lattice bounds = %v, invalid for filterRes raster %v", lattice.bounds, filterSpace.rasterBounds)
	}
}


func TestConvolveSamplingLatticeRejectsDegenerateAndOversizedInputs(t *testing.T) {
	bounds := image.Rect(0, 0, 100, 80)
	tests := []struct {
		name      string
		transform matrix
		kernelX   float64
		kernelY   float64
	}{
		{name: "singular transform", transform: matrix{}, kernelX: 1, kernelY: 1},
		{name: "non-finite transform", transform: matrix{a: math.NaN(), d: 1}, kernelX: 1, kernelY: 1},
		{name: "zero horizontal kernel unit", transform: identity(), kernelX: 0, kernelY: 1},
		{name: "negative vertical kernel unit", transform: identity(), kernelX: 1, kernelY: -1},
		{name: "non-finite kernel unit", transform: identity(), kernelX: 1, kernelY: math.Inf(1)},
		{name: "oversized inverse lattice", transform: matrix{a: 1e-8, d: 1e-8}, kernelX: 1, kernelY: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lattice, err := newSVGFilterLightingSamplingLattice(bounds, tt.transform, tt.kernelX, tt.kernelY)
			if err == nil {
				t.Fatalf("unexpected lattice success: bounds=%v transform=%+v", lattice.bounds, lattice.latticeToRaster)
			}
			if tt.name == "oversized inverse lattice" && err != ErrTemporaryPixelLimit {
				t.Fatalf("oversized lattice error = %v, want %v", err, ErrTemporaryPixelLimit)
			}
		})
	}
}


func TestConvolveSamplingLatticePreservesFractionalRasterOriginPhase(t *testing.T) {
	bounds := image.Rect(-7, 11, 9, 23)
	transform := matrix{a: 1.25, b: 0.35, c: -0.2, d: 0.8, e: 13, f: -4}
	lattice, err := newSVGFilterLightingSamplingLattice(bounds, transform, 1.5, 0.75)
	if err != nil {
		t.Fatalf("construct fractional-origin lattice: %v", err)
	}

	// The lattice origin is generally fractional after composing the
	// transformed, anisotropic kernel basis. It must not be rounded to a
	// device-pixel boundary; the first raster pixel center remains the
	// exact phase anchor.
	if math.Abs(lattice.latticeToRaster.e-math.Round(lattice.latticeToRaster.e)) < 1e-9 ||
		math.Abs(lattice.latticeToRaster.f-math.Round(lattice.latticeToRaster.f)) < 1e-9 {
		t.Fatalf("expected fractional lattice origin, got translation (%g,%g)",
			lattice.latticeToRaster.e, lattice.latticeToRaster.f)
	}
	firstRasterX, firstRasterY := float64(bounds.Min.X)+0.5, float64(bounds.Min.Y)+0.5
	firstLatticeX, firstLatticeY := lattice.rasterToLattice.point(firstRasterX, firstRasterY)
	if math.Abs(firstLatticeX-0.5) > 1e-9 || math.Abs(firstLatticeY-0.5) > 1e-9 {
		t.Fatalf("fractional origin shifted first-pixel phase: got (%g,%g), want (0.5,0.5)",
			firstLatticeX, firstLatticeY)
	}

	for _, point := range [][2]float64{
		{firstLatticeX, firstLatticeY},
		{firstLatticeX + 1.25, firstLatticeY - 0.75},
		{2.125, 3.375},
	} {
		rasterX, rasterY := lattice.latticeToRaster.point(point[0], point[1])
		roundTripX, roundTripY := lattice.rasterToLattice.point(rasterX, rasterY)
		if math.Abs(roundTripX-point[0]) > 1e-8 || math.Abs(roundTripY-point[1]) > 1e-8 {
			t.Errorf("fractional-origin round trip (%g,%g) -> (%g,%g) -> (%g,%g)",
				point[0], point[1], rasterX, rasterY, roundTripX, roundTripY)
		}
	}
}


func TestConvolveMatrixFractionalKernelUnitLengthRespectsEdgeModes(t *testing.T) {
	bounds := image.Rect(-2, 0, 1, 1)
	src := image.NewRGBA(bounds)
	for x, value := range []uint8{0, 40, 80} {
		src.SetRGBA(bounds.Min.X+x, 0, color.RGBA{R: value, A: 255})
	}

	tests := []struct {
		mode string
		want uint8
		wantOpaque bool
	}{
		{mode: "none", want: 40},
		{mode: "duplicate", want: 80, wantOpaque: true},
		{mode: "wrap", want: 40, wantOpaque: true},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			dst := image.NewRGBA(bounds)
			convolveMatrixRGBAWithUnitLength(dst, src, []float64{1, 0, 0}, 3, 1,
				1, 0, 0, 0, tc.mode, false,
				matrix{a: 1.5}, matrix{a: 0, d: 1})
			got := dst.RGBAAt(-1, 0)
			if got.R != tc.want {
				t.Fatalf("fractional KUL sample with edgeMode=%q = %#v, want red=%d",
					tc.mode, got, tc.want)
			}
			if tc.wantOpaque && got.A != 255 {
				t.Fatalf("edgeMode=%q alpha = %d, want opaque wrap/duplicate sample", tc.mode, got.A)
			}
			if !tc.wantOpaque && (got.A == 0 || got.A == 255) {
				t.Fatalf("edgeMode=none alpha = %d, want partially transparent fractional boundary sample", got.A)
			}
		})
	}
}

// A pure raster translation must not change the sampled convolution result,
// even when kernelUnitLength is mapped through a rotated/sheared affine basis.
// This exercises the complete input-resample, lattice convolution, and
// output-restoration path rather than only checking the lattice matrices.
func TestConvolveLatticeAffinePipelineIsInvariantUnderRasterTranslation(t *testing.T) {
	const shiftX, shiftY = 17, -9
	bounds := image.Rect(-6, 4, 8, 13)
	transform := matrix{a: 0.9, b: 0.35, c: -0.2, d: 1.1, e: 5.25, f: -3.75}
	shiftedBounds := bounds.Add(image.Pt(shiftX, shiftY))
	shiftedTransform := transform
	shiftedTransform.e += shiftX
	shiftedTransform.f += shiftY

	render := func(rasterBounds image.Rectangle, rasterTransform matrix) *image.RGBA {
		t.Helper()
		source := image.NewRGBA(rasterBounds)
		for y := rasterBounds.Min.Y; y < rasterBounds.Max.Y; y++ {
			for x := rasterBounds.Min.X; x < rasterBounds.Max.X; x++ {
				localX, localY := x-rasterBounds.Min.X, y-rasterBounds.Min.Y
				source.SetRGBA(x, y, color.RGBA{
					R: uint8((localX*23 + localY*7) % 256),
					G: uint8((localX*11 + localY*19) % 256),
					B: uint8((localX*3 + localY*29) % 256),
					A: uint8(96 + (localX*13+localY*17)%160),
				})
			}
		}
		lattice, err := newSVGFilterLightingSamplingLattice(rasterBounds, rasterTransform, 1.25, 0.8)
		if err != nil {
			t.Fatalf("construct affine lattice: %v", err)
		}
		latticeInput := image.NewRGBA(lattice.bounds)
		if err := resampleSVGFilterConvolveInput(latticeInput, source, lattice); err != nil {
			t.Fatalf("resample affine convolution input: %v", err)
		}
		latticeOutput := image.NewRGBA(lattice.bounds)
		convolveMatrixRGBAWithUnitLength(latticeOutput, latticeInput,
			[]float64{0, 1, 0}, 3, 1, 1, 0, 1, 0, "duplicate", false,
			matrix{a: 1}, matrix{a: 0, d: 1})
		restored := image.NewRGBA(rasterBounds)
		if err := resampleSVGFilterConvolveOutput(restored, latticeOutput, lattice); err != nil {
			t.Fatalf("restore affine convolution output: %v", err)
		}
		return restored
	}

	base := render(bounds, transform)
	shifted := render(shiftedBounds, shiftedTransform)
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			got := shifted.RGBAAt(shiftedBounds.Min.X+x, shiftedBounds.Min.Y+y)
			want := base.RGBAAt(bounds.Min.X+x, bounds.Min.Y+y)
			if got != want {
				t.Fatalf("translated affine convolution differs at local pixel (%d,%d): got %#v, want %#v",
					x, y, got, want)
			}
		}
	}
}
