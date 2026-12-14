package svg2image

import "testing"

func TestUserSpacePatternPercentagesIsolateMultipleUseNestedViewports(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="12" viewBox="0 0 64 12">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="25%" y="0" width="50%" height="100%">
				<rect width="2" height="12" fill="red"/>
			</pattern>
			<g id="shape"><rect x="10" y="20" width="24" height="12" fill="url(#p)"/></g>
		</defs>
		<svg x="0" y="0" width="16" height="12" viewBox="10 20 16 12">
			<use href="#shape"/>
		</svg>
		<svg x="24" y="0" width="24" height="12" viewBox="100 200 24 12">
			<use href="#shape" x="90" y="180"/>
		</svg>
		<rect x="0" y="0" width="64" height="12" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 64, Height: 12})
	if err != nil {
		t.Fatal(err)
	}

	// The first nested viewBox resolves the shared Pattern to x=14 and
	// width=8. The second resolves it independently to x=106 and width=12.
	// The same <use> content is translated into each viewBox, so these
	// samples distinguish both viewport-specific cache entries.
	for _, x := range []int{14, 30, 42, 16, 32, 44} {
		got := img.RGBAAt(x, 5)
		if got.R < 240 || got.A < 240 {
			t.Fatalf("nested viewport Pattern mark missing at x=%d: %#v", x, got)
		}
	}
	for _, x := range []int{18, 26, 34, 38, 46} {
		if got := img.RGBAAt(x, 5); got.A != 0 {
			t.Fatalf("Pattern cache leaked across nested viewport at x=%d: %#v", x, got)
		}
	}

	// Leaving both nested SVGs must restore the root viewport basis:
	// x=25% => 16 and width=50% => 32.
	for _, x := range []int{16, 48} {
		got := img.RGBAAt(x, 5)
		if got.R < 240 || got.A < 240 {
			t.Fatalf("root viewport Pattern was not restored at x=%d: %#v", x, got)
		}
	}
	if got := img.RGBAAt(24, 5); got.A != 0 {
		t.Fatalf("root viewport reused a nested Pattern period: %#v", got)
	}
}
