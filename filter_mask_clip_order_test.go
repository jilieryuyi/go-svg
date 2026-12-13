package svg2image

import "testing"

func TestFilterMaskAndClipPathComposeInOrder(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="10">
		<defs>
			<filter id="blur"><feGaussianBlur stdDeviation="1"/></filter>
			<clipPath id="clip"><rect x="2" y="1" width="8" height="8"/></clipPath>
			<mask id="mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="16" height="10">
				<rect x="2" y="1" width="4" height="8" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="10" height="6" fill="red"
			filter="url(#blur)" clip-path="url(#clip)" mask="url(#mask)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	visible := img.RGBAAt(3, 4)
	outsideMask := img.RGBAAt(7, 4)
	outsideClip := img.RGBAAt(11, 4)
	if visible.R < 80 || visible.A < 80 {
		t.Fatalf("filter output inside both mask and clip should remain visible: %#v", visible)
	}
	if outsideMask.A != 0 {
		t.Fatalf("filter output outside mask should be transparent: %#v", outsideMask)
	}
	if outsideClip.A != 0 {
		t.Fatalf("filter output outside clip should be transparent: %#v", outsideClip)
	}
}

func TestFilteredObjectBoundingBoxClipUsesUnfilteredGeometry(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12">
		<defs>
			<filter id="blur"><feGaussianBlur stdDeviation="1"/></filter>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="4" y="2" width="12" height="8" fill="blue"
			filter="url(#blur)" clip-path="url(#half)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	inside := img.RGBAAt(6, 5)
	outside := img.RGBAAt(11, 5)
	if inside.B < 80 || inside.A < 80 {
		t.Fatalf("first half of filtered object bbox should remain visible: %#v", inside)
	}
	if outside.A != 0 {
		t.Fatalf("second half of object bbox must remain clipped after filtering: %#v", outside)
	}
}
