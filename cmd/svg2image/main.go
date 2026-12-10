package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jilieryuyi/svg2image"
)

func run() error {
	input := flag.String("input", "", "input SVG file (required)")
	output := flag.String("output", "", "output image file (required)")
	width := flag.Int("width", 0, "output width in pixels (0 derives from height or defaults to 256)")
	height := flag.Int("height", 0, "output height in pixels (0 derives from width or defaults to 256)")
	format := flag.String("format", "", "output format: png, jpg, gif, bmp (defaults to output extension)")
	flag.Parse()
	if *input == "" || *output == "" {
		flag.Usage()
		return fmt.Errorf("both -input and -output are required")
	}
	src, err := os.ReadFile(*input)
	if err != nil { return fmt.Errorf("read input: %w", err) }
	opts := svg2image.DefaultOptions()
	if *width != 0 { opts.Width = *width }
	if *height != 0 { opts.Height = *height }
	kind := strings.TrimPrefix(strings.ToLower(*format), ".")
	if kind == "" { kind = strings.TrimPrefix(strings.ToLower(filepath.Ext(*output)), ".") }
	data, err := svg2image.Convert(src, kind, opts)
	if err != nil { return err }
	if err := os.WriteFile(*output, data, 0644); err != nil { return fmt.Errorf("write output: %w", err) }
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "svg2image:", err)
		os.Exit(1)
	}
}
