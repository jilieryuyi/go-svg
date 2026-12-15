package svg2image

import (
	"image",
	"image/color"
	"math"
	"testing"
)

func TestParseTurbulenceConfig(t *testing.T) {
	node := &svgNode{
		name: "feTurbulence",
		attrs: map[string]string{
			"baseFrequency": "0.125 0.25",
			"numOctaves":    "3",
			"seed":          "42",
			"type":          "fractalNoise",
			"stitchTiles":   "stitch",
		},
	}

	cfg, err := parseTurbulence(node, image.Rect(2, 3, 18, 19))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.frequencyX != 0.125 || cfg.frequencyY != 0.25 {
		t.Fatalf("frequencies = (%v, %v), want (0.125, 0.25)", cfg.frequencyX, cfg.frequencyY)
	}
	if cfg.octaves != 3 || cfg.seed != 42 || !cfg.fractal {
		t.Fatalf("unexpected turbulence config: %+v", cfg)
	}
	if cfg.stitch {
		t.Fatal("parseTurbulence should leave stitch activation to the primitive region")
	}
}

func TestParseTurbulenceRejectsInvalidStitchMode(t *testing.T) {
	node := &svgNode{
		name:  "feTurbulence",
		attrs: map[string]string{"stitchTiles": "sometimes"},
	}
	if _, err := parseTurbulence(node, image.Rect(0, 0, 8, 8)); err == nil {
		t.Fatal("invalid stitchTiles value should be rejected")
	}
}


func TestTurbulenceParkMillerSequence(t *testing.T) {
	seed := int64(1)
	for i := 0; i < 10000; i++ {
		seed = nextTurbulenceRandom(seed)
	}
	if seed != 1043618065 {
		t.Fatalf("10,000th Park-Miller value = %d, want 1043618065", seed)
	}
}

func TestSetupTurbulenceSeed(t *testing.T) {
	tests := []struct {
		name string
		seed int64
		want int64
	}{
		{name: "zero maps to one", seed: 0, want: 1},
		{name: "positive seed is preserved", seed: 42, want: 42},
		{name: "negative seed is normalized", seed: -1, want: 2},
		{name: "minimum signed seed is normalized safely", seed: -9223372036854775808, want: 9},
		{name: "large seed is capped", seed: turbulenceRandomModulus, want: turbulenceRandomModulus - 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := setupTurbulenceSeed(tt.seed); got != tt.want {
				t.Fatalf("setupTurbulenceSeed(%d) = %d, want %d", tt.seed, got, tt.want)
			}
		})
	}
}

func TestTurbulenceNoiseTableIsDeterministicAndSeeded(t *testing.T) {
	first := newTurbulenceNoiseTable(17)
	second := newTurbulenceNoiseTable(17)
	other := newTurbulenceNoiseTable(18)
	if first != second {
		t.Fatal("same seed produced different turbulence tables")
	}
	if first == other {
		t.Fatal("different seeds produced the same turbulence table")
	}
	seen := [256]bool{}
	for i := 0; i < 258; i++ {
		if i < 256 && (first.lattice[i] < 0 || first.lattice[i] >= 256) {
			t.Fatalf("lattice selector[%d] = %d, outside [0, 255]", i, first.lattice[i])
		}
		if i < 256 {
			if seen[first.lattice[i]] { t.Fatalf("lattice selector contains duplicate value %d", first.lattice[i]) }
			seen[first.lattice[i]] = true
		}
		if first.lattice[i] != first.lattice[i+256] {
			t.Fatalf("lattice selector extension differs at index %d", i)
		}
		if i < 256 {
			for channel := 0; channel < 4; channel++ {
				g := first.gradients[channel][i]
				if g.x == 0 && g.y == 0 {
					t.Fatalf("channel %d gradient %d is zero", channel, i)
				}
				if length := math.Hypot(g.x, g.y); math.Abs(length-1) > 1e-12 {
					t.Fatalf("channel %d gradient %d has length %g, want 1", channel, i, length)
				}
				if first.gradients[channel][i] != first.gradients[channel][i+256] {
					t.Fatalf("channel %d gradient extension differs at index %d", channel, i)
				}
			}
		}
	}
}


func TestStitchedTurbulenceFrequencyUsesNearestRelativeCycleCount(t *testing.T) {
	tests := []struct {
		name string
		frequency float64
		extent int
		want float64
	}{
		{name: "already integral cycles", frequency: 0.125, extent: 16, want: 0.125},
		{name: "lower cycle count is relatively closer", frequency: 0.1, extent: 16, want: 0.0625},
		{name: "upper cycle count is relatively closer", frequency: 0.2, extent: 16, want: 0.1875},
		{name: "positive frequency never collapses to zero cycles", frequency: 0.001, extent: 16, want: 0.0625},
		{name: "zero frequency remains zero", frequency: 0, extent: 16, want: 0},
		{name: "empty extent preserves frequency", frequency: 0.25, extent: 0, want: 0.25},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stitchedTurbulenceFrequency(tt.frequency, tt.extent)
			if math.Abs(got-tt.want) > 1e-12 {
				t.Fatalf("stitchedTurbulenceFrequency(%g, %d) = %g, want %g", tt.frequency, tt.extent, got, tt.want)
			}
			if tt.frequency > 0 && tt.extent > 0 {
				cycles := got * float64(tt.extent)
				if math.Abs(cycles-math.Round(cycles)) > 1e-12 {
					t.Fatalf("stitched frequency produces non-integral cycle count %g", cycles)
				}
			}
		})
	}
}


func TestTurbulenceNoiseStitchWrapsBothTileAxes(t *testing.T) {
	table := newTurbulenceNoiseTable(23)
	const width, height = 64, 48
	const frequencyX, frequencyY = 0.125, 0.25
	stitch := &turbulenceStitchInfo{
		width:  int(frequencyX*width + 0.5),
		height: int(frequencyY*height + 0.5),
		wrapX:  turbulencePerlinN + int(frequencyX*width+0.5),
		wrapY:  turbulencePerlinN + int(frequencyY*height+0.5),
	}
	for channel := 0; channel < 4; channel++ {
		for _, y := range []float64{0, 3.25, 17.5, 47.75} {
			left := turbulenceNoise(0, y*frequencyY, &table, channel, stitch)
			right := turbulenceNoise(width*frequencyX, y*frequencyY, &table, channel, stitch)
			if math.Abs(left-right) > 1e-12 {
				t.Fatalf("channel %d horizontal stitch mismatch at y=%g: left=%g right=%g", channel, y, left, right)
			}
		}
		for _, x := range []float64{0, 2.5, 31.25, 63.5} {
			top := turbulenceNoise(x*frequencyX, 0, &table, channel, stitch)
			bottom := turbulenceNoise(x*frequencyX, height*frequencyY, &table, channel, stitch)
			if math.Abs(top-bottom) > 1e-12 {
				t.Fatalf("channel %d vertical stitch mismatch at x=%g: top=%g bottom=%g", channel, x, top, bottom)
			}
		}
	}
}

func TestTurbulenceStitchInfoDoublesPerOctave(t *testing.T) {
	stitch := turbulenceStitchInfo{width: 7, height: 5, wrapX: turbulencePerlinN + 7, wrapY: turbulencePerlinN + 5}
	for octave := 1; octave <= 4; octave++ {
		stitch.width *= 2
		stitch.height *= 2
		stitch.wrapX = 2*stitch.wrapX - turbulencePerlinN
		stitch.wrapY = 2*stitch.wrapY - turbulencePerlinN
		wantWidth, wantHeight := 7<<octave, 5<<octave
		if stitch.width != wantWidth || stitch.height != wantHeight {
			t.Fatalf("octave %d stitch dimensions = (%d, %d), want (%d, %d)", octave, stitch.width, stitch.height, wantWidth, wantHeight)
		}
		if stitch.wrapX != turbulencePerlinN+wantWidth || stitch.wrapY != turbulencePerlinN+wantHeight {
			t.Fatalf("octave %d stitch wrap = (%d, %d), want (%d, %d)", octave, stitch.wrapX, stitch.wrapY, turbulencePerlinN+wantWidth, turbulencePerlinN+wantHeight)
		}
	}
}


func TestTurbulenceNoiseStitchWrapIncludesTileOrigin(t *testing.T) {
	table := newTurbulenceNoiseTable(29)
	const tileX, tileY = 13, 9
	const width, height = 64, 48
	const frequencyX, frequencyY = 0.125, 0.25
	stitch := &turbulenceStitchInfo{
		width:  int(frequencyX*width + 0.5),
		height: int(frequencyY*height + 0.5),
		wrapX:  int(float64(tileX)*frequencyX + turbulencePerlinN + float64(int(frequencyX*width+0.5))),
		wrapY:  int(float64(tileY)*frequencyY + turbulencePerlinN + float64(int(frequencyY*height+0.5))),
	}
	for channel := 0; channel < 4; channel++ {
		for _, y := range []float64{float64(tileY), 12.5, 31.75, float64(tileY + height - 1)} {
			left := turbulenceNoise(float64(tileX)*frequencyX, y*frequencyY, &table, channel, stitch)
			right := turbulenceNoise(float64(tileX+width)*frequencyX, y*frequencyY, &table, channel, stitch)
			if math.Abs(left-right) > 1e-12 {
				t.Fatalf("channel %d horizontal stitch mismatch with tile origin at y=%g: %g != %g", channel, y, left, right)
			}
		}
		for _, x := range []float64{float64(tileX), 21.5, 42.25, float64(tileX + width - 1)} {
			top := turbulenceNoise(x*frequencyX, float64(tileY)*frequencyY, &table, channel, stitch)
			bottom := turbulenceNoise(x*frequencyX, float64(tileY+height)*frequencyY, &table, channel, stitch)
			if math.Abs(top-bottom) > 1e-12 {
				t.Fatalf("channel %d vertical stitch mismatch with tile origin at x=%g: %g != %g", channel, x, top, bottom)
			}
		}
	}
}


func TestTurbulenceColorValueDoesNotNormalizeOctaveSum(t *testing.T) {
	tests := []struct {
		name string
		sum float64
		fractal bool
		want float64
	}{
		{name: "turbulence keeps accumulated absolute sum", sum: 1.25, want: 1.25},
		{name: "turbulence preserves values above one for final clamping", sum: 1.5, want: 1.5},
		{name: "fractal noise maps signed sum", sum: -0.5, fractal: true, want: 0.25},
		{name: "fractal noise maps positive signed sum", sum: 0.5, fractal: true, want: 0.75},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := turbulenceColorValue(tt.sum, tt.fractal); got != tt.want {
				t.Fatalf("turbulenceColorValue(%g, %t) = %g, want %g", tt.sum, tt.fractal, got, tt.want)
			}
		})
	}
}


func TestParseTurbulenceBaseFrequencyNumberPairSyntax(t *testing.T) {
	tests := []struct {
		name string
		raw string
		wantX float64
		wantY float64
		wantErr bool
	}{
		{name: "single value applies to both axes", raw: "0.125", wantX: 0.125, wantY: 0.125},
		{name: "comma separated pair", raw: "0.125, 0.25", wantX: 0.125, wantY: 0.25},
		{name: "whitespace separated pair", raw: "0.125 0.25", wantX: 0.125, wantY: 0.25},
		{name: "adjacent signed pair", raw: "1e-2+2e-2", wantX: 0.01, wantY: 0.02},
		{name: "adjacent signed decimal pair", raw: "0.125+.25", wantX: 0.125, wantY: 0.25},
		{name: "duplicate comma rejected", raw: "0.125,,0.25", wantErr: true},
		{name: "missing second value rejected", raw: "0.125,", wantErr: true},
		{name: "extra value rejected", raw: "0.125 0.25 0.5", wantErr: true},
		{name: "invalid separator rejected", raw: "0.125x0.25", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotX, gotY, err := parseTurbulenceBaseFrequency(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseTurbulenceBaseFrequency(%q) unexpectedly succeeded", tt.raw)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(gotX-tt.wantX) > 1e-12 || math.Abs(gotY-tt.wantY) > 1e-12 {
				t.Fatalf("parseTurbulenceBaseFrequency(%q) = (%g, %g), want (%g, %g)", tt.raw, gotX, gotY, tt.wantX, tt.wantY)
			}
		})
	}
}


func TestTurbulenceReferenceVectorsForSeed17(t *testing.T) {
	table := newTurbulenceNoiseTable(17)
	wantLattice := []int{0, 16, 76, 66, 3, 128, 32, 118, 209, 174, 136, 109}
	for i, want := range wantLattice {
		if got := table.lattice[i]; got != want {
			t.Fatalf("lattice[%d] = %d, want %d", i, got, want)
		}
	}

	gradientCases := []struct {
		channel int
		index int
		wantX float64
		wantY float64
	}{
		{channel: 0, index: 0, wantX: -0.9473114472917528, wantY: -0.32031394260944157},
		{channel: 1, index: 17, wantX: 0.9565743841975645, wantY: -0.29148833166535226},
		{channel: 2, index: 255, wantX: -0.12287137011117052, wantY: -0.9924226047440696},
		{channel: 3, index: 1, wantX: 0.015787505835211244, wantY: -0.9998753695633787},
	}
	for _, tt := range gradientCases {
		got := table.gradients[tt.channel][tt.index]
		if math.Abs(got.x-tt.wantX) > 1e-14 || math.Abs(got.y-tt.wantY) > 1e-14 {
			t.Fatalf("gradient[channel=%d][%d] = (%0.17g, %0.17g), want (%0.17g, %0.17g)", tt.channel, tt.index, got.x, got.y, tt.wantX, tt.wantY)
		}
	}

	noiseCases := []struct {
		channel int
		want float64
	}{
		{channel: 0, want: -0.23290281018320527},
		{channel: 1, want: -0.21249597909812828},
		{channel: 2, want: 0.18442535509073693},
		{channel: 3, want: -0.5403723001816199},
	}
	for _, tt := range noiseCases {
		got := turbulenceNoise(0.25, 0.5, &table, tt.channel, nil)
		if math.Abs(got-tt.want) > 1e-14 {
			t.Fatalf("noise[channel=%d](0.25, 0.5) = %.17g, want %.17g", tt.channel, got, tt.want)
		}
	}
}


func TestRenderTurbulenceReferencePixel(t *testing.T) {
	tests := []struct {
		name string
		fractal bool
		want [4]uint8
	}{
		{name: "turbulence", want: [4]uint8{42, 34, 30, 106}},
		{name: "fractal noise", fractal: true, want: [4]uint8{24, 39, 30, 82}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bounds := image.Rect(2, 3, 3, 4)
			dst := image.NewRGBA(bounds)
			renderTurbulence(dst, turbulenceConfig{
				frequencyX: 0.125,
				frequencyY: 0.25,
				octaves:    3,
				seed:       17,
				fractal:    tt.fractal,
				tile:       bounds,
			})
			got := dst.RGBAAt(2, 3)
			pixel := [4]uint8{got.R, got.G, got.B, got.A}
			if pixel != tt.want {
				t.Fatalf("rendered pixel = %v, want %v", pixel, tt.want)
			}
		})
	}
}


func TestRenderTurbulenceStitchTileRGBASeams(t *testing.T) {
	tile := image.Rect(5, 7, 21, 23)
	// Include one extra row and column so the samples at the tile's far
	// boundary can be compared with the corresponding first row and column.
	bounds := image.Rect(tile.Min.X, tile.Min.Y, tile.Max.X+1, tile.Max.Y+1)
	dst := image.NewRGBA(bounds)
	renderTurbulence(dst, turbulenceConfig{
		frequencyX: 0.125,
		frequencyY: 0.125,
		octaves:    4,
		seed:       17,
		stitch:     true,
		tile:       tile,
	})

	for y := tile.Min.Y; y < tile.Max.Y; y++ {
		first := dst.RGBAAt(tile.Min.X, y)
		last := dst.RGBAAt(tile.Max.X, y)
		if first != last {
			t.Fatalf("horizontal rendered RGBA seam differs at y=%d: first=%v last=%v", y, first, last)
		}
	}
	for x := tile.Min.X; x < tile.Max.X; x++ {
		first := dst.RGBAAt(x, tile.Min.Y)
		last := dst.RGBAAt(x, tile.Max.Y)
		if first != last {
			t.Fatalf("vertical rendered RGBA seam differs at x=%d: first=%v last=%v", x, first, last)
		}
	}
}


func TestTurbulenceFilterColorInterpolation(t *testing.T) {
	filter := &svgNode{name: "filter"}
	primitive := &svgNode{name: "feTurbulence", attrs: map[string]string{}}
	tests := []struct {
		name string
		primitiveValue string
		filterValue string
		want string
	}{
		{name: "default is linearRGB", want: "linearRGB"},
		{name: "primitive sRGB overrides filter", primitiveValue: "sRGB", filterValue: "linearRGB", want: "sRGB"},
		{name: "filter sRGB is inherited", filterValue: "sRGB", want: "sRGB"},
		{name: "inherit falls through to filter", primitiveValue: "inherit", filterValue: "sRGB", want: "sRGB"},
		{name: "initial resets to linearRGB", primitiveValue: "initial", filterValue: "sRGB", want: "linearRGB"},
		{name: "auto selects deterministic linearRGB", primitiveValue: "auto", want: "linearRGB"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive.attrs["color-interpolation-filters"] = tt.primitiveValue
			filter.attrs = map[string]string{"color-interpolation-filters": tt.filterValue}
			got, err := filterColorInterpolation(primitive, filter)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("filterColorInterpolation() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFilterSurfaceColorSpaceConversion(t *testing.T) {
	t.Run("sRGB to linearRGB converts straight color and preserves alpha", func(t *testing.T) {
		src := image.NewRGBA(image.Rect(0, 0, 1, 1))
		src.SetRGBA(0, 0, color.RGBA{R: 128, G: 64, B: 188, A: 255})
		dst := image.NewRGBA(src.Bounds())
		convertFilterSurfaceColorSpace(dst, src, true)
		got := dst.RGBAAt(0, 0)
		want := color.RGBA{R: 55, G: 13, B: 128, A: 255}
		if got != want {
			t.Fatalf("linearRGB pixel = %#v, want %#v", got, want)
		}
		if source := src.RGBAAt(0, 0); source != (color.RGBA{R: 128, G: 64, B: 188, A: 255}) {
			t.Fatalf("out-of-place conversion modified source: %#v", source)
		}
	})

	t.Run("premultiplied partial alpha round trips within quantization", func(t *testing.T) {
		src := image.NewRGBA(image.Rect(0, 0, 1, 1))
		src.Pix = []uint8{64, 32, 94, 128}
		convertFilterSurfaceColorSpace(src, src, true)
		linear := src.RGBAAt(0, 0)
		if linear != (color.RGBA{R: 27, G: 7, B: 64, A: 128}) {
			t.Fatalf("in-place linearRGB pixel = %#v, want {27 7 64 128}", linear)
		}
		convertFilterSurfaceColorSpace(src, src, false)
		roundTrip := src.RGBAAt(0, 0)
		want := color.RGBA{R: 64, G: 32, B: 94, A: 128}
		if roundTrip.A != want.A || math.Abs(float64(int(roundTrip.R)-int(want.R))) > 1 ||
			math.Abs(float64(int(roundTrip.G)-int(want.G))) > 1 || math.Abs(float64(int(roundTrip.B)-int(want.B))) > 1 {
			t.Fatalf("sRGB round trip = %#v, want approximately %#v", roundTrip, want)
		}
	})

	t.Run("zero alpha clears color channels", func(t *testing.T) {
		src := image.NewRGBA(image.Rect(0, 0, 1, 1))
		dst := image.NewRGBA(src.Bounds())
		dst.Pix = []uint8{90, 80, 70, 60}
		convertFilterSurfaceColorSpace(dst, src, true)
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
			t.Fatalf("zero-alpha conversion = %#v, want transparent black", got)
		}
	})
}



func TestSVGFilterTurbulenceColorInterpolationInheritsSVGAncestors(t *testing.T) {
	render := func(svgAttribute, groupAttribute, primitive string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" ` + svgAttribute + `>
			<g ` + groupAttribute + `>
				<defs><filter id="noise">
					<feTurbulence type="fractalNoise" baseFrequency="0.17 0.13" numOctaves="3" seed="29" ` + primitive + `/>
				</filter></defs>
				<rect width="16" height="16" fill="white" filter="url(#noise)"/>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 16
		img, err := Render(source, opts)
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), img.Pix...)
	}

	rootSRGB := render(`color-interpolation-filters="sRGB"`, "", "")
	groupSRGB := render("", `color-interpolation-filters="sRGB"`, "")
	filterSRGB := render("", "", `color-interpolation-filters="sRGB"`)
	primitiveLinear := render(`color-interpolation-filters="sRGB"`, "", `color-interpolation-filters="linearRGB"`)
	primitiveInherit := render("", `color-interpolation-filters="sRGB"`, `color-interpolation-filters="inherit"`)

	if !bytes.Equal(rootSRGB, filterSRGB) {
		t.Fatal("SVG root sRGB should be inherited by feTurbulence")
	}
	if !bytes.Equal(groupSRGB, rootSRGB) {
		t.Fatal("equivalent root and group sRGB declarations should produce identical turbulence")
	}
	if !bytes.Equal(primitiveInherit, groupSRGB) {
		t.Fatal("primitive inherit should preserve the inherited group sRGB value")
	}
	if bytes.Equal(primitiveLinear, rootSRGB) {
		t.Fatal("primitive linearRGB should override inherited SVG root sRGB")
	}
}


func TestSVGFilterTurbulenceColorInterpolationStyleAttribute(t *testing.T) {
	render := func(svgStyle, groupStyle, filterStyle, primitiveStyle string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" style="` + svgStyle + `">
			<g style="` + groupStyle + `">
				<defs><filter id="noise" style="` + filterStyle + `">
					<feTurbulence type="fractalNoise" baseFrequency="0.17 0.13" numOctaves="3" seed="29" style="` + primitiveStyle + `"/>
				</filter></defs>
				<rect width="16" height="16" fill="white" filter="url(#noise)"/>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 16
		img, err := Render(source, opts)
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), img.Pix...)
	}

	presentationAttribute := func() []byte {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" color-interpolation-filters="sRGB">
			<defs><filter id="noise"><feTurbulence type="fractalNoise" baseFrequency="0.17 0.13" numOctaves="3" seed="29"/></filter></defs>
			<rect width="16" height="16" fill="white" filter="url(#noise)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 16
		img, err := Render(source, opts)
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), img.Pix...)
	}

	want := presentationAttribute()
	cases := []struct {
		name string
		svgStyle, groupStyle, filterStyle, primitiveStyle string
	}{
		{name: "root style", svgStyle: "color-interpolation-filters: sRGB"},
		{name: "group style", groupStyle: "color-interpolation-filters: sRGB"},
		{name: "filter style", filterStyle: "color-interpolation-filters: sRGB"},
		{name: "primitive style", primitiveStyle: "color-interpolation-filters: sRGB"},
		{name: "primitive style overrides inherited group", groupStyle: "color-interpolation-filters: sRGB", primitiveStyle: "color-interpolation-filters: linearRGB"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := render(tt.svgStyle, tt.groupStyle, tt.filterStyle, tt.primitiveStyle)
			if tt.name == "primitive style overrides inherited group" {
				defaultLinear := render("", "", "", "")
				if !bytes.Equal(got, defaultLinear) {
					t.Fatal("primitive style linearRGB should override inherited group sRGB")
				}
				return
			}
			if !bytes.Equal(got, want) {
				t.Fatal("style attribute color-interpolation-filters should match presentation-attribute sRGB output")
			}
		})
	}
}


func TestSVGFilterTurbulenceColorInterpolationUsesDefinitionAncestors(t *testing.T) {
	render := func(rootStyle, defsStyle, targetStyle, filterStyle string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" style="` + rootStyle + `">
			<defs style="` + defsStyle + `">
				<filter id="noise" style="` + filterStyle + `">
					<feTurbulence type="fractalNoise" baseFrequency="0.17 0.13" numOctaves="3" seed="29"/>
				</filter>
			</defs>
			<g style="` + targetStyle + `">
				<rect width="16" height="16" fill="white" filter="url(#noise)"/>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 16
		img, err := Render(source, opts)
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), img.Pix...)
	}

	rootSRGB := render("color-interpolation-filters: sRGB", "", "", "")
	targetMustNotOverride := render("color-interpolation-filters: sRGB", "", "color-interpolation-filters: linearRGB", "")
	if !bytes.Equal(targetMustNotOverride, rootSRGB) {
		t.Fatal("filtered element style must not replace inherited style from the filter definition tree")
	}

	defsSRGB := render("color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB", "color-interpolation-filters: linearRGB", "")
	filterSRGB := render("color-interpolation-filters: linearRGB", "", "color-interpolation-filters: linearRGB", "color-interpolation-filters: sRGB")
	if !bytes.Equal(defsSRGB, filterSRGB) {
		t.Fatal("filter definition ancestors should provide inherited interpolation to filter primitives")
	}
}
