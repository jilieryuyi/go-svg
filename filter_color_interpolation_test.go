package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestFilterColorInterpolationResolution(t *testing.T) {
	tests := []struct {
		name      string
		primitive *svgNode
		filter    *svgNode
		want      string
		wantErr   bool
	}{
		{
			name:      "default is linearRGB",
			primitive: &svgNode{name: "feMorphology"},
			filter:    &svgNode{name: "filter"},
			want:      "linearRGB",
		},
		{
			name:      "filter presentation attribute",
			primitive: &svgNode{name: "feMorphology"},
			filter:    &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "sRGB"}},
			want:      "sRGB",
		},
		{
			name:      "auto chooses deterministic linearRGB",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"color-interpolation-filters": "auto"}},
			filter:    &svgNode{name: "filter"},
			want:      "linearRGB",
		},
		{
			name:      "filter auto chooses deterministic linearRGB",
			primitive: &svgNode{name: "feMorphology"},
			filter:    &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "auto"}},
			want:      "linearRGB",
		},
		{
			name:      "initial uses property initial value",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"color-interpolation-filters": "initial"}},
			filter:    &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "sRGB"}},
			want:      "linearRGB",
		},
		{
			name:      "unset inherits filter value",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"color-interpolation-filters": "unset"}},
			filter:    &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "sRGB"}},
			want:      "sRGB",
		},
		{
			name:      "filter unset uses initial inherited value",
			primitive: &svgNode{name: "feMorphology"},
			filter:    &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "unset"}},
			want:      "linearRGB",
		},
		{
			name:      "primitive overrides filter",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"color-interpolation-filters": "linearRGB"}},
			filter:    &svgNode{name: "filter", attrs: map[string]string{"color-interpolation-filters": "sRGB"}},
			want:      "linearRGB",
		},
		{
			name:      "style declaration",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"style": "color-interpolation-filters: sRGB"}},
			filter:    &svgNode{name: "filter"},
			want:      "sRGB",
		},
		{
			name:      "invalid value",
			primitive: &svgNode{name: "feMorphology", attrs: map[string]string{"color-interpolation-filters": "display-p3"}},
			filter:    &svgNode{name: "filter"},
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := filterColorInterpolation(tt.primitive, tt.filter)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected invalid color-interpolation-filters value to fail")
				}
				return
			}
			if err != nil {
				t.Fatalf("filterColorInterpolation() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("filterColorInterpolation() = %q, want %q", got, tt.want)
			}
		})
	}
}


func TestSVGFilterCompositePorterDuffHonorsColorInterpolation(t *testing.T) {
	render := func(colorInterpolation string) color.RGBA {
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f" ` + colorInterpolation + `>
				<feFlood flood-color="blue" flood-opacity="0.5" result="blue"/>
				<feComposite in="SourceGraphic" in2="blue" operator="over"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" fill-opacity="0.5" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render([]byte(src), opts)
		if err != nil {
			t.Fatal(err)
		}
		return img.RGBAAt(4, 4)
	}

	linear := render("")
	srgb := render(`color-interpolation-filters="sRGB"`)
	if linear.A < 185 || linear.A > 198 || srgb.A < 185 || srgb.A > 198 {
		t.Fatalf("composite alpha differs unexpectedly: linearRGB=%#v sRGB=%#v", linear, srgb)
	}
	if linear.R < 205 || linear.B < 145 {
		t.Fatalf("default linearRGB composite = %#v, want gamma-correct red/blue channels", linear)
	}
	if srgb.R < 160 || srgb.R > 180 || srgb.B < 75 || srgb.B > 95 {
		t.Fatalf("explicit sRGB composite = %#v, want encoded-channel Porter-Duff result", srgb)
	}
	if linear.R <= srgb.R || linear.B <= srgb.B {
		t.Fatalf("linearRGB composite should be brighter than sRGB: linearRGB=%#v sRGB=%#v", linear, srgb)
	}
}


func TestSVGFilterDropShadowValidatesColorInterpolationForEmptyRegion(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "0", "height": "0",
		},
		children: []*svgNode{{
			name: "feDropShadow",
			attrs: map[string]string{
				"color-interpolation-filters": "display-p3",
			},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))

	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool),
		&temporarySurfaceBudget{}, "filter",
	)
	if err == nil {
		t.Fatal("applySVGFilter() with invalid feDropShadow color interpolation and empty region succeeded")
	}
}


func TestSVGFilterColorInterpolationValidatedForEmptyRegion(t *testing.T) {
	primitives := []struct {
		name string
		node *svgNode
	}{
		{"feGaussianBlur", &svgNode{name: "feGaussianBlur", attrs: map[string]string{"stdDeviation": "0", "color-interpolation-filters": "display-p3"}}},
		{"feColorMatrix", &svgNode{name: "feColorMatrix", attrs: map[string]string{"color-interpolation-filters": "display-p3"}}},
		{"feComponentTransfer", &svgNode{name: "feComponentTransfer", attrs: map[string]string{"color-interpolation-filters": "display-p3"}}},
		{"feDisplacementMap", &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "0", "color-interpolation-filters": "display-p3"}}},
		{"feConvolveMatrix", &svgNode{name: "feConvolveMatrix", attrs: map[string]string{"order": "1", "kernelMatrix": "1", "color-interpolation-filters": "display-p3"}}},
		{"feTurbulence", &svgNode{name: "feTurbulence", attrs: map[string]string{"color-interpolation-filters": "display-p3"}}},
	}
	for _, tc := range primitives {
		t.Run(tc.name, func(t *testing.T) {
			filter := &svgNode{
				name: "filter",
				attrs: map[string]string{
					"filterUnits": "userSpaceOnUse",
					"x": "0", "y": "0", "width": "0", "height": "0",
				},
				children: []*svgNode{tc.node},
			}
			target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
			dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
			err := applySVGFilter(
				dst, target, svgStyle{}, identity(), nil, nil,
				map[string]*svgNode{"filter": filter},
				make(map[string]bool), make(map[string]bool),
				&temporarySurfaceBudget{}, "filter",
			)
			if err == nil {
				t.Fatal("applySVGFilter() accepted invalid color interpolation in an empty region")
			}
		})
	}
}

func TestFilterColorSpaceConversionPreservesArithmeticRGBAboveAlpha(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// This is a valid [0,1]-clamped arithmetic result, although its red
	// component is greater than alpha and therefore not premultiplied-valid.
	src.Pix = []uint8{128, 0, 0, 64}

	convertFilterSurfaceColorSpace(dst, src, false)
	if dst.Pix[0] <= dst.Pix[3] {
		t.Fatalf("linearRGB-to-sRGB conversion clamped arithmetic red to alpha: got %v", dst.Pix)
	}
	if dst.Pix[3] != src.Pix[3] {
		t.Fatalf("color conversion changed alpha: got %d, want %d", dst.Pix[3], src.Pix[3])
	}

	roundTrip := image.NewRGBA(image.Rect(0, 0, 1, 1))
	convertFilterSurfaceColorSpace(roundTrip, dst, true)
	if roundTrip.Pix[0] < 124 || roundTrip.Pix[0] > 132 {
		t.Fatalf("color-space round trip lost arithmetic red component: got %d, want approximately 128", roundTrip.Pix[0])
	}
}

func TestFilterColorSpaceConversionPreservesZeroAlphaArithmeticRGB(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	linear := image.NewRGBA(image.Rect(0, 0, 1, 1))
	roundTrip := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// Component-wise feComposite arithmetic can yield nonzero RGB with
	// zero alpha. The RGB value must survive conversion for later primitives.
	src.Pix = []uint8{128, 32, 0, 0}

	convertFilterSurfaceColorSpace(linear, src, true)
	if linear.Pix[0] < 54 || linear.Pix[0] > 56 {
		t.Fatalf("zero-alpha sRGB-to-linear red = %d, want approximately 55", linear.Pix[0])
	}
	if linear.Pix[1] < 3 || linear.Pix[1] > 4 {
		t.Fatalf("zero-alpha sRGB-to-linear green = %d, want approximately 4", linear.Pix[1])
	}
	if linear.Pix[3] != 0 {
		t.Fatalf("color conversion changed zero alpha: got %d", linear.Pix[3])
	}

	convertFilterSurfaceColorSpace(roundTrip, linear, false)
	for channel, want := range []uint8{128, 32, 0, 0} {
		if got := roundTrip.Pix[channel]; got+1 < want || got > want+1 {
			t.Fatalf("zero-alpha round-trip channel %d = %d, want approximately %d (pixel %v)", channel, got, want, roundTrip.Pix)
		}
	}
}

func TestSVGFilterCompositeArithmeticPreservesZeroAlphaRGBForNextPrimitive(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f">
			<feFlood flood-color="blue" flood-opacity="0.5" result="blue"/>
			<feComposite in="SourceGraphic" in2="blue" operator="arithmetic"
				k1="0" k2="2" k3="-2" k4="0" result="zero-alpha-red"/>
			<feComposite in="zero-alpha-red" in2="SourceGraphic" operator="arithmetic"
				k1="0" k2="1" k3="0" k4="0.25"/>
		</filter></defs>
		<rect width="8" height="8" fill="red" fill-opacity="0.5" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(chained arithmetic filter): %v", err)
	}
	got := img.RGBAAt(4, 4)
	// The first primitive creates nonzero red with zero alpha. The second
	// adds 0.25 to each component; red must therefore remain brighter than
	// green. Clearing the intermediate zero-alpha RGB would make them equal.
	if got.A < 60 || got.A > 68 {
		t.Fatalf("chained arithmetic alpha = %d, want approximately 64 (pixel %#v)", got.A, got)
	}
	if got.R < 55 || int(got.R) <= int(got.G)+15 {
		t.Fatalf("zero-alpha red did not survive into the next primitive: got %#v", got)
	}
}

func TestSVGFilterCompositeArithmeticPreservesZeroAlphaRGBThroughMerge(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f">
			<feFlood flood-color="blue" flood-opacity="0.5" result="blue"/>
			<feComposite in="SourceGraphic" in2="blue" operator="arithmetic"
				k1="0" k2="2" k3="-2" k4="0" result="zero-alpha-red"/>
			<feMerge result="merged">
				<feMergeNode in="zero-alpha-red"/>
			</feMerge>
			<feComposite in="merged" in2="SourceGraphic" operator="arithmetic"
				k1="0" k2="1" k3="0" k4="0.25"/>
		</filter></defs>
		<rect width="8" height="8" fill="red" fill-opacity="0.5" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(arithmetic through feMerge): %v", err)
	}
	got := img.RGBAAt(4, 4)
	if got.A < 60 || got.A > 68 {
		t.Fatalf("merged arithmetic alpha = %d, want approximately 64 (pixel %#v)", got.A, got)
	}
	if got.R < 55 || int(got.R) <= int(got.G)+15 {
		t.Fatalf("feMerge did not preserve zero-alpha arithmetic RGB for the next primitive: got %#v", got)
	}
}


// --- Consolidated from filter_color_interpolation_no_effect_exceptions_test.go ---
func renderSVGFilterNoEffectColorInterpolation(t *testing.T, primitive, colorSpace string) []byte {
	t.Helper()
	var body string
	switch primitive {
	case "feFlood":
		body = `<feFlood flood-color="#806040" flood-opacity=".75"/>`
	case "feTile":
		body = `<feTile in="SourceGraphic"/>`
	case "feImage":
		body = `<feImage href="#imageSource" x="0" y="0" width="6" height="6" preserveAspectRatio="none"/>`
	default:
		t.Fatalf("unknown no-effect primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="6">
		<defs><rect id="imageSource" x="0" y="0" width="6" height="6" fill="#806040"/>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="6"
				color-interpolation-filters="` + colorSpace + `">` + body + `</filter></defs>
		<rect x="0" y="0" width="6" height="6" fill="#204060" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 6, Height: 6})
	if err != nil {
		t.Fatalf("Render(%s, %s): %v", primitive, colorSpace, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGFilterNoEffectColorInterpolationExceptions(t *testing.T) {
	for _, primitive := range []string{"feFlood", "feTile", "feImage"} {
		t.Run(primitive, func(t *testing.T) {
			srgb := renderSVGFilterNoEffectColorInterpolation(t, primitive, "sRGB")
			linear := renderSVGFilterNoEffectColorInterpolation(t, primitive, "linearRGB")
			if len(srgb) != len(linear) {
				t.Fatalf("pixel buffers differ in length: sRGB=%d linearRGB=%d", len(srgb), len(linear))
			}
			for i := range srgb {
				if srgb[i] != linear[i] {
					t.Fatalf("%s unexpectedly responds to color-interpolation-filters at byte %d: sRGB=%d linearRGB=%d", primitive, i, srgb[i], linear[i])
				}
			}
		})
	}
}
