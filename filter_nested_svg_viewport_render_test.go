package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterOutputRespectsNestedViewportOverflow(t *testing.T) {
	render := func(overflow, transform string) *image.RGBA {
		t.Helper()
		overflowAttr := ""
		if overflow != "" {
			overflowAttr = ` overflow="` + overflow + `"`
		}
		transformAttr := ""
		if transform != "" {
			transformAttr = ` transform="` + transform + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
			<defs>
				<filter id="f" filterUnits="userSpaceOnUse" x="-2" y="-2" width="14" height="14">
					<feFlood flood-color="red"/>
				</filter>
			</defs>
			<svg x="4" y="2" width="6" height="6" viewBox="0 0 6 6"` + overflowAttr + transformAttr + `>
				<rect x="-2" y="-2" width="10" height="10" filter="url(#f)"/>
			</svg>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 12
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(overflow=%q, transform=%q) error = %v", overflow, transform, err)
		}
		return img
	}

	hidden := render("", "")
	for _, point := range [][2]int{{4, 2}, {7, 5}, {9, 7}} {
		got := hidden.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
			t.Errorf("default-overflow nested viewport interior at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{3, 5}, {10, 5}, {7, 8}} {
		if got := hidden.RGBAAt(point[0], point[1]); got.A != 0 {
			t.Errorf("default-overflow nested viewport exterior at %v = %#v, want transparent", point, got)
		}
	}

	translatedHidden := render("", "translate(2 1)")
	if got := translatedHidden.RGBAAt(7, 5); got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
		t.Errorf("translated default-overflow viewport interior = %#v, want opaque red", got)
	}
	if got := translatedHidden.RGBAAt(5, 5); got.A != 0 {
		t.Errorf("translated default-overflow exterior = %#v, want transparent", got)
	}

	visible := render("visible", "")
	if got := visible.RGBAAt(3, 5); got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
		t.Errorf("overflow=visible exterior pixel = %#v, want opaque red", got)
	}
	translatedVisible := render("visible", "translate(2 1)")
	if got := translatedVisible.RGBAAt(5, 5); got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
		t.Errorf("translated overflow=visible exterior = %#v, want opaque red", got)
	}
}


func TestSVGFilterOutputRespectsRotatedNestedViewportOverflow(t *testing.T) {
	render := func(overflow string) *image.RGBA {
		t.Helper()
		overflowAttr := ""
		if overflow != "" {
			overflowAttr = ` overflow="` + overflow + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
			<defs>
				<filter id="f" filterUnits="userSpaceOnUse" x="-2" y="-2" width="14" height="14">
					<feFlood flood-color="red"/>
				</filter>
			</defs>
			<svg x="4" y="2" width="6" height="4" viewBox="0 0 6 4"
				transform="rotate(90 7 4)"` + overflowAttr + `>
				<rect x="-2" y="-2" width="10" height="10" filter="url(#f)"/>
			</svg>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 12
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(rotated nested viewport, overflow=%q): %v", overflow, err)
		}
		return img
	}

	hidden := render("")
	if got := hidden.RGBAAt(7, 3); got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
		t.Errorf("rotated viewport interior = %#v, want opaque red", got)
	}
	if got := hidden.RGBAAt(4, 4); got.A != 0 {
		t.Errorf("outside rotated viewport = %#v, want transparent", got)
	}

	visible := render("visible")
	if got := visible.RGBAAt(4, 4); got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
		t.Errorf("overflow=visible outside rotated viewport = %#v, want opaque red", got)
	}
}


func TestSVGFilterOutputRespectsRotatedNestedViewportUnderTranslatedParent(t *testing.T) {
	render := func(overflow string) *image.RGBA {
		t.Helper()
		overflowAttr := ""
		if overflow != "" {
			overflowAttr = ` overflow="` + overflow + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="14" viewBox="0 0 18 14">
			<defs>
				<filter id="f" filterUnits="userSpaceOnUse" x="-2" y="-2" width="14" height="14">
					<feFlood flood-color="red"/>
				</filter>
			</defs>
			<g transform="translate(2 1)">
				<svg x="4" y="2" width="6" height="4" viewBox="0 0 6 4"
					transform="rotate(90 7 4)"` + overflowAttr + `>
					<rect x="-2" y="-2" width="10" height="10" filter="url(#f)"/>
				</svg>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 18, 14
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(transformed parent, overflow=%q): %v", overflow, err)
		}
		return img
	}

	hidden := render("")
	if got := hidden.RGBAAt(9, 4); got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
		t.Errorf("pixel inside parent-transformed rotated viewport = %#v, want opaque red", got)
	}
	if got := hidden.RGBAAt(6, 4); got.A != 0 {
		t.Errorf("pixel outside parent-transformed rotated viewport = %#v, want transparent", got)
	}

	visible := render("visible")
	if got := visible.RGBAAt(6, 4); got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
		t.Errorf("overflow=visible outside parent-transformed rotated viewport = %#v, want opaque red", got)
	}
}


func TestSVGFilterOutputRespectsNonCommutingNestedViewportTransforms(t *testing.T) {
	render := func(overflow string) *image.RGBA {
		t.Helper()
		overflowAttr := ""
		if overflow != "" {
			overflowAttr = ` overflow="` + overflow + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="16" viewBox="0 0 18 16">
			<defs>
				<filter id="f" filterUnits="userSpaceOnUse" x="-2" y="-2" width="14" height="14">
					<feFlood flood-color="red"/>
				</filter>
			</defs>
			<g transform="rotate(90 12 0)">
				<svg x="4" y="2" width="6" height="4" viewBox="0 0 6 4"
					transform="translate(2 1)"` + overflowAttr + `>
					<rect x="-2" y="-2" width="10" height="10" filter="url(#f)"/>
				</svg>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 18, 16
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(non-commuting nested viewport transforms, overflow=%q): %v", overflow, err)
		}
		return img
	}

	hidden := render("")
	if got := hidden.RGBAAt(7, 8); got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
		t.Errorf("interior pixel after parent rotation and child translation = %#v, want opaque red", got)
	}
	if got := hidden.RGBAAt(4, 8); got.A != 0 {
		t.Errorf("pixel outside composed viewport = %#v, want transparent", got)
	}

	visible := render("visible")
	if got := visible.RGBAAt(4, 8); got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
		t.Errorf("overflow=visible outside composed viewport = %#v, want opaque red", got)
	}
}


func TestSVGFilterMaskAndClipComposeAtNestedViewportBoundary(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="-2" y="-2" width="14" height="10">
				<feFlood flood-color="red"/>
			</filter>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="0" y="0" width="6" height="4">
				<rect x="0" y="0" width="6" height="4" fill="white"/>
			</mask>
			<clipPath id="c" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="0" width="4" height="4"/>
			</clipPath>
		</defs>
		<svg x="4" y="2" width="6" height="4" viewBox="0 0 6 4">
			<rect x="-2" y="-2" width="10" height="10"
				filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
		</svg>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(filter + mask + clip at nested viewport): %v", err)
	}

	inside := img.RGBAAt(5, 3)
	if inside.R < 240 || inside.A < 240 || inside.G > 10 || inside.B > 10 {
		t.Errorf("intersection of Filter output, Mask, and clipPath = %#v, want opaque red", inside)
	}
	if got := img.RGBAAt(4, 3); got.A != 0 {
		t.Errorf("pixel excluded by clipPath = %#v, want transparent", got)
	}
	if got := img.RGBAAt(9, 3); got.A != 0 {
		t.Errorf("pixel outside mask/clip intersection = %#v, want transparent", got)
	}
	if got := img.RGBAAt(10, 3); got.A != 0 {
		t.Errorf("pixel outside nested SVG viewport = %#v, want transparent", got)
	}
}


func TestSVGFilterMaskAndClipComposeAtTranslatedNestedViewportBoundary(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="14">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="-2" y="-2" width="14" height="10"><feFlood flood-color="red"/></filter>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="6" height="4"><rect x="0" y="0" width="6" height="4" fill="white"/></mask>
			<clipPath id="c" clipPathUnits="userSpaceOnUse"><rect x="1" y="0" width="4" height="4"/></clipPath>
		</defs>
		<g transform="translate(2 1)">
			<svg x="4" y="2" width="6" height="4" viewBox="0 0 6 4">
				<rect x="-2" y="-2" width="10" height="10" filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
			</svg>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 18, 14
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render(translated Filter + Mask + clip at nested viewport): %v", err) }
	inside := img.RGBAAt(7, 4)
	if inside.R < 240 || inside.A < 240 || inside.G > 10 || inside.B > 10 { t.Errorf("translated effect intersection = %#v, want opaque red", inside) }
	if got := img.RGBAAt(6, 4); got.A != 0 { t.Errorf("translated pixel excluded by clipPath = %#v, want transparent", got) }
	if got := img.RGBAAt(11, 4); got.A != 0 { t.Errorf("translated pixel outside mask/clip intersection = %#v, want transparent", got) }
	if got := img.RGBAAt(12, 4); got.A != 0 { t.Errorf("translated pixel outside nested SVG viewport = %#v, want transparent", got) }
}


func TestSVGFilterMaskAndClipComposeAtRotatedNestedViewportBoundary(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="16">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="-2" y="-2" width="14" height="10"><feFlood flood-color="red"/></filter>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="6" height="4"><rect x="0" y="0" width="6" height="4" fill="white"/></mask>
			<clipPath id="c" clipPathUnits="userSpaceOnUse"><rect x="1" y="0" width="4" height="4"/></clipPath>
		</defs>
		<g transform="rotate(90 12 0)">
			<svg x="4" y="2" width="6" height="4" viewBox="0 0 6 4">
				<rect x="-2" y="-2" width="10" height="10" filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
			</svg>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 18, 16
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render(rotated Filter + Mask + clip at nested viewport): %v", err) }
	inside := img.RGBAAt(8, 6)
	if inside.R < 240 || inside.A < 240 || inside.G > 10 || inside.B > 10 { t.Errorf("rotated effect intersection = %#v, want opaque red", inside) }
	if got := img.RGBAAt(9, 4); got.A != 0 { t.Errorf("rotated pixel excluded by clipPath = %#v, want transparent", got) }
	if got := img.RGBAAt(8, 11); got.A != 0 { t.Errorf("rotated pixel outside nested viewport = %#v, want transparent", got) }
}
