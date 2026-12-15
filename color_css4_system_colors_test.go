package svg2image

import "testing"

// CSS Color 4 system colors depend on the user agent's color-scheme and
// environment. The renderer has no such context, so they must not silently
// resolve to host-platform colors or arbitrary hard-coded values.
func TestParseCSSSystemColorsFailClosedWithoutColorSchemeContext(t *testing.T) {
	modern := []string{
		"AccentColor", "AccentColorText", "ActiveText", "ButtonBorder",
		"ButtonFace", "ButtonText", "Canvas", "CanvasText", "Field",
		"FieldText", "GrayText", "Highlight", "HighlightText", "LinkText",
		"Mark", "MarkText", "SelectedItem", "SelectedItemText", "VisitedText",
	}
	legacy := []string{
		"ActiveBorder", "ActiveCaption", "AppWorkspace", "Background",
		"CaptionText", "InactiveBorder", "InactiveCaption",
		"InactiveCaptionText", "InfoBackground", "InfoText", "Menu",
		"MenuText", "Scrollbar", "ThreeDDarkShadow", "ThreeDFace",
		"ThreeDHighlight", "ThreeDLightShadow", "ThreeDShadow", "Window",
		"WindowFrame", "WindowText",
	}

	for _, keyword := range append(modern, legacy...) {
		t.Run(keyword, func(t *testing.T) {
			if got := parseColor(keyword); got != nil {
				t.Fatalf("parseColor(%q) = %#v; want nil without an explicit system color context", keyword, got)
			}
			// CSS keywords are ASCII case-insensitive.
			mixed := "cAnVaS"
			if keyword != "Canvas" {
				mixed = keyword
			}
			if got := parseColor(mixed); got != nil {
				t.Fatalf("parseColor(%q) = %#v; want nil without an explicit system color context", mixed, got)
			}
		})
	}
}
