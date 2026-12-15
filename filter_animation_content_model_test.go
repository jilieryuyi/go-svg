package svg2image

import (
	"image/color"
	"testing"
)

func TestSVGFilterMergeNodeAcceptsInertAnimationContent(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="blue" result="blue"/>
			<feMerge><feMergeNode in="blue">
				<animate attributeName="in" values="blue;SourceGraphic" dur="1s"/>
				<set attributeName="in" to="SourceGraphic"/>
			</feMergeNode></feMerge>
		</filter></defs>
		<rect width="3" height="3" fill="red" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() with inert feMergeNode animation children: %v", err)
	}
	got := color.RGBAModel.Convert(img.At(1, 1)).(color.RGBA)
	if got.R != 0 || got.G != 0 || got.B != 255 || got.A != 255 {
		t.Fatalf("pixel = %#v, want static blue input (animation must remain inert)", got)
	}
}

func TestSVGFilterComponentTransferFunctionAcceptsInertAnimationContent(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f">
			<feComponentTransfer>
				<feFuncR type="linear" slope="0" intercept="0">
					<animate attributeName="slope" values="0;1" dur="1s"/>
					<set attributeName="intercept" to="1"/>
				</feFuncR>
			</feComponentTransfer>
		</filter></defs>
		<rect width="3" height="3" fill="#804080" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() with inert feFunc animation children: %v", err)
	}
	got := color.RGBAModel.Convert(img.At(1, 1)).(color.RGBA)
	if got.R != 0 || got.G < 62 || got.G > 66 || got.B < 126 || got.B > 130 || got.A < 250 {
		t.Fatalf("pixel = %#v, want approximately (0,64,128,255); animation must remain inert", got)
	}
}

func TestSVGFilterMergeNodeRejectsUnsupportedChildElements(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f"><feFlood flood-color="blue" result="blue"/>
			<feMerge><feMergeNode in="blue"><feOffset dx="1"/></feMergeNode></feMerge>
		</filter></defs>
		<rect width="3" height="3" fill="red" filter="url(#f)"/>
	</svg>`
	if _, err := Render([]byte(source), Options{Width: 3, Height: 3}); err == nil {
		t.Fatal("expected unsupported feMergeNode child to be rejected")
	}
}
