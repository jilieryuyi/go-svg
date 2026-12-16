package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"reflect"
	"strings"
	"testing"
)

// Source: filter_component_transfer_alpha_test.go
func TestApplyComponentTransferRePremultipliesAfterAlphaTransfer(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// Store a 50%-opaque color in Go's premultiplied RGBA representation.
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 100, 50, 25, 128

	functions := [4]componentTransferFunction{
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
		{kind: "linear", slope: 0.5, intercept: 0},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	// RGB is unpremultiplied before the transfer functions and multiplied by
	// the independently transformed alpha afterwards. Halving alpha therefore
	// halves the stored premultiplied RGB bytes without changing straight RGB.
	want := [4]uint8{50, 25, 13, 64}
	for i, value := range want {
		if got := dst.Pix[i]; got != value {
			t.Fatalf("output channel %d = %d, want %d (pixel %v)", i, got, value, dst.Pix[:4])
		}
	}
}

func TestApplyComponentTransferKeepsZeroAlphaRGBTransparent(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// RGB bytes must be zero for a transparent premultiplied input.
	functions := [4]componentTransferFunction{
		{kind: "linear", slope: 1, intercept: 0.5},
		{kind: "linear", slope: 1, intercept: 0.25},
		{kind: "linear", slope: 1, intercept: 0.75},
		{kind: "identity"},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	if got := dst.Pix[:4]; got[0] != 0 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Fatalf("transparent input produced non-transparent output: %v", got)
	}
}

package svg2image



func TestApplyComponentTransferTableAlphaRePremultipliesRGB(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 100, 50, 25, 128
	functions := [4]componentTransferFunction{
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
		{kind: "table", values: []float64{0, 0.25, 1}},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	// Alpha ~= 0.502 maps to ~= 0.253 in the middle table segment.
	// Straight RGB is preserved and premultiplied by the mapped alpha.
	want := [4]uint8{50, 25, 13, 65}
	for i, value := range want {
		if got := dst.Pix[i]; got != value {
			t.Fatalf("table alpha output channel %d = %d, want %d (pixel %v)", i, got, value, dst.Pix[:4])
		}
	}
}

func TestApplyComponentTransferDiscreteAlphaRePremultipliesRGB(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 100, 50, 25, 128
	functions := [4]componentTransferFunction{
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
		{kind: "discrete", values: []float64{0.2, 0.8}},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	// The input alpha is in the upper half of [0,1], selecting the second
	// discrete entry. RGB must be re-premultiplied by 0.8.
	want := [4]uint8{159, 80, 40, 204}
	for i, value := range want {
		if got := dst.Pix[i]; got != value {
			t.Fatalf("discrete alpha output channel %d = %d, want %d (pixel %v)", i, got, value, dst.Pix[:4])
		}
	}
}

// Source: filter_component_transfer_clamping_test.go
func TestApplyComponentTransferClampsEveryTransferFunctionOutput(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.Pix = []byte{
		64, 128, 192, 255,
		64, 128, 192, 255,
	}
	functions := [4]componentTransferFunction{
		{kind: "linear", slope: 16, intercept: 16},
		{kind: "linear", slope: -16, intercept: -16},
		{kind: "table", values: []float64{-4, 5}},
		{kind: "gamma", amplitude: 16, exponent: 16, offset: 16},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	for pixel := 0; pixel < 2; pixel++ {
		got := dst.Pix[pixel*4 : pixel*4+4]
		want := []uint8{255, 0, 255, 255}
		for channel := range want {
			if got[channel] != want[channel] {
				t.Fatalf("pixel %d channel %d = %d, want %d (pixel %v)", pixel, channel, got[channel], want[channel], got)
			}
		}
	}
}

func TestApplyComponentTransferHandlesNonFiniteIntermediateResults(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 64, 128, 192, 255
	functions := [4]componentTransferFunction{
		{kind: "linear", slope: 0, intercept: 0},
		{kind: "linear", slope: 0, intercept: 0},
		{kind: "linear", slope: 0, intercept: 0},
		{kind: "linear", slope: 0, intercept: 0},
	}
	// Malformed internal state must still be contained by the final byte
	// conversion rather than producing architecture-dependent results.
	functions[0].slope = math.NaN()
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)
	if got := dst.Pix[:4]; got[0] != 0 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Fatalf("non-finite transfer output = %v, want transparent black", got)
	}
}

// Source: filter_component_transfer_conformance_test.go
func TestComponentTransferTableInterpolationEndpoints(t *testing.T) {
	fn := componentTransferFunction{kind: "table", values: []float64{0, 0.25, 1}}
	tests := []struct {
		input, want float64
	}{
		{0, 0},
		{0.25, 0.125},
		{0.5, 0.25},
		{0.75, 0.625},
		{1, 1},
	}
	for _, test := range tests {
		if got := fn.apply(test.input); got != test.want {
			t.Errorf("table(%v) = %v, want %v", test.input, got, test.want)
		}
	}
}

func TestComponentTransferDiscreteBinsAndEndpoints(t *testing.T) {
	fn := componentTransferFunction{kind: "discrete", values: []float64{0, 0.25, 0.75, 1}}
	tests := []struct {
		name string
		input, want float64
	}{
		{"lower endpoint", 0, 0},
		{"just below first boundary", math.Nextafter(0.25, 0), 0},
		{"first boundary", 0.25, 0.25},
		{"middle of second bin", 0.375, 0.25},
		{"second boundary", 0.5, 0.75},
		{"third boundary", 0.75, 1},
		{"upper endpoint", 1, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := fn.apply(test.input); got != test.want {
				t.Fatalf("discrete(%v) = %v, want %v", test.input, got, test.want)
			}
		})
	}
}

func TestComponentTransferEmptyAndSingleEntryTables(t *testing.T) {
	empty := componentTransferFunction{kind: "table"}
	if got := empty.apply(0.375); got != 0.375 {
		t.Fatalf("empty table(0.375) = %v, want identity 0.375", got)
	}
	single := componentTransferFunction{kind: "table", values: []float64{0.625}}
	for _, input := range []float64{0, 0.375, 1} {
		if got := single.apply(input); got != 0.625 {
			t.Errorf("single-entry table(%v) = %v, want 0.625", input, got)
		}
	}
}

func TestFilterByteRoundsAtHalfByteBoundaries(t *testing.T) {
	tests := []struct {
		input float64
		want uint8
	}{
		{-1, 0},
		{0, 0},
		{0.499999, 0},
		{0.5, 1},
		{1.499999, 1},
		{1.5, 2},
		{127.5, 128},
		{254.499999, 254},
		{254.5, 255},
		{255, 255},
		{256, 255},
		{math.Inf(1), 255},
		{math.Inf(-1), 0},
		{math.NaN(), 0},
	}
	for _, test := range tests {
		if got := filterByte(test.input); got != test.want {
			t.Errorf("filterByte(%v) = %d, want %d", test.input, got, test.want)
		}
	}
}

func TestApplyComponentTransferNearTransparentPremultipliedPixels(t *testing.T) {
	src := image.NewRGBA(image.Rect(7, 11, 9, 12))
	first := src.PixOffset(7, 11)
	src.Pix[first], src.Pix[first+3] = 1, 1
	second := src.PixOffset(8, 11)
	src.Pix[second], src.Pix[second+3] = 1, 2

	functions := [4]componentTransferFunction{
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
		{kind: "identity"},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	for _, point := range []image.Point{{7, 11}, {8, 11}} {
		got := dst.Pix[dst.PixOffset(point.X, point.Y):]
		want := src.Pix[src.PixOffset(point.X, point.Y):]
		for channel := 0; channel < 4; channel++ {
			if got[channel] != want[channel] {
				t.Errorf("identity transfer at %v channel %d = %d, want %d", point, channel, got[channel], want[channel])
			}
		}
	}

	// A half-alpha transfer must operate on straight RGB, then premultiply
	// once using the transferred alpha. At byte precision 0.5 rounds to 128.
	functions[3] = componentTransferFunction{kind: "linear", slope: 0, intercept: 0.5}
	applyComponentTransfer(dst, src, functions)
	got := dst.Pix[dst.PixOffset(7, 11):]
	if got[0] != 128 || got[3] != 128 {
		t.Fatalf("near-transparent half-alpha pixel = %v, want red=128 alpha=128", got[:4])
	}
	if got[0] > got[3] {
		t.Fatalf("premultiplied invariant violated: %v", got[:4])
	}
}


func renderComponentTransferFixture(t *testing.T, filterBody, fill string) color.RGBA {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><filter id="f" color-interpolation-filters="sRGB">` + filterBody + `</filter></defs><rect width="8" height="8" fill="` + fill + `" filter="url(#f)"/></svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(source, opts)
	if err != nil {
		t.Fatal(err)
	}
	return img.RGBAAt(4, 4)
}

func TestRenderComponentTransferTableAndDiscreteExactSamples(t *testing.T) {
	tests := []struct {
		name, function string
		want uint8
	}{
		{"table interpolation", `<feFuncR type="table" tableValues="0 0.25 1"/>`, 65},
		{"discrete upper half", `<feFuncR type="discrete" tableValues="0 0.25 0.75 1"/>`, 191},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := renderComponentTransferFixture(t, `<feComponentTransfer>`+test.function+`</feComponentTransfer>`, "#800000")
			if got.R != test.want || got.G != 0 || got.B != 0 || got.A != 255 {
				t.Fatalf("rendered component transfer = %#v, want RGBA(%d,0,0,255)", got, test.want)
			}
		})
	}
}

func TestRenderComponentTransferDefaultsAndLastDuplicateWin(t *testing.T) {
	t.Run("omitted type and channels are identity", func(t *testing.T) {
		got := renderComponentTransferFixture(t, `<feComponentTransfer><feFuncR/></feComponentTransfer>`, "#804020")
		if got.R != 128 || got.G != 64 || got.B != 32 || got.A != 255 {
			t.Fatalf("identity defaults = %#v, want RGBA(128,64,32,255)", got)
		}
	})
	t.Run("last duplicate channel function wins", func(t *testing.T) {
		got := renderComponentTransferFixture(t, `<feComponentTransfer><feFuncR type="linear" slope="0" intercept="0"/><feFuncR type="linear" slope="0" intercept="0.75"/></feComponentTransfer>`, "#800000")
		if got.R != 191 || got.G != 0 || got.B != 0 || got.A != 255 {
			t.Fatalf("duplicate transfer functions = %#v, want RGBA(191,0,0,255)", got)
		}
	})
}

func TestRenderComponentTransferAlphaPremultipliesAfterTransfer(t *testing.T) {
	got := renderComponentTransferFixture(t, `<feComponentTransfer><feFuncA type="linear" slope="0" intercept="0.5"/></feComponentTransfer>`, "#ff0000")
	if got.R != 128 || got.G != 0 || got.B != 0 || got.A != 128 {
		t.Fatalf("alpha transfer output = %#v, want premultiplied RGBA(128,0,0,128)", got)
	}
}

// Source: filter_component_transfer_duplicate_last_wins_test.go
func TestParseComponentTransferDuplicateChannelUsesLastFunction(t *testing.T) {
	primitive := &svgNode{name: "feComponentTransfer", children: []*svgNode{
		{name: "feFuncR", attrs: map[string]string{"type": "linear", "slope": "0", "intercept": "0"}},
		{name: "feFuncG", attrs: map[string]string{"type": "linear", "slope": "0", "intercept": "0.25"}},
		{name: "feFuncR", attrs: map[string]string{"type": "linear", "slope": "0", "intercept": "1"}},
	}}
	functions, err := parseComponentTransfer(primitive)
	if err != nil {
		t.Fatalf("parse duplicate channel functions: %v", err)
	}
	if got := functions[0].apply(0.4); got != 1 {
		t.Fatalf("red function result = %v, want last definition result 1", got)
	}
	if got := functions[1].apply(0.4); got != 0.25 {
		t.Fatalf("green function result = %v, want 0.25", got)
	}
}

func TestSVGFilterDuplicateComponentTransferUsesLastFunctionPixels(t *testing.T) {
	render := func(functions string) []byte {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f"><feComponentTransfer>` + functions + `</feComponentTransfer></filter></defs>
			<rect width="8" height="8" fill="#804080" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", functions, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	duplicate := render(`<feFuncR type="linear" slope="0" intercept="0"/><feFuncG type="linear" slope="0" intercept="0.25"/><feFuncR type="linear" slope="0" intercept="1"/>`)
	lastOnly := render(`<feFuncG type="linear" slope="0" intercept="0.25"/><feFuncR type="linear" slope="0" intercept="1"/>`)
	if !bytes.Equal(duplicate, lastOnly) {
		t.Fatal("duplicate component transfer does not match rendering with only the last channel function")
	}
}

func TestSVGFilterDuplicateComponentTransferOrderChangesWinningFunction(t *testing.T) {
	render := func(functions string) []byte {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
			<defs><filter id="f"><feComponentTransfer>` + functions + `</feComponentTransfer></filter></defs>
			<rect width="4" height="4" fill="#804080" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 4, 4
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", functions, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	zeroThenOne := render(`<feFuncR type="linear" slope="0" intercept="0"/><feFuncR type="linear" slope="0" intercept="1"/>`)
	oneThenZero := render(`<feFuncR type="linear" slope="0" intercept="1"/><feFuncR type="linear" slope="0" intercept="0"/>`)
	if bytes.Equal(zeroThenOne, oneThenZero) {
		t.Fatal("reversing duplicate component transfer order did not change the winning function")
	}
}

// Source: filter_component_transfer_empty_table_identity_test.go
func TestParseComponentTransferEmptyTableValuesMeansIdentity(t *testing.T) {
	for _, kind := range []string{"table", "discrete"} {
		t.Run(kind, func(t *testing.T) {
			fn, err := parseComponentTransferFunction(&svgNode{
				name: "feFuncR",
				attrs: map[string]string{"type": kind},
			})
			if err != nil {
				t.Fatalf("parse empty %s tableValues: %v", kind, err)
			}
			if len(fn.values) != 0 {
				t.Fatalf("values = %#v, want empty identity table", fn.values)
			}
			for _, input := range []float64{0, 0.1, 0.5, 0.999, 1} {
				if got := fn.apply(input); got != input {
					t.Errorf("%s identity(%v) = %v, want %v", kind, input, got, input)
				}
			}
		})
	}
}

func TestParseComponentTransferWhitespaceTableValuesMeansIdentity(t *testing.T) {
	for _, kind := range []string{"table", "discrete"} {
		fn, err := parseComponentTransferFunction(&svgNode{
			name: "feFuncA",
			attrs: map[string]string{"type": kind, "tableValues": " \t\n "},
		})
		if err != nil {
			t.Fatalf("%s whitespace-only tableValues: %v", kind, err)
		}
		if !reflect.DeepEqual(fn.values, []float64{}) {
			t.Fatalf("%s values = %#v, want empty slice", kind, fn.values)
		}
	}
}

func TestSVGFilterComponentTransferEmptyTableValuesMatchesIdentityPixels(t *testing.T) {
	render := func(function string) []byte {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f"><feComponentTransfer>` + function + `</feComponentTransfer></filter></defs>
			<rect width="8" height="8" fill="#8c4ab2" fill-opacity="0.75" filter="url(#f)"/>
		</svg>`
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render([]byte(svg), opts)
		if err != nil {
			t.Fatalf("Render(%s): %v", function, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	identity := render(`<feFuncR type="identity"/><feFuncA type="identity"/>`)
	emptyTable := render(`<feFuncR type="table"/><feFuncA type="table"/>`)
	emptyDiscrete := render(`<feFuncR type="discrete"/><feFuncA type="discrete"/>`)
	if !bytes.Equal(emptyTable, identity) {
		t.Fatal("empty table transfer differs from explicit identity transfer")
	}
	if !bytes.Equal(emptyDiscrete, identity) {
		t.Fatal("empty discrete transfer differs from explicit identity transfer")
	}
}

// Source: filter_component_transfer_gamma_test.go
func TestComponentTransferGammaFunction(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncR",
		attrs: map[string]string{
			"type": "gamma", "amplitude": "0.8", "exponent": "2", "offset": "0.1",
		},
	})
	if err != nil {
		t.Fatalf("parse gamma function: %v", err)
	}
	for _, tt := range []struct {
		input, want float64
	}{
		{input: 0, want: 0.1},
		{input: 0.5, want: 0.3},
		{input: 1, want: 0.9},
	} {
		if got := fn.apply(tt.input); math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("gamma(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestComponentTransferGammaDefaultsAndZeroExponent(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncG", attrs: map[string]string{"type": "gamma"},
	})
	if err != nil {
		t.Fatalf("parse default gamma function: %v", err)
	}
	if got := fn.apply(0.4); got != 0.4 {
		t.Fatalf("default gamma(0.4) = %v, want identity 0.4", got)
	}

	zeroExponent, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncG",
		attrs: map[string]string{"type": "gamma", "amplitude": "0.8", "exponent": "0", "offset": "0.1"},
	})
	if err != nil {
		t.Fatalf("zero exponent should be valid: %v", err)
	}
	if got := zeroExponent.apply(0); got != 0.9 {
		t.Fatalf("gamma with zero exponent at zero = %v, want 0.9", got)
	}
}

func TestComponentTransferGammaRejectsInvalidParameters(t *testing.T) {
	for _, attrs := range []map[string]string{
		{"type": "gamma", "exponent": "-0.1"},
		{"type": "gamma", "amplitude": "NaN"},
		{"type": "gamma", "offset": "Inf"},
		{"type": "gamma", "exponent": "17"},
	} {
		if _, err := parseComponentTransferFunction(&svgNode{name: "feFuncB", attrs: attrs}); err == nil {
			t.Errorf("expected invalid gamma parameters to be rejected: %#v", attrs)
		}
	}
}

func TestApplyComponentTransferGammaIsAppliedPerChannel(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 64, 128, 192, 255
	functions := [4]componentTransferFunction{
		{kind: "gamma", amplitude: 1, exponent: 2, offset: 0},
		{kind: "gamma", amplitude: 1, exponent: 1, offset: 0},
		{kind: "gamma", amplitude: 1, exponent: 0.5, offset: 0},
		{kind: "identity"},
	}
	dst := image.NewRGBA(src.Bounds())
	applyComponentTransfer(dst, src, functions)

	want := [4]uint8{16, 128, 221, 255}
	for channel, expected := range want {
		if got := dst.Pix[channel]; got != expected {
			t.Errorf("channel %d = %d, want %d; pixel %v", channel, got, expected, dst.Pix[:4])
		}
	}
}

// Source: filter_component_transfer_integration_test.go
func TestSVGFilterComponentTransferCombinesFunctionTypesAndAlpha(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<filter id="f" color-interpolation-filters="sRGB">
				<feComponentTransfer>
					<feFuncR type="gamma" amplitude="1" exponent="2" offset="0"/>
					<feFuncG type="linear" slope="0.5" intercept="0.1"/>
					<feFuncB type="table" tableValues="0 0.5 1"/>
					<feFuncA type="discrete" tableValues="0.25 0.75"/>
				</feComponentTransfer>
			</filter>
		</defs>
		<rect width="8" height="8" fill="#804020" fill-opacity="0.5" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render component-transfer chain: %v", err)
	}

	got := img.RGBAAt(4, 4)
	// Source straight RGB is (128,64,32), with alpha about 0.5.
	// The four independently configured functions produce straight RGB
	// approximately (64,58,32) and alpha 0.75. RGBA storage is premultiplied.
	for _, tc := range []struct {
		name string
		got, want uint8
	}{
		{name: "red", got: got.R, want: 48},
		{name: "green", got: got.G, want: 43},
		{name: "blue", got: got.B, want: 24},
		{name: "alpha", got: got.A, want: 191},
	} {
		if delta := int(tc.got) - int(tc.want); delta < -2 || delta > 2 {
			t.Errorf("%s channel = %d, want approximately %d (pixel %#v)", tc.name, tc.got, tc.want, got)
		}
	}
}

// Source: filter_component_transfer_number_list_test.go
func TestParseComponentTransferTableValuesSVGNumberList(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []float64
	}{
		{name: "whitespace separators", raw: "0.1 0.2 0.3", want: []float64{0.1, 0.2, 0.3}},
		{name: "comma separators", raw: "0.1,0.2,0.3", want: []float64{0.1, 0.2, 0.3}},
		{name: "comma whitespace separators", raw: "0.1, 0.2 ,\t0.3", want: []float64{0.1, 0.2, 0.3}},
		{name: "adjacent signed numbers", raw: "0.1-0.2+0.3", want: []float64{0.1, -0.2, 0.3}},
		{name: "adjacent exponent numbers", raw: "1e-1-2E-1", want: []float64{0.1, -0.2}},
		{name: "leading decimal and explicit plus", raw: ".25 +.5", want: []float64{0.25, 0.5}},
		{name: "signed number after comma", raw: "0.1,-0.2", want: []float64{0.1, -0.2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseComponentTransferFunction(&svgNode{
				name: "feFuncA",
				attrs: map[string]string{"type": "table", "tableValues": tt.raw},
			})
			if err != nil {
				t.Fatalf("parseComponentTransferFunction(%q): %v", tt.raw, err)
			}
			if !reflect.DeepEqual(got.values, tt.want) {
				t.Fatalf("tableValues = %#v, want %#v", got.values, tt.want)
			}
		})
	}
}

func TestParseComponentTransferTableValuesRejectsMalformedNumberLists(t *testing.T) {
	for _, raw := range []string{
		",0.1",
		"0.1,",
		"0.1,,0.2",
		"0.1, ,0.2",
		"0.1.2",
		"0.1x0.2",
		"0.1e",
		"0.1e+",
		"0.1\u00a00.2",
	} {
		t.Run(raw, func(t *testing.T) {
			_, err := parseComponentTransferFunction(&svgNode{
				name: "feFuncA",
				attrs: map[string]string{"type": "discrete", "tableValues": raw},
			})
			if err == nil {
				t.Fatalf("expected malformed tableValues %q to be rejected", raw)
			}
		})
	}
}

func TestParseComponentTransferTableValuesEnforcesCountLimit(t *testing.T) {
	raw := strings.Repeat("0 ", 257)
	_, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncA",
		attrs: map[string]string{"type": "table", "tableValues": raw},
	})
	if err == nil {
		t.Fatal("expected more than 256 table values to be rejected")
	}
}

func TestParseComponentTransferTableValuesAcceptsCountLimit(t *testing.T) {
	raw := strings.Repeat("0 ", 256)
	got, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncA",
		attrs: map[string]string{"type": "table", "tableValues": raw},
	})
	if err != nil {
		t.Fatalf("expected exactly 256 table values to be accepted: %v", err)
	}
	if len(got.values) != 256 {
		t.Fatalf("table value count = %d, want 256", len(got.values))
	}
}

// Source: filter_component_transfer_public_render_pixel_matrix_test.go
// Fixed sRGB output bytes cover every supported feComponentTransfer function
// through Render, rather than relying only on the function-level evaluator.
func TestSVGFeComponentTransferFunctionTypesPublicRenderPixelMatrix(t *testing.T) {
	tests := []struct {
		name     string
		function string
		want     uint8
	}{
		{"identity", `<feFuncR type="identity"/>`, 128},
		{"table interpolation", `<feFuncR type="table" tableValues="0 0.25 1"/>`, 65},
		{"discrete threshold", `<feFuncR type="discrete" tableValues="0 1"/>`, 255},
		{"linear", `<feFuncR type="linear" slope="0.5" intercept="0.25"/>`, 128},
		{"gamma", `<feFuncR type="gamma" amplitude="1" exponent="2" offset="0"/>`, 64},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := renderComponentTransferFixture(t, `<feComponentTransfer>`+tc.function+`</feComponentTransfer>`, "#800000")
			if got.R != tc.want || got.G != 0 || got.B != 0 || got.A != 255 {
				t.Fatalf("rendered %s transfer = %#v, want RGBA(%d,0,0,255)", tc.name, got, tc.want)
			}
		})
	}
}

func TestSVGFeComponentTransferPublicRenderAlphaPremultiplication(t *testing.T) {
	got := renderComponentTransferFixture(t,
		`<feComponentTransfer><feFuncA type="linear" slope="0" intercept="0.5"/></feComponentTransfer>`,
		"#804020")
	if got.R != 64 || got.G != 32 || got.B != 16 || got.A != 128 {
		t.Fatalf("alpha transfer output = %#v, want premultiplied RGBA(64,32,16,128)", got)
	}
}

// Source: filter_component_transfer_table_linear_test.go
func TestComponentTransferTableInterpolatesAcrossEndpoints(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncR",
		attrs: map[string]string{"type": "table", "tableValues": "0 0.25 1"},
	})
	if err != nil {
		t.Fatalf("parse table function: %v", err)
	}
	for _, tt := range []struct {
		input, want float64
	}{
		{input: 0, want: 0},
		{input: 0.25, want: 0.125},
		{input: 0.5, want: 0.25},
		{input: 0.75, want: 0.625},
		{input: 1, want: 1},
	} {
		if got := fn.apply(tt.input); math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("table(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestComponentTransferSingleEntryTableIsConstant(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncR",
		attrs: map[string]string{"type": "table", "tableValues": "0.35"},
	})
	if err != nil {
		t.Fatalf("parse single-entry table: %v", err)
	}
	for _, input := range []float64{0, 0.25, 0.5, 1} {
		if got := fn.apply(input); got != 0.35 {
			t.Errorf("single-entry table(%v) = %v, want 0.35", input, got)
		}
	}
}

func TestComponentTransferDiscreteSelectsHalfOpenIntervals(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncB",
		attrs: map[string]string{"type": "discrete", "tableValues": "0.1 0.4 0.9"},
	})
	if err != nil {
		t.Fatalf("parse discrete function: %v", err)
	}
	for _, tt := range []struct {
		input, want float64
	}{
		{input: 0, want: 0.1},
		{input: 0.333333333333, want: 0.1},
		{input: 1.0 / 3, want: 0.4},
		{input: 0.5, want: 0.4},
		{input: 2.0 / 3, want: 0.9},
		{input: 1, want: 0.9},
	} {
		if got := fn.apply(tt.input); got != tt.want {
			t.Errorf("discrete(%0.12g) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestComponentTransferLinearUsesSlopeAndIntercept(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncG",
		attrs: map[string]string{"type": "linear", "slope": "0.5", "intercept": "0.2"},
	})
	if err != nil {
		t.Fatalf("parse linear function: %v", err)
	}
	for _, tt := range []struct {
		input, want float64
	}{
		{input: 0, want: 0.2},
		{input: 0.4, want: 0.4},
		{input: 1, want: 0.7},
	} {
		if got := fn.apply(tt.input); math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("linear(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestComponentTransferLinearDefaultsToIdentity(t *testing.T) {
	fn, err := parseComponentTransferFunction(&svgNode{
		name: "feFuncG", attrs: map[string]string{"type": "linear"},
	})
	if err != nil {
		t.Fatalf("parse default linear function: %v", err)
	}
	if got := fn.apply(0.37); got != 0.37 {
		t.Fatalf("default linear(0.37) = %v, want 0.37", got)
	}
}
