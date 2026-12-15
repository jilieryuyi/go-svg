package svg2image

import (
	"image/color"
	"testing"
)

func TestSVGFilterPrimitiveAcceptsInertAnimationChildren(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f">
			<feFlood flood-color="#204080">
				<animate attributeName="flood-color" values="red;green" dur="1s"/>
				<set attributeName="flood-opacity" to="0"/>
			</feFlood>
		</filter></defs>
		<rect width="3" height="3" fill="white" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() with inert feFlood animation children: %v", err)
	}
	got := color.RGBAModel.Convert(img.At(1, 1)).(color.RGBA)
	if got.R != 32 || got.G != 64 || got.B != 128 || got.A != 255 {
		t.Fatalf("pixel = %#v, want static flood color (32,64,128,255); animation must remain inert", got)
	}
}

func TestSVGFilterMergeRejectsDirectAnimationChildren(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f">
			<feFlood flood-color="blue" result="blue"/>
			<feMerge>
				<animate attributeName="result" values="a;b" dur="1s"/>
				<feMergeNode in="blue"/>
			</feMerge>
		</filter></defs>
		<rect width="3" height="3" fill="red" filter="url(#f)"/>
	</svg>`
	if _, err := Render([]byte(source), Options{Width: 3, Height: 3}); err == nil {
		t.Fatal("expected animate directly inside feMerge to be rejected by its narrower content model")
	}
}

func TestSVGFilterComponentTransferRejectsDirectAnimationChildren(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f">
			<feComponentTransfer>
				<animate attributeName="type" values="identity;linear" dur="1s"/>
				<feFuncR type="identity"/>
			</feComponentTransfer>
		</filter></defs>
		<rect width="3" height="3" fill="white" filter="url(#f)"/>
	</svg>`
	if _, err := Render([]byte(source), Options{Width: 3, Height: 3}); err == nil {
		t.Fatal("expected animate directly inside feComponentTransfer to be rejected")
	}
}
