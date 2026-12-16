package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"strconv"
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

// Consolidated from filter_turbulence_alpha_test.go
func TestRenderTurbulenceGeneratesIndependentAlphaChannel(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 32, 32))
	cfg := turbulenceConfig{
		frequencyX: 0.17,
		frequencyY: 0.13,
		octaves:    3,
		seed:       29,
		tile:       dst.Bounds(),
	}
	renderTurbulence(dst, cfg)

	minAlpha, maxAlpha := uint8(255), uint8(0)
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			pixel := dst.RGBAAt(x, y)
			if pixel.A < minAlpha {
				minAlpha = pixel.A
			}
			if pixel.A > maxAlpha {
				maxAlpha = pixel.A
			}
			if pixel.R > pixel.A || pixel.G > pixel.A || pixel.B > pixel.A {
				t.Fatalf("pixel at (%d,%d) is not premultiplied: %#v", x, y, pixel)
			}
		}
	}
	if minAlpha == maxAlpha {
		t.Fatalf("turbulence alpha channel is constant at %d; want spatial variation", minAlpha)
	}
}

func TestRenderFractalTurbulenceKeepsPremultipliedChannels(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 24, 24))
	cfg := turbulenceConfig{
		frequencyX: 0.21,
		frequencyY: 0.18,
		octaves:    4,
		seed:       7,
		fractal:    true,
		tile:       dst.Bounds(),
	}
	renderTurbulence(dst, cfg)

	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			pixel := dst.RGBAAt(x, y)
			if pixel.R > pixel.A || pixel.G > pixel.A || pixel.B > pixel.A {
				t.Fatalf("fractal noise pixel at (%d,%d) is not premultiplied: %#v", x, y, pixel)
			}
		}
	}
}

// Consolidated from filter_turbulence_colorspace_reference_test.go
func turbulenceReferenceSRGBTransfer(value float64, toLinear bool) float64 {
	if toLinear {
		if value <= 0.04045 { return value / 12.92 }
		return math.Pow((value+0.055)/1.055, 2.4)
	}
	if value <= 0.0031308 { return 12.92 * value }
	return 1.055*math.Pow(value, 1.0/2.4)-0.055
}

func turbulenceReferenceConvertPixel(pixel [4]uint8, toLinear bool) [4]uint8 {
	alpha := float64(pixel[3]) / 255
	var result [4]uint8
	for channel := 0; channel < 3; channel++ {
		straight := float64(pixel[channel]) / 255
		if alpha != 0 { straight /= alpha }
		converted := turbulenceReferenceSRGBTransfer(straight, toLinear)
		if alpha != 0 { converted *= alpha }
		result[channel] = turbulenceReferenceByte(converted * 255)
	}
	result[3] = pixel[3]
	return result
}

func TestTurbulenceLinearRGBConversionMatchesIndependentPartialAlphaReference(t *testing.T) {
	for _, fractal := range []bool{false, true} {
		name := "turbulence"
		if fractal { name = "fractalNoise" }
		t.Run(name, func(t *testing.T) {
			bounds := image.Rect(0, 0, 19, 17)
			cfg := turbulenceConfig{frequencyX: 0.19, frequencyY: 0.14, octaves: 4, seed: 41, fractal: fractal, tile: bounds}
			surface := image.NewRGBA(bounds)
			renderTurbulence(surface, cfg)
			reference := newTurbulenceReferenceTable(cfg.seed)
			partialAlphaPixels := 0
			for y := 0; y < bounds.Max.Y; y++ {
				for x := 0; x < bounds.Max.X; x++ {
					wantLinear := renderTurbulenceReferencePixel(x, y, cfg, &reference)
					wantSRGB := turbulenceReferenceConvertPixel(wantLinear, false)
					if wantLinear[3] > 0 && wantLinear[3] < 255 { partialAlphaPixels++ }
					got := surface.RGBAAt(x, y)
					actual := [4]uint8{got.R, got.G, got.B, got.A}
					if actual != wantLinear { t.Fatalf("linear primitive pixel (%d,%d) = %v, reference %v", x, y, actual, wantLinear) }
					// Compare the renderer's linear-to-sRGB path against a separately
					// expressed transfer curve and premultiplied-alpha calculation.
					converted := image.NewRGBA(image.Rect(x, y, x+1, y+1))
					converted.Pix = append([]uint8(nil), surface.Pix[surface.PixOffset(x,y):surface.PixOffset(x,y)+4]...)
					convertFilterSurfaceColorSpace(converted, converted, false)
					p := converted.RGBAAt(x,y)
					gotSRGB := [4]uint8{p.R,p.G,p.B,p.A}
					if gotSRGB != wantSRGB { t.Fatalf("sRGB pixel (%d,%d) = %v, independent reference %v", x, y, gotSRGB, wantSRGB) }
				}
			}
			if partialAlphaPixels == 0 { t.Fatal("fixture did not exercise any partial-alpha pixels") }
		})
	}
}

// Consolidated from filter_turbulence_defaults_stitch_render_test.go
func TestSVGFilterTurbulencePublicRenderOmittedAttributesMatchDefaults(t *testing.T) {
	render := func(attributes string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
			<defs><filter id="noise" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="8">
				<feTurbulence ` + attributes + `/>
			</filter></defs>
			<rect width="10" height="8" fill="white" filter="url(#noise)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 10, Height: 8})
		if err != nil {
			t.Fatalf("Render(attributes=%q): %v", attributes, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	omitted := render("")
	explicit := render(`baseFrequency="0" numOctaves="1" seed="0" type="turbulence" stitchTiles="noStitch"`)
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted feTurbulence attributes must match their SVG initial values")
	}
}

func TestSVGFilterTurbulencePublicRenderStitchUsesNonOriginNonSquarePrimitiveRegion(t *testing.T) {
	render := func(stitch string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="18">
			<defs><filter id="noise" filterUnits="userSpaceOnUse" x="0" y="0" width="24" height="18"
				primitiveUnits="userSpaceOnUse">
				<feTurbulence x="3" y="2" width="17" height="11" baseFrequency="0.137 0.193"
					numOctaves="4" seed="73" stitchTiles="` + stitch + `"/>
			</filter></defs>
			<rect width="24" height="18" fill="white" filter="url(#noise)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 24, Height: 18})
		if err != nil {
			t.Fatalf("Render(stitchTiles=%s): %v", stitch, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	stitched := render("stitch")
	if again := render("stitch"); !bytes.Equal(stitched, again) {
		t.Fatal("stitched non-origin turbulence output is not deterministic")
	}
	noStitch := render("noStitch")
	if bytes.Equal(stitched, noStitch) {
		t.Fatal("stitchTiles=stitch did not affect output for non-integral base frequencies")
	}
	for y := 0; y < 18; y++ {
		for x := 0; x < 24; x++ {
			if x >= 3 && x < 20 && y >= 2 && y < 13 {
				continue
			}
			i := (y*24 + x) * 4
			if stitched[i] != 0 || stitched[i+1] != 0 || stitched[i+2] != 0 || stitched[i+3] != 0 {
				t.Fatalf("pixel outside primitive region at (%d,%d) = %v, want transparent", x, y, stitched[i:i+4])
			}
		}
	}
}

// Consolidated from filter_turbulence_filter_region_intersection_render_test.go
func TestSVGFilterTurbulencePublicRenderIntersectsFilterAndPrimitiveRegions(t *testing.T) {
	const width, height = 13, 9
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="4" y="3" width="6" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feTurbulence x="1" y="1" width="8" height="5" type="fractalNoise" baseFrequency="0.173 0.119" numOctaves="4" seed="73"/>
		</filter></defs>
		<rect width="13" height="9" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: width, Height: height})
	if err != nil { t.Fatalf("Render: %v", err) }

	// The primitive rectangle [1,9)×[1,6) intersects the filter rectangle
	// [4,10)×[3,7) in [4,9)×[3,6).
	cfg := turbulenceConfig{frequencyX: 0.173, frequencyY: 0.119, octaves: 4, seed: 73, fractal: true, tile: image.Rect(4, 3, 9, 6)}
	reference := newTurbulenceReferenceTable(cfg.seed)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var want [4]uint8
			if x >= 4 && x < 9 && y >= 3 && y < 6 {
				want = renderTurbulenceReferencePixel(x, y, cfg, &reference)
			}
			r, g, b, a := img.At(x, y).RGBA()
			actual := [4]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
			if actual != want { t.Fatalf("pixel (%d,%d) = %v, want filter/primitive intersection %v", x, y, actual, want) }
		}
	}
}

func TestSVGFilterTurbulencePublicRenderEmptyFilterPrimitiveIntersectionIsTransparent(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" primitiveUnits="userSpaceOnUse">
			<feTurbulence x="7" y="5" width="4" height="3" type="turbulence" baseFrequency="0.173 0.119" numOctaves="2" seed="73"/>
		</filter></defs>
		<rect width="13" height="9" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 13, Height: 9})
	if err != nil { t.Fatalf("Render: %v", err) }
	for y := 0; y < 9; y++ {
		for x := 0; x < 13; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if r != 0 || g != 0 || b != 0 || a != 0 {
				t.Fatalf("empty filter/primitive intersection produced pixel (%d,%d) = %#04x %#04x %#04x %#04x", x, y, r, g, b, a)
			}
		}
	}
}

// Consolidated from filter_turbulence_named_result_reference_render_test.go
func TestSVGFilterTurbulenceForwardAndUnresolvedResultsFallBackToCurrentInput(t *testing.T) {
	const width, height = 13, 9
	render := func(reference string) []byte {
		t.Helper()
		chain := `<feTurbulence result="noise" type="fractalNoise" baseFrequency="0.173 0.119" numOctaves="4" seed="73"/>`
		if reference != "" {
			chain += `<feComposite in="` + reference + `" in2="SourceGraphic" operator="arithmetic" k1="0" k2="1" k3="0" k4="0"/>`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="13" height="9">` + chain + `</filter></defs>
			<rect width="13" height="9" fill="white" filter="url(#f)"/>
		</svg>`)
		img, err := Render(source, Options{Width: width, Height: height})
		if err != nil { t.Fatalf("Render(reference=%q): %v", reference, err) }
		return append([]byte(nil), img.Pix...)
	}
	baseline := render("")
	for _, reference := range []string{"not-yet-defined", "missing-result"} {
		got := render(reference)
		if len(got) != len(baseline) { t.Fatalf("reference %q changed buffer size", reference) }
		for i := range baseline {
			if got[i] != baseline[i] {
				t.Fatalf("reference %q did not fall back to current result at byte %d: got %d, want %d", reference, i, got[i], baseline[i])
			}
		}
	}
}

func TestSVGFilterEmptyNamedResultKeepsEmptySubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="13" height="9" primitiveUnits="userSpaceOnUse">
			<feFlood x="2" y="2" width="0" height="3" flood-color="red" result="empty"/>
			<feGaussianBlur in="empty" stdDeviation="1"/>
		</filter></defs>
		<rect width="13" height="9" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 13, Height: 9})
	if err != nil { t.Fatalf("Render: %v", err) }
	for y := 0; y < 9; y++ {
		for x := 0; x < 13; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if r != 0 || g != 0 || b != 0 || a != 0 {
				t.Fatalf("empty named result widened its subregion at (%d,%d): %#04x %#04x %#04x %#04x", x, y, r, g, b, a)
			}
		}
	}
}

// Consolidated from filter_turbulence_nine_octaves_render_test.go
func TestParseTurbulenceAllowsNineOctavesForEightBitOutput(t *testing.T) {
	node := &svgNode{
		name: "feTurbulence",
		attrs: map[string]string{
			"baseFrequency": "0.17 0.13",
			"numOctaves":    "9",
			"seed":          "29",
			"type":          "fractalNoise",
		},
	}
	cfg, err := parseTurbulence(node, image.Rect(0, 0, 16, 16))
	if err != nil {
		t.Fatalf("parseTurbulence rejected nine octaves: %v", err)
	}
	if cfg.octaves != 9 {
		t.Fatalf("parsed numOctaves = %d, want 9", cfg.octaves)
	}
}

func TestSVGFilterTurbulencePublicRenderUsesNinthOctave(t *testing.T) {
	render := func(octaves string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24">
			<defs><filter id="noise" color-interpolation-filters="sRGB">
				<feTurbulence type="fractalNoise" baseFrequency="0.17 0.13" numOctaves="` + octaves + `" seed="29"/>
			</filter></defs>
			<rect width="24" height="24" fill="white" filter="url(#noise)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 24, Height: 24})
		if err != nil {
			t.Fatalf("Render(numOctaves=%s): %v", octaves, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	eight := render("8")
	nine := render("9")
	if bytes.Equal(eight, nine) {
		t.Fatal("numOctaves=9 produced the same pixels as numOctaves=8; the ninth octave may have been ignored")
	}
	if again := render("9"); !bytes.Equal(nine, again) {
		t.Fatal("numOctaves=9 output is not deterministic for identical inputs")
	}
}

// Consolidated from filter_turbulence_numeric_domain_render_test.go
func TestSVGFilterTurbulencePublicRenderAcceptsFrequencyAboveFour(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs><filter id="noise"><feTurbulence baseFrequency="5 6" numOctaves="2" seed="17"/></filter></defs>
		<rect width="12" height="10" fill="white" filter="url(#noise)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render rejected finite positive baseFrequency above 4: %v", err)
	}
	if img.Bounds().Dx() != 12 || img.Bounds().Dy() != 10 {
		t.Fatalf("render bounds = %v, want 12x10", img.Bounds())
	}
}

func TestSVGFilterTurbulenceLargeSeedMatchesNormalizedSeed(t *testing.T) {
	render := func(seed string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
			<defs><filter id="noise"><feTurbulence baseFrequency="0.2 0.15" numOctaves="3" seed="` + seed + `"/></filter></defs>
			<rect width="12" height="12" fill="white" filter="url(#noise)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 12, Height: 12})
		if err != nil {
			t.Fatalf("Render(seed=%s): %v", seed, err)
		}
		return append([]byte(nil), img.Pix...)
	}
	if !bytes.Equal(render("1000000000000"), render("2147483646")) {
		t.Fatal("large positive seed output differs from its normalized modulus ceiling")
	}
}

// Consolidated from filter_turbulence_numeric_domain_test.go
func TestParseTurbulenceAcceptsFiniteFrequencyAboveLegacyLimit(t *testing.T) {
	node := &svgNode{
		name: "feTurbulence",
		attrs: map[string]string{
			"baseFrequency": "5 6",
			"numOctaves":    "2",
			"seed":          "17",
		},
	}
	cfg, err := parseTurbulence(node, image.Rect(0, 0, 16, 12))
	if err != nil {
		t.Fatalf("parseTurbulence rejected finite positive frequencies above 4: %v", err)
	}
	if cfg.frequencyX != 5 || cfg.frequencyY != 6 {
		t.Fatalf("frequencies = (%g,%g), want (5,6)", cfg.frequencyX, cfg.frequencyY)
	}
}

func TestParseTurbulenceNormalizesLargeAndFractionalSeeds(t *testing.T) {
	tests := []struct {
		name string
		raw string
		want int64
	}{
		{name: "fraction truncates toward zero", raw: "17.9", want: 17},
		{name: "negative fraction truncates toward zero before normalization", raw: "-1.9", want: 2},
		{name: "large positive seed clamps to modulus minus one", raw: "1000000000000", want: turbulenceRandomModulus - 1},
		{name: "large negative seed uses modulus remainder", raw: "-1000000000000", want: 1420104611},
		{name: "very large finite positive seed is normalized safely", raw: "1e300", want: turbulenceRandomModulus - 1},
		{name: "very large finite negative seed is normalized safely", raw: "-1e300", want: 27494497},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feTurbulence", attrs: map[string]string{"seed": tc.raw}}
			cfg, err := parseTurbulence(node, image.Rect(0, 0, 8, 8))
			if err != nil {
				t.Fatalf("parseTurbulence(seed=%q): %v", tc.raw, err)
			}
			if cfg.seed != tc.want {
				t.Fatalf("normalized seed = %d, want %d", cfg.seed, tc.want)
			}
		})
	}
}

func TestParseTurbulenceRejectsFrequencyThatWouldOverflowLatticeCoordinates(t *testing.T) {
	node := &svgNode{name: "feTurbulence", attrs: map[string]string{"baseFrequency": "1e300"}}
	if _, err := parseTurbulence(node, image.Rect(0, 0, 16, 16)); err == nil {
		t.Fatal("frequency that overflows integer lattice coordinates must be rejected")
	}
}

// Consolidated from filter_turbulence_output_reference_test.go
func turbulenceReferenceByte(value float64) uint8 {
	if math.IsNaN(value) || value <= 0 { return 0 }
	if math.IsInf(value, 1) || value >= 255 { return 255 }
	return uint8(math.Floor(value + 0.5))
}

func renderTurbulenceReferencePixel(x, y int, cfg turbulenceConfig, table *turbulenceReferenceTable) [4]uint8 {
	var channels [4]uint8
	for channel := 0; channel < 4; channel++ {
		sum := 0.0
		amplitude, frequencyX, frequencyY := 1.0, cfg.frequencyX, cfg.frequencyY
		for octave := 0; octave < cfg.octaves; octave++ {
			noise := turbulenceReferenceNoise(float64(x)*frequencyX, float64(y)*frequencyY, table, channel)
			if !cfg.fractal { noise = math.Abs(noise) }
			sum += noise * amplitude
			amplitude *= 0.5
			frequencyX *= 2
			frequencyY *= 2
		}
		value := sum
		if cfg.fractal { value = sum*0.5 + 0.5 }
		channels[channel] = turbulenceReferenceByte(value * 255)
	}
	alpha := uint16(channels[3])
	return [4]uint8{
		uint8(uint16(channels[0])*alpha/255),
		uint8(uint16(channels[1])*alpha/255),
		uint8(uint16(channels[2])*alpha/255),
		channels[3],
	}
}

func TestRenderTurbulenceMatchesIndependentW3COutputMapping(t *testing.T) {
	for _, fractal := range []bool{false, true} {
		name := "turbulence"
		if fractal { name = "fractalNoise" }
		t.Run(name, func(t *testing.T) {
			bounds := image.Rect(2, 3, 11, 10)
			cfg := turbulenceConfig{
				frequencyX: 0.173,
				frequencyY: 0.119,
				octaves: 5,
				seed: 73,
				fractal: fractal,
				tile: bounds,
			}
			got := image.NewRGBA(bounds)
			renderTurbulence(got, cfg)
			reference := newTurbulenceReferenceTable(cfg.seed)
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					want := renderTurbulenceReferencePixel(x, y, cfg, &reference)
					actual := got.RGBAAt(x, y)
					gotPixel := [4]uint8{actual.R, actual.G, actual.B, actual.A}
					if gotPixel != want {
						t.Fatalf("pixel (%d,%d) = %v, independent W3C output = %v", x, y, gotPixel, want)
					}
				}
			}
		})
	}
}

// Consolidated from filter_turbulence_public_render_reference_test.go
func TestSVGFilterTurbulencePublicRenderMatchesIndependentPixelOracle(t *testing.T) {
	const width, height = 13, 9
	for _, fractal := range []bool{false, true} {
		for _, interpolation := range []string{"sRGB", "linearRGB"} {
			name := "turbulence"
			if fractal { name = "fractalNoise" }
			t.Run(name+"/"+interpolation, func(t *testing.T) {
				typeValue := "turbulence"
				if fractal { typeValue = "fractalNoise" }
				source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
					<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="13" height="9" primitiveUnits="userSpaceOnUse" color-interpolation-filters="`+interpolation+`">
						<feTurbulence type="`+typeValue+`" baseFrequency="0.173 0.119" numOctaves="4" seed="73"/>
					</filter></defs>
					<rect width="13" height="9" fill="white" filter="url(#f)"/>
				</svg>`)
				img, err := Render(source, Options{Width: width, Height: height})
				if err != nil { t.Fatalf("Render: %v", err) }
				cfg := turbulenceConfig{frequencyX: 0.173, frequencyY: 0.119, octaves: 4, seed: 73, fractal: fractal, tile: image.Rect(0, 0, width, height)}
				reference := newTurbulenceReferenceTable(cfg.seed)
				for y := 0; y < height; y++ {
					for x := 0; x < width; x++ {
						want := renderTurbulenceReferencePixel(x, y, cfg, &reference)
						if interpolation == "linearRGB" { want = turbulenceReferenceConvertPixel(want, false) }
						r, g, b, a := img.At(x, y).RGBA()
						actual := [4]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
						if actual != want { t.Fatalf("public Render pixel (%d,%d) = %v, independent %s reference = %v", x, y, actual, interpolation, want) }
					}
				}
			})
		}
	}
}

// Consolidated from filter_turbulence_render_test.go
func TestSVGFilterTurbulenceIsDeterministicForSeed(t *testing.T) {
	render := func(seed string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
			<defs><filter id="noise"><feTurbulence type="fractalNoise" baseFrequency="0.2 0.15" numOctaves="3" seed="` + seed + `"/></filter></defs>
			<rect width="12" height="12" fill="white" filter="url(#noise)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 12, 12
		img, err := Render(source, opts)
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), img.Pix...)
	}

	first := render("17")
	second := render("17")
	if !bytes.Equal(first, second) {
		t.Fatal("feTurbulence output changed for identical inputs and seed")
	}
	otherSeed := render("18")
	if bytes.Equal(first, otherSeed) {
		t.Fatal("feTurbulence output should change when the seed changes")
	}
}

func TestSVGFilterTurbulenceHonorsColorInterpolation(t *testing.T) {
	render := func(colorInterpolation string) []byte {
		t.Helper()
		attribute := ""
		if colorInterpolation != "" {
			attribute = ` color-interpolation-filters="` + colorInterpolation + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
			<defs><filter id="noise"` + attribute + `>
				<feTurbulence type="fractalNoise" baseFrequency="0.17 0.13" numOctaves="3" seed="29"/>
			</filter></defs>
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

	defaultLinear := render("")
	explicitLinear := render("linearRGB")
	srgb := render("sRGB")
	if !bytes.Equal(defaultLinear, explicitLinear) {
		t.Fatal("default feTurbulence output should match explicit linearRGB")
	}
	if bytes.Equal(defaultLinear, srgb) {
		t.Fatal("feTurbulence output should differ between linearRGB and sRGB")
	}
}


func TestSVGFilterTurbulenceColorInterpolationInheritanceEndToEnd(t *testing.T) {
	render := func(filterValue, primitiveValue string) []byte {
		t.Helper()
		filterAttribute := ""
		if filterValue != "" {
			filterAttribute = ` color-interpolation-filters="` + filterValue + `"`
		}
		primitiveAttribute := ""
		if primitiveValue != "" {
			primitiveAttribute = ` color-interpolation-filters="` + primitiveValue + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16">
			<defs><filter id="noise"` + filterAttribute + `>
				<feTurbulence type="fractalNoise" baseFrequency="0.17 0.13" numOctaves="3" seed="29"` + primitiveAttribute + `/>
			</filter></defs>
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

	defaultLinear := render("", "")
	explicitLinear := render("linearRGB", "")
	explicitSRGB := render("sRGB", "")
	primitiveSRGBOverridesFilter := render("linearRGB", "sRGB")
	primitiveLinearOverridesFilter := render("sRGB", "linearRGB")
	primitiveInheritUsesFilter := render("sRGB", "inherit")

	if !bytes.Equal(defaultLinear, explicitLinear) {
		t.Fatal("default interpolation should match explicit filter-level linearRGB")
	}
	if !bytes.Equal(explicitSRGB, primitiveSRGBOverridesFilter) {
		t.Fatal("primitive-level sRGB should override filter-level linearRGB")
	}
	if !bytes.Equal(defaultLinear, primitiveLinearOverridesFilter) {
		t.Fatal("primitive-level linearRGB should override filter-level sRGB")
	}
	if !bytes.Equal(explicitSRGB, primitiveInheritUsesFilter) {
		t.Fatal("primitive-level inherit should use filter-level sRGB")
	}
	if bytes.Equal(defaultLinear, explicitSRGB) {
		t.Fatal("linearRGB and sRGB turbulence outputs should differ")
	}
}

// Consolidated from filter_turbulence_stitch_render_test.go
func TestRenderStitchedTurbulenceIsIndependentOfAbsoluteTileOrigin(t *testing.T) {
	const width, height = 32, 24
	firstBounds := image.Rect(0, 0, width, height)
	secondBounds := image.Rect(100, 200, 100+width, 200+height)
	firstTile := image.Rect(5, 3, 27, 20)
	secondTile := firstTile.Add(image.Pt(100, 200))

	first := image.NewRGBA(firstBounds)
	second := image.NewRGBA(secondBounds)
	cfg := turbulenceConfig{
		frequencyX: 0.137,
		frequencyY: 0.193,
		octaves:    5,
		seed:       73,
		fractal:    true,
		stitch:     true,
		tile:       firstTile,
	}
	renderTurbulence(first, cfg)
	cfg.tile = secondTile
	renderTurbulence(second, cfg)

	for y := firstBounds.Min.Y; y < firstBounds.Max.Y; y++ {
		for x := firstBounds.Min.X; x < firstBounds.Max.X; x++ {
			got := second.RGBAAt(x+100, y+200)
			want := first.RGBAAt(x, y)
			if got != want {
				t.Fatalf("translated stitched turbulence differs at (%d,%d): got %#v, want %#v",
					x, y, got, want)
			}
		}
	}
}

func TestRenderStitchedTurbulenceUsesIndependentAxisPeriods(t *testing.T) {
	bounds := image.Rect(0, 0, 29, 17)
	tile := image.Rect(2, 1, 27, 16)
	dst := image.NewRGBA(bounds)
	cfg := turbulenceConfig{
		frequencyX: 0.113,
		frequencyY: 0.217,
		octaves:    4,
		seed:       19,
		stitch:     true,
		tile:       tile,
	}
	renderTurbulence(dst, cfg)

	// The independently rounded X and Y periods must both remain valid
	// throughout octave doubling, including for non-square primitive regions.
	fx := stitchedTurbulenceFrequency(cfg.frequencyX, tile.Dx())
	fy := stitchedTurbulenceFrequency(cfg.frequencyY, tile.Dy())
	for octave := 0; octave < cfg.octaves; octave++ {
		periodX := int(fx * float64(tile.Dx()))
		periodY := int(fy * float64(tile.Dy()))
		if periodX < 1 || periodY < 1 {
			t.Fatalf("octave %d has invalid stitched periods (%d,%d)", octave, periodX, periodY)
		}
		fx *= 2
		fy *= 2
	}
}

// Consolidated from filter_turbulence_stitch_test.go
func TestStitchedTurbulenceFrequencyUsesIntegerTilePeriods(t *testing.T) {
	tests := []struct {
		name    string
		freq    float64
		extent  int
		want    float64
	}{
		{name: "round down", freq: 0.21, extent: 10, want: 0.2},
		{name: "relative threshold chooses upper frequency", freq: 0.247, extent: 10, want: 0.3},
		{name: "round up", freq: 0.29, extent: 10, want: 0.3},
		{name: "minimum one cycle", freq: 0.001, extent: 10, want: 0.1},
		{name: "zero frequency", freq: 0, extent: 10, want: 0},
		{name: "empty extent", freq: 0.25, extent: 0, want: 0.25},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stitchedTurbulenceFrequency(tt.freq, tt.extent)
			if math.Abs(got-tt.want) > 1e-12 {
				t.Fatalf("stitchedTurbulenceFrequency(%v, %d) = %.15g, want %.15g", tt.freq, tt.extent, got, tt.want)
			}
		})
	}
}

func TestTurbulenceNoiseRepeatsAtStitchedTilePeriod(t *testing.T) {
	const periodX, periodY = 13, 9
	permutation := turbulencePermutation(37)
	points := []struct{ x, y float64 }{
		{0.125, 0.75},
		{2.5, 4.25},
		{-3.75, -1.5},
		{12.875, 8.625},
	}
	for _, point := range points {
		want := turbulenceNoise(point.x, point.y, &permutation, periodX, periodY)
		for _, offset := range [][2]float64{
			{periodX, 0},
			{-periodX, 0},
			{0, periodY},
			{0, -periodY},
			{periodX, periodY},
			{-periodX, -periodY},
		} {
			got := turbulenceNoise(point.x+offset[0], point.y+offset[1], &permutation, periodX, periodY)
			if math.Abs(got-want) > 1e-12 {
				t.Fatalf("noise at (%v,%v) changed after tile offset (%v,%v): got %.15g, want %.15g",
					point.x, point.y, offset[0], offset[1], got, want)
			}
		}
	}
}

func TestStitchedTurbulenceFrequencyKeepsEveryOctavePeriodic(t *testing.T) {
	const extent = 37
	base := stitchedTurbulenceFrequency(0.117, extent)
	permutation := turbulencePermutation(91)
	frequency := base
	for octave := 0; octave < 6; octave++ {
		period := int(math.Round(frequency * extent))
		if period < 1 {
			t.Fatalf("octave %d has invalid period %d", octave, period)
		}
		x, y := 3.375*frequency, -2.125*frequency
		want := turbulenceNoise(x, y, &permutation, period, period)
		got := turbulenceNoise(x+float64(extent)*frequency, y, &permutation, period, period)
		if math.Abs(got-want) > 1e-12 {
			t.Fatalf("octave %d is not periodic: got %.15g, want %.15g (period %d)",
				octave, got, want, period)
		}
		frequency *= 2
	}
}

// Consolidated from filter_turbulence_subregion_composite_render_test.go
func TestSVGFilterTurbulencePublicRenderClipsNonOriginPrimitiveSubregion(t *testing.T) {
	const width, height = 13, 9
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="13" height="9" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feTurbulence x="3" y="2" width="7" height="5" type="fractalNoise" baseFrequency="0.173 0.119" numOctaves="4" seed="73"/>
		</filter></defs>
		<rect width="13" height="9" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: width, Height: height})
	if err != nil { t.Fatalf("Render: %v", err) }

	cfg := turbulenceConfig{frequencyX: 0.173, frequencyY: 0.119, octaves: 4, seed: 73, fractal: true, tile: image.Rect(3, 2, 10, 7)}
	reference := newTurbulenceReferenceTable(cfg.seed)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			actual := [4]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
			var want [4]uint8
			if x >= 3 && x < 10 && y >= 2 && y < 7 {
				want = renderTurbulenceReferencePixel(x, y, cfg, &reference)
			}
			if actual != want { t.Fatalf("pixel (%d,%d) = %v, want clipped independent reference %v", x, y, actual, want) }
		}
	}
}

func TestSVGFilterTurbulencePublicRenderNamedResultSurvivesDownstreamComposite(t *testing.T) {
	const width, height = 13, 9
	render := func(chain bool) []byte {
		t.Helper()
		primitive := `<feTurbulence result="noise" type="turbulence" baseFrequency="0.173 0.119" numOctaves="4" seed="73"/>`
		if chain { primitive += `<feComposite in="noise" in2="SourceGraphic" operator="arithmetic" k1="0" k2="1" k3="0" k4="0"/>` }
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="13" height="9" color-interpolation-filters="sRGB">`+primitive+`</filter></defs>
			<rect width="13" height="9" fill="white" filter="url(#f)"/>
		</svg>`)
		img, err := Render(source, Options{Width: width, Height: height})
		if err != nil { t.Fatalf("Render(chain=%v): %v", chain, err) }
		return append([]byte(nil), img.Pix...)
	}
	baseline, chained := render(false), render(true)
	if len(baseline) != len(chained) { t.Fatalf("pixel buffer lengths differ: %d != %d", len(baseline), len(chained)) }
	for i := range baseline {
		if baseline[i] != chained[i] { t.Fatalf("identity arithmetic composite changed turbulence output at byte %d: got %d, want %d", i, chained[i], baseline[i]) }
	}
}

// Consolidated from filter_turbulence_w3c_reference_test.go
// These helpers intentionally implement the W3C reference algorithm with
// direct Park-Miller multiplication, rather than reusing the production
// Schrage generator, table builder, or noise lookup.
type turbulenceReferenceTable struct {
	lattice [514]int
	gradients [4][514]turbulenceGradient
}

func turbulenceReferenceRandom(seed int64) int64 {
	return (16807 * seed) % 2147483647
}

func newTurbulenceReferenceTable(seed int64) turbulenceReferenceTable {
	const modulus int64 = 2147483647
	var table turbulenceReferenceTable
	if seed <= 0 {
		seed = -(seed % (modulus - 1)) + 1
	}
	if seed > modulus-1 {
		seed = modulus-1
	}
	for channel := 0; channel < 4; channel++ {
		for i := 0; i < 256; i++ {
			table.lattice[i] = i
			for {
				seed = turbulenceReferenceRandom(seed)
				gx := float64(seed%512-256) / 256
				seed = turbulenceReferenceRandom(seed)
				gy := float64(seed%512-256) / 256
				if gx == 0 && gy == 0 {
					continue
				}
				length := math.Sqrt(gx*gx + gy*gy)
				if length > 1 {
					continue
				}
				table.gradients[channel][i] = turbulenceGradient{x: gx / length, y: gy / length}
				break
			}
		}
	}
	for i := 255; i > 0; i-- {
		seed = turbulenceReferenceRandom(seed)
		j := int(seed % 256)
		table.lattice[i], table.lattice[j] = table.lattice[j], table.lattice[i]
	}
	for i := 0; i < 258; i++ {
		table.lattice[256+i] = table.lattice[i]
		for channel := 0; channel < 4; channel++ {
			table.gradients[channel][256+i] = table.gradients[channel][i]
		}
	}
	return table
}

func turbulenceReferenceNoise(x, y float64, table *turbulenceReferenceTable, channel int) float64 {
	tx, ty := x+4096, y+4096
	bx0, by0 := int(tx), int(ty)
	bx1, by1 := bx0+1, by0+1
	rx0, ry0 := tx-float64(bx0), ty-float64(by0)
	rx1, ry1 := rx0-1, ry0-1
	bx0 &= 255
	bx1 &= 255
	by0 &= 255
	by1 &= 255
	i, j := table.lattice[bx0], table.lattice[bx1]
	b00 := table.lattice[i+by0]
	b10 := table.lattice[j+by0]
	b01 := table.lattice[i+by1]
	b11 := table.lattice[j+by1]
	dot := func(index int, dx, dy float64) float64 {
		g := table.gradients[channel][index]
		return dx*g.x + dy*g.y
	}
	curve := func(v float64) float64 { return v*v*(3-2*v) }
	mix := func(v, a, b float64) float64 { return a+v*(b-a) }
	a := mix(curve(rx0), dot(b00, rx0, ry0), dot(b10, rx1, ry0))
	b := mix(curve(rx0), dot(b01, rx0, ry1), dot(b11, rx1, ry1))
	return mix(curve(ry0), a, b)
}

func TestTurbulenceImplementationMatchesIndependentW3CReference(t *testing.T) {
	for _, seed := range []int64{0, 1, 17, 29, 2147483646} {
		t.Run(strconv.FormatInt(seed, 10), func(t *testing.T) {
			want := newTurbulenceReferenceTable(seed)
			got := newTurbulenceNoiseTable(seed)
			for i := 0; i < 514; i++ {
				if got.lattice[i] != want.lattice[i] {
					t.Fatalf("seed %d lattice[%d] = %d, reference %d", seed, i, got.lattice[i], want.lattice[i])
				}
				for channel := 0; channel < 4; channel++ {
					g, w := got.gradients[channel][i], want.gradients[channel][i]
					if math.Abs(g.x-w.x) > 1e-14 || math.Abs(g.y-w.y) > 1e-14 {
						t.Fatalf("seed %d gradient[%d][%d] = (%0.17g,%0.17g), reference (%0.17g,%0.17g)", seed, channel, i, g.x, g.y, w.x, w.y)
					}
				}
			}
			for channel := 0; channel < 4; channel++ {
				for _, point := range [][2]float64{{0.25, 0.5}, {-3.75, 8.125}, {17.625, -11.375}, {255.75, 256.125}} {
					gotNoise := turbulenceNoise(point[0], point[1], &got, channel, nil)
					wantNoise := turbulenceReferenceNoise(point[0], point[1], &want, channel)
					if math.Abs(gotNoise-wantNoise) > 1e-13 {
						t.Fatalf("seed %d channel %d noise(%g,%g) = %.17g, reference %.17g", seed, channel, point[0], point[1], gotNoise, wantNoise)
					}
				}
			}
		})
	}
}


func turbulenceReferenceStitchedFrequency(frequency float64, extent int) float64 {
	if frequency == 0 || extent <= 0 {
		return frequency
	}
	low := math.Floor(float64(extent) * frequency) / float64(extent)
	high := math.Ceil(float64(extent) * frequency) / float64(extent)
	if frequency/low < high/frequency {
		return low
	}
	return high
}

func turbulenceReferenceNoiseStitched(x, y float64, table *turbulenceReferenceTable, channel int, stitch turbulenceStitchInfo) float64 {
	tx, ty := x+4096, y+4096
	bx0, by0 := int(tx), int(ty)
	bx1, by1 := bx0+1, by0+1
	rx0, ry0 := tx-float64(bx0), ty-float64(by0)
	rx1, ry1 := rx0-1, ry0-1
	if bx0 >= stitch.wrapX { bx0 -= stitch.width }
	if bx1 >= stitch.wrapX { bx1 -= stitch.width }
	if by0 >= stitch.wrapY { by0 -= stitch.height }
	if by1 >= stitch.wrapY { by1 -= stitch.height }
	bx0 &= 255
	bx1 &= 255
	by0 &= 255
	by1 &= 255
	i, j := table.lattice[bx0], table.lattice[bx1]
	b00 := table.lattice[i+by0]
	b10 := table.lattice[j+by0]
	b01 := table.lattice[i+by1]
	b11 := table.lattice[j+by1]
	dot := func(index int, dx, dy float64) float64 {
		g := table.gradients[channel][index]
		return dx*g.x + dy*g.y
	}
	curve := func(v float64) float64 { return v*v*(3-2*v) }
	mix := func(v, a, b float64) float64 { return a+v*(b-a) }
	a := mix(curve(rx0), dot(b00, rx0, ry0), dot(b10, rx1, ry0))
	b := mix(curve(rx0), dot(b01, rx0, ry1), dot(b11, rx1, ry1))
	return mix(curve(ry0), a, b)
}

func TestStitchedTurbulenceMatchesIndependentW3CReferenceAcrossOctaves(t *testing.T) {
	const tileX, tileY = 13, 9
	const tileWidth, tileHeight = 64, 48
	baseFrequencyX, baseFrequencyY := 0.117, 0.173
	baseFrequencyX = turbulenceReferenceStitchedFrequency(baseFrequencyX, tileWidth)
	baseFrequencyY = turbulenceReferenceStitchedFrequency(baseFrequencyY, tileHeight)
	if got := stitchedTurbulenceFrequency(0.117, tileWidth); math.Abs(got-baseFrequencyX) > 1e-14 {
		t.Fatalf("X stitched frequency = %.17g, reference %.17g", got, baseFrequencyX)
	}
	if got := stitchedTurbulenceFrequency(0.173, tileHeight); math.Abs(got-baseFrequencyY) > 1e-14 {
		t.Fatalf("Y stitched frequency = %.17g, reference %.17g", got, baseFrequencyY)
	}

	width := int(float64(tileWidth)*baseFrequencyX + 0.5)
	height := int(float64(tileHeight)*baseFrequencyY + 0.5)
	stitch := turbulenceStitchInfo{
		width: width,
		height: height,
		wrapX: int(float64(tileX)*baseFrequencyX + 4096 + float64(width)),
		wrapY: int(float64(tileY)*baseFrequencyY + 4096 + float64(height)),
	}
	production := stitch
	reference := stitch
	table := newTurbulenceNoiseTable(73)
	refTable := newTurbulenceReferenceTable(73)
	frequencyX, frequencyY := baseFrequencyX, baseFrequencyY
	for octave := 0; octave < 5; octave++ {
		for channel := 0; channel < 4; channel++ {
			for _, point := range [][2]float64{{13, 9}, {18.25, 21.5}, {43.75, 37.125}, {76, 57}} {
				x, y := point[0]*frequencyX, point[1]*frequencyY
				got := turbulenceNoise(x, y, &table, channel, &production)
				want := turbulenceReferenceNoiseStitched(x, y, &refTable, channel, reference)
				if math.Abs(got-want) > 1e-13 {
					t.Fatalf("octave %d channel %d point (%g,%g): production %.17g, W3C reference %.17g", octave, channel, point[0], point[1], got, want)
				}
			}
		}
		frequencyX *= 2
		frequencyY *= 2
		production.width *= 2
		production.height *= 2
		production.wrapX = 2*production.wrapX - 4096
		production.wrapY = 2*production.wrapY - 4096
		reference.width *= 2
		reference.height *= 2
		reference.wrapX = 2*reference.wrapX - 4096
		reference.wrapY = 2*reference.wrapY - 4096
	}
}
