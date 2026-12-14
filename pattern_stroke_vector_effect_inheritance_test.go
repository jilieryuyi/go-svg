package svg2image

import "testing"

func TestPatternStrokeDoesNotInheritNonScalingVectorEffect(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="30" viewBox="0 0 30 30">
		<defs>
			<pattern id="solid-red" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<g vector-effect="non-scaling-stroke" transform="scale(2,3)">
			<path d="M2 4 L10 4" fill="none" stroke="url(#solid-red)" stroke-width="2"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 30, Height: 30})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	insideScaledStroke := img.RGBAAt(10, 10)
	if insideScaledStroke.R < 240 || insideScaledStroke.G > 15 || insideScaledStroke.B > 15 || insideScaledStroke.A < 240 {
		t.Errorf("Pattern stroke should use the ordinary transformed child stroke geometry because vector-effect is not inherited, got %#v", insideScaledStroke)
	}
}
