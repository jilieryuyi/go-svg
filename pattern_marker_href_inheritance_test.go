package svg2image

import (
	"image/color"
	"testing"
)

func TestMarkerGeometryUsesMultiLevelHrefDerivedPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<pattern id="base-paint" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="1" height="2" fill="blue"/>
			</pattern>
			<pattern id="middle-paint" href="#base-paint" width="4"/>
			<pattern id="marker-paint" href="#middle-paint"/>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				viewBox="0 0 4 2" preserveAspectRatio="none" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="2" fill="url(#marker-paint)"/>
			</marker>
		</defs>
		<path d="M1 3 L4 3" fill="none" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	blue := func(x int) bool {
		got := color.NRGBAModel.Convert(img.At(x, 3)).(color.NRGBA)
		return got.B > 200 && got.R < 30 && got.G < 30 && got.A > 240
	}
	if !blue(4) {
		t.Fatal("marker geometry did not render the base Pattern child inherited through the two-level href chain")
	}
	if got := color.NRGBAModel.Convert(img.At(5, 3)).(color.NRGBA); got.A != 0 {
		t.Fatalf("middle Pattern width override was not applied inside marker; x=5 pixel = %#v, want transparent tile gap", got)
	}
}
