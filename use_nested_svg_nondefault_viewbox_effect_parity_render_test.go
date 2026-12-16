package svg2image

import "testing"

// The symbol establishes a non-1:1 viewBox-to-use viewport mapping. The
// direct nested SVG is the equivalent viewport; translating both instances
// keeps the comparison focused on use shadow-tree coordinate propagation.
func TestTransformedUseNonDefaultSymbolViewBoxMatchesDirectNestedSVGEffects(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="14" viewBox="0 0 30 14">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="-1" y="-1" width="14" height="6">
				<feFlood flood-color="red"/>
			</filter>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse"
				x="0" y="0" width="12" height="4">
				<rect width="12" height="4" fill="white"/>
			</mask>
			<clipPath id="c" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="0" width="8" height="4"/>
			</clipPath>
			<symbol id="fixture" viewBox="0 0 12 4" preserveAspectRatio="xMidYMid meet">
				<svg width="12" height="4" viewBox="0 0 12 4">
					<rect x="-1" y="-1" width="14" height="6"
						filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
				</svg>
			</symbol>
		</defs>
		<svg x="1" y="2" width="8" height="6" viewBox="0 0 12 4"
			preserveAspectRatio="xMidYMid meet" transform="translate(2 1)">
			<rect x="-1" y="-1" width="14" height="6"
				filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
		</svg>
		<use href="#fixture" x="15" y="2" width="8" height="6"
			transform="translate(2 1)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 30, 14
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(direct and transformed symbol use with non-default viewBox): %v", err)
	}

	// The two viewport origins differ by 14 device pixels. Compare the full
	// nominal viewport, including letterboxed and effect-clipped pixels.
	for y := 2; y < 8; y++ {
		for x := 1; x < 9; x++ {
			direct := img.RGBAAt(x+2, y+1)
			instanced := img.RGBAAt(x+16, y+1)
			if direct != instanced {
				t.Errorf("direct pixel (%d,%d) = %#v, transformed use pixel (%d,%d) = %#v; want parity",
					x+2, y+1, direct, x+16, y+1, instanced)
			}
		}
	}
}

// Test that non-commuting affine operations on the viewport are propagated
// identically by direct nested SVG content and a symbol instantiated by use.
func TestNonCommutingAffineUseMatchesDirectNestedSVGEffects(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="-1" y="-1" width="14" height="6"><feFlood flood-color="red"/></filter>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="12" height="4"><rect width="12" height="4" fill="white"/></mask>
			<clipPath id="c" clipPathUnits="userSpaceOnUse"><rect x="2" width="8" height="4"/></clipPath>
			<symbol id="fixture" viewBox="0 0 12 4" preserveAspectRatio="xMidYMid meet">
				<svg width="12" height="4" viewBox="0 0 12 4">
					<rect x="-1" y="-1" width="14" height="6" filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
				</svg>
			</symbol>
		</defs>
		<svg x="1" y="3" width="8" height="6" viewBox="0 0 12 4"
			preserveAspectRatio="xMidYMid meet" transform="rotate(17 4 2) skewX(12) translate(1 0)">
			<rect x="-1" y="-1" width="14" height="6" filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
		</svg>
		<use href="#fixture" x="15" y="3" width="8" height="6"
			transform="rotate(17 4 2) skewX(12) translate(1 0)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 36, 24
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(non-commuting affine direct/use parity): %v", err)
	}
	for y := 0; y < 14; y++ {
		for x := 0; x < 10; x++ {
			direct := img.RGBAAt(x+1, y+3)
			instanced := img.RGBAAt(x+15, y+3)
			if direct != instanced {
				t.Errorf("direct pixel (%d,%d) = %#v, use pixel (%d,%d) = %#v; want parity",
					x+1, y+3, direct, x+15, y+3, instanced)
			}
		}
	}
}

// Verify that slice alignment and its cropped viewport region are equivalent
// when the same nested SVG content is instantiated through symbol/use.
func TestUseSymbolViewBoxSliceAlignmentMatchesDirectNestedSVGEffects(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16" viewBox="0 0 32 16">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="-1" y="-1" width="14" height="6"><feFlood flood-color="red"/></filter>
			<mask id="m" maskUnits="userSpaceOnUse" maskContentUnits="userSpaceOnUse" x="0" y="0" width="12" height="4"><rect width="12" height="4" fill="white"/></mask>
			<clipPath id="c" clipPathUnits="userSpaceOnUse"><rect x="2" width="8" height="4"/></clipPath>
			<symbol id="fixture" viewBox="0 0 12 4" preserveAspectRatio="xMaxYMax slice">
				<svg width="12" height="4" viewBox="0 0 12 4">
					<rect x="-1" y="-1" width="14" height="6" filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
				</svg>
			</symbol>
		</defs>
		<svg x="1" y="2" width="8" height="6" viewBox="0 0 12 4" preserveAspectRatio="xMaxYMax slice">
			<rect x="-1" y="-1" width="14" height="6" filter="url(#f)" mask="url(#m)" clip-path="url(#c)"/>
		</svg>
		<use href="#fixture" x="15" y="2" width="8" height="6"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 32, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(slice direct/use parity): %v", err)
	}
	for y := 2; y < 8; y++ {
		for x := 1; x < 9; x++ {
			direct := img.RGBAAt(x, y)
			instanced := img.RGBAAt(x+14, y)
			if direct != instanced {
				t.Errorf("slice direct pixel (%d,%d) = %#v, use pixel (%d,%d) = %#v; want parity",
					x, y, direct, x+14, y, instanced)
			}
		}
	}
}
