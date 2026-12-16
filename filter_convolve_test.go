package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
)

// Consolidated from filter_convolve_2d_edge_modes_public_render_test.go
// The first kernel tap samples the upper-left diagonal neighbor when target
// is the lower-right cell. At the top-left output pixel this crosses both
// input boundaries, exercising the two-dimensional edge rule end to end.
func TestSVGConvolveMatrixTwoDimensionalEdgeModesPublicRender(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"duplicate", [4]uint8{255, 0, 0, 255}},
		{"wrap", [4]uint8{255, 255, 0, 255}},
		{"none", [4]uint8{0, 0, 0, 0}},
	}

	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<defs><filter id="f" color-interpolation-filters="sRGB">
					<feConvolveMatrix order="2 2" kernelMatrix="1 0 0 0"
						targetX="1" targetY="1" edgeMode="` + tc.mode + `"/>
				</filter></defs>
				<g filter="url(#f)">
					<rect width="1" height="1" fill="red"/>
					<rect x="1" width="1" height="1" fill="lime"/>
					<rect y="1" width="1" height="1" fill="blue"/>
					<rect x="1" y="1" width="1" height="1" fill="yellow"/>
				</g>
			</svg>`)
			img, err := Render(source, Options{Width: 2, Height: 2})
			if err != nil {
				t.Fatalf("Render(edgeMode=%s): %v", tc.mode, err)
			}
			got := img.RGBAAt(0, 0)
			pixel := [4]uint8{got.R, got.G, got.B, got.A}
			if pixel != tc.want {
				t.Fatalf("top-left 2D edge sample = %v, want %v", pixel, tc.want)
			}
		})
	}
}

// Consolidated from filter_convolve_bias_test.go
func TestConvolveMatrixAppliesBiasAfterDividingKernelResult(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{R: 40, G: 20, B: 10, A: 128})

	dst := image.NewRGBA(bounds)
	// The source channels are divided by two, then bias adds 0.25 * 255
	// to each channel. The resulting premultiplied RGB remains below alpha.
	convolveMatrixRGBA(dst, src, []float64{1}, 1, 1, 2, 0.25, 0, 0, "none", false)

	got := dst.Pix[:4]
	want := []uint8{84, 74, 69, 128}
	for channel := range want {
		if got[channel] != want[channel] {
			t.Fatalf("biased convolution premultiplied channel %d = %d, want %d (all channels: %v)", channel, got[channel], want[channel], got)
		}
	}
}

func TestParseConvolveMatrixReadsBias(t *testing.T) {
	node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
		"order": "1",
		"kernelMatrix": "1",
		"divisor": "2",
		"bias": "0.25",
	}}
	_, _, _, _, bias, _, _, _, _, err := parseConvolveMatrix(node)
	if err != nil {
		t.Fatalf("parseConvolveMatrix() error = %v", err)
	}
	if bias != 0.25 {
		t.Fatalf("parsed bias = %v, want 0.25", bias)
	}
}

func TestConvolveMatrixPreserveAlphaKeepsCenterAlphaWithBias(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{R: 40, G: 20, B: 10, A: 128})

	dst := image.NewRGBA(bounds)
	// Bias affects the convolved color channels, but preserveAlpha keeps
	// the destination alpha equal to the unfiltered center pixel.
	convolveMatrixRGBA(dst, src, []float64{1}, 1, 1, 4, 0.25, 0, 0, "none", true)

	got := dst.Pix[:4]
	want := []uint8{74, 69, 66, 128}
	for channel := range want {
		if got[channel] != want[channel] {
			t.Fatalf("preserveAlpha convolution channel %d = %d, want %d (all channels: %v)", channel, got[channel], want[channel], got)
		}
	}
}

// Consolidated from filter_convolve_color_space_test.go
func TestConvolveMatrixHonorsLinearRGB(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 1)
	src := image.NewRGBA(bounds)
	src.SetRGBA(0, 0, color.RGBA{A: 255})
	src.SetRGBA(1, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	src.SetRGBA(2, 0, color.RGBA{A: 255})

	kernel := []float64{0, 0.5, 0.5}
	srgb := image.NewRGBA(bounds)
	convolveMatrixRGBA(srgb, src, kernel, 3, 1, 1, 0, 1, 0, "duplicate", false)

	linearInput := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linearInput, src, true)
	linearConvolved := image.NewRGBA(bounds)
	convolveMatrixRGBA(linearConvolved, linearInput, kernel, 3, 1, 1, 0, 1, 0, "duplicate", false)
	linear := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linear, linearConvolved, false)

	gotSRGB := srgb.RGBAAt(1, 0)
	gotLinear := linear.RGBAAt(1, 0)
	if gotSRGB.R < 126 || gotSRGB.R > 129 {
		t.Fatalf("sRGB convolution red = %d, want approximately 128", gotSRGB.R)
	}
	if gotLinear.R < 186 || gotLinear.R > 190 {
		t.Fatalf("linearRGB convolution red = %d, want approximately 188", gotLinear.R)
	}
	if gotLinear.A != 255 || gotSRGB.A != 255 {
		t.Fatalf("convolution changed opaque alpha: linearRGB=%d sRGB=%d", gotLinear.A, gotSRGB.A)
	}
}

// Consolidated from filter_convolve_default_edge_mode_test.go
func TestSVGConvolveMatrixDefaultsToDuplicateEdgeMode(t *testing.T) {
	render := func(edgeMode string) []byte {
		edgeAttribute := ""
		if edgeMode != "" {
			edgeAttribute = ` edgeMode="` + edgeMode + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="1">
			<defs>
				<filter id="convolve" color-interpolation-filters="sRGB">
					<feConvolveMatrix order="3 1" kernelMatrix="1 0 0"
						targetX="1" targetY="0"` + edgeAttribute + `/>
				</filter>
			</defs>
			<g filter="url(#convolve)">
				<rect width="1" height="1" fill="#202020"/>
				<rect x="1" width="1" height="1" fill="#404040"/>
				<rect x="2" width="1" height="1" fill="#606060"/>
				<rect x="3" width="1" height="1" fill="#808080"/>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 4, 1
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(edgeMode=%q): %v", edgeMode, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	implicit := render("")
	explicit := render("duplicate")
	if !bytes.Equal(implicit, explicit) {
		t.Fatal("feConvolveMatrix without edgeMode must behave like edgeMode=\"duplicate\"")
	}
}

// Consolidated from filter_convolve_defaults_test.go
func TestParseConvolveMatrixDefaults(t *testing.T) {
	tests := []struct {
		name       string
		attrs      map[string]string
		columns    int
		rows       int
		divisor    float64
		targetX    int
		targetY    int
	}{
		{
			name:    "default order uses centered 3x3 kernel",
			attrs:   map[string]string{"kernelMatrix": "1 2 1 2 4 2 1 2 1"},
			columns: 3,
			rows:    3,
			divisor: 16,
			targetX: 1,
			targetY: 1,
		},
		{
			name:    "zero kernel sum defaults divisor to one",
			attrs:   map[string]string{"order": "2 1", "kernelMatrix": "1 -1"},
			columns: 2,
			rows:    1,
			divisor: 1,
			targetX: 1,
			targetY: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: tc.attrs}
			_, columns, rows, divisor, _, targetX, targetY, edgeMode, preserveAlpha, err := parseConvolveMatrix(node)
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			if columns != tc.columns || rows != tc.rows {
				t.Errorf("kernel dimensions = %dx%d, want %dx%d", columns, rows, tc.columns, tc.rows)
			}
			if divisor != tc.divisor {
				t.Errorf("default divisor = %v, want %v", divisor, tc.divisor)
			}
			if targetX != tc.targetX || targetY != tc.targetY {
				t.Errorf("default target = (%d,%d), want (%d,%d)", targetX, targetY, tc.targetX, tc.targetY)
			}
			if edgeMode != "duplicate" {
				t.Errorf("default edgeMode = %q, want duplicate", edgeMode)
			}
			if preserveAlpha {
				t.Error("default preserveAlpha = true, want false")
			}
		})
	}
}

// Consolidated from filter_convolve_edge_mode_preserve_alpha_matrix_test.go
func TestConvolveMatrixEdgeModesCombinedWithPreserveAlpha(t *testing.T) {
	bounds := image.Rect(-2, 3, 0, 4)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-2, 3, color.RGBA{R: 20, G: 10, B: 5, A: 64})
	src.SetRGBA(-1, 3, color.RGBA{R: 40, G: 20, B: 10, A: 128})

	for _, mode := range []string{"duplicate", "wrap", "none"} {
		t.Run(mode, func(t *testing.T) {
			ordinary := image.NewRGBA(bounds)
			preserved := image.NewRGBA(bounds)
			kernel := []float64{1, 1, 1}
			convolveMatrixRGBA(ordinary, src, kernel, 3, 1, 1, 0, 3, 0, mode, false)
			convolveMatrixRGBA(preserved, src, kernel, 3, 1, 1, 0, 3, 0, mode, true)

			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				got := preserved.RGBAAt(x, 3)
				baseline := ordinary.RGBAAt(x, 3)
				if got.R != baseline.R || got.G != baseline.G || got.B != baseline.B {
					t.Errorf("preserveAlpha changed convolved RGB at x=%d: got %#v, ordinary %#v", x, got, baseline)
				}
				if want := src.RGBAAt(x, 3).A; got.A != want {
					t.Errorf("preserveAlpha output alpha at x=%d = %d, want source alpha %d", x, got.A, want)
				}
			}
		})
	}
}

// Consolidated from filter_convolve_edge_mode_test.go
func TestConvolveMatrixEdgeModesWithNonZeroBounds(t *testing.T) {
	bounds := image.Rect(-1, 4, 2, 5)
	src := image.NewRGBA(bounds)
	for x, red := range []uint8{10, 20, 30} {
		src.SetRGBA(bounds.Min.X+x, bounds.Min.Y, color.RGBA{R: red, A: 255})
	}

	tests := []struct {
		name string
		want [3]color.RGBA
	}{
		{
			name: "duplicate",
			want: [3]color.RGBA{
				{R: 10, A: 255},
				{R: 10, A: 255},
				{R: 20, A: 255},
			},
		},
		{
			name: "wrap",
			want: [3]color.RGBA{
				{R: 30, A: 255},
				{R: 10, A: 255},
				{R: 20, A: 255},
			},
		},
		{
			name: "none",
			want: [3]color.RGBA{
				{},
				{R: 10, A: 255},
				{R: 20, A: 255},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(bounds)
			convolveMatrixRGBA(dst, src, []float64{1, 0, 0}, 3, 1, 1, 0, 1, 0, tc.name, false)

			for x, want := range tc.want {
				point := image.Pt(bounds.Min.X+x, bounds.Min.Y)
				if got := dst.RGBAAt(point.X, point.Y); got != want {
					t.Errorf("pixel at (%d,%d) = %#v, want %#v", point.X, point.Y, got, want)
				}
			}
		})
	}
}

// Consolidated from filter_convolve_filter_region_intersection_render_test.go
func TestSVGConvolvePrimitiveRegionIntersectsFilterRegion(t *testing.T) {
	tests := []struct {
		name string
		primitiveX, primitiveY, primitiveWidth, primitiveHeight string
		insideX, insideY int
		wantInside bool
	}{
		{name: "partial overlap", primitiveX: "-1", primitiveY: "2", primitiveWidth: "3", primitiveHeight: "3", insideX: 1, insideY: 3, wantInside: true},
		{name: "disjoint", primitiveX: "8", primitiveY: "2", primitiveWidth: "2", primitiveHeight: "3", insideX: 1, insideY: 3, wantInside: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
				<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="7" height="7" primitiveUnits="userSpaceOnUse">
					<feConvolveMatrix order="1" kernelMatrix="1" edgeMode="none"
						x="` + tc.primitiveX + `" y="` + tc.primitiveY + `" width="` + tc.primitiveWidth + `" height="` + tc.primitiveHeight + `"/>
				</filter></defs>
				<rect width="7" height="7" fill="red" filter="url(#f)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 7, 7
			img, err := Render(source, opts)
			if err != nil { t.Fatalf("Render(): %v", err) }
			for y := 0; y < 7; y++ {
				for x := 0; x < 7; x++ {
					got := img.RGBAAt(x, y)
					// The primitive's expected intersection is checked at a known
					// interior sample; all other pixels outside that intersection
					// must remain transparent.
					inIntersection := false
					if tc.wantInside { inIntersection = x >= 0 && x < 2 && y >= 2 && y < 5 }
					if inIntersection {
						if got.A == 0 { t.Errorf("intersection pixel (%d,%d) is transparent", x, y) }
					} else if got.A != 0 {
						t.Errorf("pixel outside primitive/filter intersection (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
			got := img.RGBAAt(tc.insideX, tc.insideY)
			if tc.wantInside && got.A == 0 { t.Errorf("expected non-transparent sample at (%d,%d)", tc.insideX, tc.insideY) }
			if !tc.wantInside && got.A != 0 { t.Errorf("disjoint primitive produced pixel at (%d,%d): %#v", tc.insideX, tc.insideY, got) }
		})
	}
}

// Consolidated from filter_convolve_kernel_unit_length_render_test.go
func TestSVGConvolveMatrixKernelUnitLengthChangesRenderedSampling(t *testing.T) {
	render := func(kernelUnitLength string) *image.RGBA {
		unit := ""
		if kernelUnitLength != "" {
			unit = ` kernelUnitLength="` + kernelUnitLength + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
			<defs><filter id="f">
				<feConvolveMatrix order="2 1" kernelMatrix="0 1" targetX="0" targetY="0" edgeMode="none"` + unit + `/>
			</filter></defs>
			<g filter="url(#f)">
				<rect x="0" width="1" height="1" fill="#101010"/>
				<rect x="1" width="1" height="1" fill="#202020"/>
				<rect x="2" width="1" height="1" fill="#303030"/>
				<rect x="3" width="1" height="1" fill="#404040"/>
				<rect x="4" width="1" height="1" fill="#505050"/>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 5, 1
		img, err := Render(src, opts)
		if err != nil { t.Fatalf("Render(kernelUnitLength=%q): %v", kernelUnitLength, err) }
		return img
	}

	ordinary := render("")
	spaced := render("2")
	if got, want := spaced.RGBAAt(1, 0), ordinary.RGBAAt(2, 0); got != want {
		t.Fatalf("kernelUnitLength=2 output at x=1 = %#v, want source pixel x=3 %#v", got, want)
	}
}

func TestSVGConvolveKernelUnitLengthUsesTargetTransformOnce(t *testing.T) {
	render := func(filtered bool) *image.RGBA {
		filter := ""
		groupOpen, groupClose := "", ""
		if filtered {
			filter = `<defs><filter id="f" primitiveUnits="userSpaceOnUse">
				<feConvolveMatrix order="2 1" kernelMatrix="0 1" targetX="0" targetY="0" edgeMode="none" kernelUnitLength="1"/>
			</filter></defs>`
			groupOpen, groupClose = `<g transform="scale(2)" filter="url(#f)">`, `</g>`
		} else {
			groupOpen, groupClose = `<g transform="scale(2)">`, `</g>`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="2" viewBox="0 0 10 2">` + filter + groupOpen + `
			<rect x="0" width="1" height="1" fill="#101010"/>
			<rect x="1" width="1" height="1" fill="#202020"/>
			<rect x="2" width="1" height="1" fill="#303030"/>
			<rect x="3" width="1" height="1" fill="#404040"/>
			<rect x="4" width="1" height="1" fill="#505050"/>
		` + groupClose + `</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 10, 2
		img, err := Render(src, opts)
		if err != nil { t.Fatalf("Render(filtered=%t): %v", filtered, err) }
		return img
	}

	plain := render(false)
	filtered := render(true)
	// The group transform doubles one user unit to two device pixels. The
	// kernel offset must therefore move two pixels, not four.
	if got, want := filtered.RGBAAt(2, 0), plain.RGBAAt(4, 0); got != want {
		t.Fatalf("transformed convolution sample = %#v, want source pixel at x=4: %#v", got, want)
	}
}

// Consolidated from filter_convolve_kernel_unit_length_test.go
func TestParseConvolveKernelUnitLength(t *testing.T) {
	tests := []struct {
		name string
		raw string
		wantX, wantY float64
		wantPresent, wantErr bool
	}{
		{name: "omitted", wantX: 1, wantY: 1},
		{name: "single value", raw: "2", wantX: 2, wantY: 2, wantPresent: true},
		{name: "two values", raw: "2 3", wantX: 2, wantY: 3, wantPresent: true},
		{name: "comma separated", raw: "2,3", wantX: 2, wantY: 3, wantPresent: true},
		{name: "zero", raw: "0", wantErr: true},
		{name: "negative", raw: "-1", wantErr: true},
		{name: "nan", raw: "NaN", wantErr: true},
		{name: "infinity", raw: "Infinity", wantErr: true},
		{name: "overflow", raw: "1e9999", wantErr: true},
		{name: "unit suffix", raw: "2px", wantErr: true},
		{name: "too many values", raw: "1 2 3", wantErr: true},
		{name: "large finite spacing", raw: "4097", wantX: 4097, wantY: 4097, wantPresent: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{}}
			if tc.raw != "" { node.attrs["kernelUnitLength"] = tc.raw }
			x, y, present, err := parseConvolveKernelUnitLength(node)
			if tc.wantErr {
				if err == nil { t.Fatal("expected invalid kernelUnitLength to be rejected") }
				return
			}
			if err != nil { t.Fatalf("parseConvolveKernelUnitLength: %v", err) }
			if x != tc.wantX || y != tc.wantY || present != tc.wantPresent {
				t.Fatalf("got (%v,%v,present=%t), want (%v,%v,present=%t)", x, y, present, tc.wantX, tc.wantY, tc.wantPresent)
			}
		})
	}
}

func TestConvolveMatrixKernelUnitLengthChangesSampleSpacing(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 5, 1))
	for x, value := range []uint8{10, 20, 30, 40, 50} {
		src.SetRGBA(x, 0, color.RGBA{R: value, G: value, B: value, A: 255})
	}
	dst := image.NewRGBA(src.Bounds())
	convolveMatrixRGBAWithUnitLength(
		dst, src, []float64{0, 1}, 2, 1, 1, 0, 0, 0, "none", false,
		matrix{a: 2, d: 1}, matrix{c: 0, b: 0},
	)
	for x, want := range []uint8{30, 40, 50, 0, 0} {
		got := dst.RGBAAt(x, 0)
		wantAlpha := uint8(255)
		if want == 0 { wantAlpha = 0 }
		if got.R != want || got.A != wantAlpha {
			t.Errorf("pixel x=%d = %#v, want red=%d alpha=%d", x, got, want, wantAlpha)
		}
	}
}

func TestConvolvePrimitiveUnitMatrixUsesTargetAndPrimitiveUnits(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "10", "y": "20", "width": "4", "height": "6"}}
	ids := map[string]*svgNode{}
	userSpace, err := convolvePrimitiveUnitMatrix(target, &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}, identity(), ids)
	if err != nil { t.Fatal(err) }
	if userSpace != identity() { t.Fatalf("userSpaceOnUse matrix = %#v, want identity", userSpace) }

	objectBox, err := convolvePrimitiveUnitMatrix(target, &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "objectBoundingBox"}}, identity(), ids)
	if err != nil { t.Fatal(err) }
	if objectBox != (matrix{a: 4, d: 6, e: 10, f: 20}) {
		t.Fatalf("objectBoundingBox matrix = %#v, want scale 4x6 translated by (10,20)", objectBox)
	}

	// m already contains the target's transform. It must be composed once,
	// not multiplied by nodeTransform(target) a second time.
	parent := matrix{a: 2, d: 3, e: 5, f: 7}
	transformedUserSpace, err := convolvePrimitiveUnitMatrix(target, &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}, parent, ids)
	if err != nil { t.Fatal(err) }
	if transformedUserSpace != parent {
		t.Fatalf("transformed userSpaceOnUse matrix = %#v, want %#v", transformedUserSpace, parent)
	}
	transformedObjectBox, err := convolvePrimitiveUnitMatrix(target, &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "objectBoundingBox"}}, parent, ids)
	if err != nil { t.Fatal(err) }
	want := matrix{a: 8, d: 18, e: 25, f: 67}
	if transformedObjectBox != want {
		t.Fatalf("transformed objectBoundingBox matrix = %#v, want %#v", transformedObjectBox, want)
	}
}

func TestConvolveSampleRGBAInterpolatesWithEdgeModes(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 20, G: 20, B: 20, A: 255})
	src.SetRGBA(1, 0, color.RGBA{R: 100, G: 100, B: 100, A: 255})

	tests := []struct {
		mode string
		want uint8
	}{
		{mode: "duplicate", want: 20},
		{mode: "wrap", want: 60},
		{mode: "none", want: 10},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			got := convolveSampleRGBA(src, -0.5, 0, tc.mode)
			if got[0] != float64(tc.want) {
				t.Fatalf("sample red = %v, want %d", got[0], tc.want)
			}
		})
	}
}

// Consolidated from filter_convolve_list_syntax_test.go
func TestParseConvolveMatrixAcceptsCommaWhitespaceLists(t *testing.T) {
	tests := []struct {
		name  string
		order string
		kernel string
	}{
		{name: "comma followed by whitespace", order: "3, 1", kernel: "1, 0, 0"},
		{name: "whitespace before comma", order: "3 ,1", kernel: "1 , 0 , 0"},
		{name: "whitespace separated order", order: "3 1", kernel: "1 0 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": tc.order, "kernelMatrix": tc.kernel,
			}}
			kernel, columns, rows, _, _, _, _, _, _, err := parseConvolveMatrix(node)
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			if columns != 3 || rows != 1 {
				t.Fatalf("parsed order = %dx%d, want 3x1", columns, rows)
			}
			if len(kernel) != 3 || kernel[0] != 1 || kernel[1] != 0 || kernel[2] != 0 {
				t.Fatalf("parsed kernel = %v, want [1 0 0]", kernel)
			}
		})
	}
}

func TestParseConvolveMatrixRejectsMalformedCommaLists(t *testing.T) {
	tests := []struct {
		name   string
		order  string
		kernel string
	}{
		{name: "leading kernel comma", order: "2 1", kernel: ",1 0"},
		{name: "trailing kernel comma", order: "2 1", kernel: "1 0,"},
		{name: "repeated kernel comma", order: "2 1", kernel: "1,,0"},
		{name: "empty order component", order: "3,,1", kernel: "1 0 0"},
		{name: "leading order comma", order: ",3 1", kernel: "1 0 0"},
		{name: "trailing order comma", order: "3 1,", kernel: "1 0 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": tc.order, "kernelMatrix": tc.kernel,
			}}
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node); err == nil {
				t.Fatal("parseConvolveMatrix() accepted malformed comma-separated list")
			}
		})
	}
}

func TestParseConvolveMatrixAcceptsAdjacentSignedKernelNumbers(t *testing.T) {
	tests := []struct {
		name   string
		kernel string
		want   []float64
	}{
		{name: "adjacent negative", kernel: "1-1", want: []float64{1, -1}},
		{name: "adjacent positive", kernel: "1+1", want: []float64{1, 1}},
		{name: "exponent sign then adjacent negative", kernel: "1e-2-3", want: []float64{0.01, -3}},
		{name: "comma and adjacent sign", kernel: "1,-1", want: []float64{1, -1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": "2 1", "kernelMatrix": tc.kernel,
			}}
			got, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node)
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			for i, want := range tc.want {
				if got[i] != want {
					t.Errorf("kernel[%d] = %v, want %v", i, got[i], want)
				}
			}
		})
	}
}

func TestParseConvolveMatrixRejectsKernelWithoutValidSeparators(t *testing.T) {
	for _, kernel := range []string{"1.2.3", "1x2", "1,,2", "1, ,2", "1,2,"} {
		t.Run(kernel, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": "2 1", "kernelMatrix": kernel,
			}}
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node); err == nil {
				t.Fatalf("parseConvolveMatrix(kernelMatrix=%q) accepted malformed list", kernel)
			}
		})
	}
}

// Consolidated from filter_convolve_matrix_edge_mode_test.go
func TestConvolveMatrixEdgeModesAtInputBoundary(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	src.SetRGBA(1, 0, color.RGBA{B: 255, A: 255})

	tests := []struct {
		name string
		mode string
		want color.RGBA
	}{
		{name: "none", mode: "none", want: color.RGBA{R: 128, A: 128}},
		{name: "duplicate", mode: "duplicate", want: color.RGBA{R: 255, A: 255}},
		{name: "wrap", mode: "wrap", want: color.RGBA{R: 128, B: 128, A: 255}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(src.Bounds())
			convolveMatrixRGBA(dst, src, []float64{1, 1}, 2, 1, 2, 0, 1, 0, tc.mode, false)
			got := dst.RGBAAt(0, 0)
			if got != tc.want {
				t.Fatalf("left-edge convolution pixel = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestConvolveMatrixNonCentralTargetUsesSpecifiedKernelCell(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	src.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	src.SetRGBA(2, 0, color.RGBA{B: 255, A: 255})

	dst := image.NewRGBA(src.Bounds())
	convolveMatrixRGBA(dst, src, []float64{1, 0}, 2, 1, 1, 0, 0, 0, "none", false)
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("targetX=0 output at origin = %#v, want red from current cell", got)
	}
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("targetX=0 output at x=1 = %#v, want green from current cell", got)
	}
}

// Consolidated from filter_convolve_matrix_primitive_subregion_render_test.go
func TestSVGConvolveMatrixOutputIsClippedByPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feConvolveMatrix in="SourceGraphic" order="2 1" kernelMatrix="1 1"
				divisor="2" targetX="0" edgeMode="none" x="3" y="1" width="1" height="4"/>
		</filter></defs>
		<rect x="3" y="1" width="3" height="4" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 && y >= 1 && y < 5 {
				if got.R < 240 || got.A < 240 {
					t.Fatalf("pixel (%d,%d) = %#v, want opaque red convolution result inside primitive subregion", x, y, got)
				}
			} else if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside primitive subregion", x, y, got)
			}
		}
	}
}

// Consolidated from filter_convolve_non_square_target_divisor_test.go
func TestConvolveMatrixNonSquareKernelExplicitTargetAndDivisor(t *testing.T) {
	bounds := image.Rect(-1, 4, 2, 6)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-1, 4, color.RGBA{R: 10, G: 10, B: 10, A: 255})
	src.SetRGBA(0, 4, color.RGBA{R: 20, G: 20, B: 20, A: 255})
	src.SetRGBA(1, 4, color.RGBA{R: 30, G: 30, B: 30, A: 255})
	src.SetRGBA(-1, 5, color.RGBA{R: 40, G: 40, B: 40, A: 255})
	src.SetRGBA(0, 5, color.RGBA{R: 60, G: 60, B: 60, A: 255})
	src.SetRGBA(1, 5, color.RGBA{R: 80, G: 80, B: 80, A: 255})

	dst := image.NewRGBA(bounds)
	convolveMatrixRGBA(dst, src, []float64{0, 0, 0, 0, 1, 0}, 3, 2, 1.5, 0, 1, 0, "duplicate", false)
	if got, want := dst.RGBAAt(0, 4), (color.RGBA{R: 40, G: 40, B: 40, A: 170}); got != want {
		t.Fatalf("non-square convolution output = %#v, want %#v", got, want)
	}
}

func TestSVGConvolveMatrixNonSquareKernelTargetAndDivisor(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs><filter id="f">
			<feConvolveMatrix order="3 2" kernelMatrix="0 0 0 0 1 0"
				targetX="1" targetY="0" divisor="1.5" edgeMode="duplicate"/>
		</filter></defs>
		<g filter="url(#f)">
			<rect width="1" height="1" fill="#0a0a0a"/>
			<rect x="1" width="1" height="1" fill="#141414"/>
			<rect x="2" width="1" height="1" fill="#1e1e1e"/>
			<rect y="1" width="1" height="1" fill="#282828"/>
			<rect x="1" y="1" width="1" height="1" fill="#3c3c3c"/>
			<rect x="2" y="1" width="1" height="1" fill="#505050"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 3, 2
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	if got, want := img.RGBAAt(1, 0), (color.RGBA{R: 20, G: 20, B: 20, A: 170}); got != want {
		t.Fatalf("rendered non-square convolution pixel = %#v, want %#v", got, want)
	}
}

// Consolidated from filter_convolve_order_syntax_test.go
func TestParseConvolveMatrixOrderNumberOptionalNumberSyntax(t *testing.T) {
	tests := []struct {
		name    string
		order   string
		columns int
		rows    int
		wantErr bool
	}{
		{name: "single dimension", order: "3", columns: 3, rows: 3},
		{name: "explicit positive single dimension", order: "+3", columns: 3, rows: 3},
		{name: "whitespace separator", order: "3 2", columns: 3, rows: 2},
		{name: "comma separator", order: "3,2", columns: 3, rows: 2},
		{name: "comma whitespace separator", order: "3 , 2", columns: 3, rows: 2},
		{name: "adjacent positive second dimension", order: "3+2", columns: 3, rows: 2},
		{name: "adjacent negative second dimension", order: "3-2", wantErr: true},
		{name: "whitespace and signed second dimension", order: "3 -2", wantErr: true},
		{name: "zero second dimension", order: "3 0", wantErr: true},
		{name: "decimal dimension", order: "3.0 2", wantErr: true},
		{name: "exponent dimension", order: "3e0 2", wantErr: true},
		{name: "trailing comma", order: "3,2,", wantErr: true},
		{name: "repeated comma", order: "3,,2", wantErr: true},
		{name: "three dimensions", order: "3 2 1", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			kernel := "1 1 1 1 1 1"
			if tc.order == "3" || tc.order == "+3" {
				kernel = "1 1 1 1 1 1 1 1 1"
			}
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": tc.order,
				"kernelMatrix": kernel,
			}}
			_, columns, rows, _, _, _, _, _, _, err := parseConvolveMatrix(node)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseConvolveMatrix(order=%q) error = nil, want error", tc.order)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseConvolveMatrix(order=%q) error = %v", tc.order, err)
			}
			if columns != tc.columns || rows != tc.rows {
				t.Errorf("kernel dimensions = %dx%d, want %dx%d", columns, rows, tc.columns, tc.rows)
			}
		})
	}
}

// Consolidated from filter_convolve_resource_preserve_alpha_matrix_test.go
func TestParseConvolveMatrixKernelResourceAndNumericBoundaries(t *testing.T) {
	tests := []struct {
		name string
		order string
		kernel string
		divisor string
		bias string
		wantErr bool
	}{
		{name: "maximum square kernel", order: "9", kernel: strings.Repeat("1 ", 80) + "1"},
		{name: "maximum non-square kernel", order: "9 8", kernel: strings.Repeat("0 ", 71) + "1"},
		{name: "order exceeds per-axis cap", order: "10 1", kernel: strings.Repeat("1 ", 9) + "1", wantErr: true},
		{name: "kernel coefficient above cap", order: "1", kernel: "16.0001", wantErr: true},
		{name: "negative kernel coefficient above cap", order: "1", kernel: "-16.0001", wantErr: true},
		{name: "kernel coefficient exactly at cap", order: "1", kernel: "-16"},
		{name: "too few coefficients", order: "2 2", kernel: "1 2 3", wantErr: true},
		{name: "too many coefficients", order: "1", kernel: "1 2", wantErr: true},
		{name: "tiny positive divisor remains finite", order: "1", kernel: "1", divisor: "1e-300"},
		{name: "large finite bias remains finite", order: "1", kernel: "1", bias: "1e300"},
		{name: "divisor underflow to zero is rejected by numeric parser", order: "1", kernel: "1", divisor: "1e-9999", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{"order": tc.order, "kernelMatrix": tc.kernel}
			if tc.divisor != "" { attrs["divisor"] = tc.divisor }
			if tc.bias != "" { attrs["bias"] = tc.bias }
			_, columns, rows, divisor, bias, _, _, _, _, err := parseConvolveMatrix(&svgNode{name: "feConvolveMatrix", attrs: attrs})
			if tc.wantErr {
				if err == nil { t.Fatal("expected parse error") }
				return
			}
			if err != nil { t.Fatalf("parseConvolveMatrix(): %v", err) }
			if columns*rows > 81 { t.Fatalf("unbounded kernel accepted: %dx%d", columns, rows) }
			if divisor == 0 || math.IsNaN(divisor) || math.IsInf(divisor, 0) { t.Fatalf("invalid parsed divisor: %v", divisor) }
			if math.IsNaN(bias) || math.IsInf(bias, 0) { t.Fatalf("invalid parsed bias: %v", bias) }
		})
	}
}

func TestConvolveMatrixPreserveAlphaWithNonSquareKernelTargetAndDivisor(t *testing.T) {
	bounds := image.Rect(-2, 3, 1, 5)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-2, 3, color.RGBA{R: 20, G: 10, B: 5, A: 64})
	src.SetRGBA(-2, 4, color.RGBA{R: 80, G: 40, B: 20, A: 128})
	dst := image.NewRGBA(bounds)
	convolveMatrixRGBA(dst, src, []float64{0, 0, 0, 0, 1, 0}, 3, 2, 2, 0, 1, 0, "duplicate", true)
	if got, want := dst.RGBAAt(-2, 3), (color.RGBA{R: 40, G: 20, B: 10, A: 64}); got != want {
		t.Fatalf("preserveAlpha non-square convolution = %#v, want %#v", got, want)
	}
}

// Consolidated from filter_convolve_scalar_validation_test.go
func TestParseConvolveMatrixRejectsNonFiniteAndMalformedScalars(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "divisor nan", key: "divisor", value: "NaN"},
		{name: "divisor positive infinity", key: "divisor", value: "Infinity"},
		{name: "divisor negative infinity", key: "divisor", value: "-Infinity"},
		{name: "divisor overflow", key: "divisor", value: "1e9999"},
		{name: "divisor trailing unit", key: "divisor", value: "2px"},
		{name: "bias nan", key: "bias", value: "NaN"},
		{name: "bias positive infinity", key: "bias", value: "Infinity"},
		{name: "bias negative infinity", key: "bias", value: "-Infinity"},
		{name: "bias overflow", key: "bias", value: "1e9999"},
		{name: "bias trailing unit", key: "bias", value: "0.25px"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": "1",
				"kernelMatrix": "1",
				tc.key: tc.value,
			}}
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node); err == nil {
				t.Fatalf("parseConvolveMatrix() accepted %s=%q, want error", tc.key, tc.value)
			}
		})
	}
}

func TestParseConvolveMatrixAcceptsSignedExponentScalars(t *testing.T) {
	node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
		"order": "1",
		"kernelMatrix": "1",
		"divisor": "+2.5e+1",
		"bias": "-2.5e-1",
	}}
	_, _, _, divisor, bias, _, _, _, _, err := parseConvolveMatrix(node)
	if err != nil {
		t.Fatalf("parseConvolveMatrix() error = %v", err)
	}
	if divisor != 25 {
		t.Errorf("divisor = %v, want 25", divisor)
	}
	if bias != -0.25 {
		t.Errorf("bias = %v, want -0.25", bias)
	}
}

// Consolidated from filter_convolve_target_bounds_test.go
func TestParseConvolveMatrixTargetBounds(t *testing.T) {
	tests := []struct {
		name    string
		attrs   map[string]string
		wantX   int
		wantY   int
		wantErr bool
	}{
		{
			name:  "top left corner",
			attrs: map[string]string{"order": "4 2", "kernelMatrix": "1 1 1 1 1 1 1 1", "targetX": "0", "targetY": "0"},
			wantX: 0, wantY: 0,
		},
		{
			name:  "bottom right corner",
			attrs: map[string]string{"order": "4 2", "kernelMatrix": "1 1 1 1 1 1 1 1", "targetX": "3", "targetY": "1"},
			wantX: 3, wantY: 1,
		},
		{
			name:  "asymmetric default target uses integer center",
			attrs: map[string]string{"order": "4 3", "kernelMatrix": "1 1 1 1 1 1 1 1 1 1 1 1"},
			wantX: 2, wantY: 1,
		},
		{
			name:    "negative target x",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetX": "-1"},
			wantErr: true,
		},
		{
			name:    "target x equals column count",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetX": "3"},
			wantErr: true,
		},
		{
			name:    "negative target y",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetY": "-1"},
			wantErr: true,
		},
		{
			name:    "target y equals row count",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetY": "2"},
			wantErr: true,
		},
		{
			name:    "fractional target",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetX": "1.5"},
			wantErr: true,
		},
		{
			name:    "target with trailing text",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetY": "1px"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: tc.attrs}
			_, _, _, _, _, targetX, targetY, _, _, err := parseConvolveMatrix(node)
			if tc.wantErr {
				if err == nil {
					t.Fatal("parseConvolveMatrix() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			if targetX != tc.wantX || targetY != tc.wantY {
				t.Errorf("target = (%d,%d), want (%d,%d)", targetX, targetY, tc.wantX, tc.wantY)
			}
		})
	}
}
