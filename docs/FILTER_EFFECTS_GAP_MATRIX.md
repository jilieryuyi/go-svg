# Filter Effects conformance gap inventory

Date: 2026-12-20

Status vocabulary:
- **Authored**: focused source or render tests exist in the repository; this is not evidence that they pass.
- **Partial audit**: selected behavior has been inspected and/or tested, but the complete normative contract is not closed.
- **Open**: a systematic primitive-level contract matrix is still required.
- **Unverified**: Go execution and independent renderer comparison have not been completed.

This inventory is a work queue, not a conformance percentage. The project has not yet established a complete normative denominator, version profile, optional-feature policy, or unsupported-feature accounting needed to claim 100%.

| Primitive / feature | Known authored coverage in current work | Remaining contract gaps / next checks | Status |
|---|---|---|---|
| feBlend | Defaults, all 16 modes, separable/non-separable equations, premultiplied bounds, region/input matrices, public-Render mode acceptance | Execute new all-16-mode public-Render expected-pixel matrix; complete mode × color-space/alpha matrix, malformed values, chained inputs, and independent renderer | Authored; unverified |
| feColorMatrix | SVG number-list grammar, malformed separators/counts, unrestricted matrix coefficients, saturate domain, hueRotate, all four operation types, omitted-value defaults, sRGB/linearRGB, alpha premultiplication, and public-Render primitive-subregion chaining | Execute current suite; complete the color-space × alpha × region cross-product and independent renderer comparison | Authored; unverified |
| feComponentTransfer | All five function types, channel defaults, last duplicate wins, table interpolation, discrete bins, empty table identity, empty discrete rejection, SVG number-list grammar and count bounds, alpha premultiplication, public-Render pixel matrix | Execute full group; finish short/single-entry table boundaries, per-channel color-space × alpha × region cross-product and independent renderer comparison | Authored; unverified |
| feComposite | Operator/default matrix, arithmetic channels, named results, region and color-space chaining; public-Render operator matrix authored | Execute all-operator pixel oracle; extend arithmetic coefficient and translucent/disjoint cross-product; independent renderer comparison | Authored; unverified |
| feConvolveMatrix | Kernel grammar and SVG whitespace boundaries; zero/negative KUL components are errors under the SVG 1.1 baseline; current CSSWG editor's draft specifies default fallback and remains a separately tracked profile difference; 180-degree kernel orientation; divisor/bias and preserveAlpha; explicit affine KUL lattice with bilinear input/output resampling; edgeMode duplicate/wrap/none (published Filter Effects Level 1) plus mirror (current CSSWG editor's draft); non-zero raster origins, anisotropic filterRes, color-interpolation, primitive-subregion clipping, partial-allocation rollback; region/chaining cases | Execute full grouped suite; complete order/kernel/divisor/bias and invalid-value cross-products; compare fractional affine bounds and output pixels against independent renderers for both published and draft profiles | Authored; unverified |
| feDiffuseLighting | Existing parser/lighting source coverage | Normative lighting equation, surfaceScale, kernelUnitLength, lighting-color and region pixel oracles | Open |
| feDisplacementMap | Input/map bounds, channel unpremultiplication, fractional sampling, primitive clip, in2-only color-space regression authored | Complete channel-selector × scale matrix; execute tests and compare reference renderer | Partial audit; unverified |
| Lighting children | DistantLight, PointLight, SpotLight parser validation | Lighting geometry and attenuation reference-pixel coverage | Open |
| feDropShadow | Existing render/parser coverage; translucent sRGB/linearRGB compositing regression authored | Complete expansion equivalence to primitive chain; execute subregion/color-space/edge matrix and compare renderer | Partial audit; unverified |
| feFlood | Region overrides, empty/zero-area subregion | Flood opacity/color inheritance, invalid values, color-space and region combinations | Partial audit; unverified |
| feGaussianBlur | Deviation grammar, kernel invariants, sampling, color space, alpha, region clipping | Executed tests and renderer comparison; remaining edge/intermediate precision questions | Partial audit; unverified |
| feImage | Existing href/resource and placement coverage | External resource/security profile, preserveAspectRatio, input-independent region, color space | Open |
| feMerge / feMergeNode | Input aggregation, defaults, empty named results, multi-result composition, translucent per-input color-space regression authored | Full node order, duplicate references, invalid/forward refs, execute color-space matrix and compare renderer | Partial audit; unverified |
| feMorphology | Radius grammar/defaults; zero/omitted/one-axis-zero transparent-black output; positive anisotropic radii; component-wise RGBA extrema; SourceAlpha; finite-surface edges; primitive region; linearRGB/sRGB selection; deque and full RGBA rectangular-window oracles; named-result-to-feTile chains | Execute complete group; rotated/sheared primitive-coordinate kernels are explicitly unsupported; audit infinite constant/tile inputs and periodic boundary interaction; independent renderer comparison | Authored; unverified |
| feOffset | Existing defaults, fractional/negative offsets, and input/primitive region coverage | Fractional resampling must remain independent of color-interpolation-filters (L182 regression added); verify all edge/alpha cases and renderer behavior | Partial audit; unverified |
| feSpecularLighting | Existing parser/lighting source coverage | Normative lighting equation, specularExponent, lights, color-space and pixel oracle | Open |
| feTile | Input-region selection, periodic copy, empty input clearing; negative destination origin, clipped source region, non-square named-result periods, output-subregion phase, partial SourceAlpha | Execute complete group; remaining infinite-input/region interactions and independent renderer comparison | Authored; unverified |
| feTurbulence | Existing parameter/parser coverage | Stitching, fractalNoise/turbulence, seed/octaves, color-space, region and reference image oracle | Open |

## Cross-cutting contracts

1. Filter primitive input defaults and named-result resolution: selected families covered; a complete per-primitive matrix is still required.
2. Filter region versus primitive subregion: focused cases exist for several primitives; full intersection matrix remains open.
3. color-interpolation-filters: do not infer complete support from one primitive's tests; build an explicit per-primitive matrix.
4. SVG 1.1 background inputs (BackgroundImage, BackgroundAlpha): track as a separate compatibility slice, including actual background capture semantics.
5. Invalid/unsupported inputs and implementation resource caps: distinguish normative invalidity from deliberate safety limits.
6. Resource allocation, overflow, cleanup, and maximum surface dimensions: audit each primitive and failure path.
7. Rendering acceptance: every pixel-sensitive row requires successful Go execution and at least one independent SVG renderer comparison.

## Priority queue

- P0: obtain an executing CI runner and execute all authored filter tests; fix demonstrated compile/runtime failures. Keep CI as a release gate; if hosted execution is blocked, report the infrastructure limitation without waiving validation.
- P1: close color-interpolation-filters and filter-region × primitive-subregion matrices across all implemented primitives.
- P2: complete morphology/feTile periodic and infinite-extent semantics; displacement and convolution boundary reference cases.
- P3: complete turbulence, lighting, feImage external-resource, and SVG 1.1 background-input acceptance.
- P4: define the complete SVG conformance denominator/profile and publish a measured percentage only after executed evidence is available.


## L182 color-space applicability correction (2026-12-16)

The normative Filter Effects §10 text explicitly says color-interpolation-filters has no effect on feOffset, feImage, feTile, or feFlood. Source inspection found feOffset converted its input to linearRGB before fractional sampling and converted the result back, making fractional offsets vary with a property that must not affect this primitive.

Corrected the feOffset execution path to validate the property value but perform fractional sampling directly on the stored input channels, without gamma conversion. Added `filter_offset_ignores_color_interpolation_test.go`, which compares public-`Render` outputs for the same fractional offset under sRGB and linearRGB and requires byte-for-byte identity.

The other listed no-effect primitives are already not converted in their execution branches; their behavior remains part of the follow-up audit. Test execution and independent renderer comparison remain pending.


L184–L186 update (2026-12-16): public-`Render` regression tests have been authored for feDisplacementMap's in2-only conversion, feMerge per-node input conversion, and feDropShadow source/shadow compositing in sRGB versus linearRGB. These tests remain unexecuted and do not change the verification status to passed.


L187–L188 update (2026-12-16): strengthened lighting color-space public-Render tests for both diffuse and specular lighting using a non-gray lighting color, and authored no-effect equality tests for feFlood, feImage (internal fragment), and feTile. feOffset's no-effect test was added in L182. All newly authored tests remain unexecuted; no conformance status is promoted to verified.


L189 update (2026-12-16): completed a static source audit of per-primitive color-space conversion boundaries and scratch-surface reuse/release patterns. Found and fixed feMerge output cleanup when linearRGB scratch allocation fails. This does not close runtime verification; all authored color-space regressions remain unexecuted and independent renderer comparison is outstanding.


L190 update (2026-12-16): reconciled the color-space applicability matrix against Filter Effects §10, removed stale test-authoring work items, and clarified evidence states. New regressions remain authored but unexecuted; independent renderer verification is still open. No overall SVG protocol coverage percentage is claimed without a defined denominator and executed conformance results.


L191 update (2026-12-16): added `filter_blend_public_render_pixel_matrix_test.go`, which renders all 16 SVG feBlend modes through the public Render API and checks fixed sRGB output pixels for opaque named source/backdrop inputs. Existing formula-level tests cover separable and non-separable equations, and existing render tests cover acceptance, alpha, color-space, no-composite, and region behavior. The new expected-pixel test is authored but unexecuted; independent renderer comparison remains pending.


L192 update (2026-12-16): added `filter_composite_public_render_pixel_matrix_test.go` for over, in, out, atop, xor, lighter, and arithmetic. The public-Render fixture uses two half-transparent named flood inputs and checks fixed RGBA output, including a nontrivial four-coefficient arithmetic equation. Existing tests remain responsible for disjoint regions, transparent/opaque boundaries, and arithmetic clamping. New test authored but not executed; independent renderer comparison pending.



L193 update (2026-12-16): added `filter_color_matrix_public_render_pixel_matrix_test.go`. The public-Render pixel matrix covers all four feColorMatrix types (matrix, saturate, hueRotate, luminanceToAlpha), and a separate public-Render regression verifies alpha transformation and RGB re-premultiplication. The matrix case exercises comma/whitespace value-list parsing. Existing parser tests cover malformed lists and type-specific cardinality. These tests are authored but not executed; independent renderer comparison remains pending. The feColorMatrix row remains open until execution, full values/type boundary review, and reference comparison are complete.

Next: L194 public-Render expected-pixel matrix for feComponentTransfer function types and alpha/channel behavior.



L194 update (2026-12-16): added `filter_component_transfer_public_render_pixel_matrix_test.go`. Public-Render expected-pixel cases cover identity, table, discrete, linear, and gamma transfer functions, plus alpha-channel transfer with RGB re-premultiplication. Existing tests provide complementary boundary, table grammar, duplicate-channel, clamping, and near-transparent coverage. New tests are authored but not executed; independent renderer comparison remains pending. The feComponentTransfer row remains open until its complete normative matrix and verification gates are met.

Next: L195 audit cross-primitive color-space, named-result, alpha, and subregion interactions for feColorMatrix and feComponentTransfer.



L195 update (2026-12-16): audited existing color-matrix/component-transfer coverage and added `filter_color_matrix_component_transfer_subregion_render_test.go`. Existing tests already cover linearRGB named-result chains, channel-specific transfer functions, and generic primitive clipping. The new public-Render fixture covers the previously missing cross-product: feColorMatrix named output clipped to its explicit primitive subregion, consumed by feComponentTransfer under linearRGB, then clipped by a second overlapping subregion. Its fixed pixel oracle requires the expected transformed color at the one-pixel intersection and transparency elsewhere. Authored but not executed; independent renderer comparison pending.

Next: L196 feConvolveMatrix normative algorithm and public-Render pixel-oracle audit.



L196 update (2026-12-16): audited the existing feConvolveMatrix suite and added `filter_convolve_2d_edge_modes_public_render_test.go`. Existing tests cover defaults, kernel validation, bias/divisor, target bounds, preserveAlpha, non-square kernels, kernelUnitLength, named results, and primitive subregions; direct 2D wrap tests existed but did not cover the full XML-to-Render path for all edge modes. The new 2×2 public-Render fixture checks fixed top-left pixels for duplicate, wrap, and none when the selected 2D tap crosses both axes. Authored but not executed; independent renderer comparison pending.

Next: L197 feMorphology normative semantics and public-Render pixel-oracle audit.



L197 update (2026-12-16): audited existing feMorphology tests for defaults, independent radii, 2D behavior, alpha/source-alpha handling, transparent gaps, edge behavior, RGBA reference comparisons, color-space handling, and scratch allocation failure. Added `filter_morphology_primitive_subregion_render_test.go` to cover explicit primitive clipping after dilation expands the input. The public-Render oracle requires only the 1×1 explicit primitive subregion to remain visible. Authored but not executed; independent renderer comparison pending.

Next: L198 feTurbulence normative algorithm and deterministic public-Render pixel audit.



L198 update (2026-12-16): normative Filter Effects Level 1 §9.21 audit found that 8-bit output may clamp numOctaves to 9, while the implementation accepted only 1–8 and allocated eight octave slots. Updated the parser limit and octave configuration capacity to 9. Added `filter_turbulence_nine_octaves_render_test.go` to verify parser acceptance, public-Render pixel difference from eight octaves, and deterministic nine-octave output. Authored but not executed; independent renderer comparison pending.

Remaining feTurbulence audit: numeric-domain restrictions for baseFrequency and seed, safe large-value handling, and public-Render coverage of SVG attribute defaults and stitchTiles behavior.



L199 update (2026-12-16): removed undocumented feTurbulence numeric caps that rejected finite positive baseFrequency above 4 and finite seeds beyond ±1e9. Added a bounds/octave-aware coordinate representability guard to prevent integer lattice overflow, and a float-based seed normalization path that truncates toward zero and safely applies the PRNG modulus rules before int64 conversion. Added `filter_turbulence_numeric_domain_test.go` and `filter_turbulence_numeric_domain_render_test.go` for numeric boundaries and public-Render coverage. Tests are authored but not executed; independent renderer comparison pending.

Remaining feTurbulence work: public-Render defaults and non-origin/non-square stitchTiles region verification, followed by complete comparison with SVG 1.1 and Filter Effects Level 1 algorithms.



L200 update (2026-12-16): added `filter_turbulence_defaults_stitch_render_test.go`. Public Render now has authored cases comparing omitted feTurbulence attributes to all five initial values and exercising parsed stitchTiles on a non-square primitive region with non-zero origin and non-integral axis frequencies. The fixture checks deterministic output, stitch/noStitch distinction, and transparent pixels outside the primitive subregion. Tests are authored but not executed; independent renderer comparison pending.

Next: L201 independent audit of feTurbulence PRNG, channel gradient tables, interpolation, octave accumulation, alpha premultiplication, and color-space behavior.



L201 update (2026-12-16): audited production PRNG initialization, four-channel gradient generation, shared lattice shuffle, cubic Perlin interpolation, and octave/channel ordering against Filter Effects Level 1 §9.21. Added `filter_turbulence_w3c_reference_test.go`, an independent reference implementation using direct Park–Miller multiplication/modulus and separate table/noise functions. It compares all 514 extended lattice and gradient entries and multiple Perlin sample coordinates for four channels and five seeds. No production change was indicated by source comparison. Test authored but not executed; independent browser renderer comparison remains pending.

Next: independent stitched sampling oracle and output accumulation / premultiplied RGBA comparisons.



L202 update (2026-12-16): extended the independent W3C reference test with separately implemented nearest-relative stitch-frequency adjustment and stitched lattice lookup. Compares all four channels across five octave periods for non-square dimensions, non-zero tile origin, and non-integral X/Y base frequencies, including per-octave wrap recurrence. Authored but not executed; final RGBA and browser renderer comparisons remain pending.



L203 update (2026-12-16): added `filter_turbulence_output_reference_test.go`. An independent W3C reference now compares final per-channel octave accumulation, turbulence/fractalNoise mapping, 8-bit clamp/rounding, and RGB premultiplication by generated alpha for every pixel in a non-origin image rectangle. Covers both turbulence types and four channels. This complements the L201 PRNG/table/noise oracle and L202 stitch oracle. Test authored but not executed; browser/reference-renderer comparison pending.

Next: public-Render fixed-pixel sRGB/linearRGB fixtures with partial alpha, using the independent output oracle.



L204 update (2026-12-16): added `filter_turbulence_colorspace_reference_test.go`. For both turbulence types, every generated linearRGB pixel is checked against the independent L203 oracle; conversion to sRGB is then compared against a separately expressed transfer curve that unpremultiplies/re-premultiplies RGB while preserving generated alpha, including partial transparency. Existing public Render tests cover interpolation mode selection and inheritance. Test authored but not executed; browser/reference-renderer comparison pending.

Next: independent public-Render pixel checks including primitive subregion clipping and compositing.



L205 update (2026-12-16): added `filter_turbulence_public_render_reference_test.go`. The public `Render` API is checked pixel by pixel against the independent W3C reference for both turbulence types, four octaves, fixed seed, non-integral two-axis frequencies, and sRGB/linearRGB. The linearRGB reference independently converts to sRGB with premultiplied alpha. Test authored but not executed; browser/reference-renderer comparison pending.

Next: public-Render reference fixtures for non-origin primitive subregions, transparent clipping and downstream filter compositing.



L206 update (2026-12-16): added `filter_turbulence_subregion_composite_render_test.go`. Public Render is checked against the independent oracle for a non-origin/non-square fractalNoise primitive subregion, with transparent pixels required outside it. A second end-to-end fixture verifies that a named turbulence result survives an identity arithmetic feComposite unchanged. Tests authored but not executed; reference-renderer comparison pending.



L207 update (2026-12-16): added `filter_turbulence_filter_region_intersection_render_test.go`. Public Render checks partial overlap between a non-origin filter region and a separately positioned primitive subregion against the independent turbulence pixel oracle; pixels outside the intersection must be transparent. A disjoint filter/primitive pair must produce fully transparent output. Tests authored but not executed; independent renderer comparison pending.



L208 update (2026-12-16): added `filter_turbulence_named_result_reference_render_test.go`. Public Render compares forward and unresolved result references with the current-input fallback using an identity arithmetic composite. A zero-width feFlood named result is then passed to feGaussianBlur to verify that an explicitly empty input subregion remains empty. Tests authored and committed, not executed; independent renderer parity pending.


- **L2167 update (2026-12-19):** Filter Effects Level 1 §§9.4 and 9.16 audit found and corrected the empty-`feMerge` default-subregion case. An `feMerge` with zero `feMergeNode` children has no referenced input images, so its default primitive subregion is the complete filter region. Added a grouped helper regression in `filter_test.go`; runtime and independent renderer verification remain pending.


- **L2168 update (2026-12-19):** corrected the empty-geometry structural-validation test matrix: zero-child `feMerge` is valid under §9.16's "any number" content model. Added a positive preflight regression in the consolidated `filter_test.go`. Runtime execution and renderer parity remain pending.


- **L2169 update (2026-12-19):** replaced a stale empty-`feMerge` region test that expected the previous primitive's region. New grouped coverage checks both no children and descriptive-only children and expects the full filter region. Test execution and renderer parity remain pending.


- **L2170 update (2026-12-19):** extended zero-node merge rendering coverage to verify that an empty named result remains transparent when consumed by a subsequent `feOffset`; runtime execution and renderer parity remain pending.


- **L2171 update (2026-12-19):** added grouped tests for empty `feMerge` with explicit primitive subregions: partial component override, region outside filter bounds, zero width, and zero height. Existing resolver appears aligned; execution and renderer parity pending.


- **L2172 update (2026-12-19):** added grouped rendering coverage for a zero-width explicit empty-merge named result consumed by `feOffset`, `feComposite` (both inputs empty), and `feBlend` (both inputs empty). Commit-boundary clipping appears consistent; execution and renderer parity pending.


- **L2173 update (2026-12-19):** added shared region-resolver tests for all-empty and mixed empty/non-empty named operands across `feBlend`, `feComposite`, and `feDisplacementMap`, plus omitted-`in2` defaulting to `SourceGraphic`. Execution and renderer parity pending.


## L2187 — enum and attribute-presence audit checkpoint (2026-12-20)

- Inspected Filter Effects attribute presence/default handling for `feTurbulence`, `feConvolveMatrix`, `feBlend`, and `feMorphology` in preflight and render paths.
- Existing grouped `filter_test.go` coverage already includes the relevant empty/invalid enum and numeric cases. No redundant test cases or new files added.
- L2186 flood empty-value cases are present in the source but not executed: latest Actions run #17308 remains queued with no steps. `go test`, `go vet`, and independent renderer parity remain pending.
- Next: continue audit of `feComponentTransfer` function attributes and lighting primitive attribute defaults/validation, comparing specification requirements with preflight and raster execution.


## L2188 — feComponentTransfer table/discrete empty-list semantics (2026-12-20)

- Corrected the distinction required by the Filter Effects transfer-function definitions: `type="table"` with omitted/empty `tableValues` is identity; `type="discrete"` requires at least one entry and now rejects omitted, empty, or whitespace-only lists.
- Added grouped parser tests in `filter_test.go` and removed contradictory stale public-render invalid fixtures for the omitted-table identity case.
- Normative reference: https://www.w3.org/TR/filter-effects/#element-attrdef-fecomponenttransfer-tablevalues
- Commits: `5895a71`, `ebdffc4`, `a15fc6b`. Runtime tests, vet, and independent renderer parity remain pending because Actions has not produced an execution for the latest SHA.


## L2189 — duplicate feComponentTransfer channel test correction (2026-12-20)

- Spec §9.7 says the last occurrence of a repeated channel transfer function is used. `parseComponentTransfer` already applies document-order overwrite, and the dedicated `TestRenderComponentTransferDefaultsAndLastDuplicateWin` verifies it.
- Removed the conflicting fixture from `TestSVGFilterComponentTransferRejectsInvalidFunctions` that marked two valid `feFuncR` elements as invalid. No production code change; same consolidated test file.
- Commit: `f493d04a910df3310f08979b8c78cb0a09008533`. Test execution and independent renderer parity remain pending.
- Reference: https://www.w3.org/TR/filter-effects/#element-attrdef-fecomponenttransfer-type


## L2190 — Lighting kernelUnitLength: version-profile conflict (2026-12-20; corrected by L2193)

- The earlier claim that all target profiles should fall back for non-positive values was too broad. SVG 1.1 §15.14 explicitly treats zero/negative `kernelUnitLength` as an error; Filter Effects Module Level 1 §9.10 specifies fallback to the default interval.
- The current renderer's SVG 1.1 compatibility path and consolidated parser tests reject non-positive values. Do not replace this with the Level 1 fallback without introducing an explicit profile/version selection.
- The attempted fallback change in commit `871a78c358faeab889132f1806fb6a3f11362f28` is historical and is not the current behavior. The current-main implementation and tests are authoritative for the SVG 1.1 baseline.
- References: https://www.w3.org/TR/SVG11/#feDiffuseLighting ; https://www.w3.org/TR/filter-effects/#element-attrdef-fediffuselighting-kernelunitlength


## L2191 — Signed `surfaceScale` values (2026-12-20)

- Normative definitions describe `surfaceScale` as `<number>` without a non-negative restriction. The parser and geometry code previously rejected negative values even though the adjacent lighting coefficients are the attributes explicitly constrained to non-negative numbers.
- Removed negative checks from parse, sample-height, lighting-sampling, bilinear-height, and transformed-normal paths. Negative values invert height polarity; finite-number validation remains in place.
- Added parser coverage for diffuse/specular primitives and render-path coverage for both implementations. Changed invalid-input preflight tests to use NaN rather than a valid signed number.
- Commits: `588b8875262234afd8ab66f6fb871cc169f84e04`, `4c707aba381bd483068f6891e6d03764c7e0fdae`, `ee3314f9bb20ac7b12d634e2159aa47fd78ccc9b`. Runtime/renderer verification pending.
- References: https://www.w3.org/TR/filter-effects/#element-attrdef-fediffuselighting-surfacescale ; https://www.w3.org/TR/filter-effects/#element-attrdef-fespecularlighting-surfacescale


## L2192 — `feSpotLight.specularExponent` is not the surface exponent (2026-12-20)

- The W3C specification says the spot-light `specularExponent` serves a different use case from the `feSpecularLighting` primitive's exponent. The light-source attribute is `<number>` and has no 1–128 bound; that range belongs to the primitive-level surface highlight exponent.
- Removed the inappropriate range checks from parser, runtime preflight, and spotlight attenuation. Finite-value checks remain. The `feSpecularLighting` primitive's 1–128 validation is unchanged.
- Added tests covering finite values `0`, `0.5`, `129`, and `-1`, including direct power-attenuation formula checks.
- Commits: `8f82718274fb0fb935ad35e4a27c0d8375dd34e4`, `09657333bba9ff2134c10a35951f83e484af0b57`, `d9e60382537b0584875368e7e800c11b713d7d92`. Runtime/renderer verification pending.


## L2193 — Keep SVG 1.1 and Filter Effects Level 1 kernelUnitLength semantics separate (2026-12-20)

- Audited the source and consolidated tests after finding a contradiction between the historical L2190 note and current code. Current `parseSVGFilterLightingKernelUnitLength` rejects zero/negative values, matching the SVG 1.1 baseline; `filter_test.go` has a grouped rejection matrix for both lighting primitives and scalar/axis-specific cases.
- Filter Effects Module Level 1 §9.10 instead specifies fallback to the default sampling interval for non-positive values. This is a real edition/profile difference, not a universal parser correction.
- Preserved SVG 1.1 behavior. Any Level 1 fallback support must be introduced only alongside an explicit specification-profile contract and its own tests; do not mix the two editions in one conformance claim.
- Source audit only. Go tests, vet, race, and independent-renderer checks remain unexecuted because Actions has no runner-backed job.


## L2194 — feComponentTransfer numeric domains (2026-12-20)

- Normative §9.7 defines `tableValues`, `slope`, `intercept`, `amplitude`, `exponent`, and `offset` as SVG `<number>` values and specifies the transfer equations without a [-16, 16] bound or a non-negative restriction on gamma exponent.
- Removed the arbitrary magnitude rejection from component-transfer parameters and allowed finite negative gamma exponents. Replaced the generic bounded number-list parser for `tableValues` with a dedicated finite SVG-number parser retaining a 256-entry resource cap and SVG comma-wsp/adjacent-signed-number handling.
- Updated the consolidated invalid-input matrix and added grouped parser regressions for negative exponent and values above 16. Existing module tests remain in `filter_test.go`.
- Source/test commits: `31d4ead122ae0208c89e563c20f7c7c05795f825`, `5979fb009ea84aca1cf6cb3ed6f60ebde08059f1`. Runtime execution, vet, and independent-renderer comparison remain pending.
- Reference: https://www.w3.org/TR/filter-effects/#element-attrdef-fecomponenttransfer-exponent


## L2195 — feComponentTransfer color-space regression coverage (2026-12-20)

- Reconfirmed that `feComponentTransfer` resolves `color-interpolation-filters` through computed style and converts premultiplied surfaces to linearRGB before applying transfer functions, then converts output back. The initial value is linearRGB; explicit sRGB remains supported.
- Added a paired render regression in the existing `filter_test.go`: halving mid-gray channels must produce a brighter encoded result under default linearRGB than under explicit sRGB. This is test coverage for an existing execution path, not a newly claimed implementation feature.
- Test source commit: `4804c1b563193299064b5c43d0e78b79feea35b0`. Runtime test execution remains pending.
- Reference: https://www.w3.org/TR/filter-effects-1/#element-attrdef-filter-color-interpolation-filters


## L2196 — feColorMatrix numeric domains and SVG 1.1 saturate range (2026-12-20)

- Found `parseColorMatrixValues` reused `parseSVGFilterNumberList`, whose generic defensive [-16, 16] bound incorrectly rejected valid matrix coefficients and hueRotate angles. Replaced it with a dedicated SVG-number list parser: finite-number grammar, SVG comma-wsp/adjacent-sign separators, and a 20-value count limit, without an arbitrary magnitude cap.
- Applied the SVG 1.1-specific saturate constraint 0..1. Keep this distinct from Filter Effects Level 1, whose later text describes values outside that range as under/oversaturation. Do not mix edition claims without an explicit profile.
- Added grouped tests for matrix coefficients ±100, a large hue angle, and saturate endpoints/out-of-range values in existing `filter_test.go`.
- Commits: `10cb325ddbec3ad2948e88b8d6c4e1033a12dd4c` (implementation), `a8ca8826e79062aa433ab74eedab99f4af2bd959` (tests). Runtime tests, vet/race, and renderer parity remain pending.
- References: https://www.w3.org/TR/SVG11/filters.html ; https://www.w3.org/TR/filter-effects/#element-attrdef-fecolormatrix-values


## L2197 — feColorMatrix output-channel clamping regression (2026-12-20)

- Audited the pixel path: input RGB is unpremultiplied before the 4x5 matrix, each output component including alpha is clamped to [0,1], and RGB is premultiplied by the resulting alpha before byte conversion. The implementation already follows this ordering.
- Added a consolidated direct pixel regression to `filter_test.go` covering negative green output and red/blue outputs above 1, with exact expected channel clamping.
- Test commit: `87bda2a91a9afbcc858379505ca306f247cf07f5`. Runtime Go tests/vet/race and independent-renderer parity remain pending.


## L2198 — feColorMatrix color-interpolation-filters render regression (2026-12-20)

- Added a public Render regression comparing the default linearRGB behavior with explicit sRGB for a 0.5 RGB matrix on #808080. It asserts the expected encoded-channel ranges, channel equality, opaque alpha, and a clear linearRGB/sRGB difference.
- This tests the existing conversion path around the 4x5 matrix; it does not claim a new color-space implementation. Test commit: `453ffe91d4983640d7bc092fd830a329d0958821`.
- Runtime execution and independent renderer parity remain pending.


## L2199 — feComposite color-interpolation-filters regression (2026-12-20)

- Added a public Render regression for `over` and `lighter`, comparing the default linearRGB path with explicit sRGB. The `over` case verifies linear-light compositing and alpha-aware re-encoding; `lighter` verifies additive premultiplied compositing and clamping.
- Test: `TestSVGFeCompositeHonorsColorInterpolationFilters`, in the existing `filter_test.go`. Test commits: `53526820b5f90513575b959f6d94b8cbecc50a34` and expected-pixel correction `f78d18ea91e9a6f035bc7749a85173817561fb2c`.
- Runtime Go test/vet/race and independent-renderer parity remain pending.



### Public Render: arithmetic zero-alpha RGB revealed by component transfer (L2206)

- End-to-end regression combines two `feFlood` inputs, `feComposite operator="arithmetic"`, and `feComponentTransfer` changing alpha from zero to one while preserving RGB. Runs under inherited linearRGB.
- Test: `TestSVGCompositeArithmeticComponentTransferRevealsZeroAlphaRGB` in `filter_test.go`. Authored but not executed; renderer parity pending.


- Expected public Render pixel corrected to `RGBA{188, 0, 0, 255}`: the intermediate crosses the linearRGB-to-sRGB boundary between primitives, then is decoded/re-encoded by component transfer. Correction commit `4d81e75f1b1977b17a3fa8e5e11bd97bf2719e45`; still unexecuted.


### L2207 — no-composite blend transparent RGB retention

- Preserves stored RGB when `feBlend no-composite="no-composite"` receives a zero-alpha source. This closes an internal intermediate-surface preservation gap relevant to arithmetic outputs followed by later alpha changes.
- Grouped regression: `TestBlendFilterSurfacesNoCompositeTransparentInputs` in `filter_test.go`. Commits `caca60f3`, `e634cf58`. Runtime and conformance verification pending; not counted as accepted coverage yet.


### L2208 — no-composite blend calculation for zero-alpha arithmetic input

- Preserves and processes zero-alpha unassociated RGB through the selected blend mode instead of bypassing blend math. Output alpha remains the source alpha; RGB remains unassociated when that alpha is zero.
- Regressions in `filter_test.go`: `TestBlendFilterSurfacesNoCompositeBlendsZeroAlphaArithmeticRGB` and `TestSVGCompositeArithmeticNoCompositeBlendThenRevealRGB`.
- Commits `294ab87`, `b015e15`, `0de675f`. Runtime verification and conformance status pending.


### L2209 — arithmetic intermediate RGB through blur and offset

- Fixed RGB-to-alpha clamping in Gaussian blur output and fractional `feOffset` interpolation. These operations now process all four components independently, retaining arithmetic-composite values with RGB greater than alpha and zero-alpha RGB.
- Tests: `TestGaussianBlurPreservesArithmeticRGBAboveAlpha`, `TestOffsetRGBAFloatPreservesZeroAlphaArithmeticRGB` in `filter_test.go`.
- `mergeFilterSurface` source-over math and integer `offsetRGBA` were inspected; both already preserve the source RGB components in this scenario. No additional change made.
- Commits `3cc5453`, `519f2af`. Runtime verification pending.


### L2210 — public Render coverage for arithmetic RGB through spatial primitives

- Added `TestSVGCompositeArithmeticSpatialFiltersPreserveZeroAlphaRGB` in `filter_test.go`. Public Render scenarios cover arithmetic -> Gaussian blur -> alpha reveal and arithmetic -> fractional offset -> alpha reveal.
- Commit `3a77ab9`. Runtime verification pending; this is a regression test, not a completed protocol acceptance claim.


### L2210 test expectation correction

- Corrected the new public Render test's expected output ranges after recalculating the fixture: the arithmetic red component is 0.5 in linearRGB (not 1.0); duplicate-edge blur should render approximately sRGB 188, while a 0.25px fractional offset attenuates it to approximately sRGB 165 before alpha reveal. Test commit: `9155b9e4579ce9de41392a9d4cdda81499211cd1`.
- This is an expectation correction only; runtime execution remains pending.


### L2211 — feColorMatrix explicit-empty values distinction (2026-12-20)

- SVG 1.1 Second Edition §15.10 defines type-specific defaults when the `values` attribute is not specified: identity matrix for `matrix`, 1 for `saturate`, and 0 for `hueRotate`. It does not make an explicitly present empty list equivalent to an omitted attribute.
- Fixed `filter.go` so preflight and execution pass attribute-presence information to `parseColorMatrixValuesWithPresence`. Omitted values still use the documented defaults; a present-but-empty value list is rejected for each operation type, including the not-applicable `luminanceToAlpha` case.
- Grouped regressions in existing `filter_test.go`: helper-level omission/empty distinction and public-Render cases for default type/default values plus explicit empty values on all four types.
- Existing test inventory was re-audited: it already includes number-list grammar, malformed separators/counts, numeric domains, all four public pixel oracles, interpolation space, alpha premultiplication, and primitive subregion chaining. The feColorMatrix row is therefore changed from Open to Authored; unverified, not accepted.
- Exact-head Actions run #17848 (ID `50549754851`) is queued with zero jobs exposed. #17847 remains pending. No repository Test/Vet log exists; source compile and test execution remain unverified. No global protocol percentage or clause acceptance changes.


## L195 — feComponentTransfer empty-table contract reconciliation (2026-12-20)

- Reconciled SVG 1.1 Second Edition §15.11: an empty `tableValues` list for `type="table"` is an identity transfer function; a `discrete` function requires a non-empty list to define its steps.
- Found contradictory existing tests in `filter_test.go`: several tests incorrectly expected omitted/empty/whitespace-only `discrete` values to behave as identity, while the parser correctly rejected an empty discrete table and another test already asserted rejection.
- Corrected the conflicting grouped tests to assert identity only for `table`, and removed the public-Render expectation that empty `discrete` is identity. Kept the parser's fail-closed behavior unchanged. No new test file.
- Updated the feComponentTransfer inventory to Authored; unverified. This is a test-contract correction, not a claim of runtime pass or full primitive acceptance.
- Exact-head Actions run #17853 (ID `50549983343`) is pending with no job result available at update time. Repository tests, gofmt, vet, race/resource checks and independent renderer comparison remain unverified.


## L196 — feMorphology zero-radius SVG 1.1 correction (2026-12-20)

- Normative basis: SVG 1.1 Second Edition §15.20, `radius` definition. A zero radius disables the filter primitive and its result is transparent black; omitted radius defaults to zero. This is edition-specific and must not be silently replaced by newer Filter Effects / SVG behavior.
- Found a production mismatch: the renderer copied the input for `radius="0"` and applied a one-axis operation for `radius="1 0"` / `radius="0 1"`. Both contradict the SVG 1.1 zero-value rule.
- `filter.go`: if either raster-space radius is zero, clear the output surface to transparent black; execute morphology only when both radii are positive.
- `filter_test.go`: replaced the incorrect zero-radius identity assertion with public-Render cases for explicit both-zero, zero-X, zero-Y, and omitted radius; adjusted SourceAlpha, color-interpolation and transparent-gap render cases to use positive two-axis radii.
- No new test file. The low-level one-axis morphology helper remains available for algorithmic tests; SVG primitive dispatch no longer treats a zero axis as an active one-dimensional kernel.
- Evidence state remains Authored; unverified. No package test, gofmt, vet, race/resource, or independent renderer comparison is claimed. Exact-head Actions run #17860 was pending with zero jobs exposed at checkpoint.
- Remaining morphology gaps include rotated/sheared primitive-coordinate kernels (currently rejected by the device-radius transform helper), infinite constant/tile input semantics, and cross-checking primitive region clipping with non-origin raster bounds.

## L1970 — feMorphology non-origin raster-bounds regression (2026-12-20)

- Added one grouped regression to the existing `filter_test.go`; no new test file.
- The same input is rendered through the separable morphology helper once at origin bounds and once at translated, non-origin bounds for both `erode` and `dilate`. Every output pixel is compared after translating coordinates, covering both horizontal and vertical passes and their shared scanline workspaces.
- This closes a focused coordinate-indexing regression for non-origin intermediate surfaces only. It does **not** close transformed-kernel semantics, infinite `SourceGraphic`/`BackgroundImage` inputs, primitive-subregion clipping, or SVG 1.1 morphology acceptance.
- Source test commits: `41f107c6654517216ac7948599e87e847abe825e` (initial dilation case), `3c2bf1bb29ff554431c4371af055f7b8485b43d2` (adds erosion coverage), `b83c3abf342bebaaf6e8259a46f385569b95764c` (uses a nonzero neighborhood fixture so the erosion output remains observable).
- Evidence state: Authored; unverified. Await exact-head Actions Test/Vet results; no local execution or independent-renderer comparison is claimed.
- Next: model morphology's rectangular structuring element under general affine transforms without reducing a rotated/sheared parallelogram to an inaccurate axis-aligned radius. Keep explicit rejection until the exact sampling semantics and dependency bounds can be implemented and compared. Then audit infinite input and primitive-region behavior.

## L1970 follow-up — transformed morphology kernel rejection contract (2026-12-20)

- Extended the existing `TestFilterPrimitiveDeviceRadiiCoordinateTransforms` table in `filter_test.go` with explicit isotropic-rotation and anisotropic-rotation cases for morphology (`allowRotation=false`). Both must return `ErrUnsupportedTransform`; the isotropic rotated blur case remains accepted, preserving the intentional distinction between circular blur and an axis-aligned rectangular morphology structuring element.
- No production behavior changed: rotated/sheared morphology remains explicitly unsupported rather than silently approximated. Axis-aligned transforms and 90-degree axis swaps remain covered by the existing table.
- Test commit: `8aeed3ccc5d65cbfee8b1a732ae9017c653ac56a`.
- Evidence state: authored; unverified pending exact-head Actions Test/Vet. This does not close SVG 1.1 morphology acceptance or implement transformed kernels.

## L1970 follow-up — morphology deque window-oracle coverage (2026-12-20)

- Added `TestMorphologyLineWithDequeMatchesWindowOracle` to the existing `filter_test.go`. It compares the monotonic-deque implementation with a straightforward per-window oracle for both erosion and dilation, scanline lengths 1–19, and radii from zero through two beyond the scanline length.
- The cases exercise edge windows, radius-zero behavior, radius-at/above-line-length fast paths, repeated values, and non-monotonic sequences. This is focused algorithmic regression coverage; it does not establish SVG primitive-level conformance or transform semantics.
- Commit: `1aefc6b84a00b1b1eefcc5894b8b73d7df45941e`.
- Evidence state: authored; unverified pending Actions. No test pass is claimed.

## L1970 follow-up — full RGBA rectangular morphology oracle (2026-12-20)

- Added `TestMorphologyRGBAWithRectangularWindowOracle` to existing `filter_test.go`. It compares the complete two-pass RGBA implementation with a direct 2D rectangular-neighborhood oracle, independently of the monotonic deque helper.
- Coverage: non-zero-origin bounds; widths 1–6 and heights 1–5; X/Y radii 0–2; erosion and dilation; premultiplied channel fixtures; transparent samples beyond the finite source bounds.
- This checks the current rectangular raster-kernel behavior and separable-pass composition. It is not by itself proof of SVG primitive-region/infinite-input semantics or transformed-kernel conformance.
- Commit: `449b581de95f1491c8fc2fce16bee8f9fbbf379e`.
- Evidence state: authored; unverified until the exact-head CI completes.

## CI compile blockers found and repaired (2026-12-20)

- Inspected the failed Actions run `50552185971` and retrieved its job log. `go test ./...` and `go vet ./...` were both blocked by pre-existing syntax errors unrelated to the morphology changes.
- `engine.go`: two CSS language-range parsing predicates contained malformed single-quote rune literals. Replaced both with a shared local quote-byte check (`'"'` or byte value `39`) and matching closing quote.
- `background_test.go`: separated the nested-loop closing brace from the following pixel-budget assertion; the previous same-line token sequence was invalid Go syntax.
- Fix commits: `5fe98351f561d8992e510a6cf186983272b94a00`, `ce7dc1c1f9bcce37021ac93cb0de41770da58735`, `968e0f8b09c504960c2ea0a4fcc68a2b352f783a`.
- These fixes address the exact compiler diagnostics in the retrieved failed run. The new current-head CI must still pass before marking validation complete; no local test execution is claimed here.

## Repository-wide Go syntax repair follow-up (2026-12-20)

- Further inspection of failed CI logs uncovered additional malformed Go source outside the morphology work: CSS escape rune literals and a duplicated `feMerge` switch fragment in `filter.go`; concatenated statements and malformed loop structure in `engine.go`; and a malformed nested clip fixture in `clip_test.go`.
- Repaired the CSS escape rune literals and removed the duplicated switch fragment. Reconstructed `fillSubpaths` with explicit nested supersampling loops, restored `floatBounds.height` finite-value handling, and repaired the `preserveAspectRatio` horizontal/vertical alignment statement boundaries.
- Repaired the nested clip viewport fixture using an explicitly nested composite literal.
- Relevant commits: `dd549a6`, `f361a05`, `3a3ea9a` (plus earlier targeted scanner/fixture repairs).
- This is a compile-recovery effort only; SVG conformance status is unchanged. Exact current-head Actions run `50552983110` is queued/pending and has not yet validated these repairs.



L2226 update (2026-12-20): added `TestMorphologyTwoDimensionalFiniteSurfaceCorners` to the existing consolidated `filter_test.go`. It checks both dilation and erosion over a non-origin 5×5 finite input with a 2D 3×3 neighborhood: dilation must retain the constant surface at all corners, while erosion must treat out-of-surface horizontal/vertical samples as transparent black and clear the complete outer border. This complements the prior one-axis edge cases and rectangular-window oracle; authored only, not executed. Transformed primitive-coordinate kernels and periodic/infinite inputs remain separate open contracts.


L2227 update (2026-12-20): added `TestTileFilterSurfacePreservesPhaseAcrossNegativeDestinationBounds` to the consolidated `filter_test.go`. Unlike the existing non-origin-source test, the destination now also has negative coordinates; the 2×6 source tile contains distinct colors on both rows and transparent gaps. Every destination pixel is compared against independently calculated positive-modulo source coordinates. This locks phase for negative destination origins and vertical repetition without changing production code. Authored only; execution and independent renderer comparison remain pending.


L2228 update (2026-12-20): added `TestTileFilterSurfaceClipsRequestedSourceRegionBeforeTiling` in the existing `filter_test.go`. The requested source rectangle extends beyond all four source bounds; the test independently intersects it with the finite source surface, then checks periodic x/y sampling across a negative-origin destination against that clipped rectangle. Authored/source-reviewed only; no test execution or renderer comparison is claimed.


L2229 update (2026-12-20): added `TestSVGFilterMorphologyNamedResultFeedsTileWithFiniteRegion` to the consolidated `filter_test.go`. Public `Render` chains a finite 3×3 `feFlood` result through a named `feMorphology operator="erode"` result and then `feTile`. The expected repeated 3×3 pattern contains one opaque center sample and transparent border/gaps, making both named-result source-region selection and periodic phase observable. Authored/source-reviewed only; test execution and independent renderer comparison remain pending.


L2230 update (2026-12-20): added `TestSVGFilterMorphologyNonSquareNamedResultFeedsTile` to the consolidated `filter_test.go`. The public Render fixture chains a finite 4×2 flood through horizontal-only erosion (`radius="1 0"`) into feTile. The expected 4×2 period has two opaque middle columns and transparent outer columns, repeated vertically and horizontally. This distinguishes non-square period dimensions and verifies that morphology's named result region, not merely its surviving opaque bounds, determines the tile period. Authored/source-reviewed only; execution and independent renderer comparison remain pending.


CI blocker audit (2026-12-20): Actions run 50555544176 reported parser failures before tests could execute: a duplicate package clause in filter_test.go and three malformed statement boundaries in filter.go. These are source-format/syntax blockers, not morphology/tile assertion failures. Fixed in L2231; revalidation is required before treating any tests as passing.


L2230 fixture correction (2026-12-20): source review found that the implementation deliberately treats a zero morphology radius on either axis as disabling the primitive and producing transparent black. The original non-square fixture used `radius="1 0"` but expected a horizontal erosion pattern, so its oracle contradicted the implementation's documented SVG 1.1 behavior. Corrected the fixture to a 4×3 region with `radius="1 1"`; the expected period now has two opaque middle columns only on the center row. This correction is authored/source-reviewed; runner validation remains pending.


L2233 update (2026-12-20): added `TestSVGFilterMorphologyNamedResultTileHonorsOutputSubregionPhase` to the consolidated `filter_test.go`. A finite 4×3 flood is eroded into a named result, then feTile is clipped to an explicit output subregion at x=5. The expected blue samples retain phase relative to the source region origin (x=1), while every pixel outside the output subregion remains transparent. Authored/source-reviewed only; CI remains pending and no renderer comparison has been completed.


L2234 update (2026-12-20): extended built-in feTile/SourceAlpha coverage in the existing filter_test.go with TestSVGTileBuiltInSourceAlphaPreservesPartialOpacity. The fixture uses a half-opacity source shape and asserts that SourceAlpha remains black with approximately 128 alpha inside the source geometry and transparent outside. This supplements the existing opaque SourceAlpha fixture; it does not independently validate all built-in input coordinate-space cases. Authored/source-reviewed only; Actions has remained pending without assigned jobs.


## L2256 update (2026-12-20)

- Reconciled the feMorphology and feTile rows with the consolidated `filter_test.go` inventory: deque/full-rectangle oracles, finite-surface corners, negative destination phase, clipped source region, named-result/non-square periods, output-subregion phase, and partial SourceAlpha.
- Status remains Authored; unverified. The tests have not been executed and no independent renderer comparison is claimed.
- Corrected P0: CI remains a release gate; queue/runner unavailability is an infrastructure limitation, not a reason to waive Test/Vet.



## L2235 — feMorphology infinite-extent input audit (2026-12-20)

- Normative basis: SVG 1.1 Second Edition §15.20 states that morphology has no effect on an infinite, constant input; when an infinite-extent input's morphology result feeds `feTile`, evaluation uses periodic boundary conditions. Sections 15.7.2 and 15.7.3 define `FillPaint`/`StrokePaint` as conceptually infinite-extent paint inputs and define the referenced-input/primitive-subregion rules. See the [normative SVG 1.1 filter specification](https://www.w3.org/TR/SVG11/filters.html).
- Source finding: the raster invocation's `lookup` routes `FillPaint` and `StrokePaint` through `materializePaint`. That helper clones the filtered target node, disables the opposite paint property, and calls `renderNode`; therefore the materialized input is still rasterized through the target geometry. It is bounded by the rendered shape/stroke rather than being represented as the paint value over its conceptually infinite extent. This is a concrete mismatch to investigate across all consumers of these built-in inputs, not only morphology.
- Source finding: `morphologyRGBA` uses finite scanline windows. Erosion treats samples outside the finite raster as transparent black; dilation clamps its scan to the available samples. There is no periodic-boundary variant at the morphology dispatch site. `tileFilterSurface` wraps only after the morphology result has already been computed, so it cannot repair a non-periodic morphology edge result.
- Existing coverage remains useful but insufficient: finite morphology-to-tile tests validate finite named-result periods and output phase; they do not cover infinite built-in inputs or the SVG 1.1 periodic morphology rule.
- Implementation plan (do not conflate these cases):
  1. Preserve the target object's bounding box and paint-server coordinate context while materializing `FillPaint`/`StrokePaint` across the full filter input region; retain paint alpha for gradient/pattern servers.
  2. Track input extent/constantness alongside current and named filter results. Do not infer infinity solely from a surface matching the filter-region dimensions.
  3. For a constant infinite paint input, preserve the paint value through morphology (within the primitive's output subregion).
  4. When an infinite-extent morphology result is consumed by `feTile`, apply periodic sampling over the correct input subregion before committing the morphology result. Keep finite named-result inputs on the existing finite-edge path.
  5. Add consolidated public-`Render` regressions for solid FillPaint/StrokePaint, translucent and spatially varying paint servers, direct and named-result tile consumers, non-square periods, negative origins, and primitive output clipping.
- Status: **source-audited; implementation and execution pending**. No test pass, independent renderer parity, or conformance promotion is claimed. Keep the existing finite-surface tests unchanged as controls.

## L2301 — Solid infinite FillPaint/StrokePaint materialization (2026-12-20)

- Production change in `filter.go`: when the computed `FillPaint` or `StrokePaint` is a solid color (no paint-server reference and no context-paint dependency), materialize that paint across the device-space filter input surface, apply the corresponding fill/stroke opacity, clip to the filter region, and transfer it into the invocation raster. This avoids incorrectly using target geometry as the extent of an infinite constant paint.
- Paint servers, contextual paints, and other spatially dependent paints deliberately retain the existing geometry-aware rendering path; they are not claimed fixed by this slice.
- Added `TestSVGFilterMorphologyPreservesInfiniteSolidPaintInputs` to existing `filter_test.go` for FillPaint and StrokePaint through erode morphology. It checks that the constant paint occupies the filter region rather than only the source object's geometry. No new test file was created.
- **Status:** implementation and regression authored; execution unverified. The test is intentionally a public-`Render` regression, but its expected compositing extent must be confirmed by the runner and an independent SVG renderer. Do not mark morphology accepted or increase global protocol coverage yet.
- **Next:** add/verify translucent solid paint alpha, then handle gradient/pattern and context paint coordinate contexts; track extent/constantness for intermediate named results and implement periodic morphology sampling for infinite-extent results consumed by `feTile`. Keep finite named-result morphology controls unchanged. Require focused tests, full `go test ./...`, `go vet ./...`, race/resource checks, and named/versioned independent renderer comparison.

## L2302 — Spatial FillPaint/StrokePaint materialization audit (2026-12-20)

- Re-read the current `materializePaint` path in `filter.go` (main HEAD `9d06c10b`). The non-solid fallback clones the target node, disables the opposite paint, removes element opacity, and calls `renderNode`. That still rasterizes only the target's filled/stroked geometry; it does **not** extend a gradient or pattern paint field across the filter input region. This is an identified remaining defect, not a completed path.
- Paint sampling is context-sensitive: ordinary fill rendering resolves an `svgPaint` and calls `colorAt(deviceX, deviceY, objectBounds, localToDeviceTransform)`; Pattern's `patternSVGPaint.colorAt` delegates to `sampleWithBounds`. Consequently, filling the entire surface with a representative color or sampling with empty/default bounds would break objectBoundingBox gradients/patterns, userSpaceOnUse resources, gradient/pattern transforms, spread behavior, and target transforms.
- **Implementation design for next slice:** compute the target's computed fill/stroke paint and matching local geometry bounds; compute the target node transform in the same viewport/font/use-instance context as normal rendering; compose it with the filter caller transform; resolve the correct fill or stroke `svgPaint`; sample it over the filter input surface at device pixel centers using the real bounds and composed transform; apply the corresponding paint opacity only once; clip to the actual filter input region; then transfer ownership through `invocation.materializeDeviceInput`. Preserve current solid fast path only if its semantics and opacity are confirmed against the same resolver. If bounds/transform resolution fails, propagate the renderer's established error rather than silently substitute a flat paint.
- Keep fill and stroke cases separate where stroke object bounds or non-scaling stroke context differ. Add consolidated public-`Render` tests in `filter_test.go` for objectBoundingBox and userSpaceOnUse linear/radial gradients, repeating/reflecting spread where supported, Pattern with objectBoundingBox and userSpaceOnUse, transforms, and translucent stops/content. Retain geometry-boundary controls and compare against an independent renderer.
- CI at this checkpoint: Actions run #18120 (ID `50588287134`) for current main HEAD `9d06c10b` is pending; its single `test` job is queued without a runner or steps. No runtime validation is available. No SVG clause acceptance or global coverage percentage changes.

## L2303 — Spatial Gradient Paint Field implementation (2026-12-20)

- Production change in `filter.go`: the non-solid FillPaint/StrokePaint path now resolves the same `svgPaint` sampler used by ordinary rendering. It computes target local geometry bounds, resolves the target transform in the active viewport/font context (including SVG/symbol viewBox context), composes the caller transform, and samples the paint at device-pixel centers across the filter input region. It applies fill/stroke opacity once, clips to the filter region, and transfers the device surface through the filter invocation ownership boundary.
- This removes the prior geometry-coverage mask from spatial paint-server materialization. The implementation is shared by Gradient, Pattern, and contextual paint samplers; however, only the userSpaceOnUse linear-gradient path currently has a newly authored regression. Pattern, objectBoundingBox, radial-gradient, transformed and contextual cases still require focused tests and independent comparison.
- Added `TestSVGFilterSpatialPaintInputsPreserveGradientField` to existing `filter_test.go`, covering FillPaint and StrokePaint with a red-to-blue userSpaceOnUse linear gradient and zero-offset filter consumer. No new test file was created.
- CI: run #18125 (ID `50588565494`) for test commit `4353553d` is queued; its only test job is queued without runner/steps. Previous run #18124 for the source commit was cancelled. No compile, gofmt, test, Vet, race, resource-budget or independent-renderer pass is claimed.
- **Next:** execute/repair exact-head CI; add Pattern and objectBoundingBox/radial/gradientTransform/context-paint tests; verify target transforms and opacity. Then design explicit finite/infinite and constantness metadata for filter inputs/results, and periodic morphology sampling for infinite-extent results consumed by `feTile`. Do not advance protocol acceptance or global coverage percentage yet.

## L2304 — Paint-server regression expansion and nested SVG context correction (2026-12-20)

- Expanded existing `filter_test.go` coverage (no new file): `TestSVGFilterSpatialObjectBoundingBoxGradientPaintTransform` exercises FillPaint and StrokePaint with an objectBoundingBox linear gradient and a translated target; `TestSVGFilterSpatialPatternPaintRepeatsAcrossFilterRegion` checks a repeating userSpaceOnUse Pattern field outside target geometry.
- Corrected the spatial sampler's target-context calculation to match `renderNodeContent`: resolve computed x-height, distinguish parent viewport from nested SVG viewport, pass the correct transform viewport dimensions, and apply `nestedSVGViewportMatrix` after the element transform. This prevents nested SVG target paint sampling from omitting its viewport/viewBox mapping.
- Current production HEAD: `97eedd8868d3af33b6b94996897cc9536cd8bac8`. Actions run #18130 (ID `50588709332`) is pending; its only test job is queued without a runner or steps. The preceding test-only run #18125 was cancelled before execution. No gofmt, compile, focused/full tests, Vet, race/resource, or independent renderer result is claimed.
- Remaining: verify Pattern and objectBoundingBox regressions on an actual runner; add radial gradient, gradientTransform/spread, patternTransform/objectBoundingBox, context paint, alpha, and transformed-target comparisons. Then implement explicit finite/infinite extent + constantness metadata and periodic morphology sampling for infinite morphology results consumed by `feTile`. No protocol acceptance/global coverage percentage is advanced.

## L2305 — Radial and transformed Gradient regression coverage (2026-12-20)

- Added two focused cases to the existing `filter_test.go` (no new test file): `TestSVGFilterSpatialRadialGradientPaintField` checks an objectBoundingBox radial gradient at its center and outside target geometry; `TestSVGFilterSpatialGradientTransformAndReflectSpread` checks a translated userSpaceOnUse linear gradient with reflect spread.
- The source implementation remains the shared `svgPaint.colorAt` field sampler in `filter.go`, with geometry bounds and target transform passed through to Gradient/Pattern/contextual samplers. This iteration adds test definitions only; execution remains unverified.
- The previous Actions run #18133 (ID `50588766272`) was cancelled before any steps. The latest test commit `9b19a6ab` has no associated push run returned by the workflow-runs query. Workflow `.github/workflows/go.yml` is configured for pushes to `main`; exact-head CI is therefore still an open validation blocker. No compile, gofmt, test, Vet, race/resource or independent-renderer pass is claimed.
- Next: obtain a real Actions run for exact HEAD and fix any failures; add Pattern transform/units and contextual-paint cases; verify opacity and independent renderer parity. Do not mark paint-server coverage complete until these execute.

## L2306 — Pattern transform phase regression (2026-12-20)

- Added `TestSVGFilterSpatialPatternTransformShiftsTilePhase` to the existing `filter_test.go`. It uses a userSpaceOnUse Pattern with a two-color tile and `patternTransform=translate(2 0)`, checking the shifted red/blue phase across the filter region outside target geometry.
- This is an authored regression only; no local execution is available through the GitHub repository connector. The exact test commit `00ef80990c27c427dea89aa22ca9931b3fd83a95` has no push workflow run returned by the Actions lookup. Existing earlier runs were cancelled before steps. Do not claim compile/test success.
- Remaining: objectBoundingBox Pattern with mixed content units; CSS cascade / invalid patternTransform behavior; contextual paint; alpha and target transform; actual CI execution and independent renderer comparison.
