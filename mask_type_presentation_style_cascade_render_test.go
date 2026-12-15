package svg2image

import "testing"

func TestSVGMaskTypePresentationAttributeAndInlineStyleCascade(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="12">
		<defs>
			<mask id="attribute-luminance" mask-type="luminance">
				<rect width="1" height="1" fill="black"/>
			</mask>
			<mask id="attribute-alpha" mask-type="alpha" style="mask-type: luminance">
				<rect width="1" height="1" fill="black"/>
			</mask>
			<mask id="inline-alpha" mask-type="luminance" style="mask-type: alpha">
				<rect width="1" height="1" fill="black"/>
			</mask>
			<mask id="inline-luminance" mask-type="alpha" style="mask-type: luminance">
				<rect width="1" height="1" fill="black"/>
			</mask>
		</defs>
		<rect x="1" y="1" width="6" height="8" fill="red" mask="url(#attribute-luminance)"/>
		<rect x="8" y="1" width="6" height="8" fill="red" mask="url(#attribute-alpha)"/>
		<rect x="15" y="1" width="6" height="8" fill="red" mask="url(#inline-alpha)"/>
		<rect x="22" y="1" width="6" height="8" fill="red" mask="url(#inline-luminance)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 30, 12
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(mask-type cascade): %v", err)
	}
	alphaAt := func(x, y int) uint8 {
		return img.RGBAAt(x, y).A
	}
	if got := alphaAt(3, 4); got != 0 {
		t.Errorf("presentation attribute luminance mask alpha = %d, want 0 for opaque black", got)
	}
	if got := alphaAt(10, 4); got != 0 {
		t.Errorf("inline luminance style must override alpha presentation attribute: alpha = %d, want 0", got)
	}
	if got := alphaAt(17, 4); got != 255 {
		t.Errorf("inline alpha style must override luminance presentation attribute: alpha = %d, want 255", got)
	}
	if got := alphaAt(24, 4); got != 0 {
		t.Errorf("inline luminance style must override alpha presentation attribute: alpha = %d, want 0", got)
	}
}
