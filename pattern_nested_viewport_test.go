package svg2image

import "testing"

func TestPatternSkewedContentRespectsTransformedNestedSVGViewportClip(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="28" viewBox="0 0 48 28">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="10" y="20" width="4" height="4">
				<g transform="skewX(45)">
					<rect width="2" height="6" fill="red"/>
				</g>
			</pattern>
		</defs>
		<g transform="translate(3 1) scale(1.5)">
			<svg x="8" y="2" width="16" height="12" viewBox="10 20 16 12" overflow="hidden">
				<rect x="10" y="20" width="16" height="12" fill="url(#p)"/>
			</svg>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 48, Height: 28})
	if err != nil {
		t.Fatal(err)
	}

	// The ancestor transform maps the nested viewport to device pixels
	// [15,39) x [4,22). Pattern overflow must be clipped after all
	// transforms, not merely against the untransformed nested viewport.
	for y := 4; y < 22; y++ {
		for x := 0; x < 15; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("transformed nested Pattern escaped viewport to left at (%d,%d): %#v", x, y, got)
			}
		}
		for x := 39; x < 48; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("transformed nested Pattern escaped viewport to right at (%d,%d): %#v", x, y, got)
			}
		}
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 48; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("transformed nested Pattern escaped viewport to top at (%d,%d): %#v", x, y, got)
			}
		}
	}
	for y := 22; y < 28; y++ {
		for x := 0; x < 48; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("transformed nested Pattern escaped viewport to bottom at (%d,%d): %#v", x, y, got)
			}
		}
	}
	if got := img.RGBAAt(17, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("transformed nested Pattern did not paint its viewport at (17,4): %#v", got)
	}
}
