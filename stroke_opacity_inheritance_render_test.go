package svg2image

import "testing"

func renderStrokeOpacityFixture(t *testing.T, body string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16">` + body + `</svg>`)
	img, err := Render(source, Options{Width: 24, Height: 16})
	if err != nil {
		t.Fatalf("Render stroke-opacity fixture: %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGStrokeOpacityIsInheritedAndCanBeOverridden(t *testing.T) {
	inherited := renderStrokeOpacityFixture(t, `
		<g fill="none" stroke="red" stroke-width="4" stroke-opacity=".5">
			<rect x="3" y="3" width="7" height="8"/>
			<rect x="14" y="3" width="7" height="8" stroke-opacity="1"/>
		</g>
	`)
	explicit := renderStrokeOpacityFixture(t, `
		<rect x="3" y="3" width="7" height="8" fill="none" stroke="red" stroke-width="4" stroke-opacity=".5"/>
		<rect x="14" y="3" width="7" height="8" fill="none" stroke="red" stroke-width="4" stroke-opacity="1"/>
	`)
	if string(inherited) != string(explicit) {
		t.Fatal("inherited stroke-opacity differs from explicit child values, including child override")
	}
	low := inherited[(3*24+6)*4+3]
	high := inherited[(3*24+17)*4+3]
	if low < 126 || low > 129 {
		t.Fatalf("inherited stroke alpha = %d, want about 128", low)
	}
	if high < 253 {
		t.Fatalf("overridden stroke alpha = %d, want opaque", high)
	}
}

func TestSVGFillAndStrokeOpacityApplyIndependently(t *testing.T) {
	both := renderStrokeOpacityFixture(t, `
		<rect x="4" y="3" width="16" height="10" fill="red" stroke="blue"
			stroke-width="4" fill-opacity=".25" stroke-opacity=".75"/>
	`)
	fillOnly := renderStrokeOpacityFixture(t, `
		<rect x="4" y="3" width="16" height="10" fill="red" fill-opacity=".25"/>
	`)
	strokeOnly := renderStrokeOpacityFixture(t, `
		<rect x="4" y="3" width="16" height="10" fill="none" stroke="blue"
			stroke-width="4" stroke-opacity=".75"/>
	`)
	fillPixel := (7*24 + 12) * 4
	strokePixel := (3*24 + 12) * 4
	for i, want := range []struct{name string; got, expected byte}{
		{"fill alpha", both[fillPixel+3], fillOnly[fillPixel+3]},
		{"stroke alpha", both[strokePixel+3], strokeOnly[strokePixel+3]},
	} {
		if want.got != want.expected {
			t.Fatalf("%s changed when the other paint component was added: got %d want %d (case %d)", want.name, want.got, want.expected, i)
		}
	}
	if a := both[fillPixel+3]; a < 62 || a > 65 {
		t.Fatalf("fill alpha = %d, want about 64", a)
	}
	if a := both[strokePixel+3]; a < 190 || a > 192 {
		t.Fatalf("stroke alpha = %d, want about 191", a)
	}
}
