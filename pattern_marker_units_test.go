package svg2image

import (
	"fmt"
	"image/color"
	"testing"
)

func TestPatternPaintUsesMarkerUnitsStrokeWidthScale(t *testing.T) {
	render := func(markerUnits string, markerSize, patternSize, paintedWidth float64) []color.NRGBA {
		t.Helper()
		src := []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
			<defs>
				<pattern id="paint" patternUnits="userSpaceOnUse" width="%g" height="%g">
					<rect width="%g" height="%g" fill="red"/>
				</pattern>
				<marker id="marker" markerUnits="%s" markerWidth="%g" markerHeight="%g"
					refX="0" refY="0" orient="0">
					<rect width="%g" height="%g" fill="url(#paint)"/>
				</marker>
			</defs>
			<path d="M2 4 L3 4" fill="none" stroke="black" stroke-width="2" marker-end="url(#marker)"/>
		</svg>`, patternSize, patternSize, paintedWidth, patternSize, markerUnits,
			markerSize, markerSize, markerSize, markerSize))
		opts := DefaultOptions()
		opts.Width, opts.Height = 12, 8
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(%s) error = %v", markerUnits, err)
		}
		pixels := make([]color.NRGBA, 0, 12*8)
		for y := 0; y < 8; y++ {
			for x := 0; x < 12; x++ {
				pixels = append(pixels, color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA))
			}
		}
		return pixels
	}

	// A strokeWidth marker scales its local geometry by the host stroke width.
	// The userSpaceOnUse fixture spells out the equivalent doubled coordinates.
	got := render("strokeWidth", 2, 1, 0.5)
	want := render("userSpaceOnUse", 4, 2, 1)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Pattern marker pixel %d differs: strokeWidth=%#v userSpaceOnUse equivalent=%#v", i, got[i], want[i])
		}
	}
}
