package svg2image

import (
	"strings"
	"testing"
)

func TestSVGFilterRejectsRecursiveFeImageFragment(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<filter id="recursive" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8">
				<feImage href="#recursive" x="0" y="0" width="8" height="8"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="red" filter="url(#recursive)"/>
	</svg>`

	_, err := Render([]byte(source), Options{Width: 8, Height: 8})
	if err == nil || !strings.Contains(err.Error(), "cyclic SVG feImage reference") {
		t.Fatalf("Render() error = %v, want cyclic feImage reference error", err)
	}
}

func TestSVGFilterRejectsMixedFeImageUseReferenceCycle(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<g id="fragment">
				<use href="#bridge"/>
			</g>
			<g id="bridge">
				<feImage href="#fragment" x="0" y="0" width="8" height="8"/>
			</g>
			<filter id="mixed-cycle" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8">
				<feImage href="#fragment" x="0" y="0" width="8" height="8"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="red" filter="url(#mixed-cycle)"/>
	</svg>`

	_, err := Render([]byte(source), Options{Width: 8, Height: 8})
	if err == nil || !strings.Contains(err.Error(), "cyclic SVG feImage reference") {
		t.Fatalf("Render() error = %v, want mixed feImage/use cycle error", err)
	}
}
