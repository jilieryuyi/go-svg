package svg2image

import (
	"image"
	"image/color"
	"testing"
)

// --- Consolidated from filter_feimage_nested_svg_omitted_dimensions_render_test.go ---
// When a referenced nested SVG omits width and height, its viewport defaults
// to the containing viewport rather than collapsing to an empty surface.
func TestFeImageReferencedNestedSVGOmittedDimensionsUseContainingViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" viewBox="0 0 12 10" preserveAspectRatio="none">
				<rect x="0" y="0" width="12" height="10" fill="teal"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="0" y="0" width="12" height="10" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	teal := color.NRGBA{G: 128, B: 128, A: 255}
	for _, point := range [][2]int{{0, 0}, {6, 5}, {11, 9}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != teal {
			t.Errorf("omitted-dimension nested SVG pixel at %v = %#v, want %#v", point, got, teal)
		}
	}
}

// --- Consolidated from filter_feimage_nested_svg_overflow_render_test.go ---
// The referenced SVG fragment's viewport overflow policy must be preserved
// when feImage renders the fragment into its primitive surface.
func TestFeImageReferencedNestedSVGClipsOverflowByDefault(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="4" height="4">
				<rect x="-2" y="-2" width="8" height="8" fill="red"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="6" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	red := color.NRGBA{R: 255, A: 255}
	for _, point := range [][2]int{{3, 3}, {8, 6}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != red {
			t.Errorf("inside nested SVG viewport at %v = %#v, want %#v", point, got, red)
		}
	}
	for _, point := range [][2]int{{1, 4}, {10, 4}, {5, 1}, {5, 8}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got.A != 0 {
			t.Errorf("outside nested SVG viewport at %v = %#v, want transparent", point, got)
		}
	}
}

// overflow=visible on the referenced nested SVG must allow its child to paint
// beyond the nested viewport, while remaining inside the feImage surface.
func TestFeImageReferencedNestedSVGOverflowVisible(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="4" height="4" overflow="visible">
				<rect x="-2" y="-2" width="8" height="8" fill="blue"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="6" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	blue := color.NRGBA{B: 255, A: 255}
	for _, point := range [][2]int{{1, 4}, {10, 4}, {5, 1}, {5, 8}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != blue {
			t.Errorf("overflow-visible pixel at %v = %#v, want %#v", point, got, blue)
		}
	}
}

// --- Consolidated from filter_feimage_nested_svg_percentage_viewport_render_test.go ---
// Percentage dimensions on a referenced nested SVG resolve against the
// containing SVG viewport, independently of the feImage primitive's size.
func TestFeImageReferencedNestedSVGPercentageViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="50%" height="50%"
				viewBox="0 0 6 5" preserveAspectRatio="none">
				<rect x="0" y="0" width="6" height="5" fill="orange"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="6" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	orange := color.NRGBA{R: 255, G: 165, A: 255}
	// The nested SVG's 50% dimensions resolve to 6x5 user units. Its
	// viewBox therefore maps the full child rectangle without letterboxing.
	for _, point := range [][2]int{{3, 3}, {6, 5}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != orange {
			t.Errorf("percentage nested viewport pixel at %v = %#v, want %#v", point, got, orange)
		}
	}
}

// --- Consolidated from filter_feimage_nested_svg_transform_render_test.go ---
// The referenced nested SVG's transform must compose with the feImage
// placement transform rather than being discarded at the fragment boundary.
func TestFeImageReferencedNestedSVGTransformComposesWithPlacement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="4" height="4"
				transform="translate(1 0)">
				<rect x="0" y="0" width="4" height="4" fill="purple"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="6" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	purple := color.NRGBA{R: 128, B: 128, A: 255}
	for _, point := range [][2]int{{4, 4}, {5, 4}, {9, 7}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != purple {
			t.Errorf("transformed nested SVG pixel at %v = %#v, want %#v", point, got, purple)
		}
	}
	// Without the nested translate(1 0), this left-edge pixel would be
	// painted. Its transparency makes the transform observable.
	if got := color.NRGBAModel.Convert(img.At(3, 4)).(color.NRGBA); got.A != 0 {
		t.Fatalf("pixel before translated fragment = %#v, want transparent", got)
	}
}

// --- Consolidated from filter_feimage_nested_svg_viewport_render_test.go ---
// A referenced nested svg keeps its own viewBox and preserveAspectRatio
// mapping when feImage places it into the primitive's viewport.
func TestFeImageReferencedNestedSVGViewBoxMeet(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<svg id="fragment" x="0" y="0" width="8" height="8"
				viewBox="0 0 16 8" preserveAspectRatio="xMidYMid meet">
				<rect x="0" y="0" width="16" height="8" fill="lime"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="12" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="8"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="12" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if inside.G < 200 || inside.R > 40 || inside.B > 40 || inside.A < 240 {
		t.Fatalf("nested SVG viewBox content pixel = %#v, want opaque lime", inside)
	}
	// A 2:1 viewBox fitted with meet into an 8x8 viewport leaves
	// two transparent rows above and below the 8x4 painted content.
	for _, point := range []image.Point{image.Pt(5, 2), image.Pt(5, 9)} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested SVG letterbox pixel at %v = %#v, want transparent", point, got)
		}
	}
}
