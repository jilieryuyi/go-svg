package svg2image

import (
	"bytes"
	"image"
	"testing"
)

func TestFilterTileInputRegionUnresolvedNamedInputFallsBackToCurrent(t *testing.T) {
	filterRegion := image.Rect(0, 0, 20, 20)
	current := image.Rect(2, 3, 6, 8)
	got := filterTileInputRegion("future", current, filterRegion, map[string]image.Rectangle{})
	if got != current {
		t.Fatalf("unresolved feTile input region = %v, want CURRENT region %v", got, current)
	}
}

func TestFilterTileInputRegionDefinedEmptyNamedResultRemainsEmpty(t *testing.T) {
	current := image.Rect(2, 3, 6, 8)
	got := filterTileInputRegion("empty", current, image.Rect(0, 0, 20, 20), map[string]image.Rectangle{"empty": {}})
	if !got.Empty() {
		t.Fatalf("defined empty feTile input region = %v, want empty (no CURRENT fallback)", got)
	}
}

func TestSVGFilterTileForwardReferenceMatchesOmittedCurrentInput(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inAttr := ""
		if input != "" {
			inAttr = ` in="` + input + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
			<defs><filter id="tile-forward" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="blue" x="2" y="1" width="3" height="2"/>
				<feTile` + inAttr + ` result="tiled"/>
				<feOffset in="tiled" dx="0" dy="0" result="preserved"/>
				<feFlood flood-color="green" result="defined-later"/>
				<feOffset in="preserved" dx="0" dy="0"/>
			</filter></defs>
			<rect width="12" height="6" fill="white" filter="url(#tile-forward)"/>
		</svg>`
		img, err := Render([]byte(svg), Options{Width: 12, Height: 6})
		if err != nil {
			t.Fatalf("Render(feTile input %q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	forward := render("defined-later")
	omitted := render("")
	if !bytes.Equal(forward, omitted) {
		t.Fatal("forward feTile input did not match omitted input: expected CURRENT fallback for pixels and tile source region")
	}
}
