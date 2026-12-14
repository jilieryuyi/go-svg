package svg2image

import (
	"image"
	"testing"
)

func renderPatternTransformComposition(t *testing.T, transformAttr string) *image.RGBA {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" `+transformAttr+`>
				<rect width="1" height="4" fill="red"/>
			</pattern>
		</defs>
		<rect width="16" height="4" fill="url(#p)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 4
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	return img
}

func assertPatternTransformCompositionPixels(t *testing.T, img *image.RGBA) {
	t.Helper()
	for _, x := range []int{2, 3, 10, 11} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Errorf("transformed tile should paint red at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{0, 1, 4, 5, 6, 7, 8, 9, 12, 13, 14, 15} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("transformed tile should leave x=%d transparent, got %#v", x, got)
		}
	}
}

func TestPatternTransformAttributeComposesTranslateThenScale(t *testing.T) {
	img := renderPatternTransformComposition(t, `patternTransform="translate(2 0) scale(2)"`)
	assertPatternTransformCompositionPixels(t, img)
}

func TestPatternCSSInlineTransformComposesTranslateThenScale(t *testing.T) {
	img := renderPatternTransformComposition(t, `style="transform: translate(2px, 0px) scale(2)"`)
	assertPatternTransformCompositionPixels(t, img)
}
