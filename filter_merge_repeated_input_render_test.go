package svg2image

import "testing"

// feMerge composites merge nodes in document order. Referencing the same
// partially transparent named result twice must composite it twice rather
// than deduplicating inputs or treating the node list as a set.
func TestSVGFilterFeMergeCompositesRepeatedInputTwice(t *testing.T) {
	render := func(nodes string) [4]uint8 {
		t.Helper()
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
			<defs><filter id="f" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" result="half"/>
				<feMerge>` + nodes + `</feMerge>
			</filter></defs>
			<rect width="3" height="3" fill="white" filter="url(#f)"/>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 3, Height: 3})
		if err != nil {
			t.Fatalf("Render: %v", err)
		}
		got := img.RGBAAt(1, 1)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	once := render(`<feMergeNode in="half"/>`)
	twice := render(`<feMergeNode in="half"/><feMergeNode in="half"/>`)
	if once[3] < 126 || once[3] > 129 {
		t.Fatalf("single input alpha = %d, want approximately 128", once[3])
	}
	if twice[3] < 190 || twice[3] > 193 {
		t.Fatalf("repeated input alpha = %d, want approximately 192 after source-over twice", twice[3])
	}
	if twice[0] < 190 || twice[0] > 193 || twice[1] != 0 || twice[2] != 0 {
		t.Fatalf("repeated input pixel = %v, want premultiplied opaque-red contribution near [192 0 0 192]", twice)
	}
	if twice[3] <= once[3] {
		t.Fatalf("repeated input alpha %d did not exceed single input alpha %d", twice[3], once[3])
	}
}
