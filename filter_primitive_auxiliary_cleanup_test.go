package svg2image

import (
	"errors"
	"image"
	"testing"
)

func TestReleaseFilterPrimitiveAuxiliarySurfacesOnError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	var releases []func()
	wantErr := errors.New("injected Filter primitive error")
	gotErr := func() error {
		defer func() { releaseFilterPrimitiveAuxiliarySurfaces(releases) }()
		for _, bounds := range []image.Rectangle{image.Rect(0, 0, 3, 2), image.Rect(0, 0, 2, 2)} {
			_, _, err := allocateFilterPrimitiveAuxiliarySurface(budget, bounds, &releases)
			if err != nil {
				return err
			}
		}
		return wantErr
	}()
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("error = %v, want injected Filter primitive error", gotErr)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after failed primitive = %d, want 0", budget.usedPixels)
	}
}

func TestReleaseFilterPrimitiveAuxiliarySurfacesOnPanic(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	var releases []func()
	func() {
		defer func() {
			releaseFilterPrimitiveAuxiliarySurfaces(releases)
			if got := recover(); got != "injected Filter primitive panic" {
				t.Fatalf("panic = %v, want injected Filter primitive panic", got)
			}
		}()
		for _, bounds := range []image.Rectangle{image.Rect(0, 0, 3, 2), image.Rect(0, 0, 2, 2)} {
			_, _, err := allocateFilterPrimitiveAuxiliarySurface(budget, bounds, &releases)
			if err != nil {
				t.Fatalf("allocate auxiliary surface: %v", err)
			}
		}
		panic("injected Filter primitive panic")
	}()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after panicking primitive = %d, want 0", budget.usedPixels)
	}
}

func TestReleaseFilterPrimitiveAuxiliarySurfacesAllowsEarlyRelease(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	_, release, err := budget.allocate(image.Rect(0, 0, 3, 2))
	if err != nil {
		t.Fatalf("allocate auxiliary surface: %v", err)
	}
	releases := []func(){release}
	release()
	releaseFilterPrimitiveAuxiliarySurfaces(releases)
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after repeated release = %d, want 0", budget.usedPixels)
	}
}

func TestReleaseFilterPrimitiveAuxiliarySurfacesOnAllocationFailure(t *testing.T) {
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels - 6}
	var releases []func()

	_, _, firstErr := allocateFilterPrimitiveAuxiliarySurface(budget, image.Rect(0, 0, 3, 2), &releases)
	if firstErr != nil {
		t.Fatalf("first auxiliary allocation: %v", firstErr)
	}
	if len(releases) != 1 {
		t.Fatalf("registered releases after first allocation = %d, want 1", len(releases))
	}

	_, release, secondErr := allocateFilterPrimitiveAuxiliarySurface(budget, image.Rect(0, 0, 2, 2), &releases)
	if !errors.Is(secondErr, ErrTemporaryPixelLimit) {
		t.Fatalf("second auxiliary allocation error = %v, want ErrTemporaryPixelLimit", secondErr)
	}
	if release != nil {
		t.Fatal("failed auxiliary allocation returned a release callback")
	}
	if len(releases) != 1 {
		t.Fatalf("registered releases after failed allocation = %d, want 1", len(releases))
	}

	releaseFilterPrimitiveAuxiliarySurfaces(releases)
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-6; got != want {
		t.Fatalf("temporary pixels after scope cleanup = %d, want %d", got, want)
	}
}
