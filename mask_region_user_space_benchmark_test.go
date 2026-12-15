package svg2image

import "testing"

func BenchmarkSVGSmallUserSpaceMaskOnLargeCanvas(b *testing.B) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="512" height="512">
		<defs>
			<mask id="small" maskUnits="userSpaceOnUse"
				x="240" y="240" width="16" height="16"
				maskContentUnits="userSpaceOnUse">
				<rect x="-1000" y="-1000" width="2000" height="2000" fill="white"/>
			</mask>
		</defs>
		<rect width="512" height="512" fill="black" mask="url(#small)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 512, 512
	b.ReportAllocs()
	b.SetBytes(512 * 512 * 4)
	for i := 0; i < b.N; i++ {
		if _, err := Render(source, opts); err != nil {
			b.Fatal(err)
		}
	}
}
