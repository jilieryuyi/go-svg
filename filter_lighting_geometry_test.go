package svg2image

import (
	"fmt"
	"image"
	"math"
	"testing"
)

func setLightingAlpha(src *image.RGBA, x, y int, alpha uint8) {
	offset := src.PixOffset(x, y)
	src.Pix[offset+3] = alpha
}

func TestSVGFilterAlphaHeightAndSurfaceNormal(t *testing.T) {
	flat := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			setLightingAlpha(flat, x, y, 255)
		}
	}
	height := svgFilterAlphaHeight(flat, 2, 2, 4)
	if height != 4 {
		t.Fatalf("alpha height = %v, want 4", height)
	}
	normal, err := svgFilterSurfaceNormal(flat, 2, 2, 4, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(normal.x) > 1e-12 || math.Abs(normal.y) > 1e-12 || math.Abs(normal.z-1) > 1e-12 {
		t.Fatalf("flat surface normal = %+v, want (0,0,1)", normal)
	}

	ramp := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			setLightingAlpha(ramp, x, y, uint8(x*50))
		}
	}
	slope, err := svgFilterSurfaceNormal(ramp, 2, 2, 2, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if slope.x >= 0 || slope.z <= 0 {
		t.Fatalf("increasing alpha ramp normal = %+v, want negative x and positive z", slope)
	}
	if math.Abs(slope.length()-1) > 1e-12 {
		t.Fatalf("surface normal length = %v, want 1", slope.length())
	}
}

func TestSVGFilterSurfaceNormalRejectsInvalidParameters(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	tests := []struct {
		name string
		x, y int
		scale, kx, ky float64
	}{
		{"negative scale", 0, 0, -1, 1, 1},
		{"zero kernel x", 0, 0, 1, 0, 1},
		{"non-finite kernel y", 0, 0, 1, 1, math.Inf(1)},
		{"outside sample", 2, 0, 1, 1, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := svgFilterSurfaceNormal(src, test.x, test.y, test.scale, test.kx, test.ky); err == nil {
				t.Fatal("expected invalid normal parameters to be rejected")
			}
		})
	}
}

func TestSVGFilterLightDirectionVectors(t *testing.T) {
	distant, err := svgFilterDistantLightDirection(0, 90)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(distant.x) > 1e-12 || math.Abs(distant.y) > 1e-12 || math.Abs(distant.z-1) > 1e-12 {
		t.Fatalf("zenith direction = %+v, want (0,0,1)", distant)
	}

	point, distance, ok := svgFilterPointLightDirection(svgFilterVector3{x: 0, y: 0, z: 10}, svgFilterVector3{x: 0, y: 0, z: 2})
	if !ok || distance != 8 || math.Abs(point.z-1) > 1e-12 {
		t.Fatalf("point-light direction = %+v, distance=%v, ok=%v", point, distance, ok)
	}
	if _, _, ok := svgFilterPointLightDirection(svgFilterVector3{}, svgFilterVector3{}); ok {
		t.Fatal("coincident point light and surface must not produce a direction")
	}
}

func TestSVGFilterSpotLightAngularFactor(t *testing.T) {
	light := svgFilterVector3{x: 0, y: 0, z: 10}
	target := svgFilterVector3{x: 0, y: 0, z: 0}
	inside := svgFilterVector3{x: 0, y: 0, z: 0}
	angle := 30.0
	factor, err := svgFilterSpotLightFactor(light, target, inside, 2, &angle)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(factor-1) > 1e-12 {
		t.Fatalf("on-axis spot factor = %v, want 1", factor)
	}
	outside := svgFilterVector3{x: 10, y: 0, z: 0}
	factor, err = svgFilterSpotLightFactor(light, target, outside, 2, &angle)
	if err != nil {
		t.Fatal(err)
	}
	if factor != 0 {
		t.Fatalf("outside-cone spot factor = %v, want 0", factor)
	}
}

 
func TestSVGFilterSurfaceNormalUsesFullAffineInverseTranspose(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 9, 9))
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			setLightingAlpha(src, x, y, uint8(x*31))
		}
	}
	// The device-space alpha gradient points along +X. Under this shear,
	// both user-space basis directions have an X component. Applying the
	// inverse transpose must recover a device normal with no Y component.
	transform := matrix{a: 1, b: 0, c: 1, d: 1}
	normal, err := svgFilterSurfaceNormalForTransform(src, 4, 4, 8, 1, 1, transform)
	if err != nil { t.Fatal(err) }
	want := (svgFilterVector3{x: -1, z: 1})
	want, _ = want.normalized()
	if math.Abs(normal.x-want.x) > 0.015 || math.Abs(normal.y-want.y) > 0.015 || math.Abs(normal.z-want.z) > 0.015 {
		t.Fatalf("sheared surface normal = %+v, want approximately %+v", normal, want)
	}
}

func TestSVGFilterSurfaceNormalRejectsSingularAffineTransform(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	transform := matrix{a: 1, b: 2, c: 2, d: 4}
	if _, err := svgFilterSurfaceNormalForTransform(src, 1, 1, 1, 1, 1, transform); err == nil {
		t.Fatal("expected singular affine transform to be rejected")
	}
}

 
func TestSVGFilterAlphaHeightAtUsesBilinearTransparentBoundary(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	setLightingAlpha(src, 0, 0, 255)
	setLightingAlpha(src, 1, 0, 0)
	if got := svgFilterAlphaHeightAt(src, 1, 0.5, 1); math.Abs(got-0.5) > 1e-12 {
		t.Fatalf("halfway alpha sample = %v, want 0.5", got)
	}
	if got := svgFilterAlphaHeightAt(src, 0, 0.5, 1); math.Abs(got-0.5) > 1e-12 {
		t.Fatalf("transparent-edge alpha sample = %v, want 0.5", got)
	}
	if got := svgFilterAlphaHeightAt(src, 1e300, 0.5, 1); got != 0 {
		t.Fatalf("far out-of-bounds alpha sample = %v, want 0", got)
	}
}

 
func TestSVGFilterSpotLightFocusExponentAndConeBoundary(t *testing.T) {
	light := svgFilterVector3{x: 0, y: 0, z: 10}
	target := svgFilterVector3{x: 0, y: 0, z: 0}
	cone := 30.0
	angle := cone * math.Pi / 180
	surfaceAtBoundary := svgFilterVector3{x: 10 * math.Tan(angle), y: 0, z: 0}

	factor, err := svgFilterSpotLightFactor(light, target, surfaceAtBoundary, 2, &cone)
	if err != nil {
		t.Fatal(err)
	}
	want := math.Pow(math.Cos(angle), 2)
	if math.Abs(factor-want) > 1e-12 {
		t.Fatalf("spot factor at cone boundary = %.15f, want %.15f", factor, want)
	}

	outside := svgFilterVector3{x: 10 * math.Tan((cone+0.1) * math.Pi / 180), y: 0, z: 0}
	factor, err = svgFilterSpotLightFactor(light, target, outside, 2, &cone)
	if err != nil {
		t.Fatal(err)
	}
	if factor != 0 {
		t.Fatalf("spot factor outside cone = %v, want 0", factor)
	}

	wideConeFactor, err := svgFilterSpotLightFactor(light, target, surfaceAtBoundary, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(wideConeFactor-math.Cos(angle)) > 1e-12 {
		t.Fatalf("focus exponent 1 factor = %.15f, want %.15f", wideConeFactor, math.Cos(angle))
	}
	if !(factor < wideConeFactor) {
		t.Fatal("outside-cone sample should receive less light than an unbounded-cone sample")
	}
}

func TestSVGFilterSpotLightRejectsInvalidFocusAndTarget(t *testing.T) {
	light := svgFilterVector3{x: 0, y: 0, z: 1}
	surface := svgFilterVector3{x: 0, y: 0, z: 0}
	if _, err := svgFilterSpotLightFactor(light, svgFilterVector3{}, surface, 1, nil); err == nil {
		t.Fatal("expected coincident light and target to be rejected")
	}
	if _, err := svgFilterSpotLightFactor(light, svgFilterVector3{x: 0, y: 0, z: 0}, surface, 0, nil); err == nil {
		t.Fatal("expected invalid focus exponent to be rejected")
	}
}

 
func TestSVGFilterSpotLightSupportsWideLimitingCone(t *testing.T) {
	light := svgFilterVector3{x: 0, y: 0, z: 10}
	target := svgFilterVector3{x: 0, y: 0, z: 0}
	surface := svgFilterVector3{x: 100, y: 0, z: 0}
	angle := 120.0
	factor, err := svgFilterSpotLightFactor(light, target, surface, 1, &angle)
	if err != nil {
		t.Fatal(err)
	}
	if factor <= 0 {
		t.Fatalf("wide 120-degree cone factor = %v, want positive forward-hemisphere illumination", factor)
	}
}

 
func TestSVGFilterSpotLightPixelFactorAntialiasesConeBoundary(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	light := svgFilterVector3{x: 2.5, y: 2.5, z: 10}
	target := svgFilterVector3{x: 2.5, y: 2.5, z: 0}
	cone := 2.0
	factor, err := svgFilterSpotLightPixelFactor(src, 2, 2, 1, light, target, 1, &cone)
	if err != nil {
		t.Fatal(err)
	}
	if factor <= 0 || factor >= 1 {
		t.Fatalf("partially covered pixel spotlight factor = %v, want fractional coverage", factor)
	}
	outside, err := svgFilterSpotLightPixelFactor(src, 3, 2, 1, light, target, 1, &cone)
	if err != nil {
		t.Fatal(err)
	}
	if outside != 0 {
		t.Fatalf("fully outside pixel spotlight factor = %v, want 0", outside)
	}
}

 
func TestSVGFilterSpotLightPixelFactorWithoutConeUsesCenterSample(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for i := 3; i < len(src.Pix); i += 4 {
		src.Pix[i] = 255
	}
	light := svgFilterVector3{x: 0.5, y: 0.5, z: 4}
	target := svgFilterVector3{x: 0.5, y: 0.5, z: 0}
	surface := svgFilterVector3{x: 1.5, y: 1.5, z: 1}
	want, err := svgFilterSpotLightFactor(light, target, surface, 3, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svgFilterSpotLightPixelFactor(src, 1, 1, 1, light, target, 3, nil)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-want) > 1e-12 {
		t.Fatalf("unbounded spot pixel factor = %.15f, want center sample %.15f", got, want)
	}
}

 
func TestSVGFilterSurfaceNormalUsesNormativeSobelKernelsAtEdges(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			setLightingAlpha(src, x, y, uint8(x*20+y*30))
		}
	}
	// SVG 1.1's Sobel tables produce a factor of two for a linear ramp:
	// FACTOR=1/4 and the interior Sobel weights sum to eight samples.
	dx := 2 * 2 * 20.0 / 255
	dy := 2 * 2 * 30.0 / 255
	want, ok := (svgFilterVector3{x: dx, y: dy, z: 1}).normalized()
	if !ok { t.Fatal("failed to normalize expected normal") }
	positions := []struct{name string; x,y int}{
		{"top-left",0,0}, {"top",2,0}, {"top-right",4,0},
		{"left",0,2}, {"interior",2,2}, {"right",4,2},
		{"bottom-left",0,4}, {"bottom",2,4}, {"bottom-right",4,4},
	}
	for _, position := range positions {
		t.Run(position.name, func(t *testing.T) {
			got, err := svgFilterSurfaceNormalForTransform(src, position.x, position.y, 2, 1, 1, matrix{a:1,d:1})
			if err != nil { t.Fatal(err) }
			if math.Abs(got.x-want.x) > 1e-12 || math.Abs(got.y-want.y) > 1e-12 || math.Abs(got.z-want.z) > 1e-12 {
				t.Fatalf("normal at %s = %+v, want Sobel plane normal %+v", position.name, got, want)
			}
		})
	}
}


func TestSVGFilterSurfaceNormalHandlesSingletonDimensions(t *testing.T) {
	t.Run("single column preserves vertical slope", func(t *testing.T) {
		src := image.NewRGBA(image.Rect(0, 0, 1, 5))
		for y := 0; y < 5; y++ { setLightingAlpha(src, 0, y, uint8(y*40)) }
		got, err := svgFilterSurfaceNormal(src, 0, 2, 2, 1, 1)
		if err != nil { t.Fatal(err) }
		slope := 2 * 40.0 / 255
		want, _ := (svgFilterVector3{y:-slope,z:1}).normalized()
		if math.Abs(got.x-want.x)>1e-12 || math.Abs(got.y-want.y)>1e-12 || math.Abs(got.z-want.z)>1e-12 {
			t.Fatalf("single-column normal = %+v, want %+v", got, want)
		}
	})
	t.Run("single row preserves horizontal slope", func(t *testing.T) {
		src := image.NewRGBA(image.Rect(0, 0, 5, 1))
		for x := 0; x < 5; x++ { setLightingAlpha(src, x, 0, uint8(x*40)) }
		got, err := svgFilterSurfaceNormal(src, 2, 0, 2, 1, 1)
		if err != nil { t.Fatal(err) }
		slope := 2 * 40.0 / 255
		want, _ := (svgFilterVector3{x:-slope,z:1}).normalized()
		if math.Abs(got.x-want.x)>1e-12 || math.Abs(got.y-want.y)>1e-12 || math.Abs(got.z-want.z)>1e-12 {
			t.Fatalf("single-row normal = %+v, want %+v", got, want)
		}
	})
	t.Run("single pixel is flat", func(t *testing.T) {
		src := image.NewRGBA(image.Rect(0, 0, 1, 1))
		setLightingAlpha(src, 0, 0, 255)
		got, err := svgFilterSurfaceNormal(src, 0, 0, 8, 1, 1)
		if err != nil { t.Fatal(err) }
		if math.Abs(got.x)>1e-12 || math.Abs(got.y)>1e-12 || math.Abs(got.z-1)>1e-12 {
			t.Fatalf("single-pixel normal = %+v, want (0,0,1)", got)
		}
	})
}


func TestSVGFilterSurfaceNormalHandlesNonZeroOriginSingletonBounds(t *testing.T) {
	t.Run("single column", func(t *testing.T) {
		bounds := image.Rect(7, 11, 8, 16)
		src := image.NewRGBA(bounds)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			setLightingAlpha(src, bounds.Min.X, y, uint8((y-bounds.Min.Y)*40))
		}
		got, err := svgFilterSurfaceNormal(src, bounds.Min.X, bounds.Min.Y+2, 2, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		slope := 2 * 40.0 / 255
		want, _ := (svgFilterVector3{y: -slope, z: 1}).normalized()
		if math.Abs(got.x-want.x) > 1e-12 || math.Abs(got.y-want.y) > 1e-12 || math.Abs(got.z-want.z) > 1e-12 {
			t.Fatalf("non-zero-origin single-column normal = %+v, want %+v", got, want)
		}
	})
	t.Run("single row", func(t *testing.T) {
		bounds := image.Rect(7, 11, 12, 12)
		src := image.NewRGBA(bounds)
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			setLightingAlpha(src, x, bounds.Min.Y, uint8((x-bounds.Min.X)*40))
		}
		got, err := svgFilterSurfaceNormal(src, bounds.Min.X+2, bounds.Min.Y, 2, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		slope := 2 * 40.0 / 255
		want, _ := (svgFilterVector3{x: -slope, z: 1}).normalized()
		if math.Abs(got.x-want.x) > 1e-12 || math.Abs(got.y-want.y) > 1e-12 || math.Abs(got.z-want.z) > 1e-12 {
			t.Fatalf("non-zero-origin single-row normal = %+v, want %+v", got, want)
		}
	})
}


func TestSVGFilterSurfaceNormalSupportsFractionalAnisotropicKernelUnits(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 9, 9))
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			// A planar alpha ramp has a constant analytic gradient. Fractional
			// bilinear samples should preserve that gradient for every kernel
			// spacing, including independent X and Y distances.
			setLightingAlpha(src, x, y, uint8(x*20+y*10))
		}
	}

	tests := []struct {
		name string
		kernelX, kernelY float64
		transform matrix
	}{
		{name: "fractional isotropic", kernelX: 0.5, kernelY: 0.5, transform: matrix{a: 1, d: 1}},
		{name: "fractional anisotropic", kernelX: 0.5, kernelY: 1.75, transform: matrix{a: 1, d: 1}},
		{name: "non-integer anisotropic", kernelX: 1.25, kernelY: 2.5, transform: matrix{a: 1, d: 1}},
		{name: "fractional under nonuniform scale", kernelX: 0.5, kernelY: 1.25, transform: matrix{a: 2, d: 3}},
	}
	var reference svgFilterVector3
	for i, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := svgFilterSurfaceNormalForTransform(src, 4, 4, 2, test.kernelX, test.kernelY, test.transform)
			if err != nil {
				t.Fatal(err)
			}
			if i == 0 {
				reference = got
			}
			want := reference
			if test.transform.a != 1 || test.transform.d != 1 {
				// A device-space ramp has a correspondingly steeper
				// user-space gradient under scale. The inverse-transpose
				// mapping must preserve that expected scale dependence.
				want, _ = (svgFilterVector3{x: reference.x / reference.z * test.transform.a, y: reference.y / reference.z * test.transform.d, z: 1}).normalized()
			}
			if math.Abs(got.x-want.x) > 0.01 || math.Abs(got.y-want.y) > 0.01 || math.Abs(got.z-want.z) > 0.01 {
				t.Fatalf("normal = %+v, want analytic affine normal %+v", got, want)
			}
			if math.Abs(got.length()-1) > 1e-12 {
				t.Fatalf("normal length = %v, want 1", got.length())
			}
		})
	}
}

func TestParseSVGFilterLightingKernelUnitLengthPreservesAxisValues(t *testing.T) {
	tests := []struct {
		name, raw string
		wantX, wantY float64
	}{
		{name: "single value applies to both axes", raw: "0.5", wantX: 0.5, wantY: 0.5},
		{name: "two values remain anisotropic", raw: "0.5 1.75", wantX: 0.5, wantY: 1.75},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseSVGFilterLighting(lightingNode("feDiffuseLighting", map[string]string{"kernelUnitLength": test.raw}, lightingNode("feDistantLight", nil)))
			if err != nil {
				t.Fatal(err)
			}
			if got.kernelUnitX != test.wantX || got.kernelUnitY != test.wantY {
				t.Fatalf("kernel units = (%v,%v), want (%v,%v)", got.kernelUnitX, got.kernelUnitY, test.wantX, test.wantY)
			}
		})
	}
}


func TestSVGFilterSpotLightLimitingConeExtremeAngles(t *testing.T) {
	light := svgFilterVector3{}
	target := svgFilterVector3{z: 1}
	tests := []struct {
		name   string
		surface svgFilterVector3
		angle  float64
		want   float64
	}{
		{name: "zero angle on axis", surface: svgFilterVector3{z: 2}, angle: 0, want: 1},
		{name: "zero angle off axis", surface: svgFilterVector3{x: 0.01, z: 2}, angle: 0, want: 0},
		{name: "180 degrees forward hemisphere", surface: svgFilterVector3{x: 1, z: 0.01}, angle: 180, want: math.Pow(0.01/math.Sqrt(1.0001), 2)},
		{name: "180 degrees does not illuminate behind source", surface: svgFilterVector3{z: -2}, angle: 180, want: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			angle := test.angle
			got, err := svgFilterSpotLightFactor(light, target, test.surface, 2, &angle)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got-test.want) > 1e-12 {
				t.Fatalf("spot factor = %.15f, want %.15f", got, test.want)
			}
		})
	}
}


func TestSVGFilterPointLightDirectionNormalizesExtremeFiniteDistances(t *testing.T) {
	tests := []struct {
		name string
		light, surface svgFilterVector3
		wantDistance float64
		want svgFilterVector3
	}{
		{
			name: "very small nonzero vector",
			light: svgFilterVector3{x: 1e-15, y: 2e-15, z: 2e-15},
			surface: svgFilterVector3{},
			wantDistance: 3e-15,
			want: svgFilterVector3{x: 1.0 / 3, y: 2.0 / 3, z: 2.0 / 3},
		},
		{
			name: "very large finite vector",
			light: svgFilterVector3{x: 1e200, y: 2e200, z: 2e200},
			surface: svgFilterVector3{},
			wantDistance: 3e200,
			want: svgFilterVector3{x: 1.0 / 3, y: 2.0 / 3, z: 2.0 / 3},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			direction, distance, ok := svgFilterPointLightDirection(test.light, test.surface)
			if !ok { t.Fatal("expected finite nonzero light vector to have a direction") }
			if math.Abs(distance/test.wantDistance-1) > 1e-12 {
				t.Fatalf("distance = %g, want approximately %g", distance, test.wantDistance)
			}
			if math.Abs(direction.x-test.want.x) > 1e-12 ||
				math.Abs(direction.y-test.want.y) > 1e-12 ||
				math.Abs(direction.z-test.want.z) > 1e-12 {
				t.Fatalf("direction = %+v, want %+v", direction, test.want)
			}
		})
	}
}


func TestSVGFilterPointLightDirectionAvoidsSubtractionOverflow(t *testing.T) {
	direction, distance, ok := svgFilterPointLightDirection(
		svgFilterVector3{x: 1e308, y: 1e308, z: 1e308},
		svgFilterVector3{x: -1e308, y: -1e308, z: -1e308},
	)
	if !ok { t.Fatal("finite coordinates with a nonzero direction must remain usable") }
	want := 1 / math.Sqrt(3)
	if math.Abs(direction.x-want) > 1e-12 ||
		math.Abs(direction.y-want) > 1e-12 ||
		math.Abs(direction.z-want) > 1e-12 {
		t.Fatalf("direction = %+v, want equal positive components near %v", direction, want)
	}
	if !math.IsInf(distance, 1) {
		t.Fatalf("unrepresentable distance = %v, want +Inf while retaining direction", distance)
	}
}

func TestSVGFilterSpotLightDirectionAvoidsSubtractionOverflow(t *testing.T) {
	light := svgFilterVector3{x: -1e308, y: -1e308, z: -1e308}
	target := svgFilterVector3{x: 1e308, y: 1e308, z: 1e308}
	surface := svgFilterVector3{x: 1e308, y: 1e308, z: 1e308}
	factor, err := svgFilterSpotLightFactor(light, target, surface, 4, nil)
	if err != nil { t.Fatal(err) }
	if math.Abs(factor-1) > 1e-12 {
		t.Fatalf("spot factor = %v, want 1 for aligned extreme finite vectors", factor)
	}
}


func TestSVGFilterLightingNormalTransformAcceptsExtremeFiniteScales(t *testing.T) {
	tests := []struct {
		name string
		scale float64
	}{
		{name: "very small", scale: 1e-200},
		{name: "very large", scale: 1e200},
		{name: "small nonzero determinant", scale: 1e-14},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			transform := matrix{a: tc.scale, d: tc.scale}
			if err := validateSVGFilterLightingTransform(transform); err != nil {
				t.Fatalf("valid finite uniform scale %g rejected: %v", tc.scale, err)
			}
		})
	}
}

func TestSVGFilterSurfaceNormalIsInvariantAcrossExtremeUniformScales(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 9, 9))
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			setLightingAlpha(src, x, y, uint8(x*31))
		}
	}
	want, err := svgFilterSurfaceNormalForTransform(src, 4, 4, 8, 1, 1, identity())
	if err != nil {
		t.Fatal(err)
	}
	for _, scale := range []float64{1e-200, 1e200} {
		t.Run(fmt.Sprintf("scale_%g", scale), func(t *testing.T) {
			transform := matrix{a: scale, d: scale}
			kernel := 1 / scale
			got, err := svgFilterSurfaceNormalForTransform(src, 4, 4, 8, kernel, kernel, transform)
			if err != nil {
				t.Fatalf("normal calculation rejected scale %g: %v", scale, err)
			}
			if math.Abs(got.x-want.x) > 1e-12 ||
				math.Abs(got.y-want.y) > 1e-12 ||
				math.Abs(got.z-want.z) > 1e-12 {
				t.Fatalf("normal at scale %g = %+v, want %+v", scale, got, want)
			}
		})
	}
}


func TestSVGFilterLightingSurfaceNormalHandlesNearSingularTransform(t *testing.T) {
	determinant := 1e-320
	normal, ok := svgFilterLightingSurfaceNormal(1, 0, 1, determinant, 0, 0, 1, determinant)
	if !ok {
		t.Fatal("near-singular but invertible transform should produce a finite normal")
	}
	if math.Abs(normal.x+1) > 1e-12 || math.Abs(normal.y) > 1e-12 || normal.z > 1e-12 {
		t.Fatalf("near-singular transformed normal = %+v, want approximately (-1,0,0)", normal)
	}
}


func TestSVGFilterDistantLightDirectionTransformsAffineLinearPart(t *testing.T) {
	direction, err := svgFilterDistantLightDirection(35, 25)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		transform matrix
		want svgFilterVector3
	}{
		{
			name: "rotation",
			transform: matrix{a: 0, b: 1, c: -1, d: 0, e: 40, f: -20},
			want: svgFilterVector3{x: -direction.y, y: direction.x, z: direction.z},
		},
		{
			name: "reflection",
			transform: matrix{a: -1, d: 1, e: 100, f: 50},
			want: svgFilterVector3{x: -direction.x, y: direction.y, z: direction.z},
		},
		{
			name: "non-uniform scale and shear",
			transform: matrix{a: 2, b: 0.5, c: 1.25, d: 0.75, e: -300, f: 900},
			want: svgFilterVector3{
				x: 2*direction.x + 1.25*direction.y,
				y: 0.5*direction.x + 0.75*direction.y,
				z: direction.z,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			want, ok := tc.want.normalized()
			if !ok {
				t.Fatal("invalid expected direction")
			}
			got, err := svgFilterTransformDistantLightDirection(direction, tc.transform)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got.x-want.x) > 1e-12 ||
				math.Abs(got.y-want.y) > 1e-12 ||
				math.Abs(got.z-want.z) > 1e-12 {
				t.Fatalf("transformed distant-light direction = %+v, want %+v", got, want)
			}
		})
	}
}

func TestSVGFilterDistantLightDirectionIgnoresTranslation(t *testing.T) {
	direction, err := svgFilterDistantLightDirection(120, 15)
	if err != nil {
		t.Fatal(err)
	}
	first, err := svgFilterTransformDistantLightDirection(direction, matrix{a: 1.5, b: 0.25, c: -0.5, d: 2, e: 0, f: 0})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svgFilterTransformDistantLightDirection(direction, matrix{a: 1.5, b: 0.25, c: -0.5, d: 2, e: 1e6, f: -1e6})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(first.x-second.x) > 1e-12 ||
		math.Abs(first.y-second.y) > 1e-12 ||
		math.Abs(first.z-second.z) > 1e-12 {
		t.Fatalf("translation changed distant-light direction: %+v vs %+v", first, second)
	}
}


func TestSVGFilterDistantLightDirectionIsStableAcrossExtremeAffineScales(t *testing.T) {
	direction, err := svgFilterDistantLightDirection(35, 25)
	if err != nil {
		t.Fatal(err)
	}
	want, err := svgFilterTransformDistantLightDirection(direction, matrix{a: 1, d: 1})
	if err != nil {
		t.Fatal(err)
	}
	for _, scale := range []float64{1e-300, 1e300} {
		t.Run(fmt.Sprintf("scale_%g", scale), func(t *testing.T) {
			got, err := svgFilterTransformDistantLightDirection(direction, matrix{a: scale, d: scale})
			if err != nil {
				t.Fatalf("finite invertible scale %g rejected: %v", scale, err)
			}
			if math.Abs(got.x-want.x) > 1e-12 ||
				math.Abs(got.y-want.y) > 1e-12 ||
				math.Abs(got.z-want.z) > 1e-12 {
				t.Fatalf("direction at scale %g = %+v, want %+v", scale, got, want)
			}
		})
	}
}

func TestSVGFilterDistantLightDirectionPreservesZAtExtremeXYScale(t *testing.T) {
	direction, err := svgFilterDistantLightDirection(35, 25)
	if err != nil {
		t.Fatal(err)
	}
	for _, scale := range []float64{1e-300, 1e300} {
		got, err := svgFilterTransformDistantLightDirection(direction, matrix{a: scale, d: scale})
		if err != nil {
			t.Fatal(err)
		}
		if !finiteMatrixValue(got.x) || !finiteMatrixValue(got.y) || !finiteMatrixValue(got.z) {
			t.Fatalf("non-finite transformed direction at scale %g: %+v", scale, got)
		}
		if scale < 1 && got.z < 0.99 {
			t.Fatalf("tiny XY transform should leave Z dominant, got %+v", got)
		}
		if scale > 1 && math.Abs(got.z) > 1e-299 {
			t.Fatalf("huge XY transform should make Z negligible, got %+v", got)
		}
	}
}


func TestSVGFilterDistantLightDirectionHandlesExtremeAnisotropicAndShearedTransforms(t *testing.T) {
	direction, err := svgFilterDistantLightDirection(41, 32)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		transform matrix
	}{
		{
			name:      "extreme anisotropic scale",
			transform: matrix{a: 1e300, d: 1e-20},
		},
		{
			name:      "large sheared reflection",
			transform: matrix{a: -8e299, b: 2e299, c: 3e299, d: 7e299},
		},
		{
			name:      "small sheared reflection",
			transform: matrix{a: -8e-250, b: 2e-250, c: 3e-250, d: 7e-250},
		},
		{
			name:      "near singular but representable determinant",
			transform: matrix{a: 1, b: 1, c: 1, d: 1 + 1e-12},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := svgFilterTransformDistantLightDirection(direction, tc.transform)
			if err != nil {
				t.Fatalf("valid finite transform rejected: %v", err)
			}
			if !finiteMatrixValue(got.x) || !finiteMatrixValue(got.y) || !finiteMatrixValue(got.z) {
				t.Fatalf("non-finite direction: %+v", got)
			}
			length := got.length()
			if math.Abs(length-1) > 1e-12 {
				t.Fatalf("direction length = %.17g, want 1", length)
			}
		})
	}
}


func TestSVGFilterPointLightDirectionPreservesAdjacentLargeCoordinates(t *testing.T) {
	surfaceX := 1e308
	lightX := math.Nextafter(surfaceX, math.Inf(1))
	direction, distance, ok := svgFilterPointLightDirection(
		svgFilterVector3{x: lightX, y: -2e307, z: 3e307},
		svgFilterVector3{x: surfaceX, y: -2e307, z: 3e307},
	)
	if !ok {
		t.Fatal("adjacent representable finite coordinates must retain their non-zero direction")
	}
	if direction.x < 1-1e-12 || math.Abs(direction.y) > 1e-12 || math.Abs(direction.z) > 1e-12 {
		t.Fatalf("direction = %+v, want +X", direction)
	}
	wantDistance := lightX - surfaceX
	if math.Abs(distance/wantDistance-1) > 1e-12 {
		t.Fatalf("distance = %g, want %g", distance, wantDistance)
	}
}

func TestSVGFilterSpotLightFactorIsInvariantAcrossCoordinateScales(t *testing.T) {
	baseLight := svgFilterVector3{}
	baseTarget := svgFilterVector3{x: 0, y: 0, z: 10}
	baseSurface := svgFilterVector3{x: 3, y: 0, z: 4}
	want, err := svgFilterSpotLightFactor(baseLight, baseTarget, baseSurface, 3, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, scale := range []float64{1e-300, 1e300} {
		t.Run(fmt.Sprintf("scale_%g", scale), func(t *testing.T) {
			multiply := func(v svgFilterVector3) svgFilterVector3 {
				return svgFilterVector3{x: v.x * scale, y: v.y * scale, z: v.z * scale}
			}
			got, err := svgFilterSpotLightFactor(
				multiply(baseLight), multiply(baseTarget), multiply(baseSurface), 3, nil,
			)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got-want) > 1e-12 {
				t.Fatalf("spot factor at scale %g = %.17g, want %.17g", scale, got, want)
			}
		})
	}
}


func TestSVGFilterSurfaceNormalUsesNormativeSobelKernelsAtNonZeroOriginEdges(t *testing.T) {
	bounds := image.Rect(-3, 5, 2, 10)
	src := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			setLightingAlpha(src, x, y, uint8((x-bounds.Min.X)*20+(y-bounds.Min.Y)*30))
		}
	}
	dx := 2 * 2 * 20.0 / 255
	dy := 2 * 2 * 30.0 / 255
	want, ok := (svgFilterVector3{x: dx, y: dy, z: 1}).normalized()
	if !ok {
		t.Fatal("failed to normalize expected normal")
	}
	positions := []struct {
		name string
		x, y int
	}{
		{"top-left", bounds.Min.X, bounds.Min.Y},
		{"top", 0, bounds.Min.Y},
		{"top-right", bounds.Max.X - 1, bounds.Min.Y},
		{"left", bounds.Min.X, 7},
		{"interior", -1, 7},
		{"right", bounds.Max.X - 1, 7},
		{"bottom-left", bounds.Min.X, bounds.Max.Y - 1},
		{"bottom", 0, bounds.Max.Y - 1},
		{"bottom-right", bounds.Max.X - 1, bounds.Max.Y - 1},
	}
	for _, position := range positions {
		t.Run(position.name, func(t *testing.T) {
			got, err := svgFilterSurfaceNormalForTransform(src, position.x, position.y, 2, 1, 1, identity())
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got.x-want.x) > 1e-12 ||
				math.Abs(got.y-want.y) > 1e-12 ||
				math.Abs(got.z-want.z) > 1e-12 {
				t.Fatalf("normal at (%d,%d) = %+v, want %+v", position.x, position.y, got, want)
			}
		})
	}
}


func TestSVGFilterSurfaceNormalUsesAffineSobelKernelsAtNonZeroOriginEdges(t *testing.T) {
	bounds := image.Rect(-4, 3, 5, 12)
	src := image.NewRGBA(bounds)
	const alphaX, alphaY = 12.0, 17.0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			alpha := alphaX*float64(x-bounds.Min.X) + alphaY*float64(y-bounds.Min.Y)
			setLightingAlpha(src, x, y, uint8(alpha))
		}
	}
	// A mild shear exercises both affine kernel basis vectors without
	// collapsing the edge/corner support onto a different image boundary.
	transform := matrix{a: 1, b: 0, c: 0.2, d: 1}
	gradientX, gradientY := alphaX/255, alphaY/255
	want, ok := (svgFilterVector3{x: -gradientX, y: -gradientY, z: 1}).normalized()
	if !ok {
		t.Fatal("failed to normalize expected device-space normal")
	}
	positions := []struct {
		name string
		x, y int
	}{
		{"top-left", bounds.Min.X, bounds.Min.Y},
		{"top", 0, bounds.Min.Y},
		{"top-right", bounds.Max.X - 1, bounds.Min.Y},
		{"left", bounds.Min.X, 7},
		{"interior", 0, 7},
		{"right", bounds.Max.X - 1, 7},
		{"bottom-left", bounds.Min.X, bounds.Max.Y - 1},
		{"bottom", 0, bounds.Max.Y - 1},
		{"bottom-right", bounds.Max.X - 1, bounds.Max.Y - 1},
	}
	for _, position := range positions {
		t.Run(position.name, func(t *testing.T) {
			got, err := svgFilterSurfaceNormalForTransform(src, position.x, position.y, 2, 1, 1, transform)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got.x-want.x) > 0.01 ||
				math.Abs(got.y-want.y) > 0.01 ||
				math.Abs(got.z-want.z) > 0.01 {
				t.Fatalf("affine normal at (%d,%d) = %+v, want device-space plane normal %+v", position.x, position.y, got, want)
			}
		})
	}
}


func TestSVGFilterSurfaceNormalUsesAnisotropicKernelsAtNonZeroOriginEdges(t *testing.T) {
	bounds := image.Rect(-5, 4, 6, 15)
	src := image.NewRGBA(bounds)
	const alphaX, alphaY = 9.0, 13.0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			setLightingAlpha(src, x, y, uint8(alphaX*float64(x-bounds.Min.X)+alphaY*float64(y-bounds.Min.Y)))
		}
	}
	want, ok := (svgFilterVector3{x: -alphaX / 255, y: -alphaY / 255, z: 1}).normalized()
	if !ok {
		t.Fatal("failed to normalize expected normal")
	}
	positions := []struct {
		name string
		x, y int
	}{
		{"top-left", bounds.Min.X, bounds.Min.Y},
		{"top", 0, bounds.Min.Y},
		{"top-right", bounds.Max.X - 1, bounds.Min.Y},
		{"left", bounds.Min.X, 9},
		{"interior", 0, 9},
		{"right", bounds.Max.X - 1, 9},
		{"bottom-left", bounds.Min.X, bounds.Max.Y - 1},
		{"bottom", 0, bounds.Max.Y - 1},
		{"bottom-right", bounds.Max.X - 1, bounds.Max.Y - 1},
	}
	kernels := []struct {
		name string
		x, y float64
	}{
		{"fractional-isotropic", 0.5, 0.5},
		{"fractional-anisotropic", 0.5, 1.75},
		{"noninteger-anisotropic", 1.25, 2.5},
	}
	for _, kernel := range kernels {
		t.Run(kernel.name, func(t *testing.T) {
			for _, position := range positions {
				t.Run(position.name, func(t *testing.T) {
					got, err := svgFilterSurfaceNormalForTransform(src, position.x, position.y, 2, kernel.x, kernel.y, identity())
					if err != nil {
						t.Fatal(err)
					}
					if math.Abs(got.x-want.x) > 0.01 ||
						math.Abs(got.y-want.y) > 0.01 ||
						math.Abs(got.z-want.z) > 0.01 {
						t.Fatalf("normal at (%d,%d) with kernelUnitLength (%v,%v) = %+v, want %+v", position.x, position.y, kernel.x, kernel.y, got, want)
					}
				})
			}
		})
	}
}


func TestSVGFilterDistantLightAzimuthWrapAndElevationEndpoints(t *testing.T) {
	base, err := svgFilterDistantLightDirection(45, 30)
	if err != nil {
		t.Fatal(err)
	}
	for _, azimuth := range []float64{405, -315, 1125} {
		got, err := svgFilterDistantLightDirection(azimuth, 30)
		if err != nil {
			t.Fatalf("azimuth %v: %v", azimuth, err)
		}
		if math.Abs(got.x-base.x) > 1e-12 || math.Abs(got.y-base.y) > 1e-12 || math.Abs(got.z-base.z) > 1e-12 {
			t.Fatalf("azimuth %v direction = %+v, want equivalent to %+v", azimuth, got, base)
		}
	}

	for _, tc := range []struct {
		elevation float64
		wantZ     float64
	}{
		{elevation: -90, wantZ: -1},
		{elevation: 90, wantZ: 1},
	} {
		got, err := svgFilterDistantLightDirection(137, tc.elevation)
		if err != nil {
			t.Fatalf("elevation %v: %v", tc.elevation, err)
		}
		if math.Abs(got.x) > 1e-12 || math.Abs(got.y) > 1e-12 || math.Abs(got.z-tc.wantZ) > 1e-12 {
			t.Fatalf("elevation %v direction = %+v, want (0,0,%v)", tc.elevation, got, tc.wantZ)
		}
	}
}
