package svg2image

import (
	"bytes"
	"testing"
)

func TestPatternRepeatedRendersRemainDeterministic(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect x="0" y="0" width="0.25" height="1" fill="#3366cc"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	opts := Options{Width: 8, Height: 4}

	baseline, err := Render(src, opts)
	if err != nil {
		t.Fatalf("baseline render failed: %v", err)
	}
	if got := baseline.RGBAAt(0, 2); got.B < 180 || got.A < 240 {
		t.Fatalf("first contextual tile content missing: %#v", got)
	}
	if got := baseline.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("expected transparent first-tile gap, got %#v", got)
	}
	if got := baseline.RGBAAt(4, 2); got.B < 180 || got.A < 240 {
		t.Fatalf("repeated contextual tile content missing: %#v", got)
	}

	want := append([]byte(nil), baseline.Pix...)
	for i := 0; i < 16; i++ {
		got, err := Render(src, opts)
		if err != nil {
			t.Fatalf("render %d failed: %v", i+2, err)
		}
		if !bytes.Equal(got.Pix, want) {
			t.Fatalf("render %d differs from the baseline pixel buffer", i+2)
		}
	}
}
