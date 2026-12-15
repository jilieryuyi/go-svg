package svg2image

import (
	"image/color"
	"testing"
 )

// A context-stroke Pattern in a use shadow tree must stay anchored to the
// <use> context coordinate system. The referenced root translation moves
// the geometry but must not shift the Pattern phase.
func TestUseContextStrokeUserSpacePatternUsesUseCoordinateSystem(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4">
		<defs>
			<pattern id="use-user-space-stroke-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="3" height="2">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<g id="translated-stroke-pattern-target" transform="translate(4 0)">
				<rect x="0" y="1.5" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="2"/>
			</g>
		</defs>
		<use href="#translated-stroke-pattern-target" stroke="url(#use-user-space-stroke-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// At device x=5 the use-element coordinate has Pattern phase 2 (empty).
	// Rebasing through translate(4 0) would instead produce phase 1 (red).
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.A > 20 {
		t.Fatalf("translated context userSpace stroke Pattern pixel = %#v, want transparent phase", got)
	}
}
