package svg2image

import (
	"bytes"
	"testing"
)

func renderUseCurrentColorInstance(t *testing.T, targetFill string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
		<defs>
			<g color="#e04020"><g id="shape"><rect width="6" height="6" fill="` + targetFill + `"/></g></g>
		</defs>
		<g color="#2040c0"><use href="#shape" x="2" y="1"/></g>
	</svg>`)
	img, err := Render(source, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render use currentColor instance with fill %q: %v", targetFill, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGUseInstanceCurrentColorInheritsFromUseElement(t *testing.T) {
	got := renderUseCurrentColorInstance(t, "currentColor")
	want := renderUseCurrentColorInstance(t, "#2040c0")
	if !bytes.Equal(got, want) {
		t.Fatal("use shadow-tree currentColor did not inherit from the use element")
	}
}

func renderNestedSVGCurrentColor(t *testing.T, childFill string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<g color="#8040c0">
			<svg x="2" y="1" width="8" height="8" viewBox="0 0 8 8">
				<rect width="8" height="8" fill="` + childFill + `"/>
			</svg>
		</g>
	</svg>`)
	img, err := Render(source, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatalf("Render nested SVG currentColor child %q: %v", childFill, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGNestedSVGViewportPreservesCurrentColorInheritance(t *testing.T) {
	got := renderNestedSVGCurrentColor(t, "currentColor")
	want := renderNestedSVGCurrentColor(t, "#8040c0")
	if !bytes.Equal(got, want) {
		t.Fatal("nested SVG viewport changed inherited currentColor")
	}
}
