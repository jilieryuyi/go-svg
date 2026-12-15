package svg2image

import "testing"

func renderSVGFilterNoEffectColorInterpolation(t *testing.T, primitive string) []byte {
	t.Helper()
	var body string
	switch primitive {
	case "feFlood":
		body = `<feFlood flood-color="#806040" flood-opacity=".75"/>`
	case "feTile":
		body = `<feTile in="SourceGraphic"/>`
	case "feImage":
		body = `<feImage href="#imageSource" x="0" y="0" width="6" height="6" preserveAspectRatio="none"/>`
	default:
		t.Fatalf("unknown no-effect primitive %q", primitive)
	}
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="6">
		<defs><rect id="imageSource" x="0" y="0" width="6" height="6" fill="#806040"/>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="6"
				color-interpolation-filters="` + "sRGB" + `">` + body + `</filter></defs>
		<rect x="0" y="0" width="6" height="6" fill="#204060" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 6, Height: 6})
	if err != nil {
		t.Fatalf("Render(%s): %v", primitive, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGFilterNoEffectColorInterpolationExceptions(t *testing.T) {
	for _, primitive := range []string{"feFlood", "feTile", "feImage"} {
		t.Run(primitive, func(t *testing.T) {
			srgb := renderSVGFilterNoEffectColorInterpolation(t, primitive)
			// Rebuild the fixture with linearRGB and compare. The helper's
			// source is otherwise identical, so a changed pixel would reveal
			// an illicit generic color-space conversion around this primitive.
			var body string
			switch primitive {
			case "feFlood":
				body = `<feFlood flood-color="#806040" flood-opacity=".75"/>`
			case "feTile":
				body = `<feTile in="SourceGraphic"/>`
			case "feImage":
				body = `<feImage href="#imageSource" x="0" y="0" width="6" height="6" preserveAspectRatio="none"/>`
			}
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="6">
				<defs><rect id="imageSource" x="0" y="0" width="6" height="6" fill="#806040"/>
					<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="6"
						color-interpolation-filters="linearRGB">` + body + `</filter></defs>
				<rect x="0" y="0" width="6" height="6" fill="#204060" filter="url(#f)"/>
			</svg>`)
			img, err := Render(source, Options{Width: 6, Height: 6})
			if err != nil {
				t.Fatalf("Render(%s, linearRGB): %v", primitive, err)
			}
			linear := append([]byte(nil), img.Pix...)
			if len(srgb) != len(linear) {
				t.Fatalf("pixel buffers differ in length: sRGB=%d linearRGB=%d", len(srgb), len(linear))
			}
			for i := range srgb {
				if srgb[i] != linear[i] {
					t.Fatalf("%s unexpectedly responds to color-interpolation-filters at byte %d: sRGB=%d linearRGB=%d", primitive, i, srgb[i], linear[i])
				}
			}
		})
	}
}
