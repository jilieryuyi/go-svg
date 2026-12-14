package svg2image

import (
	"strings"
	"testing"
)

func TestParseSVGPreservesSVG2AndXLinkHrefSeparately(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink">
		<use href="#svg2-target" legacy:href="#legacy-target"/>
	</svg>`

	root, err := parseSVG(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	if len(root.children) != 1 {
		t.Fatalf("root children = %d, want 1", len(root.children))
	}

	use := root.children[0]
	if use.name != "use" {
		t.Fatalf("child name = %q, want use", use.name)
	}
	if got := use.attrs["href"]; got != "#svg2-target" {
		t.Errorf("SVG 2 href = %q, want #svg2-target", got)
	}
	if got := use.attrs["xlink:href"]; got != "#legacy-target" {
		t.Errorf("XLink href = %q, want #legacy-target", got)
	}
	if _, ok := use.attrs["{http://www.w3.org/1999/xlink}href"]; ok {
		t.Error("XLink href was not normalized to the legacy xlink:href key")
	}
}
