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
