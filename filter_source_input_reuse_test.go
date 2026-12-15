package svg2image

import "testing"

func TestSVGFilterReusesSourceAlphaAndExplicitSourceGraphicAfterInterveningPrimitives(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f">
			<feOffset in="SourceAlpha" dx="0" result="alphaSnapshot"/>
			<feFlood flood-color="blue" result="intervening"/>
			<feComposite in="SourceGraphic" in2="alphaSnapshot" operator="in" result="firstComposite"/>
			<feComposite in="SourceGraphic" in2="alphaSnapshot" operator="in"/>
		</filter></defs>
		<rect width="8" height="8" fill="red" opacity="0.5" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render repeated source-input references: %v", err)
	}

	got := img.RGBAAt(4, 4)
	// SourceAlpha is about 0.5. Compositing the original 0.5-alpha red
	// SourceGraphic "in" that alpha-only snapshot produces about 0.25 alpha.
	// Repeating the operation must not accidentally consume the prior blue
	// flood or first composite as the implicit/current source.
	if got.R < 55 || got.R > 75 || got.G != 0 || got.B != 0 || got.A < 55 || got.A > 75 {
		t.Fatalf("reused SourceAlpha/SourceGraphic output = %#v, want quarter-alpha red", got)
	}
}
