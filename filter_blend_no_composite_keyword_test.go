package svg2image

import (
	"fmt"
	"testing"
)

func TestSVGBlendNoCompositeRequiresExactKeyword(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{name: "leading whitespace", value: " no-composite"},
		{name: "trailing whitespace", value: "no-composite "},
		{name: "different casing", value: "No-Composite"},
		{name: "different casing mixed", value: "NO-COMPOSITE"},
		{name: "unknown keyword", value: "composite"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
				<defs>
					<filter id="exact-keyword" filterUnits="userSpaceOnUse" x="0" y="0" width="3" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="source"/>
						<feFlood flood-color="blue" flood-opacity="0.5" x="1" y="1" width="1" height="1" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="multiply" no-composite="%s"/>
					</filter>
				</defs>
				<rect width="3" height="3" fill="white" filter="url(#exact-keyword)"/>
			</svg>`, tc.value)

			img, err := Render([]byte(source), Options{Width: 3, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			got := img.RGBAAt(1, 1)
			want := [4]uint8{64, 0, 64, 191}
			values := [4]uint8{got.R, got.G, got.B, got.A}
			for channel := range values {
				delta := int(values[channel]) - int(want[channel])
				if delta < 0 {
					delta = -delta
				}
				if delta > 4 {
					t.Errorf("channel %d = %d, want %d ± 4 (pixel %#v)", channel, values[channel], want[channel], got)
				}
			}
		})
	}
}
