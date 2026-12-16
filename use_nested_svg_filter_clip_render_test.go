package svg2image

import "testing"

func TestUseSymbolViewportComposesNestedSVGFilterAndClipPath(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<symbol id="filtered-icon" viewBox="0 0 4 4" preserveAspectRatio="none">
				<svg x="0" y="0" width="4" height="4" viewBox="0 0 4 4">
					<defs>
						<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
							<feFlood flood-color="red"/>
						</filter>
						<clipPath id="left-half" clipPathUnits="userSpaceOnUse">
							<rect x="0" y="0" width="2" height="4"/>
						</clipPath>
					</defs>
					<rect x="0" y="0" width="4" height="4" filter="url(#f)" clip-path="url(#left-half)"/>
				</svg>
			</symbol>
		</defs>
		<use href="#filtered-icon" x="4" y="2" width="8" height="8"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{4, 2}, {6, 5}, {7, 9}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
			t.Errorf("pixel inside instantiated filtered/clipped viewport at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{3, 5}, {8, 5}, {11, 5}, {6, 10}, {12, 5}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("pixel outside instantiated filtered/clipped viewport at %v = %#v, want transparent", point, got)
		}
	}
}
