package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGTileBuiltInSourceGraphicInput(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="tile-source-graphic" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4">
				<feTile in="SourceGraphic"/>
			</filter>
		</defs>
		<rect x="1" y="1" width="3" height="2" fill="red" filter="url(#tile-source-graphic)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 1 && x < 4 && y >= 1 && y < 3
			if inside {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("SourceGraphic tile pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("SourceGraphic tile pixel outside source at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGTileBuiltInSourceAlphaInput(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="tile-source-alpha" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4">
				<feTile in="SourceAlpha"/>
			</filter>
		</defs>
		<rect x="1" y="1" width="3" height="2" fill="red" filter="url(#tile-source-alpha)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 1 && x < 4 && y >= 1 && y < 3
			if inside {
				if got.R > 15 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("SourceAlpha tile pixel (%d,%d) = %#v, want opaque black", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("SourceAlpha tile pixel outside source at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGTileUnknownNamedInputUsesDefaultInput(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inputAttr := ""
		if input != "" {
			inputAttr = ` in="` + input + `"`
		}
		source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs><filter id="tile-unknown-input" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4">
				<feFlood flood-color="red" result="known"/>
				<feTile` + inputAttr + `/>
			</filter></defs>
			<rect width="8" height="4" fill="white" filter="url(#tile-unknown-input)"/>
		</svg>`
		img, err := Render([]byte(source), Options{Width: 8, Height: 4})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		return append([]byte(nil), img.Pix...)
	}
	if got, want := render("missing"), render(""); !bytes.Equal(got, want) {
		t.Fatal("unresolved named input must behave like omitted in and use the previous primitive result")
	}
}
