package svg2image

import (
	"image/color"
	"testing"
)

func TestUseXLinkHrefFallbackWithAlternatePrefix(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink" width="2" height="2" viewBox="0 0 2 2">
		<defs>
			<rect id="target" width="2" height="2" fill="blue"/>
		</defs>
		<use legacy:href="#target"/>
	</svg>`)
	img, err := Render(src, Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.RGBAModel.Convert(img.At(0, 0)).(color.RGBA)
	if want := (color.RGBA{B: 255, A: 255}); got != want {
		t.Fatalf("rendered pixel = %#v, want %#v", got, want)
	}
}

func TestUseForeignHrefCannotOverrideSVGHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign" width="2" height="2" viewBox="0 0 2 2">
		<defs>
			<rect id="svg-target" width="2" height="2" fill="blue"/>
			<rect id="foreign-target" width="2" height="2" fill="red"/>
		</defs>
		<use href="#svg-target" foreign:href="#foreign-target"/>
	</svg>`)
	img, err := Render(src, Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.RGBAModel.Convert(img.At(0, 0)).(color.RGBA)
	if want := (color.RGBA{B: 255, A: 255}); got != want {
		t.Fatalf("rendered pixel = %#v, want %#v", got, want)
	}
}

func TestUseForeignHrefAloneDoesNotResolveReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign" width="2" height="2" viewBox="0 0 2 2">
		<defs><rect id="target" width="2" height="2" fill="red"/></defs>
		<use foreign:href="#target"/>
	</svg>`)
	img, err := Render(src, Options{Width: 2, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.RGBAModel.Convert(img.At(0, 0)).(color.RGBA)
	if want := (color.RGBA{}); got != want {
		t.Fatalf("rendered pixel = %#v, want transparent %#v", got, want)
	}
}
