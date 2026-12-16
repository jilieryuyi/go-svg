package svg2image

import (
	"image/color"
	"testing"
)

func TestUseSymbolGeometrySizeDefaultsAndUseOverrides(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="sized" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="red"/>
			</symbol>
		</defs>
		<use href="#sized" x="1" y="1"/>
		<use href="#sized" x="7" y="1" width="6" height="4"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(symbol geometry defaults and use overrides): %v", err)
	}

	assertRed := func(x, y int) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("pixel (%d,%d) = %#v, want opaque red", x, y, got)
		}
	}
	assertClear := func(x, y int) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel (%d,%d) = %#v, want transparent", x, y, got)
		}
	}

	// Without dimensions on <use>, the symbol's own geometry dimensions apply.
	for _, p := range [][2]int{{1, 1}, {4, 2}} {
		assertRed(p[0], p[1])
	}
	for _, p := range [][2]int{{5, 1}, {1, 3}, {6, 2}} {
		assertClear(p[0], p[1])
	}

	// Explicit dimensions on <use> override the symbol's 4×2 defaults.
	for _, p := range [][2]int{{7, 1}, {12, 4}} {
		assertRed(p[0], p[1])
	}
	for _, p := range [][2]int{{13, 1}, {7, 5}, {6, 2}} {
		assertClear(p[0], p[1])
	}
}

func TestUseSymbolGeometrySingleAxisOverridesPreserveOtherSymbolDimension(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="8" viewBox="0 0 18 8">
		<defs>
			<symbol id="sized" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="blue"/>
			</symbol>
		</defs>
		<use href="#sized" x="1" y="1" width="6"/>
		<use href="#sized" x="10" y="1" height="4"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 18, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(single-axis symbol size overrides): %v", err)
	}

	assertBlue := func(x, y int) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
			t.Errorf("pixel (%d,%d) = %#v, want opaque blue", x, y, got)
		}
	}
	assertClear := func(x, y int) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel (%d,%d) = %#v, want transparent", x, y, got)
		}
	}

	// Width-only override: 6×2. Height-only override: 4×4.
	for _, p := range [][2]int{{1, 1}, {6, 2}, {10, 1}, {13, 4}} {
		assertBlue(p[0], p[1])
	}
	for _, p := range [][2]int{{7, 1}, {1, 3}, {14, 1}, {10, 5}, {9, 2}} {
		assertClear(p[0], p[1])
	}
}

func TestUseSymbolPercentageGeometryDefaultsResolveAgainstContainingViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="percent" width="50%" height="50%" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="green"/>
			</symbol>
		</defs>
		<use href="#percent" x="2" y="1"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(percentage symbol geometry defaults): %v", err)
	}
	for _, p := range [][2]int{{2, 1}, {9, 4}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.G < 100 || got.R > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("percentage-sized symbol pixel %v = %#v, want opaque green", p, got)
		}
	}
	for _, p := range [][2]int{{1, 1}, {10, 4}, {2, 5}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside 50%% symbol viewport", p, got)
		}
	}
}

func TestUseSymbolZeroWidthOrHeightDisablesInstanceRendering(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="8" viewBox="0 0 18 8">
		<defs>
			<symbol id="sized" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="purple"/>
			</symbol>
		</defs>
		<use href="#sized" x="1" y="1" width="0"/>
		<use href="#sized" x="8" y="1" height="0"/>
		<use href="#sized" x="13" y="1"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 18, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(zero-sized symbol use instances): %v", err)
	}
	for _, p := range [][2]int{{1, 1}, {4, 2}, {8, 1}, {11, 2}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("zero-sized use pixel %v = %#v, want transparent", p, got)
		}
	}
	for _, p := range [][2]int{{13, 1}, {16, 2}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.R < 100 || got.B < 100 || got.A < 240 {
			t.Errorf("default-sized symbol pixel %v = %#v, want opaque purple", p, got)
		}
	}
}

func TestUseSymbolNegativeDimensionsAreIgnoredAndSymbolDefaultsRemain(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="sized" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="orange"/>
			</symbol>
		</defs>
		<use href="#sized" x="1" y="1" width="-3"/>
		<use href="#sized" x="8" y="1" height="-3"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(negative symbol use dimensions): %v", err)
	}
	for _, p := range [][2]int{{1, 1}, {4, 2}, {8, 1}, {11, 2}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.R < 200 || got.G < 70 || got.B > 30 || got.A < 240 {
			t.Errorf("negative override fallback pixel %v = %#v, want opaque orange from symbol defaults", p, got)
		}
	}
	for _, p := range [][2]int{{5, 1}, {1, 3}, {12, 1}, {8, 3}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside default symbol viewport", p, got)
		}
	}
}

func TestUseSymbolPercentageOverridesResolveOnceAndNegativePercentagesAreIgnored(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="sized" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="cyan"/>
			</symbol>
		</defs>
		<use href="#sized" x="1" y="1" width="50%" height="50%"/>
		<use href="#sized" x="10" y="1" width="-50%" height="-50%"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(percentage symbol use overrides): %v", err)
	}
	for _, p := range [][2]int{{1, 1}, {8, 4}, {10, 1}, {13, 2}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.G < 200 || got.B < 200 || got.R > 30 || got.A < 240 {
			t.Errorf("percentage symbol instance pixel %v = %#v, want opaque cyan", p, got)
		}
	}
	for _, p := range [][2]int{{9, 1}, {1, 5}, {14, 1}, {10, 3}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside resolved symbol viewport", p, got)
		}
	}
}

func TestUseSymbolPercentageXAndYResolveAgainstContainingViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="positioned" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="magenta"/>
			</symbol>
		</defs>
		<use href="#positioned" x="25%" y="25%"/>
		<use href="#positioned" x="50%" y="50%"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(percentage use x/y): %v", err)
	}
	for _, p := range [][2]int{{4, 2}, {7, 3}, {8, 4}, {11, 5}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.R < 200 || got.B < 200 || got.G > 30 || got.A < 240 {
			t.Errorf("percentage-positioned symbol pixel %v = %#v, want opaque magenta", p, got)
		}
	}
	for _, p := range [][2]int{{3, 2}, {8, 3}, {12, 4}, {4, 5}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside percentage-positioned instances", p, got)
		}
	}
}

func TestUsePercentagePositionUsesNearestNestedSVGViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="nested-position" width="8" height="4" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="lime"/>
			</symbol>
		</defs>
		<svg x="0" y="0" width="8" height="4" viewBox="0 0 16 8" preserveAspectRatio="none">
			<use href="#nested-position" x="50%" y="50%"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(use percentage position in nested viewBox): %v", err)
	}
	for _, p := range [][2]int{{4, 2}, {5, 2}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.G < 200 || got.R > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("nested viewport percentage use pixel %v = %#v, want opaque lime", p, got)
		}
	}
	for _, p := range [][2]int{{3, 2}, {6, 2}, {4, 3}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside nested percentage-positioned symbol", p, got)
		}
	}
}

func TestUsePercentagePositionWithNonZeroNestedViewBoxOrigin(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="offset-viewbox" width="8" height="4" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="yellow"/>
			</symbol>
		</defs>
		<svg x="0" y="0" width="8" height="4" viewBox="10 20 16 8" preserveAspectRatio="none">
			<use href="#offset-viewbox" x="75%" y="275%"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(use percentage position with non-zero viewBox origin): %v", err)
	}
	for _, p := range [][2]int{{1, 1}, {3, 1}, {1, 2}, {4, 2}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.R < 200 || got.G < 200 || got.B > 30 || got.A < 240 {
			t.Errorf("non-zero viewBox percentage use pixel %v = %#v, want opaque yellow", p, got)
		}
	}
	for _, p := range [][2]int{{0, 1}, {5, 1}, {1, 0}, {1, 3}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside non-zero viewBox positioned symbol", p, got)
		}
	}
}

func TestUsePercentagePositionComposesWithNestedSVGTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<symbol id="transformed-position" width="8" height="4" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="red"/>
			</symbol>
		</defs>
		<g transform="translate(1 0)">
			<svg x="0" y="0" width="8" height="4" viewBox="10 20 16 8" preserveAspectRatio="none" transform="translate(2 1)">
				<use href="#transformed-position" x="75%" y="275%"/>
			</svg>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(transformed nested SVG percentage use): %v", err)
	}
	for _, p := range [][2]int{{4, 3}, {6, 3}, {4, 4}, {7, 4}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("transformed percentage use pixel %v = %#v, want opaque red", p, got)
		}
	}
	for _, p := range [][2]int{{3, 3}, {8, 3}, {4, 2}, {4, 5}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside transformed symbol instance", p, got)
		}
	}
}

func TestUsePercentagePositionComposesWithRotateAndSkewTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="0 0 20 10">
		<defs>
			<symbol id="transformed" width="4" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="blue"/>
			</symbol>
		</defs>
		<g transform="translate(12 -4) rotate(90)">
			<use href="#transformed" x="40%" y="20%"/>
		</g>
		<g transform="translate(1 0) skewX(10)">
			<use href="#transformed" x="60%" y="20%"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 20, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(use percentage position with rotate/skew): %v", err)
	}
	for _, p := range [][2]int{{8, 4}, {9, 5}, {13, 2}, {15, 3}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
			t.Errorf("rotated/skewed percentage use pixel %v = %#v, want opaque blue", p, got)
		}
	}
	for _, p := range [][2]int{{7, 4}, {10, 6}, {12, 2}, {17, 3}} {
		got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside transformed instances", p, got)
		}
	}
}

func TestNestedSVGViewportClipsOverflowByDefaultAndHonorsVisible(t *testing.T) {
	render := func(overflow string) *image.RGBA {
		t.Helper()
		overflowAttr := ""
		if overflow != "" {
			overflowAttr = ` overflow="` + overflow + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8" viewBox="0 0 10 8">
			<svg x="2" y="2" width="4" height="3" viewBox="0 0 4 3" preserveAspectRatio="none"` + overflowAttr + `>
				<rect x="-1" y="0" width="6" height="3" fill="green"/>
			</svg>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 10, 8
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(nested SVG overflow=%q): %v", overflow, err)
		}
		return img
	}
	isGreen := func(img *image.RGBA, x, y int) bool {
		p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return p.G > 80 && p.G > p.R*2 && p.G > p.B*2 && p.A > 240
	}
	clipped := render("")
	for _, p := range [][2]int{{2, 3}, {5, 3}, {3, 2}, {3, 4}} {
		if !isGreen(clipped, p[0], p[1]) {
			t.Errorf("default overflow pixel %v should be inside nested viewport", p)
		}
	}
	for _, p := range [][2]int{{1, 3}, {6, 3}, {3, 1}, {3, 5}} {
		if isGreen(clipped, p[0], p[1]) {
			t.Errorf("default overflow pixel %v should be clipped by nested viewport", p)
		}
	}
	visible := render("visible")
	for _, p := range [][2]int{{1, 3}, {6, 3}, {3, 1}, {3, 5}} {
		if !isGreen(visible, p[0], p[1]) {
			t.Errorf("overflow=visible pixel %v should remain visible outside nested viewport", p)
		}
	}
}

func TestUseWidthAndHeightDoNotResizeReferencedGraphicsElement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<rect id="ordinary-rect" x="1" y="1" width="2" height="2" fill="orange"/>
		</defs>
		<use href="#ordinary-rect" x="5" y="2" width="6" height="4"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(use width/height on ordinary graphics element): %v", err)
	}
	isOrange := func(x, y int) bool {
		p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return p.R > 200 && p.G > 80 && p.G < 210 && p.B < 40 && p.A > 240
	}
	for _, p := range [][2]int{{6, 3}, {7, 3}, {6, 4}, {7, 4}} {
		if !isOrange(p[0], p[1]) {
			t.Errorf("pixel %v should contain the unscaled referenced rectangle", p)
		}
	}
	for _, p := range [][2]int{{5, 3}, {8, 3}, {9, 3}, {6, 2}, {6, 5}, {10, 5}} {
		if isOrange(p[0], p[1]) {
			t.Errorf("pixel %v should remain outside the native-size use instance", p)
		}
	}
}

func TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10" viewBox="0 0 16 10">
		<defs>
			<symbol id="nested-symbol" width="2" height="2" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="lime"/>
			</symbol>
			<use id="inner-use" href="#nested-symbol" x="1" y="1" width="3" height="2"/>
		</defs>
		<use href="#inner-use" x="5" y="2" width="8" height="6"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested use with symbol viewport): %v", err)
	}
	isLime := func(x, y int) bool {
		p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return p.G > 220 && p.R > 220 && p.B < 40 && p.A > 240
	}
	for _, p := range [][2]int{{6, 3}, {8, 3}, {6, 4}, {8, 4}} {
		if !isLime(p[0], p[1]) {
			t.Errorf("pixel %v should be inside the inner symbol's 3×2 viewport", p)
		}
	}
	for _, p := range [][2]int{{5, 3}, {9, 3}, {6, 2}, {6, 5}, {12, 5}} {
		if isLime(p[0], p[1]) {
			t.Errorf("pixel %v should be outside the nested use instance", p)
		}
	}
}

func TestNestedUsePercentagePositionAndSymbolSizeUseContainingViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12" viewBox="0 0 20 12">
		<defs>
			<symbol id="percentage-symbol" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="blue"/>
			</symbol>
			<use id="percentage-inner" href="#percentage-symbol" x="20%" y="20%" width="40%" height="40%"/>
		</defs>
		<use href="#percentage-inner" x="10%" y="10%" width="80%" height="80%"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 20, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested use percentage position and symbol size): %v", err)
	}
	isBlue := func(x, y int) bool {
		p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return p.B > 220 && p.R < 40 && p.G < 40 && p.A > 240
	}
	for _, p := range [][2]int{{6, 3}, {13, 3}, {6, 6}, {13, 6}} {
		if !isBlue(p[0], p[1]) {
			t.Errorf("pixel %v should be inside the 8×4 symbol viewport at (6,3)", p)
		}
	}
	for _, p := range [][2]int{{5, 3}, {14, 3}, {6, 2}, {6, 7}, {16, 8}} {
		if isBlue(p[0], p[1]) {
			t.Errorf("pixel %v should be outside the percentage-sized symbol instance", p)
		}
	}
}

func TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10" viewBox="0 0 16 10">
		<defs>
			<symbol id="transform-symbol" viewBox="0 0 2 1" preserveAspectRatio="none">
				<rect width="2" height="1" fill="red"/>
			</symbol>
			<use id="transformed-inner" href="#transform-symbol" x="1" y="1" transform="rotate(90)"/>
		</defs>
		<use href="#transformed-inner" x="8" y="2" transform="translate(1 0)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(nested use transform composition): %v", err)
	}
	isRed := func(x, y int) bool {
		p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return p.R > 220 && p.G < 40 && p.B < 40 && p.A > 240
	}
	for _, p := range [][2]int{{7, 3}, {7, 4}, {8, 3}, {8, 4}} {
		if !isRed(p[0], p[1]) {
			t.Errorf("pixel %v should be inside the composed transformed symbol instance", p)
		}
	}
	for _, p := range [][2]int{{6, 3}, {9, 3}, {7, 2}, {7, 5}, {10, 4}} {
		if isRed(p[0], p[1]) {
			t.Errorf("pixel %v should be outside the composed transformed symbol instance", p)
		}
	}
}
