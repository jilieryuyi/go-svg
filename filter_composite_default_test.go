package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGFilterCompositeDefaultOperatorMatchesOver(t *testing.T) {
	render := func(operator string) []byte {
		t.Helper()
		operatorAttribute := ""
		if operator != "" {
			operatorAttribute = ` operator="` + operator + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
				<feComposite in="SourceGraphic" in2="backdrop"` + operatorAttribute + `/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(operator=%q): %v", operator, err)
		}
		return img.Pix
	}

	omitted := render("")
	explicit := render("over")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted feComposite operator must render identically to operator=\"over\"")
	}
}

func TestSVGFilterCompositeArithmeticDefaultsCoefficientsToZero(t *testing.T) {
	render := func(coefficients string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
				<feComposite in="SourceGraphic" in2="backdrop" operator="arithmetic" ` + coefficients + `/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(coefficients=%q): %v", coefficients, err)
		}
		return img.Pix
	}

	omitted := render("")
	explicit := render(`k1="0" k2="0" k3="0" k4="0"`)
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted arithmetic coefficients must default to zero")
	}
}

func TestSVGFilterCompositeDefaultInputMatchesSourceGraphic(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inputAttribute := ""
		if input != "" {
			inputAttribute = ` in="` + input + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feComposite` + inputAttribute + ` in2="SourceGraphic"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(input=%q): %v", input, err)
		}
		return img.Pix
	}

	omitted := render("")
	explicit := render("SourceGraphic")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted first-primitive feComposite in must default to SourceGraphic")
	}
}

func TestSVGFilterCompositeRequiresSecondInput(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feComposite operator="over"/></filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	if _, err := Render(source, opts); err == nil {
		t.Fatal("feComposite without required in2 must be rejected")
	}
}

func TestSVGFilterCompositeDefaultInputUsesPreviousPrimitiveResult(t *testing.T) {
	render := func(input string) []byte {
		t.Helper()
		inputAttribute := ""
		if input != "" {
			inputAttribute = ` in="` + input + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f">
				<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
				<feComposite` + inputAttribute + ` in2="SourceGraphic"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(source, opts)
		if err != nil {
			t.Fatalf("Render(input=%q): %v", input, err)
		}
		return img.Pix
	}

	omitted := render("")
	explicit := render("backdrop")
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted feComposite in after a primitive must default to its previous result")
	}
}

func TestSVGFilterCompositeArithmeticAcceptsLargeFiniteCoefficients(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f">
			<feComposite in="SourceGraphic" in2="SourceGraphic" operator="arithmetic" k4="20"/>
		</filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	if _, err := Render(source, opts); err != nil {
		t.Fatalf("finite arithmetic coefficient outside an arbitrary implementation range must be accepted: %v", err)
	}
}

func TestSVGFilterCompositeArithmeticRejectsNonFiniteCoefficients(t *testing.T) {
	for _, coefficient := range []string{"NaN", "Inf", "-Inf"} {
		t.Run(coefficient, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><filter id="f">
					<feComposite in="SourceGraphic" in2="SourceGraphic" operator="arithmetic" k1="` + coefficient + `"/>
				</filter></defs>
				<rect width="8" height="8" fill="red" filter="url(#f)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			if _, err := Render(source, opts); err == nil {
				t.Fatalf("non-finite arithmetic coefficient %q must be rejected", coefficient)
			}
		})
	}
}

func TestSVGFilterCompositeLighterOperatorIsAccepted(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f">
			<feFlood flood-color="blue" flood-opacity="0.5" result="backdrop"/>
			<feComposite in="SourceGraphic" in2="backdrop" operator="lighter"/>
		</filter></defs>
		<rect width="8" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	if _, err := Render(source, opts); err != nil {
		t.Fatalf("SVG2 feComposite operator=lighter must be accepted: %v", err)
	}
}
