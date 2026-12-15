package svg2image

import "testing"

func TestSVGBoundedMaskFilterExpansionCoversBlurAndMorphology(t *testing.T) {
	tests := []struct {
		name, filter string
		wantX, wantY int
	}{
		{
			name: "gaussian blur spreads source inward",
			filter: `<filter id="f" filterUnits="userSpaceOnUse" x="18" y="11" width="12" height="10"><feGaussianBlur stdDeviation="1"/></filter>`,
			wantX: 20, wantY: 14,
		},
		{
			name: "morphology dilation spreads source inward",
			filter: `<filter id="f" filterUnits="userSpaceOnUse" x="18" y="11" width="12" height="10"><feMorphology operator="dilate" radius="1"/></filter>`,
			wantX: 20, wantY: 14,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="36">
				<defs>` + tt.filter + `
					<clipPath id="clip" clipPathUnits="userSpaceOnUse"><rect x="19" y="14" width="1" height="1"/></clipPath>
					<mask id="m" maskUnits="userSpaceOnUse" x="20" y="12" width="10" height="9"
						maskContentUnits="userSpaceOnUse" mask-type="alpha">
						<g clip-path="url(#clip)"><rect x="19" y="14" width="1" height="1" fill="white" filter="url(#f)"/></g>
					</mask>
				</defs>
				<rect width="48" height="36" fill="red" mask="url(#m)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 48, 36
			img, err := Render(source, opts)
			if err != nil {
				t.Fatalf("Render bounded Mask with expanding Filter: %v", err)
			}
			if got := img.RGBAAt(tt.wantX, tt.wantY).A; got == 0 {
				t.Fatalf("Filter output should expand source into Mask at (%d,%d), alpha=0", tt.wantX, tt.wantY)
			}
			if got := img.RGBAAt(19, 14).A; got != 0 {
				t.Fatalf("source outside final Mask region leaked at (19,14), alpha=%d", got)
			}
			if got := img.RGBAAt(31, 14).A; got != 0 {
				t.Fatalf("Filter output escaped Mask region at (31,14), alpha=%d", got)
			}
		})
	}
}

func TestSVGBoundedMaskNestedFilterChainCanExpandSourceIntoMask(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="36">
		<defs>
			<filter id="first" filterUnits="userSpaceOnUse" x="18" y="11" width="12" height="10"><feOffset dx="1" dy="0"/></filter>
			<filter id="second" filterUnits="userSpaceOnUse" x="18" y="11" width="12" height="10"><feOffset dx="1" dy="0"/></filter>
			<clipPath id="clip" clipPathUnits="userSpaceOnUse"><rect x="18" y="14" width="1" height="1"/></clipPath>
			<mask id="m" maskUnits="userSpaceOnUse" x="20" y="12" width="10" height="9"
				maskContentUnits="userSpaceOnUse" mask-type="alpha">
				<g clip-path="url(#clip)" filter="url(#first)">
					<g filter="url(#second)"><rect x="18" y="14" width="1" height="1" fill="white"/></g>
				</g>
			</mask>
		</defs>
		<rect width="48" height="36" fill="red" mask="url(#m)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 48, 36
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render bounded Mask with nested Filter chain: %v", err)
	}
	if got := img.RGBAAt(20, 14).A; got != 255 {
		t.Fatalf("nested Filter chain should move source into Mask at (20,14), alpha=%d", got)
	}
	for _, point := range [][2]int{{18, 14}, {19, 14}, {21, 14}, {31, 14}} {
		if got := img.RGBAAt(point[0], point[1]).A; got != 0 {
			t.Errorf("unexpected output outside final nested Filter Mask result at %v, alpha=%d", point, got)
		}
	}
}
