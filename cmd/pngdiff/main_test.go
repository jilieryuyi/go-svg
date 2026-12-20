package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestCompareImagesExactAndTransparentPixels(t *testing.T) {
	reference := image.NewNRGBA(image.Rect(4, 7, 6, 8))
	candidate := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	reference.SetNRGBA(4, 7, color.NRGBA{R: 255, A: 255})
	reference.SetNRGBA(5, 7, color.NRGBA{R: 10, G: 20, B: 30, A: 0})
	candidate.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	candidate.SetNRGBA(1, 0, color.NRGBA{R: 10, G: 20, B: 31, A: 0})

	got, err := compareImages(reference, candidate, 0, 5)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "different" || got.Pixels != 2 || got.ExactMatchPixels != 1 || got.DifferingPixels != 1 {
		t.Fatalf("unexpected comparison summary: %+v", got)
	}
	if got.AlphaMismatchPixels != 0 || got.MaxChannelError.Blue != 1 {
		t.Fatalf("unexpected channel metrics: %+v", got)
	}
	if len(got.DiffSamples) != 1 || got.DiffSamples[0].X != 1 || got.DiffSamples[0].Y != 0 {
		t.Fatalf("unexpected diff samples: %+v", got.DiffSamples)
	}
}

func TestCompareImagesToleranceAndAlphaMismatch(t *testing.T) {
	reference := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	candidate := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	reference.SetNRGBA(0, 0, color.NRGBA{R: 100, A: 255})
	candidate.SetNRGBA(0, 0, color.NRGBA{R: 102, A: 255})
	reference.SetNRGBA(1, 0, color.NRGBA{G: 80, A: 200})
	candidate.SetNRGBA(1, 0, color.NRGBA{G: 80, A: 197})

	got, err := compareImages(reference, candidate, 3, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "match" || got.DifferingPixels != 0 || got.ExactMatchPixels != 0 || got.ToleratedPixels != 2 {
		t.Fatalf("tolerance result = %+v", got)
	}
	if got.AlphaMismatchPixels != 1 || got.MaxChannelError.Red != 2 || got.MaxChannelError.Alpha != 3 {
		t.Fatalf("channel metrics = %+v", got)
	}
	if len(got.DiffSamples) != 0 {
		t.Fatalf("max-diffs=0 retained samples: %+v", got.DiffSamples)
	}
}

func TestCompareImagesDimensionMismatch(t *testing.T) {
	reference := image.NewRGBA(image.Rect(0, 0, 2, 3))
	candidate := image.NewRGBA(image.Rect(0, 0, 3, 2))
	got, err := compareImages(reference, candidate, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "dimension_mismatch" || !got.DimensionMismatch ||
		got.ReferenceSize != "2x3" || got.CandidateSize != "3x2" {
		t.Fatalf("dimension mismatch result = %+v", got)
	}
}

func TestCompareImagesRejectsInvalidArguments(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	if _, err := compareImages(nil, img, 0, 1); err == nil {
		t.Fatal("nil reference image was accepted")
	}
	if _, err := compareImages(img, img, 0, -1); err == nil {
		t.Fatal("negative sample limit was accepted")
	}
}

func writeTestPNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, img); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRunExitCodesAndOutput(t *testing.T) {
	dir := t.TempDir()
	referencePath := filepath.Join(dir, "reference.png")
	candidatePath := filepath.Join(dir, "candidate.png")
	nonPNGPath := filepath.Join(dir, "not-a-png.txt")
	reference := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	candidate := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	reference.SetNRGBA(0, 0, color.NRGBA{R: 1, A: 255})
	candidate.SetNRGBA(0, 0, color.NRGBA{R: 2, A: 255})
	writeTestPNG(t, referencePath, reference)
	writeTestPNG(t, candidatePath, candidate)
	if err := os.WriteFile(nonPNGPath, []byte("not a PNG"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	args := []string{"-reference", referencePath, "-candidate", candidatePath, "-json"}
	if code := run(args, &stdout, &stderr); code != 1 {
		t.Fatalf("mismatch exit code = %d, want 1", code)
	}
	var got comparison
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("decode JSON output: %v; output: %s", err, stdout.String())
	}
	if got.Status != "different" || got.DifferingPixels != 1 || got.MaxChannelError.Red != 1 {
		t.Fatalf("unexpected JSON comparison result: %+v", got)
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr for valid comparison: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-reference", referencePath, "-candidate", referencePath}, &stdout, &stderr); code != 0 {
		t.Fatalf("identical exit code = %d, want 0", code)
	}
	if !bytes.Contains(stdout.Bytes(), []byte("status: match")) {
		t.Fatalf("text output does not report a match: %s", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr for identical images: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-reference", filepath.Join(dir, "missing.png"), "-candidate", candidatePath}, &stdout, &stderr); code != 2 {
		t.Fatalf("input error exit code = %d, want 2", code)
	}
	if stderr.Len() == 0 {
		t.Fatal("input error did not produce a diagnostic")
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-reference", nonPNGPath, "-candidate", candidatePath}, &stdout, &stderr); code != 2 {
		t.Fatalf("non-PNG input exit code = %d, want 2", code)
	}
	if !bytes.Contains(stderr.Bytes(), []byte("not PNG")) {
		t.Fatalf("non-PNG diagnostic missing: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-reference", referencePath, "-candidate", candidatePath, "-tolerance", "256"}, &stdout, &stderr); code != 2 {
		t.Fatalf("invalid tolerance exit code = %d, want 2", code)
	}
	if !bytes.Contains(stderr.Bytes(), []byte("tolerance must be 0..255")) {
		t.Fatalf("invalid tolerance diagnostic missing: %s", stderr.String())
	}
}

func TestDecodePNGComparisonPreservesTransparentRGB(t *testing.T) {
	dir := t.TempDir()
	referencePath := filepath.Join(dir, "reference.png")
	candidatePath := filepath.Join(dir, "candidate.png")

	reference := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	candidate := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	reference.SetNRGBA(0, 0, color.NRGBA{R: 12, G: 34, B: 56, A: 0})
	candidate.SetNRGBA(0, 0, color.NRGBA{R: 12, G: 34, B: 57, A: 0})
	writeTestPNG(t, referencePath, reference)
	writeTestPNG(t, candidatePath, candidate)

	referenceDecoded, err := decodePNG(referencePath)
	if err != nil {
		t.Fatal(err)
	}
	candidateDecoded, err := decodePNG(candidatePath)
	if err != nil {
		t.Fatal(err)
	}
	got, err := compareImages(referenceDecoded, candidateDecoded, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "different" || got.DifferingPixels != 1 || got.MaxChannelError.Blue != 1 {
		t.Fatalf("transparent RGB difference was not preserved: %+v", got)
	}
}


func TestStraightNRGBAConverts16BitChannelsWithRounding(t *testing.T) {
	img := image.NewNRGBA64(image.Rect(0, 0, 1, 1))
	img.SetNRGBA64(0, 0, color.NRGBA64{
		R: 0x8080,
		G: 0x0100,
		B: 0x7fff,
		A: 0xffff,
	})

	got := straightNRGBA(img, 0, 0)
	want := color.NRGBA{
		R: 128,
		G: 1,
		B: 127,
		A: 255,
	}
	if got != want {
		t.Fatalf("straightNRGBA() = %#v, want %#v", got, want)
	}
}


func TestDecodePNGComparisonNormalizesSixteenBitChannels(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sixteen-bit.png")
	source := image.NewNRGBA64(image.Rect(0, 0, 1, 1))
	source.SetNRGBA64(0, 0, color.NRGBA64{
		R: 0x8080,
		G: 0x0100,
		B: 0x7fff,
		A: 0xffff,
	})
	writeTestPNG(t, path, source)

	decoded, err := decodePNG(path)
	if err != nil {
		t.Fatal(err)
	}
	got := straightNRGBA(decoded, 0, 0)
	want := color.NRGBA{R: 128, G: 1, B: 127, A: 255}
	if got != want {
		t.Fatalf("decoded 16-bit pixel = %#v, want %#v (decoded type %T)", got, want, decoded)
	}
}

func TestStraightNRGBA64PreservesTransparentRGB(t *testing.T) {
	img := image.NewNRGBA64(image.Rect(0, 0, 1, 1))
	img.SetNRGBA64(0, 0, color.NRGBA64{
		R: 0x1234,
		G: 0x5678,
		B: 0x9abc,
		A: 0,
	})

	got := straightNRGBA(img, 0, 0)
	want := color.NRGBA{R: 18, G: 86, B: 154, A: 0}
	if got != want {
		t.Fatalf("straightNRGBA() = %#v, want %#v", got, want)
	}

	candidate := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	candidate.SetNRGBA(0, 0, color.NRGBA{R: 18, G: 86, B: 155, A: 0})
	result, err := compareImages(img, candidate, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "different" || result.DifferingPixels != 1 ||
		result.AlphaMismatchPixels != 0 || result.MaxChannelError.Blue != 1 {
		t.Fatalf("transparent 16-bit RGB difference was not preserved: %+v", result)
	}
}


func FuzzCompareImagesInvariants(f *testing.F) {
	f.Add(make([]byte, 32), uint8(0))
	f.Add([]byte{
		255, 0, 0, 255, 0, 255, 0, 128,
		0, 0, 255, 0, 10, 20, 30, 40,
		255, 0, 0, 255, 0, 255, 1, 128,
		0, 0, 255, 0, 10, 20, 30, 40,
	}, uint8(1))

	f.Fuzz(func(t *testing.T, raw []byte, tolerance uint8) {
		if len(raw) < 32 {
			t.Skip()
		}
		raw = raw[:32]

		// Different non-zero origins ensure comparison uses image-relative
		// coordinates rather than assuming both bounds start at (0, 0).
		reference := image.NewNRGBA(image.Rect(2, 3, 4, 5))
		candidate := image.NewNRGBA(image.Rect(-1, 7, 1, 9))
		copy(reference.Pix, raw[:16])
		copy(candidate.Pix, raw[16:])

		forward, err := compareImages(reference, candidate, tolerance, 4)
		if err != nil {
			t.Fatal(err)
		}
		reverse, err := compareImages(candidate, reference, tolerance, 4)
		if err != nil {
			t.Fatal(err)
		}

		if forward.ExactMatchPixels+forward.ToleratedPixels+forward.DifferingPixels != forward.Pixels {
			t.Fatalf("pixel accounting does not sum to total: %+v", forward)
		}
		if forward.Status != reverse.Status ||
			forward.Pixels != reverse.Pixels ||
			forward.ExactMatchPixels != reverse.ExactMatchPixels ||
			forward.ToleratedPixels != reverse.ToleratedPixels ||
			forward.DifferingPixels != reverse.DifferingPixels ||
			forward.AlphaMismatchPixels != reverse.AlphaMismatchPixels ||
			forward.MaxChannelError != reverse.MaxChannelError {
			t.Fatalf("comparison is not symmetric: forward=%+v reverse=%+v", forward, reverse)
		}
	})
}
