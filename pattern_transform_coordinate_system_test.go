package svg2image

import (
	"image"
	"testing"
)

func renderPatternCoordinateSystemFixture(t *testing.T, patternAttrs, child string, width, height int) *image.RGBA {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<defs><pattern id="p" `+patternAttrs+`>`+child+`</pattern></defs>
		<rect width="16" height="4" fill="url(#p)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = width, height
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	return img
}

func assertRedAndTransparentX(t *testing.T, img *image.RGBA, redX, clearX []int) {
	t.Helper()
	for _, x := range redX {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.A < 240 { t.Errorf("expected red at (%d,2), got %#v", x, got) }
	}
	for _, x := range clearX {
		got := img.RGBAAt(x, 2)
		if got.A != 0 { t.Errorf("expected transparency at (%d,2), got %#v", x, got) }
	}
}

func TestPatternTransformKeepsViewBoxContentMappingSeparateFromTilePlacement(t *testing.T) {
	img := renderPatternCoordinateSystemFixture(t,
		`patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" viewBox="0 0 2 2" patternTransform="translate(2 0)"`,
		`<rect width="0.5" height="2" fill="red"/>`, 16, 4)
	assertRedAndTransparentX(t, img,
		[]int{2, 3, 6, 7, 10, 11, 14, 15},
		[]int{0, 1, 4, 5, 8, 9, 12, 13})
}

func TestPatternTransformKeepsObjectBoundingBoxContentMappingSeparateFromTilePlacement(t *testing.T) {
	img := renderPatternCoordinateSystemFixture(t,
		`patternUnits="userSpaceOnUse" contentUnits="objectBoundingBox" x="0" y="0" width="4" height="4" patternTransform="translate(2 0)"`,
		`<rect width="0.25" height="1" fill="red"/>`, 16, 4)
	assertRedAndTransparentX(t, img,
		[]int{2, 3, 6, 7, 10, 11, 14, 15},
		[]int{0, 1, 4, 5, 8, 9, 12, 13})
}
