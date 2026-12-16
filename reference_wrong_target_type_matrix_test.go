package svg2image

import (
	"errors"
	"testing"
)

func TestWrongTypeClipPathReferenceIsIgnored(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><linearGradient id="wrong"><stop offset="0" stop-color="red"/></linearGradient></defs>
		<rect width="4" height="4" fill="blue" clip-path="url(#wrong)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil { t.Fatalf("wrong-type clip-path should be ignored: %v", err) }
	got := img.RGBAAt(2, 2)
	if got.B < 240 || got.R > 10 || got.A < 240 { t.Fatalf("wrong-type clip-path changed target rendering: %#v", got) }
}

func TestWrongTypeMaskReferenceReturnsUnsupportedElement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><clipPath id="wrong"><rect width="4" height="4"/></clipPath></defs>
		<rect width="4" height="4" fill="blue" mask="url(#wrong)"/>
	</svg>`)
	_, err := Render(src, Options{Width: 4, Height: 4})
	if !errors.Is(err, ErrUnsupportedElement) { t.Fatalf("wrong-type mask reference error = %v, want ErrUnsupportedElement", err) }
}

func TestWrongTypeFilterReferenceReturnsUnsupportedElement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><mask id="wrong"><rect width="4" height="4" fill="white"/></mask></defs>
		<rect width="4" height="4" fill="blue" filter="url(#wrong)"/>
	</svg>`)
	_, err := Render(src, Options{Width: 4, Height: 4})
	if !errors.Is(err, ErrUnsupportedElement) { t.Fatalf("wrong-type filter reference error = %v, want ErrUnsupportedElement", err) }
}
