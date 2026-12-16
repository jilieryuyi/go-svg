package svg2image

import (
	"testing"
)

// --- Consolidated from filter_named_result_chain_test.go ---
func TestSVGFilterColorMatrixCanReadEarlierNamedComponentTransferResult(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feComponentTransfer result="adjusted">
				<feFuncR type="gamma" exponent="2"/>
			</feComponentTransfer>
			<feFlood flood-color="white" result="intermediate"/>
			<feColorMatrix in="adjusted" type="saturate" values="0"/>
		</filter></defs>
		<rect width="8" height="8" fill="#804020" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render named-result filter chain: %v", err)
	}

	got := img.RGBAAt(4, 4)
	// Gamma transforms only red: (128,64,32) -> approximately (64,64,32).
	// The subsequent zero-saturation matrix reads that named result, not the
	// intervening white flood, and produces an opaque gray near 62.
	if got.R < 59 || got.R > 65 || got.G != got.R || got.B != got.R || got.A != 255 {
		t.Fatalf("named-result color-matrix output = %#v, want opaque neutral gray near 62", got)
	}
}

// --- Consolidated from filter_named_result_default_primitive_region_render_test.go ---
func TestSVGFilterNamedResultPropagatesDefaultPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="2">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="2" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="2" y="0" width="1" height="2" result="narrow"/>
				<feColorMatrix in="narrow" type="matrix" values="1 0 0 0 0  0 1 0 0 0  0 0 1 0 0  0 0 0 1 0"/>
			</filter>
		</defs>
		<rect width="5" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			got := img.RGBAAt(x, y)
			if x == 2 {
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Errorf("named-result pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside inherited primitive subregion (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// --- Consolidated from filter_named_result_distinct_subregions_render_test.go ---
func TestSVGFilterNamedResultsPreserveDistinctPrimitiveSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="5">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="5"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" x="1" y="1" width="2" height="3" result="left"/>
			<feFlood flood-color="blue" x="6" y="1" width="2" height="3" result="right"/>
			<feMerge>
				<feMergeNode in="left"/>
				<feMergeNode in="right"/>
			</feMerge>
		</filter></defs>
		<rect width="9" height="5" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 5})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			if y >= 1 && y < 4 && x >= 1 && x < 3 {
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Fatalf("left result pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if y >= 1 && y < 4 && x >= 6 && x < 8 {
				if got.B < 240 || got.R > 8 || got.G > 8 || got.A < 240 {
					t.Fatalf("right result pixel (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside merged named subregions", x, y, got)
			}
		}
	}
}

// --- Consolidated from filter_named_result_redefinition_subregion_render_test.go ---
// Reusing a result name replaces both its pixels and its primitive subregion.
// A later consumer of that name must see the most recently defined result.
func TestSVGFilterNamedResultRedefinitionReplacesSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="result-redefinition" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="1" result="reused"/>
				<feFlood flood-color="blue" x="5" y="1" width="2" height="1" result="reused"/>
				<feColorMatrix in="reused" type="saturate" values="0"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#result-redefinition)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			insideLatest := x >= 5 && x < 7 && y == 1
			if insideLatest {
				// Saturation zero converts the latest blue result to opaque gray.
				if got.R < 15 || got.R > 25 || got.G < 15 || got.G > 25 ||
					got.B < 15 || got.B > 25 || got.A < 240 {
					t.Errorf("latest named-result pixel (%d,%d) = %#v, want opaque dark gray", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside latest named-result subregion (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// --- Consolidated from filter_named_subregion_primitive_chain_render_test.go ---
// A named result must carry its inherited subregion through a chain of
// single-input primitives before a later two-input primitive unions it.
func TestSVGFilterNamedSubregionPropagatesThroughPrimitiveChain(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="3">
		<defs>
			<filter id="named-region-chain" filterUnits="userSpaceOnUse"
				x="0" y="0" width="9" height="3" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="1" result="seed"/>
				<feColorMatrix in="seed" type="saturate" values="1" result="stage-one"/>
				<feColorMatrix in="stage-one" type="saturate" values="1" result="stage-two"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="1" result="other"/>
				<feComposite in="stage-two" in2="other" operator="over"/>
			</filter>
		</defs>
		<rect width="9" height="3" fill="white" filter="url(#named-region-chain)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 9, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 9; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x >= 1 && x < 3:
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Errorf("chained named result pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case y == 1 && x >= 6 && x < 8:
				if got.B < 240 || got.R > 8 || got.G > 8 || got.A < 240 {
					t.Errorf("second input pixel (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside propagated input union (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}
