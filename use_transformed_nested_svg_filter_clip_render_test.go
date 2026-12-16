package svg2image

import "testing"

func TestTransformedUseSymbolViewportComposesNestedSVGFilterAndClipPath(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="14" viewBox="0 0 18 14">
		<defs>
			<symbol id="filtered-icon" viewBox="0 0 4 4" preserveAspectRatio="none">
				<svg width="4" height="4" viewBox="0 0 4 4">
					<defs>
						<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
							<feFlood flood-color="red"/>
						</filter>
						<clipPath id="left-half" clipPathUnits="userSpaceOnUse">
							<rect width="2" height="4"/>
						</clipPath>
					</defs>
					<rect width="4" height="4" filter="url(#f)" clip-path="url(#left-half)"/>
				</svg>
			</symbol>
		</defs>
		<use href="#filtered-icon" x="4" y="2" width="8" height="8" transform="translate(2 1)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 18, 14
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{6, 3}, {8, 6}, {9, 10}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
			t.Errorf("pixel inside transformed use/filter/clip viewport at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{5, 6}, {10, 6}, {13, 6}, {8, 11}, {14, 6}, {4, 6}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("pixel outside transformed use/filter/clip viewport at %v = %#v, want transparent", point, got)
		}
	}
}


func TestDirectAndUseNestedSVGFilterMaskClipRenderingParity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="10" viewBox="0 0 18 10">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="-2" y="-2" width="10" height="8"><feFlood flood-color="red"/></filter>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="6" height="4"><rect width="6" height="4" fill="white"/></mask>
			<clipPath id="c" clipPathUnits="userSpaceOnUse"><rect x="1" y="0" width="4" height="4"/></clipPath>
			<symbol id="fixture" viewBox="0 0 6 4" preserveAspectRatio="none">
				<svg width="6" height="4" viewBox="0 0 6 4">
					<rect x="-2" y="-2" width="10" height="8" filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
				</svg>
			</symbol>
		</defs>
		<svg x="1" y="2" width="6" height="4" viewBox="0 0 6 4">
			<rect x="-2" y="-2" width="10" height="8" filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
		</svg>
		<use href="#fixture" x="10" y="2" width="6" height="4"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 18, 10
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render(direct and use nested SVG effects): %v", err) }

	for y := 2; y < 6; y++ {
		for x := 1; x < 7; x++ {
			direct := img.RGBAAt(x, y)
			instanced := img.RGBAAt(x+9, y)
			if direct != instanced {
				t.Errorf("direct pixel (%d,%d) = %#v, use pixel (%d,%d) = %#v; want parity", x, y, direct, x+9, y, instanced)
			}
		}
	}
}
