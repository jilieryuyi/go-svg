package svg2image

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type trackingReader struct {
	read bool
	data string
}

func (r *trackingReader) Read(p []byte) (int, error) {
	r.read = true
	if r.data == "" {
		return 0, io.EOF
	}
	n := copy(p, r.data)
	r.data = r.data[n:]
	return n, nil
}

func TestReaderAPIsRejectNilReader(t *testing.T) {
	if _, err := RenderReader(nil, DefaultOptions()); !errors.Is(err, ErrNilReader) {
		t.Fatalf("RenderReader error = %v, want ErrNilReader", err)
	}
	if _, err := ConvertReader(nil, "png", DefaultOptions()); !errors.Is(err, ErrNilReader) {
		t.Fatalf("ConvertReader error = %v, want ErrNilReader", err)
	}
}

func TestReaderAPIsEnforceInputLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 1, 1
	opts.MaxInputBytes = 4

	if _, err := RenderReader(bytes.NewBufferString("<svg/>"), opts); !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("RenderReader error = %v, want ErrInputTooLarge", err)
	}
	if _, err := ConvertReader(bytes.NewBufferString("<svg/>"), "png", opts); !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("ConvertReader error = %v, want ErrInputTooLarge", err)
	}
}

func TestReaderAPIsAcceptInputAtLimit(t *testing.T) {
	src := "<svg/>"
	opts := DefaultOptions()
	opts.Width, opts.Height = 1, 1
	opts.MaxInputBytes = int64(len(src))

	if _, err := RenderReader(bytes.NewBufferString(src), opts); err != nil {
		t.Fatalf("RenderReader rejected input at limit: %v", err)
	}
	if _, err := ConvertReader(bytes.NewBufferString(src), "png", opts); err != nil {
		t.Fatalf("ConvertReader rejected input at limit: %v", err)
	}
}

func TestConvertReaderRejectsFormatBeforeReading(t *testing.T) {
	r := &trackingReader{data: "<svg/>"}
	if _, err := ConvertReader(r, "tiff", DefaultOptions()); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("ConvertReader error = %v, want ErrUnsupportedFormat", err)
	}
	if r.read {
		t.Fatal("ConvertReader consumed input before rejecting unsupported format")
	}
}

func TestReadInputHandlesMaximumLimitWithoutOverflow(t *testing.T) {
	data, err := readInput(bytes.NewBufferString("ok"), int64(^uint64(0)>>1))
	if err != nil {
		t.Fatalf("readInput returned error: %v", err)
	}
	if string(data) != "ok" {
		t.Fatalf("readInput data = %q, want %q", data, "ok")
	}
}
