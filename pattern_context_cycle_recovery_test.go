package svg2image

import "testing"

func TestContextualPatternCycleDoesNotBlockIndependentPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="a" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="1" height="1" fill="url(#b)"/>
			</pattern>
			<pattern id="b" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="1" height="1" fill="url(#a)"/>
			</pattern>
			<pattern id="independent" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="0.25" height="1" fill="blue"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#a)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#independent)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("cyclic and independent contextual patterns should render safely: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.A != 0 {
		t.Fatalf("mutually recursive pattern unexpectedly painted: %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("independent Pattern was blocked after recursive build: %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("independent Pattern gap unexpectedly painted: %#v", got)
	}
}
