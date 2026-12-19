package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"io"
	"os"
)

type channelErrors struct {
	Red   uint8 `json:"red"`
	Green uint8 `json:"green"`
	Blue  uint8 `json:"blue"`
	Alpha uint8 `json:"alpha"`
}

type pixelDiff struct {
	X         int         `json:"x"`
	Y         int         `json:"y"`
	Reference color.NRGBA `json:"reference"`
	Candidate color.NRGBA `json:"candidate"`
}

type comparison struct {
	Status              string        `json:"status"`
	Width               int           `json:"width,omitempty"`
	Height              int           `json:"height,omitempty"`
	Pixels              uint64        `json:"pixels,omitempty"`
	ExactMatchPixels    uint64        `json:"exact_match_pixels,omitempty"`
	ToleratedPixels     uint64        `json:"tolerated_pixels,omitempty"`
	Tolerance           uint8         `json:"tolerance"`
	DifferingPixels     uint64        `json:"differing_pixels,omitempty"`
	AlphaMismatchPixels uint64        `json:"alpha_mismatch_pixels,omitempty"`
	MaxChannelError     channelErrors `json:"max_channel_error"`
	DimensionMismatch   bool          `json:"dimension_mismatch,omitempty"`
	ReferenceSize       string        `json:"reference_size,omitempty"`
	CandidateSize       string        `json:"candidate_size,omitempty"`
	DiffSamples         []pixelDiff   `json:"diff_samples,omitempty"`
}

func compareImages(reference, candidate image.Image, tolerance uint8, maxSamples int) (comparison, error) {
	if reference == nil || candidate == nil {
		return comparison{}, errors.New("both images are required")
	}
	if maxSamples < 0 {
		return comparison{}, errors.New("max-diffs must not be negative")
	}

	rb, cb := reference.Bounds(), candidate.Bounds()
	result := comparison{Status: "match", Tolerance: tolerance}
	if rb.Dx() != cb.Dx() || rb.Dy() != cb.Dy() {
		result.Status = "dimension_mismatch"
		result.DimensionMismatch = true
		result.ReferenceSize = fmt.Sprintf("%dx%d", rb.Dx(), rb.Dy())
		result.CandidateSize = fmt.Sprintf("%dx%d", cb.Dx(), cb.Dy())
		return result, nil
	}

	result.Width, result.Height = rb.Dx(), rb.Dy()
	result.Pixels = uint64(result.Width) * uint64(result.Height)
	for y := 0; y < result.Height; y++ {
		for x := 0; x < result.Width; x++ {
			r := straightNRGBA(reference, rb.Min.X+x, rb.Min.Y+y)
			c := straightNRGBA(candidate, cb.Min.X+x, cb.Min.Y+y)
			deltas := [4]uint8{
				channelDelta(r.R, c.R), channelDelta(r.G, c.G),
				channelDelta(r.B, c.B), channelDelta(r.A, c.A),
			}
			if deltas == [4]uint8{} {
				result.ExactMatchPixels++
				continue
			}
			if deltas[3] != 0 {
				result.AlphaMismatchPixels++
			}
			if deltas[0] > result.MaxChannelError.Red {
				result.MaxChannelError.Red = deltas[0]
			}
			if deltas[1] > result.MaxChannelError.Green {
				result.MaxChannelError.Green = deltas[1]
			}
			if deltas[2] > result.MaxChannelError.Blue {
				result.MaxChannelError.Blue = deltas[2]
			}
			if deltas[3] > result.MaxChannelError.Alpha {
				result.MaxChannelError.Alpha = deltas[3]
			}
			exceedsTolerance := false
			for _, delta := range deltas {
				if delta > tolerance {
					exceedsTolerance = true
					break
				}
			}
			if !exceedsTolerance {
				result.ToleratedPixels++
				continue
			}
			result.DifferingPixels++
			if len(result.DiffSamples) < maxSamples {
				result.DiffSamples = append(result.DiffSamples, pixelDiff{
					X: x, Y: y, Reference: r, Candidate: c,
				})
			}
		}
	}
	if result.DifferingPixels > 0 {
		result.Status = "different"
	}
	return result, nil
}

// straightNRGBA preserves RGB values in transparent NRGBA pixels. The generic
// color-model conversion would premultiply and lose those values when A is zero.
func straightNRGBA(img image.Image, x, y int) color.NRGBA {
	switch pixels := img.(type) {
	case *image.NRGBA:
		return pixels.NRGBAAt(x, y)
	case *image.NRGBA64:
		c := pixels.NRGBA64At(x, y)
		return color.NRGBA{
			R: channel16To8(c.R), G: channel16To8(c.G),
			B: channel16To8(c.B), A: channel16To8(c.A),
		}
	default:
		return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
	}
}

func channel16To8(value uint16) uint8 {
	return uint8((uint32(value)*255 + 32767) / 65535)
}

func channelDelta(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}

func decodePNG(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %q: %w", path, err)
	}
	defer file.Close()

	img, format, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("%q is not PNG: %w", path, err)
	}
	if format != "png" {
		return nil, fmt.Errorf("%q is %q, not PNG", path, format)
	}
	return img, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("pngdiff", flag.ContinueOnError)
	flags.SetOutput(stderr)
	referencePath := flags.String("reference", "", "reference PNG path")
	candidatePath := flags.String("candidate", "", "candidate PNG path")
	tolerance := flags.Int("tolerance", 0, "maximum allowed absolute difference per RGBA channel (0-255)")
	maxDiffs := flags.Int("max-diffs", 20, "maximum differing pixel samples to include")
	jsonOutput := flags.Bool("json", false, "write machine-readable JSON")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *referencePath == "" || *candidatePath == "" || flags.NArg() != 0 {
		fmt.Fprintln(stderr, "usage: pngdiff -reference reference.png -candidate candidate.png [-tolerance 0] [-max-diffs 20] [-json]")
		return 2
	}
	if *tolerance < 0 || *tolerance > 255 || *maxDiffs < 0 {
		fmt.Fprintln(stderr, "tolerance must be 0..255 and max-diffs must not be negative")
		return 2
	}

	reference, err := decodePNG(*referencePath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	candidate, err := decodePNG(*candidatePath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	result, err := compareImages(reference, candidate, uint8(*tolerance), *maxDiffs)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if *jsonOutput {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(result); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	} else {
		fmt.Fprintf(stdout, "status: %s\nsize: %dx%d\npixels: %d\nexact matches: %d\nwithin tolerance: %d\ndiffering pixels: %d\nalpha mismatches: %d\ntolerance: %d\nmax channel error (RGBA): %d/%d/%d/%d\n",
			result.Status, result.Width, result.Height, result.Pixels, result.ExactMatchPixels,
			result.ToleratedPixels, result.DifferingPixels, result.AlphaMismatchPixels, result.Tolerance, result.MaxChannelError.Red,
			result.MaxChannelError.Green, result.MaxChannelError.Blue, result.MaxChannelError.Alpha)
		if result.DimensionMismatch {
			fmt.Fprintf(stdout, "reference size: %s\ncandidate size: %s\n", result.ReferenceSize, result.CandidateSize)
		}
		for _, sample := range result.DiffSamples {
			fmt.Fprintf(stdout, "diff (%d,%d): reference=%v candidate=%v\n", sample.X, sample.Y, sample.Reference, sample.Candidate)
		}
	}
	if result.Status != "match" {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
