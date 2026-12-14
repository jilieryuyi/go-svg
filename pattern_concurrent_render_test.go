package svg2image

import (
	"bytes"
	"errors"
	"sync"
	"testing"
)

var errPatternConcurrentPixelsDiffer = errors.New("pixel buffer differs from sequential baseline")

func TestPatternConcurrentRendersRemainIsolatedAndDeterministic(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12" viewBox="0 0 24 12">
		<defs>
			<pattern id="mixed" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="6" height="6">
				<rect x="0" y="0" width="0.25" height="1" fill="#3366cc"/>
				<circle cx="0.75" cy="0.5" r="0.15" fill="#cc6633"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="12" height="12" fill="url(#mixed)"/>
		<rect x="12" y="0" width="12" height="12" fill="url(#mixed)" transform="scale(1 1)"/>
	</svg>`)

	const workers = 12
	const iterations = 4
	options := make([]Options, workers)
	want := make([][]byte, workers)
	for worker := 0; worker < workers; worker++ {
		options[worker] = Options{Width: 24 + worker, Height: 12 + worker%3}
		baseline, err := Render(src, options[worker])
		if err != nil {
			t.Fatalf("baseline render %d failed: %v", worker, err)
		}
		want[worker] = append([]byte(nil), baseline.Pix...)
	}

	errs := make(chan error, workers*iterations)
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			for iteration := 0; iteration < iterations; iteration++ {
				got, err := Render(src, options[index])
				if err != nil {
					errs <- err
					return
				}
				if !bytes.Equal(got.Pix, want[index]) {
					errs <- errPatternConcurrentPixelsDiffer
					return
				}
			}
		}(worker)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("concurrent render failed: %v", err)
	}
}
