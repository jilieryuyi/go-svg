package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGFilterMetadataIsIgnoredAroundPrimitives(t *testing.T) {
	base := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><filter id="f">
			<feOffset dx="2" dy="0"/>
			<feColorMatrix type="saturate" values="0"/>
		</filter></defs>
		<rect x="1" y="1" width="2" height="2" fill="#ff0000" filter="url(#f)"/>
	</svg>`)
	withMetadata := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><filter id="f">
			<metadata>document provenance</metadata>
			<feOffset dx="2" dy="0"/>
			<metadata><record>additional descriptive data</record></metadata>
			<feColorMatrix type="saturate" values="0"/>
			<metadata>trailing descriptive data</metadata>
		</filter></defs>
		<rect x="1" y="1" width="2" height="2" fill="#ff0000" filter="url(#f)"/>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	want, err := Render(base, opts)
	if err != nil {
		t.Fatalf("Render baseline filter: %v", err)
	}
	got, err := Render(withMetadata, opts)
	if err != nil {
		t.Fatalf("Render filter containing metadata: %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("metadata changed SVG filter output")
	}
	pixel := got.RGBAAt(3, 2)
	if pixel.A != 255 || pixel.R != pixel.G || pixel.G != pixel.B {
		t.Fatalf("filter output at translated pixel = %#v, want opaque grayscale", pixel)
	}
	if got.RGBAAt(1, 2).A != 0 {
		t.Fatal("feOffset unexpectedly retained the unshifted source pixel")
	}
}
