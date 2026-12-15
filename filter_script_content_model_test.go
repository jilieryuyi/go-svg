package svg2image

import (
	"image/color"
	"testing"
)

func TestSVGFilterComponentTransferAcceptsInertScriptElements(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><filter id="f">
			<feComponentTransfer>
				<script>throw new Error("must not execute")</script>
				<feFuncR type="linear" slope="0" intercept="0.25">
					<script>throw new Error("must not execute")</script>
				</feFuncR>
			</feComponentTransfer>
		</filter></defs>
		<rect width="4" height="4" fill="#804080" filter="url(#f)"/>
	</svg>`
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	img, err := Render([]byte(source), opts)
	if err != nil {
		t.Fatalf("Render() with inert feComponentTransfer script children: %v", err)
	}
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.R < 62 || got.R > 66 || got.G < 62 || got.G > 66 || got.B < 126 || got.B > 130 || got.A < 250 {
		t.Fatalf("component-transfer pixel = %#v, want approximately (64,64,128,255)", got)
	}
}

func TestSVGFilterMergeAcceptsInertScriptElements(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><filter id="f">
			<feFlood flood-color="#00ff00" result="green"/>
			<feMerge>
				<script>throw new Error("must not execute")</script>
				<feMergeNode in="green"><script>throw new Error("must not execute")</script></feMergeNode>
			</feMerge>
		</filter></defs>
		<rect width="4" height="4" fill="#804080" filter="url(#f)"/>
	</svg>`
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	img, err := Render([]byte(source), opts)
	if err != nil {
		t.Fatalf("Render() with inert feMerge script children: %v", err)
	}
	got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA)
	if got.G < 250 || got.R > 5 || got.B > 5 || got.A < 250 {
		t.Fatalf("feMerge pixel = %#v, want opaque green", got)
	}
}

func TestParseComponentTransferRejectsNonContentModelChildAlongsideScript(t *testing.T) {
	primitive := &svgNode{name: "feComponentTransfer", children: []*svgNode{
		{name: "script"},
		{name: "feFuncR", attrs: map[string]string{"type": "identity"}, children: []*svgNode{{name: "script"}}},
		{name: "feFuncG"},
	}}
	if _, err := parseComponentTransfer(primitive); err != nil {
		t.Fatalf("script children should be inert while valid transfer functions remain accepted: %v", err)
	}
	primitive.children = append(primitive.children, &svgNode{name: "feMergeNode"})
	if _, err := parseComponentTransfer(primitive); err == nil {
		t.Fatal("expected non-content-model feMergeNode child to be rejected")
	}
}
