package svg2image

import (
	"fmt"
	"image"
	"strings"
	"testing"
)

func TestBackgroundAlphaSiblingSnapshotsAdvanceAfterEachCompletedFilter(t *testing.T) {
	filters := []string{
		`<filter id="stage"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter>`,
	}
	for stages, want := range []uint8{128, 192, 240, 255} {
		t.Run(fmt.Sprintf("completed_stages_%d", stages), func(t *testing.T) {
			var siblings strings.Builder
			for i := 0; i < stages; i++ {
				siblings.WriteString(`<rect width="1" height="1" fill="lime" filter="url(#stage)"/>`)
			}
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
				<defs>%s</defs><g enable-background="new">
					<rect width="1" height="1" fill="red" opacity="0.5"/>
					%s
				</g></svg>`, strings.Join(filters, ""), siblings.String())

			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
				t.Fatalf("render %d completed BackgroundAlpha stages: %v", stages, err)
			}
			if got := dst.RGBAAt(0, 0).A; got < want-2 || got > want+2 {
				t.Fatalf("alpha after %d completed stages = %d, want approximately %d", stages, got, want)
			}
		})
	}
}
