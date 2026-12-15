package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestFeCompositeNamedEmptyInputDoesNotWidenOtherNamedSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
	<defs>
		<filter id="f" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse"
			x="0" y="0" width="2" height="1">
			<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="narrow"/>
			<feFlood flood-color="blue" x="1" y="0" width="0" height="1" result="empty"/>
			<feComposite in="narrow" in2="empty" operator="over"/>
		</filter>
	</defs>
	<rect x="0" y="0" width="2" height="1" fill="none" filter="url(#f)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feComposite with an empty named input: %v", err)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("pixel in non-empty input region = %#v, want opaque red", got)
	}
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel outside non-empty input region = %#v, want transparent", got)
	}
}

func TestFeCompositeInputRegionIsOperatorIndependent(t *testing.T) {
	operators := []string{"over", "in", "out", "atop", "xor", "arithmetic"}
	narrow := image.Rect(0, 0, 1, 1)
	for _, operator := range operators {
		t.Run(operator, func(t *testing.T) {
			primitive := &svgNode{
				name: "feComposite",
				attrs: map[string]string{
					"in": "narrow",
					"in2": "empty",
					"operator": operator,
				},
			}
			got := filterPrimitiveInputRegion(
				primitive,
				image.Rect(0, 0, 2, 1),
				image.Rect(0, 0, 2, 1),
				map[string]image.Rectangle{"narrow": narrow, "empty": {}},
			)
			if got != narrow {
				t.Fatalf("operator %q input region = %v, want %v", operator, got, narrow)
			}
		})
	}
}

func TestTwoInputPrimitiveRegionsPreserveEmptyAndUnknownReferences(t *testing.T) {
	current := image.Rect(0, 0, 2, 1)
	filterRegion := current
	narrow := image.Rect(0, 0, 1, 1)
	tests := []struct {
		name string
		primitive string
		in string
		in2 string
		named map[string]image.Rectangle
		want image.Rectangle
	}{
		{
			name: "blend empty second input",
			primitive: "feBlend",
			in: "narrow",
			in2: "empty",
			named: map[string]image.Rectangle{"narrow": narrow, "empty": {}},
			want: narrow,
		},
		{
			name: "displacement map empty second input",
			primitive: "feDisplacementMap",
			in: "narrow",
			in2: "empty",
			named: map[string]image.Rectangle{"narrow": narrow, "empty": {}},
			want: narrow,
		},
		{
			name: "empty named input is not treated as missing",
			primitive: "feBlend",
			in: "empty",
			in2: "missing",
			named: map[string]image.Rectangle{"empty": {}},
			want: image.Rectangle{},
		},
		{
			name: "unresolved names retain current fallback",
			primitive: "feDisplacementMap",
			in: "missing-a",
			in2: "missing-b",
			named: map[string]image.Rectangle{},
			want: current,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive := &svgNode{
				name: tt.primitive,
				attrs: map[string]string{"in": tt.in, "in2": tt.in2},
			}
			got := filterPrimitiveInputRegion(primitive, current, filterRegion, tt.named)
			if got != tt.want {
				t.Fatalf("%s input region = %v, want %v", tt.primitive, got, tt.want)
			}
		})
	}
}

func TestTwoInputPrimitiveRegionsIncludeBackgroundInputs(t *testing.T) {
	filterRegion := image.Rect(0, 0, 3, 2)
	narrow := image.Rect(0, 0, 1, 1)
	tests := []struct {
		name string
		primitive string
		backgroundInput string
	}{
		{name: "blend BackgroundImage", primitive: "feBlend", backgroundInput: "BackgroundImage"},
		{name: "blend BackgroundAlpha", primitive: "feBlend", backgroundInput: "BackgroundAlpha"},
		{name: "displacement BackgroundImage", primitive: "feDisplacementMap", backgroundInput: "BackgroundImage"},
		{name: "displacement BackgroundAlpha", primitive: "feDisplacementMap", backgroundInput: "BackgroundAlpha"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive := &svgNode{
				name: tt.primitive,
				attrs: map[string]string{"in": "narrow", "in2": tt.backgroundInput},
			}
			got := filterPrimitiveInputRegion(
				primitive,
				image.Rect(0, 0, 1, 1),
				filterRegion,
				map[string]image.Rectangle{"narrow": narrow},
			)
			if got != filterRegion {
				t.Fatalf("%s input region = %v, want filter region %v", tt.primitive, got, filterRegion)
			}
		})
	}
}
