package svg2image

import "testing"

func TestSVGCompositeAcceptsFilterEffectsOperators(t *testing.T) {
	for _, operator := range []string{"over", "in", "out", "atop", "xor", "arithmetic"} {
		t.Run(operator, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<defs><filter id="f">
					<feFlood flood-color="red" result="a"/>
					<feFlood flood-color="blue" result="b"/>
					<feComposite in="a" in2="b" operator="` + operator + `"/>
				</filter></defs>
				<rect width="2" height="2" fill="white" filter="url(#f)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 2, 2
			if _, err := Render(source, opts); err != nil {
				t.Fatalf("SVG 1.1 feComposite operator %q was rejected: %v", operator, err)
			}
		})
	}
}

func TestSVG2CompositeLighterOperatorIsAccepted(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs><filter id="f">
			<feFlood flood-color="red" result="a"/>
			<feFlood flood-color="blue" result="b"/>
			<feComposite in="a" in2="b" operator="lighter"/>
		</filter></defs>
		<rect width="2" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render(source, opts); err != nil {
		t.Fatalf("SVG 2 feComposite operator lighter was rejected: %v", err)
	}
}

func TestSVGCompositeRejectsUnknownOperator(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs><filter id="f"><feComposite in="SourceGraphic" in2="SourceGraphic" operator="plus"/></filter></defs>
		<rect width="2" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render(source, opts); err == nil {
		t.Fatal("unknown feComposite operator must be rejected")
	}
}

func TestSVGCompositeIgnoresArithmeticCoefficientsForOtherOperators(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs><filter id="f">
			<feComposite in="SourceGraphic" in2="SourceGraphic" operator="over" k1="not-a-number"/>
		</filter></defs>
		<rect width="2" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render(source, opts); err != nil {
		t.Fatalf("k1 is not applicable when operator is not arithmetic: %v", err)
	}
}
