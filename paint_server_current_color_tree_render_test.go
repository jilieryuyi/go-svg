package svg2image

import (
	"bytes"
	"testing"
)

func renderPatternCurrentColorContent(t *testing.T, childFill string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<g color="#8040c0">
			<defs><pattern id="paint" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="` + childFill + `"/>
			</pattern></defs>
			<rect width="12" height="8" fill="url(#paint)"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render pattern child fill %q: %v", childFill, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGPatternContentCurrentColorUsesDefinitionAncestor(t *testing.T) {
	got := renderPatternCurrentColorContent(t, "currentColor")
	want := renderPatternCurrentColorContent(t, "#8040c0")
	if !bytes.Equal(got, want) {
		t.Fatal("pattern child currentColor differs from definition-ancestor color")
	}
}

func renderMarkerCurrentColorContent(t *testing.T, childFill string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10">
		<g color="#8040c0">
			<defs><marker id="arrow" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4" refX="0" refY="2">
				<path d="M0 0L4 2L0 4Z" fill="` + childFill + `"/>
			</marker></defs>
			<path d="M3 5H10" fill="none" stroke="black" stroke-width="1" marker-end="url(#arrow)"/>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 16, Height: 10})
	if err != nil {
		t.Fatalf("Render marker child fill %q: %v", childFill, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGMarkerContentCurrentColorUsesDefinitionAncestor(t *testing.T) {
	got := renderMarkerCurrentColorContent(t, "currentColor")
	want := renderMarkerCurrentColorContent(t, "#8040c0")
	if !bytes.Equal(got, want) {
		t.Fatal("marker child currentColor differs from definition-ancestor color")
	}
}
