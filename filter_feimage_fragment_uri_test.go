package svg2image

import "testing"

func TestSVGSameDocumentFragmentIDPercentDecodesUTF8(t *testing.T) {
	got, ok := svgSameDocumentFragmentID("#caf%C3%A9")
	if !ok {
		t.Fatal("expected percent-encoded fragment to be accepted")
	}
	if got != "café" {
		t.Fatalf("decoded fragment = %q, want %q", got, "café")
	}
}

func TestSVGSameDocumentFragmentIDPreservesPlus(t *testing.T) {
	got, ok := svgSameDocumentFragmentID("#icon+name")
	if !ok {
		t.Fatal("expected literal plus in fragment to be accepted")
	}
	if got != "icon+name" {
		t.Fatalf("decoded fragment = %q, want literal plus", got)
	}
}

func TestSVGSameDocumentFragmentIDRejectsInvalidReferences(t *testing.T) {
	for _, href := range []string{"", "#", "image.svg#icon", "#bad%2", "#bad%GG", "#bad%C3%28"} {
		t.Run(href, func(t *testing.T) {
			if got, ok := svgSameDocumentFragmentID(href); ok {
				t.Fatalf("accepted invalid fragment %q as %q", href, got)
			}
		})
	}
}

func TestValidateFilterImageReferenceCyclesPercentDecodesFragment(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{{
		name: "feImage", attrs: map[string]string{"href": "#caf%C3%A9"},
	}}}
	target := &svgNode{name: "g", children: []*svgNode{{
		name: "feImage", attrs: map[string]string{"href": "#caf%C3%A9"},
	}}}
	ids := map[string]*svgNode{"café": target}
	if err := validateFilterImageReferenceCycles(filter, ids); err == nil {
		t.Fatal("expected percent-decoded self-reference to be detected as cyclic")
	}
}

func TestSVGDataURISchemeIsCaseInsensitive(t *testing.T) {
	for _, href := range []string{"data:image/png;base64,AA==", "DATA:image/png;base64,AA==", "Data:image/png;base64,AA=="} {
		if !isSVGDataURI(href) {
			t.Errorf("did not recognize data URI scheme in %q", href)
		}
	}
	if isSVGDataURI("datax:image/png;base64,AA==") {
		t.Fatal("recognized non-data URI scheme")
	}
}
