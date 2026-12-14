package svg2image

import "testing"

func TestPatternHrefDescriptiveChildrenInheritContentButDrawableChildrenReplaceIt(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="descriptive" href="#base">
				<title>Inherited drawing remains active</title>
				<desc>Descriptive children do not replace paint content</desc>
				<metadata>metadata payload</metadata>
			</pattern>
			<pattern id="drawable" href="#base">
				<title>Own drawing replaces inherited drawing</title>
				<rect width="2" height="4" fill="blue"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#descriptive)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#drawable)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if got := img.RGBAAt(1, 2); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("descriptive-only children should inherit the base red drawing, got %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.R > 15 || got.A < 240 {
		t.Fatalf("own drawable child should replace inherited content with blue, got %#v", got)
	}
	if got := img.RGBAAt(7, 2); got.A != 0 {
		t.Fatalf("replacing content should not retain the inherited full-tile red rectangle, got %#v", got)
	}
}


func TestPatternHrefMultiLevelShadowContentUsesNearestNonDescriptiveTemplate(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base">
				<title>Middle has no drawable children</title>
				<metadata>Descriptive content does not replace base drawing</metadata>
			</pattern>
			<pattern id="leaf" href="#middle"/>
			<pattern id="override" href="#base">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
			<pattern id="leaf-override" href="#override"/>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#leaf)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#leaf-override)"/>
		<rect x="8" y="0" width="4" height="4" fill="url(#base)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Errorf("leaf should recursively clone base content through descriptive-only middle, got %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.R > 15 || got.A < 240 {
		t.Errorf("leaf should clone nearest template with drawable content, got %#v", got)
	}
	if got := img.RGBAAt(7, 2); got.A != 0 {
		t.Errorf("nearest template's own content should replace base content, got %#v", got)
	}
	if got := img.RGBAAt(9, 2); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Errorf("base template should remain independently renderable, got %#v", got)
	}
}
