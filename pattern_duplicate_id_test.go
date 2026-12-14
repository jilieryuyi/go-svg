package svg2image

import "testing"

// Duplicate IDs are invalid SVG, but the renderer's recovery behavior must
// remain internally consistent: the last document-order node wins in both
// the general ID index and the Pattern definition registry.
func TestDuplicatePatternIDLastDefinitionWinsForDirectAndHrefReferences(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="shared" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="shared" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived" href="#shared"/>
		</defs>
		<rect x="0" width="4" height="4" fill="url(#shared)"/>
		<rect x="4" width="4" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	for _, x := range []int{1, 5} {
		got := img.RGBAAt(x, 2)
		if got.B < 240 || got.R > 20 || got.G > 20 || got.A < 240 {
			t.Fatalf("last duplicate Pattern definition should win for direct and href references at x=%d: %#v", x, got)
		}
	}
}

 
// When a non-Pattern element is the last node with a duplicated ID, it owns
// that ID in the document-wide index; the earlier Pattern must not remain
// reachable through the separate paint-server registry.
func TestDuplicateIDWonByNonPatternDoesNotRemainPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="shared" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<rect id="shared" width="4" height="4" fill="blue"/>
			<pattern id="derived" href="#shared" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="lime"/>
			</pattern>
		</defs>
		<rect x="0" width="4" height="4" fill="url(#shared)"/>
		<rect x="4" width="4" height="4" fill="url(#derived)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	for _, x := range []int{1, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Fatalf("ID won by a non-Pattern node must not resolve as a Pattern at x=%d: %#v", x, got)
		}
	}
}


func TestDuplicateIDShadowedPatternDoesNotResolveThroughCSSURL(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs>
			<pattern id="shared" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<g id="shared"/>
		</defs>
		<rect width="4" height="4" style="fill:url(#shared)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if got := img.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("CSS url() must not resolve a Pattern shadowed in the global ID index: %#v", got)
	}
}
