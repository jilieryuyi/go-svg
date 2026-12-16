package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"strings"
	"testing"
)

// Source: filter_tile_2d_phase_test.go
func TestTileFilterSurfaceRepeatsTwoDimensionalPatternAcrossNegativeOrigin(t *testing.T) {
	src := image.NewRGBA(image.Rect(-3, 5, 2, 8))
	src.SetRGBA(-2, 5, color.RGBA{R: 40, A: 255})
	src.SetRGBA(0, 5, color.RGBA{B: 60, A: 255})
	src.SetRGBA(-1, 6, color.RGBA{G: 80, A: 255})

	dst := image.NewRGBA(image.Rect(-1, 4, 5, 8))
	tileFilterSurface(dst, src, src.Bounds())

	// The non-transparent source extent is 3x2, including its transparent
	// holes. The destination starts one pixel before the tile's Y origin.
	want := [][]color.RGBA{
		{
			{G: 80, A: 255}, {}, {},
			{G: 80, A: 255}, {}, {},
		},
		{
			{}, {B: 60, A: 255}, {R: 40, A: 255},
			{}, {B: 60, A: 255}, {R: 40, A: 255},
		},
		{
			{G: 80, A: 255}, {}, {G: 80, A: 255},
			{G: 80, A: 255}, {}, {G: 80, A: 255},
		},
		{
			{}, {B: 60, A: 255}, {R: 40, A: 255},
			{}, {B: 60, A: 255}, {R: 40, A: 255},
		},
	}

	for row, y := range want {
		for column, expected := range y {
			x := dst.Bounds().Min.X + column
			py := dst.Bounds().Min.Y + row
			if got := dst.RGBAAt(x, py); got != expected {
				t.Errorf("tiled pixel at (%d,%d) = %#v, want %#v", x, py, got, expected)
			}
		}
	}
}

// Source: filter_tile_builtin_and_unknown_input_render_test.go
func TestSVGTileBuiltInSourceGraphicInput(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="tile-source-graphic" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4">
				<feTile in="SourceGraphic"/>
			</filter>
		</defs>
		<rect x="1" y="1" width="3" height="2" fill="red" filter="url(#tile-source-graphic)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 1 && x < 4 && y >= 1 && y < 3
			if inside {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("SourceGraphic tile pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("SourceGraphic tile pixel outside source at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGTileBuiltInSourceAlphaInput(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="tile-source-alpha" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4">
				<feTile in="SourceAlpha"/>
			</filter>
		</defs>
		<rect x="1" y="1" width="3" height="2" fill="red" filter="url(#tile-source-alpha)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 1 && x < 4 && y >= 1 && y < 3
			if inside {
				if got.R > 15 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("SourceAlpha tile pixel (%d,%d) = %#v, want opaque black", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("SourceAlpha tile pixel outside source at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGTileUnknownNamedInputUsesDefaultInput(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inputAttr := ""
		if input != "" {
			inputAttr = ` in="` + input + `"`
		}
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs><filter id="tile-unknown-input" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4">
				<feFlood flood-color="red" result="known"/>
				<feTile` + inputAttr + `/>
			</filter></defs>
			<rect width="8" height="4" fill="white" filter="url(#tile-unknown-input)"/>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 8, Height: 4})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		return append([]byte(nil), img.Pix...)
	}
	if got, want := render("missing"), render(""); !bytes.Equal(got, want) {
		t.Fatal("unresolved named input must behave like omitted in and use the previous primitive result")
	}
}

// Source: filter_tile_clipped_source_region_test.go
func TestTileFilterSurfaceClipsPartiallyOutOfBoundsSourceRegion(t *testing.T) {
	src := image.NewRGBA(image.Rect(2, 3, 5, 5))
	for y := src.Bounds().Min.Y; y < src.Bounds().Max.Y; y++ {
		for x := src.Bounds().Min.X; x < src.Bounds().Max.X; x++ {
			src.SetRGBA(x, y, color.RGBA{R: uint8(x * 10), G: uint8(y * 10), A: 255})
		}
	}

	// The requested source region extends beyond the image on every side.
	// Only its intersection with src.Bounds() is available to feTile.
	sourceRegion := image.Rect(1, 2, 6, 6)
	dst := image.NewRGBA(image.Rect(0, 0, 7, 4))
	tileFilterSurface(dst, src, sourceRegion)

	clipped := sourceRegion.Intersect(src.Bounds())
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			sx := clipped.Min.X + ((x-clipped.Min.X)%clipped.Dx()+clipped.Dx())%clipped.Dx()
			sy := clipped.Min.Y + ((y-clipped.Min.Y)%clipped.Dy()+clipped.Dy())%clipped.Dy()
			want := src.RGBAAt(sx, sy)
			if got := dst.RGBAAt(x, y); got != want {
				t.Errorf("clipped tile pixel (%d,%d) = %#v, want source (%d,%d) %#v", x, y, got, sx, sy, want)
			}
		}
	}
}

func TestTileFilterSurfaceDoesNotReadOutsideClippedSourceBounds(t *testing.T) {
	src := image.NewRGBA(image.Rect(4, -2, 6, 0))
	src.SetRGBA(4, -2, color.RGBA{R: 255, A: 255})
	src.SetRGBA(5, -2, color.RGBA{G: 255, A: 255})
	src.SetRGBA(4, -1, color.RGBA{B: 255, A: 255})
	src.SetRGBA(5, -1, color.RGBA{R: 255, G: 255, A: 255})

	dst := image.NewRGBA(image.Rect(-3, -3, 3, 2))
	tileFilterSurface(dst, src, image.Rect(3, -3, 7, 1))

	clipped := image.Rect(4, -2, 6, 0)
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			sx := clipped.Min.X + ((x-clipped.Min.X)%clipped.Dx()+clipped.Dx())%clipped.Dx()
			sy := clipped.Min.Y + ((y-clipped.Min.Y)%clipped.Dy()+clipped.Dy())%clipped.Dy()
			if got, want := dst.RGBAAt(x, y), src.RGBAAt(sx, sy); got != want {
				t.Errorf("negative-origin clipped tile pixel (%d,%d) = %#v, want %#v", x, y, got, want)
			}
		}
	}
}

// Source: filter_tile_disjoint_partial_named_input_render_test.go
func TestSVGFilterTileNamedInputWhollyOutsideFilterRegionIsTransparent(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<filter id="tile-disjoint-input" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="20" y="1" width="2" height="2" result="offscreen"/>
				<feTile in="offscreen"/>
			</filter>
		</defs>
		<rect width="8" height="5" fill="white" filter="url(#tile-disjoint-input)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("pixel tiled from disjoint named input at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGFilterTileNamedInputPartiallyOutsideFilterRegionUsesClippedSubregion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="tile-partial-input" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="#e02010" x="-2" y="1" width="4" height="2" result="partial"/>
				<feTile in="partial"/>
			</filter>
		</defs>
		<rect width="8" height="4" fill="white" filter="url(#tile-partial-input)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if y >= 1 && y < 3 {
				if got.R < 220 || got.G > 40 || got.B > 30 || got.A < 240 {
					t.Errorf("pixel in clipped named-input tile at (%d,%d) = %#v, want opaque flood color", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside clipped named-input rows at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_tile_forward_reference_test.go
func TestFilterTileInputRegionUnresolvedNamedInputFallsBackToCurrent(t *testing.T) {
	filterRegion := image.Rect(0, 0, 20, 20)
	current := image.Rect(2, 3, 6, 8)
	got := filterTileInputRegion("future", current, filterRegion, map[string]image.Rectangle{})
	if got != current {
		t.Fatalf("unresolved feTile input region = %v, want CURRENT region %v", got, current)
	}
}

func TestFilterTileInputRegionDefinedEmptyNamedResultRemainsEmpty(t *testing.T) {
	current := image.Rect(2, 3, 6, 8)
	got := filterTileInputRegion("empty", current, image.Rect(0, 0, 20, 20), map[string]image.Rectangle{"empty": {}})
	if !got.Empty() {
		t.Fatalf("defined empty feTile input region = %v, want empty (no CURRENT fallback)", got)
	}
}

func TestSVGFilterTileForwardReferenceMatchesOmittedCurrentInput(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inAttr := ""
		if input != "" {
			inAttr = ` in="` + input + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
			<defs><filter id="tile-forward" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="blue" x="2" y="1" width="3" height="2"/>
				<feTile` + inAttr + ` result="tiled"/>
				<feOffset in="tiled" dx="0" dy="0" result="preserved"/>
				<feFlood flood-color="green" result="defined-later"/>
				<feOffset in="preserved" dx="0" dy="0"/>
			</filter></defs>
			<rect width="12" height="6" fill="white" filter="url(#tile-forward)"/>
		</svg>`
		img, err := Render([]byte(svg), Options{Width: 12, Height: 6})
		if err != nil {
			t.Fatalf("Render(feTile input %q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	forward := render("defined-later")
	omitted := render("")
	if !bytes.Equal(forward, omitted) {
		t.Fatal("forward feTile input did not match omitted input: expected CURRENT fallback for pixels and tile source region")
	}
}

// Source: filter_tile_fractional_named_input_render_test.go
func TestSVGFilterTileUsesRasterizedFractionalNamedInputBounds(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
		<defs>
			<filter id="tile-fractional-input" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1.25" y="1.25" width="0.5" height="1.5" result="left"/>
				<feFlood flood-color="blue" x="3.25" y="1.25" width="0.5" height="1.5" result="right"/>
				<feMerge result="fractional-pattern"><feMergeNode in="left"/><feMergeNode in="right"/></feMerge>
				<feTile in="fractional-pattern"/>
			</filter>
		</defs>
		<rect width="9" height="4" fill="white" filter="url(#tile-fractional-input)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 9, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			phase := ((x-1)%3 + 3) % 3
			switch phase {
			case 0:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("fractional tile red cell at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case 2:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("fractional tile blue cell at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("fractional tile transparent gap at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_tile_input_region_test.go
func TestFilterTileInputRegionSelection(t *testing.T) {
	current := image.Rect(2, 2, 4, 4)
	filter := image.Rect(0, 0, 12, 10)
	named := image.Rect(3, 1, 7, 5)
	results := map[string]image.Rectangle{"named": named}

	tests := []struct {
		name string
		input string
		want image.Rectangle
	}{
		{name: "omitted input uses current result", input: "", want: current},
		{name: "whitespace input uses current result", input: "  ", want: current},
		{name: "SourceGraphic uses filter region", input: "SourceGraphic", want: filter},
		{name: "SourceAlpha uses filter region", input: "SourceAlpha", want: filter},
		{name: "BackgroundImage uses filter region", input: "BackgroundImage", want: filter},
		{name: "BackgroundAlpha uses filter region", input: "BackgroundAlpha", want: filter},
		{name: "FillPaint uses filter region", input: "FillPaint", want: filter},
		{name: "StrokePaint uses filter region", input: "StrokePaint", want: filter},
		{name: "named result preserves primitive subregion", input: "named", want: named},
		{name: "named result trims input name", input: " named ", want: named},
		{name: "unresolved name falls back to current region", input: "missing", want: current},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterTileInputRegion(tt.input, current, filter, results); got != tt.want {
				t.Fatalf("filterTileInputRegion(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}


func TestFilterTileRepeatsOnlyItsResolvedInputRegion(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 5, 2))
	src.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})
	src.SetRGBA(2, 0, color.RGBA{G: 255, A: 255})
	src.SetRGBA(1, 1, color.RGBA{B: 255, A: 255})
	src.SetRGBA(2, 1, color.RGBA{R: 255, G: 255, A: 255})
	src.SetRGBA(0, 0, color.RGBA{A: 255})
	src.SetRGBA(4, 1, color.RGBA{A: 255})

	dst := image.NewRGBA(image.Rect(0, 0, 7, 4))
	tileFilterSurface(dst, src, image.Rect(1, 0, 3, 2))
	for y := 0; y < 4; y++ {
		for x := 0; x < 7; x++ {
			want := src.RGBAAt(1+x%2, y%2)
			if got := dst.RGBAAt(x, y); got != want {
				t.Fatalf("tile pixel (%d,%d) = %#v, want %#v", x, y, got, want)
			}
		}
	}
}

func TestFilterTileEmptyInputRegionClearsDestination(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 2))
	dst := image.NewRGBA(image.Rect(0, 0, 4, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			dst.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	tileFilterSurface(dst, src, image.Rectangle{})
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			if got := dst.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("empty tile pixel (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_tile_named_result_subregion_render_test.go
// feTile repeats the exact subregion belonging to its named input result,
// rather than using the full filter region or the latest unrelated result.
func TestSVGFilterTileUsesNamedResultSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="tile-named-region" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="1" height="1" result="tile-source"/>
				<feFlood flood-color="green" x="2" y="1" width="1" height="1" result="other"/>
				<feTile in="tile-source"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#tile-named-region)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
				t.Errorf("tiled pixel (%d,%d) = %#v, want repeated opaque red", x, y, got)
			}
		}
	}
}

// Source: filter_tile_output_region_render_test.go
func TestSVGTileExplicitEmptyOutputRegionStaysTransparent(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<filter id="tile-empty-output" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="tile-source"/>
				<feTile in="tile-source" x="3" y="1" width="0" height="2"/>
			</filter>
		</defs>
		<rect width="8" height="5" fill="white" filter="url(#tile-empty-output)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("pixel from empty feTile output region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGTilePartialOutputRegionKeepsInputTilePhase(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<filter id="tile-partial-output" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="1" height="2" result="left"/>
				<feFlood flood-color="blue" x="3" y="1" width="1" height="2" result="right"/>
				<feMerge result="pattern"><feMergeNode in="left"/><feMergeNode in="right"/></feMerge>
				<feTile in="pattern" x="5"/>
			</filter>
		</defs>
		<rect width="10" height="4" fill="white" filter="url(#tile-partial-output)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if x < 5 {
				if got.A != 0 {
					t.Errorf("pixel outside partial feTile output region at (%d,%d) = %#v, want transparent", x, y, got)
				}
				continue
			}
			phase := ((x-1)%4 + 4) % 4
			switch phase {
			case 0:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("partial tile red cell at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case 2:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("partial tile blue cell at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("partial tile transparent gap at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// Source: filter_tile_phase_test.go
func TestTileFilterSurfacePreservesTransparentGapsAndPhase(t *testing.T) {
	sourceBounds := image.Rect(-2, 3, 4, 5)
	src := image.NewRGBA(sourceBounds)
	src.SetRGBA(-1, 3, color.RGBA{R: 10, A: 255})
	src.SetRGBA(1, 3, color.RGBA{B: 30, A: 255})

	dst := image.NewRGBA(image.Rect(0, 0, 7, 2))
	tileFilterSurface(dst, src, src.Bounds())

	want := []color.RGBA{
		{},                         // x=0 maps to the transparent middle cell
		{B: 30, A: 255},            // x=1 maps to source x=1
		{R: 10, A: 255},            // x=2 wraps to source x=-1
		{},                         // the transparent gap repeats
		{B: 30, A: 255},
		{R: 10, A: 255},
		{},
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x, expected := range want {
			if got := dst.RGBAAt(x, y); got != expected {
				t.Errorf("tiled pixel at (%d,%d) = %#v, want %#v", x, y, got, expected)
			}
		}
	}
}

func TestTileFilterSurfaceClearsDestinationForTransparentInput(t *testing.T) {
	src := image.NewRGBA(image.Rect(-1, 2, 2, 4))
	dst := image.NewRGBA(image.Rect(3, -2, 6, 0))
	for i := range dst.Pix {
		dst.Pix[i] = 0xff
	}

	tileFilterSurface(dst, src, src.Bounds())

	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("transparent tile output at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_tile_surface_bounds_test.go
func TestTileFilterSurfaceUsesSourceRegionOriginForNegativeDestinationCoordinates(t *testing.T) {
	src := image.NewRGBA(image.Rect(10, 20, 13, 22))
	for y := src.Bounds().Min.Y; y < src.Bounds().Max.Y; y++ {
		for x := src.Bounds().Min.X; x < src.Bounds().Max.X; x++ {
			src.SetRGBA(x, y, color.RGBA{R: uint8(x), G: uint8(y), A: 255})
		}
	}

	dst := image.NewRGBA(image.Rect(-1, 19, 5, 23))
	tileFilterSurface(dst, src, src.Bounds())

	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			sourceX := 10 + ((x-10)%3+3)%3
			sourceY := 20 + ((y-20)%2+2)%2
			want := color.RGBA{R: uint8(sourceX), G: uint8(sourceY), A: 255}
			if got := dst.RGBAAt(x, y); got != want {
				t.Errorf("tiled pixel (%d,%d) = %#v, want source (%d,%d) value %#v", x, y, got, sourceX, sourceY, want)
			}
		}
	}
}

func TestTileFilterSurfaceClearsDestinationWhenSourceRegionIsEmpty(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	dst := image.NewRGBA(image.Rect(-2, 3, 2, 5))
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			dst.SetRGBA(x, y, color.RGBA{R: 255, G: 10, A: 255})
		}
	}

	tileFilterSurface(dst, src, image.Rect(4, 4, 6, 6))
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("destination pixel (%d,%d) after empty tile = %#v, want transparent", x, y, got)
			}
		}
	}
}

// Source: filter_tile_transparent_named_result_render_test.go
func TestSVGFilterTileUsesTransparentNamedResultDeclaredSubregion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<filter id="tile-transparent-gaps" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="1" height="2" result="left"/>
				<feFlood flood-color="blue" x="4" y="1" width="1" height="2" result="right"/>
				<feMerge result="pattern"><feMergeNode in="left"/><feMergeNode in="right"/></feMerge>
				<feTile in="pattern"/>
			</filter>
		</defs>
		<rect width="10" height="4" fill="white" filter="url(#tile-transparent-gaps)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			phase := ((x-1)%5 + 5) % 5
			switch phase {
			case 0:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("tile red cell at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case 3:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("tile blue cell at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("transparent tile gap at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// --- Consolidated from background_alpha_tile_input_region_test.go ---
func TestBackgroundAlphaFeTileUsesFullFilterRegionAfterNarrowIntermediate(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="tile-background-alpha" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="4">
				<feFlood flood-color="lime" x="0" y="0" width="2" height="2"
					result="narrow-intermediate"/>
				<feTile in="BackgroundAlpha" x="0" y="0" width="8" height="4"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="1" y="1" width="1" height="1" fill="lime"/>
			<rect x="0" y="0" width="8" height="4" fill="blue"
				filter="url(#tile-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha feTile fixture: %v", err)
	}

	// BackgroundAlpha is also a built-in filter input. Its tile source must
	// retain the complete filter region, not the preceding 2x2 CURRENT result.
	if got, want := dst.RGBAAt(1, 1), (color.RGBA{A: 255}); got != want {
		t.Fatalf("original backdrop alpha mark = %#v, want %#v", got, want)
	}
	for _, point := range [][2]int{{3, 1}, {5, 1}, {1, 3}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("BackgroundAlpha feTile pixel (%d,%d) = %#v, want transparent; source region must not inherit the narrow prior primitive", point[0], point[1], got)
		}
	}
}

// --- Consolidated from background_image_tile_input_region_test.go ---
func TestBackgroundImageFeTileUsesFullFilterRegionAfterNarrowIntermediate(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="tile-background" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="4">
				<feFlood flood-color="lime" x="0" y="0" width="2" height="2"
					result="narrow-intermediate"/>
				<feTile in="BackgroundImage" x="0" y="0" width="8" height="4"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="1" y="1" width="1" height="1" fill="lime"/>
			<rect x="0" y="0" width="8" height="4" fill="blue"
				filter="url(#tile-background)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundImage feTile fixture: %v", err)
	}

	// The preceding feFlood narrows CURRENT to 2x2. BackgroundImage is a
	// built-in filter input, however, so feTile must use the complete 8x4
	// filter region as its source tile rather than repeating that intermediate.
	if got, want := dst.RGBAAt(1, 1), (color.RGBA{G: 255, A: 255}); got != want {
		t.Fatalf("original backdrop mark = %#v, want %#v", got, want)
	}
	for _, point := range [][2]int{{3, 1}, {5, 1}, {1, 3}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("BackgroundImage feTile pixel (%d,%d) = %#v, want transparent; source region must not inherit the narrow prior primitive", point[0], point[1], got)
		}
	}
}

// --- Consolidated from background_feimage_contextual_pattern_fetile_dual_inputs_test.go ---
func TestFeImageNestedPatternFeTileReadsBothBackgroundInputsInPrivateScope(t *testing.T) {
	render := func(t *testing.T, readBackground bool) *image.RGBA {
		t.Helper()
		nestedFilter, nestedFilterRef := "", ""
		if readBackground {
			nestedFilter = `<filter id="nested-pattern-tiled-background">
				<feTile in="BackgroundImage" result="tiled-backdrop"/>
				<feBlend in="SourceGraphic" in2="tiled-backdrop" mode="multiply"
					result="image-combined"/>
				<feComposite in="image-combined" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			nestedFilterRef = `filter="url(#nested-pattern-tiled-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs>
				<pattern id="feimage-tiled-context-pattern" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" x="0" y="0" width="2" height="2">
					<rect x="0" y="0" width="0.25" height="1" fill="red" opacity="0.5"/>
				</pattern>
				` + nestedFilter + `
				<svg id="feimage-tiled-context-target" x="0" y="0" width="4" height="4"
					viewBox="0 0 4 4" overflow="hidden" enable-background="new">
					<rect x="0" y="0" width="4" height="4"
						fill="url(#feimage-tiled-context-pattern)"/>
					<rect x="0" y="0" width="4" height="4" fill="blue" ` + nestedFilterRef + `/>
				</svg>
				<filter id="nested-tiled-context-image" filterUnits="userSpaceOnUse"
					x="0" y="0" width="8" height="8">
					<feImage href="#feimage-tiled-context-target" x="0" y="0" width="8" height="8"/>
				</filter>
			</defs>
			<rect x="0" y="0" width="8" height="8" fill="blue"
				filter="url(#nested-tiled-context-image)"/>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feImage nested Pattern feTile/background fixture (readBackground=%t): %v", readBackground, err)
		}
		return dst
	}

	withBackgroundReads := render(t, true)
	withoutBackgroundReads := render(t, false)
	changedMarks, unchangedGaps := 0, 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, plain := withBackgroundReads.RGBAAt(x, y), withoutBackgroundReads.RGBAAt(x, y)
			if x%4 < 2 {
				if got == plain {
					t.Errorf("nested feImage Pattern mark at (%d,%d) did not reflect tiled dual-background Filter: %#v", x, y, got)
				} else {
					changedMarks++
				}
			} else if got != plain {
				t.Errorf("nested feImage Pattern gap at (%d,%d) changed under tiled dual-background Filter: %#v -> %#v", x, y, plain, got)
			} else {
				unchangedGaps++
			}
		}
	}
	if changedMarks == 0 {
		t.Fatal("nested feImage Pattern Filter using feTile and both background inputs changed no Pattern marks")
	}
	if unchangedGaps == 0 {
		t.Fatal("fixture did not exercise transparent nested Pattern gaps")
	}
}

// --- Consolidated from background_pattern_fetile_dual_input_generation_refresh_test.go ---
func TestPatternContentFeTileRefreshesBothBackgroundInputsAfterBackdropChanges(t *testing.T) {
	render := func(t *testing.T, mutateBackdrop bool) *image.RGBA {
		t.Helper()
		mutation := ""
		if mutateBackdrop {
			mutation = `<rect width="2" height="2" fill="white"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="pattern-background-tile">
					<feTile in="BackgroundImage" result="tiled-image"/>
					<feComposite in="SourceGraphic" in2="tiled-image" operator="in"
						result="image-gated"/>
					<feComposite in="image-gated" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<pattern id="tile-filtered-pattern" patternUnits="userSpaceOnUse"
					x="0" y="0" width="2" height="2">
					<rect width="2" height="2" fill="blue"
						filter="url(#pattern-background-tile)"/>
				</pattern>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="url(#tile-filtered-pattern)"/>
				` + mutation + `
				<rect width="2" height="2" fill="url(#tile-filtered-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render Pattern feTile BackgroundImage/BackgroundAlpha refresh fixture (mutation=%t): %v", mutateBackdrop, err)
		}
		return dst
	}

	withoutMutation := render(t, false)
	withMutation := render(t, true)
	before, after := withoutMutation.RGBAAt(0, 0), withMutation.RGBAAt(0, 0)
	if before == after {
		t.Fatalf("Pattern-content feTile Filter reused identical output after backdrop generation changed: %#v", after)
	}
	if after.B < 240 || after.A < 240 {
		t.Fatalf("Pattern-content feTile Filter after opaque backdrop = %#v, want opaque blue output", after)
	}
}
