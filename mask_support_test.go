package svg2image

import (
	"errors"
	"testing"
)

func TestMaskReferenceFailsExplicitly(t *testing.T) {
	cases := []struct {
		name      string
		attribute string
	}{
		{"presentation attribute", `mask="url(#m)"`},
		{"inline style", `style="mask: url(#m)"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><mask id="m"><rect width="8" height="8"/></mask></defs><rect width="8" height="8" fill="red" ` + tc.attribute + `/></svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			_, err := Render(src, opts)
			if !errors.Is(err, ErrUnsupportedElement) {
				t.Fatalf("Render error = %v, want ErrUnsupportedElement", err)
			}
		})
	}
}

func TestMaskNoneAndInitialValuesPreservePainting(t *testing.T) {
	values := []string{"none", "initial", "unset"}
	for _, value := range values {
		for _, syntax := range []string{"attribute", "style"} {
			t.Run(syntax+"/"+value, func(t *testing.T) {
				mask := `mask="` + value + `"`
				if syntax == "style" {
					mask = `style="mask: ` + value + `"`
				}
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><rect width="8" height="8" fill="red" ` + mask + `/></svg>`)
				opts := DefaultOptions()
				opts.Width, opts.Height = 8, 8
				img, err := Render(src, opts)
				if err != nil {
					t.Fatalf("Render returned error for mask=%s (%s): %v", value, syntax, err)
				}
				r, g, b, a := img.At(4, 4).RGBA()
				if r == 0 || g != 0 || b != 0 || a == 0 {
					t.Fatalf("center pixel = (%d, %d, %d, %d), want opaque red", r, g, b, a)
				}
			})
		}
	}
}

func TestMaskImportantDeclarationUsesCSSPriority(t *testing.T) {
	cases := []struct {
		name      string
		style     string
		wantError bool
	}{
		{"important URL", "mask: url(#m) !important", true},
		{"important none overrides URL", "mask: none !important; mask: url(#m)", false},
		{"important URL overrides none", "mask: none; mask: url(#m) !important", true},
		{"later important URL wins", "mask: url(#m) !important; mask: none !important", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><mask id="m"><rect width="8" height="8"/></mask></defs><rect width="8" height="8" fill="red" style="` + tc.style + `"/></svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			_, err := Render(src, opts)
			if tc.wantError && !errors.Is(err, ErrUnsupportedElement) {
				t.Fatalf("Render error = %v, want ErrUnsupportedElement", err)
			}
			if !tc.wantError && err != nil {
				t.Fatalf("Render returned unexpected error: %v", err)
			}
		})
	}
}
