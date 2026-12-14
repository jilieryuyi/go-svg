package svg2image

import (
	"image/color"
	"testing"
)

func TestContextualPatternOpacityComposesWithGradientStopOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<linearGradient id="context-gradient" x1="0" y1="0" x2="1" y2="0">
				<stop offset="0" stop-color="red" stop-opacity="0.5"/>
				<stop offset="1" stop-color="red" stop-opacity="0.5"/>
			</linearGradient>
			<pattern id="context-gradient-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<rect width="1" height="1" fill="url(#context-gradient)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#context-gradient-pattern)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 {
		t.Fatalf("expected red Gradient content in contextual Pattern, got %#v", got)
	}
	// Gradient stop opacity is applied while painting the contextual tile.
	// Pattern opacity is then applied once to the completed tile.
	if got.A < 60 || got.A > 68 {
		t.Fatalf("Gradient stop and contextual Pattern opacity should compose to about 25%% alpha, got %#v", got)
	}

	gap := img.RGBAAt(3, 1)
	if gap.A != 0 {
		t.Fatalf("transparent contextual Pattern area became opaque: %#v", gap)
	}
}
