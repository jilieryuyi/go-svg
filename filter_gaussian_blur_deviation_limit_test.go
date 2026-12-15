package svg2image

import (
	"strings"
	"testing"
)

func TestSVGGaussianBlurDeviationLimitAtPublicRenderBoundary(t *testing.T) {
	render := func(deviation string) error {
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs><filter id="bounded-blur" filterUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<feGaussianBlur stdDeviation="` + deviation + `"/>
			</filter></defs>
			<rect width="2" height="2" fill="red" filter="url(#bounded-blur)"/>
		</svg>`)
		_, err := Render(source, Options{Width: 2, Height: 2})
		return err
	}

	if err := render("64"); err != nil {
		t.Fatalf("Render(stdDeviation=64) error = %v, want accepted boundary", err)
	}
	for _, deviation := range []string{"64.0001", "65", "1e300"} {
		t.Run(deviation, func(t *testing.T) {
			err := render(deviation)
			if err == nil || !strings.Contains(err.Error(), "blur deviation exceeds limit") {
				t.Fatalf("Render(stdDeviation=%s) error = %v, want blur deviation limit error", deviation, err)
			}
		})
	}
}
