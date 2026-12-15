package svg2image

import (
	"encoding/base64"
	"image/color"
	"strings"
	"testing"
)

func TestDecodeFilterImageDataURIRendersEmbeddedSVGAndReleasesBudget(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1"><rect width="2" height="1" fill="#00cc00"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeFilterImageDataURI(uri, budget)
	if err != nil {
		t.Fatalf("decodeFilterImageDataURI() error = %v", err)
	}
	if img == nil || release == nil {
		t.Fatalf("decoded image=%T release=%v, want image and release callback", img, release != nil)
	}
	got := color.NRGBAModel.Convert(img.At(img.Bounds().Dx()/2, img.Bounds().Dy()/2)).(color.NRGBA)
	if got.G < 190 || got.R > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("embedded SVG pixel = %#v, want opaque green", got)
	}
	if budget.usedEmbeddedSVGBytes != 0 || budget.embeddedSVGDepth != 0 {
		t.Fatalf("source accounting after decode: bytes=%d depth=%d", budget.usedEmbeddedSVGBytes, budget.embeddedSVGDepth)
	}
	if budget.usedPixels == 0 {
		t.Fatal("embedded SVG raster did not reserve temporary pixels")
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestValidateFilterImageDataURIAcceptsEmbeddedSVGDocument(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1" fill="red"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	if err := validateFilterImageDataURI(uri); err != nil {
		t.Fatalf("validateFilterImageDataURI() rejected embedded SVG: %v", err)
	}
}

func TestValidateFilterImageDataURIRejectsNestedImageInEmbeddedSVG(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg"><image href="data:image/png;base64,AA==" width="1" height="1"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	err := validateFilterImageDataURI(uri)
	if err == nil || !strings.Contains(err.Error(), "nested image references are disabled") {
		t.Fatalf("validateFilterImageDataURI() error = %v, want nested image rejection", err)
	}
}

func TestRenderFeImageWithEmbeddedSVGDataURI(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1" viewBox="0 0 2 1"><rect width="2" height="1" fill="#0066ff"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs><filter id="f" x="0" y="0" width="4" height="4" filterUnits="userSpaceOnUse">
			<feImage href="` + uri + `" x="0" y="0" width="4" height="4" preserveAspectRatio="none"/>
		</filter></defs>
		<rect width="4" height="4" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render() with embedded SVG feImage: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 240 || got.R > 20 || got.G > 120 || got.A < 240 {
		t.Fatalf("rendered feImage pixel = %#v, want opaque blue", got)
	}
}
