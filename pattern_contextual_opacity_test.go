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
				<rect x="0" y="0" width="25%" height="100%"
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

func TestContextualPatternOpacityAppliesAfterChildCompositing(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="context" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<rect x="0" y="0" width="75%" height="100%" fill="red"/>
				<rect x="25%" y="0" width="75%" height="100%" fill="blue"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#context)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The second opaque child covers the first in the overlap. The completed
	// tile is opaque blue there; Pattern opacity is then applied once to the
	// composited result, so alpha remains about 50% rather than accumulating
	// as if opacity had been applied independently to both children.
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 240 || got.R > 10 || got.G > 10 {
		t.Fatalf("expected the later blue child on top in the overlap, got %#v", got)
	}
	if got.A < 124 || got.A > 132 {
		t.Fatalf("Pattern opacity should be applied once after child compositing, got %#v", got)
	}
}

func TestContextualPatternAndNestedGroupOpacityComposeOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="context" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<g opacity="0.5">
					<rect x="0" y="0" width="75%" height="100%" fill="red"/>
					<rect x="25%" y="0" width="75%" height="100%" fill="blue"/>
				</g>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#context)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The nested Group first composites its overlapping opaque children and
	// applies its 50% opacity once. The completed Pattern tile then receives
	// the Pattern's own 50% opacity, giving approximately 25% final alpha.
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 40 || got.G > 10 {
		t.Fatalf("expected the later blue child to remain visible, got %#v", got)
	}
	if got.A < 60 || got.A > 68 {
		t.Fatalf("nested Group and Pattern opacity should compose to about 25%% alpha, got %#v", got)
	}
}

func TestPatternOpacityComposesWithGradientStopOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<linearGradient id="translucent-red" x1="0" y1="0" x2="4" y2="0"
				gradientUnits="userSpaceOnUse">
				<stop offset="0" stop-color="red" stop-opacity="0.5"/>
				<stop offset="1" stop-color="red" stop-opacity="0.5"/>
			</linearGradient>
			<pattern id="gradient-pattern" patternUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<rect width="4" height="4" fill="url(#translucent-red)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#gradient-pattern)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 {
		t.Fatalf("expected translucent red Gradient content in Pattern, got %#v", got)
	}
	// Gradient stop opacity contributes 50% alpha inside the tile. The
	// Pattern's 50% opacity is applied to the completed tile exactly once.
	if got.A < 60 || got.A > 68 {
		t.Fatalf("Gradient stop and Pattern opacity should compose to about 25%% alpha, got %#v", got)
	}
}

func TestNestedContextualPatternOpacityComposesAtEachLevel(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="inner" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="2" opacity="0.5">
				<rect width="1" height="1" fill="red"/>
			</pattern>
			<pattern id="outer" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<rect width="1" height="1" fill="url(#inner)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#outer)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 {
		t.Fatalf("expected red nested contextual Pattern content, got %#v", got)
	}
	// The inner paint server contributes 50% alpha to the outer tile;
	// outer Pattern opacity is applied after that tile is complete.
	if got.A < 55 || got.A > 72 {
		t.Fatalf("nested contextual Pattern opacities should compose to about 25%% alpha, got %#v", got)
	}
}

