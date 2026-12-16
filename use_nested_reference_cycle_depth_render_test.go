package svg2image

import (
	"fmt"
	"strings"
	"testing"
)

func TestUseReferenceCycleWithNestedViewportFilterAndClipPathIsBounded(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<symbol id="a" viewBox="0 0 4 4">
				<svg width="4" height="4" viewBox="0 0 4 4">
					<defs>
						<filter id="f" x="0" y="0" width="4" height="4" filterUnits="userSpaceOnUse">
							<feFlood flood-color="red"/>
						</filter>
						<clipPath id="c" clipPathUnits="userSpaceOnUse"><rect width="2" height="4"/></clipPath>
					</defs>
					<rect width="4" height="4" filter="url(#f)" clip-path="url(#c)"/>
					<use href="#b"/>
				</svg>
			</symbol>
			<g id="b"><use href="#a"/></g>
		</defs>
		<use href="#a" x="2" y="2" width="4" height="4"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() with cyclic nested viewport references should be bounded, got %v", err)
	}
	for _, point := range [][2]int{{2, 2}, {3, 4}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
			t.Errorf("non-cyclic content at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{4, 3}, {6, 3}, {1, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("unexpected paint at %v = %#v, want transparent outside clip/instance", point, got)
		}
	}
}

func TestUseReferenceDepthLimitWithSymbolAndNestedViewport(t *testing.T) {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2" viewBox="0 0 2 2"><defs>`)
	for i := 0; i < maxSVGReferenceDepth-1; i++ {
		fmt.Fprintf(&source, `<symbol id="symbol-%d" viewBox="0 0 2 2"><svg width="2" height="2" viewBox="0 0 2 2"><use href="#symbol-%d"/></svg></symbol>`, i, i+1)
	}
	fmt.Fprintf(&source, `<symbol id="symbol-%d" viewBox="0 0 2 2"><rect width="2" height="2" fill="red"/></symbol>`, maxSVGReferenceDepth-1)
	source.WriteString(`</defs><use href="#symbol-0" width="2" height="2"/></svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render([]byte(source.String()), opts); err != nil {
		t.Fatalf("Render() at mixed Symbol/nested-viewport reference depth limit returned error: %v", err)
	}
}
