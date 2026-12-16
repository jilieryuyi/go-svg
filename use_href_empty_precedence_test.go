package svg2image

import (
	"strings"
	"testing"
)

func TestUsePresentEmptyHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="4" height="4" viewBox="0 0 4 4">
		<defs><rect id="legacy-target" width="4" height="4" fill="red"/></defs>
		<use href="" xlink:href="#legacy-target"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("present empty SVG2 href unexpectedly rendered XLink target: %#v", got)
	}
}

func TestUseGeometryBoundsPresentEmptyHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">
		<defs><rect id="legacy-target" width="4" height="4"/></defs>
		<use href="" xlink:href="#legacy-target"/>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	use := root.children[1]
	bounds, err := nodeGeometryBounds(use, map[string]*svgNode{"legacy-target": root.children[0].children[0]}, make(map[string]bool))
	if err != nil {
		t.Fatalf("nodeGeometryBounds() error = %v", err)
	}
	if bounds.valid {
		t.Fatalf("present empty SVG2 href unexpectedly contributed XLink target bounds: %#v", bounds)
	}
}
