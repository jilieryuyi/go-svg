package svg2image

import (
	"bytes"
	"image"
	"testing"
)

// L2317: userSpaceOnUse Pattern transform-origin percentages resolve against
// the active SVG viewport; objectBoundingBox uses the referencing object's box.
func TestPatternTransformOriginUserSpaceUsesViewportReferenceBox(t *testing.T) {
	render := func(origin string) *image.RGBA {
		t.Helper()
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
			<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
				style="transform: rotate(90deg); transform-origin: ` + origin + `">
				<rect width="2" height="4" fill="red"/>
			</pattern></defs>
			<rect x="1" y="1" width="4" height="2" fill="url(#p)"/>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 8, Height: 4})
		if err != nil {
			t.Fatalf("Render(Pattern userSpaceOnUse transform-origin %q): %v", origin, err)
		}
		return img
	}
	percentage := render("50% 50%")
	absolute := render("4px 2px")
	if !bytes.Equal(percentage.Pix, absolute.Pix) {
		t.Fatal("userSpaceOnUse Pattern transform-origin percentages must resolve against the 8x4 viewport center (4,2), not the referencing element's 4x2 bounds")
	}
}

// A nested SVG viewBox can have a non-zero user-space origin. Percentage
// transform-origin values on a userSpaceOnUse Pattern are resolved against
// that active viewBox, not against a zero-origin rectangle or the target box.
func TestPatternTransformOriginPercentagesUseNestedViewBoxOrigin(t *testing.T) {
	render := func(origin string) *image.RGBA {
		t.Helper()
		src := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="12" viewBox="0 0 20 12">
			<svg x="2" y="2" width="8" height="4" viewBox="10 20 8 4" overflow="hidden">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
					style="transform: rotate(90deg); transform-origin: ` + origin + `">
					<rect width="2" height="4" fill="red"/>
				</pattern></defs>
				<rect x="10" y="20" width="8" height="4" fill="url(#p)"/>
			</svg>
		</svg>`
		img, err := Render([]byte(src), Options{Width: 20, Height: 12})
		if err != nil {
			t.Fatalf("Render(nested Pattern transform-origin %q): %v", origin, err)
		}
		return img
	}

	percentage := render("50% 50%")
	absolute := render("14px 22px")
	if !bytes.Equal(percentage.Pix, absolute.Pix) {
		t.Fatal("nested userSpaceOnUse Pattern transform-origin percentages must resolve to the non-zero-origin viewBox center (14,22)")
	}
}
