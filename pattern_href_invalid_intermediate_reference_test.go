package svg2image

import "testing"

func TestPatternHrefInvalidIntermediateReferenceFailsClosedAndPreservesIndependentPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
			<pattern id="broken" href="#missing" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="green"/>
			</pattern>
			<pattern id="derived" href="#broken" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="independent" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#derived)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#independent)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render should tolerate an invalid intermediate Pattern reference: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("invalid intermediate template href must not discard the derived Pattern's own red content: %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("independent Pattern should remain renderable, got %#v", got)
	}
}
