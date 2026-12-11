package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func renderPatternFixture(t *testing.T, patternAttrs string) *image.RGBA {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" `+patternAttrs+`>
			<rect x="0" y="0" width="2" height="4" fill="#ff0000"/>
		</pattern></defs>
		<rect width="16" height="8" fill="url(#p)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	return img
}

func TestRenderUserSpacePatternRepeatsTile(t *testing.T) {
	img := renderPatternFixture(t, "")
	red := img.RGBAAt(0, 2)
	gap := img.RGBAAt(3, 2)
	next := img.RGBAAt(4, 2)
	if red.R < 240 || red.A < 240 { t.Fatalf("first tile content missing: %#v", red) }
	if gap.A != 0 { t.Fatalf("transparent half of tile should remain transparent: %#v", gap) }
	if next.R < 240 || next.A < 240 { t.Fatalf("pattern did not repeat: %#v", next) }
}

func TestPatternTransformMovesTile(t *testing.T) {
	img := renderPatternFixture(t, `patternTransform="translate(2 0)"`)
	if got := img.RGBAAt(0, 2); got.A != 0 { t.Fatalf("translated tile should leave initial gap: %#v", got) }
	if got := img.RGBAAt(2, 2); got.R < 240 || got.A < 240 { t.Fatalf("translated tile content missing: %#v", got) }
}

func TestPatternFillOpacityAppliesToTile(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="red"/></pattern></defs>
		<rect width="8" height="8" fill="url(#p)" fill-opacity="0.5"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:8})
	if err != nil { t.Fatal(err) }
	got := color.NRGBAModel.Convert(img.At(2,2)).(color.NRGBA)
	if got.A < 120 || got.A > 136 { t.Fatalf("fill opacity not applied to pattern: %#v", got) }
}

func TestUnsupportedPatternUnitsDoNotPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs><pattern id="p" width="1" height="1"><rect width="1" height="1" fill="red"/></pattern></defs>
		<rect width="8" height="8" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:8})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(4,4); got.A != 0 { t.Fatalf("unsupported default objectBoundingBox pattern must not be misinterpreted: %#v", got) }
}

func TestPatternPaintCanBeUsedForStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="2" height="4" fill="blue"/></pattern></defs>
		<path d="M1 4H15" fill="none" stroke="url(#p)" stroke-width="4"/>
	</svg>`)
	img, err := Render(src, Options{Width:16, Height:8})
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(1,4); got.B < 200 || got.A < 200 { t.Fatalf("pattern stroke was not painted: %#v", got) }
}

func TestPatternPaintComposesWithGradientInTile(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<linearGradient id="g" x1="0" y1="0" x2="1" y2="0"><stop stop-color="red"/><stop offset="1" stop-color="blue"/></linearGradient>
			<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="url(#g)"/></pattern>
		</defs><rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width:8, Height:4})
	if err != nil { t.Fatal(err) }
	left, right := img.RGBAAt(0,2), img.RGBAAt(3,2)
	if left.R <= left.B || right.B <= right.R { t.Fatalf("gradient inside pattern tile not sampled: left=%#v right=%#v", left, right) }
}
