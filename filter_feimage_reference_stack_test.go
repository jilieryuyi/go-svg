package svg2image

import (
	"errors"
	"image"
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
