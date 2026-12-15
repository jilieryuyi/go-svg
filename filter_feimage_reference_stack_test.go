package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestRenderWithSVGReferenceStackCleansUpAfterError(t *testing.T) {
	stack := make(map[string]bool)
	wantErr := errors.New("nested fragment render failed")

	err := renderWithSVGReferenceStack(stack, "fragment", func() error {
		if !stack["fragment"] {
			t.Fatal("reference key is not active during nested render")
		}
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("renderWithSVGReferenceStack() error = %v, want %v", err, wantErr)
	}
	if stack["fragment"] {
		t.Fatal("reference key remained active after render error")
	}
}

func TestRenderWithSVGReferenceStackCleansUpAfterPanic(t *testing.T) {
	stack := make(map[string]bool)
	func() {
		defer func() {
			if got := recover(); got != "nested fragment panic" {
				t.Fatalf("panic = %v, want nested fragment panic", got)
			}
		}()
		_ = renderWithSVGReferenceStack(stack, "fragment", func() error {
			panic("nested fragment panic")
		})
	}()
	if stack["fragment"] {
		t.Fatal("reference key remained active after panic")
	}
}

func TestRenderFeImageFragmentReleasesSurfaceAfterRenderError(t *testing.T) {
	stack := make(map[string]bool)
	out := image.NewRGBA(image.Rect(0, 0, 2, 2))
	wantErr := errors.New("nested fragment render failed")
	released := false

	err := renderFeImageFragment(out, out.Bounds(), stack, "fragment", func() {
		released = true
	}, func() error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("renderFeImageFragment() error = %v, want %v", err, wantErr)
	}
	if !released {
		t.Fatal("temporary surface was not released after render error")
	}
	if stack["fragment"] {
		t.Fatal("reference key remained active after render error")
	}
}


func TestRenderRecoversAfterNestedFeImageRenderError(t *testing.T) {
	broken := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<g id="broken-fragment"><svg width="4" height="4" transform="translate(invalid)"><rect width="4" height="4" fill="red"/></svg></g>
			<filter id="broken-filter" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<feImage href="#broken-fragment" x="0" y="0" width="4" height="4"/>
			</filter>
		</defs>
		<rect width="4" height="4" filter="url(#broken-filter)"/>
	</svg>`)
	if _, err := Render(broken, Options{Width: 4, Height: 4}); err == nil {
		t.Fatal("Render() error = nil, want nested feImage transform error")
	}

	valid := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><rect width="4" height="4" fill="red"/></svg>`)
	img, err := Render(valid, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render() after nested feImage error failed: %v", err)
	}
	if got, want := img.RGBAAt(2, 2), (color.RGBA{R: 255, A: 255}); got != want {
		t.Fatalf("pixel after recovery = %#v, want %#v", got, want)
	}
}
