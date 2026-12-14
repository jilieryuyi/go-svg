package svg2image

import "testing"

func TestPatternStrokePreservesNonScalingStrokeGeometry(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="30" viewBox="0 0 30 30">
		<defs>
			<pattern id="solid-red" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<path d="M2 4 L10 4" transform="scale(2,3)" fill="none"
			stroke="url(#solid-red)" stroke-width="2" vector-effect="non-scaling-stroke"/>
	</svg>`)
	img, err := Render(src, Options{Width: 30, Height: 30})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	inside := img.RGBAAt(10, 11)
	if inside.R < 240 || inside.G > 15 || inside.B > 15 || inside.A < 240 {
		t.Errorf("non-scaling Pattern stroke should retain its red paint inside the host-space stroke, got %#v", inside)
	}

	outside := img.RGBAAt(10, 10)
	if outside.A != 0 {
		t.Errorf("non-scaling Pattern stroke should not expand with the parent transform, got %#v outside its host-space width", outside)
	}
}
