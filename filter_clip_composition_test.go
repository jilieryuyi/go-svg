package svg2image

import "testing"

func TestFilterBlurIsClippedAfterFiltering(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<filter id="blur"><feGaussianBlur stdDeviation="1"/></filter>
			<clipPath id="clip"><rect x="2" y="2" width="3" height="4"/></clipPath>
		</defs>
		<rect x="2" y="2" width="6" height="4" fill="red"
			filter="url(#blur)" clip-path="url(#clip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	inside := img.RGBAAt(3, 3)
	outside := img.RGBAAt(5, 3)
	if inside.R < 100 || inside.A < 100 {
		t.Fatalf("filtered content inside clip should remain visible: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("blurred pixels must not escape the clip path: %#v", outside)
	}
}

func TestFilterIsAppliedBeforeAlphaMask(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<filter id="blur"><feGaussianBlur stdDeviation="1"/></filter>
			<mask id="left" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="12" height="8">
				<rect x="0" y="0" width="5" height="8" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="6" height="4" fill="blue"
			filter="url(#blur)" mask="url(#left)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	inside := img.RGBAAt(3, 3)
	outside := img.RGBAAt(6, 3)
	if inside.B < 80 || inside.A < 80 {
		t.Fatalf("filtered content inside mask should remain visible: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("filtered pixels outside mask must remain transparent: %#v", outside)
	}
}
