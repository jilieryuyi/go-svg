package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestDisplacementMapSupportsEveryChannelSelector(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for y := 0; y < 2; y++ {
		source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
		source.SetRGBA(1, y, color.RGBA{G: 255, A: 255})
		source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
	}

	tests := []struct {
		name    string
		channel int
		mapping color.RGBA
		yChannel int
		want    color.RGBA
	}{
		{name: "red", channel: 0, yChannel: 1, mapping: color.RGBA{R: 255, G: 128, B: 128, A: 255}, want: color.RGBA{G: 255, A: 255}},
		{name: "green", channel: 1, yChannel: 2, mapping: color.RGBA{R: 128, G: 255, B: 128, A: 255}, want: color.RGBA{G: 255, A: 255}},
		{name: "blue", channel: 2, yChannel: 1, mapping: color.RGBA{R: 128, G: 128, B: 255, A: 255}, want: color.RGBA{G: 255, A: 255}},
		{name: "alpha", channel: 3, yChannel: 1, mapping: color.RGBA{R: 128, G: 128, B: 128, A: 255}, want: color.RGBA{G: 255, A: 255}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapImage := image.NewRGBA(image.Rect(0, 0, 3, 1))
			for x := 0; x < 3; x++ {
				mapImage.SetRGBA(x, 0, tt.mapping)
			}
			got := image.NewRGBA(image.Rect(0, 0, 3, 1))
			displacementMapRGBA(got, source, mapImage, 2, tt.channel, tt.yChannel)
			if pixel := got.RGBAAt(0, 0); pixel != tt.want {
				t.Fatalf("selected channel %d produced %#v, want %#v", tt.channel, pixel, tt.want)
			}
		})
	}
}

func TestDisplacementMapUnpremultipliesPartiallyTransparentMapChannels(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for y := 0; y < 2; y++ {
		source.SetRGBA(0, y, color.RGBA{R: 255, A: 255})
		source.SetRGBA(1, y, color.RGBA{G: 255, A: 255})
		source.SetRGBA(2, y, color.RGBA{B: 255, A: 255})
	}

	mapImage := image.NewRGBA(image.Rect(0, 0, 3, 1))
	for x := 0; x < 3; x++ {
		// Store a straight-red value of 255 at alpha 128. image.RGBA
		// premultiplies it internally; the selector must recover 255.
		mapImage.Set(x, 0, color.NRGBA{R: 255, G: 128, A: 128})
	}

	got := image.NewRGBA(image.Rect(0, 0, 3, 1))
	displacementMapRGBA(got, source, mapImage, 2, 0, 1)
	if pixel := got.RGBAAt(0, 0); pixel != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("partially transparent map sample = %#v, want +1px green source sample", pixel)
	}
}
