package svg2image

import (
	"errors"
	"testing"
)

func TestRenderWithSVGReferenceStackCleansNestedKeyOnError(t *testing.T) {
	stack := map[string]bool{"outer": true}
	wantErr := errors.New("injected referenced render error")
	gotErr := renderWithSVGReferenceStack(stack, "nested", func() error {
		if !stack["outer"] || !stack["nested"] {
			t.Fatalf("reference stack inside nested render = %v, want outer and nested", stack)
		}
		return wantErr
	})
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("render error = %v, want injected error", gotErr)
	}
	if len(stack) != 1 || !stack["outer"] {
		t.Fatalf("reference stack after error = %v, want only outer", stack)
	}
}

func TestRenderWithSVGReferenceStackCleansNestedKeyOnPanic(t *testing.T) {
	stack := map[string]bool{"outer": true}
	func() {
		defer func() {
			if got := recover(); got != "injected referenced render panic" {
				t.Fatalf("panic = %v, want injected referenced render panic", got)
			}
		}()
		_ = renderWithSVGReferenceStack(stack, "nested", func() error {
			panic("injected referenced render panic")
		})
	}()
	if len(stack) != 1 || !stack["outer"] {
		t.Fatalf("reference stack after panic = %v, want only outer", stack)
	}
}

func TestRenderWithSVGReferenceStackCleansKeyAfterSuccess(t *testing.T) {
	stack := make(map[string]bool)
	if err := renderWithSVGReferenceStack(stack, "reference", func() error {
		if !stack["reference"] {
			t.Fatal("reference key not present during nested render")
		}
		return nil
	}); err != nil {
		t.Fatalf("nested render: %v", err)
	}
	if len(stack) != 0 {
		t.Fatalf("reference stack after success = %v, want empty", stack)
	}
}
