package svg2image

import "testing"

func TestUseContextFillPatternContentResolvesContextStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="context-stroke"/>
			</pattern>
			<g id="shape"><rect width="8" height="4" fill="context-fill"
				stroke="blue" stroke-width="0"/></g>
		</defs>
		<use href="#shape" fill="url(#paint)" stroke="blue"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, x := range []int{0, 1, 4, 5} {
		got := img.RGBAAt(x, 2)
		if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
			t.Errorf("Pattern content context-stroke at x=%d = %#v, want opaque blue", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("Pattern content context-stroke gap at x=%d = %#v, want transparent", x, got)
		}
	}
}

func TestUseContextStrokePatternContentResolvesContextFill(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="context-fill"/>
			</pattern>
			<g id="shape"><rect x="0" y="1" width="8" height="2" fill="none"
				stroke="context-stroke" stroke-width="1"/></g>
		</defs>
		<use href="#shape" fill="red" stroke="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, x := range []int{0, 1, 4, 5} {
		got := img.RGBAAt(x, 1)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("Pattern content context-fill at x=%d = %#v, want opaque red", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 1); got.A != 0 {
			t.Errorf("Pattern content context-fill gap at x=%d = %#v, want transparent", x, got)
		}
	}
}
