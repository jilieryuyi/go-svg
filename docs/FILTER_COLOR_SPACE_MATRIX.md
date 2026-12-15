# Filter color-space applicability matrix

Date: 2026-12-16

Normative baseline: Filter Effects Module Level 1 §10. The initial value of `color-interpolation-filters` is `linearRGB`; the property applies to filter primitives, but the specification explicitly says it has no effect on `feOffset`, `feImage`, `feTile`, or `feFlood`. `feDisplacementMap` has a further special rule: the property applies only to its `in2` displacement-map image, not its primary `in` image.

Primary reference: https://www.w3.org/TR/filter-effects-1/#ColorInterpolationFiltersProperty
Current draft: https://drafts.csswg.org/filter-effects/#ColorInterpolationFiltersProperty

## Implementation audit

| Primitive | Selected-space operation / conversion path | Input-specific rule | Output storage handling | Evidence / open work |
|---|---|---|---|---|
| feBlend | Convert both inputs before blend | Both inputs | Convert result back to renderer storage | Existing blend color-space tests; complete mode matrix still open |
| feColorMatrix | Convert primary input before matrix | Primary input | Convert result back | Existing color matrix and conversion tests; full type matrix open |
| feComponentTransfer | Convert primary input before transfer | Primary input | Convert result back | Existing tests; table/function boundary matrix open |
| feComposite | Convert both inputs before Porter-Duff/arithmetic | Both inputs | Convert result back; arithmetic channel preservation is special-cased | Existing arithmetic and color-space regressions; renderer verification open |
| feConvolveMatrix | Convert primary input before convolution | Primary input | Convert result back | Existing convolve color-space coverage to audit against preserveAlpha and kernelUnitLength |
| feDiffuseLighting | Pass selected space to lighting renderer | Primary height-map input; lighting color resolution is separate | Lighting renderer emits selected-space result then caller converts as implemented | Added colored-channel public-Render regression for sRGB/linearRGB; test execution and independent reference oracle pending |
| feDisplacementMap | Convert displacement map only | in2 only; primary in remains in its existing premultiplied representation | No whole-result conversion | Added public-Render sRGB/linearRGB comparison using a mid-gray named feFlood map; execution pending |
| feDropShadow | Compose shadow and source in selected space | Primary source and generated shadow are separately converted before compositing | Convert composited output back | Added public-Render translucent shadow comparison under sRGB/linearRGB; execution pending |
| feGaussianBlur | Convert primary input before convolution | Primary input | Convert result back | Existing blur color-space test; runtime/reference validation open |
| feMerge | Convert every node input before ordered merge | Each feMergeNode independently | Convert merged output back | Added public-Render overlapping translucent named-result comparison under sRGB/linearRGB; execution pending |
| feMorphology | Convert primary input before component-wise min/max | Primary input | Convert result back | Existing morphology coverage; color-space edge matrix open |
| feOffset | No color-space conversion | Primary input passed through geometric resampling | No conversion | L182 corrected fractional sampling; new public Render equivalence regression authored |
| feFlood | No color-space conversion | No image input | Generated flood color remains in renderer storage | Added public-Render sRGB/linearRGB equality coverage; execution pending |
| feImage | No color-space conversion | Referenced image/resource | Referenced image remains in renderer storage | Added public-Render sRGB/linearRGB equality coverage using an internal fragment; execution pending |
| feTile | No color-space conversion | Repeats selected input region | Repeated pixels remain in renderer storage | Added public-Render sRGB/linearRGB equality coverage; periodic-region behavior audited separately; execution pending |
| feTurbulence | Generate channels in selected space | No image input | Convert generated linearRGB result back to renderer storage | Existing source audit; full seed/octave/stitch color-space oracle open |
| feSpecularLighting | Pass selected space to lighting renderer | Primary height-map input; lighting color resolution is separate | Lighting renderer emits selected-space result then caller converts as implemented | Colored-channel public-Render regression authored for sRGB/linearRGB; execution and independent reference oracle pending |

## Cross-primitive conclusions

1. The selected space is a property of each primitive; it is not a permanent global encoding for all intermediate surfaces. This implementation stores surfaces in its renderer representation and converts around operations that require linearRGB.
2. Multi-input primitives must convert every participating input independently, except feDisplacementMap, whose primary image must not be converted by this property.
3. feMerge must apply the selected operation space to every merge node, not just the first input.
4. feOffset, feImage, feTile, and feFlood are explicit no-effect exceptions. A generic wrapper that converts every primitive input/output would be incorrect.
5. Lighting primitives need separate reference-pixel validation because their equations combine height-derived normals, lighting color, and selected interpolation space.
6. Tests that merely compare sRGB and linearRGB outputs are insufficient unless their expected pixels independently encode the normative rule. The L182 feOffset equality test is appropriate because the specification explicitly requires no effect.

## Remaining acceptance work

- Execute the authored displacement-map, feMerge, feDropShadow, lighting, and no-effect public-Render regressions; authored coverage is not passing evidence.
- Add discriminating expected-pixel oracles for lighting and feDropShadow, then compare those cases with an independent SVG renderer.
- Complete mode/type boundary coverage for feBlend, feColorMatrix, feComponentTransfer, feComposite, feConvolveMatrix, feMorphology, and feTurbulence.
- Execute focused and full Go suites when a local Go environment is available; CI failures remain tracked separately from implementation progress.
- Keep implementation resource limits separate from normative color-space semantics.


## L184–L186 pixel-level regressions authored (2026-12-16)

- `filter_displacement_map_color_space_test.go`: uses a mid-gray named feFlood as in2 and compares displacement output under sRGB and linearRGB. The implementation branch converts only in2; in1 is passed unchanged to displacement sampling.
- `filter_merge_color_space_inputs_test.go`: merges two overlapping translucent named feFlood results and compares sRGB versus linearRGB output, exercising conversion of each feMergeNode input.
- `filter_drop_shadow_color_space_test.go`: compares a translucent colored drop shadow composited with its source under sRGB and linearRGB.

All three are public-`Render` tests. They are authored, not executed; independent renderer comparisons remain pending.


## L187–L188 focused acceptance additions (2026-12-16)

- Lighting: strengthened the public-`Render` pipeline tests for both `feDiffuseLighting` and `feSpecularLighting` with a non-gray `#804020` lighting color. The assertions preserve channel ordering and separately enforce diffuse opacity and specular premultiplied-alpha behavior.
- No-effect exceptions: added `filter_color_interpolation_no_effect_exceptions_test.go` for `feFlood`, `feImage`, and `feTile`, requiring byte-identical public-`Render` output under sRGB and linearRGB. L182 already covers `feOffset`.

These tests are authored but have not been executed. Independent renderer comparison remains outstanding.


## L189 — conversion-boundary and scratch-lifecycle source audit (2026-12-16)

Reviewed the execution branches in `filter.go` and the lighting renderers:

- Single-input color operations (`feComponentTransfer`, `feConvolveMatrix`, `feMorphology`, and the blur/matrix paths) use a separate linearRGB input surface and convert the operation result back when the selected space is linearRGB. Zero-radius morphology avoids an unnecessary conversion because it performs a pixel copy.
- Multi-input blend/composite paths convert their participating inputs independently. `feMerge` reuses one scratch surface, reconverts it for each node, composites in node order, then converts the merged output back.
- `feDisplacementMap` converts only its map input and releases that temporary after sampling; the primary input is not passed through the color transfer.
- `feDropShadow` converts the generated shadow and source for composition, then returns the result to renderer storage.
- `feDiffuseLighting` and `feSpecularLighting` decode lighting-color channels in linearRGB when selected and encode their generated color for renderer storage. Their height field remains alpha-derived; source RGB does not determine surface normals.
- `feFlood`, `feImage`, `feTile`, and `feOffset` have no selected-space conversion in their execution branches, matching the explicit no-effect rule.

This was a source audit, not runtime proof. Temporary allocation failure paths and all in-place conversion cases still require executed tests. No additional production change was made in L189 because the inspected paths follow the intended per-primitive conversion model.

Next L190: reconcile every row against Filter Effects §10, remove stale work-queue items, and publish a truthful coverage status. Execute the focused suite when a local Go environment is available; compare pixel-sensitive cases with an independent SVG renderer.


## L189 conversion-boundary and temporary-surface audit (2026-12-16)

Reviewed the color-space conversion sites in `filter.go` for blur, color matrix, component transfer, displacement map, drop shadow, turbulence, convolution, morphology, blend, composite, lighting, and merge.

- Single-input color operations use a temporary converted input and convert their output back before it is exposed as a named filter result.
- Multi-input blend/composite convert both inputs; feMerge converts each node input through a reusable scratch surface and converts the completed merge back.
- feDisplacementMap converts only in2. feOffset, feImage, feTile, and feFlood do not use generic color-space conversion.
- The in-place conversion helper unassociates nonzero-alpha pixels before applying the transfer curve and re-associates afterward; zero-alpha RGB is preserved through the transfer function for arithmetic-composite edge cases.
- Found and fixed a temporary-surface ownership leak: if feMerge could not allocate its linearRGB input scratch surface after allocating the output, the output release callback was not invoked. The error path now releases the output before returning.

This is a source audit, not runtime proof. Tests remain unexecuted and reference-renderer comparisons remain pending.


## L190 matrix reconciliation (2026-12-16)

Reconciled the primitive inventory against Filter Effects Module Level 1 §10 and the per-primitive rules in §9. The matrix now distinguishes source-audited conversion behavior from authored-but-unexecuted pixel tests. The normative no-effect list is feOffset, feImage, feTile, and feFlood; feDisplacementMap converts only in2; feMerge converts every node input. No numeric SVG protocol coverage percentage is claimed because the complete conformance denominator and executed evidence are not yet available.

Status vocabulary for this work: source-audited = inspected implementation path; authored = regression exists; executed = test actually run; reference-verified = compared against an independent renderer. Current newly added regressions are authored only.
