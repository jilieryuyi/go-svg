package svg2image

import (
	"image"
	"testing"
)

// --- Consolidated from filter_multi_input_empty_peer_subregion_test.go ---
func TestSVGFilterMultiInputRegionsPreserveNonEmptyPeers(t *testing.T) {
	filterRegion := image.Rect(0, 0, 16, 8)
	current := image.Rect(2, 2, 5, 5)
	empty := image.Rectangle{}
	peer := image.Rect(10, 3, 14, 6)

	tests := []struct {
		name      string
		primitive *svgNode
		named     map[string]image.Rectangle
		want      image.Rectangle
	}{
		{
			name: "feBlend",
			primitive: &svgNode{name: "feBlend", attrs: map[string]string{
				"in": "empty", "in2": "peer",
			}},
			named: map[string]image.Rectangle{"empty": empty, "peer": peer},
			want:  peer,
		},
		{
			name: "feComposite",
			primitive: &svgNode{name: "feComposite", attrs: map[string]string{
				"in": "empty", "in2": "peer",
			}},
			named: map[string]image.Rectangle{"empty": empty, "peer": peer},
			want:  peer,
		},
		{
			name: "feDisplacementMap",
			primitive: &svgNode{name: "feDisplacementMap", attrs: map[string]string{
				"in": "empty", "in2": "peer",
			}},
			named: map[string]image.Rectangle{"empty": empty, "peer": peer},
			want:  peer,
		},
		{
			name: "feMerge",
			primitive: &svgNode{name: "feMerge", children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "empty"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "peer"}},
			}},
			named: map[string]image.Rectangle{"empty": empty, "peer": peer},
			want:  peer,
		},
		{
			name: "unresolved input falls back to current",
			primitive: &svgNode{name: "feComposite", attrs: map[string]string{
				"in": "not-defined", "in2": "peer",
			}},
			named: map[string]image.Rectangle{"peer": peer},
			want:  current.Union(peer),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filterPrimitiveInputRegion(tt.primitive, current, filterRegion, tt.named)
			if got != tt.want {
				t.Fatalf("filterPrimitiveInputRegion() = %v, want %v", got, tt.want)
			}
		})
	}
}

// --- Consolidated from filter_multi_input_empty_second_render_test.go ---
func TestSVGMultiInputPrimitiveEmptyNamedIn2KeepsCurrentPixels(t *testing.T) {
	for _, primitive := range []struct {
		name string
		markup string
	}{
		{name: "feBlend", markup: `<feBlend in2="empty"/>`},
		{name: "feComposite", markup: `<feComposite in2="empty" operator="over"/>`},
		{name: "feDisplacementMap", markup: `<feDisplacementMap in2="empty" scale="0"/>`},
	} {
		t.Run(primitive.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
				<defs>
					<filter id="empty-second-input" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="0" x="1" y="1" width="2" height="2" result="empty"/>
						<feFlood flood-color="blue" x="6" y="1" width="2" height="2"/>
						` + primitive.markup + `
					</filter>
				</defs>
				<rect width="9" height="4" fill="white" filter="url(#empty-second-input)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 9, Height: 4})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 9; x++ {
					got := img.RGBAAt(x, y)
					if x >= 6 && x < 8 && y >= 1 && y < 3 {
						if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
							t.Errorf("current input at (%d,%d) = %#v, want opaque blue", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("pixel outside current input region at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}

func TestSVGMultiInputPrimitiveZeroWidthPartialRegionIsEmpty(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
		<defs>
			<filter id="zero-width-multi-input" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
				<feFlood flood-color="blue" x="6" y="1" width="2" height="2"/>
				<feBlend in2="left" x="5" width="0"/>
			</filter>
		</defs>
		<rect width="9" height="4" fill="white" filter="url(#zero-width-multi-input)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 9, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 9; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("pixel at (%d,%d) = %#v, want transparent for zero-width primitive region", x, y, got)
			}
		}
	}
}

// --- Consolidated from filter_multi_input_partial_region_render_test.go ---
func TestSVGMultiInputPrimitiveExplicitXClipsInputRegionUnion(t *testing.T) {
	for _, primitive := range []struct {
		name string
		markup string
	}{
		{
			name: "feBlend",
			markup: `<feBlend in2="left" x="5"/>`,
		},
		{
			name: "feComposite",
			markup: `<feComposite in2="left" operator="arithmetic" k2="1" k3="1" x="5"/>`,
		},
	} {
		t.Run(primitive.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4">
				<defs>
					<filter id="partial-input-union" filterUnits="userSpaceOnUse" x="0" y="0" width="9" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
						<feFlood flood-color="blue" x="6" y="1" width="2" height="2"/>
						` + primitive.markup + `
					</filter>
				</defs>
				<rect width="9" height="4" fill="white" filter="url(#partial-input-union)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 9, Height: 4})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 9; x++ {
					got := img.RGBAAt(x, y)
					if x >= 6 && x < 8 && y >= 1 && y < 3 {
						if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
							t.Errorf("retained current input at (%d,%d) = %#v, want opaque blue", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("pixel outside explicit primitive region at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}

// --- Consolidated from filter_multi_input_subregion_union_render_test.go ---
// TestSVGFilterMergeUnionsNonEmptyInputSubregions exercises the multi-input
// subregion rule through the public Render API. The two inputs occupy disjoint
// regions. Both inputs are named results (not standard inputs), so the default
// output subregion is their tight union.
func TestSVGFilterMergeUnionsNonEmptyInputSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="13" height="9" primitiveUnits="userSpaceOnUse">
			<feFlood x="1" y="1" width="2" height="2" flood-color="red" result="first"/>
			<feFlood x="7" y="5" width="2" height="2" flood-color="blue" result="second"/>
			<feMerge>
				<feMergeNode in="first"/>
				<feMergeNode in="second"/>
			</feMerge>
		</filter></defs>
		<rect x="1" y="1" width="2" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 13, Height: 9})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	for y := 0; y < 9; y++ {
		for x := 0; x < 13; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			switch {
			case x >= 1 && x < 3 && y >= 1 && y < 3:
				if r != 0xffff || g != 0 || b != 0 || a != 0xffff {
					t.Fatalf("first flood island at (%d,%d) = %#04x %#04x %#04x %#04x, want opaque red", x, y, r, g, b, a)
				}
			case x >= 7 && x < 9 && y >= 5 && y < 7:
				if r != 0 || g != 0 || b != 0xffff || a != 0xffff {
					t.Fatalf("second flood island at (%d,%d) = %#04x %#04x %#04x %#04x, want opaque blue", x, y, r, g, b, a)
				}
			default:
				if r != 0 || g != 0 || b != 0 || a != 0 {
					t.Fatalf("unexpected pixel outside input-subregion union at (%d,%d): %#04x %#04x %#04x %#04x", x, y, r, g, b, a)
				}
			}
		}
	}
}

// TestSVGFilterMergeMixedEmptyAndNonEmptyInputSubregions ensures an explicitly
// empty named input does not erase or widen a non-empty named input's subregion.
func TestSVGFilterMergeMixedEmptyAndNonEmptyInputSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="13" height="9">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="13" height="9" primitiveUnits="userSpaceOnUse">
			<feFlood x="7" y="5" width="0" height="2" flood-color="red" result="empty"/>
			<feFlood x="1" y="1" width="2" height="2" flood-color="green" result="visible"/>
			<feMerge>
				<feMergeNode in="empty"/>
				<feMergeNode in="visible"/>
			</feMerge>
		</filter></defs>
		<rect x="1" y="1" width="2" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 13, Height: 9})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	for y := 0; y < 9; y++ {
		for x := 0; x < 13; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if x >= 1 && x < 3 && y >= 1 && y < 3 {
				if r != 0 || g != 0xffff || b != 0 || a != 0xffff {
					t.Fatalf("non-empty input lost at (%d,%d): %#04x %#04x %#04x %#04x", x, y, r, g, b, a)
				}
			} else if r != 0 || g != 0 || b != 0 || a != 0 {
				t.Fatalf("empty input widened merged subregion at (%d,%d): %#04x %#04x %#04x %#04x", x, y, r, g, b, a)
			}
		}
	}
}
