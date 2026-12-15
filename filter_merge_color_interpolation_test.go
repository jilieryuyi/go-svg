package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestSVGFilterFeMergeDefaultsToLinearRGBAndHonorsSRGBOverride(t *testing.T) {
	render := func(t *testing.T, filterAttrs string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="merge-color-space" ` + filterAttrs + `>
					<feFlood flood-color="red" flood-opacity="0.5" result="bottom"/>
					<feFlood flood-color="blue" flood-opacity="0.5" result="top"/>
					<feMerge>
						<feMergeNode in="bottom"/>
						<feMergeNode in="top"/>
					</feMerge>
				</filter>
			</defs>
			<rect width="2" height="2" fill="white" filter="url(#merge-color-space)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feMerge with filter attributes %q: %v", filterAttrs, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	defaultOutput := render(t, "")
	explicitLinear := render(t, `color-interpolation-filters="linearRGB"`)
	explicitSRGB := render(t, `color-interpolation-filters="sRGB"`)
	if defaultOutput != explicitLinear {
		t.Fatalf("default feMerge output = %v, explicit linearRGB = %v; default must be linearRGB", defaultOutput, explicitLinear)
	}
	if defaultOutput == explicitSRGB {
		t.Fatalf("default feMerge output unexpectedly matches sRGB: %v; fixture must distinguish interpolation spaces", defaultOutput)
	}
}

func TestSVGFilterFeMergeValidatesColorInterpolationForEmptyRegion(t *testing.T) {
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "0", "height": "0",
		},
		children: []*svgNode{{
			name: "feMerge",
			attrs: map[string]string{"color-interpolation-filters": "display-p3"},
			children: []*svgNode{{name: "feMergeNode"}},
		}},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	err := applySVGFilter(
		dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"filter": filter},
		make(map[string]bool), make(map[string]bool),
		&temporarySurfaceBudget{}, "filter",
	)
	if err == nil {
		t.Fatal("applySVGFilter() accepted invalid feMerge color interpolation in an empty region")
	}
}
