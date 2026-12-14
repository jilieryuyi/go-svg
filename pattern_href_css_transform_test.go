package svg2image

import (
	"image"
	"testing"
)

func renderPatternHrefCSSTransformFixture(t *testing.T, baseAttrs, leafAttrs string) *image.RGBA {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" `+baseAttrs+`>
				<rect width="2" height="4" fill="#ff0000"/>
			</pattern>
			<pattern id="leaf" href="#base" `+leafAttrs+`/>
		</defs>
		<rect width="16" height="8" fill="url(#leaf)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	return img
}

func TestPatternHrefDoesNotCopyReferencedInlineCSSTransform(t *testing.T) {
	img := renderPatternHrefCSSTransformFixture(t, `style="transform: translate(2px, 0px)"`, "")
	if got := img.RGBAAt(0, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("referencing Pattern should use its own default transform, got %#v at original tile origin", got)
	}
	if got := img.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("referenced Pattern inline style must not be copied through href, got %#v at translated position", got)
	}
}

func TestPatternHrefOwnInlineCSSTransformOverridesInheritedPatternTransform(t *testing.T) {
	img := renderPatternHrefCSSTransformFixture(t, `patternTransform="translate(6 0)"`, `style="transform: translate(2px, 0px)"`)
	if got := img.RGBAAt(0, 2); got.A != 0 {
		t.Fatalf("referencing Pattern CSS transform should move its tile, got %#v at original position", got)
	}
	if got := img.RGBAAt(2, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("referencing Pattern CSS transform should override the inherited presentation attribute, got %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("inherited patternTransform should not override the referencing Pattern CSS property, got %#v", got)
	}
}
