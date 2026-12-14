package svg2image

import (
	"image/color"
	"testing"
)

func TestContextualPatternOpacityComposesWithChildOpacityOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="context" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<rect x="0" y="0" width="50%" height="100%"
					fill="red" opacity="0.5"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#context)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The child opacity (0.5) is applied while building the tile. Pattern
	// opacity (0.5) is a paint-server group effect and is applied once when
	// sampling the completed tile, yielding approximately 25% alpha.
	got := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 {
		t.Fatalf("expected red contextual Pattern content, got %#v", got)
	}
	if got.A < 60 || got.A > 68 {
		t.Fatalf("child and Pattern opacity should compose to about 25%% alpha, got %#v", got)
	}

	gap := img.RGBAAt(3, 2)
	if gap.A != 0 {
		t.Fatalf("transparent contextual tile area became opaque: %#v", gap)
	}
}
