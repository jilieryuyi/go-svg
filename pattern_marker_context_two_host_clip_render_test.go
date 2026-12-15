package svg2image

import (
	"testing"
)

// renderTwoHostAxisAlignedMarkerOverflow gives each disjoint host its own
// axis-aligned Marker viewport. The two viewport origins are x=10 and x=30;
// the oversized Marker child also reaches two device pixels to the left.
func renderTwoHostAxisAlignedMarkerOverflow(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel, overflow string) []byte {
	t.Helper()
	hostPaint := `fill="url(#leaf)" stroke="none"`
	markerPaint := "context-fill"
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#leaf)" stroke-width=".5"`
		markerPaint = "context-stroke"
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="44" height="14" viewBox="0 0 44 14">
		<defs>
			<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<pattern id="middle" href="#base"/>
			<pattern id="leaf" href="#middle"/>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(4 2) scale(2 1)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
		<g transform="translate(24 2) scale(2 1)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 44, Height: 14})
	if err != nil {
		t.Fatalf("Render(two-host Marker overflow) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTwoHostTransformedHrefMarkerClipsEachExactExteriorStrip(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				hidden := renderTwoHostAxisAlignedMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, `overflow="hidden"`)
				visible := renderTwoHostAxisAlignedMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, `overflow="visible"`)
				for _, host := range []struct {
					name string
					left int
				}{
					{name: "first host", left: 10},
					{name: "second host", left: 30},
				} {
					// Each Marker viewport is [left,left+8) x [5,9);
					// its oversized child reaches [left-2,left).
					interiorPaint := false
					for y := 5; y < 9; y++ {
						for x := host.left; x < host.left+8; x++ {
							offset := (y*44 + x) * 4
							if hidden[offset] > 240 && hidden[offset+1] < 20 && hidden[offset+2] < 20 && hidden[offset+3] > 240 {
								interiorPaint = true
							}
						}
					}
					if !interiorPaint {
						t.Fatalf("%s: %s has no opaque red Pattern sample inside its own Marker viewport", channel, host.name)
					}
					visibleExteriorPaint := false
					for y := 5; y < 9; y++ {
						for x := host.left - 2; x < host.left; x++ {
							offset := (y*44 + x) * 4
							if hidden[offset+3] != 0 {
								t.Fatalf("%s: %s hidden overflow leaked at (%d,%d): alpha=%d", channel, host.name, x, y, hidden[offset+3])
							}
							if visible[offset+3] > 0 {
								visibleExteriorPaint = true
							}
						}
					}
					if !visibleExteriorPaint {
						t.Fatalf("%s: %s visible overflow did not paint its own exterior strip", channel, host.name)
					}
				}
			})
		}
	}
}
