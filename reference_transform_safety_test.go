package svg2image

import "testing"

func TestUseTranslationRejectsNestedTransformOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
	<defs><rect id="shape" width="1" height="1"/></defs>
	<g transform="translate(1e308 0)"><use href="#shape" x="1e308"/></g>
	</svg>`)
	_, err := Render(src, Options{Width: 10, Height: 10})
	if err == nil {
		t.Fatal("Render() error = nil, want nested use transform overflow error")
	}
}

func TestClipPathTransformRejectsCompositionOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
	<defs><clipPath id="clip" transform="translate(1e308 0)"><rect width="1" height="1"/></clipPath></defs>
	<g transform="translate(1e308 0)"><rect width="1" height="1" fill="red" clip-path="url(#clip)"/></g>
	</svg>`)
	_, err := Render(src, Options{Width: 10, Height: 10})
	if err == nil {
		t.Fatal("Render() error = nil, want clip transform composition overflow error")
	}
}

func TestMaskTransformRejectsCompositionOverflow(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
	<defs><mask id="mask" maskUnits="userSpaceOnUse" x="-1e308" y="0" width="1" height="1" maskContentUnits="userSpaceOnUse" transform="translate(1e308 0)"><rect width="1" height="1" fill="white"/></mask></defs>
	<g transform="translate(1e308 0)"><rect width="1" height="1" fill="red" mask="url(#mask)"/></g>
	</svg>`)
	_, err := Render(src, Options{Width: 10, Height: 10})
	if err == nil {
		t.Fatal("Render() error = nil, want mask transform composition overflow error")
	}
}
