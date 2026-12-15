package svg2image

import (
	"fmt"
	"testing"
)

func TestSVGBlendNoCompositeTransparentAndOpaqueBoundaries(t *testing.T) {
	tests := []struct {
		name          string
		sourceOpacity string
		backOpacity   string
		wantOverlapA  uint8
		wantSourceA   uint8
	}{
		{name: "transparent source over opaque backdrop", sourceOpacity: "0", backOpacity: "1", wantOverlapA: 0, wantSourceA: 0},
		{name: "opaque source over transparent backdrop", sourceOpacity: "1", backOpacity: "0", wantOverlapA: 255, wantSourceA: 255},
	}
	for _, tc := range tests {
		for _, colorSpace := range []string{"sRGB", "linearRGB"} {
			t.Run(tc.name+"/"+colorSpace, func(t *testing.T) {
				source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="3">
				<defs>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="%s">
						<feFlood flood-color="#40A0E0" flood-opacity="%s" x="1" y="1" width="3" height="1" result="source"/>
						<feFlood flood-color="#E08020" flood-opacity="%s" x="2" y="1" width="3" height="1" result="backdrop"/>
						<feBlend in="source" in2="backdrop" mode="screen" no-composite="no-composite"/>
					</filter>
				</defs>
				<rect width="6" height="3" fill="white" filter="url(#f)"/>
			</svg>`, colorSpace, tc.sourceOpacity, tc.backOpacity)
				img, err := Render([]byte(source), Options{Width: 6, Height: 3})
				if err != nil {
					t.Fatalf("Render() error = %v", err)
				}
				sourceOnly := img.RGBAAt(1, 1)
				overlap := img.RGBAAt(2, 1)
				backdropOnly := img.RGBAAt(4, 1)
				if sourceOnly.A != tc.wantSourceA {
					t.Errorf("source-only alpha = %d, want %d (pixel %#v)", sourceOnly.A, tc.wantSourceA, sourceOnly)
				}
				if overlap.A != tc.wantOverlapA {
					t.Errorf("overlap alpha = %d, want %d (pixel %#v)", overlap.A, tc.wantOverlapA, overlap)
				}
				if backdropOnly.A != 0 {
					t.Errorf("backdrop-only alpha = %d, want 0 (pixel %#v)", backdropOnly.A, backdropOnly)
				}
				if tc.wantOverlapA == 255 && (overlap.R > overlap.A || overlap.G > overlap.A || overlap.B > overlap.A) {
					t.Errorf("opaque overlap is not a valid premultiplied pixel: %#v", overlap)
				}
			})
		}
	}
}
