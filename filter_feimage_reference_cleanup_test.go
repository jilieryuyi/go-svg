package svg2image

import (
	"errors"
	"image"
	"testing"
)

func TestRenderFeImageFragmentReleasesSurfaceAndStackOnError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := image.Rect(0, 0, 3, 2)
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate feImage surface: %v", err)
	}
	stack := make(map[string]bool)
	wantErr := errors.New("injected nested feImage render failure")
	gotErr := renderFeImageFragment(surface, bounds, stack, "feImage:nested", release, func() error {
		return wantErr
	})
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("render error = %v, want injected error", gotErr)
	}
	if len(stack) != 0 {
		t.Fatalf("reference stack after failed nested render = %v, want empty", stack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after failed nested render = %d, want 0", budget.usedPixels)
	}
}

func TestRenderFeImageFragmentReleasesSurfaceAndStackOnPanic(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := image.Rect(0, 0, 3, 2)
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate feImage surface: %v", err)
	}
	stack := make(map[string]bool)
	func() {
		defer func() {
			if got := recover(); got != "injected nested feImage panic" {
				t.Fatalf("panic = %v, want injected nested feImage panic", got)
			}
		}()
		_ = renderFeImageFragment(surface, bounds, stack, "feImage:panic", release, func() error {
			panic("injected nested feImage panic")
		})
	}()
	if len(stack) != 0 {
		t.Fatalf("reference stack after panicking nested render = %v, want empty", stack)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after panicking nested render = %d, want 0", budget.usedPixels)
	}
}

func TestRenderFeImageFragmentKeepsSuccessfulSurfaceForFilterPipeline(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := image.Rect(0, 0, 3, 2)
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate feImage surface: %v", err)
	}
	stack := make(map[string]bool)
	if err := renderFeImageFragment(surface, bounds, stack, "feImage:success", release, func() error {
		return nil
	}); err != nil {
		t.Fatalf("successful nested render: %v", err)
	}
	if len(stack) != 0 {
		t.Fatalf("reference stack after successful nested render = %v, want empty", stack)
	}
	if budget.usedPixels != 6 {
		t.Fatalf("temporary pixels after successful nested render = %d, want 6 until pipeline release", budget.usedPixels)
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after pipeline release = %d, want 0", budget.usedPixels)
	}
}
