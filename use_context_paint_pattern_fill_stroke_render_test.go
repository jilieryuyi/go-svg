package svg2image

import (
	"image/color"
	"testing"
)

func TestUseContextFillResolvesPatternPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<g id="shape"><rect width="6" height="3" fill="context-fill"/></g>
		</defs>
		<use href="#shape" fill="url(#paint)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(3, 1)).(color.NRGBA)
	if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("context-fill Pattern pixel = %#v, want opaque red", got)
	}
}

func TestUseContextStrokeResolvesPatternPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect width="2" height="2" fill="blue"/>
			</pattern>
			<g id="shape">
				<rect x="1" y="1" width="5" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
			</g>
		</defs>
		<use href="#shape" stroke="url(#paint)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 5
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(3, 1)).(color.NRGBA)
	if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 200 {
		t.Fatalf("context-stroke Pattern pixel = %#v, want opaque blue", got)
	}
}

func TestNestedUseContextFillPreservesPatternPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="nested-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="2" height="4" fill="red"/>
			</pattern>
			<g id="nested-pattern-leaf">
				<rect width="8" height="4" fill="context-fill"/>
			</g>
			<g id="nested-pattern-wrapper">
				<use href="#nested-pattern-leaf"/>
			</g>
		</defs>
		<use href="#nested-pattern-wrapper" fill="url(#nested-context-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render(nested use context-fill Pattern): %v", err)
	}
	for _, x := range []int{0, 1, 4, 5} {
		got := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("nested context-fill Pattern at x=%d = %#v, want opaque red", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		got := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested context-fill Pattern gap at x=%d = %#v, want transparent", x, got)
		}
	}
}

func TestNestedUseContextStrokePreservesPatternPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<pattern id="nested-context-stroke-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="2" height="4" fill="blue"/>
			</pattern>
			<g id="nested-pattern-stroke-leaf">
				<path d="M0 2 H8" fill="none" stroke="context-stroke" stroke-width="1"/>
			</g>
			<g id="nested-pattern-stroke-wrapper">
				<use href="#nested-pattern-stroke-leaf"/>
			</g>
		</defs>
		<use href="#nested-pattern-stroke-wrapper" stroke="url(#nested-context-stroke-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render(nested use context-stroke Pattern): %v", err)
	}
	for _, x := range []int{0, 1, 4, 5} {
		got := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
		if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 200 {
			t.Errorf("nested context-stroke Pattern at x=%d = %#v, want opaque blue", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		got := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested context-stroke Pattern gap at x=%d = %#v, want transparent", x, got)
		}
	}
}

func TestNestedUseContextFillPatternTracksTranslatedInstance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4">
		<defs>
			<pattern id="translated-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="2" height="4" fill="red"/>
			</pattern>
			<g id="translated-pattern-leaf"><rect width="8" height="4" fill="context-fill"/></g>
			<g id="translated-pattern-wrapper"><use href="#translated-pattern-leaf"/></g>
		</defs>
		<use href="#translated-pattern-wrapper" transform="translate(2 0)"
			fill="url(#translated-context-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render(translated nested context-fill Pattern): %v", err)
	}
	for _, x := range []int{2, 3, 6, 7} {
		got := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("translated nested Pattern at x=%d = %#v, want opaque red", x, got)
		}
	}
	for _, x := range []int{4, 5, 8, 9} {
		got := color.NRGBAModel.Convert(img.At(x, 2)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("translated nested Pattern gap at x=%d = %#v, want transparent", x, got)
		}
	}
}

func TestNestedUseContextStrokePatternTracksRotatedInstance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="12">
		<defs>
			<pattern id="rotated-context-stroke-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="2" height="4" fill="blue"/>
			</pattern>
			<g id="rotated-pattern-stroke-leaf">
				<path d="M0 0 H8" fill="none" stroke="context-stroke" stroke-width="1"/>
			</g>
			<g id="rotated-pattern-stroke-wrapper">
				<use href="#rotated-pattern-stroke-leaf"/>
			</g>
		</defs>
		<use href="#rotated-pattern-stroke-wrapper" transform="translate(8 1) rotate(90)"
			stroke="url(#rotated-context-stroke-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 12})
	if err != nil {
		t.Fatalf("Render(rotated nested context-stroke Pattern): %v", err)
	}
	for _, y := range []int{1, 2, 5, 6} {
		got := color.NRGBAModel.Convert(img.At(7, y)).(color.NRGBA)
		if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 200 {
			t.Errorf("rotated nested Pattern stroke at y=%d = %#v, want opaque blue", y, got)
		}
	}
	for _, y := range []int{3, 4, 7, 8} {
		got := color.NRGBAModel.Convert(img.At(7, y)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("rotated nested Pattern stroke gap at y=%d = %#v, want transparent", y, got)
		}
	}
}
