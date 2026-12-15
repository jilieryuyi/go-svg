package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterLightingValidationRunsBeforeEmptyRegionSkip(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f" x="0" y="0" width="0" height="0">
			<feDiffuseLighting surfaceScale="-1"><fePointLight x="1"/></feDiffuseLighting>
		</filter></defs>
		<rect width="4" height="4" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	_, err := Render(src, opts)
	if err == nil || !strings.Contains(err.Error(), "surfaceScale") {
		t.Fatalf("Render error = %v, want lighting surfaceScale validation even for empty region", err)
	}
}
