package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"math"
	"strconv"
	"testing"
)

// Source: filter_gaussian_blur_2d_precision_test.go
func TestGaussianBlurRGBAAnisotropicTwoAxisImpulseMatchesSeparableKernel(t *testing.T) {
	bounds := image.Rect(-4, 7, 5, 16)
	src := image.NewRGBA(bounds)
	centerX, centerY := 0, 11
	src.SetRGBA(centerX, centerY, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	tmp := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)

	const sigmaX, sigmaY = 1.25, 0.75
	gaussianBlurRGBA(dst, tmp, src, sigmaX, sigmaY)
	kx, ky := gaussianKernel(sigmaX), gaussianKernel(sigmaY)
	rx, ry := len(kx)/2, len(ky)/2
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			ix, iy := x-centerX+rx, y-centerY+ry
			want := 0.0
			if ix >= 0 && ix < len(kx) && iy >= 0 && iy < len(ky) {
				want = 255 * kx[ix] * ky[iy]
			}
			got := dst.RGBAAt(x, y)
			wantByte := uint8(math.Round(want))
			difference := int(got.R) - int(wantByte)
			if difference < 0 {
				difference = -difference
			}
			if difference > 1 || got.R != got.G || got.G != got.B || got.R != got.A {
				t.Fatalf("pixel (%d,%d) = %#v, expected near separable impulse value %d", x, y, got, wantByte)
			}
		}
	}
}

// Source: filter_gaussian_blur_color_space_test.go
func TestGaussianBlurColorInterpolationChangesMidpointAsExpected(t *testing.T) {
	bounds := image.Rect(0, 0, 9, 3)
	source := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if x >= 4 {
				source.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
			} else {
				source.SetRGBA(x, y, color.RGBA{A: 255})
			}
		}
	}

	sRGB := image.NewRGBA(bounds)
	sRGBTmp := image.NewRGBA(bounds)
	gaussianBlurRGBA(sRGB, sRGBTmp, source, 1, 0)

	linearInput := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linearInput, source, true)
	linearOutput := image.NewRGBA(bounds)
	linearTmp := image.NewRGBA(bounds)
	gaussianBlurRGBA(linearOutput, linearTmp, linearInput, 1, 0)
	convertFilterSurfaceColorSpace(linearOutput, linearOutput, false)

	sRGBMidpoint := sRGB.RGBAAt(4, 1)
	linearMidpoint := linearOutput.RGBAAt(4, 1)
	if linearMidpoint.R <= sRGBMidpoint.R+20 {
		t.Fatalf("linearRGB midpoint red = %d, sRGB = %d; want visibly brighter linear-light blur", linearMidpoint.R, sRGBMidpoint.R)
	}
	if linearMidpoint.R != linearMidpoint.G || linearMidpoint.G != linearMidpoint.B {
		t.Fatalf("linearRGB midpoint is not neutral gray: %#v", linearMidpoint)
	}
	if linearMidpoint.A != 255 || sRGBMidpoint.A != 255 {
		t.Fatalf("opaque input blur alpha changed: linear=%d sRGB=%d", linearMidpoint.A, sRGBMidpoint.A)
	}
}

// Source: filter_gaussian_blur_conformance_test.go
func TestParseFilterDeviationSVGNumberPairs(t *testing.T) {
	tests := []struct {
		name string
		input string
		wantX, wantY float64
		wantErr bool
	}{
		{name: "empty defaults to zero"},
		{name: "single value", input: "2.5", wantX: 2.5, wantY: 2.5},
		{name: "whitespace pair", input: "2 3", wantX: 2, wantY: 3},
		{name: "comma pair", input: "2, 3", wantX: 2, wantY: 3},
		{name: "signed exponent", input: "+2e-1 -0", wantX: 0.2, wantY: 0},
		{name: "negative X", input: "-1 2", wantErr: true},
		{name: "negative Y", input: "1 -2", wantErr: true},
		{name: "missing second value", input: "1,", wantErr: true},
		{name: "extra value", input: "1 2 3", wantErr: true},
		{name: "missing separator", input: "1.2.3", wantErr: true},
		{name: "trailing comma", input: "1 2,", wantErr: true},
		{name: "non-finite", input: "NaN", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y, err := parseFilterDeviation(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseFilterDeviation(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if err == nil && (math.Abs(x-tt.wantX) > 1e-12 || math.Abs(y-tt.wantY) > 1e-12) {
				t.Fatalf("parseFilterDeviation(%q) = (%v,%v), want (%v,%v)", tt.input, x, y, tt.wantX, tt.wantY)
			}
		})
	}
}

func TestGaussianKernelIsNormalizedSymmetricAndFinite(t *testing.T) {
	for _, sigma := range []float64{0, 0.1, 0.5, 1, 2.25, 8} {
		t.Run(fmtFloat(sigma), func(t *testing.T) {
			kernel := gaussianKernel(sigma)
			if len(kernel) == 0 || len(kernel)%2 != 1 {
				t.Fatalf("kernel length = %d, want positive odd length", len(kernel))
			}
			sum := 0.0
			for i, weight := range kernel {
				if math.IsNaN(weight) || math.IsInf(weight, 0) || weight < 0 {
					t.Fatalf("kernel[%d] = %v, want finite nonnegative weight", i, weight)
				}
				sum += weight
				if math.Abs(weight-kernel[len(kernel)-1-i]) > 1e-15 {
					t.Fatalf("kernel is not symmetric at index %d", i)
				}
			}
			if math.Abs(sum-1) > 1e-12 {
				t.Fatalf("kernel sum = %.17g, want 1", sum)
			}
			if sigma == 0 && (len(kernel) != 1 || kernel[0] != 1) {
				t.Fatalf("zero-sigma kernel = %v, want [1]", kernel)
			}
		})
	}
}

func fmtFloat(value float64) string {
	return strconv.FormatFloat(value, 'g', -1, 64)
}

// Source: filter_gaussian_blur_filter_region_intersection_render_test.go
func TestSVGGaussianBlurPrimitiveRegionIntersectsFilterRegion(t *testing.T) {
	tests := []struct {
		name string
		x, y, width, height string
		want imageRect
	}{
		{name: "partial overlap clipped by filter region", x: "-1", y: "2", width: "3", height: "3", want: imageRect{minX: 0, minY: 2, maxX: 2, maxY: 5}},
		{name: "disjoint primitive region", x: "8", y: "2", width: "2", height: "3", want: imageRect{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
				<defs>
					<filter id="region-intersection" filterUnits="userSpaceOnUse"
						x="0" y="0" width="7" height="7" primitiveUnits="userSpaceOnUse">
						<feGaussianBlur stdDeviation="0.7" x="` + tt.x + `" y="` + tt.y + `" width="` + tt.width + `" height="` + tt.height + `"/>
					</filter>
				</defs>
				<rect width="7" height="7" fill="red" filter="url(#region-intersection)"/>
			</svg>`)
			img, err := Render(source, Options{Width: 7, Height: 7})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 7; y++ {
				for x := 0; x < 7; x++ {
					got := img.RGBAAt(x, y)
					inside := x >= tt.want.minX && x < tt.want.maxX && y >= tt.want.minY && y < tt.want.maxY
					if inside {
						if got.A == 0 || got.R == 0 {
							t.Errorf("pixel inside region intersection at (%d,%d) = %#v, want red contribution", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("pixel outside region intersection at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}

// imageRect keeps expected pixel bounds explicit without coupling the fixture
// to the implementation's internal rectangle helpers.
type imageRect struct {
	minX, minY, maxX, maxY int
}

// Source: filter_gaussian_blur_fractional_region_render_test.go
func TestSVGGaussianBlurFractionalNegativePrimitiveRegionClipsToViewport(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="6">
		<defs>
			<filter id="fractional-negative-blur" filterUnits="userSpaceOnUse"
				x="0" y="0" width="6" height="6" primitiveUnits="userSpaceOnUse">
				<feGaussianBlur in="SourceGraphic" stdDeviation="0.8"
					x="-1.5" y="1.25" width="3.25" height="2.5"/>
			</filter>
		</defs>
		<rect width="6" height="6" fill="red" filter="url(#fractional-negative-blur)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 6, Height: 6})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// The user-space primitive rectangle is [-1.5,1.75) x [1.25,3.75).
	// Raster bounds use floor(min)/ceil(max), then clip to the 6x6 viewport.
	for y := 0; y < 6; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 0 && x < 2 && y >= 1 && y < 4
			if inside {
				if got.R == 0 || got.A == 0 {
					t.Errorf("pixel inside fractional primitive region at (%d,%d) = %#v, want blurred red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside fractional primitive region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_gaussian_blur_linear_rgb_scratch_allocation_failure_test.go
func TestSVGFilterGaussianBlurReleasesLinearInputAndOutputWhenScratchAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feGaussianBlur",
			attrs: map[string]string{"stdDeviation": "1 1"},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 47, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic, the converted linearRGB input, and the primitive output
	// fit. The additional two-axis Gaussian blur scratch surface must fail.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"blur-linear-scratch": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "blur-linear-scratch")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB two-axis Gaussian blur scratch allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed Gaussian blur scratch allocation = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed Gaussian blur = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB Gaussian blur scratch allocation failure")
	}

	// sRGB still needs the blur scratch, but no converted input surface. The
	// same budget must therefore be sufficient for a successful retry.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "blur-linear-scratch"); err != nil {
		t.Fatalf("sRGB Gaussian blur retry after scratch allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB Gaussian blur retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after Gaussian blur retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatal("sRGB Gaussian blur retry produced a transparent output pixel")
	}
}

// Source: filter_gaussian_blur_linear_rgb_scratch_budget_test.go
func TestSVGFilterGaussianBlurReleasesLinearRGBInputAndOutputWhenScratchAllocationFails(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
			"color-interpolation-filters": "linearRGB",
		},
		children: []*svgNode{{
			name: "feGaussianBlur",
			attrs: map[string]string{"stdDeviation": "1"},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "red",
	}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst.SetRGBA(0, 0, color.RGBA{B: 67, A: 255})
	before := append([]byte(nil), dst.Pix...)

	// SourceGraphic, the linearRGB conversion input, and the primitive output
	// fit exactly. The additional two-axis blur scratch Surface must fail.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	ids := map[string]*svgNode{"gaussian": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "gaussian")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("linearRGB two-axis blur scratch allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after failed linearRGB blur = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after failed linearRGB blur = %v, want empty", budget.filterStack)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("destination changed after linearRGB blur scratch allocation failure")
	}

	// sRGB removes the conversion Surface. The output and blur scratch now fit
	// in the exact same remaining budget and prove all failed allocations were
	// released during unwind.
	filter.attrs["color-interpolation-filters"] = "sRGB"
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "gaussian"); err != nil {
		t.Fatalf("sRGB GaussianBlur retry after scratch allocation failure = %v", err)
	}
	if got := budget.usedPixels; got != baseline {
		t.Fatalf("temporary pixels after sRGB blur retry = %d, want baseline %d", got, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after blur retry = %v, want empty", budget.filterStack)
	}
	if got := dst.RGBAAt(0, 0); got.A == 0 {
		t.Fatal("sRGB GaussianBlur retry produced a transparent output pixel")
	}
}

func TestSVGFilterGaussianBlurOneAxisReleasesLinearRGBInputWhenOutputAllocationFails(t *testing.T) {
	for _, deviation := range []string{"1 0", "0 1"} {
		t.Run(deviation, func(t *testing.T) {
			filter := &svgNode{
				name: "filter",
				attrs: map[string]string{
					"filterUnits": "userSpaceOnUse",
					"x": "0", "y": "0", "width": "2", "height": "2",
					"color-interpolation-filters": "linearRGB",
				},
				children: []*svgNode{{
					name: "feGaussianBlur",
					attrs: map[string]string{"stdDeviation": deviation},
				}},
			}
			target := &svgNode{name: "rect", attrs: map[string]string{
				"width": "2", "height": "2", "fill": "red",
			}}
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			dst.SetRGBA(0, 0, color.RGBA{G: 61, A: 255})
			before := append([]byte(nil), dst.Pix...)

			// SourceGraphic and the linearRGB input conversion fit; the
			// primitive output allocation must fail. One-axis blur itself
			// requires no additional Gaussian scratch Surface.
			baseline := maxTemporarySurfacePixels - 8
			budget := &temporarySurfaceBudget{
				usedPixels: baseline,
				filterStack: make(map[string]bool),
			}
			ids := map[string]*svgNode{"one-axis-gaussian": filter}

			err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
				ids, make(map[string]bool), make(map[string]bool), budget, "one-axis-gaussian")
			if !errors.Is(err, ErrTemporaryPixelLimit) {
				t.Fatalf("linearRGB one-axis blur output allocation error = %v, want ErrTemporaryPixelLimit", err)
			}
			if got := budget.usedPixels; got != baseline {
				t.Fatalf("temporary pixels after failed one-axis blur = %d, want baseline %d", got, baseline)
			}
			if len(budget.filterStack) != 0 {
				t.Fatalf("filter recursion stack after failed one-axis blur = %v, want empty", budget.filterStack)
			}
			if !bytes.Equal(dst.Pix, before) {
				t.Fatal("destination changed after one-axis blur output allocation failure")
			}

			filter.attrs["color-interpolation-filters"] = "sRGB"
			if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
				ids, make(map[string]bool), make(map[string]bool), budget, "one-axis-gaussian"); err != nil {
				t.Fatalf("sRGB one-axis blur retry after allocation failure = %v", err)
			}
			if got := budget.usedPixels; got != baseline {
				t.Fatalf("temporary pixels after one-axis retry = %d, want baseline %d", got, baseline)
			}
			if len(budget.filterStack) != 0 {
				t.Fatalf("filter recursion stack after one-axis retry = %v, want empty", budget.filterStack)
			}
			if got := dst.RGBAAt(0, 0); got.A == 0 {
				t.Fatal("sRGB one-axis blur retry produced a transparent output pixel")
			}
		})
	}
}

// Source: filter_gaussian_blur_sampling_test.go
func TestGaussianBlurRGBAUsesPremultipliedChannelsAtNonzeroOrigin(t *testing.T) {
	bounds := image.Rect(-5, 5, 4, 6)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-1, 5, color.RGBA{R: 64, A: 128})
	tmp := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)

	gaussianBlurRGBA(dst, tmp, src, 1, 0)

	foundContribution := false
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		got := dst.RGBAAt(x, 5)
		if got.R > got.A || got.G > got.A || got.B > got.A {
			t.Fatalf("blurred pixel (%d,5) = %#v, violates premultiplied channel bounds", x, got)
		}
		if got.A > 0 {
			foundContribution = true
		}
	}
	if !foundContribution {
		t.Fatal("blur produced no contribution from the semi-transparent source pixel")
	}
	if got := dst.RGBAAt(bounds.Min.X, 5); got != (color.RGBA{}) {
		t.Fatalf("far edge pixel = %#v, want transparent outside kernel support", got)
	}
}

func TestGaussianBlurRGBAZeroDeviationIsIdentity(t *testing.T) {
	bounds := image.Rect(4, -2, 7, 1)
	src := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			src.SetRGBA(x, y, color.RGBA{R: uint8(20 + x), G: uint8(40 + y), B: 30, A: 128})
		}
	}
	tmp := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)
	gaussianBlurRGBA(dst, tmp, src, 0, 0)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got, want := dst.RGBAAt(x, y), src.RGBAAt(x, y); got != want {
				t.Fatalf("zero-deviation pixel (%d,%d) = %#v, want %#v", x, y, got, want)
			}
		}
	}
}

// Source: filter_gaussian_blur_transparent_edge_test.go
func TestGaussianBlurRGBATransparentColoredPixelsDoNotCreateColorHalo(t *testing.T) {
	bounds := image.Rect(-4, 2, 5, 3)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 2, color.RGBA{R: 128, A: 128})
	tmp := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)

	gaussianBlurRGBA(dst, tmp, src, 1.2, 0)
	found := false
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		got := dst.RGBAAt(x, 2)
		if got.B != 0 || got.G != 0 {
			t.Fatalf("blurred pixel (%d,2) = %#v; transparent blue/green must not bleed into red", x, got)
		}
		if got.A > 0 {
			found = true
		}
		if got.R > got.A {
			t.Fatalf("blurred pixel (%d,2) = %#v; premultiplied red exceeds alpha", x, got)
		}
	}
	if !found {
		t.Fatal("semi-transparent red impulse produced no blur contribution")
	}
}

func TestGaussianBlurRGBAFullyTransparentColoredStorageStaysTransparent(t *testing.T) {
	bounds := image.Rect(0, 0, 5, 1)
	src := image.NewRGBA(bounds)
	// Deliberately place nonzero RGB under zero alpha to detect accidental
	// straight-alpha convolution. Such storage is invalid premultiplied RGBA
	// input, so the filter's premultiplied invariant must suppress the color.
	src.Pix[src.PixOffset(2, 0)] = 255
	tmp := image.NewRGBA(bounds)
	dst := image.NewRGBA(bounds)
	gaussianBlurRGBA(dst, tmp, src, 1, 0)
	for x := 0; x < 5; x++ {
		if got := dst.RGBAAt(x, 0); got != (color.RGBA{}) {
			t.Fatalf("pixel (%d,0) = %#v, want transparent black", x, got)
		}
	}
}
