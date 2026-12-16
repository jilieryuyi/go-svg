package svg2image

import (
	"bytes"
	"image"
	"testing"
)

// --- Consolidated from filter_unresolved_named_input_region_additional_render_test.go ---
func TestSVGFilterMergeForwardInputRegionMatchesOmittedCurrentInput(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inAttr := ""
		if input != "" {
			inAttr = ` in="` + input + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
			<defs><filter id="merge-forward" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="far"/>
				<feFlood flood-color="blue" x="7" y="1" width="2" height="2"/>
				<feMerge result="combined"><feMergeNode` + inAttr + `/><feMergeNode in="far"/></feMerge>
				<feOffset in="combined" dx="0" dy="0" result="preserved"/>
				<feFlood flood-color="green" result="defined-later"/>
				<feOffset in="preserved" dx="0" dy="0"/>
			</filter></defs>
			<rect width="12" height="6" fill="white" filter="url(#merge-forward)"/>
		</svg>`
		img, err := Render([]byte(svg), Options{Width: 12, Height: 6})
		if err != nil {
			t.Fatalf("Render(merge input %q): %v", input, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	forward := render("defined-later")
	omitted := render("")
	if !bytes.Equal(forward, omitted) {
		t.Fatal("forward feMergeNode input did not match omitted input: expected CURRENT fallback and union of both input regions")
	}
}

func TestSVGFilterCompositeForwardInputRegionMatchesOmittedCurrentInput(t *testing.T) {
	render := func(primaryInput string) []byte {
		t.Helper()
		inAttr := ""
		if primaryInput != "" {
			inAttr = ` in="` + primaryInput + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
			<defs><filter id="composite-forward" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="far"/>
				<feFlood flood-color="blue" x="7" y="1" width="2" height="2"/>
				<feComposite` + inAttr + ` in2="far" operator="over" result="combined"/>
				<feOffset in="combined" dx="0" dy="0" result="preserved"/>
				<feFlood flood-color="green" result="defined-later"/>
				<feOffset in="preserved" dx="0" dy="0"/>
			</filter></defs>
			<rect width="12" height="6" fill="white" filter="url(#composite-forward)"/>
		</svg>`
		img, err := Render([]byte(svg), Options{Width: 12, Height: 6})
		if err != nil {
			t.Fatalf("Render(composite primary input %q): %v", primaryInput, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	forward := render("defined-later")
	omitted := render("")
	if !bytes.Equal(forward, omitted) {
		t.Fatal("forward feComposite primary input did not match omitted input: expected CURRENT fallback and union of both input regions")
	}
}

// --- Consolidated from filter_unresolved_named_input_region_displacement_test.go ---
func TestFilterPrimitiveInputRegionDisplacementMapForwardInputFallsBackToCurrent(t *testing.T) {
	filterRegion := image.Rect(0, 0, 20, 20)
	current := image.Rect(2, 3, 6, 8)
	far := image.Rect(12, 11, 16, 15)
	primitive := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"in": "future", "in2": "far"}}
	got := filterPrimitiveInputRegion(primitive, current, filterRegion, map[string]image.Rectangle{"far": far})
	if want := current.Union(far); got != want {
		t.Fatalf("displacement map input region = %v, want CURRENT fallback union %v", got, want)
	}
}

func TestSVGFilterDisplacementMapForwardInputRegionMatchesOmittedCurrentInput(t *testing.T) {
	render := func(primaryInput string) []byte {
		t.Helper()
		inAttr := ""
		if primaryInput != "" {
			inAttr = ` in="` + primaryInput + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
			<defs><filter id="displacement-forward" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="far"/>
				<feFlood flood-color="blue" x="7" y="1" width="2" height="2"/>
				<feDisplacementMap` + inAttr + ` in2="far" scale="2" xChannelSelector="R" yChannelSelector="G" result="combined"/>
				<feOffset in="combined" dx="0" dy="0" result="preserved"/>
				<feFlood flood-color="green" result="defined-later"/>
				<feOffset in="preserved" dx="0" dy="0"/>
			</filter></defs>
			<rect width="12" height="6" fill="white" filter="url(#displacement-forward)"/>
		</svg>`
		img, err := Render([]byte(svg), Options{Width: 12, Height: 6})
		if err != nil {
			t.Fatalf("Render(displacement map primary input %q): %v", primaryInput, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	forward := render("defined-later")
	omitted := render("")
	if !bytes.Equal(forward, omitted) {
		t.Fatal("forward feDisplacementMap primary input did not match omitted input: expected CURRENT fallback and union of both input regions")
	}
}

// --- Consolidated from filter_unresolved_named_input_region_render_test.go ---
func TestSVGFilterBlendForwardInputRegionMatchesOmittedCurrentInput(t *testing.T) {
	render := func(primaryInput string) []byte {
		t.Helper()
		inAttr := ""
		if primaryInput != "" {
			inAttr = ` in="` + primaryInput + `"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
			<defs><filter id="forward-region" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="6" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="far"/>
				<feFlood flood-color="blue" x="7" y="1" width="2" height="2"/>
				<feBlend` + inAttr + ` in2="far" mode="normal" result="combined"/>
				<feOffset in="combined" dx="0" dy="0" result="preserved"/>
				<feFlood flood-color="green" result="defined-later"/>
				<feOffset in="preserved" dx="0" dy="0"/>
			</filter></defs>
			<rect width="12" height="6" fill="white" filter="url(#forward-region)"/>
		</svg>`
		img, err := Render([]byte(svg), Options{Width: 12, Height: 6})
		if err != nil {
			t.Fatalf("Render(primary input %q): %v", primaryInput, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	forward := render("defined-later")
	omitted := render("")
	if !bytes.Equal(forward, omitted) {
		t.Fatal("forward primary input did not match omitted input: expected CURRENT fallback and union of both input regions")
	}
}

// --- Consolidated from filter_unresolved_named_input_region_test.go ---
func TestFilterPrimitiveInputRegionUnresolvedNamedInputFallsBackToCurrent(t *testing.T) {
	filterRegion := image.Rect(0, 0, 20, 20)
	current := image.Rect(2, 3, 6, 8)
	far := image.Rect(12, 11, 16, 15)
	named := map[string]image.Rectangle{"far": far}

	tests := []struct {
		name string
		primitive *svgNode
		want image.Rectangle
	}{
		{
			name: "unresolved primary blend input and named second input",
			primitive: &svgNode{name: "feBlend", attrs: map[string]string{"in": "future", "in2": "far"}},
			want: current.Union(far),
		},
		{
			name: "named primary input and unresolved second blend input",
			primitive: &svgNode{name: "feBlend", attrs: map[string]string{"in": "far", "in2": "future"}},
			want: far.Union(current),
		},
		{
			name: "unresolved merge node alongside named result",
			primitive: &svgNode{name: "feMerge", children: []*svgNode{
				{name: "feMergeNode", attrs: map[string]string{"in": "far"}},
				{name: "feMergeNode", attrs: map[string]string{"in": "future"}},
			}},
			want: far.Union(current),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterPrimitiveInputRegion(tt.primitive, current, filterRegion, named); got != tt.want {
				t.Fatalf("filterPrimitiveInputRegion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterPrimitiveInputRegionDefinedEmptyNamedInputDoesNotFallback(t *testing.T) {
	filterRegion := image.Rect(0, 0, 20, 20)
	current := image.Rect(2, 3, 6, 8)
	named := map[string]image.Rectangle{
		"empty": {},
		"far": image.Rect(12, 11, 16, 15),
	}
	primitive := &svgNode{name: "feBlend", attrs: map[string]string{"in": "empty", "in2": "far"}}
	want := named["far"]
	if got := filterPrimitiveInputRegion(primitive, current, filterRegion, named); got != want {
		t.Fatalf("defined empty result region = %v, want %v (must not fall back to CURRENT)", got, want)
	}
}
