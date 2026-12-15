package svg2image

import "testing"

func renderOpacityInheritanceFixture(t *testing.T, body string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10">` + body + `</svg>`)
	img, err := Render(source, Options{Width: 20, Height: 10})
	if err != nil {
		t.Fatalf("Render opacity fixture: %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGFillOpacityIsInheritedAndAppliedPerPaintOperation(t *testing.T) {
	inherited := renderOpacityInheritanceFixture(t, `
		<g fill-opacity=".5">
			<rect width="15" height="10" fill="red"/>
			<rect x="5" width="15" height="10" fill="blue"/>
		</g>
	`)
	explicit := renderOpacityInheritanceFixture(t, `
		<rect width="15" height="10" fill="red" fill-opacity=".5"/>
		<rect x="5" width="15" height="10" fill="blue" fill-opacity=".5"/>
	`)
	if string(inherited) != string(explicit) {
		t.Fatal("group fill-opacity inheritance differs from applying the inherited value to each child paint")
	}

	// fill-opacity belongs to each paint operation: two overlapping half-alpha
	// paints produce 75% accumulated alpha, unlike group opacity's one-time
	// post-composition application.
	overlap := inherited[(5*20+7)*4 : (5*20+7)*4+4]
	single := inherited[(5*20+17)*4 : (5*20+17)*4+4]
	if overlap[3] < 190 || overlap[3] > 192 {
		t.Fatalf("overlap alpha = %d, want about 191 (two per-paint 50%% alphas)", overlap[3])
	}
	if single[3] < 126 || single[3] > 129 {
		t.Fatalf("single-paint alpha = %d, want about 128", single[3])
	}
	if overlap[2] < 165 || overlap[2] > 175 || overlap[0] < 80 || overlap[0] > 90 {
		t.Fatalf("overlap color = %v, want source-over mix of half-alpha red and blue", overlap)
	}
}

func TestSVGGroupOpacityRemainsDistinctFromInheritedFillOpacity(t *testing.T) {
	fillOpacity := renderOpacityInheritanceFixture(t, `
		<g fill-opacity=".5">
			<rect width="15" height="10" fill="red"/>
			<rect x="5" width="15" height="10" fill="blue"/>
		</g>
	`)
	groupOpacity := renderOpacityInheritanceFixture(t, `
		<g opacity=".5">
			<rect width="15" height="10" fill="red"/>
			<rect x="5" width="15" height="10" fill="blue"/>
		</g>
	`)
	fillAlpha := fillOpacity[(5*20+7)*4+3]
	groupAlpha := groupOpacity[(5*20+7)*4+3]
	if fillAlpha < 190 || fillAlpha > 192 {
		t.Fatalf("fill-opacity overlap alpha = %d, want about 191", fillAlpha)
	}
	if groupAlpha < 126 || groupAlpha > 129 {
		t.Fatalf("group opacity overlap alpha = %d, want about 128", groupAlpha)
	}
	if fillAlpha <= groupAlpha+50 {
		t.Fatalf("fill-opacity and group opacity collapsed to equivalent behavior: fill=%d group=%d", fillAlpha, groupAlpha)
	}
}
