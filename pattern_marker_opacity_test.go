package svg2image

import (
	"image/color"
	"testing"
)

func TestPatternOpacityComposesWithMarkerOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="half-pattern" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="2" opacity="0.5">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<marker id="half-marker" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				refX="0" refY="0" orient="0" opacity="0.5">
				<rect x="0" y="0" width="4" height="4" fill="url(#half-pattern)"/>
			</marker>
		</defs>
		<path d="M2 4 L3 4" fill="none" stroke="black" marker-end="url(#half-marker)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 {
		t.Fatalf("Pattern-painted marker pixel = %#v, want red", got)
	}
	if got.A < 55 || got.A > 73 {
		t.Fatalf("combined Pattern and Marker opacity alpha = %d, want about 64 (0.5 × 0.5)", got.A)
	}
}
