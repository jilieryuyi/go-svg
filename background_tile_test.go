package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

// --- Consolidated from background_alpha_tile_input_region_test.go ---
func TestBackgroundAlphaFeTileUsesFullFilterRegionAfterNarrowIntermediate(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="tile-background-alpha" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="4">
				<feFlood flood-color="lime" x="0" y="0" width="2" height="2"
					result="narrow-intermediate"/>
				<feTile in="BackgroundAlpha" x="0" y="0" width="8" height="4"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="1" y="1" width="1" height="1" fill="lime"/>
			<rect x="0" y="0" width="8" height="4" fill="blue"
				filter="url(#tile-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha feTile fixture: %v", err)
	}

	// BackgroundAlpha is also a built-in filter input. Its tile source must
	// retain the complete filter region, not the preceding 2x2 CURRENT result.
	if got, want := dst.RGBAAt(1, 1), (color.RGBA{A: 255}); got != want {
		t.Fatalf("original backdrop alpha mark = %#v, want %#v", got, want)
	}
	for _, point := range [][2]int{{3, 1}, {5, 1}, {1, 3}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("BackgroundAlpha feTile pixel (%d,%d) = %#v, want transparent; source region must not inherit the narrow prior primitive", point[0], point[1], got)
		}
	}
}

// --- Consolidated from background_image_tile_input_region_test.go ---
func TestBackgroundImageFeTileUsesFullFilterRegionAfterNarrowIntermediate(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="tile-background" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="4">
				<feFlood flood-color="lime" x="0" y="0" width="2" height="2"
					result="narrow-intermediate"/>
				<feTile in="BackgroundImage" x="0" y="0" width="8" height="4"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="1" y="1" width="1" height="1" fill="lime"/>
			<rect x="0" y="0" width="8" height="4" fill="blue"
				filter="url(#tile-background)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundImage feTile fixture: %v", err)
	}

	// The preceding feFlood narrows CURRENT to 2x2. BackgroundImage is a
	// built-in filter input, however, so feTile must use the complete 8x4
	// filter region as its source tile rather than repeating that intermediate.
	if got, want := dst.RGBAAt(1, 1), (color.RGBA{G: 255, A: 255}); got != want {
		t.Fatalf("original backdrop mark = %#v, want %#v", got, want)
	}
	for _, point := range [][2]int{{3, 1}, {5, 1}, {1, 3}} {
		if got := dst.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("BackgroundImage feTile pixel (%d,%d) = %#v, want transparent; source region must not inherit the narrow prior primitive", point[0], point[1], got)
		}
	}
}

// --- Consolidated from background_feimage_contextual_pattern_fetile_dual_inputs_test.go ---
func TestFeImageNestedPatternFeTileReadsBothBackgroundInputsInPrivateScope(t *testing.T) {
	render := func(t *testing.T, readBackground bool) *image.RGBA {
		t.Helper()
		nestedFilter, nestedFilterRef := "", ""
		if readBackground {
			nestedFilter = `<filter id="nested-pattern-tiled-background">
				<feTile in="BackgroundImage" result="tiled-backdrop"/>
				<feBlend in="SourceGraphic" in2="tiled-backdrop" mode="multiply"
					result="image-combined"/>
				<feComposite in="image-combined" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			nestedFilterRef = `filter="url(#nested-pattern-tiled-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs>
				<pattern id="feimage-tiled-context-pattern" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" x="0" y="0" width="2" height="2">
					<rect x="0" y="0" width="0.25" height="1" fill="red" opacity="0.5"/>
				</pattern>
				` + nestedFilter + `
				<svg id="feimage-tiled-context-target" x="0" y="0" width="4" height="4"
					viewBox="0 0 4 4" overflow="hidden" enable-background="new">
					<rect x="0" y="0" width="4" height="4"
						fill="url(#feimage-tiled-context-pattern)"/>
					<rect x="0" y="0" width="4" height="4" fill="blue" ` + nestedFilterRef + `/>
				</svg>
				<filter id="nested-tiled-context-image" filterUnits="userSpaceOnUse"
					x="0" y="0" width="8" height="8">
					<feImage href="#feimage-tiled-context-target" x="0" y="0" width="8" height="8"/>
				</filter>
			</defs>
			<rect x="0" y="0" width="8" height="8" fill="blue"
				filter="url(#nested-tiled-context-image)"/>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feImage nested Pattern feTile/background fixture (readBackground=%t): %v", readBackground, err)
		}
		return dst
	}

	withBackgroundReads := render(t, true)
	withoutBackgroundReads := render(t, false)
	changedMarks, unchangedGaps := 0, 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, plain := withBackgroundReads.RGBAAt(x, y), withoutBackgroundReads.RGBAAt(x, y)
			if x%4 < 2 {
				if got == plain {
					t.Errorf("nested feImage Pattern mark at (%d,%d) did not reflect tiled dual-background Filter: %#v", x, y, got)
				} else {
					changedMarks++
				}
			} else if got != plain {
				t.Errorf("nested feImage Pattern gap at (%d,%d) changed under tiled dual-background Filter: %#v -> %#v", x, y, plain, got)
			} else {
				unchangedGaps++
			}
		}
	}
	if changedMarks == 0 {
		t.Fatal("nested feImage Pattern Filter using feTile and both background inputs changed no Pattern marks")
	}
	if unchangedGaps == 0 {
		t.Fatal("fixture did not exercise transparent nested Pattern gaps")
	}
}

// --- Consolidated from background_pattern_fetile_dual_input_generation_refresh_test.go ---
func TestPatternContentFeTileRefreshesBothBackgroundInputsAfterBackdropChanges(t *testing.T) {
	render := func(t *testing.T, mutateBackdrop bool) *image.RGBA {
		t.Helper()
		mutation := ""
		if mutateBackdrop {
			mutation = `<rect width="2" height="2" fill="white"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="pattern-background-tile">
					<feTile in="BackgroundImage" result="tiled-image"/>
					<feComposite in="SourceGraphic" in2="tiled-image" operator="in"
						result="image-gated"/>
					<feComposite in="image-gated" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<pattern id="tile-filtered-pattern" patternUnits="userSpaceOnUse"
					x="0" y="0" width="2" height="2">
					<rect width="2" height="2" fill="blue"
						filter="url(#pattern-background-tile)"/>
				</pattern>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="url(#tile-filtered-pattern)"/>
				` + mutation + `
				<rect width="2" height="2" fill="url(#tile-filtered-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render Pattern feTile BackgroundImage/BackgroundAlpha refresh fixture (mutation=%t): %v", mutateBackdrop, err)
		}
		return dst
	}

	withoutMutation := render(t, false)
	withMutation := render(t, true)
	before, after := withoutMutation.RGBAAt(0, 0), withMutation.RGBAAt(0, 0)
	if before == after {
		t.Fatalf("Pattern-content feTile Filter reused identical output after backdrop generation changed: %#v", after)
	}
	if after.B < 240 || after.A < 240 {
		t.Fatalf("Pattern-content feTile Filter after opaque backdrop = %#v, want opaque blue output", after)
	}
}
